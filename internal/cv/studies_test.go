package cv

import "testing"

func TestStudies(t *testing.T) {
	for md, want := range map[string]Study{
		"## Education\n\n**B.Tech in Textile Engineering**, Harlow Institute of Technology | 2019 - 2023\n\n**High school**, Harlow School, 2019": {"Harlow Institute of Technology", "B.Tech", "Textile Engineering", "2019", "2023"},
		"## EDUCATION\n### University of Eastmere\nMSc Marine Biology\nSep 2016 – Jun 2018\n### Eastmere College\nBSc Biology, 2016":              {"University of Eastmere", "MSc", "Marine Biology", "2016", "2018"},
		"## Education\n- Bachelor of Science (Hons) Nursing, Corvane University, 2021":                                                            {"Corvane University", "Bachelor of Science (Hons)", "Nursing", "", "2021"},
		"## Ausbildung\nHochschule Tannhof, Diplom Maschinenbau, 2004 – 2009":                                                                     {"Hochschule Tannhof", "Diplom", "Maschinenbau", "2004", "2009"},
	} {
		if got, ok := Studies(md); !ok || got != want {
			t.Errorf("%q\n got %+v\nwant %+v", md, got, want)
		}
	}
	if _, ok := Studies("## Education\n\nSelf-taught\n\n## Skills\nTeaching at Corvane College"); ok {
		t.Error("a school was read where the CV names none")
	}
}
