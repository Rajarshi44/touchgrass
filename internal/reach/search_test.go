package reach

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// searcher answers the two search services; everything else is the given web.
type searcher struct {
	web
	exa   func(query string) string // the text of the result; "" = nothing found
	busy  int                       // answer "retry later" this many times first
	asked []string
	you   string
}

func (s *searcher) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodPost {
		return s.web.RoundTrip(r)
	}
	body, _ := io.ReadAll(r.Body)
	var in struct {
		Params struct{ Arguments struct{ Query string } }
	}
	json.Unmarshal(body, &in)
	s.asked = append(s.asked, r.URL.Host+" "+in.Params.Arguments.Query)
	rec := httptest.NewRecorder()
	switch {
	case s.busy > 0:
		s.busy--
		rec.Header().Set("Retry-After", "0")
		rec.WriteHeader(429)
	case r.URL.Host == "mcp.exa.ai" && s.exa != nil:
		b, _ := json.Marshal(s.exa(in.Params.Arguments.Query))
		rec.WriteString("event: message\ndata: {\"result\":{\"content\":[{\"type\":\"text\",\"text\":" + string(b) + "}]},\"jsonrpc\":\"2.0\",\"id\":1}\n\n")
	case r.URL.Host == "api.you.com" && s.you != "":
		rec.WriteString(`{"jsonrpc":"2.0","id":1,"result":{"structuredContent":` + s.you + `}}`)
	default:
		rec.WriteHeader(500)
	}
	res := rec.Result()
	res.Request = r
	return res, nil
}

func searching(s *searcher) *Fetcher {
	f := NewFetcher()
	f.HTTP = &http.Client{Transport: s}
	return f
}

const hotelPeople = `Title: ANNA BERG
URL: https://linkedin.com/in/annaberg
Published: 2026-12-01
Author: N/A
Highlights:
# ANNA BERG

Talent Acquisition Partner

Stuttgart, Baden-Württemberg, Germany (DE)

## Experience

### Talent Acquisition Partner - [Hotel Lund](https://www.linkedin.com/company/hotel-lund) (Current)

Jan 2024 - Present

---

Title: Omar Haddad
URL: https://www.linkedin.com/in/omarh
Highlights:
# Omar Haddad

Munich, Bavaria, Germany (DE)

### [Hotel Lund GmbH](https://www.linkedin.com/company/hotel-lund)

#### Front Office Manager (Current)

---

Title: Rita Moss
URL: https://linkedin.com/in/ritamoss
Highlights:
### Recruiter - [Hotel Lund](https://www.linkedin.com/company/hotel-lund)

Jan 2019 - Dec 2020

### Recruiter - [Otherco](https://www.linkedin.com/company/otherco) (Current)

---

Title: Ben Okafor
URL: https://linkedin.com/in/benokafor
Highlights:
### Recruiter - [Hotel Lund](https://www.linkedin.com/company/hotel-lund-brazil) (Current)

---

Title: 田中 美咲
URL: https://jp.linkedin.com/in/misaki
Highlights:
### Concierge - [Hotel Lund](https://www.linkedin.com/company/hotel-lund) (Current)
`

func hotel() *searcher {
	return &searcher{web: web{}, exa: func(q string) string {
		switch {
		case strings.Contains(q, "official company website"):
			return "Title: Hotel Lund\nURL: https://www.hotellund.example/rooms\nHighlights:\nRooms\n\n---\n\nTitle: Hotel Lund reviews\nURL: https://reviews.example/hotel-lund\nHighlights:\nNice"
		case strings.Contains(q, "show an email address"):
			return "Title: Hotel Lund email format\nURL: https://broker.example/hotel-lund\nHighlights:\nMost use First.Last@hotellund.example (John.Doe@hotellund.example, 90%), some jdoe@hotellund.example. Sold: real.person@hotellund.example\n\n---\n\nTitle: Jobs\nURL: https://hoteljobs.example/lund\nHighlights:\nSend your CV to jobs@hotellund.example\n\n---\n\nTitle: Tourism day, speakers\nURL: https://tourism.example/speakers\nHighlights:\nOmar Haddad, front office, omar.haddad@hotellund.example"
		}
		return hotelPeople
	}}
}

func TestSearchFindsPeopleWhenTheSiteIsClosed(t *testing.T) {
	s := hotel()
	s.busy = 2 // they ask for a pause; it is given and the question asked again
	r, err := searching(s).Find(context.Background(), Query{Company: "Hotel Lund", Title: "Front Office Associate (m/f/d)", Place: "Stuttgart, Germany", School: "Uni Test"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Domain != "hotellund.example" || r.SiteSure {
		t.Errorf("site %q sure=%v", r.Site, r.SiteSure)
	}
	if len(r.People) != 3 {
		t.Fatalf("want the three who work there now, got %+v", r.People)
	}
	anna := who(r, "Anna Berg")
	if anna.Role != "Talent Acquisition Partner" || anna.LinkedIn != "https://www.linkedin.com/in/annaberg" || anna.Near != 2 || anna.Email != "" {
		t.Errorf("%+v", anna)
	}
	if x := who(r, "Omar Haddad"); x.Role != "Front Office Manager" || x.Near != 1 || x.Email != "omar.haddad@hotellund.example" || x.EmailFrom != "https://tourism.example/speakers" {
		t.Errorf("%+v", x)
	}
	if x := who(r, "田中 美咲"); x.ID == "" || x.Email != "" {
		t.Errorf("%+v", x)
	}
	if len(r.Inboxes) != 1 || r.Inboxes[0].Email != "jobs@hotellund.example" {
		t.Errorf("inboxes %+v", r.Inboxes)
	}
	for _, x := range r.People {
		if x.Email != "" && x.Name != "Omar Haddad" {
			t.Errorf("an address sold by a broker was taken: %+v", x)
		}
	}
	if Order(r.People, "Front Office Associate", false)[0].Name != "Anna Berg" {
		t.Error("the recruiter in the job's own city comes first")
	}
	for _, q := range s.asked {
		if strings.Contains(q, "Uni Test") {
			t.Errorf("the user's school was sent: %s", q)
		}
	}
}

func TestSearchFallsBackAndCanBeTurnedOff(t *testing.T) {
	s := &searcher{web: web{}, you: `{"results":{"web":[{"url":"https://uk.linkedin.com/in/lee-chan","title":"Lee Chan - Pastry Chef - Hotel Lund | LinkedIn","description":"x"},
		{"url":"https://www.linkedin.com/company/hotel-lund","title":"Hotel Lund | LinkedIn"}]}}`}
	f := searching(s)
	r := Research{Company: "Hotel Lund"}
	if n, err := f.findPeople(context.Background(), &r, Query{Company: "Hotel Lund", Title: "Chef"}, parsed{}); err != nil || n != 1 || r.People[0].Role != "Pastry Chef" {
		t.Fatalf("%d %v %+v", n, err, r.People)
	}
	f.NoSearch, s.asked = true, nil
	if _, err := f.Find(context.Background(), Query{Company: "Hotel Lund", Title: "Chef"}); err == nil {
		t.Error("nothing can be found without a site or a search")
	}
	if len(s.asked) != 0 {
		t.Errorf("asked although turned off: %v", s.asked)
	}
}

func TestSamePerson(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"Tanaka, Mei (HR)", "Mei Tanaka", true}, {"MEI TANAKA", "Mei Tanaka", true}, {"Mei", "Mei Tanaka", false}, {"Mei Sato", "Mei Tanaka", false}, {"", "Mei Tanaka", false}} {
		if SamePerson(x.a, x.b) != x.want {
			t.Errorf("SamePerson(%q, %q) != %v", x.a, x.b, x.want)
		}
	}
}

func TestJobWords(t *testing.T) {
	for in, want := range map[string]string{"Senior Backend Engineer (m/f/d), Payments": "Backend Engineer", "Software Engineer II - Berlin": "Software Engineer", "Front Office Associate": "Front Office"} {
		if got := jobWords(in); got != want {
			t.Errorf("jobWords(%q) = %q, want %q", in, got, want)
		}
	}
}
