package app

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/programmes"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// ProgrammeView is a programme with what it means for this user.
type ProgrammeView struct {
	programmes.Programme
	Fits    bool   `json:"fits"` // it takes people of the user's kind of work
	State   string `json:"state"`
	Place   string `json:"place"`
	JobID   string `json:"job_id,omitempty"`   // set once the user tracks it
	Stage   string `json:"stage,omitempty"`    // the tracked job's status
	Changed string `json:"changed,omitempty"`  // a line their page gained since it was first read here
	SeenAt  string `json:"seen_at,omitempty"`  // when touchgrass last read the page itself
	PageErr string `json:"page_err,omitempty"` // the page could not be opened
}

// pageNote is what touchgrass remembers about a programme's page.
type pageNote struct {
	At      time.Time `json:"at"`
	First   []string  `json:"first"` // what it said about applying when first read, or when the user last looked
	Changed string    `json:"changed,omitempty"`
	Err     string    `json:"err,omitempty"`
}

func (a *App) pageNotes() map[string]pageNote {
	m := map[string]pageNote{}
	json.Unmarshal([]byte(a.DB.KV("programme:pages")), &m)
	return m
}

// Programmes lists the internship and early-career programmes, those open now first.
func (a *App) Programmes() []ProgrammeView {
	now := a.Now()
	ps := programmes.All()
	programmes.Sort(ps, now)
	notes := a.pageNotes()
	hidden, mine := a.passedProgrammes(), a.fields()
	out := make([]ProgrammeView, 0, len(ps))
	for _, p := range ps {
		if hidden[p.Key()] {
			continue
		}
		v := ProgrammeView{Programme: p, State: p.State(now), Place: programmePlace(p.Country), Fits: fits(p.Fields, mine)}
		if n, ok := notes[p.Key()]; ok {
			v.Changed, v.PageErr, v.SeenAt = n.Changed, n.Err, n.At.Format(time.RFC3339)
		}
		if j, err := a.DB.Get(store.JobID(p.URL)); err == nil {
			v.JobID, v.Stage = j.ID, j.Status
		}
		out = append(out, v)
	}
	return out
}

// fieldOf are the words of a job title that say which field of the programme list it is in.
var fieldOf = map[string]string{"software": "software", "developer": "software", "programmer": "software", "engineer": "software", "frontend": "software", "backend": "software",
	"fullstack": "software", "web": "software", "mobile": "software", "devops": "software", "sde": "software", "swe": "software", "security": "software", "data": "data", "analyst": "data",
	"analytics": "data", "statistician": "data", "ai": "ai", "ml": "ai", "learning": "ai", "llm": "ai", "research": "research", "researcher": "research", "scientist": "research",
	"hardware": "hardware", "embedded": "hardware", "electrical": "hardware", "electronics": "hardware", "firmware": "hardware", "robotics": "hardware",
	"design": "design", "designer": "design", "ux": "design", "ui": "design", "product": "product"}

// otherTrade marks engineers and analysts who are not in software or data.
var otherTrade = map[string]bool{"civil": true, "mechanical": true, "chemical": true, "process": true, "sales": true, "structural": true, "electrical": true, "hardware": true,
	"manufacturing": true, "marine": true, "mining": true, "financial": true, "finance": true, "business": true, "marketing": true}

// fields are the fields of the roles the user asked for. Empty = no role is set.
func (a *App) fields() map[string]bool {
	out := map[string]bool{}
	for _, role := range a.Settings().Search.Roles {
		ws, found := words(role), false
		other := slices.ContainsFunc(ws, func(w string) bool { return otherTrade[w] })
		for _, w := range ws {
			if f := fieldOf[w]; f != "" && !(other && (f == "software" || f == "data")) {
				out[f], found = true, true
			}
		}
		if !found {
			out["any"] = true
		}
	}
	return out
}

func fits(fields []string, mine map[string]bool) bool {
	return len(mine) == 0 || len(fields) == 0 || slices.Contains(fields, "any") || slices.ContainsFunc(fields, func(f string) bool { return mine[f] })
}

func programmePlace(code string) string {
	switch code {
	case "", "any":
		return "Several countries"
	case "remote":
		return "Remote"
	}
	if n := places.Name(code); n != "" {
		return n
	}
	return strings.ToUpper(code)
}

func findProgramme(link string) (programmes.Programme, error) {
	for _, p := range programmes.All() {
		if p.Key() == strings.TrimRight(strings.ToLower(link), "/") {
			return p, nil
		}
	}
	return programmes.Programme{}, errors.New("no programme with that page")
}

// TrackProgramme saves a programme among the user's jobs, so its deadline, stage, notes
// and documents are kept like any other application.
func (a *App) TrackProgramme(link string) (store.Job, error) {
	p, err := findProgramme(link)
	if err != nil {
		return store.Job{}, err
	}
	text := []string{p.Name + " (" + p.Org + ")"}
	for _, l := range [][2]string{{"Who can apply", p.Who}, {"Pay", p.Pay}, {"Gives", strings.Join(p.Gives, ", ")}, {"Usual window", p.Window}, {"Working language", p.Language}, {"Fields", strings.Join(p.Fields, ", ")}} {
		if l[1] != "" {
			text = append(text, l[0]+": "+l[1])
		}
	}
	place := programmePlace(p.Country)
	j, _, err := a.DB.InsertManual(store.Job{ID: store.JobID(p.URL), Source: "programme", Company: p.Org, Title: p.Name, Location: place,
		Remote: p.Country == "remote", URL: p.URL, Level: "intern", Status: store.StatusShortlisted, Description: strings.Join(text, "\n")}, a.Now())
	if err != nil {
		return j, err
	}
	if p.Closes != "" && p.State(a.Now()) == programmes.Open {
		a.DB.AddFlag(j.ID, "until:"+p.Closes)
	}
	if slices.Contains(p.Gives, "visa") {
		a.DB.AddFlag(j.ID, "sponsors-visa")
	}
	if j.Status == store.StatusSkipped || j.Status == store.StatusClosed { // it was put away before
		if j, err = a.DB.SetStatus(j.ID, store.StatusShortlisted, "", a.Now()); err != nil {
			return j, err
		}
	}
	return a.DB.Get(j.ID)
}

func (a *App) passedProgrammes() map[string]bool {
	m := map[string]bool{}
	json.Unmarshal([]byte(a.DB.KV("programme:passed")), &m)
	return m
}

// PassProgramme hides a programme, or shows it again.
func (a *App) PassProgramme(link string, hide bool) error {
	p, err := findProgramme(link)
	if err != nil {
		return err
	}
	m := a.passedProgrammes()
	if hide {
		m[p.Key()] = true
	} else {
		delete(m, p.Key())
	}
	b, _ := json.Marshal(m)
	return a.DB.SetKV("programme:passed", string(b))
}

// LookedAtProgramme clears the "page changed" mark once the user has opened the page.
func (a *App) LookedAtProgramme(link string) error {
	p, err := findProgramme(link)
	if err != nil {
		return err
	}
	notes := a.pageNotes()
	if n, ok := notes[p.Key()]; ok && n.Changed != "" {
		n.First, n.Changed = nil, "" // the next reading becomes the one to compare with
		notes[p.Key()] = n
		b, _ := json.Marshal(notes)
		return a.DB.SetKV("programme:pages", string(b))
	}
	return nil
}

const programmeEvery = 3 * 24 * time.Hour

// WatchProgrammes reads the programmes' own pages, each at most every three days, and
// marks those whose lines about applying changed. It counts those read, changed and not opened.
func (a *App) WatchProgrammes(ctx context.Context) (read, changed, failed int) {
	notes := a.pageNotes()
	now := a.Now()
	hidden := a.passedProgrammes()
	c := ats.NewClient(20 * time.Second)
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for _, p := range programmes.All() {
		if now.Sub(notes[p.Key()].At) < programmeEvery || hidden[p.Key()] {
			continue
		}
		wg.Add(1)
		go func(p programmes.Programme) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			status, _, body, err := c.GetText(ctx, p.URL)
			mu.Lock()
			defer mu.Unlock()
			if ctx.Err() != nil {
				return
			}
			n := notes[p.Key()]
			n.At, n.Err = now, ""
			said := programmes.Notice(body)
			switch {
			case err != nil || status >= 400:
				n.Err = "the page did not open"
				failed++
				if err != nil { // no answer at all, perhaps no internet: try again in a few hours
					n.At = now.Add(6*time.Hour - programmeEvery)
				}
			case len(said) == 0: // drawn by JavaScript, or a page with nothing about applying
			case len(n.First) == 0:
				n.First = said
				read++
			default:
				read++
				if line := programmes.Changed(n.First, said); line != "" {
					if n.Changed == "" {
						changed++
					}
					n.Changed = clipRunes(line, 180)
				}
			}
			notes[p.Key()] = n
		}(p)
	}
	wg.Wait()
	b, _ := json.Marshal(notes)
	a.DB.SetKV("programme:pages", string(b))
	return read, changed, failed
}
