package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/evaluate"
	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
)

// Demo data: a made-up candidate and made-up companies, so anyone can click through
// touchgrass before giving it a CV or a key. Nothing in it is real and nothing is sent.

const demoCV = `# Asha Rao

asha.rao@example.com · Kolkata, India · github.com/asha-rao · linkedin.com/in/asha-rao

## Summary

Final-year computer science student who ships backend services and the dashboards on top of them.

## Experience

### Software Engineer Intern — Lumen Labs (Jun 2026 – Nov 2026)

- Built a Go service on PostgreSQL that cut report generation time by 40%.
- Shipped a Next.js dashboard used by 1,200 people each week.
- Added tracing with OpenTelemetry and removed three slow queries it exposed.

## Projects

### Ledgerline — personal finance tracker

- Go API, PostgreSQL and a React front end, deployed with Docker; 300 users.

## Education

### B.Tech, Computer Science — Example Institute of Technology (2023 – 2027)

## Skills

Go, Python, TypeScript, PostgreSQL, React, Next.js, Docker, OpenTelemetry
`

type demoJob struct {
	company, title, place, text string
	remote                      bool   // the place says so; kept for readers of this table
	scores                      [7]int // role_fit, skills, level, pay, logistics, growth, posting
	summary                     string
	status                      string // final status; "" leaves it new
	daysAgo                     int    // when it was applied to
}

var demoJobs = []demoJob{
	{"Paperboat Labs", "Backend Engineer Intern", "Bengaluru, India", "Build Go services on PostgreSQL for our payments ledger. Interns own a feature end to end. Docker and tracing experience welcome.", false,
		[7]int{5, 5, 5, 4, 4, 4, 5}, "A Go and PostgreSQL internship that matches the Lumen Labs work almost line for line.", "", 0},
	{"Monsoon Pay", "Software Engineer, New Grad", "Remote, India", "Join the platform team. Go or Java, PostgreSQL, Kubernetes. 0-2 years of experience. We run on-call from month three.", true,
		[7]int{5, 4, 5, 4, 5, 4, 4}, "New-grad platform role, remote in India, with a stack you already use.", store.StatusShortlisted, 0},
	{"Lanternfish AI", "Product Engineer", "Remote", "TypeScript, React and Python across the stack. You will ship to users weekly. 1+ years of experience building web apps.", true,
		[7]int{4, 4, 4, 3, 5, 5, 4}, "Full-stack role with fast shipping; lighter on backend depth than you would like.", store.StatusShortlisted, 0},
	{"Harbor Health", "Software Engineer Intern", "Pune, India", "Python and Django services for clinic scheduling. Six-month internship for final-year students.", false,
		[7]int{4, 3, 5, 3, 4, 3, 4}, "A real internship, but the stack is Django and the CV shows little of it.", store.StatusApplied, 25},
	{"Tidewater Analytics", "Data Engineer Intern", "Hyderabad, India", "Pipelines in Python and SQL on PostgreSQL. You will own one pipeline and its monitoring.", false,
		[7]int{3, 4, 5, 4, 4, 4, 4}, "Data pipelines are a sideways step from backend, though the SQL fits.", store.StatusApplied, 6},
	{"Kestrel Robotics", "Backend Engineer Intern", "Chennai, India", "Go services that talk to robots on a warehouse floor. PostgreSQL, gRPC, Docker.", false,
		[7]int{5, 5, 5, 4, 3, 5, 5}, "Strong match on Go and PostgreSQL; on-site in Chennai.", store.StatusInterview, 14},
	{"Quillmark", "Full Stack Engineer Intern", "Remote, India", "Next.js and Go. A small team where interns ship in week one.", true,
		[7]int{5, 5, 5, 3, 5, 4, 4}, "Next.js on a Go backend: the same pair you used at Lumen Labs.", store.StatusOffer, 30},
	{"Saffron Cloud", "Site Reliability Intern", "Bengaluru, India", "Kubernetes, Terraform and on-call shadowing. Go scripting a plus.", false,
		[7]int{3, 2, 4, 4, 4, 4, 4}, "Infrastructure-heavy; the CV shows Docker and tracing but no Kubernetes.", store.StatusRejected, 20},
	{"Orchard Systems", "Software Engineer", "Berlin, Germany", "Build APIs in Go. We are unable to offer visa sponsorship for this role. 2+ years of experience.", false,
		[7]int{}, "", "", 0},
	{"Bluejay Mobility", "Backend Engineer", "Gurugram, India", "5+ years of professional experience with distributed systems in Go or Rust.", false,
		[7]int{}, "", "", 0},
	{"Pinecrest Games", "Gameplay Programmer Intern", "Remote", "C++ and Unreal. A love of games and a shipped side project.", true,
		[7]int{2, 1, 4, 3, 5, 3, 4}, "A different field: C++ and Unreal, neither of which the CV shows.", store.StatusSkipped, 0},
	{"Nimbus Freight", "Software Engineer Intern", "Mumbai, India", "Go and TypeScript for shipment tracking. PostgreSQL. Interns join the tracking team.", false,
		[7]int{5, 4, 5, 4, 4, 4, 4}, "Go, TypeScript and PostgreSQL in one team; a clear match.", "", 0},
}

// SeedDemo creates a demo workspace in dir and fills it with sample jobs.
func SeedDemo(dir string) (workspace.Workspace, error) {
	settings := config.Settings{
		Candidate: config.Candidate{Name: "Asha Rao", Email: "asha.rao@example.com", Phone: "+91 90000 00000", Location: "Kolkata, India",
			Links: []string{"https://github.com/asha-rao", "https://www.linkedin.com/in/asha-rao"}, Headline: "Backend-leaning engineer who ships",
			GraduationDate: "2027-06", YearsExperience: 0.5, NeedsSponsorship: true},
		Search: config.Search{Roles: []string{"Backend Engineer", "Software Engineer", "Full Stack Engineer"}, Levels: []string{"intern", "entry"},
			Locations: []string{"India", "Remote"}, MaxYearsRequired: 2},
		Compensation: config.Compensation{Currency: "INR", Floors: []config.Floor{{Where: "India", InternMonthly: 30000, FullTimeYearly: 1000000, Currency: "INR"}}},
		Wellbeing:    config.Wellbeing{RejectionStreakBreak: 5, DailyMinutesLimit: 120, RestDays: []string{"sunday"}},
		AI:           config.AI{Provider: "harness", Language: "en"}, // no AI in the demo: nothing is sent anywhere
		Sources:      []string{},                                     // the demo never goes online
		Apply: config.Apply{Mode: "approve", MinScore: 4, DailyCap: 5, SalaryExpectation: "₹40,000 a month", AvailableFrom: "July 2027",
			WillingToRelocate: true, School: "Example Institute of Technology", Degree: "B.Tech, Computer Science"},
	}
	ws, _, err := workspace.Init(dir, map[string]string{"cv.md": demoCV, "companies.yml": "companies: []\n",
		"ai-keys.env": "# The demo needs no key.\n", ".gitignore": config.GitignoreTemplate,
		"connections.csv": "First Name,Last Name,URL,Email Address,Company,Position,Connected On\nMeera,Nair,https://www.linkedin.com/in/example-meera,,Kestrel Robotics,Senior Backend Engineer,12 Mar 2025\nArjun,Das,https://www.linkedin.com/in/example-arjun,,Paperboat Labs,Engineering Manager,03 Aug 2024\n"})
	if err != nil {
		return ws, err
	}
	if err := config.SaveSettings(ws.Settings(), settings); err != nil {
		return ws, err
	}
	a, err := OpenWorkspace(ws)
	if err != nil {
		return ws, err
	}
	defer a.Close()
	if jobs, _ := a.DB.List(store.Filter{}); len(jobs) > 0 {
		return ws, nil // already seeded
	}
	a.DB.SetKV("demo", "1")
	a.ImportConnections(filepath.Join(ws.Root, "connections.csv"))
	now := time.Now()
	keys := []string{"role_fit", "skills", "level", "pay", "logistics", "growth", "posting"}
	var first store.Job
	for i, d := range demoJobs {
		a.Now = func() time.Time { return now.AddDate(0, 0, -d.daysAgo-3) }
		j, _, err := a.AddText(d.company, d.title, d.place, "", d.text)
		if err != nil {
			return ws, err
		}
		if i == 0 {
			first = j
		}
		a.DB.SetStatus(j.ID, store.StatusNew, "", a.Now())
		if d.scores[0] > 0 {
			r := evaluate.Result{Summary: d.summary, Scores: map[string]evaluate.Judgment{}, Strengths: []string{"Go service on PostgreSQL at Lumen Labs"},
				TailoringTips: []string{"Lead with the report-time result"}}
			for k, key := range keys {
				r.Scores[key] = evaluate.Judgment{Score: d.scores[k], Why: "sample data"}
			}
			r.Legitimacy.Risk, r.Visa.Sponsorship = "low", "not_needed"
			raw, _ := json.Marshal(r)
			if _, _, err := a.SaveEvaluation(j.ID, string(raw), "sample data (no AI used)"); err != nil {
				return ws, err
			}
		} else if fs := a.Eligibility(j); len(fs) > 0 { // the two jobs a stated rule excludes
			a.saveResult(j, ruledOut(fs), "touchgrass rules (no AI used)")
		}
		switch d.status {
		case "":
		case store.StatusShortlisted, store.StatusSkipped:
			a.DB.SetStatus(j.ID, d.status, "", a.Now())
		default:
			applied := now.AddDate(0, 0, -d.daysAgo)
			a.DB.SetStatus(j.ID, store.StatusApplied, "sample data", applied)
			if d.status != store.StatusApplied {
				a.DB.SetStatus(j.ID, d.status, "sample data", applied.AddDate(0, 0, d.daysAgo/2))
			}
		}
	}
	a.Now = time.Now
	// One application waiting for approval, to show what touchgrass asks before it sends.
	f := func(id, kind, label, name string, req bool, opts ...string) apply.Field {
		return apply.Field{ID: id, Kind: kind, Label: label, Name: name, Required: req, Options: opts}
	}
	x := Application{ID: "demo01", JobID: first.ID, Company: first.Company, Title: first.Title, State: "needs_you", Mode: "approve",
		JobURL: "https://jobs.example.com/paperboat/backend-intern", Reason: "1 question(s) need your answer",
		Answers: []apply.Answer{
			{Field: f("f0", "text", "First name *", "first", true), Key: "first_name", Answer: "Asha", Source: "profile"},
			{Field: f("f1", "text", "Last name *", "last", true), Key: "last_name", Answer: "Rao", Source: "profile"},
			{Field: f("f2", "email", "Email *", "email", true), Key: "email", Answer: "asha.rao@example.com", Source: "profile"},
			{Field: f("f3", "file", "Resume/CV *", "resume", true), Key: "resume", Answer: "Asha_Rao_CV.pdf", Source: "file"},
			{Field: f("f4", "select", "Are you legally authorized to work in India? *", "auth", true, "Yes", "No"), Key: "authorized", Answer: "Yes", Source: "settings: work authorization (india)"},
			{Field: f("f5", "textarea", "Tell us about a backend system you built *", "system", true), Answer: "At Lumen Labs I built a Go service on PostgreSQL that cut report generation time by 40%, then added tracing to find the slow queries behind it.",
				Source: "cv (AI)", Evidence: "Built a Go service on PostgreSQL that cut report generation time by 40%."},
			{Field: f("f6", "select", "What is your notice period? *", "notice", true, "Immediate", "30 days", "60 days"), Need: "touchgrass can't answer this from your CV or settings"},
		}}
	if err := a.saveApp(&x); err != nil {
		return ws, err
	}
	a.noteAsks(x)
	a.Relearn()
	os.WriteFile(filepath.Join(ws.Root, "README-DEMO.txt"), []byte(fmt.Sprintf("This folder is touchgrass demo data, made on %s.\nEverything in it is made up. Delete the folder whenever you like.\n", now.Format("2 January 2006"))), 0o644)
	return ws, nil
}

// IsDemo says whether the open workspace is demo data.
func (a *App) IsDemo() bool { return a.DB.KV("demo") == "1" }
