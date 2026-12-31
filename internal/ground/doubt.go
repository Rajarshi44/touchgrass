package ground

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/cv"
)

// A CV can be written in any way, and a program that guesses where a job begins will some day put
// a line under the wrong employer. So nothing is moved and no employer is named with a line unless
// the layout leaves no question. The two functions here look for questions; they know nothing of
// what parse made of the text beyond its result, so a fault there shows here.

// unclear says that the sections themselves are in doubt: a heading twice, headings in two styles,
// or one that may be the name of an employer. Such a CV is used as it is, word for word.
func unclear(md string, secs []section) bool {
	style := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		k := key(strings.Trim(t, "#*_: "))
		if k == "" || style[k] != "" {
			continue
		}
		switch bare := strings.Trim(t, "*_: "); {
		case strings.HasPrefix(t, "#"):
			style[k] = "#"
		case bare == strings.ToUpper(bare) && bare != strings.ToLower(bare):
			style[k] = "CAPITALS"
		case strings.HasPrefix(t, "*") || strings.HasPrefix(t, "_"):
			style[k] = "bold"
		default:
			style[k] = "plain"
		}
	}
	seen, used := map[string]bool{}, ""
	for _, s := range secs {
		h := plain(strings.Trim(s.head, "# "))
		k := key(h)
		if k == "" {
			continue
		}
		st := style[k]
		if st == "" {
			st = style[key(strings.Trim(h, "*_: "))]
		}
		if seen[k] || used != "" && st != used {
			return true
		}
		seen[k], used = true, st
		if !plainHead(h) && (st != "#" || strings.ContainsAny(h, ",|@") || years.MatchString(h) || cv.NamesAJob(h)) {
			return true
		}
	}
	return false
}

// doubtful says that it is not certain where one entry of a section ends and the next begins.
func doubtful(sec section) bool {
	dated, not := 0, 0
	for i, e := range sec.entries {
		parent := false // the heading above several roles may leave the dates to them
		for _, x := range sec.entries[i+1:] {
			parent = parent || x.up == i+1
		}
		if years.MatchString(e.head) {
			dated++
		} else if !parent {
			not++
		}
		if e.up > 0 && e.level == 9 && years.MatchString(e.head) {
			return true // a part of the job above, or a job of its own: "**Red Cross:** volunteer, 2018"
		}
		if len(allDates.FindAllString(plain(strings.ReplaceAll(e.head, "\n", " | ")), -1)) > 1 {
			return true
		}
		marked := false
		for _, u := range e.units {
			for n, l := range strings.Split(u.raw, "\n") {
				t := plain(strings.TrimSpace(bulletRe.ReplaceAllString(l, "")))
				bullet := bulletRe.MatchString(l)
				if t == "" {
					continue
				}
				if bullet && n == 0 && (elsewhere.MatchString(t) || (another.MatchString(t) || wholeBold.MatchString(strings.TrimSpace(bulletRe.ReplaceAllString(l, "")))) && cv.NamesAJob(t) && say(t, true) == "") {
					return true // "- Head Chef, Bistro Zola": another job, written as a point of this one
				}
				if span.MatchString(t) && (!bullet || n > 0 || len(strings.Fields(t)) <= 14) {
					return true // the line of a job in the middle of another
				}
				if !bullet && marked {
					if n == 0 { // a line without a mark below the list
						return true
					}
					before := plain(strings.Split(u.raw, "\n")[n-1])
					if r := []rune(t)[0]; !unicode.IsLower(r) && len(before) < 55 || years.MatchString(t) && len(before) < 55 {
						return true // not the rest of a long line
					}
				}
				marked = marked || bullet
			}
		}
	}
	return dated > 0 && not > 0 && !eduSec.MatchString(sec.head) // one of them is no job, or its dates stand elsewhere
}

const (
	aMonth = `(?:jan|feb|mar|m[äa]r|apr|avr|abr|may|mai|maj|mei|jun|jul|jui|aug|ago|ao[uû]|sep|sept|set|oct|okt|out|nov|dec|dez|d[ée]c|dic|ene|gen|mag|giu|lug|ott|sty|lut|kwi|cze|lip|sie|wrz|pa[źz]|lis|gru|f[ée]v|spring|summer|autumn|fall|winter|early|mid|late)\pL{0,7}`
	aDate  = `(?:(?:` + aMonth + `[. ]{0,2}|\d\d?[/.-])?(?:19|20)\d\d)`
)

var (
	nowWord = `(?:present|now|current|today|date|to date|ongoing|heute|actuel\w*|aujourd'hui|ce jour|actual\w*|atual\w*|oggi|heden|obecnie|hoy)`
	// one date, or from one to another, with the brackets around it and nothing else in them
	allDates = regexp.MustCompile(`(?i)\(?\b` + aDate + `(?:\s*(?:-|–|—|to|until|till|bis|à|a|al|do|tot|/)+\s*(?:the )?(?:` + aDate + `|` + nowWord + `\b|\d\d\b))?\)?`)
	goesOn   = regexp.MustCompile(`(?i)(?:19|20)\d\d\)?\s*(?:-|–|—|to|until|till|bis|à|a|al|do|tot)+\s*\(?(?:the )?` + nowWord + `\b\)?\s*(?:$|[,|·\n)\t]|\s{2,})|(?:^|[,|·(\n\t]\s*)(?:since|seit|depuis|desde|dal|sinds|od) (?:\pL+ )?(?:19|20)\d\d\)?\s*(?:$|[,|·\n])`)
	gaps     = regexp.MustCompile(`(?:\s*[,|·•]\s*){2,}`)
	orgRe    = regexp.MustCompile(`(?i)\b(?:ltd|limited|inc|llc|llp|gmbh|ag|plc|pty|corp|corporation|company|group|holdings?|partners|associates|sons|brothers|hospital|clinic|surgery|practice|pharmacy|university|college|school|academy|institute|council|ministry|department of|agency|bank|foundation|trust|charity|church|museum|library|theatre|theater|hotel|restaurant|bistro|bakery|café|cafe|garage|logistics|labs?|laborator\w+|studios?|solutions|systems|technologies|consulting|services|industries|foods|motors|airlines|railways?|press|publishing|home|nursery|farm|shop|stores?)\b\.?$`)
	// A line of a job that says what kind of work the rest of it was, or how it ended. It may begin
	// with a verb like any other ("Worked as an unpaid volunteer").
	asideRe2 = regexp.MustCompile(`(?i)\b(?:all of (?:this|it|that|these|them)|(?:did|made|built|worked on|did all|part of) (?:all |most )?(?:of )?(?:this|these|that|it|them)\b|unpaid|volunteered|as (?:an? )?(?:\pL+ )?(?:volunteer|student|intern|trainee|observer|apprentice|temp)\b|(?:school|class|course|university|student|group|team) (?:project|exercise|assignment)|coursework|simulat\w+|mock|fictional|fictitious|imaginary|tutorial|no real|not real|shared (?:the|this|my) (?:role|job|position|post|work)|job[- ]shar\w+|resigned|dismissed|fired|let go|laid off|made redundant|team of (?:\pL+ )?students|(?:evenings?|hours|days|nights) (?:a|per|each|every) week|together with (?:\pL+ )?(?:others|colleagues?|students|classmates|friends?)|with (?:\pL+ )?others|on trial|trial (?:period|shift|week|month)|probation|maternity|paternity|took part|for free|without pay|in training|under supervision|on my own time|pay:? (?:none|nil|0)|not mine|by others|pro bono|honorary|(?:employed|hired|placed|sent there|supplied) (?:by|through|via)|(?:covered|covering|cover|filled in|stood in|stepped in|standing in|took over|substitut\w+|replac\w+) (?:for )?(?:the|my|a|an) (?:\pL+ ){0,3}(?:during|while|when|for|after|chef|manager|boss|colleague|lead|head|nurse|teacher|owner|director)|on loan|casual (?:work|job|contract)|(?:summer|side|holiday|student|gap year|weekend|saturday|temp|evening) (?:jobs?|work|position)|zero[- ]hours?|role[- ]play\w*|one-off|pop-up for|(?:holiday|maternity|sick\w*) (?:replacement|cover)|(?:every|each|one) (?:\pL+ )?(?:weekends?|saturdays?|sundays?|evenings?)(?: (?:a|per|each) month)?|on (?:saturdays|sundays|weekends|evenings) only|in the holidays|next to my stud\w+|only the (?:assistant|helper|trainee|intern|junior)|never in charge|did not (?:\pL+ )?(?:myself|alone)|helped out|with help from|together with my|under the (?:head|lead|senior|chief)\b|supervised by|(?:was|were) done by|a colleague did|with a second|stepped in|took the (?:post|job|role) for|for (?:one|a) (?:single )?(?:summer|season|winter|night)|closed after|gave (?:it |up )|called in when)|^(?:worked|employed) for \p{Lu}|^\pL+ (?:it |this )?(?:after|within) (?:one|two|three|four|five|six|a few|\d+) (?:days?|weeks?|months?)`)
)

var (
	another   = regexp.MustCompile(`(?i:\b(?:before that|previous(?:ly| employer| job| role)?|after that|then|earlier|formerly)\b)|^(?:[\p{Lu}][\pL/-]* ){1,4}(?:at|@) \p{Lu}|^\p{Lu}[^,.|]{3,40}(?:,| [|–—-]) \p{Lu}[^,.]{2,40}$`)
	elsewhere = regexp.MustCompile(`(?i)^(?:before that|previously:|earlier:|(?:at|with|for) (?:my|a|another|the) (?:previous|former|last|next|other|new|second)\b|(?:previous|former|next|second) (?:employer|company|job|role)\b)`)
	wholeBold = regexp.MustCompile(`^\*\*[^*]+\*\*[.,:]?$`)
)

// undated is a heading without its dates. What else stands in it stays, brackets and all:
// "HR Manager, Oak Data (maternity cover)".
func undated(h string) string {
	h = strings.ReplaceAll(strings.ReplaceAll(h, "\t", ", "), "\n", ", ")
	h = regexp.MustCompile(`(?i)(?:^|[,|·(]\s*)(?:since|from|seit) `+aDate).ReplaceAllString(allDatesKeep(h), " ")
	h = gaps.ReplaceAllString(regexp.MustCompile(`\s+[|·•—–]\s+|\s+-\s+`).ReplaceAllString(h, ", "), ", ")
	h = regexp.MustCompile(`\(\s*\)`).ReplaceAllString(h, "")
	h = regexp.MustCompile(`\s+([,)])`).ReplaceAllString(strings.Join(strings.Fields(h), " "), "$1")
	return strings.Trim(h, " ,|·•–—-:")
}

// allDatesKeep takes the dates out, except from a remark such as "(since 2019 Elm Data)".
func allDatesKeep(h string) string {
	var b strings.Builder
	last := 0
	for _, m := range allDates.FindAllStringIndex(h, -1) {
		open := strings.LastIndex(h[:m[0]], "(")
		if open >= 0 && !strings.Contains(h[open:m[0]], ")") { // inside brackets with other words
			continue
		}
		b.WriteString(h[last:m[0]])
		last = m[1]
		if got := h[m[0]:m[1]]; strings.HasSuffix(got, ")") && !strings.HasPrefix(got, "(") {
			last--
		}
	}
	return b.String() + h[last:]
}

// aside: the line says what kind of work the lines around it were.
func aside(line string) bool { return asideRe2.MatchString(line) }
