package ats

import (
	"strings"
	"testing"
	"time"
)

func TestFreehire(t *testing.T) {
	old := freehirePause
	freehirePause = 0
	t.Cleanup(func() { freehirePause = old })
	srv, got := fakeSite(t, map[string]string{"/agent/jobs/search": `{"data":[
{"public_slug":"a-1","source":"linkedin","external_id":"4500722687","title":"Software Engineer","company":"Northwind","location":"Hyderabad, Telangana","countries":["in"],"apply_url":"https://freehire.me/api/v1/go/a-1","description":"Go and SQL","posted_at":"2026-12-16T09:15:53Z","enrichment":{"salary_min":600000,"salary_max":900000,"salary_currency":"INR","salary_period":"year"}},
{"public_slug":"b-2","source":"indeed","external_id":"a38278d26d657507","title":"Frontend Engineer","company":"Contoso","location":"Remote","work_mode":"remote","apply_url":"https://freehire.me/api/v1/go/b-2","description":"","posted_at":""}],"meta":{"total":2}}`})
	withBase(t, "freehire", srv.URL)
	posts := mustSearch(t, "freehire", NewClient(5*time.Second), Query{Keywords: []string{"software engineer", "a", "b", "c", "d", "e"}, Countries: []string{"in"}, Levels: []string{"intern", "entry"}})
	if len(posts) != 2 {
		t.Fatalf("want 2 postings, got %+v", posts)
	}
	a, b := posts[0], posts[1]
	if a.URL != "https://www.linkedin.com/jobs/view/4500722687" || a.Flags[0] != "via:LinkedIn" || a.Location != "Hyderabad, Telangana, India" || a.PostedAt == nil || !strings.Contains(a.Salary, "INR") {
		t.Errorf("linkedin job: %+v", a)
	}
	if b.URL != "https://freehire.me/jobs/b-2" || b.Flags[0] != "via:Indeed" || !b.Remote {
		t.Errorf("indeed job: %+v", b)
	}
	if len(*got) != 6 { // two queries of up to five roles, three shares each
		t.Errorf("want 6 requests, got %d", len(*got))
	}
	*got = nil
	mustSearch(t, "freehire", NewClient(5*time.Second), Query{Home: "in"})
	home, world, regions := 0, 0, 0
	for _, g := range *got {
		switch {
		case strings.Contains(g, "countries=in&"):
			home++
		case !strings.Contains(g, "countries="):
			world++
		default:
			regions++
		}
	}
	if home != 3 || world != 3 || regions != 9 {
		t.Errorf("anywhere asks for home, each part of the world and everywhere: %d, %d, %d in %v", home, regions, world, *got)
	}
}

func TestFreehireAsksForLevels(t *testing.T) {
	srv, got := fakeSite(t, map[string]string{"/agent/jobs/search": `{"data":[]}`})
	withBase(t, "freehire", srv.URL)
	mustSearch(t, "freehire", NewClient(5*time.Second), Query{Keywords: []string{"x"}, Countries: []string{"in"}, Levels: []string{"intern", "entry"}})
	for _, want := range []string{"seniority=intern%2Cjunior", "countries=in", "source=linkedin"} {
		if all := strings.Join(*got, " "); !strings.Contains(all, want) {
			t.Errorf("no %s in %s", want, all)
		}
	}
}
