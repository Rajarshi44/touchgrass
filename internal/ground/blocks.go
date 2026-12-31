package ground

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/cv"
)

// Many CVs are plain text: capitals for a heading, a blank line between two jobs, no marks for the
// points. Where parse can't tell for certain which line belongs to which job, the lines are taken
// by block instead, and a block is told with everything that stands above it. Nothing from a
// block is ever said with "I".

type block struct {
	sec   string   // the last heading above it
	head  []string // its lines above the first point
	items []string // its points; none when nothing marks them
	inset bool     // its points have no other mark than standing further in
	in    int      // how far its heading stands in
	deep  int      // how far its points stand in
	up    *block   // the block its heading is a point of: "- **Museum**, assistant" with points below it
}

// labelSec: "Interests: football" is a section on one line.
var labelSec = regexp.MustCompile(`(?i)^(interests|hobbies|languages|skills|references|referees|certificates|courses|education|volunteering|interessen|hobbys|sprachen|loisirs|langues|intereses|idiomas)\s*:\s+(\S.*)$`)

// gapRe: "Languages            Vietnamese" in two columns.
var gapRe = regexp.MustCompile(`^(\pL+)(?:\t+| {3,})\s*`)

// cells: a table that was pasted cell by cell. "Sign language" and "Beginner course" are two lines then, and
// neither may stand alone.
func cells(ls []string) bool {
	short := 0
	for _, l := range ls {
		if len(strings.Fields(l)) <= 3 {
			short++
		}
	}
	return len(ls) >= 4 && 2*short >= len(ls)
}

// pasted: most of a CV without marks is cells, so it is not known what belongs to what.
func pasted(md string) bool {
	n, short, set := 0, 0, 0
	for _, l := range strings.Split(md, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "#") || bulletRe.MatchString(l) || otherMark.MatchString(l) {
			return false
		}
		if t != "" {
			n++
			if len(strings.Fields(t)) <= 3 {
				short++
			}
			if indent(l) >= 2 {
				set++
			}
		}
	}
	return n >= 15 && 5*short >= 2*n && 5*set < n
}

func indent(l string) int {
	return len(l) - len(strings.TrimLeft(strings.ReplaceAll(l, "\t", "    "), " ")) + 3*strings.Count(l[:len(l)-len(strings.TrimLeft(l, " \t"))], "\t")
}

var leisure = regexp.MustCompile(`(?i)^(?:interests|hobbies|interessen|hobbys|loisirs|intereses)\s*:`)

// wordy: more than a date.
func wordy(s string) bool {
	return len(tokens(strings.TrimSpace(allDates.ReplaceAllString(years.ReplaceAllString(s, " "), " ")))) > 1
}

var refSec = regexp.MustCompile(`(?i)^(?:references?|referees?|referenzen|références|referencias|referências)\b`)

var sepRe = regexp.MustCompile(`^\s*(?:>>|[*#=_~-]{3,})\s*`)

// blocks cuts a CV at its blank lines. The first one holds the name and is left out.
func blocks(md string) []*block {
	var out []*block
	sec, n := "", 0
	var now *block
	broken, hashes := false, strings.Contains(md, "\n## ")
	marked := false
	for _, l := range strings.Split(md, "\n") {
		marked = marked || bulletRe.MatchString(l) || otherMark.MatchString(l)
	}
	end := func() { now, broken = nil, false }
	add := func(b block) {
		out = append(out, &b)
		now = &b
	}
	ls := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	for i, raw := range ls {
		l := sepRe.ReplaceAllString(otherMark.ReplaceAllString(raw, "$1- "), "")
		if q := strings.TrimSpace(raw); strings.HasPrefix(q, ">") && !strings.HasPrefix(q, ">>") { // what somebody else said
			continue
		}
		bullet := bulletRe.MatchString(l)
		t := plain(strings.TrimLeft(strings.TrimSpace(bulletRe.ReplaceAllString(l, "")), "# "))
		if !marked && t != "" && now != nil && (len(now.head) > 0 || now.inset) && indent(l) >= now.in+2 && !unicode.IsLower([]rune(t)[0]) {
			bullet, now.inset = true, true // nothing but standing further in marks the points
		}
		switch {
		case t == "":
			if now != nil && len(now.items) == 0 { // "Nurse, Oak Hospital", a blank line, and then its points
				broken = true
				continue
			}
			end()
			if n == 0 {
				n = 1
			}
			continue
		case !bullet && (strings.HasPrefix(strings.TrimSpace(raw), "## ") || strings.HasPrefix(strings.TrimSpace(raw), "# ") && n > 0 || knownSec.MatchString(t) && !(hashes && strings.HasPrefix(strings.TrimSpace(raw), "**")) ||
			capitals.MatchString(t) && (plainHead(t) || now == nil && (i+1 == len(ls) || strings.TrimSpace(ls[i+1]) == ""))) && !years.MatchString(t):
			if n > 0 || knownSec.MatchString(t) {
				sec, n = strings.TrimRight(t, ": "), 1
				end()
				continue
			}
		}
		if hashes && !bullet && strings.HasPrefix(strings.TrimSpace(raw), "**") && knownSec.MatchString(t) { // "**Awards**" within a job
			for k := len(out) - 1; k >= 0 && out[k].sec == sec; k-- {
				if len(out[k].head) > 0 && years.MatchString(strings.Join(out[k].head, " ")) {
					add(block{sec: sec, head: append(append([]string{}, out[k].head...), strings.TrimRight(t, ":")), up: out[k]})
					break
				}
			}
			if now != nil && now.up != nil && len(now.items) == 0 {
				broken = false
				continue
			}
		}
		if n == 0 { // name, address, a line about oneself
			continue
		}
		if broken && !bullet {
			if len(now.head) == 1 && !years.MatchString(now.head[0]) && len(strings.Fields(now.head[0])) <= 6 && !strings.ContainsAny(now.head[0], ",.;") { // it stood alone: a heading in small letters
				sec = strings.TrimRight(now.head[0], ": ")
				out = out[:len(out)-1]
			}
			end()
		}
		broken = false
		if m := labelSec.FindStringSubmatch(gapRe.ReplaceAllString(strings.TrimSpace(l), "$1: ")); m != nil && !bullet && (now == nil || len(now.head) == 0 || gapRe.MatchString(l)) {
			if at := strings.Index(l, m[2]); gapRe.MatchString(l) && at > 0 { // and more of them below, as far in as the first
				add(block{sec: m[1], items: []string{plain(m[2])}, inset: true, in: indent(l), deep: at})
			} else {
				out = append(out, &block{sec: m[1], head: []string{m[2]}})
				end()
			}
			sec = "" // what comes next is no longer of the section above
			continue
		}
		if now == nil {
			add(block{sec: sec, in: indent(l)})
		}
		switch {
		case bullet:
			d := indent(l)
			if len(now.items) > 0 && d >= now.deep+2 {
				last := len(now.items) - 1
				p := now.items[last]
				now.items = now.items[:last]
				add(block{sec: sec, head: append(append([]string{}, now.head...), p), up: now})
			}
			for now.up != nil && len(now.items) > 0 && d <= now.deep-2 {
				now = now.up
			}
			if len(now.items) == 0 && (now.up == nil || d > now.up.deep) {
				now.deep = d
			}
			now.items = append(now.items, t)
		case len(now.items) > 0 && (l != strings.TrimLeft(l, " \t") || unicode.IsLower([]rune(t)[0])): // the rest of a long point
			now.items[len(now.items)-1] += " " + t
		case len(now.items) > 0: // the next job without a blank line before it
			add(block{sec: sec, head: []string{t}, in: indent(l)})
		case len(now.head) > 0 && unicode.IsLower([]rune(t)[0]) && unicode.IsUpper([]rune(now.head[0])[0]) || len(now.head) > 0 && strings.HasSuffix(now.head[len(now.head)-1], " of"): // the rest of a long line
			now.head[len(now.head)-1] += " " + t
		default:
			now.head = append(now.head, t)
		}
	}
	return out
}

// limits: the line could be about more than itself.
func limits(s string) bool {
	return aside(s) || limitRe.MatchString(s) || takesBack.MatchString(s) || leansRe.MatchString(s) || strings.HasSuffix(s, ":") || opener.MatchString(s) ||
		say(s, true) == "" && (partly.MatchString(s) || weakRe.MatchString(s) || kindRe.MatchString(s) || elsewhere.MatchString(s))
}

// facts of a block: each point with all that stands above it, or the block as a whole when nothing
// marks its points. A point that limits the others is told with each of them.
func (b *block) facts() (at under, lines []string, parts [][]string) {
	var notes []string
	for u := b; u != nil; u = u.up { // what limits the job limits the points below one of its points
		for _, s := range u.items {
			if limits(s) && (u == b || len(u.head) > 0 || aside(s) && !strings.ContainsAny(s, "—–|,")) { // jobs beside this one limit nothing
				notes = append(notes, strings.TrimRight(s, " .:"))
			}
		}
	}
	head := strings.Join(b.head, ", ")
	whole := strings.Join(append(append([]string{}, b.head...), b.items...), "; ")
	if strings.ContainsAny(whole, "@|") && strings.Contains(whole, "@") || signRe.MatchString(noNote.ReplaceAllString(whole, "")) || refSec.MatchString(b.sec+" ") || strings.Contains(whole, "---|") {
		return
	}
	if len(b.items) == 0 && cells(b.head) || cells(b.items) && len(b.head) == 0 {
		return
	}
	if len(b.items) == 0 {
		if n := len(strings.Fields(whole)); n >= 3 && n <= 70 && !health.MatchString(whole) {
			return under{head: b.sec}, []string{strings.ReplaceAll(strings.Join(b.head, "; "), ".; ", ". ")}, [][]string{b.head}
		}
		return
	}
	if len(head)+len(strings.Join(notes, ", ")) > 600 {
		return
	}
	at = under{strings.Trim(b.sec+": "+head, ": "), notes}
	if head != "" && plainHead(b.sec) && keepSec.MatchString(b.sec) && !eduSec.MatchString(b.sec) && !weakRe.MatchString(b.sec) && !kindRe.MatchString(b.sec) {
		at.head = head // "Experience" says nothing that the job below it does not
	}
	for i, s := range b.items {
		if i == 0 && b.inset && head != "" && len(strings.Fields(s)) <= 9 && cv.NamesAJob(partOf.Split(s, 2)[0]) && !elsewhere.MatchString(s) { // "Hotel Zola, 2018 - 2020" and below it "Receptionist, night shift"
			at.head += ", " + s
			continue
		}
		if elsewhere.MatchString(s) || len(strings.Fields(s)) <= 9 && cv.NamesAJob(partOf.Split(s, 2)[0]) && say(s, true) == "" {
			break // "Head Chef, Bistro Zola" among the points: another job may begin here
		}
		if n := len(tokens(s)); n >= 3 && n <= 60 && !limits(s) && !health.MatchString(s) {
			lines, parts = append(lines, s), append(parts, []string{s})
		}
	}
	return
}
