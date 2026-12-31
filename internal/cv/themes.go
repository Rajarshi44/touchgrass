package cv

import (
	"fmt"
	"regexp"
	"strings"
)

// Look is how a CV or letter is set on the page. The words are never changed by it, and
// every theme stays in one column of real text, because that is what applicant tracking
// systems read reliably.
type Look struct {
	Theme  string `yaml:"theme,omitempty" json:"theme"`   // see Themes; empty = clean
	Accent string `yaml:"accent,omitempty" json:"accent"` // #rrggbb; empty = the theme's own
	Paper  string `yaml:"paper,omitempty" json:"paper"`   // a4 or letter; empty = a4
}

// Theme is one design.
type Theme struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	For    string `json:"for"` // when to choose it
	Accent string `json:"accent"`
	css    string
}

const (
	sans  = `"Inter", "Segoe UI", "Helvetica Neue", Arial, sans-serif`
	serif = `Georgia, Cambria, "Times New Roman", serif`
)

// Themes to choose from. Each is a few rules on top of the shared page style.
var Themes = []Theme{
	{"clean", "Clean", "Works everywhere", "#1f5f3f", ``},
	{"classic", "Classic", "Finance, law, public sector", "#1a1a1a",
		`body { font-family: ` + serif + `; font-size: 10.6pt; } h1 { text-align: center; font-size: 21pt; font-weight: 600; } h1 + p { text-align: center; }
h2 { text-transform: none; letter-spacing: 0; font-size: 12.5pt; border-bottom: 1px solid #1a1a1a; }`},
	{"compact", "Compact", "Fitting a long CV on one page", "#234a7c",
		`@page { margin: 10mm 12mm; } body { font-size: 9.2pt; line-height: 1.28; } h1 { font-size: 16pt; } h1 + p { margin-bottom: 4pt; font-size: 8.8pt; }
h2 { font-size: 9.4pt; margin: 7pt 0 3pt; } h3 { font-size: 9.4pt; margin: 4pt 0 1pt; } ul { margin: 1pt 0 3pt; } li { margin-bottom: 1pt; } p { margin: 1pt 0 2pt; }`},
	{"bold", "Bold", "Start-ups and design-minded teams", "#b3401f",
		`h1 { font-size: 28pt; font-weight: 800; line-height: 1.05; color: var(--accent); } h2 { text-transform: none; letter-spacing: 0; font-size: 13.5pt; font-weight: 750; border: 0; margin-top: 13pt; } h3 { font-weight: 700; }`},
	{"plain", "Plain", "Old tracking systems and strict upload forms", "#000000",
		`body { font-family: Arial, Helvetica, sans-serif; font-size: 10.5pt; color: #000; } h1 { font-size: 16pt; letter-spacing: 0; } h1 + p { color: #000; font-size: 10pt; } h2 { font-size: 11.5pt; text-transform: none; letter-spacing: 0; border: 0; }`},
	{"academic", "Academic", "Research, PhD and fellowship applications", "#5b1f2a",
		`body { font-family: ` + serif + `; font-size: 10.8pt; line-height: 1.45; } h1 { font-size: 19pt; font-weight: 500; } h2 { text-transform: none; letter-spacing: 0; font-size: 12.5pt; font-style: italic; font-weight: 600; border-bottom: 0; } h3 { font-size: 10.8pt; }`},
	{"margin", "Side rule", "Tech and product roles", "#3b3fa8",
		`h1 { font-size: 22pt; } h2 { text-transform: none; letter-spacing: 0; font-size: 11.6pt; border-bottom: 0; border-left: 3pt solid var(--accent); padding: 0 0 0 7pt; margin-top: 13pt; }`},
	{"airy", "Airy", "Short CVs and first jobs", "#0f6b74",
		`@page { margin: 20mm 22mm; } body { font-size: 10.8pt; line-height: 1.55; } h1 { font-size: 24pt; font-weight: 500; } h1 + p { margin-bottom: 14pt; } h2 { margin: 16pt 0 7pt; border-bottom: 0; } li { margin-bottom: 4pt; }`},
}

var hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Check reports a look that can't be used.
func (l Look) Check() error {
	if _, ok := themeByKey(l.Theme); !ok {
		var keys []string
		for _, t := range Themes {
			keys = append(keys, t.Key)
		}
		return fmt.Errorf("no CV theme called %q (use %s)", l.Theme, strings.Join(keys, ", "))
	}
	if l.Accent != "" && !hexColour.MatchString(l.Accent) {
		return fmt.Errorf("the accent colour %q is not like #1f5f3f", l.Accent)
	}
	if l.Paper != "" && l.Paper != "a4" && l.Paper != "letter" {
		return fmt.Errorf("the paper size is a4 or letter, not %q", l.Paper)
	}
	return nil
}

func themeByKey(k string) (Theme, bool) {
	if k == "" {
		return Themes[0], true
	}
	for _, t := range Themes {
		if t.Key == k {
			return t, true
		}
	}
	return Themes[0], false
}

// css is the whole style sheet. A look that can't be used falls back to the default, so a
// typing mistake in the settings file never stops a CV from being made.
func (l Look) css() string {
	t, _ := themeByKey(l.Theme)
	accent := t.Accent
	if hexColour.MatchString(l.Accent) {
		accent = l.Accent
	}
	size := "A4"
	if l.Paper == "letter" {
		size = "letter"
	}
	return ":root { --accent: " + accent + "; }\n" + strings.Replace(pageCSS, "size: A4", "size: "+size, 1) + t.css
}
