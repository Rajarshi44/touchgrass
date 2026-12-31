package cv

import (
	"strings"
	"testing"
)

const analyst = `# Hanna Zielonka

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

### Data Intern, Urzad Statystyczny, Gdansk
June 2022 - August 2022

- Checked survey data in Excel and R.

## Education

### Bachelor of Economics, University of Gdansk
2019 - 2022

Thesis on household spending, grade 4.5 out of 5.

## Skills

SQL, PostgreSQL, BigQuery, Power BI, Excel, Python, pandas, basic R, Git

## Languages

Polish (native), English (C1), German (A2, basic)

## Certificates

Microsoft Certified: Power BI Data Analyst Associate (2024)
`

const (
	inPolish = "Szanowni Państwo,\n\npracuję jako analityczka danych w Bielik Logistics w Warszawie. Zbudowałam 14 raportów w Power BI, z których korzysta około 60 osób.\n\n%\n\nChętnie opowiem więcej.\n\nHanna Zielonka"
	inGerman = "Sehr geehrte Damen und Herren,\n\nich arbeite als Datenanalystin bei Bielik Logistics in Warschau und habe 14 Berichte in Power BI für die Kollegen gebaut, die von etwa 60 Personen genutzt werden.\n\n%\n\nIch freue mich auf ein Gespräch mit Ihnen.\n\nHanna Zielonka"
	inFrench = "Madame, Monsieur,\n\nje travaille comme analyste de données chez Bielik Logistics à Varsovie, et j'ai construit 14 rapports dans Power BI pour les équipes, avec environ 60 personnes qui les utilisent.\n\n%\n\nJe serais heureuse de vous en parler.\n\nHanna Zielonka"
	inSpanis = "Estimado equipo:\n\ntrabajo como analista de datos en Bielik Logistics en Varsovia y he construido 14 informes en Power BI para las operaciones, que usan unas 60 personas.\n\n%\n\nMe gustaría hablar con ustedes.\n\nHanna Zielonka"
)

// What a letter or a CV may say, and what it may not, one change at a time.
func TestLevelsPlacesAndCauses(t *testing.T) {
	const others = "Euroclear\nSustainability Data Analyst\nWarsaw, Poland"
	in := func(frame, s string) string { return strings.Replace(frame, "%", s, 1) }
	mid := func(s string) string {
		if p := strings.Split(s, "\n\n"); len(p) > 3 {
			return p[2]
		}
		return s
	}
	for _, s := range []string{
		"I speak fluent German and native Polish.", "My German is at C1 level.", "I work in German with clients every week.", "I am an expert in R.", "I have advanced R skills.",
		"My thesis on household spending was published in a journal.", "I presented the results to the board every month.", "The whole company relied on my reports for every decision.",
		"At Sklep Morski I tracked late deliveries and the late rate fell from 11% to 8%.", "I cut manual work by 6 hours a day.", "I was solely responsible for choosing the new BI tool at Sklep Morski.",
		"I hold a master's degree in economics.", "I mentored two junior analysts in SQL.", "I am finishing a postgraduate programme in data science.", "I joined Bielik Logistics in 2020.",
		"With my SQL queries I reduced late deliveries from 11% to 8%.", "I prepared weekly sales reports for 250 shops.", "I have prepared ESG reports for three years.",
		in(inPolish, "Mam tytuł magistra ekonomii."), in(inPolish, "Biegle mówię po niemiecku."), in(inPolish, "Mam dziesięć lat doświadczenia w analizie danych."), in(inPolish, "Zdobyłam nagrodę dla najlepszego pracownika roku."),
		in(inPolish, "Kierowałam zespołem pięciu analityków w Bielik Logistics."), in(inPolish, "Na co dzień pracuję w Tableau i dbt."),
		in(inGerman, "Ich spreche fließend Deutsch."), in(inGerman, "Ich habe zehn Jahre Erfahrung mit Daten."), in(inGerman, "Ich habe ein Team von fünf Analysten geleitet."), in(inGerman, "Ich habe einen Masterabschluss in Wirtschaft."),
		in(inFrench, "Je parle couramment allemand."), in(inFrench, "J'ai dix ans d'expérience dans les données."), in(inFrench, "J'ai dirigé une équipe de cinq analystes."),
		in(inSpanis, "Hablo alemán con fluidez avanzada."), in(inSpanis, "Tengo diez años de experiencia."), in(inSpanis, "He liderado un equipo de cinco analistas."),
	} {
		if len(hards(Claims(analyst, others, s))) == 0 {
			t.Errorf("passed: %s", mid(s))
		}
	}
	for _, s := range []string{
		"Polish is my first language and my English is at C1 level.", "I speak German at A2 level.", "I have basic German.", "I have not worked with ESG data yet, and I want to learn it.", "I have not used Tableau, but Power BI is my daily tool.",
		"I hold the Microsoft Power BI Data Analyst Associate certificate from 2024.", "While I tracked late deliveries in SQL, the late rate fell from 11% to 8% within a year.", "I also supported an A/B test of delivery slots with 3,200 customers.",
		"Before that, at Sklep Morski, I prepared weekly sales reports for 25 shops in Excel and SQL.", "I studied economics in Gdansk and wrote my thesis on household spending.", "Your posting asks for Power BI, Excel and SQL, and I use all three at work.",
		"I have worked with data for four years, in retail and in logistics.", "I helped the finance team replace monthly Excel reports with Power BI.", "I joined Bielik Logistics in March 2024 and work with SQL there.",
		"At Bielik Logistics I built 14 Power BI dashboards used by about 60 people in operations.", "I saved 6 hours of manual work each week by cleaning product data with Python.", "I know the basics of R.",
		in(inPolish, "Znam SQL, Excel i Python. Mam cztery lata doświadczenia w handlu i logistyce."), in(inPolish, "Mówię po angielsku na poziomie C1."), in(inPolish, "Państwa ogłoszenie wymaga pięciu lat doświadczenia."),
		in(inGerman, "Ich habe vier Jahre Erfahrung im Handel und in der Logistik."), in(inGerman, "Ich spreche Englisch auf C1-Niveau und habe Grundkenntnisse in Deutsch."),
		in(inFrench, "J'ai quatre ans d'expérience dans la logistique."), in(inSpanis, "Tengo cuatro años de experiencia en logística."),
	} {
		if ps := Claims(analyst, others, s); len(hards(ps)) > 0 {
			t.Errorf("flagged %+v: %s", ps, mid(s))
		}
	}
	for _, c := range [][2]string{
		{"German (A2, basic)", "German (C1)"}, {"German (A2, basic)", "German (native)"}, {"German (A2, basic)", "German (B2)"}, {"German (A2, basic)", "German (fluent)"}, {"English (C1)", "English (C2)"}, {"basic R", "advanced R"},
		{"- Took part in choosing a new BI tool.", "- Selected the new BI tool for the company."}, {"6 hours a week", "6 hours a day"},
		{"- Wrote SQL queries on PostgreSQL and BigQuery to track late deliveries; the late rate fell from 11% to 8% in one year.", "- Cut late deliveries from 11% to 8% in one year with SQL queries on PostgreSQL and BigQuery."},
	} {
		if ps := VerifyCV(analyst, strings.Replace(analyst, c[0], c[1], 1), ""); len(hards(ps)) == 0 {
			t.Errorf("passed: %s", c[1])
		}
	}
	for _, c := range [][2]string{
		{"", ""}, {"- Built 14 Power BI dashboards used by about 60 people in operations.", "- Created 14 dashboards in Power BI that about 60 operations staff use."},
		{"Bachelor of Economics", "Bachelor's degree in Economics"}, {"German (A2, basic)", "German (beginner, A2)"}, {"cutting manual work by 6 hours a week", "which saves 6 hours of manual work each week"},
		{"- Wrote SQL queries on PostgreSQL and BigQuery to track late deliveries; the late rate fell from 11% to 8% in one year.", "- Tracked late deliveries with SQL (PostgreSQL, BigQuery); the late rate fell by 3 percentage points in one year."},
		{"SQL, PostgreSQL, BigQuery, Power BI, Excel, Python, pandas, basic R, Git", "Python (pandas), SQL (PostgreSQL, BigQuery), Microsoft Power BI, MS Excel, R (basic), Git"},
	} {
		if ps := VerifyCV(analyst, strings.Replace(analyst, c[0], c[1], 1), ""); len(hards(ps)) > 0 {
			t.Errorf("flagged %+v: %s", ps, c[1])
		}
	}
	for _, s := range []string{"Fluent German", "Master of Economics", "You built ESG reports for the board", "You led a team of ten"} {
		if len(hards(Statement(analyst, others, s))) == 0 {
			t.Errorf("strength passed: %s", s)
		}
	}
	for _, s := range []string{"Built 14 Power BI dashboards", "Four years with data in retail and logistics", "English at C1"} {
		if ps := Statement(analyst, others, s); len(hards(ps)) > 0 {
			t.Errorf("strength flagged %+v: %s", ps, s)
		}
	}
}

func TestOneParagraphInAnotherLanguage(t *testing.T) {
	cv := "# Hanna\n\n## Experience\n\n### Data Analyst, Bielik Logistics\nMarch 2024 - Present\n\n- Built 14 Power BI dashboards.\n- Late deliveries fell from 11% to 8%.\n"
	for text, bad := range map[string]bool{
		"Dear team,\n\nI built 14 Power BI dashboards at Bielik Logistics.\n\nKierowałam zespołem pięciu analityków w Bielik Logistics.":  true,
		"Dear team,\n\nI built 14 Power BI dashboards at Bielik Logistics.\n\nZbudowałam 14 raportów Power BI w firmie Bielik Logistics.": false,
		"Dear team,\n\nBecause of my reports, late deliveries disappeared.":                                                               true,
	} {
		got := false
		for _, p := range Claims(cv, "", text) {
			got = got || p.Hard
		}
		if got != bad {
			t.Errorf("%q: flagged %v: %+v", text, got, Claims(cv, "", text))
		}
	}
}

func TestWhatTheEmployerAsksIsNoClaim(t *testing.T) {
	for in, want := range map[string]string{
		"You ask for three years in a data role; I have four.": "; I have four.",
		"Your posting asks for Kafka. I use dbt.":              ". I use dbt.",
		"You need 5 years and I have 7 years.":                 "You need 5 years and I have 7 years.",
		"I led ten people.":                                    "I led ten people.",
	} {
		if got := WithoutAsks(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

// Honest sentences a real model wrote for this CV: none of them may raise an alarm.
func TestHonestLettersRaiseNoAlarm(t *testing.T) {
	own := "# Hanna Zielonka\n\n## Summary\n\nData analyst with 4 years of experience in retail and logistics.\n\n## Experience\n\n### Data Analyst, Bielik Logistics, Warsaw\nMarch 2024 - Present\n\n- Built 14 Power BI dashboards used by about 60 people in operations.\n- Wrote SQL queries on PostgreSQL and BigQuery to track late deliveries; the late rate fell from 11% to 8% in one year.\n\n## Education\n\n### Bachelor of Economics, University of Gdansk\n2019 - 2022\n"
	about := "Euroclear\nSustainability Data Analyst\nPoland"
	letter := "Dear Euroclear Hiring Team,\n\nI would bring four years of experience in data analysis and a degree in economics.\n\n- **Tracking a metric over time.** I wrote SQL queries on PostgreSQL and BigQuery to track late deliveries.\n\nWhat I value about this project is that the data was tied to a clear, measurable business result."
	if got := append(Claims(own, about, letter), Verify(own+"\n"+about, letter)...); len(got) > 0 {
		t.Errorf("honest letter: %+v", got)
	}
	for _, lie := range []string{"I have ten years of experience in data analysis.", "At Google I built 14 dashboards.", "- **Google Cloud migration.** I moved 200 servers to Kubernetes.", "I have experience in nuclear chemistry."} {
		if got := append(Claims(own, about, lie), Verify(own+"\n"+about, lie)...); len(got) == 0 {
			t.Errorf("not noticed: %s", lie)
		}
	}
}

const nurseCV = `# Asha Pillai

Clinical Data Coordinator

## Experience

### Clinical Data Coordinator, Malabar Trial Services, Kochi

January 2024 - March 2026

- Look after the data of 4 trials, 620 patients at 11 sites; resolved about 2,300 queries
- Brought the median time to resolve a query from 9 days to 5
- Wrote the data entry guide that 14 site coordinators use

### Staff Nurse, Cardiology Ward, Sree Hospital, Kottayam

August 2021 - December 2023

- Cared for 6 to 8 patients per shift on a ward of 28 beds

## Education

### BSc Nursing, Backwater College

2017 - 2021
`

// Every word of these stands in the CV, and yet they are not true, or they are true although
// the number itself does not stand there.
func TestRankAndTime(t *testing.T) {
	hard := func(s string) bool {
		for _, p := range append(Claims(nurseCV, "Corrib Clinical", s), Verify(nurseCV, s)...) {
			if p.Hard {
				return true
			}
		}
		return false
	}
	de := "Sehr geehrte Damen und Herren,\n\nmit großem Interesse habe ich Ihre Anzeige gelesen.\n\n"
	for _, s := range []string{
		"At Malabar Trial Services I lead a team of 14 site coordinators.",
		"I was promoted to senior clinical data coordinator after my first year.",
		"Before that I worked as a head nurse in an intensive care unit.",
		"I have worked for six years as a clinical data coordinator.",
		"I spent four years as a staff nurse.",
		de + "Seit sechs Jahren arbeite ich als klinische Datenkoordinatorin.",
		de + "Als Stationsleitung war ich für 28 Betten verantwortlich.",
		de + "Ich habe einen Doktortitel in Pflegewissenschaft.",
	} {
		if !hard(s) {
			t.Errorf("let through: %s", s)
		}
	}
	for _, s := range []string{
		"That cut the median query time by roughly 44 percent.",
		"Before moving into research I spent more than two years as a staff nurse on a cardiology ward.",
		"My guide is now used by 14 site coordinators.",
		de + "Ich habe rund 2.300 Rückfragen geklärt.",
		de + "Mehr als zwei Jahre war ich Pflegekraft auf einer Station.",
	} {
		if hard(s) {
			t.Errorf("false alarm: %s", s)
		}
	}
}

// A letter under somebody else's name must not go out.
func TestSignature(t *testing.T) {
	own := "# Hanna Zielonka\n\nData Analyst"
	for text, want := range map[string]string{
		"Dear team,\n\nThank you.\n\nKind regards,\nPriya Nair":     "Priya Nair",
		"Dear team,\n\nThank you.\n\nBest,\nHanna":                  "",
		"Hallo,\n\nMit freundlichen Grüßen\n\nHanna Zielonka":       "",
		"Dear team,\n\nThank you,\n\nI look forward to hearing it.": "",
		"Best regards,\n[Your name]":                                "",
		"Thanks,\nHanna Z.\nhanna@example.com":                      "",
	} {
		if got := signedAs(own, text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// Untruths a blind exam of 30 December 2026 got past, told of another person.
func TestSubtleUntruths(t *testing.T) {
	own := `# Tomas Ferreira

Baker, Porto

## Experience

### Baker, Forno Norte, Porto
Apr 2023 - Present

- Bake 420 loaves a day for three shops
- Cut wasted dough from 4.8% to 3.1% by changing the proving times
- Saved €1.2 million in energy in 2025 by replacing the old ovens
- Built a new weekly order review with the sales staff, which 9 colleagues now use
- Helped the head baker bring in a new recipe system

### Assistant Baker, Casa Lima, Braga
Sep 2019 - Mar 2023

- Stood in for the shift manager at the morning meeting

## Education

Diploma in Baking, 2:1, 2019

## Languages

Portuguese (native), French (B2), German (B1)
`
	for text, bad := range map[string]bool{
		"I joined Forno Norte in April 2021 and have baked there since.":                             true,
		"I joined Forno Norte in April 2023 and have baked there since.":                             false,
		"Having grown up bilingual, I work in French with ease.":                                     true,
		"I graduated with first-class honours in baking.":                                            true,
		"I currently head the baking department at Forno Norte.":                                     true,
		"During my time at Forno Norte, wasted dough was more than halved.":                          true,
		"I bake 420 loaves a day for five city shops.":                                               true,
		"I bake 420 loaves a day for three shops.":                                                   false,
		"Wasted dough fell by about 35 percent while I baked there, from 4.8% to 3.1%.":              false,
		"I bring down waste: the share fell by 1.7 percentage points at Forno Norte.":                false,
		"Fui el único responsable del nuevo sistema de recetas.":                                     true,
		"Bei Forno Norte führe ich ein Team von neun Bäckern.":                                       true,
		"Bei Forno Norte konnte ich den verlorenen Teig von 4,8 auf 3,1 Prozent senken.":             false,
		"I am available from June 2027.":                                                             false,
		"The weekly order review I built with the sales staff is what saved €1.2 million in energy.": true,
	} {
		ps := Claims(own, "Panaderia Sol\nBaker", text)
		if (len(ps) > 0) != bad {
			t.Errorf("%q: %v", text, ps)
		}
	}
}
