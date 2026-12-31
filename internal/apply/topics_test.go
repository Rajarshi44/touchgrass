package apply

import (
	"context"
	"testing"
)

// Wordings from application forms companies publish.
func TestTopicsInTheWordsFormsUse(t *testing.T) {
	for label, want := range map[string]string{
		"Are you 18 years of age or older?*":                                                                                         "over_18",
		"Are you over 18 years of age?":                                                                                              "over_18",
		"Are you currently subject to a non-compete agreement from a previous employer?":                                             "non_compete",
		"Are you able to work onsite 5 days per week as required for this role?":                                                     "on_site",
		"Are you comfortable with our hybrid work arrangement, which requires working from the office three days a week? (Required)": "on_site",
		"This is an onsite position. Are you currently located in San Diego?":                                                        "",
		"Are you willing to work in a contractor (independent contractor) basis for this role?":                                      "",
		"Have you ever worked for Clear Street as a full-time or part-time employee, as an intern?":                                  "worked_here",
		"Are you currently employed by a client, partner, or competitor of Addepar?":                                                 "",
		"Do you have any relatives employed by Bandwidth?":                                                                           "relatives",
		"Do you currently hold an active security clearance?":                                                                        "clearance",
		"If you have held a U.S. security clearance in the past, what clearance level have you held?":                                "",
		"Were you referred by a BETA Team Member?":                                                                                   "referred",
		"I would like to receive updates from a recruiter about this job via SMS.":                                                   "sms",
		"What is your highest level of education?":                                                                                   "education",
		"Most Recent Employer":  "employer",
		"Are you a US Citizen?": "citizenship",
		"During this application process I agree to use only my own words. I understand that plagiarism, the use of AI or other generated content will disqualify my application.": "",
		"Do you have experience shipping AI products?": "",
		"Why do you want to work here?":                "",
	} {
		if got := TopicOf(label); got != want {
			t.Errorf("%q: got %q, want %q", label, got, want)
		}
	}
}

func TestStandardAnswersAreTheUsersOwn(t *testing.T) {
	yesno := []string{"Yes", "No"}
	fields := []Field{
		{ID: "age", Kind: "select", Label: "Are you at least 18 years old?", Required: true, Options: yesno},
		{ID: "us", Kind: "select", Label: "Are you a U.S. Citizen?", Required: true, Options: yesno},
		{ID: "site", Kind: "radio", Label: "Are you able to work from our Seattle office 4x/week?", Required: true, Options: yesno},
		{ID: "had", Kind: "select", Label: "Have you previously been employed at Affirm for any length of time?", Required: true,
			Options: []string{"I have not previously been employed at Affirm", "I have been employed at Affirm as an employee", "I have been employed at Affirm as an intern"}},
		{ID: "edu", Kind: "select", Label: "Highest level of education achieved?", Required: true, Options: []string{"GED", "High School Diploma", "Bachelor's", "Master's"}},
		{ID: "live", Kind: "select", Label: "Do you currently live in Spain?", Required: true, Options: yesno},
		{ID: "home", Kind: "select", Label: "Are you based in India?", Required: true, Options: yesno},
		{ID: "city", Kind: "select", Label: "Are you currently located in Mumbai?", Required: true, Options: yesno},
		{ID: "pledge", Kind: "checkbox", Label: "I agree to use only my own words and that the use of AI will disqualify my application", Required: true},
		{ID: "share", Kind: "select", Label: "I consent to share your data with third-party providers (privacy)", Required: true, Options: yesno},
		{ID: "ack", Kind: "select", Label: "Job Applicant Data Privacy Notice", Required: true, Options: []string{"Acknowledge"}},
		{ID: "legal", Kind: "select", Label: "Are you authorized to lawfully work in the country where this role is located?", Required: true, Options: yesno},
		{ID: "where", Kind: "select", Label: "In which country/region are you currently based?", Required: true, Options: []string{"Iceland", "India", "Indonesia"}},
	}
	run := func(p Profile) map[string]Answer {
		out := map[string]Answer{}
		p.Ask = func(_ context.Context, qs []Question) (map[string]Draft, error) {
			for _, q := range qs {
				if q.ID != "city" { // where the user lives is in their settings, so that one may be drafted
					t.Errorf("an AI must not be asked: %s", q.Label)
				}
			}
			return nil, nil
		}
		for _, a := range Plan(context.Background(), Page{Fields: fields}, p) {
			out[a.ID] = a
		}
		return out
	}
	p := testProfile()
	p.JobCountry, p.AcceptNotices = "Austin, TX", true
	got := run(p) // nothing told yet: nothing about the person is assumed
	for _, id := range []string{"age", "us", "site", "had", "edu", "pledge", "share"} {
		if got[id].Answer != "" || got[id].Need == "" {
			t.Errorf("%s must go to the user: %+v", id, got[id])
		}
	}
	p.Facts = map[string]string{"over_18": "Yes", "citizenship": "India", "on_site": "Yes", "worked_here": "No", "education": "Bachelor's"}
	got = run(p)
	for id, want := range map[string]string{"age": "Yes", "us": "No", "site": "Yes", "had": "I have not previously been employed at Affirm", "edu": "Bachelor's",
		"live": "No", "home": "Yes", "city": "", "pledge": "", "share": "", "ack": "Acknowledge", "legal": "No", "where": "India"} {
		if got[id].Answer != want {
			t.Errorf("%s: %q, want %q (%s)", id, got[id].Answer, want, got[id].Need)
		}
	}
	p.WorkedHere = true
	if a := run(p)["had"]; a.Answer != "" || a.Need == "" {
		t.Errorf("the CV names the company: %+v", a)
	}
}
