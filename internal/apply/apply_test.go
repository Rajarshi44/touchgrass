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

	"github.com/Rajarshi44/touchgrass/internal/browser"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/testdir"
)

func TestClassify(t *testing.T) {
	cases := map[string]Field{
		"first_name":  {Label: "First Name *", Kind: "text"},
		"last_name":   {Label: "Last name", Kind: "text"},
		"full_name":   {Label: "Full name", Kind: "text"},
		"email":       {Label: "Email address", Kind: "email"},
		"phone":       {Label: "Mobile number", Kind: "tel"},
		"linkedin":    {Label: "LinkedIn Profile", Kind: "url"},
		"resume":      {Label: "Attach", Kind: "file"},
		"cover":       {Label: "Cover Letter", Kind: "file"},
		"authorized":  {Label: "Are you legally authorized to work in the United States?", Kind: "select"},
		"sponsorship": {Label: "Will you now or in the future require visa sponsorship?", Kind: "radio"},
		"eeo":         {Label: "Gender", Kind: "select"},
		"privacy":     {Label: "I agree to the privacy notice", Kind: "checkbox"},
		"how_heard":   {Label: "How did you hear about us?", Kind: "select"},
		"":            {Label: "Why do you want to work at Acme?", Kind: "textarea"},
	}
	for want, f := range cases {
		if got := Classify(f); got != want {
			t.Errorf("%q: got %q, want %q", f.Label, got, want)
		}
	}
	if CountryIn("Are you authorized to work in the US?") != "united states" || CountryIn("Bengaluru, India") != "india" || CountryIn("Russia") != "russia" {
		t.Fatal("CountryIn")
	}
}

func TestPlanAnswersTruthfully(t *testing.T) {
	p := testProfile()
	page := Page{Fields: []Field{
		{ID: "a", Kind: "select", Label: "Are you legally authorized to work in India?", Required: true, Options: []string{"Yes", "No"}},
		{ID: "b", Kind: "select", Label: "Are you legally authorized to work in the United States?", Required: true, Options: []string{"Yes", "No"}},
		{ID: "c", Kind: "radio", Label: "Will you now or in the future require sponsorship?", Required: true, Options: []string{"Yes", "No"}},
		{ID: "d", Kind: "select", Label: "Veteran status", Options: []string{"I am a veteran", "I am not a veteran", "I decline to self-identify"}},
		{ID: "e", Kind: "checkbox", Label: "I consent to the processing of my data", Required: true},
		{ID: "f", Kind: "text", Label: "What is your favourite colour?", Required: true},
		{ID: "g", Kind: "text", Label: "Anything else?"},
	}}
	got := Plan(context.Background(), page, p)
	want := map[string]string{"a": "Yes", "b": "No", "c": "Yes", "d": "I decline to self-identify"}
	for _, a := range got {
		if w, ok := want[a.ID]; ok && a.Answer != w {
			t.Errorf("%s: %q, want %q (%s)", a.Label, a.Answer, w, a.Source)
		}
	}
	if got[4].Need == "" || got[5].Need == "" || got[6].Source != "skipped" {
		t.Fatalf("consent and unknown questions must go to the user: %+v", got[4:])
	}
}

func testProfile() Profile {
	return Profile{FirstName: "Asha", LastName: "Rao", FullName: "Asha Rao", Email: "asha@example.com", Phone: "+91 90000 00000",
		Location: "Kolkata, India", City: "Kolkata", Country: "India", LinkedIn: "https://linkedin.com/in/asha",
		Authorized: []string{"India"}, NeedsSponsorship: true, HowHeard: "Company website", AvailableFrom: "June 2027",
		JobCountry: "United States"}
}

// fakeATS serves application forms like real boards do.
type fakeATS struct {
	*httptest.Server
	mu  sync.Mutex
	got map[string]string
}

const head = `<!doctype html><meta charset=utf-8><title>Apply</title>`

func newATS(t *testing.T) *fakeATS {
	f := &fakeATS{got: map[string]string{}}
	mux := http.NewServeMux()
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, head+body)
		}
	}
	// A job page with the form behind an Apply button.
	mux.HandleFunc("/jobs/1", page(`<h1>Software Engineer Intern</h1><a href="/jobs/1/form">Apply now</a>`))
	mux.HandleFunc("/jobs/1/form", page(`<form method=post action=/submit enctype=multipart/form-data>
<label for=fn>First Name *</label><input id=fn name=first_name required>
<label for=ln>Last Name *</label><input id=ln name=last_name required>
<label for=em>Email *</label><input id=em type=email name=email required>
<div class=field><div class=label>Phone</div><input type=tel name=phone></div>
<label for=cv>Resume/CV *</label><input id=cv type=file name=resume required>
<label for=li>LinkedIn Profile</label><input id=li name=linkedin>
<label for=au>Are you legally authorized to work in the United States? *</label>
<select id=au name=authorized required><option value="">Select...</option><option>Yes</option><option>No</option></select>
<fieldset><legend>Will you now or in the future require visa sponsorship? *</legend>
<label><input type=radio name=sponsor value=yes required> Yes</label><label><input type=radio name=sponsor value=no> No</label></fieldset>
<label for=ge>Gender</label><select id=ge name=gender><option value="">Select...</option><option>Male</option><option>Female</option><option>Decline to self-identify</option></select>
<label for=why>Why do you want to work here? *</label><textarea id=why name=why required></textarea>
<label><input type=checkbox name=consent required> I agree to the privacy notice *</label>
<button type=submit>Submit Application</button></form>`))
	mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(1 << 20)
		f.mu.Lock()
		for k, v := range r.MultipartForm.Value {
			f.got[k] = strings.Join(v, ",")
		}
		if _, fh, err := r.FormFile("resume"); err == nil {
			f.got["resume"] = fh.Filename
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, head+`<h1>Thank you for applying!</h1><p>We've received your application.</p>`)
	})
	// Two pages, the second appearing after Next (like Workday).
	mux.HandleFunc("/multi", page(`<form method=post action=/submit enctype=multipart/form-data>
<div id=p1><label for=e>Email *</label><input id=e name=email required><button type=button onclick="p1.style.display='none';p2.style.display='block'">Next</button></div>
<div id=p2 style="display:none"><label for=c>Upload your resume *</label><input id=c type=file name=resume required><button type=submit>Submit</button></div></form>`))
	mux.HandleFunc("/captcha", page(`<form><label for=n>Name *</label><input id=n required><iframe src="https://www.google.com/recaptcha/api2/anchor?k=x&size=normal" width=300 height=80></iframe><button>Submit</button></form>`))
	mux.HandleFunc("/login", page(`<form><label for=u>Email</label><input id=u><label for=p>Password</label><input id=p type=password><button>Sign In</button></form>`))
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func newTab(t *testing.T) *browser.Tab { return newTabs(t, 1)[0] }

// newTabs opens n tabs of one browser.
func newTabs(t *testing.T, n int) (tabs []*browser.Tab) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	ctx := context.Background()
	b, err := browser.Launch(ctx, browser.Options{Exe: exe, Profile: testdir.New(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	for len(tabs) < n {
		tab, err := b.NewTab(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(tab.Close)
		tabs = append(tabs, tab)
	}
	return tabs
}

func TestRunRealForms(t *testing.T) {
	ats := newATS(t)
	tab := newTab(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	resume := filepath.Join(t.TempDir(), "Asha_Rao_CV.pdf")
	os.WriteFile(resume, []byte("%PDF-1.4"), 0o600)
	p := testProfile()
	p.Resume = resume
	asked := 0
	p.Ask = func(ctx context.Context, qs []Question) (map[string]Draft, error) {
		asked++
		out := map[string]Draft{}
		for _, q := range qs {
			if strings.Contains(q.Label, "Why do you want") {
				out[q.ID] = Draft{Answer: "I build Go services and want to work on your logistics platform.", Evidence: "Built Go services"}
			}
		}
		return out, nil
	}
	plan := func(pg Page, known []Answer) []Answer { return Plan(ctx, pg, p, known...) }

	// Without permission to accept notices, it stops for the consent box and sends nothing.
	o := Run(ctx, tab, ats.URL+"/jobs/1", nil, plan, true)
	if o.State != "needs_you" || len(Missing(o.Answers)) != 1 || ats.got["email"] != "" {
		t.Fatalf("consent must stop it: %s %s %+v", o.State, o.Reason, Missing(o.Answers))
	}

	// Preview fills without submitting.
	p.AcceptNotices = true
	o = Run(ctx, tab, ats.URL+"/jobs/1", nil, plan, false)
	if o.State != "ready" || ats.got["email"] != "" {
		t.Fatalf("preview: %s %s", o.State, o.Reason)
	}

	// The user edits one answer, then it submits.
	approved := o.Answers
	for i := range approved {
		if approved[i].Key == "phone" {
			approved[i].Answer = "+91 98765 43210"
		}
	}
	o = Run(ctx, tab, ats.URL+"/jobs/1", approved, plan, true)
	if o.State != "submitted" || !strings.Contains(o.Confirmation, "Thank you") {
		t.Fatalf("submit: %s %s", o.State, o.Reason)
	}
	want := map[string]string{"first_name": "Asha", "last_name": "Rao", "email": "asha@example.com", "phone": "+91 98765 43210",
		"resume": "Asha_Rao_CV.pdf", "authorized": "No", "sponsor": "yes", "gender": "Decline to self-identify",
		"why": "I build Go services and want to work on your logistics platform.", "consent": "on", "linkedin": "https://linkedin.com/in/asha"}
	for k, v := range want {
		if ats.got[k] != v {
			t.Errorf("%s = %q, want %q", k, ats.got[k], v)
		}
	}

	// Multi-page form: Next, then the file and Submit.
	ats.got = map[string]string{}
	o = Run(ctx, tab, ats.URL+"/multi", nil, plan, true)
	if o.State != "submitted" || ats.got["email"] != "asha@example.com" || ats.got["resume"] != "Asha_Rao_CV.pdf" {
		t.Fatalf("multi: %s %s %v %+v", o.State, o.Reason, ats.got, Missing(o.Answers))
	}

	if o := Run(ctx, tab, ats.URL+"/captcha", nil, plan, true); o.State != "captcha" {
		t.Fatalf("captcha: %s %s", o.State, o.Reason)
	}
	if o := Run(ctx, tab, ats.URL+"/login", nil, plan, true); o.State != "sign_in" {
		t.Fatalf("login: %s %s", o.State, o.Reason)
	}
	if asked == 0 {
		t.Fatal("open question never went to the AI")
	}
}

// The browser extension fills forms with the same code; browsers only run files it ships with.
func TestExtensionHasTheSameFormCode(t *testing.T) {
	b, err := os.ReadFile("../../extension/form.js")
	if err != nil || strings.ReplaceAll(string(b), "\r\n", "\n") != strings.ReplaceAll(formJS, "\r\n", "\n") {
		t.Fatal("copy internal/apply/form.js to extension/form.js", err)
	}
}
