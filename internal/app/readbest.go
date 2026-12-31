package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Most postings arrive as little more than a title: the lists and indexes they come from
// carry no text. So after a scan the best candidates are read in full, which gives them a
// real CV match, shows the rules they state, and finds the ones that are already gone.
const (
	readBest    = 40               // how many of the best to have read
	readBestFor = 60 * time.Second // at most
	readAtOnce  = 8
	readMore    = 1000 // how many to have read once there is time
	readMoreFor = 8 * time.Minute
	readAgain   = 7 * 24 * time.Hour // a posting that could not be read is tried again after this
)

func thin(j store.Job) bool { return store.Thin(j.Description) }

// ReadBest reads the full text of the best open jobs, and ranks and reads again while that
// brings new ones to the top. It returns how many it read and how many turned out closed.
func (a *App) ReadBest(ctx context.Context) (read, gone int) {
	return a.readTop(ctx, readBest, 2, readBestFor, false) // the home page shows one per company; two leaves a spare
}

// ReadMore goes on down the list after a scan, so that hundreds of jobs and not only the
// first page are compared with the CV. It takes minutes: run it where nobody waits for it.
func (a *App) ReadMore(ctx context.Context) (read, gone int) {
	if !readMoreMu.TryLock() {
		return 0, 0
	}
	defer readMoreMu.Unlock()
	return a.readTop(ctx, readMore, 12, readMoreFor, true)
}

var readMoreMu sync.Mutex

// reading is one round of fetching the texts that are missing.
type reading struct {
	a      *App
	c      *ats.Client
	offers *offerLog
	boards *boardLog

	mu         sync.Mutex
	tried      map[string]time.Time // could not be read, and when
	read, gone int
	refused    int // times in a row that Workday asked for fewer requests
}

func (r *reading) failed(id string) { r.mu.Lock(); r.tried[id] = r.a.Now(); r.mu.Unlock() }

func (r *reading) closed(id string) {
	r.a.DB.SetOpen(id, false, r.a.Now())
	r.mu.Lock()
	r.gone++
	r.mu.Unlock()
}

func (r *reading) got(j store.Job, salary string) {
	p := ats.Posting{Source: j.Source, Company: j.Company, Title: j.Title, Location: j.Location, URL: j.URL, ApplyURL: j.ApplyURL,
		Salary: cmp.Or(j.Salary, salary), Description: j.Description}
	r.offers.read(p, j.Company)
	r.boards.read(p, j.Company)
	r.mu.Lock()
	r.read++
	r.mu.Unlock()
}

// jobRef finds the board and posting behind a job's links.
func jobRef(j store.Job) (ats.Ref, bool) {
	for _, link := range []string{j.URL, j.ApplyURL} {
		if ref, ok := ats.Detect(link); ok && ref.JobID != "" {
			return ref, true
		}
	}
	return ats.Ref{}, false
}

// unshorten finds out where short links lead, so that their boards can be read as well.
// Each link is followed once, a limited number at a time: a volunteer runs the service.
func (r *reading) unshorten(ctx context.Context, jobs []store.Job) []store.Job {
	var wg sync.WaitGroup
	slots, left := make(chan struct{}, 4), 200
	for i := range jobs {
		j := &jobs[i]
		if !ats.Short(j.URL) || j.ApplyURL != "" && !ats.Short(j.ApplyURL) {
			continue
		}
		if left--; left < 0 {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if to, ok := ats.Unshorten(ctx, r.c, j.URL); ok {
				j.ApplyURL = to
				r.a.DB.SetApplyURL(j.ID, to)
			}
		}()
	}
	wg.Wait()
	return jobs
}

// wholeBoards reads the jobs whose board sends every text in one reply: one request a board,
// however many of its jobs are waiting. It returns the jobs that need a request of their own.
func (r *reading) wholeBoards(ctx context.Context, jobs []store.Job) (rest []store.Job) {
	type key struct{ ats, board string }
	groups, order := map[key][]store.Job{}, []key{}
	for _, j := range jobs {
		ref, ok := jobRef(j)
		if _, whole := ats.Whole(ref.ATS); !ok || !whole {
			rest = append(rest, j)
			continue
		}
		k := key{ref.ATS, ref.Board}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], j)
	}
	var wg sync.WaitGroup
	slots := make(chan struct{}, readAtOnce)
	for _, k := range order {
		if (k.ats == "greenhouse" || k.ats == "lever") && len(groups[k]) == 1 {
			rest = append(rest, groups[k][0]) // these also send a single posting, which is much smaller
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() == nil {
				r.board(ctx, k.ats, k.board, groups[k])
			}
		}()
	}
	wg.Wait()
	return rest
}

func (r *reading) board(ctx context.Context, name, board string, jobs []store.Job) {
	p, _ := ats.Whole(name)
	bctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	list, err := p.List(bctx, ats.NewClient(30*time.Second), board, jobs[0].Company)
	part := errors.Is(err, ats.ErrPart)
	if err != nil && !part && !errors.Is(err, ats.ErrNotFound) {
		if ctx.Err() == nil && !errors.Is(err, ats.ErrBusy) {
			for _, j := range jobs {
				r.failed(j.ID)
			}
		}
		return
	}
	for _, j := range jobs {
		ref, _ := jobRef(j)
		want := strings.ToLower(ref.JobID)
		i := slices.IndexFunc(list, func(p ats.Posting) bool {
			return strings.ToLower(p.ExternalID) == want || strings.Contains(strings.ToLower(p.URL), want)
		})
		switch {
		case i < 0 && part:
			r.failed(j.ID)
		case i < 0:
			r.closed(j.ID)
		case store.Thin(list[i].Description):
			r.failed(j.ID)
		default:
			r.got(r.a.saveText(j, list[i].Description), list[i].Salary)
		}
	}
}

// one reads a single posting. It reports false when the site asks for fewer requests.
func (r *reading) one(ctx context.Context, j store.Job) bool {
	jctx, stop := context.WithTimeout(ctx, 45*time.Second)
	defer stop()
	if j.ApplyURL == "" || ats.Short(j.ApplyURL) {
		if to, ok := ats.Unshorten(jctx, r.c, j.URL); ok {
			j.ApplyURL = to
			r.a.DB.SetApplyURL(j.ID, to)
		}
	}
	full, err := r.a.EnsureDescription(jctx, j)
	switch {
	case err == nil && !thin(full):
		r.got(full, "")
	case errors.Is(err, ats.ErrNotFound): // the board itself says so
		r.closed(j.ID)
	case errors.Is(err, ats.ErrBusy):
		return false
	case ctx.Err() == nil:
		if after, _, cerr := r.a.Check(jctx, j.ID); cerr == nil && !after.Open {
			r.closed(j.ID)
		} else {
			r.failed(j.ID)
		}
	}
	return true
}

// workdayShut says that Workday keeps refusing. Its jobs then wait for the next scan, and
// others take their place.
func (r *reading) workdayShut() bool { return r.refused >= 3 }

// each reads jobs one by one: a few sites at a time, and Workday slowly, because it counts
// the requests to all its customers' sites together.
func (r *reading) each(ctx context.Context, jobs []store.Job) {
	var wg sync.WaitGroup
	var slow []store.Job
	slots := make(chan struct{}, readAtOnce)
	for _, j := range jobs {
		if ref, ok := jobRef(j); ok && ref.ATS == "workday" {
			slow = append(slow, j)
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() == nil {
				r.one(ctx, j)
			}
		}()
	}
	for _, j := range slow {
		if ctx.Err() != nil || r.workdayShut() {
			break
		}
		if r.one(ctx, j) {
			r.refused = 0
		} else {
			r.refused++
		}
	}
	wg.Wait()
}

// readTop reads the n best open jobs in full, at most perCompany of any one company.
// With every set, it first reads each board that sends all its texts at once.
func (a *App) readTop(ctx context.Context, n, perCompany int, limit time.Duration, every bool) (read, gone int) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	r := &reading{a: a, c: ats.NewClient(12 * time.Second), offers: &offerLog{now: a.Now()}, boards: a.newBoardLog(), tried: map[string]time.Time{}}
	json.Unmarshal([]byte(a.DB.KV("read:tried")), &r.tried)
	for id, at := range r.tried {
		if a.Now().Sub(at) > readAgain {
			delete(r.tried, id)
		}
	}
	waiting := func(j store.Job) bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		_, was := r.tried[j.ID]
		return thin(j) && !was
	}
	if every {
		if all, err := a.DB.List(store.Filter{Statuses: []string{store.StatusNew}, OpenOnly: true}); err == nil {
			var todo []store.Job
			for _, j := range all {
				if waiting(j) {
					todo = append(todo, j)
				}
			}
			r.wholeBoards(ctx, r.unshorten(ctx, todo))
		}
	}
	for round := 0; round < 3 && ctx.Err() == nil; round++ {
		page, err := a.Jobs(JobQuery{Statuses: []string{store.StatusNew}, Limit: 20 * n})
		if err != nil {
			break
		}
		var todo []store.Job
		best, per := 0, map[string]int{}
		for _, x := range page.Jobs {
			k := store.CompanyKey(x.Job.Company)
			if per[k] == perCompany {
				continue
			}
			j, err := a.DB.Get(x.Job.ID)
			if err != nil || thin(j) && !waiting(j) { // it could not be read lately, so it does not take a place
				continue
			}
			if ref, ok := jobRef(j); ok && ref.ATS == "workday" && thin(j) && r.workdayShut() {
				continue
			}
			per[k]++
			if thin(j) {
				todo = append(todo, j)
			}
			if best++; best == n {
				break
			}
		}
		if len(todo) == 0 {
			break
		}
		r.each(ctx, r.wholeBoards(ctx, todo))
	}
	a.DB.SaveOffers(r.offers.out)
	a.saveBoards(r.boards)
	if b, err := json.Marshal(r.tried); err == nil {
		a.DB.SetKV("read:tried", string(b))
	}
	return r.read, r.gone
}
