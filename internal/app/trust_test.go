package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// countingAI answers evaluations and counts how often it was asked.
func countingAI(t *testing.T) (*httptest.Server, *int32) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": evalAnswer}}},
			"usage":   map[string]int{"prompt_tokens": 1000, "completion_tokens": 500},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestRulesRunBeforeTheAI(t *testing.T) {
	srv, calls := countingAI(t)
	a := newApp(t, srv.URL)
	s := a.Settings()
	s.Candidate.Location, s.Candidate.NeedsSponsorship, s.Candidate.YearsExperience = "Kolkata, India", true, 1
	s.AI.PriceIn, s.AI.PriceOut = 2, 10
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	no, _, _ := a.AddText("Globex", "Software Engineer", "Berlin, Germany", "", "Build APIs in Go. We are unable to offer visa sponsorship for this role.")
	j, sc, err := a.Evaluate(ctx, no.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(calls) != 0 {
		t.Fatal("a job the posting rules the user out of must not cost an AI call")
	}
	if sc.Verdict != "skip" || !strings.Contains(j.Report, "unable to offer visa sponsorship") || !strings.Contains(j.Report, "no AI used") {
		t.Fatalf("ruled-out report: %+v\n%s", sc, j.Report)
	}
	if c := a.JobCost(no.ID); c.Calls != 0 {
		t.Fatalf("cost of a rule-only result: %+v", c)
	}

	// The user can still ask for the full scoring.
	if _, sc, err = a.EvaluateForce(ctx, no.ID, ""); err != nil || atomic.LoadInt32(calls) != 1 || sc.Overall < 3 {
		t.Fatalf("forced: %+v %v calls=%d", sc, err, *calls)
	}
	c := a.JobCost(no.ID)
	if c.Calls != 1 || c.Input != 1000 || c.Output != 500 || c.USD == nil || fmt.Sprintf("%.4f", *c.USD) != "0.0070" {
		t.Fatalf("cost: %+v", c)
	}

	// A normal job goes to the AI, and batch scoring takes the best local match first.
	ok, _, _ := a.AddText("Initech", "Backend Engineer Intern", "Pune, India", "", "Go, PostgreSQL and Docker. Interns welcome.")
	a.DB.SetStatus(ok.ID, store.StatusNew, "", a.Now())
	run, err := a.ScoreTop(ctx, 5, nil)
	if err != nil || run.Scored != 1 || run.Tokens != 1500 || run.Cost == nil {
		t.Fatalf("batch: %+v %v", run, err)
	}
	if len(a.Unscored()) != 0 {
		t.Fatal("everything should be scored now")
	}
}

func TestLearnsFromResults(t *testing.T) {
	srv, _ := countingAI(t)
	a := newApp(t, srv.URL)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	a.Now = func() time.Time { return now }

	// Twelve applications: the ones with a strong skills match got interviews, the others did not.
	mk := func(i, skills, growth int, status string) string {
		j, _, err := a.AddText(fmt.Sprintf("Co%d", i), "Engineer", "Pune, India", "", fmt.Sprintf("Role %d. Go.", i))
		if err != nil {
			t.Fatal(err)
		}
		r := fmt.Sprintf(`{"summary":"x","scores":{"role_fit":{"score":4},"skills":{"score":%d},"level":{"score":4},"pay":{"score":3},"logistics":{"score":4},"growth":{"score":%d},"posting":{"score":4}}}`, skills, growth)
		if _, _, err := a.SaveEvaluation(j.ID, r, "test"); err != nil {
			t.Fatal(err)
		}
		if status != "" {
			a.DB.SetStatus(j.ID, store.StatusApplied, "", now.AddDate(0, 0, -30))
			if status != store.StatusApplied {
				if _, _, err := a.SetStatus(j.ID, status, ""); err != nil {
					t.Fatal(err)
				}
			}
		}
		return j.ID
	}
	if l := a.Learning(); l.Weights != nil || l.Need == "" {
		t.Fatalf("nothing to learn from yet: %+v", l)
	}
	open := mk(0, 5, 2, "") // not applied yet: its score should move
	before, _ := a.DB.Get(open)
	for i := 1; i <= 5; i++ {
		mk(i, 5, 2, store.StatusInterview)
	}
	for i := 6; i <= 12; i++ {
		mk(i, 2, 5, store.StatusRejected)
	}
	l, _ := a.Relearn()
	if l.Weights == nil || l.Outcomes != 12 || l.Positives != 5 {
		t.Fatalf("learning: %+v", l)
	}
	if l.Weights["skills"] <= 0.24 || l.Weights["growth"] >= 0.08 {
		t.Fatalf("skills predicted interviews and growth did not: %+v", l.Weights)
	}
	sum := 0.0
	for _, w := range l.Weights {
		sum += w
	}
	if sum < 0.99 || sum > 1.01 {
		t.Fatalf("weights must still add up to 1: %v", sum)
	}
	after, _ := a.DB.Get(open)
	if *after.Score <= *before.Score || !strings.Contains(after.Report, "Re-weighted") {
		t.Fatalf("a job strong on skills should now score higher: %.2f → %.2f", *before.Score, *after.Score)
	}
}

func TestChecksBeforeSending(t *testing.T) {
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "closed") {
			fmt.Fprint(w, "<h1>This job is no longer available</h1>")
			return
		}
		fmt.Fprint(w, "<h1>Engineer</h1><form></form>")
	}))
	defer gone.Close()
	a := newApp(t, gone.URL)
	ctx := context.Background()
	var block *SendBlock

	first, _, _ := a.AddText("Acme", "Platform Engineer", "Pune, India", gone.URL+"/jobs/1", "Go.")
	a.DB.SetStatus(first.ID, store.StatusApplied, "", a.Now())
	if _, err := a.PrepareApplication(ctx, first.ID); !errors.As(err, &block) || block.Kind != "applied" {
		t.Fatalf("applying twice to one job: %v", err)
	}
	again, _, _ := a.AddText("Acme Inc.", "Platform Engineer", "Pune, India", gone.URL+"/jobs/1-reposted", "Go.")
	if _, err := a.PrepareApplication(ctx, again.ID); !errors.As(err, &block) || block.Kind != "repost" {
		t.Fatalf("a reposted role already applied to: %v", err)
	}
	closed, _, _ := a.AddText("Beta", "Engineer", "Pune, India", gone.URL+"/jobs/closed", "Go.")
	if _, err := a.PrepareApplication(ctx, closed.ID); !errors.As(err, &block) || block.Kind != "closed" {
		t.Fatalf("a closed posting: %v", err)
	}
	if j, _ := a.DB.Get(closed.ID); j.Open {
		t.Fatal("the closed posting should be marked closed")
	}
}

func TestFormMemory(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	notice := apply.Field{ID: "n", Kind: "select", Label: "What is your notice period? *", Required: true, Options: []string{"Immediate", "30 days", "60 days"}}
	essay := apply.Field{ID: "e", Kind: "textarea", Label: "Why do you want to work here?", Required: true}

	// A form asks two things touchgrass cannot answer.
	asked := Application{JobURL: "https://jobs.example.com/1", Answers: []apply.Answer{
		{Field: notice, Need: "touchgrass can't answer this"}, {Field: essay, Need: "touchgrass can't answer this"}}}
	a.noteAsks(asked)
	a.noteAsks(asked)
	mem, asks := a.FormMemory()
	if len(mem) != 0 || len(asks) != 1 || asks[0].Count != 2 || asks[0].Label != "What is your notice period?" || asks[0].Sites[0] != "jobs.example.com" {
		t.Fatalf("only the question about the user is worth remembering: %+v %+v", mem, asks)
	}
	if err := a.SetFormAnswer(asks[0].Key, "Tomorrow"); err == nil {
		t.Fatal("an answer that is not one of the options must be refused")
	}

	// The user answers on the form and the application is sent.
	a.rememberAnswers(Application{Answers: []apply.Answer{
		{Field: notice, Answer: "30 days", Source: "you"}, {Field: essay, Answer: "Because of the logistics platform.", Source: "you"}}})
	mem, asks = a.FormMemory()
	if len(mem) != 1 || mem[0].Answer != "30 days" || len(asks) != 0 {
		t.Fatalf("memory: %+v %+v", mem, asks)
	}

	// Next time, on another site, the same question is answered without asking anyone.
	plan := a.planner(context.Background(), apply.Profile{})
	other := apply.Field{ID: "x", Kind: "select", Label: "What is your notice period? (required)", Required: true, Options: []string{"Immediate", "30 days"}}
	odd := apply.Field{ID: "y", Kind: "select", Label: "What is your notice period?", Required: true, Options: []string{"1 month", "2 months"}}
	got := plan(apply.Page{Fields: []apply.Field{other, essay}}, nil)
	if got[0].Answer != "30 days" || got[0].Source != "remembered" || got[1].Answer != "" {
		t.Fatalf("remembered answer: %+v", got)
	}
	if got = plan(apply.Page{Fields: []apply.Field{odd}}, nil); got[0].Answer != "" || got[0].Need == "" {
		t.Fatalf("a remembered answer that is not among this form's options must not be used: %+v", got[0])
	}
	// A tick for one company's notice is not a tick for the next one's.
	agree := apply.Field{ID: "ok", Kind: "checkbox", Label: "I agree that my data is processed for this application", Required: true}
	a.noteAsks(Application{Answers: []apply.Answer{{Field: agree, Need: "tick it"}}})
	a.rememberAnswers(Application{Answers: []apply.Answer{{Field: agree, Answer: "yes", Source: "you"}}})
	if m, q := a.FormMemory(); len(m) != 1 || len(q) != 0 {
		t.Fatalf("a consent must not be kept: %+v %+v", m, q)
	}
	saveJSON(a.DB, "formmem", map[string]Remembered{"old": {Key: "old", Kind: "checkbox", Label: agree.Label, Answer: "yes"}, mem[0].Key: mem[0]})
	if got = plan(apply.Page{Fields: []apply.Field{agree}}, nil); got[0].Answer != "" || got[0].Need == "" {
		t.Fatalf("a consent of an older version must not be used: %+v", got[0])
	}
	if got = a.planner(context.Background(), apply.Profile{})(apply.Page{Fields: []apply.Field{agree}}, nil); got[0].Answer != "" {
		t.Fatalf("a consent of an older version must not be used: %+v", got[0])
	}
	if err := a.SetFormAnswer(mem[0].Key, ""); err != nil {
		t.Fatal(err)
	}
	if mem, _ = a.FormMemory(); len(mem) != 0 {
		t.Fatal("forgetting an answer")
	}
}

func TestJobsFromAlertEmails(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	msgs := []inbox.Message{{FromDomain: "linkedin.com", Text: "Software Engineer Intern\nNorthwind Labs\nBengaluru, India (Hybrid)\nView job: https://www.linkedin.com/comm/jobs/view/4012345678/?trk=x\n"}}
	if n := a.importAlerts(msgs); n != 1 {
		t.Fatalf("added %d", n)
	}
	if n := a.importAlerts(msgs); n != 0 {
		t.Fatal("the same alert twice must not add the job twice")
	}
	jobs, _ := a.DB.List(store.Filter{})
	if len(jobs) != 1 || jobs[0].Company != "Northwind Labs" || jobs[0].URL != "https://www.linkedin.com/jobs/view/4012345678" || !strings.Contains(jobs[0].Flags, "via:LinkedIn") || jobs[0].Level != "intern" {
		t.Fatalf("%+v", jobs)
	}
}

func TestEvidenceMustBeInTheCV(t *testing.T) {
	if got := quoteFrom(testCV, "built a go service on postgresql that cut report time by 40%."); got != "Built a Go service on PostgreSQL that cut report time by 40%." {
		t.Fatalf("a real line, however it is spaced or cased: %q", got)
	}
	if quoteFrom(testCV, "Led a team of 12 engineers at Lumen Labs") != "" || quoteFrom(testCV, "Go") != "" {
		t.Fatal("an invented or trivial quote is not evidence")
	}
}

func TestReadsItsOwnPDFBack(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	a := newApp(t, "http://127.0.0.1:1")
	t.Setenv("TOUCHGRASS_BROWSER", exe)
	s := a.Settings()
	s.Candidate.Name, s.Candidate.Email, s.Candidate.Phone = "Asha Rao", "asha@example.com", "+91 98765 43210"
	a.SaveSettings(s)
	d, err := a.RenderBaseCV(context.Background())
	if err != nil || d.PDFPath == "" {
		t.Fatalf("pdf: %v %s", err, d.Warning)
	}
	// The CV has no phone number, so that one check must fail and say so.
	if d.ATS == nil || d.ATS.Kept < 95 || d.ATS.Pages != 1 || len(d.ATS.Lost) != 1 || d.ATS.Lost[0] != "your phone number" || d.ATS.OK {
		t.Fatalf("read-back: %+v", d.ATS)
	}
	s.Candidate.Phone = ""
	a.SaveSettings(s)
	if d, _ = a.RenderBaseCV(context.Background()); !d.ATS.OK || !strings.Contains(strings.Join(d.ATS.Found, ","), "the Skills heading") {
		t.Fatalf("read-back: %+v", d.ATS)
	}
	// A file with no text layer.
	p := filepath.Join(t.TempDir(), "empty.pdf")
	os.WriteFile(p, []byte("%PDF-1.4\n%%EOF"), 0o644)
	if r := readBack(p, testCV, s.Candidate); r.OK || r.Note == "" {
		t.Fatalf("an unreadable PDF: %+v", r)
	}
}
