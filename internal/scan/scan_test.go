package scan

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

type fakeFeed struct{ calls *int }

func (fakeFeed) Name() string            { return "fake" }
func (fakeFeed) Label() string           { return "Fake site" }
func (fakeFeed) Home() string            { return "https://example.com" }
func (fakeFeed) Interval() time.Duration { return time.Hour }
func (fakeFeed) Keys() []string          { return nil }
func (f fakeFeed) Search(context.Context, *ats.Client, ats.Query) ([]ats.Posting, error) {
	*f.calls++
	return []ats.Posting{
		{Source: "fake", Company: "Acme", Title: "Software Engineer Intern", URL: "https://example.com/1"}, // also on Acme's board
		{Source: "fake", Company: "Beta", Title: "Backend Engineer Intern", URL: "https://example.com/2", Flags: []string{"sponsors-visa"}},
		{Source: "fake", Company: "Gamma", Title: "Senior Staff Engineer", URL: "https://example.com/3"},
	}, nil
}

func TestBoardsAndSources(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"jobs":[{"id":1,"title":"Software Engineer Intern","absolute_url":"https://boards.greenhouse.io/acme/jobs/1","location":{"name":"Remote"},"content":"Go"}]}`))
	}))
	defer srv.Close()
	old := ats.GreenhouseBase
	ats.GreenhouseBase = srv.URL
	defer func() { ats.GreenhouseBase = old }()
	calls := 0
	ats.Feeds["fake"] = fakeFeed{&calls}
	defer delete(ats.Feeds, "fake")

	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := config.Settings{Search: config.Search{IncludeKeywords: []string{"engineer"}, Levels: []string{"intern", "entry"}}}
	companies := []config.Company{{Name: "Acme", ATS: "greenhouse", Board: "acme"}}
	opt := Options{Feeds: []string{"fake", "nope"}, Concurrency: 1} // one at a time: the board is read first

	res, err := Run(context.Background(), db, s, companies, opt)
	if err != nil {
		t.Fatal(err)
	}
	if res.Boards != 1 || res.Sources != 1 || res.Added != 2 || res.Duplicates != 1 {
		t.Fatalf("first scan: %+v", res)
	}
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "nope") {
		t.Fatalf("unknown source should be reported: %v", res.Errors)
	}
	beta, err := db.Get(store.JobID("https://example.com/2"))
	if err != nil || !strings.Contains(beta.Flags, "sponsors-visa") || beta.Source != "fake" {
		t.Fatalf("beta: %+v %v", beta, err)
	}

	// Within the source's interval it is skipped, unless forced.
	res, _ = Run(context.Background(), db, s, companies, opt)
	if calls != 1 || res.Sources != 0 || len(res.Waiting) != 1 {
		t.Fatalf("second scan should wait: calls=%d %+v", calls, res)
	}
	opt.Force = true
	Run(context.Background(), db, s, companies, opt)
	if calls != 2 {
		t.Fatalf("forced scan should read the source, calls=%d", calls)
	}
}

func TestSourceWaitsForItsTurn(t *testing.T) {
	calls := 0
	ats.Feeds["fake"], ats.Feeds["late"] = fakeFeed{&calls}, lateFeed{}
	defer delete(ats.Feeds, "fake")
	defer delete(ats.Feeds, "late")
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ready := make(chan struct{})
	var order []string
	opt := Options{Feeds: []string{"late", "fake"}, After: map[string]<-chan struct{}{"late": ready}, Stored: func(source string, added int) {
		order = append(order, source)
		if source == "fake" {
			if added == 0 {
				t.Error("the first source's matches are stored before the late one starts")
			}
			db.SetKV("feed:late", "") // asked again when its turn comes, not when the scan began
			close(ready)
		}
	}}
	db.SetKV("feed:late", time.Now().UTC().Format(time.RFC3339))
	res, err := Run(context.Background(), db, config.Settings{}, nil, opt)
	if err != nil || strings.Join(order, " ") != "fake late" || len(res.Waiting) != 0 {
		t.Errorf("order %v, waiting %v, err %v", order, res.Waiting, err)
	}
	ready = make(chan struct{})
	close(ready)
	opt.After, opt.Stored = map[string]<-chan struct{}{"late": ready}, nil
	if res, _ = Run(context.Background(), db, config.Settings{}, nil, opt); len(res.Waiting) != 2 || res.Sources != 0 {
		t.Errorf("both were read a moment ago: %+v", res)
	}
}

type lateFeed struct{ fakeFeed }

func (lateFeed) Name() string  { return "late" }
func (lateFeed) Label() string { return "Late site" }
func (lateFeed) Search(context.Context, *ats.Client, ats.Query) ([]ats.Posting, error) {
	return []ats.Posting{{Source: "late", Company: "Delta", Title: "Engineer", URL: "https://example.com/9"}}, nil
}

type fakeBoard struct {
	posts *[]ats.Posting
	err   *error
}

func (fakeBoard) Name() string { return "fakeboard" }
func (f fakeBoard) List(context.Context, *ats.Client, string, string) ([]ats.Posting, error) {
	return *f.posts, *f.err
}

// A posting that is missing from a list that was read only in part, or not at all, is still open.
func TestOnlyAWholeBoardClosesJobs(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	one := ats.Posting{Source: "fakeboard", Board: "acme", Company: "Acme", Title: "Software Engineer Intern", URL: "https://example.com/a1"}
	two := ats.Posting{Source: "fakeboard", Board: "acme", Company: "Acme", Title: "Data Engineer Intern", URL: "https://example.com/a2"}
	three := ats.Posting{Source: "fakeboard", Board: "acme", Company: "Acme", Title: "Cloud Engineer Intern", URL: "https://example.com/a3"}
	var posts []ats.Posting
	var fail error
	ats.Providers["fakeboard"] = fakeBoard{&posts, &fail}
	defer delete(ats.Providers, "fakeboard")
	s := config.Settings{Search: config.Search{IncludeKeywords: []string{"engineer"}}}
	run := func(e error, ps ...ats.Posting) Result {
		posts, fail = ps, e
		res, err := Run(context.Background(), db, s, []config.Company{{Name: "Acme", ATS: "fakeboard", Board: "acme"}}, Options{Concurrency: 1, Force: true})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	closed := func(p ats.Posting) bool {
		j, err := db.Get(store.JobID(p.URL))
		if err != nil {
			t.Fatal(err)
		}
		return !j.Open
	}
	run(nil, one, two)
	if res := run(ats.ErrPart, one, three); closed(two) || res.Added != 1 || len(res.Errors) != 0 {
		t.Errorf("a part of the board: closed %v, %+v", closed(two), res)
	}
	if run(errors.New("the server is down"), one); closed(two) || closed(three) {
		t.Error("a failed reading closed a job")
	}
	if run(nil, one, three); !closed(two) || closed(one) || closed(three) {
		t.Errorf("the whole board: one %v two %v three %v", closed(one), closed(two), closed(three))
	}
}
