package ats

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// publicBoards serves made-up answers in the shape of each system.
func publicBoards(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tt/jobs.rss":
			fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0" xmlns:tt="https://teamtailor.com/locations"><channel><title>Acme</title>`)
			total, offset := 120, 0
			fmt.Sscan(r.URL.Query().Get("offset"), &offset)
			for i := offset; i < min(offset+100, total); i++ {
				status := "hybrid"
				if i == 1 {
					status = "fully"
				}
				fmt.Fprintf(w, `<item><title>Engineer %d</title><description>&lt;p&gt;Build &lt;b&gt;boats&lt;/b&gt;&lt;/p&gt;</description><pubDate>Fri, 18 Dec 2026 18:43:51 +0000</pubDate>
<link>https://careers.acme.example/jobs/%d-engineer</link><remoteStatus>%s</remoteStatus><tt:locations><tt:location><tt:name/><tt:city>Malmö</tt:city><tt:country>Sweden</tt:country></tt:location><tt:location><tt:name>Head office</tt:name><tt:city/><tt:country/></tt:location></tt:locations></item>`, i, 9000+i, status)
			}
			fmt.Fprint(w, `</channel></rss>`)
		case "/br/json":
			fmt.Fprint(w, `[{"id":"16cbc991ca25","name":"Robotics Intern ","url":"https://acme.breezy.hr/p/16cbc991ca25-robotics-intern","published_date":"2026-12-01T01:01:46.683Z","salary":"$20 – $25 / hour",
"location":{"country":{"name":"United States","id":"US"},"state":{"id":"IL","name":"Illinois"},"city":"Chicago","is_remote":true,"remote_details":{"value":"hybrid"}},
"locations":[{"country":{"name":"United States","id":"US"},"state":{"id":"IL","name":"Illinois"},"city":"Chicago","is_remote":true,"remote_details":{"value":"hybrid"}},{"country":{"name":"Singapore","id":"SG"},"state":null,"city":"Singapore","is_remote":false}],"company":{"name":"Acme Robotics"}},
{"id":"99aa","name":"Writer","url":"https://acme.breezy.hr/p/99aa-writer","published_date":"","salary":"","location":{"country":null,"city":"","is_remote":true,"remote_details":{"value":"remote"},"name":"Everywhere"}}]`)
		case "/br/p/16cbc991ca25":
			fmt.Fprint(w, `<html><head><script type="application/ld+json">{"@type":"JobPosting","title":"Robotics Intern","description":"<p>Teach arms to wave</p>"}</script></head></html>`)
		case "/br/p/99aa":
			fmt.Fprint(w, `<html><body><nav>Menu</nav><div class="description"><p>Write <b>words</b></p></div><footer>Bye</footer></body></html>`)
		case "/br/p/moved":
			http.Redirect(w, r, "/", http.StatusFound)
		case "/":
			fmt.Fprint(w, `<html>all jobs</html>`)
		case "/pp/postings.json":
			fmt.Fprint(w, `{"data":[{"id":"31","title":"Test Technician","url":"https://acme.pinpointhq.com/en/postings/e3b6-11","workplace_type":"onsite","description":"<div>Test pumps</div>","key_responsibilities_header":"Responsibilities","key_responsibilities":"<ul><li>Turn valves</li></ul>","skills_knowledge_expertise":"","compensation":"$50 / hour","compensation_visible":true,"location":{"name":"Mojave","city":"Mojave","province":"California"}},
{"id":"32","title":"Analyst","url":"https://acme.pinpointhq.com/en/postings/e3b6-22","workplace_type":"remote","description":"<p>Count</p>","compensation":"secret","compensation_visible":false,"location":{"name":"Remote","city":null,"province":null}}]}`)
		case "/jz/acme":
			fmt.Fprint(w, `<?xml version="1.0"?><jobs><company><![CDATA[Acme Studio]]></company>
<job><id>job_1</id><status>Open</status><title><![CDATA[Events & Production Intern]]></title><url>https://acme.applytojob.com/apply/DOJtAS383K/Events</url><city>Harrisburg</city><state>PA</state><country>United States</country><description><![CDATA[<b>Set up</b> stages]]></description></job>
<job><id>job_2</id><status>Closed</status><title>Old one</title><url>https://acme.applytojob.com/apply/AAAAAAAAAA/Old</url></job></jobs>`)
		case "/sitemal.xml":
			fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0" xmlns:g="http://base.google.com/ns/1.0"><channel><title>Jobs</title>
<item><title>Chip Design Intern (Greensboro, NC, US, 27409)</title><description><![CDATA[&lt;p&gt;Draw circuits&lt;/p&gt;]]></description><link>https://careers.acme.example/job/Greensboro-Chip-Design-Intern-NC-27409/1421670100/</link><g:id>1421670100</g:id><g:employer>Acme Chips Inc.</g:employer><g:location>Greensboro, NC, US, 27409</g:location></item></channel></rss>`)
		case "/job/Chip-Design-Intern/1421670100/":
			fmt.Fprint(w, `<html><body><div itemscope itemtype="http://schema.org/JobPosting"><meta itemprop="addressLocality" content="Greensboro"><meta itemprop="addressCountry" content="US"><meta itemprop="datePosted" content="Mon Dec 14 08:00:00 UTC 2026"><meta itemprop="hiringOrganization" content="Acme Chips">
<h1><span itemprop="title"> Chip Design Intern </span></h1><span itemprop="description"><span class="jobdescription"><p>Draw <span>circuits</span></p><p>Test them</p></span></span></div><p>Cookie notice</p></body></html>`)
		case "/job/Filled/1421670101/":
			fmt.Fprint(w, `<html><body>Sorry, this position has been filled.</body></html>`)
		case "/job/Unknown/1421670102/":
			http.Redirect(w, r, "/errorpage/?errortype=Exception", http.StatusFound)
		case "/errorpage/":
			fmt.Fprint(w, `<html>Error</html>`)
		case "/job/Other-Site/1421670103/":
			fmt.Fprint(w, `<html>Some other kind of site</html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	oldT, oldB, oldP, oldJ, oldS := teamtailorURL, breezyURL, pinpointURL, jazzFeeds, boardScheme
	at := func(dir string) func(string) string {
		return func(board string) string {
			if board != "acme" {
				return srv.URL + "/none"
			}
			return srv.URL + dir
		}
	}
	teamtailorURL, breezyURL, pinpointURL, jazzFeeds, boardScheme = at("/tt"), at("/br"), at("/pp"), srv.URL+"/jz/", "http"
	t.Cleanup(func() {
		srv.Close()
		teamtailorURL, breezyURL, pinpointURL, jazzFeeds, boardScheme = oldT, oldB, oldP, oldJ, oldS
	})
	return srv
}

func TestPublicBoards(t *testing.T) {
	srv := publicBoards(t)
	ctx, c := context.Background(), NewClient(5*time.Second)
	list := func(name, board string, want int) []Posting {
		t.Helper()
		ps, err := Providers[name].List(ctx, c, board, "Acme")
		if err != nil || len(ps) != want {
			t.Fatalf("%s: %d postings, %v", name, len(ps), err)
		}
		return ps
	}

	ps := list("teamtailor", "acme", 120)
	if p := ps[0]; p.Title != "Engineer 0" || p.ExternalID != "9000" || p.Location != "Malmö, Sweden; Head office" || p.Remote || p.PostedAt == nil || p.Description != "Build boats" {
		t.Errorf("teamtailor: %+v", p)
	}
	if !ps[1].Remote || ps[119].Title != "Engineer 119" {
		t.Errorf("teamtailor: %+v, last %+v", ps[1], ps[119])
	}

	ps = list("breezy", "acme", 2)
	if p := ps[0]; p.Title != "Robotics Intern" || p.Location != "Chicago, Illinois, United States; Singapore" || p.Remote || p.PostedAt == nil || p.Salary == "" || p.Company != "Acme" {
		t.Errorf("breezy: %+v", p)
	}
	if p := ps[1]; !p.Remote || p.Location != "Everywhere" {
		t.Errorf("breezy: %+v", p)
	}
	if d, err := (breezy{}).Describe(ctx, c, ps[0]); err != nil || d != "Teach arms to wave" {
		t.Errorf("breezy describe: %q %v", d, err)
	}
	if d, err := (breezy{}).Describe(ctx, c, ps[1]); err != nil || d != "Write words" {
		t.Errorf("breezy describe without schema.org data: %q %v", d, err)
	}

	ps = list("pinpoint", "acme", 2)
	if p := ps[0]; p.ExternalID != "e3b6-11" || p.Location != "Mojave, California" || p.Remote || p.Salary != "$50 / hour" || p.Description != "Test pumps\n\nResponsibilities\n- Turn valves" {
		t.Errorf("pinpoint: %+v", p)
	}
	if p := ps[1]; !p.Remote || p.Salary != "" || p.Location != "Remote" {
		t.Errorf("pinpoint: %+v", p)
	}

	ps = list("jazzhr", "acme", 1)
	if p := ps[0]; p.Title != "Events & Production Intern" || p.ExternalID != "DOJtAS383K" || p.Location != "Harrisburg, PA, United States" || p.Description != "Set up stages" {
		t.Errorf("jazzhr: %+v", p)
	}

	host := strings.TrimPrefix(srv.URL, "http://")
	ps = list("successfactors", host, 1)
	if p := ps[0]; p.Title != "Chip Design Intern" || p.ExternalID != "1421670100" || p.Location != "Greensboro, NC, US, 27409" || p.Description != "Draw circuits" || p.Company != "Acme" {
		t.Errorf("successfactors: %+v", p)
	}

	for _, name := range []string{"teamtailor", "breezy", "pinpoint", "jazzhr"} {
		if _, err := Providers[name].List(ctx, c, "nobody", "Nobody"); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: an unknown board gives %v", name, err)
		}
	}
	if _, err := (successFactors{}).List(ctx, c, host+"/nothing", "X"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("successfactors: a site without the list gives %v", err)
	}
}

func TestPublicBoardsStillOpen(t *testing.T) {
	srv := publicBoards(t)
	ctx, c := context.Background(), NewClient(5*time.Second)
	host := strings.TrimPrefix(srv.URL, "http://")
	for _, x := range []struct {
		ats, board, id, path string
		open, gone           bool
	}{
		{"teamtailor", "acme", "9119", "", true, false},
		{"teamtailor", "acme", "555555", "", false, true},
		{"breezy", "acme", "16cbc991ca25", "", true, false},
		{"breezy", "acme", "moved", "", false, true},
		{"breezy", "acme", "nothing", "", false, true},
		{"pinpoint", "acme", "e3b6-22", "", true, false},
		{"pinpoint", "acme", "e3b6-33", "", false, true},
		{"jazzhr", "acme", "DOJtAS383K", "", true, false},
		{"jazzhr", "acme", "AAAAAAAAAA", "", false, true},
		{"successfactors", host, "1421670100", "/job/Chip-Design-Intern/1421670100/", true, false},
		{"successfactors", host, "1421670101", "/job/Filled/1421670101/", false, true},
		{"successfactors", host, "1421670102", "/job/Unknown/1421670102/", false, true},
		{"successfactors", host, "1421670103", "/job/Other-Site/1421670103/", false, false}, // not known: never called closed
	} {
		err := Listed(ctx, c, Ref{ATS: x.ats, Board: x.board, JobID: x.id}, srv.URL+x.path)
		if (err == nil) != x.open || errors.Is(err, ErrNotFound) != x.gone {
			t.Errorf("%s %s: %v", x.ats, x.id, err)
		}
	}
	p, err := FetchOne(ctx, c, srv.URL+"/job/Chip-Design-Intern/1421670100/")
	if err != nil || p.Source != "successfactors" || p.Title != "Chip Design Intern" || p.Company != "Acme Chips" || p.Location != "Greensboro, US" || p.PostedAt == nil || p.Description != "Draw circuits\n\nTest them" {
		t.Errorf("one successfactors posting: %+v %v", p, err)
	}
}

func TestDetectPublicBoards(t *testing.T) {
	for link, want := range map[string]Ref{
		"https://acme.teamtailor.com/jobs/8660838-software-engineer?ats=x":      {ATS: "teamtailor", Board: "acme", JobID: "8660838"},
		"https://acme.na.teamtailor.com/en-GB/jobs/12":                          {ATS: "teamtailor", Board: "acme.na", JobID: "12"},
		"https://acme.teamtailor.com/jobs.rss":                                  {ATS: "teamtailor", Board: "acme"},
		"https://acme.breezy.hr/":                                               {ATS: "breezy", Board: "acme"},
		"https://acme.breezy.hr/p/16cbc991ca25-robotics-intern/apply":           {ATS: "breezy", Board: "acme", JobID: "16cbc991ca25"},
		"https://acme.pinpointhq.com/en/postings/e3b63a8a-129f-4ffa":            {ATS: "pinpoint", Board: "acme", JobID: "e3b63a8a-129f-4ffa"},
		"https://acme.applytojob.com/apply":                                     {ATS: "jazzhr", Board: "acme"},
		"https://acme.applytojob.com/apply/DOJtAS383K/Events":                   {ATS: "jazzhr", Board: "acme", JobID: "DOJtAS383K"},
		"https://acme.applytojob.com/apply/jobs/details/DOJtAS383K":             {ATS: "jazzhr", Board: "acme", JobID: "DOJtAS383K"},
		"https://careers.acme.example/job/Salem-Engineer-OR-97302/1431485300/":  {ATS: "successfactors", Board: "careers.acme.example", JobID: "1431485300"},
		"https://careers.acme.example/brand/job/Salem-Engineer/1431485300/?a=b": {ATS: "successfactors", Board: "careers.acme.example", JobID: "1431485300"},
		"https://acme.jobs2web.com/":                                            {ATS: "successfactors", Board: "acme.jobs2web.com"},
	} {
		if got, ok := Detect(link); !ok || got != want {
			t.Errorf("%s: %+v", link, got)
		}
	}
	for _, link := range []string{
		"https://app.breezy.hr/signin", "https://www.teamtailor.com/pricing", "https://builtin.example/job/software-engineer/1234567",
		"https://jobs.acme.example/job/pune/engineer/56789012345", "https://acme.example/jobs/engineer/1431485300",
	} {
		if got, ok := Detect(link); ok {
			t.Errorf("%s was taken for %+v", link, got)
		}
	}
}

func TestEverySystemIsRegistered(t *testing.T) {
	if len(Names()) != len(Providers) {
		t.Errorf("%d names, %d providers", len(Names()), len(Providers))
	}
	for _, n := range Names() {
		if Providers[n] == nil {
			t.Errorf("%s has no provider", n)
		}
	}
}
