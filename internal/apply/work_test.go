package apply

import (
	"context"
	"strings"
	"testing"
)

var twoJobs = []Job{
	{Title: "Night Baker", Company: "Corvane Bakery", FromYear: 2022, FromMonth: 4, Now: true, Duties: "Bake 400 loaves\nTrain two apprentices"},
	{Title: "Kitchen Assistant", Company: "Pell & Marsh", FromYear: 2020, FromMonth: 1, ToYear: 2022, ToMonth: 3},
}

func workForm(blocks int, extra ...Field) Page {
	p := Page{}
	add := func(f Field) { p.Fields = append(p.Fields, f) }
	for i := 0; i < blocks; i++ {
		add(Field{Kind: "text", Label: "Employer *", Required: true, Nth: i})
		add(Field{Kind: "text", Label: "Job title *", Required: true, Nth: i})
		add(Field{Kind: "text", Label: "From *", Required: true, Nth: i, Shows: "yyyy-mm"})
		add(Field{Kind: "text", Label: "To *", Required: true, Nth: i, Shows: "yyyy-mm"})
		add(Field{Kind: "checkbox", Label: "I currently work here", Nth: i})
		add(Field{Kind: "textarea", Label: "Main duties", Nth: i, Max: 30})
	}
	p.Fields = append(p.Fields, extra...)
	return p
}

func said(as []Answer) string {
	out := []string{}
	for _, a := range as {
		s := a.Answer
		if a.Need != "" {
			s = "?"
		}
		out = append(out, s)
	}
	return strings.Join(out, "|")
}

func TestWorkHistory(t *testing.T) {
	p := Profile{FullName: "Mina Kestrel", Jobs: twoJobs}
	got := said(Plan(context.Background(), workForm(3), p))
	want := "Corvane Bakery|Night Baker|2022-04||yes|Bake 400 loaves|Pell & Marsh|Kitchen Assistant|2020-01|2022-03|||?|?|?|?||"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// "Title" at the top is Mr or Ms, not the first job
	mr := workForm(1)
	mr.Fields = append([]Field{{Kind: "select", Label: "Title", Options: []string{"Mr", "Ms", "Dr"}}, {Kind: "text", Label: "College"}}, mr.Fields...)
	if as := Plan(context.Background(), mr, p); as[0].Answer != "" || as[2].Answer != "Corvane Bakery" || as[3].Answer != "Night Baker" {
		t.Errorf("salutation moved the jobs: %s", said(as))
	}
	// a CV that can't be read with certainty: every required part is asked
	if got := said(Plan(context.Background(), workForm(1), Profile{})); got != "?|?|?|?||" {
		t.Errorf("no jobs: %s", got)
	}
	// studies have dates too, and they are not a job
	study := workForm(1, Field{Kind: "text", Label: "School *", Required: true}, Field{Kind: "text", Label: "From *", Nth: 1, Required: true})
	if as := Plan(context.Background(), study, p); as[7].Answer != "" {
		t.Errorf("the study began in %q", as[7].Answer)
	}
	// one question about the employer is not a work history
	if as := Plan(context.Background(), Page{Fields: []Field{{Kind: "text", Label: "Company"}, {Kind: "text", Label: "Position"}}}, p); as[0].Source == cvJobs {
		t.Error("filled a work history that is not there")
	}
	// what the user wrote stays, in its own block only
	mine := workForm(2)
	as := Plan(context.Background(), mine, p, Answer{Field: mine.Fields[6], Answer: "Pell and Marsh Ltd", Source: "you"}, Answer{Field: mine.Fields[0], Source: "skipped"})
	if as[0].Answer != "Corvane Bakery" || as[6].Answer != "Pell and Marsh Ltd" {
		t.Errorf("%q, %q", as[0].Answer, as[6].Answer)
	}
}

func TestMonths(t *testing.T) {
	for _, c := range []struct {
		f    Field
		y, m int
		want string
	}{
		{Field{Kind: "text", Label: "From (MM/YYYY)"}, 2022, 4, "04/2022"},
		{Field{Kind: "text", Label: "Start date"}, 2022, 4, "Apr 2022"},
		{Field{Kind: "text", Label: "Start date", Shows: "dd/mm/yyyy"}, 2022, 4, ""},
		{Field{Kind: "date", Label: "Start date"}, 2022, 4, ""},
		{Field{Kind: "text", Label: "From", Shows: "yyyy-mm"}, 2022, 0, ""},
		{Field{Kind: "text", Label: "From year"}, 2022, 4, "2022"},
	} {
		if got := monthFor(c.f, c.y, c.m); got != c.want {
			t.Errorf("%+v: %q, want %q", c.f, got, c.want)
		}
	}
}
