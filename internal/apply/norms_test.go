package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var baker = Profile{FirstName: "Mina", LastName: "Kestrel", FullName: "Mina Kestrel", Email: "mina@example.com", Phone: "+351 912 000 111", City: "Porto", Country: "Portugal", Location: "Porto, Portugal",
	Authorized: []string{"Portugal", "Sweden"}, NeedsSponsorship: true, Salary: "€31,500 a year", AvailableFrom: "7 June 2027", AcceptNotices: true, Jobs: twoJobs}

func answerFor(p Profile, f Field) Answer {
	f.ID, f.Required = "f0", true
	return Plan(context.Background(), Page{Fields: []Field{f}}, p)[0]
}

// "Can you work here without a visa?" and "Do you need a visa?" are opposites.
func TestRightToWorkIsNeverTurnedAround(t *testing.T) {
	yn := []string{"Yes", "No"}
	for _, c := range []struct {
		label, job string
		options    []string
		want       string
	}{
		{"Can you work in Sweden without sponsorship?", "", yn, "Yes"},
		{"Can you work in Canada without sponsorship?", "", yn, "No"},
		{"Are you able to work in Canada without a work permit? (required)", "", yn, "No"},
		{"Are you permitted to work in Sweden?", "", yn, "Yes"},
		{"Do you need sponsorship to work in Canada?", "", yn, "Yes"},
		{"Do you need sponsorship to work in Sweden?", "", yn, "No"},
		{"¿Tienes permiso de trabajo en Portugal?", "", []string{"Sí", "No"}, "Sí"},
		{"¿Necesitas un visado para trabajar en Canadá?", "Toronto, Canada", []string{"Sí", "No"}, "Sí"},
		{"Haben Sie eine Arbeitserlaubnis für Deutschland?", "", []string{"Ja", "Nein"}, "Nein"},
		{"Benötigen Sie eine Arbeitserlaubnis für Deutschland?", "", []string{"Ja", "Nein"}, "Ja"},
		{"Mag u in Nederland werken zonder werkvergunning?", "", []string{"Ja", "Nee"}, "Nee"},
		{"Heeft u een werkvergunning nodig voor Nederland?", "", []string{"Ja", "Nee"}, "Ja"},
	} {
		p := baker
		p.JobCountry = c.job
		if a := answerFor(p, Field{Kind: "radio", Label: c.label, Options: c.options}); a.Answer != c.want {
			t.Errorf("%s: %q (%s), want %q", c.label, a.Answer, a.Need, c.want)
		}
	}
	// the country stands in the question beside it
	as := Plan(context.Background(), Page{Fields: []Field{
		{ID: "a", Kind: "select", Label: "Are you authorized to work in Canada?", Options: yn, Required: true},
		{ID: "b", Kind: "select", Label: "Will you require a visa now or later?", Options: yn, Required: true}}}, baker)
	if as[0].Answer != "No" || as[1].Answer != "Yes" {
		t.Errorf("side by side: %q, %q", as[0].Answer, as[1].Answer)
	}
}

func TestSalaryAndDatesInTheFormsTerms(t *testing.T) {
	for _, c := range []struct {
		f    Field
		want string
	}{
		{Field{Kind: "text", Label: "Salary expectation"}, "€31,500 a year"},
		{Field{Kind: "number", Label: "Salary expectation (EUR per year)"}, "31500"},
		{Field{Kind: "text", Digits: true, Label: "Gehaltsvorstellung (€ pro Jahr)"}, "31500"},
		{Field{Kind: "text", Label: "Salary expectation (GBP a year)"}, ""},
		{Field{Kind: "text", Label: "Salary expectation in euros per month"}, ""},
		{Field{Kind: "text", Label: "Start date", Shows: "dd.mm.yyyy"}, "07.06.2027"},
		{Field{Kind: "text", Label: "Start date (MM/DD/YYYY)"}, "06/07/2027"},
		{Field{Kind: "date", Label: "Start date"}, "2027-06-07"},
		{Field{Kind: "text", Label: "Where do you live?"}, "Porto, Portugal"},
		{Field{Kind: "text", Label: "Town or city"}, "Porto"},
	} {
		if a := answerFor(baker, c.f); a.Answer != c.want {
			t.Errorf("%s: %q (%s), want %q", c.f.Label, a.Answer, a.Need, c.want)
		}
	}
	later := baker
	later.AvailableFrom = "June 2027"
	if a := answerFor(later, Field{Kind: "text", Label: "Start date", Shows: "dd/mm/yyyy"}); a.Answer != "" || a.Need == "" {
		t.Errorf("a day was made up: %q", a.Answer)
	}
	for in, want := range map[string]string{"1999-02-03": "03-02-1999", "3 Feb 1999": "3 Feb 1999"} {
		if got := InShape(Field{Kind: "text", Label: "Geburtsdatum TT-MM-JJJJ"}, in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

// Shapes and habits of genuine company forms, each a fault touchgrass once had.
func TestNormsOfCompanyForms(t *testing.T) {
	const block = `<fieldset class=job><legend>Job N</legend><p><label for=eN>Company</label><input id=eN name=e[N]></p><p><label for=tN>Position held</label><input id=tN name=t[N]></p><p><label for=fN>Start month</label><input id=fN type=month name=f[N]></p><p><label for=uN>End month</label><input id=uN type=month name=u[N]></p><label><input type=checkbox name=n[N] value=1> I still work here</label></fieldset>`
	const labels = `<form method=post action="/labels">
<p>Your résumé (PDF) *<br><input type=file name=attachment></p>
<p>Do you hold a forklift licence? *<br><label><input type=radio name=fork value=y> Yes</label> <label><input type=radio name=fork value=n> No</label></p>
<label>Level of Swedish<select name=sv><option value="">Pick one</option><option>None</option><option>Fluent</option></select></label>
<div class=dd><div class=t>Favourite shift *</div><div class=l style="display:none"><div>Early</div><div>Late</div></div><input type=hidden name=shift></div>
<input name=site placeholder="Your website (optional)">
<label for=c>Where are you based?</label><input id=c name=place role=combobox autocomplete=off><input type=hidden name=place_id id=pid><ul id=s hidden></ul>
<button class=go>Send it</button></form>
<script>const d=document.querySelector('.dd'),l=d.children[1];d.children[0].onclick=()=>l.style.display='block';for(const o of l.children)o.onclick=()=>{d.children[0].textContent=o.textContent;d.children[2].value=o.textContent;l.style.display='none'};
c.oninput=()=>{pid.value='';setTimeout(()=>{s.innerHTML=/^porto$/i.test(c.value)?'<li>Porto Alegre, Brazil</li><li>Porto, Norte, Portugal</li>':'<li>Nothing found</li>';s.hidden=false;for(const x of s.children)x.onmousedown=()=>{if(x.textContent!='Nothing found'){c.value=x.textContent;pid.value='ok'}s.hidden=true}},120)}</script>`
	const strict = `%s<form method=post action="/strict" novalidate><label for=nm>Name</label><input id=nm name=nm value="%s"><label for=pay>Desired salary</label><input id=pay name=pay>%s<button>Apply now</button></form>`
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		post := r.Method == http.MethodPost
		if post {
			r.ParseMultipartForm(1 << 20)
			sent = append(sent, r.URL.Path)
		}
		switch {
		case r.URL.Path == "/strict" && post && r.FormValue("pay") != "31500":
			fmt.Fprintf(w, strict, `<div role=alert>One answer needs another look</div>`, "Mina Kestrel", `<div class=msg id="pay-error">Whole number only, please</div>`)
		case post && r.URL.Path == "/work":
			fmt.Fprintf(w, "<h1>Thank you for applying!</h1><p>%s | %s | %s | %s | %s | %s | %s | %s</p>", r.FormValue("e[0]"), r.FormValue("t[0]"), r.FormValue("f[0]"), r.FormValue("n[0]"), r.FormValue("e[1]"), r.FormValue("t[1]"), r.FormValue("f[1]"), r.FormValue("u[1]"))
		case post:
			fmt.Fprintf(w, "<h1>Thanks!</h1><p>%s %s %s %s</p>", r.FormValue("fork"), r.FormValue("shift"), r.FormValue("place"), r.FormValue("place_id"))
		case r.URL.Path == "/work":
			fmt.Fprint(w, `<form method=post action="/work"><div id=jobs>`+strings.ReplaceAll(block, "N", "0")+`</div><button type=button id=more>+ Add another job</button><button>Submit application</button></form><script>let n=1;more.onclick=()=>jobs.insertAdjacentHTML('beforeend',`+"`"+strings.ReplaceAll(block, "N", "${n}")+"`"+`)&&n++;more.addEventListener('click',()=>n++)</script>`)
		case r.URL.Path == "/strict":
			fmt.Fprintf(w, strict, "", "", "")
		default:
			fmt.Fprint(w, labels)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ctx = WithJobs(ctx, len(baker.Jobs))
	tab := newTab(t)
	me := baker
	me.Resume = filepath.Join(t.TempDir(), "cv.pdf")
	os.WriteFile(me.Resume, []byte("%PDF-1.4 test"), 0o600)
	plan := func(pg Page, done []Answer) []Answer { return Plan(ctx, pg, me, done...) }

	o := Run(ctx, tab, srv.URL+"/work", nil, plan, true)
	if want := "Corvane Bakery | Night Baker | 2022-04 | 1 | Pell & Marsh | Kitchen Assistant | 2020-01 | 2022-03"; o.State != "submitted" || !strings.Contains(o.Confirmation, want) {
		t.Errorf("work history: %s %s\n%s", o.State, o.Reason, o.Confirmation)
	}

	pg, err := Open(ctx, tab, srv.URL+"/labels")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Field{}
	for _, f := range pg.Fields {
		got[f.Label] = f
	}
	for _, want := range []string{"Your résumé (PDF) *", "Do you hold a forklift licence? *", "Level of Swedish", "Favourite shift *", "Your website (optional)", "Where are you based?"} {
		if _, ok := got[want]; !ok {
			t.Errorf("no question %q in %v", want, pg.Fields)
		}
	}
	mine := []Answer{{Field: got["Do you hold a forklift licence? *"], Answer: "No", Source: "you"}, {Field: got["Favourite shift *"], Answer: "Late", Source: "you"}}
	o = Run(ctx, tab, srv.URL+"/labels", mine, plan, true)
	if o.State != "submitted" || !strings.Contains(o.Confirmation, "n Late Porto, Norte, Portugal ok") {
		t.Errorf("labels: %s %s %s", o.State, o.Reason, o.Confirmation)
	}

	// The rules show only after sending: each complaint stands beside its answer.
	o = Run(ctx, tab, srv.URL+"/strict", nil, plan, true)
	pay := o.Answers[len(o.Answers)-1]
	if o.State != "needs_you" || !strings.Contains(pay.Need, "Whole number only") || pay.Answer != "31500" {
		t.Fatalf("late rules: %s %s %+v", o.State, o.Reason, pay)
	}
	if o = Run(ctx, tab, srv.URL+"/strict", o.Answers, plan, true); o.State != "submitted" {
		t.Errorf("corrected: %s %s", o.State, o.Reason)
	}
	if len(sent) != 4 {
		t.Errorf("sent %v", sent)
	}
}
