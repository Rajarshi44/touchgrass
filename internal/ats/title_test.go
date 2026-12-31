package ats

import "testing"

func TestSplitTitle(t *testing.T) {
	for _, c := range []struct{ title, heading, job, company string }{
		{"Apply: Night Baker | Corvane Bakery", "Night Baker, Leeds, United Kingdom", "Night Baker", "Corvane Bakery"},
		{"Orrin Glass - vacancy: Kiln Operator", "Kiln Operator", "Kiln Operator", "Orrin Glass"},
		{"Bewerbung: Buchhalter - Tannhof GmbH", "Buchhalter", "Buchhalter", "Tannhof GmbH"},
		{"Port Agent - Lysgard Shipping", "Port Agent", "Port Agent", "Lysgard Shipping"},
		{"Co-op Student - Quarrel Bikes", "Co-op Student", "Co-op Student", "Quarrel Bikes"},
		// the page does not say which part is the job
		{"Night Baker | Corvane Bakery", "", "Night Baker | Corvane Bakery", ""},
		{"Night Baker | Corvane Bakery", "Welcome", "Night Baker | Corvane Bakery", ""},
		// two names left over
		{"Night Baker | Corvane | Leeds Jobs Board", "Night Baker", "Night Baker", ""},
		{"Job Application for Night Baker at Corvane Mills", "Night Baker", "Night Baker", "Corvane Mills"},
		{"Night Baker | Corvane Mills Careers", "Night Baker", "Night Baker", "Corvane Mills"},
		{"Application form: Night Baker, Band 3 - Corvane Mills", "Night Baker (Band 3)", "Night Baker, Band 3", "Corvane Mills"},
		{"Join us - Corvane Mills", "Night Baker", "Night Baker", "Corvane Mills"},
		// the heading has both names, or one the title leaves out
		{"Night Baker - Corvane Mills", "Corvane Mills · Night Baker · Leeds", "Night Baker", "Corvane Mills"},
		{"Corvane Mills - Night Baker", "Corvane Mills · Night Baker · Leeds", "Night Baker", "Corvane Mills"},
		{"Recruitment Entry - Lysgard K.K.", "Entry Form: Port Agent", "Port Agent", "Lysgard K.K."},
		{"Careers | Corvane Bakery", "Careers at Corvane Bakery", "Careers | Corvane Bakery", ""},
	} {
		if job, company := splitTitle(c.title, c.heading); job != c.job || company != c.company {
			t.Errorf("%q: %q, %q", c.title, job, company)
		}
	}
}

func TestSiteName(t *testing.T) {
	for host, want := range map[string]string{"careers.corvane.com": "Corvane", "www.orrin-glass.co.uk": "Orrin glass",
		"127.0.0.1": "127.0.0.1", "talent.com": "talent.com", "tannhof.de": "Tannhof"} {
		if got := siteName(host); got != want {
			t.Errorf("%s: %q, want %q", host, got, want)
		}
	}
	if _, ok := Detect("https://apply.workable.com/j/ABC123"); ok {
		t.Error("a short link was read as a company called j")
	}
}
