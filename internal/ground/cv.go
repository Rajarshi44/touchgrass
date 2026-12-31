package ground

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Change is what was done to a line an AI wrote.
type Change struct {
	Line string `json:"line"`          // what it wrote
	Own  string `json:"own,omitempty"` // the user's own line that stands there now; "" = left out
}

// CV puts a tailored CV together again from the user's own. What the AI returned decides only
// which lines stay and in what order. The result holds the user's words, all of them under the
// employer they belong to; no text can come in from anywhere else.
//
// Skills keep their order, which can carry a meaning: the strongest first, or a line of levels below.
func (o *Own) CV(tailored string) (string, []Change) {
	if o.flat || o.still { // nothing says where a job begins, so no line can be moved safely
		return strings.TrimSpace(o.raw), nil
	}
	_, theirs := parse(tailored)
	if len(theirs) == 0 {
		_, theirs = parse("## \n" + tailored)
	}
	var changes []Change
	type spot struct{ sec, entry, unit int }
	rank, n := map[spot]int{}, 0 // when each piece was first asked for
	var mark func(s spot)
	mark = func(s spot) {
		if _, done := rank[s]; done {
			return
		}
		if s.unit > 0 && o.unit(s.sec, s.entry, s.unit).leans {
			mark(spot{s.sec, s.entry, s.unit - 1})
		}
		if s.unit >= 0 {
			if u := o.unit(s.sec, s.entry, s.unit).under; u > 0 {
				mark(spot{s.sec, s.entry, u - 1})
			}
		}
		if s.entry >= 0 {
			if up := o.sections[s.sec].entries[s.entry].up; up > 0 {
				mark(spot{s.sec, up - 1, -1})
			}
		}
		for _, x := range []spot{{s.sec, -1, -1}, {s.sec, s.entry, -1}, s} {
			if _, ok := rank[x]; !ok {
				n++
				rank[x] = n
			}
		}
		if us := o.units(s.sec, s.entry); s.unit >= 0 && s.unit+1 < len(us) && us[s.unit+1].limit { // "However, …" comes along
			if next := (spot{s.sec, s.entry, s.unit + 1}); rank[next] == 0 {
				mark(next)
			}
		}
	}
	// find gives the user's unit an AI's line stands for: the same words, or most of them.
	find := func(u unit, at spot) (spot, bool, bool) {
		best, score := spot{}, 0.0
		for i, sec := range o.sections {
			look := func(e int, us []unit) bool {
				for k, own := range us {
					s := spot{i, e, k}
					if own.key == u.key || own.list != nil && sameItems(own, u) {
						best = s
						if at.entry < 0 || e == at.entry && i == at.sec {
							return true
						}
						score = 2
						continue
					}
					both := 0
					for w := range u.words {
						if own.words[w] {
							both++
						}
					}
					if both < 3 && both < len(u.words) || len(u.words) == 0 {
						continue
					}
					v := float64(both) / float64(len(u.words)+len(own.words)-both)
					if at.entry >= 0 && i == at.sec && e == at.entry {
						v += 0.15
					}
					if _, used := rank[s]; used {
						v -= 0.3
					}
					if share := float64(both) / float64(min(len(u.words), len(own.words))); share >= 0.5 && v > score {
						best, score = s, v
					}
				}
				return false
			}
			if look(-1, sec.units) {
				return best, true, true
			}
			for e, en := range sec.entries {
				if look(e, en.units) {
					return best, true, true
				}
			}
		}
		return best, score > 0.2, score == 2
	}
	for _, sec := range theirs {
		home := -1
		for i := range o.sections {
			if key(o.sections[i].head) == key(sec.head) {
				home = i
			}
		}
		walk := func(us []unit, at spot) {
			for _, u := range us {
				s, ok, same := find(u, at)
				if !ok {
					changes = append(changes, Change{Line: marks(u.raw)})
					continue
				}
				mark(s)
				if !same {
					changes = append(changes, Change{Line: marks(u.raw), Own: marks(o.unit(s.sec, s.entry, s.unit).raw)})
				}
			}
		}
		walk(sec.units, spot{home, -1, -1})
		for _, e := range sec.entries {
			at, hit := spot{-1, -1, -1}, 0
			for i, own := range o.sections {
				for k, en := range own.entries {
					both := 0
					for w := range e.words {
						if en.words[w] {
							both++
						}
					}
					if en.key == e.key {
						both += 100
					}
					if both > hit {
						at, hit = spot{i, k, -1}, both
					}
				}
			}
			if hit == 0 || hit < 2 && len(e.words) > 2 {
				changes = append(changes, Change{Line: plain(strings.TrimLeft(strings.ReplaceAll(e.head, "\n", ", "), "# "))})
				walk(e.units, spot{home, -1, -1})
				continue
			}
			mark(at)
			if own := o.sections[at.sec].entries[at.entry]; own.key != e.key {
				changes = append(changes, Change{Line: plain(strings.TrimLeft(strings.ReplaceAll(e.head, "\n", ", "), "# ")), Own: plain(strings.TrimLeft(strings.ReplaceAll(own.head, "\n", ", "), "# "))})
			}
			walk(e.units, at)
			mine, kept := o.sections[at.sec].entries[at.entry].units, false
			for k := range mine {
				kept = kept || rank[spot{at.sec, at.entry, k}] > 0
			}
			for k := range mine {
				if len(e.units) > 0 && !kept { // nothing it wrote under this job was the user's: their lines come back
					mark(spot{at.sec, at.entry, k})
				}
			}
		}
	}

	var b strings.Builder
	b.WriteString(o.contact + "\n")
	at := func(s spot) int {
		if r, ok := rank[s]; ok {
			return r
		}
		return 1 << 30
	}
	order := make([]int, 0, len(o.sections))
	for i, sec := range o.sections {
		if _, ok := rank[spot{i, -1, -1}]; ok || keepSec.MatchString(sec.head) || skillSec.MatchString(sec.head) || noteSec.MatchString(sec.head) || strings.TrimSpace(sec.head) == "##" ||
			sec.job {
			order = append(order, i)
		}
	}
	place := func(i int) int {
		if strings.TrimSpace(o.sections[i].head) == "##" { // without a heading of its own it would fall under the one before
			return -1
		}
		return at(spot{i, -1, -1})
	}
	slices.SortStableFunc(order, func(x, y int) int { return place(x) - place(y) })
	for _, i := range order {
		sec := o.sections[i]
		keep := keepSec.MatchString(sec.head) || strings.TrimSpace(sec.head) == "##" // jobs without a section are jobs all the same
		if strings.TrimSpace(sec.head) != "##" {
			b.WriteString("\n" + sec.head + "\n")
		}
		write := func(e int, us []unit) {
			var picked []int
			whole := sec.loose || frozen(sec, e, us)
			for k := range us {
				if whole || at(spot{i, e, k}) < 1<<30 || us[k].note || us[k].stays {
					picked = append(picked, k)
				}
			}
			chosen := false
			for k := range us {
				chosen = chosen || at(spot{i, e, k}) < 1<<30
			}
			home := func(k int) int { // a line that leans on the one above goes where that one goes
				for k > 0 && us[k].leans {
					k--
				}
				if us[k].note || us[k].stays && at(spot{i, e, k}) == 1<<30 && (k == 0 || us[k-1].note || us[k-1].stays) {
					return -1 // what says what kind of job it was stays at the top
				}
				if u := us[k].under; u > 0 { // and a group stays together, in its own order
					first := 1 << 30
					for g := u - 1; g < len(us) && (g == u-1 || us[g].under == u); g++ {
						first = min(first, at(spot{i, e, g}))
					}
					return first
				} else if k+1 < len(us) && us[k+1].under == k+1 {
					first := at(spot{i, e, k})
					for g := k + 1; g < len(us) && us[g].under == k+1; g++ {
						first = min(first, at(spot{i, e, g}))
					}
					return first
				}
				return at(spot{i, e, k})
			}
			if !chosen && (e >= 0 || len(order) == 1 || sec.job) { // a job without a line would say less than the user did
				picked = picked[:0]
				for k := range us {
					picked = append(picked, k)
				}
			} else if !whole {
				slices.SortStableFunc(picked, func(x, y int) int { return home(x) - home(y) })
			}
			for n, k := range picked {
				if n > 0 && strings.HasPrefix(strings.TrimSpace(us[k].raw), "|") && strings.HasPrefix(strings.TrimSpace(us[picked[n-1]].raw), "|") { // the rows of a table
				} else if n == 0 || bulletRe.MatchString(us[k].raw) != bulletRe.MatchString(us[picked[n-1]].raw) || !bulletRe.MatchString(us[k].raw) && !labelLine.MatchString(us[k].raw) {
					b.WriteString("\n")
				}
				b.WriteString(us[k].raw + "\n")
			}
		}
		write(-1, sec.units)
		var es []int
		nested := false
		wanted := map[int]bool{} // a part never stands without the heading it belongs to
		for k := range sec.entries {
			for up := sec.entries[k].up; up > 0 && at(spot{i, k, -1}) < 1<<30; up = sec.entries[up-1].up {
				wanted[up-1] = true
			}
		}
		for k := range sec.entries {
			if at(spot{i, k, -1}) < 1<<30 || keep || sec.loose || wanted[k] {
				es = append(es, k)
				nested = nested || sec.entries[k].up > 0
			}
		}
		if !keep && !nested && !sec.loose { // jobs and schools stay in the order of their dates
			slices.SortStableFunc(es, func(x, y int) int { return at(spot{i, x, -1}) - at(spot{i, y, -1}) })
		}
		for _, k := range es {
			b.WriteString("\n" + sec.entries[k].head + "\n")
			write(k, sec.entries[k].units)
		}
	}
	return strings.TrimSpace(b.String()), changes
}

// noteSec: a section that may explain others is never dropped.
var noteSec = regexp.MustCompile(`(?i)\b(?:notes?|remarks?|footnotes?|legend|explanations?|anmerkung\w*)\b`)

// frozen: nothing in this group may be left out or change places, because it is not certain which
// line belongs to which: skills under a level, jobs written without dates, a degree and its grade.
func frozen(sec section, e int, us []unit) bool {
	if e >= 0 && eduSec.MatchString(sec.head) {
		return true
	}
	marked := 0
	for _, u := range us {
		if u.under > 0 && !strings.HasSuffix(marks(us[u.under-1].raw), ":") {
			return true // "What I did myself", with its points below: nothing marks where the group ends
		}
		if aside(marks(u.raw)) && e < 0 {
			return true // "Both are tutorials": it speaks of the others
		}
		if m := marks(u.raw); bulletRe.MatchString(u.raw) && (span.MatchString(m) && len(strings.Fields(m)) <= 14 || boldHead.MatchString(strings.TrimSpace(bulletRe.ReplaceAllString(u.raw, ""))) && span.MatchString(m)) {
			return true // a job that is written as a bullet, with its lines below it
		}
		if bulletRe.MatchString(u.raw) {
			marked++
		} else if e >= 0 && !u.note {
			return true
		}
	}
	return e < 0 && (marked < len(us) || keepSec.MatchString(sec.head) || skillSec.MatchString(sec.head) || listSec.MatchString(sec.head) || strings.TrimSpace(sec.head) == "##")
}

func (o *Own) units(sec, e int) []unit {
	if e < 0 {
		return o.sections[sec].units
	}
	return o.sections[sec].entries[e].units
}

func (o *Own) unit(sec, e, k int) unit { return o.units(sec, e)[k] }

// Missing lists the lines of the user's CV that a tailored one does not have.
func (o *Own) Missing(md string) []string {
	have := " " + key(md) + " "
	var out []string
	see := func(us []unit) {
		for _, u := range us {
			if u.key != "" && u.list == nil && !strings.Contains(have, " "+u.key+" ") {
				out = append(out, marks(u.raw))
			}
		}
	}
	for _, s := range o.sections {
		see(s.units)
		for _, e := range s.entries {
			see(e.units)
		}
	}
	return out
}

func sameItems(a, b unit) bool {
	x := b.list
	if x == nil {
		x = readList(b.raw)
	}
	if x == nil || len(x.items) != len(a.list.items) || key(x.before) != key(a.list.before) {
		return false
	}
	l, r := make([]string, 0, len(x.items)), make([]string, 0, len(x.items))
	if x.free != a.list.free {
		return false
	}
	for i := x.free; i < len(x.items); i++ {
		if key(x.items[i]) != key(a.list.items[i]) {
			return false
		}
	}
	for i := range x.items {
		l, r = append(l, key(x.items[i])), append(r, key(a.list.items[i]))
	}
	slices.Sort(l)
	slices.Sort(r)
	return slices.Equal(l, r)
}

// NotOwn proves the point: it lists the lines of a CV that are not the user's own, or that stand
// under a heading they do not belong to. It shares no work with CV, so a fault there shows here.
func (o *Own) NotOwn(md string) []string {
	var out []string
	if o.flat || o.still { // used as it is, so it has to be the same text
		have := map[string]bool{}
		for _, l := range strings.Split(o.raw, "\n") {
			have[key(l)] = true
		}
		for _, l := range strings.Split(md, "\n") {
			if !have[key(l)] {
				out = append(out, plain(strings.TrimLeft(l, "# ")))
			}
		}
		if len(out) == 0 && key(md) != key(o.raw) {
			out = append(out, "The lines stand in another order than in your CV.")
		}
		return out
	}
	contact, secs := parse(md)
	have := map[string]bool{}
	for _, l := range strings.Split(o.contact, "\n") {
		have[key(l)] = true
	}
	for _, s := range o.sections {
		for _, e := range s.entries {
			if strings.TrimSpace(s.head) == "##" { // a job without a section and without lines stands there like the name
				for _, l := range strings.Split(e.head, "\n") {
					have[key(l)] = true
				}
			}
		}
	}
	for _, l := range strings.Split(contact, "\n") {
		if k := key(strings.TrimLeft(l, "#")); k != "" && !have[k] && !have[key(l)] {
			out = append(out, plain(strings.TrimLeft(l, "# ")))
		}
	}
	name := func(sec, e, k string) string { return fmt.Sprintf("%s\x00%s\x00%s", sec, e, k) }
	own := map[string]bool{}
	note := func(sec, e string, us []unit) {
		for _, u := range us {
			own[name(sec, e, key(u.below)+"\x01"+u.key)] = true
		}
	}
	for _, s := range o.sections {
		h := key(s.head)
		own[name(h, "", "")] = true
		note(h, "", s.units)
		for _, e := range s.entries {
			own[name(h, e.key, "")] = true
			note(h, e.key, e.units)
		}
	}
	for _, s := range secs {
		h := key(s.head)
		if !own[name(h, "", "")] {
			out = append(out, plain(strings.TrimLeft(s.head, "# ")))
		}
		check := func(e string, us []unit) {
			for _, u := range us {
				if !own[name(h, e, key(u.below)+"\x01"+u.key)] {
					out = append(out, marks(u.raw))
				}
			}
		}
		check("", s.units)
		for _, e := range s.entries {
			if !own[name(h, e.key, "")] {
				out = append(out, plain(strings.TrimLeft(strings.ReplaceAll(e.head, "\n", ", "), "# ")))
			}
			check(e.key, e.units)
		}
	}
	return out
}
