package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Two windows, or a window and an AI tool, that send at the same moment give one application.
func TestAnApplicationGoesOutOnce(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodPost {
			posts.Add(1)
			fmt.Fprint(w, `<h1>Thank you for applying</h1>`)
			return
		}
		fmt.Fprint(w, `<form method=post><label for=c>Email *</label><input id=c type=email name=e required><button type=submit>Submit application</button></form>`)
	}))
	defer srv.Close()
	a := newApp(t, "http://127.0.0.1:1")
	t.Setenv("TOUCHGRASS_BROWSER", exe)
	s := a.Settings()
	s.Candidate.Email = "asha@example.com"
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(a.WS.Output(), 0o755)
	os.WriteFile(filepath.Join(a.WS.Output(), "cv.pdf"), []byte("%PDF-1.4"), 0o644)
	j, _, err := a.AddText("Acme", "Engineer", "Berlin", srv.URL+"/jobs/1", "Go.")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	x, err := a.PrepareApplication(ctx, j.ID)
	if err != nil || x.State != "ready" {
		t.Fatalf("prepare: %s %s %v", x.State, x.Reason, err)
	}
	other, err := Open(a.WS.Root) // a second program on the same workspace
	if err != nil {
		t.Fatal(err)
	}
	other.Now = a.Now
	t.Cleanup(func() { a.closeBrowser(); other.closeBrowser(); other.DB.Close() })
	var wg sync.WaitGroup
	var sent atomic.Int32
	for _, who := range []*App{a, a, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if y, err := who.SubmitApplication(ctx, x.ID); err == nil && y.State == "submitted" {
				sent.Add(1)
			}
		}()
	}
	wg.Wait()
	if posts.Load() != 1 || sent.Load() != 1 {
		t.Fatalf("the company got %d applications, %d reported as sent", posts.Load(), sent.Load())
	}
}

func TestAnswersGivenAtOnceAllStay(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	x := Application{ID: "x1", JobID: "j", State: "needs_you"}
	for i := range 12 {
		x.Answers = append(x.Answers, apply.Answer{Field: apply.Field{ID: fmt.Sprint(i), Required: true}, Need: "required"})
	}
	if err := a.saveApp(&x); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := a.SetAnswers("x1", map[string]string{fmt.Sprint(i): "yes"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if y, _ := a.GetApplication("x1"); y.State != "ready" {
		t.Fatalf("answers were lost: %+v", y.Answers)
	}
}

func TestAHeldNameComesFree(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	now := time.Now()
	if !a.DB.Hold("sending", "one", now, time.Minute) || a.DB.Hold("sending", "two", now, time.Minute) {
		t.Fatal("two holders at once")
	}
	if !a.DB.Hold("sending", "one", now.Add(50*time.Second), time.Minute) || a.DB.Hold("sending", "two", now.Add(61*time.Second), time.Minute) {
		t.Fatal("the holder could not keep it")
	}
	if !a.DB.Hold("sending", "two", now.Add(3*time.Minute), time.Minute) {
		t.Fatal("a holder that died keeps it for ever")
	}
}

func TestEachJobHasItsOwnFiles(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	src := filepath.Join(t.TempDir(), "x.pdf")
	os.WriteFile(src, []byte("for one"), 0o644)
	one := a.namedCopy("job1", src, "CV")
	os.WriteFile(src, []byte("for two"), 0o644)
	two := a.namedCopy("job2", src, "CV")
	if b, _ := os.ReadFile(one); one == two || string(b) != "for one" || filepath.Base(one) != filepath.Base(two) {
		t.Fatalf("%s and %s: %s", one, two, b)
	}
}

func TestSecondApplicationIsNoticed(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	ctx := context.Background()
	add := func(company, title, place, text string) store.Job {
		j, created, err := a.AddText(company, title, place, "", text)
		if err != nil || !created {
			t.Fatalf("%s %s: created %v, %v", company, text, created, err)
		}
		return j
	}
	berlin := add("Acme", "Engineer", "Berlin, Germany", "one")
	a.SetStatus(berlin.ID, store.StatusApplied, "")
	if err := a.sendCheck(ctx, add("Acme", "Engineer", "Berlin", "two")); err == nil {
		t.Error("the same role posted again was not noticed")
	}
	if err := a.sendCheck(ctx, add("Acme", "Engineer", "Munich, Germany", "three")); err != nil {
		t.Errorf("another city is another job: %v", err)
	}
	// Pasted in the same second, without a name or in another script: each is its own job.
	a.SetStatus(add("", "", "", "a first posting").ID, store.StatusApplied, "")
	if err := a.sendCheck(ctx, add("", "", "", "a second posting")); err != nil {
		t.Errorf("two postings without a name are not the same job: %v", err)
	}
	if add("株式会社一", "エンジニア", "東京", "x").ID == add("株式会社二", "デザイナー", "東京", "y").ID {
		t.Error("Japanese names ran together")
	}
	open := add("Beta", "Engineer", "Oslo", "z")
	x := Application{ID: "b1", JobID: open.ID, State: "in_browser"}
	a.saveApp(&x)
	if err := a.sendCheck(ctx, open); err == nil || !strings.Contains(err.Error(), "in the browser") {
		t.Errorf("a form left open in the browser may have been sent: %v", err)
	}
}

// A site that says no the moment an application arrives has answered: the job must not wait for
// a reply that already came.
func TestASiteThatSaysNoAtOnce(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `<h1>Thank you for your interest</h1><p>Unfortunately, you do not meet the minimum requirements for this position.</p>`)
			return
		}
		fmt.Fprint(w, `<form method=post><label for=c>Email *</label><input id=c type=email name=e required><button type=submit>Submit application</button></form>`)
	}))
	defer srv.Close()
	a := newApp(t, "http://127.0.0.1:1")
	t.Setenv("TOUCHGRASS_BROWSER", exe)
	s := a.Settings()
	s.Candidate.Email = "asha@example.com"
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(a.WS.Output(), 0o755)
	os.WriteFile(filepath.Join(a.WS.Output(), "cv.pdf"), []byte("%PDF-1.4"), 0o644)
	j, _, err := a.AddText("Acme", "Engineer", "Berlin", srv.URL+"/jobs/1", "Go.")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first, err := a.PrepareApplication(ctx, j.ID)
	if err != nil || first.State != "ready" {
		t.Fatalf("prepare: %s %s %v", first.State, first.Reason, err)
	}
	x, err := a.SubmitApplication(ctx, first.ID)
	if err != nil || x.State != "submitted" {
		t.Fatalf("submit: %s %s %v", x.State, x.Reason, err)
	}
	if got, _ := a.DB.Get(j.ID); got.Status != store.StatusRejected {
		t.Errorf("status %q, want rejected", got.Status)
	}
}
