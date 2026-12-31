package eligible

import (
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
)

func rules(fs []Finding) map[string]bool {
	m := map[string]bool{}
	for _, f := range fs {
		m[f.Rule] = f.Block
	}
	return m
}

func TestQuoteIsTheWholeSentence(t *testing.T) {
	text := "We build rockets. Due to export rules, candidates must be a U.S. citizen or national, or a U.S. permanent resident. Apply now."
	if got, want := sentence(text, citizenRe), "Due to export rules, candidates must be a U.S. citizen or national, or a U.S. permanent resident."; got != want {
		t.Errorf("got %q", got)
	}
	if got := sentence("Perks • U.S. citizenship is required • Lunch", citizenRe); got != "U.S. citizenship is required •" && got != "U.S. citizenship is required" {
		t.Errorf("got %q", got)
	}
}

func TestCheck(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	c := config.Candidate{Location: "Kolkata, India", NeedsSponsorship: true, GraduationDate: "2027-06", YearsExperience: 1}
	ap := config.Apply{}

	cases := []struct {
		name string
		j    Job
		want map[string]bool // rule -> block
	}{
		{"no sponsorship abroad", Job{Title: "Software Engineer", Location: "Berlin, Germany", Level: "entry",
			Description: "Build APIs. We are unable to offer visa sponsorship for this role."}, map[string]bool{"sponsorship": true}},
		{"no sponsorship, said at length", Job{Title: "Software Engineer", Location: "Austin, United States", Level: "entry",
			Description: "You must be authorized to work in the US without current or future visa sponsorship."}, map[string]bool{"sponsorship": true}},
		{"same words at home are fine", Job{Title: "Software Engineer", Location: "Bengaluru, India", Level: "entry",
			Description: "We do not sponsor visas."}, map[string]bool{}},
		{"sponsorship offered", Job{Title: "Engineer", Location: "London, United Kingdom", Level: "entry",
			Description: "Visa sponsorship is available for the right candidate."}, map[string]bool{}},
		{"citizens only", Job{Title: "Engineer", Location: "Austin, United States", Level: "entry",
			Description: "Due to federal contracts, US citizenship is required."}, map[string]bool{"citizenship": true}},
		{"wrong class year", Job{Title: "Software Engineer Intern", Location: "Remote", Remote: true, Level: "intern",
			Description: "Open to students graduating between December 2025 and June 2026."}, map[string]bool{"graduation": true}},
		{"right class year", Job{Title: "Software Engineer Intern", Location: "Remote", Remote: true, Level: "intern",
			Description: "Open to the class of 2027. You must be currently enrolled."}, map[string]bool{}},
		{"graduating by a later date", Job{Title: "Software Engineer Intern", Location: "Remote", Remote: true, Level: "intern",
			Description: "Graduating Spring 2028 or earlier with a Bachelor's degree."}, map[string]bool{}},
		{"graduating after", Job{Title: "Junior Engineer", Location: "Remote", Remote: true, Level: "entry",
			Description: "Graduating December 2028 and beyond."}, map[string]bool{"graduation": true}},
		{"a year they would like", Job{Title: "Software Engineer Intern", Location: "Remote", Remote: true, Level: "intern",
			Description: "Graduation date of April 2029 preferred."}, map[string]bool{"graduation": false}},
		{"far too senior", Job{Title: "Engineer", Location: "Pune, India", Level: "mid",
			Description: "5+ years of professional experience with Go."}, map[string]bool{"years": true}},
		{"a stretch, not a block", Job{Title: "Engineer", Location: "Pune, India", Level: "mid",
			Description: "3+ years of experience building web apps."}, map[string]bool{"years": false}},
		{"nothing stated", Job{Title: "Engineer", Location: "Pune, India", Level: "entry", Description: "Build things."}, map[string]bool{}},
	}
	for _, tc := range cases {
		got := Check(c, ap, tc.j, now)
		gm := rules(got)
		if len(gm) != len(tc.want) {
			t.Errorf("%s: got %+v, want rules %v", tc.name, got, tc.want)
			continue
		}
		for r, b := range tc.want {
			if gb, ok := gm[r]; !ok || gb != b {
				t.Errorf("%s: rule %s block=%v, got %+v", tc.name, r, b, got)
			}
		}
		for _, f := range got {
			if f.Quote == "" || f.Why == "" {
				t.Errorf("%s: a finding needs its reason and the posting's words: %+v", tc.name, f)
			}
		}
	}

	grad := config.Candidate{Location: "Kolkata, India", GraduationDate: "2025-06"}
	fs := Check(grad, ap, Job{Title: "Intern", Level: "intern", Location: "Kolkata, India",
		Description: "You must be currently enrolled in a degree programme."}, now)
	if b, ok := rules(fs)["enrolled"]; !ok || !b {
		t.Errorf("a graduate is not a current student: %+v", fs)
	}
	if !Blocked(fs) {
		t.Error("Blocked")
	}
}

func TestCampusOnly(t *testing.T) {
	for _, c := range []struct {
		title, school string
		found, block  bool
	}{
		{"IIT Delhi - Software Engineering Intern, 2027", "City College Pune", true, true},
		{"IIT Delhi - Software Engineering Intern, 2027", "Indian Institute of Technology, Delhi", false, false},
		{"Software Development Intern - Waterloo University - Web Core", "University of Waterloo", false, false},
		{"Entry Level Engineer - University of Dayton", "", true, false},
		{"College Intern - AI Engineering", "City College Pune", false, false},
		{"Software Engineer - New College Grad 2027", "City College Pune", false, false},
		{"Software Engineer - University Graduate 2027", "City College Pune", false, false},
	} {
		block, found := rules(Check(config.Candidate{}, config.Apply{School: c.school}, Job{Title: c.title, Level: "intern", Remote: true}, time.Now()))["campus"]
		if found != c.found || block != c.block {
			t.Errorf("%q for %q: found %v block %v", c.title, c.school, found, block)
		}
	}
}

// In Japan the class of 2028 ("28卒") graduates from April 2027 to March 2028.
func TestJapaneseClassYears(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		grad, title, desc string
		blocked           bool
	}{
		{"2027-08", "28卒 Software Engineer Internship", "Class of 2028.", false},
		{"2028-03", "28卒 Software Engineer Internship", "Class of 2028.", false},
		{"2027-03", "28卒 Software Engineer Internship", "", true},
		{"2028-06", "28卒 Software Engineer Internship", "", true},
		{"2027-03", "Engineer Intern", "2025-2027年卒", false},
		{"2027-08", "Engineer Intern", "2025-2027年卒", true}, // the class of 2028
		{"2028-08", "Engineer Intern", "2025-2027年卒", true},
		{"2027-08", "Engineer Intern", "For the class of 2028.", false},
	} {
		fs := Check(config.Candidate{GraduationDate: c.grad}, config.Apply{}, Job{Title: c.title, Description: c.desc, Location: "Tokyo, Japan", Level: "intern"}, now)
		if Blocked(fs) != c.blocked {
			t.Errorf("%s for %q %q: %v", c.grad, c.title, c.desc, fs)
		}
	}
}
