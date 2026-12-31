package app

import (
	"context"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/programmes"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func homeApp(t *testing.T) (*App, time.Time) {
	t.Helper()
	a := newApp(t, "http://127.0.0.1:1")
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	a.Now = func() time.Time { return now }
	s := a.Settings()
	s.Candidate.Location, s.Search.Levels = "Lagos, Nigeria", []string{"intern", "entry"}
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	programmes.Test = []programmes.Programme{}
	t.Cleanup(func() { programmes.Test = nil })
	return a, now
}

func put(t *testing.T, a *App, company, title, place, level string, match int, more ...func(*store.Job)) store.Job {
	t.Helper()
	j := store.Job{Source: "greenhouse", Company: company, Title: title, Location: place, Level: level, Match: &match, Status: store.StatusNew,
		URL: "https://example.com/" + strings.ReplaceAll(strings.ToLower(company+"/"+title), " ", "-")}
	for _, f := range more {
		f(&j)
	}
	got, _, err := a.DB.InsertManual(j, a.Now())
	if err != nil {
		t.Fatal(err)
	}
	a.DB.SetMatch(got.ID, &match, "")
	return got
}

func names(xs []Ranked) string {
	var out []string
	for _, x := range xs {
		out = append(out, x.Job.Company)
	}
	return strings.Join(out, " ")
}

func TestHomePicksAreMixed(t *testing.T) {
	a, _ := homeApp(t)
	for _, title := range []string{"Software Engineer Intern", "Backend Engineer Intern", "Data Engineer Intern"} {
		put(t, a, "Acme", title, "Lagos, Nigeria", "intern", 90)
	}
	put(t, a, "Globex", "Software Engineer Intern", "Berlin, Germany", "intern", 80)
	put(t, a, "Initech", "Software Engineer", "Tokyo, Japan", "entry", 70)
	put(t, a, "Hooli", "Software Engineer", "Austin, TX, United States", "mid", 5)
	put(t, a, "CH_Prog_Partner_Mixed_CPC", "Software Engineer Intern", "Zurich, Switzerland", "intern", 95)
	h, err := a.Home(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(h.Picks); !strings.HasPrefix(got, "Acme Globex Initech") || strings.Count(got, "Acme") != 1 {
		t.Errorf("picks: %s", got)
	}
	bare := a.Rank(store.Job{Company: "Bare", Title: "Engineer", Location: "Lagos, Nigeria"})
	for _, x := range append(h.Picks, bare) {
		if len(x.Why) == 0 {
			t.Errorf("%s stands there without a reason", x.Job.Company)
		}
	}
	if strings.Contains(names(h.Picks), "CPC") {
		t.Errorf("an advertising tag was picked as an employer: %s", names(h.Picks))
	}
	if h.Unseen != 6 || h.Since != "" {
		t.Errorf("unseen %d, since %q", h.Unseen, h.Since)
	}
	again, _ := a.Home([]string{h.Picks[0].Job.ID})
	for _, x := range again.Picks {
		if x.Job.ID == h.Picks[0].Job.ID {
			t.Errorf("asked for others, got the same job again: %s", x.Job.Title)
		}
	}
}

func TestHomeKnowsTheLastVisit(t *testing.T) {
	a, now := homeApp(t)
	put(t, a, "Acme", "Software Engineer Intern", "Lagos, Nigeria", "intern", 90)
	a.Home(nil)
	a.Now = func() time.Time { return now.Add(30 * time.Minute) }
	if h, _ := a.Home(nil); h.Since != "" {
		t.Errorf("half an hour later is the same visit, got since %s", h.Since)
	}
	a.Now = func() time.Time { return now.Add(20 * time.Hour) }
	put(t, a, "Globex", "Software Engineer Intern", "Lagos, Nigeria", "intern", 90)
	h, _ := a.Home(nil)
	if h.New != 1 || h.Since == "" {
		t.Errorf("the next day: %d new since %q", h.New, h.Since)
	}
}

func TestPassTeachesAndUndoes(t *testing.T) {
	a, _ := homeApp(t)
	one := put(t, a, "Acme", "Embedded Firmware Engineer Intern", "Lagos, Nigeria", "intern", 80)
	put(t, a, "Acme", "Web Engineer Intern", "Lagos, Nigeria", "intern", 80)
	two := put(t, a, "Globex", "Firmware Engineer Intern", "Lagos, Nigeria", "intern", 80)
	fit := func(id string) int {
		j, _ := a.DB.Get(id)
		return a.Rank(j).Fit
	}
	before := fit(two.ID)
	if _, err := a.Pass(one.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Pass(one.ID, "field"); err != nil { // the reason comes a moment later
		t.Fatal(err)
	}
	if fit(two.ID) >= before {
		t.Errorf("another firmware job should fall: %d, was %d", fit(two.ID), before)
	}
	if _, err := a.UndoPass(one.ID); err != nil {
		t.Fatal(err)
	}
	if j, _ := a.DB.Get(one.ID); fit(two.ID) != before || j.Status != store.StatusNew {
		t.Errorf("undo left fit %d (was %d) and status %s", fit(two.ID), before, j.Status)
	}
	a.Pass(one.ID, "company")
	if page, _ := a.Jobs(JobQuery{Statuses: []string{store.StatusNew}}); names(page.Jobs) != "Globex" || page.Hidden != 1 {
		t.Errorf("after saying no to Acme: %s, %d hidden", names(page.Jobs), page.Hidden)
	}
	if err := a.Unteach("companies", store.CompanyKey("Acme")); err != nil || len(a.Taste().Companies) != 0 {
		t.Errorf("forgetting a company: %v %v", err, a.Taste())
	}
	a.DB.SetStatus(two.ID, store.StatusApplied, "", a.Now())
	if _, err := a.Pass(two.ID, ""); err == nil {
		t.Error("a job already applied to cannot be passed")
	}
}

func TestJobFilters(t *testing.T) {
	a, now := homeApp(t)
	put(t, a, "Acme", "Software Engineer Intern", "Tokyo, Japan", "intern", 80, func(j *store.Job) { j.Flags = "sponsors-visa until:2027-01-10" })
	put(t, a, "Globex", "Software Engineer Intern", "Berlin, Germany", "intern", 80, func(j *store.Job) { j.Flags = "no-visa" })
	put(t, a, "Initech", "Software Engineer", "Lagos, Nigeria", "entry", 60, func(j *store.Job) { at := now.AddDate(0, 0, -20); j.PostedAt = &at })
	put(t, a, "Late", "Software Engineer", "Lagos, Nigeria", "entry", 60, func(j *store.Job) { j.Flags = "until:2026-12-01" })
	open := []string{store.StatusNew}
	for _, c := range []struct {
		what string
		q    JobQuery
		want string
	}{
		{"everything, without the one whose deadline passed", JobQuery{}, "Acme Initech Globex"},
		{"level", JobQuery{Level: "entry"}, "Initech"},
		{"place", JobQuery{Country: "japan"}, "Acme"},
		{"no visa trouble", JobQuery{Visa: true}, "Acme Initech"},
		{"has a deadline", JobQuery{Deadline: true}, "Acme"},
		{"posted this week", JobQuery{Days: 7}, "Acme Globex"},
		{"by company", JobQuery{Sort: "company"}, "Acme Globex Initech"},
		{"second page", JobQuery{Sort: "company", Offset: 1, Limit: 1}, "Globex"},
	} {
		c.q.Statuses = open
		page, err := a.Jobs(c.q)
		if err != nil || names(page.Jobs) != c.want {
			t.Errorf("%s: %q, want %q (%v)", c.what, names(page.Jobs), c.want, err)
		}
	}
	page, _ := a.Jobs(JobQuery{Statuses: open, Country: "japan"})
	if page.Levels["intern"] != 1 || page.Levels["entry"] != 0 || len(page.Countries) != 3 {
		t.Errorf("counts should say what each choice would show: %v %v", page.Levels, page.Countries)
	}
}

func TestTitlesAreComparedWithTheRolesWanted(t *testing.T) {
	a, _ := homeApp(t)
	s := a.Settings()
	s.Search.Roles = []string{"Software Engineer"}
	a.SaveSettings(s)
	r := a.ranker()
	for _, better := range [][2]string{
		{"Software Engineer Intern", "Hardware Engineer Co-op"}, {"SDE Intern", "Mechanical Engineering Internship"},
		{"Backend Developer", "Sales Engineer"}, {"Full-Stack Developer", "Data Analyst"}, {"ソフトウェアエンジニア", "Sales Manager"},
	} {
		if r.role(better[0]) <= r.role(better[1]) {
			t.Errorf("%s (%.1f) should stand above %s (%.1f)", better[0], r.role(better[0]), better[1], r.role(better[1]))
		}
	}
}

func TestVisaHelpIsNotCarriedAcrossBorders(t *testing.T) {
	a, now := homeApp(t)
	say := func(j store.Job) {
		a.DB.SaveOffers([]store.Offer{{Company: store.CompanyKey(j.Company), Name: j.Company, Factor: "visa", Holds: true, Quote: "We sponsor visas", URL: j.URL, Location: j.Location, Seen: now}})
	}
	berlin := put(t, a, "Acme", "Backend Engineer", "Berlin, Germany", "entry", 50)
	say(berlin)
	munich := put(t, a, "Acme", "Data Engineer", "Munich, Germany", "entry", 50)
	austin := put(t, a, "Acme", "Web Engineer", "Austin, TX, United States", "entry", 50)
	for id, want := range map[string]string{berlin.ID: "Helps with the visa", munich.ID: "other postings here offer visa help", austin.ID: "Visa help not stated"} {
		j, _ := a.DB.Get(id)
		why := ""
		for _, w := range a.Rank(j).Why {
			why += w.Text + "; "
		}
		if !strings.Contains(why, want) {
			t.Errorf("%s: %s want %q", j.Location, why, want)
		}
	}
}

func TestProgrammes(t *testing.T) {
	a, now := homeApp(t)
	text := "Applications close on 10 January 2027."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<p>" + text + "</p>")) }))
	defer srv.Close()
	programmes.Test = []programmes.Programme{
		{Name: "Winter Lab", Org: "Acme", URL: srv.URL + "/winter", Country: "jp", Kind: "company", Status: "open", Closes: "2027-01-10", Gives: []string{"visa"}, Proof: "x", Checked: "2026-12-20"},
		{Name: "Old Lab", Org: "Globex", URL: srv.URL + "/old", Country: "any", Kind: "research", Status: "closed", Checked: "2026-12-20"},
	}
	h, _ := a.Home(nil)
	if len(h.Closing) != 1 || h.Closing[0].Days != 19 || h.Closing[0].Place != "Japan" {
		t.Errorf("closing soon: %+v", h.Closing)
	}
	set := a.Settings()
	was := set.Candidate
	set.Candidate.YearsExperience, set.Candidate.GraduationDate = 4, "2022-06"
	config.SaveSettings(a.WS.Settings(), set)
	a.Refresh()
	if h, _ := a.Home(nil); len(h.Closing) != 0 {
		t.Errorf("a student programme for someone with four years of work: %+v", h.Closing)
	}
	set.Candidate = was
	config.SaveSettings(a.WS.Settings(), set)
	a.Refresh()
	j, err := a.TrackProgramme(srv.URL + "/winter")
	if err != nil || j.Status != store.StatusShortlisted || until(j.Flags) != "2027-01-10" || j.Level != "intern" {
		t.Fatalf("tracked: %+v, %v", j, err)
	}
	if ps := a.Programmes(); ps[0].JobID != j.ID || ps[1].State != programmes.Closed {
		t.Errorf("list: %+v", ps)
	}
	a.Now = func() time.Time { return now.AddDate(0, 0, 10) } // nine days left
	needs := a.Needs()
	if len(needs) != 1 || needs[0].Kind != "deadline" || !strings.Contains(needs[0].Text, "in 9 days") {
		t.Errorf("a saved job close to its deadline needs the user: %+v", needs)
	}

	a.PassProgramme(srv.URL+"/old", true)
	if n := len(a.Programmes()); n != 1 {
		t.Errorf("%d programmes after hiding one", n)
	}
	a.PassProgramme(srv.URL+"/old", false)

	if read, changed, _ := a.WatchProgrammes(context.Background()); read != 2 || changed != 0 {
		t.Errorf("first reading: %d read, %d changed", read, changed)
	}
	text = "Applications close on 31 January 2027."
	if read, _, _ := a.WatchProgrammes(context.Background()); read != 0 {
		t.Error("a page is read at most every three days")
	}
	a.Now = func() time.Time { return now.AddDate(0, 0, 14) }
	if _, changed, _ := a.WatchProgrammes(context.Background()); changed != 2 {
		t.Errorf("%d pages changed, want 2", changed)
	}
	if p := a.Programmes()[0]; !strings.Contains(p.Changed, "31 January") {
		t.Errorf("changed: %q", p.Changed)
	}
	a.LookedAtProgramme(srv.URL + "/winter")
	for _, p := range a.Programmes() {
		if p.Name == "Winter Lab" && p.Changed != "" {
			t.Error("opening the page clears the mark")
		}
	}
}

func TestImportTracker(t *testing.T) {
	a, _ := homeApp(t)
	md := `# My jobs

| # | Date | Company | Role | Score | Status | Notes | URL |
|---|------|---------|------|-------|--------|-------|-----|
| 1 | 2026-12-01 | Acme | Software Engineer Intern | 4.3/5 | Applied | sent \| waiting | [link](https://jobs.lever.co/acme/1) |
| 2 | 2026-12-02 | Globex | Data Engineer | 80% | Phone screen | | |
| 3 | 2026-12-03 | | Lost row | | | | |
`
	r, err := a.ImportTracker(md)
	if err != nil || r.Rows != 3 || r.Added != 2 || len(r.Skipped) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	j, err := a.DB.Get(store.JobID("https://jobs.lever.co/acme/1"))
	if err != nil || j.Status != store.StatusApplied || deref(j.Score) != 4.3 || j.AppliedAt.Format("2006-01-02") != "2026-12-01" {
		t.Errorf("%+v %v", j, err)
	}
	if again, _ := a.ImportTracker(md); again.Added != 0 || again.Updated != 0 {
		t.Errorf("reading it twice adds nothing: %+v", again)
	}
	r, err = a.ImportTracker("Company;Job title;Stage\nAcme;Software Engineer Intern;Interview\nInitech;Developer;Saved\n")
	if err != nil || r.Added+r.Updated != 2 {
		t.Errorf("semicolon CSV: %+v %v", r, err)
	}
	if _, err := a.ImportTracker("a,b\n1,2\n"); err == nil {
		t.Error("a table without the needed columns is refused")
	}
}

func TestFitIsOnlyClaimedWhenCompared(t *testing.T) {
	a, _ := homeApp(t)
	known := put(t, a, "Acme", "Software Engineer Intern", "Lagos, Nigeria", "intern", 60)
	bare := put(t, a, "Globex", "Software Engineer Intern", "Lagos, Nigeria", "intern", 0)
	a.DB.SetMatch(bare.ID, nil, "")
	says := func(id string) (bool, string) {
		j, _ := a.DB.Get(id)
		x := a.Rank(j)
		why := ""
		for _, r := range x.Why {
			why += r.Text + "; "
		}
		return x.Compared, why
	}
	if ok, _ := says(known.ID); !ok {
		t.Error("a job whose tech is known is compared")
	}
	if ok, why := says(bare.ID); ok || !strings.Contains(why, "Not compared with your CV") {
		t.Errorf("nothing to compare: %v %s", ok, why)
	}
	h, _ := a.Home(nil)
	if names(h.Picks) != "Acme Globex" {
		t.Errorf("the job known to fit comes first: %s", names(h.Picks))
	}
	os.WriteFile(a.WS.CV(), []byte("your.email@example.com"), 0o644) // the template again
	if ok, why := says(known.ID); ok || !strings.Contains(why, "add your CV") || strings.Contains(why, "%") {
		t.Errorf("without a CV nothing is compared: %v %s", ok, why)
	}
}

func TestOneOpeningIsShownOnce(t *testing.T) {
	a, now := homeApp(t)
	at := func(n string) func(*store.Job) {
		return func(j *store.Job) { j.URL += n }
	}
	first := put(t, a, "Acme", "Software Engineer Intern", "Austin, TX, United States", "intern", 60, at("1"))
	put(t, a, "Acme", "Software Engineer Intern", "Seattle, WA, United States", "intern", 40, at("2"))
	put(t, a, "Acme", "Software Engineer Intern", "Berlin, Germany", "intern", 50, at("3"))
	page, err := a.Jobs(JobQuery{Statuses: []string{store.StatusNew}})
	if err != nil || page.Total != 2 || page.Jobs[0].More+page.Jobs[1].More != 1 || page.Levels["intern"] != 2 {
		t.Fatalf("two countries, two rows: %+v %v", page, err)
	}
	if tw := a.Twins(first); len(tw) != 1 || !strings.Contains(tw[0].Location, "Seattle") {
		t.Errorf("the other one can be reached: %+v", tw)
	}

	// Recruiters rank below an employer with the same job.
	put(t, a, "Talent Hiring Partners", "Backend Engineer Intern", "Lagos, Nigeria", "intern", 60)
	put(t, a, "Globex", "Backend Engineer Intern", "Lagos, Nigeria", "intern", 60)
	h, _ := a.Home(nil)
	if n := names(h.Picks); strings.Index(n, "Globex") > strings.Index(n, "Talent") {
		t.Errorf("employers first: %s", n)
	}

	// Deadlines from one talkative source don't fill the list.
	soon := now.AddDate(0, 0, 5).Format("2006-01-02")
	for _, c := range []string{"Ett", "Tva", "Tre", "Fyra"} {
		j := put(t, a, c, "Backend Engineer Intern", "Malmo, Sweden", "intern", 90)
		a.DB.AddFlag(j.ID, "until:"+soon)
	}
	if h, _ = a.Home(nil); len(h.Closing) != 2 {
		t.Errorf("two per country the user would have to move to: %+v", h.Closing)
	}
}

// A place written in the notes is the job's place, and a note is kept whatever the stage is.
func TestImportTrackerNotes(t *testing.T) {
	a, _ := homeApp(t)
	md := "| Company | Role | Status | Notes |\n|---|---|---|---|\n" +
		"| Acme | Software Engineer | Saved | good team; Location: Delhi, India; Mumbai, India |\n"
	if _, err := a.ImportTracker("Company,Role,Status\nAcme,Software Engineer,Saved\n"); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the first fills in the job that is already here, the second changes nothing
		if _, err := a.ImportTracker(md); err != nil {
			t.Fatal(err)
		}
		jobs, err := a.DB.List(store.Filter{Statuses: []string{store.StatusShortlisted}})
		if err != nil || len(jobs) != 1 {
			t.Fatalf("%d jobs, %v", len(jobs), err)
		}
		if j := jobs[0]; j.Location != "Delhi, India; Mumbai, India" || strings.Count(j.Notes, "good team") != 1 || strings.Contains(j.Notes, "Location") {
			t.Errorf("place %q, notes %q", j.Location, j.Notes)
		}
	}
}

func TestAPassedDeadlineIsNotABestMatch(t *testing.T) {
	a, now := homeApp(t)
	j := put(t, a, "Acme", "Backend Engineer Intern", "Berlin, Germany", "intern", 0)
	fresh := a.Rank(j).Fit
	a.DB.AddFlag(j.ID, "until:"+now.AddDate(0, 0, -3).Format("2006-01-02"))
	j, _ = a.DB.Get(j.ID)
	if late := a.Rank(j); late.Fit >= fresh-30 || !strings.Contains(late.Why[0].Text, "has passed") {
		t.Errorf("fit %v, before %v: %+v", late.Fit, fresh, late.Why)
	}
}

// Someone outside software does not start by following Stripe and Databricks.
func TestStarterCompanies(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	os.WriteFile(a.WS.Companies(), []byte(config.CompaniesTemplate), 0o644)
	s := a.Settings()
	s.Search.Roles = []string{"Backend Developer"}
	if err := a.SaveSettings(s); err != nil || len(a.Companies()) < 5 {
		t.Fatalf("a developer keeps the list: %v %d", err, len(a.Companies()))
	}
	s.Search.Roles = []string{"Clinical Data Coordinator", "Registered Nurse"}
	if err := a.SaveSettings(s); err != nil || len(a.Companies()) != 0 {
		t.Fatalf("a nurse starts with none: %v %d", err, len(a.Companies()))
	}
	if _, err := os.ReadFile(a.WS.Companies()); err != nil {
		t.Fatal(err)
	}
}
