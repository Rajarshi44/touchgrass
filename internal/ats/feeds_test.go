package ats

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSite serves canned replies by path prefix and records the queries it got.
func fakeSite(t *testing.T, routes map[string]string) (*httptest.Server, *[]string) {
	t.Helper()
	var got []string
	var mu sync.Mutex // some sources ask several things at once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		best := ""
		for prefix := range routes { // longest matching prefix wins
			if strings.HasPrefix(r.URL.Path, prefix) && len(prefix) > len(best) {
				best = prefix
			}
		}
		if best == "" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(routes[best]))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func withBase(t *testing.T, name, url string) {
	old := FeedBase[name]
	FeedBase[name] = url
	t.Cleanup(func() { FeedBase[name] = old })
}

func one(t *testing.T, posts []Posting, err error, want int) Posting {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != want {
		t.Fatalf("got %d postings, want %d: %+v", len(posts), want, posts)
	}
	return posts[0]
}

func TestFeedsParse(t *testing.T) {
	ctx := context.Background()
	c := NewClient(5 * time.Second)
	q := Query{Keywords: []string{"software engineer intern"}, Countries: []string{"in"}, Key: func(k string) string {
		return map[string]string{"ADZUNA_APP_ID": "id1", "ADZUNA_APP_KEY": "sekret"}[k]
	}}

	srv, got := fakeSite(t, map[string]string{
		"/Summer2027-Internships/": `[{"company_name":"Acme","title":"SWE Intern","url":"https://jobs.lever.co/acme/1","locations":["Bengaluru, India"],"active":true,"is_visible":true,"date_posted":1797000000,"sponsorship":"Offers Sponsorship","category":"Software","terms":["Summer 2027"]},
			{"company_name":"Old","title":"Closed Intern","url":"https://x/2","active":false},
			{"company_name":"Hidden","title":"Hidden Intern","url":"https://x/3","active":true,"is_visible":false}]`,
		"/en/search.json":   `{"jobs":[{"title":"SDE Intern","normalized_location":"Bengaluru, Karnataka, IND","job_path":"/en/jobs/1/sde-intern","posted_date":"December 14, 2026","description":"<p>Build things in Java</p>","basic_qualifications":"- CS degree"}]}`,
		"/search_by_date":   `{"hits":[{"objectID":"99","title":"Ask HN: Who wants to be hired? (December 2026)"},{"objectID":"100","title":"Ask HN: Who is hiring? (December 2026)"}]}`,
		"/items/100":        `{"children":[{"id":7,"text":"Acme Robotics | Backend Engineer (Go) | Remote (EU) | Full-time<p>We build robots.","created_at":"2026-12-01T16:02:00.000Z"},{"id":8,"text":""},{"id":9,"text":"no pipes here, just chatter"}]}`,
		"/remote-jobs":      `{"jobs":[{"url":"https://remotive.com/remote-jobs/1","title":"Frontend Developer","company_name":"Beta","publication_date":"2026-12-17T08:53:56","candidate_required_location":"Worldwide","salary":"$50k","description":"<p>React</p>"}]}`,
		"/rok":              `[{"legal":"terms"},{"position":"Go Developer","company":"Gamma","location":"","tags":["go"],"description":"<p>Go</p>","url":"https://remoteok.com/remote-jobs/1","date":"2026-12-17T16:52:19+00:00","salary_max":90000,"salary_min":60000}]`,
		"/search":           `{"jobs":[{"title":"Data Engineer","companyName":"Delta","locationRestrictions":["India"],"description":"<p>Spark</p>","pubDate":1795826271,"guid":"https://himalayas.app/companies/delta/jobs/de"}]}`,
		"/jobs":             `{"jobs":[{"url":"https://jobicy.com/jobs/1","jobTitle":"Python Developer","companyName":"Eps","jobGeo":"APAC","pubDate":"2026-12-18T17:42:55+00:00","jobDescription":"<p>Python</p>"}]}`,
		"/remote-jobs.rss":  `<?xml version="1.0"?><rss><channel><item><title>Zeta: Full Stack Engineer</title><region>Anywhere in the World</region><description>&lt;p&gt;Node&lt;/p&gt;</description><pubDate>Thu, 17 Dec 2026 10:00:00 +0000</pubDate><link>https://weworkremotely.com/remote-jobs/zeta-fse</link></item><item><title>no colon</title></item></channel></rss>`,
		"/exposed_jobs/":    `[{"url":"https://www.workingnomads.com/job/go/1/","title":"SRE","description":"<p>k8s</p>","company_name":"Eta","location":"Anywhere","pub_date":"2026-12-17T04:16:56-05:00"}]`,
		"/job-board-api":    `{"data":[{"company_name":"Theta GmbH","title":"Werkstudent Software","description":"<p>Java</p>","remote":true,"url":"https://www.arbeitnow.com/jobs/1","location":"Berlin","created_at":1797624033}]}`,
		"/jobs/in/search/1": `{"results":[{"id":"a1","title":"<strong>Software</strong> Engineer Intern","description":"Python and SQL","redirect_url":"https://www.adzuna.in/land/ad/a1","created":"2026-12-10T10:00:00Z","company":{"display_name":"Iota"},"location":{"display_name":"Pune, Maharashtra"}}]}`,
	})
	for _, n := range []string{"simplify", "hn", "remotive", "himalayas", "jobicy", "arbeitnow", "weworkremotely", "workingnomads", "amazon", "adzuna"} {
		withBase(t, n, srv.URL)
	}
	withBase(t, "remoteok", srv.URL+"/rok")

	p, err := Feeds["simplify-internships"].Search(ctx, c, q)
	s := one(t, p, err, 1)
	if s.Company != "Acme" || s.Location != "Bengaluru, India" || len(s.Flags) != 1 || s.Flags[0] != "sponsors-visa" || s.PostedAt == nil {
		t.Fatalf("simplify: %+v", s)
	}

	p, err = Feeds["amazon"].Search(ctx, c, q)
	s = one(t, p, err, 1)
	if s.Company != "Amazon" || !strings.HasSuffix(s.URL, "/en/jobs/1/sde-intern") || !strings.Contains(s.Description, "CS degree") || s.PostedAt == nil {
		t.Fatalf("amazon: %+v", s)
	}

	p, err = Feeds["hn"].Search(ctx, c, q)
	s = one(t, p, err, 1)
	if s.Company != "Acme Robotics" || s.Title != "Backend Engineer (Go)" || !s.Remote || !strings.Contains(s.URL, "item?id=7") {
		t.Fatalf("hn: %+v", s)
	}

	checks := []struct{ feed, company, title string }{
		{"remotive", "Beta", "Frontend Developer"},
		{"remoteok", "Gamma", "Go Developer"},
		{"himalayas", "Delta", "Data Engineer"},
		{"jobicy", "Eps", "Python Developer"},
		{"weworkremotely", "Zeta", "Full Stack Engineer"},
		{"workingnomads", "Eta", "SRE"},
		{"adzuna", "Iota", "Software Engineer Intern"},
	}
	for _, ck := range checks {
		p, err := Feeds[ck.feed].Search(ctx, c, q)
		s := one(t, p, err, 1)
		if s.Company != ck.company || s.Title != ck.title || s.URL == "" || s.Source != ck.feed {
			t.Fatalf("%s: %+v", ck.feed, s)
		}
	}
	// arbeitnow pages until a page comes back empty; the fake serves the same page, so two.
	p, err = Feeds["arbeitnow"].Search(ctx, c, q)
	if err != nil || len(p) != 2 || p[0].Company != "Theta GmbH" || !p[0].Remote {
		t.Fatalf("arbeitnow: %v %+v", err, p)
	}

	joined := strings.Join(*got, "\n")
	for _, want := range []string{"normalized_country_code%5B%5D=IND", "base_query=software+engineer+intern", "what=software+engineer+intern", "tag=software+engineer+intern"} {
		if !strings.Contains(joined, want) {
			t.Errorf("no request with %q in:\n%s", want, joined)
		}
	}
}

func TestAdzunaNeedsKeyAndHidesIt(t *testing.T) {
	_, err := Feeds["adzuna"].Search(context.Background(), NewClient(time.Second), Query{Key: func(string) string { return "" }})
	if err == nil || !strings.Contains(err.Error(), "ADZUNA_APP_ID") {
		t.Fatalf("want a missing-key error, got %v", err)
	}
	if e := redactKey(errFake("https://x?app_key=sekret: HTTP 401"), "sekret"); strings.Contains(e.Error(), "sekret") {
		t.Fatal("key leaked into the error")
	}
}

type errFake string

func (e errFake) Error() string { return string(e) }

func TestSplitHNHeader(t *testing.T) {
	cases := []struct{ in, company, title string }{
		{"Tasig | Founding engineer, as an owner | REMOTE (US) | 2027", "Tasig", "Founding engineer, as an owner"},
		{"Foo (YC W24) | NYC | Senior Frontend Engineer | Onsite", "Foo", "Senior Frontend Engineer"},
		{"Bar | https://bar.com | Remote", "Bar", "https://bar.com"},
		{"just text", "", ""},
	}
	for _, c := range cases {
		co, ti, _ := splitHNHeader(c.in)
		if co != c.company || ti != c.title {
			t.Errorf("%q → %q / %q", c.in, co, ti)
		}
	}
}

func TestHNLocationHoldsOnlyPlaces(t *testing.T) {
	for in, want := range map[string]string{
		"Grist Labs | Software Engineer | Full-time | NYC OR REMOTE | $100k-$120k + equity":                                   "NYC OR REMOTE",
		"Qualcomm | Canada | Full Time | Engineer | Remote(Canada) | QEMU":                                                    "Canada · Remote(Canada)",
		"Mesmer | Founding Engineer | Berlin | ONSITE | VISA + relocation | €100–140k + 0.5–1% equity":                        "Berlin · ONSITE",
		"Mary & Pip | Full-Stack Software Engineer | REMOTE US | Nodejs, React Native, AWS, Postgres SQL, Plaid integrations": "REMOTE US",
		"Acme | Engineer | Smallville | Full-time":                                                                            "Smallville",
		"outGoing | Software Engineer | Full-time":                                                                            "",
	} {
		if _, _, got := splitHNHeader(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

func TestCountryCodesAndSlugs(t *testing.T) {
	if got := strings.Join(CountryCodes("Kolkata, India", "Remote", "London"), ","); got != "in,gb" {
		t.Fatalf("CountryCodes: %s", got)
	}
	if got := strings.Join(Slugs("Scale AI, Inc."), ","); got != "scaleaiinc,scale-ai-inc,scale" {
		t.Fatalf("Slugs: %s", got)
	}
	for _, n := range DefaultFeeds() {
		if len(Feeds[n].Keys()) > 0 {
			t.Fatalf("default feed %s needs a key", n)
		}
	}
}

func TestNewBoards(t *testing.T) {
	ctx := context.Background()
	c := NewClient(5 * time.Second)
	srv, _ := fakeSite(t, map[string]string{
		"/hcmRestApi/resources/latest/recruitingCEJobRequisitions":       `{"items":[{"TotalJobsCount":1,"requisitionList":[{"Id":"2164","Title":"Software Intern","PostedDate":"2026-12-18","PrimaryLocation":"Pune, India"}]}]}`,
		"/hcmRestApi/resources/latest/recruitingCEJobRequisitionDetails": `{"items":[{"ExternalDescriptionStr":"<p>Write Go</p>","ExternalQualificationsStr":"<p>Students</p>"}]}`,
		"/T1/JobBoard/B1/JobBoardView/LoadSearchResults":                 `{"totalCount":1,"opportunities":[{"Id":"o1","Title":"Data Analyst","PostedDate":"2026-12-18T19:15:24.202Z","Locations":[{"Address":{"City":"Austin","State":{"Code":"TX"},"Country":{"Name":"United States"}}}]}]}`,
		"/careers/list":       `{"result":[{"id":"152","jobOpeningName":"Backend Developer","isRemote":true,"atsLocation":{"city":"Kolkata","country":"India"}}]}`,
		"/careers/152/detail": `{"result":{"jobOpening":{"description":"<p>Node and Postgres</p>"}}}`,
		"/xml":                `<?xml version="1.0"?><workzag-jobs><position><id>9</id><office>Munich</office><name>Working Student Engineering</name><createdAt>2026-12-01T10:00:00+00:00</createdAt><jobDescriptions><jobDescription><name>Your tasks</name><value>&lt;p&gt;Python&lt;/p&gt;</value></jobDescription></jobDescriptions></position></workzag-jobs>`,
	})
	host := strings.TrimPrefix(srv.URL, "http://")
	oldScheme, oldB, oldP := boardScheme, bambooURL, personioURL
	boardScheme = "http"
	bambooURL = func(b string) string { return srv.URL + "/careers" }
	personioURL = func(b string) string { return srv.URL }
	t.Cleanup(func() { boardScheme, bambooURL, personioURL = oldScheme, oldB, oldP })

	p, err := Providers["oracle"].List(ctx, c, host+"/CX_1", "Acme")
	s := one(t, p, err, 1)
	if s.Title != "Software Intern" || !strings.HasSuffix(s.URL, "/sites/CX_1/job/2164") {
		t.Fatalf("oracle: %+v", s)
	}
	if d, err := Providers["oracle"].(Describer).Describe(ctx, c, s); err != nil || !strings.Contains(d, "Write Go") || !strings.Contains(d, "Students") {
		t.Fatalf("oracle describe: %q %v", d, err)
	}
	p, err = Providers["ukg"].List(ctx, c, host+"/T1/B1", "Acme")
	s = one(t, p, err, 1)
	if s.Location != "Austin, TX, United States" || !strings.Contains(s.URL, "opportunityId=o1") {
		t.Fatalf("ukg: %+v", s)
	}
	p, err = Providers["bamboohr"].List(ctx, c, "acme", "Acme")
	s = one(t, p, err, 1)
	if !s.Remote || s.Location != "Kolkata, India" {
		t.Fatalf("bamboohr: %+v", s)
	}
	if d, err := Providers["bamboohr"].(Describer).Describe(ctx, c, s); err != nil || !strings.Contains(d, "Postgres") {
		t.Fatalf("bamboohr describe: %q %v", d, err)
	}
	p, err = Providers["personio"].List(ctx, c, "acme", "Acme")
	s = one(t, p, err, 1)
	if s.Title != "Working Student Engineering" || !strings.Contains(s.Description, "Python") || !strings.HasSuffix(s.URL, "/job/9") {
		t.Fatalf("personio: %+v", s)
	}
}

func TestDetectNewBoards(t *testing.T) {
	cases := map[string]Ref{
		"https://ewvl.fa.us8.oraclecloud.com/hcmUI/CandidateExperience/en/sites/CX_1/job/2164":         {ATS: "oracle", Board: "ewvl.fa.us8.oraclecloud.com/CX_1", JobID: "2164"},
		"https://recruiting2.ultipro.com/MEL1001MEL/JobBoard/d5ff/OpportunityDetail?opportunityId=c99": {ATS: "ukg", Board: "recruiting2.ultipro.com/MEL1001MEL/d5ff", JobID: "c99"},
		"https://calpionplutus.bamboohr.com/careers/310/":                                              {ATS: "bamboohr", Board: "calpionplutus", JobID: "310"},
		"https://acme.jobs.personio.de/job/123?language=en":                                            {ATS: "personio", Board: "acme", JobID: "123"},
	}
	for u, want := range cases {
		if got, ok := Detect(u); !ok || got != want {
			t.Errorf("%s → %+v", u, got)
		}
	}
}

func TestAggregators(t *testing.T) {
	srv, got := fakeSite(t, map[string]string{
		"/search-v2":   `{"status":"OK","data":{"jobs":[{"job_id":"j1","job_title":"Software Engineer Intern","employer_name":"Northwind","job_publisher":"LinkedIn","job_apply_link":"https://www.linkedin.com/jobs/view/1","job_apply_is_direct":false,"apply_options":[{"publisher":"Northwind Careers","apply_link":"https://northwind.example/jobs/1","is_direct":true}],"job_description":"Go and SQL","job_is_remote":null,"job_posted_at_timestamp":1796000000,"job_location":"Pune, Maharashtra","job_country":"IN","job_min_salary":null,"job_max_salary":null}],"cursor":null}}`,
		"/search.json": `{"jobs_results":[{"title":"Backend Developer","company_name":"Fabrikam","location":"Bengaluru, Karnataka","via":"via Naukri.com","description":"Python","detected_extensions":{"posted_at":"4 days ago","salary":"10L a year"},"apply_options":[{"title":"Naukri.com","link":"https://www.naukri.com/job-listings-x-1"}],"job_id":"g1"}]}`,
		"/api/":        `{"totalCount":1,"jobs":[{"id":-7001234567890123456,"title":"Data <b>Analyst</b>","location":"Kolkata","snippet":"SQL &amp; Excel","salary":"","source":"indeed.com","type":"Full-time","link":"https://in.jooble.org/jdp/1","company":"Contoso","updated":"2026-12-10T10:00:00.0000000"}]}`,
		"/search":      `{"results":[{"jobId":42,"employerName":"Tailspin","jobTitle":"Junior Developer","locationName":"London","minimumSalary":30000,"maximumSalary":35000,"currency":"GBP","date":"10/12/2026","jobDescription":"C#","jobUrl":"https://www.reed.co.uk/jobs/x/42"}]}`,
	})
	withBase(t, "jsearch", srv.URL)
	withBase(t, "google-jobs", srv.URL)
	withBase(t, "jooble", srv.URL+"/%sapi")
	withBase(t, "reed", srv.URL)
	keys := map[string]string{"JSEARCH_API_KEY": "k1", "SERPAPI_API_KEY": "k2", "JOOBLE_API_KEY": "k3", "REED_API_KEY": "k4"}
	q := Query{Keywords: []string{"software engineer"}, Countries: []string{"in"}, Key: func(k string) string { return keys[k] }}
	c := NewClient(5 * time.Second)

	p := one(t, mustSearch(t, "jsearch", c, q), nil, 1)
	if p.Company != "Northwind" || p.ApplyURL != "https://northwind.example/jobs/1" || len(p.Flags) != 1 || p.Flags[0] != "via:LinkedIn" || p.PostedAt == nil || !strings.HasSuffix(p.Location, "IN") {
		t.Errorf("jsearch: %+v", p)
	}
	p = one(t, mustSearch(t, "google-jobs", c, q), nil, 1)
	if p.URL != "https://www.naukri.com/job-listings-x-1" || p.Flags[0] != "via:Naukri.com" || p.PostedAt == nil || p.Salary != "10L a year" {
		t.Errorf("google-jobs: %+v", p)
	}
	p = one(t, mustSearch(t, "jooble", c, q), nil, 1)
	if p.Title != "Data Analyst" || p.Description != "SQL & Excel" || p.Flags[0] != "via:indeed.com" || p.PostedAt == nil {
		t.Errorf("jooble: %+v", p)
	}
	p = one(t, mustSearch(t, "reed", c, q), nil, 1)
	if p.Company != "Tailspin" || p.Location != "London, United Kingdom" || p.PostedAt == nil || p.PostedAt.Month() != 12 || !strings.Contains(p.Salary, "GBP") {
		t.Errorf("reed: %+v", p)
	}
	joined := strings.Join(*got, "\n")
	for _, want := range []string{"country=in", "engine=google_jobs", "gl=in", "POST /api/k3", "keywords=software+engineer"} {
		if !strings.Contains(joined, want) {
			t.Errorf("no request with %q in:\n%s", want, joined)
		}
	}
	for _, n := range []string{"jsearch", "google-jobs", "jooble", "reed"} {
		if _, err := Feeds[n].Search(context.Background(), c, Query{Key: func(string) string { return "" }}); err == nil || !strings.Contains(err.Error(), "ai-keys.env") {
			t.Errorf("%s without a key: %v", n, err)
		}
	}
}

func mustSearch(t *testing.T, name string, c *Client, q Query) []Posting {
	t.Helper()
	posts, err := Feeds[name].Search(context.Background(), c, q)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return posts
}

func TestSharedIndex(t *testing.T) {
	posted := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Unix()
	ix := Index{Built: time.Now().UTC(), Boards: 2, Jobs: []IndexJob{
		{Source: "greenhouse", Board: "northwind", ID: "1", Company: "Northwind", Title: "Software Engineer, Intern (Summer 2027)", Location: "Pune, India", URL: "https://boards.greenhouse.io/northwind/jobs/1", Posted: posted},
		{Source: "ashby", Board: "fabrikam", Company: "Fabrikam", Title: "Account Executive", URL: "https://jobs.ashbyhq.com/fabrikam/2"},
	}}
	var buf strings.Builder
	if err := WriteIndex(&buf, ix); err != nil {
		t.Fatal(err)
	}
	srv, _ := fakeSite(t, map[string]string{"/jobs.json.gz": buf.String()})
	withBase(t, "index", srv.URL+"/jobs.json.gz")
	c := NewClient(5 * time.Second)
	p := one(t, mustSearch(t, "index", c, Query{Keywords: []string{"software engineer intern", "data analyst"}}), nil, 1)
	if p.Source != "greenhouse" || p.Board != "northwind" || p.Company != "Northwind" || p.PostedAt == nil || p.PostedAt.Unix() != posted {
		t.Errorf("%+v", p)
	}
	// Before the first index is published the download is a 404: that is not an error.
	withBase(t, "index", srv.URL+"/missing.gz")
	if posts, err := Feeds["index"].Search(context.Background(), c, Query{}); err != nil || len(posts) != 0 {
		t.Errorf("unpublished index: %v %v", posts, err)
	}
	if !titleHasAny("Backend Engineer II", []string{"backend engineer"}) || titleHasAny("Engineering Manager", []string{"backend engineer"}) {
		t.Error("titleHasAny")
	}
}

func TestScrapedSources(t *testing.T) {
	for _, n := range DefaultFeeds() {
		if n == "linkedin" || n == "indeed" {
			t.Fatalf("%s must be off unless the user turns it on", n)
		}
	}
	old := scrapePause
	scrapePause = 0
	t.Cleanup(func() { scrapePause = old })
	card := func(id, title, co string) string {
		return `<li><div class="base-card job-search-card" data-entity-urn="urn:li:jobPosting:` + id + `">
<a class="base-card__full-link" href="https://in.linkedin.com/jobs/view/x-` + id + `?position=1&amp;pageNum=0"><span class="sr-only">` + title + `</span></a>
<h3 class="base-search-card__title">
  ` + title + `
</h3><h4 class="base-search-card__subtitle"><a class="hidden-nested-link" href="https://in.linkedin.com/company/x">
  ` + co + `
</a></h4><span class="job-search-card__location"> Pune, India </span>
<time class="job-search-card__listdate" datetime="2026-12-19"> 2 days ago </time></div></li>`
	}
	srv, got := fakeSite(t, map[string]string{
		"/jobs-guest/jobs/api/seeMoreJobPostings/search": card("4501815747", "Software Engineer (Intern)", "Northwind &amp; Co") + card("4501815748", "Backend Developer", "Fabrikam"),
		"/jobs-guest/jobs/api/jobPosting/4501815747":     `<h2 class="top-card-layout__title topcard__title">Software Engineer (Intern)</h2><a class="topcard__org-name-link" href="x"> Northwind </a><span class="topcard__flavor topcard__flavor--bullet"> Pune, India </span><div class="show-more-less-html__markup relative"><p>Build things in <b>Go</b>.</p><ul><li>SQL</li></ul></div>`,
	})
	withBase(t, "linkedin", srv.URL)
	c := NewClient(5 * time.Second)
	q := Query{Keywords: []string{"software engineer"}, Countries: []string{"in"}, Key: func(string) string { return "" }}
	posts := mustSearch(t, "linkedin", c, q)
	if len(posts) != 2 {
		t.Fatalf("linkedin: want 2 postings, got %d: %+v", len(posts), posts)
	}
	p := posts[0]
	if p.Title != "Software Engineer (Intern)" || p.Company != "Northwind & Co" || p.Location != "Pune, India" || p.URL != "https://www.linkedin.com/jobs/view/4501815747" || p.PostedAt == nil || p.Flags[0] != "via:LinkedIn" {
		t.Errorf("linkedin: %+v", p)
	}
	if j := strings.Join(*got, "\n"); !strings.Contains(j, "location=India") || strings.Count(j, "GET ") != 1 {
		t.Errorf("linkedin should ask once for a short page, for India:\n%s", j)
	}
	one, err := FetchOne(context.Background(), c, "https://in.linkedin.com/jobs/view/software-engineer-intern-at-northwind-4501815747?position=1")
	if err != nil || one.Company != "Northwind" || !strings.Contains(one.Description, "Go") || !strings.Contains(one.Description, "SQL") {
		t.Errorf("linkedin posting: %+v %v", one, err)
	}

	// A refusal stops the source with a plain message.
	no := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	t.Cleanup(no.Close)
	withBase(t, "linkedin", no.URL)
	if _, err := Feeds["linkedin"].Search(context.Background(), c, q); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("linkedin refusal: %v", err)
	}

	// Indeed is read through the browser hook; without a browser it says so.
	ReadPage = nil
	if _, err := Feeds["indeed"].Search(context.Background(), c, q); err == nil || !strings.Contains(err.Error(), "browser") {
		t.Errorf("indeed without a browser: %v", err)
	}
	var asked []string
	ReadPage = func(_ context.Context, u, _ string) (json.RawMessage, error) {
		asked = append(asked, u)
		if strings.Contains(u, "viewjob") {
			return json.RawMessage(`{"blocked":false,"ready":true,"title":"Data Analyst","company":"Contoso","location":"Kolkata","description":"SQL and Excel"}`), nil
		}
		return json.RawMessage(`{"blocked":false,"ready":true,"jobs":[{"id":"0123456789abcdef","title":"Data Analyst","company":"Contoso","location":"Kolkata, West Bengal","remote":false,"posted":1797000000000,"salary":"₹30,000 a month","snippet":"SQL and Excel"}]}`), nil
	}
	t.Cleanup(func() { ReadPage = nil })
	posts = mustSearch(t, "indeed", c, q)
	if len(posts) != 1 || posts[0].URL != "https://in.indeed.com/viewjob?jk=0123456789abcdef" || posts[0].Salary == "" || posts[0].PostedAt == nil || posts[0].Flags[0] != "via:Indeed" {
		t.Errorf("indeed: %+v", posts)
	}
	if len(asked) != 1 || !strings.HasPrefix(asked[0], "https://in.indeed.com/jobs?") || !strings.Contains(asked[0], "q=software+engineer") {
		t.Errorf("indeed asked for %v", asked)
	}
	one, err = FetchOne(context.Background(), c, posts[0].URL)
	if err != nil || one.Description != "SQL and Excel" || one.Company != "Contoso" {
		t.Errorf("indeed posting: %+v %v", one, err)
	}
}

func TestCountriesOr(t *testing.T) {
	for _, x := range []struct {
		q    Query
		want string
	}{
		{Query{Home: "ng"}, "ng us gb"}, {Query{Home: "us"}, "us gb"}, {Query{}, "us gb"}, {Query{Home: "ng", Countries: []string{"se"}}, "se"},
	} {
		if got := strings.Join(x.q.countriesOr(3), " "); got != x.want {
			t.Errorf("%+v: %s, want %s", x.q, got, x.want)
		}
	}
}
