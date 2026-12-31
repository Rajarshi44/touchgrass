// Package programmes holds a list of internship and early-career programmes that run on
// the organiser's own page and so never appear on a job board. Each entry was read from
// that official page on the date it carries; what the page did not say is left empty.
package programmes

import (
	_ "embed"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

//go:embed programmes.yml
var data []byte

// Programme is one entry of programmes.yml.
type Programme struct {
	Name     string   `yaml:"name" json:"name"`
	Org      string   `yaml:"org" json:"org"`
	URL      string   `yaml:"url" json:"url"`
	Country  string   `yaml:"country" json:"country"` // ISO code, "remote" or "any"
	Kind     string   `yaml:"kind" json:"kind"`       // company, research, open-source, government, fellowship
	Fields   []string `yaml:"fields" json:"fields"`
	Who      string   `yaml:"who" json:"who"`
	Pay      string   `yaml:"pay" json:"pay"` // paid, stipend, unpaid or "" when the page does not say
	Gives    []string `yaml:"gives" json:"gives"`
	Opens    string   `yaml:"opens" json:"opens"`
	Closes   string   `yaml:"closes" json:"closes"`
	Window   string   `yaml:"usual_window" json:"usual_window"`
	Status   string   `yaml:"status" json:"-"` // as the page had it on the day it was checked
	Language string   `yaml:"language" json:"language"`
	Checked  string   `yaml:"checked" json:"checked"`
	Proof    string   `yaml:"proof" json:"proof"`
}

// Parse reads a list of programmes.
func Parse(b []byte) ([]Programme, error) {
	var out []Programme
	err := yaml.Unmarshal(b, &out)
	return out, err
}

// Test replaces the shipped list, so that tests never open the real pages.
var Test []Programme

// All returns the programmes touchgrass ships with.
func All() []Programme {
	if Test != nil {
		return append([]Programme(nil), Test...)
	}
	out, _ := Parse(data) // checked by the package's test
	return out
}

// States a programme can be in today.
const (
	Open     = "open"
	Upcoming = "upcoming"
	Closed   = "closed"
	Unknown  = "unknown"
)

const day = "2006-01-02"

// State works out where a programme stands today from its dates; without dates it can
// only repeat what the page said when it was checked, and says nothing once that is old.
func (p Programme) State(now time.Time) string {
	today := now.Format(day)
	if p.Closes != "" && p.Closes < today {
		return Closed
	}
	if p.Opens != "" && p.Opens > today {
		return Upcoming
	}
	if p.Closes != "" && (p.Opens != "" || p.Status == "open" || p.Status == "rolling") {
		return Open
	}
	checked, err := time.Parse(day, p.Checked)
	if err != nil || now.Sub(checked) > 120*24*time.Hour {
		return Unknown
	}
	switch p.Status {
	case "open", "rolling":
		return Open
	case "upcoming", "closed":
		return p.Status
	}
	return Unknown
}

// Sort puts what can be applied to first: the nearest deadline, then open without one,
// then what opens next.
func Sort(ps []Programme, now time.Time) {
	rank := map[string]int{Open: 0, Upcoming: 1, Unknown: 2, Closed: 3}
	sort.SliceStable(ps, func(i, k int) bool {
		x, y := ps[i], ps[k]
		if a, b := rank[x.State(now)], rank[y.State(now)]; a != b {
			return a < b
		}
		dx, dy := x.Closes, y.Closes
		if x.State(now) == Upcoming {
			dx, dy = x.Opens, y.Opens
		}
		if (dx == "") != (dy == "") {
			return dx != ""
		}
		if dx != dy {
			return dx < dy
		}
		return strings.ToLower(x.Name) < strings.ToLower(y.Name)
	})
}

// Key identifies a programme by its page.
func (p Programme) Key() string { return strings.TrimRight(strings.ToLower(p.URL), "/") }

// Validate lists what is wrong with an entry, for the test and for contributors.
func (p Programme) Validate() error {
	oneOf := func(field, v string, allowed ...string) error {
		if !slices.Contains(allowed, v) {
			return fmt.Errorf("%s: %s is %q, not one of %s", p.Name, field, v, strings.Join(allowed, ", "))
		}
		return nil
	}
	if p.Name == "" || p.Org == "" || !strings.HasPrefix(p.URL, "http") {
		return fmt.Errorf("%q needs a name, an org and a url", p.Name)
	}
	if err := oneOf("kind", p.Kind, "company", "research", "open-source", "government", "fellowship"); err != nil {
		return err
	}
	if err := oneOf("status", p.Status, "open", "closed", "upcoming", "rolling", "unknown"); err != nil {
		return err
	}
	if err := oneOf("pay", p.Pay, "", "paid", "stipend", "unpaid"); err != nil {
		return err
	}
	for _, g := range p.Gives {
		if err := oneOf("gives", g, "visa", "housing", "flights", "meals", "insurance"); err != nil {
			return err
		}
	}
	for _, d := range []string{p.Opens, p.Closes} {
		if _, err := time.Parse(day, d); d != "" && err != nil {
			return fmt.Errorf("%s: %q is not a date like 2027-01-31", p.Name, d)
		}
	}
	if _, err := time.Parse(day, p.Checked); err != nil {
		return fmt.Errorf("%s: checked must be a date like 2027-01-31", p.Name)
	}
	if len(p.Gives) > 0 && p.Proof == "" {
		return fmt.Errorf("%s: say in proof where the page states what it gives", p.Name)
	}
	return nil
}

// ---------- watching the pages ----------

var (
	about   = regexp.MustCompile(`(?i)\b(appl(y|ications?|icants?)|deadline|clos(es?|ed|ing)|open(s|ed|ing)?|20[2-3]\d|batch|cohort|intake)\b|募集|締切|応募|エントリー`)
	split   = regexp.MustCompile(`[\n。!?]+|\.\s+`)
	numbers = regexp.MustCompile(`\s+`)
)

// Notice is what a page says about applying: its lines that mention applying, dates or
// deadlines. Two readings of a page with the same notice mean nothing changed that matters.
func Notice(html string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range split.Split(textutil.HTMLToText(html), -1) {
		line = strings.TrimSpace(numbers.ReplaceAllString(line, " "))
		if len(line) < 8 || len(line) > 400 || !about.MatchString(line) || seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	sort.Strings(out)
	return out
}

// Changed returns a line of the new notice that the old one lacked, or "" when they agree.
func Changed(old, now []string) string {
	have := map[string]bool{}
	for _, l := range old {
		have[l] = true
	}
	for _, l := range now {
		if !have[l] {
			return l
		}
	}
	return ""
}
