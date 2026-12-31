package filter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	deadlineWord = regexp.MustCompile(`(?i)\b(application deadline|deadline( for applications| to apply)?|closing date|applications? (close|due|must be (received|submitted))|apply (by|before|until)|bewerbungsfrist|bewerbungsschluss|date limite|fecha l[íi]mite|prazo|scadenza|sluitingsdatum|solliciteer (voor|vóór|tot)|sista ansökningsdag|ansøgningsfrist|søknadsfrist)\b|\bcandidaturas at[ée]|\btermin (?:składania|nadsyłania|aplikowania|zgłoszeń|przesyłania)[^\n\d]{0,30}|\b(?:aplikacje|zgłoszenia|oferty) (?:przyjmujemy|można|prosimy)[^\n\d]{0,30}\bdo\b|\baplikuj do\b|\boferta ważna do\b|\brekrutacja trwa do\b|応募締切|締切|締め切り|応募期限|截止|마감`)
	deadlineDate = regexp.MustCompile(`(?i)(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})|(\d{4})\s*[年년]\s*(\d{1,2})\s*[月월]\s*(\d{1,2})\s*[日일]|(\pL{3,9})\.? (\d{1,2})(?:st|nd|rd|th)?,? (\d{4})|(\d{1,2})(?:st|nd|rd|th|\.|º|er)? (?:de |d')?(\pL{3,10})\.?,? (?:de )?(\d{4})|\b(\d{1,2})([./-])(\d{1,2})[./-](\d{4})\b`)
	workDeadline = regexp.MustCompile(`(?i)\b(?:project|delivery|release|filing|reporting|tax|launch|submission of (?:the )?(?:report|thesis))['’]?s? deadline$`)
	closedText   = regexp.MustCompile(`(?i)\b(?:position|role|vacancy|job|posting)s? (?:has|have|is|are|was)(?: been)? (?:already |now )?(?:filled|closed|expired)\b|\b(?:posting|job|vacancy|ad|advert) (?:has )?expired\b|\bno longer accepting (?:applications|candidates)|\bapplications (?:are|have) (?:now )?(?:been )?closed\b|募集は終了|募集を終了|募集終了`)
	maybeClosed  = regexp.MustCompile(`(?i)\b(?:if|once|until|when|after|before|unless|should|as soon as)\b[^.\n]{0,60}$`)
)

// Months by the start of their name in the languages postings are written in.
var months = map[string]time.Month{}

func init() {
	for i, names := range []string{"jan gen ene янв sty", "feb fév fev lut", "mar mär maart mrt", "apr avr abr kwi", "may mai maj mei mag", "jun juin giu cze", "jul juil lug lip",
		"aug aoû aou ago sie", "sep set wrz", "oct okt out ott paź", "nov lis", "dec dez déc dic gru"} {
		for _, n := range strings.Fields(names) {
			months[n] = time.Month(i + 1)
		}
	}
}

func month(name string) time.Month {
	r := []rune(strings.ToLower(name))
	for n := min(5, len(r)); n >= 3; n-- {
		if m := months[string(r[:n])]; m != 0 {
			return m
		}
	}
	return 0
}

// Deadline finds the last day to apply that a posting states, or nil. Dates such as
// 03/04/2027 are left alone: they mean different days in different countries.
func Deadline(text string) *time.Time {
	for _, w := range deadlineWord.FindAllStringIndex(text, 6) {
		if workDeadline.MatchString(text[max(0, w[0]-24):w[1]]) {
			continue
		}
		if t := Date(text[w[1]:min(len(text), w[1]+70)]); t != nil {
			return t
		}
	}
	return nil
}

// Date reads the first full date in a text, or nil.
func Date(near string) *time.Time {
	for _, m := range deadlineDate.FindAllStringSubmatch(near, 3) {
		num := func(i int) int { n, _ := strconv.Atoi(m[i]); return n }
		var y, d int
		var mo time.Month
		switch {
		case m[1] != "":
			y, mo, d = num(1), time.Month(num(2)), num(3)
		case m[4] != "":
			y, mo, d = num(4), time.Month(num(5)), num(6)
		case m[7] != "":
			y, mo, d = num(9), month(m[7]), num(8)
		case m[10] != "":
			y, mo, d = num(12), month(m[11]), num(10)
		default:
			a, b := num(13), num(15)
			switch {
			case b > 12:
				a, b = b, a // 11/15/2026
			case a <= 12 && a != b && m[14] != ".": // with full stops the day always comes first
				continue
			}
			y, mo, d = num(16), time.Month(b), a
		}
		t := time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
		if mo >= 1 && mo <= 12 && t.Day() == d && y > 2000 {
			return &t
		}
	}
	return nil
}

// Closed returns the words with which a posting says that it no longer takes applications.
func Closed(text string) string {
	for _, m := range closedText.FindAllStringIndex(text, 4) {
		if !maybeClosed.MatchString(text[max(0, m[0]-80):m[0]]) {
			return text[m[0]:m[1]]
		}
	}
	return ""
}

var (
	dayFirst   = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th|\.|º|er)? (?:of |de |d')?(\pL{3,10})`)
	monthFirst = regexp.MustCompile(`(?i)(\pL{3,10})\.? (\d{1,2})(?:st|nd|rd|th)?\b`)
)

// DayMonths are the days a text names, as "02-01" for 1 February, with or without a year.
func DayMonths(text string) map[string]bool {
	out := map[string]bool{}
	add := func(d, m string) {
		if mo, n := month(m), 0; mo > 0 {
			if n, _ = strconv.Atoi(d); n >= 1 && n <= 31 {
				out[fmt.Sprintf("%02d-%02d", mo, n)] = true
			}
		}
	}
	for _, m := range dayFirst.FindAllStringSubmatch(text, -1) {
		add(m[1], m[2])
	}
	for _, m := range monthFirst.FindAllStringSubmatch(text, -1) {
		add(m[2], m[1])
	}
	for _, m := range deadlineDate.FindAllString(text, -1) {
		if t := Date(m); t != nil {
			out[t.Format("01-02")] = true
		}
	}
	return out
}
