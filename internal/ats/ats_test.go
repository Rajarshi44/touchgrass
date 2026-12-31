package ats

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDetect(t *testing.T) {
	cases := map[string]Ref{
		"https://boards.greenhouse.io/acme/jobs/123":                                 {"greenhouse", "acme", "123"},
		"https://job-boards.greenhouse.io/acme":                                      {"greenhouse", "acme", ""},
		"https://boards.greenhouse.io/embed/job_board?for=acme&token=55":             {"greenhouse", "acme", "55"},
		"https://jobs.lever.co/acme/0a1b-2c3d":                                       {"lever", "acme", "0a1b-2c3d"},
		"https://jobs.ashbyhq.com/Acme/9f8e":                                         {"ashby", "Acme", "9f8e"},
		"https://jobs.smartrecruiters.com/AcmeCorp/7443-software-intern":             {"smartrecruiters", "AcmeCorp", "7443"},
		"https://acme.recruitee.com/o/backend-intern":                                {"recruitee", "acme", "backend-intern"},
		"https://apply.workable.com/acme/j/AB12CD/":                                  {"workable", "acme", "AB12CD"},
		"https://acme.wd5.myworkdayjobs.com/en-US/External/job/Pune/SWE-Intern_R123": {"workday", "acme.wd5.myworkdayjobs.com/External", "job/Pune/SWE-Intern_R123"},
		"https://acme.wd1.myworkdayjobs.com/Careers":                                 {"workday", "acme.wd1.myworkdayjobs.com/Careers", ""},
	}
	for u, want := range cases {
		got, ok := Detect(u)
		if !ok || got != want {
			t.Errorf("Detect(%s) = %+v %v, want %+v", u, got, ok, want)
		}
	}
	if _, ok := Detect("https://example.com/careers"); ok {
		t.Error("unknown site should not be detected")
	}
}

func serve(t *testing.T, routes map[string]any) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for prefix, body := range routes {
			if strings.HasPrefix(r.URL.Path, prefix) {
				if s, ok := body.(string); ok {
					w.Write([]byte(s))
				} else {
					json.NewEncoder(w).Encode(body)
				}
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestGreenhouse(t *testing.T) {
	srv := serve(t, map[string]any{"/v1/boards/acme/jobs": `{"jobs":[{"id":7,"title":" SWE Intern ","absolute_url":"https://boards.greenhouse.io/acme/jobs/7","updated_at":"2026-12-01T10:00:00-05:00","location":{"name":"Remote - India"},"content":"&lt;p&gt;Build &lt;b&gt;Go&lt;/b&gt; services&lt;/p&gt;&lt;ul&gt;&lt;li&gt;Learn&lt;/li&gt;&lt;/ul&gt;"}]}`})
	old := GreenhouseBase
	GreenhouseBase = srv.URL
	defer func() { GreenhouseBase = old }()
	ps, err := Providers["greenhouse"].List(context.Background(), NewClient(5*time.Second), "acme", "Acme")
	if err != nil || len(ps) != 1 {
		t.Fatal(ps, err)
	}
	p := ps[0]
	if p.Title != "SWE Intern" || !p.Remote || p.ExternalID != "7" || p.PostedAt == nil {
		t.Fatalf("%+v", p)
	}
	if p.Description != "Build Go services\n\n- Learn" {
		t.Fatalf("description %q", p.Description)
	}
}

func TestLeverAndAshby(t *testing.T) {
	srv := serve(t, map[string]any{
		"/v0/postings/acme":           `[{"id":"a1","text":"Backend Engineer","hostedUrl":"https://jobs.lever.co/acme/a1","applyUrl":"https://jobs.lever.co/acme/a1/apply","createdAt":1765000000000,"workplaceType":"remote","descriptionPlain":"Intro","categories":{"location":"Bengaluru"},"lists":[{"text":"Requirements","content":"<li>Go</li>"}],"salaryRange":{"currency":"INR","interval":"per-year-salary","min":1200000,"max":1800000}}]`,
		"/posting-api/job-board/acme": `{"jobs":[{"id":"b1","title":"AI Engineer","location":"London","isRemote":false,"publishedAt":"2026-12-10T00:00:00Z","jobUrl":"https://jobs.ashbyhq.com/acme/b1","descriptionPlain":"Hi","isListed":true,"compensation":{"compensationTierSummary":"£60K – £80K"}},{"id":"b2","title":"Hidden","isListed":false}]}`,
	})
	oldL, oldA := LeverBase, AshbyBase
	LeverBase, AshbyBase = srv.URL, srv.URL
	defer func() { LeverBase, AshbyBase = oldL, oldA }()
	c := NewClient(5 * time.Second)
	lp, err := Providers["lever"].List(context.Background(), c, "acme", "Acme")
	if err != nil || len(lp) != 1 || !lp[0].Remote || !strings.Contains(lp[0].Description, "Requirements\n- Go") || !strings.Contains(lp[0].Salary, "INR") {
		t.Fatalf("lever %+v %v", lp, err)
	}
	ap, err := Providers["ashby"].List(context.Background(), c, "acme", "Acme")
	if err != nil || len(ap) != 1 || ap[0].Salary != "£60K – £80K" {
		t.Fatalf("ashby %+v %v", ap, err)
	}
}

func TestBoardNotFound(t *testing.T) {
	srv := serve(t, map[string]any{})
	old := GreenhouseBase
	GreenhouseBase = srv.URL
	defer func() { GreenhouseBase = old }()
	_, err := Providers["greenhouse"].List(context.Background(), NewClient(5*time.Second), "nope", "Nope")
	if err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestWorkday(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/External/jobs") {
			json.NewDecoder(r.Body).Decode(&gotBody)
			w.Write([]byte(`{"total":1,"jobPostings":[{"title":"Software Engineer Intern","externalPath":"/job/Pune/SWE-Intern_R1","locationsText":"Pune, India","postedOn":"Posted 3 Days Ago","bulletFields":["R1"]}]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/External/job/Pune/SWE-Intern_R1") {
			w.Write([]byte(`{"jobPostingInfo":{"jobDescription":"<p>Hello <b>intern</b></p>"}}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	oldScheme := workdayScheme
	workdayScheme = "http"
	defer func() { workdayScheme = oldScheme }()
	host := strings.TrimPrefix(srv.URL, "http://")
	board := host + "/External"
	c := NewClient(5 * time.Second)
	ps, err := Providers["workday"].List(context.Background(), c, board, "Acme")
	if err != nil || len(ps) != 1 {
		t.Fatal(ps, err)
	}
	if gotBody["limit"].(float64) != 20 {
		t.Fatalf("body %v", gotBody)
	}
	p := ps[0]
	if p.URL != "http://"+host+"/External/job/Pune/SWE-Intern_R1" || p.PostedAt == nil {
		t.Fatalf("%+v", p)
	}
	d, err := Providers["workday"].(Describer).Describe(context.Background(), c, p)
	if err != nil || d != "Hello intern" {
		t.Fatalf("describe %q %v", d, err)
	}
	if _, tenant, site, _ := splitWorkday("acme.wd5.myworkdayjobs.com/en-US/External"); tenant != "acme" || site != "External" {
		t.Fatal(tenant, site)
	}
}

func TestWorkdayPosted(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if d := workdayPosted("Posted Today", now); d == nil || d.Day() != 19 {
		t.Fatal(d)
	}
	if d := workdayPosted("Posted 30+ Days Ago", now); d == nil || d.Day() != 19 || d.Month() != 11 {
		t.Fatal(d)
	}
	if workdayPosted("", now) != nil {
		t.Fatal("empty")
	}
}

func TestJobPostingJSONLD(t *testing.T) {
	page := `<html><head><title>x</title><script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"Organization"},{"@type":"JobPosting","title":"Data Engineer","datePosted":"2026-12-01","description":"&lt;p&gt;Pipelines&lt;/p&gt;","hiringOrganization":{"name":"Acme"},"jobLocation":{"@type":"Place","address":{"addressLocality":"Hyderabad","addressCountry":"IN"}},"baseSalary":{"currency":"INR","value":{"minValue":1000000,"maxValue":1500000,"unitText":"YEAR"}}}]}</script></head><body></body></html>`
	srv := serve(t, map[string]any{"/job": page})
	p, err := FetchPage(context.Background(), NewClient(5*time.Second), srv.URL+"/job")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Data Engineer" || p.Company != "Acme" || p.Location != "Hyderabad, IN" || p.Description != "Pipelines" || !strings.Contains(p.Salary, "INR") {
		t.Fatalf("%+v", p)
	}
}
