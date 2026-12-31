package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// swap points one of the ats base addresses at a test server.
func swap(t *testing.T, base *string, to string) {
	old := *base
	*base = to
	t.Cleanup(func() { *base = old })
}

func TestReadMoreAsksABoardOnce(t *testing.T) {
	a, _ := homeApp(t)
	asked := map[string]int{}
	var mu sync.Mutex
	text := strings.Repeat("You build services in Go, Python and Docker with PostgreSQL. ", 6)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.URL.Path]++
		mu.Unlock()
		switch r.URL.Path {
		case "/posting-api/job-board/acme":
			w.Write([]byte(`{"jobs":[{"id":"aa-1","title":"One","jobUrl":"https://jobs.ashbyhq.com/acme/aa-1","descriptionPlain":"` + text + `"},
				{"id":"aa-2","title":"Two","jobUrl":"https://jobs.ashbyhq.com/acme/aa-2","descriptionPlain":"` + text + `"}]}`))
		case "/v1/companies/Globex/postings/744":
			w.Write([]byte(`{"jobAd":{"sections":{"jobDescription":{"title":"Job","text":"` + text + `"}}}}`))
		default:
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	swap(t, &ats.AshbyBase, srv.URL)
	swap(t, &ats.SmartRecruitersBase, srv.URL)

	at := func(link string) func(*store.Job) {
		return func(j *store.Job) { j.Match, j.Description, j.URL = nil, "", link }
	}
	one := put(t, a, "Acme", "Backend Engineer Intern", "Berlin, Germany", "intern", 0, at("https://jobs.ashbyhq.com/acme/aa-1"))
	two := put(t, a, "Acme", "Platform Engineer Intern", "Berlin, Germany", "intern", 0, at("https://jobs.ashbyhq.com/acme/aa-2"))
	dead := put(t, a, "Acme", "Data Engineer Intern", "Berlin, Germany", "intern", 0, at("https://jobs.ashbyhq.com/acme/aa-3"))
	named := put(t, a, "Globex", "Backend Engineer Intern", "Berlin, Germany", "intern", 0, at("https://jobs.smartrecruiters.com/Globex/744-backend-engineer-intern?oga=true"))

	if read, gone := a.ReadMore(context.Background()); read != 3 || gone != 1 {
		t.Errorf("read %d, gone %d", read, gone)
	}
	if n := asked["/posting-api/job-board/acme"]; n != 1 {
		t.Errorf("the board was asked %d times", n)
	}
	for _, id := range []string{one.ID, two.ID, named.ID} {
		if j, _ := a.DB.Get(id); j.Match == nil || !j.Open {
			t.Errorf("%s: open %v, match %v", j.URL, j.Open, j.Match)
		}
	}
	if j, _ := a.DB.Get(dead.ID); j.Open {
		t.Error("a posting the board no longer lists is closed")
	}
}

func TestReadBest(t *testing.T) {
	a, _ := homeApp(t)
	asked := map[string]int{}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.URL.Path]++
		mu.Unlock()
		if strings.HasSuffix(r.URL.Path, "/jobs/1") {
			w.Write([]byte(`{"id":1,"title":"Backend Engineer Intern","absolute_url":"https://boards.greenhouse.io/acme/jobs/1","location":{"name":"Berlin"},
				"content":"&lt;p&gt;` + strings.Repeat("You build services in Go, Python and Docker with PostgreSQL. ", 6) + `We sponsor visas. 3+ years of experience required.&lt;/p&gt;"}`))
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()
	old := ats.GreenhouseBase
	ats.GreenhouseBase = srv.URL
	defer func() { ats.GreenhouseBase = old }()

	bare := func(j *store.Job) { j.Match = nil; j.Description = "Season: Summer 2027" }
	live := put(t, a, "Acme", "Backend Engineer Intern", "Berlin, Germany", "intern", 0, bare, func(j *store.Job) { j.URL = "https://boards.greenhouse.io/acme/jobs/1" })
	dead := put(t, a, "Globex", "Backend Engineer Intern", "Berlin, Germany", "intern", 0, bare, func(j *store.Job) { j.URL = "https://boards.greenhouse.io/globex/jobs/2" })

	read, gone := a.ReadBest(context.Background())
	if read != 1 || gone != 1 {
		t.Errorf("read %d, gone %d", read, gone)
	}
	j, _ := a.DB.Get(live.ID)
	if j.Match == nil || j.YearsRequired != 3 || !strings.Contains(j.Description, "Season: Summer 2027") {
		t.Errorf("after reading: match %v, years %d, %.80s", j.Match, j.YearsRequired, j.Description)
	}
	why := ""
	for _, w := range a.Rank(j).Why {
		why += w.Text + "; "
	}
	if !strings.Contains(why, "Helps with the visa") {
		t.Errorf("what the full posting says counts: %s", why)
	}
	if d, _ := a.DB.Get(dead.ID); d.Open {
		t.Error("a posting its board no longer has is closed")
	}
	before := len(asked)
	total := asked["/v1/boards/acme/jobs/1"]
	if again, _ := a.ReadBest(context.Background()); again != 0 || asked["/v1/boards/acme/jobs/1"] != total || len(asked) != before {
		t.Error("a posting is read once")
	}
}
