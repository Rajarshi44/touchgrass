package formbench

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/browser"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/testdir"
)

// Every pretend employer checks applications the way a real one does. touchgrass has to get a
// complete one through, or stop and say why; it never sends twice and never sends a bad one.
func TestEmployersRules(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	dir := testdir.New(t)
	resume := filepath.Join(dir, resumeName)
	os.WriteFile(resume, append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("x"), 60<<10)...), 0o600)
	b, err := browser.Launch(ctx, browser.Options{Exe: exe, Profile: filepath.Join(dir, "profile")})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	emp := NewEmployers()
	srv := httptest.NewServer(emp)
	defer srv.Close()

	type want struct {
		state, says string            // where it must end, and a word of the reason
		posts, kept int               // how often the form was sent, and how many applications the company has
		values      map[string]string // what the company must have
		asks        []string          // what touchgrass must ask instead of guessing
		answers     map[string]string // what the user answers
		needs       string            // words that must be on the question for the CV
	}
	contact := map[string]string{"first_name": "Asha", "last_name": "Rao", "email": email, "phone": phone}
	cases := map[string]want{
		"larkspur-health": {state: "submitted", posts: 1, kept: 1, values: map[string]string{"first_name": "Asha", "email": email, "fax": "", "authorized": "No", "sponsorship": "Yes",
			"gender": "Decline to self-identify", "hispanic": "Decline to self-identify", "veteran": "I don't wish to answer", "disability": "I do not want to answer", "privacy": "on"}},
		"fernhill-robotics": {state: "captcha", says: "emails you a code", posts: 1, kept: 1, values: contact},
		"quillmark":         {state: "submitted", posts: 1, kept: 1, values: map[string]string{"name": "Asha Rao", "email": email, "phone": phone, "onsite": "Yes"}, asks: []string{"onsite"}, answers: map[string]string{"onsite": "Yes"}},
		"norrland-energy":   {state: "submitted", posts: 1, kept: 1, values: map[string]string{"first_name": "Asha", "school": "Example Institute of Technology", "relocate": "Yes", "start": "July 2027"}},
		"hoshizora": {state: "submitted", posts: 1, kept: 1, asks: []string{"name_kana", "japanese", "motivation", "strength"},
			answers: map[string]string{"name_kana": "アシャ・ラオ", "japanese": "JLPT N3 or below", "motivation": strings.Repeat("I like your star maps. ", 12), "strength": "I finish what I start."},
			values:  map[string]string{"name": "Asha Rao", "name_kana": "アシャ・ラオ", "japanese": "JLPT N3 or below"}},
		"kranich": {state: "submitted", posts: 1, kept: 1,
			values: map[string]string{"anrede": "Keine Angabe", "vorname": "Asha", "nachname": "Rao", "telefon": phone, "datenschutz": "on", "talentpool": "", "eintritt": "July 2027"}},
		"old-quay-foods":  {state: "failed", says: "no longer takes", posts: 0, kept: 0},
		"tidewater":       {state: "submitted", posts: 1, kept: 1, values: contact},
		"marrow-and-pine": {state: "submitted", posts: 1, kept: 1, values: map[string]string{"sponsorship": "Yes"}},
		"bellweather":     {state: "unconfirmed", says: "not saved", posts: 1, kept: 0},
		"small-print":     {state: "needs_you", says: "", posts: 0, kept: 0, asks: []string{"note", "resume"}, needs: "at most 20 KB", answers: map[string]string{"note": "A small game."}},
		"granite-mutual":  {state: "sign_in", posts: 0, kept: 0},
	}
	run := func(c Employer, w want, answer map[string]string) (apply.Outcome, map[string]bool) {
		tab, err := b.NewTab(ctx)
		if err != nil {
			t.Error(err)
			return apply.Outcome{}, nil
		}
		defer tab.Close()
		p := Profile(resume)
		p.JobCountry = c.Country
		plan := func(pg apply.Page, known []apply.Answer) []apply.Answer { return apply.Plan(ctx, pg, p, known...) }
		url := srv.URL + "/" + c.Slug
		var approved []apply.Answer
		asked := map[string]bool{}
		later := 0
		// First a look without sending, as on the approval screen; then for real.
		o := apply.Run(ctx, tab, url, nil, plan, false)
		if emp.Posts(c.Slug) != 0 {
			t.Errorf("%s: the preview sent something", c.Slug)
		}
		if c.after == "closed" {
			emp.Close(c.Slug)
		}
		for i := 0; i < 4 && (o.State == "ready" || o.State == "needs_you"); i++ {
			news := o.State == "ready"
			for _, a := range apply.Missing(o.Answers) {
				if v, ok := answer[a.Name]; ok && !asked[a.Name] {
					a.Answer, a.Source, a.Need, a.Failed, news = v, "you", "", "", true
					approved = append(approved, a)
				}
				asked[a.Name] = true
			}
			if !news {
				break
			}
			o = apply.RunSeen(ctx, tab, url, append(append([]apply.Answer(nil), o.Answers...), approved...), plan)
			if o.State == "ready" { // more pages than the first: nothing may have gone out, and the user reads on
				if later++; emp.Posts(c.Slug) != 0 {
					t.Errorf("%s: sent answers nobody saw", c.Slug)
				}
				continue
			}
			if emp.Posts(c.Slug) > 0 {
				break
			}
		}
		if (later > 0) != (c.Slug == "norrland-energy") {
			t.Errorf("%s: %d stops for later pages", c.Slug, later)
		}
		return o, asked
	}
	check := func(c Employer) {
		w, ok := cases[c.Slug]
		if !ok {
			t.Errorf("%s has no expected result", c.Slug)
			return
		}
		start := time.Now()
		o, asked := run(c, w, w.answers)
		got := emp.Got(c.Slug)
		t.Logf("%-18s %-12s %4.1fs  %s", c.Slug, o.State, time.Since(start).Seconds(), o.Reason)
		if o.State != w.state || !strings.Contains(o.Reason, w.says) {
			t.Errorf("%s: %s (%s), want %s (…%s…)", c.Slug, o.State, o.Reason, w.state, w.says)
		}
		if emp.Posts(c.Slug) != w.posts || len(got) != w.kept {
			t.Errorf("%s: sent %d times and %d kept, want %d and %d", c.Slug, emp.Posts(c.Slug), len(got), w.posts, w.kept)
		}
		for _, a := range o.Answers {
			if a.Name == "resume" && !strings.Contains(a.Need+a.Failed, w.needs) {
				t.Errorf("%s: the CV question says %q", c.Slug, a.Need+a.Failed)
			}
		}
		for _, k := range w.asks {
			if !asked[k] {
				t.Errorf("%s: %s was not asked", c.Slug, k)
			}
		}
		for k := range asked {
			if !contains(w.asks, k) {
				t.Errorf("%s: asked for %s, which it should know", c.Slug, k)
			}
		}
		if len(got) == 1 {
			for k, v := range w.values {
				if got[0].Values[k] != v {
					t.Errorf("%s: %s = %q, want %q", c.Slug, k, got[0].Values[k], v)
				}
			}
			if len(got[0].Files) == 0 {
				t.Errorf("%s: no CV arrived", c.Slug)
			}
		}
	}
	var wg sync.WaitGroup
	seats := make(chan bool, 3) // three pages at a time, in one browser
	for _, c := range EmployerList {
		wg.Go(func() {
			seats <- true
			defer func() { <-seats }()
			check(c)
		})
	}
	wg.Wait()
	// A second application to the same job is refused by the company, and touchgrass says so.
	tide, _ := find("tidewater")
	if o, _ := run2(ctx, b, srv.URL, tide, resume); o.State != "failed" || !strings.Contains(o.Reason, "already applied") {
		t.Errorf("second application: %s (%s)", o.State, o.Reason)
	}
	if n := len(emp.Got("tidewater")); n != 1 {
		t.Errorf("the company has %d applications", n)
	}
}

func run2(ctx context.Context, b *browser.Browser, base string, c Employer, resume string) (apply.Outcome, error) {
	tab, err := b.NewTab(ctx)
	if err != nil {
		return apply.Outcome{}, err
	}
	defer tab.Close()
	p := Profile(resume)
	return apply.Run(ctx, tab, base+"/"+c.Slug, nil, func(pg apply.Page, known []apply.Answer) []apply.Answer { return apply.Plan(ctx, pg, p, known...) }, true), nil
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
