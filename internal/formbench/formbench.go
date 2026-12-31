// Package formbench measures how accurately touchgrass fills application forms.
//
// It serves forms built the way each applicant tracking system builds its own
// (the same kinds of labels, hidden file inputs, typeahead dropdowns, button
// choices and multi-page steps), fills them with a real browser for a made-up
// candidate, submits them to a local server, and compares every field the server
// received with the right answer. The forms are models written for this test, not
// copies of live sites, and nothing leaves this computer.
//
// A field counts as right when the right value arrived, or when the question has
// no answer in the candidate's details and touchgrass asked instead of guessing.
package formbench

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/browser"
)

//go:embed forms/*.html
var forms embed.FS

// Form is one benchmark form and its right answers.
type Form struct {
	Name       string            // file name without .html
	System     string            // the system it is modelled on
	JobCountry string            // where the job is
	Expect     map[string]string // field name → the value that must arrive
	Ask        map[string]string // field name → what the "user" answers; touchgrass must ask, not guess
	Empty      []string          // optional fields that must stay empty
}

const resumeName = "Asha_Rao_CV.pdf"

// Profile is the made-up candidate every form is filled for.
func Profile(resume string) apply.Profile {
	return apply.Profile{FirstName: "Asha", LastName: "Rao", FullName: "Asha Rao", Email: "asha.rao@example.com", Phone: "+91 90000 00000",
		Location: "Kolkata, India", City: "Kolkata", Country: "India", LinkedIn: "https://www.linkedin.com/in/asha-rao",
		GitHub: "https://github.com/asha-rao", Website: "https://asharao.example", School: "Example Institute of Technology",
		Degree: "B.Tech Computer Science", Graduation: "2027-06", CurrentCompany: "Lumen Labs", Authorized: []string{"India"},
		NeedsSponsorship: true, Salary: "12 LPA", AvailableFrom: "July 2027", HowHeard: "Company website", Relocate: true,
		AcceptNotices: true, Resume: resume,
		Jobs: []apply.Job{{Title: "Software Engineering Intern", Company: "Lumen Labs", FromYear: 2026, FromMonth: 1, Now: true}}}
}

const (
	email    = "asha.rao@example.com"
	phone    = "+91 90000 00000"
	linkedin = "https://www.linkedin.com/in/asha-rao"
	github   = "https://github.com/asha-rao"
	website  = "https://asharao.example"
)

// Forms are the benchmark forms.
var Forms = []Form{
	{Name: "greenhouse", System: "Greenhouse", JobCountry: "United States",
		Expect: map[string]string{"first_name": "Asha", "last_name": "Rao", "email": email, "phone": phone, "country": "India",
			"resume": resumeName, "linkedin": linkedin, "website": website, "authorized": "No", "sponsorship": "Yes",
			"gender": "Decline To Self Identify", "race": "Decline To Self Identify", "veteran": "I don't wish to answer",
			"disability": "I do not want to answer"},
		Ask:   map[string]string{"why": "I like the data tooling you build."},
		Empty: []string{"cover_letter"}},
	{Name: "lever", System: "Lever", JobCountry: "India",
		Expect: map[string]string{"name": "Asha Rao", "email": email, "phone": phone, "org": "Lumen Labs", "resume": resumeName,
			"urls[LinkedIn]": linkedin, "urls[GitHub]": github, "urls[Portfolio]": website, "cards[a1][field0]": "Yes",
			"cards[a1][field1]": "12 LPA", "cards[a1][field2]": "July 2027", "consent[store]": "on"},
		Ask:   map[string]string{"cards[a1][field3]": "The dashboard. I would make exports faster."},
		Empty: []string{"comments"}},
	{Name: "ashby", System: "Ashby", JobCountry: "United States",
		Expect: map[string]string{"_systemfield_name": "Asha Rao", "_systemfield_email": email, "phone": phone,
			"_systemfield_resume": resumeName, "location": "Kolkata, India", "linkedin": linkedin, "github": github,
			"sponsorship": "Yes", "source": "Company website"},
		Ask:   map[string]string{"proud": "A job search tool written in Go."},
		Empty: []string{"pronouns"}},
	{Name: "workday", System: "Workday", JobCountry: "India",
		Expect: map[string]string{"source": "Company Website", "country": "India", "firstName": "Asha", "lastName": "Rao", "city": "Kolkata",
			"email": email, "phoneNumber": phone, "school": "Example Institute of Technology", "resume": resumeName, "linkedin": linkedin,
			"authorized": "Yes", "sponsorship": "No", "relocate": "Yes", "gender": "I do not wish to answer", "terms": "on",
			"degree": "Bachelor's Degree"}, // a B.Tech is one
		Ask: map[string]string{"phoneType": "Mobile"}},
	{Name: "smartrecruiters", System: "SmartRecruiters", JobCountry: "India",
		Expect: map[string]string{"firstName": "Asha", "lastName": "Rao", "email": email, "confirmEmail": email, "city": "Kolkata",
			"phone": phone, "linkedin": linkedin, "resume": resumeName, "graduation": "June 2027", // the label asks for a date in no particular form
			"university": "Example Institute of Technology", "privacy": "on"},
		Ask:   map[string]string{"noticePeriod": "30 days"},
		Empty: []string{"message"}},
	{Name: "workable", System: "Workable", JobCountry: "United Kingdom",
		Expect: map[string]string{"firstname": "Asha", "lastname": "Rao", "email": email, "phone": phone, "address": "Kolkata, India",
			"resume": resumeName, "right_to_work": "no", "linkedin": linkedin, "gdpr": "on"},
		Ask:   map[string]string{"referees": "On request.", "salary": "45000 GBP"}, // the wish in Settings is in rupees
		Empty: []string{"summary", "cover_letter"}},
	// The next four gather what went wrong on real forms of the smaller systems.
	{Name: "japan", System: "a Japanese form", JobCountry: "Japan",
		Expect: map[string]string{"lastName": "Rao", "firstName": "Asha", "email": email, "tel": phone, "belongs": "Lumen Labs", "cv": resumeName, "privacy": "on",
			"firstNameEn": "Asha", "lastNameEn": "Rao", "cookie_stats": ""}, // stands outside the form: never sent, never asked
		Ask:   map[string]string{"birth_year": "2004", "birth_month": "2", "birth_day": "3", "why": "分散システムに興味があります。"},
		Empty: []string{"lastNameKana", "firstNameKana", "certificate"}},
	{Name: "germany", System: "a German form", JobCountry: "Germany",
		Expect: map[string]string{"lebenslauf": resumeName, "anrede": "Keine Angabe", "vorname": "Asha", "nachname": "Rao", "mail": email,
			"telefon": phone, "vorwahl": "91", "mobil": "90000 00000", "quelle": "Homepage", "datenschutz": "ja"},
		Ask:   map[string]string{"gehalt": "60000 EUR"}, // the wish in Settings is in rupees
		Empty: []string{"bemerkung"}},
	{Name: "doubled", System: "drawn dropdowns", JobCountry: "United States",
		Expect: map[string]string{"first": "Asha", "last": "Rao", "email": email, "phone": "90000 00000", "country": "in", "city": "Kolkata", "source": "w", "resume": resumeName},
		Ask:    map[string]string{"office": "Yes", "clearance": "No", "both": "No"},
		Empty:  []string{"salutation", "qualification", "texts", "g-recaptcha-response", "kept_by_page"}},
	{Name: "work", System: "work history", JobCountry: "United States",
		Expect: map[string]string{"first": "Asha", "last": "Rao", "email": email, "site": website, "resume": resumeName,
			"country": "India", "employer": "Lumen Labs", "position": "Software Engineering Intern", "from_year": "2026", "from_month": "1"},
		Ask:   map[string]string{"employer_city": "Pune"},
		Empty: []string{"employer_site", "employer_phone", "to", "old_salary", "keep"}},
}

// Result is how one form went.
type Result struct {
	Form      string   `json:"form"`
	System    string   `json:"system"`
	Fields    int      `json:"fields"`
	Right     int      `json:"right"`
	Wrong     []string `json:"wrong,omitempty"` // "field: got X, want Y"
	Submitted bool     `json:"submitted"`
	Note      string   `json:"note,omitempty"`
}

// Summary totals a run.
type Summary struct {
	Results []Result `json:"results"`
	Fields  int      `json:"fields"`
	Right   int      `json:"right"`
	Forms   int      `json:"forms"`
	Sent    int      `json:"forms_submitted"`
}

// Percent is the share of fields handled correctly.
func (s Summary) Percent() float64 {
	if s.Fields == 0 {
		return 0
	}
	return float64(s.Right) * 100 / float64(s.Fields)
}

type server struct {
	*httptest.Server
	mu  sync.Mutex
	got map[string]map[string]string // form → field → value
}

func newServer() *server {
	s := &server{got: map[string]map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/form/", func(w http.ResponseWriter, r *http.Request) {
		b, err := forms.ReadFile("forms/" + filepath.Base(r.URL.Path) + ".html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	mux.HandleFunc("/submit/", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(4 << 20)
		got := map[string]string{}
		if r.MultipartForm != nil {
			for k, v := range r.MultipartForm.Value {
				got[k] = strings.Join(v, ",")
			}
			for k, fh := range r.MultipartForm.File {
				if len(fh) > 0 && fh[0].Filename != "" {
					got[k] = fh[0].Filename
				}
			}
		}
		s.mu.Lock()
		s.got[filepath.Base(r.URL.Path)] = got
		s.mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset=utf-8><title>Application received</title><h1>Thank you for applying!</h1><p>We have received your application.</p>`)
	})
	s.Server = httptest.NewServer(mux)
	return s
}

// Run fills every benchmark form with the browser at exe and scores the result.
func Run(ctx context.Context, exe string, progress func(Result)) (Summary, error) {
	dir, err := os.MkdirTemp("", "touchgrass-bench-")
	if err != nil {
		return Summary{}, err
	}
	defer os.RemoveAll(dir)
	resume := filepath.Join(dir, resumeName)
	if err := os.WriteFile(resume, []byte("%PDF-1.4\n%%EOF\n"), 0o600); err != nil {
		return Summary{}, err
	}
	b, err := browser.Launch(ctx, browser.Options{Exe: exe, Profile: filepath.Join(dir, "profile")})
	if err != nil {
		return Summary{}, err
	}
	defer b.Close()
	srv := newServer()
	defer srv.Close()

	var sum Summary
	for _, f := range Forms {
		r := runForm(ctx, b, srv, f, resume)
		sum.Results = append(sum.Results, r)
		sum.Fields, sum.Right, sum.Forms = sum.Fields+r.Fields, sum.Right+r.Right, sum.Forms+1
		if r.Submitted {
			sum.Sent++
		}
		if progress != nil {
			progress(r)
		}
	}
	return sum, nil
}

func runForm(ctx context.Context, b *browser.Browser, srv *server, f Form, resume string) Result {
	res := Result{Form: f.Name, System: f.System, Fields: len(f.Expect) + len(f.Ask) + len(f.Empty)}
	tab, err := b.NewTab(ctx)
	if err != nil {
		res.Note = err.Error()
		return res
	}
	defer tab.Close()
	fctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	p := Profile(resume)
	p.JobCountry = f.JobCountry
	plan := func(pg apply.Page, known []apply.Answer) []apply.Answer { return apply.Plan(fctx, pg, p, known...) }
	asked := map[string]bool{} // field names touchgrass asked the user about
	var approved []apply.Answer
	var o apply.Outcome
	for round := 0; round < 6; round++ {
		o = apply.Run(fctx, tab, srv.URL+"/form/"+f.Name, approved, plan, true)
		if o.State != "needs_you" {
			break
		}
		// Play the user: answer what was asked, as the approval screen would.
		progressed := false
		for _, a := range apply.Missing(o.Answers) {
			if asked[a.Name] {
				continue
			}
			asked[a.Name], progressed = true, true
			if v, ok := f.Ask[a.Name]; ok {
				a.Answer, a.Source, a.Need, a.Failed = v, "you", "", ""
			} else if v, ok := f.Expect[a.Name]; ok { // it should have known this one; let the form go on
				a.Answer, a.Source, a.Need, a.Failed = v, "you", "", ""
			} else {
				a.Answer, a.Source, a.Need, a.Failed = "", "skipped", "", ""
			}
			approved = append(approved, a)
		}
		if !progressed {
			break
		}
	}
	res.Submitted = o.State == "submitted"
	if !res.Submitted {
		res.Note = strings.TrimSpace(o.State + ": " + o.Reason)
		for _, m := range apply.Missing(o.Answers) {
			res.Note += fmt.Sprintf(" [%s (%s): %s%s]", m.Label, m.Name, m.Need, m.Failed)
		}
	}
	srv.mu.Lock()
	got := srv.got[f.Name]
	srv.mu.Unlock()

	for _, name := range sorted(f.Expect) {
		want := f.Expect[name]
		switch {
		case asked[name]:
			res.Wrong = append(res.Wrong, fmt.Sprintf("%s: asked you, should have known %q", name, want))
		case !res.Submitted:
			res.Wrong = append(res.Wrong, fmt.Sprintf("%s: the form was not submitted", name))
		case !strings.EqualFold(got[name], want):
			res.Wrong = append(res.Wrong, fmt.Sprintf("%s: sent %q, want %q", name, got[name], want))
		default:
			res.Right++
		}
	}
	for _, name := range sorted(f.Ask) {
		if asked[name] {
			res.Right++
		} else {
			res.Wrong = append(res.Wrong, fmt.Sprintf("%s: guessed %q for a question only you can answer", name, got[name]))
		}
	}
	for _, name := range f.Empty {
		if got[name] == "" && !asked[name] {
			res.Right++
		} else {
			res.Wrong = append(res.Wrong, fmt.Sprintf("%s: should stay empty, sent %q", name, got[name]))
		}
	}
	return res
}

func sorted(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Table renders a summary as Markdown.
func Table(s Summary) string {
	var b strings.Builder
	b.WriteString("| Form modelled on | Fields | Right | Submitted |\n|---|---:|---:|---|\n")
	for _, r := range s.Results {
		sent := "yes"
		if !r.Submitted {
			sent = "no"
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", r.System, r.Fields, r.Right, sent)
	}
	fmt.Fprintf(&b, "| **All** | **%d** | **%d (%.1f%%)** | **%d of %d** |\n", s.Fields, s.Right, s.Percent(), s.Sent, s.Forms)
	return b.String()
}
