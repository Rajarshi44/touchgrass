package inbox

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

const monthWord = `(jan(?:uar[yi]?|uar)?|jänner|feb(?:ruary|ruar|ruari)?|mar(?:ch)?|märz|maart|apr(?:il)?|may|mai|mei|june?|juni|july?|juli|aug(?:ust|ustus)?|sept?(?:ember)?|oct(?:ober)?|okt(?:ober)?|nov(?:ember)?|dec(?:ember)?|dez(?:ember)?)\.?`

var (
	dayMonth = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th|\.)?(?: of)? ` + monthWord + `(?:,? (20\d\d))?\b`)
	monthDay = regexp.MustCompile(`(?i)\b` + monthWord + ` (\d{1,2})(?:st|nd|rd|th)?\b(?:,? (20\d\d)\b)?`)
	isoDay   = regexp.MustCompile(`\b(20\d\d)-(\d\d)-(\d\d)\b`)
	clock24  = regexp.MustCompile(`\b([01]?\d|2[0-3]):([0-5]\d)\b\s*(?i:([ap])\.?m\b)?`)
	clockUhr = regexp.MustCompile(`(?i)\b([01]?\d|2[0-3])(?:[.:]([0-5]\d))?\s*(?:uhr|uur)\b`) // "9 Uhr", "13.00 uur"
	clock12  = regexp.MustCompile(`(?i)\b(1[0-2]|[1-9])\s*([ap])\.?m\b`)
	zoneWord = regexp.MustCompile(`\b(UTC|GMT|BST|WET|CET|CEST|EET|EEST|MSK|IST|PKT|SGT|HKT|JST|KST|AEST|AEDT|ACST|AWST|NZST|NZDT|EST|EDT|ET|CST|CDT|CT|MST|MDT|PST|PDT|PT|BRT|SAST|WAT|EAT|WIB)\b(?:\s?[+-]\s?\d{1,2}(?::\d\d)?)?`)
)

// When finds the one moment an invitation names. It gives up (ok false) when the text names
// no day, no time, or several of either: then only the reader can tell which one counts.
// The time comes back as the text writes it, in loc; zone is the time zone it names, if any.
func When(text string, now time.Time, loc *time.Location) (at time.Time, zone string, ok bool) {
	text = strings.Join(strings.Fields(text), " ")
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	days := map[time.Time]int{} // the day, and where the text names it
	add := func(y, m, d string, pos int) {
		month, dd := monthOf(m), atoi(d)
		if month == 0 || dd < 1 || dd > 31 {
			return
		}
		yy := atoi(y)
		t := time.Date(yy, month, dd, 0, 0, 0, 0, loc)
		if yy == 0 { // no year: the next time this day comes
			if t = time.Date(now.Year(), month, dd, 0, 0, 0, 0, loc); t.Before(today) {
				t = t.AddDate(1, 0, 0)
			}
		}
		if t.Day() != dd || t.Before(today) || t.After(today.AddDate(0, 6, 0)) {
			return
		}
		if _, seen := days[t]; !seen {
			days[t] = pos
		}
	}
	for _, m := range dayMonth.FindAllStringSubmatchIndex(text, -1) {
		add(group(text, m, 3), group(text, m, 2), group(text, m, 1), m[0])
	}
	for _, m := range monthDay.FindAllStringSubmatchIndex(text, -1) {
		add(group(text, m, 3), group(text, m, 1), group(text, m, 2), m[0])
	}
	for _, m := range isoDay.FindAllStringSubmatchIndex(text, -1) {
		add(group(text, m, 1), group(text, m, 2), group(text, m, 3), m[0])
	}
	if len(days) != 1 {
		return time.Time{}, "", false
	}
	var day time.Time
	pos := 0
	for d, p := range days {
		day, pos = d, p
	}
	near := text[max(0, pos-60):min(len(text), pos+110)]
	times := map[int]bool{}
	first := -1
	note := func(h, m int, half string) {
		switch strings.ToLower(half) {
		case "p":
			if h < 12 {
				h += 12
			}
		case "a":
			if h == 12 {
				h = 0
			}
		}
		if first < 0 {
			first = h*60 + m
		}
		times[h*60+m] = true
	}
	for _, m := range clock24.FindAllStringSubmatch(near, -1) {
		note(atoi(m[1]), atoi(m[2]), m[3])
	}
	for _, m := range clockUhr.FindAllStringSubmatch(near, -1) {
		note(atoi(m[1]), atoi(m[2]), "")
	}
	if len(times) == 0 {
		for _, m := range clock12.FindAllStringSubmatch(near, -1) {
			note(atoi(m[1]), 0, m[2])
		}
	}
	switch len(times) {
	case 1:
	case 2: // "14:00 to 15:00" is one meeting; "14:00 or 16:00" is a choice
		if !regexp.MustCompile(`(?i)\d(?:\s?[ap]\.?m\.?)?\s?(?:-|–|to|until|till|bis|tot)\s?\d`).MatchString(near) {
			return time.Time{}, "", false
		}
	default:
		return time.Time{}, "", false
	}
	return time.Date(day.Year(), day.Month(), day.Day(), first/60, first%60, 0, 0, loc), zoneWord.FindString(near), true
}

func group(s string, m []int, i int) string {
	if 2*i+1 >= len(m) || m[2*i] < 0 {
		return ""
	}
	return s[m[2*i]:m[2*i+1]]
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func monthOf(s string) time.Month {
	if n := atoi(s); n >= 1 && n <= 12 {
		return time.Month(n)
	}
	if s = strings.ToLower(s); len(s) < 3 {
		return 0
	}
	for _, x := range [][2]string{{"jän", "jan"}, {"mär", "mar"}, {"maa", "mar"}, {"mai", "may"}, {"mei", "may"}, {"okt", "oct"}, {"dez", "dec"}} {
		if strings.HasPrefix(s, x[0]) {
			s = x[1]
		}
	}
	return time.Month(strings.Index("janfebmaraprmayjunjulaugsepoctnovdec", s[:3])/3 + 1)
}

var (
	lastsRe = regexp.MustCompile(`(?i)\b(\d{2,3})(?:\s?-\s?|\s)?(?:min(?:ute)?s?|minuten|minuti|minutos)\b`)
	hoursRe = regexp.MustCompile(`(?i)\b(half an|an|one|1|two|2|eine halbe|eine|een half|een|zwei|twee)[ -](?:hours?|stunden?|uur)\b`)
	rangeRe = regexp.MustCompile(`\b([01]?\d|2[0-3]):([0-5]\d)\s?(?:-|–|to|until|till)\s?([01]?\d|2[0-3]):([0-5]\d)\b`)
)

// Minutes is how long an invitation says the talk takes, or 0 when it does not say or names
// several lengths.
func Minutes(text string) int {
	found := map[int]bool{}
	for _, m := range rangeRe.FindAllStringSubmatch(text, -1) {
		if n := atoi(m[3])*60 + atoi(m[4]) - atoi(m[1])*60 - atoi(m[2]); n >= 10 && n <= 480 {
			found[n] = true
		}
	}
	for _, m := range lastsRe.FindAllStringSubmatch(text, -1) {
		if n := atoi(m[1]); n >= 10 && n <= 480 {
			found[n] = true
		}
	}
	for _, m := range hoursRe.FindAllStringSubmatch(text, -1) {
		found[map[string]int{"half an": 30, "eine halbe": 30, "een half": 30, "two": 120, "2": 120, "zwei": 120, "twee": 120}[strings.ToLower(m[1])]] = true
	}
	if low := strings.ToLower(text); strings.Contains(low, "drie kwartier") || strings.Contains(low, "dreiviertelstunde") {
		found[45] = true
	}
	if found[0] {
		delete(found, 0)
		found[60] = true
	}
	if len(found) != 1 {
		return 0
	}
	for n := range found {
		return n
	}
	return 0
}
