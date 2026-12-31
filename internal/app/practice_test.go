package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/reach"
)

// aiServer is an AI that answers with whatever the test wants next.
func aiServer(t *testing.T, say func() string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": say()}}}})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestPracticeKeepsToTheFacts(t *testing.T) {
	answer := ""
	srv := aiServer(t, func() string { return answer })
	a := newApp(t, srv)
	ctx := context.Background()
	j := addJob(t, a, "Acme", "Backend Engineer")
	other := addJob(t, a, "Acme", "Backend Engineer II")
	if n, err := a.Debrief(other.ID, "1. How do you test a queue?\n- How do you test a queue?\n\nWhy Go?"); err != nil || n != 2 {
		t.Fatalf("debrief kept %d, %v", n, err)
	}
	_, _, user, err := a.PracticePrompt(ctx, j.ID)
	if err != nil || !strings.Contains(user, "How do you test a queue?") {
		t.Fatalf("the real question does not come back: %v", err)
	}
	answer = `Here you go: {"questions":[{"q":"How do you test a queue?","kind":"technical","why":"x"},{"q":"","kind":"gap"},{"q":"Why us?","kind":"motivation","why":"y"}]}`
	p, err := a.StartPractice(ctx, j.ID)
	if err != nil || len(p.Questions) != 2 || p.Questions[0].Real != "Acme" {
		t.Fatalf("%+v %v", p, err)
	}
	answer = `{"strength":9,"good":["clear"],"missing":["a result"],"better":"I would start small. I led a team of 40 people on Kubernetes. That is how I test."}`
	p, err = a.AnswerPractice(ctx, j.ID, 0, "I would send test messages and count them.")
	if err != nil {
		t.Fatal(err)
	}
	q := p.Questions[0]
	if strings.Contains(q.Better, "40") || strings.Contains(q.Better, "Kubernetes") || q.Note == "" || q.Strength != 5 || !strings.Contains(q.Better, "start small") {
		t.Errorf("an invented claim got through: %+v", q)
	}
	if got := a.Practice(j.ID); got.Questions[0].Answer == "" {
		t.Error("the answer was not kept")
	}
	if _, err := a.AnswerPractice(ctx, j.ID, 7, "one two three four"); err == nil {
		t.Error("a question that does not exist was answered")
	}
}

func TestOfferPointsAreQuoted(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j := addJob(t, a, "Acme", "Backend Intern")
	offer := `Dear Ana, we offer you the role of Backend Intern from 2 February 2027. Your stipend is INR 40,000 per month.
You must pay a refundable security deposit of INR 5,000 before joining. A service agreement of 18 months applies.
Please confirm by 10 January 2027.`
	o, err := a.SaveOffer(j.ID, offer, `{"pay":"INR 40,000 per month","start":"2 February 2027","deadline":"20 January 2027",
"points":[{"quote":"Please confirm by 10 January 2027","plain":"Answer by then","concern":"ask"},{"quote":"You get 30 days of holiday","plain":"Good holidays","concern":"fine"}],
"differs":["The posting said INR 60,000"],"ask":["Does the 18 months bond shrink over time?"],"reply":"Thank you. I have another offer of INR 90,000, can you match it?"}`)
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, p := range o.Points {
		got += p.Concern + ":" + p.Quote + "\n"
	}
	for _, want := range []string{"careful:You must pay a refundable security deposit", "careful:A service agreement", "ask:Please confirm"} {
		if !strings.Contains(strings.ReplaceAll(got, ": ", ":"), want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "holiday") || o.Deadline != "10 January 2027" || len(o.Differs) != 0 || len(o.Ask) != 1 || o.Reply != "" || o.Pay == "" || o.Start == "" {
		t.Errorf("something the offer does not say got through: %+v", o)
	}
	if a.Offer(j.ID) == nil {
		t.Error("the check was not kept")
	}
	// Without an AI the clauses that matter are still found.
	s := a.Settings()
	s.AI = config.AI{Provider: "harness"}
	if err := config.SaveSettings(a.WS.Settings(), s); err != nil {
		t.Fatal(err)
	}
	b, err := OpenWorkspace(a.WS)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if o, err := b.CheckOffer(context.Background(), j.ID, offer); err != nil || len(o.Points) < 2 {
		t.Errorf("%+v %v", o, err)
	}
}

func TestSecondDraftAndCompanyFacts(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j := addJob(t, a, "Acme", "Backend Engineer")
	own, _ := a.CV()
	if d := a.dropped(j, "# Ana\nBuilt things."); len(d) == 0 && strings.Contains(own, "PostgreSQL") {
		t.Error("a skill the posting asks for was dropped without a word")
	}
	if w := a.wishes(j, "cover", "I am writing to apply. I am passionate about data."); len(w) == 0 {
		t.Error("worn phrases passed")
	}
	a.saveReach("Acme", savedReach{Research: reach.Research{Company: "Acme", SiteSure: true, Pages: []reach.Page{{Kind: "post", Title: "Scaling", Text: "Our pipeline moves 730 million rows a day."}}}})
	if !strings.Contains(a.companyFacts("Acme"), "730 million") {
		t.Error("the letter does not get what the company says about itself")
	}
	if ps := hard(a.factProblems(j, "cover", "You write: “Our pipeline moves 730 million rows a day.”")); len(ps) > 0 {
		t.Errorf("a fact about the company was called invented: %+v", ps)
	}
	if ps := hard(a.factProblems(j, "cover", "At Acme I built a pipeline that moves 730 million rows a day.")); len(ps) == 0 {
		t.Error("the company's number was passed off as the user's work")
	}
}
