package apply

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// A fact from the user's profile is right only when the form asks for that fact, and in a
// form the question can take: a university name does not answer "Are you a student?", and
// "June 2027" is not one of "Yes" and "No". This file checks that before anything is typed.

var (
	sentences = regexp.MustCompile(`[^.?!:]*[^\s.?!:][^.?!:]*[.?!:]*`)
	yesNoOpen = regexp.MustCompile(`(?i)^\W*(?:[^,]{0,120}, ?)?(?:and |or |but )?(?:are|is|do|does|did|have|has|had|will|would|can|could|may|were|was|should)\b(?: not)? (?:you|your|the|this|there|any|it|we|a|an)\b`)
)

var abbreviations = regexp.MustCompile(`(?i)\b(?:[a-z]\.){2,}|\b(?:etc|ex|incl|inc|no|vs|approx)\.`)

// split cuts a label into sentences. The stops in "U.S.", "e.g." and "etc." end nothing.
func split(label string) []string {
	return sentences.FindAllString(abbreviations.ReplaceAllStringFunc(label, func(s string) string { return strings.ReplaceAll(s, ".", "") }), -1)
}

// yesNoQuestion reports a question that is answered with yes or no.
func yesNoQuestion(f Field) bool {
	yes, no := false, false
	for _, o := range f.Options {
		yes = yes || startsYes.MatchString(o)
		no = no || startsNo.MatchString(o)
	}
	if yes && no {
		return true
	}
	for _, s := range split(f.Label) {
		if yesNoOpen.MatchString(strings.TrimSpace(s)) {
			return true
		}
	}
	return false
}

// asks counts the yes-or-no questions in a label.
func asks(label string) int {
	n := 0
	for _, s := range split(label) {
		if strings.HasSuffix(strings.TrimSpace(s), "?") && yesNoOpen.MatchString(strings.TrimSpace(s)) {
			n++
		}
	}
	return n
}

// several reports a label that asks more than one thing. One stored fact cannot answer it.
func several(label string) bool { return strings.Count(label, "?") > 1 }

var (
	startsYes = regexp.MustCompile(`(?i)^\s*(?:yes\b|(?:s[ií]|s[ìi]|ja|oui|sim|tak|はい|是|예|네)(?:[\s,.;:)]|$))`)
	startsNo  = regexp.MustCompile(`(?i)^\s*(?:(?:no|none|n/a)\b|(?:nein|nee|non|n[ãa]o|nie|nej|いいえ|否|아니요)(?:[\s,.;:)]|$))`)
	// what a profile or a setting says about the user in words
	factKeys = map[string]bool{"school": true, "school_from": true, "degree": true, "graduation": true, "company": true, "title": true, "salary": true,
		"start": true, "location": true, "city": true, "country": true, "full_name": true, "first_name": true, "last_name": true,
		"email": true, "phone": true}
	yesNoKeys = map[string]bool{"relocate": true, "limits": true, "authorized": true, "sponsorship": true}
)

// reallyAsks reports that the question itself, not the text around it, is about work permits
// or moving, and that the option picked does not go on to say the opposite.
func (p Profile) reallyAsks(a *Answer) bool {
	q := ""
	for _, s := range split(a.Label) {
		if strings.HasSuffix(strings.TrimSpace(s), "?") {
			q += " " + s
		}
	}
	if q == "" && len(a.Label) <= 160 {
		q = a.Label
	}
	asked := false
	for _, r := range rules {
		asked = asked || yesNoKeys[r.key] && r.re.MatchString(q)
	}
	if o := option(a.Options, a.Answer); a.Key == "sponsorship" && len(o) > 5 {
		without := regexp.MustCompile(`(?i)\b(not|without|unrestricted|permanent(ly)?|no need)\b`).MatchString(o)
		if strings.EqualFold(a.Answer, "yes") && without && !regexp.MustCompile(`(?i)\b(will|do|would) (require|need)`).MatchString(o) {
			return false
		}
	}
	return asked
}

const topicSource = "settings: your standard answers" // choose has already put these in the form's words

var elaborate = regexp.MustCompile(`(?i)\b(why|explain|describe|tell us|what else)\b`)

var more = regexp.MustCompile(`(?i)\b(?:if (?:so|yes)|please)\b[^?]{0,40}\b(?:explain|specify|describe|details?|elaborate|state|tell us|provide|which|what)\b`)

// settle keeps a planned answer only if the question can take it, in the wording of the
// form's own options. Otherwise the answer is cleared, and the question goes to the AI or the user.
var fixedStart, siteStart = regexp.MustCompile(`^https?://\S+/$`), regexp.MustCompile(`(?i)^https?://(www\.)?`)

func (p Profile) settle(a *Answer) {
	if a.Answer == "" || a.Need != "" || a.Kind == "file" || a.Kind == "checkbox" || a.Source == topicSource {
		return
	}
	if start := strings.TrimSpace(a.Label); fixedStart.MatchString(start) { // "https://www.linkedin.com/in/" is printed before the box
		bare := func(s string) string { return siteStart.ReplaceAllString(s, "") }
		if have, want := bare(a.Answer), bare(start); len(have) > len(want) && strings.EqualFold(have[:len(want)], want) {
			a.Answer = have[len(want):]
		}
	}
	clear := func() { a.Answer, a.Source, a.Evidence = "", "", "" }
	if factKeys[a.Key] && elaborate.MatchString(a.Label) { // it asks for the user's own words
		clear()
		return
	}
	if yesNoKeys[a.Key] && len(a.Options) == 0 && strings.HasPrefix(strings.ToLower(a.Answer), "yes") && more.MatchString(a.Label) { // "If so, please explain in detail"
		clear()
		a.Need = "it asks for more than yes or no"
		return
	}
	long := len(a.Label) > 120 && a.Key != "salary" // a paragraph that happens to say "university"
	if yn := yesNoQuestion(a.Field); factKeys[a.Key] && (yn || long || several(a.Label)) || yesNoKeys[a.Key] && (!yn || asks(a.Label) > 1 || !p.reallyAsks(a)) {
		clear()
	} else if part := datePart.FindStringSubmatch(a.Label); a.Key == "start" && part != nil {
		if a.Answer = partOfDay(a.Field, strings.ToLower(part[1]), a.Answer); a.Answer == "" {
			clear()
			a.Need = "it asks for an exact day: choose one"
		}
	} else if len(a.Options) > 0 {
		said := a.Answer
		switch a.Key {
		case "graduation", "start", "school_from":
			a.Answer = dateOption(a.Options, said)
		case "degree":
			a.Answer = degreeOption(a.Options, said)
		case "school":
			a.Answer = firstNon(option(a.Options, said), option(a.Options, "other"))
		default:
			a.Answer = option(a.Options, said)
		}
		if a.Answer == "" {
			clear()
		}
	} else if a.Key == "salary" {
		if a.Answer = salaryFor(a.Field, a.Answer); a.Answer == "" {
			clear()
			a.Need = "it asks for another currency or period than your salary wish in Settings: write the amount yourself"
			if !a.Required {
				a.Need, a.Source = "", "skipped"
			}
		}
	} else if a.Key == "start" {
		if v, ok := dayFor(a.Field, a.Answer); ok {
			if a.Answer = v; v == "" {
				clear()
				a.Need = "it asks for an exact day: choose one"
				if !a.Required {
					a.Need, a.Source = "", "skipped"
				}
			}
		}
	} else if a.Key == "graduation" {
		if a.Answer = writtenDate(a.Label, a.Answer); a.Answer == "" {
			clear()
		}
	}
	if a.Answer == "" && yesNoKeys[a.Key] { // legal facts are not for an AI to work out
		a.Need = "the form offers its own wording: pick the one that is true for you"
		if !a.Required {
			a.Need, a.Source = "", "skipped"
		}
	}
}

// option finds the one option that says what the answer says, or "" when none or several do.
func option(options []string, answer string) string {
	answer = strings.TrimSpace(answer)
	one := func(ok func(string) bool) string {
		hit := ""
		for _, o := range options {
			if ok(o) {
				if hit != "" {
					return ""
				}
				hit = o
			}
		}
		return hit
	}
	for _, o := range options {
		if strings.EqualFold(strings.TrimSpace(o), answer) {
			return o
		}
	}
	switch strings.ToLower(answer) {
	case "yes":
		return one(startsYes.MatchString)
	case "no":
		return one(startsNo.MatchString)
	case "other":
		return one(regexp.MustCompile(`(?i)^\s*other( \(.*\))?\s*$`).MatchString)
	}
	whole := regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}])` + regexp.QuoteMeta(answer) + `($|[^\p{L}\p{N}])`)
	return one(whole.MatchString)
}

// degreeOption matches "B.Tech, Computer Science" with "Bachelor's" or "Computer Science".
func degreeOption(options []string, degree string) string {
	if o := option(options, degree); o != "" {
		return o
	}
	for _, d := range []struct{ mine, theirs string }{
		{`^\s*(b\.? ?(sc|tech|e|eng|a|s|com|ca|ba)\b|bachelor|undergrad|licen)`, `\bbachelor|\bundergrad`},
		{`^\s*(m\.? ?(sc|tech|e|eng|a|s|com|ca|ba|phil)\b|master)`, `\bmaster`},
		{`^\s*(ph\.? ?d|doctor)`, `ph\.? ?d|doctora`},
	} {
		if !regexp.MustCompile(`(?i)` + d.mine).MatchString(degree) {
			continue
		}
		hits := []string{}
		for _, o := range options {
			if regexp.MustCompile(`(?i)` + d.theirs).MatchString(o) {
				hits = append(hits, o)
			}
		}
		if len(hits) == 1 {
			return hits[0]
		}
	}
	hit := ""
	for _, o := range options { // a list of subjects: the one the degree names
		if len(o) > 3 && strings.Contains(strings.ToLower(degree), strings.ToLower(strings.TrimSpace(o))) {
			if hit != "" {
				return ""
			}
			hit = o
		}
	}
	return hit
}

// ---------- dates ----------

var (
	monthWord = `(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`
	dateRe    = regexp.MustCompile(`(?i)\b(?:` + monthWord + `\b\W*)?((?:19|20)\d\d)\b`)
	monthRe   = regexp.MustCompile(`(?i)\b` + monthWord + `\b`)
	seasonRe  = regexp.MustCompile(`(?i)\b(spring|summer|fall|autumn|winter|q[1-4]|semester|term)\b`)
)

// monthOf reads "2027-08", "08/2027", "August 2027" or "2027" (month 0).
func monthOf(s string) (year, month int, ok bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01", "2006-01-02", "01/2006", "1/2006", "January 2006", "Jan 2006", "2 January 2006", "January 2, 2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Year(), int(t.Month()), true
		}
	}
	if y, err := strconv.Atoi(s); err == nil && y > 1950 && y < 2100 {
		return y, 0, true
	}
	return 0, 0, false
}

func monthNumber(s string) int {
	return 1 + strings.Index("janfebmaraprmayjunjulaugsepoctnovdec", strings.ToLower(s[:3]))/3
}

// dateOption picks the option a month falls in: "2027", "May - Aug 2027" or "January 2028 or later".
func dateOption(options []string, date string) string {
	y, m, ok := monthOf(date)
	if !ok {
		return ""
	}
	at, hit := y*12+m-1, ""
	for _, o := range options {
		years := dateRe.FindAllStringSubmatch(o, -1)
		months := monthRe.FindAllStringSubmatch(o, -1)
		if len(years) == 0 {
			continue
		}
		if seasonRe.MatchString(o) {
			return "" // where one term ends and the next begins differs by school
		}
		if len(months) > 0 && m == 0 {
			return ""
		}
		num := func(s string) int { n, _ := strconv.Atoi(s); return n }
		first, last := num(years[0][2]), num(years[len(years)-1][2])
		from, to := first*12, last*12+11
		if m == 0 {
			from, to, at = first, last, y
		} else if len(months) > 0 {
			from, to = first*12+monthNumber(months[0][1])-1, last*12+monthNumber(months[len(months)-1][1])-1
		}
		low := strings.ToLower(o)
		has := func(words string) bool { return regexp.MustCompile(`\b(` + words + `)\b`).MatchString(low) }
		in := at >= from && at <= to
		if len(years) == 1 && len(months) < 2 {
			switch {
			case has("or later|and later|or after|and after|onwards?|or beyond|and beyond"):
				in = at >= from
			case has("or earlier|and earlier|or before|or prior"):
				in = at <= to
			case has("after|later than"):
				in = at > to
			case has("before|prior to|earlier than"):
				in = at < from
			}
		}
		if in {
			if hit != "" {
				return ""
			}
			hit = o
		}
	}
	return hit
}

// writtenDate gives a date the way the label asks for it.
func writtenDate(label, date string) string {
	y, m, ok := monthOf(date)
	if !ok {
		return date
	}
	low := strings.ToLower(label)
	switch {
	case strings.Contains(low, "dd"): // the day is not known
		return ""
	case regexp.MustCompile(`mm ?[/-] ?yy`).MatchString(low):
		if m == 0 {
			return ""
		}
		return fmt.Sprintf("%02d/%d", m, y)
	case regexp.MustCompile(`\byear\b`).MatchString(low) && !strings.Contains(low, "month"), m == 0:
		return strconv.Itoa(y)
	}
	return fmt.Sprintf("%s %d", time.Month(m), y)
}

var (
	currencies = []*regexp.Regexp{regexp.MustCompile(`(?i)€|\beuros?\b|\beur\b`), regexp.MustCompile(`(?i)£|\bgbp\b|\bpounds?\b`), regexp.MustCompile(`(?i)₹|\binr\b|\brupees?\b|\blpa\b|\blakhs?\b`),
		regexp.MustCompile(`(?i)¥|\bjpy\b|\byen\b|円`), regexp.MustCompile(`(?i)\bchf\b|\bfrancs?\b`), regexp.MustCompile(`(?i)\bnok\b`), regexp.MustCompile(`(?i)\bsek\b`), regexp.MustCompile(`(?i)\bdkk\b`), regexp.MustCompile(`(?i)\bpln\b|zł`),
		regexp.MustCompile(`(?i)\bcad\b|c\$`), regexp.MustCompile(`(?i)\baud\b|a\$`), regexp.MustCompile(`(?i)\bsgd\b|s\$`), regexp.MustCompile(`(?i)\busd\b|(?:^|[^cas])\$`)}
	aMonth  = regexp.MustCompile(`(?i)\bmonth|\bmonat|\bmes\b|\bmensual|\bmois\b|\bmensuel|\bmaand|\bmese\b|\bmês\b|月`)
	aYear   = regexp.MustCompile(`(?i)\byear|\bannual|\bannum|\bjahr|\baño|\banual|\ban\b|\bannuel|\bjaar|\banno\b|\bano\b|\brok\b|\blpa\b|年`)
	amounts = regexp.MustCompile(`\d[\d.,]*\d|\d`)
)

// salaryFor puts the salary wish into the form's terms, or gives "" when the form asks for
// another currency or period: 55,000 euros a year is no answer to "pounds per month".
func salaryFor(f Field, wish string) string {
	ask := f.Label + " " + f.Hint + " " + f.Shows
	for _, c := range currencies {
		if c.MatchString(ask) && !c.MatchString(wish) {
			other := false
			for _, o := range currencies {
				other = other || o.MatchString(wish)
			}
			if other || amounts.MatchString(wish) {
				return ""
			}
		}
	}
	if aMonth.MatchString(ask) && !aYear.MatchString(ask) && aYear.MatchString(wish) || aYear.MatchString(ask) && !aMonth.MatchString(ask) && aMonth.MatchString(wish) {
		return ""
	}
	if !f.Digits && f.Kind != "number" {
		return wish
	}
	ns := amounts.FindAllString(wish, -1)
	if len(ns) != 1 || regexp.MustCompile(`(?i)\d\s*(k\b|lpa|lakh|m\b)`).MatchString(wish) {
		return ""
	}
	return strings.NewReplacer(",", "", ".", "").Replace(ns[0])
}

// homePay says that an amount is written for one country only: in rupees, or with no currency
// at all, which is right at home and says nothing abroad.
func homePay(s string) bool {
	if currencies[2].MatchString(s) {
		return true
	}
	for _, c := range currencies {
		if c.MatchString(s) {
			return false
		}
	}
	return amounts.MatchString(s)
}

// jobAbroad says that the job is known to be in other countries than the user's.
func (p Profile) jobAbroad() bool {
	home, all := places.In(p.Country), places.All(p.JobCountry)
	for _, c := range all {
		if c == home {
			return false
		}
	}
	return home != "" && len(all) > 0
}

var indianPay = regexp.MustCompile(`(?i)\bctc\b|वेतन`)

// rupeesElsewhere: nobody knows where the job is, so a wish in rupees only goes where the question
// is put the Indian way. "Expected salary" alone may be asked in Canada.
func (p Profile) rupeesElsewhere(label string) bool {
	return currencies[2].MatchString(p.Salary) && len(places.All(p.JobCountry)) == 0 && !indianPay.MatchString(label)
}

// InShape rewrites a date the user gave as 1997-04-12 the way the question asks for it.
func InShape(f Field, answer string) string {
	if _, err := time.Parse("2006-01-02", answer); err != nil || f.Kind == "date" {
		return answer
	}
	if v, ok := dayFor(f, answer); ok && v != "" {
		return v
	}
	return answer
}

// A date asked in three boxes: "Earliest start date: Month".
var datePart = regexp.MustCompile(`(?i): (year|month|day)\W*$`)

func partOfDay(f Field, part, start string) string {
	iso, _ := dayFor(Field{Kind: "date"}, start)
	at, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return ""
	}
	try := []string{at.Format("2006")}
	switch part {
	case "month":
		try = []string{strconv.Itoa(int(at.Month())), at.Format("01"), at.Format("January"), at.Format("Jan")}
	case "day":
		try = []string{strconv.Itoa(at.Day()), at.Format("02")}
	}
	if len(f.Options) == 0 {
		return try[0]
	}
	for _, t := range try {
		for _, o := range f.Options {
			if strings.EqualFold(strings.TrimSpace(o), t) {
				return o
			}
		}
	}
	return ""
}

var dayShape = regexp.MustCompile(`(?i)\b(dd|tt|jj|mm|yyyy|aaaa|jjjj|rrrr|gg)([/.-])(dd|tt|jj|mm)([/.-])(dd|tt|jj|yyyy|aaaa|jjjj|rrrr)\b`)

// dayFor writes a start date the way a date field wants it. ok is false when the field takes
// any wording; "" means it wants a day and Settings name only a month.
func dayFor(f Field, start string) (string, bool) {
	m := dayShape.FindStringSubmatch(f.Label + " " + f.Hint + " " + f.Shows)
	if m == nil && f.Kind != "date" {
		return "", false
	}
	var at time.Time
	for _, layout := range []string{"2 January 2006", "January 2, 2006", "2 Jan 2006", "2006-01-02", "02/01/2006"} {
		if t, err := time.Parse(layout, strings.TrimSpace(start)); err == nil {
			at = t
			break
		}
	}
	if at.IsZero() {
		return "", true
	}
	if m == nil {
		return at.Format("2006-01-02"), true
	}
	part := func(s string) string {
		switch strings.ToLower(s) {
		case "mm":
			return "01"
		case "dd", "tt", "jj", "gg":
			return "02"
		}
		return "2006"
	}
	return at.Format(part(m[1]) + m[2] + part(m[3]) + m[4] + part(m[5])), true
}

// ---------- how did you hear about us ----------

var (
	ownSite   = regexp.MustCompile(`(?i)^\s*(home ?page|(firmen|unternehmens|karriere)-?(web|home)?-?(seite|site|page)|site (web )?(de l.entreprise|carri[èe]res?)|(p[áa]gina|sitio|site) web( de la empresa)?|site da empresa|sito (web )?(aziendale|dell.azienda)|(bedrijfs)?website( van het bedrijf)?|strona (internetowa|firmowa|kariery)\b.*|hemsida\p{L}*|(vår |egen )?nettside|(自社|企業|採用)(サイト|ホームページ|HP))\s*$|\b(company|corporate|our|careers?|jobs?)\b.{0,12}\b(web ?site|site|web ?page|page)\b|^\s*web ?site\s*$|\bweb ?site\W*$`)
	otherSite = regexp.MustCompile(`(?i)universit|college|campus|school|fair|event|job (board|site|search)|job sites|glassdoor|indeed|linkedin|google|social|\bnews|review|third|society|association|national|network`)
)

// heardOption finds the user's "how did you hear about us" among a form's options.
func heardOption(options []string, heard string) string {
	if !ownSite.MatchString(heard) {
		return option(options, heard)
	}
	hits := []string{}
	for _, o := range options {
		if ownSite.MatchString(o) && !otherSite.MatchString(o) {
			hits = append(hits, o)
		}
	}
	if len(hits) > 0 {
		return hits[0] // "Company website" and "Careers page" are the same place
	}
	return option(options, "other")
}

// ---------- where the job is ----------

var whereYouLive = regexp.MustCompile(`(?i)country (from )?where you('re| are)? (currently )?(applying from|applying|live|reside|located|based)|your (current|home) (location|country)|country (of residence|you (currently )?(live|reside) in)`)

// authorizedFor says whether the user may work where a question means. known is false when
// that is not clear, or differs between the places a job is offered in.
func (p Profile) authorizedFor(label string) (country string, ok, known bool) {
	if country = firstNon(places.In(label), foreignCountryIn(label)); country != "" {
		return country, p.authorizedIn(country), true
	}
	if home := places.In(p.Country); home != "" && whereYouLive.MatchString(label) {
		return home, p.authorizedIn(home), true
	}
	all := places.All(p.JobCountry)
	if len(all) == 0 {
		return "", false, false
	}
	ok = p.authorizedIn(all[0])
	for _, c := range all[1:] {
		if p.authorizedIn(c) != ok {
			return "", false, false
		}
	}
	return all[0], ok, true
}

// cityOption finds the user's own city among the options.
func cityOption(options []string, city string) string {
	if strings.TrimSpace(city) == "" {
		return ""
	}
	for _, o := range options {
		if name, _, _ := strings.Cut(o, ","); strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(city)) {
			return o
		}
	}
	return ""
}
