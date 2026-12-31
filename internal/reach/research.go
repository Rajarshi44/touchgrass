package reach

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Page is something touchgrass read, kept so that a message can be checked against it.
type Page struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Kind   string `json:"kind"` // company, post, person
	Author string `json:"author,omitempty"`
	Date   string `json:"date,omitempty"`
	Text   string `json:"text"`
}

// Research is what a company and its people say about themselves in public.
type Research struct {
	Company  string    `json:"company"`
	Site     string    `json:"site"`
	Domain   string    `json:"domain"`
	SiteSure bool      `json:"site_sure"` // false: found by name only, the user should look
	At       time.Time `json:"at"`
	Pages    []Page    `json:"pages"`
	People   []Person  `json:"people"`
	Inboxes  []Inbox   `json:"inboxes"`
	Notes    []string  `json:"notes,omitempty"`   // what could not be read, in plain words
	NoAnswer bool      `json:"-"`                 // the web search did not answer, so people may be missing
	Partial  bool      `json:"partial,omitempty"` // GitHub's hourly limit cut the list short
}

// Query says which company to read about.
type Query struct {
	Company  string
	Title    string // the job, so that posts about similar work are read first
	Posting  string // its text
	Links    []string
	Site     string          // the company's site when the user gave it
	Terms    map[string]bool // technologies on the CV
	Hunter   string          // the user's own Hunter key, optional
	Place    string          // where the job is
	School   string          // the user's; only compared here, never sent
	Progress func(string)
}

const (
	maxPosts    = 5
	pageText    = 3000 // characters kept of each page
	hunterAPI   = "https://api.hunter.io/v2"
	githubAPI   = "https://api.github.com"
	hnAPI       = "https://hacker-news.firebaseio.com/v0"
	ycPage      = "https://www.ycombinator.com/companies/"
	githubPeers = 8
)

// ErrRefused means the company's site does not let programs read it.
var ErrRefused = errors.New("their website does not let programs read it, so touchgrass leaves it alone. Look at it yourself and add the person you want to write to")

// ErrNoSite means the company's own site could not be found.
var ErrNoSite = errors.New("could not find the company's own website: type its address and try again")

// Find reads the company's site and blog and lists the people it names.
func (f *Fetcher) Find(ctx context.Context, q Query) (Research, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	say := q.Progress
	if say == nil {
		say = func(string) {}
	}
	r := Research{Company: q.Company, At: time.Now(), Pages: []Page{}, People: []Person{}, Inboxes: []Inbox{}}
	say("Finding the company's site")
	home, sure, err := f.site(ctx, q)
	if err != nil {
		// Even without a site, whoever wrote the hiring post can be written to, and a web
		// search may know who works there.
		r.Site, r.SiteSure, r.Domain = home.url, sure, domainOfURL(home.url)
		f.hackerNews(ctx, &r, q.Links)
		f.fromSearch(ctx, &r, q, home, say)
		if len(r.People) == 0 {
			return r, err
		}
		s := err.Error()
		if errors.Is(err, ErrRefused) {
			s = "their website does not let programs read it, so read it yourself before you write"
		}
		r.Notes = append(r.Notes, strings.ToUpper(s[:1])+s[1:]+".")
		return r, nil
	}
	r.Site, r.SiteSure, r.Domain = home.url, sure, domainOfURL(home.url)

	say("Reading what they say about themselves")
	pages := []parsed{home}
	links := f.pick(home)
	for _, p := range f.readAll(ctx, links.about) {
		pages = append(pages, p)
		more := f.pick(p) // "About" often leads to "Team"
		links.team = append(links.team, more.team...)
		links.blog = append(links.blog, more.blog...)
		links.feeds = append(links.feeds, p.feeds...)
	}
	var fresh []string
	for _, u := range union(nil, links.team) {
		dup := false
		for _, p := range pages {
			dup = dup || strings.TrimRight(p.url, "/") == strings.TrimRight(u, "/")
		}
		if !dup {
			fresh = append(fresh, u)
		}
	}
	pages = append(pages, f.readAll(ctx, first(fresh, 3))...)

	say("Reading their blog")
	posts := f.posts(ctx, links)
	read := f.readPosts(ctx, choose(posts, q))

	say("Looking for people")
	var found []address
	fromPosting, posting := map[string]bool{}, "the posting"
	if len(q.Links) > 0 {
		posting = q.Links[0]
	}
	for _, e := range emailRe.FindAllString(q.Posting, 20) {
		if e = strings.ToLower(e); !notForThis.MatchString(e) {
			fromPosting[e] = true
			found = append(found, address{e, posting})
		}
	}
	for i, p := range pages {
		r.Add(cards(p, q.Company, r.Domain)...)
		r.Add(quoted(p, q.Company)...)
		for _, x := range p.people {
			if _, _, ok := keepRole(x.Name, x.Role, q.Company); ok {
				x.From = []string{p.url}
				r.Add(x)
			}
		}
		found = append(found, addresses(p)...)
		if len(p.text) > 150 && i < 8 {
			r.Pages = append(r.Pages, Page{URL: p.url, Title: p.title, Kind: "company", Text: clip(p.text, pageText)})
		}
	}
	r.Pages = append(r.Pages, read...)
	byline := func(names, title, page string, close bool) {
		for _, name := range bylineRe.Split(names, -1) {
			if name = oneLine(name); looksLikeName(name) {
				r.Add(Person{Name: name, Posts: []string{title}, From: []string{page}, Close: close})
			}
		}
	}
	for _, p := range read {
		byline(p.Author, p.Title, p.URL, true)
	}
	for _, p := range first(posts, 20) {
		byline(p.Author, p.Title, p.URL, false)
	}
	for _, p := range read {
		r.Add(quoted(parsed{url: p.URL, text: p.Text}, q.Company)...)
	}
	f.yc(ctx, &r, home)
	f.github(ctx, &r, home, q.Company)
	f.hackerNews(ctx, &r, q.Links)
	say("Reading their own sites")
	f.readSites(ctx, &r, q.Title)
	r.giveAddresses(found, fromPosting)
	if q.Hunter != "" {
		say("Asking Hunter for addresses")
		if err := f.hunter(ctx, &r, q.Hunter, hunterAPI); err != nil {
			r.Notes = append(r.Notes, "Hunter did not answer: "+err.Error())
		}
	}
	f.fromSearch(ctx, &r, q, home, say)
	if len(r.Pages) == 0 {
		r.Notes = append(r.Notes, "Their site shows almost no text to programs, so there was little to read.")
	}
	if len(read) == 0 {
		r.Notes = append(r.Notes, "No blog posts found.")
	}
	return r, ctx.Err()
}

var bylineRe = regexp.MustCompile(`(?i),| and | & `)

// fromSearch adds what a web search knows: who works there, and addresses shown on other public pages.
func (f *Fetcher) fromSearch(ctx context.Context, r *Research, q Query, home parsed, say func(string)) {
	if f.NoSearch {
		return
	}
	say("Searching the web for people who work there")
	n, err := f.findPeople(ctx, r, q, home)
	switch {
	case err != nil:
		r.NoAnswer = true
		r.Notes = append(r.Notes, "The web search did not answer ("+err.Error()+"). Read again later for more people.")
	case n > 0:
		r.Notes = append(r.Notes, "Some of these people come from a web search. Open their LinkedIn to see that they still work there.")
	}
	say("Looking for posts by people who work there")
	posted := f.findPosts(ctx, r, q)
	say("Looking for ways to write to them")
	f.findContacts(ctx, r, q.Title)
	r.giveAddresses(posted, nil)
	if r.Domain != "" {
		f.findAddresses(ctx, r)
	}
}

// readSites opens the personal sites of the people most worth writing to: that is where
// someone who is glad to be written to puts an address.
func (f *Fetcher) readSites(ctx context.Context, r *Research, title string) {
	var wg sync.WaitGroup
	n := 0
	for _, x := range Order(r.People, title, false) {
		at := -1
		for i := range r.People {
			if r.People[i].ID == x.ID && x.Site != "" {
				at = i
			}
		}
		if at < 0 {
			continue
		}
		if n++; n > 6 {
			break
		}
		wg.Add(1)
		go func() { // each works on its own person
			defer wg.Done()
			f.openSite(ctx, &r.People[at])
		}()
	}
	wg.Wait()
}

func first[T any](xs []T, n int) []T { return xs[:min(n, len(xs))] }

// ---------- the company's own site ----------

var (
	webRe       = regexp.MustCompile(`https?://[^\s"'<>)\]]+`)
	ashbySiteRe = regexp.MustCompile(`"(?:publicWebsite|websiteUrl|companyUrl)"\s*:\s*"(https?:[^"]+)"`)
	hiringOrgRe = regexp.MustCompile(`(?s)"hiringOrganization"\s*:\s*\{[^{}]*?"(?:sameAs|url)"\s*:\s*"(https?:[^"]+)"`)
	// boards and job sites a posting may live on: never the company's own site
	jobHosts = regexp.MustCompile(`(?i)(greenhouse\.io|lever\.co|ashbyhq\.com|workable\.com|myworkdayjobs\.com|myworkdaysite\.com|smartrecruiters\.com|recruitee\.com|bamboohr\.com|teamtailor\.com|personio\.\w+|breezy\.hr|jobvite\.com|icims\.com|rippling\.com|gem\.com|pinpointhq\.com|applytojob\.com|join\.com|traffit\.com|dvinci-hr\.com|hirehive\.com|easycruit\.com|homerun\.co|trakstar\.com|varbi\.com|pageuppeople\.com|zohorecruit\.\w+|comeet\.com|paylocity\.com|greetinghr\.com|talentio\.com|softgarden\.io|freshteam\.com|welcomekit\.co|catsone\.com|kula\.ai|hrmos\.co|herp\.careers|mycareersfuture\.gov\.sg|job-room\.ch|arbeidsplassen\.nav\.no|thehub\.io|getonbrd\.com|tokyodev\.com|japan-dev\.com|remotefirstjobs\.com|python\.org|golangprojects\.com|hasjob\.co|authenticjobs\.com|higheredjobs\.com|jobspresso\.co|tryremotely\.com|realworkfromanywhere\.com|nodesk\.co|cryptocurrencyjobs\.co|cryptojobslist\.com|freehire\.\w+|remoteok\.com|remotive\.com|himalayas\.app|arbeitnow\.com|themuse\.com|adzuna\.\w+|jooble\.org|ycombinator\.com|google\.com|github\.com)$`)
)

var parked = regexp.MustCompile(`(?i)\b(domain (is|may be) for sale|buy this domain|buy [\w-]+\.\w+ |is for sale|parked (free|domain))`)

func (f *Fetcher) site(ctx context.Context, q Query) (parsed, bool, error) {
	refused := false
	open := func(raw string) (parsed, bool) {
		final, body, err := f.Get(ctx, raw)
		if err != nil {
			refused = refused || errors.Is(err, errRefused) || strings.HasSuffix(err.Error(), "403")
			return parsed{}, false
		}
		p := parse(final, body)
		return p, !parked.MatchString(clip(p.title+" "+p.text, 300))
	}
	if q.Site != "" {
		s := strings.TrimSpace(q.Site)
		if !strings.Contains(s, "://") {
			s = "https://" + s
		}
		if p, ok := open(s); ok {
			return p, true, nil
		}
		return parsed{}, false, errors.New(q.Site + " could not be read: check the address")
	}
	var sure, named []string // sure: their name is the domain; named: linked beside it, to be checked
	add := func(raw string) {
		raw = strings.ReplaceAll(raw, `\/`, "/")
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || jobHosts.MatchString(domainOf(u.Hostname())) || banned(u.Hostname()) {
			return
		}
		d := domainOf(u.Hostname())
		if label, _, _ := strings.Cut(d, "."); sameCompany(label, q.Company) || sameCompany(d, q.Company) {
			sure = union(sure, []string{u.Scheme + "://" + d + "/"})
		} else if !notASite[d] {
			named = union(named, []string{u.Scheme + "://" + d + "/"})
		}
	}
	for _, l := range q.Links {
		add(l)
	}
	for _, l := range webRe.FindAllString(q.Posting, 30) {
		add(l)
	}
	for _, e := range emailRe.FindAllString(q.Posting, 10) {
		_, host, _ := strings.Cut(e, "@")
		add("https://" + host)
	}
	if len(sure) == 0 { // the posting page usually links back to the company
		for _, l := range q.Links {
			final, body, err := f.Get(ctx, l)
			if err != nil {
				continue
			}
			for _, re := range []*regexp.Regexp{hiringOrgRe, ashbySiteRe} {
				if m := re.FindStringSubmatch(body); m != nil {
					raw := strings.ReplaceAll(m[1], `\/`, "/")
					if u, err := url.Parse(raw); err == nil && !jobHosts.MatchString(domainOf(u.Hostname())) && !banned(u.Hostname()) {
						sure = union(sure, []string{raw})
					}
				}
			}
			add(final)
			for _, x := range parse(final, body).links {
				add(x.url)
			}
		}
	}
	for _, s := range sure {
		if p, ok := open(s); ok {
			return p, true, nil
		}
	}
	if len(sure) > 0 {
		if refused {
			return parsed{url: sure[0]}, true, ErrRefused
		}
		return parsed{}, false, ErrNoSite
	}
	name := plainName(q.Company)
	for _, s := range first(named, 5) {
		if p, ok := open(s); ok && name != "" && (sameCompany(p.site, q.Company) || strings.Contains(plainName(p.title), name)) {
			return p, true, nil
		}
	}
	// Last resort: a search for the name, then the name itself. Sure only if that site links
	// to the board the job is on.
	var maybe *parsed
	known := f.findSite(ctx, q.Company)
	ends := append([]string(nil), known...)
	if regexp.MustCompile(`^[a-z0-9]{3,}$`).MatchString(name) {
		for _, end := range []string{".com", ".ai", ".io", ".co", ".dev", ".app", ".tech", ".org"} {
			ends = union(ends, []string{"https://" + name + end + "/"})
		}
	}
	for _, p := range f.readAll(ctx, ends) {
		if parked.MatchString(clip(p.title+" "+p.text, 300)) || !sameCompany(p.site, q.Company) && !strings.Contains(plainName(p.title), name) {
			continue
		}
		for _, l := range p.links {
			for _, job := range q.Links {
				a, b := boardOf(l.url), boardOf(job)
				if a != "" && a == b {
					return p, true, nil
				}
			}
		}
		if maybe == nil {
			maybe = &p
		}
	}
	if len(known) > 0 { // the search knows the site even when it does not open for programs
		if maybe != nil && domainOfURL(maybe.url) == domainOfURL(known[0]) {
			return *maybe, false, nil
		}
		if p, ok := open(known[0]); ok { // it may have moved to another address
			return p, false, nil
		}
		return parsed{url: known[0]}, false, ErrRefused
	}
	if maybe != nil {
		return *maybe, false, nil
	}
	return parsed{}, false, ErrNoSite
}

// boardOf names the board a link is on: "jobs.lever.co/acme".
func boardOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || !jobHosts.MatchString(domainOf(u.Hostname())) {
		return ""
	}
	seg := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	if len(seg) == 0 {
		return ""
	}
	return strings.ToLower(domainOf(u.Hostname()) + "/" + seg[0])
}

// ---------- which pages to read ----------

type picked struct{ about, team, blog, feeds []string }

var (
	aboutRe = regexp.MustCompile(`(?i)^(about|about[-_]?us|company|our[-_]?story|story|mission|values|culture|manifesto|careers?|jobs|contact|contact[-_]?us|join|join[-_]?us)$`)
	teamRe  = regexp.MustCompile(`(?i)^(team|our[-_]?team|the[-_]?team|meet[-_]?the[-_]?team|people|leadership|founders|management|who[-_]?we[-_]?are)$`)
	blogRe  = regexp.MustCompile(`(?i)^([\w]+-)?(blog|engineering|writing|articles|insights|changelog|research|news|posts)$`)
	postRe  = regexp.MustCompile(`(?i)/(tag|tags|category|categories|author|authors|page|topics?)(/|$)|\.(pdf|png|jpg|zip)$`)
)

func (f *Fetcher) pick(p parsed) picked {
	out := picked{feeds: p.feeds}
	own := domainOfURL(p.url)
	for _, l := range p.links {
		u, err := url.Parse(l.url)
		if err != nil || u.Scheme == "mailto" {
			continue
		}
		seg := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
		same := domainOf(u.Hostname()) == own
		sub := strings.TrimSuffix(u.Hostname(), "."+own)
		end := ""
		if len(seg) > 0 {
			end = strings.TrimSuffix(seg[len(seg)-1], ".html")
		}
		switch {
		case blogRe.MatchString(sub) || len(seg) > 0 && len(seg) <= 2 && same && blogRe.MatchString(end):
			out.blog = union(out.blog, []string{l.url})
		case !same && strings.EqualFold(l.text, "blog") && !banned(u.Hostname()):
			out.blog = union(out.blog, []string{l.url})
		case !same || len(seg) == 0 || len(seg) > 2:
		case teamRe.MatchString(end):
			out.team = union(out.team, []string{l.url})
		case aboutRe.MatchString(end):
			out.about = union(out.about, []string{l.url})
		}
	}
	if len(out.about) == 0 && len(out.team) == 0 { // menus built by script: try the usual addresses
		if u, err := url.Parse(p.url); err == nil && len(strings.Trim(u.Path, "/")) == 0 {
			for _, x := range []string{"/about", "/team", "/company"} {
				out.about = append(out.about, u.Scheme+"://"+u.Host+x)
			}
			if len(out.blog) == 0 {
				out.blog = []string{u.Scheme + "://" + u.Host + "/blog"}
			}
		}
	}
	sort.SliceStable(out.blog, func(i, j int) bool { return blogRank(out.blog[i]) < blogRank(out.blog[j]) })
	sort.SliceStable(out.about, func(i, j int) bool { return aboutRank(out.about[i]) < aboutRank(out.about[j]) })
	out.about = append(first(out.team, 2), first(out.about, 5)...)
	return out
}

// blogRank puts the blog before research papers and press news.
func blogRank(u string) int {
	switch u = strings.ToLower(u); {
	case strings.Contains(u, "engineering"):
		return 0
	case strings.Contains(u, "blog"):
		return 1
	case strings.Contains(u, "news"):
		return 3
	}
	return 2
}

func aboutRank(u string) int {
	for i, w := range []string{"about", "company", "contact", "career"} {
		if strings.Contains(strings.ToLower(u), w) {
			return i
		}
	}
	return 9
}

// readAll reads several pages at once and returns those that could be read, in order.
func (f *Fetcher) readAll(ctx context.Context, urls []string) []parsed {
	got := make([]*parsed, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if final, body, err := f.Get(ctx, u); err == nil {
				p := parse(final, body)
				got[i] = &p
			}
		}()
	}
	wg.Wait()
	var out []parsed
	seen := map[string]bool{}
	for _, p := range got {
		if p != nil && !seen[p.url] {
			seen[p.url] = true
			out = append(out, *p)
		}
	}
	return out
}

// posts lists recent blog posts, from the feed when there is one.
func (f *Fetcher) posts(ctx context.Context, l picked) []Post {
	blogs := f.readAll(ctx, first(union(nil, l.blog), 2))
	feeds := union(nil, l.feeds)
	for _, b := range blogs {
		feeds = union(feeds, b.feeds)
	}
	if len(feeds) == 0 {
		for _, b := range blogs {
			base := strings.TrimRight(b.url, "/")
			feeds = append(feeds, base+"/rss.xml", base+"/feed", base+"/feed.xml", base+"/atom.xml")
		}
	}
	var out []Post
	for _, u := range first(feeds, 6) {
		final, body, err := f.Get(ctx, u)
		if err != nil {
			continue
		}
		if got := parseFeed(final, body); len(got) > 0 {
			out = append(out, got...)
			if len(out) >= 10 {
				break
			}
		}
	}
	if len(out) == 0 {
		for _, b := range blogs {
			base, _ := url.Parse(b.url)
			seen := map[string]bool{b.url: true}
			for _, x := range b.links {
				u, err := url.Parse(x.url)
				title := linkTitle(x)
				if err != nil || u.Hostname() != base.Hostname() || seen[x.url] || len(title) < 12 || postRe.MatchString(u.Path) ||
					len(u.Path) <= len(base.Path)+2 || !strings.HasPrefix(u.Path, strings.TrimRight(base.Path, "/")) {
					continue
				}
				seen[x.url] = true
				out = append(out, Post{URL: x.url, Title: clip(title, 160)})
			}
		}
	}
	return out
}

// linkTitle is what a link leads to. "Read more" is named by the heading of the card it is in.
func linkTitle(l link) string {
	if len(l.text) >= 12 && !strings.HasPrefix(strings.ToLower(l.text), "read ") {
		return l.text
	}
	for n, up := l.node.Parent, 0; n != nil && up < 5; n, up = n.Parent, up+1 {
		t := textOf(n)
		if len(t) > 500 {
			break
		}
		if line, _, _ := strings.Cut(t, "\n"); len(line) >= 12 && line != l.text {
			return line
		}
	}
	return ""
}

var wordRe = regexp.MustCompile(`[\p{L}][\p{L}\d+#.-]{2,}`)

// choose picks the posts closest to the job and the user's skills; newer ones win a tie.
func choose(posts []Post, q Query) []Post {
	want := map[string]int{}
	for _, w := range wordRe.FindAllString(strings.ToLower(q.Title), -1) {
		want[w] = 2
	}
	for t := range q.Terms {
		want[strings.ToLower(t)] = 2
	}
	for _, w := range []string{"engineering", "built", "building", "how", "why", "architecture", "lessons", "scaling", "introducing"} {
		want[w] = max(want[w], 1)
	}
	type scored struct {
		Post
		n int
	}
	var xs []scored
	for i, p := range posts {
		n := 0
		seen := map[string]bool{}
		for _, w := range wordRe.FindAllString(strings.ToLower(p.Title+" "+p.Summary), -1) {
			if !seen[w] {
				seen[w] = true
				n += want[w]
			}
		}
		if p.Author != "" {
			n++
		}
		if t, err := time.Parse("2006-01-02", p.Date); err == nil {
			switch age := time.Since(t); {
			case age < 365*24*time.Hour:
				n += 3
			case age > 2*365*24*time.Hour:
				n -= 3
			}
		}
		if i < 5 {
			n += 2
		}
		xs = append(xs, scored{p, n})
	}
	sort.SliceStable(xs, func(i, j int) bool { return xs[i].n > xs[j].n })
	var out []Post
	seen := map[string]bool{}
	for _, x := range xs {
		if !seen[x.URL] && len(out) < maxPosts {
			seen[x.URL] = true
			out = append(out, x.Post)
		}
	}
	return out
}

func (f *Fetcher) readPosts(ctx context.Context, posts []Post) []Page {
	got := make([]*Page, len(posts))
	var wg sync.WaitGroup
	for i, p := range posts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			final, body, err := f.Get(ctx, p.URL)
			if err != nil {
				return
			}
			x := parse(final, body)
			if len(x.text) < 300 {
				return
			}
			author := p.Author
			if author == "" && len(x.authors) == 1 {
				author = x.authors[0].Name
			}
			got[i] = &Page{URL: final, Title: firstOf(p.Title, x.title), Kind: "post", Author: author, Date: firstOf(p.Date, x.date), Text: clip(x.text, pageText)}
		}()
	}
	wg.Wait()
	var out []Page
	for _, p := range got {
		if p != nil {
			out = append(out, *p)
		}
	}
	return out
}

// ---------- where founders introduce themselves ----------

var (
	hnItem   = regexp.MustCompile(`^https://news\.ycombinator\.com/item\?id=(\d+)$`)
	ycSite   = regexp.MustCompile(`"website":"(https?:[^"]+)"`)
	ycPeople = regexp.MustCompile(`"founders":(\[\{.*?\}\])`)
)

// hackerNews adds whoever wrote the "Who is hiring" post: usually the person who hires.
func (f *Fetcher) hackerNews(ctx context.Context, r *Research, links []string) {
	for _, l := range links {
		m := hnItem.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		var item struct{ By string }
		if f.json(ctx, hnAPI+"/item/"+m[1]+".json", nil, &item) != nil || item.By == "" {
			return
		}
		var user struct{ About string }
		f.json(ctx, hnAPI+"/user/"+url.PathEscape(item.By)+".json", nil, &user)
		x := Person{Name: item.By, Hiring: true, About: clip(oneLine(textutil.HTMLToText(user.About)), 300), From: []string{l}}
		for _, u := range webRe.FindAllString(user.About, 5) {
			x.addLink(html.UnescapeString(u), r.Domain)
		}
		for _, p := range r.People { // the same handle on GitHub, already listed under their name
			if strings.EqualFold(p.GitHub, "https://github.com/"+item.By) {
				x.Name = p.Name
			}
		}
		r.Add(x)
	}
}

// yc adds the founders from Y Combinator's public company page, once that page's website
// is the one being read.
func (f *Fetcher) yc(ctx context.Context, r *Research, home parsed) {
	brand, _, _ := strings.Cut(home.title, " ")
	var slugs []string
	for _, s := range []string{textutil.Slug(r.Company), textutil.Slug(brand)} {
		if len(s) > 2 {
			slugs = union(slugs, []string{s, s + "-2", s + "-3"})
		}
	}
	for _, s := range slugs {
		page, body, err := f.Get(ctx, ycPage+s)
		if err != nil {
			continue
		}
		body = html.UnescapeString(body)
		site := ycSite.FindStringSubmatch(body)
		if site == nil {
			continue
		}
		at := strings.ReplaceAll(site[1], `\/`, "/")
		if domainOfURL(at) != r.Domain {
			if final, _, err := f.Get(ctx, at); err != nil || domainOfURL(final) != r.Domain {
				continue
			}
		}
		m := ycPeople.FindStringSubmatch(body)
		if m == nil {
			return
		}
		var founders []struct {
			Name     string `json:"full_name"`
			Title    string `json:"title"`
			Bio      string `json:"founder_bio"`
			LinkedIn string `json:"linkedin_url"`
			X        string `json:"twitter_url"`
		}
		if json.Unmarshal([]byte(m[1]), &founders) != nil {
			return
		}
		for _, p := range founders {
			x := Person{Name: p.Name, Role: firstOf(p.Title, "Founder"), About: clip(oneLine(p.Bio), 300), From: []string{page}}
			x.addLink(p.LinkedIn, r.Domain)
			x.addLink(p.X, r.Domain)
			r.Add(x)
		}
		return
	}
}

// ---------- GitHub ----------

// github adds the people who show their membership of the company's GitHub organisation:
// their name, what they say they do and their own site. GitHub forbids using its data for
// unsolicited email, so an address there is never taken.
func (f *Fetcher) github(ctx context.Context, r *Research, home parsed, company string) {
	org := ""
	for _, l := range home.links {
		u, err := url.Parse(l.url)
		if err != nil || strings.TrimPrefix(u.Hostname(), "www.") != "github.com" {
			continue
		}
		seg := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
		if len(seg) > 0 && (sameCompany(seg[0], company) || len(seg) == 1) {
			org = seg[0]
			break
		}
	}
	if org == "" {
		return
	}
	var members []struct{ Login string }
	if err := f.json(ctx, githubAPI+"/orgs/"+url.PathEscape(org)+"/public_members?per_page=30", nil, &members); err != nil {
		r.limited(err)
		return
	}
	for i, m := range members {
		if i == githubPeers || ctx.Err() != nil {
			return
		}
		var u ghUser
		if err := f.json(ctx, githubAPI+"/users/"+url.PathEscape(m.Login), nil, &u); err != nil {
			r.limited(err)
			return
		}
		if x := u.person(r.Domain); looksLikeName(x.Name) {
			r.Add(x)
		}
	}
}

func (r *Research) limited(err error) {
	if s := err.Error(); strings.HasPrefix(s, "403") || strings.HasPrefix(s, "429") {
		r.Partial = true
		r.Notes = append(r.Notes, "GitHub answers only so many questions an hour, so people listed only there may be missing. Read again in an hour.")
	}
}

type ghUser struct {
	Login, Name, Bio, Blog string
	HTMLURL                string `json:"html_url"`
}

func (u ghUser) person(own string) Person {
	x := Person{Name: u.Name, About: clip(oneLine(u.Bio), 200), GitHub: u.HTMLURL, From: []string{u.HTMLURL}}
	if u.Blog != "" {
		if !strings.Contains(u.Blog, "://") {
			u.Blog = "https://" + u.Blog
		}
		x.addLink(u.Blog, own)
	}
	return x
}

func (f *Fetcher) json(ctx context.Context, raw string, headers map[string]string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	for k, h := range headers {
		req.Header.Set(k, h)
	}
	resp, err := f.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// ---------- Hunter (only with the user's own key) ----------

func (f *Fetcher) hunter(ctx context.Context, r *Research, key, api string) error {
	var got struct {
		Data struct {
			Emails []struct {
				Value, Position, LinkedIn string
				First                     string `json:"first_name"`
				Last                      string `json:"last_name"`
				Sources                   []struct{ URI string }
				Verification              struct{ Status string }
			}
		}
	}
	if err := f.json(ctx, api+"/domain-search?limit=10&domain="+url.QueryEscape(r.Domain), map[string]string{"X-API-KEY": key}, &got); err != nil {
		return err
	}
	for _, e := range got.Data.Emails {
		if e.Value == "" || notForThis.MatchString(e.Value) || len(e.Sources) == 0 && e.Verification.Status != "valid" { // neither seen nor tested: a guess
			continue
		}
		from := "Hunter, which tested it"
		if len(e.Sources) > 0 {
			from = e.Sources[0].URI
		}
		name := strings.TrimSpace(e.First + " " + e.Last)
		if !looksLikeName(name) {
			if sharedInbox.MatchString(e.Value) {
				r.Inboxes = append(r.Inboxes, Inbox{e.Value, from})
			}
			continue
		}
		x := Person{Name: name, Role: e.Position, Email: e.Value, EmailFrom: from, From: []string{from}}
		x.addLink(e.LinkedIn, r.Domain)
		r.Add(x)
	}
	return nil
}

// ---------- one person ----------

// ReadPerson reads what somebody publishes themselves: their site, its newest posts, and what
// they build on GitHub. It also fills in links and an address their own site shows.
// domain is the employer's, whose site is not theirs.
func (f *Fetcher) ReadPerson(ctx context.Context, x *Person, company, domain string) []Page {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out := f.ownPages(ctx, x, domain)
	if len(out) == 0 && len(x.Posts) == 0 && !f.NoSearch {
		out = f.writing(ctx, *x, company)
	}
	return out
}

func (f *Fetcher) ownPages(ctx context.Context, x *Person, company string) []Page {
	var out []Page
	if x.GitHub != "" {
		login := x.GitHub[strings.LastIndexByte(x.GitHub, '/')+1:]
		var u ghUser
		if x.About == "" && x.Site == "" && f.json(ctx, githubAPI+"/users/"+url.PathEscape(login), nil, &u) == nil {
			x.About = firstOf(x.About, clip(oneLine(u.Bio), 200))
			x.Site = firstOf(x.Site, u.person(company).Site)
		}
		var repos []struct {
			Name, Description, Language string
			Fork                        bool
			Pushed                      string `json:"pushed_at"`
		}
		if f.json(ctx, githubAPI+"/users/"+url.PathEscape(login)+"/repos?sort=pushed&per_page=20", nil, &repos) == nil {
			var lines []string
			for _, p := range repos {
				if !p.Fork && p.Description != "" && len(lines) < 6 {
					lines = append(lines, p.Name+" ("+firstOf(p.Language, "no main language")+"): "+oneLine(p.Description))
				}
			}
			if len(lines) > 0 {
				out = append(out, Page{URL: x.GitHub, Title: x.Name + " on GitHub", Kind: "person", Author: x.Name, Text: strings.Join(lines, "\n")})
			}
		}
	}
	if x.Site == "" {
		return out
	}
	p, ok := f.openSite(ctx, x)
	if !ok {
		return out
	}
	final := p.url
	if len(p.text) > 80 {
		out = append(out, Page{URL: final, Title: firstOf(p.title, x.Name), Kind: "person", Author: x.Name, Text: clip(p.text, pageText)})
	}
	l := f.pick(p)
	l.feeds = p.feeds
	if len(l.feeds) == 0 { // many personal sites are the blog
		l.blog = append(first(l.blog, 1), final)
	}
	posts := f.posts(ctx, l)
	for _, q := range f.readPosts(ctx, first(posts, 3)) {
		if q.URL != final && q.URL != "" {
			q.Kind, q.Author = "person", x.Name
			out = append(out, q)
		}
	}
	return out
}

var contactPage = regexp.MustCompile(`(?i)/(contact|contact-me|about|about-me|hello|hire-me)/?$`)

func uniqueAddress(found []address) *address {
	for _, a := range found {
		if a.email != found[0].email {
			return nil
		}
	}
	if len(found) == 0 {
		return nil
	}
	return &found[0]
}

// openSite reads the front page of somebody's own site for their links and address.
func (f *Fetcher) openSite(ctx context.Context, x *Person) (parsed, bool) {
	final, body, err := f.Get(ctx, x.Site)
	if err != nil {
		return parsed{}, false
	}
	p := parse(final, body)
	own := domainOfURL(final)
	for _, l := range p.links {
		x.addLink(l.url, own)
	}
	pages, found := []parsed{p}, addresses(p)
	if x.Email == "" && len(found) == 0 { // many keep it on a page of its own
		var more []string
		for _, l := range p.links {
			u, err := url.Parse(l.url)
			if err == nil && domainOf(u.Hostname()) == own && contactPage.MatchString(u.Path) {
				more = union(more, []string{l.url})
			}
		}
		pages = append(pages, f.readAll(ctx, first(more, 2))...)
		for _, q := range pages[1:] {
			found = append(found, addresses(q)...)
		}
		if len(found) == 0 && len(more) > 0 {
			x.Form = firstOf(x.Form, more[0])
		}
	}
	if x.Email == "" {
		if one := uniqueAddress(found); one != nil { // the only address on somebody's own site is theirs
			x.Email, x.EmailFrom = one.email, one.from
		}
		for _, a := range found {
			local, host, _ := strings.Cut(a.email, "@")
			if patternOf(a.email, x.Name) != "" || domainOf(host) == own || strings.Contains(personID(x.Name), local) {
				x.Email, x.EmailFrom = a.email, a.from
				break
			}
		}
	}
	return p, true
}
