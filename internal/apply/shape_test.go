package apply

import (
	"context"
	"testing"
)

func someone() Profile {
	return Profile{
		FirstName: "Sam", LastName: "Okafor", FullName: "Sam Okafor", Email: "sam@example.com", Phone: "+49 30 000000", City: "Berlin", Country: "Germany",
		LinkedIn: "https://linkedin.com/in/example", GitHub: "https://github.com/example", Website: "https://example.com",
		School: "TU Berlin", Degree: "BSc Computer Science", Graduation: "2027-08", CurrentCompany: "TU Berlin", CurrentTitle: "Student assistant",
		Salary: "Open to discussion", AvailableFrom: "June 2027", HowHeard: "Company website", Relocate: true,
		Authorized: []string{"Germany", "EU"}, NeedsSponsorship: true, JobCountry: "Austin, TX", Resume: "cv.pdf",
		Facts: map[string]string{"over_18": "Yes", "worked_here": "No", "relatives": "No", "referred": "No", "on_site": "Yes",
			"background": "Yes", "truthful": "Yes", "citizenship": "Germany", "education": "Bachelor's", "gpa": "1.7 (German scale)"},
	}
}

// Every line is a question as a real form put it. An empty answer means it is left to the user.
func TestAnswersFitTheQuestion(t *testing.T) {
	yn := []string{"Yes", "No"}
	for _, c := range []struct {
		label, kind string
		options     []string
		want        string
	}{
		// one's own work permit, in the country of the job
		{"Are you authorized to work in the U.S.?", "select", yn, "No"},
		{"Will you now, or in the future, require sponsorship for employment visa status (e.g. H-1B visa status)?", "select", yn, "Yes"},
		{"Do you require a visa to work for the EU?", "select", yn, "No"},
		{"Selecting 'Yes' to the question will result in your application being automatically screened out. Do you need visa sponsorship?", "select", yn, "Yes"},
		{"Do you anticipate needing work authorization (e.g., a visa, sponsorship) at any point in the future to legally work in the United States?", "select", yn, "Yes"},
		{"Does your current right to work in the United States allow you to work indefinitely (i.e., it does not expire)?", "select", yn, ""},
		{"Are you over the age of 18 and legally authorized to work in the United States?", "select", yn, ""},
		{"If under 18, do you have a work permit?", "select", yn, ""},
		{"We can only consider candidates who already have U.S. work authorization. Do you require sponsorship?", "select",
			[]string{"Yes, I have unrestricted U.S. work authorization and do not require sponsorship.", "No, I require current or future employer sponsorship."}, ""},
		{"Are you under 18 years of age?", "select", yn, ""},
		{"Are you 18 years of age or older?", "select", yn, "Yes"},
		// where one lives, and moving
		{"Are you currently located in Bangalore or willing to relocate", "select", yn, "Yes"},
		{"Do you currently live in the UK?", "select", yn, "No"},
		// a fact is given only to the question that asks for it
		{"Name of the University/College you will attend", "text", nil, "TU Berlin"},
		{"Name of your High School", "text", nil, ""},
		{"Name of MBA Program", "text", nil, ""},
		{"What level of school are you entering into?", "text", nil, ""},
		{"What is your expected University graduation date?", "text", nil, "August 2027"},
		{"Why do you want to work at the National Alliance for Public Charter Schools?", "textarea", nil, ""},
		{"Most of our schools are open from 6 a.m. What days and hours are you available for work?", "textarea", nil, ""},
		{"If you were to receive an offer, how much notice would you need to give to your current employer?", "text", nil, ""},
		{"Which company are you currently employed with?", "text", nil, ""},
		{"Please list legal first and last name", "text", nil, "Sam Okafor"},
		{"Secondary Major", "select", []string{"Computer Science", "Physics"}, ""},
		{"Website Password (if applicable)", "text", nil, ""},
		{"Are you a former employee of one of our portfolio companies? If yes, list its name:", "text", nil, ""},
		{"What else should we know about you that is not reflected on your LinkedIn or resume?", "textarea", nil, ""},
		{"Are you open for 24/7 rotational shift (Hybrid) on-site setting?", "select", yn, ""},
		// someone else's details
		{"Name of Referral (If Applicable)", "text", nil, ""},
		{"Employee referral: their e-mail", "text", nil, ""},
		// options in the form's own words
		{"How did you hear about this job?", "select", []string{"University Career Fair", "Acme Careers Page", "LinkedIn"}, "Acme Careers Page"},
		{"When do you expect to graduate?", "select", []string{"2025 & before", "2026", "2027", "2028"}, "2027"},
		{"What is your earliest start date?", "select", []string{"January - April 2027", "May - August 2027"}, "May - August 2027"},
		// files
		{"Resume/CV", "file", nil, "cv.pdf"},
		{"Lebenslauf", "file", nil, "cv.pdf"},
		{"Will you now or in the future require sponsorship for employment? If so, please explain in detail (e.g., OPT with STEM extension).", "textarea", nil, ""},
		{"Mention your location. Are you open for Hybrid/Remote setup?", "text", nil, ""},
		{"If you selected referral or other, please write in who referred you or how you heard about us.", "text", nil, ""},
		{"Attach", "file", nil, "cv.pdf"},
		{"Please upload your transcript", "file", nil, ""},
		{"Please attach a descriptive budget for your proposal.", "file", nil, ""},
		{"Lettre de motivation", "file", nil, ""},
	} {
		page := Page{Fields: []Field{{ID: "q", Kind: c.kind, Label: c.label, Required: true, Options: c.options}}}
		a := Plan(context.Background(), page, someone())[0]
		if a.Answer != c.want {
			t.Errorf("%q\n got %q (%s)\nwant %q", c.label, a.Answer, a.Source, c.want)
		}
		if c.want == "" && a.Need == "" {
			t.Errorf("%q is left open without telling the user why", c.label)
		}
	}
}

func TestAppliedBeforeUsesTheRecord(t *testing.T) {
	p := someone()
	p.Facts["applied_before"] = "No"
	page := Page{Fields: []Field{{ID: "q", Kind: "select", Label: "Have you previously applied to Acme?", Required: true, Options: []string{"Yes", "No"}}}}
	if a := Plan(context.Background(), page, p)[0]; a.Answer != "No" {
		t.Errorf("never applied: %q", a.Answer)
	}
	p.AppliedHere = true
	if a := Plan(context.Background(), page, p)[0]; a.Answer != "" || a.Need == "" {
		t.Errorf("touchgrass knows of an application, so it must not say %q", a.Answer)
	}
}

func TestCitizenOfOneEUCountryMayWorkInAnother(t *testing.T) {
	p := someone()
	p.Authorized, p.JobCountry = nil, "Barcelona, Spain" // the profile says: citizen of Germany
	page := Page{Fields: []Field{{ID: "q", Kind: "select", Label: "Are you legally authorized to work in the country where this position is located?", Required: true, Options: []string{"Yes", "No"}}}}
	if a := Plan(context.Background(), page, p)[0]; a.Answer != "Yes" {
		t.Errorf("got %q", a.Answer)
	}
}
