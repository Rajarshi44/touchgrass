// Package eligible checks the hard rules a posting states (work permit, citizenship,
// graduation year, years of experience) against the candidate, with plain code and
// no AI. Each finding quotes the sentence it comes from, so the user can check it.
package eligible

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/places"
)

// Finding is one rule a posting states that the candidate does not meet.
type Finding struct {
	Rule  string `json:"rule"`  // sponsorship, citizenship, campus, graduation, enrolled, years, language, closed, fraud, unpaid
	Block bool   `json:"block"` // true: the posting rules the candidate out; false: worth a look
	Why   string `json:"why"`
	Quote string `json:"quote,omitempty"` // the posting's own words
}

// Job is what the rules read.
type Job struct {
	Title, Location, Description string
	Remote                       bool
	Level                        string
	CV                           string // for the languages it shows
	Until                        string // the last day to apply that the page's own data gives, as 2027-01-31
}

var (
	noSponsorRe = regexp.MustCompile(`(?i)(?:\b(?:not|unable to|cannot|can ?not|can't|won't|will not|do not|does not|don't|doesn't|no)\b[^.\n]{0,40}\b(?:sponsor\w*|visa support|immigration (?:support|assistance|sponsorship))\b)|\b(?:requir|need)\w*\b[^.\n]{0,80}\b(?:h-?1b|opt|cpt|visas?|sponsor\w*|work (?:authori[sz]ation|permits?))\b[^.\n]{0,60}\b(?:not be (?:considered|accepted)|cannot be (?:considered|accepted)|not eligible|need not apply)\b|\bvis(?:um|a)\w*\b[^.\n]{0,40}\b(?:nicht möglich|nicht angeboten|ausgeschlossen)\b|\bkeine? (?:visum|visa)\w*|\bno (?:ofrecemos|patrocinamos)\b[^.\n]{0,40}\bvisa\w*|\bnão (?:oferecemos|patrocinamos)\b[^.\n]{0,40}\bvis(?:to|a)\w*|\b(?:pas de|aucun) (?:parrainage|sponsor\w*)|\bgeen (?:visum|visa)?\s?sponsor\w*|ビザ[^。\n]{0,16}(?:ありません|不可|なし|できません|おりません)|\bwithout (?:[\w/-]+ ){0,7}sponsorship\b|\bsponsorship\b[^.\n]{0,60}\b(?:is|are) not (?:currently )?(?:available|offered|provided|anticipated|possible)\b`)
	// "We do not sponsor sports teams, but we do sponsor visas."
	yesSponsorRe = regexp.MustCompile(`(?i)\bwe (?:do|will|can|also|gladly|happily|are able to|are happy to)(?: also| gladly| happily)? (?:sponsor\b|(?:offer|provide) (?:visa )?sponsorship)`)
	mustAuthRe   = regexp.MustCompile(`(?i)\bmust (?:already )?(?:be|have)\b[^.\n]{0,30}\b(?:legally |currently )?(?:authori[sz]ed|eligible|the right|permission|a valid work permit)\b[^.\n]{0,20}\bwork\b`)
	citizenRe    = regexp.MustCompile(`(?i)\b(?:(?:u\.?s\.?|united states|american|canadian|uk|british|australian|eu) citizen(?:s|ship)?\b[^.\n]{0,40}\b(?:required|only|must)|must be an? (?:u\.?s\.?|united states|american|canadian|uk|british|australian|eu) citizen|citizens? only|(?:active |current )?(?:security|secret|top secret|ts/sci) clearance\b[^.\n]{0,30}\b(?:required|must|needed)|must (?:hold|have|possess|obtain)[^.\n]{0,25}\bclearance)|wymagan\pL+ (?:jest )?obywatelstw\pL+|obywatelstw\pL+ [^.\n]{0,20}(?:wymagan|konieczn)\pL+|staatsangehörigkeit[^.\n]{0,30}(?:erforderlich|voraussetzung|zwingend)|nationalité [^.\n]{0,30}(?:requise|exigée|obligatoire)|nacionalidad [^.\n]{0,30}(?:requerida|obligatoria|imprescindible)`)
	gradRe       = regexp.MustCompile(`(?i)\b(?:graduat\w+|class of|degree (?:completion|by)|completing (?:your|their|a) degree|expected to (?:graduate|complete))\b[^.\n]{0,80}`)
	yearRe       = regexp.MustCompile(`\b(20[2-4]\d)\b`)
	mustEnrolRe  = regexp.MustCompile(`(?i)\bmust be (?:currently |a )?(?:enrolled|(?:current |enrolled )?student)\b`)
	enrolledRe   = regexp.MustCompile(`(?i)\b(?:currently|actively) (?:enrolled|pursuing|studying|a student)\b|\bmust be (?:currently )?enrolled\b|\bmust be (?:a )?(?:current |enrolled )?student\b|\breturning to (?:school|university|college)\b`)
)

// Check lists the stated rules the candidate does not meet.
func Check(c config.Candidate, ap config.Apply, j Job, now time.Time) []Finding {
	var out []Finding
	text := j.Description
	country := apply.CountryIn(j.Location)
	if country == "" && !j.Remote {
		country = apply.CountryIn(firstLines(text, 600))
	}
	authorized := authorizedIn(c, ap, country)

	if c.NeedsSponsorship && country != "" && !authorized {
		if q := unless(text, noSponsorRe, yesSponsorRe); q != "" {
			out = append(out, Finding{"sponsorship", true, "The posting says it does not sponsor visas, and you need one to work in " + title(country) + ".", q})
		} else if q := sentence(text, mustAuthRe); q != "" {
			out = append(out, Finding{"sponsorship", false, "The posting wants people who can already work in " + title(country) + "; you would need sponsorship.", q})
		}
	}
	if q := sentence(text, citizenRe); q != "" {
		cc := apply.CountryIn(q)
		if cc == "" {
			cc = country
		}
		if cc == "" || !authorizedIn(c, ap, cc) {
			out = append(out, Finding{"citizenship", true, "The posting asks for citizenship or a security clearance you have not said you hold.", q})
		}
	}

	junior := j.Level == "intern" || j.Level == "entry"
	if campus := campusOf(j.Title); campus != "" && junior && !sameSchool(campus, ap.School) {
		out = append(out, Finding{"campus", strings.TrimSpace(ap.School) != "", "The posting is for students of " + campus + ".", clean(j.Title)})
	}
	if gy := gradYear(c.GraduationDate); gy > 0 && junior {
		q, lo, hi := gradWindow(text)
		cohort := gy
		if jq, jlo, jhi := japanCohort(j.Title + "\n" + text); jq != "" || country == "japan" {
			if jq != "" {
				q, lo, hi = jq, jlo, jhi
			}
			// Japan counts by the April people start work: the class of 2028 graduates from April 2027 to March 2028.
			if g, err := time.Parse("2006-01", strings.TrimSpace(c.GraduationDate)); err == nil && g.Month() >= time.April {
				cohort = gy + 1
			}
			if jq != "" {
				gy = cohort
			}
		}
		if q != "" {
			if (gy < lo || gy > hi) && (cohort < lo || cohort > hi) {
				out = append(out, Finding{"graduation", !wishRe.MatchString(q), "The posting is for people graduating " + span(lo, hi) + "; you graduate in " + strconv.Itoa(gradYear(c.GraduationDate)) + ".", q})
			}
		}
	}
	if studentsOnly := sentence(text, mustEnrolRe); j.Level == "intern" || studentsOnly != "" {
		if g, err := time.Parse("2006-01", strings.TrimSpace(c.GraduationDate)); err == nil && g.AddDate(0, 1, 0).Before(now) {
			if q := sentence(text, enrolledRe); q != "" {
				out = append(out, Finding{"enrolled", true, "The posting is for current students, and you graduated in " + g.Format("January 2006") + ".", q})
			}
		} else if err != nil && studentsOnly != "" {
			out = append(out, Finding{"enrolled", false, "The posting is for people who are studying now.", studentsOnly})
		}
	}

	if need, quote := filter.YearsAsked(text); need > 0 && j.Level != "intern" {
		gap := float64(need) - c.YearsExperience
		switch {
		case gap >= 3:
			out = append(out, Finding{"years", true, "The posting asks for " + strconv.Itoa(need) + "+ years of experience; you have " + trimFloat(c.YearsExperience) + ".", clean(quote)})
		case gap >= 1.5:
			out = append(out, Finding{"years", false, "The posting asks for " + strconv.Itoa(need) + "+ years of experience; you have " + trimFloat(c.YearsExperience) + ".", clean(quote)})
		}
	}
	return append(append(out, languageGaps(text, j.CV)...), aboutPosting(j, now)...)
}

var (
	titlePartRe = regexp.MustCompile(`\s+[-–—|]\s+|\s*[:|]\s*`)
	campusRe    = regexp.MustCompile(`^(?:(?:The )?University of \p{Lu}[\pL .&'-]{2,30}|(?:\p{Lu}[\pL.&'-]+ ){1,3}(?:University|College)|(?:IIT|NIT|IIIT|BITS|IIM)[ ,-]+\p{Lu}\pL+)$`)
	schoolWord  = regexp.MustCompile(`\pL{3,}`)
	anySchool   = map[string]bool{"the": true, "university": true, "college": true, "institute": true, "technology": true, "national": true,
		"indian": true, "international": true, "information": true, "engineering": true, "science": true, "iit": true, "nit": true, "iiit": true, "iim": true, "and": true, "state": true}
)

// campusOf finds a school that is a part of the title on its own, the way campus
// hiring is posted: "Waterloo University - Software Intern".
func campusOf(title string) string {
	for _, p := range titlePartRe.Split(title, -1) {
		if p = strings.TrimSpace(p); campusRe.MatchString(p) {
			return p
		}
	}
	return ""
}

// sameSchool: both name the same place or person ("IIT Delhi", "Indian Institute of Technology, Delhi").
func sameSchool(a, b string) bool {
	words := map[string]bool{}
	for _, w := range schoolWord.FindAllString(strings.ToLower(a), -1) {
		words[w] = !anySchool[w]
	}
	for _, w := range schoolWord.FindAllString(strings.ToLower(b), -1) {
		if words[w] {
			return true
		}
	}
	return false
}

// MayWork reports whether the user needs no visa for a job at this place.
func MayWork(c config.Candidate, ap config.Apply, location string) bool {
	return !c.NeedsSponsorship || authorizedIn(c, ap, apply.CountryIn(location))
}

var offersRe = regexp.MustCompile(`(?i)\bwe (?:also )?sponsor\b[^.\n]{0,30}\bvisas?\b|\bvisa (?:sponsorship|support)\b[^.\n]{0,30}\b(?:available|offered|provided|included|possible)\b|\bwe (?:offer|provide)\b[^.\n]{0,40}\bvisa (?:sponsorship|support)\b`)

// Sponsors reads what a posting says about visas: "yes", "no" or "" with its words.
func Sponsors(text string) (string, string) {
	if q := unless(text, noSponsorRe, yesSponsorRe); q != "" {
		return "no", q
	}
	if q := sentence(text, yesSponsorRe); q != "" {
		return "yes", q
	}
	if q := sentence(text, offersRe); q != "" {
		return "yes", q
	}
	return "", ""
}

// Blocked says whether any finding rules the candidate out.
func Blocked(fs []Finding) bool {
	for _, f := range fs {
		if f.Block {
			return true
		}
	}
	return false
}

func authorizedIn(c config.Candidate, ap config.Apply, country string) bool {
	if country == "" {
		return false
	}
	permits := ap.AuthorizedCountries
	if len(permits) == 0 { // where you live, unless you said otherwise
		permits = []string{c.Location}
	}
	for _, p := range permits {
		if places.Covers(p, country) {
			return true
		}
	}
	return false
}

func gradYear(s string) int {
	if len(s) >= 4 {
		if y, err := strconv.Atoi(s[:4]); err == nil && y > 1990 {
			return y
		}
	}
	return 0
}

var (
	orEarlierRe = regexp.MustCompile(`(?i)\b(?:by|before|no later than|at the latest)\b|\bor (?:earlier|before|sooner|prior)\b`)
	orLaterRe   = regexp.MustCompile(`(?i)\b(?:after|no earlier than|onwards?|beyond)\b|\b(?:or|and) (?:later|after)\b`)
	wishRe      = regexp.MustCompile(`(?i)\bprefer|\bideal`)
)

const anyYear = 9999

// gradWindow finds the words that name graduation years, and the first and last year they allow.
func gradWindow(text string) (quote string, lo, hi int) {
	for _, m := range gradRe.FindAllString(text, -1) {
		lo, hi = anyYear, 0
		for _, y := range yearRe.FindAllString(m, -1) {
			n, _ := strconv.Atoi(y)
			lo, hi = min(lo, n), max(hi, n)
		}
		if hi == 0 {
			continue
		}
		if lo == hi { // one year with a direction: "by June 2028", "December 2028 and beyond"
			if orEarlierRe.MatchString(m) {
				lo = 0
			} else if orLaterRe.MatchString(m) {
				hi = anyYear
			}
		}
		return clean(m), lo, hi
	}
	return "", 0, 0
}

var japanClassRe = regexp.MustCompile(`(?:20)?(\d\d)(?:\s*[-~〜～・、/]\s*(?:20)?(\d\d))?\s*年?(?:新)?卒`)

// japanCohort reads "28卒" or "2025-2027年卒": the graduating classes a Japanese posting is for.
func japanCohort(text string) (quote string, lo, hi int) {
	m := japanClassRe.FindStringSubmatch(text)
	if m == nil {
		return "", 0, 0
	}
	lo, _ = strconv.Atoi(m[1])
	hi = lo
	if m[2] != "" {
		hi, _ = strconv.Atoi(m[2])
	}
	return m[0], 2000 + min(lo, hi), 2000 + max(lo, hi)
}

func span(lo, hi int) string {
	switch {
	case lo == 0:
		return "in " + strconv.Itoa(hi) + " or earlier"
	case hi == anyYear:
		return "in " + strconv.Itoa(lo) + " or later"
	case lo == hi:
		return "in " + strconv.Itoa(lo)
	}
	return "between " + strconv.Itoa(lo) + " and " + strconv.Itoa(hi)
}

// The stops in "U.S." and "e.g." do not end a sentence.
var stopRe = regexp.MustCompile(`[\n!?•]|\.(?:\s|$)`)
var shortRe = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:\pL|\pL\.\pL|etc|incl|inc|no|vs)$`)

// sentence returns the sentence around the first match of re.
func sentence(text string, re *regexp.Regexp) string {
	loc := re.FindStringIndex(text)
	if loc == nil {
		return ""
	}
	return sentenceAt(text, loc[0], loc[1])
}

func sentenceAt(text string, from, to int) string {
	loc, start, end := []int{from, to}, 0, len(text)
	for _, s := range stopRe.FindAllStringIndex(text, -1) {
		if text[s[0]] == '.' && shortRe.MatchString(text[max(0, s[0]-6):s[0]]) {
			continue
		}
		if s[1] <= loc[0] {
			start = s[1]
		} else if s[0] >= loc[1] {
			end = s[1]
			break
		}
	}
	return clean(text[start:end])
}

func clean(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 260 {
		s = string(r[:260]) + "…"
	}
	return s
}

func firstLines(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func title(country string) string {
	switch country {
	case "united states", "united kingdom", "united arab emirates", "netherlands", "european union", "philippines", "czech republic", "dominican republic", "bahamas", "maldives", "gambia":
		return "the " + strings.Title(country)
	}
	return strings.Title(country)
}

func trimFloat(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
