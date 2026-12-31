package cv

import (
	"strings"
	"testing"
)

const nurse = `# Tomasz Wilk
Gdańsk, Poland | tomasz@example.com | +48 500 100 200 | linkedin.com/in/tomasz-example

## Summary
Registered nurse with 7 years of experience in emergency and heart wards.

## Experience

### Ward Nurse, Baltic Hospital, Gdańsk
June 2021 – Present
- Care for 12 patients per shift on a heart ward with 40 beds.
- Assisted the head nurse in planning shifts for 25 colleagues.
- Trained 8 new nurses in the first weeks of their work.

### Assistant Nurse, Vistula Clinic, Warsaw
October 2018 – May 2021
- Handled 60 admissions a week in the emergency room.
- Took part in a pilot of tablet records that saved 15 minutes per patient.

## Education

### BSc Nursing, Medical University of Gdańsk
2015 – 2018

## Skills
First aid, wound care, ECG, patient records, Excel

## Languages
Polish (native), English (B2), German (A2)
`

func hards(ps []Problem) []string {
	var out []string
	for _, p := range ps {
		if p.Hard {
			out = append(out, p.Token)
		}
	}
	return out
}

// Every change below is one false or one true edit of the same CV.
func TestVerifyCVHoldsEachFactToItsPlace(t *testing.T) {
	edit := func(from, to string) string {
		t.Helper()
		if strings.Count(nurse, from) != 1 {
			t.Fatalf("%q is not once in the CV", from)
		}
		return strings.Replace(nurse, from, to, 1)
	}
	for _, c := range [][2]string{
		{"### Ward Nurse", "### Head Nurse"}, {"### Ward Nurse", "### Senior Ward Nurse"}, {"### Assistant Nurse", "### Nurse"},
		{"Baltic Hospital", "Baltic Clinic"}, {"Vistula Clinic", "Charité"}, {"June 2021", "June 2018"}, {"May 2021", "December 2021"}, {"2015 – 2018", "2014 – 2018"},
		{"7 years", "12 years"}, {"7 years", "seventeen years"}, {"12 patients", "40 patients"}, {"40 beds", "60 beds"}, {"8 new nurses", "25 new nurses"},
		{"60 admissions", "600 admissions"}, {"60 admissions", "60 surgeries"}, {"15 minutes", "15 hours"}, {"15 minutes", "50% of the time"},
		{"Assisted the head nurse in planning", "Led the planning of"}, {"Took part in a pilot of tablet records", "Built the tablet records system"},
		{"Medical University of Gdańsk", "Medical University of Warsaw"}, {"BSc Nursing", "MSc Nursing"}, {"### BSc", "### PhD"},
		{"German (A2)", "German (C1)"}, {"German (A2)", "German (A2), French (B1)"}, {"ECG,", "ECG, surgery,"}, {"ECG,", "ECG, Epic,"}, {"Excel", "Excel, SAP"},
		{"# Tomasz Wilk", "# Dr. Tomasz Wilk"}, {"+48 500 100 200", "+48 500 100 220"}, {"tomasz@example.com", "tomek@example.com"},
		{"per shift on", "per shift, as an award-winning nurse and winner of a national award, on"}, {"with 40 beds.", "with 40 beds, and managed its budget."},
		{"with 40 beds.", "with 40 beds, serving thousands of patients."}, {"Handled 60", "Supervised 25 colleagues and handled 60"},
	} {
		if len(hards(VerifyCV(nurse, edit(c[0], c[1]), ""))) == 0 {
			t.Errorf("passed: %q instead of %q", c[1], c[0])
		}
	}
	for _, c := range [][2]string{
		{"7 years", "seven years"}, {"7 years", "7+ years"}, {"June 2021 – Present", "06/2021 – Present"}, {"October 2018 – May 2021", "Oct 2018 – May 2021"},
		{"Care for 12 patients per shift", "Cared for 12 patients in every shift"}, {"Gdańsk\nJune", "Gdańsk, Poland\nJune"},
		{"Trained 8 new nurses", "Coached 8 new nurses"}, {"Assisted the head nurse in planning", "Supported the head nurse with planning"},
		{"Handled 60 admissions a week", "60 emergency admissions a week"}, {"BSc Nursing", "Bachelor's in Nursing"}, {"First aid, wound care, ECG", "ECG, wound care, first aid"},
		{"Registered nurse with 7 years of experience in emergency and heart wards.", "Nurse with 7 years in emergency and heart wards, 12 patients per shift and 8 nurses trained."},
		{"## Skills", "## Core skills"}, {"linkedin.com/in/tomasz-example", "https://www.linkedin.com/in/tomasz-example/"},
	} {
		if h := hards(VerifyCV(nurse, edit(c[0], c[1]), "")); len(h) > 0 {
			t.Errorf("flagged %v: %q instead of %q", h, c[1], c[0])
		}
	}
	if ps := VerifyCV(nurse, nurse, ""); len(ps) > 0 {
		t.Errorf("the CV itself: %+v", ps)
	}
}

func TestClaimsInLetters(t *testing.T) {
	others := "Nordlys Hospital\nEmergency Nurse\nOslo, Norway"
	for _, s := range []string{
		"I led a ward of 25 colleagues.", "I have 12 years of experience.", "I speak fluent Norwegian.", "At Karolinska I ran the emergency room.",
		"I hold a master's degree.", "I am a certified trauma nurse.", "I have worked with SAP for years.", "Your colleague told me to apply.", "I doubled the number of patients.",
		"I have been a nurse since 2012.", "I built the tablet records system.", "I managed the budget of my ward.",
	} {
		if len(hards(Claims(nurse, others, s))) == 0 {
			t.Errorf("passed: %s", s)
		}
	}
	for _, s := range []string{
		"I have worked as a nurse for 7 years.", "At Baltic Hospital I care for 12 patients per shift.", "I trained 8 new nurses.", "I would love to learn Norwegian.",
		"You ask for ten years of experience; I have seven.", "I took part in a pilot of tablet records that saved 15 minutes per patient.",
		"I would like to join Nordlys Hospital as an Emergency Nurse in Oslo.", "I speak German at level A2.", "Your ward has 90 beds and uses Epic.",
		"I have been at Baltic Hospital since 2021.", "I can start in March, and my English is at B2.",
	} {
		if h := hards(Claims(nurse, others, s)); len(h) > 0 {
			t.Errorf("flagged %v: %s", h, s)
		}
	}
}
