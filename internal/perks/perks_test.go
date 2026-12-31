package perks

import (
	"strings"
	"testing"
)

func has(es []Evidence, factor string) (holds, found bool) {
	for _, e := range es {
		if e.Factor == factor {
			return e.Holds, true
		}
	}
	return false, false
}

func TestRead(t *testing.T) {
	for _, x := range []struct{ text, want string }{
		// "+visa" offered, "-visa" refused, "" says nothing about visa, housing or moving
		{"* For those who live overseas, we will provide Visa support and accommodation arrangements.", "+visa +housing"},
		{"* 海外に在住の方には、Visaのサポートや航空券/宿泊先手配等行います", "+visa +housing +move"},
		{"Visa sponsorship: available", "+visa"},
		{"We are unable to sponsor visas for this role.", "-visa"},
		{"We do not offer visa sponsorship at this time.", "-visa"},
		{"This position offers a competitive salary package along with accommodation provided by the company.", "+housing"},
		{"Visa sponsorship: Other", ""},
		{"Visa sponsorship: U.S. Citizenship is Required", "-visa"},
		{"Visa sponsorship: Offers Sponsorship", "+visa"},
		{"VISA Sponsorship:", ""},
		{"Visa Support", "+visa"},
		{"We are not able to consider candidates who currently or in the future will require visa sponsorship", "-visa"},
		{"We are unable to consider applicants with a Green Card, applicants currently on a work visa, or applicants who need work visa sponsorship now or in the future.", "-visa"},
		{"Authorization to work in the US, or a visa that can be transferred (new sponsorship isn't available)", "-visa"},
		{"Familiarity with BIN sponsorship models, or issuing bank integrations (Visa, Mastercard)", ""},
		{"We can sponsor visas for the right person", "+visa"},
		{"Up to $1500/month for housing allowance", "+housing"},
		{"Reasonable accommodations are provided to applicants with disabilities.", ""},
		{"If you need an accommodation during the interview, support is available on request.", ""},
		{"Travel and accommodation expenses for business trips are covered.", ""},
		{"Up to $15k Relocation bonus", "+move"},
		{"No relocation assistance is provided.", "-move"},
		{"On site in Ethiopia; relocation is required", ""},
		{"You will connect flight control, onboard computers and free flight software.", ""},
		{"We cover your annual flight home.", "+move"},
		{"Chi trả chi phí visa, vé máy bay sang Nhật; hỗ trợ nhà ở", "+visa +housing +move"},
		{"No experience required, perfect for recent graduates, with visa sponsorship and accommodation provided", "+visa +housing"},
		{"Computer Engineer (No English Required; Accommodation Provided)", "+housing"},
		{"Sponsorship / VISA transfer unavailable.", "-visa"},
		{"This is a full-time position without accommodation provided", "-housing"},
		{"Travel: Hotel accommodation provided when required in London", ""},
		{"福利厚生：住宅手当、引越し費用補助", "+housing +move"},
		{"Our team builds payment rails for Visa, Mastercard and more.", ""},
	} {
		var got []string
		es := Read(x.text)
		for _, f := range []string{Visa, Housing, Move} {
			if h, ok := has(es, f); ok {
				got = append(got, map[bool]string{true: "+", false: "-"}[h]+f)
			}
		}
		if s := strings.Join(got, " "); s != x.want {
			t.Errorf("%q\n  got  %q\n  want %q", x.text, s, x.want)
		}
	}
	care := map[string]bool{}
	for _, e := range Read("* 働き方： フレックスタイム制（コアタイムなし）\n産休・育休の支援\nWe offer a learning budget and Japanese lessons.") {
		care[e.Kind] = e.Holds
	}
	for _, k := range []string{"flexible hours", "parental leave & childcare", "learning budget", "language lessons"} {
		if !care[k] {
			t.Errorf("missed %s in %v", k, care)
		}
	}
	if es := Read("Visa support available.\nSorry, no visa sponsorship."); len(es) != 1 || es[0].Holds {
		t.Errorf("a refusal should win: %+v", es)
	}
}

func TestWarnings(t *testing.T) {
	scam := "No experience required, perfect for recent graduates, with visa sponsorship and accommodation provided."
	if w := Warnings("Junior Computer Engineer", scam, Read(scam)); len(w) != 1 {
		t.Errorf("fraud pattern: %v", w)
	}
	easy := "This is an ideal role for someone looking to gain experience, with accommodation and visa sponsorship provided."
	if w := Warnings("Engineer", easy, Read(easy)); len(w) != 1 {
		t.Errorf("easy abroad: %v", w)
	}
	mercari := "For those who live overseas, we will provide Visa support and accommodation arrangements. Internship for students."
	if w := Warnings("Intern", mercari, Read(mercari)); len(w) != 0 {
		t.Errorf("a real internship was flagged: %v", w)
	}
	real := "Healthcare experience is not required. Relocation package and visa sponsorship. We help you find housing: housing support included."
	if w := Warnings("AI Engineer", real, Read(real)); len(w) != 0 {
		t.Errorf("a real employer was flagged: %v", w)
	}
	fee := "Candidates must pay a visa processing fee before travel. Accommodation provided."
	if w := Warnings("Engineer", fee, Read(fee)); len(w) != 1 {
		t.Errorf("fee: %v", w)
	}
	fine := "We provide visa support. We never ask candidates to pay a processing fee. 3 years of experience required."
	if w := Warnings("Engineer", fine, Read(fine)); len(w) != 0 {
		t.Errorf("honest posting: %v", w)
	}
}

func TestBuyingPower(t *testing.T) {
	jp, in := BuyingPower("9000000–9000000 JPY a year", "Tokyo, Japan"), BuyingPower("2400000–2400000 INR a year", "Pune, India")
	if jp < 85000 || jp > 100000 || in < 110000 || in > 130000 {
		t.Errorf("Japan %.0f, India %.0f", jp, in)
	}
	if us := BuyingPower("100000–120000 USD a year", "Austin, United States"); us != 110000 {
		t.Errorf("US: %.0f", us)
	}
	if BuyingPower("5000–6000 USD a month", "") != 0 || BuyingPower("competitive", "Japan") != 0 {
		t.Error("unknown place or pay should be 0")
	}
}

// Sentences real postings used that are no offer of a home or a visa.
func TestNoFalseOffers(t *testing.T) {
	for _, s := range []string{
		"Please include your contact information and specific details about your required accommodation to support you during the job application process.",
		"If you need an accommodation or assistance in order to apply for a position, please contact us.",
		"All accommodation or adjustment requests will be treated with confidentiality to provide the accommodation",
		"Work with IT and Legal to streamline onboarding logistics, housing support, and workspace planning",
		"Everything travellers book: flight, stay, rental car expenses",
		"Appropriate accommodation will be provided upon request as required by Provincial regulations",
		"Visa sponsorship: check with employer",
		"Visa sponsorship, which we know matters to many of our applicants from abroad, is not available as standard",
		"Basic French A2 before visa, learning budget included, and a free subscription",
	} {
		for _, e := range Read(s) {
			if e.Holds && (e.Factor == Housing || e.Factor == Visa) {
				t.Errorf("%s: %s", e.Factor, s)
			}
		}
	}
	for _, s := range []string{"Housing stipend provided", "We will provide visa support and accommodation arrangements", "Relocation support: 4 weeks temporary accommodation"} {
		if e := Read(s); len(e) == 0 {
			t.Errorf("missed: %s", s)
		}
	}
}
