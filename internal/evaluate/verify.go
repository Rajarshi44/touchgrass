package evaluate

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/ground"
	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/match"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// An AI can misread a posting or a CV. Verify holds its answer against both texts and takes
// out what they do not support, before a score is made from it.

var (
	quoted   = regexp.MustCompile(`["“«「„]([^"”»」“]{6,}?)["”»」“]|(?:^|[\s(:])['‘]([^'’]{6,}?)['’](?:$|[\s.,;)])`)
	digits   = regexp.MustCompile(`\d[\d,.]*`)
	visaTalk = regexp.MustCompile(`(?i)visa|sponsor|work permit|right to work|authori[sz](ed|ation)|eligible to work|citizen|relocat|immigration|visum|arbeitserlaubnis|ビザ|在留|就労`)
	theirs   = regexp.MustCompile(`(?i)\b(?:posting|asks?|asked|wants?|requires?|required|needs?|they|their|role|job)\b`)
)

var (
	sentences = regexp.MustCompile(`[^.!?]*(?:[.!?]+(?:\s+|$)|[.!?]+|$)`)
	aboutYou  = regexp.MustCompile(`(?i)\byou(?:r|'ve|’ve|'re|’re)?\b`)
	ahead     = regexp.MustCompile(`(?i)\b(?:would|will|could|can|should|may|might|if|must|need to|you'd|you’d|you'll|you’ll)\b`)
	sayIt     = regexp.MustCompile(`(?i)^(?:say|state|claim|write|mention|highlight|stress|emphasi[sz]e|show|lead with|open with|add)\b(?: that)?`)
	ifTrue    = regexp.MustCompile(`(?i)\bif\b|\bonly\b|\btrue\b`)
)

// flat makes two texts comparable: small letters, one space, no punctuation that models like to change.
func flat(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'", "–", "-", "—", "-", "*", "", "_", " ", "`", "", "\u200b", "", "\u00a0", " ").Replace(strings.ToLower(s))
	return strings.Trim(strings.Join(strings.Fields(s), " "), " .,;:!?…")
}

// Said reports whether the text contains the quoted words. A quote may leave out a part ("…").
func Said(text, quote string) bool {
	text, found := flat(text), false
	for _, part := range regexp.MustCompile(`…|\.\.\.|\[[^\]]*\]`).Split(quote, -1) {
		if part = flat(part); len(part) < 4 {
			continue
		}
		if !strings.Contains(text, part) {
			return false
		}
		found = true
	}
	return found
}

// Verify corrects a result against the CV and the posting. It returns what it changed, in
// plain words, and whether the answer was wrong enough to be worth asking again.
func Verify(r Result, cvText string, j store.Job, k Known) (Result, []string, bool) {
	posting := strings.Join([]string{j.Title, j.Company, j.Location, j.Salary, j.Description}, "\n")
	have, asked := match.Shown(cvText), match.Terms(j.Title+"\n"+j.Description)
	var notes []string
	doubt := false
	note := func(format string, a ...any) { notes = append(notes, fmt.Sprintf(format, a...)) }

	var blockers []string
	for _, b := range r.Blockers {
		if strings.TrimSpace(b) == "" {
			continue
		}
		why := k.wrong(b, cvText, posting)
		if why == "" {
			blockers = append(blockers, b)
			continue
		}
		doubt = true
		note("The AI said this rules you out, but %s, so it does not lower the score: %s", why, b)
		r.Gaps = append(r.Gaps, Gap{Gap: b, Severity: "major", Mitigation: "Check this one in the posting yourself."})
	}
	r.Blockers = blockers

	// untrue lists what a sentence says about the user and the CV does not.
	untrue := func(s string) []string {
		var not []string
		for _, p := range cv.Statement(cvText, posting, s) {
			if p.Hard && !(p.Token[0] >= '0' && p.Token[0] <= '9' && theirs.MatchString(s) && strings.Contains(cv.Digits(posting), p.Token)) {
				not = append(not, p.Token)
			}
		}
		return not
	}
	wrongs := 0
	// honest leaves out the sentences that tell the user something untrue about themselves.
	honest := func(where, text string) string {
		var keep []string
		for _, s := range sentences.FindAllString(text, -1) {
			if aboutYou.MatchString(s) && !negated.MatchString(s) && !ahead.MatchString(s) {
				if not := untrue(strings.TrimRight(strings.TrimSpace(s), ".!?")); len(not) > 0 {
					wrongs++
					note("Taken out of %s, because your CV does not show %s: %s", where, strings.Join(not, ", "), strings.TrimSpace(s))
					continue
				}
			}
			keep = append(keep, s)
		}
		return strings.TrimSpace(strings.Join(keep, ""))
	}
	r.Summary = honest("the summary", r.Summary)
	for _, d := range Dimensions {
		if x, ok := r.Scores[d.Key]; ok {
			if x.Score < 1 || x.Score > 5 {
				doubt = true
				note("The AI gave %d for %s. The scale is 1 to 5, so it counts as %d.", x.Score, strings.ToLower(d.Label), clamp(x.Score, 1, 5))
				x.Score = clamp(x.Score, 1, 5)
			}
			x.Why = honest("the reason for "+strings.ToLower(d.Label), x.Why)
			r.Scores[d.Key] = x
		}
	}
	var tips, stories []string
	for _, t := range r.TailoringTips {
		if m := sayIt.FindStringIndex(t); m != nil && !negated.MatchString(t) && !ifTrue.MatchString(t) {
			if not := untrue(t[m[1]:]); len(not) > 0 {
				wrongs++
				note("Taken out of the tips, because your CV does not show %s: %s", strings.Join(not, ", "), t)
				continue
			}
		}
		tips = append(tips, t)
	}
	mine := ground.Read(cvText)
	// In another language than the AI answers in, or with a layout no line can be taken from, words
	// in common say nothing.
	compare := ground.Vouched(cvText) && len(mine.Facts()) > 0
	near := 0
	for _, s := range r.Strengths {
		if _, ok := mine.Closest(s); ok {
			near++
		}
	}
	compare = compare && (near > 0 || len(r.Strengths) < 2)
	// proven puts the user's own line beside what an AI says of them; without one it is not shown.
	proven := func(what, t string) (string, bool) {
		if !compare || strings.Contains(t, "Your CV: “") {
			return t, true
		}
		f, ok := mine.Closest(t)
		if !ok { // few words in common, but the same tool
			for _, x := range mine.Facts() {
				for w := range match.Terms(t) {
					if !ok && match.Shown(x.Line)[w] {
						f, ok = x, true
					}
				}
			}
		}
		if !ok {
			note("Taken out of %s, because no line of your CV shows it: %s", what, t)
			return "", false
		}
		if ground.Holds(t, f.Line) {
			return t, true
		}
		l := []rune(f.Line)
		if len(l) > 200 {
			l = append(l[:199], '…')
		}
		return strings.TrimRight(t, ". ") + ". Your CV: “" + string(l) + "”", true
	}
	for _, t := range r.Stories {
		if not := untrue(t); len(not) > 0 {
			wrongs++
			note("Taken out of the stories, because your CV does not show %s: %s", strings.Join(not, ", "), t)
			continue
		}
		if t, ok := proven("the stories", t); ok {
			stories = append(stories, t)
		}
	}
	r.TailoringTips, r.Stories = tips, stories
	doubt = doubt || wrongs >= 2

	var strengths []string
	untold := 0
	for _, s := range r.Strengths {
		not := untrue(s)
		if len(not) > 0 {
			untold++
			note("Taken out of your strengths, because your CV does not show %s: %s", strings.Join(not, ", "), s)
			continue
		}
		if s, ok := proven("your strengths", s); ok {
			strengths = append(strengths, s)
		}
	}
	doubt = doubt || untold >= 2 // one that only shares no word with the CV may be fair
	r.Strengths = strengths

	var gaps []Gap
	for _, g := range r.Gaps {
		if why := notAGap(g.Gap, cvText, have, k); why != "" {
			note("Taken out of the gaps, because %s: %s", why, g.Gap)
			continue
		}
		gaps = append(gaps, g)
	}
	r.Gaps = gaps

	if ns := digits.FindAllString(r.Pay.Stated, -1); len(ns) > 0 {
		plain := func(s string) string { return strings.NewReplacer(",", "", ".", "", " ", "").Replace(s) }
		for _, n := range ns {
			if !strings.Contains(plain(posting), plain(n)) {
				note("The posting does not state this pay, so it is shown as an estimate: %s", r.Pay.Stated)
				if r.Pay.Estimate == "" {
					r.Pay.Estimate = r.Pay.Stated
				}
				r.Pay.Stated = ""
				break
			}
		}
	}
	if s := strings.ToLower(r.Visa.Sponsorship); s == "yes" || s == "no" {
		switch {
		case k.Sponsors != "" && k.Sponsors != s:
			doubt = true
			note("The AI read the visa line the wrong way round. The posting says: “%s”", k.SponsorQuote)
			r.Visa.Sponsorship, r.Visa.Note = k.Sponsors, "The posting says: “"+k.SponsorQuote+"”"
		case !visaTalk.MatchString(posting):
			note("The posting says nothing about visas, so visa help is unknown, not %q.", s)
			r.Visa.Sponsorship, r.Visa.Note = "unknown", "The posting does not mention it."
		}
	}
	if k.MayWork && strings.EqualFold(r.Visa.Sponsorship, "no") {
		r.Visa.Sponsorship, r.Visa.Note = "not_needed", "You may already work there."
	}
	if q := k.Rules["fraud"]; q != "" && !strings.EqualFold(r.Legitimacy.Risk, "high") {
		note("The posting shows a sign of fraud, so its risk is high whatever the AI said: %s", q)
		r.Legitimacy.Risk, r.Legitimacy.Signals = "high", append(r.Legitimacy.Signals, q)
	}
	r.Unpaid = k.Rules["unpaid"] != ""

	// The share of the posting's tools on the CV is counted, not judged. A skills score far
	// from it means one of the two texts was misread.
	if sk, ok := r.Scores["skills"]; ok && len(asked) >= 5 {
		on := 0
		for t := range asked {
			if have[t] {
				on++
			}
		}
		share := float64(on) / float64(len(asked))
		if sk.Score >= 4 && share < 0.25 || sk.Score <= 2 && share > 0.8 {
			doubt = true
			note("The skills score (%d of 5) does not fit the count: %d of the %d tools the posting names are on your CV (%d%%).", clamp(sk.Score, 1, 5), on, len(asked), int(math.Round(share*100)))
		}
	}
	for _, d := range Dimensions {
		if _, ok := r.Scores[d.Key]; !ok {
			note("The AI gave no score for %s; the others count more instead.", strings.ToLower(d.Label))
		}
	}
	return r, notes, doubt
}

// Known is what plain rules already read in the posting and the settings.
type Known struct {
	Rules        map[string]string // a rule the user does not meet → the posting's words
	MayWork      bool              // the user needs no visa for this job
	Sponsors     string            // yes or no, when the posting says so
	SponsorQuote string
	Years        float64 // the user's experience
	Asked        int     // years the posting asks for, 0 = none
}

// A blocker is about something. The posting has to speak of the same thing.
var topics = []struct {
	rule     string
	in, text *regexp.Regexp
}{
	{"sponsorship", regexp.MustCompile(`(?i)visa|sponsor|work permit|authori[sz]|right to work|(?:allowed|able|permitted|eligible) to work|work there legally`), visaTalk},
	{"citizenship", regexp.MustCompile(`(?i)citizen|national(?:ity|s)\b|clearance`), regexp.MustCompile(`(?i)citizen|nationalit|nationals|clearance|staatsbürger|国籍`)},
	{"degree", regexp.MustCompile(`(?i)\bph\.?d|doctora|master'?s|bachelor|degree|graduat(?:e|ion) (?:degree|school)`), regexp.MustCompile(`(?i)\bph\.?d|doctor|master|bachelor|degree|\bmsc|\bbsc|diplom|studium|universit|学位|大卒`)},
	{"graduation", regexp.MustCompile(`(?i)graduat\w+ (?:in|by|date|year|between|after|before)|enrol|\bstudents?\b`), regexp.MustCompile(`(?i)graduat|enrol|student|class of|卒|étudiant|studierend|estudiante`)},
	{"years", regexp.MustCompile(`(?i)\byears?\b|\byrs?\b|too junior|seniority`), regexp.MustCompile(`(?i)\d\s*\+?\s*(?:years?|yrs?|jahr|ans\b|años|anos|anni|jaar|år|年|년)|\b(?:two|three|four|five|six|seven|eight|nine|ten|twelve|fifteen)\b[^.\n]{0,12}years|senior|lead|staff|principal`)},
	{"closed", regexp.MustCompile(`(?i)closed|expired|deadline|filled|no longer`), regexp.MustCompile(`(?i)clos|expire|deadline|filled|no longer|締切|until|\bby\b|frist|prazo`)},
}

// wrong says why a blocker does not hold, or "".
func (k Known) wrong(b, cvText, posting string) string {
	said, said2 := false, ""
	rest := b
	for _, m := range quoted.FindAllStringSubmatch(b, -1) {
		q := firstOf(m[1], m[2])
		rest = strings.Replace(rest, m[0], " ", 1)
		if len(strings.Fields(q)) >= 2 && Said(posting, q) || len([]rune(q)) >= 6 && lang.Of(q+q+q) != "" && Said(posting, q) {
			said, said2 = true, q
		}
	}
	about := ""
	for _, t := range topics {
		if !t.in.MatchString(rest) && !(said && strings.TrimSpace(rest) == "") {
			continue
		}
		about = t.rule
		if k.Rules[t.rule] != "" {
			return "" // the plain rules found the same, whatever words the AI quotes
		}
		if !t.text.MatchString(posting) {
			return "the posting does not speak of that"
		}
		switch t.rule {
		case "sponsorship":
			if k.MayWork {
				return "you may already work there"
			}
			if k.Sponsors == "yes" {
				return "the posting says that they sponsor"
			}
		case "years":
			if k.Asked > 0 && k.Years >= float64(k.Asked) {
				return fmt.Sprintf("the posting asks for %d years and you have %v", k.Asked, k.Years)
			}
		}
	}
	if about != "" && said2 != "" && !onTopic(said2) && overlap(rest, said2) == 0 {
		return "the words it quotes are about something else"
	}
	for i, l := range lang.Names {
		if lang.Res[i].MatchString(rest) && about == "" {
			about = "language"
			if k.Rules["language"] != "" && strings.Contains(k.Rules["language"], l) {
				return ""
			}
			if lang.Res[i].MatchString(posting) && !lang.Res[i].MatchString(cvText) {
				said = true
			}
		}
	}
	if !said {
		return "the posting does not say so in those words"
	}
	if about == "" && said2 != "" && overlap(rest, said2) == 0 && !onTopic(said2) {
		return "the words it quotes are about something else"
	}
	return ""
}

// onTopic: the quoted words speak of something that can rule a person out.
func onTopic(quote string) bool {
	for _, t := range topics {
		if t.text.MatchString(quote) {
			return true
		}
	}
	return false
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var longWord = regexp.MustCompile(`\pL{4,}`)

func overlap(a, b string) int {
	b, n := strings.ToLower(b), 0
	for _, w := range longWord.FindAllString(strings.ToLower(a), -1) {
		if !strings.Contains(" posting says this that your have with they need does requires required candidate ", " "+w+" ") && strings.Contains(b, w[:min(len(w), 7)]) {
			n++
		}
	}
	return n
}

var (
	noDegree  = regexp.MustCompile(`(?i)\b(?:no|without|lacks?|missing)\b[^.]{0,20}\b(?:degree|university|bachelor)`)
	hasDegree = regexp.MustCompile(`(?i)\b(?:bsc|b\.sc|b\.?tech|b\.?e\b|bachelor|msc|m\.sc|m\.?tech|master|ph\.?d|b\.?com|m\.?com|mba|diplom|licenciatura|laurea)`)
	lessYears = regexp.MustCompile(`(?i)\b(?:less|fewer) than (\d+)|\bunder (\d+) years`)
	negated   = regexp.MustCompile(`(?i)\b(?:no|not|don't|do not|doesn't|does not|lacks?|missing|without)\b`)
	langLevel = regexp.MustCompile(`(?i)\b[ABC][12]\b|fluen|native|business|professional|N[1-5]\b|advanced|level`)
	// What is left of "No experience with Docker" when the tools are taken out.
	plainGap = regexp.MustCompile(`(?i)\b(?:no|not|missing|lacks?|without|experience|exp|knowledge|skills?|mention(?:ed)?|evidence|shown|listed|show|shows|with|of|in|on|the|a|an|and|or|any|your|you|cv|resume|have|has|does|do|direct|for|is|are|there|using|use)\b`)
)

// notAGap says why something is not missing at all, or "".
func notAGap(g, cvText string, have map[string]bool, k Known) string {
	if noDegree.MatchString(g) && hasDegree.MatchString(cvText) {
		return "your CV shows a degree"
	}
	if m := lessYears.FindStringSubmatch(g); m != nil && k.Years > 0 {
		var n float64
		fmt.Sscan(firstOf(m[1], m[2]), &n)
		if n > 0 && k.Years >= n {
			return fmt.Sprintf("you have %v years", k.Years)
		}
	}
	for i := range lang.Names {
		if m := lang.Res[i].FindString(g); m != "" && negated.MatchString(g) && !langLevel.MatchString(g) && lang.Res[i].MatchString(cvText) {
			return "your CV lists the language"
		}
	}
	terms := match.Terms(g)
	left := strings.ToLower(g)
	for t := range terms {
		if !have[t] {
			return ""
		}
		left = strings.ReplaceAll(left, t, " ")
	}
	if len(terms) > 0 && !longWord.MatchString(plainGap.ReplaceAllString(left, " ")) {
		return "your CV shows it"
	}
	return ""
}
