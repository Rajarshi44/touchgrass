package ground

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/places"
)

// A letter has four kinds of sentences, and each has its own proof:
//
//   - about the user: word for word one of their own lines, printed below the heading it has in
//     their CV;
//   - a wish or a courtesy ("I would like to talk about this role"): from the first word to the
//     last it is one of the patterns in wish.go. Harmless words in free order are not enough:
//     "every point you list matches" is made of nothing else;
//   - about the employer: "You are looking for …" with an unbroken piece of the posting, or a
//     sentence of the posting itself, and never one that a "not" belongs to;
//   - greeting, farewell, signature.
//
// Anything else is not proven and is left out. So the check needs no idea of what a lie looks
// like: a sentence stays because it is known to be true, never because nothing was found.

// Around is what a text may speak of besides the user.
type Around struct {
	Company, Title, Place string
	Name                  string // the user's, for the signature
	Contact               string // their contact details
	To                    string // whom it is written to, when known
	Theirs                string // the posting, and the company's own pages
	Read                  bool   // the user reads the pages it is about before sending, so "I read" may stand
	Blanks                bool   // [something to fill in] may stand
	Loose                 bool   // sentences that speak to the reader or of the company may stand unproven: they are checked elsewhere
	Heads                 bool   // headings are the questions of a form
	Parts                 bool   // headings name the messages of a collection, for the user
	Applied               bool   // the user has applied already, so it may follow up
	Met                   bool   // written after a conversation, so it may give thanks for one
	Only                  string // how else the user may be quoted, such as an answer they just gave
}

// Verdict is what became of one sentence.
type Verdict int

const (
	Unproven Verdict = iota
	Yours            // the user's own line
	Wish             // a wish or courtesy that claims nothing
	Theirs           // about the employer, in the employer's words
	Form             // greeting, farewell, signature, heading
)

var (
	first    = regexp.MustCompile(`\bI\b|(?i:\b(?:i'm|i've|i'd|i'll|me|my|mine|myself|we|we've|our|ours|ourselves)\b)|\bus\b|\bUs\b`)
	greet    = regexp.MustCompile(`(?i)^(?:dear|hello|hi|hey|good (?:morning|afternoon|day)|to|sehr geehrter?|guten tag|hallo|lieber?|madame|monsieur|bonjour|ch[eè]re?s?|estimad[oa]s?|hola|buen(?:os)? d[ií]as?|gentil[ei]|egregi[oa]?|buongiorno|prezad[oa]s?|ol[áa]|geachte|beste|kia ora|tēnā koe|szanown[iay]|dzie[ńn] dobry)(?:$|[\s,])`)
	farewell = regexp.MustCompile(`(?i)^(?:(?:(?:with )?(?:kind|best|warm|many)(?:est)? )?(?:regards|wishes|thanks)|(?:yours )?(?:sincerely|faithfully|truly)(?: yours)?|(?:all the )?best|thank you|thanks|cheers|(?:mit )?(?:freundliche[nr]?|besten?|viele[nr]?|herzliche[nr]?) gr[üu](?:ß|ss)en?|cordialement|bien cordialement|(?:un )?(?:cordial )?saludo|saludos(?: cordiales)?|atentamente|cordiali saluti|distinti saluti|atenciosamente|cumprimentos|met vriendelijke groet(?:en)?|z powa[żz]aniem|ngā mihi(?: nui)?|敬具)[,.!]?$`)
	quoteRe  = regexp.MustCompile(`["“„«]([^"“”„«»]+)["”“»]`)
	blankRe  = regexp.MustCompile(`\[[^\[\]]{2,160}\]`)
	urlRe    = regexp.MustCompile(`https?://\S+`)
	mineRe   = regexp.MustCompile(`(?i)\b(?:i|i'm|i've|i'd|i'll|my|mine|me|myself)\b`)
	myRe     = regexp.MustCompile(`(?i)\b(?:my|our|ours|mine)\b(?: (\w+))?`)
	myThing  = words(`cv résumé resume application name number email phone portfolio details letter interest question questions thanks note website profile availability`)
	// Signs that show nothing and can hide a word from the checks: "m\u200by team".
	hidden  = regexp.MustCompile(`[\x{200B}\x{2060}\x{FEFF}\x{00AD}\x{200E}\x{200F}\x{202A}-\x{202E}\x{2066}-\x{2069}]`)
	joiner  = regexp.MustCompile(`(\p{Latin})[\x{200C}\x{200D}]`)
	latin   = regexp.MustCompile(`\p{Latin}`)
	lookers = regexp.MustCompile(`[\p{Cyrillic}\p{Greek}\p{Cherokee}\p{Armenian}]`) // letters that look like Latin ones
)

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// closed are the only words a sentence may be made of when nothing else proves it. No word here
// says that anybody did, has, knows or is good at anything. Think twice before adding one:
// TestClosedWordsClaimNothing holds sentences that tried to lie with them.
var closed = words(`a an the this that these those it its of to in on at for from with about into by as and or but so because if when while where which what who whom whose why how than then
	there here not no nor both either also too just only even still very really quite rather more most less some any other next soon now today
	i i'd i'll i'm me you you'd you'll you're your yours we be is are was am 's it's that's what's here's there's do does would could will can may might shall should let us
	like want hope wish wonder ask asks asking look looks looking forward hear hearing back talk talking speak speaking call chat meet meeting discuss conversation reply answer answers answering question questions
	learn know tell send share show see read reading write writing written call thank thanks grateful appreciate time consideration considering glad happy gladly please curious interested interest interests interesting keen
	apply applying application role job position posting post advert ad opening vacancy team teams company work works working kind part piece parts place way thing things one ones point sentence line lines word words
	find describe describes described mention mentions say says name names named list lists listed need needs needed want wants wanted matter matters caught eye stood out drew draws reason reasons
	why attached attach enclosed enclose cv résumé resume link links portfolio below above page pages email phone detail details minute minutes further anything else something everything someone person people
	near connect connects connected follow follows following start begin join joining help open mind sense make makes clear directly willing able free refer referral introduce welcome chance opportunity short quick brief starting programme program apprenticeship traineeship scheme
	day days week weeks month ten fifteen twenty comfortable referring introducing pointing stand stands offer hello hi dear regards sincerely best kind`)

// split cuts a line into sentences and keeps their signs.
func split(line string) []string {
	var out []string
	from := 0
	for _, m := range regexp.MustCompile(`[.!?]+["”')\]]*\s+`).FindAllStringIndex(line, -1) {
		before := line[from:m[0]]
		if r := []rune(line[m[1]:]); len(r) > 0 && unicode.IsLower(r[0]) {
			continue
		}
		if i := strings.LastIndexAny(before, " ("); before[i+1:] != "ms" && regexp.MustCompile(`(?i)^(?:e\.?g|i\.?e|mr|mrs|ms|dr|st|vs|approx|incl|etc|no|nr|prof|rev|sen|jr|sr|fr|lt|col|gen|inc|ltd|co|corp|univ|dept|fig|bzw|ca|\p{L})$`).MatchString(before[i+1:]) {
			continue
		}
		out, from = append(out, strings.TrimSpace(line[from:m[1]])), m[1]
	}
	if rest := strings.TrimSpace(line[from:]); rest != "" {
		out = append(out, rest)
	}
	return out
}

// Vouched says whether the proofs of this package work for a language: the closed list of words
// is English. In other languages only the user's own lines, exact, are proven.
func Vouched(text string) bool { l := lang.Of(text); return l == "" || l == "English" }

// may gives the user's own sentence that this one is, or "". It is theirs that goes into the
// text, not the AI's: whatever hangs on a link or in brackets stays behind.
func (o *Own) may(sentence string, only map[string]string, blanks bool) string {
	k := sentence
	if blanks {
		k = blankRe.ReplaceAllString(sentence, "")
	}
	hit := o.forms[key(k)]
	if hit == "" {
		hit = only[key(k)]
	}
	if hit == "" || key(k) == "" {
		return ""
	}
	if blanks && blankRe.MatchString(sentence) && !strings.Contains(sentence, "](") {
		return sentence // the gap is for the user to fill
	}
	hit = strings.TrimSpace(hit)
	if end := strings.TrimSpace(sentence); !strings.ContainsAny(hit[len(hit)-1:], ".!?") && !strings.HasSuffix(hit, ".”") && end != "" && strings.ContainsAny(end[len(end)-1:], ".!?") {
		hit += "."
	}
	return hit
}

// Text keeps the sentences of a message that are proven and names the ones it left out. A sentence
// that comes near one of the user's lines, or of the posting's, is replaced by that line.
func (o *Own) Text(text string, x Around) (string, []string) {
	out, left, _ := o.Letter(text, x)
	return out, left
}

// Unproven lists the sentences of a finished text that do not stand there as they may: those that
// Text would leave out, and those it would print in other words.
func (o *Own) Unproven(text string, x Around) []string {
	_, left, changed := o.Letter(text, x)
	for _, c := range changed {
		left = append(left, c.Line)
	}
	return left
}

// Letter is Text, and says as well which sentences it put into the user's words or the posting's.
func (o *Own) Letter(text string, x Around) (string, []string, []Change) {
	var changed []Change
	var out []string
	var left []string
	only := map[string]string{}
	for _, l := range strings.Split(x.Only, "\n") {
		for _, s := range split(l) {
			only[key(s)] = strings.TrimSpace(plain(s))
		}
	}
	theirs := o.wisher(x).literal
	quotes, theirsSaid := 0, 0
	above := ""               // the heading of the last quote from the posting
	told := map[string]bool{} // each sentence is printed once
	signed, number := false, 0
	last := Form // what kind of sentence stands before: "it" and "the role" take their meaning from it
	text = listed(joiner.ReplaceAllString(hidden.ReplaceAllString(text, ""), "$1"))
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.Trim(l, "-*_") == "" {
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(l, "#") {
			signed = false
			h := strings.TrimLeft(l, "# ")
			if x.Heads {
				out = append(out, line)
			} else if o.heading(h, x) {
				out = append(out, l[:len(l)-len(h)]+plain(h))
			} else {
				left = append(left, plain(h))
			}
			continue
		}
		lead := bulletRe.FindString(line)
		if numbered.MatchString(lead) { // the number is the program's: "4000. Wired houses" would say more
			number++
			lead = strconv.Itoa(number) + ". "
		} else {
			number = 0
		}
		if signed && o.signature(l, x) {
			out = append(out, line)
			continue
		}
		var keep []string
		ss := split(apart(strings.TrimSpace(line[len(bulletRe.FindString(line)):])))
		for i := 0; i < len(ss); i++ {
			n, mine, quote, second := 0, "", "", ""
			for k := min(len(ss), i+6); k > i; k-- { // one of the user's lines may hold several sentences
				if mine = o.may(strings.Join(ss[i:k], " "), only, x.Blanks); mine != "" {
					n = k - i
					break
				}
				if quote = theirs[key(strings.Join(ss[i:k], " "))]; quote != "" && !signed {
					n = k - i
					break
				}
			}
			if n == 0 && !signed && o.judge(ss[i], x) == Theirs {
				n, quote = 1, o.wisher(x).print
			}
			if n == 0 && !signed && o.judge(ss[i], x) == Unproven && !strings.HasSuffix(ss[i], "?") && !(x.Loose && aboutThem(ss[i], x)) && !blankRe.MatchString(ss[i]) {
				if mineRe.MatchString(plain(ss[i])) {
					if wishing.MatchString(plain(ss[i])) { // "I would like to work on your ward" is no line of a CV
					} else if mine = o.near(ss[i]); mine != "" {
						n, mine = 1, mine+"."
					} else if a, b, ok := strings.Cut(ss[i], " and "); ok { // two lines made into one sentence
						if a, b = o.near(a), o.near(b); a != "" && b != "" && a != b {
							n, mine, second = 1, a+".", b+"."
						}
					}
				} else if quote = o.wisher(x).near(ss[i]); quote != "" {
					n = 1
				}
			}
			full := firstOf(quote, mine)
			if m := underRe.FindStringSubmatch(quote); m != nil {
				if above == m[1] {
					quote = "You also list " + m[2]
				}
				above = m[1]
			} else if quote != "" {
				above = ""
			}
			if n > 0 { // printed in the words it rests on, and only once
				said, to := strings.Join(ss[i:i+n], " "), firstOf(quote, mine)
				p := o.pieces[key(full)]
				same := p.line != "" && o.forms[key(said)] == o.forms[key(full)] && strings.HasPrefix(said, "From my CV") // as it is printed: what limits it has a line of its own
				for _, m := range append(p.notes, p.rows...) {
					same = same && holds(text, m)
				}
				if !same && key(said) != key(full) && key(blankRe.ReplaceAllString(said, "")) != key(blankRe.ReplaceAllString(to, "")) {
					changed = append(changed, Change{Line: plain(said), Own: to})
				}
				if told[key(full)] {
					i += n - 1
					continue
				}
				told[key(full)] = true
				if second != "" && !told[key(second)] {
					told[key(second)], keep = true, append(keep, second)
				}
			}
			switch {
			case n > 0 && quote != "" && theirsSaid == 3 && !x.Parts && !x.Heads: // their own advert, read back to them
				left = append(left, plain(strings.Join(ss[i:i+n], " ")))
				i += n - 1
			case n > 0 && quote != "":
				theirsSaid++
				keep, last = append(keep, quote), Theirs
				i += n - 1
			case n > 0:
				keep, last = append(keep, mine), Yours
				i += n - 1
			case o.judge(ss[i], x) != Unproven && !signed && !points(ss[i], o.judge(ss[i], x), last), x.Loose && aboutThem(ss[i], x):
				if last != Theirs { // the reason it speaks of was left out, or there never was one
					ss[i] = thatIsWhy.ReplaceAllString(ss[i], "$1")
				}
				keep, last = append(keep, ss[i]), o.judge(ss[i], x)
				signed = signed || farewell.MatchString(plain(ss[i])) && !strings.HasPrefix(strings.ToLower(plain(ss[i])), "thank")
			default:
				left = append(left, plain(ss[i]))
			}
		}
		var prose []string
		for _, s := range keep {
			if !cited.MatchString(s) {
				prose = append(prose, s)
			}
		}
		if len(prose) > 0 {
			out = append(out, lead+onceNamed(strings.Join(prose, " ")))
		}
		for _, s := range keep {
			if cited.MatchString(s) {
				if !o.pieces[key(s)].note {
					quotes++
				}
				if quotes > mostQuotes && !x.Parts && !x.Heads {
					left = append(left, s) // more would be the CV again
					continue
				}
				out = append(out, s)
			}
		}
	}
	return strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(strings.Join(o.lists(out, !x.Parts && !x.Heads), "\n"), "\n\n")), left, changed
}

// onceNamed: "Under “Must have”, you list “a”. Under “Must have”, you list “b”" names it twice.
func onceNamed(s string) string {
	for {
		ms := underAll.FindAllStringIndex(s, -1)
		again := -1
		for i := 1; i < len(ms) && again < 0; i++ {
			if s[ms[i][0]:ms[i][1]] == s[ms[i-1][0]:ms[i-1][1]] && onlyQuote.MatchString(s[ms[i-1][1]:ms[i][0]]) {
				again = i
			}
		}
		if again < 0 {
			return s
		}
		s = s[:ms[again][0]] + "You also list " + s[ms[again][1]:]
	}
}

var (
	underAll  = regexp.MustCompile(`Under “[^“”]*”, you list `)
	onlyQuote = regexp.MustCompile(`^“[^“”]*”\. (?:You also list “[^“”]*”\. )*$`)
)

// mostQuotes is how many lines of the CV one letter quotes.
const mostQuotes = 7

// lists prints quoted lines of the CV the way people put them into a letter: the job, and its points
// below it. The lines that limit a job come last, always. In a letter there is one such list, where
// the first quote stood; in a collection of messages each keeps its own.
func (o *Own) lists(ls []string, one bool) []string {
	var out, heads []string
	points := map[string][]string{}
	take := func(l string) bool {
		m := cited.FindStringSubmatch(l)
		if m == nil {
			return false
		}
		p, ok := o.pieces[key(l)]
		if !ok { // an answer the user gave, not a line of the CV
			p = piece{under: under{head: m[1]}, line: m[2]}
		}
		if len(p.rows) > 0 { // a job without marks for its points stands as it does in the CV
			if len(points[p.head]) == 0 {
				heads = append(heads, p.head)
			}
			for _, x := range p.rows {
				if x = oneQuote.Replace(strings.TrimRight(x, " .")); !slices.Contains(points[p.head], x) {
					points[p.head] = append(points[p.head], x)
				}
			}
			return true
		}
		if len(points[p.head]) == 0 {
			heads = append(heads, p.head)
		}
		p.notes = slices.DeleteFunc(slices.Clone(p.notes), func(x string) bool { return strings.Contains(key(p.line), key(x)) }) // it says so itself
		for _, x := range append([]string{p.line}, p.notes...) {
			if x = oneQuote.Replace(strings.TrimRight(x, " .")); !slices.Contains(points[p.head], x) {
				points[p.head] = append(points[p.head], x)
			}
		}
		for _, x := range p.notes { // behind the points they limit
			x = oneQuote.Replace(strings.TrimRight(x, " ."))
			at := slices.Index(points[p.head], x)
			points[p.head] = append(slices.Delete(points[p.head], at, at+1), x)
		}
		return true
	}
	end := func() {
		if len(heads) == 0 {
			return
		}
		points[""] = slices.DeleteFunc(points[""], func(x string) bool { // the heading of one of the jobs below
			return slices.ContainsFunc(heads, func(h string) bool { return h != "" && strings.Contains(key(h), key(x)) })
		})
		heads = slices.DeleteFunc(heads, func(h string) bool { return len(points[h]) == 0 })
		slices.SortStableFunc(heads, func(a, b string) int { // lines without a heading would seem to belong to the one above
			return map[bool]int{true: 0, false: 1}[a == ""] - map[bool]int{true: 0, false: 1}[b == ""]
		})
		var after []string // the thanks come behind it
		for n := len(out); one && n > 0 && (strings.TrimSpace(out[n-1]) == "" || closing.MatchString(out[n-1])); n-- {
			after, out = append([]string{out[n-1]}, after...), out[:n-1]
		}
		defer func() { out = append(out, after...) }()
		out = append(out, "", "From my CV:")
		for _, h := range heads {
			out = append(out, "")
			if h != "" {
				out = append(out, oneQuote.Replace(h))
			}
			for _, p := range points[h] {
				out = append(out, "- "+p)
			}
		}
		out = append(out, "")
		heads, points = nil, map[string][]string{}
	}
	done := false
	for i, l := range ls {
		if done && cited.MatchString(l) {
			continue
		}
		if take(l) {
			if one {
				for _, rest := range ls[i+1:] {
					take(rest)
				}
				end()
				done = true
			}
			continue
		}
		if strings.TrimSpace(l) != "" {
			end()
		} else if len(heads) > 0 {
			continue
		}
		out = append(out, l)
	}
	end()
	return out
}

var closing = regexp.MustCompile(`^(?:Many thanks|Thank you|I look forward)\b`)

var listHead = regexp.MustCompile(`^From my CV(?:, “([^“”]+)”)?:$`)

// listed undoes lists, so that each line is looked at alone.
func listed(text string) string {
	in, head := false, ""
	ls := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, l := range ls {
		t := strings.TrimSpace(l)
		if m := listHead.FindStringSubmatch(t); m != nil {
			in, head, ls[i] = true, m[1], ""
		} else if p, ok := strings.CutPrefix(t, "- "); in && ok {
			ls[i] = quote(head, p) + "."
		} else if in && t != "" && i+1 < len(ls) && strings.HasPrefix(strings.TrimSpace(ls[i+1]), "- ") {
			head, ls[i] = t, ""
		} else if t != "" {
			in = false
		}
	}
	return strings.Join(ls, "\n")
}

var thatIsWhy = regexp.MustCompile(`^That(?: is|'s|’s) why (I )`)

var cited = regexp.MustCompile(`^From my CV(?:, “([^“”]+)”)?: “([^“”]+)”\.?$`)

var joined = regexp.MustCompile(`(From my CV(?:, “[^“”]+”)?): (“[^“”]+”(?:, “[^“”]+”)* and “[^“”]+”)\.`)

// apart undoes together, so that each quote is looked at alone.
func apart(s string) string {
	return joined.ReplaceAllStringFunc(s, func(m string) string {
		var out []string
		p := joined.FindStringSubmatch(m)
		for _, q := range quoteRe.FindAllString(p[2], -1) {
			out = append(out, p[1]+": "+q+".")
		}
		return strings.Join(out, " ")
	})
}

var (
	pointsBack = regexp.MustCompile(`(?i)^(?:(?:and|but|also|so),? )?(?:it|this|that|they|these|those)\b`)
	pointsRole = regexp.MustCompile(`(?i)^(?:(?:and|but|also|so),? )?(?:the|this) `)
)

// points: "It lists a PhD" after "I have attached my CV", and "The role includes managing a team"
// after "I am a Data Analyst at Acme", are true of the posting and would be read as the user's.
func points(s string, v, last Verdict) bool {
	s = plain(s)
	return v == Theirs && (pointsBack.MatchString(s) && !strings.HasPrefix(strings.ToLower(s), "this role") && last != Theirs || pointsRole.MatchString(s) && last == Yours)
}

var headWords = words(`linkedin note notes referral request email emails message messages after interview connection recruiter follow follow-up check-in short cover letter answer answers they yes alumni alum former colleague manager engineer subject blurb no reply applying`)

// heading: in a collection a heading tells the user which message it is; in a letter it is read
// by the employer, so there it only says "Application for <job>".
func (o *Own) heading(h string, x Around) bool {
	if !x.Parts {
		s, end := " "+key(h)+" ", ""
		if c := key(x.Company); c != "" {
			end = `(?: (?:at|to|with) (?:the )?` + regexp.QuoteMeta(c) + `)?`
		}
		job := `(?: (?:for )?(?:the )?(?:(?:role|position|job|post) (?:of |as )?(?:the )?)?` + regexp.QuoteMeta(firstOf(key(x.Title), never)) + `(?: (?:role|position|job|post))?| for (?:the |this )?(?:role|position|job|post))?`
		return regexp.MustCompile(`^ (?:re )?(?:cover letter|application|job application|application letter)` + job + end + ` $`).MatchString(s)
	}
	names := words(key(x.Company + " " + x.Title + " " + x.To))
	for _, t := range tokens(h) {
		if !closed[t] && !headWords[t] && !names[t] && !regexp.MustCompile(`^\d$`).MatchString(t) {
			return false
		}
	}
	return true
}

// aboutThem: the sentence has no "I" and names the reader or the company.
func aboutThem(s string, x Around) bool {
	s = plain(s)
	if first.MatchString(s) || strings.TrimSpace(s) == "" {
		return false
	}
	for _, w := range tokens(x.Name) {
		if len(w) > 2 && strings.Contains(" "+key(s)+" ", " "+w+" ") {
			return false
		}
	}
	for _, w := range tokens(x.Company + " " + x.To) {
		if len(w) > 2 && strings.Contains(" "+key(strings.ReplaceAll(strings.ReplaceAll(s, "’s", ""), "'s", ""))+" ", " "+w+" ") {
			return true
		}
	}
	return regexp.MustCompile(`(?i)\byou(?:r|rs|'re|’re|'ve|’ve)?\b`).MatchString(s) || strings.HasSuffix(s, "?")
}

var (
	pieceRe = regexp.MustCompile(`\s*[|·•\n\t]\s*|\s{3,}`)
	reachAt = regexp.MustCompile(`(?i)^(?:phone|tel|telephone|mobile|cell|e-?mail|linkedin|github|portfolio|website|web|address)\s*:\s*`)
)

// signature: the user's name, address, links and place, whole pieces from the top of their CV.
func (o *Own) signature(l string, x Around) bool {
	top := o.contact + "\n" + x.Contact + "\n" + x.Name
	have := map[string]bool{key(x.Name): true}
	for _, p := range pieceRe.Split(strings.ReplaceAll(top, "#", " "), -1) { // not "Head Chef", which may stand below "Target role:"
		if p = reachAt.ReplaceAllString(plain(p), ""); strings.ContainsAny(p, "@/+.0123456789") || isPlace(p) {
			have[key(p)], have[squeeze(p)] = true, true
		}
	}
	if !linksIn(l, top) {
		return false
	}
	ps := pieceRe.Split(l, -1)
	for _, p := range ps {
		p = strings.TrimRight(reachAt.ReplaceAllString(plain(p), ""), ",")
		if k := key(p); k != "" && !have[k] && !have[squeeze(p)] {
			for _, w := range strings.Fields(p) { // addresses side by side, however the CV writes them
				if !have[squeeze(strings.Trim(w, ",;()<>"))] {
					return false
				}
			}
		}
	}
	return key(l) != "" && len(ps) <= 6
}

func isPlace(s string) bool {
	for _, p := range strings.Split(s, ",") {
		if len(strings.Fields(p)) > 3 || places.Of(p) == "" {
			return false
		}
	}
	return true
}

func squeeze(s string) string {
	return strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", "https://", "", "http://", "", "www.", "").Replace(strings.ToLower(s))
}

// linksIn: every link leads to an address that stands in the text, and holds nothing else: a
// title or a sentence could hide in there. A picture is never let through.
func linksIn(s, text string) bool {
	links := linkRe.FindAllStringSubmatch(s, -1)
	if strings.Count(s, "](") != len(links) || strings.Contains(s, "![") {
		return false
	}
	for _, m := range links {
		if at := strings.TrimPrefix(strings.TrimRight(m[2], "/"), "mailto:"); at == "" || strings.ContainsAny(m[2], " \t\"'<>") || !strings.ContainsAny(at, ".@") || plain(m[1]) == "" || !strings.Contains(text, at) {
			return false
		}
	}
	return true
}

// judge says what kind of sentence this is, or Unproven.
func (o *Own) judge(sentence string, x Around) Verdict {
	all := o.raw + "\n" + x.Contact
	if !first.MatchString(plain(sentence)) { // "my portfolio" never leads to the employer's page
		all += "\n" + x.Theirs
	}
	if !linksIn(sentence, all) {
		return Unproven
	}
	s := strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(plain(sentence))
	if farewell.MatchString(s) {
		return Form
	}
	if key(s) != "" && key(s) == key(x.Name) {
		return Form
	}
	if latin.MatchString(s) && lookers.MatchString(s) {
		return Unproven
	}
	if x.Blanks {
		s = blankRe.ReplaceAllString(s, " ")
	} else if blankRe.MatchString(s) {
		return Unproven
	}
	// Quotes have to be exact, and the words around one may not turn it into a claim. A quote in
	// the first person would speak for the applicant, whoever wrote it.
	var quotes []string
	for _, m := range quoteRe.FindAllStringSubmatchIndex(s, -1) {
		quotes = append(quotes, s[m[2]:m[3]])
		q := s[m[2]:m[3]]
		if !holds(x.Theirs, q) || mineRe.MatchString(q) {
			return Unproven
		}
		if lead := strings.TrimSpace(s[:m[0]]); lead != "" && strings.ContainsAny(lead[len(lead)-1:], ",;(-") || strings.HasSuffix(lead, "—") || strings.HasSuffix(lead, "–") {
			return Unproven // "I am interested in the role, "led a team of 20"."
		}
		before := tokens(s[:m[0]])
		if len(before) > 0 && words(`my our as with had have has am i of-my being`)[before[len(before)-1]] && first.MatchString(s) {
			return Unproven
		}
	}
	for _, u := range urlRe.FindAllString(s, -1) {
		if u = strings.TrimRight(u, ".,;)/"); !strings.Contains(all, u) {
			return Unproven
		}
	}
	bare := urlRe.ReplaceAllString(quoteRe.ReplaceAllString(s, " "+quoted+" "), " ")
	names := words(key(x.Company + " " + x.Place + " " + x.To))
	if greet.MatchString(s) && !first.MatchString(s) {
		if o.greeting(bare, x, names) {
			return Form
		}
		if len(tokens(s)) <= 9 {
			return Unproven
		}
	}
	bare = jobName(bare, x.Title)
	if len(tokens(bare)) == 0 { // an address alone; letters drawn as pictures are nothing
		if u := urlRe.FindString(s); u != "" && !strings.Contains(o.raw+"\n"+x.Contact, strings.TrimRight(u, ".,;)/")) {
			return Unproven // the employer's page alone would stand there like the applicant's own
		} else if u != "" || strings.TrimSpace(bare) == "" || !regexp.MustCompile(`[^\s\pP]`).MatchString(bare) {
			return Form
		}
		return Unproven
	}
	if strings.TrimSpace(strings.Trim(bare, " .!?,")) == quoted {
		return Unproven // alone, their words read like the applicant's
	}
	w := o.wisher(x)
	w.quotes = quotes
	if w.wish(bare, 0) {
		return Wish
	}
	if strings.HasSuffix(strings.TrimSpace(s), "?") {
		if w.question(bare) {
			return Wish
		}
		return Unproven
	}
	if !first.MatchString(bare) && w.employer(bare) {
		return Theirs
	}
	return Unproven
}

// wisher keeps the patterns for a job: a letter has many sentences.
func (o *Own) wisher(x Around) *wisher {
	x.Contact += "\n" + o.contact
	if o.wish == nil || o.wish.x != x {
		o.wish = newWisher(x)
	}
	return o.wish
}

var (
	greetWords = words(`sir madam mr ms mrs dr mx prof whom it may concern everyone all the and or at team hiring recruiting recruitment committee panel board office talent people hr manager recruiter there members of selection hiring chef captain principal equipo de
		damen und herren herr frau monsieur madame et señor señora sr sra equipo équipe signor signora senhor senhora heer mevrouw`)
	greetEnd = regexp.MustCompile(`^[^,:;.!?—–]*[,:.!]?$`)
)

// greeting: "Dear <company, team or person>," and not one word about who writes.
func (o *Own) greeting(s string, x Around, names map[string]bool) bool {
	s = regexp.MustCompile(`(?i)\b(mr|mrs|ms|dr|prof)\.`).ReplaceAllString(strings.TrimSpace(s), "$1")
	if !greetEnd.MatchString(strings.Replace(s, "Madame, Monsieur", "Madame Monsieur", 1)) {
		return false
	}
	ts := tokens(greet.ReplaceAllString(s, " "))
	for _, t := range ts {
		if notThem[t] {
			return false
		}
		if !names[strings.TrimSuffix(t, "'s")] && !greetWords[t] && !(isName(s, t) && len(ts) <= 3 && contactIn(x.Theirs, t) && !holds(x.Title, t)) {
			return false
		}
	}
	return true
}

var contactRe = regexp.MustCompile(`(?:(?i:contact|appl(?:y|ications?) to|questions to|write to|e-?mail|reach out to|reach|call|ask for|hiring manager|report(?:s|ing)? to|speak to))(?:\W+(?i:person|is|our|us|with|at|to|mr|mrs|ms|dr|manager|recruiter))*\W+((?:\p{Lu}[\pL'-]+[ ,]*){1,3})`)

// contactIn: the posting names this person as the one to write to.
func contactIn(text, name string) bool {
	for _, l := range unwrapped(text) {
		for _, s := range split(l) {
			for _, m := range contactRe.FindAllStringSubmatch(s, -1) {
				if holds(m[1], name) && !denies(tokens(s)) {
					return true
				}
			}
		}
	}
	return false
}

// "Dear colleagues" makes the applicant one of them.
var notThem = words(`from colleagues colleague clients client friends friend partners partner alumni customers customer teammates coworkers fellow again`)

func isName(s, tok string) bool {
	for _, w := range strings.Fields(s) {
		if strings.EqualFold(strings.Trim(w, ",.:"), tok) {
			return strings.ToUpper(w[:1]) == w[:1]
		}
	}
	return false
}

// Holds says whether a text has exactly these words in this order, whatever the punctuation.
func Holds(text, quote string) bool { return holds(text, quote) }

// holds says whether a text has exactly these words in this order.
func holds(text, quote string) bool {
	q := key(quote)
	return q != "" && strings.Contains(" "+key(text)+" ", " "+q+" ")
}

// near is the user's line a sentence is about, as a letter may say it: most of what the sentence
// says stands in that line, and in no other as much. "" when none is that close.
var weakness = regexp.MustCompile(`(?i)\b(?:expired|lapsed|unfinished|incomplete|not (?:completed|finished|yet)|never finished|(?:stopped|left|broken off) (?:after|in|before)|dropped out|withdr[ae]wn?|failed|career break|parental leave|maternity|paternity|sabbatical|unemployed|full-time care)\b`)

func (o *Own) near(sentence string) string {
	want := content(sentence)
	best, most, tie := "", 0.0, false
	for _, f := range o.facts {
		have := content(f.Line)
		both := 0
		for w := range want {
			if have[w] {
				both++
			}
		}
		if len(want) == 0 || len(have) == 0 || both < 2 || float64(both)/float64(len(want)) < 0.6 && (both < 3 || float64(both)/float64(len(have)) < 0.6) {
			continue
		}
		switch v := float64(both) / float64(len(want)+len(have)-both); {
		case v > most:
			best, most, tie = f.Say, v, false
		case v == most:
			tie = true
		}
	}
	if tie || weakness.MatchString(best) && !weakness.MatchString(sentence) { // nobody wants to open with an expired licence
		return ""
	}
	return strings.TrimRight(best, ".")
}

// near does the same for a sentence about the employer.
func (w *wisher) near(sentence string) string {
	want := content(sentence)
	for t := range content(w.x.Company + " " + w.x.Title) {
		delete(want, t)
	}
	best, most := "", 0.0
	for _, l := range w.theirs {
		if l.say == "" || denies(l.ts) || awayRe.MatchString(l.say) {
			continue
		}
		both := 0
		for t := range content(strings.Join(l.ts, " ")) {
			if want[t] {
				both++
			}
		}
		if v := float64(both) / float64(max(1, len(want))); both >= 3 && v >= 0.7 && v > most {
			best, most = l.say, v
		}
	}
	return best
}

// content are the words of a sentence that say what it is about.
func content(s string) map[string]bool {
	out := map[string]bool{}
	for w := range stems(s) {
		if !small[w] && !closed[w] && !dull[w] {
			out[w] = true
		}
	}
	return out
}

var wishing = regexp.MustCompile(`(?i)^(?:(?:so|and|but|also|now),? )?i(?:'d|’d| would| want| hope| wish| look| (?:am|'m|’m) (?:also |very |really |especially )?(?:keen|eager|applying|interested|excited|looking|drawn|happy|glad))\b`)

var dull = words(`have has had been being was were my skill include know knew strong great good years year experience also currently current previou previously before after there present day per`)

// Plain is a short letter for when an AI's holds too little that is proven: what the posting
// asks for in its own words, the user's lines, and a wish to talk. picks are the lines to use.
func (o *Own) Plain(x Around, asks []string, picks []Fact) string {
	var b strings.Builder
	b.WriteString("Dear " + firstOf(x.Company, "hiring") + " team,\n\nI am applying for the " + firstOf(x.Title, "open") + " role")
	if x.Company != "" {
		b.WriteString(" at " + x.Company)
	}
	b.WriteString(".")
	w, said := o.wisher(x), 0
	for _, a := range asks {
		if l := w.lines(a); l != "" && said < 2 {
			said++
			b.WriteString(" " + l)
		}
	}
	b.WriteString("\n\n")
	for _, f := range picks {
		b.WriteString(f.Say + ". ")
	}
	b.WriteString("\n\nI would be glad to talk about the role. Thank you for reading.\n\nKind regards,\n" + x.Name)
	out, _ := o.Text(b.String(), x)
	return out
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
