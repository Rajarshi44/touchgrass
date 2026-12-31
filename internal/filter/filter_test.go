package filter

import (
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
)

func TestLevel(t *testing.T) {
	cases := map[string]string{
		"Software Engineer Intern":               "intern",
		"Senior Software Engineer, Intern Tools": "intern", // rare, accepted
		"SWE Internship – Summer 2027":           "intern",
		"New Grad Software Engineer":             "entry",
		"Software Engineer I":                    "entry",
		"Junior Backend Developer":               "entry",
		"Software Engineer":                      "mid",
		"Senior Software Engineer":               "senior",
		"Sr. Data Engineer":                      "senior",
		"Staff ML Engineer":                      "staff",
		"Principal Engineer":                     "principal",
		"Engineering Manager":                    "manager",
		"Product Manager":                        "mid",
		"Director of Engineering":                "director",
		"Software Engineer III":                  "senior",
	}
	for title, want := range cases {
		if got := Level(title); got != want {
			t.Errorf("Level(%q) = %s, want %s", title, got, want)
		}
	}
}

func TestYearsRequired(t *testing.T) {
	cases := map[string]int{
		"You have 3+ years of experience with Go.":                                    3,
		"Requirements: 5+ years experience. Nice to have: 1 year of Rust experience":  5,
		"2-4 years of professional experience":                                        2,
		"We were founded 10 years ago.":                                               0,
		"No experience needed.":                                                       0,
		"Minimum 7 yrs industry experience":                                           7,
		"- 4+ years of development, including 2+ years of design experience":          4,
		"- 3+ years of professional experience\n- 1+ years of experience with Kafka":  3,
		"4-8 years of experience with a Bachelor's, or 2-6 years with a Master's":     2,
		"Experience: 0-8 years of software engineering, 2-3 years being ideal":        0,
		"- 3+ years of experience, preferably in finance":                             3,
		"Ideally 5+ years of experience":                                              0,
		"Preferred qualifications:\n- 5+ years of experience\n":                       0,
		"Nice to have\n- 5+ years of experience\nRequirements\n- 1+ years experience": 1,
		"2 years of experience instead of a degree":                                   0,
		"You must be at least 18 years of age. No experience needed.":                 0,
		"Our founding team has 15+ years of experience in ecommerce.":                 0,
		"Named a best workplace for 7+ years; an experience like no other":            0,
	}
	for text, want := range cases {
		if got := YearsRequired(text); got != want {
			t.Errorf("YearsRequired(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestLocationMatches(t *testing.T) {
	if !LocationMatches("Bengaluru, Karnataka", false, []string{"India"}) {
		t.Error("Bengaluru should match India")
	}
	if LocationMatches("Berlin, Germany", false, []string{"India"}) {
		t.Error("Berlin should not match India")
	}
	if !LocationMatches("Anywhere", true, []string{"India", "Remote"}) {
		t.Error("remote should match Remote")
	}
	if !LocationMatches("Mars", false, nil) {
		t.Error("no wanted places means anywhere")
	}
}

func TestCheck(t *testing.T) {
	s := config.Search{
		IncludeKeywords:   []string{"engineer", "developer"},
		ExcludeKeywords:   []string{"senior", "staff"},
		Levels:            []string{"intern", "entry"},
		MaxYearsRequired:  2,
		MaxPostingAgeDays: 30,
	}
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -45)
	cases := []struct {
		title, desc string
		posted      *time.Time
		keep        bool
	}{
		{"Software Engineer Intern", "", nil, true},
		{"Senior Software Engineer", "", nil, false},
		{"Senior Software Engineer Intern", "", nil, true}, // excluded word, but it is an internship
		{"Marketing Intern", "", nil, false},               // no keyword
		{"Software Engineer", "", nil, false},              // mid level
		{"New Grad Software Engineer", "Requires 4+ years of experience", nil, false},
		{"New Grad Software Engineer", "", &old, false},
	}
	for _, c := range cases {
		v := Check(s, c.title, "Remote", true, c.desc, c.posted, now)
		if v.Keep != c.keep {
			t.Errorf("Check(%q) keep=%v (%s), want %v", c.title, v.Keep, v.Reason, c.keep)
		}
	}
}

func TestShortKeywordsAreWholeWords(t *testing.T) {
	s := config.Search{IncludeKeywords: []string{"swe", "開発", "full stack"}}
	for title, want := range map[string]bool{
		"Account Executive, Sweden": false, "SWE Intern": true, "New Grad (SWE)": true, "Webアプリ開発エンジニア": true, "Full Stack Engineer": true,
	} {
		if v := Check(s, title, "Remote", true, "", nil, time.Now()); v.Keep != want {
			t.Errorf("%q: keep=%v, want %v", title, v.Keep, want)
		}
	}
}

func TestLocationsWorldwide(t *testing.T) {
	for _, x := range []struct {
		loc, want string
		keep      bool
	}{
		{"Lagos", "Nigeria", true}, {"Göteborg", "Sweden", true}, {"Lahore, Punjab", "Pakistan", true}, {"Warszawa", "Europe", true},
		{"São Paulo", "LATAM", true}, {"EMEA", "Europe", true}, {"Bengaluru, KA", "India", true}, {"Austin, TX", "United States", true},
		{"Remote - US", "USA", true}, {"Niamey, Niger", "Nigeria", false}, {"Berlin", "United Kingdom", false}, {"Bucharest, Romania", "Oman", false},
	} {
		if got := LocationMatches(x.loc, false, []string{x.want}); got != x.keep {
			t.Errorf("%q in %q = %v", x.loc, x.want, got)
		}
	}
}

func TestDeadline(t *testing.T) {
	for in, want := range map[string]string{
		"Application Deadline: December 31, 2026, 23:59 (JST)": "2026-12-31", "*Application Deadline:* *December 31, 2026*": "2026-12-31",
		"応募締切：2027年1月15日": "2027-01-15", "Apply by 5th Feb 2027": "2027-02-05", "Closing date: 2027-03-01": "2027-03-01",
		"Apply by 03/04/2027": "", "You will meet tight deadlines. Founded January 5, 2013": "", "No deadline": "",
	} {
		got := ""
		if d := Deadline(in); d != nil {
			got = d.Format("2006-01-02")
		}
		if got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	old := now.AddDate(0, -10, 0)
	s := config.Search{MaxPostingAgeDays: 45}
	if v := Check(s, "Software Engineer Internship", "Tokyo", false, "Application Deadline: December 31, 2026", &old, now); !v.Keep || v.Until == nil {
		t.Errorf("an old posting that still takes applications was dropped: %+v", v)
	}
	if v := Check(s, "Engineer", "Tokyo", false, "Deadline: December 1, 2026", &now, now); v.Keep {
		t.Error("kept a posting whose deadline has passed")
	}
	if v := Check(s, "Engineer", "Tokyo", false, "", &old, now); v.Keep {
		t.Error("kept an old posting with no deadline")
	}
}

func TestRemoteInACountry(t *testing.T) {
	want := []string{"Pune", "Remote in India"}
	for _, c := range []struct {
		loc    string
		remote bool
		ok     bool
	}{
		{"Pune, India", false, true}, {"Remote, India", true, true}, {"Remote", true, true}, {"Worldwide", true, true},
		{"Mumbai, India", false, false}, {"Remote, United States", true, false}, {"Remote, Europe", true, false}, {"Berlin, Germany", true, false},
	} {
		if got := LocationMatches(c.loc, c.remote, want); got != c.ok {
			t.Errorf("%q remote=%v: %v", c.loc, c.remote, got)
		}
	}
}
