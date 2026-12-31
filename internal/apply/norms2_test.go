package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLimitsOnTheRightToWork(t *testing.T) {
	yn := []string{"Yes", "No"}
	p := baker
	p.Facts = map[string]string{"citizenship": "Portugal"}
	for _, c := range []struct {
		label, want string
	}{
		{"Is your right to work in Portugal restricted in any way?", "No"},
		{"Do you have any limitations on your eligibility to work in Spain?", "No"}, // a citizen of the EU
		{"Are there any conditions on your permission to work in Sweden?", "No"},
		{"Are there any restrictions on your right to work in Canada?", ""},
		{"Can you work in Sweden without restriction?", "Yes"},
	} {
		if a := answerFor(p, Field{Kind: "radio", Label: c.label, Options: yn}); a.Answer != c.want || c.want == "" && a.Need == "" {
			t.Errorf("%s: %q (%s), want %q", c.label, a.Answer, a.Need, c.want)
		}
	}
	p.Facts = nil // a permit may carry limits that Settings do not know
	if a := answerFor(p, Field{Kind: "radio", Label: "Are there any restrictions on your right to work in Sweden?", Options: yn}); a.Answer != "" || a.Need == "" {
		t.Errorf("a permit was called unrestricted: %q", a.Answer)
	}
	p.Facts = map[string]string{"citizenship": "Ireland"}
	if a := answerFor(p, Field{Kind: "radio", Label: "Do any restrictions apply to your right to work in the United Kingdom?", Options: yn}); a.Answer != "No" {
		t.Errorf("Common Travel Area: %q (%s)", a.Answer, a.Need)
	}
}

func TestPhoneBesideItsCountryCode(t *testing.T) {
	list := Field{ID: "c", Kind: "select", Label: "Code", Options: []string{"Spain +34", "Portugal +351", "Sweden +46"}}
	for _, c := range []struct {
		fields []Field
		want   string
	}{
		{[]Field{list, {ID: "p", Kind: "tel", Label: "Phone"}}, "912 000 111"},
		{[]Field{{ID: "p", Kind: "tel", Label: "Phone"}, list}, "912 000 111"},
		{[]Field{{ID: "p", Kind: "tel", Label: "Phone (without country code)"}}, "912 000 111"},
		{[]Field{{ID: "p", Kind: "tel", Label: "Phone (with country code)"}}, "+351 912 000 111"},
		{[]Field{list, {ID: "x", Kind: "text", Label: "City"}, {ID: "p", Kind: "tel", Label: "Phone"}}, "+351 912 000 111"},
	} {
		for _, a := range Plan(context.Background(), Page{Fields: c.fields}, baker) {
			if a.ID == "p" && a.Answer != c.want {
				t.Errorf("%v: %q, want %q", c.fields, a.Answer, c.want)
			}
		}
	}
	if a := answerFor(baker, Field{Kind: "text", Label: "Date signed", Hint: "DD/MM/YYYY"}); a.Answer != time.Now().Format("02/01/2006") {
		t.Errorf("date signed: %q", a.Answer)
	}
}

func TestAnotherPersonIsAsked(t *testing.T) {
	for _, l := range []string{"First referee: Full name", "Reference 2: Email address", "Emergency contact: Phone", "Referenzperson: Name", "Next of kin: Mobile number"} {
		if a := answerFor(baker, Field{Kind: "text", Label: l}); a.Answer != "" || a.Need == "" {
			t.Errorf("%s was answered with the user's own %q", l, a.Answer)
		}
	}
}

func TestWordsOfOtherLanguages(t *testing.T) {
	p := baker
	p.Facts = map[string]string{"education": "Bachelor's"}
	for _, c := range []struct {
		f    Field
		want string
	}{
		{Field{Kind: "text", Label: "Cidade de residência *"}, "Porto"},
		{Field{Kind: "radio", Label: "Do you have the right to live and work in Sweden?", Options: []string{"Yes", "No"}}, "Yes"},
		{Field{Kind: "text", Label: "Available from"}, "7 June 2027"},
		{Field{Kind: "text", Label: "City where you currently live"}, "Porto"},
		{Field{Kind: "select", Label: "Wohnsitzland", Options: []string{"Deutschland", "Österreich", "Portugal"}}, "Portugal"},
		{Field{Kind: "select", Label: "居住国", Options: []string{"日本", "ポルトガル", "その他"}}, "ポルトガル"},
		{Field{Kind: "radio", Label: "Current residence", Options: []string{"In Japan", "Outside Japan"}}, "Outside Japan"},
		{Field{Kind: "select", Label: "Habilitações académicas", Options: []string{"12.º ano", "Licenciatura", "Mestrado"}}, "Licenciatura"},
		{Field{Kind: "radio", Label: "Precisa de visto para trabalhar no Canadá?", Options: []string{"Sim", "Não"}}, "Sim"},
		{Field{Kind: "select", Label: "Date you can join: Month", Options: []string{"5", "6", "7"}}, ""}, // the label does not say that it is a start date
		{Field{Kind: "select", Label: "Earliest start date: Month", Options: []string{"5", "6", "7"}}, "6"},
		{Field{Kind: "select", Label: "Earliest start date: Day", Options: []string{"6", "7", "8"}}, "7"},
	} {
		if a := answerFor(p, c.f); a.Answer != c.want {
			t.Errorf("%s: %q (%s), want %q", c.f.Label, a.Answer, a.Need, c.want)
		}
	}
	// only the consent the form needs is given
	as := Plan(context.Background(), Page{Fields: []Field{
		{ID: "a", Kind: "checkbox", Label: "J'accepte la politique de confidentialité *", Required: true},
		{ID: "b", Kind: "checkbox", Label: "J'accepte de recevoir vos actualités"},
		{ID: "c", Kind: "checkbox", Label: "I agree that you may keep my CV for future vacancies"}}}, p)
	if as[0].Answer != "yes" || as[1].Answer != "" || as[2].Answer != "" {
		t.Errorf("consents: %q %q %q", as[0].Answer, as[1].Answer, as[2].Answer)
	}
	p.School, p.Degree, p.Major, p.EduFrom, p.Graduation = "Corvane University", "BSc", "Baking Science", "2014", "2018"
	for l, want := range map[string]string{"Name of university": "Corvane University", "Major": "Baking Science", "Degree": "BSc", "Year enrolled": "2014", "Year of graduation": "2018"} {
		if a := answerFor(p, Field{Kind: "text", Label: l}); a.Answer != want {
			t.Errorf("%s: %q (%s), want %q", l, a.Answer, a.Need, want)
		}
	}
}

// Pages built the way employers build them, each with one habit of its own.
var habits = map[string]string{
	"components": `<h1>Kiln Operator</h1><form id="f"><k-text name="mail" label="Email" type="email"></k-text><k-text name="given" label="First name"></k-text><k-file name="doc" label="CV"></k-file><k-list name="day" label="Which shift suits you?"></k-list><k-button>Submit application</k-button></form><div id="ok" hidden>Your application has been received.</div>
<script>
class K extends HTMLElement{static formAssociated=true;constructor(){super();this.i=this.attachInternals();this.r=this.attachShadow({mode:'open'})}}
customElements.define('k-text',class extends K{connectedCallback(){this.r.innerHTML='<label for="x">'+this.getAttribute('label')+' *</label><input id="x">';this.r.getElementById('x').oninput=e=>this.i.setFormValue(e.target.value)}});
customElements.define('k-file',class extends K{connectedCallback(){this.r.innerHTML='<span>'+this.getAttribute('label')+' *</span><input id="x" type="file"><label for="x">Choose a file</label>';this.r.getElementById('x').onchange=e=>this.i.setFormValue(e.target.files[0])}});
customElements.define('k-list',class extends K{connectedCallback(){this.r.innerHTML='<span id="t">'+this.getAttribute('label')+'</span><button type="button" aria-haspopup="listbox" aria-controls="o" aria-labelledby="t v"><span id="v">Choose</span></button><ul role="listbox" id="o" style="display:none"><li role="option">Early</li><li role="option">Late</li></ul>';const o=this.r.getElementById('o');this.r.querySelector('button').onclick=()=>o.style.display='block';for(const l of o.children)l.onclick=()=>{this.r.getElementById('v').textContent=l.textContent;this.i.setFormValue(l.textContent);o.style.display='none'}}});
customElements.define('k-button',class extends K{connectedCallback(){this.r.innerHTML='<button type="button"><slot></slot></button>';this.r.querySelector('button').onclick=()=>this.i.form.requestSubmit()}});
f.onsubmit=async e=>{e.preventDefault();await fetch('/components',{method:'POST',body:new FormData(f)});ok.hidden=false}
</script>`,
	"alert": `<h1>Port Agent</h1><p>This vacancy: Die Stelle ist bereits besetzt.</p><h2>Job alert</h2><form method="post"><label>Name<input name="n"></label><label>Email<input type="email" name="e" required></label><button>Subscribe</button></form>`,
	"referee": `<h1>Night Porter</h1><form method="post"><label>Full name *<input name="me" required></label><label>Email *<input name="mail" type="email" required></label>
<fieldset><legend>First referee</legend><label>Full name *<input name="r1" required></label><label>Phone *<input name="r1p" type="tel" required></label></fieldset><button>Submit application</button></form>`,
	"grid": `<h1>Guide</h1><form method="post"><label>Email *<input name="mail" type="email" required></label><table><caption>Your languages *</caption><tr><td></td><th>None</th><th>Some</th><th>Fluent</th></tr>
<tr><th>Greek</th><td><input type="radio" name="el" value="0" required></td><td><input type="radio" name="el" value="1"></td><td><input type="radio" name="el" value="2"></td></tr>
<tr><th>Finnish</th><td><input type="radio" name="fi" value="0" required></td><td><input type="radio" name="fi" value="1"></td><td><input type="radio" name="fi" value="2"></td></tr></table><button>Submit application</button></form>`,
	"confirm": `<h1>Welder</h1><form method="post" action="/confirm"><label>Email *<input name="mail" type="email" required></label><button type="submit">Check what you entered</button></form>`,
	"steps": `<h1>Florist</h1><div id="hi"><p>It takes three minutes.</p><button type="button" id="go">Begin</button></div><form id="f" hidden></form><div id="end" hidden></div><script>
const Q=[['What is your first name?','first','text'],['And your last name?','last','text'],['Your email?','mail','email']];let n=0;const d={};
const show=()=>{f.innerHTML='<h2></h2><input required><button>OK</button>';f.children[0].textContent=Q[n][0];f.children[1].type=Q[n][2];f.children[2].textContent=n==2?'Submit':'OK'};
go.onclick=()=>{hi.hidden=true;f.hidden=false;show()};f.onsubmit=async e=>{e.preventDefault();d[Q[n][1]]=f.children[1].value;if(++n<3)return show();const b=new FormData();for(const k in d)b.append(k,d[k]);await fetch('/steps',{method:'POST',body:b});f.remove();end.textContent='Thank you for applying.';end.hidden=false}</script>`,
	"opens": `<h1>Miller</h1><form method="post"><label>Email *<input name="mail" type="email" required></label><fieldset><legend>Do you require visa sponsorship to work in Canada? *</legend><label><input type="radio" name="v" value="y" required> Yes</label><label><input type="radio" name="v" value="n"> No</label></fieldset>
<div id="more" hidden><label>Phone number *<input name="tel" type="tel" id="p" disabled required></label></div><button>Submit application</button></form><script>document.forms[0].onchange=e=>{if(e.target.name==='v'){more.hidden=e.target.value!=='y';p.disabled=more.hidden}}</script>`,
	"phone":   `<h1>Cooper</h1><form method="post"><label>Email *<input name="mail" type="email" required></label><label>Phone *<input name="tel" required></label><button>Submit application</button></form>`,
	"refuses": `<h1>Diver</h1><form method="post"><label>Email *<input name="mail" type="email" required></label><label>Phone *<input name="tel" required></label><button>Submit application</button></form>`,
}

func TestHabitsOfCompanyForms(t *testing.T) {
	var mu sync.Mutex
	posts := map[string][]map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		name := strings.Trim(r.URL.Path, "/")
		if r.Method != "POST" {
			fmt.Fprint(w, habits[name])
			return
		}
		r.ParseMultipartForm(1 << 20)
		got := map[string]string{}
		for k, v := range r.Form {
			got[k] = strings.Join(v, ",")
		}
		if r.MultipartForm != nil {
			for k, v := range r.MultipartForm.File {
				got[k] = v[0].Filename
			}
		}
		mu.Lock()
		posts[name] = append(posts[name], got)
		mu.Unlock()
		switch {
		case name == "confirm" && got["done"] == "":
			fmt.Fprintf(w, `<h1>Confirmation</h1><p>Your entry is not complete yet.</p><p>%s</p><form method="post" action="/confirm"><input type="hidden" name="done" value="1"><button type="button">Back</button><button>Submit entry</button></form>`, got["mail"])
		case name == "phone" && strings.Contains(got["tel"], " "):
			fmt.Fprintf(w, `<div role="alert">Your application has not been sent.</div><form method="post"><label>Email *<input name="mail" type="email" value="%s" required></label><label for="tel">Phone *</label><input name="tel" id="tel" value="%s" aria-invalid="true" aria-describedby="m" required><i id="m">Numbers without spaces, please.</i><button>Submit application</button></form>`, got["mail"], got["tel"])
		case name == "refuses":
			fmt.Fprint(w, `<h1>We cannot accept your application</h1><p>Thank you for your interest. Your application was not accepted.</p>`)
		default:
			fmt.Fprint(w, `<h1>Thank you for applying</h1><p>Your application has been received.</p>`)
		}
	}))
	defer srv.Close()
	resume := filepath.Join(t.TempDir(), "cv.pdf")
	os.WriteFile(resume, []byte("%PDF-1.4"), 0o600)
	p := baker
	p.Resume = resume
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	plan := func(page Page, known []Answer) []Answer { return Plan(ctx, page, p, known...) }
	type want struct {
		name, state, reason string
		post                map[string]string // what the last post must hold
		posts               int
	}
	cases := []want{
		{"components", "submitted", "", map[string]string{"mail": p.Email, "given": "Mina", "doc": "cv.pdf", "day": "Late"}, 1},
		{"alert", "failed", "no longer", nil, 0},
		{"referee", "needs_you", "2 question(s)", nil, 0},
		{"grid", "needs_you", "2 question(s)", nil, 0},
		{"confirm", "submitted", "", map[string]string{"done": "1"}, 2},
		{"steps", "submitted", "", map[string]string{"first": "Mina", "last": "Kestrel", "mail": p.Email}, 1},
		{"opens", "submitted", "", map[string]string{"v": "y", "tel": p.Phone}, 1},
		{"phone", "submitted", "", map[string]string{"tel": "+351912000111"}, 2},
		{"refuses", "failed", "not sent", nil, 1},
	}
	tabs := newTabs(t, 3)
	var wg sync.WaitGroup
	for lane := range tabs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := lane; i < len(cases); i += len(tabs) {
				c := cases[i]
				said := []Answer{{Field: Field{Kind: "combobox", Label: "Which shift suits you?"}, Answer: "Late", Source: "you"}}
				out := Run(ctx, tabs[lane], srv.URL+"/"+c.name, said, plan, true)
				mu.Lock()
				got := posts[c.name]
				mu.Unlock()
				if out.State != c.state || !strings.Contains(out.Reason, c.reason) || len(got) != c.posts {
					t.Errorf("%s: %s %q, %d post(s) %v", c.name, out.State, out.Reason, len(got), got)
					continue
				}
				for k, v := range c.post {
					if got[len(got)-1][k] != v {
						t.Errorf("%s: %s = %q, want %q", c.name, k, got[len(got)-1][k], v)
					}
				}
				for _, a := range out.Answers {
					if c.name == "referee" && strings.Contains(a.Label, "referee") != (a.Need != "") {
						t.Errorf("referee: %q was answered %q (%s)", a.Label, a.Answer, a.Need)
					}
					if c.name == "grid" && a.Kind == "radio" && (strings.Join(a.Options, "|") != "None|Some|Fluent" || !strings.HasPrefix(a.Label, "Your languages: ")) {
						t.Errorf("grid: %q with %v", a.Label, a.Options)
					}
				}
			}
		}()
	}
	wg.Wait()
}
