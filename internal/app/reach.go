package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ground"
	"github.com/Rajarshi44/touchgrass/internal/match"
	"github.com/Rajarshi44/touchgrass/internal/reach"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Reach is who to write to about a job, what they published, and the drafts so far.
type Reach struct {
	Done     bool            `json:"done"` // the company's pages have been read
	Company  string          `json:"company"`
	Site     string          `json:"site,omitempty"`
	SiteSure bool            `json:"site_sure"`
	At       time.Time       `json:"at"`
	People   []reach.Person  `json:"people"`   // best first for a cold message
	Referral []string        `json:"referral"` // ids, best first for a referral
	Inboxes  []reach.Inbox   `json:"inboxes"`
	Pages    []reach.Page    `json:"pages"` // without their text
	Notes    []string        `json:"notes"`
	Drafts   []reach.Draft   `json:"drafts"`
	Searches []ReachSearch   `json:"searches"`
	research *reach.Research // nil until Done
}

// ReachSearch is a people search the user opens themselves: touchgrass never reads LinkedIn profiles.
type ReachSearch struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

const (
	reachPeople = 20
	reachNudge  = 7               // days before one follow-up is suggested
	draftedKey  = "reach-drafted" // KV: ids of the jobs with messages to people
)

var (
	reachMu      sync.Mutex // guards read-change-write of the saved research and drafts
	reachFetcher = reach.NewFetcher
)

type savedReach struct {
	reach.Research
	Own map[string][]reach.Page `json:"own,omitempty"` // by person: what they publish themselves
}

func reachKey(company string) string { return "reach:" + reach.Key(company) }

func (a *App) loadReach(company string) (savedReach, bool) {
	var r savedReach
	ok := json.Unmarshal([]byte(a.DB.KV(reachKey(company))), &r) == nil
	return r, ok
}

func (a *App) saveReach(company string, r savedReach) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return a.DB.SetKV(reachKey(company), string(b))
}

func (a *App) drafts(jobID string) []reach.Draft {
	out := []reach.Draft{}
	json.Unmarshal([]byte(a.DB.KV("reachdrafts:"+jobID)), &out)
	return out
}

func (a *App) saveDrafts(jobID string, ds []reach.Draft) error {
	b, err := json.Marshal(ds)
	if err != nil {
		return err
	}
	return a.DB.SetKV("reachdrafts:"+jobID, string(b))
}

// Reach returns what is known so far about who to write to. It reads nothing from the web.
func (a *App) Reach(id string) (Reach, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return Reach{}, err
	}
	out := Reach{Company: j.Company, Referral: []string{}, Inboxes: []reach.Inbox{}, Pages: []reach.Page{}, Notes: []string{}, Drafts: a.drafts(j.ID), Searches: a.reachSearches(j)}
	saved, ok := a.loadReach(j.Company)
	r := saved.Research
	r.Company = j.Company
	if ok {
		out.Done, out.Site, out.SiteSure, out.At = !r.At.IsZero(), r.Site, r.SiteSure, r.At
		out.Inboxes, out.Notes = append(out.Inboxes, r.Inboxes...), append(out.Notes, r.Notes...)
		for _, p := range r.Pages {
			p.Text = ""
			out.Pages = append(out.Pages, p)
		}
		out.research = &saved.Research
	}
	for _, c := range a.Referrals(j.Company) {
		x := reach.Person{Name: c.Name, Role: c.Position, LinkedIn: c.URL, Known: true}
		r.Add(x)
	}
	cold, ref := reach.Order(r.People, j.Title, false), reach.Order(r.People, j.Title, true)
	keep := map[string]bool{}
	for _, xs := range [][]reach.Person{cold, ref} {
		for i := 0; i < len(xs) && i < reachPeople; i++ {
			keep[xs[i].ID] = true
		}
	}
	for _, d := range out.Drafts {
		keep[d.Person] = true
	}
	out.People = []reach.Person{}
	for _, x := range cold {
		if keep[x.ID] {
			out.People = append(out.People, x)
		}
	}
	for _, x := range ref {
		if keep[x.ID] {
			out.Referral = append(out.Referral, x.ID)
		}
	}
	return out, nil
}

var schoolRe = regexp.MustCompile(`\b(?:[A-Z][\w.&'’]*\s+(?:(?:of|for|and)\s+)?){0,6}(?:University|Institute|College|School|Universität|Université|Universidad)\b(?:\s+(?:of|for)(?:\s+[A-Z][\w&]*)+)?`)

// school is where the user studied: from the settings, else from the CV.
func (a *App) school(cv string) string {
	if s := strings.TrimSpace(a.Settings().Apply.School); s != "" {
		return s
	}
	return strings.TrimSpace(schoolRe.FindString(cv))
}

func (a *App) reachFetch() *reach.Fetcher {
	f := reachFetcher()
	f.NoSearch, f.ExaKey = a.Settings().Search.NoPeopleSearch, a.Key("EXA_API_KEY")
	return f
}

func (a *App) reachSearches(j store.Job) []ReachSearch {
	link := func(words string) string {
		return "https://www.linkedin.com/search/results/people/?keywords=" + url.QueryEscape(words)
	}
	out := []ReachSearch{{"Recruiters at " + j.Company, link(j.Company + " recruiter")}}
	if w := reach.Field(j.Title); w != "" {
		out = append(out, ReachSearch{strings.ToUpper(w[:1]) + w[1:] + " people at " + j.Company, link(j.Company + " " + w)})
	}
	if text, err := a.CV(); err == nil {
		if s := a.school(text); s != "" {
			out = append(out, ReachSearch{"People from " + s + " at " + j.Company, link(j.Company + " " + s)})
		}
	}
	return out
}

// FindPeople reads the company's own site and blog and remembers the people it names.
func (a *App) FindPeople(ctx context.Context, id, site string, progress func(string)) (Reach, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return Reach{}, err
	}
	if full, err := a.EnsureDescription(ctx, j); err == nil {
		j = full
	}
	q := reach.Query{Company: j.Company, Title: j.Title, Place: j.Location, Posting: j.Description, Site: strings.TrimSpace(site), Hunter: a.Key("HUNTER_API_KEY"), Progress: progress}
	for _, l := range []string{j.ApplyURL, j.URL} {
		if strings.HasPrefix(l, "http") && !slices.Contains(q.Links, l) {
			q.Links = append(q.Links, l)
		}
	}
	if text, err := a.CV(); err == nil {
		q.Terms, q.School = match.Terms(text), a.school(text)
	}
	r, err := a.reachFetch().Find(ctx, q)
	if had, _ := a.loadReach(j.Company); err != nil && q.Site == "" && len(had.People) > 0 {
		return Reach{}, errors.New("neither their website nor the web search answered, so the people you had are kept. Try again in an hour or two")
	}
	if err != nil {
		return Reach{}, err
	}
	reachMu.Lock()
	old, _ := a.loadReach(j.Company)
	if r.NoAnswer && q.Site == "" && r.Domain == "" {
		r.Site, r.Domain, r.SiteSure = old.Site, old.Domain, old.SiteSure
	}
	written := map[string]bool{}
	for _, d := range a.drafts(j.ID) {
		written[d.Person] = true
	}
	for _, x := range old.People { // people added by hand or written to stay, and all when the search was down
		if x.Added || written[x.ID] || r.Partial && x.GitHub != "" || r.NoAnswer && q.Site == "" {
			r.Add(x)
		}
	}
	err = a.saveReach(j.Company, savedReach{Research: r})
	reachMu.Unlock()
	if err != nil {
		return Reach{}, err
	}
	return a.Reach(j.ID)
}

// AddPerson adds someone the user found themselves, with what they know about them.
func (a *App) AddPerson(id string, x reach.Person, link string) (Reach, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return Reach{}, err
	}
	x.Name = strings.Join(strings.Fields(x.Name), " ")
	if x.Name == "" {
		return Reach{}, errors.New("give the person's name")
	}
	if x.Email = strings.TrimSpace(x.Email); x.Email != "" {
		if !reach.IsEmail(x.Email) {
			return Reach{}, fmt.Errorf("%q is not an email address", x.Email)
		}
		x.EmailFrom = "you"
	}
	if link = strings.TrimSpace(link); link != "" {
		if !strings.Contains(link, "://") {
			link = "https://" + link
		}
		if !x.Link(link) {
			return Reach{}, errors.New("that link is not a profile or a personal site")
		}
	}
	x.Added = true
	reachMu.Lock()
	defer reachMu.Unlock()
	r, _ := a.loadReach(j.Company)
	r.Company = j.Company
	r.Add(x)
	if err := a.saveReach(j.Company, r); err != nil {
		return Reach{}, err
	}
	return a.Reach(j.ID)
}

// person finds somebody on the job's list by id or name.
func (a *App) person(id, person string) (store.Job, reach.Person, error) {
	v, err := a.Reach(id)
	if err != nil {
		return store.Job{}, reach.Person{}, err
	}
	j, err := a.DB.Get(id)
	if err != nil {
		return j, reach.Person{}, err
	}
	at := slices.IndexFunc(v.People, func(x reach.Person) bool { return x.ID == person || strings.EqualFold(x.Name, person) })
	if at < 0 {
		return j, reach.Person{}, fmt.Errorf("nobody called %q is listed at %s: find or add them first", person, j.Company)
	}
	return j, v.People[at], nil
}

func (a *App) putPerson(company string, x reach.Person) error {
	reachMu.Lock()
	defer reachMu.Unlock()
	saved, _ := a.loadReach(company)
	saved.Company = company
	saved.Put(x)
	return a.saveReach(company, saved)
}

// LookContact looks for a way to write to one person that they made public themselves.
func (a *App) LookContact(ctx context.Context, id, person string) (Reach, error) {
	j, x, err := a.person(id, person)
	if err != nil {
		return Reach{}, err
	}
	saved, _ := a.loadReach(j.Company)
	found := a.reachFetch().FindContact(ctx, &x, j.Company, saved.Domain)
	if err := a.putPerson(j.Company, x); err != nil {
		return Reach{}, err
	}
	if found != nil && x.Email == "" {
		return Reach{}, found
	}
	return a.Reach(id)
}

// PasteContact keeps what the user copied from somebody's "Contact info" on LinkedIn. When it
// names a website and no address, that website is read for one.
func (a *App) PasteContact(ctx context.Context, id, person, text string) (Reach, error) {
	j, x, err := a.person(id, person)
	if err != nil {
		return Reach{}, err
	}
	if !x.Paste(text) {
		return Reach{}, errors.New("there is no email address or website in that text")
	}
	if x.Email == "" && x.Site != "" {
		a.reachFetch().ReadSite(ctx, &x)
	}
	if err := a.putPerson(j.Company, x); err != nil {
		return Reach{}, err
	}
	return a.Reach(id)
}

// reachBrief gathers what a message to one person may use, reading their own pages once.
func (a *App) reachBrief(ctx context.Context, id, person, kind, note string, progress func(string)) (store.Job, reach.Brief, error) {
	if progress == nil {
		progress = func(string) {}
	}
	if kind != reach.Cold && kind != reach.Referral {
		return store.Job{}, reach.Brief{}, fmt.Errorf("unknown message %q: use %s or %s", kind, reach.Cold, reach.Referral)
	}
	j, err := a.DB.Get(id)
	if err != nil {
		return j, reach.Brief{}, err
	}
	if full, err := a.EnsureDescription(ctx, j); err == nil {
		j = full
	}
	text, err := a.CV()
	if err != nil {
		return j, reach.Brief{}, err
	}
	v, err := a.Reach(j.ID)
	if err != nil {
		return j, reach.Brief{}, err
	}
	if !v.Done {
		// Without their pages the message can only use the posting, and the check will say so.
		if got, err := a.FindPeople(ctx, j.ID, "", progress); err == nil {
			v = got
		} else if !errors.Is(err, reach.ErrNoSite) {
			return j, reach.Brief{}, err
		}
	}
	at := slices.IndexFunc(v.People, func(x reach.Person) bool { return x.ID == person || strings.EqualFold(x.Name, person) })
	if at < 0 {
		return j, reach.Brief{}, fmt.Errorf("nobody called %q is listed at %s: find or add them first", person, j.Company)
	}
	x := v.People[at]
	saved, _ := a.loadReach(j.Company)
	own, read := saved.Own[x.ID]
	if !read {
		f := a.reachFetch()
		if x.Email == "" && !x.Looked {
			progress("Looking for a way to write to " + x.Name)
			f.FindContact(ctx, &x, j.Company, saved.Domain)
		}
		progress("Reading what " + x.Name + " publishes")
		own = f.ReadPerson(ctx, &x, j.Company, saved.Domain)
		reachMu.Lock()
		saved, _ = a.loadReach(j.Company)
		saved.Company = j.Company
		if saved.Own == nil {
			saved.Own = map[string][]reach.Page{}
		}
		saved.Own[x.ID] = own
		saved.Put(x)
		err := a.saveReach(j.Company, saved)
		reachMu.Unlock()
		if err != nil {
			return j, reach.Brief{}, err
		}
	}
	s := a.Settings()
	mine := ""
	if !s.Writing.Reword && ground.Vouched(text) {
		mine = a.sayings() + a.quotes(j, "outreach")
	}
	return j, reach.Brief{Own: mine, Kind: kind, Company: j.Company, Title: j.Title, Posting: j.Description, Me: s.Candidate.Name, Links: s.Candidate.Links,
		CV: text, Style: s.Writing.Messages, Avoid: s.Writing.Avoid, Language: s.AI.Language, Note: note, To: x, Pages: reach.Sources(saved.Research, own, x)}, nil
}

// ReachPrompt returns the instructions and material for a message, for an AI outside touchgrass.
func (a *App) ReachPrompt(ctx context.Context, id, person, kind, note string) (system, user string, err error) {
	_, b, err := a.reachBrief(ctx, id, person, kind, note, nil)
	if err != nil {
		return "", "", err
	}
	system, user = reach.Prompt(b)
	return system, user, nil
}

// DraftReach writes a message to one person with the connected AI and checks it against the
// pages it is based on, with one retry. It is only ever a draft: touchgrass does not send it.
func (a *App) DraftReach(ctx context.Context, id, person, kind, note string, progress func(string)) (reach.Draft, error) {
	if _, err := a.Engine(); err != nil {
		return reach.Draft{}, err
	}
	j, b, err := a.reachBrief(ctx, id, person, kind, note, progress)
	if err != nil {
		return reach.Draft{}, err
	}
	if progress != nil {
		progress("Writing")
	}
	sys, user := reach.Prompt(b)
	text, err := a.chat(ctx, "write:"+kind+"-message", sys, user, 4000, j.ID)
	if err != nil {
		return reach.Draft{}, err
	}
	d, err := reach.Parse(text, b)
	if err == nil {
		if _, left := a.ownReach(j, b, d); len(left) > 0 {
			d.Problems = append(d.Problems, "These sentences about the candidate are not from the list, so they will be deleted: “"+strings.Join(left, "” “")+"”")
		}
	}
	if err != nil || len(d.Problems) > 0 {
		if progress != nil {
			progress("Fixing what did not check out")
		}
		again := "\n\nYour previous answer was not the JSON object asked for. Answer with that object only."
		if err == nil {
			again = reach.Retry(d)
		}
		text2, cerr := a.chat(ctx, "write:"+kind+"-message", sys, user+again, 4000, j.ID)
		if cerr == nil {
			if d2, err2 := reach.Parse(text2, b); err2 == nil && (err != nil || len(d2.Problems) <= len(d.Problems)) {
				d, err = d2, nil
			}
		}
	}
	if err != nil {
		return d, err
	}
	d, _ = a.ownReach(j, b, d)
	return d, a.keepDraft(j.ID, d)
}

// ownReach leaves in a message only what the user said about themselves, in their words. What it
// says about the reader and the company is held against their pages by reach.Check.
func (a *App) ownReach(j store.Job, b reach.Brief, d reach.Draft) (reach.Draft, []string) {
	if b.Own == "" {
		return d, nil
	}
	if !ground.Vouched(d.Email + " " + d.LinkedIn) {
		reach.Check(&d, b)
		d.Problems = append(d.Problems, "touchgrass can prove a message sentence by sentence only in English. Read every sentence of this one: is it true?")
		return d, nil
	}
	x := a.around(j, "reach")
	x.To, x.Only, x.Read, x.Loose, x.Blanks = b.To.Name, b.Note, true, true, true
	for _, p := range b.Pages {
		x.Theirs += "\n" + p.Title + "\n" + p.Text
	}
	o := a.own()
	d.LeftOut = nil
	keep := func(s string) string {
		out, left := o.Text(s, x)
		d.LeftOut = append(d.LeftOut, left...)
		return out
	}
	d.Email, d.LinkedIn, d.FollowUp = keep(d.Email), keep(d.LinkedIn), keep(d.FollowUp)
	best := a.bestLines(o, j, 3)
	if !a.speaksOfMe(o, d.Email) && len(best) > 0 && d.Email != "" { // it says nothing of the user any more
		ps := strings.Split(d.Email, "\n\n")
		ps = slices.Insert(ps, min(len(ps), 2), best[0].Say+".")
		d.Email = strings.Join(ps, "\n\n")
	}
	if d.Blurb = ""; b.Kind == reach.Referral && len(best) > 0 {
		d.Blurb = b.Me + ", for the " + b.Title + " role. From the CV:"
		for _, f := range best {
			d.Blurb += "\n- " + f.Line
		}
	}
	reach.Check(&d, b)
	return d, d.LeftOut
}

// SaveReach checks and keeps a message another AI wrote from ReachPrompt.
func (a *App) SaveReach(ctx context.Context, id, person, kind, note, answer string) (reach.Draft, error) {
	j, b, err := a.reachBrief(ctx, id, person, kind, note, nil)
	if err != nil {
		return reach.Draft{}, err
	}
	d, err := reach.Parse(answer, b)
	if err != nil {
		return d, err
	}
	d, _ = a.ownReach(j, b, d)
	return d, a.keepDraft(j.ID, d)
}

func (a *App) keepDraft(jobID string, d reach.Draft) error {
	d.At = a.Now()
	reachMu.Lock()
	defer reachMu.Unlock()
	ds := a.drafts(jobID)
	if i := slices.IndexFunc(ds, func(x reach.Draft) bool { return x.Person == d.Person && x.Kind == d.Kind }); i >= 0 {
		d.KeepState(ds[i])
		ds[i] = d
	} else {
		ds = append([]reach.Draft{d}, ds...)
	}
	var ids []string
	json.Unmarshal([]byte(a.DB.KV(draftedKey)), &ids)
	if !slices.Contains(ids, jobID) {
		b, _ := json.Marshal(append(ids, jobID))
		a.DB.SetKV(draftedKey, string(b))
	}
	return a.saveDrafts(jobID, ds)
}

// ReachEdit changes a draft: the user's own wording, or what happened to it.
type ReachEdit struct {
	Person   string  `json:"person"`
	Kind     string  `json:"kind"`
	Subject  *string `json:"subject,omitempty"`
	Email    *string `json:"email,omitempty"`
	LinkedIn *string `json:"linkedin,omitempty"`
	FollowUp *string `json:"follow_up,omitempty"`
	State    string  `json:"state,omitempty"` // sent, unsent, again, replied, drop
}

// EditReach saves the user's changes to a draft and checks it again.
func (a *App) EditReach(ctx context.Context, id string, in ReachEdit) (reach.Draft, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return reach.Draft{}, err
	}
	reachMu.Lock()
	ds := a.drafts(j.ID)
	at := slices.IndexFunc(ds, func(d reach.Draft) bool { return d.Person == in.Person && d.Kind == in.Kind })
	reachMu.Unlock()
	if at < 0 {
		return reach.Draft{}, errors.New("there is no such draft")
	}
	d := ds[at]
	changed := false
	for _, f := range []struct{ to, from *string }{{&d.Subject, in.Subject}, {&d.Email, in.Email}, {&d.LinkedIn, in.LinkedIn}, {&d.FollowUp, in.FollowUp}} {
		if f.from != nil && *f.from != *f.to {
			*f.to, changed = strings.TrimSpace(*f.from), true
		}
	}
	if changed {
		if _, b, err := a.reachBrief(ctx, j.ID, d.Person, d.Kind, "", nil); err == nil {
			d.LeftOut = nil
			reach.Check(&d, b)
		}
	}
	now := a.Now().Format(time.RFC3339)
	switch in.State {
	case "":
	case "sent":
		d.SentAt = now
	case "unsent":
		ids := d.SentIDs // so that the next look at the mailbox does not mark it again
		d.KeepState(reach.Draft{})
		d.SentIDs = ids
	case "again":
		d.AgainAt = now
	case "replied":
		d.Replied = true
	case "drop":
	default:
		return d, fmt.Errorf("unknown state %q", in.State)
	}
	reachMu.Lock()
	defer reachMu.Unlock()
	ds = a.drafts(j.ID)
	at = slices.IndexFunc(ds, func(x reach.Draft) bool { return x.Person == in.Person && x.Kind == in.Kind })
	if at < 0 {
		return d, errors.New("there is no such draft")
	}
	if in.State == "drop" {
		ds = slices.Delete(ds, at, at+1)
	} else {
		ds[at] = d
	}
	return d, a.saveDrafts(j.ID, ds)
}

// reachFollowups lists messages sent a week ago or more with no answer: each gets one reminder.
func (a *App) reachFollowups() []Action {
	var ids []string
	json.Unmarshal([]byte(a.DB.KV(draftedKey)), &ids)
	var out []Action
	for _, id := range ids {
		j, err := a.DB.Get(id)
		if err != nil || !j.Open || j.Status == store.StatusRejected || j.Status == store.StatusWithdrawn {
			continue
		}
		for _, d := range a.drafts(id) {
			t, err := time.Parse(time.RFC3339, d.SentAt)
			if err != nil || d.AgainAt != "" || d.Replied || d.Bounced != "" {
				continue
			}
			if days := int(a.Now().Sub(t).Hours() / 24); days >= reachNudge {
				out = append(out, Action{Kind: "outreach", JobID: id, Job: &j, Text: fmt.Sprintf("You wrote to %s at %s %d days ago. One short follow-up is fine; after that, leave it.", d.Name, j.Company, days)})
			}
		}
	}
	return out
}
