package ats

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// madeUpWeb answers like the real systems do, with made-up companies: host and path → body.
type madeUpWeb map[string]string

func (w madeUpWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := w[r.URL.Host+r.URL.RequestURI()]
	if !ok {
		body, ok = w[r.URL.Host+r.URL.Path]
	}
	status := 200
	if !ok {
		status = 404
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func (w madeUpWeb) client() *Client { return &Client{HTTP: &http.Client{Transport: w}} }

const jobPage = `<html><head><script type="application/ld+json">{"@type":"JobPosting","title":"T","description":"<p>Draw maps</p>"}</script></head></html>`

func TestWorldBoards(t *testing.T) {
	old := publicGap
	publicGap = 0
	t.Cleanup(func() { publicGap = old })
	link := func(href, inner string) string { return `<li class="x"><a href="` + href + `">` + inner + `</a></li>` }
	w := madeUpWeb{
		"acme.traffit.com/public/job_posts/published":           `[{"id":3,"url":"https://acme.traffit.com/public/an/abc","valid_start":"2026-12-28 08:24:49","options":{"remote":"1"},"advert":{"name":"Map Maker","locations":[{"locality":"Kraków","country":"Poland"}],"values":[{"field_id":"description","value":"<p>Draw maps of rivers and of the roads next to them.</p>"}]}}]`,
		"acme.dvinci-hr.com/jobPublication/list.json":           `[{"id":7,"position":"Kartograf (m/w/d)","jobPublicationURL":"https://acme.dvinci-hr.com/de/jobs/7/kartograf","tasks":"<p>Karten zeichnen</p>","jobOpening":{"salaryRange":"50,000 EUR","createdDate":"2026-04-13T11:17:14.690Z","locations":[{"name":"X","country":{"name":"Germany"},"address":{"city":"Schiltach"}}]}}]`,
		"acme.hirehive.com/api/v1/jobs?skip=0":                  `{"jobs":[{"id":1,"title":"Surveyor","location":"Cork","country":{"name":"Ireland"},"hostedUrl":"https://acme.hirehive.com/surveyor-x","publishedDate":1797860902,"description":{"html":"<p>Measure</p>"}}]}`,
		"acme.hirehive.com/api/v1/jobs?skip=30":                 `{"jobs":[{"id":2,"title":"Planner","location":"Cork","country":{"name":"Ireland"},"hostedUrl":"https://acme.hirehive.com/planner-x","description":{"html":"<p>Plan</p>"}}]}`,
		"acme.hirehive.com/api/v1/jobs?skip=60":                 `{"jobs":[]}`,
		"acme.easycruit.com/export/xml/vacancy/list.xml":        `<VacancyList xmlns="urn:EasyCruit"><Vacancy id="5" date_start="2026-12-14"><Versions><Version language="nb"><Title>Utvikler</Title><Location>Bergen</Location><Region><Country id="160" name="Norge"/></Region></Version></Versions><Departments><Department id="1"><VacancyURL>https://acme.easycruit.com/vacancy/5/1</VacancyURL></Department></Departments></Vacancy></VacancyList>`,
		"acme.easycruit.com/vacancy/5/1":                        `<div class="jd-description"><p>Lag kart</p></div>`,
		"feed.homerun.co/acme":                                  `<feed xmlns="http://www.w3.org/2005/Atom"><entry><author><name>Acme</name></author><title type="text">Designer &amp; maker</title><link rel="alternate" href="https://acme.homerun.co/designer"></link><id>job_1</id><description type="html"><![CDATA[<p>Draw</p>]]></description><location><name>Tilburg, Nederland</name></location><updated>2026-11-04 15:45:29</updated></entry></feed>`,
		"acme.hire.trakstar.com/jobfeeds/acme":                  `<rss version="2.0"><channel xmlns:job="https://recruiterbox.com/rss/job/"><item><title>Engineer </title><link>http://acme.hire.trakstar.com/jobs/fk01</link><description>&lt;p&gt;Build&lt;/p&gt;</description><pubDate>Wed, 23 Dec 2026 00:00:00 +0530</pubDate><job:locationCity>Bengaluru</job:locationCity><job:locationState>Karnataka</job:locationState><job:locationCountry>India</job:locationCountry></item></channel></rss>`,
		"acme.varbi.com/en/what:rssfeed":                        `<rss version="2.0"><channel><item><title>Doktorand</title><link>https://acme.varbi.com/en/what:job/jobID:99/</link><description>Forska</description><pubDate>Fri, 18 Dec 2026 00:00:00 +0100</pubDate></item></channel></rss>`,
		"careers.pageuppeople.com/9/cw/en/rss":                  `<rss version="2.0"><channel xmlns:job="http://pageuppeople.com/"><item><link>https://careers.pageuppeople.com/9/cw/en/job/77</link><title>Tutor</title><description>Short</description><pubDate>Sun, 27 Dec 2026 13:00:00 Z</pubDate><job:description>&lt;p&gt;Teach statistics&lt;/p&gt;</job:description><job:location>Campus|Clayton campus</job:location></item></channel></rss>`,
		"acme.zohorecruit.in/jobs/Careers":                      `<input type="hidden" value="[{&#34;Remote_Job&#34;:true,&#34;Posting_Title&#34;:&#34;Data Analyst&#34;,&#34;City&#34;:&#34;Pune&#34;,&#34;Country&#34;:&#34;India&#34;,&#34;id&#34;:&#34;61&#34;}]">`,
		"acme.zohorecruit.in/jobs/Careers/61":                   `<script>var j = '[{\x22id\x22:\x2261\x22,\x22Job_Description\x22:\x22<p class=\\\x22a\\\x22>Read award\-winning data<\/p>\x22,\x22x\x22:1}]';</script>`,
		"www.comeet.com/jobs/acme/06.004":                       `<script>COMPANY_POSITIONS_DATA = [{"name":"Account Manager","uid":"F0.7","url_comeet_hosted_page":"https://www.comeet.com/jobs/acme/06.004/account-manager/F0.7","location":{"name":"Ramat Gan, Israel","is_remote":false},"custom_fields":{"details":[{"name":"Description","value":"<p>Talk</p>"}]}}]; X = 1</script>`,
		"recruiting.paylocity.com/recruiting/jobs/All/g-1/jobs": `<title>Acme Clinic - All Available Jobs</title><script>window.pageData = {"Jobs":[{"JobId":4,"JobTitle":"Nurse","PublishedDate":"2026-11-30T10:03:46-06:00","JobLocation":{"City":"Jacksonville","State":"FL","Country":"USA"}},{"JobId":5,"JobTitle":"Secret","IsInternal":true}]};</script>`,
		"recruiting.paylocity.com/Recruiting/Jobs/Details/4":    jobPage,
		"open.talentio.com/r/1/c/acme/homes/4":                  `<div data-x="{&quot;publishedUrl&quot;:&quot;https://open.talentio.com/r/1/c/acme/homes/4&quot;,&quot;id&quot;:4,&quot;name&quot;:&quot;採用ページ&quot;,&quot;g&quot;:[{&quot;id&quot;:13,&quot;name&quot;:&quot;エンジニア&quot;,&quot;publishedUrl&quot;:&quot;https://open.talentio.com/r/1/c/acme/pages/13&quot;}]}"></div>`,
		"open.talentio.com/r/1/c/acme/pages/13":                 jobPage,
		"join.com/companies/acme":                               `<a href="https://join.com/companies/acme/11-cook"><h3>Cook</h3><span><svg name="LocationPinIcon"><path/></svg>Aying, Germany</span></a>`,
		"join.com/companies/acme?page=2":                        `<a href="https://join.com/companies/acme/12-waiter"><h3>Waiter</h3><span><svg name="LocationPinIcon"></svg>Aying, Germany</span></a>`,
		"join.com/companies/acme?page=3":                        `<p>no more</p>`,
		"join.com/companies/acme/11-cook":                       jobPage,
		"acme.softgarden.io/de/vacancies":                       `<div><div class="matchElement"><div class="matchValue date">30.12.26</div><a href="../job/57/Planer?jobDbPVId=1&amp;l=de">Planer (w/m/d)</a><div class="location-container"><span>Berlin</span>,</div><div class="matchValue sg_company_id">Acme Nord</div></div><div class="matchElement"><a href="../job/58/Koch">Koch</a><div class="location-container">Kiel</div></div></div>`,
		"acme.softgarden.io/job/57/Planer":                      jobPage,
		"jobs.jobvite.com/acme/jobs/alljobs":                    `<table><tr><td><a href="/acme/job/oXa1">Manager</a></td><td class="jv-job-list-location">Pune, India</td></tr><tr><td><a href="/acme/job/oXa2">Clerk</a></td><td class="jv-job-list-location">2 Locations</td></tr></table>`,
		"jobs.jobvite.com/acme/job/oXa1":                        `<div class="jv-job-detail-description"><p>Lead</p></div>`,
		"acme.freshteam.com/jobs":                               `<ul><li><a href="/jobs/Doy_p4CnkDuE/clerk" class="job-title">Clerk</a><a href="/jobs/Doy_p4CnkDuE/clerk" class="location-info">Bangalore, India <br/> Full Time</a></li><li><a href="/jobs/Doy_p4CnkDuF/cook" class="job-title">Cook</a></li></ul>`,
		"acme.freshteam.com/jobs/Doy_p4CnkDuE/clerk":            jobPage,
		"acme.welcomekit.co/":                                   link("/jobs/event-manager_montreal", `<h3 class="jobs-list-item-title">Event Manager</h3><ul><li class="jobs-list-item-office">Montréal</li></ul>`),
		"acme.welcomekit.co/jobs/event-manager_montreal":        `<div class="main-content job-content"><p>Host</p></div>`,
		"acme.catsone.com/careers/":                             `<a href="/careers/50/jobs/16-Accountant"><div class="data-cell title-cell">Accountant</div><div class="data-cell" data-label="Location">Chicago, IL</div></a>`,
		"acme.catsone.com/careers/50/jobs/16-Accountant":        `<div class="job-description">Count</div>`,
		"careers.kula.ai/acme":                                  `<div><div class="card"><p>Store Manager</p><p>London, United Kingdom</p><a href="/acme/58-store-manager">Apply Now</a></div><div class="card"><p>Cook</p><p>Paris, France</p><a href="/acme/59-cook">Apply Now</a></div></div>`,
		"careers.kula.ai/acme/58-store-manager":                 jobPage,
		"hrmos.co/pages/acme/jobs":                              link("https://hrmos.co/pages/acme/jobs/0001", `<h2>設計者</h2><p>仕事</p><ul><li>正社員</li><li class="sg-tag-location">東京都渋谷区</li></ul>`),
		"hrmos.co/pages/acme/jobs?page=2":                       `<p>none</p>`,
		"hrmos.co/pages/acme/jobs/0001":                         jobPage,
		"herp.careers/v1/acme":                                  `<div><section><a href="/v1/acme/HvwvxHiWmkpN"><h2 class="requisition-list-card__header">編集者</h2></a></section><a href="/v1/acme/requisition-groups/5278dc8e-05e8">6件</a></div>`,
		"herp.careers/v1/nori":                                  `<title>HERP</title><meta property="og:site_name" content="株式会社ノリ &amp; Co"><a href="/v1/nori/HvwvxHiWmkpN"><h2 class="requisition-list-card__header">編集者</h2></a>`,
		"herp.careers/v1/acme/HvwvxHiWmkpN":                     jobPage,
	}
	want := []struct {
		system, board string
		jobs          int
		title, loc    string
		text          string
	}{
		{"traffit", "acme", 1, "Map Maker", "Kraków, Poland", "Draw maps of rivers and of the roads next to them."},
		{"dvinci", "acme", 1, "Kartograf (m/w/d)", "Schiltach, Germany", "Karten zeichnen"},
		{"hirehive", "acme", 2, "Surveyor", "Cork, Ireland", "Measure"},
		{"easycruit", "acme", 1, "Utvikler", "Bergen, Norge", "Lag kart"},
		{"homerun", "acme", 1, "Designer & maker", "Tilburg, Nederland", "Draw"},
		{"trakstar", "acme", 1, "Engineer", "Bengaluru, Karnataka, India", "Build"},
		{"varbi", "acme", 1, "Doktorand", "", "Forska"},
		{"pageup", "9", 1, "Tutor", "Clayton campus", "Teach statistics"},
		{"zoho", "acme.in", 1, "Data Analyst", "Pune, India", "Read award-winning data"},
		{"comeet", "acme/06.004", 1, "Account Manager", "Ramat Gan, Israel", "Description\nTalk"},
		{"paylocity", "g-1", 1, "Nurse", "Jacksonville, FL, United States", "Draw maps"},
		{"talentio", "acme/homes/4", 1, "エンジニア", inJapan, "Draw maps"},
		{"join", "acme", 2, "Cook", "Aying, Germany", "Draw maps"},
		{"softgarden", "acme", 2, "Planer (w/m/d)", "Berlin", "Draw maps"},
		{"jobvite", "acme", 2, "Manager", "Pune, India", "Lead"},
		{"freshteam", "acme", 2, "Clerk", "Bangalore, India", "Draw maps"},
		{"welcomekit", "acme", 1, "Event Manager", "Montréal", "Host"},
		{"cats", "acme", 1, "Accountant", "Chicago, IL", "Count"},
		{"kula", "acme", 2, "Store Manager", "London, United Kingdom", "Draw maps"},
		{"hrmos", "acme", 1, "設計者", "東京都渋谷区, Japan", "Draw maps"},
		{"herp", "acme", 1, "編集者", inJapan, "Draw maps"},
	}
	ctx, c := context.Background(), w.client()
	tested := map[string]bool{}
	for _, x := range want {
		tested[x.system] = true
		ps, err := Providers[x.system].List(ctx, c, x.board, prettyBoard(x.board))
		if err != nil || len(ps) != x.jobs {
			t.Errorf("%s: %d jobs, %v", x.system, len(ps), err)
			continue
		}
		p := ps[0]
		if p.Title != x.title || p.Location != x.loc || p.Source != x.system || p.Board != x.board || p.Company == "" || p.ApplyURL == "" {
			t.Errorf("%s: %+v", x.system, p)
		}
		if d, err := Providers[x.system].(Describer).Describe(ctx, c, p); err != nil || d != x.text {
			t.Errorf("%s describe: %q %v", x.system, d, err)
		}
		if r, ok := Detect(p.URL); ok && r.ATS != x.system {
			t.Errorf("%s: its link %s is taken for %+v", x.system, p.URL, r)
		}
	}
	for _, b := range worldBoards {
		if !tested[b.name] {
			t.Errorf("%s has no test", b.name)
		}
	}
	if ps, _ := Providers["paylocity"].List(ctx, c, "g-1", ""); len(ps) != 1 || ps[0].Company != "Acme Clinic" {
		t.Errorf("paylocity knows the company's name: %+v", ps)
	}
	if ps, _ := Providers["herp"].List(ctx, c, "nori", "Nori"); len(ps) != 1 || ps[0].Company != "株式会社ノリ & Co" {
		t.Errorf("the employer's own name is better than one guessed from the address: %+v", ps)
	}
	if ps, _ := Providers["softgarden"].List(ctx, c, "acme", "Acme Group"); ps[0].Company != "Acme Group" || ps[0].PostedAt == nil {
		t.Errorf("the name the user gave a company stays: %+v", ps[0])
	}
}

// A page that has changed must never look like a company that closed all its jobs.
func TestWorldBoardsUnsure(t *testing.T) {
	w := madeUpWeb{
		"acme.softgarden.io/de/vacancies":             `<html>a new design</html>`,
		"jobs.jobvite.com/acme/job/oXa9":              "",
		"acme.traffit.com/public/job_posts/published": `[]`,
		"acme.homerun.co/x":                           "",
	}
	ctx, c := context.Background(), w.client()
	if ps, err := Providers["softgarden"].List(ctx, c, "acme", "Acme"); len(ps) != 0 || !errors.Is(err, ErrPart) {
		t.Errorf("a page without jobs: %v %v", ps, err)
	}
	if ps, err := Providers["traffit"].List(ctx, c, "acme", "Acme"); len(ps) != 0 || err != nil {
		t.Errorf("a feed without jobs is an answer: %v %v", ps, err)
	}
	if _, err := Providers["kula"].List(ctx, c, "nobody", "Nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("no such company: %v", err)
	}
	if _, err := Providers["traffit"].(Describer).Describe(ctx, c, Posting{Board: "acme", ExternalID: "3", URL: "https://acme.traffit.com/public/an/abc"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a job that left the feed is closed: %v", err)
	}
	if _, err := Providers["jobvite"].(Describer).Describe(ctx, c, Posting{Board: "acme", ExternalID: "oXa9", URL: "https://jobs.jobvite.com/acme/job/oXa9"}); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("an empty page proves nothing: %v", err)
	}
}

func TestDetectWorld(t *testing.T) {
	for link, want := range map[string]Ref{
		"https://hrmos.co/pages/acme/jobs/0000002":                              {"hrmos", "acme", "0000002"},
		"https://herp.careers/v1/acme/HvwvxHiWmkpN":                             {"herp", "acme", "HvwvxHiWmkpN"},
		"https://herp.careers/v1/acme/requisition-groups/5278dc8e":              {"herp", "acme", ""},
		"https://join.com/companies/acme/17058355-full-stack-engineer":          {"join", "acme", "17058355"},
		"https://acme.softgarden.io/job/57049618/Planer?l=de":                   {"softgarden", "acme", "57049618"},
		"https://jobs.jobvite.com/careers/acme/job/oXa1":                        {"jobvite", "acme", "oXa1"},
		"https://jobs.jobvite.com/acme/jobs":                                    {"jobvite", "acme", ""},
		"https://acme.zohorecruit.com/jobs/Careers/2485":                        {"zoho", "acme", "2485"},
		"https://acme.zohorecruit.eu/jobs/Careers":                              {"zoho", "acme.eu", ""},
		"https://www.comeet.com/jobs/acme/06.004/account-manager/F0.778":        {"comeet", "acme/06.004", "F0.778"},
		"https://careers.kula.ai/acme/4467-security-engineer-2":                 {"kula", "acme", "4467"},
		"https://careers.pageuppeople.com/513/cw/en/job/699845":                 {"pageup", "513", "699845"},
		"https://acme.varbi.com/en/what:job/jobID:1006563/":                     {"varbi", "acme", "1006563"},
		"https://recruiting.paylocity.com/Recruiting/Jobs/All/0136e448/Acme-Co": {"paylocity", "0136e448", ""},
		"https://open.talentio.com/r/1/c/acme/homes/4039?group_ids=1":           {"talentio", "acme/homes/4039", ""},
		"https://acme.hire.trakstar.com/jobs/fk0zgq4":                           {"trakstar", "acme", "fk0zgq4"},
		"https://careers.acme.example/us/en/job/R-276073/Consultant-Marketing":  {"careersite", "careers.acme.example", "R-276073"},
	} {
		if r, ok := Detect(link); !ok || r != want {
			t.Errorf("%s: %+v %v, want %+v", link, r, ok, want)
		}
	}
	for _, link := range []string{"https://www.homerun.co/pricing", "https://softgarden.io/", "https://join.com/pricing", "https://hrmos.co/", "https://careers.kula.ai/robots.txt", "https://acme.example/en/job/about/us"} {
		if r, ok := Detect(link); ok {
			t.Errorf("%s is no board, got %+v", link, r)
		}
	}
	for link, want := range map[string]string{"https://hrmos.co/pages/acme/jobs/1": "acme", "https://hrmos.co/robots.txt": "", "https://hrmos.co/pages/login": ""} {
		if got := boardIn(link, "hrmos", false); got != want {
			t.Errorf("boardIn %s: %q", link, got)
		}
	}
}

func TestWorldFeeds(t *testing.T) {
	old := publicGap
	publicGap = 0
	t.Cleanup(func() { publicGap = old })
	rss := func(items string) string {
		return `<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/"><channel>` + items + `</channel></rss>`
	}
	w := madeUpWeb{
		"api.mycareersfuture.gov.sg/v2/jobs":                         `{"results":[{"uuid":"u1","title":"Engineer","description":"<p>Build</p>","postedCompany":{"name":"Acme Pte"},"metadata":{"newPostingDate":"2026-12-21","jobDetailsUrl":"https://www.mycareersfuture.gov.sg/job/u1"},"salary":{"minimum":5000,"maximum":8000,"type":{"salaryType":"Monthly"}}},{"uuid":"u2","title":"Clerk","postedCompany":{"name":"Acme Pte"},"metadata":{"jobDetailsUrl":"https://www.mycareersfuture.gov.sg/job/u2","isHideSalary":true},"salary":{"minimum":1,"maximum":2}}]}`,
		"www.job-room.ch/jobadservice/api/jobAdvertisements/_search": `[{"jobAdvertisement":{"id":"s1","createdTime":"2026-12-30T10:27:31.103","jobContent":{"jobDescriptions":[{"title":"<em>Software</em> Engineer","description":"Code"}],"company":{"name":"Acme AG"},"location":{"city":"Vaduz","countryIsoCode":"LI"}}}}]`,
		"arbeidsplassen.nav.no/stillinger/api/search":                `{"hits":{"hits":[{"_id":"n1","_source":{"title":"Utvikler","businessName":"Acme AS","published":"2026-12-02T00:00:00+01:00","locationList":[{"city":"MO I RANA","country":"NORGE"}]}}]}}`,
		"thehub.io/api/v2/jobs":                                      `{"docs":[{"id":"h1","title":"Engineer","isRemote":true,"location":{"locality":"Copenhagen","country":"Denmark"},"company":{"name":"Acme"}}]}`,
		"www.getonbrd.com/api/v0/search/jobs":                        `{"data":[{"id":"g1","attributes":{"title":"Dev","description":"<p>Codificar</p>","countries":["Chile"],"remote_modality":"hybrid","min_salary":2200,"max_salary":2800,"published_at":1798643671,"company":{"data":{"attributes":{"name":"Acme"}}}},"links":{"public_url":"https://www.getonbrd.com/jobs/g1"}}]}`,
		"www.tokyodev.com/jobs":                                      `<ul><li><img alt="Money Forward logo"><a href="/companies/moneyforward"></a><div><a href="/companies/moneyforward/jobs/go-dev">Go Developer</a><a href="/jobs/salary-data">¥9M ~ ¥12M</a><a href="/jobs/residents-only">Japan residents only</a></div><div><a href="/companies/moneyforward/jobs/pm">Product Manager</a><a href="/jobs/remote">Fully remote</a></div></li></ul>`,
		"japan-dev.com/jobs":                                         `<ul><li class="job-item"><h2><a href="/jobs/acme/acme-dev-1">Developer</a></h2><div class="job-item__contract-type">Acme・Satellites</div><ul><li>¥6M ~ ¥9M</li></ul></li></ul>`,
		"jobscollider.com/api/search-jobs":                           `{"jobs":[{"id":"r1","url":"https://remotefirstjobs.com/r1","company_name":"Acme","title":"Writer","description":"<p>Write</p>","salary_min":null,"salary_max":"70000","locations":["Canada"],"published_at":"2026-12-29T15:26:17"}]}`,
		"www.python.org/jobs/feed/rss/":                              rss(`<item><title>Backend Engineer, Data, Acme, Inc.</title><link>https://www.python.org/jobs/1/</link><description>Berlin, Germany &lt;p&gt;Build&lt;/p&gt;</description></item>`),
		"www.golangprojects.com/rss.xml":                             rss(`<item><title>Engineer — Go @ Acme</title><link>https://www.golangprojects.com/a-remotework.html</link><description>San Francisco, United States - Engineer</description></item>`),
		"hasjob.co/feed":                                             `<feed xmlns="http://www.w3.org/2005/Atom"><title>Hasjob</title><link href="https://hasjob.co/"/><entry><title type="text">Developer</title><id>x</id><link href="https://hasjob.co/acme/x"/><updated>2026-12-27T17:40:49.661111+00:00</updated><location>Pune, India</location><content type="html">&lt;p&gt;&lt;strong&gt;&lt;a href="https://acme.example"&gt;Acme&lt;/a&gt;&lt;/strong&gt;&lt;/p&gt;</content></entry></feed>`,
		"authenticjobs.com/":                                         rss(`<item><title>Designer at Work at Acme</title><link>https://authenticjobs.com/job/1</link><pubDate>Wed, 30 Dec 2026 05:02:25 GMT</pubDate></item>`),
		"www.higheredjobs.com/rss/categoryFeed.cfm":                  rss(`<item><title>Lecturer</title><description>Acme University (Riffa, Bahrain)</description><link>https://www.higheredjobs.com/details.cfm?JobCode=1</link></item>`),
		"jobspresso.co/":                                             rss(`<item><title>Manager</title><link>https://jobspresso.co/job/1</link><dc:creator><![CDATA[Acme<br>⚲&nbsp;United States]]></dc:creator></item>`),
		"empllo.com/feeds/remote-jobs.rss":                           rss(`<item><title>Engineer</title><company>Acme</company><location>Tallinn</location><link>https://tryremotely.com/job/1</link><work_model>Hybrid</work_model><min_salary>10</min_salary><max_salary>20</max_salary></item>`),
		"www.realworkfromanywhere.com/rss.xml":                       rss(`<item><title><![CDATA[Trader(Remote) at Acme]]></title><link>https://www.realworkfromanywhere.com/jobs/1</link></item>`),
		"nodesk.co/remote-jobs/index.xml":                            rss(`<item><title>Architect at Acme</title><link>https://nodesk.co/remote-jobs/1/</link></item><item><title>Nobody named</title><link>https://nodesk.co/remote-jobs/2/</link></item>`),
		"cryptocurrencyjobs.co/index.xml":                            rss(`<item><title>Platform &amp;amp; Security Engineer at Acme</title><description>This is a full-time position that is remote or can be based in Europe or Japan.</description><link>https://cryptocurrencyjobs.co/1/</link></item>`),
		"api.cryptojobslist.com/jobs.rss":                            rss(`<item><title><![CDATA[Specialist]]></title><link>https://cryptojobslist.com/jobs/1</link><dc:creator><![CDATA[Acme]]></dc:creator></item>`),
	}
	want := map[string][5]string{ // title, company, place, salary, remote
		"mycareersfuture":      {"Engineer", "Acme Pte", "Singapore", "SGD 5000 to 8000 monthly", ""},
		"job-room":             {"Software Engineer", "Acme AG", "Vaduz, Liechtenstein", "", ""},
		"nav":                  {"Utvikler", "Acme AS", "Mo I Rana, Norway", "", ""},
		"thehub":               {"Engineer", "Acme", "Copenhagen, Denmark", "", "remote"},
		"getonbrd":             {"Dev", "Acme", "Chile", "USD 2200 to 2800 a month", ""},
		"tokyodev":             {"Go Developer", "Money Forward", "Japan", "¥9M ~ ¥12M", ""},
		"japandev":             {"Developer", "Acme", "Japan", "¥6M ~ ¥9M", ""},
		"remotefirstjobs":      {"Writer", "Acme", "Remote (Canada)", "up to 70000", "remote"},
		"python-jobs":          {"Backend Engineer, Data", "Acme, Inc.", "Berlin, Germany", "", ""},
		"golangprojects":       {"Engineer — Go", "Acme", "San Francisco, United States", "", "remote"},
		"hasjob":               {"Developer", "Acme", "Pune, India", "", ""},
		"authenticjobs":        {"Designer at Work", "Acme", "", "", ""},
		"higheredjobs":         {"Lecturer", "Acme University", "Riffa, Bahrain", "", ""},
		"jobspresso":           {"Manager", "Acme", "Remote (United States)", "", "remote"},
		"remotely":             {"Engineer", "Acme", "Tallinn", "10 to 20", ""},
		"realworkfromanywhere": {"Trader", "Acme", "Remote", "", "remote"},
		"nodesk":               {"Architect", "Acme", "Remote", "", "remote"},
		"cryptocurrencyjobs":   {"Platform & Security Engineer", "Acme", "Europe or Japan", "", "remote"},
		"cryptojobslist":       {"Specialist", "Acme", "", "", ""},
	}
	ctx, c := context.Background(), w.client()
	all := Query{Keywords: []string{"engineer"}, Countries: []string{"sg", "ch", "no", "dk", "cl", "jp", "in"}}
	for _, n := range FeedNames() {
		f := Feeds[n]
		_, a := f.(*countryFeed)
		_, b := f.(*siteFeed)
		if !a && !b {
			continue
		}
		ps, err := f.Search(ctx, c, all)
		if err != nil || len(ps) == 0 {
			t.Errorf("%s: %d jobs, %v", n, len(ps), err)
			continue
		}
		remote := ""
		if ps[0].Remote {
			remote = "remote"
		}
		if got := [5]string{ps[0].Title, ps[0].Company, ps[0].Location, ps[0].Salary, remote}; got != want[n] || ps[0].Source != n || ps[0].URL == "" {
			t.Errorf("%s: %q, want %q", n, got, want[n])
		}
		if n == "nodesk" && len(ps) != 1 {
			t.Errorf("a job without an employer is left out: %+v", ps)
		}
		if n == "mycareersfuture" && ps[1].Salary != "" {
			t.Errorf("a hidden salary stays hidden: %+v", ps[1])
		}
		if n == "tokyodev" && (len(ps) != 2 || len(ps[0].Flags) != 1 || len(ps[1].Flags) != 0 || !ps[1].Remote) {
			t.Errorf("tokyodev: %+v", ps)
		}
	}
	// A service of one country is left alone by everyone who looks elsewhere.
	for _, n := range []string{"mycareersfuture", "job-room", "nav", "thehub", "getonbrd", "tokyodev", "japandev", "hasjob"} {
		if ps, err := Feeds[n].Search(ctx, &Client{HTTP: &http.Client{Transport: madeUpWeb{}, Timeout: time.Second}}, Query{Keywords: []string{"x"}, Countries: []string{"us"}}); err != nil || ps != nil {
			t.Errorf("%s was asked for the United States: %v %v", n, ps, err)
		}
	}
}
