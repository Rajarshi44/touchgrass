package apply

import "testing"

func TestTwoVisaQuestionsInOne(t *testing.T) {
	for label, both := range map[string]bool{
		"Do you have the right to work in the UK, and will you need visa sponsorship now or in the future?": true,
		"Are you authorized to work in the US? Will you require sponsorship?":                               true,
		"Are you authorized to work in the United States without sponsorship?":                              false,
		"Will you now or in the future require sponsorship to work in the US?":                              false,
		"Do you have the right to work in Germany?":                                                         false,
	} {
		if bothVisa.MatchString(label) != both {
			t.Errorf("%q: %v", label, !both)
		}
	}
}
