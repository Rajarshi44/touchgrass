package app

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/eligible"
	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/programmes"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Home is what the first page shows: what waits for the user, what is new for them, and
// what closes soon. Nothing on it is there to be admired.
type Home struct {
	Name      string         `json:"name"`
	Since     string         `json:"since,omitempty"`     // the visit before this one
	New       int            `json:"new"`                 // jobs found since then that fit
	Unseen    int            `json:"unseen"`              // jobs not decided on, in all
	RuledOut  int            `json:"ruled_out"`           // left out: the posting's own rules exclude the user
	Hidden    int            `json:"hidden"`              // left out: signs of a fake, or turned down before
	LastScan  string         `json:"last_scan,omitempty"` // empty = never
	Needs     []Need         `json:"needs"`
	MoreNeeds int            `json:"more_needs"`
	Picks     []Ranked       `json:"picks"`
	Closing   []Closing      `json:"closing"`
	Counts    map[string]int `json:"counts"`
	Setup     []string       `json:"setup"` // cv, about, ai: what is still missing
	Rest      string         `json:"rest,omitempty"`
}

// Need is one thing that waits for the user.
type Need struct {
	Kind  string          `json:"kind"`          // reply, answer, application, interview, followup, deadline, offer, page
	Key   string          `json:"key,omitempty"` // of an answer, to say it was seen
	Text  string          `json:"text"`
	Note  string          `json:"note,omitempty"`
	JobID string          `json:"job_id,omitempty"`
	URL   string          `json:"url,omitempty"`
	Mail  *MailSuggestion `json:"mail,omitempty"`
}

// Closing is a job or programme with a last day to apply.
type Closing struct {
	Name  string `json:"name"`
	Org   string `json:"org"`
	Place string `json:"place"`
	Date  string `json:"date"`
	Days  int    `json:"days"`
	JobID string `json:"job_id,omitempty"`
	URL   string `json:"url,omitempty"`
	Saved bool   `json:"saved,omitempty"`
}

const (
	visitGap  = 3 * time.Hour // away this long = a new visit
	picksShow = 8
	needsShow = 5
)

// visit returns when the user was last here before this visit.
func (a *App) visit() time.Time {
	now := a.Now()
	last, _ := time.Parse(time.RFC3339, a.DB.KV("home:last"))
	prev, _ := time.Parse(time.RFC3339, a.DB.KV("home:prev"))
	if !last.IsZero() && now.Sub(last) > visitGap {
		prev = last
		a.DB.SetKV("home:prev", prev.UTC().Format(time.RFC3339))
	}
	a.DB.SetKV("home:last", now.UTC().Format(time.RFC3339))
	return prev
}

// shown counts on how many days a job was put on the home page, so that one the user
// keeps passing over makes room for others.
type shown struct {
	Days int    `json:"n"`
	Last string `json:"d"`
}

// Home gathers the first page. skip leaves out jobs already on it, for "show others".
func (a *App) Home(skip []string) (Home, error) {
	now := a.Now()
	s := a.Settings()
	h := Home{Name: firstName(s.Candidate.Name), Needs: []Need{}, Picks: []Ranked{}, Closing: []Closing{}, Setup: []string{}}
	since := a.visit()
	if !since.IsZero() {
		h.Since = since.Format(time.RFC3339)
	}
	if last := a.DB.LastScan(); !last.IsZero() {
		h.LastScan = last.Format(time.RFC3339)
	}
	h.Counts, _ = a.DB.Counts()
	if !a.HasCV() {
		h.Setup = append(h.Setup, "cv")
	}
	if strings.TrimSpace(s.Candidate.Location) == "" {
		h.Setup = append(h.Setup, "about")
	}
	if s.Candidate.GraduationDate == "" && slices.Contains(s.Search.Levels, "intern") {
		h.Setup = append(h.Setup, "student") // many internships are for students graduating in certain years
	}
	if _, err := a.Engine(); err != nil {
		h.Setup = append(h.Setup, "ai")
	}
	if wb, err := a.Wellbeing(); err == nil && len(wb.Nudges) > 0 {
		h.Rest = wb.Nudges[0]
	}

	page, err := a.Jobs(JobQuery{Statuses: []string{store.StatusNew, store.StatusEvaluated}, Limit: 1 << 30})
	if err != nil {
		return h, err
	}
	h.Unseen, h.Hidden = page.Total, page.Hidden
	for _, x := range page.Jobs {
		if x.Fit >= 50 && !since.IsZero() && x.Job.FirstSeen.After(since) {
			h.New++
		}
	}
	h.Picks, h.RuledOut = a.picks(page.Jobs, skip)
	h.Needs = a.Needs()
	if n := len(h.Needs); n > needsShow {
		h.Needs, h.MoreNeeds = h.Needs[:needsShow], n-needsShow
	}
	h.Closing = a.closing(page.Jobs, now)
	return h, nil
}

func firstName(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// picks takes the best jobs, one per company and not all from one country, after the
// postings' own rules had their say.
func (a *App) picks(ranked []Ranked, skip []string) ([]Ranked, int) {
	seen := map[string]shown{}
	json.Unmarshal([]byte(a.DB.KV("home:shown")), &seen)
	today := a.Now().Format("2006-01-02")
	asked := map[string]bool{}
	for _, id := range skip {
		asked[id] = true
	}
	order := append([]Ranked(nil), ranked...)
	compared := 0
	for _, x := range order {
		if x.Compared {
			compared++
		}
	}
	worth := func(x Ranked) int {
		d := seen[x.Job.ID]
		n := d.Days
		if d.Last == today {
			n-- // today's page stays as it was when it is opened again
		}
		w := x.Fit - 7*min(4, max(0, n))
		if !x.Compared && compared > 0 {
			w -= 10 // a job known to fit goes before one that only might
		} else if x.Compared && x.Job.Score == nil && x.Job.Match != nil && *x.Job.Match < 30 {
			w -= 10 // it names the tech, and little of it is on the CV
		}
		return w
	}
	sort.SliceStable(order, func(i, k int) bool { return worth(order[i]) > worth(order[k]) })
	out := []Ranked{}
	companies, countries := map[string]bool{}, map[string]int{}
	ruledOut := 0
	for _, x := range order {
		if len(out) == picksShow || worth(x) < 25 {
			break
		}
		k := store.CompanyKey(x.Job.Company)
		if asked[x.Job.ID] || companies[k] || countries[x.Country] >= picksShow/2 {
			continue
		}
		if strings.Count(x.Job.Company, "_") > 1 { // an advertising tag, "CH_Prog_Partner_CPC", not an employer
			continue
		}
		full, err := a.DB.Get(x.Job.ID) // the list has no descriptions; the rules need one
		if err != nil {
			continue
		}
		rules := a.Eligibility(full)
		if eligible.Blocked(rules) {
			ruledOut++
			continue
		}
		for _, f := range rules {
			x.Why = append(x.Why, Reason{Text: f.Why, Tone: "warn"})
		}
		companies[k] = true
		countries[x.Country]++
		out = append(out, x)
	}
	for _, x := range out {
		if d := seen[x.Job.ID]; d.Last != today {
			seen[x.Job.ID] = shown{d.Days + 1, today}
		}
	}
	for id, d := range seen { // forget what was last shown over a month ago
		if t, err := time.Parse("2006-01-02", d.Last); err != nil || a.Now().Sub(t) > 30*24*time.Hour {
			delete(seen, id)
		}
	}
	if b, err := json.Marshal(seen); err == nil {
		a.DB.SetKV("home:shown", string(b))
	}
	return out, ruledOut
}

// Needs lists what waits for the user, most pressing first.
func (a *App) Needs() []Need {
	out := []Need{}
	for _, m := range a.PendingMail() {
		m := m
		out = append(out, Need{Kind: "reply", JobID: m.JobID, Mail: &m, Text: m.Company + " wrote: " + mailMeaning(m.Kind), Note: m.Subject})
	}
	for _, r := range a.Replies() {
		if r.New && (r.Kind != "application" || toAnswer(r.What)) {
			out = append(out, Need{Kind: "answer", Key: r.Key, JobID: r.JobID, Text: r.Line(), Note: firstNonEmpty(r.Text, r.Subject)})
		}
	}
	for _, x := range a.WaitingApplications("") {
		text := map[string]string{"ready": "is filled in and ready for you to send", "needs_you": "has questions only you can answer",
			"sign_in": "wants you to sign in", "captcha": "has a check only you can pass", "in_browser": "is open in the browser for you to finish", "unconfirmed": "was sent, but the site never confirmed it: did it arrive?"}[x.State]
		out = append(out, Need{Kind: "application", JobID: x.JobID, Text: "Your application to " + x.Company + " " + text, Note: x.Title})
	}
	saved, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusShortlisted, store.StatusEvaluated}, OpenOnly: true, Light: true})
	for _, j := range saved {
		if j.Status == store.StatusEvaluated && deref(j.Score) < 3.5 {
			continue
		}
		if d, ok := daysTo(until(j.Flags), a.Now()); ok && d <= 14 {
			out = append(out, Need{Kind: "deadline", JobID: j.ID, Text: fmt.Sprintf("%s closes %s", j.Title, inDays(d)), Note: j.Company})
		}
	}
	for _, e := range a.Calendar() {
		d, ok := daysTo(e.At.In(a.Now().Location()).Format("2006-01-02"), a.Now())
		if e.Kind == "offer" && ok && d <= 14 {
			out = append(out, Need{Kind: "offer", JobID: e.JobID, Text: fmt.Sprintf("%s, %s", e.Title, inDays(d)), Note: e.Note})
		}
		if e.Kind == "interview" && ok && d <= 7 && a.Now().Before(e.At) {
			out = append(out, Need{Kind: "interview", JobID: e.JobID, Text: fmt.Sprintf("%s %s at %s", e.Title, inDays(d), e.At.In(a.Now().Location()).Format("15:04")), Note: e.Note})
		}
	}
	for _, f := range a.Followups() {
		kind := "followup"
		switch f.Kind {
		case "thankyou", "interviewdate":
			kind = "interview"
		case "outreach":
			kind = "outreach"
		}
		out = append(out, Need{Kind: kind, JobID: f.JobID, Text: strings.TrimSuffix(f.Text, "."), Note: f.Job.Title})
	}
	slices.SortStableFunc(out, func(x, y Need) int { return x.press() - y.press() })
	return out
}

// press puts what cannot wait first: an offer, then a talk or a paper they ask for.
func (n Need) press() int {
	kind := ""
	if n.Mail != nil {
		kind = n.Mail.Kind
	}
	switch {
	case kind == inbox.KindOffer || n.Kind == "offer":
		return 0
	case kind == inbox.KindInterview || kind == inbox.KindAssessment || n.Kind == "interview":
		return 1
	case n.Kind == "answer":
		return 2
	case n.Kind == "application" || n.Kind == "deadline":
		return 3
	case kind == inbox.KindRejection:
		return 4
	case n.Kind == "reply":
		return 6
	}
	return 5
}

func mailMeaning(kind string) string {
	switch kind {
	case inbox.KindInterview:
		return "it looks like an interview invite"
	case inbox.KindAssessment:
		return "it looks like a test to take"
	case inbox.KindOffer:
		return "it looks like an offer"
	case inbox.KindRejection:
		return "it looks like a no"
	case inbox.KindReceived:
		return "they have your application"
	}
	return "it looks like news about your application"
}

func daysTo(date string, now time.Time) (int, bool) {
	t, err := time.ParseInLocation("2006-01-02", date, now.Location())
	if err != nil {
		return 0, false
	}
	y, m, d := now.Date()
	n := int(math.Round(t.Sub(time.Date(y, m, d, 0, 0, 0, 0, now.Location())).Hours() / 24))
	return n, n >= 0
}

func inDays(n int) string {
	switch n {
	case 0:
		return "today"
	case 1:
		return "tomorrow"
	}
	return fmt.Sprintf("in %d days", n)
}

// onlyCitizens finds programmes that open with "US citizens …": nobody else can apply.
var onlyCitizens = regexp.MustCompile(`^(US|Canadian|Indian) citizens`)

// closing lists programmes and fitting jobs whose last day to apply is near.
func (a *App) closing(ranked []Ranked, now time.Time) []Closing {
	out := []Closing{}
	home, set := a.ranker(), a.Settings()
	// Programmes are for students and people just starting; one the user follows always counts.
	studying := set.Candidate.GraduationDate >= now.Format("2006-01")
	early := studying || set.Candidate.YearsExperience < 3 && (set.Candidate.GraduationDate != "" || len(set.Search.Levels) == 0 || slices.Contains(set.Search.Levels, "intern") || slices.Contains(set.Search.Levels, "entry"))
	for _, p := range a.Programmes() {
		if (!early || !p.Fits) && p.JobID == "" || p.State != programmes.Open || p.Stage != "" && p.Stage != store.StatusShortlisted {
			continue
		}
		if m := onlyCitizens.FindStringSubmatch(p.Who); m != nil && !home.mayWork(map[string]string{"US": "us", "Canadian": "ca", "Indian": "in"}[m[1]]) {
			continue
		}
		if d, ok := daysTo(p.Closes, now); ok && d <= 60 {
			out = append(out, Closing{Name: p.Name, Org: p.Org, Place: p.Place, Date: p.Closes, Days: d, URL: p.URL, JobID: p.JobID, Saved: p.JobID != ""})
		}
	}
	// Few sources state a deadline, and Sweden's public service always does: without a limit
	// it would fill this list for everyone who searches everywhere.
	companies, countries := map[string]bool{}, map[string]int{}
	for _, x := range ranked { // best fit first
		if !home.mayWork(x.Country) && countries[x.Country] == 2 {
			continue
		}
		d, ok := daysTo(x.Until, now)
		k := store.CompanyKey(x.Job.Company)
		if !ok || d > 30 || x.Fit < 50 || companies[k] {
			continue
		}
		companies[k] = true
		countries[x.Country]++
		out = append(out, Closing{Name: x.Job.Title, Org: x.Job.Company, Place: places.Title(x.Country), Date: x.Until, Days: d, JobID: x.Job.ID})
	}
	sort.SliceStable(out, func(i, k int) bool { return out[i].Days < out[k].Days })
	return out[:min(6, len(out))]
}
