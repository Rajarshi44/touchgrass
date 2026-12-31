package index

import (
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
)

func TestBoards(t *testing.T) {
	b, err := Boards()
	if err != nil || len(b) < 1000 {
		t.Fatalf("%d boards, %v", len(b), err)
	}
	for _, x := range b {
		if x.Name == "" || x.Board == "" || ats.Providers[x.ATS] == nil {
			t.Errorf("bad board %+v", x)
		}
	}
	if m := Merge(b[:2], b[:3]); len(m) != 3 {
		t.Errorf("merge kept duplicates: %d", len(m))
	}
}

func TestPage(t *testing.T) {
	b := []ats.IndexBoard{{Name: "Acme", ATS: "lever", Board: "acme"}, {Name: "B", ATS: "ashby", Board: "b"},
		{Name: "[x](https://evil.test) <img>", ATS: "ashby", Board: "x"}}
	p := Page(b, b[2:], time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))
	for _, want := range []string{"**3 company job boards.**", "22 December 2026", "| ashby | 2 |\n| lever | 1 |", "Added last (1)"} {
		if !strings.Contains(p, want) {
			t.Errorf("page lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "https://evil") || strings.Contains(p, "<img") {
		t.Errorf("a company name acts as Markdown:\n%s", p)
	}
}
