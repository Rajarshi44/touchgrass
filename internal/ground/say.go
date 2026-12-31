package ground

import (
	"regexp"
	"strings"
)

// say turns "Built a service in Go" into "I built a service in Go". It changes nothing else, and
// gives "" when the line does not begin with what the user did.
//
// Many words that begin a CV line can be read in two ways: "Fixed assets accounting", "Assigned 6
// patients per shift", "Built environment consultancy", "Ordained a deacon". A list of such cases
// never ends, so this asks for proof instead: the verb can't be anything but something done
// ("wrote", "ran"), or what follows shows that something was done to it ("a", "the", a number).
// Every other line stays usable: the letter quotes it.
func say(line string, now bool) string {
	ws := strings.Fields(line)
	if len(ws) < 3 {
		return ""
	}
	if ws[0] == "I" || strings.HasPrefix(ws[0], "I'") || strings.HasPrefix(ws[0], "I’") {
		return line
	}
	w := strings.ToLower(ws[0])
	if ws[0] != w && ws[0] != strings.ToUpper(w[:1])+w[1:] || strings.Contains(strings.Join(ws[:min(4, len(ws))], " "), ":") || byWhom.MatchString(line) {
		return "" // "LED lighting for 4 shops", "Build tools: Maven", "Supervised at all times by a consultant"
	}
	n := strings.ToLower(strings.Trim(ws[1], ",.;()"))
	counted := countRe.MatchString(n) && !years.MatchString(n)
	if years.MatchString(n) || othersRe.MatchString(line) {
		return "" // "Founded 1998, family bakery", "Hired over 300 other applicants"
	}
	object := counted || thingRe.MatchString(n)
	long := timeRe.MatchString(strings.ToLower(strings.Join(ws[1:min(7, len(ws))], " "))) // "Fixed 12 month contract", "Checked every day", "Trained a year"
	ok := false
	switch {
	case strings.HasSuffix(ws[0], ",") || strings.EqualFold(n, "by"):
	case pastOnly[w]:
		ok = true
	case goes[w]:
		ok = prepRe.MatchString(n) || object
	case plainDid[w]:
		ok = !prepRe.MatchString(n) && !oddNoun.MatchString(w+" "+n)
	case doneTo[w]: // "Hired 5 nurses", never "Appointed a magistrate"
		ok = counted && !long && (w == "hired" || w == "recruited")
	case neverI[w]:
	case did[w] && byHow.MatchString(yearSpan.ReplaceAllString(line, " ")) && !prepRe.MatchString(n) && !long: // "Reduced falls by 40%"
		ok = true
	case counted && !long && !did[w] && pastRe.MatchString(w) && !stateWord[w]: // "Laminated 400 croissants": any other verb of the past
		ok = true
	case w == "cared" && n == "for":
		ok = true
	case did[w]:
		ok = object && !long && (w != "made" || counted || n == "the" && len(ws) > 4)
	case now && plainDoes[w]:
		ok = !prepRe.MatchString(n)
	case now && (w == "care" && n == "for" || w == "work" && (n == "with" || n == "on")):
		ok = true
	case now && does[w]:
		ok = object && !long
	}
	if !ok {
		return ""
	}
	return "I " + w + line[len(ws[0]):]
}

var (
	countRe  = regexp.MustCompile(`^(?:~?\d[\d.,]*(?:k|m|%|\+)?\+?|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|twenty|thirty|forty|fifty|several|many|over|about|around|more|up)$`)
	thingRe  = regexp.MustCompile(`^(?:an?|the|all|both|each|every|our|their|its|his|her|my)$`)
	prepRe   = regexp.MustCompile(`^(?:to|by|in|on|at|as|for|with|from|under|over|into|through|throughout|during|after|before|since|until|among|within|across|alongside|between|and|or|of|via|per|once|twice|daily|weekly|monthly|yearly|annually|regularly|closely|permanent|responsible|available|redundant)$`)
	timeRe   = regexp.MustCompile(`^(?:an?|the (?:whole|same|next|following)|each|every|(?:over |about |around |more than |up to )?[\d.,]+|two|three|four|five|six|seven|eight|nine|ten|twelve|several|many)[ -]?(?:\pL+ ){0,2}?(?:times?|days?|weeks?|months?|years?|hours?|minutes?|nights?|evenings?|seasons?|terms?|semesters?|euros?|eur|usd|dollars|pounds|percent|%)\b`)
	byWhom   = regexp.MustCompile(`(?i)\bby (?:an?|the|my|our|his|her|their|its|two|three|one|senior|junior|qualified|external|other|staff|management|colleagues|clients|customers|users|experts|prof\w*|dr|(?-i:\p{Lu}))\b`)
	byHow    = regexp.MustCompile(`(?i)\bby (?:about |around |over |more than |nearly |almost |up to )?[~.]?\d|\bfrom \S*\d\S*(?: \pL+)? to \S*\d`)
	othersRe = regexp.MustCompile(`(?i)\b(?:over|from|among|ahead of|against) (?:[\d.,]+ )?(?:other )?(?:applicants?|candidates?|entrants?)\b`)
	yearSpan = regexp.MustCompile(`(?i)\bfrom (?:\pL+ )?(?:19|20)\d\d to (?:\pL+ )?(?:19|20)\d\d`)
	pastRe   = regexp.MustCompile(`^\p{Ll}{3,}ed$`)
	oddNoun  = regexp.MustCompile(`^(?:developed (?:markets?|countr\w+|econom\w+|nations?|world|property)|designed (?:environments?|spaces?)|prepared (?:foods?|meals)|collected (?:works|papers))$`)

	// The past of these can be nothing else: "written", "run" and "driven" are other words.
	pastOnly = words(`wrote rewrote ran drove gave took began drew grew spoke sang flew chose went did saw knew rode wore swam broke oversaw undertook underwent co-wrote`)
	// What somebody does with others or somewhere; "Worked with 12 clients" can't be misread.
	goes = words(`worked collaborated contributed participated volunteered responded cooperated co-operated specialised specialized communicated liaised interacted partnered competed travelled traveled studied succeeded lectured`)
	// The past of verbs that, in front of a noun, do not describe it.
	plainDid = words(`created implemented negotiated presented achieved delivered launched coordinated co-ordinated analysed analyzed researched explained answered conducted facilitated drafted investigated helped maintained ensured migrated refactored deployed debugged
		redesigned boosted enabled gathered identified solved taught led co-led developed designed cleaned translated interviewed tutored advised spearheaded pioneered authored co-authored co-founded founded streamlined compiled collected documented
		configured baked cooked sewed welded painted harvested catalogued cataloged transcribed edited photographed filmed composed choreographed`)
	// The same for what somebody does now.
	plainDoes = words(`manage maintain write teach prepare coordinate co-ordinate advise develop create ensure analyse analyze implement negotiate`)
	// These look like the past of a verb and are none.
	stateWord = words(`experienced skilled based hundred sacred kindred naked wicked limited united combined estimated expected proposed advanced aged retired related required detailed interested married biweekly talented gifted dedicated`)
	// These say what was done to somebody, or can: they are always quoted.
	neverI = words(`assigned paid ordained commissioned given offered awarded granted called left sent put told asked shown allowed certified qualified designated licensed licenced registered enrolled listed certificated commended decorated knighted
		employed engaged retained contracted seconded transferred posted stationed deployed-to furloughed held rated graded marked scored placed settled fined charged sentenced suspended banned barred cleared vetted trusted entrusted honoured honored recognised recognized
		diagnosed disabled injured accredited hospitalised hospitalized infected blinded shortlisted sponsored funded raised educated`)
)
