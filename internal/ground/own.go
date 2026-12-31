// Package ground makes sure that a text says nothing about the user which they did not say
// themselves.
//
// Looking for lies in a finished text always misses some: a checker knows the kinds of untruth
// somebody thought of. This package goes the other way. A tailored CV is put together again from
// the lines of the user's own CV, whatever the AI returned, so an invented line has no way in.
// In a letter a sentence about the user stays only when it is, word for word, one of their own
// lines (see Text). Everything else is left out and named.
package ground

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/places"
	"golang.org/x/text/unicode/norm"
)

// unit is the smallest piece of a CV that is kept or left out as a whole: a bullet with what
// hangs below it, or a paragraph.
type unit struct {
	leans bool   // it speaks of the line above ("This cut costs by 10%"), so it never stands alone
	limit bool   // it takes something back ("However, it was shut down"): the line above never goes without it
	under int    // 1 + the line ending in ":" that says what this one is ("I only took notes:"), 0 for none
	note  bool   // it stands between a heading and its first bullet, and says what kind of job it was
	stays bool   // it does not begin with something done ("Unpaid, two weeks"), so it may limit the rest and is never left out
	below string // the line without a mark that stands above it in the same group: a job without dates, a level of skill
	raw   string
	key   string
	words map[string]bool
	list  *list // a line of skills, whose items may change places
	entry int   // index in section.entries, -1 for none
}

type entry struct {
	head  string // the heading and the line of dates below it
	key   string
	words map[string]bool
	units []unit
	up    int // 1 + the entry this one is a part of (#### below ###), 0 for none
	level int
}

type section struct {
	job     bool // a job with dates stands in a section of another name, so it is never dropped
	loose   bool // it is not certain where one job ends and the next begins, so nothing in here moves
	head    string
	units   []unit // what stands before the first entry
	entries []entry
}

// Own is what the user said about themselves.
type Own struct {
	raw      string
	contact  string // everything above the first section
	sections []section
	facts    []Fact
	forms    map[string]string // every sentence that may be said about the user, by its key
	pieces   map[string]piece  // the same for every quote that may be printed
	wish     *wisher
	lang     string
	flat     bool // a CV without headings
	still    bool // a CV whose sections are in doubt: it is used as it is
	mute     bool // a remark somewhere in it limits lines elsewhere ("All roles above were unpaid"), so no line is told alone
}

// Fact is one line of the user's, and how a letter may say it.
type Fact struct {
	Line string // as it stands in the CV
	Say  string // quoted, with the heading it stands under and the lines of the same job that limit it
}

// under is where a line stands: its heading, and the lines of the same job that say what kind of
// job it was ("Unpaid, two weeks"). Those are printed whenever another line of it is.
type under struct {
	head  string
	notes []string
}

func (u under) quote(line string) string {
	return quote(strings.Join(append([]string{u.head}, u.notes...), ", "), line)
}

// piece is what a printed quote is made of.
type piece struct {
	under
	line string
	note bool     // it is itself one of the limiting lines
	rows []string // the lines it is made of, when they only make sense together
}

var (
	bulletRe  = regexp.MustCompile(`^(\s*)(?:[-*•+]|\d+[.)])\s+`)
	otherMark = regexp.MustCompile(`^(\s*)[▪◦‣➢➤●○■□–—·∙\x{F0B7}\x{F0A7}]\s+`)
	numbered  = regexp.MustCompile(`^(\s*)\d+[.)]\s+`)
	italics   = regexp.MustCompile(`(^|[\s(])\*([^*\s](?:[^*]*[^*\s])?)\*`)
	starred   = regexp.MustCompile(`([\pL\d])\*`)
	minus     = regexp.MustCompile(`(^|[\s(])[–−—](\d)`)
	emoji     = regexp.MustCompile(`[\x{1F000}-\x{1FAFF}\x{2600}-\x{27BF}\x{FE0F}\x{200D}\x{20E3}]`)
	boldHead  = regexp.MustCompile(`^\*\*[^*]+\*\*`)
	labelLine = regexp.MustCompile(`^\*\*[^*]+(?::\*\*|\*\*\s*:)`)
	skillSec  = regexp.MustCompile(`(?i)skill|tech|tool|stack|language|kompeten|kenntnis|sprach|comp[ée]ten|langue|habilidad|idioma|lingu|umiej|スキル|言語`)
	keepSec   = regexp.MustCompile(`(?i)experience|employment|\bwork|career|education|studies|\bstudy\b|ausbildung|bildung|erfahrung|werdegang|formation|parcours|exp[ée]rience|experiencia|educaci|forma[çc]|istruzione|esperienz|opleiding|ervaring|wykszta|do[śs]wiad|職|学歴`)
	linkRe    = regexp.MustCompile(`\[([^\]]*)\]\(([^)]*)\)`)
)

// plain takes the Markdown marks out of a line. A star behind a word stays: A* is a grade.
func plain(s string) string {
	s = linkRe.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "__", "", "`", "", "\\", "").Replace(s)
	s = starred.ReplaceAllString(italics.ReplaceAllString(s, "$1$2"), "$1\x01")
	s = strings.Join(strings.Fields(strings.Trim(strings.TrimSpace(s), "*_")), " ")
	return strings.ReplaceAll(s, "\x01", "*")
}

// tokens are the words of a text in small letters. Signs that change a meaning (C++, C#, 40%,
// 1.5, .5, -3, A*) stay, the ones that writers change without meaning anything by it go.
func tokens(s string) []string {
	s = norm.NFC.String(strings.ToLower(plain(s)))
	s = minus.ReplaceAllString(emoji.ReplaceAllString(s, " "), "$1-$2")
	s = starred.ReplaceAllString(s, "$1\x01")
	s = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, "„", `"`, "«", `"`, "»", `"`, "—", " ", "–", " ", "−", " ", "→", " ", "\u2010", "-", "\u2011", "-", "\u00a0", " ", "\u200b", "", "…", " ").Replace(s)
	var out []string
	for _, w := range strings.Fields(s) {
		if m := inBrackets.FindString(w); m != "" { // (5%) in a list of results is a loss
			out = append(out, m)
			continue
		}
		w = strings.TrimRight(w, `.,;:!?"'()[]{}*_|·•`)
		w = strings.TrimLeft(w, `,;:!?"'()[]{}*_|·•`)
		if len(w) > 1 && w[0] == '.' && (w[1] < '0' || w[1] > '9') {
			w = strings.TrimLeft(w, `.`)
		}
		if w != "" && w != "-" && w != "/" && w != "&" && w != "." {
			out = append(out, strings.ReplaceAll(w, "\x01", "*"))
		}
	}
	return out
}

var inBrackets = regexp.MustCompile(`^\([\d.,]+%?\)`)

func key(s string) string { return strings.Join(tokens(s), " ") }

var small = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an and the of to in on at for with by from as or is are was were be been it its this that i my we our into via using used use per`) {
		small[w] = true
	}
}

// stems are the words of a text that carry meaning, without their endings.
func stems(s string) map[string]bool {
	out := map[string]bool{}
	for _, t := range tokens(s) {
		if !small[t] {
			out[stem(t)] = true
		}
	}
	return out
}

func stem(w string) string {
	r := []rune(w)
	if len(r) > 5 && unicode.IsLetter(r[len(r)-1]) {
		for _, end := range []string{"ingly", "ings", "ing", "ies", "ied", "ed", "es", "er", "ers", "ly", "s"} {
			if strings.HasSuffix(w, end) && len(r)-len(end) >= 4 {
				return strings.TrimSuffix(strings.TrimSuffix(w, end), "e")
			}
		}
		return strings.TrimSuffix(w, "e")
	}
	return w
}

func isHead(line string) bool {
	// "**Data Engineer** at Acme" opens a job; "**Python:** 5 years" and a bold word at the start
	// of a sentence do not.
	return strings.HasPrefix(line, "### ") || boldHead.MatchString(line) && !labelLine.MatchString(line) && len(line) < 160 && !strings.HasSuffix(line, ".")
}

const sectionWords = `(?:(?:work|professional|relevant|employment|volunteer(?:ing)?|teaching|research|other|additional|further|key|core|technical|personal|academic|career|selected|side)\s+(?:and\s+)?)?(?:where i(?:'ve| have) worked|my (?:work|jobs|experience|career)(?: so far)?|what i(?:'ve| have) done|papers|distinctions|certificados|publicaciones|herramientas|divers|dipl[ôo]mes|studies|study|competitions?|registrations?|tickets|community|voluntary|software|computer skills|key facts|free time|experiences?|employment(?: history)?|work(?: history)?|history|career|education|qualifications|training|skills|competenc(?:es|ies)|languages|projects|volunteering|volunteer work|summary|profile|objective|about(?: me)?|achievements|awards|honou?rs|certifications?|certificates|licen[sc]es|publications|interests|hobbies|references|goals|courses|activities|memberships|background|berufserfahrung|ausbildung|kenntnisse|sprachen|ehrenamt|formation|comp[ée]tences|langues|experiencia|educaci[óo]n|idiomas|habilidades)(?: (?:and|&) [a-z ]{3,24})?`

var (
	knownSec = regexp.MustCompile(`(?i)^` + sectionWords + `\s*:?$`)
	capitals = regexp.MustCompile(`^[\p{Lu} &/'’-]{5,40}:?$`)
	span     = regexp.MustCompile(`(?i)(?:19|20)\d\d\)?\s*(?:-|–|—|to|bis)+\s*(?:\pL{3,9}\.? )?(?:(?:19|20)\d\d|present|now|current|today|date|heute|\d\d\b)|(?:until|till|since) now|(?:19|20)\d\d\s*(?:à|a|al|do|bis|t/m|till|until|-|–|—)\s*(?:\pL{3,9}\.? )?(?:(?:19|20)\d\d|date|ce jour|aujourd'hui|hoy|heute)|\b(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]* ?'?\d\d\s*(?:-|–|—|to)\s*(?:(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]* ?'?\d\d|present|now)|(?:^|[,(|·\t]\s*)(?:spring|summer|autumn|fall|winter) (?:19|20)\d\d|(?:19|20)\d\d\)?\s*(?:-|–|—|to|until|till)+\s*\pL{3,9}\.? (?:19|20)\d\d|[,(|·]\s*(?:\pL{3,9}\.? )?(?:19|20)\d\d\)?\s*$`)
)

// quote is a line of the CV as a letter prints it when it can't be said with "I".
func quote(head, line string) string {
	line = "“" + oneQuote.Replace(strings.TrimRight(line, " .")) + "”"
	if head = strings.TrimSpace(head); head != "" {
		return "From my CV, “" + oneQuote.Replace(head) + "”: " + line
	}
	return "From my CV: " + line
}

// tidy brings the many ways of writing a CV to one: "## " for a section, "- " for a bullet, and a
// job that is itself a bullet becomes a heading. It changes marks, never words.
func tidy(md string) []string {
	ls := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	for i := 1; i < len(ls); i++ { // a heading underlined with = or -
		if t := strings.TrimSpace(ls[i]); len(t) >= 3 && (strings.Trim(t, "=") == "" || strings.Trim(t, "-") == "") {
			if up := strings.TrimSpace(ls[i-1]); up != "" && len(up) < 80 && !strings.HasPrefix(up, "#") && !strings.HasPrefix(up, "|") && !bulletRe.MatchString(up) && (i < 2 || strings.TrimSpace(ls[i-2]) == "") {
				ls[i-1], ls[i] = map[bool]string{true: "# ", false: "## "}[t[0] == '=']+up, ""
			}
		}
	}
	tops, subs := 0, false
	for _, l := range ls {
		if strings.HasPrefix(l, "# ") {
			tops++
		}
		subs = subs || tops > 1 && strings.HasPrefix(l, "## ")
	}
	for i := range ls { // "# Experience" and "## Nurse, City Hospital": the jobs go one down
		if tops > 1 && subs && strings.HasPrefix(ls[i], "##") {
			ls[i] = "#" + ls[i]
		}
	}
	two, three := false, false
	for _, l := range ls {
		two = two || strings.HasPrefix(l, "## ")
		three = three || strings.HasPrefix(l, "### ") && knownSec.MatchString(plain(l[4:]))
	}
	for i := range ls { // sections written with three marks: every heading goes one up
		if !two && three && strings.HasPrefix(ls[i], "###") {
			ls[i] = ls[i][1:]
		}
	}
	arrows, others := 0, false // "> Ran the till" is a point where nothing else marks one, and somebody else's praise where something does
	for _, l := range ls {
		if strings.HasPrefix(strings.TrimSpace(l), "> ") {
			arrows++
		}
		others = others || bulletRe.MatchString(l) || otherMark.MatchString(l)
	}
	for i, l := range ls {
		if arrows > 3 && !others && strings.HasPrefix(strings.TrimSpace(l), "> ") {
			ls[i] = strings.Replace(l, ">", "-", 1)
		}
	}
	hashes, name, prevNumber := false, false, false
	for _, l := range ls {
		hashes = hashes || strings.HasPrefix(strings.TrimSpace(l), "#")
	}
	sections := false
	for i, l := range ls {
		l = strings.TrimRight(l, " \t")
		t := strings.TrimSpace(l)
		if m := otherMark.FindStringSubmatchIndex(l); m != nil {
			l = l[:m[3]] + "- " + l[m[1]:]
		}
		number := numbered.MatchString(l)
		if number && (prevNumber || i+1 < len(ls) && numbered.MatchString(ls[i+1])) {
			l = numbered.ReplaceAllString(l, "$1- ")
		}
		prevNumber = number
		switch {
		case strings.HasPrefix(t, "# "):
			if h := plain(t[2:]); sections || name || knownSec.MatchString(h) {
				l = "## " + t[2:]
			}
			name = true
		case strings.HasPrefix(t, "#"):
		case knownSec.MatchString(plain(t)) && (!hashes || !two && strings.HasPrefix(t, "**")), !hashes && name && capitals.MatchString(plain(t)) && (plainHead(plain(t)) || keepSec.MatchString(t) || !datedBelow(ls, i)):
			l = "## " + plain(t)
		case t != "":
			name = true // the first line of a CV without headings is the name, even in capitals
		}
		sections = sections || strings.HasPrefix(strings.TrimSpace(l), "## ")
		ls[i] = l
	}
	made := map[int]bool{}
	for i := 0; i < len(ls); i++ { // "- **Acme**, Nurse, 2020 - 2024" with bullets below it
		b := bulletRe.FindStringSubmatchIndex(ls[i])
		if b == nil || !span.MatchString(ls[i]) || i+1 >= len(ls) {
			continue
		}
		in := bulletRe.FindStringSubmatch(ls[i+1])
		if in == nil || len(in[1]) < b[3]-b[2]+2 {
			continue
		}
		made[i], ls[i] = true, ls[i][b[1]:]
		for k := i + 1; k < len(ls) && len(ls[k])-len(strings.TrimLeft(ls[k], " \t")) >= len(in[1]); k++ {
			ls[k] = ls[k][len(in[1]):]
		}
	}
	for i := range ls { // "- **Museum Night** — steward" beside them is one as well, with or without lines of its own
		if m := bulletRe.FindStringIndex(ls[i]); m != nil && boldHead.MatchString(ls[i][m[1]:]) && !labelLine.MatchString(ls[i][m[1]:]) {
			for k := i - 1; k >= 0 && !strings.HasPrefix(ls[k], "#"); k-- {
				if made[k] {
					ls[i] = "\n" + ls[i][m[1]:]
					break
				}
			}
		}
	}
	ls = strings.Split(strings.Join(ls, "\n"), "\n")
	return bulleted(ls)
}

// bulleted gives a mark to the lines below a job in a CV that uses none: a line with dates, then
// one line for each thing done.
var rangeRe = regexp.MustCompile(`(?i)(?:19|20)\d\d\)?\s*(?:-|–|—|to|until|till|bis|à)|\b(?:present|now|current|today|heute)\b`)

// datedBelow: "OAK DATA" with "Data Analyst, 2021 - 2024" under it is an employer, not a section.
func datedBelow(ls []string, i int) bool {
	for k := i + 1; k < len(ls) && k <= i+3; k++ {
		if t := strings.TrimSpace(ls[k]); t == "" && k > i+1 || bulletRe.MatchString(ls[k]) {
			return false
		} else if rangeRe.MatchString(plain(t)) {
			return true
		}
	}
	return false
}

func bulleted(ls []string) []string {
	for _, l := range ls {
		if bulletRe.MatchString(l) {
			return ls // this CV marks its bullets
		}
	}
	sec := ""
	for i := 0; i < len(ls); i++ {
		if strings.HasPrefix(ls[i], "## ") {
			sec = ls[i]
		}
		if t := plain(ls[i]); t != "" && !strings.HasPrefix(ls[i], "#") && listSec.MatchString(sec) && !keepSec.MatchString(sec) && len(t) <= 110 && unicode.IsUpper([]rune(t)[0]) && !sentenceLike(t) && !strings.HasSuffix(strings.TrimSpace(ls[i-1]), ",") {
			ls[i] = "- " + t
			continue
		}
		if t := plain(ls[i]); t == "" || strings.HasPrefix(ls[i], "#") || strings.HasPrefix(ls[i], "|") || skillSec.MatchString(sec) || !span.MatchString(t) || len(t) > 160 || sentenceLike(t) {
			continue
		}
		at := indent(ls[i])
		for k := i + 1; k < len(ls) && strings.TrimSpace(ls[k]) != "" && !strings.HasPrefix(ls[k], "#"); k++ {
			if indent(ls[k]) < at+2 && (span.MatchString(plain(ls[k])) || yearFirst.MatchString(plain(ls[k]))) { // the next job, without a blank line before it
				if strings.HasPrefix(ls[k-1], "- ") {
					ls[k] = "\n" + ls[k]
				}
				break
			}
			if t := strings.TrimSpace(ls[k]); k == i+1 && townRe.MatchString(plain(t)) && len(strings.Fields(t)) <= 7 && !sentenceLike(t) && say(plain(t), true) == "" {
				// "Oak Data, Leeds" right below the dates belongs to the heading
			} else if c := []rune(plain(t) + " ")[0]; unicode.IsUpper(c) || unicode.IsDigit(c) && len(ls[k-1]) < 60 {
				ls[k] = "- " + t
			} else {
				ls[k] = "  " + t
			}
			i = k
		}
	}
	return strings.Split(strings.Join(ls, "\n"), "\n")
}

var yearFirst = regexp.MustCompile(`^(?:\d\d?[./])?(?:19|20)\d\d\b`)

// levelRe: "Japanese | native" is a line of its own, not the heading of the next one.
var levelRe = regexp.MustCompile(`\S(?:\s+[|–—-]\s+|:\s+)\S`)

// opens: a job begins here although no section has: "**Barista, Copper Kettle** (2022 to 2024)"
// with bullets below it, right after the name.
func opens(ls []string, i int) bool {
	l := strings.TrimSpace(ls[i])
	if l == "" || bulletRe.MatchString(ls[i]) || strings.HasPrefix(l, "# ") {
		return false
	}
	if headless(ls, i, false) > 0 {
		return true
	}
	for k := i + 1; isHead(l) && k < len(ls) && k <= i+3; k++ {
		if bulletRe.MatchString(ls[k]) {
			return true
		}
	}
	return false
}

// headless: a line without heading marks that opens a job all the same, because dates or a kind
// of work stand in it and bullets follow. It gives the number of lines it is made of.
func headless(ls []string, i int, started bool) int {
	n, dated := 0, false
	for ; i+n < len(ls); n++ {
		l := strings.TrimSpace(ls[i+n])
		if l == "" || strings.HasPrefix(l, "#") || bulletRe.MatchString(ls[i+n]) {
			break
		}
		if len(l) > 160 || sentenceLike(l) || strings.HasSuffix(l, ":") {
			return 0
		}
		dated = dated || span.MatchString(plain(l)) || started && (years.MatchString(l) || statusRe.MatchString(l))
	}
	k := i + n
	for k < len(ls) && strings.TrimSpace(ls[k]) == "" {
		k++
	}
	if n == 0 || n > 4 || !dated || k >= len(ls) || !bulletRe.MatchString(ls[k]) {
		return 0
	}
	return n
}

// parse reads Markdown into sections, entries and units.
func parse(md string) (contact string, out []section) {
	var top []string
	inUnit, inHead := false, false // whether the next plain line continues the one before
	add := func(sec *section, raw string) {
		u := unit{raw: raw, entry: len(sec.entries) - 1}
		if u.entry >= 0 {
			e := &sec.entries[u.entry]
			u.note = len(e.units) == 0 && !bulletRe.MatchString(raw) || len(e.units) > 0 && e.units[len(e.units)-1].note && !bulletRe.MatchString(raw)
			e.units = append(e.units, u)
		} else {
			sec.units = append(sec.units, u)
		}
	}
	last := func(sec *section) *unit {
		us := &sec.units
		if n := len(sec.entries); n > 0 {
			us = &sec.entries[n-1].units
		}
		return &(*us)[len(*us)-1]
	}
	ls := tidy(md)
	for i := 0; i < len(ls); i++ {
		line := ls[i]
		l := strings.TrimSpace(line)
		rule := strings.Trim(l, "-*_") == "" && len(l) >= 3
		if len(out) == 0 && len(top) > 0 && opens(ls, i) {
			out = append(out, section{head: "##"})
		}
		switch {
		case strings.HasPrefix(l, "## ") || l == "##":
			out = append(out, section{head: l})
			inUnit, inHead = false, false
		case len(out) == 0:
			if !rule {
				top = append(top, line)
			}
		case l == "" || rule:
			inUnit = false
			if n := len(out[len(out)-1].entries); inHead && n > 0 && strings.Contains(out[len(out)-1].entries[n-1].head, "\n") {
				inHead = false
			}
		default:
			sec := &out[len(out)-1]
			b := bulletRe.FindStringSubmatch(line)
			skills := skillSec.MatchString(sec.head)
			opened := len(sec.entries) == 0 || len(sec.entries[len(sec.entries)-1].units) > 0 // the job above has its lines already
			n := 0
			if b == nil && inUnit && !skills && line == l && bulletRe.MatchString(last(sec).raw) && unicode.IsUpper([]rune(plain(l) + " ")[0]) && !strings.HasPrefix(l, "|") {
				if k := glued(ls, i); k > 0 { // the next job, right below the last bullet of the one before
					sec.loose, n = true, k
				}
			}
			if n == 0 && b == nil && !skills && !inHead && opened && !strings.HasPrefix(l, "#") && (!inUnit || span.MatchString(plain(l)) && unicode.IsUpper([]rune(plain(l) + " ")[0])) {
				n = headless(ls, i, !inUnit)
			}
			switch {
			case n > 0:
				e := entry{head: strings.Join(ls[i:i+n], "\n"), level: 9}
				e.up = nested(sec.entries, e.head)
				sec.entries = append(sec.entries, e)
				i += n - 1
				inUnit, inHead = false, false
			case b == nil && (strings.HasPrefix(l, "#") || !skills && isHead(l)):
				e := entry{head: l, level: len(l) - len(strings.TrimLeft(l, "#"))}
				if e.level == 0 {
					e.level = 9
				}
				if e.level == 9 {
					e.up = nested(sec.entries, l)
				}
				for k := len(sec.entries) - 1; k >= 0 && e.up == 0 && e.level < 9; k-- {
					if sec.entries[k].level < e.level {
						e.up = k + 1
					}
				}
				sec.entries = append(sec.entries, e)
				inUnit, inHead = false, true
			case b != nil && inUnit && bulletRe.MatchString(last(sec).raw) && len(b[1]) >= 2+len(bulletRe.FindStringSubmatch(last(sec).raw)[1]): // a bullet below a bullet belongs to it
				last(sec).raw += "\n" + line
			case b != nil:
				add(sec, line)
				inUnit, inHead = true, false
			case inHead && len(l) <= 160 && !sentenceLike(l): // the line of dates and place
				sec.entries[len(sec.entries)-1].head += "\n" + l
			case inUnit && !labelLine.MatchString(l) && (!skills || bulletRe.MatchString(last(sec).raw) && line != l || strings.HasSuffix(last(sec).raw, ",")):
				last(sec).raw += "\n" + line
			default:
				add(sec, line)
				inUnit, inHead = true, false
			}
		}
	}
	for i := range out {
		sec := &out[i]
		finish := func(us []unit, inEntry bool) {
			under, below := 0, ""
			for k := range us {
				m := marks(us[k].raw)
				if bullet := bulletRe.MatchString(us[k].raw); !bullet && !us[k].note && k+1 < len(us) && len(strings.Fields(m)) <= 14 {
					below = m
				} else if !bullet {
					below = ""
				} else {
					us[k].below = below
				}
				if k > 0 && !bulletRe.MatchString(us[k].raw) && !inEntry && (listSec.MatchString(sec.head) || skillSec.MatchString(sec.head)) && strings.Contains(m, ",") { // "Beginner" and below it "Kubernetes, Helm"
					if up := marks(us[k-1].raw); !bulletRe.MatchString(us[k-1].raw) && !strings.Contains(up, ",") && !levelRe.MatchString(up) && len(strings.Fields(up)) <= 4 {
						us[k].below = up
					}
				}
				us[k].stays = inEntry && (say(m, true) == "" || aside(m))
				us[k].leans = k > 0 && leansRe.MatchString(m)
				if r := repeats.FindStringSubmatch(m); k > 0 && r != nil && us[k-1].words[stem(strings.ToLower(r[1]))] && us[k-1].key != "" { // "Won the prize", "Returned the prize when …"
					us[k].limit = true
				}
				us[k].limit = us[k].limit || k > 0 && (limitRe.MatchString(m) || takesBack.MatchString(m) || us[k].stays && bulletRe.MatchString(us[k].raw) && theRe.MatchString(m))
				us[k].leans = us[k].leans || us[k].limit
				opens := strings.HasSuffix(m, ":") || inEntry && k+1 < len(us) && opener.MatchString(m)
				if !bulletRe.MatchString(us[k].raw) && !opens {
					under = 0
				}
				if opens {
					under = 0
					if !neutral.MatchString(m) {
						under = k + 1
					}
				} else {
					us[k].under = under
				}
				us[k].key, us[k].words = key(m), stems(m)
				if skillSec.MatchString(sec.head) {
					us[k].list = readList(us[k].raw)
				}
			}
		}
		finish(sec.units, false)
		for k := range sec.entries {
			e := &sec.entries[k]
			e.key, e.words = key(strings.ReplaceAll(e.head, "#", "")), stems(strings.ReplaceAll(e.head, "#", ""))
			finish(e.units, true)
		}
		if !keepSec.MatchString(sec.head) && strings.TrimSpace(sec.head) != "##" && (len(sec.units) > 0 || !weakRe.MatchString(sec.head) && !kindRe.MatchString(sec.head)) { // a volunteer job under "Volunteering" may be left out
			dated := func(s string) bool {
				l := plain(strings.TrimLeft(strings.SplitN(strings.TrimSpace(s), "\n", 2)[0], "# "))
				return !bulletRe.MatchString(s) && rangeRe.MatchString(l) && cv.NamesAJob(l) && !sentenceLike(l)
			}
			sec.job = slices.ContainsFunc(sec.units, func(u unit) bool { return dated(u.raw) }) || slices.ContainsFunc(sec.entries, func(e entry) bool { return dated(e.head) })
		}
		sec.loose = sec.loose || sec.job || doubtful(*sec)
	}
	return strings.TrimSpace(strings.Join(top, "\n")), out
}

var (
	leansRe = regexp.MustCompile(`(?i)^(?:(?:result|outcome|impact|effect)s?:|(?:this|that|these|those|it|its|they|also|the same|as a result|as such|here|there|both|which|thereby|again|the (?:former|latter)|dies\w*|dadurch|cel(?:a|ui)|cette?|est[oa]s?|iss?o)\b)`)
	// A job of a special kind: "At Acme, I …" would keep that to itself.
	statusRe = regexp.MustCompile(`(?i)volunt|intern\b|internship|trainee|apprentic|contract|freelanc|part[- ]time|temporary|acting|interim|agency|student|simulation|virtual|trial|unpaid|shadow|placement|secondment|observer|visit|work experience|campus|ehrenamt|praktik|werkstudent|stagiaire|b[ée]n[ée]vol|becari|est[áa]gi|staż|project|university|college|school`)
	// The same for a line among the bullets, where "student" and "project" are everyday words.
	kindRe = regexp.MustCompile(`(?i)\b(?:interns?|internship|trainee|apprentic\w*|temporary|fixed[- ]term|freelanc\w*|part[- ]time|interim|placement|secondment|praktik\w*|stagiaire)\b`)
	// Of these the work itself was of another kind: "I managed 40 helpers" alone would hide it.
	weakRe  = regexp.MustCompile(`(?i)volunt|ehrenamt|b[ée]n[ée]vol|simulation|virtual|trial|shadow|observer|\bvisit|unpaid|work experience|coursework|(?:group|team) (?:project|of|work)|campus`)
	theRe   = regexp.MustCompile(`(?i)^(?:the|a|an|team|my|our)\b`)
	limitRe = regexp.MustCompile(`(?i)^(?:however|but|later|until|although|though|unfortunately|sadly|note|not|never|only|aber|jedoch|mais|cependant|pero|sin embargo|mas|por[ée]m)\b`)
	// A line that takes back or limits what the rest of it says; its sentences stay together.
	partly   = regexp.MustCompile(`(?i)\b(?:acting|unpaid|groups?|teams? of|my (?:part|role|share)|shadow\w*|cover(?:ing)? for|shut|closed down|expired|lapsed|withdrew|withdrawn|dropped|loss|abgebrochen|nur|vertretung|nicht|kein\w*|but|however|not|n't|only|never|until|although|though|later|unless|except|without|planned|failed|almost|nearly|expected|incomplete|unfinished|left|stopped|cancell?ed|declined|rejected)\b`)
	workHead = regexp.MustCompile(`(?i)\bwork experience\b`)
	listSec  = regexp.MustCompile(`(?i)certif|zertif|licen[sc]|award|honou?r|course|training|interest|hobb|membership|publication`)
	neutral  = regexp.MustCompile(`(?i)^(?:(?:key|main|selected|some|notable|core|my|major|recent|relevant)\s+)*(?:achievements?|responsibilit(?:y|ies)|duties|highlights?|projects?|tasks?|results?|skills?|technolog(?:y|ies)|tools?|accomplishments?|contributions?|work|role|clients?|stack|deliverables?|aufgaben|erfolge|missions?|r[ée]alisations?)(?:\s+(?:include|included|and \w+))?\s*:$`)
	// Sections whose lines are facts. A line under "Goals" or "Tools I have only read about" is not one.
	factSec  = regexp.MustCompile(`(?i)project|volunt|ehrenamt|b[ée]n[ée]vol|award|honou?r|certif|zertif|licen[sc]|publicat|summary|profil|\babout\b|achieve|training|course|leadership|activit|interest|hobb|military|service|member|affiliat|portfolio|research|teaching|highlight|qualif|background|history|positions?|roles?|patent|talk|speak|conference|open source|competition|strength|expertise|competen|clinical|practice|internship|placement|exhibit|perform|resumen|perfil|prix|premio|wolontari|key`)
	wishSec  = regexp.MustCompile(`(?i)\b(?:goals?|aspir\w*|plans?|planned|future|want|wish\w*|hope\w*|objectives?|targets?|references?|referees?|learning|to learn|next|only|never|not|read about|exposure|looking for|ziele?|objectifs?|objetivos?)\b`)
	eduSec   = regexp.MustCompile(`(?i)education|studies|\bstudy\b|academic|ausbildung|bildung|studium|formation|[ée]tudes|educaci|forma[çc]|istruzione|opleiding|wykszta|qualif|学歴`)
	learning = regexp.MustCompile(`(?i)\b(?:learning|basics?|some|familiar|beginner|exposure|currently|studying|limited|knowledge|working|fluent|native|experience\w*|years?|good|strong|advanced|intermediate|no|not|with|in|of|for|using|lernend|grundkenntnisse)\b`)
)

var (
	years = regexp.MustCompile(`(?:19|20)\d\d`)
	// Signs that say something: not passed, still open, two stars of five.
	signRe = regexp.MustCompile(`[✗✘✖✕❌❎⛔🚫👎☐☒⬜⬛🔲🔳🚧⏳⌛❓❔⚠★☆⭐🌟●○◐◑◯◻◼□■🔴🟠🟡🟢⚪⚫†‡¹²³⁴⁵⁶⁷⁸⁹]`)
	// A summary is what the user says of themselves, so its name adds nothing.
	sayless = regexp.MustCompile(`(?i)^(?:(?:professional|personal|career|executive) )?(?:summary|profile|about(?: me)?|resumen|perfil|profil|zusammenfassung|resumo)$`)
	// An employer's name, and not what somebody had to do with one ("seconded from Oak Hospital").
	nameRe = regexp.MustCompile(`^[\p{Lu}\d](?:[^\s]*|.* )`)
	// Words that make a heading something else than a job somebody has done.
	unusual = regexp.MustCompile(`(?i)\b(?:from (?:\p{L}+ )?(?:19|20)\d\d|starting|onwards|incoming|future|expected|applied|applying|shortlisted|candidate|applicant|designate|elect|offer\w*|invited|to be|for (?:the )?(?:role|post|job)|former|client|seconded|loan|via|c/o|sold to|taken over|patient|pro bono|honorary|aspiring|unregistered|unqualified|reported|(?:assistant|deputy) to|employer:|role:|dates?:|title:)\b|(?i:employer|company|role|position|title|dates?|period)\s*:`)
	opener  = regexp.MustCompile(`(?i)(?:[,–—-]|\b(?:who|that|which|and|with|by))$|^(?:what|how|things|tasks|seen|watched|observed|by others|others)\b[^\d]{0,60}$`)
	// "All roles above were unpaid", "Projects below: group work".
	harmless = regexp.MustCompile(`(?i)\bnot (?:only|once|just)\b|\bi (?:cared|worked|learn\w*|like|enjoy\w*|start\w*|led|took|kept)\b|^(?:responsible for|teaching|sales|hands-on)\b|\bwithout (?:a single|any)\b|\bstarts? with\b`)
	farRe    = regexp.MustCompile(`(?i)\b(?:above|below)\b(?: ?[:(.,;-]| (?:was|were|are|is|roles?|jobs?|work|projects?|positions?|entries)\b|$)|\b(?:all|every|both|none) (?:of )?(?:the |my |these |those )?(?:\pL+ )?(?:roles?|jobs?|projects?|positions?|placements?|work|entries|certificates?|courses?)\b`)
	footnote = regexp.MustCompile(`[†‡¹²³⁴⁵⁶⁷⁸⁹]|^[^*]*[\pL\d)]\*{1,3}\s*$|^\s*\*{1,3}[\pL(][^*]*$`)
	noNote   = regexp.MustCompile(`\b(?:[ckdm]?m|ft|CO|R)[²³]|\bA\*`) // square metres and the best grade
	health   = regexp.MustCompile(`(?i)^(?:was |been )?(?:diagnosed (?:with|as|adhd|dys\w*|\pL+(?:ic|ia|ed|is))|disabled|injured|hospitali[sz]ed|pregnant|blind|deaf|autistic)\b|\b(?:because of|due to|after|recover\w* from) (?:an? |my )?(?:\pL+ )?(?:illness|accident|injury|surgery|operation|burn-?out|depression)\b|\b(?:my illness|sick leave|chemotherapy)\b`)
	comment  = regexp.MustCompile(`(?s)<!--.*?(?:-->|$)`)
	repeats  = regexp.MustCompile(`(?i)^\pL+(?: \pL+)? the (\pL{4,})`)
)

// clean takes out what a reader of the CV never sees.
func clean(s string) string {
	s = comment.ReplaceAllString(s, "")
	return strings.ReplaceAll(joiner.ReplaceAllString(hidden.ReplaceAllString(s, ""), "$1"), "\u2011", "-")
}

// farRemark: a line of the CV limits lines that stand elsewhere, or two kinds of signs mark its
// points. Then no line can be told alone.
func farRemark(md string) bool {
	kinds, notes, legend := map[string]bool{}, false, regexp.MustCompile(`(?m)^\s*\*{1,3}[\pL(][^*]*$`).MatchString(md)
	for _, l := range strings.Split(md, "\n") {
		t := strings.TrimSpace(l)
		if m := []rune(t); len(m) > 1 && strings.ContainsRune("●○■□◻◼◯☐☑", m[0]) {
			kinds[strings.Repeat(" ", indent(l))+string(m[0])] = true
		}
		p := marks(strings.TrimLeft(t, "# "))
		if strings.HasPrefix(t, "#") || knownSec.MatchString(p) {
			notes = noteSec.MatchString(p)
		} else if notes && (aside(p) || weakRe.MatchString(p) || kindRe.MatchString(p) || partly.MatchString(p)) {
			return true
		}
		if farRe.MatchString(p) && !harmless.MatchString(p) && len(strings.Fields(p)) <= 25 && (aside(p) || weakRe.MatchString(p) || kindRe.MatchString(p) || partly.MatchString(p)) && say(p, true) == "" {
			return true
		}
		if (legend || strings.ContainsAny(t, "†‡¹²³⁴⁵⁶⁷⁸⁹")) && footnote.MatchString(strings.TrimLeft(noNote.ReplaceAllString(strings.ReplaceAll(t, "**", ""), ""), "-•+# ")) && !strings.HasPrefix(t, "* ") {
			return true
		}
	}
	for a := range kinds {
		for b := range kinds {
			if a != b && indent(a) == indent(b) {
				return true
			}
		}
	}
	return false
}

// begun: no year in the heading lies ahead, except as the planned end of what has begun.
func begun(head string) bool {
	ys := years.FindAllString(head, -1)
	return len(ys) == 0 || ys[0] <= strconv.Itoa(time.Now().Year())
}

// plainTitle: a title of everyday words, none of which could tell the reader that the job was of
// another kind. With any other word in it, the title is named.
func plainTitle(t string) bool {
	for _, w := range tokens(t) {
		for _, p := range strings.FieldsFunc(w, func(r rune) bool { return r == '/' || r == '-' }) {
			if !titleWords[p] && !small[p] {
				return false
			}
		}
	}
	return true
}

var titleWords = words(`software data web mobile cloud system systems network security platform product project programme program business sales marketing finance financial account accounts human resources hr customer service support office operations quality test design graphic senior junior lead head chief principal staff general night day team store shop kitchen pastry ward community school primary secondary class classroom full stack front back end frontend backend fullstack machine learning
	engineer developer analyst scientist nurse doctor teacher tutor lecturer manager director officer administrator assistant associate consultant designer architect technician electrician plumber welder carpenter mechanic driver chef cook baker waiter waitress barista cleaner clerk cashier accountant bookkeeper auditor receptionist secretary supervisor coordinator specialist executive representative editor writer journalist translator pharmacist physiotherapist midwife carer care worker operator fitter porter guard buyer planner researcher librarian registrar curator lawyer solicitor paralegal`)

// nested gives the heading a bold one stands under: "**Search engine**" right below
// "### Coursework, six people". A later one that names a job and one more thing may be another
// employer, so it stands for itself.
func nested(es []entry, head string) int {
	n := len(es)
	if n == 0 {
		return 0
	}
	up := es[n-1]
	if up.level < 9 && len(up.units) == 0 {
		return n
	}
	if up.level == 9 && up.up == 0 {
		return 0
	}
	if company, title := employerIn(section{entries: []entry{{head: head}}}, 0); cv.NamesAJob(head) && (company != "" || title == "" && span.MatchString(plain(head))) {
		return 0
	}
	if up.level < 9 {
		return n
	}
	return up.up
}

// glued counts the unmarked lines that stand between two bullets without a blank line and open the
// next job: "Head Chef", "Bistro Zola", "2018 – 2021".
func glued(ls []string, i int) int {
	n := 0
	for ; i+n < len(ls); n++ {
		l := strings.TrimSpace(ls[i+n])
		if l == "" || strings.HasPrefix(l, "#") || bulletRe.MatchString(ls[i+n]) {
			break
		}
		if n == 4 || len(l) > 120 || sentenceLike(l) || !unicode.IsUpper([]rune(plain(l) + " ")[0]) && !years.MatchString(l) {
			return 0
		}
	}
	if i+n >= len(ls) || !bulletRe.MatchString(ls[i+n]) {
		return 0
	}
	return n
}

func sentenceLike(l string) bool {
	return strings.HasSuffix(l, ".") && len(strings.Fields(l)) > 6 && !years.MatchString(l)
}

// marks takes the bullet marks off the lines of a unit.
func marks(raw string) string {
	ls := strings.Split(raw, "\n")
	for i := range ls {
		ls[i] = plain(bulletRe.ReplaceAllString(ls[i], ""))
		if strings.HasPrefix(ls[i], "|") { // a row of a table
			ls[i] = strings.Trim(ls[i], "| ")
		}
	}
	return strings.ReplaceAll(yearEnd.ReplaceAllString(strings.Join(ls, "\n"), "$1; $2"), "\n", " ")
}

// "…, 2018" and below it "Brevet technique": two things, not one. In a line that was only too
// long the extra mark does no harm.
var yearEnd = regexp.MustCompile(`([\pL\d)%])\n(\p{Lu}\p{Ll}|(?:19|20)\d\d)`)

// list is a line such as "**Languages:** Go, Python, SQL".
type list struct {
	before string
	items  []string
	free   int // how many of them, from the first, may change places
}

var labelRe = regexp.MustCompile(`^(\s*(?:[-*•+]\s+)?(?:\*\*[^*]+:\*\*\s*|\*\*[^*]+\*\*\s*:\s*|[\pL /&]{2,30}:\s+)?)(.*)$`)

// readList reads a plain list; nil when changing its order could change what it says.
func readList(raw string) *list {
	m := labelRe.FindStringSubmatch(raw)
	if m == nil || strings.Contains(raw, "\n") || strings.ContainsAny(m[2], ".;|") && !regexp.MustCompile(`^[^;|]*\.?\pL[^;|]*$`).MatchString(m[2]) {
		return nil
	}
	var items []string
	depth, from := 0, 0
	for i, r := range m[2] {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				items, from = append(items, strings.TrimSpace(m[2][from:i])), i+1
			}
		}
	}
	items = append(items, strings.TrimSpace(m[2][from:]))
	if len(items) < 3 || depth != 0 {
		return nil
	}
	for _, x := range items {
		if x == "" || len(strings.Fields(x)) > 5 || regexp.MustCompile(`(?i)^(?:and|or|und|et|y|e|i)\s|\.$|:`).MatchString(x) {
			return nil
		}
	}
	free := len(items)
	for i, x := range items { // "SQL, some Go, Rust": what stands from there on keeps its place
		if learning.MatchString(x) {
			free = i
			break
		}
	}
	if free < 2 || learning.MatchString(m[1]) {
		return nil
	}
	return &list{m[1], items, free}
}

// Read reads the user's own CV, and what else they wrote about themselves, one fact a line.
func Read(md string, more ...string) *Own {
	md = clean(md)
	o := &Own{raw: md, forms: map[string]string{}, pieces: map[string]piece{}, lang: lang.Of(md), mute: farRemark(md)}
	o.contact, o.sections = parse(md)
	if len(o.sections) == 0 { // a CV without headings: every line stands for itself
		_, o.sections = parse("## \n" + md)
		o.contact, o.flat = "", true
	}
	o.still = !o.flat && (o.mute || pasted(md) || unclear(md, o.sections))
	jobs := cv.History(md)
	seen := map[string]bool{}
	kept := func(x string) {
		if k := key(x); k != "" && o.forms[k] == "" {
			o.forms[k] = x
		}
	}
	alias := func(said, printed string) { // what the letter may say, and the words it is printed in
		if k := key(said); k != "" && o.forms[k] == "" {
			o.forms[k] = printed
		}
	}
	put := func(f Fact, forms ...string) {
		if !seen[f.Line] {
			seen[f.Line] = true
			o.facts = append(o.facts, f)
		}
		for _, x := range append(forms, f.Say) {
			kept(x)
		}
	}
	// cite takes in a line with where it stands, and gives the way it is printed.
	cite := func(at under, line string) string {
		say := at.quote(line)
		put(Fact{Line: line, Say: say})
		if o.pieces[key(say)].line == "" {
			o.pieces[key(say)] = piece{under: at, line: line}
		}
		kept(say)
		alias(quote(at.head, line), say)
		for _, n := range at.notes {
			own := quote(at.head, n)
			kept(own)
			if o.pieces[key(own)].line == "" {
				o.pieces[key(own)] = piece{under: under{head: at.head}, line: n, note: true}
			}
		}
		return say
	}
	var leads []string // the ways an AI may name the job a line belongs to; what is printed is the user's
	// add takes a line in. It is always quoted, with the whole heading it stands under: a line that is
	// turned into a sentence with "I" can come to mean something else ("Used by 300 people").
	add := func(line string, at under, now bool) {
		line = strings.TrimSpace(emoji.ReplaceAllString(strings.TrimRight(line, " ."), ""))
		if n := len(tokens(line)); n < 2 || n < 3 && say(line, now) == "" || !wordy(line) || leisure.MatchString(line) && !leisure.MatchString(at.head+": ") || leansRe.MatchString(line) || strings.HasSuffix(line, ":") {
			return
		}
		full := cite(at, line)
		ways := func(line string) {
			for _, x := range []string{say(line, now), "I " + lowerFirst(line)} {
				alias(x, full)
				for _, lead := range leads {
					alias(lead+x, full)
				}
			}
			for _, x := range []string{line, quote("", line), "I was " + lowerFirst(line), "I am " + lowerFirst(line)} {
				alias(x, full)
			}
		}
		ways(line)
		if ss := split(line); len(ss) > 1 { // one sentence of a longer line brings the others along: they may limit it
			for _, x := range ss {
				if x = strings.TrimRight(x, " ."); len(tokens(x)) > 2 && !leansRe.MatchString(x) {
					ways(x)
				}
			}
		}
	}
	headline := func(h string) string {
		var ls []string
		for _, l := range strings.Split(h, "\n") {
			ls = append(ls, plain(strings.TrimLeft(strings.TrimSpace(l), "# ")))
		}
		return strings.Join(ls, ", ")
	}
	sure := map[string]bool{} // told line by line, so not again by block
	bs, inside := blocks(md), map[string]bool{}
	for _, b := range bs { // points that only standing further in marks are read there
		inside[key(b.sec)] = inside[key(b.sec)] || b.inset
	}
	for _, sec := range o.sections {
		head := headline(sec.head)
		if refSec.MatchString(head) {
			sure[key(head)] = true
			continue
		}
		if o.mute || o.still || o.flat || sec.loose || inside[key(head)] { // see blocks
			continue
		}
		had := len(o.facts)
		before := "" // what stands between the section and its first job speaks of all of them
		for _, u := range sec.units {
			if len(sec.entries) > 0 && !neutral.MatchString(marks(u.raw)) && !strings.HasPrefix(strings.TrimSpace(u.raw), "|") {
				before += ", " + strings.TrimRight(marks(u.raw), " .")
			}
		}
		units := func(us []unit, in under, now bool) {
			for k, u := range us {
				line := marks(u.raw)
				if strings.HasPrefix(strings.TrimSpace(u.raw), "|") || strings.HasPrefix(strings.TrimSpace(u.raw), ">") || signRe.MatchString(noNote.ReplaceAllString(u.raw, "")) || health.MatchString(line) {
					continue // a row without its header, somebody else's praise, a line marked "not passed"
				}
				if u.under > 0 || u.limit {
					if u.under > 0 { // "I only took notes:" stays with what it speaks of
						cite(under{strings.TrimPrefix(in.head+", "+strings.TrimRight(marks(us[u.under-1].raw), ":"), ", "), in.notes}, strings.TrimRight(line, " ."))
					}
					continue
				}
				for n := k + 1; n < len(us) && us[n].limit; n++ {
					line = strings.TrimRight(line, " .") + ". " + marks(us[n].raw)
				}
				if hedge(u) {
					continue // it is said together with the heading
				}
				where := in
				if u.below != "" { // "Kitchen porter at Bistro Zola" without dates: it may open a job
					where.head = strings.TrimPrefix(where.head+", "+u.below, ", ")
				}
				add(line, where, now)
				if rows := strings.Split(u.raw, "\n"); len(rows) > 1 && !bulletRe.MatchString(u.raw) { // it stands as it does in the CV
					for k := range rows {
						rows[k] = marks(rows[k])
					}
					k := key(where.quote(strings.TrimRight(line, " .")))
					if p := o.pieces[k]; p.line != "" && len(p.notes) == 0 && key(strings.Join(rows, " ")) == key(p.line) && !slices.ContainsFunc(rows, func(x string) bool { return x == "" || unicode.IsLower([]rune(x)[0]) }) {
						p.rows = rows
						o.pieces[k] = p
						for _, x := range rows {
							alias(quote(p.head, x), o.forms[k])
						}
					}
				}
			}
		}
		named := head // summary lines and jobs need no name of their section
		if sayless.MatchString(head) {
			named = ""
		}
		if !slices.ContainsFunc(sec.units, func(u unit) bool { return aside(marks(u.raw)) }) { // "Both are tutorials from a course"
			units(sec.units, under{head: named}, false)
		}
		if jobSec.MatchString(head) || eduSec.MatchString(head) && plainHead(head) {
			named = ""
		}
		for i, e := range sec.entries {
			full := headline(e.head)
			for up := e.up; up > 0; up = sec.entries[up-1].up {
				full = headline(sec.entries[up-1].head) + ", " + full
			}
			var notes []string
			if !eduSec.MatchString(head) && !slices.ContainsFunc(e.units, func(u unit) bool { return bulletRe.MatchString(u.raw) }) {
				e.units = told(e.units) // a job told in a paragraph
			}
			for _, u := range e.units {
				if m := strings.TrimRight(marks(u.raw), " ."); eduSec.MatchString(head) || hedge(u) && (len(m) <= 160 || !u.note || aside(m)) { // a long word about the company limits nothing
					notes = append(notes, m)
				}
			}
			company, title, now := "", "", goesOn.MatchString(plain(e.head))
			known := jobs
			if known == nil && keepSec.MatchString(head) { // one job that can't be read does not spoil the others
				if one := cv.History("## Experience\n### " + strings.TrimLeft(e.head, "# ")); len(one) == 1 && cv.NamesAJob(one[0].Title) && !cv.NamesAJob(one[0].Company) {
					known = one
				}
			}
			for _, j := range known { // only a name that stands in this heading and in no other job's
				if j.Company != "" && strings.Contains(plain(e.head), j.Company) && (company == "" || company == j.Company) && strings.Contains(plain(e.head), j.Title) && places.Of(j.Company) == "" {
					company, title = j.Company, j.Title
				}
			}
			if company == "" && keepSec.MatchString(head) && !eduSec.MatchString(head) || head == "" && company == "" {
				company, title = employerIn(sec, i)
			}
			// The job is quoted as the user wrote it, dates and all. "At Acme Ltd, I …" is for headings
			// that hold a plain title, an employer and a date, and nothing else.
			in := strings.Trim(strings.TrimPrefix(before, ", ")+": "+full, ": ")
			if named != "" {
				in = named + ": " + in
			}
			lead := undated(strings.ReplaceAll(full, ", , ", ", "))
			part := strings.TrimSpace(partOf.Split(lead, 2)[0])
			isJob := jobSec.MatchString(head) || head == ""
			if len(strings.Join(notes, ", ")) > 600 {
				continue // too much hangs on this job to say it in a letter
			}
			leads = nil
			names := []string{}
			if company != "" {
				names = shorter(company)
				for _, p := range strings.Split(company, ", ") {
					names = append(names, p)
				}
			}
			titles := []string{part, title, lead}
			for _, n := range names {
				leads = append(leads, "At "+n+", ", "At the "+n+", ", "While at "+n+", ", "While working at "+n+", ")
				for _, t := range titles[:2] {
					for _, a := range []string{"", "a ", "an ", "the "} {
						leads = append(leads, "As "+a+t+" at "+n+", ", "As "+a+t+" at the "+n+", ")
					}
				}
			}
			for _, t := range titles {
				for _, a := range []string{"As ", "As a ", "As an ", "As the "} {
					if t != "" && isJob {
						leads = append(leads, a+t+", ")
					}
				}
			}
			units(e.units, under{in, notes}, now)
			leads = nil
			if line := full; len(tokens(line)) > 2 && wordy(line) {
				for _, n := range notes {
					line += ", " + n
				}
				say := cite(under{head: strings.Trim(named+": "+strings.TrimPrefix(before, ", "), ": ")}, line)
				alias(full, say)
				if !isJob {
					continue
				}
				for _, n := range names {
					for _, t := range titles[:2] {
						for _, a := range []string{"", "a ", "an ", "the "} {
							for _, v := range []string{"I am ", "I was ", "I work as ", "I worked as ", "I currently work as ", "I have worked as ", "I am currently ", "Currently, I work as ", "Previously, I worked as ", "Before that, I worked as "} {
								alias(v+a+t+" at "+n, say)
							}
						}
					}
				}
			}
		}
		if len(o.facts) > had {
			sure[key(head)] = true
		}
	}
	for _, b := range bs {
		if o.mute || !(o.still || o.flat || !sure[key(b.sec)]) {
			continue
		}
		at, lines, parts := b.facts()
		for i, line := range lines {
			f := Fact{Line: line, Say: cite(at, line)}
			if rows := parts[i]; len(rows) > 1 { // one block without marks
				p := o.pieces[key(f.Say)]
				p.rows = rows
				if rangeRe.MatchString(rows[0]) && !slices.ContainsFunc(rows[1:], rangeRe.MatchString) { // one job, its dates in the first line
					p.head, p.rows = rows[0], rows[1:]
				}
				o.pieces[key(f.Say)] = p
				for _, x := range rows {
					alias(quote(p.head, x), f.Say)
				}
			}
			leads = nil
			for _, h := range b.head { // "At Oak Data, I …": whatever the AI calls the place, the whole heading is printed
				for _, p := range partOf.Split(h, -1) {
					p = strings.TrimSpace(asideRe.ReplaceAllString(p, ""))
					leads = append(leads, "At "+p+", ", "At the "+p+", ", "As "+p+", ", "As a "+p+", ")
				}
			}
			for _, p := range parts[i] {
				p = strings.TrimRight(p, " .")
				for _, x := range []string{p, quote("", p), say(p, false), "I " + lowerFirst(p)} {
					if len(tokens(x)) < 3 {
						continue
					}
					alias(x, f.Say)
					for _, lead := range leads {
						alias(lead+x, f.Say)
					}
				}
			}
		}
	}
	for _, m := range more {
		for _, l := range strings.Split(m, "\n") {
			for _, s := range split(marks(l)) { // the user's own sentence, so it stands as they wrote it
				s = strings.TrimSpace(s)
				if len(tokens(s)) < 3 {
					continue
				}
				i := say(strings.TrimRight(s, "."), false)
				put(Fact{Line: s, Say: strings.TrimRight(firstOf(i, s), ".")}, s)
			}
		}
	}
	return o
}

var (
	// "Returned all of it after an audit" speaks of the line above.
	takesBack = regexp.MustCompile(`(?i)^\pL+(?: \pL+)? (?:(?:all|most|some|part|half|none) of |both of )?(?:it|them|this|these|those)\b|^(?:gave|handed|passed|turned) .*\bto (?:an?|the|my|another|someone|others)\b`)
	townRe    = regexp.MustCompile(`^[^,|·]{2,60}[,|·] ?\p{Lu}[^,|·]{1,40}(?:, ?\p{Lu}[^,|·]{1,30})?$`)
	legalRe   = regexp.MustCompile(`(?i),?\s+(?:ltd|limited|inc|llc|gmbh|ag|se|kg|b\.?v|n\.?v|s\.?a|s\.?r\.?l|sp\. z o\.o|plc|pty(?: ltd)?|co|corp)\.?$`)
	// Sections whose name has to be said with a line from them.
	namedRe  = regexp.MustCompile(`(?i)interest|hobb|training|practice|course|loisir|interess|intérêt|aficion`)
	jobSec   = regexp.MustCompile(`(?i)^(?:(?:professional|work|working|relevant|other|additional|career|employment|teaching|research|clinical|key|further) )*(?:experiences?|employment(?: history)?|work(?: history)?|history|career(?: history)?|jobs?|where i(?:'ve| have) worked|my (?:work|jobs|experience|career)(?: so far)?|berufserfahrung|werdegang|exp[ée]riences?(?: professionnelles?)?|experiencia(?: laboral| profesional)?|esperienza|werkervaring|experi[êe]ncia(?: profissional)?|do[śs]wiadczenie|職歴|職務経歴)$`)
	iHave    = regexp.MustCompile(`^(?:(?:Since|In|From) (?:\pL+ )?(?:19|20)\d\d,? )?I have (?:trained|worked|led|run|built|written|taught|managed|cared|made|sold|helped|kept|been)\b`)
	stillRe  = regexp.MustCompile(`(?i)(?:-|–|—|\bto|\buntil|\btill|\bbis|\bà|\ba|\bal|\bdo|\btot|\d)\s*\(?(?:the )?(?:present|now|current|today|date|heute|actuel\w*|aujourd'hui|actual\w*|atual\w*|oggi|heden|obecnie|hoy)\b|\bsince (?:\pL+ )?(?:19|20)\d\d|\bseit `)
	leftOver = regexp.MustCompile(`^(?:[A-Z]{2}|(?i:from|to|until|till|since|and|bis|von|seit|de|a|à|al|date|present|now|today|current))$`) // "Toledo, OH", "March 2020 to present"
	asideRe  = regexp.MustCompile(`\s*\([^()\d]*\)`)
	stopIn   = regexp.MustCompile(`(\pL{4,})\. (\p{Lu})`)
	partOf   = regexp.MustCompile(`\s*[,|·•\t]\s*|\s+[—–-]\s+|:\s+|\n`)
	unitOf   = regexp.MustCompile(`(?i)\b(?:ward|department|dept|team|unit|division|section|shift|remote|hybrid|on-?site|full[- ]time|part[- ]time|contract|temporary|permanent)\b`)
	dateIn   = regexp.MustCompile(`(?i)\([^()]*\d[^()]*\)|(?:\pL{3,9}\.? |\d\d?[/.])?(?:19|20)\d\d(?:\s*(?:-|–|—|to|until|till)+\s*(?:(?:\pL{3,9}\.? |\d\d?[/.])?(?:19|20)\d\d|present|now|current|today|date|heute))?`)
)

// shorter gives the ways an employer is named: "Southern Datum Ltd, Christchurch" is also
// "Southern Datum Ltd" and "Southern Datum".
func shorter(name string) []string {
	out := []string{name}
	if first, _, ok := strings.Cut(name, ", "); ok && len(tokens(first)) > 0 {
		out = append(out, first)
	}
	for _, n := range out {
		if s := legalRe.ReplaceAllString(n, ""); s != n && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// employerIn reads the employer from a heading, or from the one above it: the one part that is no
// title, place, date or department. With two such parts nobody can say which it was.
func employerIn(sec section, i int) (company, title string) {
	heads := sec.entries[i].head
	if up := sec.entries[i].up; up > 0 {
		heads += "\n" + sec.entries[up-1].head
	}
	for _, l := range strings.Split(heads, "\n") {
		l = plain(strings.ReplaceAll(strings.TrimLeft(l, "# "), "\t", " | "))
		l = asideRe.ReplaceAllStringFunc(l, func(m string) string { // "(Durban)" is a part, "(tour stopped early because of the pandemic)" a remark
			if w := strings.Trim(m, " ()"); len(strings.Fields(w)) <= 3 && !kindRe.MatchString(w) {
				return " | " + w
			}
			return " "
		})
		for _, p := range partOf.Split(dateIn.ReplaceAllString(stopIn.ReplaceAllString(l, "$1, $2"), ""), -1) {
			p = strings.Trim(p, " ,.()")
			switch {
			case len(tokens(p)) == 0 || leftOver.MatchString(p) || places.Of(p) != "" && !legalRe.MatchString(p) || unitOf.MatchString(p) && !cv.NamesAJob(p):
			case cv.NamesAJob(p):
				if title == "" {
					title = p
				}
			case company == "":
				company = p
			case !strings.Contains(company, ", ") && strings.Contains(l, company+", "+p): // "Menengai Ridge School, Nakuru"
				company += ", " + p
			default:
				return "", ""
			}
		}
	}
	alone := plain(strings.TrimLeft(heads, "# ")) == company // a job headed by nothing but its employer
	if company == "" || title == "" && !alone {
		return "", ""
	}
	return company, title
}

// told makes lines of a job that is told in paragraphs: a short one stays whole, a long one gives its
// sentences.
func told(us []unit) []unit {
	var out []unit
	for _, u := range us {
		if m := marks(u.raw); u.note && say(m, true) != "" && len(strings.Fields(m)) > 60 {
			for _, s := range split(m) {
				out = append(out, unit{raw: s, stays: say(s, true) == "", key: key(s), words: stems(s), entry: u.entry})
			}
		} else {
			u.note = u.note && say(m, true) == ""
			out = append(out, u)
		}
	}
	return out
}

// hedge: a line of a job that tells what kind of job it was, or how it ended.
func hedge(u unit) bool {
	m := marks(u.raw)
	if aside(m) {
		return true
	}
	if u.limit {
		return false
	}
	if !u.note && !u.stays {
		return false
	}
	if w := strings.ToLower(firstWord(m)); !u.note && (did[w] || does[w]) { // "Stand in for the foreman two weeks each summer" speaks of itself
		return false
	}
	return shortRe.MatchString(m) || partly.MatchString(m) || weakRe.MatchString(m) || kindRe.MatchString(m) || u.note && !isPlace(m) && !plainHead(m) && dateIn.ReplaceAllString(m, "") != ""
}

// severalNames: "Support Engineer | Microsoft Azure | Wipro" does not say who the employer was.
var shortRe = regexp.MustCompile(`(?i)^(?:only |just )?(?:one|two|three|four|five|six|eight|ten|twelve|\d+)[- ](?:days?|weeks?|months?)\b`)

// plainlyAt: the heading holds the title, the employer and at most a town, and no remark.
func plainlyAt(lead, title, company string) bool {
	rest, ok := strings.CutPrefix(key(lead), key(title+" "+company))
	return ok && (rest == "" || places.Of(strings.TrimSpace(rest)) != "")
}

func lowerFirst(s string) string {
	r := []rune(s)
	if len(r) > 1 && unicode.IsUpper(r[0]) && unicode.IsLower(r[1]) {
		r[0] = unicode.ToLower(r[0])
	}
	return string(r)
}

func firstWord(s string) string { w, _, _ := strings.Cut(s, " "); return w }

func severalNames(head, title, company string) bool {
	n := 0
	for _, p := range regexp.MustCompile(`\s*[|·•\t]\s*|\s+[—–-]\s+`).Split(plain(strings.TrimLeft(strings.Split(head, "\n")[0], "# ")), -1) {
		if p = strings.TrimSpace(p); p != "" && !strings.Contains(p, title) && !years.MatchString(p) && places.Of(p) == "" && !regexp.MustCompile(`(?i)^(?:remote|hybrid|on-?site|full[- ]time|present|current|now|today|heute)$`).MatchString(p) {
			n++
		}
	}
	return n > 1
}

// Heading words that say no more than that what follows is so. One other word ("Certifications in
// progress", "Skills to develop", "Awards (nominated)") and the heading has to be named with the line.
var headVocab = words(`experience experiences employment work working history career education studies study academic training skills skill competence competences competencies languages language projects project volunteering volunteer voluntary summary profile about me
	achievements achievement accomplishments awards award honours honors honour certifications certification certificates certificate licences licenses licence license publications interests hobbies courses course activities memberships membership affiliations background qualifications qualification
	professional relevant teaching research other additional further key core technical personal selected side main clinical practical military service community leadership extracurricular open source highlights strengths expertise areas area tools tech technology technologies stack software programming
	frameworks frontend backend databases data cloud soft hard positions position roles role internships internship placements placement exhibitions exhibition performances performance conferences conference talks talk speaking patents patent portfolio exam exams results prizes prize scholarships scholarship and the of in with for
	it computer digital driving health safety musical sports sport travel life art music campus university college school industry free time my so far papers distinctions divers certificados publicaciones herramientas publicações certificados distinciones registration registrations registered study tickets ticket competition competitions voluntary community where i have worked key facts goal goals statement personal objective objectives unpaid care side things referees references what do management sales customer
	berufserfahrung erfahrung arbeitserfahrung werdegang beruflicher ausbildung bildung studium kenntnisse sprachen sprachkenntnisse fähigkeiten fachkenntnisse ehrenamt projekte zertifikate auszeichnungen profil und it-kenntnisse weiterbildung interessen praktika
	formation expérience expériences professionnelle professionnelles compétences langues projets bénévolat certifications études parcours diplômes et loisirs intérêts techniques
	experiencia laboral profesional educación formación habilidades idiomas proyectos voluntariado resumen perfil certificaciones y conocimientos competencias
	experiência profissional educação formação idiomas competências projetos esperienza istruzione lingue competenze progetti e werkervaring opleiding vaardigheden talen projecten en doświadczenie wykształcenie umiejętności języki projekty i
	職歴 学歴 スキル 言語 資格 語学 職務経歴`)

var notYet = regexp.MustCompile(`(?i)in progress|under review|\bplan(?:ned)?\b|nominat|expired|lapsed|to develop|to learn|heard of|pending|ongoing|unfinished|abandoned|not |laufend|geplant|en cours|en curso`)

func plainHead(h string) bool {
	for _, t := range tokens(h) {
		if !headVocab[t] && !headVocab[strings.Trim(t, "&/")] {
			for _, p := range strings.Split(t, "/") {
				if !headVocab[p] {
					return false
				}
			}
		}
	}
	return true
}

// Closest is the user's line a sentence rests on: the one that shares most of its words. ok is
// false when none shares enough to be shown as its proof.
func (o *Own) Closest(sentence string) (Fact, bool) {
	want := stems(sentence)
	best, most := Fact{}, 0.0
	for _, f := range o.facts {
		n, have := 0, stems(f.Line)
		for w := range want {
			if have[w] {
				n++
			}
		}
		if v := float64(n) / float64(3+len(have)); n > 0 && v > most && (n >= 2 || len(want) <= 3) {
			best, most = f, v
		}
	}
	return best, most > 0
}

// Flat says that the CV has no headings a program can go by. It is then used as it is.
func (o *Own) Flat() bool { return o.flat || o.still }

// Unsure names the sections in which nothing is moved, because their layout leaves a question.
func (o *Own) Unsure() []string {
	var out []string
	for _, s := range o.sections {
		if s.loose && len(s.entries) > 0 && !o.Flat() {
			out = append(out, plain(strings.TrimLeft(s.head, "# ")))
		}
	}
	return out
}

// Facts are the user's lines, in their order.
func (o *Own) Facts() []Fact { return o.facts }

// did are verbs a CV line begins with that say in one word what the user did. Leaving one out
// costs a smoother sentence; a wrong one would make a false one, so words that also begin other
// things ("Applied mathematics", "Distributed systems") are in unsure.
var did, does, unsure = map[string]bool{}, map[string]bool{}, map[string]bool{}

func init() {
	for _, w := range strings.Fields(`achieved acted adapted added administered advised analysed analyzed answered appointed arranged assembled assessed assisted attended audited authored
		began booked brought budgeted built calculated carried championed checked chaired cleaned cleared closed co-founded co-led co-wrote coached collaborated collected combined compared compiled completed composed
		conceived conducted configured consolidated constructed consulted contributed converted cooked coordinated co-ordinated corrected created cut debugged decreased defined delivered demonstrated deployed described designed
		developed devised diagnosed directed discovered documented doubled drafted drew drove earned edited eliminated enabled engineered enhanced established evaluated examined executed expanded explained explored extended
		facilitated filed finished fixed forecast formed formulated founded fixed gained gathered gave generated grew halved handled headed helped hired hosted identified implemented improved increased influenced informed initiated inspected
		installed instructed interviewed introduced invented investigated joined judged kept launched learned lectured led lifted lowered made maintained mapped measured mentored migrated modelled modeled moderated modernised modernized monitored moved
		negotiated obtained observed opened operated optimised optimized orchestrated ordered organised organized oversaw owned packed partnered performed persuaded piloted planned played ported prepared presented prevented processed procured
		produced programmed promoted proposed prototyped proved provided published purchased raised ran ranked rebuilt received recommended reconciled recorded recruited redesigned reduced refactored registered removed renovated reorganised reorganized repaired
		replaced reported represented researched resolved responded restored restructured reviewed revised rewrote saved scaled scheduled scored secured selected served setup shipped shortened showed simplified sold solved sorted specified sped spoke
		started steered streamlined strengthened studied submitted succeeded summarised summarized supervised supported surveyed taught tested took tracked trained transcribed transferred transformed translated treated trebled tripled troubleshot tuned tutored
		typed unified updated upgraded used validated verified visited volunteered welcomed widened won worked wrote dug answered assigned captured rigged pruned stood
		did put read stood sent met held fed dealt drew paid swept sewed grew found bought caught hung lent rode sang shot sang threw wore`) {
		did[w] = true
	}
	for _, w := range strings.Fields(`administer advise analyse analyze assist build check coach collaborate conduct coordinate co-ordinate create deliver develop document drive edit evaluate handle help implement improve lead look maintain
		answer arrange assess bake book bring build buy calculate call care carry change chair clean clear close collect cook count cover cut deal design direct draw engineer file fill find fit fix follow get give greet grow guide hold host inspect install
		instruct keep listen load make measure meet mend move negotiate observe open order pack paint perform pick place plan play post print process produce provide purchase put raise read receive record recruit repair reply report represent rewrite
		schedule see sell send set sew ship sort speak stock store support take tend test tidy track train transport treat type unload update use wash weld
		mentor monitor operate organise organize oversee own prepare produce research review run serve solve supervise supply teach reconcile assign plan act catalogue catalog mark chase dispatch stand weld prune haul rig tie harvest mow spray milk shear butcher carve grill fry garnish knit iron unload solder drill forge polish plaster dig lay pour mix brew bottle tow dive sample analyse vaccinate bathe dress comfort counsel interpret proofread rehearse sculpt cater greet sweep mop dust launder count identify keep supervise oversee repack scan sew brew weld translate troubleshoot tutor work write`) {
		does[w] = true
	}
	for _, w := range strings.Fields(`led cut set managed automated distributed applied integrated guided supervised used measured selected registered published trained planned scaled recorded combined established closed unified forecast showed
		answer bake book call care change chair cook cover cut deal draw file fix guide host load measure order pack paint pick place plan play post print process purchase record report ship sort stock store support train transport type use wash
		work research design support test plan lead review document help`) {
		unsure[w] = true
	}
	did["managed"], did["automated"], did["integrated"], did["guided"], did["set"] = true, true, true, true, true
}

var (
	doneTo = words(`appointed elected named considered crowned chosen nominated declared voted deemed ranked rated called born hired selected promoted recruited admitted accepted expelled suspended invited`)
)
