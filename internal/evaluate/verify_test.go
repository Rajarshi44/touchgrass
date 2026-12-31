package evaluate

import (
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestVerifyHoldsTheAnswerAgainstBothTexts(t *testing.T) {
	cv := "Asha Rao. Built 12 REST APIs in Go. TypeScript, React, SQL, Docker, Git."
	j := store.Job{Title: "Backend Intern", Description: "You write Go, SQL, React, Docker and Git. You must be a citizen of Canada. No other rules."}
	five := map[string]Judgment{"skills": {Score: 5}, "role_fit": {Score: 5}, "level": {Score: 5}, "pay": {Score: 3}, "logistics": {Score: 5}, "growth": {Score: 5}, "posting": {Score: 5}}
	r := Result{Scores: five,
		Blockers:  []string{`You need a PhD. The posting says: "a PhD is required"`, `Citizens only. The posting says: "You must be a citizen of Canada."`, "Too junior"},
		Strengths: []string{"12 REST APIs in Go", "Kubernetes in production", "Served 9 million users"},
		Gaps:      []Gap{{Gap: "No Docker"}, {Gap: "Kafka"}, {Gap: "5+ years of Go"}}}
	r.Pay.Stated = "CAD 30 an hour"
	got, notes, doubt := Verify(r, cv, j, Known{})
	if len(got.Blockers) != 1 || !strings.Contains(got.Blockers[0], "Canada") || !doubt {
		t.Errorf("blockers: %q, doubt %v", got.Blockers, doubt)
	}
	if len(got.Strengths) != 1 {
		t.Errorf("strengths: %q", got.Strengths)
	}
	var gaps []string
	for _, g := range got.Gaps {
		gaps = append(gaps, g.Gap)
	}
	if s := strings.Join(gaps, "|"); strings.Contains(s, "No Docker") || !strings.Contains(s, "Kafka") || !strings.Contains(s, "5+ years") || !strings.Contains(s, "PhD") {
		t.Errorf("gaps: %s", s)
	}
	if got.Pay.Stated != "" || got.Pay.Estimate == "" {
		t.Errorf("pay: %+v", got.Pay)
	}
	if len(notes) < 5 {
		t.Errorf("notes: %q", notes)
	}

	// An answer both texts support stays as it is.
	r = Result{Scores: five, Strengths: []string{"12 REST APIs in Go"}, Gaps: []Gap{{Gap: "Kafka"}}}
	r.Visa.Sponsorship = "no"
	if got, notes, doubt = Verify(r, cv, j, Known{}); doubt || len(notes) != 0 || got.Visa.Sponsorship != "no" {
		t.Errorf("a right answer was changed: %q %v", notes, doubt)
	}
	// Visa help nobody wrote about, and a skills score that cannot be.
	j.Description = "You write Scala, Kafka, Spark, Hadoop and Terraform."
	r.Visa.Sponsorship = "yes"
	if got, _, doubt = Verify(r, cv, j, Known{}); got.Visa.Sponsorship != "unknown" || !doubt {
		t.Errorf("visa %q, doubt %v", got.Visa.Sponsorship, doubt)
	}
}

// Strengths written in English about a CV in another language share no words with it.
func TestVerifyOtherLanguages(t *testing.T) {
	cv := "# Lena Vogt\n\n## Berufserfahrung\n\n### Pflegefachfrau, Klinikum Musterstadt\n2019 - heute\n\n- Betreuung von acht Patienten auf der Intensivstation\n- Einarbeitung neuer Kolleginnen und Kollegen\n\n## Ausbildung\n\n- Ausbildung zur Pflegefachfrau, 2016 - 2019\n"
	r := Result{Strengths: []string{"Solid background in intensive care", "Trains new colleagues", "Completed nursing training"}}
	got, notes, doubt := Verify(r, cv, store.Job{Title: "Nurse", Description: "We are looking for a nurse for our ward."}, Known{})
	if len(got.Strengths) != 3 || doubt {
		t.Errorf("%q, doubt %v, %q", got.Strengths, doubt, notes)
	}
}

func TestSaid(t *testing.T) {
	text := "Applicants must\n graduate between  Apr 2027 and Mar 2028 — no exceptions."
	for q, want := range map[string]bool{"must graduate between Apr 2027 and Mar 2028": true, "Applicants must … no exceptions": true, "must graduate in 2026": false, "…": false} {
		if Said(text, q) != want {
			t.Errorf("%q: want %v", q, want)
		}
	}
}
