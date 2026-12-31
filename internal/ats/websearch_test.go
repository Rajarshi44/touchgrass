package ats

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebSearch(t *testing.T) {
	old := scrapePause
	scrapePause = 0
	t.Cleanup(func() { scrapePause = old })
	srv, got := fakeSite(t, map[string]string{"/search": `{"results":[
{"url":"https://in.linkedin.com/jobs/view/backend-engineer-at-northwind-4501815747?trk=x","title":"Northwind hiring Backend Engineer in Pune, Maharashtra, India | LinkedIn","content":"Go and  SQL","publishedDate":"2026-12-18T00:00:00"},
{"url":"https://www.linkedin.com/jobs/backend-engineer-jobs","title":"1,000+ Backend Engineer jobs in India | LinkedIn","content":""},
{"url":"https://in.indeed.com/viewjob?jk=0123456789abcdef&from=x","title":"Junior Developer - Kolkata, West Bengal - Indeed.com","content":"PHP","publishedDate":null},
{"url":"https://www.naukri.com/job-listings-data-analyst-contoso-hyderabad-0-to-2-years-181226001234?src=x","title":"Data Analyst - Hyderabad - Contoso - 0 to 2 years of experience","content":""},
{"url":"https://evil.example/?u=linkedin.com/x","title":"Acme hiring You | LinkedIn","content":""}],"unresponsive_engines":[]}`})
	c := NewClient(5 * time.Second)
	q := Query{Keywords: []string{"software engineer"}, Countries: []string{"in"}, Key: func(string) string { return srv.URL + "/" }}
	posts := mustSearch(t, "web-search", c, q)
	if len(posts) != 3 {
		t.Fatalf("want 3 postings, got %d: %+v", len(posts), posts)
	}
	li, in, nk := posts[0], posts[1], posts[2]
	if li.Company != "Northwind" || li.Title != "Backend Engineer" || li.Location != "Pune, Maharashtra, India" || li.URL != "https://www.linkedin.com/jobs/view/4501815747" || li.PostedAt == nil || li.Description != "Go and SQL" || li.Flags[0] != "via:LinkedIn" {
		t.Errorf("linkedin: %+v", li)
	}
	if in.Title != "Junior Developer" || in.Location != "Kolkata, West Bengal" || in.URL != "https://in.indeed.com/viewjob?jk=0123456789abcdef" || !strings.Contains(in.Company, "Unknown") {
		t.Errorf("indeed: %+v", in)
	}
	if nk.Title != "Data Analyst" || nk.Location != "Hyderabad" || nk.Company != "Contoso" || strings.Contains(nk.URL, "?") {
		t.Errorf("naukri: %+v", nk)
	}
	if len(*got) != len(webSites) {
		t.Errorf("want one request per site, got %v", *got)
	}

	no := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	t.Cleanup(no.Close)
	for addr, want := range map[string]string{"": "SEARXNG_URL", "localhost:8080": "web address", no.URL: "search.formats"} {
		q.Key = func(string) string { return addr }
		if _, err := Feeds["web-search"].Search(context.Background(), c, q); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("SEARXNG_URL=%q: %v", addr, err)
		}
	}
}
