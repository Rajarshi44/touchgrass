package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func addJob(t *testing.T, a *App, company, title string) store.Job {
	t.Helper()
	j, _, err := a.AddText(company, title, "Remote", "", strings.Repeat("We build data tools in Go and PostgreSQL. ", 10))
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// A CV that claims what the user's own CV does not is never attached until they say it is true.
func TestFlaggedCVIsNotAttached(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	ctx := context.Background()
	j := addJob(t, a, "Acme", "Backend Intern")
	// An AI's CV cannot say it at all; one the user typed can, and waits for their word.
	if d, err := a.SaveDoc(ctx, j, "cv", strings.Replace(testCV, "40%", "75%", 1)); err != nil || strings.Contains(d.Markdown, "75%") || d.Held != "" {
		t.Fatalf("an invention was saved: %v %s", err, d.Markdown)
	}
	d, err := a.EditDoc(ctx, j.ID, "cv", strings.Replace(testCV, "40%", "75%", 1))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(strings.TrimSuffix(d.MDPath, ".md")+".pdf", []byte("tailored"), 0o600)
	general := filepath.Join(a.WS.Output(), "cv.pdf")
	os.WriteFile(general, []byte("general"), 0o600)
	attached := func() string {
		p, err := a.resumeFor(ctx, j)
		if err != nil {
			return "error: " + err.Error()
		}
		b, _ := os.ReadFile(p)
		return string(b)
	}
	if got := attached(); got != "general" {
		t.Errorf("a flagged CV was attached: %q", got)
	}
	x := Application{ID: "a1", JobID: j.ID, State: "ready"}
	a.saveApp(&x)
	if x, _ = a.GetApplication("a1"); !strings.Contains(x.CVNote, "75%") {
		t.Errorf("the user is not told: %q", x.CVNote)
	}
	if err := a.Vouch(j.ID, "cv"); err != nil {
		t.Fatal(err)
	}
	if got := attached(); got != "tailored" {
		t.Errorf("after the user said it is true: %q", got)
	}
	if _, err := a.EditDoc(ctx, j.ID, "cv", strings.Replace(testCV, "40%", "95%", 1)); err != nil {
		t.Fatal(err)
	}
	if got := attached(); got == "tailored" {
		t.Error("their word for one text was used for another")
	}
	// The PDF of an older CV is never sent (there is no browser here to print a new one).
	later := time.Now().Add(time.Hour)
	os.Chtimes(a.WS.CV(), later, later)
	if got := attached(); got == "general" {
		t.Error("the PDF of an older CV was attached")
	}
}

// Application, tracker, home and mailbox stay in step, whichever of them moves first.
func TestMailSettlesAnUnconfirmedApplication(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	now := time.Now()
	one, two := addJob(t, a, "Acme", "Backend Intern"), addJob(t, a, "Acme", "Frontend Intern")
	for _, x := range []Application{{ID: "a1", JobID: one.ID, Company: "Acme", Title: one.Title, State: "unconfirmed"}, {ID: "a2", JobID: two.ID, Company: "Acme", Title: two.Title, State: "unconfirmed"}} {
		a.saveApp(&x)
	}
	if n := len(a.WaitingApplications("")); n != 2 {
		t.Fatalf("%d wait, want 2", n)
	}
	j, _ := a.DB.Get(one.ID)
	if err := a.sendCheck(context.Background(), j); err == nil {
		t.Error("an application that may have arrived could be sent again")
	}
	a.readMail([]inbox.Message{{MessageID: "m1", From: "no-reply@acme.example", FromName: "Acme Careers", FromDomain: "acme.example",
		Subject: "Thank you for applying to Acme", Text: "Thank you for applying to the Frontend Intern position. We have received your application.", Date: now.Add(time.Minute)}}, nil)
	first, _ := a.DB.Get(one.ID)
	second, _ := a.DB.Get(two.ID)
	if first.Status == store.StatusApplied || second.Status != store.StatusApplied {
		t.Errorf("statuses: %s, %s; the mail named the second job", first.Status, second.Status)
	}
	if x, _ := a.GetApplication("a2"); x.State != "submitted" || x.EmailSeen == nil {
		t.Errorf("application: %+v", x)
	}
	if w := a.WaitingApplications(""); len(w) != 1 || w[0].ID != "a1" {
		t.Errorf("still waiting: %+v", w)
	}
	// Moving the job by hand settles its application too.
	a.SetStatus(one.ID, store.StatusRejected, "")
	if w := a.WaitingApplications(""); len(w) != 0 {
		t.Errorf("a finished job still asks for something: %+v", w)
	}
}

// Automatic mode does its own scoring and writes its own CVs; nobody has to press anything.
func TestAutoModeScoresAndWritesFirst(t *testing.T) {
	srv, cvCalls := fakeAI(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<h1>Backend Intern</h1><p>We build data tools.</p><a href=/apply>Apply</a>"))
	}))
	defer site.Close()
	a := newApp(t, srv.URL)
	s := a.Settings()
	s.Apply.Mode, s.Apply.MinScore, s.Apply.DailyCap = "auto", 3.5, 5
	s.Wellbeing.RestDays = nil
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	old := addJob(t, a, "Before", "Old Intern")
	for i := range autoAfter {
		at := time.Now().Add(-72 * time.Hour)
		x := Application{ID: "s" + string(rune('0'+i)), JobID: old.ID, State: "submitted", SubmittedAt: &at}
		a.saveApp(&x)
	}
	j := put(t, a, "Acme", "Backend Intern", "Remote", "intern", 90, func(j *store.Job) {
		j.Description = strings.Repeat("We build data tools in Go and PostgreSQL. ", 10)
		j.URL = site.URL + "/jobs/1"
	})
	a.AutoApply(context.Background(), nil) // there is no browser here: it stops at the form
	got, _ := a.DB.Get(j.ID)
	if got.Score == nil || *got.Score < 3.5 {
		t.Fatalf("not scored: %+v", got.Score)
	}
	if *cvCalls == 0 || a.DB.KV("doc:"+j.ID+":cv") == "" {
		t.Error("no CV was written for the job")
	}
}

// Every document is held against the CV, not only CVs and letters.
func TestEveryDocumentIsChecked(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j := addJob(t, a, "Acme", "Backend Intern")
	for kind, c := range map[string]struct {
		text string
		bad  bool
	}{
		"followup": {"Dear team,\n\nI applied last week. I ran Kubernetes for 9 years.\n\nAsha", true},
		"outreach": {"Hello Mei,\n\nI built a Go service on PostgreSQL that cut report time by 40%.\n\nAsha", false},
		"answers":  {"**Why us?**\n\nI managed 14 people at Initech.", true},
	} {
		d, err := a.EditDoc(context.Background(), j.ID, kind, c.text) // typed by the user: pointed out
		if err != nil {
			t.Fatal(err)
		}
		if bad := len(hard(d.Problems)) > 0; bad != c.bad {
			t.Errorf("%s: flagged %v, want %v: %+v", kind, bad, c.bad, d.Problems)
		}
		other := addJob(t, a, "Globex", "Go Intern "+kind)
		d, err = a.SaveDoc(context.Background(), other, kind, "Dear team,\n\n"+c.text+" I would be glad to talk about the role.") // written by an AI: gone
		if err != nil || c.bad && (strings.Contains(d.Markdown, "Kubernetes") || strings.Contains(d.Markdown, "Initech")) {
			t.Errorf("%s: %v %s", kind, err, d.Markdown)
		}
	}
}
