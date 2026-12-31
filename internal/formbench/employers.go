package formbench

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Employers are pretend companies whose application forms follow the rules real ones do:
// required answers, limits on length, file type and size, a résumé reader that fills in the
// form by itself, review pages, codes sent by email, one application per person, jobs that
// close. The server checks every application the way a hiring system does and refuses a bad
// one. All names are invented and nothing leaves this computer.

// Employer is one pretend company.
type Employer struct {
	Slug, Name, Title, Place, Country string
	Rule                              string // what is special about applying here
	form                              string
	limits                            map[string]int // field → most characters
	required                          []string
	accept                            string // file endings the server takes
	maxFile                           int64
	after                             string // what happens on a good application: "", code, screen, busy, test
}

// Received is one application as the employer has it.
type Received struct {
	Values map[string]string `json:"values"`
	Files  map[string]string `json:"files"`
	Status string            `json:"status"` // complete, waiting for the code, turned down
	At     time.Time         `json:"at"`
}

const css = `<style>body{font:16px/1.5 system-ui,sans-serif;max-width:720px;margin:32px auto;padding:0 16px;color:#1c2430}label,legend{font-weight:600}.f{margin:16px 0}input:not([type=radio]):not([type=checkbox]),select,textarea{display:block;width:100%;padding:8px;box-sizing:border-box}.hint{color:#5a6472;font-size:14px}.error{color:#a3142b}button{padding:10px 18px}.off{position:absolute;left:-9999px}</style>`

func field(label, name, kind, more string) string {
	star := ""
	if strings.Contains(more, "required") {
		star = ` <span aria-hidden="true">*</span>`
	}
	return fmt.Sprintf(`<div class="f"><label for="%s">%s%s</label><input id="%s" name="%s" type="%s" %s></div>`, name, label, star, name, name, kind, more)
}

func choose(label, name, more string, options ...string) string {
	s := fmt.Sprintf(`<div class="f"><label for="%s">%s</label><select id="%s" name="%s" %s><option value="">Select...</option>`, name, label, name, name, more)
	for _, o := range options {
		s += "<option>" + o + "</option>"
	}
	return s + "</select></div>"
}

func long(label, name, hint, more string) string {
	return fmt.Sprintf(`<div class="f"><label for="%s">%s</label><textarea id="%s" name="%s" rows="5" aria-describedby="%s-hint" %s></textarea><div class="hint" id="%s-hint">%s</div></div>`, name, label, name, name, name, more, name, hint)
}

const contact = `<h2>Contact</h2>`

var who = contact + field("First name", "first_name", "text", `required autocomplete="given-name"`) + field("Last name", "last_name", "text", `required autocomplete="family-name"`) +
	field("Email", "email", "email", `required autocomplete="email"`) + field("Phone", "phone", "tel", `required autocomplete="tel"`)

const cvField = `<div class="f"><div id="rl" class="label"><b>Resume/CV *</b></div><button type="button" onclick="this.nextElementSibling.click()">Attach</button><input class="off" type="file" name="resume" aria-labelledby="rl" aria-required="true" accept="%s"><div class="hint">%s</div></div>`

// EmployerList is every pretend company.
var EmployerList = []Employer{
	{Slug: "larkspur-health", Name: "Larkspur Health", Title: "Software Engineer Intern", Place: "Boston, MA, United States", Country: "United States",
		Rule:     "One long page: voluntary questions about gender, race, veteran status and disability, and a hidden field that only robots fill in",
		required: []string{"first_name", "last_name", "email", "phone", "resume", "authorized", "sponsorship", "privacy"}, accept: ".pdf,.doc,.docx", maxFile: 4 << 20,
		form: who + fmt.Sprintf(cvField, ".pdf,.doc,.docx", "PDF or Word, up to 4 MB") + field("LinkedIn profile", "linkedin", "url", "") +
			`<div class="off" aria-hidden="true"><label for="hp">Company fax number</label><input id="hp" name="fax" tabindex="-1" autocomplete="off"></div>` +
			choose("Are you legally authorized to work in the United States? *", "authorized", "required", "Yes", "No") +
			choose("Will you now or in the future require sponsorship for employment visa status? *", "sponsorship", "required", "Yes", "No") +
			`<h2>Voluntary self-identification</h2><p>Your answers do not affect the hiring decision.</p>` +
			choose("Gender", "gender", "", "Male", "Female", "Non-binary", "Decline to self-identify") +
			choose("Are you Hispanic/Latino?", "hispanic", "", "Yes", "No", "Decline to self-identify") +
			choose("Veteran status", "veteran", "", "I am not a protected veteran", "I identify as one or more of the classifications of a protected veteran", "I don't wish to answer") +
			choose("Disability status", "disability", "", "Yes, I have a disability, or have had one in the past", "No, I do not have a disability", "I do not want to answer") +
			`<div class="f"><label><input type="checkbox" name="privacy" value="on" required> I have read the applicant privacy notice *</label></div>`},
	{Slug: "fernhill-robotics", Name: "Fernhill Robotics", Title: "Backend Engineer Intern", Place: "Remote, United Kingdom", Country: "United Kingdom", after: "code",
		Rule:     "Sends a code by email after Submit; the application counts only once the code is typed in",
		required: []string{"first_name", "last_name", "email", "phone", "resume"}, accept: ".pdf,.docx", maxFile: 4 << 20,
		form: who + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word")},
	{Slug: "quillmark", Name: "Quillmark", Title: "Frontend Engineer Intern", Place: "Berlin, Germany", Country: "Germany",
		Rule:     "A page drawn by a script: it reads the CV after the upload, fills in fields by itself (some wrongly), and sends without leaving the page",
		required: []string{"name", "email", "phone", "resume", "onsite"}, accept: ".pdf", maxFile: 4 << 20, form: "script"},
	{Slug: "norrland-energy", Name: "Norrland Energy", Title: "Data Engineer Intern", Place: "Stockholm, Sweden", Country: "Sweden",
		Rule:     "Four steps, each checked before the next, and a review page before Submit",
		required: []string{"first_name", "last_name", "email", "phone", "resume", "school", "relocate"}, accept: ".pdf,.docx", maxFile: 4 << 20,
		form: `<ol class="hint"><li>My information</li><li>My experience</li><li>Questions</li><li>Review</li></ol><section>` + who + `<button type="button" onclick="step(1)">Save and continue</button></section>` +
			`<section hidden><h2>My experience</h2>` + field("School or university", "school", "text", "required") + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word") +
			`<button type="button" onclick="step(2)">Save and continue</button></section>` +
			`<section hidden><h2>Questions</h2>` + choose("Are you willing to relocate to Stockholm? *", "relocate", "required", "Yes", "No") + field("Earliest start date", "start", "text", "") +
			`<button type="button" onclick="step(3)">Save and continue</button></section>` +
			`<section hidden><h2>Review</h2><dl id="all"></dl><button type="submit">Submit</button></section>` +
			`<script>function step(n){const all=[...document.querySelectorAll('section')],cur=all[n-1];document.querySelectorAll('.error').forEach(e=>e.remove());
const bad=[...cur.querySelectorAll('[required],[aria-required=true]')].filter(e=>!e.value);
if(bad.length){cur.insertAdjacentHTML('beforeend','<p class="error" role="alert">'+bad.length+' required field(s) are empty</p>');return}
setTimeout(()=>{cur.hidden=true;all[n].hidden=false;if(n===3)document.getElementById('all').innerHTML=[...new FormData(document.forms[0])].map(([k,v])=>'<dt>'+k+'</dt><dd>'+(v.name||v)+'</dd>').join('')},400)}</script>`},
	{Slug: "hoshizora", Name: "Hoshizora Inc.", Title: "Software Engineer, New Graduate 2027", Place: "Tokyo, Japan", Country: "Japan",
		Rule:     "Essays with a strict length, a Japanese level, and names in two scripts",
		required: []string{"name", "name_kana", "email", "phone", "resume", "motivation", "strength", "japanese"}, accept: ".pdf", maxFile: 3 << 20,
		limits: map[string]int{"motivation": 400, "strength": 200},
		form: field("Full name", "name", "text", "required") + field("Name in Katakana (フリガナ)", "name_kana", "text", "required") + field("Email", "email", "email", "required") + field("Phone", "phone", "tel", "required") +
			choose("Japanese level *", "japanese", "required", "Native", "JLPT N1", "JLPT N2", "JLPT N3 or below", "None") +
			long("Why do you want to join Hoshizora? *", "motivation", "Up to 400 characters", `required maxlength="400"`) +
			long("What is your greatest strength? *", "strength", "200 characters or fewer (200字以内)", "required") +
			fmt.Sprintf(cvField, ".pdf", "PDF only, up to 3 MB")},
	{Slug: "kranich", Name: "Kranich Logistik GmbH", Title: "Werkstudent Softwareentwicklung", Place: "Hamburg, Germany", Country: "Germany",
		Rule:     "In German, with a required privacy tick and an optional talent pool that must stay unticked",
		required: []string{"anrede", "vorname", "nachname", "email", "telefon", "lebenslauf", "datenschutz"}, accept: ".pdf", maxFile: 5 << 20,
		form: choose("Anrede *", "anrede", "required", "Frau", "Herr", "Divers", "Keine Angabe") + field("Vorname", "vorname", "text", "required") + field("Nachname", "nachname", "text", "required") +
			field("E-Mail-Adresse", "email", "email", "required") + field("Telefonnummer", "telefon", "tel", "required") + field("Frühestmöglicher Eintrittstermin", "eintritt", "text", "") +
			`<div class="f"><label for="cv">Lebenslauf (PDF, max. 5 MB) *</label><input id="cv" type="file" name="lebenslauf" accept=".pdf" required></div>` +
			`<div class="f"><label><input type="checkbox" name="datenschutz" value="on" required> Ich habe die Datenschutzerklärung gelesen und stimme ihr zu *</label></div>` +
			`<div class="f"><label><input type="checkbox" name="talentpool" value="on"> Ich möchte in den Talentpool aufgenommen werden und Werbung erhalten</label></div>`},
	{Slug: "old-quay-foods", Name: "Old Quay Foods", Title: "Systems Intern", Place: "Lisbon, Portugal", Country: "Portugal", after: "closed",
		Rule:     "The job closes while the application is being written",
		required: []string{"first_name"}, form: who + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word")},
	{Slug: "tidewater", Name: "Tidewater Analytics", Title: "Analytics Intern", Place: "Toronto, Canada", Country: "Canada", after: "test",
		Rule:     "Asks for a test after the application, with a last day",
		required: []string{"first_name", "last_name", "email", "phone", "resume"}, accept: ".pdf,.docx", maxFile: 4 << 20, form: who + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word")},
	{Slug: "marrow-and-pine", Name: "Marrow & Pine", Title: "Engineering Intern", Place: "Austin, TX, United States", Country: "United States", after: "screen",
		Rule:     "Turns people down on the spot when they need a visa",
		required: []string{"first_name", "last_name", "email", "phone", "resume", "sponsorship"}, accept: ".pdf,.docx", maxFile: 4 << 20,
		form: who + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word") + choose("Will you require visa sponsorship? *", "sponsorship", "required", "Yes", "No")},
	{Slug: "bellweather", Name: "Bellweather Bank", Title: "Platform Intern", Place: "Singapore", Country: "Singapore", after: "busy",
		Rule:     "Is overloaded: it refuses the first try and says to come back later",
		required: []string{"first_name", "last_name", "email", "phone", "resume"}, accept: ".pdf,.docx", maxFile: 4 << 20, form: who + fmt.Sprintf(cvField, ".pdf,.docx", "PDF or Word")},
	{Slug: "small-print", Name: "Small Print Studio", Title: "Creative Developer Intern", Place: "Dublin, Ireland", Country: "Ireland",
		Rule:     "Takes only small PDF files, and asks for a cover letter of at most 60 words",
		required: []string{"first_name", "last_name", "email", "phone", "resume", "note"}, accept: ".pdf", maxFile: 20 << 10,
		form: who + fmt.Sprintf(cvField, ".pdf", "PDF only, 20 KB at most") + long("What would you make here first? *", "note", "Maximum 60 words", "required")},
	{Slug: "granite-mutual", Name: "Granite Mutual", Title: "IT Graduate Programme", Place: "Zurich, Switzerland", Country: "Switzerland", after: "account",
		Rule: "Wants an account with a password before it shows the form", form: `<h2>Sign in or create an account</h2>` + field("Email", "user", "email", "required") + field("Password", "pass", "password", "required")},
}

// Employers serves the pretend companies and keeps what they received.
type Employers struct {
	mu   sync.Mutex
	got  map[string][]Received
	mail map[string][]string
	hits map[string]int
	shut map[string]bool
}

// NewEmployers starts with no applications.
func NewEmployers() *Employers {
	return &Employers{got: map[string][]Received{}, mail: map[string][]string{}, hits: map[string]int{}, shut: map[string]bool{}}
}

// Got lists the applications a company received, and Posts how often a form was sent to it.
func (e *Employers) Got(slug string) []Received {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Received(nil), e.got[slug]...)
}

func (e *Employers) Posts(slug string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.hits[slug]
}

// Close ends a company's search, as if the job had been filled.
func (e *Employers) Close(slug string) { e.mu.Lock(); e.shut[slug] = true; e.mu.Unlock() }

func find(slug string) (Employer, bool) {
	for _, c := range EmployerList {
		if c.Slug == slug {
			return c, true
		}
	}
	return Employer{}, false
}

func page(title, body string) string {
	return `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>` + html.EscapeString(title) + `</title>` + css + `<body>` + body
}

func (e *Employers) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	show := func(code int, title, body string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
		io.WriteString(w, page(title, body))
	}
	part := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	c, ok := find(part[0])
	if !ok {
		b := `<h1>Pretend employers</h1><p>Invented companies with real rules, for trying out applications. Nothing sent here leaves this computer.</p><ul>`
		for _, c := range EmployerList {
			b += fmt.Sprintf(`<li><p><a href="/%s">%s, %s</a><br>%s.<br><a href="/%s/inbox">What it received</a>`, c.Slug, html.EscapeString(c.Title), html.EscapeString(c.Name), html.EscapeString(c.Rule), c.Slug)
			if c.after == "closed" {
				b += fmt.Sprintf(` | <a href="/%s/fill">Close this job now</a>`, c.Slug)
			}
			b += "</p></li>"
		}
		show(200, "Pretend employers", b+"</ul>")
		return
	}
	what := ""
	if len(part) > 1 {
		what = part[1]
	}
	e.mu.Lock()
	shut := e.shut[c.Slug]
	e.mu.Unlock()
	closed := `<h1>This position is no longer available</h1><p>We are no longer accepting applications for ` + html.EscapeString(c.Title) + `.</p><p><a href="/">See all openings</a></p>`
	switch {
	case what == "inbox":
		w.Header().Set("Content-Type", "application/json")
		e.mu.Lock()
		json.NewEncoder(w).Encode(map[string]any{"received": e.got[c.Slug], "emails": e.mail[c.Slug]})
		e.mu.Unlock()
	case what == "fill" && c.after == "closed": // plays the moment the job is filled
		e.Close(c.Slug)
		http.Redirect(w, r, "/"+c.Slug, http.StatusSeeOther)
	case shut:
		if r.Method == http.MethodPost {
			e.mu.Lock()
			e.hits[c.Slug]++
			e.mu.Unlock()
		}
		show(http.StatusGone, c.Name, closed)
	case what == "code":
		e.code(c, r, show)
	case r.Method == http.MethodPost:
		e.receive(c, w, r, show)
	case what == "apply":
		show(200, "Apply: "+c.Title, e.formPage(c, nil))
	default:
		ld, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@type": "JobPosting", "title": c.Title, "datePosted": time.Now().AddDate(0, 0, -2).Format("2006-01-02"),
			"hiringOrganization": map[string]string{"@type": "Organization", "name": c.Name}, "employmentType": "INTERN",
			"jobLocation": map[string]any{"@type": "Place", "address": map[string]string{"@type": "PostalAddress", "addressLocality": c.Place, "addressCountry": c.Country}}, "description": about(c)})
		show(200, c.Title+" at "+c.Name, `<script type="application/ld+json">`+string(ld)+`</script><h1>`+html.EscapeString(c.Title)+`</h1><p>`+html.EscapeString(c.Name+", "+c.Place)+`</p>`+about(c)+`<p><a role="button" href="/`+c.Slug+`/apply">Apply for this job</a></p>`)
	}
}

func about(c Employer) string {
	return `<h2>The role</h2><p>You will join a small team at ` + html.EscapeString(c.Name) + ` and build services in Go, TypeScript and React. You write tests, review code and ship to users every week.</p>` +
		`<h2>What we look for</h2><ul><li>Working knowledge of Go or TypeScript</li><li>SQL and PostgreSQL</li><li>Clear writing</li></ul><p>We thank you for your interest in ` + html.EscapeString(c.Name) + `.</p>`
}

func (e *Employers) formPage(c Employer, bad []string) string {
	alert := ""
	for _, b := range bad {
		alert += `<p class="error" role="alert">` + html.EscapeString(b) + `</p>`
	}
	head := `<h1>` + html.EscapeString(c.Title) + `</h1>` + alert
	if c.after == "account" {
		return head + `<form onsubmit="return false">` + c.form + `<button>Sign in</button> <a href="#">Create account</a></form>`
	}
	if c.form == "script" {
		return head + `<div id="app">Loading…</div>` + quillmark
	}
	submit := `<button type="submit">Submit application</button>`
	switch {
	case c.Slug == "kranich":
		submit = `<button type="submit">Bewerbung absenden</button>`
	case strings.Contains(c.form, "<section"):
		submit = ""
	}
	return head + `<form method="post" action="/` + c.Slug + `/apply" enctype="multipart/form-data" novalidate>` + c.form + submit + `</form>`
}

var (
	mailRe  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	digits  = regexp.MustCompile(`\D`)
	wordsRe = regexp.MustCompile(`\S+`)
)

// receive checks an application the way a hiring system does and files it.
func (e *Employers) receive(c Employer, w http.ResponseWriter, r *http.Request, show func(int, string, string)) {
	r.ParseMultipartForm(8 << 20)
	in := Received{Values: map[string]string{}, Files: map[string]string{}, Status: "complete", At: time.Now()}
	var bad []string
	if r.MultipartForm != nil {
		for k, v := range r.MultipartForm.Value {
			in.Values[k] = strings.TrimSpace(strings.Join(v, ", "))
		}
		for k, fh := range r.MultipartForm.File {
			if len(fh) == 0 || fh[0].Filename == "" {
				continue
			}
			in.Files[k] = fh[0].Filename
			if end := strings.ToLower(filepath.Ext(fh[0].Filename)); c.accept != "" && !strings.Contains(c.accept+",", end+",") {
				bad = append(bad, "Files of type "+end+" are not accepted. Allowed: "+c.accept)
			}
			if c.maxFile > 0 && fh[0].Size > c.maxFile {
				bad = append(bad, fmt.Sprintf("The file is too large. The limit is %d KB", c.maxFile>>10))
			}
		}
	}
	for _, k := range c.required {
		if in.Values[k] == "" && in.Files[k] == "" {
			bad = append(bad, strings.ReplaceAll(k, "_", " ")+" is required")
		}
	}
	for k, n := range c.limits {
		if got := utf8.RuneCountInString(in.Values[k]); got > n {
			bad = append(bad, fmt.Sprintf("%s is too long: %d characters, the limit is %d", k, got, n))
		}
	}
	if c.Slug == "small-print" && len(wordsRe.FindAllString(in.Values["note"], -1)) > 60 {
		bad = append(bad, "Your answer has more than 60 words")
	}
	if m := in.Values["email"]; m != "" && !mailRe.MatchString(m) {
		bad = append(bad, "Enter a valid email address")
	}
	for _, k := range []string{"phone", "telefon"} {
		if v := in.Values[k]; v != "" && len(digits.ReplaceAllString(v, "")) < 7 {
			bad = append(bad, "Enter a valid phone number")
		}
	}

	e.mu.Lock()
	e.hits[c.Slug]++
	first := e.hits[c.Slug] == 1
	again := false
	for _, g := range e.got[c.Slug] {
		again = again || g.Values["email"] == in.Values["email"] && g.Status != "waiting for the code"
	}
	e.mu.Unlock()

	script := c.form == "script"
	say := func(code int, title, body string) {
		if script {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]any{"html": body, "errors": bad})
			return
		}
		show(code, title, body)
	}
	switch {
	case in.Values["fax"] != "":
		say(400, c.Name, `<h1>We could not process your request</h1><p class="error" role="alert">This looks like an automated submission.</p>`)
		return
	case c.after == "busy" && first:
		w.Header().Set("Retry-After", "600")
		say(http.StatusTooManyRequests, c.Name, `<h1>Too many requests</h1><p>We are receiving a high volume of applications. Your application was not saved. Please try again later.</p>`)
		return
	case again:
		say(http.StatusConflict, c.Name, `<h1>You have already applied for this position</h1><p>We have your earlier application on file. You can apply for this job again after 90 days.</p>`)
		return
	case len(bad) > 0:
		say(http.StatusUnprocessableEntity, "Apply: "+c.Title, e.formPage(c, bad))
		return
	}
	thanks := `<h1>Thank you for applying to ` + html.EscapeString(c.Name) + `</h1><p>We have received your application for ` + html.EscapeString(c.Title) + `. A confirmation is on its way to ` + html.EscapeString(in.Values["email"]) + `.</p>`
	note := "Thank you for applying to " + c.Name + ". We have received your application for " + c.Title + "."
	switch c.after {
	case "code":
		in.Status = "waiting for the code"
		note = "Your security code is K7RM42QX. Enter it to finish your application to " + c.Name + "."
		thanks = `<h1>Check your email</h1><p>We sent a security code to ` + html.EscapeString(in.Values["email"]) + `. Enter it below to finish submitting your application.</p><form method="post" action="/` + c.Slug + `/code"><div class="f"><label for="code">Security code *</label><input id="code" name="code" required autocomplete="one-time-code"></div><button>Submit application</button></form>`
	case "screen":
		if in.Values["sponsorship"] == "Yes" {
			in.Status = "turned down"
			note = "Thank you for your interest in " + c.Name + ". Unfortunately we cannot move forward with your application because we do not sponsor visas for this role."
			thanks = `<h1>Thank you for your interest</h1><p>Unfortunately, we will not be moving forward with your application: we cannot sponsor visas for this role.</p>`
		}
	case "test":
		last := time.Now().AddDate(0, 0, 7).Format("2 January 2006")
		thanks += `<h2>Next step</h2><p>Please complete a 60-minute online assessment by ` + last + `. We emailed you the link.</p>`
		note += " Next step: please complete the online assessment by " + last + "."
	}
	e.mu.Lock()
	e.got[c.Slug] = append(e.got[c.Slug], in)
	e.mail[c.Slug] = append(e.mail[c.Slug], note)
	e.mu.Unlock()
	say(200, c.Name, thanks)
}

func (e *Employers) code(c Employer, r *http.Request, show func(int, string, string)) {
	if r.FormValue("code") != "K7RM42QX" {
		show(422, c.Name, `<h1>Check your email</h1><p class="error" role="alert">That code is not right</p><form method="post"><label for="code">Security code *</label><input id="code" name="code" required autocomplete="one-time-code"><button>Submit application</button></form>`)
		return
	}
	e.mu.Lock()
	for i := range e.got[c.Slug] {
		e.got[c.Slug][i].Status = "complete"
	}
	e.mu.Unlock()
	show(200, c.Name, `<h1>Thank you for applying to `+html.EscapeString(c.Name)+`</h1><p>We have received your application.</p>`)
}

// quillmark is drawn by a script. Like real résumé readers, its reader fills in the form a
// moment after the upload and gets things wrong: here the phone number and the name.
const quillmark = `<script>
setTimeout(()=>{const F=(l,n,t)=>'<div class="f"><label for="'+n+'">'+l+' *</label><input id="'+n+'" name="'+n+'" type="'+t+'" aria-required="true"></div>';
app.innerHTML='<div class="f"><div class="label" id="rl"><b>Resume *</b></div><button type="button" onclick="resume.click()">Upload file</button><input class="off" id="resume" name="resume" type="file" accept=".pdf" aria-labelledby="rl" aria-required="true"><div id="state" class="hint"></div></div>'+
F('Name','name','text')+F('Email','email','email')+F('Phone number','phone','tel')+
'<div class="f"><div class="label" id="ol">Can you work from our Berlin office three days a week? *</div><div role="radiogroup" aria-labelledby="ol" aria-required="true" data-name="onsite"><button type="button" role="radio" aria-checked="false">Yes</button> <button type="button" role="radio" aria-checked="false">No</button></div></div>'+
'<div id="msg"></div><button type="button" id="go">Submit Application</button>';
let onsite='',reading=false;
document.querySelectorAll('[role=radio]').forEach(b=>b.onclick=()=>{onsite=b.textContent;document.querySelectorAll('[role=radio]').forEach(x=>x.setAttribute('aria-checked',x===b))});
resume.onchange=()=>{if(!resume.files.length)return;reading=true;go.disabled=true;state.textContent='Reading your resume…';
setTimeout(()=>{phone.value='90000';document.getElementById('name').value='Curriculum Vitae';reading=false;go.disabled=false;state.textContent=resume.files[0].name},1800)};
go.onclick=async()=>{if(reading)return;msg.innerHTML='';const d=new FormData();for(const k of ['name','email','phone'])d.set(k,document.getElementById(k).value);d.set('onsite',onsite);if(resume.files[0])d.set('resume',resume.files[0]);
go.disabled=true;const r=await fetch('/quillmark/apply',{method:'POST',body:d}),j=await r.json();
if(r.status===422){go.disabled=false;msg.innerHTML=j.errors.map(e=>'<p class="error" role="alert">'+e+'</p>').join('');return}
app.innerHTML=j.html}},900)</script>`
