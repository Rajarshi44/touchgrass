package apply

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Rajarshi44/touchgrass/internal/browser"
)

// Forms limit how long an answer may be, and pages change what was typed into them. Both are
// settled before Submit, not after the company has refused the application.

var (
	amount  = `(\d{1,3}(?:[,.  ]\d{3})+|\d{1,5})`
	charsRe = regexp.MustCompile(`(?i)` + amount + `\s*[-–]?\s*(?:characters?|chars?|zeichen|caract[èe]res|tekens|caratteri|znak[óo]w|tecken|文字|字|자)`)
	wordsIn = regexp.MustCompile(`(?i)` + amount + `\s*[-–]?\s*(?:words?|w[öo]rter[n]?|mots|palabras|palavras|woorden|parole|s[łl][óo]w|ord)\b`)
	least   = regexp.MustCompile(`(?i)(?:at least|minimum(?: of)?|min\.?|more than|over|mindestens|au moins|al menos|pelo menos|minstens|almeno|co najmniej)\s*(?:of\s*)?$`)
	leastJa = regexp.MustCompile(`^\s*(?:以上|or more|minimum|at least)`)
	idle    = regexp.MustCompile(`[^\pL\pN]+`)
)

// limits says how long an answer to a field may be, in characters and in words; 0 is no limit.
func limits(f Field) (chars, words int) {
	chars = f.Max
	text := f.Label + " \n " + f.Hint
	read := func(re *regexp.Regexp, now int) int {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			if least.MatchString(text[:m[0]]) || leastJa.MatchString(text[m[1]:]) {
				continue
			}
			n, err := strconv.Atoi(strings.NewReplacer(",", "", ".", "", " ", "", " ", "").Replace(text[m[2]:m[3]]))
			if err == nil && n >= 10 && (now == 0 || n < now) {
				now = n
			}
		}
		return now
	}
	return read(charsRe, chars), read(wordsIn, 0)
}

// Limit is the limit in words an AI and a person understand, "" when there is none.
func Limit(f Field) string {
	c, w := limits(f)
	switch {
	case w > 0 && c > 0:
		return fmt.Sprintf("at most %d words and %d characters", w, c)
	case w > 0:
		return fmt.Sprintf("at most %d words", w)
	case c > 0 && (f.Kind == "textarea" || c < 200):
		return fmt.Sprintf("at most %d characters", c)
	}
	return ""
}

// tooLong says why an answer does not fit its field, or "".
func tooLong(f Field, answer string) string {
	if f.Kind == "file" && answer != "" {
		return badFile(f, answer)
	}
	if f.Kind != "text" && f.Kind != "textarea" {
		return ""
	}
	c, w := limits(f)
	answer = strings.TrimSpace(strings.ReplaceAll(answer, "\r\n", "\n"))
	if n := utf8.RuneCountInString(answer); c > 0 && n > c {
		return fmt.Sprintf("the form takes at most %d characters and this answer has %d: shorten it", c, n)
	}
	if n := len(strings.Fields(answer)); w > 0 && n > w {
		return fmt.Sprintf("the form takes at most %d words and this answer has %d: shorten it", w, n)
	}
	return ""
}

var fileMax = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(kb|kib|ko|mb|mib|mo)\b`)

// badFile says why a form will not take a file: its kind, or its size against the small print.
func badFile(f Field, path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(path))
	if kinds := strings.ToLower(f.Accept); strings.Contains(kinds, ".") && !strings.Contains(kinds, "/") && ext != "" && !strings.Contains(kinds, ext) {
		return "the form takes only " + strings.ReplaceAll(f.Accept, ",", ", ") + " files: press Open in the browser to finish, and attach one there"
	}
	for _, m := range fileMax.FindAllStringSubmatch(f.Label+" "+f.Hint, -1) {
		n, _ := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
		if n *= 1024; strings.EqualFold(m[2][:1], "m") {
			n *= 1024
		}
		if n >= 1024 && float64(st.Size()) > n {
			return fmt.Sprintf("the form takes files of at most %s and yours has %d KB: press Open in the browser to finish, and attach a smaller one there", strings.TrimSpace(m[0]), st.Size()/1024+1)
		}
	}
	return ""
}

// kept says whether a field still holds what was typed. Pages write numbers and links their
// own way, so only letters and digits count.
func kept(f Field, now, want string) bool {
	switch f.Kind {
	case "text", "textarea", "email", "url", "number", "date":
	case "tel":
		digits := func(s string) string {
			return strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1
			}, s)
		}
		n, w := digits(now), digits(want)
		if len(w) > 7 {
			w = w[len(w)-7:] // the country code may stand in a field of its own
		}
		return n != "" && strings.HasSuffix(n, w)
	default:
		return true
	}
	plain := func(s string) string { return strings.ToLower(idle.ReplaceAllString(s, "")) }
	return plain(now) == plain(want) && (plain(want) != "" || strings.TrimSpace(now) != "")
}

// ReadBack reads the form again after filling and puts right what the page changed: hiring
// systems read an uploaded CV and write what they think they found over the answers.
func ReadBack(ctx context.Context, tab *browser.Tab, answers []Answer) {
	wait := 400 * time.Millisecond
	for _, a := range answers {
		if a.Kind == "file" && a.Answer != "" && a.Need == "" {
			wait = 2500 * time.Millisecond
		}
	}
	calm := 0
	for try := 0; try < 12 && ctx.Err() == nil; try++ {
		time.Sleep(wait)
		p, err := Scan(ctx, tab)
		if err != nil {
			return
		}
		if p.Busy { // still uploading
			calm, wait = 0, time.Second
			continue
		}
		now := map[string]Field{}
		for _, f := range p.Fields {
			now[f.ID] = f
		}
		var again []Answer
		var at []int
		for i, a := range answers {
			f, there := now[a.ID]
			if bare := barePhone(a); there && f.Error != "" && bare != "" && a.Need == "" && a.Failed == "" { // the same number, the way this site wants it
				answers[i].Answer, a.Answer = bare, bare
				again, at = append(again, a), append(at, i)
				continue
			}
			if a.Answer == "" || a.Need != "" || a.Failed != "" || !there || kept(a.Field, f.Value, a.Answer) {
				continue
			}
			again, at = append(again, a), append(at, i)
			if try >= 4 {
				answers[i].Failed = fmt.Sprintf("the page changes this answer to %q", short(f.Value, 60))
			}
		}
		if len(again) == 0 {
			if calm++; calm > 1 || wait < time.Second {
				return
			}
			wait = 600 * time.Millisecond
			continue
		}
		if try >= 4 {
			return
		}
		calm = 0
		Fill(ctx, tab, again)
		for k, i := range at {
			answers[i].Failed = again[k].Failed
		}
		wait = 600 * time.Millisecond
	}
}

var (
	bareCode    = regexp.MustCompile(`\s*\(?\+\d{1,4}\)?`)
	callingCode = regexp.MustCompile(`\+\d{1,4}\b`)
	noCode      = regexp.MustCompile(`(?i)without (the |your )?(country|area|dialling|dialing|international) (code|prefix)|(country|dialling|dialing) code (not needed|separately)|ohne (l[äa]nder)?vorwahl|sans (l.)?indicatif|sin (el )?prefijo|senza prefisso|zonder landcode`)
)

// phoneFor leaves the country code off a phone number when the form asks for the code in
// a list of its own: "+353 1 555 0142" becomes "1 555 0142" beside "Ireland (+353)".
func phoneFor(fields []Field, i int, phone string) string {
	phone = strings.TrimSpace(phone)
	if !strings.HasPrefix(phone, "+") {
		return phone
	}
	digits := func(s string) string { return strings.Join(regexp.MustCompile(`\d+`).FindAllString(s, -1), "") }
	isPhone := func(f Field) bool { return len(f.Options) == 0 && (f.Kind == "tel" || Classify(f) == "phone") }
	f := fields[i]
	if !isPhone(f) {
		return phone
	}
	var codes []string
	if f.Prefix != "" {
		codes = append(codes, f.Prefix, f.Prefix)
	}
	if !slices.ContainsFunc(fields[:i], isPhone) {
		for _, g := range fields { // "Select country: +91" in a box of its own, already set
			if code := callingCode.FindString(g.Value); code != "" && len([]rune(g.Value)) < 14 && (g.Kind == "combobox" || g.Kind == "select") {
				codes = append(codes, code, code)
			}
		}
	}
	for j := max(0, i-1); j <= min(len(fields)-1, i+1); j++ {
		for _, o := range fields[j].Options {
			codes = append(codes, callingCode.FindAllString(o, 1)...)
		}
	}
	if len(codes) < 2 && !noCode.MatchString(f.Label+" "+f.Hint+" "+f.Shows) {
		return phone
	}
	if cut := strings.IndexAny(phone, " -("); len(codes) == 0 && cut > 1 {
		return strings.TrimSpace(strings.TrimLeft(phone[cut:], " -"))
	}
	best := ""
	for _, c := range codes {
		if strings.HasPrefix(digits(phone), digits(c)) && len(c) > len(best) {
			best = c
		}
	}
	if best == "" { // the box beside it stands on another country: only the whole number is right
		return phone
	}
	rest, left := phone, len(digits(best))
	for left > 0 {
		if rest[0] >= '0' && rest[0] <= '9' {
			left--
		}
		rest = rest[1:]
	}
	return strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(rest, "+"), " -"))
}
