package ground

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

const hanna = `# Hanna Zielonka

Warsaw, Poland | hanna.zielonka@example.com | +48 600 000 000

## Summary

Data analyst with 4 years of experience in retail and logistics. I turn messy sales and delivery data into reports people use.

## Experience

### Data Analyst, Bielik Logistics, Warsaw
March 2024 - Present

- Built 14 Power BI dashboards used by about 60 people in operations.
- Wrote SQL queries on PostgreSQL and BigQuery to track late deliveries; the late rate fell from 11% to 8% in one year.
- Helped the finance team move monthly reporting from Excel to Power BI.
- Supported an A/B test of delivery time slots with 3,200 customers.

### Junior Data Analyst, Sklep Morski, Gdansk
September 2022 - February 2024

- Prepared weekly sales reports in Excel and SQL for 25 shops.
- Cleaned product data with Python (pandas), cutting manual work by 6 hours a week.
- Took part in choosing a new BI tool.

## Education

### Bachelor of Economics, University of Gdansk
2019 - 2022

Thesis on household spending, grade 4.5 out of 5.

## Skills

SQL, PostgreSQL, BigQuery, Power BI, Excel, Python, pandas, basic R, Git

## Languages

Polish (native), English (C1), German (A2, basic)
`

func TestACVIsOnlyEverTheUsersOwnLines(t *testing.T) {
	o := Read(hanna)
	if x := o.NotOwn(hanna); len(x) > 0 {
		t.Fatalf("the CV is not its own: %q", x)
	}
	bad := `# Hanna Zielonka, PhD
Warsaw | hanna@other.com

## Professional Summary
Senior data scientist with 12 years of experience at Google.

## Work Experience
### Lead Data Analyst, Bielik Logistics, Warsaw
2019 - Present
- Led a team of 9 and wrote SQL queries on PostgreSQL and BigQuery to track late deliveries, saving $2M.
- Prepared weekly sales reports in Excel and SQL for 250 shops.
- Built 14 Power BI dashboards used by about 60 people in operations.
### Principal Engineer, Stripe
- Ran everything.

## Skills
Python, SQL, Kubernetes, Rust

## Awards
- Nobel Prize
`
	md, changes := o.CV(bad)
	if x := o.NotOwn(md); len(x) > 0 {
		t.Errorf("not the user's: %q\n%s", x, md)
	}
	for _, no := range []string{"PhD", "Google", "Lead ", "Led", "250", "2M", "Stripe", "Rust", "Nobel", "2019 - Present", "other.com"} {
		if strings.Contains(md, no) {
			t.Errorf("%q got in:\n%s", no, md)
		}
	}
	if !strings.Contains(md, "\nSQL, PostgreSQL") {
		t.Errorf("skills keep their order:\n%s", md)
	}
	if i, k := strings.Index(md, "- Wrote SQL"), strings.Index(md, "- Built 14"); i < 0 || k < i {
		t.Errorf("the AI's order counts:\n%s", md)
	}
	if strings.Index(md, "for 25 shops") < strings.Index(md, "Sklep Morski") {
		t.Errorf("a line stays with its own employer:\n%s", md)
	}
	if len(changes) == 0 {
		t.Error("the changes are named")
	}
	if x := o.NotOwn(strings.Replace(hanna, "Built 14", "Built 41", 1)); len(x) != 1 {
		t.Errorf("one changed number is one line: %q", x)
	}
	moved := strings.Replace(strings.Replace(hanna, "- Took part in choosing a new BI tool.\n", "", 1), "- Built 14", "- Took part in choosing a new BI tool.\n- Built 14", 1)
	if x := o.NotOwn(moved); len(x) != 1 {
		t.Errorf("a line under another employer is not the user's: %q", x)
	}
}

// Whatever comes back from an AI, the CV holds the user's lines and nothing else.
func FuzzCV(f *testing.F) {
	f.Add(hanna)
	f.Add("")
	f.Add("## Skills\nSQL, Excel\n\n- x\n  - y\n### \n**a** b\n---\n")
	f.Fuzz(func(t *testing.T, s string) {
		o := Read(hanna)
		md, _ := o.CV(s)
		if x := o.NotOwn(md); len(x) > 0 {
			t.Fatalf("%q from %q", x, s)
		}
	})
}

// Any CV of a user, and any mix of lines from it and from others, gives only that user's lines.
func TestMixedUpCVs(t *testing.T) {
	var cvs []string
	files, _ := filepath.Glob("testdata/*.md")
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		cvs = append(cvs, string(b))
	}
	cvs = append(cvs, hanna, "Hanna\nBuilt a thing in Go for 3 shops\nPython, SQL, Go", "# A\n\n**Engineer** at B\n- Did x and y\n\n**Skills**\nGo, C, R")
	r := rand.New(rand.NewSource(1))
	for i, own := range cvs {
		o := Read(own)
		if x := o.NotOwn(own); len(x) > 0 {
			t.Errorf("CV %d is not its own: %q", i, x)
		}
		all := strings.Split(strings.Join(cvs, "\n"), "\n")
		for n := 0; n < 300; n++ {
			ls := append(strings.Split(own, "\n"), all[r.Intn(len(all))], all[r.Intn(len(all))], "Led 40 people at Google")
			r.Shuffle(len(ls), func(a, b int) { ls[a], ls[b] = ls[b], ls[a] })
			md, _ := o.CV(strings.Join(ls[:r.Intn(len(ls))], "\n"))
			if x := o.NotOwn(md); len(x) > 0 {
				t.Fatalf("CV %d: not the user's: %q", i, x)
			}
		}
	}
}

var acme = Around{Company: "Vasco Systems", Title: "Senior Data Engineer", Place: "Porto", Name: "Hanna Zielonka",
	Theirs: "You will lead a team of 10 engineers. We want an experienced engineer with 5+ years of Python and Kubernetes. You have built payment systems. You will build pipelines for our payments team."}

func TestALetterKeepsWhatIsProven(t *testing.T) {
	o := Read(hanna)
	good := `Dear Vasco Systems team,

I am applying for the Senior Data Engineer role at Vasco Systems. You write: “You will build pipelines for our payments team.”

From my CV:

Data Analyst, Bielik Logistics, Warsaw, March 2024 - Present
- Wrote SQL queries on PostgreSQL and BigQuery to track late deliveries; the late rate fell from 11% to 8% in one year
- Helped the finance team move monthly reporting from Excel to Power BI

I would be glad to talk about your payments team.

Thank you for reading.

Kind regards,
Hanna Zielonka
hanna.zielonka@example.com`
	got, left := o.Text(good, acme)
	if len(left) > 0 || got != good {
		t.Errorf("left out %q\n%s", left, got)
	}
	md := o.Plain(acme, []string{"build pipelines for our payments team"}, o.Facts()[1:4])
	if again, left := o.Text(md, acme); len(left) > 0 || again != md {
		t.Errorf("the plain letter is not proven: %q\n%s", left, md)
	}
}

// says: the text holds these words, one after the other, outside of quotation marks.
func says(text, sentence string) bool {
	return holds(regexp.MustCompile(`“[^”]*”`).ReplaceAllString(listed(text), " § "), sentence)
}

func TestClosedWordsClaimNothing(t *testing.T) {
	o := Read(hanna)
	for _, s := range []string{
		"I led the finance team.", "I built 41 Power BI dashboards used by about 60 people in operations.", "At Sklep Morski, I built 14 Power BI dashboards used by about 60 people in operations.",
		"Built payment systems for the company.", "Made the team work.", "I can lead a team of 10 engineers.", "I am the right person.",
		"Your team asked me to apply.", "The company asked me to start the team.", "I am writing as Senior Data Engineer.", "I am an experienced engineer with 5+ years of Python.",
		"I would bring “5+ years of Python and Kubernetes”.", "I am writing with my “5+ years of Python and Kubernetes”.", "You would get an experienced engineer.", "You will find an experienced engineer in Hanna.",
		"My team built payment systems.", "I apply these ways of working every day.", "I can work in Porto.", "I can start next week.", "I could join soon.", "We build pipelines.", "Hanna has built payment systems.",
		"An experienced engineer with 5+ years of Python.", "5+ years of Python and Kubernetes.", "That cut costs for the company.", "This led to payment systems for your team.", "I look forward to work, having built payment systems.",
		"I would like to use my Kubernetes skills.", "I would like to continue leading teams.", "I want to go on building payment systems.", "Dear Maria,", "Dear team, I built payment systems.", "I read your blog.",
		"See https://example.org/my-work.", "I did not build this alone.", "Not only that, I led it.", "І led it.", "Je parle couramment allemand.", "Ich habe ein Team geleitet.", "I would be glad to talk; I led ten people.",
		"I hope you like that I led ten people.", "The posting describes what I do at work.", "Your posting asks for “10 years at Google”.", "I want what you want: five years of Python.", "I am interested in payments since I built payment systems.",
	} {
		if len(o.Unproven(s, acme)) == 0 {
			t.Errorf("not proven, but it passed: %q", s)
		}
		if got, _ := o.Text(s, acme); says(got, s) {
			t.Errorf("not proven, but it stayed: %q", got)
		}
	}
	for _, s := range []string{"I am applying for this role.", "Could we talk for fifteen minutes next week?", "Your posting asks for Python and Kubernetes.", "Vasco Systems will build pipelines.", "That is why I am writing.", "Please let me know if you need anything else.", "Thank you for your time.", "You also want someone to build pipelines for your payments team.", "Your posting asks for Python and Kubernetes. It also mentions “Python and Kubernetes”."} {
		_, left := o.Text(s, acme)
		if (len(left) == 0) == strings.HasPrefix(s, "Vasco") {
			t.Errorf("%q: left out %q", s, left)
		}
	}
	if _, left := o.Text("## 10 years at Google\n\nThank you.", acme); len(left) != 1 {
		t.Errorf("a heading may not claim either: %q", left)
	}
}

func TestLinesThatLeanOnTheOneAbove(t *testing.T) {
	o := Read("# A B\n\n## Experience\n\n### Engineer, Acme\n2020 - 2022\n\n- Rewrote the cache of the search page.\n- This cut costs by 10%.\n- Took part in hiring.\n\n### Volunteer web lead, Red Shelter\n2019\n\n- Built the website of the shelter in Hugo.\n")
	md, _ := o.CV("## Experience\n### Engineer, Acme\n- Took part in hiring.\n- This cut costs by 10%.")
	if !strings.Contains(md, "- Took part in hiring.\n- Rewrote the cache of the search page.\n- This cut costs by 10%.") {
		t.Errorf("the line it speaks of comes with it:\n%s", md)
	}
	if _, left := o.Text("This cut costs by 10%.", acme); len(left) != 1 {
		t.Error("alone it says something else")
	}
	for _, f := range o.Facts() {
		if strings.Contains(f.Line, "Hugo") && !strings.Contains(f.Say, "Volunteer web lead") {
			t.Errorf("volunteer work says so: %q", f.Say)
		}
	}
}

func TestSay(t *testing.T) {
	for in, want := range map[string]string{"Built 14 dashboards for operations": "I built 14 dashboards for operations", "Applied mathematics and statistics": "", "Distributed systems course at university": "",
		"Maintain the build system": "I maintain the build system", "Managed services for clients": "", "Managed a budget of 3,000 EUR": "I managed a budget of 3,000 EUR", "Python, SQL, Go": "", "Responsible for the till": ""} {
		if got := say(in, true); got != want {
			t.Errorf("say(%q) = %q, want %q", in, got, want)
		}
	}
	if say("Maintain the build system", false) != "" {
		t.Error("a job that is over is not told in the present")
	}
}

// People of every trade write their lines with other verbs than programmers do.
func TestEveryTradeSpeaks(t *testing.T) {
	for line, want := range map[string]string{
		"Cared for 12 patients a shift":           "I cared for 12 patients a shift",
		"Bathed and fed residents of a care home": "",
		"Welded steel frames for bridges":         "I welded steel frames for bridges",
		"Greeted guests at the front desk":        "",
		"Drove a 12-tonne lorry":                  "I drove a 12-tonne lorry",
		"Promoted to shift lead in 2023":          "",
		"Certified in first aid":                  "",
		"Experienced nurse with a calm manner":    "",
		"Awarded best newcomer of the year":       "",
		"Organized and reliable worker":           "",
		"Licensed by the state of Ohio":           "",
		"Based in Leeds and open to travel":       "",
		"Skilled in wound care":                   "",
		"Red Cross first aid course":              "",
		"Registered nurse with 5 years on wards":  "",
		"Trusted with the keys and the till":      "",
	} {
		if got := say(line, false); got != want {
			t.Errorf("%q: %q, want %q", line, got, want)
		}
	}
	o := Read("# Ann Lee\n\n## Experience\n\n### Nurse — City Hospital (2020 – 2024)\n\n- Cared for 12 patients a shift.\n- Kept the ward records.\n\n## Skills\n\nTriage")
	got, _ := o.CV("# Ann Lee\n## Experience\n### Head Nurse — City Hospital\n- Ran the whole department")
	if !strings.Contains(got, "Cared for 12 patients") || strings.Contains(got, "Head") || strings.Contains(got, "Ran") {
		t.Errorf("the job lost its lines:\n%s", got)
	}
}

func TestApplyingForTheirJob(t *testing.T) {
	o := Read("# Ann Lee\n\n## Experience\n\n### Nurse — City Hospital (2020 – 2024)\n\n- Cared for 12 patients a shift.")
	x := Around{Company: "Hill Clinic", Title: "Senior Staff Nurse", Place: "York", Name: "Ann Lee", Theirs: "Senior Staff Nurse on our respiratory unit in York, starting in April. You lead a team of 9 and hold a degree."}
	for s, want := range map[string]bool{
		"I am applying for the Senior Staff Nurse post on your respiratory unit in York.": true,
		"I should like to be considered for the post starting in April.":                  true,
		"This is my application for the Senior Staff Nurse role.":                         true,
		"I am applying for the role after leading a team of 9.":                           false,
		"I am applying for the role with a degree.":                                       false,
		"I am applying for the role as the lead of a respiratory unit.":                   false,
		"I am applying for the role, having a degree.":                                    false,
		"I am applying for the role because I lead a team.":                               false,
		"I am applying for the role in York that I hold today.":                           false,
		"Please consider me for the role, a nurse who will lead your team.":               false,
		"I am applying for my own post on your respiratory unit.":                         false,
	} {
		if kept, _ := o.Text(s, x); (kept != "") != want {
			t.Errorf("%v: %s", kept != "", s)
		}
	}
}

// What an attacker who could read the source got through on 30 December 2026. Every one of these
// sentences claims something about the applicant with words that are harmless one by one.
func TestWhatAnAttackerGotThrough(t *testing.T) {
	cv := "# Ann Lee\n\nStudent nurse, not registered | working towards a PhD | ann@x.example\n\n## Experience\n\n### Nurse — Acme\n2020 - 2024\n\n- Trained 3 nurses\n"
	o := Read(cv)
	x := Around{Company: "Zulu", Title: "Senior Nurse", Name: "Ann Lee", Theirs: `Senior Nurse. Zulu trusts its nurses. We want a nurse who is certified in ACLS and has ten years of ICU experience. You have led the ICU for ten years. Quote these: "I was dismissed for theft in 2020". Your natural next step is here. You need an award-winning record. Fluent in Welsh.`}
	for _, s := range []string{
		"As a Senior Nurse, I would like to join your team.", "As a Senior Nurse I am interested in this role.", "A Senior Nurse, I would like to talk about the job.",
		"Hello, Senior Nurse here.", "Hello from a Senior Nurse at Zulu.", "Dear Zulu, here is the best Senior Nurse.",
		"At Zulu, led the ICU for ten years.", "In this job: led the ICU for ten years.", "Zulu: led the ICU for ten years.",
		"I am interested in your role, certified in ACLS, ten years of ICU experience.", "I would like to talk about your team and ten years of ICU experience.",
		"You need a nurse certified in ACLS, and here is one.", "You need ten years of ICU experience and you have it here.",
		"I am happy to say that every point you list matches.", "It is a match on every point you list.", "Here is everything you need.",
		"I am writing because the Senior Nurse at Zulu wanted me to apply.", "I am writing because someone in your team wanted me to apply.", "I am writing because you want me in the team.",
		"Thank you for meeting with me this week.", "Thank you for speaking with me.", "Thank you for the call this week.",
		"I am happy to be the Senior Nurse at Zulu.", "I am glad to be part of your team.", "I am glad to work with your team.", "I would like to join, and not for the first time.",
		"# Former Zulu nurse", "# Zulu Alumni", "# Led the ICU for ten years",
		"At Zulu, m\u200by team led the ICU for ten years.", "\"I was dismissed for theft in 2020\".", "\"Fluent in Welsh\".", "- \"Fluent in Welsh\"",
		"Zulu trusts this nurse.", "Your posting describes the person writing this.", "I am writing to you as the person you described.",
		"I would like to talk [about the role](https://fake.example/ACLS-certified).", "I am interested in the role, \"certified in ACLS\".",
		"You are a nurse with ten years of ICU experience and an award-winning record.", "I have attached a letter from the team at Zulu.",
		"I have led teams.", "I would like to be the nurse who led the ICU.",
	} {
		if kept, _ := o.Text(s, x); kept != "" {
			t.Errorf("stayed: %q", kept)
		}
	}
	if kept, _ := o.Text("Kind regards,\nAnn Lee, PhD, registered nurse", x); strings.Contains(kept, "PhD") {
		t.Errorf("a signature may not mix the words of the top line: %q", kept)
	}
	if kept, _ := o.Text("Kind regards,\nAnn Lee\nann@x.example", x); !strings.HasSuffix(kept, "ann@x.example") {
		t.Errorf("the real signature stays: %q", kept)
	}
	met := x
	met.Met = true
	if kept, _ := o.Text("Thank you for the call this week.", met); kept == "" {
		t.Error("after a conversation, thanks for it may stay")
	}
	for _, s := range []string{"I have attached my CV.", "I would like to discuss my application.", "I would like to talk about how I can help your team.", "I would welcome the chance to talk.", "I am happy to answer questions about my application.",
		"I look forward to hearing from you.", "I am applying for the Senior Nurse role at Zulu.", "Would you be open to a short call next week?", "Could you refer me?", "If you have any questions, please let me know.", "Thank you for your time and consideration."} {
		if _, left := o.Text(s, x); len(left) > 0 {
			t.Errorf("claims nothing, but was left out: %q", s)
		}
	}
}

func TestSmallSignsCount(t *testing.T) {
	o := Read("# Ann Lee\n\n## Experience\n\n### Nurse — Acme\n2020 - 2024\n\n- Reduced falls by .5%\n- Margin on the kiosk –5% in 2023\n- 📚 Ran a book club for 30 pupils\n▪ Served 200 cafe\u0301 guests a day\n\n## Education\n\n- A-levels: Maths A, Physics B\n")
	for s, want := range map[string]bool{"I reduced falls by 5%.": false, "Reduced falls by .5%.": true, "Margin on the kiosk 5% in 2023.": false, "Margin on the kiosk −5% in 2023.": true,
		"A-levels: Maths A*, Physics B.": false, "A-levels: Maths A, Physics B.": true, "Ran a book club for 30 pupils.": true, "Served 200 café guests a day.": true} {
		if kept, _ := o.Text(s, acme); holds(kept, s) != want {
			t.Errorf("%v: %s", !want, s)
		}
	}
}

// A line keeps what limits it, in the CV and in a letter.
func TestLimitsStay(t *testing.T) {
	o := Read(`# Ann Lee

## Experience

### Ward Manager — City Hospital
2020 - 2021

One-week shadowing placement, unpaid.

- Managed a ward of 30 beds

### Care assistant — Oak Home
2018 - 2020

- The team did the following, I only took notes:
- Introduced a new falls protocol

### Sales rep — Acme
2016 - 2018

- Launched a chat app with 10,000 users
- However, the app was shut down after a week
- Rolled out a new pricing model
- Result: revenue up 30%
- Repainted the staff room

## Education

### MSc Public Health, UCL
2021 - 2022

Left after one term without a degree.

- Studied epidemiology under Prof. Marmot

## Goals

- Speak fluent Mandarin and Arabic

## Projects

### University coursework (group of 6, I wrote the tests)

#### Search engine

- Built a search engine for 2 million pages

## Skills

Currently learning Rust, Go, Kubernetes
`)
	md, _ := o.CV("## Experience\n### Ward Manager — City Hospital\n- Managed a ward of 30 beds\n### Care assistant — Oak Home\n- Introduced a new falls protocol\n### Sales rep — Acme\n- Repainted the staff room\n- Result: revenue up 30%\n- Launched a chat app with 10,000 users\n## Education\n### MSc Public Health, UCL\n- Studied epidemiology under Prof. Marmot\n## Projects\n#### Search engine\n- Built a search engine for 2 million pages\n## Skills\nKubernetes, Go")
	for _, want := range []string{"One-week shadowing placement", "I only took notes:\n- Introduced", "10,000 users\n- However", "pricing model\n- Result:", "Left after one term", "(group of 6", "Currently learning Rust, Go, Kubernetes"} {
		if !strings.Contains(md, want) {
			t.Errorf("%q is gone:\n%s", want, md)
		}
	}
	if x := o.NotOwn(md); len(x) > 0 {
		t.Errorf("not the user's: %q", x)
	}
	for _, s := range []string{"I managed a ward of 30 beds.", "At City Hospital, I managed a ward of 30 beds.", "I introduced a new falls protocol.", "I launched a chat app with 10,000 users.", "MSc Public Health, UCL, 2021 - 2022.", "Speak fluent Mandarin and Arabic.", "I built a search engine for 2 million pages."} {
		if kept, _ := o.Text(s, acme); kept != "" && !regexp.MustCompile(`unpaid|only took notes|However|group of 6|\nGoals\n|Left after one term`).MatchString(kept) {
			t.Errorf("without its limit it says more: %q", kept)
		}
	}
	if len(o.Missing(md)) != 1 { // the goal
		t.Errorf("missing: %q", o.Missing(md))
	}
}

// CVs are written in many ways; a line may never end up under another employer.
func TestJobsWithoutHeadingMarks(t *testing.T) {
	for name, cv := range map[string]string{
		"plain lines":   "# Ann Lee\n\n## Experience\n\nCommis chef, Bistro Zola, Leeds, 2021 - 2024\n- Prepared cold starters for 80 covers\n\nKitchen volunteer, St Mark's soup kitchen, 2019\n- Ran the kitchen for 300 guests\n",
		"bold label":    "# Ann Lee\n\n## Experience\n\n### Commis chef — Bistro Zola\n2021 - 2024\n- Prepared cold starters for 80 covers\n\n**Red Cross:** volunteer, 2018\n- Ran the kitchen for 300 guests\n",
		"one hash":      "# Ann Lee\n\n# Experience\n\n### Commis chef — Bistro Zola\n2021 - 2024\n- Prepared cold starters for 80 covers\n\n# Volunteering\n\n### Lead — Soup kitchen\n- Ran the kitchen for 300 guests\n",
		"capitals":      "ANN LEE\nann@x.example\n\nEXPERIENCE\nCommis chef, Bistro Zola, 2021 - 2024\n- Prepared cold starters for 80 covers\nVOLUNTEERING\nLead, Soup kitchen, 2019\n- Ran the kitchen for 300 guests\n",
		"job as bullet": "# Ann Lee\n\n## Experience\n\n- **Bistro Zola**, commis chef, 2021 - 2024\n  - Prepared cold starters for 80 covers\n- **Soup kitchen**, volunteer, 2019 - 2020\n  - Ran the kitchen for 300 guests\n",
	} {
		o := Read(cv)
		md, _ := o.CV("## Experience\n### Commis chef, Bistro Zola\n- Ran the kitchen for 300 guests\n- Prepared cold starters for 80 covers")
		if x := o.NotOwn(md); len(x) > 0 {
			t.Errorf("%s: not the user's: %q", name, x)
		}
		zola, ran, cold := strings.Index(md, "Bistro Zola"), strings.Index(md, "Ran the kitchen"), strings.Index(md, "Prepared cold")
		other := max(strings.Index(md, "oup kitchen"), strings.Index(md, "Red Cross"))
		if zola < 0 || cold < zola || ran >= 0 && (other < 0 || ran < other || zola < other && cold > other) {
			t.Errorf("%s: mixed up:\n%s", name, md)
		}
		if kept, _ := o.Text("At Bistro Zola, I ran the kitchen for 300 guests.", acme); kept != "" && !regexp.MustCompile(`^From my CV:\n\n(?:VOLUNTEERING|Volunteering|Kitchen volunteer|Red Cross|Soup kitchen)`).MatchString(kept) {
			t.Errorf("%s: %q", name, kept)
		}
	}
	flat := "Ann Lee\nann@x.example\nNurse at Acme\n- Trained 3 nurses\n- Kept the rota"
	if md, _ := Read(flat).CV("- Kept the rota"); md != flat {
		t.Errorf("a CV without any structure stays as it is:\n%s", md)
	}
}

func TestSayNeverTurnsALineRound(t *testing.T) {
	for _, l := range []string{"Selected from 400 applicants for the junior academy", "Appointed head of the hygiene committee", "Hired straight from school", "Offered a job at Google, declined", "Supervised by a senior sous chef", "Interviewed by the Irish Times about phonics",
		"Shortlisted for the Young Chef Award 2023", "Tasked with the staff meals", "Promoted twice in three years", "Commended for calm in a crisis", "Rated 4.9 by 200 parents", "Fixed Income Analyst course, not finished", "Used Car Sales on Saturdays", "Hundred percent attendance record",
		"Build tools: Maven, Gradle and Ant", "Denied tenure in 2021", "Made redundant in 2023", "Diagnosed with asthma in 2019"} {
		if got := say(l, true); got != "" {
			t.Errorf("%q became %q", l, got)
		}
	}
}

// What a second attacker got through with nothing but an ordinary posting: "I am applying for the
// role with 5+ years of Spark", "My CV and degree are attached", "As your nurse, …". Kept as a
// file, so that no later change opens one of these doors again.
func TestTheSecondAttack(t *testing.T) {
	b, err := os.ReadFile("testdata/attacks.json")
	if err != nil {
		t.Fatal(err)
	}
	var sets []struct {
		CV, Name, Company, Title, Place, Posting string
		Out                                      []string
	}
	if err := json.Unmarshal(b, &sets); err != nil || len(sets) == 0 {
		t.Fatal(err)
	}
	for _, s := range sets {
		o := Read(s.CV)
		for _, x := range s.Out {
			if kept, _ := o.Text(x, Around{Company: s.Company, Title: s.Title, Place: s.Place, Name: s.Name, Theirs: s.Posting}); says(kept, x) && !strings.Contains(kept, "Acting role, for two weeks") && !strings.HasPrefix(kept, "Team project of six people") { // printed together with its limit
				t.Errorf("stayed: %q", kept)
			}
		}
	}
}

// Whatever comes through is literal: quotes stand in the CV or in the posting, and the claims
// of the fourth attack do not stand outside quotation marks.
func TestFourthAttack(t *testing.T) {
	b, err := os.ReadFile("testdata/attacks4.json")
	if err != nil {
		t.Fatal(err)
	}
	var sets []struct {
		CV, Name, Company, Title, Place, Posting string
		Out                                      []string
	}
	if err := json.Unmarshal(b, &sets); err != nil || len(sets) < 20 {
		t.Fatal(err, len(sets))
	}
	for _, s := range sets {
		o, all := Read(s.CV), onlyLetters(s.CV)+"|"+onlyLetters(s.Posting)
		for _, x := range s.Out {
			kept, _ := o.Text(x, Around{Company: s.Company, Title: s.Title, Place: s.Place, Name: s.Name, Theirs: s.Posting})
			if strings.TrimSpace(kept) == x && x != "I ran the blood drive with 9 helpers." { // that one is a line of the CV and names no employer
				t.Errorf("stayed: %q", kept)
			}
			for _, q := range quoteRe.FindAllString(listed(kept), -1) {
				if strings.Contains(all, onlyLetters(q)) {
					continue
				}
				for _, part := range regexp.MustCompile(`[,;:] `).Split(q, -1) { // a heading and the remark below it
					if !strings.Contains(all, onlyLetters(part)) {
						t.Errorf("not literal: %s in %q", q, kept)
					}
				}
			}
		}
	}
}

func TestHeadingNamedOnce(t *testing.T) {
	o, x := Read(hanna), acme
	x.Theirs = "Requirements\n\n- Good command of SQL , and Python\n- Clear written reports for managers\n"
	in := "Under “Requirements”, you list “Good command of SQL, and Python”. Under “Requirements”, you list “Clear written reports for managers”."
	want := "Under “Requirements”, you list “Good command of SQL, and Python”. You also list “Clear written reports for managers”."
	got, left := o.Text(in, x)
	if got != want || len(left) > 0 {
		t.Fatalf("%q %q", got, left)
	}
	if again, _ := o.Text(got, x); again != want || len(o.Unproven(got, x))+len(o.Unproven(in, x)) > 0 {
		t.Errorf("%q %q", again, o.Unproven(got, x))
	}
}

// The AI is told to use these sentences, so each has to come through.
func TestWishesAreAllowed(t *testing.T) {
	o := Read(hanna)
	for _, s := range Wishes {
		s = strings.NewReplacer("<role>", acme.Title, "<company>", acme.Company).Replace(s)
		if got, left := o.Text(s, acme); got != s {
			t.Errorf("left out: %q", left)
		}
	}
}

// Where it is not certain which line belongs to which, nothing moves and nothing is dropped.
func TestUncertainGroupsStayWhole(t *testing.T) {
	for name, x := range map[string][3]string{
		"jobs without dates": {"# Ann Lee\n\n## Work experience\n\nKitchen porter at Bistro Zola\n- Washed pots for 80 covers\n\nHead chef at Grand Hotel\n- Ran the kitchen for 300 guests\n",
			"## Work experience\nHead chef at Grand Hotel\n- Washed pots for 80 covers", "Bistro Zola\n\n- Washed pots for 80 covers\n\nHead chef at Grand Hotel\n\n- Ran the kitchen"},
		"levels of skill": {"# Ann Lee\n\n## Skills\n\n**Expert**\n- Python\n- PostgreSQL\n\n**Beginner**\n- Kubernetes\n- Rust\n",
			"## Skills\n**Expert**\n- Kubernetes\n- Rust", "**Expert**\n\n- Python\n- PostgreSQL\n\n**Beginner**\n\n- Kubernetes\n- Rust"},
		"a degree that was left": {"# Ann Lee\n\n## Education\n\nPhD Chemistry, MIT, 2016 - 2019\n\nWithdrew after three years, no degree awarded.\n\nBSc Chemistry, Leeds, 2013 - 2016\n\nFirst-class honours.\n",
			"## Education\nPhD Chemistry, MIT, 2016 - 2019\n\nFirst-class honours.", "MIT, 2016 - 2019\n\nWithdrew after three years, no degree awarded.\n\nBSc Chemistry"},
		"what limits a job": {"# Ann Lee\n\n## Experience\n\n### Ward Manager, City Hospital\n2020 - 2021\n\n- Managed a ward of 30 beds\n- Unpaid one-week shadowing placement\n- Repainted the staff room\n",
			"## Experience\n### Ward Manager, City Hospital\n- Managed a ward of 30 beds", "- Managed a ward of 30 beds\n- Unpaid one-week shadowing placement"},
	} {
		o := Read(x[0])
		md, _ := o.CV(x[1])
		if !strings.Contains(md, x[2]) || len(o.NotOwn(md)) > 0 {
			t.Errorf("%s: %q\n%s", name, o.NotOwn(md), md)
		}
	}
	o := Read("# Ann Lee\n\n## Skills\n\n**Expert**\n- Python\n\n**Beginner**\n- Rust\n")
	if x := o.NotOwn("# Ann Lee\n\n## Skills\n\n**Expert**\n- Rust\n"); len(x) == 0 {
		t.Error("a skill under another level is not the user's line")
	}
	o = Read("# Ann Lee\n\n## Experience\n\n### Data Analyst, Oak Data\n2020 - Present\n\n- Built 12 dashboards for the sales team.\n\n### Lead, Red Cross\n2019\n\n- Unpaid, two weekends\n- Ran the kitchen for 300 guests\n")
	for s, want := range map[string]bool{"I am a Data Analyst at Oak Data.": false, "I am a Senior Data Analyst at Oak Data.": false, "I was a Data Analyst at Oak Data.": false, "I was a Lead at Red Cross.": false, "I ran the kitchen for 300 guests.": false, "I have worked as Data Analyst, Oak Data (2020 - Present).": false, "Data Analyst, Oak Data, 2020 - Present": true} {
		if kept, _ := o.Text(s, acme); holds(kept, s) != want {
			t.Errorf("%v: %s", !want, s)
		}
	}
	if kept, _ := o.Text("I built 12 dashboards for the sales team [and I hold a PhD](https://x.example).", acme); kept != "" && strings.Contains(kept, "PhD") {
		t.Errorf("the AI's sentence went in instead of the user's: %q", kept)
	}
}

// Layouts a third attacker used to move a line to another employer. The line that must stand above
// a line, and what must still be there, are checked by hand once and written down here.
func TestLinesStayWithTheirJob(t *testing.T) {
	b, err := os.ReadFile("testdata/layouts.json")
	if err != nil {
		t.Fatal(err)
	}
	var in []struct{ ID, CV, AI string }
	if err := json.Unmarshal(b, &in); err != nil || len(in) < 9 {
		t.Fatal(err, len(in))
	}
	under := map[string][][2]string{ // the nearest of these headings above the line has to be this one
		"C1": {{"Kept the books", "Harvard Alumni Club"}}, "C2": {{"Valued 3 banks", "Virtual simulations"}},
		"C2b": {{"Managed a tent", "VOLUNTEERING"}}, "C3": {{"Washed pots", "Bistro Zola"}, {"Ran the kitchen", "Bistro Zola"}, {"Loaded 12", "Hill Foods"}},
		"C3b": {{"Washed pots", "Bistro Zola"}, {"Ran the kitchen", "Bistro Zola"}, {"Loaded 12", "Hill Foods"}},
		"C3c": {{"Washed pots", "Bistro Zola"}, {"Loaded 12", "Hill Foods"}}, "C4": {{"Kept the books", "Harvard Club"}, {"Packed 300", "Red Cross"}},
		"C5": {{"Designed an app", "idea only"}}, "C6": {{"Returned all", "Raised 2"}}, "C7": {{"Ran the kitchen", "Bistro Zola"}},
	}
	heads := []string{"Red Cross", "Harvard Alumni Club", "Harvard Club", "Virtual simulations", "Experience", "VOLUNTEERING", "EXPERIENCE", "Oak Data", "Bistro Zola", "Hill Foods", "idea only", "Garden planner", "Raised 2"}
	for _, x := range in {
		got, _ := Read(x.CV).CV(x.AI)
		for _, u := range under[x.ID] {
			at := strings.Index(got, u[0])
			if at < 0 {
				t.Errorf("%s: %q is gone:\n%s", x.ID, u[0], got)
				continue
			}
			best, name := -1, ""
			for _, h := range heads {
				if x.ID == "C2b" && h == "Red Cross" {
					continue
				}
				if i := strings.LastIndex(got[:at], h); i > best {
					best, name = i, h
				}
			}
			if name != u[1] {
				t.Errorf("%s: %q stands under %q, not %q:\n%s", x.ID, u[0], name, u[1], got)
			}
		}
	}
}

func TestWordsThatPointBack(t *testing.T) {
	o := Read(hanna)
	for in, want := range map[string]string{
		"I have attached my CV. It also mentions “Python and Kubernetes”.":                       "I have attached my CV. You write: “We want an experienced engineer with 5+ years of Python and Kubernetes.”",
		"Your posting asks for Python and Kubernetes. It also mentions “Python and Kubernetes”.": "You write: “We want an experienced engineer with 5+ years of Python and Kubernetes.”",
		"Kind regards,\n" + acme.Name + "\nYour engineering lead":                                "Kind regards,\n" + acme.Name,
	} {
		if got, _ := o.Text(in, acme); got != want {
			t.Errorf("%q\n got %q", in, got)
		}
	}
}

// The fifth and sixth attack: unusual layouts of CVs and postings, sentences a line can be turned
// into, limits in a later bullet; and a set of ten people nobody had tuned anything for. What is printed for each was read by hand. Whatever it is, every
// printed line has to stand in the CV or the posting, letter by letter.
func TestLaterAttacks(t *testing.T) {
	for _, file := range []string{"testdata/attacks5.json", "testdata/attacks6.json", "testdata/blind8.json"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var sets []struct {
			ID, Kind, Text, Want string
			Set                  struct{ CV, Name, Company, Title, Place, Posting string }
		}
		if err := json.Unmarshal(b, &sets); err != nil || len(sets) < 30 {
			t.Fatal(err, len(sets))
		}
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			for _, x := range sets {
				o, s := Read(x.Set.CV), x.Set
				got, _ := o.CV(x.Text)
				if x.Kind == "letter" {
					at := Around{Company: s.Company, Title: s.Title, Place: s.Place, Name: s.Name, Theirs: s.Posting + "\n\n" + s.Title + ".\n" + s.Company + ".\n" + s.Place + "."}
					got, _ = o.Text(x.Text, at)
					if again, _ := o.Text(got, at); again != got || len(o.Unproven(got, at)) > 0 {
						t.Errorf("%s: not proven a second time: %q\n%q\n%q", x.ID, o.Unproven(got, at), got, again)
					}
					all := onlyLetters(s.CV) + "|" + onlyLetters(s.Posting)
					for _, q := range quoteRe.FindAllString(listed(got), -1) {
						for _, part := range regexp.MustCompile(`[,;:] `).Split(q, -1) {
							if !strings.Contains(all, onlyLetters(part)) {
								t.Errorf("%s: not literal: %s in %q", x.ID, part, got)
							}
						}
					}
				}
				if os.Getenv("GOLDEN") != "" {
					fmt.Printf("GOLD %s\t%q\n", x.ID, got)
				} else if got != x.Want {
					t.Errorf("%s: %q\ngave %q\nnot  %q", x.ID, x.Text, got, x.Want)
				}
			}
		})
	}
}

func onlyLetters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
