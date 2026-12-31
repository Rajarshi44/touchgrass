package apply

import (
	"context"
	"testing"
)

// Labels and answers that went wrong on real forms, one line for each.
func TestLabelsFromRealForms(t *testing.T) {
	p := Profile{FirstName: "Asha", LastName: "Rao", FullName: "Asha Rao", Email: "a@example.com", Phone: "+91 90000 00000", City: "Kolkata", Country: "India",
		Location: "Kolkata, India", Website: "https://asharao.example", LinkedIn: "https://linkedin.com/in/asha-rao", Degree: "B.Tech Computer Science", CurrentCompany: "Lumen Labs",
		Authorized: []string{"India"}, NeedsSponsorship: true, Salary: "12 LPA", HowHeard: "Company website", AcceptNotices: true, Resume: "cv.pdf"}
	const ask = "?"
	for _, c := range []struct {
		kind, label, country, want string
		options                    []string
	}{
		{"text", "Imię *", "Poland", "Asha", nil},
		{"text", "Lokalizacja (Kraj) *", "Poland", "India", nil},
		{"text", "Lokalizacja (Miasto) *", "Poland", "Kolkata", nil},
		{"text", "Achternaam *", "Netherlands", "Rao", nil},
		{"text", "現所属 *", "Japan", "Lumen Labs", nil},
		{"file", "職務経歴書 *", "Japan", "cv.pdf", nil},
		{"text", "Site web", "France", "https://asharao.example", nil},
		{"text", "https://www.linkedin.com/in/", "Japan", "asha-rao", nil},
		{"file", "書類 *", "Japan", "cv.pdf", nil},
		{"text", "Company Website", "United States", "", nil},
		{"text", "Company Phone Number", "United States", "", nil},
		{"text", "Qualification name", "Japan", "", nil},
		{"text", "Expected salary *", "India", "12 LPA", nil},
		{"text", "Expected salary *", "Poland", ask, nil},
		{"text", "Wymagania finansowe *", "Poland", ask, nil},
		{"text", "Umowa B2B - podaj swoje oczekiwania finansowe - kwota netto/dzień *", "Poland", ask, nil},
		{"text", "Starting Salary", "India", "", nil},
		{"text", "gewünschtes Jahresgehalt *", "", ask, nil},
		{"text", "Expected CTC *", "", "12 LPA", nil},
		{"text", "What are your compensation expectations? *", "", ask, nil},
		{"text", "Expected Salary", "", "", nil},
		{"text", "Expected salary in INR *", "", "12 LPA", nil},
		{"text", "Whatsapp Number ( If different from Mobile)", "South Africa", "", nil},
		{"text", "Aktuelles Gehalt *", "India", ask, nil},
		{"checkbox", "I agree to allow my application statuses to be visible inside LinkedIn Recruiter (optional).", "United States", "", nil},
		{"checkbox", "I agree that you can keep my data for an extended time period so that it will be easier for you to contact me about job opportunities.", "Israel", "", nil},
		{"checkbox", "Jeg aksepterer personvernbetingelsene", "Norway", "yes", nil},
		{"text", "Lokalizacja *", "Poland", "Kolkata, India", nil},
		{"select", "Are you eligible to obtain a security clearance, now or with sponsorship? *", "United States", ask, []string{"Yes", "No"}},
		{"select", "Do you have the right to work in the UK, and will you need visa sponsorship? *", "United Kingdom", ask, []string{"Yes", "No"}},
		{"select", "Do you need visa sponsorship? *", "United Kingdom", "Yes", []string{"Yes", "No"}},
		{"checkbox", "I would like to receive updates about my application on my mobile number", "United States", "", nil},
	} {
		p.JobCountry = c.country
		f := Field{ID: "1", Kind: c.kind, Label: c.label, Options: c.options, Required: c.label[len(c.label)-1] == '*'}
		if got := said(Plan(context.Background(), Page{Fields: []Field{f}}, p)); got != c.want {
			t.Errorf("%s (%s): %q, want %q", c.label, c.country, got, c.want)
		}
	}
}

// A box beside the phone field holds the calling code, and the number must fit what it shows.
func TestPhoneBesideACallingCode(t *testing.T) {
	p := Profile{Phone: "+91 90000 00000", Country: "India", JobCountry: "Germany"}
	form := func(code Field) string {
		code.ID = "1"
		return said(Plan(context.Background(), Page{Fields: []Field{code, {ID: "2", Kind: "tel", Label: "Mobilnummer"}}}, p))
	}
	if got := said(Plan(context.Background(), Page{Fields: []Field{{ID: "1", Kind: "text", Label: "Mobile *", Prefix: "+91"}}}, p)); got != "90000 00000" {
		t.Errorf("the code printed beside it: %s", got)
	}
	list := []string{"Deutschland (+49)", "Österreich (+43)", "Indien (+91)", "Kanada (+1)", "Vereinigte Staaten (+1)"}
	if got := form(Field{Kind: "select", Label: "Ländervorwahl", Options: list}); got != "Indien (+91)|90000 00000" {
		t.Errorf("list: %s", got)
	}
	if got := form(Field{Kind: "combobox", Label: "Prefix", Value: "+49"}); got != "|+91 90000 00000" {
		t.Errorf("a box that stands on another country: %s", got)
	}
}
