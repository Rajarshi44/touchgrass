package eligible

import (
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/lang"
)

const body = "\nYou will build pipelines with Python, SQL, Airflow, dbt and BigQuery for our payments team. You work with analysts and product people.\n"

func said(t *testing.T, place, text string) map[string]Finding {
	t.Helper()
	out := map[string]Finding{}
	c := config.Candidate{Location: "Lisbon, Portugal", YearsExperience: 4, NeedsSponsorship: true}
	for _, f := range Check(c, config.Apply{AuthorizedCountries: []string{"European Union"}}, Job{Title: "Data Engineer", Location: place, Description: text,
		CV: "Languages: Portuguese (native), English (C1)"}, time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)) {
		out[f.Rule] = f
	}
	return out
}

func TestWhatPostingsSay(t *testing.T) {
	const us, pt, de = "Austin, Texas, United States", "Lisbon, Portugal", "Berlin, Germany"
	for _, c := range []struct{ place, text, rule string }{
		{us, "We are unable to provide immigration support now or in the future.", "sponsorship"},
		{us, "Candidates requiring H-1B, OPT or any employer-supported work authorization will not be considered.", "sponsorship"},
		{"Tokyo, Japan", "データ基盤の開発をお任せします。\n・就労ビザのサポートはありません", "sponsorship"},
		{pt, "Ten or more years of professional data engineering experience is required.", "years"},
		{pt, "Mais de 10 anos de experiência em engenharia de dados.", "years"},
		{"Kiel, Germany", "Wir suchen einen Dateningenieur mit mindestens 8 Jahren Berufserfahrung in Python.", "years"},
		{"Tokyo, Japan", "・データエンジニアとしての実務経験8年以上", "years"},
		{"Utrecht, Netherlands", "Je beheerst de Nederlandse taal in woord en geschrift.", "language"},
		{de, "You must be able to hold client meetings in German.", "language"},
		{de, "English is a plus, fluent German is mandatory.", "language"},
		{"Barcelona, Spain", "Catalan (C1) and Spanish (native) are required.", "language"},
		{"Brussels, Belgium", "Trilingual: NL/FR/EN required.", "language"},
		{pt, "Applications close on 30 November 2026.", "closed"},
		{pt, "Candidaturas até 15/11/2026.", "closed"},
		{pt, "Bewerbungsfrist: 01.12.2026", "closed"},
		{pt, "Bewerbungsschluss: 15. November 2026.", "closed"},
		{pt, "Fecha límite: 3 de diciembre de 2026", "closed"},
		{pt, "応募締切:2026年11月30日", "closed"},
		{pt, "This job posting expired 12/01/2026. The position has been filled.", "closed"},
		{pt, "This is a six-month curricular internship for students. You must be enrolled in a university course.", "enrolled"},
		{pt, "This is a volunteer position for the first 12 months.", "unpaid"},
		{pt, "Compensation is equity only.", "unpaid"},
		{pt, "Selected candidates pay a refundable EUR 150 onboarding deposit.", "fraud"},
		{pt, "Interviews are over Telegram only.", "fraud"},
		{pt, "You will pay a refundable training kit deposit of Rs 9,500 before the joining date by UPI to our HR manager.", "fraud"},
		{pt, "A refundable deposit of Rs 5,000 is payable by the intern.", "fraud"},
	} {
		if _, ok := said(t, c.place, body+c.text)[c.rule]; !ok {
			t.Errorf("missed %s: %s", c.rule, c.text)
		}
	}
	for _, c := range []struct{ place, text, not string }{
		{"London, United Kingdom", "We do not sponsor sports teams, but we do sponsor Skilled Worker visas for this role.", "sponsorship"},
		{us, "You do not need a visa to interview with us.", "sponsorship"},
		{pt, "You will join engineers who bring 10+ years of experience each. We look for 2+ years of experience from you.", "years"},
		{pt, "We have been in business for 10+ years.\nMinimum of three years in a data role.", "years"},
		{pt, "Unser Team: wir haben 20 Jahre Erfahrung.", "years"},
		{de, "German is a plus. You will talk with customers in Germany.", "language"},
		{pt, "Fluent English and Portuguese are required.", "language"},
		{pt, "We work with companies in Spain and France.", "language"},
		{pt, "Applications close on 30 January 2027.", "closed"},
		{pt, "Apply by 03/04/2026.", "closed"}, // March or April: unknown
		{pt, "We review applications until the position has been filled.", "closed"},
		{pt, "You will meet tight deadlines. Founded January 5, 2013", "closed"},
		{pt, "Unpaid leave of up to a month.", "unpaid"},
		{pt, "There is no pay gap here.", "unpaid"},
		{pt, "We never ask candidates to pay a fee.", "fraud"},
		{pt, "We pay your visa processing fees and a deposit for your first flat.", "fraud"},
		{pt, "You will build systems that send payments and calculate fees.", "fraud"},
		{pt, "You will process security deposits for hotels.", "fraud"},
	} {
		if f, ok := said(t, c.place, body+c.text)[c.not]; ok {
			t.Errorf("wrong %s: %s (%s)", c.not, c.text, f.Why)
		}
	}
}

func TestWrittenIn(t *testing.T) {
	for want, text := range map[string]string{
		"English":    strings.Repeat("You will build the pipelines that our payments team needs, and you work with analysts. ", 3),
		"German":     strings.Repeat("Wir suchen dich für unser Team und du arbeitest mit Python und Airflow an der Plattform. ", 3),
		"Dutch":      strings.Repeat("Je werkt met het team aan de data van onze klanten en je bent goed in Python. ", 3),
		"Spanish":    strings.Repeat("Buscamos una persona con experiencia en Python para el equipo de datos de la empresa. ", 3),
		"Portuguese": strings.Repeat("Procuramos uma pessoa com experiência em Python para a equipa de dados da empresa. ", 3),
		"French":     strings.Repeat("Nous cherchons une personne avec de l'expérience en Python pour notre équipe dans la data. ", 3),
		"Japanese":   strings.Repeat("Python、SQLを使ったデータ基盤の開発をお任せします。", 4),
		"":           "Python, SQL, Airflow",
	} {
		if got := lang.Of(text); got != want {
			t.Errorf("%q: %q, want %q", text[:20], got, want)
		}
	}
	if _, ok := said(t, "Berlin, Germany", strings.Repeat("Wir suchen dich für unser Team und du arbeitest mit Python und Airflow an der Plattform. ", 4))["language"]; !ok {
		t.Error("a posting written in German gives no hint")
	}
}

// Sentences from real postings that a first version of these checks read the wrong way round.
func TestPostingChecksLeaveHonestSentencesAlone(t *testing.T) {
	for _, text := range []string{
		"We will never conduct text-only interviews (Teams, SMS, WhatsApp, Telegram, etc.).",
		"If you are asked to pay any fees during our hiring process, please report this immediately to your recruiter.",
		"Training time is unpaid.",
		"The assessment is unpaid, and candidates have one attempt.",
		"However, you are free to provide these documents on a voluntary basis.",
	} {
		if fs := aboutPosting(Job{Title: "Engineer", Description: text}, time.Now()); len(fs) > 0 {
			t.Errorf("%q: %+v", text, fs)
		}
	}
	for text, why := range map[string]string{
		"Stipend: First 2 months unpaid, remaining 4 months paid.": "part of this work",
		"Internship Type: Unpaid, Project-Based Internship":        "this work is not paid",
		"The interview takes place on Telegram.":                   "chat app",
	} {
		fs := aboutPosting(Job{Title: "Engineer", Description: text}, time.Now())
		if len(fs) != 1 || !strings.Contains(fs[0].Why, why) {
			t.Errorf("%q: %+v", text, fs)
		}
	}
}
