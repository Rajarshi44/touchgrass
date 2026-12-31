package reach

import (
	"fmt"
	"hash/fnv"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Person is somebody at the company who could be written to.
type Person struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Role      string   `json:"role,omitempty"`
	About     string   `json:"about,omitempty"` // what they say about themselves, or what the user pasted
	Email     string   `json:"email,omitempty"`
	EmailFrom string   `json:"email_from,omitempty"` // the page that shows the address
	LinkedIn  string   `json:"linkedin,omitempty"`
	GitHub    string   `json:"github,omitempty"`
	X         string   `json:"x,omitempty"`
	Site      string   `json:"site,omitempty"`
	From      []string `json:"from,omitempty"`     // pages that name them
	Posts     []string `json:"posts,omitempty"`    // titles of company posts they wrote
	Known     bool     `json:"known,omitempty"`    // in the user's own connections
	Added     bool     `json:"added,omitempty"`    // typed in by the user
	Hiring    bool     `json:"hiring,omitempty"`   // wrote the post this job comes from
	Close     bool     `json:"close,omitempty"`    // wrote something close to this job
	Searched  bool     `json:"searched,omitempty"` // named by a web search, not by the company
	Place     string   `json:"place,omitempty"`
	Near      int      `json:"near,omitempty"`    // 2: the job's city, 1: its country
	Shared    string   `json:"shared,omitempty"`  // the user's school, when they went there too
	Since     string   `json:"since,omitempty"`   // month they joined the company
	Months    int      `json:"months,omitempty"`  // how long that is
	Contact   string   `json:"contact,omitempty"` // what their profile says about writing to them, as it stands
	Form      string   `json:"form,omitempty"`    // the contact page of their own site
	Offer     *Offer   `json:"offer,omitempty"`   // their public post offering referrals, or hiring
	Looked    bool     `json:"looked,omitempty"`  // a way to write to them has been looked for
	Why       string   `json:"why,omitempty"`
	tier      int
	rank      int
}

// Inbox is a shared address such as careers@.
type Inbox struct {
	Email string `json:"email"`
	From  string `json:"from"`
}

func personID(name string) string {
	if s := textutil.Slug(name); len(s) > 2 || name == "" {
		return s
	}
	h := fnv.New32a() // a name without Latin letters
	h.Write([]byte(name))
	return fmt.Sprintf("p-%08x", h.Sum32())
}

// addLink files a profile link under the right field. own is the company's domain.
func (x *Person) addLink(raw, own string) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	seg := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	switch {
	case host == "linkedin.com" || strings.HasSuffix(host, ".linkedin.com"):
		if len(seg) >= 2 && seg[0] == "in" && x.LinkedIn == "" {
			x.LinkedIn = "https://www.linkedin.com/in/" + seg[1]
		}
	case host == "github.com":
		if len(seg) == 1 && x.GitHub == "" {
			x.GitHub = "https://github.com/" + seg[0]
		}
	case host == "x.com" || host == "twitter.com":
		if len(seg) == 1 && x.X == "" {
			x.X = "https://x.com/" + seg[0]
		}
	case banned(host) || domainOf(host) == own || notASite[domainOf(host)]:
	default:
		if x.Site == "" {
			x.Site = u.String()
		}
	}
}

// Link files a link the user typed. False means it is neither a profile nor a personal site.
func (x *Person) Link(raw string) bool {
	before := *x
	x.addLink(raw, "")
	return x.LinkedIn != before.LinkedIn || x.GitHub != before.GitHub || x.X != before.X || x.Site != before.Site
}

var notASite = map[string]bool{"google.com": true, "youtube.com": true, "youtu.be": true, "calendly.com": true, "cal.com": true, "bsky.app": true, "gravatar.com": true,
	"wikipedia.org": true, "schema.org": true, "apple.com": true, "spotify.com": true, "producthunt.com": true, "ycombinator.com": true, "discord.gg": true, "discord.com": true, "t.me": true}

// cards finds the people a page lists: a profile link with a name beside it, and on team pages
// a name followed by a job title.
func cards(p parsed, company, own string) []Person {
	var out []Person
	for _, l := range p.links {
		if !strings.Contains(l.url, "linkedin.com/in/") {
			continue
		}
		var found *Person
		for n, up := l.node, 0; n != nil && up < 7 && found == nil; n, up = n.Parent, up+1 {
			if n.Type != html.ElementNode || profileLinks(n) > 1 {
				break
			}
			lines := strings.Split(textOf(n), "\n")
			for i, line := range lines {
				if name, role, ok := nameAndRole(line, following(lines, i), company); ok {
					found = &Person{Name: name, Role: role}
					found.addNodeLinks(n, p.url, own)
					break
				}
			}
		}
		if found == nil { // the link itself may say whose it is: "Jo Lee on LinkedIn"
			t := oneLine(linkedinWords.ReplaceAllString(l.text, " "))
			if looksLikeName(t) {
				found = &Person{Name: t}
				found.addLink(l.url, own)
			}
		}
		if found != nil {
			out = append(out, *found)
		}
	}
	if teamPage.MatchString(p.url) || teamPage.MatchString(p.title) {
		lines := strings.Split(p.text, "\n")
		for i, line := range lines {
			if name, role, ok := nameAndRole(line, following(lines, i), company); ok && roleRe.MatchString(role) {
				out = append(out, Person{Name: name, Role: role})
			}
		}
	}
	for i := range out {
		out[i].From = []string{p.url}
	}
	return out
}

var (
	linkedinWords = regexp.MustCompile(`(?i)linked\s?in|profile|'s|’s|\bon\b|\bof\b|view|visit|[():|-]`)
	teamPage      = regexp.MustCompile(`(?i)\b(team|about|about-us|people|leadership|founders|company|who-we-are|our-story|management)\b`)
	outsider      = regexp.MustCompile(`(?i)\b(investors?|advis[oe]rs?|board member|angel|venture|capital|general partner|customer)\b`)
	atOther       = regexp.MustCompile(`(?i)(?:\bat\b|@|,)\s+(.+)$`)
)

// quoted finds people named in running text: "said Jo Lee, CTO of Acme" or "our CTO, Jo Lee".
// The company must be named beside them, or they may work anywhere.
func quoted(p parsed, company string) []Person {
	var out []Person
	for _, m := range quoteRe.FindAllStringSubmatch(p.text, 60) {
		role, of := oneLine(m[2]), ""
		for _, i := range ofRe.FindAllStringIndex(role, -1) {
			if rest := strings.TrimLeft(role[i[0]:], ", "); sameCompany(ofWord.ReplaceAllString(rest, ""), company) {
				role, of = role[:i[0]], company
				break
			}
		}
		if looksLikeName(m[1]) && roleRe.MatchString(role) && !outsider.MatchString(role) && len(strings.Fields(role)) < 9 && of != "" {
			out = append(out, Person{Name: m[1], Role: role, From: []string{p.url}})
		}
	}
	for _, m := range ourRe.FindAllStringSubmatch(p.text, 20) {
		if looksLikeName(m[2]) {
			out = append(out, Person{Name: m[2], Role: oneLine(m[1]), From: []string{p.url}})
		}
	}
	return out
}

const nameWords = `\p{Lu}[\p{L}'’-]+(?: \p{Lu}[\p{L}'’.-]*){1,2}`

var (
	quoteRe = regexp.MustCompile(`(` + nameWords + `), (?:the |our )?([^,.;\n]{2,70}(?:, [^,.;\n]{2,40})?)`)
	ofRe    = regexp.MustCompile(`(?i)(?:,| of| at) `)
	ofWord  = regexp.MustCompile(`(?i)^(?:of|at) (?:the )?`)
	ourRe   = regexp.MustCompile(`(?i:\bour )((?i:co-?founder|founder|ceo|cto|coo|cpo|head of [a-z ]{3,25}|vp of [a-z ]{3,25})),? (` + nameWords + `)`)
)

func following(lines []string, i int) []string {
	var out []string
	for _, l := range lines[i+1:] {
		if l = strings.TrimSpace(l); l != "" {
			if out = append(out, l); len(out) == 2 {
				break
			}
		}
	}
	return out
}

// nameAndRole reads "Jo Lee" with the job title after it, or "Jo Lee, CTO" on one line.
func nameAndRole(line string, next []string, company string) (name, role string, ok bool) {
	line = strings.TrimSpace(strings.Trim(line, "#*•- "))
	if !looksLikeName(line) {
		for _, sep := range []string{", ", " – ", " — ", " - ", " | ", ": "} {
			a, b, cut := strings.Cut(line, sep)
			if cut && len(b) < 80 && looksLikeName(a) && roleRe.MatchString(b) {
				return keepRole(a, b, company)
			}
		}
		return "", "", false
	}
	for _, n := range next {
		if len(n) <= 80 && !looksLikeName(n) && roleRe.MatchString(n) {
			return keepRole(line, n, company)
		}
	}
	return line, "", true
}

// keepRole drops people the page quotes from elsewhere: customers, investors, advisers.
func keepRole(name, role, company string) (string, string, bool) {
	role = oneLine(role)
	if outsider.MatchString(role) || strings.HasSuffix(role, ".") || len(strings.Fields(role)) > 9 {
		return "", "", false
	}
	if m := atOther.FindStringSubmatch(role); m != nil && !sameCompany(m[1], company) && !roleRe.MatchString(m[1]) {
		return "", "", false
	}
	if i := strings.LastIndexAny(role, ",@"); i > 0 && sameCompany(role[i+1:], company) {
		role = strings.TrimSpace(role[:i])
	} else if i := strings.LastIndex(role, " at "); i > 0 && sameCompany(role[i+4:], company) {
		role = role[:i]
	}
	return name, role, true
}

func profileLinks(n *html.Node) int {
	seen := map[string]bool{}
	walk(n, func(x *html.Node) bool {
		if h := attr(x, "href"); x.Type == html.ElementNode && x.Data == "a" && strings.Contains(h, "linkedin.com/in/") {
			seen[strings.TrimRight(h, "/")] = true
		}
		return true
	})
	return len(seen)
}

func (x *Person) addNodeLinks(n *html.Node, page, own string) {
	base, _ := url.Parse(page)
	walk(n, func(c *html.Node) bool {
		if c.Type != html.ElementNode || c.Data != "a" {
			return true
		}
		u := absolute(base, attr(c, "href"))
		if e := mailto(u); e != "" {
			if x.Email == "" && !sharedInbox.MatchString(e) {
				x.Email, x.EmailFrom = e, page
			}
			return true
		}
		x.addLink(u, own)
		return true
	})
}

// ---------- addresses ----------

var (
	emailRe     = regexp.MustCompile(`[A-Za-z0-9][A-Za-z0-9._%+-]*@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)
	sharedInbox = regexp.MustCompile(`(?i)^(jobs?|careers?|hiring|recruit\w*|recruiting|talent|hr|people|join|joinus|work|internships?|hello|hi|hey|contact|contactus|info|team|founders?|office)@`)
	notForThis  = regexp.MustCompile(`(?i)^[^@]*(accom|accessib|assist|privacy|legal|security|abuse|support|help|press|media|sales|billing|dpo|gdpr|fraud|noreply|no-reply|donotreply|unsubscribe|partner|example|your|name|email|user)[^@]*@|@(example|test|domain|email|company|sentry|wixpress)\.|\.(png|jpe?g|svg|gif|webp)$`)
)

// IsEmail says whether s is one email address.
func IsEmail(s string) bool { return emailRe.FindString(s) == s && s != "" }

func mailto(u string) string {
	if !strings.HasPrefix(strings.ToLower(u), "mailto:") {
		return ""
	}
	addr, _, _ := strings.Cut(u[7:], "?")
	if s, err := url.PathUnescape(addr); err == nil {
		addr = s
	}
	return strings.ToLower(emailRe.FindString(addr))
}

type address struct{ email, from string }

func addresses(p parsed) []address {
	var out []address
	for _, l := range p.links {
		if e := mailto(l.url); e != "" && !notForThis.MatchString(e) {
			out = append(out, address{e, p.url})
		}
	}
	for _, e := range emailRe.FindAllString(p.text, 40) {
		if e = strings.ToLower(strings.TrimRight(e, ".")); !notForThis.MatchString(e) {
			out = append(out, address{e, p.url})
		}
	}
	return out
}

// localParts are the usual ways to build an address from a name.
var localParts = []struct {
	name string
	of   func(first, last string) string
}{
	{"first", func(f, l string) string { return f }},
	{"first.last", func(f, l string) string { return f + "." + l }},
	{"firstlast", func(f, l string) string { return f + l }},
	{"flast", func(f, l string) string { return f[:1] + l }},
	{"first.l", func(f, l string) string { return f + "." + l[:1] }},
	{"firstl", func(f, l string) string { return f + l[:1] }},
	{"f.last", func(f, l string) string { return f[:1] + "." + l }},
	{"first_last", func(f, l string) string { return f + "_" + l }},
	{"last", func(f, l string) string { return l }},
}

var plainWord = regexp.MustCompile(`^[a-z]{2,}$`)

func firstLast(name string) (string, string, bool) {
	w := strings.Fields(strings.ToLower(strings.NewReplacer("-", "", "'", "", "’", "", ".", "").Replace(name)))
	if len(w) < 2 || !plainWord.MatchString(w[0]) || !plainWord.MatchString(w[len(w)-1]) {
		return "", "", false
	}
	return w[0], w[len(w)-1], true
}

// patternOf says how an address was built from a name, or "".
func patternOf(email, name string) string {
	local, _, _ := strings.Cut(strings.ToLower(email), "@")
	f, l, ok := firstLast(name)
	if !ok {
		return ""
	}
	for _, p := range localParts {
		if p.of(f, l) == local {
			return p.name
		}
	}
	return ""
}

// NamedAfter says whether an address at the company was built from this person's name.
func NamedAfter(email, name, domain string) bool {
	_, host, _ := strings.Cut(email, "@")
	return OnDomain(host, domain) && patternOf(email, name) != ""
}

// OnDomain says whether a mail host belongs to a company's domain.
func OnDomain(host, domain string) bool { return domain != "" && domainOf(host) == domain }

// SamePerson compares two ways of writing a name: "Mei Tanaka", "Tanaka, Mei (HR)", "MEI TANAKA".
func SamePerson(a, b string) bool {
	x, y := nameParts(a), nameParts(b)
	if len(x) < 2 || len(y) < 2 {
		return personID(a) != "" && personID(a) == personID(b)
	}
	return Mentions(a, b) || Mentions(b, a)
}

// Mentions says whether every part of a name is in the text.
func Mentions(text, name string) bool {
	in := map[string]bool{}
	for _, w := range nameParts(text) {
		in[w] = true
	}
	parts := nameParts(name)
	for _, w := range parts {
		if !in[w] {
			return false
		}
	}
	return len(parts) > 1 || len(parts) == 1 && len([]rune(parts[0])) >= 3 && parts[0][0] > 127
}

func nameParts(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) })
}

// giveAddresses hands each address to the one person it names; shared ones become inboxes.
// Nobody gets an address made up from how the company builds them: it is published or it is not there.
func (r *Research) giveAddresses(found []address, fromPosting map[string]bool) {
	seen := map[string]bool{}
	for _, a := range found {
		if seen[a.email] {
			continue
		}
		seen[a.email] = true
		_, host, _ := strings.Cut(a.email, "@")
		ours := domainOf(host) == r.Domain
		who := -1
		for i := range r.People {
			if strings.EqualFold(r.People[i].Email, a.email) {
				who = -2
				break
			}
			if ours && patternOf(a.email, r.People[i].Name) != "" {
				if who >= 0 { // two people could own it
					who = -2
					break
				}
				who = i
			}
		}
		switch {
		case who >= 0 && r.People[who].Email == "":
			r.People[who].Email, r.People[who].EmailFrom = a.email, a.from
		case who == -1 && (ours && sharedInbox.MatchString(a.email) || fromPosting[a.email]):
			r.Inboxes = append(r.Inboxes, Inbox{a.email, a.from})
		}
	}
}

// ---------- who first ----------

var (
	founderRe = regexp.MustCompile(`(?i)\b(co-?founder|founder|ceo|chief executive|cto|chief technology|president)\b`)
	hirerRe   = regexp.MustCompile(`(?i)\b(recruit\w*|talent|people (ops|operations|partner)|human resources?|hr)\b`)
	leaderRe  = regexp.MustCompile(`(?i)\b(head of|vp|vice president|director|manager|lead)\b`)
	fields    = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(engineer\w*|developer|software|swe|sde|backend|frontend|full.?stack|devops|sre|infrastructure|platform|cto|architect|technology|technical)\b`),
		regexp.MustCompile(`(?i)\b(data|machine learning|ml|ai|research\w*|scientist|analy\w+)\b`),
		regexp.MustCompile(`(?i)\b(design\w*|ux|ui|creative)\b`),
		regexp.MustCompile(`(?i)\b(product)\b`),
		regexp.MustCompile(`(?i)\b(marketing|growth|content|brand|communications?|community)\b`),
		regexp.MustCompile(`(?i)\b(sales|account|customer|success|support|business development)\b`),
		regexp.MustCompile(`(?i)\b(finance|accounting|legal|counsel|operations|people|hr)\b`),
	}
)

var fieldNames = []string{"engineering", "data", "design", "product", "marketing", "sales", "operations"}

// Field names the kind of work a job title is, or "".
func Field(title string) string {
	for i, f := range fields {
		if f.MatchString(title) {
			return fieldNames[i]
		}
	}
	return ""
}

func runsIt(role string) bool {
	return founderRe.MatchString(viceRe.ReplaceAllString(role, ""))
}

var viceRe = regexp.MustCompile(`(?i)vice[- ]president`)

func sameField(role, title string) bool {
	for _, f := range fields {
		if f.MatchString(role) && f.MatchString(title) {
			return true
		}
	}
	return false
}

// Order sorts people by who is most worth writing to about a job, and says why.
// First whoever the user knows and whoever offers help in public, then those with three to five
// years there, the people who hire and whoever wrote about this kind of work, then the rest.
func Order(people []Person, title string, referral bool) []Person {
	out := append([]Person(nil), people...)
	big := len(out) > 10 // the chief executive of a large company is rarely the one to ask
	for i := range out {
		x := &out[i]
		x.rank, x.tier, x.Months = 0, 3, x.monthsAt(time.Now())
		var why []string
		say := func(points int, s string) {
			x.rank += points
			if s != "" {
				why = append(why, s)
			}
		}
		if x.Known {
			say(20, "You are connected on LinkedIn")
		}
		if x.Added {
			say(12, "You added them")
		}
		if x.Shared != "" {
			say(4, "You both went to "+x.Shared)
		}
		if x.Hiring && referral { // write to them directly instead
			say(1, "Wrote this hiring post")
		} else if x.Hiring {
			say(8, "Wrote this hiring post")
		}
		field := sameField(x.Role, title)
		if hirerRe.MatchString(x.Role) || midCareer(x.Months) && (field || Field(title) == "") || x.Close {
			x.tier = 2
		}
		if x.Offer != nil {
			x.tier = 1
			if x.Offer.Refers {
				say(9, "Offers referrals in a public post")
			} else {
				say(5, "Posted that they are hiring")
			}
		}
		if x.Hiring && !referral {
			x.tier = 1
		}
		if x.Known || x.Added || x.Shared != "" && x.tier == 2 {
			x.tier = 0
		}
		if midCareer(x.Months) {
			say(3, "")
		}
		switch {
		case hirerRe.MatchString(x.Role):
			if referral {
				say(-2, "Hires here")
			} else {
				say(5, "Hires here")
			}
		case field && leaderRe.MatchString(x.Role):
			say(6, "Leads the kind of work this job is")
		case field && !runsIt(x.Role):
			if referral {
				say(6, "Does similar work")
			} else {
				say(3, "Does similar work")
			}
		case runsIt(x.Role):
			if referral || big {
				say(1, "Runs the company")
			} else {
				say(5, "Runs the company")
			}
		}
		if n := len(x.Posts); n > 0 {
			say(4, "Wrote “"+clip(x.Posts[0], 70)+"”")
		}
		if x.Close {
			say(3, "")
		}
		if x.Site != "" {
			say(2, "")
		}
		if x.GitHub != "" {
			say(1, "")
		}
		if x.Email != "" {
			say(3, "")
		} else if x.LinkedIn != "" {
			say(1, "")
		}
		if x.Role != "" {
			say(1, "")
		}
		say(2*x.Near, "")
		x.Why = strings.Join(why, ". ")
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].tier != out[j].tier {
			return out[i].tier < out[j].tier
		}
		return out[i].rank > out[j].rank
	})
	return mix(out)
}

// mix lets those who hire and those who do the work take turns, so that the first few names
// always hold some of both.
func mix(xs []Person) []Person {
	from := 0
	for from < len(xs) && xs[from].tier < 2 {
		from++
	}
	to := from
	var hire, work []Person
	for ; to < len(xs) && xs[to].tier == 2; to++ {
		if hirerRe.MatchString(xs[to].Role) {
			hire = append(hire, xs[to])
		} else {
			work = append(work, xs[to])
		}
	}
	if len(hire) == 0 || len(work) == 0 {
		return xs
	}
	turn := hire[0].rank >= work[0].rank
	for i := from; i < to; i++ {
		if len(work) == 0 || turn && len(hire) > 0 {
			xs[i], hire = hire[0], hire[1:]
		} else {
			xs[i], work = work[0], work[1:]
		}
		turn = !turn
	}
	return xs
}

// Put replaces what is known about one person, or adds them.
func (r *Research) Put(x Person) {
	for i := range r.People {
		if r.People[i].ID == x.ID {
			r.People[i] = x
			return
		}
	}
	r.People = append(r.People, x)
}

var labelled = regexp.MustCompile(`(?im)^\s*(?:https?://)?([a-z0-9-]+(?:\.[a-z0-9-]+)+(?:/\S*)?)\s*(?:\((?:portfolio|personal|blog|website|company|other|rss feed)[^)]*\))?\s*$`)

// Paste takes an address and links out of what the user copied from somebody's profile, such
// as the "Contact info" box on LinkedIn. False means there was nothing to take.
func (x *Person) Paste(text string) bool {
	was := *x
	for _, e := range emailRe.FindAllString(text, 3) {
		x.Email, x.EmailFrom = strings.ToLower(e), "you"
		break
	}
	x2 := Person{}
	for _, u := range webRe.FindAllString(text, 10) {
		x2.addLink(strings.TrimRight(u, ".,;"), "")
	}
	for _, m := range labelled.FindAllStringSubmatch(text, 10) {
		if !strings.Contains(m[0], "@") {
			x2.addLink("https://"+m[1], "")
		}
	}
	x.LinkedIn, x.GitHub, x.X, x.Site = firstOf(x.LinkedIn, x2.LinkedIn), firstOf(x.GitHub, x2.GitHub), firstOf(x.X, x2.X), firstOf(x2.Site, x.Site)
	return x.Email != was.Email || x.LinkedIn != was.LinkedIn || x.GitHub != was.GitHub || x.X != was.X || x.Site != was.Site
}

// Add merges people into the list: the same name is the same person.
func (r *Research) Add(xs ...Person) {
	for _, x := range xs {
		x.Name = oneLine(x.Name)
		x.ID = personID(x.Name)
		if x.ID == "" || sameCompany(x.Name, r.Company) {
			continue
		}
		at := -1
		for i := range r.People {
			if r.People[i].ID == x.ID {
				at = i
			}
		}
		if at < 0 {
			r.People = append(r.People, x)
			continue
		}
		p := &r.People[at]
		p.Role, p.About = firstOf(p.Role, x.Role), firstOf(p.About, x.About)
		if p.Email == "" {
			p.Email, p.EmailFrom = x.Email, x.EmailFrom
		}
		p.LinkedIn, p.GitHub, p.X, p.Site = firstOf(p.LinkedIn, x.LinkedIn), firstOf(p.GitHub, x.GitHub), firstOf(p.X, x.X), firstOf(p.Site, x.Site)
		p.Place, p.Near = firstOf(p.Place, x.Place), max(p.Near, x.Near)
		p.Shared, p.Since, p.Contact, p.Form = firstOf(p.Shared, x.Shared), firstOf(p.Since, x.Since), firstOf(p.Contact, x.Contact), firstOf(p.Form, x.Form)
		p.Looked = p.Looked || x.Looked
		if p.Offer == nil || x.Offer != nil && x.Offer.Refers && !p.Offer.Refers {
			p.Offer = x.Offer
		}
		p.Known, p.Added, p.Hiring, p.Close = p.Known || x.Known, p.Added || x.Added, p.Hiring || x.Hiring, p.Close || x.Close
		p.From, p.Posts = union(p.From, x.From), union(p.Posts, x.Posts)
	}
}

func union(a, b []string) []string {
	for _, x := range b {
		dup := false
		for _, y := range a {
			dup = dup || x == y
		}
		if !dup {
			a = append(a, x)
		}
	}
	return a
}

// ---------- company names ----------

var companyTail = regexp.MustCompile(`(?i)[\s,]+(inc|llc|ltd|limited|corp|corporation|gmbh|ag|sa|sas|bv|ab|oy|plc|pvt|private|co|company|technologies|technology|labs|hq|pte|kk)\.?$`)

// plainName is a company name reduced to letters and digits, without its legal ending.
func plainName(s string) string {
	s = strings.TrimSpace(s)
	for {
		t := companyTail.ReplaceAllString(s, "")
		if t == s || t == "" {
			break
		}
		s = t
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Key identifies a company whatever legal ending its name carries.
func Key(company string) string { return firstOf(plainName(company), strings.ToLower(company)) }

func sameCompany(a, b string) bool {
	x, y := plainName(a), plainName(b)
	if x == "" || y == "" {
		return false
	}
	return x == y || len(y) >= 4 && strings.HasPrefix(x, y) || len(x) >= 4 && strings.HasPrefix(y, x)
}
