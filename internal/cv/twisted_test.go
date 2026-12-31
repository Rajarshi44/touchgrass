package cv

import "testing"

func TestTrueWordsPutToAFalseUse(t *testing.T) {
	cv := "Built 12 REST APIs used by 1,200 customers in 2 years. Worked with a team of 5. Won 3 prizes. JavaScript."
	for line, bad := range map[string]bool{
		"12 years of experience":                      true,
		"12 APIs, 1,200 customers":                    false,
		"Over 12 production services":                 false,
		"A team of 1,200":                             true,
		"1200 engineers relied on it":                 true,
		"Led a team of 5":                             true,
		"The change led to faster pages":              false,
		"Managed three interns":                       true,
		"Java":                                        true,
		"2 years":                                     false,
		"Founded a company":                           true,
		"Mentored juniors":                            true,
		"Built REST APIs in JavaScript for customers": false,
	} {
		hard := false
		for _, p := range Verify(cv, line) {
			hard = hard || p.Hard
		}
		if hard != bad {
			t.Errorf("%q: flagged %v, want %v (%+v)", line, hard, bad, Verify(cv, line))
		}
	}
	if ps := Verify("Led a team of 5 as chair of the club", "Managed a team of 5"); len(ps) != 0 {
		t.Errorf("a rank the CV shows was flagged: %+v", ps)
	}
}
