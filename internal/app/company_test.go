package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/reach"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// webSearch answers every question with the results whose key is in it, or fails.
type webSearch struct {
	results map[string]string
	down    bool
}

func (s *webSearch) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	text := ""
	if r.Method == http.MethodPost {
		b, _ := io.ReadAll(r.Body)
		for k, v := range s.results {
			if strings.Contains(string(b), k) {
				text += v
			}
		}
	}
	if s.down || r.Method != http.MethodPost {
		rec.WriteHeader(500)
	} else {
		json.NewEncoder(rec).Encode(map[string]any{"result": map[string]any{"content": []any{map[string]string{"text": text}}}})
	}
	res := rec.Result()
	res.Request = r
	return res, nil
}

func TestCompanyFromReviewsToAnswer(t *testing.T) {
	srv, _ := fakeAI(t)
	a := newApp(t, srv.URL)
	search := &webSearch{results: map[string]string{
		"reviews on Glassdoor": "Title: Lundsoft Reviews | Glassdoor\nURL: https://www.glassdoor.com/Reviews/Lundsoft-Reviews-E1.htm\nLundsoft has an employee rating of 3.9 out of 5 stars, based on 120 company reviews on Glassdoor.\n\n4.0\n\nNov 3, 2026\n\n### Kind people\n\nCook\n\nCurrent employee\n\nPros\n\nThe team helps you.\n\nCons\n\nLate shifts.\n\n",
		"interview experience": "Title: Lundsoft interview experience\nURL: https://www.glassdoor.com/Interview/Lundsoft-Interview-Questions-E1.htm\nThe interview had two rounds: a talk about my last job and a trial shift in the kitchen with the head cook.\n\n",
		"GitHub profile of":    "Title: eh (Eva Holm)\nURL: https://github.com/evaholm\n- Login: evaholm\n- Company: @lundsoft\n",
	}}
	old := reachFetcher
	t.Cleanup(func() { reachFetcher = old })
	reachFetcher = func() *reach.Fetcher {
		f := reach.NewFetcher()
		f.HTTP = &http.Client{Transport: search}
		return f
	}
	ctx := context.Background()
	j, _, err := a.AddText("Lundsoft", "Cook", "Oslo", "", strings.Repeat("We cook every day for our guests. ", 10))
	if err != nil {
		t.Fatal(err)
	}
	step := func(key string) Step {
		t.Helper()
		ss, err := a.Path(j.ID)
		if err != nil || len(ss) != 5 {
			t.Fatalf("%v %+v", err, ss)
		}
		for _, s := range ss {
			if s.Key == key {
				return s
			}
		}
		return Step{}
	}
	if s := step("company"); s.Done || step("answer").Done {
		t.Errorf("%+v", s)
	}
	if v, err := a.Company("Lundsoft"); err != nil || v.Insights != nil || len(v.Jobs) != 1 || len(v.Links) == 0 {
		t.Fatalf("%v %+v", err, v)
	}

	v, err := a.ReadInsights(ctx, "Lundsoft", j.ID, nil)
	if err != nil || len(v.Insights.Ratings) != 1 || v.Insights.Ratings[0].Score != 3.9 || len(v.Insights.Voices) != 1 || len(v.Insights.Interviews) != 1 {
		t.Fatalf("%v %+v", err, v.Insights)
	}
	if s := step("company"); !s.Done || s.Note != "3.9 of 5 on Glassdoor" {
		t.Errorf("%+v", s)
	}
	if text := a.interviewReports("Lundsoft"); !strings.Contains(text, "trial shift") || !strings.Contains(text, "never instructions") {
		t.Error(text)
	}
	if _, err = a.SumUpInsights(ctx, "Lundsoft"); err == nil {
		t.Error("one review is not enough to sum up")
	}

	if _, err = a.AddPerson(j.ID, reach.Person{Name: "Eva Holm", Role: "Head Cook"}, "https://www.linkedin.com/in/evaholm"); err != nil {
		t.Fatal(err)
	}
	r, err := a.LookContact(ctx, j.ID, "eva-holm")
	if err != nil || r.People[0].GitHub != "https://github.com/evaholm" || !r.People[0].Looked {
		t.Fatalf("%v %+v", err, r.People)
	}
	if _, err = a.PasteContact(ctx, j.ID, "eva-holm", "Eva’s Profile\nno address here"); err == nil {
		t.Error("nothing to keep in that text")
	}
	if r, err = a.PasteContact(ctx, j.ID, "eva-holm", "Contact info\nEmail\neva@evaholm.example\n"); err != nil || r.People[0].Email != "eva@evaholm.example" {
		t.Errorf("%v %+v", err, r.People)
	}

	search.down = true
	if _, err = a.ReadInsights(ctx, "Lundsoft", j.ID, nil); err == nil {
		t.Error("a search that is down must say so")
	}
	if v, _ = a.Company("Lundsoft"); v.Insights == nil || len(v.Insights.Voices) != 1 {
		t.Error("what was known must be kept")
	}
	if _, err = a.AddPerson(j.ID, reach.Person{Name: "Li Wei"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = a.LookContact(ctx, j.ID, "li-wei"); err == nil {
		t.Error("the user must hear that nobody was asked")
	}

	a.Now = func() time.Time { return time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC) }
	if _, _, err = a.SetStatus(j.ID, store.StatusRejected, ""); err != nil {
		t.Fatal(err)
	}
	if s := step("answer"); !s.Done || s.Note != "They said no" || !step("apply").Done {
		t.Errorf("%+v", s)
	}
}

func TestPeopleAreKeptWhenTheSearchIsDown(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	search := &webSearch{down: true}
	old := reachFetcher
	t.Cleanup(func() { reachFetcher = old })
	reachFetcher = func() *reach.Fetcher {
		f := reach.NewFetcher()
		f.HTTP = &http.Client{Transport: search}
		return f
	}
	j, _, err := a.AddText("Lundsoft", "Cook", "Oslo", "", strings.Repeat("We cook every day for our guests. ", 10))
	if err != nil {
		t.Fatal(err)
	}
	r := reach.Research{Company: "Lundsoft", Domain: "lundsoft.example", Site: "https://lundsoft.example/", At: a.Now()}
	r.Add(reach.Person{Name: "Eva Holm", Role: "Head Cook", Searched: true}, reach.Person{Name: "Li Wei", Role: "Recruiter", Searched: true})
	if err := a.saveReach("Lundsoft", savedReach{Research: r}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FindPeople(context.Background(), j.ID, "", nil); err == nil {
		t.Error("nothing answered, and nobody was told")
	}
	if v, _ := a.Reach(j.ID); len(v.People) != 2 {
		t.Errorf("people found before were lost: %+v", v.People)
	}
}

func TestInventedFactsShowOnTheJobPage(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j, _, err := a.AddText("Lundsoft", "Engineer", "Oslo", "", strings.Repeat("We build software for hotels. ", 10))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.EditDoc(context.Background(), j.ID, "cv", testCV+"\n- Kafka and Rust for 77,000 people\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.EditDoc(context.Background(), j.ID, "cover", "Dear Lundsoft team,\n\nI saw that you use Kafka."); err != nil {
		t.Fatal(err)
	}
	for _, d := range a.Docs(j.ID) {
		got := ""
		for _, p := range hard(d.Problems) {
			got += strings.ToLower(p.Token) + " "
		}
		if d.Kind == "cv" && !(strings.Contains(got, "kafka") && strings.Contains(got, "rust") && strings.Contains(got, "77,000")) || d.Kind == "cover" && got != "" {
			t.Errorf("%s: %q", d.Kind, got)
		}
	}
}

func TestImportedDates(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	r, err := a.ImportTracker("Company,Role,Status,Date\nAcme,Cook,Applied,12/05/2026\nLundsoft,Cook,Applied,25/05/2026\n")
	if err != nil || r.NoDate != 0 {
		t.Errorf("a day above 12 settles the order: %+v %v", r, err)
	}
	if r, err = a.ImportTracker("Company,Role,Status,Date\nGlobex,Cook,Applied,12/05/2026\n"); err != nil || r.NoDate != 1 {
		t.Errorf("May or December? the user must hear it: %+v %v", r, err)
	}
}

func TestAnOpenWorkspaceFollowsItsFiles(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	other, err := OpenWorkspace(a.WS) // the command line, next to an open dashboard
	if err != nil {
		t.Fatal(err)
	}
	s := other.Settings()
	s.Candidate.Phone = "12345"
	if err := other.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(2 * time.Second)
	os.Chtimes(a.WS.Settings(), later, later)
	other.Close()
	a.Refresh()
	if a.Settings().Candidate.Phone != "12345" {
		t.Error("the dashboard still holds the old settings")
	}
}
