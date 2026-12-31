package filter

import (
	"testing"
	"time"
)

// Sentences the first reader got wrong.
func TestYearsAsPeopleWriteThem(t *testing.T) {
	for text, want := range map[string]int{
		"2–3 lata doświadczenia w analizie danych":                                     2,
		"Co najmniej 3 lata doświadczenia":                                             3,
		"Minimum rok doświadczenia na podobnym stanowisku":                             1,
		"Co najmniej dwa lata doświadczenia":                                           2,
		"*3+ years* of experience with SQL":                                            3,
		"4–6 years of experience in finance, with at least 2 years in planning":        4,
		"combined with *3+ years of professional experience in Business Intelligence*": 3,
		"4+ experience in a performance role":                                          4,
		"Our team has a combined 30 years of experience":                               0,
		"Mindestens drei Jahre Berufserfahrung":                                        3,
		"Au moins deux ans d'expérience":                                               2,
		"3 years of experience, or 5 years without a degree":                           3,
	} {
		if got := YearsRequired(text); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}

func TestOfficeToo(t *testing.T) {
	for text, want := range map[string]bool{
		"Work Location: In person": true, "Hybrid @ Porto": true, "You work in the office two days a week.": true,
		"This is a field based role.": true, "#LI-Hybrid": true, "Praca hybrydowa": true,
		"We are a remote-first company.": false, "This role is fully remote.": false, "Work from anywhere in Europe.": false,
		"You will design hybrid cloud systems.": false, "Fully remote. You may visit the office two days a week.": false,
	} {
		if got := OfficeToo("Analyst", text); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}

func TestDeadlinesInPolish(t *testing.T) {
	for text, want := range map[string]string{
		"Aplikacje przyjmujemy do 15 stycznia 2027.": "2027-01-15",
		"Termin składania aplikacji: 28 lutego 2027": "2027-02-28",
		"Oferta ważna do 31.01.2027":                 "2027-01-31",
	} {
		if d := Deadline(text); d == nil || d.Format("2006-01-02") != want {
			t.Errorf("%q: %v", text, d)
		}
	}
	if d := Deadline("The project deadline is 15 January 2027 and you will help us meet it."); d != nil {
		t.Errorf("a project's deadline closes no job: %v", d)
	}
	if d := Date("by 10 January 2027"); d == nil || !d.Equal(time.Date(2027, 1, 10, 0, 0, 0, 0, d.Location())) {
		t.Error(d)
	}
}
