package app

import (
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestBestCompanies(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	l := &offerLog{now: a.Now()}
	post := func(company, title, place, salary, text string) {
		l.read(ats.Posting{Title: title, Location: place, Salary: salary, Description: text, URL: "https://x.example/" + company + title}, company)
	}
	post("Good Co", "Engineer", "Tokyo, Japan", "9000000–9000000 JPY a year", "Visa support available.\nHousing allowance.\nWe cover your flight tickets.\nFull flextime.\nParental leave.\nJapanese lessons.\nLearning budget.")
	post("Good Co Inc", "Senior Engineer", "Tokyo, Japan", "", "Visa sponsorship: available")
	post("Plain GmbH", "Engineer", "Berlin, Germany", "", "Relocation support.\nWe do not sponsor visas.")
	post("Best Recruitment", "Engineer", "Dubai, UAE", "", "Visa support available.\nAccommodation provided.\nAnnual flight home.")
	post("Shady Works", "Junior Engineer", "Lusail, Qatar", "9000–9000 USD a month", "No experience required, with visa sponsorship and accommodation provided.\nFree flight tickets.")
	post("Silent", "Engineer", "Paris, France", "", "We build things.")
	post("株式会社メルカリ", "エンジニア", "Tokyo, Japan", "", "海外に在住の方には、Visaのサポートや航空券/宿泊先手配等行います")
	if err := a.DB.SaveOffers(l.out); err != nil {
		t.Fatal(err)
	}
	a.DB.UpsertScanned(store.Job{URL: "https://x.example/job", Company: "Good Co", Title: "Engineer", Location: "Tokyo, Japan"}, time.Now())

	names := func(must []string, place string) (s string) {
		cs, err := a.BestCompanies(must, place, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			s += c.Name + ";"
		}
		return
	}
	cs, _ := a.BestCompanies(nil, "", 0)
	if len(cs) != 5 || cs[0].Score < 85 || cs[0].JobCount != 1 || cs[0].Postings != 2 {
		t.Fatalf("%+v", cs)
	}
	if last := cs[len(cs)-1]; last.Name != "Shady Works" || len(last.Warnings) == 0 {
		t.Errorf("a doubtful offer must rank last: %+v", last)
	}
	if got := names([]string{"visa", "housing"}, "Japan"); got != "Good Co Inc;株式会社メルカリ;" && got != "Good Co;株式会社メルカリ;" {
		t.Errorf("Japan with visa and housing: %s", got)
	}
	if got := names([]string{"visa"}, "Germany"); got != "" {
		t.Errorf("a company that refuses visas matched: %s", got)
	}
	if _, err := a.BestCompanies([]string{"gym"}, "", 0); err == nil {
		t.Error("an unknown factor should be refused")
	}
	// Reading a posting again replaces what it said.
	l2 := &offerLog{now: a.Now()}
	l2.read(ats.Posting{Title: "Engineer", Location: "Berlin, Germany", Description: "Visa sponsorship available", URL: "https://x.example/Plain GmbHEngineer"}, "Plain GmbH")
	a.DB.SaveOffers(l2.out)
	if got := names([]string{"visa"}, "Germany"); got != "Plain GmbH;" {
		t.Errorf("after the posting changed: %s", got)
	}
}

func TestRepeatedAds(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	l := &offerLog{now: a.Now()}
	for c, title := range map[string]string{"Flyper": "Computer Engineer - Lusail, Qatar", "ConFlip": "Computer Engineer (Accommodation Provided)",
		"Oasis": "Junior Computer Engineer", "ByteGrid": "Entry-level Computer Engineer in Lusail, Qatar"} {
		l.read(ats.Posting{Title: title, Location: "Lusail, Qatar", Description: "Accommodation provided.", URL: "https://x.example/" + c}, c)
	}
	for _, c := range []string{"R1", "R2", "R3", "R4"} { // real employers in one city say more than that
		l.read(ats.Posting{Title: "Software Engineer", Location: "Zug, Switzerland", Description: "Housing support.\nParental leave.", URL: "https://x.example/" + c}, c)
	}
	a.DB.SaveOffers(l.out)
	cs, _ := a.BestCompanies(nil, "", 0)
	for _, c := range cs {
		if real := c.Name[0] == 'R'; real == (len(c.Warnings) > 0) {
			t.Errorf("%s: %v", c.Name, c.Warnings)
		}
	}
	if len(cs) != 8 || cs[0].Name[0] != 'R' {
		t.Errorf("%d companies, first %s", len(cs), cs[0].Name)
	}
}
