package eligible

import "testing"

func TestLanguagesAPostingAsksFor(t *testing.T) {
	cv := "# A Person\nLanguages: English, German (A2), Hindi\nBuilt things in Go."
	for _, c := range []struct {
		posting string
		n       int
	}{
		{"You are fluent in German (C1) and English.", 1}, // A2 is not C1
		{"Fluent Japanese is required.", 1},
		{"Business level Japanese (JLPT N2 or above)", 1},
		{"Verhandlungssichere Deutschkenntnisse auf C1-Niveau.", 1},
		{"ビジネスレベルの日本語能力", 1},
		{"Japanese is a plus, English is required.", 0},
		{"No Japanese required. Our language is English.", 0},
		{"Fluent in Hindi or Tamil.", 0},
		{"Fluent in English or French.", 0},
		{"You polish written work until it shines.", 0},
		{"We serve German customers from our Berlin office.", 0},
		{"Conversational German", 0},
		{"Fluent French.\nFluent French.", 1},
		{"Fluency in written and spoken German", 1},
		{"Fluent German and English skills", 1},
		{"Bardzo dobra znajomość języka niemieckiego", 1},
		{"Mile widziana znajomość języka niemieckiego", 0},
		{"Basic German", 0},
	} {
		if got := languageGaps(c.posting, cv); len(got) != c.n {
			t.Errorf("%q: %d findings, want %d: %+v", c.posting, len(got), c.n, got)
		}
	}
	if languageGaps("Fluent French.", "") != nil {
		t.Error("without a CV there is nothing to compare")
	}
}
