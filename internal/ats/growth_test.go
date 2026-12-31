package ats

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSpeedyTables(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	md := `# Jobs
| Company | Position | Location | Salary | Posting | Age |
|---|---|---|---|---|---|
| <a href="https://acme.example"><strong>Acme</strong></a> | Software Engineer Intern | Berlin, Germany | $40/hr | <a href="https://boards.greenhouse.io/acme/jobs/1?a=1&amp;b=2"><img src="x" alt="Apply"></a> | 3d |
| Globex | No link | Paris |  |  | 1d |

Text between tables.

| Company | Position | Location | Posting | Age |
|---|---|---|---|---|
| Initech | New Grad Engineer | Remote | <a href="https://jobs.lever.co/initech/2">Apply</a> | 2mo |
`
	got := speedyRows(md, "Internship", now)
	if len(got) != 2 {
		t.Fatalf("%d rows: %+v", len(got), got)
	}
	a, b := got[0], got[1]
	if a.Company != "Acme" || a.URL != "https://boards.greenhouse.io/acme/jobs/1?a=1&b=2" || a.Location != "Berlin, Germany" || !a.PostedAt.Equal(now.Add(-72*time.Hour)) {
		t.Errorf("first row: %+v", a)
	}
	if b.Company != "Initech" || !b.Remote || now.Sub(*b.PostedAt) < 55*24*time.Hour {
		t.Errorf("second row: %+v", b)
	}
}

func TestBoardOf(t *testing.T) {
	for _, c := range []struct {
		p    Posting
		want string
	}{
		{Posting{URL: "https://some-aggregator.example/1", ApplyURL: "https://jobs.ashbyhq.com/acme/123", Company: "Acme"}, "ashby/acme"},
		{Posting{URL: "https://acme.wd5.myworkdayjobs.com/en-US/External/job/Pune/Engineer_R1"}, "workday/acme.wd5.myworkdayjobs.com/External"},
		{Posting{URL: "https://example.com/careers/1"}, ""},
		{Posting{URL: "https://apply.workable.com/acme/j/AB12/"}, ""}, // limits bursts, so never read in bulk
	} {
		b, ok := BoardOf(c.p)
		got := ""
		if ok {
			got = b.ATS + "/" + b.Board
		}
		if !strings.EqualFold(got, c.want) {
			t.Errorf("%s%s: %q, want %q", c.p.URL, c.p.ApplyURL, got, c.want)
		}
	}
}

func TestIndexRefreshKeepsWhatItCouldNotRead(t *testing.T) {
	now := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/good/") {
			w.Write([]byte(`{"jobs":[{"id":2,"title":"New job","absolute_url":"https://boards.greenhouse.io/good/jobs/2","location":{"name":"Oslo"}}]}`))
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()
	old := GreenhouseBase
	GreenhouseBase = srv.URL
	defer func() { GreenhouseBase = old }()
	job := func(b string) IndexJob {
		return IndexJob{Source: "greenhouse", Board: b, Company: b, Title: "Old job", URL: "https://boards.greenhouse.io/" + b + "/jobs/1"}
	}
	fill := func() Index {
		return Index{Read: map[string]int64{"greenhouse/good": now.Add(-48 * time.Hour).Unix(), "greenhouse/broken": now.Add(-48 * time.Hour).Unix(), "greenhouse/gone": now.Add(-30 * 24 * time.Hour).Unix()},
			Jobs: []IndexJob{job("good"), job("broken"), job("gone")}}
	}
	boards := []IndexBoard{{Name: "Good", ATS: "greenhouse", Board: "good"}, {Name: "Broken", ATS: "greenhouse", Board: "broken"}}
	titles := func(ix Index) string {
		var out []string
		for _, j := range ix.Jobs {
			out = append(out, j.Board+":"+j.Title)
		}
		return strings.Join(out, " ")
	}

	ix := fill()
	read, jobs := ix.Refresh(context.Background(), NewClient(5*time.Second), boards, now)
	if read != 1 || jobs != 1 || titles(ix) != "broken:Old job good:New job" {
		t.Errorf("read %d boards, %d jobs: %s", read, jobs, titles(ix))
	}
	if ix.Tried["greenhouse/broken"] != now.Unix() || ix.Read["greenhouse/good"] != now.Unix() {
		t.Errorf("read %v, tried %v", ix.Read, ix.Tried)
	}

	// Out of time before the first board: nothing is marked as read or as broken.
	ix = fill()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if read, _ := ix.Refresh(ctx, NewClient(5*time.Second), boards, now); read != 0 || len(ix.Tried) != 0 || titles(ix) != "good:Old job broken:Old job" {
		t.Errorf("cut off: read %d, tried %v, %s", read, ix.Tried, titles(ix))
	}
}
