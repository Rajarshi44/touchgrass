package cv

import (
	"strings"
	"testing"
)

func TestLineBreaksStay(t *testing.T) {
	h, err := HTML("# Ann Lee\nLeeds\nann@example.org\n\n2020-2021 | no work\n2016-2020 | Okubo Press\n\n2025 | Trade skills test, machining, grade 2 | written part passed, practical part open\n2024 | Grade 3 | passed\n\nThis paragraph was broken by an editor that fits every line to the page,\nIt goes on here.\n\n- a point that is\n  broken to fit\n\nKind regards,\nAnn Lee\n", "t", "en", Look{})
	if err != nil {
		t.Fatal(err)
	}
	h = strings.ReplaceAll(h, "\n", "")
	for _, want := range []string{"Leeds<br><a", "no work<br>2016-2020", "part open<br>2024", "to the page,It goes", "a point that isbroken", "Kind regards,<br>Ann Lee"} {
		if !strings.Contains(h, want) {
			t.Errorf("not there: %q in %s", want, h[strings.Index(h, "<body>"):])
		}
	}
}
