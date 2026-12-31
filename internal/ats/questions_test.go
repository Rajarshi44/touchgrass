package ats

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestFormsAreReadInAdvance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/jobs/ABC/form":
			fmt.Fprint(w, `[{"fields":[{"label":"Address","type":"text","required":true,"value":"Guessed Town"},{"label":"Do you have a visa?","type":"boolean","required":true},{"label":"Degree","type":"dropdown","required":true,"singleOption":true,"options":[{"name":"1","value":"Bachelor"},{"name":"2","value":"Master"}]}]}]`)
		case "/acme/api/offers/":
			fmt.Fprint(w, `{"offers":[{"id":7,"slug":"other","open_questions":[]},{"id":8,"slug":"cook","options_cv":"required","options_phone":"off","open_questions":[{"kind":"infobox","body":"<p>Read this</p>"},{"kind":"single_choice","required":true,"body":"Eligible to work?","open_question_options":[{"body":"Yes"},{"body":"No"}]}]}]}`)
		case "/acme/77/apply":
			fmt.Fprintf(w, `<form><input type="text" name="name" required><input name="email" type="email"><input type="text" name="urls[LinkedIn]"><input type="hidden" value="%s" name="cards[a-1][baseTemplate]"></form>`,
				html.EscapeString(`{"text":"Work","fields":[{"type":"multiple-choice","text":"Will you need sponsorship?","required":true,"options":[{"text":"Yes"},{"text":"No"}]}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	w, h, l := WorkableBase, RecruiteeHost, LeverForms
	defer func() { WorkableBase, RecruiteeHost, LeverForms = w, h, l }()
	WorkableBase, RecruiteeHost, LeverForms = srv.URL, srv.URL, srv.URL
	c := NewClient(5 * time.Second)
	for _, x := range []struct {
		ref   Ref
		n     int
		label string
		kind  string
		opts  []string
	}{
		{Ref{ATS: "workable", JobID: "ABC"}, 3, "Do you have a visa?", "select", []string{"Yes", "No"}},
		{Ref{ATS: "recruitee", Board: "acme", JobID: "cook"}, 4, "Eligible to work?", "select", []string{"Yes", "No"}},
		{Ref{ATS: "lever", Board: "acme", JobID: "77"}, 4, "Will you need sponsorship?", "select", []string{"Yes", "No"}},
	} {
		qs, err := Questions(context.Background(), c, x.ref)
		if err != nil {
			t.Fatal(x.ref.ATS, err)
		}
		i := slices.IndexFunc(qs, func(q Question) bool { return q.Label == x.label })
		if len(qs) != x.n || i < 0 || qs[i].Kind != x.kind || !qs[i].Required || !slices.Equal(qs[i].Options, x.opts) {
			t.Errorf("%s: %+v", x.ref.ATS, qs)
		}
	}
	for link, want := range map[string]Ref{
		"https://apply.workable.com/j/EC5A1078C4":          {ATS: "workable", JobID: "EC5A1078C4"},
		"https://careers.acme.example/o/team-lead":         {ATS: "recruitee", Board: "https://careers.acme.example", JobID: "team-lead"},
		"https://jobs.lever.co/acme/77-88":                 {ATS: "lever", Board: "acme", JobID: "77-88"},
		"https://acme.wd3.myworkdayjobs.com/en-US/jobs/x1": {},
	} {
		if r, _ := FormOf("recruitee", link); r != want {
			t.Errorf("%s: %+v", link, r)
		}
	}
	if _, err := Questions(context.Background(), c, Ref{ATS: "workday", JobID: "1"}); err == nil {
		t.Error("a form that can't be read is not an empty one")
	}
}
