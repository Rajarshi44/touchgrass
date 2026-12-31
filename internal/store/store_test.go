package store

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestJobID(t *testing.T) {
	a := JobID("https://boards.greenhouse.io/acme/jobs/1?gh_src=x")
	b := JobID("https://boards.greenhouse.io/acme/jobs/1/")
	if a != b || len(a) != 12 {
		t.Fatalf("%s %s", a, b)
	}
}

func TestUpsertKeepsStatus(t *testing.T) {
	db := open(t)
	now := time.Now()
	j := Job{URL: "https://x/1", Company: "Acme", Title: "SWE Intern", Source: "lever"}
	if r, err := db.UpsertScanned(j, now); err != nil || r != Inserted {
		t.Fatal(r, err)
	}
	id := JobID(j.URL)
	if _, err := db.SetStatus(id, StatusApplied, "sent", now); err != nil {
		t.Fatal(err)
	}
	j.Title = "SWE Intern (2027)"
	if r, _ := db.UpsertScanned(j, now.Add(time.Hour)); r != Updated {
		t.Fatal("second upsert should update")
	}
	got, err := db.Get(id[:6])
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusApplied || got.Title != "SWE Intern (2027)" || got.AppliedAt == nil || got.Notes == "" {
		t.Fatalf("%+v", got)
	}
	ev, _ := db.Events(id, time.Time{})
	if len(ev) != 1 || ev[0].From != StatusNew || ev[0].To != StatusApplied {
		t.Fatalf("events %+v", ev)
	}
}

func TestSetStatusRejectsUnknown(t *testing.T) {
	db := open(t)
	db.UpsertScanned(Job{URL: "https://x/2", Company: "A", Title: "T"}, time.Now())
	if _, err := db.SetStatus(JobID("https://x/2"), "hired-ish", "", time.Now()); err == nil {
		t.Fatal("unknown status must fail")
	}
}

func TestMarkMissingAndList(t *testing.T) {
	db := open(t)
	now := time.Now()
	for _, u := range []string{"https://x/a", "https://x/b"} {
		db.UpsertScanned(Job{URL: u, Company: "Acme", Title: "SWE", Source: "ashby"}, now)
	}
	n, err := db.MarkMissing("ashby", "Acme", map[string]bool{JobID("https://x/a"): true}, now)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	open, _ := db.List(Filter{OpenOnly: true})
	if len(open) != 1 || open[0].URL != "https://x/a" {
		t.Fatalf("%+v", open)
	}
	if c, _ := db.SimilarCount(JobID("https://x/a"), "Acme", "swe"); c != 1 {
		t.Fatalf("similar = %d", c)
	}
}

func TestSaveEvaluationMovesNewToEvaluated(t *testing.T) {
	db := open(t)
	db.UpsertScanned(Job{URL: "https://x/e", Company: "A", Title: "T"}, time.Now())
	j, err := db.SaveEvaluation(JobID("https://x/e"), 4.2, "apply", "# report", "{}", time.Now())
	if err != nil || j.Status != StatusEvaluated || j.Score == nil || *j.Score != 4.2 {
		t.Fatalf("%+v %v", j, err)
	}
	top, _ := db.List(Filter{MinScore: 4, Order: "score"})
	if len(top) != 1 {
		t.Fatal("min score filter")
	}
}

func TestActivity(t *testing.T) {
	db := open(t)
	t0 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.Local)
	db.TouchActivity(t0)
	db.TouchActivity(t0.Add(5 * time.Minute))
	secs, _ := db.TouchActivity(t0.Add(9 * time.Minute))
	if secs != 9*60 {
		t.Fatalf("secs = %d", secs)
	}
	secs, _ = db.TouchActivity(t0.Add(60 * time.Minute)) // gap: new session, no time added
	if secs != 9*60 {
		t.Fatalf("after gap secs = %d", secs)
	}
}

func TestSameJobFromTwoSourcesIsStoredOnce(t *testing.T) {
	db := open(t)
	now := time.Now()
	board := Job{Source: "greenhouse", Company: "Acme, Inc.", Title: "Software Engineer Intern", URL: "https://boards.greenhouse.io/acme/jobs/1"}
	if r, err := db.UpsertScanned(board, now); err != nil || r != Inserted {
		t.Fatal(r, err)
	}
	list := Job{Source: "simplify-internships", Company: "Acme", Title: "Software Engineer - Intern", URL: "https://simplify.jobs/p/acme-1"}
	if r, _ := db.UpsertScanned(list, now); r != Duplicate {
		t.Fatalf("want Duplicate, got %v", r)
	}
	// The same source listing a second city is a separate job.
	board2 := board
	board2.URL = "https://boards.greenhouse.io/acme/jobs/2"
	if r, _ := db.UpsertScanned(board2, now); r != Inserted {
		t.Fatalf("same-source posting was merged: %v", r)
	}
	// Adding the listing by hand returns the job already stored.
	got, created, err := db.InsertManual(list, now)
	if err != nil || created || got.Source != "greenhouse" {
		t.Fatalf("InsertManual: %+v %v %v", got, created, err)
	}
}

func TestJobIDKeepsQueryWhereItIsTheID(t *testing.T) {
	a := JobID("https://news.ycombinator.com/item?id=1")
	b := JobID("https://news.ycombinator.com/item?id=2")
	c := JobID("https://recruiting2.ultipro.com/T/JobBoard/B/OpportunityDetail?opportunityId=1")
	d := JobID("https://recruiting2.ultipro.com/T/JobBoard/B/OpportunityDetail?opportunityId=2")
	if a == b || c == d {
		t.Fatal("ids that differ only in the query string collided")
	}
	if JobID("https://jobs.lever.co/acme/1?utm_source=x") != JobID("https://jobs.lever.co/acme/1") {
		t.Fatal("tracking parameters should not change the id")
	}
}

func TestJobIDKeepsIndeedJobKey(t *testing.T) {
	if JobID("https://in.indeed.com/viewjob?jk=aaaaaaaaaaaaaaaa") == JobID("https://in.indeed.com/viewjob?jk=bbbbbbbbbbbbbbbb") {
		t.Fatal("two Indeed postings got the same id")
	}
}

func TestScannedTextIsKeptAndShared(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	full := strings.Repeat("You build services in Go and PostgreSQL. ", 10)
	line := "Season: Summer 2027"
	listed := Job{Source: "list", Company: "Acme", Title: "Engineer Intern", Location: "Berlin, Germany", URL: "https://list.example/1", Description: line}
	if r, err := db.UpsertScanned(listed, now); r != Inserted || err != nil {
		t.Fatal(r, err)
	}
	id := JobID(listed.URL)

	// The same title in another country is another job.
	abroad := Job{Source: "board", Company: "Acme", Title: "Engineer Intern", Location: "Tokyo, Japan", URL: "https://board.example/2", Description: full}
	if r, _ := db.UpsertScanned(abroad, now); r != Inserted {
		t.Errorf("Tokyo and Berlin are two jobs, got %v", r)
	}
	// The same job on a site that has the text fills in the one that had a title only.
	same := Job{Source: "site", Company: "Acme Inc", Title: "Engineer Intern", Location: "Berlin", URL: "https://site.example/3", Description: full, Salary: "2000 EUR", YearsRequired: 1}
	if r, _ := db.UpsertScanned(same, now); r != Duplicate {
		t.Errorf("the same job twice, got %v", r)
	}
	if got, ok := db.FillIn(same); !ok || got != id {
		t.Errorf("filled in %q %v, want %q", got, ok, id)
	}
	check := func(when string) {
		j, _ := db.Get(id)
		if !strings.Contains(j.Description, "PostgreSQL") || !strings.Contains(j.Description, line) || j.YearsRequired != 1 || j.Salary != "2000 EUR" {
			t.Errorf("%s: years %d, pay %q, text %.60q", when, j.YearsRequired, j.Salary, j.Description)
		}
	}
	check("filled in")
	if _, ok := db.FillIn(same); ok {
		t.Error("a job that has its text is not filled in again")
	}
	// Reading the list again must not put its one line back.
	db.UpsertScanned(listed, now.Add(time.Hour))
	check("list read again")
}

func TestJobIDKeepsTheJobNumber(t *testing.T) {
	same := [][2]string{
		{"https://acme.com/careers/job.123?gh_jid=123", "https://acme.com/careers/job.123"},
		{"https://acme.com/careers/job?gh_jid=123&utm_source=x&gh_src=abc", "https://acme.com/careers/job?gh_src=q&gh_jid=123#apply"},
		{"https://acme.com/jobs/9?mobile=true", "https://acme.com/jobs/9/"},
	}
	for _, p := range same {
		if JobID(p[0]) != JobID(p[1]) {
			t.Errorf("%s and %s are one job", p[0], p[1])
		}
	}
	differ := [][2]string{
		{"https://acme.com/careers/job?gh_jid=123", "https://acme.com/careers/job?gh_jid=124"},
		{"https://workforcenow.adp.com/job?cid=a&jobId=1", "https://workforcenow.adp.com/job?cid=a&jobId=2"},
		{"https://acme.taleo.net/jobdetail.ftl?job=346597", "https://acme.taleo.net/jobdetail.ftl?job=346598"},
		{"https://boards.greenhouse.io/embed/job_app?token=1", "https://boards.greenhouse.io/embed/job_app?token=2"},
	}
	for _, p := range differ {
		if JobID(p[0]) == JobID(p[1]) {
			t.Errorf("%s and %s are two jobs", p[0], p[1])
		}
	}
}

func TestOnePerOpening(t *testing.T) {
	jobs := []Job{{ID: "1", Company: "Areta", Title: "Accountant", Location: "Stockholm", Status: StatusNew}, {ID: "2", Company: "Areta", Title: "Accountant", Location: "stockholm ", Status: StatusNew},
		{ID: "3", Company: "Areta", Title: "Accountant", Location: "Malmö", Status: StatusNew}, {ID: "4", Company: "Areta", Title: "Accountant", Location: "Stockholm", Status: StatusApplied}}
	if got := OnePerOpening(jobs); len(got) != 3 || got[1].ID != "3" || got[2].ID != "4" {
		t.Errorf("%+v", got)
	}
}

func TestOneOpeningUnderTwoNamesOrInManyCities(t *testing.T) {
	text := strings.Repeat("You will reconcile accounts and prepare monthly reports. ", 8)
	jobs := []Job{
		{ID: "1", Company: "Upvanta", Title: "Analyst", Location: "Warsaw", Status: StatusNew},
		{ID: "2", Company: "Upvanta sp. z o.o.", Title: "Analyst", Location: "Warsaw", Status: StatusNew},
		{ID: "3", Company: "Eurofins", Title: "Analyst", Location: "Paris", Description: text, Status: StatusNew},
		{ID: "4", Company: "Eurofins", Title: "Analyst", Location: "Lyon", Description: text, Status: StatusNew},
		{ID: "5", Company: "Eurofins", Title: "Analyst", Location: "Nice", Description: text + "In Nice.", Status: StatusNew},
		{ID: "6", Company: "Eurofins", Title: "Analyst", Location: "Lille", Description: "short", Status: StatusNew},
	}
	var ids []string
	for _, j := range OnePerOpening(jobs) {
		ids = append(ids, j.ID)
	}
	if got := strings.Join(ids, " "); got != "1 3 5 6" {
		t.Error(got)
	}
}
