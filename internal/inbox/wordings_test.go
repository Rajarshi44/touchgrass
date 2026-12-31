package inbox

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// Wordings as employers write them. A wrong verdict here tells somebody that they lost a job
// they did not lose, or hides an invitation.
func TestWordings(t *testing.T) {
	for kind, texts := range map[string][]string{
		KindRejection: {
			"Unfortunately we will not move forward with your application for the Go Intern role.",
			"We have decided not to take your candidacy to the next stage at this time.",
			"After careful review we are unable to progress your application.",
			"We've chosen to move ahead with someone whose experience is closer to what we need.",
			"Thank you for your time. We have decided to go in a different direction and have offered the role to another candidate.",
			"Sadly, you have not been successful on this occasion.",
			"The position has since been filled.", "This role is now closed and we will not be hiring for it.",
			"We won't be proceeding with your application any further.",
			"Your application was not selected for the next round.",
			"We appreciate your interest; however, we decided to continue with other applicants.",
			"Vielen Dank für Ihre Bewerbung. Leider müssen wir Ihnen mitteilen, dass wir Sie nicht berücksichtigen können.",
			"Malheureusement, nous ne pouvons pas donner une suite favorable à votre candidature.",
			"Lamentamos informarte de que no has sido seleccionado para el puesto.",
			"Infelizmente não seguiremos com a sua candidatura.",
			"Helaas moeten we je laten weten dat we niet met je verdergaan in de procedure.",
			"Helaas hebben we gekozen voor een andere kandidaat.",
			"Purtroppo abbiamo deciso di non proseguire con la tua candidatura.",
			"Siamo spiacenti di informarti che la tua candidatura non è stata selezionata.",
			"Niestety zdecydowaliśmy się kontynuować proces z innymi kandydatami.",
			"Leider haben wir uns für eine andere Person entschieden.",
			"Wir haben uns entschieden, Ihre Bewerbung nicht weiter zu verfolgen.",
			"慎重に選考いたしました結果、今回はお見送りとさせていただくことになりました。",
			"We would have loved to interview you, but unfortunately we are not able to offer you the position.",
			"I'm sorry to say that we are not going forward with your application.",
		},
		KindInterview: {
			"We would like to invite you to an interview on Tuesday, 5 January 2027 at 14:00.",
			"Loved your profile! When are you free for a quick chat with our CTO?",
			"Could you pick a slot that suits you for a 30 minute conversation with the team?",
			"Your interview with Mina Park is on Thursday at 3 pm.",
			"We're keen to have a call with you next week to talk about the role.",
			"Please let me know what times work for you this week.",
			"Wir möchten Sie gerne zu einem Vorstellungsgespräch einladen.",
			"Graag nodigen we je uit voor een gesprek op dinsdag 12 januari om 10.00 uur.",
			"We willen je graag uitnodigen voor een sollicitatiegesprek.",
			"Vorremmo invitarti a un colloquio conoscitivo la prossima settimana.",
			"Siamo lieti di invitarla a un colloquio.",
			"Nous souhaitons vous inviter à un entretien le 12 janvier.",
			"Nos gustaría invitarte a una entrevista la próxima semana.",
			"Gostaríamos de convidá-la para uma entrevista.",
			"Dzień dobry, zapraszamy Panią na rozmowę kwalifikacyjną w sprawie stanowiska Data Analyst / BI Analyst w czwartek o 10:00.",
			"Serdecznie zapraszamy Panią na rozmowę 12 stycznia o godzinie 10:00.",
			"Gerne würden wir Sie in einem persönlichen Gespräch kennenlernen.",
			"書類選考を通過されましたので、面接のご案内をいたします。",
			"Congratulations, you have passed the first round! Please choose a time for the next interview.",
		},
		KindAssessment: {
			"As a next step please complete this short coding exercise within 5 days.",
			"Please take the online test before Friday.", "Here is your take-home assignment.",
			"We invite you to finish a technical challenge on our platform.",
		},
		KindOffer: {
			"We are delighted to make you an offer for the Backend Intern position.",
			"Please find attached your offer letter. We hope you accept.",
			"We'd love to have you on the team and are happy to extend an offer.",
		},
		KindReceived: {
			"Thank you for applying. Our team will review it and if you are selected we will schedule an interview.",
			"We got your application! If we decide not to move forward, we will let you know by email.",
			"Your application to Acme has been received. Should your profile match, we will invite you to an interview.",
			"We received your application. Due to the volume we may not be able to reply to everyone.",
			"Vielen Dank für Ihre Bewerbung. Wir melden uns in Kürze.",
			"この度はご応募いただきありがとうございます。",
			"Thanks for applying! Unfortunately we cannot answer every message by phone.",
		},
		KindDocuments: {
			"Could you send us your transcript, please?", "To go on we still need a copy of your work permit.",
			"Bitte senden Sie uns noch Ihre Zeugnisse als Kopie.", "Pourriez-vous nous transmettre une copie de votre diplôme ?",
			"Nos falta una copia de tu título.", "Prosimy o przesłanie kopii dyplomu.", "Precisamos ainda de uma cópia do seu diploma.",
		},
		KindOther: {
			"Our office is closed until 4 January.",
			"Which of the two teams would you prefer?", "The start date moved to June. Is that a problem for you?",
			"We need a few more days before we can decide.",
			"We cannot continue without your signed form. Please send it today.",
		},
	} {
		for _, text := range texts {
			got := Detect(Message{From: "hr@acme.example", FromDomain: "acme.example", Subject: "Acme: your application", Text: "Hi Asha,\n\n" + text + "\n\nBest,\nAcme"}, []string{"Acme"})
			if got.Kind != kind {
				t.Errorf("want %s, got %s (%q): %s", kind, got.Kind, got.Evidence, text)
			}
		}
	}
}

// Thirty emails about applications in English, German and Dutch, as a tester wrote them
// without knowing the rules, with what each one means.
func TestThirtyEmails(t *testing.T) {
	msgs, err := ReadFile("testdata/thirty.mbox")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile("testdata/thirty.json")
	var want []struct{ Expected, Company string }
	if err := json.Unmarshal(b, &want); err != nil || len(want) != len(msgs) {
		t.Fatal(err, len(want), len(msgs))
	}
	var companies []string
	for _, w := range want {
		companies = append(companies, w.Company)
	}
	for i, m := range msgs {
		r := Detect(m, companies)
		kind := map[string]string{"confirmation": KindReceived, "newsletter": KindOther, "job alert": KindOther}[want[i].Expected]
		if strings.HasPrefix(want[i].Expected, "test") {
			kind = KindAssessment
		} else if kind == "" {
			kind = want[i].Expected
		}
		if r.Kind != kind || kind != KindOther && r.Company != want[i].Company {
			t.Errorf("%q: %s from %q, want %s from %q", m.Subject, r.Kind, r.Company, kind, want[i].Company)
		}
	}
	for i, n := range map[int]int{5: 30, 7: 45, 9: 60, 0: 0, 11: 0} {
		if got := Minutes(msgs[i].Text); got != n {
			t.Errorf("%q takes %d minutes, want %d", msgs[i].Subject, got, n)
		}
	}
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for i, at := range map[int]string{6: "2027-01-12 11:00", 7: "2027-01-07 13:00", 9: "2027-01-14 09:30", 10: "2027-01-11 15:00"} {
		if got, _, ok := When(msgs[i].Text, now, time.UTC); !ok || got.Format("2006-01-02 15:04") != at {
			t.Errorf("%q: %v %v, want %s", msgs[i].Subject, got, ok, at)
		}
	}
}

// Wordings a blind exam of 30 December 2026 showed to be missed, said here in other words.
func TestWordingsOfTheBlindExam(t *testing.T) {
	for want, texts := range map[string][]string{
		KindRejection: {
			"The standard was high and you have not been shortlisted on this occasion. We will keep your CV on file.",
			"We hebben besloten verder te gaan met kandidaten die beter passen. We nodigen je daarom niet uit voor een gesprek.",
			"The board has withdrawn this vacancy and will not be filling it. All applications are closed.",
		},
		KindOffer: {
			"We were so impressed and would love to have you on the team as our new Coordinator. We can do 52,500 plus bonus. If you agree I will ask payroll to draw up the contract.",
		},
		KindReceived: {
			"This is to confirm receipt of your application for the post of Planner. Shortlisted candidates will be contacted next week.",
			"We have received your application. Successful candidates may be asked to complete a short test before an offer is made.",
		},
	} {
		for _, x := range texts {
			if r := Detect(Message{Subject: "Planner", Text: x, From: "hr@tamberandrook.example", FromDomain: "tamberandrook.example"}, []string{"Tamber & Rook Textiles", "Other"}); r.Kind != want || r.Company != "Tamber & Rook Textiles" {
				t.Errorf("%q: %s from %q, want %s", x, r.Kind, r.Company, want)
			}
		}
	}
}
