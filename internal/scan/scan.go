// Package scan reads every company board, filters postings and stores the keepers.
package scan

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/match"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Result summarises one scan.
type Result struct {
	Boards     int `json:"boards"`
	Sources    int `json:"sources"`
	Seen       int `json:"seen"`
	Kept       int `json:"kept"`
	Added      int `json:"added"`
	Duplicates int `json:"duplicates"` // same job already found on another site
	Closed     int `json:"closed"`
	NewBoards  int `json:"new_boards"` // company boards found through this scan's postings
	AlertJobs  int `json:"alert_jobs"` // new jobs taken from job-alert emails during this scan
	// Read counts the best matches whose full posting was fetched after the scan.
	Read int `json:"read"`
	// ProgrammesChanged counts internship programmes whose own page now says something else about applying.
	ProgrammesChanged int            `json:"programmes_changed"`
	Dropped           map[string]int `json:"dropped"` // reason → count
	Errors            []string       `json:"errors,omitempty"`
	Waiting           []string       `json:"waiting,omitempty"` // sources skipped because they were read recently
	NewJobs           []store.Job    `json:"new_jobs,omitempty"`
	Duration          string         `json:"duration"`
}

// Options tune a scan.
type Options struct {
	Concurrency int
	Only        []string // company or source names to scan; empty = all enabled
	Progress    func(done, total int, name string)
	CVTerms     map[string]bool                     // for the local match score; nil skips it
	Feeds       []string                            // job-site sources to search
	Query       ats.Query                           // what to ask those sources for
	Seen        func(p ats.Posting, company string) // told about every posting read, kept or not
	Force       bool                                // read sources even if they were read recently
	After       map[string]<-chan struct{}          // sources that start only once something else has finished
	Stored      func(source string, added int)      // told each time one source's matches are saved
}

type task struct {
	name    string
	company *config.Company // nil for a feed
	feed    ats.Feed
}

// Run scans the given companies' boards and the chosen job-site sources.
func Run(ctx context.Context, db *store.DB, s config.Settings, companies []config.Company, opt Options) (Result, error) {
	start := time.Now()
	if opt.Concurrency <= 0 {
		opt.Concurrency = 8
	}
	now := time.Now().UTC()
	res := Result{Dropped: map[string]int{}}
	// recently says how long ago a source was read, when that is too recent to read it again.
	recently := func(name string, f ats.Feed) string {
		if last, err := time.Parse(time.RFC3339, db.KV("feed:"+name)); !opt.Force && err == nil && now.Sub(last) < f.Interval() {
			return fmt.Sprintf("%s (read %s ago)", f.Label(), now.Sub(last).Round(time.Minute))
		}
		return ""
	}
	var tasks []task
	for i := range companies {
		c := companies[i]
		if !c.IsEnabled() || len(opt.Only) > 0 && !matchesAny(c.Name, opt.Only) {
			continue
		}
		tasks = append(tasks, task{name: c.Name, company: &c})
		res.Boards++
	}
	for _, name := range opt.Feeds {
		f, ok := ats.Feeds[name]
		if !ok {
			res.Errors = append(res.Errors, name+": unknown source (see `touchgrass sources`)")
			continue
		}
		if len(opt.Only) > 0 && !matchesAny(name, opt.Only) {
			continue
		}
		if opt.After[name] == nil { // one that waits is asked again when its turn comes
			if ago := recently(name, f); ago != "" {
				res.Waiting = append(res.Waiting, ago)
				continue
			}
		}
		tasks = append(tasks, task{name: name, feed: f})
		res.Sources++
	}
	client := ats.NewClient(45 * time.Second)

	type taskResult struct {
		t     task
		posts []ats.Posting
		err   error
		wait  string // read recently, so not read now
	}
	results := make(chan taskResult)
	sem := make(chan struct{}, opt.Concurrency)
	var wg sync.WaitGroup
	for _, t := range tasks {
		wg.Add(1)
		go func(t task) {
			defer wg.Done()
			if ready := opt.After[t.name]; t.feed != nil && ready != nil {
				select {
				case <-ready:
				case <-ctx.Done():
				}
				if ago := recently(t.name, t.feed); ago != "" {
					results <- taskResult{t: t, wait: ago}
					return
				}
			}
			// Company boards share a few systems, so they queue. Every job site has its own
			// server, so a slow one need not hold up the others.
			if t.feed == nil || opt.Concurrency == 1 {
				sem <- struct{}{}
				defer func() { <-sem }()
			}
			tctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			if t.feed != nil {
				posts, err := t.feed.Search(tctx, client, opt.Query)
				findPlaces(tctx, client, db, s.Search, t.name, posts, now)
				results <- taskResult{t: t, posts: posts, err: err}
				return
			}
			p, ok := ats.Providers[t.company.ATS]
			if !ok {
				results <- taskResult{t: t, err: fmt.Errorf("unknown ats %q (use one of %s)", t.company.ATS, strings.Join(ats.Names(), ", "))}
				return
			}
			posts, err := p.List(tctx, client, t.company.Board, t.company.Name)
			findPlaces(tctx, client, db, s.Search, t.company.ATS+"/"+t.company.Board, posts, now)
			results <- taskResult{t: t, posts: posts, err: err}
		}(t)
	}
	go func() { wg.Wait(); close(results) }()

	done := 0
	for tr := range results {
		done++
		if opt.Progress != nil {
			opt.Progress(done, len(tasks), tr.t.name)
		}
		if tr.wait != "" {
			res.Waiting = append(res.Waiting, tr.wait)
			res.Sources--
			continue
		}
		part := errors.Is(tr.err, ats.ErrPart)
		if tr.err != nil && !part {
			msg := tr.err.Error()
			if tr.err == ats.ErrNotFound && tr.t.company != nil {
				msg = "board not found: check the ats/board in companies.yml"
			}
			res.Errors = append(res.Errors, tr.t.name+": "+msg)
			continue
		}
		if tr.t.feed != nil {
			db.SetKV("feed:"+tr.t.name, now.Format(time.RFC3339))
		}
		seen, before := map[string]bool{}, res.Added
		for _, p := range tr.posts {
			res.Seen++
			id := store.JobID(p.URL)
			seen[id] = true
			company := p.Company
			if tr.t.company != nil {
				company = tr.t.company.Name
			}
			if company == "" || p.Title == "" {
				continue
			}
			if opt.Seen != nil {
				opt.Seen(p, company)
			}
			if p.Remote && filter.OfficeToo(p.Title, p.Description) {
				p.Remote = false // the site lists it as remote, the posting itself says otherwise
			}
			v := filter.Check(s.Search, p.Title, p.Location, p.Remote, p.Description, p.PostedAt, now)
			if !v.Keep {
				if p.Location == "" && strings.HasPrefix(v.Reason, "location") {
					v.Reason = unplaced
				}
				res.Dropped[v.Reason]++
				continue
			}
			res.Kept++
			j := store.Job{
				ID: id, Source: p.Source, Company: company, Title: p.Title, Location: p.Location, Remote: p.Remote,
				URL: p.URL, ApplyURL: p.ApplyURL, PostedAt: p.PostedAt, Description: p.Description, Salary: p.Salary,
				Level: v.Level, YearsRequired: v.Years,
			}
			r, err := db.UpsertScanned(j, now)
			if err != nil {
				return res, err
			}
			if r == store.Duplicate {
				res.Duplicates++
				// A list that gave only a title came first; this source has the text.
				if other, ok := db.FillIn(j); ok && opt.CVTerms != nil {
					m := match.Score(opt.CVTerms, p.Title+"\n"+p.Description, company)
					db.SetMatch(other, pct(m), strings.Join(m.Missing, ", "))
				}
				continue
			}
			// A list's one line says nothing new about a posting that was read in full before.
			if opt.CVTerms != nil && (r == store.Inserted || !store.Thin(p.Description)) {
				m := match.Score(opt.CVTerms, p.Title+"\n"+p.Description, company)
				db.SetMatch(id, pct(m), strings.Join(m.Missing, ", "))
				j.Match = pct(m)
			}
			for _, f := range p.Flags {
				db.AddFlag(id, f)
			}
			if v.Until != nil && !strings.Contains(strings.Join(p.Flags, " "), "until:") {
				db.AddFlag(id, "until:"+v.Until.Format("2006-01-02"))
			}
			if r == store.Inserted {
				res.Added++
				if n, first := db.SimilarCount(id, company, p.Title); n >= 2 && now.Sub(first) > 30*24*time.Hour {
					db.AddFlag(id, "reposted")
					j.Flags = "reposted"
				}
				if p.PostedAt != nil && now.Sub(*p.PostedAt) > 60*24*time.Hour {
					db.AddFlag(id, "old-posting")
				}
				res.NewJobs = append(res.NewJobs, j)
			}
		}
		if opt.Stored != nil {
			opt.Stored(tr.t.name, res.Added-before)
		}
		// A board read whole lists every open job, so anything missing has closed. Sources only return matches.
		if tr.t.company != nil && len(tr.posts) > 0 && !part {
			if n, err := db.MarkMissing(tr.posts[0].Source, tr.t.company.Name, seen, now); err == nil {
				res.Closed += n
			}
		}
	}
	sort.Strings(res.Errors)
	res.Duration = time.Since(start).Round(time.Second).String()
	db.RecordScan(now, res.Boards+res.Sources, res.Seen, res.Added, res.Kept, res.Errors)
	return res, nil
}

func pct(m match.Result) *int {
	if m.Percent < 0 {
		return nil
	}
	v := m.Percent
	return &v
}

func matchesAny(name string, wanted []string) bool {
	for _, w := range wanted {
		if strings.EqualFold(strings.TrimSpace(w), name) {
			return true
		}
	}
	return false
}

// TopDrops lists the most common drop reasons, for a short summary line.
func (r Result) TopDrops(n int) []string {
	type kv struct {
		k string
		v int
	}
	var all []kv
	for k, v := range r.Dropped {
		all = append(all, kv{k, v})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].v > all[j].v })
	var out []string
	for i, x := range all {
		if i == n {
			break
		}
		out = append(out, fmt.Sprintf("%d %s", x.v, x.k))
	}
	return out
}
