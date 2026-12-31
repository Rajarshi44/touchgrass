package inbox

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Kinds of employer reply.
const (
	KindInterview  = "interview"  // invited to talk, screen or interview
	KindAssessment = "assessment" // a test, coding challenge or take-home
	KindOffer      = "offer"
	KindRejection  = "rejection"
	KindDocuments  = "documents" // they need a paper or a detail before they go on
	KindReceived   = "received"  // the application arrived
	KindMessage    = "message"   // a person at the company wrote, about something else
	KindOther      = "other"
)

// Result is what a message says and which tracked company it is about.
type Result struct {
	Company    string    `json:"company,omitempty"` // as given in the companies list
	Kind       string    `json:"kind"`
	Confidence float64   `json:"confidence"` // 0..1
	Evidence   string    `json:"evidence,omitempty"`
	Automated  bool      `json:"automated,omitempty"` // sent by a no-reply system
	Subject    string    `json:"subject"`
	From       string    `json:"from"`
	Date       time.Time `json:"date"`
	MessageID  string    `json:"message_id,omitempty"`
}

// Classify returns the tracked company a message is about ("" if none) and its kind.
func Classify(m Message, companies []string) (company, kind string) {
	r := Detect(m, companies)
	return r.Company, r.Kind
}

// StatusFor suggests the tracker status a reply implies ("" for none).
// Applying it is the caller's decision; the user confirms.
func StatusFor(kind string) string {
	switch kind {
	case KindInterview, KindAssessment:
		return "interview"
	case KindOffer:
		return "offer"
	case KindRejection:
		return "rejected"
	case KindReceived:
		return "applied"
	}
	return ""
}

type phrase struct {
	text   string
	weight int
}

func phrases(weight int, list ...string) []phrase {
	out := make([]phrase, len(list))
	for i, s := range list {
		out[i] = phrase{s, weight}
	}
	return out
}

func join(lists ...[]phrase) []phrase {
	var out []phrase
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

var signals = map[string][]phrase{
	KindRejection: join(
		phrases(3, "regret to inform", "not to move forward", "not be moving forward", "won't be moving forward", "will not be moving forward",
			"not moving forward with your", "decided not to proceed", "not to proceed with your", "will not be proceeding", "won't be proceeding",
			"not be progressing", "won't be progressing", "not progressing your application", "not progress your application",
			"pursue other candidates", "move forward with other candidates", "moving forward with other candidates", "proceed with other candidates",
			"move ahead with other candidates", "other candidates whose", "more closely match", "more closely align", "position has been filled",
			"role has been filled", "no longer considering", "not been selected", "were not selected", "not selected for", "unable to offer you",
			"not able to offer you", "not be able to offer you", "not a fit at this time", "not the right fit", "not be taking your application",
			"have decided to go with another", "decided to move forward with another", "application was unsuccessful", "application has been unsuccessful",
			"not successful on this occasion", "will not be inviting you", "not shortlisted", "has been rejected", "status: rejected",
			"take your application further", "taking your application further", "with another applicant", "with another candidate", "with other applicants",
			"selected another candidate", "chosen another candidate", "selected other candidates", "gone with another", "not be considered further",
			"not be considering your application", "not continue with your", "not be continuing with your", "decided against moving"),
		phrases(2, "wish you the best in your job search", "wish you success in your search", "best of luck in your search", "best of luck with your job search",
			"wish you all the best in your search", "success in your future endeavors", "success in your future endeavours", "keep your resume on file",
			"keep your details on file", "keep your profile on file", "encourage you to apply for future"),
		phrases(1, "unfortunately", "after careful consideration", "other applicants", "highly competitive"),
	),
	KindInterview: join(
		phrases(3, "schedule an interview", "schedule a call", "schedule a time", "set up a call", "set up a time", "set up an interview",
			"invite you to interview", "invite you for an interview", "invite you to an interview", "invitation to interview", "interview invitation",
			"would like to interview", "like to invite you", "next round", "phone screen", "recruiter screen", "screening call", "technical interview",
			"onsite interview", "on-site interview", "virtual onsite", "your availability", "share your availability", "availability for",
			"calendly.com", "goodtime.io", "cal.com/", "hiring manager would like", "would love to speak", "would like to speak", "chat with you about",
			"move you forward", "moving you forward", "advance to the next", "selected for the next", "you have been shortlisted",
			"you've been shortlisted", "pleased to inform you that you have been shortlisted", "interview has been scheduled", "interview is scheduled",
			"interview confirmation", "zoom.us/j/", "meet.google.com/", "teams.microsoft.com/l/meetup"),
		phrases(2, "next steps in the process", "discuss the role", "speak with you", "get to know you", "introductory call", "intro call"),
		phrases(1, "interview"),
	),
	KindAssessment: join(
		phrases(4, "hackerrank.com", "codesignal.com", "codility.com", "hackerearth.com", "testgorilla", "mettl.com", "coderbyte", "karat.com",
			"byteboard", "hirevue", "imocha", "glider.ai", "testdome", "codeinterview.io"),
		phrases(3, "take-home", "take home assignment", "take-home assignment", "coding challenge", "coding assessment", "coding test", "online assessment",
			"technical assessment", "online test", "assessment link", "complete the assessment", "complete this assessment", "complete the following assessment",
			"skills assessment", "aptitude test", "technical test", "programming test", "case study assignment"),
		phrases(1, "assessment", "assignment"),
	),
	KindOffer: join(
		phrases(4, "pleased to offer you", "happy to offer you", "delighted to offer you", "excited to offer you", "thrilled to offer you",
			"extend an offer", "extend you an offer", "offer letter", "offer of employment", "formal offer", "verbal offer", "internship offer",
			"offer for the position", "offer for the role", "accept the offer", "accept this offer", "congratulations on your offer"),
		phrases(2, "employment agreement", "joining date", "date of joining", "compensation package", "your offer", "job offer"),
	),
	KindReceived: join(
		phrases(3, "thank you for applying", "thanks for applying", "thank you for your application", "thanks for your application",
			"received your application", "application has been received", "application received", "application was received",
			"application was sent to", "successfully submitted", "we have received", "application has been submitted",
			"we will review your application", "we'll review your application", "your application is under review"),
		phrases(1, "thank you for your interest in", "your application for", "under review"),
	),
}

var negators = []string{"not ", "n't ", "no longer ", "unable ", "won't ", "cannot "}

var quoteFix = strings.NewReplacer("’", "'", "‘", "'", "“", "\"", "”", "\"", " ", " ")

// score sums phrase weights for one kind. Positive phrases right after a
// negation ("not invite you to interview") do not count.
func score(text, kind string) (int, string) {
	total, best, bestW := 0, "", 0
	for _, p := range signals[kind] {
		if !said(text, p.text, kind) {
			continue
		}
		total += p.weight
		if p.weight > bestW {
			best, bestW = p.text, p.weight
		}
	}
	if n, words := scorePatterns(text, kind); n > 0 {
		total += n
		if best == "" || bestW < 3 {
			best = words
		}
	}
	return total, best
}

// maybeRe is the start of a sentence about what could happen later: "if your profile is a match,
// someone will schedule a call". "If you are interested, pick a time" is an invitation.
var maybeRe = regexp.MustCompile(`\b(?:if|should|once|when|in case) (?:your|we|all|there|things|everything|selected|successful|shortlisted|chosen|you(?:'re| are| were)? (?:be )?(?:selected|shortlisted|successful|chosen|pass|make it|get through|move|advance|a (?:good |strong )?(?:fit|match)))\b|\b(?:may|might) be (?:asked|invited|required)\b|\b(?:successful|shortlisted|selected) (?:candidates|applicants)\b`)

// said says whether a phrase stands somewhere in the text as a fact: not denied, and not as
// something that may happen later.
func said(text, phrase, kind string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], phrase)
		if i < 0 {
			return false
		}
		i += from
		from = i + len(phrase)
		if kind == KindRejection {
			if conditional.MatchString(text[lastStop(text[:i]):i]) {
				continue
			}
			if !strings.HasSuffix(phrase, "your application further") || negated(text, i) { // "we would like to take your application further"
				return true
			}
			continue
		}
		if negated(text, i) {
			continue
		}
		start := strings.LastIndexAny(text[:i], ".!?") + 1
		if kind != KindReceived && maybeRe.MatchString(text[start:i]) {
			continue
		}
		return true
	}
}

func negated(text string, i int) bool {
	start := max(0, i-24)
	before := text[start:i]
	for _, n := range negators {
		if strings.Contains(before, n) {
			return true
		}
	}
	return false
}

// alerts are job-board notifications and newsletters, not replies.
var alertSubjectRe = regexp.MustCompile(`(?i)job alert|jobs for you|new jobs|recommended jobs|jobs matching|jobs you may|is hiring|are hiring|hiring now|people are looking|digest|newsletter|webinar|weekly roundup|top picks|new opportunities|similar jobs|apply now|salary insights`)

// Detect classifies a message against tracked company names.
func Detect(m Message, companies []string) Result {
	r := Result{Kind: KindOther, Subject: m.Subject, From: m.From, Date: m.Date, MessageID: m.MessageID}
	r.Automated = strings.Contains(m.From, "noreply") || strings.Contains(m.From, "no-reply") || strings.Contains(m.From, "donotreply") ||
		strings.Contains(m.From, "do-not-reply") || strings.HasPrefix(m.From, "notifications@")
	raw := quoteFix.Replace(m.Subject + "\n" + m.Text)
	text := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	r.Company = matchCompany(m, companies)
	if alertSubjectRe.MatchString(m.Subject) && !strings.Contains(strings.ToLower(m.Subject), "your application") {
		return r
	}
	s := map[string]int{}
	ev := map[string]string{}
	for _, k := range []string{KindOffer, KindRejection, KindInterview, KindAssessment, KindDocuments, KindReceived} {
		s[k], ev[k] = score(text, k)
	}
	switch {
	case s[KindOffer] >= 4 && s[KindRejection] < 3:
		r.Kind = KindOffer
	case s[KindRejection] >= 3:
		r.Kind = KindRejection
	case s[KindAssessment] >= 3 && s[KindAssessment] >= s[KindInterview]:
		r.Kind = KindAssessment
	case s[KindInterview] >= 3:
		r.Kind = KindInterview
	case s[KindAssessment] >= 3:
		r.Kind = KindAssessment
	case s[KindDocuments] >= 3:
		r.Kind = KindDocuments
	case s[KindReceived] >= 3:
		r.Kind = KindReceived
	}
	if r.Kind != KindOther {
		top := s[r.Kind]
		r.Confidence = min(1, float64(top)/6)
		if r.Company == "" {
			r.Confidence /= 2
		}
		r.Evidence = snippet(raw, ev[r.Kind])
	}
	return r
}

func snippet(raw, phrase string) string {
	flat := strings.Join(strings.Fields(raw), " ")
	i := strings.Index(strings.ToLower(flat), phrase)
	if i < 0 || phrase == "" {
		return ""
	}
	start, end := max(0, i-70), min(len(flat), i+len(phrase)+70)
	for start > 0 && !strings.HasPrefix(flat[start:], " ") {
		start--
	}
	for end < len(flat) && flat[end] != ' ' {
		end++
	}
	s := strings.TrimSpace(flat[start:end])
	if start > 0 {
		s = "…" + s
	}
	if end < len(flat) {
		s += "…"
	}
	return s
}

// fromAPerson says whether a message no rule recognised is still worth showing: written by
// somebody at the company's own domain, not by a machine or to a mailing list.
func fromAPerson(m Message, r Result) bool {
	return !r.Automated && !m.AutoReply && len(m.Failed) == 0 && !alertSubjectRe.MatchString(m.Subject) && !unsubscribe.MatchString(m.Text) &&
		sendingLabel(m.FromDomain) != "" && matchCompany(Message{FromDomain: m.FromDomain}, []string{r.Company}) != ""
}

var unsubscribe = regexp.MustCompile(`(?i)unsubscribe|manage (?:your )?(?:email )?preferences|view (?:this email )?in (?:your )?browser`)

// Snippet is the start of a message, on one line.
func Snippet(text string, n int) string {
	s := []rune(strings.Join(strings.Fields(text), " "))
	if len(s) <= n {
		return string(s)
	}
	cut := string(s[:n])
	if i := strings.LastIndexByte(cut, ' '); i > n/2 {
		cut = cut[:i]
	}
	return cut + "…"
}

// atsDomains send mail on behalf of employers; the company is then in the name or subject.
var atsDomains = []string{"greenhouse.io", "greenhouse-mail.io", "lever.co", "ashbyhq.com", "myworkday.com", "workday.com", "smartrecruiters.com",
	"workablemail.com", "workable.com", "icims.com", "successfactors.com", "successfactors.eu", "taleo.net", "jobvite.com", "bamboohr.com",
	"recruitee.com", "breezy.hr", "teamtailor.com", "teamtailor-mail.com", "personio.de", "personio.com", "rippling.com", "oraclecloud.com",
	"ultipro.com", "ukg.com", "pinpointhq.com", "jazzhr.com", "traffit.com", "dvinci-hr.com", "hirehive.com", "easycruit.com", "homerun.co", "trakstar.com", "varbi.com",
	"pageuppeople.com", "zohorecruit.com", "comeet.com", "paylocity.com", "greetinghr.com", "talentio.com", "softgarden.io",
	"join.com", "freshteam.com", "welcomekit.co", "catsone.com", "kula.ai", "hrmos.co", "herp.careers", "applytojob.com", "linkedin.com", "indeed.com", "internshala.com", "naukri.com",
	"wellfound.com", "angel.co", "instahyre.com", "cutshort.io", "unstop.com", "hirist.tech", "hirist.com", "foundit.in", "glassdoor.com",
	"hackerrank.com", "codesignal.com", "hackerearth.com", "gmail.com", "outlook.com", "yahoo.com", "hotmail.com", "sendgrid.net", "mailgun.org"}

var companySuffixes = map[string]bool{"inc": true, "llc": true, "ltd": true, "limited": true, "pvt": true, "private": true, "corp": true,
	"corporation": true, "co": true, "company": true, "technologies": true, "technology": true, "labs": true, "group": true, "gmbh": true,
	"plc": true, "sa": true, "ag": true, "bv": true, "the": true, "holdings": true}

func normCompany(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(words) > 2 { // "Tamber & Rook" and "Tamber and Rook" are one name
		words = slices.DeleteFunc(words, func(w string) bool { return w == "and" || w == "und" || w == "et" })
	}
	for len(words) > 1 && companySuffixes[words[len(words)-1]] {
		words = words[:len(words)-1]
	}
	for len(words) > 1 && companySuffixes[words[0]] {
		words = words[1:]
	}
	return words
}

func sendingLabel(domain string) string {
	domain = strings.ToLower(domain)
	for _, a := range atsDomains {
		if domain == a || strings.HasSuffix(domain, "."+a) {
			return ""
		}
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return ""
	}
	// skip country second-level parts: acme.co.in, acme.com.au
	i := len(labels) - 2
	if i > 0 && (labels[i] == "co" || labels[i] == "com" || labels[i] == "ac" || labels[i] == "org" || labels[i] == "net") && len(labels[len(labels)-1]) == 2 {
		i--
	}
	return labels[i]
}

func containsWords(hay []string, needle []string) int {
	if len(needle) == 0 {
		return 0
	}
	n := 0
	for i := 0; i+len(needle) <= len(hay); i++ {
		ok := true
		for k := range needle {
			if hay[i+k] != needle[k] {
				ok = false
				break
			}
		}
		if ok {
			n++
		}
	}
	return n
}

// teamWords may follow a company's name without making it another company.
var teamWords = map[string]bool{"recruiting": true, "recruitment": true, "talent": true, "team": true, "careers": true, "career": true, "hiring": true,
	"jobs": true, "hr": true, "people": true, "human": true, "via": true, "at": true, "from": true, "no": true, "noreply": true, "acquisition": true, "university": true, "campus": true, "staffing": true, "candidate": true, "application": true, "applications": true, "support": true}

// longerName returns the company's words with the one that follows them in a sender's name, when
// that word makes it a different name; else nil.
func longerName(name, words []string) []string {
	for i := 0; i+len(words) < len(name); i++ {
		if containsWords(name[i:i+len(words)], words) == 0 {
			continue
		}
		if next := name[i+len(words)]; !teamWords[next] && !companySuffixes[next] {
			return append(append([]string(nil), words...), next)
		}
	}
	return nil
}

func squash(s string) string {
	return strings.NewReplacer("-", "", "_", "", ".", "", "+", "", " ", "").Replace(strings.ToLower(s))
}

// ownDomain says whether a domain is the company's: elbtal-forschung.de belongs to Elbtal
// Klinikforschung and wicklowresearch.ie to Wicklow Research Partners, but harbordental.com
// is not Harbor Health's.
func ownDomain(label string, words []string, compact, full string) bool {
	l := squash(label)
	if l == compact || l == full {
		return true
	}
	if len(words) < 2 || len(words[0]) < 4 || !strings.HasPrefix(l, words[0]) {
		return false
	}
	rest := strings.TrimPrefix(l, words[0])
	if rest == "" || len(rest) >= 3 && strings.HasPrefix(full, l) {
		return true
	}
	for _, w := range words[1:] {
		for _, r := range []string{rest, strings.TrimPrefix(rest, "and")} {
			if len(r) >= 4 && (strings.HasSuffix(w, r) || strings.HasPrefix(w, r)) {
				return true
			}
		}
	}
	return false
}

// matchCompany finds the tracked company a message is about.
func matchCompany(m Message, companies []string) string {
	label := sendingLabel(m.FromDomain)
	viaATS := label == "" && m.FromDomain != ""
	name := normCompany(m.FromName)
	subject := normCompany(m.Subject)
	body := normCompany(m.Text)
	best, bestScore, bestLen := "", 0, 0
	for _, c := range companies {
		words := normCompany(c)
		if len(words) == 0 {
			continue
		}
		compact := strings.Join(words, "")
		// the domain usually keeps the suffix normCompany drops: "Northwind Labs" sends from northwindlabs.com
		full := strings.Join(strings.FieldsFunc(strings.ToLower(c), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), "")
		sc := 0
		if label != "" && len(compact) >= 2 && ownDomain(label, words, compact, full) {
			sc += 10
		}
		// "Harbor Health Dental Clinic", from its own domain, is not Harbor Health.
		var longer []string
		if sc == 0 && label != "" && !strings.HasPrefix(label, compact) {
			longer = longerName(name, words)
		}
		if longer == nil && containsWords(name, words) > 0 {
			sc += 6
		}
		if containsWords(subject, words) > containsWords(subject, longer) {
			sc += 5
		}
		bodyHits := min(containsWords(body, words)-containsWords(body, longer), 3)
		sc += 2 * bodyHits
		if viaATS && bodyHits > 0 {
			sc += 2
		}
		if who, _, _ := strings.Cut(m.From, "@"); len(compact) > 6 && sc < 10 && strings.Contains(squash(who), compact) { // acme@myworkday.com
			sc += 8
		}
		if len(compact) < 3 && sc < 10 { // two-letter names only count from the sending domain
			continue
		}
		if sc >= 4 && (sc > bestScore || sc == bestScore && len(compact) > bestLen) {
			best, bestScore, bestLen = c, sc, len(compact)
		}
	}
	return best
}

// Scan classifies messages and keeps the replies worth acting on: a known
// kind about a tracked company, newest first. Of the messages that change nothing it keeps one
// per company; invitations, tests, offers and rejections are all kept, because a newer one that
// was matched wrongly must not hide the real one.
func Scan(msgs []Message, companies []string) []Result {
	var out []Result
	seen := map[string]bool{}
	sorted := append([]Message(nil), msgs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date.After(sorted[j].Date) })
	for _, m := range sorted {
		r := Detect(m, companies)
		if r.Company == "" || r.Kind == KindOther && !fromAPerson(m, r) {
			continue
		}
		if r.Kind == KindOther { // no verdict to give, but somebody there wrote
			r.Kind, r.Evidence = KindMessage, Snippet(m.Text, 220)
		}
		key := strings.ToLower(r.Company) + "|" + r.Kind
		if r.Kind != KindReceived && r.Kind != KindMessage {
			key += "|" + strings.ToLower(m.FromDomain+"|"+strings.Join(normCompany(m.Subject), " "))
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
	}
	return out
}
