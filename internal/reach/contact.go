package reach

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Offer is a public post in which somebody at the company offers referrals or says they hire.
type Offer struct {
	Site   string `json:"site"`
	Title  string `json:"title"`
	Text   string `json:"text,omitempty"`
	URL    string `json:"url"`
	Date   string `json:"date,omitempty"`
	Refers bool   `json:"refers,omitempty"` // it offers referrals, not just "we are hiring"
}

const (
	postsKept  = 18 * 30 * 24 * time.Hour // an older post says little about today
	lookedFor  = 8                        // people whose contact is looked for without being asked
	profileMax = 4000
)

// ---------- how long somebody has been there ----------

// Months is how long x has worked at the company, 0 when not known.
func (x Person) monthsAt(now time.Time) int {
	t, err := time.Parse("2006-01", x.Since)
	if err != nil {
		return 0
	}
	return max(0, (now.Year()-t.Year())*12+int(now.Month()-t.Month()))
}

// midCareer is three to five years: long enough to know the place and to be able to refer,
// recent enough to remember applying.
func midCareer(months int) bool { return months >= 36 && months < 72 }

type stint struct{ from, to time.Time }

var stintRe = regexp.MustCompile(`^((?:[A-Z][a-z]{2} )?\d{4}) - (Present|(?:[A-Z][a-z]{2} )?\d{4})`)

func readStint(line string) (stint, bool) {
	m := stintRe.FindStringSubmatch(line)
	if m == nil {
		return stint{}, false
	}
	at := func(s string) time.Time {
		for _, l := range []string{"Jan 2006", "2006"} {
			if t, err := time.Parse(l, s); err == nil {
				return t
			}
		}
		return time.Now()
	}
	return stint{at(m[1]), at(m[2])}, true
}

// since joins somebody's jobs at one company into one stay and returns when it began. Jobs
// come newest first.
func since(xs []stint) string {
	if len(xs) == 0 {
		return ""
	}
	from := xs[0].from
	for _, x := range xs[1:] {
		if from.Sub(x.to) > 100*24*time.Hour {
			break // they left and came back
		}
		if x.from.Before(from) {
			from = x.from
		}
	}
	return from.Format("2006-01")
}

// ---------- what a public profile says about writing to its owner ----------

var (
	aboutPart = regexp.MustCompile(`(?s)\n## About\n(.*?)(?:\nTotal Experience:|\n## |\n### |\z)`)
	hiddenAt  = regexp.MustCompile(`(?i)\S+\s?(?:\[at\]|\(at\)|\{at\}|＠)\s?\S+`)
	writeMe   = regexp.MustCompile(`(?i)(e-?mail|contact|reach|write|message|dm|get in touch)[^.\n]{0,40}(me\b|:)`)
)

// readProfile takes what the owner of a public profile wrote for others to use: an address,
// a website, or a sentence on how to reach them. An address written so that programs cannot
// read it is shown as it stands, and never put together.
func (x *Person) readProfile(text, own string) {
	m := aboutPart.FindStringSubmatch("\n" + text)
	about := ""
	if m != nil {
		about = strings.TrimSpace(m[1])
	}
	if about != "" && about != "..." {
		x.About = firstOf(x.About, clip(oneLine(about), 400))
	}
	if x.Email == "" {
		for _, e := range emailRe.FindAllString(about, 3) {
			if e = strings.ToLower(e); !notForThis.MatchString(e) {
				x.Email, x.EmailFrom = e, x.LinkedIn
				break
			}
		}
	}
	if x.Email == "" && x.Contact == "" {
		if s := hiddenAt.FindString(about); s != "" {
			x.Contact = clip(oneLine(s), 100)
		} else if i := writeMe.FindStringIndex(about); i != nil {
			line, _, _ := strings.Cut(about[i[0]:], "\n")
			x.Contact = clip(oneLine(line), 140)
		}
	}
	for _, u := range webRe.FindAllString(about, 8) {
		x.addLink(strings.TrimRight(u, ".,;"), own)
	}
	for _, u := range webRe.FindAllString(text, 60) { // projects often link to the owner's site
		if x.namesake(u) {
			if p, err := url.Parse(u); err == nil {
				x.addLink(p.Scheme+"://"+p.Host+"/", own)
			}
		}
	}
}

func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func lastSegment(u string) string {
	u = strings.TrimRight(u, "/")
	return u[strings.LastIndexByte(u, '/')+1:]
}

var hosting = regexp.MustCompile(`\.(github\.io|gitlab\.io|netlify\.app|vercel\.app|pages\.dev|web\.app|firebaseapp\.com|wordpress\.com|blogspot\.com|substack\.com|medium\.com|hashnode\.dev|notion\.site|framer\.website|webflow\.io|carrd\.co|bearblog\.dev|dev)$`)

// namesake says whether a site is named after its owner: mei-tanaka.com, or meitanaka.github.io
// when that is also their name on LinkedIn or GitHub.
func (x Person) namesake(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	label := hosting.ReplaceAllString(host, "")
	if label == host {
		label, _, _ = strings.Cut(domainOf(host), ".")
	}
	label = letters(label)
	if len(label) < 5 || banned(host) {
		return false
	}
	for _, own := range []string{lastSegment(x.LinkedIn), lastSegment(x.GitHub)} {
		if own != "" && letters(own) == label {
			return true
		}
	}
	parts := nameParts(x.Name)
	if len(parts) < 2 || len([]rune(parts[len(parts)-1])) < 2 {
		return false
	}
	f, l := parts[0], parts[len(parts)-1]
	return label == letters(strings.Join(parts, "")) || label == f+l || label == l+f
}

// ---------- looking for one person's contact ----------

// Sites that sell or trade people's contact details. What they show was collected without
// asking, so it is never taken: neither the address nor the phone number.
var brokers = regexp.MustCompile(`(?i)(^|\.)(contactout|rocketreach|zoominfo|apollo|lusha|signalhire|leadiq|adapt|seamless|uplead|kaspr|skrapp|getprospect|aeroleads|nymeria|easyleadz|datanyze|wiza|idcrawl|salesql|finalscout|anymailfinder|voilanorbert|hunter|snov|clearbit|swordfishapi|peopledatalabs|spokeo|truepeoplesearch|beenverified|weekday|muraena|prospeo|clay|theorg|find-lead|lead411|emailformat|leadgibbon)\.\w+$`)

var profileHead = regexp.MustCompile(`(?m)^# .*\nURL: (\S+)$`)

// readProfiles reads the public profiles of several people at once, as the search service
// keeps them. LinkedIn itself is not opened.
func (f *Fetcher) readProfiles(ctx context.Context, xs []*Person, own string) {
	var urls []string
	for _, x := range xs {
		if x.LinkedIn != "" {
			urls = append(urls, strings.Replace(x.LinkedIn, "https://www.", "https://", 1))
		}
	}
	if len(urls) == 0 {
		return
	}
	text, _, err := f.tool(ctx, exaMCP, "web_fetch_exa", map[string]any{"urls": urls, "maxCharacters": profileMax})
	if err != nil {
		return
	}
	at := profileHead.FindAllStringSubmatchIndex(text, -1)
	for i, m := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		for _, x := range xs {
			if strings.EqualFold(lastSegment(x.LinkedIn), lastSegment(text[m[2]:m[3]])) {
				x.readProfile(text[m[1]:end], own)
			}
		}
	}
}

// FindContact looks for a way to write to somebody that they made public themselves: on their
// profile, on their own website, or on the website their GitHub profile names.
// It says so when the web search did not answer.
func (f *Fetcher) FindContact(ctx context.Context, x *Person, company, own string) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if !f.NoSearch {
		f.readProfiles(ctx, []*Person{x}, own)
	}
	return f.contact(ctx, x, company, own)
}

// ReadSite reads x's own website for an address or a contact page.
func (f *Fetcher) ReadSite(ctx context.Context, x *Person) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	f.openSite(ctx, x)
}

func (f *Fetcher) contact(ctx context.Context, x *Person, company, own string) (err error) {
	x.Looked = true
	if x.Email == "" && x.Site == "" && !f.NoSearch {
		role := ""
		if x.Role != "" {
			role = ", " + x.Role
		}
		var hits []hit
		hits, err = f.search(ctx, "personal website, portfolio, blog or GitHub profile of "+x.Name+role+" at "+company, `"`+x.Name+`" "`+company+`" portfolio OR blog OR github`, 10)
		if err != nil {
			x.Looked = false // so that it can be tried again
		}
		proven := map[string]bool{lastSegment(strings.ToLower(x.LinkedIn)): x.LinkedIn != ""}
		for _, h := range hits { // their LinkedIn, when it names the employer
			if m := profileURL.FindString(h.URL); m != "" && (SamePerson(clip(h.Title, 80), x.Name) || Mentions(h.Title, x.Name)) && strings.Contains(plainName(h.Title+" "+h.Text), plainName(company)) {
				proven[lastSegment(strings.ToLower(h.URL))] = true
			}
		}
		for _, h := range hits {
			f.readOwn(x, h, company, own, proven)
		}
	}
	if x.Email == "" && x.Site != "" {
		f.openSite(ctx, x)
	}
	return err
}

var inLink = regexp.MustCompile(`linkedin\.com/in/([^/\s)?#>\]]+)`)

var ghLine = regexp.MustCompile(`(?m)^- (Login|Company|Blog): (\S.*)$`)

// readOwn keeps a search result when it is this person's own GitHub profile or website. Others
// share their name, so something else has to agree: the employer, the name of the account, or a
// link to a LinkedIn profile that is proven to be theirs.
func (f *Fetcher) readOwn(x *Person, h hit, company, own string, proven map[string]bool) {
	u, err := url.Parse(h.URL)
	if err != nil || u.Hostname() == "" {
		return
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	there := strings.Contains(plainName(h.Text), plainName(company))
	first, _, _ := strings.Cut(x.Name, " ")
	named := SamePerson(clip(h.Title, 80), x.Name) || Mentions(h.Title, x.Name)
	if host == "github.com" {
		login, at, blog := "", "", ""
		for _, m := range ghLine.FindAllStringSubmatch(h.Text, -1) {
			switch m[1] {
			case "Login":
				login = strings.TrimSpace(m[2])
			case "Company":
				at = strings.TrimLeft(strings.TrimSpace(m[2]), "@")
			case "Blog":
				blog = strings.TrimSpace(m[2])
			}
		}
		linked := false
		for _, m := range inLink.FindAllStringSubmatch(h.Text, -1) {
			linked = linked || named && proven[strings.ToLower(m[1])]
		}
		same := login != "" && (linked || letters(login) == letters(lastSegment(x.LinkedIn)))
		if login == "" || !same && !(named && (sameCompany(at, company) || there)) || same && at != "" && !sameCompany(at, company) && !named {
			return
		}
		x.GitHub = firstOf(x.GitHub, "https://github.com/"+login)
		if blog == "" && strings.Contains(strings.ToLower(h.Text), strings.ToLower(login+"/"+login+".github.io")) {
			blog = "https://" + strings.ToLower(login) + ".github.io/"
		}
		if blog != "" {
			if !strings.Contains(blog, "://") {
				blog = "https://" + blog
			}
			x.addLink(blog, own)
		}
		return
	}
	if banned(host) || brokers.MatchString(domainOf(host)) || domainOf(host) == own || x.Site != "" {
		return
	}
	if x.namesake(h.URL) && there && strings.Contains(strings.ToLower(h.Title+" "+h.Text), strings.ToLower(first)) ||
		strings.Trim(u.Path, "/") == "" && named && there && !sameCompany(strings.Split(domainOf(host), ".")[0], company) {
		x.addLink(u.Scheme+"://"+u.Host+"/", own)
	}
}

// findContacts looks for the best few people nobody can write to yet.
func (f *Fetcher) findContacts(ctx context.Context, r *Research, title string) {
	var xs []*Person
	for _, o := range Order(r.People, title, false) {
		if o.Email != "" || o.Known || !o.Searched || len(xs) == lookedFor {
			continue
		}
		for i := range r.People {
			if r.People[i].ID == o.ID {
				xs = append(xs, &r.People[i])
			}
		}
	}
	f.readProfiles(ctx, xs, r.Domain)
	for _, x := range xs {
		if ctx.Err() == nil {
			f.contact(ctx, x, r.Company, r.Domain)
		}
	}
}

// ---------- posts by people who work there ----------

var (
	postURL    = regexp.MustCompile(`^https?://(?:[a-z]{2,3}\.)?linkedin\.com/posts/([^/?#]+?)_`)
	postAuthor = regexp.MustCompile(`(?m)^\*\*([^*\n]{2,80}?)\*\*(?::\s*(.*?))?\.?$`)
	refersRe   = regexp.MustCompile(`(?i)\b(?:(?:can|will|could|glad to|happy to|love to|able to|willing to)(?: also)?(?: help (?:you )?with (?:a |your )?referr?als?| (?:do|give|provide|offer|share|submit)?[ a]*refer)|dms? (?:me |open )?(?:for|if you (?:want|need)) (?:an? )?referr?al|(?:contact|message|ping|reach out to) me for (?:an? )?referr?al|if you (?:want|need|would like|are looking for) (?:an? )?referr?al|with (?:your|the) details for (?:an? )?referr?al|(?:offering|giving|providing) referr?al|help (?:you )?with (?:an? )?referr?al|let me know if you (?:want|need)[^.\n]{0,20}referr?al)`)
	asksRe     = regexp.MustCompile(`(?i)\b(?:need(?:ed|ing)?|looking for|requir\w+|request\w*|seeking|want|anyone (?:who can|willing|able|here)|can (?:some|any)(?:one|body)|please|could (?:some|any)(?:one|body)|get|how to get)(?: an?| some| me| for| to)* (?:\w+ )?referr?(?:al|ed|er|\b)`)
	hiringPost = regexp.MustCompile(`(?i)\b(we(?:'|’| a)re (?:hiring|looking for)|is hiring|are hiring|hiring for|join (?:our|my) team|current openings|vacanc(?:y|ies)|share (?:your|their) (?:cv|resume|profile)s?|send (?:your|their|us) (?:cv|resume)s?)`)
	closedPost = regexp.MustCompile(`(?i)\b(now closed|position (?:is )?(?:filled|closed)|no longer (?:open|accepting))`)
)

// plainLetters turns the bold and italic look-alike letters people use in posts into letters.
func plainLetters(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 0x1D400 && r <= 0x1D6A3:
			if n := (r - 0x1D400) % 52; n < 26 {
				return 'A' + n
			} else {
				return 'a' + n - 26
			}
		case r >= 0x1D7CE && r <= 0x1D7FF:
			return '0' + (r-0x1D7CE)%10
		}
		return r
	}, s)
}

// worksThere reads "Staff Engineer at Acme for 2 years" or "Talent Acquisition @ Acme | MBA".
func worksThere(line, company string) (role string, ok bool) {
	line, _, _ = strings.Cut(line, "Previous roles")
	for _, m := range regexp.MustCompile(`(?i)\s+at\s+|\s*@\s*`).FindAllStringIndex(line, 6) {
		before := strings.ToLower(line[:m[0]])
		if strings.HasSuffix(before, "ex") || strings.HasSuffix(before, "ex-") || strings.HasSuffix(before, "former") {
			continue
		}
		rest := regexp.MustCompile(`(?i)\s+for \d|[|;(•/]|\. |, `).Split(line[m[1]:], 2)[0]
		if sameCompany(rest, company) {
			role = line[:m[0]]
			if i := strings.LastIndexAny(role, "|•"); i >= 0 {
				role = role[i+1:]
			}
			return clip(strings.Trim(oneLine(role), " -,"), 90), true
		}
	}
	return "", false
}

// readPost reads a public post by somebody who works at the company. found are addresses at
// the company that the post itself gives.
func readPost(h hit, company, domain string, now time.Time) (x Person, found []address, ok bool) {
	m := postURL.FindStringSubmatch(h.URL)
	if m == nil || sameCompany(m[1], company) {
		return x, nil, false
	}
	text := plainLetters(h.Text)
	head, body, cut := strings.Cut(text, "\n---\n")
	if !cut {
		head, body = "", text
	}
	date, err := time.Parse("2006-01-02", h.Date)
	if err != nil || now.Sub(date) > postsKept || closedPost.MatchString(text) {
		return x, nil, false
	}
	body, _, _ = strings.Cut(body, "**Reshared from")
	about := plainLetters(h.Title) + "\n" + body
	if domain != "" {
		for _, e := range emailRe.FindAllString(body, 5) {
			if _, at, _ := strings.Cut(strings.ToLower(e), "@"); domainOf(at) == domain && !notForThis.MatchString(e) {
				found = append(found, address{strings.ToLower(e), h.URL})
			}
		}
	}
	a := postAuthor.FindStringSubmatch(head)
	if a == nil {
		return x, found, false
	}
	name, _, _ := strings.Cut(a[1], ",")
	x = Person{Name: tidyName(name), LinkedIn: "https://www.linkedin.com/in/" + m[1], From: []string{h.URL}, Searched: true}
	if !looksLikeName(x.Name) {
		return x, found, false
	}
	role, there := worksThere(a[2], company)
	x.Role = role
	for _, e := range found {
		if NamedAfter(e.email, x.Name, domain) || strings.HasPrefix(letters(e.email), letters(strings.Fields(x.Name)[0])) {
			x.Email, x.EmailFrom, there = e.email, h.URL, true
		}
	}
	refers := refersRe.MatchString(about)
	if !there || !refers && !hiringPost.MatchString(about) || !strings.Contains(plainName(about+head), plainName(company)) {
		return x, found, false
	}
	x.Offer = &Offer{Site: "LinkedIn", Title: clip(oneLine(strings.Split(plainLetters(h.Title), " | ")[0]), 140), Text: clip(oneLine(body), 300), URL: h.URL, Date: h.Date, Refers: refers}
	return x, found, true
}

// findPosts looks for people at the company who offer referrals or hire in public.
func (f *Fetcher) findPosts(ctx context.Context, r *Research, q Query) []address {
	what := ""
	if w := jobWords(q.Title); w != "" {
		what = " for a " + w
	}
	hits, err := f.search(ctx, "LinkedIn post by an employee: we are hiring"+what+" at "+r.Company+", message me for a referral", `site:linkedin.com/posts "`+r.Company+`" hiring referral`, 12)
	if err != nil {
		return nil
	}
	var all []address
	for _, h := range hits {
		x, found, ok := readPost(h, r.Company, r.Domain, time.Now())
		all = append(all, found...)
		if ok {
			r.Add(x)
		}
	}
	return all
}
