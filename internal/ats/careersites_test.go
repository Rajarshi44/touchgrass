package ats

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

func TestCareerSites(t *testing.T) {
	publicGap = 0
	defer func() { publicGap = time.Second }()
	robots := "User-agent: *\nDisallow: /search-jobs/\n"
	broken := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/robots.txt":
			w.Write([]byte(robots))
		case r.URL.Path == "/sitemap.xml":
			w.Write([]byte("\ufeff" + `<?xml version="1.0"?><sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><sitemap><loc>` + srv.URL + `/s1.xml</loc></sitemap>` + map[bool]string{true: `<sitemap><loc>` + srv.URL + `/gone.xml</loc></sitemap>`}[broken] + `<sitemap><loc>https://elsewhere.example/s.xml</loc></sitemap></sitemapindex>`))
		case r.URL.Path == "/s1.xml":
			w.Write([]byte(`<urlset><url><loc>` + srv.URL + `/job/hyderabad/senior-data-analyst-ii/34088/105233965904</loc></url><url><loc>` + srv.URL + `/job/hyderabad/senior-data-analyst-ii/34088/105233965904</loc></url>
				<url><loc>` + srv.URL + `/careers/job/1970393-customer-success-manager-czech-republic-prague?domain=x.com</loc></url><url><loc>` + srv.URL + `/category/nursing-jobs/34088/81388/1</loc></url></urlset>`))
		case strings.HasPrefix(r.URL.Path, "/job/"):
			w.Write([]byte(`<html><script type="application/ld+json">{"@type":"JobPosting","title":"Senior Data Analyst II","description":"<p>Build reports in SQL for the claims team.</p>","jobLocation":{"@type":"Place","address":{"addressLocality":"Hyderabad","addressCountry":"IN"}}}</script></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := careerSiteURL
	careerSiteURL = func(string) string { return srv.URL }
	defer func() { careerSiteURL = old }()
	ctx, c := context.Background(), NewClient(5*time.Second)
	ps, err := careerSite{}.List(ctx, c, "careers.example.com", "Example")
	p := one(t, ps, err, 2)
	if p.Title != "Senior Data Analyst II" || p.Location != "Hyderabad" || ps[1].Title != "Customer Success Manager" || ps[1].Location != "Prague, Czech Republic" && ps[1].Location != "Prague, Czechia" {
		t.Errorf("%+v", ps)
	}
	if d, err := (careerSite{}).Describe(ctx, c, p); err != nil || !strings.Contains(d, "claims team") || !strings.Contains(d, "Hyderabad") {
		t.Errorf("%q %v", d, err)
	}
	if _, err := (careerSite{}).Describe(ctx, c, Posting{URL: srv.URL + "/gone"}); err != ErrNotFound {
		t.Errorf("a page that is gone: %v", err)
	}
	robots = "User-agent: *\nDisallow: /job/\n"
	if ps, err := (careerSite{}).List(ctx, c, "careers.example.com", "Example"); err != nil || len(ps) != 1 || !strings.Contains(ps[0].URL, "/careers/job/") {
		t.Errorf("each job is read only where the rules allow it: %+v %v", ps, err)
	}
	robots, broken = "", true
	if ps, err := (careerSite{}).List(ctx, c, "careers.example.com", "Example"); !errors.Is(err, ErrPart) || len(ps) != 2 || Enough(err) != nil {
		t.Errorf("a site map that can't be read makes it a part: %d %v", len(ps), err)
	}
	robots = "User-agent: *\nDisallow: /\n"
	if _, err := (careerSite{}).List(ctx, c, "careers.example.com", "Example"); err == nil {
		t.Error("read a site that asks programs to stay out")
	}
}

func TestRobotsRules(t *testing.T) {
	for robots, closed := range map[string]bool{
		"":                                 false,
		"User-agent: *\nDisallow:":         false,
		"User-agent: *\nDisallow: /":       true,
		"User-agent: *\nDisallow: /job/\n": false, // the other kind of page stays open
		"User-agent: *\nDisallow: /\nAllow: /careers\n":              false,
		"User-agent: BadBot\nDisallow: /\n\nUser-agent: *\nAllow: /": false,
		"User-agent: a\nUser-agent: *\nDisallow: /":                  true,
	} {
		if got := closedTo(robots, "/job/", "/careers/job/"); got != closed {
			t.Errorf("%q: %v", robots, got)
		}
	}
}

func TestNewestBoards(t *testing.T) {
	srv, _ := fakeSite(t, map[string]string{
		"/rip/acme/jobs":    `[{"uuid":"u1","name":"Engineer","url":"https://ats.rippling.com/acme/jobs/u1","workLocation":{"label":"Pune, India"}},{"uuid":"u1","name":"Engineer","url":"https://ats.rippling.com/acme/jobs/u1","workLocation":{"label":"Remote (India)"}}]`,
		"/rip/acme/jobs/u1": `{"uuid":"u1","description":{"company":"<p>We pay people.</p>","role":"<p>Write Go.</p>"}}`,
		"/gem/acme":         `[{"absolute_url":"https://jobs.gem.com/acme/am9i","content":"<p>Lead</p>","first_published_at":"2026-03-05T00:36:12.573Z","location":{"name":"Berlin, Germany"},"location_type":"hybrid","title":"Manager"}]`,
		"/man/acme/jobs/":   `{"count":1,"next":null,"results":[{"hash":"L9Y","position_name":"Marketing Intern","description":"<p>SEO</p>","country":"Thailand","location_display":"Bangkok, Thailand"}]}`,
	})
	r, g, m := ripplingURL, gemURL, manatalURL
	ripplingURL, gemURL, manatalURL = srv.URL+"/rip/", srv.URL+"/gem/", srv.URL+"/man/"
	defer func() { ripplingURL, gemURL, manatalURL = r, g, m }()
	ctx, c := context.Background(), NewClient(5*time.Second)
	ps, err := Providers["rippling"].List(ctx, c, "acme", "Acme")
	p := one(t, ps, err, 1)
	if p.Location != "Pune, India · Remote (India)" || !p.Remote {
		t.Errorf("rippling: %+v", p)
	}
	if d, err := Providers["rippling"].(Describer).Describe(ctx, c, p); err != nil || !strings.HasPrefix(d, "Write Go.") {
		t.Errorf("rippling text: %q %v", d, err)
	}
	ps, err = Providers["gem"].List(ctx, c, "acme", "Acme")
	if p = one(t, ps, err, 1); p.ExternalID != "am9i" || p.PostedAt == nil || p.Remote || p.Description != "Lead" {
		t.Errorf("gem: %+v", p)
	}
	ps, err = Providers["manatal"].List(ctx, c, "acme", "Acme")
	if p = one(t, ps, err, 1); p.URL != "https://www.careers-page.com/acme/job/L9Y" || p.Location != "Bangkok, Thailand" {
		t.Errorf("manatal: %+v", p)
	}
	for link, want := range map[string]Ref{
		"https://ats.rippling.com/en-GB/acme/jobs/u1":                                          {ATS: "rippling", Board: "acme", JobID: "u1"},
		"https://jobs.gem.com/acme/am9i":                                                       {ATS: "gem", Board: "acme", JobID: "am9i"},
		"https://www.careers-page.com/acme/job/L9Y":                                            {ATS: "manatal", Board: "acme", JobID: "L9Y"},
		"https://jobs.citi.com/job/pune/data-analyst/287/90123456789":                          {ATS: "careersite", Board: "jobs.citi.com", JobID: "90123456789"},
		"https://apply.careers.microsoft.com/careers/job/19703-analyst-india-pune?domain=x.co": {ATS: "careersite", Board: "apply.careers.microsoft.com", JobID: "19703"},
	} {
		if got, ok := Detect(link); !ok || got != want {
			t.Errorf("%s: %+v", link, got)
		}
	}
}

func TestPlaceInTheAddress(t *testing.T) {
	for link, want := range map[string][2]string{
		"/careers/job/1-senior-engineer-united-states-georgia-atlanta": {"Senior Engineer", "Georgia Atlanta, United States"},
		"/careers/job/1-india-sales-manager-united-kingdom-london":     {"India Sales Manager", "London, United Kingdom"},
		"/careers/job/1-data-analyst-india-karnataka-bangalore":        {"Data Analyst", "Karnataka Bangalore, India"},
		"/careers/job/1-data-analyst":                                  {"Data Analyst", ""},
		"/en/job/bad-homburg/it-manager/3193/42523733568":              {"IT Manager", "Bad Homburg"},
		"/job/guangzhou/%e7%be%8e%e5%ae%b9/3456/47503196544":           {"美容", "Guangzhou"},
	} {
		p, ok := fromLink("https://x.example" + link)
		if !ok || p.Title != want[0] || p.Location != want[1] {
			t.Errorf("%s: %q in %q", link, p.Title, p.Location)
		}
	}
	for want, in := range map[string][5]any{
		"":                       {"USD", nil, nil, nil, "YEAR"},
		"USD 50000–70000 YEAR":   {"USD", 50000.0, 70000.0, nil, "YEAR"},
		"USD from 50000 YEAR":    {"USD", 50000.0, nil, nil, "YEAR"},
		"EUR 14.5 HOUR":          {"EUR", nil, nil, 14.5, "HOUR"},
		"£30,291 per annum YEAR": {"GBP", nil, nil, "£30,291 per annum", "YEAR"},
	} {
		if got := payRange(in[0].(string), in[1], in[2], in[3], in[4].(string)); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

func TestLikelyCountry(t *testing.T) {
	var ps []Posting
	for range 20 {
		ps = append(ps, Posting{Location: "Chicago"})
	}
	ps = append(ps, Posting{Location: "Hyderabad"}, Posting{Location: "Lawrenceville"})
	likelyCountry(ps)
	if got := ps[21].Location; got != "Lawrenceville (probably United States)" || places.Of(got) != "united states" || ps[20].Location != "Hyderabad" {
		t.Errorf("%q, %q", got, ps[20].Location)
	}
	few := []Posting{{Location: "Chicago"}, {Location: "Kleinstadt"}}
	if likelyCountry(few); few[1].Location != "Kleinstadt" {
		t.Errorf("guessed from one town: %q", few[1].Location)
	}
}
