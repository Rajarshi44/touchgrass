// Package filter decides which scanned postings are worth keeping.
package filter

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/places"
)

// Level names, lowest first.
var Levels = []string{"intern", "entry", "mid", "senior", "staff", "principal", "manager", "director"}

var levelRules = []struct {
	level string
	re    *regexp.Regexp
}{
	{"intern", regexp.MustCompile(`(?i)\b(intern|internship|co-?op|trainee|apprentice(ship)?|working student|werkstudent|stagiaire|summer analyst|praktikum)\b`)},
	{"director", regexp.MustCompile(`(?i)\b(director|vp|vice president|chief|head of|cto|ceo|cfo|svp|evp)\b`)},
	{"manager", regexp.MustCompile(`(?i)\b(manager|mgr)\b`)},
	{"principal", regexp.MustCompile(`(?i)\b(principal|distinguished|fellow|architect)\b`)},
	{"staff", staffRe},
	{"senior", regexp.MustCompile(`(?i)\b(senior|sr\.?|lead|expert|(engineer|developer|sde|swe)\s*(iii|iv|v|3|4|5)|level\s*[3-9]|l[5-9])\b`)},
	{"entry", regexp.MustCompile(`(?i)\b(new\s*grad(uate)?|graduate|grad|junior|jr\.?|entry[- ]level|early[- ]career|university|campus|fresher|associate|(engineer|developer|sde|swe|analyst)\s*(i|1)\b|level\s*1|l[1-3])\b`)},
}

// "Staff" is a high rank for engineers and an ordinary job for nurses.
var (
	staffRe    = regexp.MustCompile(`(?i)\bstaff\b`)
	plainStaff = regexp.MustCompile(`(?i)\bstaff (?:registered |clinical |graduate |physio)?(?:nurses?|accountants?|assistants?|pharmacists?|physicians?|therapists?|midwi(?:fe|ves)|attorneys?|auditors?|reporters?|photographers?|chefs?|officers?|drivers?|veterinarians?|teachers?|members?|grade)\b|\bchief of staff\b|\bmembers? of (?:the )?(?:technical )?staff\b|\b(?:nursing|support|kitchen|bar|shop|office|teaching|medical|waiting) staff\b`)
)

var roleFamilyManager = regexp.MustCompile(`(?i)\b(product|program|project)\s+manager\b`)

// Level guesses a posting's seniority from its title.
func Level(title string) string {
	t := strings.ReplaceAll(title, "–", "-")
	if !strings.Contains(strings.ToLower(t), "chief of staff") {
		t = plainStaff.ReplaceAllString(t, " ")
	}
	// "Product Manager Intern" is an internship; "Engineering Manager, Interns" is not, but is rare.
	for _, r := range levelRules {
		if r.re.MatchString(t) {
			if r.level == "manager" && roleFamilyManager.MatchString(t) {
				continue // a product/program manager title is a role family, not a people-manager level
			}
			return r.level
		}
	}
	return "mid"
}

var (
	yearsRe   = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:\+|plus)?\s*(?:(?:-|–|—|~|〜|～|to|bis|à|a|tot)\s*(\d{1,2}))?\s*\+?\s*(?:(?:years?|yrs?|jahren?|ans|años|anos|anni|jaar|års?|lata?)\b|年|년)`)
	numWord   = regexp.MustCompile(`(?i)\b(one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|fifteen)(?:\s*\(\d{1,2}\))?(?:\s*\+|\s+or more|\s+plus)?((?:\s+full)?\s+(?:years?|yrs?)\b)`)
	expWord   = regexp.MustCompile(`(?i)experience|\bexp\b|erfahrung|expérience|experiencia|experiência|esperienza|ervaring|erfarenhet|erfaring|doświadczeni|経験|经验|經驗|경력|경험`)
	yearsDone = regexp.MustCompile(`(?i)^['’]?\s*(?:of|in|as|building|working|writing|developing|designing|shipping|professional|industry|relevant|hands-on|with an? (?:bachelor|master|ph))\b`)
	notWork   = regexp.MustCompile(`(?i)^\s*(?:old\b|of age\b|(?:of |in )?(?:\w+ ){0,3}(?:residen|undergraduate|college|university|coursework|study|studies|education|curriculum)|completed\b)`)
	// years that are not asked of the candidate: the company's own history, a period, an age
	otherYears = regexp.MustCompile(`(?i)\b(?:last|past|previous|next|within|every|for (?:over|more than|nearly|almost)|founded|since|age[ds]?|old|combined|collective)\b[^.;]{0,25}$|\bfor\s*$|\bmonths? (?:to|-|–)\s*$|\b(?:we|(?:our|the|founding) team|our founders|the company|founders)\b[^.;]{0,20}\b(?:have|has|bring)\b[^.;]{0,40}$|\b(?:wir|nous|we) (?:haben|avons|hebben)\b[^.;]{0,30}$|\b(?:temos|tenemos|abbiamo)\b[^.;]{0,30}$|\b(?:join|alongside|learn from|surrounded by|work with|working with)\b[^.;]{0,30}\b(?:engineers|developers|colleagues|people|experts|team)\b[^.;]{0,30}$`)
	eachOfThem = regexp.MustCompile(`(?i)^[^.;]{0,30}\beach\b`) // "engineers who bring 10+ years of experience each"
	insteadOf  = regexp.MustCompile(`(?i)\b(?:in lieu|instead|in place) of\b`)
	wished     = regexp.MustCompile(`(?i)\b(?:is|are|experience|background|strongly|highly) preferred\b|\bpreferred\W*$|nice[- ]to[- ]have|\bbonus\b|\ba plus\b|\bdesir(?:ed|able)\b|good to have`)
	wishedNext = regexp.MustCompile(`(?i)\b(?:prefer(?:red|ably)?|ideal(?:ly)?)\b[^.;,]{0,20}$`) // "ideally 5+ years", not "3+ years, ideally in finance"
	wishTitle  = regexp.MustCompile(`(?i)^\W*(?:our |the |some )?(?:preferred|nice[- ]to[- ]have|bonus|desired|desirable|good to have|extra credit|what (?:would|will|makes?)[^:]{0,20}stand out)\b`)
	emphasis   = regexp.MustCompile(`\*{1,3}\s?([^*]+?)\s?\*{1,3}`)
	partOf     = regexp.MustCompile(`(?i)\b(?:with|including|of which|incl\.?)(?: at least| a minimum of| minimum)?\s*\+?$`) // "4 years, with at least 2 in design"
	plusWith   = regexp.MustCompile(`(?i)\bcombined with\b`)
	bareYears  = regexp.MustCompile(`(?i)\b(\d{1,2})\+ experience\b`)
	oneYear    = regexp.MustCompile(`(?i)\b(?:minimum|min\.?|co najmniej|mindestens|au moins|al menos|pelo menos|almeno) (?:rok(?:u|iem)?|ein(?:em)? jahr|un an|un año|um ano|un anno)( |$)`)
	yearWords  = regexp.MustCompile(`(?i)\b(dwa|dwóch|trzy|trzech|cztery|czterech|pięć|pięciu|sześć|zwei|drei|vier|fünf|sechs|sieben|acht|zehn|deux|trois|quatre|cinq|dos|tres|cuatro|cinco|due|tre|quattro|cinque|dois|três|quatro|twee|drie|vijf) (lat|lata|jahren?|ans|años|anni|anos|jaar)\b`)
	orWord     = regexp.MustCompile(`(?i)\bor\b`)
)

// YearsRequired reads how many years of experience a posting asks for (0 = none stated).
// Each line counts once: "4+ years, including 2+ in design" asks for 4, and "4 years with a
// Bachelor's or 2 with a Master's" for 2. Of several lines the highest one is what a candidate
// needs. Lines and sections that only state a wish do not count.
func YearsRequired(text string) int {
	n, _ := YearsAsked(text)
	return n
}

// YearsAsked also returns the line that asks for them.
func YearsAsked(text string) (int, string) {
	need, quote, wishes := 0, "", false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		said := line
		line = strings.Trim(emphasis.ReplaceAllString(line, "$1"), " ")    // "*3+ years*"
		line = plusWith.ReplaceAllString(line, "and")                      // not a team's "combined 30 years"
		line = bareYears.ReplaceAllString(line, "$1+ years of experience") // "4+ experience"
		line = oneYear.ReplaceAllString(line, "1 year$1")
		line = yearWords.ReplaceAllStringFunc(line, func(s string) string {
			m := yearWords.FindStringSubmatch(s)
			return numbers[strings.ToLower(m[1])] + " " + m[2]
		})
		line = numWord.ReplaceAllStringFunc(line, func(s string) string { // "ten or more years"
			m := numWord.FindStringSubmatch(s)
			return numbers[strings.ToLower(m[1])] + "+" + m[2]
		})
		if heading(line) {
			wishes = wishTitle.MatchString(line) || strings.HasSuffix(line, ":") && wished.MatchString(strings.TrimSuffix(line, ":"))
			continue
		}
		if wishes || insteadOf.MatchString(line) {
			continue
		}
		n, end := -1, 0
		for _, m := range yearsRe.FindAllStringSubmatchIndex(line, -1) {
			lo, _ := strconv.Atoi(line[m[2]:m[3]])
			if lo > 20 || m[0] > 0 && line[m[0]-1] >= '0' && line[m[0]-1] <= '9' || otherYears.MatchString(line[:m[0]]) || eachOfThem.MatchString(line[m[1]:]) {
				continue
			}
			if after := line[m[1]:]; !yearsDone.MatchString(after) && !expWord.MatchString(line[max(0, m[0]-60):min(len(line), m[1]+60)]) ||
				notWork.MatchString(after) {
				continue
			}
			if s := around(line, m[0], m[1]); n < 0 && (wished.MatchString(s) || wishedNext.MatchString(line[:m[0]])) {
				continue
			}
			if n < 0 || lo < n && orWord.MatchString(line[end:m[0]]) && !partOf.MatchString(line[:m[0]]) {
				n = lo
			}
			end = m[1]
		}
		if n == 0 { // "0-2 years": open to people who are starting
			return 0, ""
		}
		if n > need {
			need, quote = n, said
		}
	}
	return need, quote
}

var numbers = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9",
	"dwa": "2", "dwóch": "2", "trzy": "3", "trzech": "3", "cztery": "4", "czterech": "4", "pięć": "5", "pięciu": "5", "sześć": "6", "zwei": "2", "drei": "3", "vier": "4", "fünf": "5", "sechs": "6", "sieben": "7", "acht": "8", "zehn": "10",
	"deux": "2", "trois": "3", "quatre": "4", "cinq": "5", "dos": "2", "tres": "3", "cuatro": "4", "cinco": "5", "due": "2", "tre": "3", "quattro": "4", "cinque": "5", "dois": "2", "três": "3", "quatro": "4", "twee": "2", "drie": "3", "vijf": "5",
	"ten": "10", "eleven": "11", "twelve": "12", "fifteen": "15"}

var (
	officeRe = regexp.MustCompile(`(?i)work location:\W*in[- ]person|\bhybrid (?:work\w*|role|position|model|setup|schedule|policy)\b|\bhybrid\s*@|(?:type|position|model|arrangement|work ?place|work mode|working)\W{1,6}hybrid\b|#li-(?:hybrid|onsite)|\bfield[- ]based\b|\b(?:one|two|three|four|\d)(?: or more)? days? (?:a|per|each|every) week (?:in|at|from) (?:the |our |your |an )?(?:\w+ )?(?:office|home)\b|\b(?:in|from|at) (?:the |our )?(?:\w+ )?(?:office|home) (?:for )?(?:one|two|three|four|\d)(?: or more)? days? (?:a|per|each|every) week|\b(?:options?|opportunit\w+|possibility) (?:to|of) work\w* from home\b|praca hybrydowa|\bhybrydow\w+|\bhybrides? arbeiten`)
	awayRe   = regexp.MustCompile(`(?i)\b(?:fully|100 ?%|completely|entirely|permanently) remote\b|\bremote[- ](?:first|only)\b|#li-remote|\b(?:type|location|position|model|arrangement|work ?place|work mode)\W{1,6}(?:fully )?remote\b|\bthis is a remote\b|\bpraca zdalna 100`)
)

// OfficeToo reports whether a posting that a job site lists as remote says itself that the work
// is hybrid or in person.
func OfficeToo(title, text string) bool {
	return officeRe.MatchString(title+"\n"+text) && !awayRe.MatchString(title+"\n"+text)
}

// heading reports a line that opens a section, like "Preferred qualifications:".
func heading(line string) bool {
	words := strings.Fields(line)
	if len(words) == 0 || len(words) > 8 || yearsRe.MatchString(line) || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "•") {
		return false
	}
	return strings.HasSuffix(line, ":") || !strings.HasSuffix(line, ".") && !strings.HasSuffix(line, ",")
}

// around returns the sentence that holds line[from:to].
func around(line string, from, to int) string {
	if i := strings.LastIndexAny(line[:from], ".;"); i >= 0 {
		from = i + 1
	} else {
		from = 0
	}
	if i := strings.IndexAny(line[to:], ".;"); i >= 0 {
		return line[from : to+i]
	}
	return line[from:]
}

// What postings write for a place beyond its names and cities in the places table.
var aliases = map[string][]string{
	"in":     {"ind"},
	"us":     {"us", ", ca", ", ny", ", wa", ", tx", ", ma"},
	"de":     {"deu"},
	"remote": {"remote", "anywhere", "work from home", "distributed"},
}

// LocationMatches reports whether a posting's location fits any wanted place. No wanted places = anywhere.
func LocationMatches(location string, remote bool, wanted []string) bool {
	if len(wanted) == 0 {
		return true
	}
	loc := " " + strings.ToLower(location) + " "
	for _, w := range wanted {
		w = strings.ToLower(strings.TrimSpace(w))
		if w == "" || w == "anywhere" || w == "any" {
			return true
		}
		if w == "remote" && remote {
			return true
		}
		if land, ok := strings.CutPrefix(w, "remote in "); ok { // remote work open to people there, or to anyone
			parts := strings.FieldsFunc(location, func(r rune) bool { return strings.ContainsRune(",;/·()|-–", r) })
			if remote && (places.Of(location) == "" && len(places.Codes(parts...)) == 0 || LocationMatches(location, false, []string{land})) {
				return true
			}
			continue
		}
		terms := places.Terms(w)
		if terms == nil {
			terms = []string{w}
			terms = append(terms, aliases[w]...)
		} else if cc := places.Codes(w); len(cc) == 1 {
			terms = append(terms, aliases[cc[0]]...)
		}
		for _, t := range terms {
			if hasPlace(loc, strings.TrimSpace(t)) {
				return true
			}
		}
	}
	return false
}

// hasPlace finds t (a place or a short keyword) in s as a whole word, so "india" doesn't match "Indianapolis"
// and "uk" doesn't match "Ukraine".
func hasPlace(s, t string) bool {
	if t == "" {
		return false
	}
	isLetter := func(b byte) bool { return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b >= 0x80 }
	for from := 0; ; {
		i := strings.Index(s[from:], t)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(t)
		before := i == 0 || !isLetter(s[i-1]) || !isLetter(t[0])
		after := end == len(s) || !isLetter(s[end]) || !isLetter(t[len(t)-1])
		if before && after {
			return true
		}
		from = i + 1
	}
}

// Verdict is the filter decision for one posting.
type Verdict struct {
	Keep   bool
	Reason string // why it was dropped
	Level  string
	Years  int
	Until  *time.Time // last day to apply, when the posting states one
}

// Outside says which of the search settings leaves a job out, or "". It needs no more than
// the title line of a job, so a list of thousands can follow the settings as they change.
func Outside(s config.Search, title, level, location string, remote bool, years int) string {
	lt := strings.ToLower(title)
	if want := TitleWords(s); len(want) > 0 {
		hit := false
		for _, k := range want {
			if k = strings.ToLower(strings.TrimSpace(k)); k != "" && (strings.Contains(lt, k) && len(k) > 3 || hasPlace(lt, k)) { // "swe" is not in "Sweden"
				hit = true
				break
			}
		}
		if !hit {
			return "title is not in your line of work"
		}
	}
	for _, k := range s.ExcludeKeywords {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" && containsWord(lt, k) && !wantsWord(s.Roles, k) {
			// An excluded word inside an internship title ("Senior Software Engineer Intern") still
			// means an internship; let the level rule decide.
			if level == "intern" && levelWord(k) {
				continue
			}
			if k == "staff" && !staffRe.MatchString(plainStaff.ReplaceAllString(lt, " ")) {
				continue // a staff nurse is a nurse
			}
			return "title contains \"" + k + "\""
		}
	}
	if len(s.Levels) > 0 && !contains(s.Levels, level) {
		return level + " level"
	}
	if s.MaxYearsRequired > 0 && years > s.MaxYearsRequired && level != "intern" {
		return strconv.Itoa(years) + "+ years required"
	}
	if !LocationMatches(location, remote, s.Locations) {
		return "location outside your list"
	}
	return ""
}

// Check applies the search settings to a posting.
func Check(s config.Search, title, location string, remote bool, description string, posted *time.Time, now time.Time) Verdict {
	v := Verdict{Keep: true, Level: Level(title), Years: YearsRequired(description)}
	if why := Outside(s, title, v.Level, location, remote, v.Years); why != "" {
		return Verdict{Reason: why, Level: v.Level, Years: v.Years}
	}
	v.Until = Deadline(description)
	if v.Until != nil {
		if now.After(v.Until.Add(48 * time.Hour)) { // the day ends later in other time zones
			return Verdict{Reason: "its application deadline has passed", Level: v.Level, Years: v.Years}
		}
		return v // still taking applications, however long ago it was posted
	}
	if s.MaxPostingAgeDays > 0 && posted != nil && now.Sub(*posted) > time.Duration(s.MaxPostingAgeDays)*24*time.Hour {
		return Verdict{Reason: "posted over " + strconv.Itoa(s.MaxPostingAgeDays) + " days ago", Level: v.Level, Years: v.Years}
	}
	return v
}

// wantsWord: an excluded word that is part of a role the user chose does not count.
func wantsWord(roles []string, k string) bool {
	for _, r := range roles {
		if containsWord(strings.ToLower(r), k) {
			return true
		}
	}
	return false
}

func levelWord(k string) bool {
	switch k {
	case "senior", "sr", "sr.", "staff", "lead", "principal":
		return true
	}
	return false
}

func containsWord(s, w string) bool {
	if strings.ContainsAny(w, " .-") {
		return strings.Contains(s, w)
	}
	return hasPlace(s, w)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
