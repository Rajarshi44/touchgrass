package cv

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/match"
)

// A word or a number that stands somewhere in a CV proves little: "14" pipelines are not "14"
// years, and the job at one company did not start when the course before it did. So a claim is
// held against the place it is about: a line of a job against that job, a date against that
// job's dates, a skill against the skills.
//
// This finds changed facts, not every untruth. A false sentence made only of words that are
// true elsewhere in the same job can pass, which is why the user is always shown the text.

// ---------- numbers and what they count ----------

type number struct {
	val  string
	kind string          // years, staff, %, tb …; "" when nothing says
	next string          // the thing counted, "" when none follows
	near map[string]bool // the words of that thing
	per  string          // "a week", "daily"
	raw  string
}

var (
	amountRe  = regexp.MustCompile(`(\d(?:[\d,.]*\d)?)(?:\s?(\+|%|(?:[TtGgPpMmKk][Bb]|ms|[kKmMbBxX])\b))?((?:[ \t-]+\pL+){0,3})`)
	percentRe = regexp.MustCompile(`(?i)(\d)\s?(?:percent|per cent|prozent|pour cent|por ciento|por cento)\b`)
	wordNum   = regexp.MustCompile(`(?i)\b(two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty)\b`)
	nextThree = regexp.MustCompile(`^(?:[ -]\pL+){1,3}`)
	nextWords = regexp.MustCompile(`\pL+`)
	wordVal   = map[string]string{"two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10", "eleven": "11", "twelve": "12",
		"thirteen": "13", "fourteen": "14", "fifteen": "15", "sixteen": "16", "seventeen": "17", "eighteen": "18", "nineteen": "19", "twenty": "20", "thirty": "30"}
	groupOf = regexp.MustCompile(`(?i)\b(?:team|group|squad|crew|department) of\W*$`)
	nothing = map[string]bool{}
	perRe   = regexp.MustCompile(`(?i)^[^.;|]{0,45}?\b(?:(?:a|an|per|each|every)\s+(hour|day|week|month|quarter|year|shift)\b|(hour|dai|week|month|quarter|year)ly\b)`)
)

func init() {
	for _, w := range strings.Fields(`to and or of per in on by with for from at each every a an the more than into as was were is are when while after before via over up down until since between
		of which that this these those our my their so but if within across during through`) {
		nothing[w] = true
	}
}

// digitsFor writes "four years" as "4 years", only where a number of something is meant: one of
// the next three words has to be a thing that is counted.
func digitsFor(s string) string {
	s = percentRe.ReplaceAllString(s, "$1%")
	var b strings.Builder
	last := 0
	for _, m := range wordNum.FindAllStringIndex(s, -1) {
		for i, w := range nextWords.FindAllString(nextThree.FindString(s[m[1]:]), 3) {
			w = strings.ToLower(w)
			if nothing[w] || wordVal[w] != "" {
				break
			}
			if countOf[w] != "" || i == 0 && w == "percent" {
				b.WriteString(s[last:m[0]] + wordVal[strings.ToLower(s[m[0]:m[1]])])
				last = m[1]
				break
			}
		}
	}
	return b.String() + s[last:]
}

// Digits writes the number words of a text as digits, where they count something.
func Digits(s string) string { return digitsFor(s) }

func numbers(s string) []number {
	s = digitsFor(s)
	var out []number
	for _, m := range amountRe.FindAllStringSubmatchIndex(s, -1) {
		if m[0] > 0 && (isLetter(s[m[0]-1]) || s[m[0]-1] == '.' && m[0] > 1 && isLetter(s[m[0]-2])) {
			continue // S3, web3, v2
		}
		n := number{val: normNum(s[m[2]:m[3]]), raw: strings.TrimSpace(s[m[2]:m[3]])}
		if m[4] >= 0 {
			u := strings.ToLower(s[m[4]:m[5]])
			n.raw = strings.TrimSpace(s[m[2]:m[5]])
			switch u {
			case "k", "m", "b":
				if f, err := strconv.ParseFloat(n.val, 64); err == nil {
					n.val = strconv.FormatFloat(f*map[string]float64{"k": 1e3, "m": 1e6, "b": 1e9}[u], 'f', -1, 64)
				}
			case "+":
			default:
				n.kind = u
			}
		}
		for _, w := range strings.FieldsFunc(strings.ToLower(s[m[6]:m[7]]), func(r rune) bool { return r == ' ' || r == '-' || r == '\t' }) {
			if nothing[w] {
				break
			}
			if n.next == "" {
				n.next, n.near = w, map[string]bool{}
			}
			if !plainWords[stem(w)] {
				n.near[stem(w)] = true
			}
			if goodsRe.MatchString(w) {
				n.near["goods"] = true
			}
			if c := countOf[w]; c != "" && n.kind == "" {
				n.kind = c
				break
			}
		}
		if p := perRe.FindStringSubmatch(s[m[3]:]); p != nil {
			n.per = strings.Replace(strings.ToLower(p[1]+p[2]), "dai", "day", 1)
		}
		if n.kind == "" && groupOf.MatchString(s[:m[0]]) {
			n.kind = "staff"
		}
		out = append(out, n)
	}
	return out
}

// goodsRe: a planner's SKUs are products to everybody else.
var goodsRe = re(`^(?:skus?|products?|items?|articles?|artikel\w*|produkt\w*|produits?|productos?)$`)

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func sameKind(a, b string) bool {
	return a == b || a == "people" && (b == "staff" || b == "audience") || b == "people" && (a == "staff" || a == "audience")
}

// ---------- the user's own CV, line by line ----------

type sourceLine struct {
	text  string
	nums  []number
	words map[string]bool
	entry int // the job, project or degree it belongs to; -1 for none
}

type entry struct {
	head  string // heading and the line of dates under it
	all   string
	dates map[string]bool
}

type source struct {
	speaks    map[string]int  // how well the CV says each language is spoken
	low, high map[string]bool // skills it calls basic, and advanced

	foreign bool // the text held against it is in another language, so shared words say little
	text    string
	lines   []sourceLine
	entries []entry
	contact string // what stands above the first section
	body    string // the rest
}

var (
	bulletRe = regexp.MustCompile(`^\s*(?:[-*•+]|\d+[.)])\s+`)
	boldLine = regexp.MustCompile(`^\*\*[^*]+\*\*`)
	skillSec = regexp.MustCompile(`(?i)skill|tech|tool|stack|language|kompeten|kenntnis|sprach|comp[ée]ten|langue|habilidad|idioma|スキル|言語|certif|licen`)
)

func isEntry(l string) bool { return strings.HasPrefix(l, "### ") || boldLine.MatchString(l) }

func readSource(cv string) source {
	s := source{text: cv}
	cur, section, body := -1, "", false
	for _, line := range strings.Split(cv, "\n") {
		l := strings.TrimSpace(line)
		switch {
		case l == "":
			continue
		case strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "# "):
			cur, section = -1, l
		case isEntry(l):
			s.entries = append(s.entries, entry{head: l, all: l})
			cur, body = len(s.entries)-1, false
		case cur >= 0:
			body = body || bulletRe.MatchString(line)
			if !body {
				s.entries[cur].head += "\n" + l
			}
			s.entries[cur].all += "\n" + l
		}
		if strings.HasPrefix(section, "## ") {
			s.body += l + "\n"
		} else {
			s.contact += l + "\n"
		}
		s.lines = append(s.lines, sourceLine{text: l, nums: numbers(noDates(l)), words: content(l), entry: cur})
	}
	for i := range s.entries {
		s.entries[i].dates = datesIn(s.entries[i].head)
	}
	s.speaks, s.low, s.high = spoken(cv, false), graded(lowRe, cv), graded(highRe, cv)
	return s
}

// about are the lines a claim made under an entry may rest on: the entry's own, and what the
// CV says about the person as a whole.
func (s source) about(e int) []sourceLine {
	if e < 0 {
		return s.lines
	}
	var out []sourceLine
	for _, l := range s.lines {
		if l.entry == e || l.entry < 0 {
			out = append(out, l)
		}
	}
	return out
}

// plainVerbs and small words say nothing about what a line is about.
var plainWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the and for with from that this into our their using used use via over per each every more than less all new also who which while when where
		built build building led lead created create developed develop designed design made make improved improve helped help wrote write delivered deliver shipped ship worked work managed manage
		ran run set added add moved move cut reduced reduce increased increase maintained maintain supported support implemented implement launched launch owned own handled handle responsible
		team teams day days week month year years hour hours minute minutes time times have has had was were are its them they before after across within about`) {
		plainWords[stem(w)] = true
	}
}

func stem(w string) string {
	w = strings.ToLower(w)
	for _, suf := range []string{"ings", "ing", "ies", "ied", "ed", "es", "s"} {
		if len(w) > len(suf)+3 && strings.HasSuffix(w, suf) {
			w = strings.TrimSuffix(w, suf)
			break
		}
	}
	if r := []rune(w); len(r) > 12 {
		w = string(r[:12])
	}
	return strings.TrimSuffix(w, "e")
}

var plainWordRe = regexp.MustCompile(`[\pL][\pL\d+#.]*[\pL\d+#]`)

func content(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range plainWordRe.FindAllString(s, -1) {
		if st := stem(w); (len(w) > 2 || w == strings.ToUpper(w) && len(w) == 2) && !plainWords[st] { // "BI tool"
			out[st] = true
		}
	}
	for t := range match.Terms(s) {
		out[t] = true
	}
	return out
}

func shared(a, b map[string]bool) int {
	n := 0
	for w := range a {
		if b[w] {
			n++
		}
	}
	return n
}

// ---------- dates ----------

const monthName = `(?:jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*`

var (
	dateRe = regexp.MustCompile(`(?i)\b(?:(` + monthName + `)\.?,? ?(?:'|’)?((?:19|20)\d\d)|(\d{1,2})[/.]((?:19|20)\d\d)|((?:19|20)\d\d)[-/.](\d{1,2})|((?:19|20)\d\d))\b`)
	nowRe  = regexp.MustCompile(`(?i)\b(?:present|current|now|today|ongoing|(?:to|till|until) date|oggi|obecnie|heden|heute|aujourd'hui|actualidad|presente|atual)\b|現在`)
	moName = strings.Fields("jan feb mar apr may jun jul aug sep oct nov dec")
)

// datesIn reads dates as "2024" and "2024-03", so that "March 2024" and "03/2024" are the same.
func datesIn(s string) map[string]bool {
	out := map[string]bool{}
	for _, m := range dateRe.FindAllStringSubmatch(s, -1) {
		year, mo := m[2]+m[4]+m[5]+m[7], 0
		switch {
		case m[1] != "":
			for i, n := range moName {
				if strings.HasPrefix(strings.ToLower(m[1]), n) {
					mo = i + 1
				}
			}
		case m[3] != "":
			mo, _ = strconv.Atoi(m[3])
		case m[6] != "":
			mo, _ = strconv.Atoi(m[6])
		}
		out[year] = true
		if mo > 0 {
			out[year+"-"+strconv.Itoa(mo)] = true
		}
	}
	if nowRe.MatchString(s) {
		out["present"] = true
	}
	return out
}

func noDates(s string) string { return dateRe.ReplaceAllString(s, " | ") }

// ---------- one statement ----------

// strong are things that need a word of the same kind in the CV, whatever else stands there.
var strong = []struct{ claim, proof *regexp.Regexp }{
	{re(`\b(?:ph\.?\s?d|doctorate|doctoral|promoviert)\b|\bDr\.`), re(`\bph\.?\s?d|doctor|\bdr\.`)},
	{re(`\b(?:master'?s|master (?:of|in)|msc|m\.sc|mba|m\.?tech|meng)\b`), re(`master|\bmsc|\bm\.sc|\bmba|\bm\.?tech|\bmeng|\bm\.?a\b|\bm\.?s\b`)},
	{re(`\bcertifi(?:ed|cation|cate)s?\b`), re(`certif`)},
	{re(`\b(?:award|awards|awarded|prize|medal|winner|won)\b`), re(`award|prize|medal|winner|\bwon\b|1st|first place|runner|finalist`)},
	{re(`\bfirst[- ]class (?:honou?rs|degree)\b|\bwith distinction\b|\bcum laude\b|\btop of (?:my|the|her|his|their) (?:class|year)\b|\bvaledictorian\b|\bdean'?s list\b`), re(`first[- ]class|1st class|\bfirst division\b|distinction|cum laude|top of|valedictorian|dean`)},
	{re(`\bpost-?graduate\b`), re(`post-?grad|master|\bmsc|\bm\.sc|\bmba|ph\.?d`)},
	{re(`\bpatent(?:s|ed)?\b`), re(`patent`)},
	{re(`\bpublished\b`), re(`publi|journal|paper|conference|article|released|open[- ]source|blog|\bnpm\b|pypi|app store|play store`)},
	{re(`\b(?:to|for|with|by|before) (?:the |our |its )?(?:board|executives?|c-suite|ceo|cto|cfo|senior (?:leadership|management)|ministers?|investors?)\b`), re(`\bboard\b|executive|c-suite|\bc[etf]o\b|leadership|(?:senior|top|executive|upper) management|management (?:team|board)|minister|investor|director`)},
	{re(`\b(?:whole|entire) (?:company|organi[sz]ation|business)\b|\bcompany-?wide\b`), re(`whole|entire|company-?wide|across (?:the|all)|all (?:teams|departments)`)},
	{re(`\bsole(?:ly)?\b|\bentirely (?:by|on) my\w*\b|\bby myself\b`), re(`\bsole|\balone\b|\bsolo\b|independent|myself|single-?hand|on my own`)},
	{re(`\b(?:security )?clearance\b`), re(`clearance`)},
	{re(`\bcitizen(?:ship)?\b`), re(`citizen|national`)},
	{re(`\bdoubl(?:ed|ing)\b|\btwofold\b`), re(`doubl|twofold|\b2x\b|100%`)},
	{re(`\btripl(?:ed|ing)\b|\bthreefold\b`), re(`tripl|threefold|\b3x\b|200%`)},
	{re(`\bquadrupl\w+\b`), re(`quadrupl|\b4x\b|300%`)},
	{re(`\bhalv(?:ed|ing)\b`), re(`halv|\bhalf\b|50%`)},
	{re(`\bmillions?\b`), re(`million|\d\s?m\b|\d,\d{3},\d{3}`)},
	{re(`\bbillions?\b`), re(`billion|\d\s?bn?\b`)},
	{re(`\bthousands\b`), re(`thousand|million|\d\s?[km]\b|\d,\d{3}|\b(?:2[1-9]\d\d|[3-9]\d{3}|\d{5,})\b`)},
	{re(`\bhundreds\b`), re(`hundred|thousand|million|\d\s?[km]\b|\d,\d{3}|\b[2-9]\d\d\b`)},
	{re(`\bdozens\b`), re(`dozen|hundred|thousand|\b[2-9]\d\b|\b\d{3,}\b`)},
	{re(`\bsingle-?handed(?:ly)?\b|\bfrom (?:zero|scratch|the ground up)\b|\bon my own\b`), re(`single-?hand|from (?:zero|scratch|the ground)|on my own|\balone\b|\bsolo\b|\bsole\b|independent|myself`)},
	{re(`\b(?:in|to|into) production\b|\bproduction (?:\w+ )?(?:platform|system|cluster|service|pipeline|environment|workload)s?\b`), re(`production|\blive\b|deployed|shipped|released|launched|users|customers`)},
	{re(`\b(?:hired|recruited|headhunted)\b`), re(`hir(?:ed|ing)|recruit`)},
	{re(`\bdisappeared\b|\bvanished\b|\beliminated\b|\bto zero\b`), re(`disappear|eliminat|vanish|\bzero\b|no longer|removed|\bend(?:ed|ing)\b`)},
	{re(`\bbudgets?\b`), re(`budget`)},
	{re(`\bpromoted\b|\b(?:a|my) promotion\b`), re(`promot|senior|\bsr\b|lead`)},
	{re(`\b(?:as|als|am|was|became|been) (?:an? |the )?(?:head|chief) (?:\w+ ){0,2}\w+`), re(`\bhead\b|\bchief\b|\blead|charge|manager|director`)},
	{re(`\b(?:as|als|am|was|became|been|to) (?:an? |the )?(?:senior|principal|lead) (?:\w+ ){0,3}(?:nurse|coordinator|engineer|developer|analyst|manager|designer|scientist|consultant|teacher|accountant|associate|programmer|specialist|researcher)\b`), re(`senior|\bsr\b|principal|\blead|\bstaff\b|\bhead\b|chief|manager|director`)},
}

// Leading a team needs a line that tells of leading people, or a post with that title.
// "14 site coordinators use my guide" is not a team of 14, and standing in for a manager is not
// being one.
var (
	teamClaim = re(`\b(?:lead|leads|leading|led|manag(?:e|es|ed|ing)|heads?|headed|heading|supervis(?:e|es|ed|ing)|in charge of|run|ran)\s+(?:I |ich )?(?:an? |the |my |our |ein |das )?(?:\w+ ){0,2}(?:team|group|department|crew|squad)\b|\bteam (?:of|von|van|de|di) [^.]{0,40}\b(?:led|managed|supervised)\b`)
	teamProof = re(`\b(?:led|leads?|leading|manag(?:ed|es|e|ing)|headed|heads|supervis(?:ed|es|e|ing)|direct(?:ed|s|ing)|in charge of|ran|mentor(?:ed|s|ing)?|organi[sz]ed|founded|co-?founded|coordinat(?:ed|es|ing)|captained)\b`)
	titleRe   = re(`\b(?:manager|lead|leader|head|captain|president|founder|director|supervisor|chair(?:man|woman|person)?|chief|in charge|foreman|principal)\b`)
	otherOnes = re(`\b(?:the|with|for|to|by|under|assist\w*|support\w*|report\w*)\s+(?:the |my |our |an? )?(?:[\w-]+ ){0,2}(?:manager|lead|leader|head|director|supervisor|president|chief|principal|coordinator)\b`)
)

func (s source) ledPeople() bool {
	for _, l := range s.lines {
		if isEntry(l.text) || l.entry < 0 {
			if titleRe.MatchString(otherOnes.ReplaceAllString(l.text, "")) {
				return true
			}
		}
		if teamProof.MatchString(l.text) && (!modestRe.MatchString(l.text) || didLead.MatchString(l.text)) && (peopleRe.MatchString(l.text) || titleRe.MatchString(s.headOf(l))) {
			return true
		}
	}
	return false
}

// soleIn is "the only one responsible" in other languages.
var soleIn = re(`(?:^|\s)(?:(?:la |el |der |die )?(?:única|único|unique|seule?|unico|unica|enige|jedyn\pL+) (?:responsable|responsável|responsabile|verantwoordelijke|odpowiedzialn\pL+)|alleinige\pL* verantwort\pL*|allein(?:ig)? verantwortlich\pL*)`)

func re(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)` + s) }

// ranks are verbs of leading. They need the same in the job they are told of, and for leading
// people a line that is about people.
var (
	leads = []struct{ claim, proof *regexp.Regexp }{
		{re(`\b(led|spearheaded|headed(?: up)?|in charge of|at the head of|(?:technical|team|tech|project) lead(?:er)?|oversaw|overseen)\b(?: (\w+))?`),
			re(`\b(?:led|lead|leads|leading|leader|leadership|head|headed|spearhead\w*|chair\w*|captain|president|coordinat\w*|organi[sz]ed|managed|manager|in charge|oversaw|founder|co-founder|founded|responsible for|owner|owned)\b`)},
		{re(`\b(managed|supervised|directed|ran a team)\b(?: (\w+))?`),
			re(`\b(?:manag\w*|supervis\w*|direct(?:ed|or|ing)|led|lead|leads|leading|leader|head|headed|coordinat\w*|chair\w*|captain|president|founder|founded|in charge|ran|responsible for|administ\w*)\b`)},
		{re(`\b(owned)\b(?: (\w+))?`), re(`\b(?:own\w*|led|lead|sole\w*|responsible|in charge|maintain\w*|founder|founded|built|created|developed|designed)\b`)},
		{re(`\b(mentored|coached|trained)\b(?: (\w+))?`), re(`\b(?:mentor\w*|coach\w*|train\w*|taught|teach\w*|tutor\w*|onboard\w*)\b`)},
		{re(`\b(founded|co-founded)\b(?: (\w+))?`), re(`\b(?:found(?:ed|er|ing)|co-?found\w*|started)\b`)},
	}
	peopleRe = re(`\b(?:team|teams|engineers?|developers?|people|interns?|members?|staff|colleagues|reports|volunteers|students|juniors?|analysts?|designers?|group|department)\b`)
	aloneRe  = re(`^(?:to|by|in|on|with|for|well)$`) // "led to faster pages", "managed to", "trained in"

	didLead = re(`\b(?:led|managed|supervised|directed|coordinated|headed|chaired|organi[sz]ed|founded|mentored|trained|taught|coached|tutored|owned|built|created|developed|designed)\b`)
	nounRe  = re(`lead|charge|head`)

	// A modest line may not turn into a proud one.
	modestRe = re(`\b(?:help(?:ed|ing|s)?|support(?:ed|ing|s)?|assist\w*|contribut\w*|participat\w*|part of|took part|proof[- ]of[- ]concept|poc|prototyp\w*|pilot\w*|experiment\w*|explor\w*|shadow\w*|learn\w*|course\w*|basics?|familiar\w*|exposure|introduct\w*|co-?(?:built|wrote|authored|developed|created|led)|together with|alongside|collaborat\w*|work(?:ed|ing)? (?:with|on a team)|joined|as an? intern)\b`)
	proudRe  = re(`\b(?:built|build|led|developed|created|designed|owned|delivered|launched|ran|run|managed|architected|implemented|migrated|moved|established|introduced|drove|rolled out|set up|shipped|directed|in charge|selected|chose|picked|disappeared|eliminated|vanished)\b`)
)

// claims finds what a statement about the user says that the lines it may rest on do not.
func (s source) claims(line string, e int) []Problem {
	var out []Problem
	bad := func(tok, why string) {
		out = append(out, Problem{Token: strings.TrimSpace(tok), Line: strings.TrimSpace(line), Hard: true, Why: why})
	}
	scope := s.about(e)
	where := "your CV"
	if e >= 0 {
		where = "that part of your CV"
	}
	words := content(line)

	for _, n := range numbers(noDates(line)) {
		if n.val == "" || s.counted(n, scope, words) {
			continue
		}
		bad(n.raw, "This number is not in "+where+", or it counts something else there.")
	}
	for _, r := range leads {
		m := r.claim.FindStringSubmatch(line)
		if m == nil || m[2] != "" && aloneRe.MatchString(m[2]) && !nounRe.MatchString(m[1]) {
			continue
		}
		after := line[strings.Index(line, m[1])+len(m[1]):]
		people := peopleRe.MatchString(first(after, 40)) || strings.Contains(strings.ToLower(m[1]), " lead") || strings.EqualFold(m[1], "ran a team")
		ok := false
		for _, l := range scope {
			if modestRe.MatchString(l.text) && !didLead.MatchString(l.text) {
				continue // "assisted the head nurse"
			}
			ok = ok || r.proof.MatchString(l.text) && (!people || peopleRe.MatchString(l.text) || l.entry < 0 && e < 0)
		}
		if !ok {
			bad(m[1], "Nothing in "+where+" says you had this role.")
		}
	}
	for _, x := range strong {
		if m := x.claim.FindString(line); m != "" && !x.proof.MatchString(s.body) && !said(out, m) {
			bad(m, "Your CV does not say this.")
		}
	}
	if m := teamClaim.FindString(line); m != "" && !said(out, m) && !s.ledPeople() {
		bad(m, "Your CV does not say this.")
	}
	if m := re(`\bbilingual\b`).FindString(line); m != "" && !strings.Contains(strings.ToLower(s.text), "bilingual") {
		best := 0
		for _, n := range s.speaks {
			if n >= 6 {
				best++
			}
		}
		if best < 2 && len(s.speaks) > 1 {
			bad(m, "Your CV does not name two languages at this level.")
		}
	}
	if m := re(`\bcertifi(?:ed|cation|cate)s?\b`).FindString(line); m != "" { // certified in what
		ok := false
		mine := match.Terms(line)
		for _, l := range s.lines {
			ok = ok || re(`certif`).MatchString(l.text+s.headOf(l)) && (len(mine) == 0 || shared(mine, match.Terms(l.text+s.headOf(l))) > 0)
		}
		if !ok && re(`certif`).MatchString(s.text) {
			bad(m, "Your CV does not show this certificate.")
		}
	}
	for _, p := range s.howWell(line) {
		bad(p.Token, p.Why)
	}
	if m := causeRe.FindString(line); m != "" && !fellRe.MatchString(line) {
		for _, l := range scope {
			if !fellRe.MatchString(l.text) || causeRe.MatchString(l.text) {
				continue
			}
			for _, n := range numbers(noDates(line)) {
				for _, h := range l.nums {
					if n.val == h.val && n.kind == h.kind && n.kind != "" && n.kind != "years" {
						bad(m, "Your CV says that this happened, not that you caused it: “"+strings.TrimSpace(bulletRe.ReplaceAllString(l.text, ""))+"”")
						m = ""
					}
					if m == "" {
						break
					}
				}
				if m == "" {
					break
				}
			}
			if m == "" {
				break
			}
		}
	}
	if e >= 0 && !isEntry(line) {
		from, to := s.entries[e].span()
		for d := range datesIn(line) {
			if y, _ := strconv.Atoi(first(d, 4)); y > 0 && from > 0 && (y < from || y > to) {
				bad(first(d, 4), "Your CV gives other years for this one.")
				break
			}
		}
	}
	for i, l := range lang.Names {
		if m := lang.Res[i].FindString(line); m != "" && speakRe.MatchString(line) {
			if !lang.Res[i].MatchString(s.text) {
				bad(strings.Trim(m, " ,.;:()"), "Your CV does not say that you speak "+l+".")
			}
		}
	}
	if m := sinceRe.FindStringSubmatch(line); m != nil {
		ok := false
		for _, x := range s.entries {
			ok = ok || x.dates[m[1]] && (!schoolRe.MatchString(x.head) || schoolRe.MatchString(line))
		}
		if !ok && len(s.entries) > 0 {
			bad(m[1], "No job in your CV has this year.")
		}
	}
	if m := proudRe.FindString(line); m != "" && !s.foreign && !modestRe.MatchString(line) {
		if was := s.modest(line, scope); was != "" {
			bad(m, "Your CV puts it more modestly: “"+was+"”")
		}
	}
	return out
}

// said tells whether a problem was already found with a part of these words.
func said(ps []Problem, words string) bool {
	for _, p := range ps {
		if strings.Contains(strings.ToLower(words), strings.ToLower(p.Token)) {
			return true
		}
	}
	return false
}

// span is the first and the last year of a job.
func (e entry) span() (int, int) {
	from, to := 0, 0
	for d := range e.dates {
		y, _ := strconv.Atoi(first(d, 4))
		if d == "present" {
			y = 9999
		} else if from == 0 || y < from {
			from = y
		}
		to = max(to, y)
	}
	return from, to
}

// lasted says whether one of the jobs in the CV went on for so many years.
func (s source) lasted(years string) bool {
	want, err := strconv.ParseFloat(years, 64)
	if err != nil || want < 1 {
		return false
	}
	now := time.Now()
	for _, e := range s.entries {
		if schoolRe.MatchString(e.head) {
			continue
		}
		from, to := 0, 0 // in months; a job with years only is too rough to count with
		for d := range e.dates {
			y, mo, ok := strings.Cut(d, "-")
			if !ok && d != "present" {
				continue
			}
			yy, _ := strconv.Atoi(y)
			mm, _ := strconv.Atoi(mo)
			at := yy*12 + mm
			if d == "present" {
				at = now.Year()*12 + int(now.Month())
			}
			if d != "present" && (from == 0 || at < from) {
				from = at
			}
			to = max(to, at)
		}
		if from == 0 || to <= from {
			continue
		}
		if long := float64(to-from+1) / 12; long >= want && long < want+1 || math.Abs(long-want) <= 0.25 {
			return true
		}
	}
	return false
}

// say reads a line in its own language and shows what it finds in the words that stand there.
func (s source) say(line string, e int, code string) []Problem {
	en, was := english(line, code)
	ps := s.claims(en, e)
	for i := range ps {
		ps[i].Line = strings.TrimSpace(line)
		if w := was[strings.ToLower(ps[i].Token)]; w != "" {
			ps[i].Token = w
		} else if n, rest, ok := strings.Cut(ps[i].Token, " "); ok && was[n] != "" {
			ps[i].Token = strings.TrimSpace(was[n] + " " + rest)
		}
	}
	return ps
}

var (
	causeRe = re(`\b(?:cut|reduced|lowered|increased|improved|raised|boosted|slashed|saved)\b`)
	fellRe  = re(`\b(?:fell|dropped|rose|went (?:down|up)|declined|grew from)\b`)
)

// twisted finds true words put to a false use: a number that now counts something else, and a
// rank ("led", "managed") that nothing in the sources speaks of.
func (s source) twisted(line string) []Problem {
	var out []Problem
	for _, n := range numbers(noDates(line)) {
		if slices.ContainsFunc(s.lines, func(l sourceLine) bool { return derived(n, l) }) {
			continue
		}
		other := false
		for _, l := range s.lines {
			for _, h := range l.nums {
				if n.kind == "" || h.val != n.val || n.kind == "years" && s.lasted(n.val) {
					continue
				}
				if h.kind == "" && (h.next == "" || h.next == n.next) || sameKind(n.kind, h.kind) {
					n.kind, other = "", false
				} else {
					other = true
				}
			}
		}
		if other && n.kind != "" {
			out = append(out, Problem{Token: n.raw + " " + n.next, Line: line, Hard: true, Why: "This number counts something else in your CV."})
		}
	}
	for _, r := range leads {
		m := r.claim.FindStringSubmatch(line)
		if m == nil || m[2] != "" && aloneRe.MatchString(m[2]) && !nounRe.MatchString(m[1]) || r.proof.MatchString(s.text) {
			continue
		}
		out = append(out, Problem{Token: m[1], Line: line, Hard: true, Why: "Nothing in your CV says you had this role."})
	}
	return out
}

var (
	sinceRe  = re(`\b(?:since|started (?:\w+ )?in|joined in|began (?:\w+ )?in)\s((?:19|20)\d\d)\b`)
	schoolRe = re(`\b(?:universit\w*|college|school|institute|bachelor\w*|master\w*|b\.?sc|m\.?sc|b\.?tech|m\.?tech|ph\.?d|degree|diploma|stud\w+)\b`)
)

var speakRe = re(`\b(?:fluent|speak|spoken|native|proficien\w*|bilingual|language|conversational|[abc][12])\b`)

func first(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (s source) headOf(l sourceLine) string {
	if l.entry >= 0 {
		return "\n" + s.entries[l.entry].head
	}
	return ""
}

// counted reports whether a number stands in one of the lines and counts the same there.
func (s source) counted(n number, scope []sourceLine, words map[string]bool) bool {
	if n.kind == "years" && s.lasted(n.val) {
		return true
	}
	for _, l := range scope {
		for _, h := range l.nums {
			if h.val != n.val || n.per != "" && h.per != "" && n.per != h.per {
				continue
			}
			switch {
			case s.foreign:
				if n.kind == "" || h.kind == "" && n.kind != "years" || sameKind(n.kind, h.kind) {
					return true
				}
			case n.kind != "" && h.kind != "":
				if sameKind(n.kind, h.kind) && (n.kind != "%" || shared(words, l.words) > 0) {
					return true
				}
			case n.kind == "" && n.next == "":
				return true
			case n.next != "" && n.next == h.next:
				return true
			case n.kind != "" && h.next != "": // 14 years is not 14 pipelines, whatever else the lines share
			case len(n.near) > 0 && len(h.near) > 0:
				if shared(n.near, h.near) > 0 {
					return true
				}
			default: // "14 pipelines" and "14 Airflow pipelines"; "over 12 services" and "12 REST APIs"
				if shared(words, l.words) > 0 {
					return true
				}
			}
		}
		if derived(n, l) {
			return true
		}
	}
	return false
}

// derived: "60% faster" is what 95 minutes to 38 comes to, and 71% to 83% is 12 points.
func derived(n number, l sourceLine) bool {
	{
		if n.kind == "%" || n.kind == "points" {
			p, _ := strconv.ParseFloat(n.val, 64)
			for i, a := range l.nums {
				for _, b := range l.nums[i+1:] {
					x, _ := strconv.ParseFloat(a.val, 64)
					y, _ := strconv.ParseFloat(b.val, 64)
					if n.kind == "points" && a.kind == "%" && b.kind == "%" && math.Abs(math.Abs(x-y)-p) < 0.06 {
						return true
					}
					if n.kind == "%" && x > 0 && y > 0 && (a.kind == "" || b.kind == "" || a.kind == b.kind) && math.Abs(math.Abs(1-y/x)*100-p) <= 1 {
						return true
					}
				}
			}
		}
	}
	return false
}

// modest returns the CV's own line when every line that tells of the same thing says that the
// user helped, supported or tried it out.
func (s source) modest(line string, scope []sourceLine) string {
	words, terms := content(line), match.Terms(line)
	best, was := 1, ""
	for _, l := range scope {
		if isEntry(l.text) || strings.HasPrefix(l.text, "#") {
			continue
		}
		n := shared(words, l.words) + shared(terms, match.Terms(l.text)) // a tool in common weighs more than a word
		if n < best || n < 2 {
			continue
		}
		mod := modestRe.MatchString(l.text)
		if n > best {
			best, was = n, ""
			if mod {
				was = l.text
			}
		} else if !mod {
			was = ""
		}
	}
	return strings.TrimSpace(bulletRe.ReplaceAllString(was, ""))
}

// ---------- a whole CV ----------

var (
	rankWords = re(`\b(junior|jr|intern(?:ship)?|trainee|assistant|associate|apprentice|volunteer|freelance|contract|part[- ]time|working student|werkstudent\w*|temporary)\b`)
	rankedUp  = re(`^(?:senior|sr|lead|leading|principal|staff|head|chief|director|manager|vp|president|founder|architect|expert)$`)
	contactRe = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+|(?:https?://)?(?:[\w-]+\.)+[a-z]{2,}(?:/[\w./%-]*)?|\+?\d[\d ()/-]{6,}\d`)
	degrees   = [][]string{{"msc", "master", "masters", "m.sc", "ms", "ma", "meng"}, {"bsc", "bachelor", "bachelors", "b.sc", "bs", "ba", "beng"}, {"phd", "doctorate", "ph.d"},
		{"sr", "senior"}, {"jr", "junior"}, {"intern", "internship"}, {"engineer", "engineering"}, {"univ", "university"}}
)

// VerifyCV compares a tailored CV with the user's own: every job, date, number, skill and
// claim against the place in the CV it is about. known is what else is certainly true about
// the user, such as the contact details in their settings.
func VerifyCV(own, tailored, known string) []Problem {
	var s source
	var out []Problem
	seen := map[string]bool{}
	add := func(ps ...Problem) {
		for _, p := range ps {
			k := strings.ToLower(p.Token) + "|" + p.Line
			if p.Token != "" && !seen[k] {
				seen[k] = true
				out = append(out, p)
			}
		}
	}
	code, from := lang.Of(tailored), lang.Of(own)
	s = readIn(own, from, code)
	translated := code != "" && code != "English" || code != from && from != "" && code != ""
	for _, p := range Verify(own, plainNames(own, tailored)) {
		if s.comesTo(p) || s.sameName(p.Token) || strings.ContainsAny(p.Token, "/@") && sameContact(own+"\n"+known, p.Token) {
			continue
		}
		p.Hard = p.Hard || !translated // a name the CV does not know
		add(p)
	}

	name, cur, section, header := "", -1, "", true
	for _, l := range strings.Split(own, "\n") {
		if strings.HasPrefix(l, "# ") {
			name = l
			break
		}
	}
	lines := strings.Split(tailored, "\n")
	for i := 0; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		switch {
		case l == "" || strings.HasPrefix(l, "---"):
			continue
		case strings.HasPrefix(l, "# "):
			for _, w := range plainWordRe.FindAllString(l, -1) {
				if !hasWord(name, w) && name != "" {
					add(Problem{Token: w, Line: l, Hard: true, Why: "The line with your name says something your own CV does not have there."})
				}
			}
		case strings.HasPrefix(l, "## "):
			cur, section, header = -1, l, false
			add(s.say(l, -1, code)...)
		case isEntry(l):
			head := l
			for i+1 < len(lines) { // the line of dates and place belongs to it
				n := strings.TrimSpace(lines[i+1])
				if n != "" && (bulletRe.MatchString(lines[i+1]) || strings.HasPrefix(n, "#") || isEntry(n) || len(n) > 160) {
					break
				}
				head, i = head+"\n"+n, i+1
			}
			header = false
			var ps []Problem
			cur, ps = s.heading(strings.TrimSpace(head))
			add(ps...)
		case header:
			for _, c := range contactRe.FindAllString(l, -1) {
				if !sameContact(own+"\n"+known, c) {
					add(Problem{Token: c, Line: l, Hard: true, Why: "This is not one of your contact details."})
				}
			}
		case cur < 0 && skillSec.MatchString(section):
			add(s.items(l)...)
			add(s.say(l, -1, code)...)
		default:
			add(s.say(l, cur, code)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Hard && !out[j].Hard })
	return out
}

var degreeWord = re(`^(?:degree|diploma|programme|program)$`)

// readIn reads a CV for a text in another language than its own.
func readIn(own, from, code string) source {
	raw := own
	if from != code || !Reads(from) {
		own, _ = english(own, from)
	} else if from != "" && from != "English" {
		own, _ = english(own, from)
	}
	s := readSource(own)
	s.foreign = code != from && code != "" && from != ""
	if own != raw {
		s.text += "\n" + raw
	}
	return s
}

var (
	vendorRe = regexp.MustCompile(`\b(?:Apache|Google|Amazon|AWS|Microsoft|MS)\s+(\w[\w.+#-]*)`)
	fullName = strings.NewReplacer("Amazon Web Services", "AWS", "Google Cloud Platform", "GCP", "Google Cloud", "GCP", "Elastic MapReduce", "EMR")
)

// plainNames writes "Apache Airflow" as "Airflow" when the CV shows Airflow.
func plainNames(own, s string) string {
	shown := match.Shown(own)
	return vendorRe.ReplaceAllStringFunc(fullName.Replace(s), func(m string) string {
		w := vendorRe.FindStringSubmatch(m)[1]
		for t := range match.Terms(w) {
			if shown[t] {
				return w
			}
		}
		return m
	})
}

// sameName: the CV has the word, or one that means the same.
func (s source) sameName(tok string) bool {
	low := strings.ToLower(tok)
	if low == "" || tok[0] >= '0' && tok[0] <= '9' || match.Everyday(low) {
		return false
	}
	shown := match.Shown(s.text)
	if low == "pyspark" {
		return shown["python"] && shown["spark"]
	}
	return umbrella[low] && shown[low] || wordVal[low] != "" || hasWord(s.text, tok)
}

// comesTo: the number is not in the CV as such but follows from it ("60% faster", "four years").
func (s source) comesTo(p Problem) bool {
	if p.Token == "" || p.Token[0] < '0' || p.Token[0] > '9' {
		return false
	}
	for _, n := range numbers(p.Line) {
		if strings.HasPrefix(p.Token, n.raw) || strings.HasPrefix(n.raw, p.Token) {
			return s.counted(n, s.lines, content(p.Line))
		}
	}
	return false
}

// heading finds the job, project or degree a heading is about, and what differs.
func (s source) heading(head string) (int, []Problem) {
	if len(s.entries) == 0 {
		return -1, nil
	}
	words := plainWordRe.FindAllString(noDates(head), -1)
	best, left := -1, []string(nil)
	for i, e := range s.entries {
		var miss []string
		hit := 0
		for _, w := range words {
			switch {
			case nothing[strings.ToLower(w)] || degreeWord.MatchString(w) && schoolRe.MatchString(e.head) || nowRe.MatchString(w) || re(`^`+monthName+`$`).MatchString(w):
			case hasWord(e.head, w):
				hit++
			case hasWord(e.all, w) && !rankedUp.MatchString(w):
			default:
				miss = append(miss, w)
			}
		}
		if hit > 0 && (best < 0 || len(miss) < len(left)) {
			best, left = i, miss
		}
	}
	line := strings.SplitN(head, "\n", 2)[0]
	if best < 0 {
		return -1, []Problem{{Token: strings.Trim(line, "#* "), Line: line, Hard: true, Why: "Your CV has no such job, project or degree."}}
	}
	e := s.entries[best]
	var out []Problem
	for _, w := range left {
		if s.placeOnly(head, w) {
			continue
		}
		out = append(out, Problem{Token: w, Line: line, Hard: true, Why: "Your CV does not have this here: “" + strings.Trim(strings.SplitN(e.head, "\n", 2)[0], "#* ") + "”"})
	}
	for d := range datesIn(head) {
		if !e.dates[d] && len(e.dates) > 0 {
			if strings.Contains(d, "-") && !e.dates[d[:4]] {
				continue // the year is named already
			}
			out = append(out, Problem{Token: d, Line: line, Hard: true, Why: "The dates of this one are different in your CV: “" + strings.Trim(strings.ReplaceAll(e.head, "\n", ", "), "#* ") + "”"})
		}
	}
	for _, m := range rankWords.FindAllStringIndex(e.head, -1) {
		rank := e.head[m[0]:m[1]]
		stemmed := strings.ToLower(first(rank, 6))
		if strings.Contains(strings.ToLower(head), stemmed) {
			continue
		}
		next := plainWordRe.FindString(e.head[m[1]:])
		prev := ""
		if p := plainWordRe.FindAllString(e.head[:m[0]], -1); len(p) > 0 {
			prev = p[len(p)-1]
		}
		if next != "" && hasWord(head, next) || prev != "" && hasWord(head, prev) {
			out = append(out, Problem{Token: rank, Line: line, Hard: true, Why: "“" + rank + "” was left out of the title, which makes the job sound bigger than it was."})
		}
	}
	return best, out
}

// placeOnly: the word is a part of the heading of its own, such as ", Portugal", and the CV's
// first lines name that place too.
func (s source) placeOnly(head, w string) bool {
	for _, part := range regexp.MustCompile(`[,|·•()\n]|\s[-–—]\s`).Split(head, -1) {
		if !hasWord(part, w) {
			continue
		}
		for _, x := range plainWordRe.FindAllString(part, -1) {
			if !hasWord(s.contact, x) {
				return false
			}
		}
		return true
	}
	return false
}

// hasWord looks for a whole word, or one that means the same.
func hasWord(text, w string) bool {
	text, w = strings.ToLower(text), strings.ToLower(strings.TrimSuffix(strings.ReplaceAll(strings.ReplaceAll(w, "’", ""), "'", ""), "."))
	find := func(x string) bool {
		for from := 0; ; {
			i := strings.Index(text[from:], x)
			if i < 0 {
				return false
			}
			a, b := from+i, from+i+len(x)
			if (a == 0 || !isLetter(text[a-1])) && (b == len(text) || !isLetter(text[b]) || text[b] == 's' && (b+1 == len(text) || !isLetter(text[b+1]))) {
				return true
			}
			from = a + 1
		}
	}
	if find(w) || len(w) > 4 && strings.HasSuffix(w, "s") && find(w[:len(w)-1]) {
		return true
	}
	for _, g := range degrees {
		for _, x := range g {
			if x != w {
				continue
			}
			for _, y := range g {
				if find(y) {
					return true
				}
			}
		}
	}
	return false
}

func sameContact(src, c string) bool {
	digits := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, s)
	}
	if d := digits(c); len(d) >= 7 && !strings.ContainsAny(c, "@abcdefghijklmnopqrstuvwxyz") {
		return strings.Contains(digits(src), d)
	}
	bare := func(s string) string {
		s = strings.ToLower(strings.TrimRight(s, "/."))
		return strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://"), "www.")
	}
	return strings.Contains(bare(src), bare(c)) || len(match.Terms(c)) > 0 && !strings.Contains(c, "/") && !strings.Contains(c, "@") // "Node.js"
}

// ---------- lists of skills ----------

var (
	itemSep = regexp.MustCompile(`[,;|·•/()\n]|\s[-–—]\s`)
	vendors = re(`^(?:apache|google|amazon|aws|microsoft|ms|adobe|the|and|or|with|incl(?:uding)?|e\.?g\.?|basic|advanced|good|strong)$`)
)

// items checks a line of skills or languages one by one: each has to be in the CV.
func (s source) items(line string) []Problem {
	var out []Problem
	list := strings.ReplaceAll(strings.ReplaceAll(bulletRe.ReplaceAllString(line, ""), "**", ""), "`", "")
	if i := strings.Index(list, ":"); i >= 0 && i < 40 {
		list = list[i+1:] // "Backend: Go, SQL"
	}
	all, named, shown := s.text, match.Terms(s.text), match.Shown(s.text)
	for _, item := range itemSep.Split(strings.ReplaceAll(strings.ReplaceAll(list, "CI/CD", "CI-CD"), "ci/cd", "CI-CD"), -1) {
		item = strings.Trim(item, " .*_")
		if item == "" || len(strings.Fields(item)) > 6 || proudRe.MatchString(item) { // a sentence, which claims() reads
			continue
		}
		if levelWord.MatchString(item) && len(spoken(line, true)) > 0 { // howWell compares it for its own language
			continue
		}
		known := true
		terms := match.Terms(item)
		for t := range terms {
			known = known && (named[t] || umbrella[t] && shown[t])
		}
		if len(terms) == 0 || !known {
			known = true
			for _, w := range plainWordRe.FindAllString(item, -1) {
				if !vendors.MatchString(w) && !hasWord(all, w) && !sameStem(all, w) {
					known = false
				}
			}
			if match.Everyday(strings.ToLower(item)) && !named[strings.ToLower(item)] || len(item) == 1 && !named[strings.ToLower(item)] {
				known = false
			}
		}
		if v := regexp.MustCompile(`\s\d[\d.]*$`).FindString(item); v != "" && !strings.Contains(strings.ToLower(all), strings.ToLower(item)) {
			known = false // "Airflow 3" is a claim of its own
		}
		if !known && !s.sameName(item) {
			out = append(out, Problem{Token: item, Line: line, Hard: true, Why: "Your CV does not list this."})
		}
	}
	return out
}

func sameStem(text, w string) bool {
	st := stem(w)
	for _, x := range plainWordRe.FindAllString(text, -1) {
		if stem(x) == st {
			return true
		}
	}
	return false
}

// umbrella are names that stand for tools the CV does show: BigQuery is a part of GCP.
var umbrella = map[string]bool{"gcp": true, "aws": true, "azure": true, "sql": true, "nosql": true, "etl": true, "elt": true, "git": true, "ci/cd": true, "spark": true, "python": true, "css": true, "javascript": true}

// ---------- letters and messages ----------

var (
	clauseEnd = regexp.MustCompile(`[;:—]\s*|,\s+|\s+(?:which|because|so that|where)\s+`)
	meRe      = regexp.MustCompile(`\b(?:I|I'm|I've|I’m|I’ve)\b|(?i)\b(?:my|me)\b`)
	youRe     = re(`\byou(?:r|rs|'re|’re|'ve)?\b`)
)

// farewell is the line above a signature.
var farewell = regexp.MustCompile(`(?i)^(?:(?:(?:with )?(?:kind|best|warm|many)(?:est)? )?(?:regards|wishes|thanks)|(?:yours )?(?:sincerely|faithfully|truly)(?: yours)?|(?:all the )?best|thank you|thanks|cheers|mit freundlichen grüßen|(?:viele|beste|freundliche) grüße|cordialement|bien cordialement|un saludo|saludos(?: cordiales)?|atentamente|cordiali saluti|met vriendelijke groet(?:en)?|z poważaniem|pozdrawiam)[,.!]?$`)

// signedAs returns the name under a letter when no part of it is in the CV.
func signedAs(own, text string) string {
	lines := strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' })
	for i, l := range lines[:max(0, len(lines)-1)] {
		if !farewell.MatchString(strings.TrimSpace(l)) {
			continue
		}
		name := strings.TrimSpace(lines[i+1])
		ws := strings.Fields(strings.Trim(name, ",."))
		if len(ws) == 0 || len(ws) > 4 || farewell.MatchString(name) || strings.ContainsAny(name, "[]{}<>@:0123456789") {
			continue
		}
		known := false
		for _, w := range ws {
			r, _ := utf8.DecodeRuneInString(w)
			known = known || !unicode.IsUpper(r) || hasWord(own, w)
		}
		if !known {
			return name
		}
	}
	return ""
}

// Claims checks what a text says about the user, sentence by sentence, against what is known
// about them. What it says about the reader is left alone.
//
// others is what the text may name besides: the company, the job, its place.
func Claims(own, others, text string) []Problem {
	whole, home := textIn(text), lang.Of(own)
	read := map[string]source{}
	var out []Problem
	if n := signedAs(own, text); n != "" {
		out = append(out, Problem{Token: n, Line: n, Hard: true, Why: "This is signed with a name that is not in your CV."})
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		code := whole
		if l := lineIn(line); l != "" { // one paragraph may be in another language
			code = l
		}
		s, ok := read[code]
		if !ok {
			s = readIn(own, home, code)
			read[code] = s
		}
		far := code != "" && code != "English" // many languages say "built", not "I built"
		for _, own1 := range sentenceRe.Split(line, -1) {
			sen, _ := english(own1, code)
			if m := soleIn.FindString(own1); m != "" && !re(`\bsole|\balone\b|single-?hand|on my own|myself`).MatchString(own) && !seen["sole"] {
				seen["sole"] = true
				out = append(out, Problem{Token: strings.TrimSpace(m), Line: strings.TrimSpace(own1), Hard: true, Why: "Your CV does not say this."})
			}
			if !meRe.MatchString(sen) && !far || far && !meRe.MatchString(sen) && theyWant.MatchString(sen) {
				continue
			}
			at := s.jobNamed(sen)
			mine := false
			for _, raw := range clauseEnd.Split(own1, -1) {
				c, _ := english(raw, code)
				mine = mine || far || meRe.MatchString(c) || meRe.MatchString(sen) && opening.MatchString(c)
				if m := saidRe.FindString(c); m != "" && !saidRe.MatchString(own) && !seen[m] {
					seen[m] = true
					out = append(out, Problem{Token: m, Line: strings.TrimSpace(sen), Hard: true, Why: "Only you can know this."})
				}
				if !mine || youRe.MatchString(c) || !far && !meRe.MatchString(c) && !proudRe.MatchString(c) && !boldRe.MatchString(c) || notYet.MatchString(c) {
					continue
				}
				ps := append(s.say(raw, at, code), s.strangers(raw, own1, others, code)...)
				if d := s.otherMonth(c, others); d != "" {
					ps = append(ps, Problem{Token: d, Hard: true, Why: "Your CV does not give this month for anything."})
				}
				if was := s.otherCause(c); was != "" && len(ps) == 0 {
					ps = append(ps, Problem{Token: causal.FindString(c), Why: "Your CV gives another reason for this number: “" + was + "”"})
				}
				have := match.Shown(own)
				for t := range match.Terms(c) {
					if !have[t] && !wishRe.MatchString(c) {
						ps = append(ps, Problem{Token: asWritten(c, t), Line: sen, Hard: true, Why: "Your CV does not show this."})
					}
				}
				if len(ps) == 0 && !far && at < 0 && !wishRe.MatchString(c) && !opinion.MatchString(c) && didRe.MatchString(c) {
					if w := s.unheard(c, others); w != "" {
						ps = append(ps, Problem{Token: w, Why: "No line of your CV says anything like this. Keep it only if it is true."})
					}
				}
				if m := fieldRe.FindStringSubmatch(c); m != nil {
					for _, w := range plainWordRe.FindAllString(m[1], -1) {
						if len(w) > 4 && !plainWords[stem(w)] && !sameStem(own, w) && !sameThing(own, w) && !hasWord(others, w) {
							ps = append(ps, Problem{Token: w, Why: "Your CV does not speak of this. Keep it only if it is true."})
						}
					}
				}
				for _, p := range ps {
					if !seen[strings.ToLower(p.Token)] {
						seen[strings.ToLower(p.Token)] = true
						p.Line = strings.TrimSpace(own1)
						out = append(out, p)
					}
				}
			}
		}
	}
	return out
}

var (
	// opening is how a sentence about oneself begins before it says "I".
	opening = re(`^\W*(?:having|being|as|with|by|after|\w+ing)\b`)
	// boldRe are words that claim something even in a part of a sentence without "I".
	boldRe = re(`\b(?:doubled|tripled|halved|quadrupled|twofold|threefold|bilingual|promoted|budgets?|first[- ]class|with distinction|award-winning)\b`)
	causal = re(`\b(?:is what|are what|was what|thanks to|because of|led to|resulted in|which (?:cut|raised|saved|reduced|brought|lifted)|brought|drove)\b`)
	months = regexp.MustCompile(`(?i)\b` + monthName + `\.?,? ?(?:'|’)?(?:19|20)\d\d\b`)
)

// otherMonth finds a month the CV never names, when the CV does give months: a wrong start date
// is easy to miss, because its year often stands somewhere else in the CV.
func (s source) otherMonth(c, others string) string {
	have := datesIn(s.text)
	n := 0
	for d := range have {
		if len(d) > 4 && d != "present" {
			n++
		}
	}
	if n < 2 || soonRe.MatchString(c) {
		return ""
	}
	known := datesIn(others)
	for _, m := range months.FindAllString(c, -1) {
		for d := range datesIn(m) {
			if len(d) > 4 && !have[d] && !known[d] {
				return m
			}
		}
	}
	return ""
}

// soonRe: a start date still to come is a wish, not a fact of the CV.
var soonRe = re(`\b(?:available|start(?:ing)?|join you|free|relocat\w+|graduat\w+|finish\w*|complet\w+|will|can|could)\b`)

// otherCause returns the CV's line for a number when a text gives the credit to work that
// stands in another line.
func (s source) otherCause(c string) string {
	if s.foreign || !causal.MatchString(c) {
		return ""
	}
	words := content(c)
	for _, n := range numbers(noDates(c)) {
		var home []sourceLine
		for _, l := range s.lines {
			for _, h := range l.nums {
				if h.val == n.val && h.kind == n.kind {
					home = append(home, l)
					break
				}
			}
		}
		if len(home) != 1 || n.kind == "" && len(n.val) < 4 && !strings.Contains(n.val, ".") {
			continue
		}
		for _, l := range s.lines {
			if l.text == home[0].text || isEntry(l.text) {
				continue
			}
			only := 0
			for w := range words {
				if l.words[w] && !home[0].words[w] {
					only++
				}
			}
			if only >= 3 {
				return strings.TrimSpace(bulletRe.ReplaceAllString(home[0].text, ""))
			}
		}
	}
	return ""
}

var (
	theyWant = re(`\brequires\b|\byou\b`)
	// "I have not used Tableau" owns up to a gap: nothing to hold against the CV.
	notYet  = re(`\b(?:not (?:yet )?(?:used|worked|built|written|had|done|led|managed)|never|haven't|haven’t|have not|don't (?:have|know|speak)|don’t (?:have|know|speak)|do not (?:have|know|speak)|no (?:experience|background)|new to me)\b`)
	didRe   = re(`\bI (?:also |then |have |had |was |am )?\w+(?:ed|t|e)\b|\bmy \w+`)
	laterRe = re(`\b(?:now|today|currently|since then|later|after|afterwards)\b`)
)

// opinion is what the writer thinks, not what they did: "What I value about this project".
var opinion = re(`\b(?:what )?I (?:also |really )?(?:value|like|enjoy|admire|love|believe|think|see|care about)\b`)

// sameThing knows that a Bachelor is a degree and that an analyst does analysis.
func sameThing(own, w string) bool {
	for _, f := range families {
		if f.MatchString(w) && f.MatchString(own) {
			return true
		}
	}
	return false
}

var families = []*regexp.Regexp{
	re(`\b(?:degrees?|bachelor\w*|master(?:'s|s)? (?:of|in|degree)|b\.?sc|m\.?sc|b\.?tech|m\.?tech|b\.?eng|ph\.?d|mba|licen[cs]\w+|diplom\w*)\b`),
	re(`\banaly(?:st|sts|sis|ses|tics?|tical|s?e[sd]?|zing|sing)\b`),
	re(`\bdevelop(?:er|ers|ment|ed|ing|s)?\b`), re(`\bengineer(?:s|ing|ed)?\b`), re(`\bteach(?:er|ers|ing)?\b|\btaught\b`), re(`\bmanag(?:er|ers|ement|ed|ing)\b`),
}

// jobNamed is the one job a sentence speaks of ("At Sklep Morski I …"), or -1.
func (s source) jobNamed(sen string) int {
	found := -1
	if laterRe.MatchString(sen) {
		return -1
	}
	for i, e := range s.entries {
		if schoolRe.MatchString(e.head) {
			continue
		}
		hits := 0
		for _, w := range plainWordRe.FindAllString(strings.SplitN(e.head, "\n", 2)[0], -1) {
			if len(w) < 4 || !isTitle(w) || rankWords.MatchString(w) || hasWord(s.contact, w) || softAllowed[strings.ToLower(w)] {
				continue
			}
			alone := true
			for k, o := range s.entries {
				alone = alone && (k == i || !hasWord(o.head, w))
			}
			if alone && regexp.MustCompile(`\b(?:at|for|with|in|joined) (?:the )?(?:\pL+ ){0,2}`+regexp.QuoteMeta(w)+`\b`).MatchString(strings.Replace(sen, "At ", "at ", 1)) {
				hits++
			}
		}
		if hits > 0 {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	return found
}

// unheard names a word of a claim of which the CV and the posting have next to nothing.
func (s source) unheard(c, others string) string {
	known, total, odd := 0, 0, ""
	for _, w := range plainWordRe.FindAllString(c, -1) {
		if len(w) < 4 || plainWords[stem(w)] || softAllowed[strings.ToLower(w)] || glue[strings.ToLower(w)] {
			continue
		}
		total++
		if hasWord(s.text, w) || sameStem(s.text, w) || sameThing(s.text, w) || hasWord(others, w) || sameStem(others, w) {
			known++
		} else if len(w) > len(odd) {
			odd = w
		}
	}
	if total >= 3 && known*4 < total {
		return odd
	}
	return ""
}

// glue are words that carry no claim, however long they are.
var glue = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`because although though while whereas therefore however moreover myself yourself understand know come came comes think feel felt always often never really very well
		even still only just also closer better best good great much many most some such here there today since until during without between among along again already quite rather would could should might must`) {
		glue[w] = true
	}
}

// WithoutGaps leaves out the parts of a text where the user owns up to not knowing something.
func WithoutGaps(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if notYet.MatchString(line) {
			var keep []string
			for _, sen := range sentenceRe.Split(line, -1) {
				for _, c := range clauseEnd.Split(sen, -1) {
					if !notYet.MatchString(c) {
						keep = append(keep, c)
					}
				}
			}
			lines[i] = strings.Join(keep, ". ")
		}
	}
	return strings.Join(lines, "\n")
}

// strangers are names in a claim that nobody mentioned: "At Google I built similar systems".
func (s source) strangers(clause, sentence, others, code string) []Problem {
	if wishRe.MatchString(clause) {
		return nil
	}
	var out []Problem
	from := max(0, strings.Index(sentence, clause))
	for _, m := range wordRe.FindAllStringIndex(clause, -1) {
		w := strings.Trim(clause[m[0]:m[1]], "./-")
		if len(w) < 3 || !isTitle(w) && !isTechToken(w) || from+m[0] == 0 || sentenceStart(sentence, from+m[0]) && actWord.MatchString(w) || softAllowed[strings.ToLower(w)] || letterWords[strings.ToLower(w)] || hasWord(s.text, w) || hasWord(others, w) || s.sameName(w) {
			continue
		}
		if part, _, ok := strings.Cut(w, "-"); code == "German" && (!isTechToken(w) || twoNouns.MatchString(w) || ok && hasWord(s.text, part)) {
			continue // every noun has a capital, and "C1-Niveau" is one
		}
		// Names of places change with the language and the case ("w Warszawie").
		hard := code == "" || code == "English" || isTechToken(w)
		out = append(out, Problem{Token: w, Hard: hard, Why: "Neither your CV nor the posting names this."})
	}
	return out
}

// actWord is how a heading of a letter begins: "**Tracking a metric over time.** I wrote …".
var actWord = regexp.MustCompile(`(?:ing|ed|ion|ity|ment|ance|ence)$`)

var letterWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`monday tuesday wednesday thursday friday saturday sunday english internet european american british indian german french spanish
		madame monsieur señor señora señores herr frau herren damen
		christmas easter linkedin email dear regards sincerely best kind hiring manager recruiter recruiting recruitment talent acquisition`) {
		letterWords[w] = true
	}
}

// Statement checks one sentence about the user that does not say "I", such as a strength an AI
// lists: "Led six engineers", "You worked at Google". others is what else it may name.
func Statement(own, others, text string) []Problem {
	s := readSource(own)
	ps := append(s.claims(text, -1), s.strangers(text, text, others, "")...)
	have := match.Shown(own)
	for t := range match.Terms(text) {
		if !have[t] && !s.sameName(t) {
			ps = append(ps, Problem{Token: asWritten(text, t), Line: text, Hard: true, Why: "Your CV does not show this."})
		}
	}
	return ps
}

var (
	fieldRe    = re(`\b(?:experience|background|expertise|knowledge|skilled|expert) (?:in|of|with) ([^.;:]+)`)
	saidRe     = re(`\btold me (?:to|about)\b|\breferred me\b|\b(?:use|used|using|love|loved) your (?:product|app|tool|platform|service)s?\b|\bcustomer of yours\b|\bwe (?:met|spoke) (?:at|in|last)\b`)
	sentenceRe = regexp.MustCompile(`[.!?](?:\s+|$)`)
	// "I would like to learn Kubernetes", "I have not used Snowflake": no claim.
	wishRe = re(`\b(?:would|want|like to|hope|eager|learn\w*|interested|curious|excited|look(?:ing)? forward|not (?:yet )?(?:used|worked)|never|haven't|haven’t|have not|don't|don’t|do not|new to|admire|read|saw|noticed|enjoyed)\b`)
)

var theyAsk = regexp.MustCompile(`(?i)(^|[.!?;:\n]\s*|, (?:and|but) )(?:you|your (?:posting|team|advert|ad|company|role)|the (?:role|job|posting|position|advert|ad)) (?:also )?(?:asks?|wants?|needs?|requires?|calls?|looks?|are looking|is looking|are asking)\b[^.!?;\n]*`)

// WithoutAsks leaves out what a letter says the employer asks for: "You ask for three years; I
// have four" claims four years, not three. A clause that also speaks of the writer stays.
func WithoutAsks(md string) string {
	return theyAsk.ReplaceAllStringFunc(md, func(c string) string {
		if meRe.MatchString(c) {
			return c
		}
		return theyAsk.FindStringSubmatch(c)[1]
	})
}
