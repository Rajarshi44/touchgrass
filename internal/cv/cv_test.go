package cv

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const original = `# Asha Rao

asha@example.com · github.com/asha

## Experience

### Software Engineer Intern — Lumen Labs (Jun 2025 – Dec 2025)

- Built a Go service on PostgreSQL that cut report time by 40%.
- Shipped a Next.js dashboard used by 1,200 people.

## Skills

Go, Python, PostgreSQL, Next.js, Docker, AWS
`

func TestVerifyAllowsRephrasing(t *testing.T) {
	tailored := `# Asha Rao

asha@example.com · github.com/asha

## Relevant Experience

### Software Engineer Intern — Lumen Labs (Jun 2025 – Dec 2025)

- Cut report time by 40% by building a Go service backed by PostgreSQL.
- Delivered a Next.js dashboard for 1,200 users.

## Technical Skills

Go, PostgreSQL, Python, Docker, AWS, Next.js
`
	if p := Verify(original, tailored); len(p) != 0 {
		t.Fatalf("rephrasing should pass, got %+v", p)
	}
}

func TestVerifyCatchesInventions(t *testing.T) {
	tailored := `# Asha Rao

- Built a Go service on PostgreSQL and Kubernetes that cut report time by 65%.
- Shipped a Next.js dashboard used by 1,200 people at Google.
`
	p := Verify(original, tailored)
	got := map[string]bool{}
	for _, x := range p {
		got[x.Token] = x.Hard
	}
	if hard, ok := got["65%"]; !ok || !hard {
		t.Errorf("invented number not caught as hard: %+v", p)
	}
	if hard, ok := got["Kubernetes"]; !ok {
		t.Errorf("invented technology not caught: %+v", p)
	} else if hard {
		t.Log("Kubernetes flagged hard")
	}
	if _, ok := got["Google"]; !ok {
		t.Errorf("invented employer not caught: %+v", p)
	}
	if _, ok := got["40%"]; ok {
		t.Error("real number flagged")
	}
}

func TestVerifyTechTokens(t *testing.T) {
	p := Verify(original, "- Used AWS, Docker and FastAPI with C++.")
	var toks []string
	for _, x := range p {
		toks = append(toks, x.Token)
	}
	j := strings.Join(toks, ",")
	if !strings.Contains(j, "FastAPI") || !strings.Contains(j, "C++") || strings.Contains(j, "AWS") {
		t.Fatalf("got %s", j)
	}
}

func TestHTML(t *testing.T) {
	h, err := HTML(original+"\n<script>alert(1)</script>", "Asha — CV", "en", Look{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h, "<h1>Asha Rao</h1>") || !strings.Contains(h, "@page") {
		t.Fatal("missing content or print CSS")
	}
	if strings.Contains(h, "<script>alert") {
		t.Fatal("raw HTML in the CV must not be rendered")
	}
}

func TestThemes(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range Themes {
		if seen[th.Key] || th.Label == "" || th.For == "" || !hexColour.MatchString(th.Accent) {
			t.Errorf("theme %+v", th)
		}
		seen[th.Key] = true
		if strings.Contains(th.css, "columns") || strings.Contains(th.css, "float") || strings.Contains(th.css, "grid") {
			t.Errorf("%s: more than one column confuses tracking systems", th.Key)
		}
		h, err := HTML(original, "CV", "en", Look{Theme: th.Key, Accent: "#123456", Paper: "letter"})
		if err != nil || !strings.Contains(h, "--accent: #123456") || !strings.Contains(h, "size: letter") {
			t.Errorf("%s: %v", th.Key, err)
		}
	}
	for _, bad := range []Look{{Theme: "nope"}, {Accent: "red;} body{display:none"}, {Paper: "a5"}} {
		if bad.Check() == nil {
			t.Errorf("%+v should be refused", bad)
		}
		h, _ := HTML(original, "CV", "en", bad)
		if strings.Contains(h, "display:none") || !strings.Contains(h, "Asha Rao") {
			t.Errorf("%+v must fall back to the default look", bad)
		}
	}
	if (Look{}).Check() != nil {
		t.Error("an empty look is the default one")
	}
}

func TestInventedEmployersAreCaught(t *testing.T) {
	orig := "# Asha\n\n## Experience\n\n### Backend Engineer — Paperboat Labs (2023 – 2026)\n- Built APIs\n\n## Education\n\n### BSc — Pune University"
	hard := map[string]bool{}
	for _, p := range Verify(orig, "# Asha\n\n## Work Experience\n\n### Staff Engineer — Google (2015 – 2026)\n- Built APIs\n\n## Education\n\n### PhD — MIT") {
		if p.Hard {
			hard[p.Token] = true
		}
	}
	for _, want := range []string{"Google", "2015", "PhD", "MIT"} {
		if !hard[want] {
			t.Errorf("%s passed: %v", want, hard)
		}
	}
	if ps := Verify(orig, orig); len(ps) != 0 {
		t.Errorf("the CV itself: %+v", ps)
	}
}

func TestFitsOnePage(t *testing.T) {
	if FindBrowser() == "" {
		t.Skip("no browser to print with")
	}
	for _, c := range []struct{ bullets, pages int }{{50, 1}, {84, 2}} {
		md := "# Meera Nair\n\nmeera@example.com\n\n## Experience\n\n" + strings.Repeat("- Cut the nightly report from two hours to nine minutes.\n", c.bullets)
		html, err := HTML(md, "Meera", "en", Look{})
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(t.TempDir(), "cv.html")
		os.WriteFile(p, []byte(html), 0o644)
		if err := PDFOnePage(context.Background(), p, p+".pdf"); err != nil {
			t.Fatal(err)
		}
		if n := pageCount(p + ".pdf"); n != c.pages {
			t.Errorf("%d bullets: %d pages, want %d", c.bullets, n, c.pages)
		}
	}
}
