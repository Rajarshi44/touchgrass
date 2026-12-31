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

	"github.com/Rajarshi44/touchgrass/internal/reach"
)

// fakeMessage invents a number first, and is right once told what was wrong.
func fakeMessage(user string) string {
	email := "Hi Mei, retries piling up behind one tenant is the hard part. I built a Go service on PostgreSQL that cut report time by 90%."
	if strings.Contains(user, "previous draft had these problems") {
		email = strings.Replace(email, "90%", "40%", 1)
	}
	return `{"angle":"Mei runs the queue","subject":"Fair queues","email":"` + email + `","linkedin":"Hi Mei","follow_up":"One more thought","blurb":"Asha builds services.",
		"read_first":[{"source":"S1","why":"the share"}],"claims":[{"text":"retries piling up behind one tenant","source":"S1","quote":"Retries piled up behind one slow tenant"}]}`
}

type pages map[string]string

func (p pages) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	if body, ok := p[r.URL.Host+r.URL.Path]; ok {
		rec.Header().Set("Content-Type", "text/html")
		rec.WriteString(body)
	} else {
		rec.WriteHeader(404)
	}
	res := rec.Result()
	res.Request = r
	return res, nil
}

func TestReachFromFindingToFollowUp(t *testing.T) {
	srv, _ := fakeAI(t)
	a := newApp(t, srv.URL)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	a.Now = func() time.Time { return now }
	old := reachFetcher
	t.Cleanup(func() { reachFetcher = old })
	reachFetcher = func() *reach.Fetcher {
		f := reach.NewFetcher()
		f.HTTP = &http.Client{Transport: pages{
			"acme.dev/":           `<title>Acme</title><a href="/team">Team</a><a href="/blog">Blog</a>`,
			"acme.dev/team":       `<title>Team</title><h3>Mei Tanaka</h3><p>Staff Engineer</p>`,
			"acme.dev/blog":       `<a href="/blog/queue">How we partitioned the job queue</a>`,
			"acme.dev/blog/queue": `<meta name="author" content="Mei Tanaka"><article><p>Retries piled up behind one slow tenant.</p>` + strings.Repeat("<p>So each tenant gets a share of the workers and lends it when idle.</p>", 8) + `</article>`,
		}}
		return f
	}
	csv := "First Name,Last Name,URL,Email Address,Company,Position,Connected On\nLi,Wei,https://www.linkedin.com/in/liwei,,Acme,Backend Engineer,01 Jan 2025\n"
	os.MkdirAll(a.WS.StateDir(), 0o755)
	if err := os.WriteFile(filepath.Join(a.WS.StateDir(), "connections.csv"), []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	j, _, err := a.AddText("Acme", "Backend Engineer", "Remote", "", strings.Repeat("We run job queues in Go. Write to jobs@acme.dev. ", 8))
	if err != nil {
		t.Fatal(err)
	}

	v, err := a.Reach(j.ID)
	if err != nil || v.Done || len(v.People) != 1 || !v.People[0].Known {
		t.Fatalf("before reading anything, only the user's own connection is known: %+v %v", v, err)
	}
	if v, err = a.FindPeople(context.Background(), j.ID, "", nil); err != nil {
		t.Fatal(err)
	}
	if !v.Done || v.Site != "https://acme.dev/" || len(v.People) != 2 || v.Referral[0] != "li-wei" || len(v.Inboxes) != 1 {
		t.Fatalf("%+v", v)
	}
	for _, p := range v.Pages {
		if p.Text != "" {
			t.Error("the dashboard does not need the pages' text")
		}
	}

	d, err := a.DraftReach(context.Background(), j.ID, "mei-tanaka", reach.Cold, "", nil)
	if err != nil || len(d.Problems) != 0 || !strings.Contains(d.Email, "40%") || d.Blurb != "" {
		t.Fatalf("the invented number must be fixed by the retry: %v %+v", err, d)
	}
	mine := "Hi Mei, I ran 5,000 servers."
	if d, err = a.EditReach(context.Background(), j.ID, ReachEdit{Person: "mei-tanaka", Kind: reach.Cold, Email: &mine}); err != nil || len(d.Problems) == 0 {
		t.Fatalf("an edit is checked too: %v %+v", err, d)
	}
	if _, err = a.EditReach(context.Background(), j.ID, ReachEdit{Person: "mei-tanaka", Kind: reach.Cold, State: "sent"}); err != nil {
		t.Fatal(err)
	}
	if len(a.reachFollowups()) != 0 {
		t.Error("reminded too early")
	}
	now = now.AddDate(0, 0, 8)
	if fs := a.reachFollowups(); len(fs) != 1 || !strings.Contains(fs[0].Text, "Mei Tanaka") {
		t.Fatalf("one reminder after a week: %+v", fs)
	}
	if ns := a.Needs(); len(ns) != 1 || ns[0].Kind != "outreach" {
		t.Errorf("home: %+v", ns)
	}
	a.EditReach(context.Background(), j.ID, ReachEdit{Person: "mei-tanaka", Kind: reach.Cold, State: "again"})
	if len(a.reachFollowups()) != 0 {
		t.Error("only one follow-up is ever suggested")
	}

	if _, err = a.AddPerson(j.ID, reach.Person{Name: "Noor Aziz", Email: "nope"}, ""); err == nil {
		t.Error("a broken address was accepted")
	}
	if v, err = a.AddPerson(j.ID, reach.Person{Name: "Noor Aziz", About: "Writes about caches"}, "linkedin.com/in/noor"); err != nil || len(v.People) != 3 {
		t.Fatalf("%v %+v", err, v.People)
	}
	if v, err = a.FindPeople(context.Background(), j.ID, "", nil); err != nil || len(v.People) != 3 || len(v.Drafts) != 1 {
		t.Errorf("reading again must keep people the user added, and drafts: %v %+v", err, v)
	}
}
