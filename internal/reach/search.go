package reach

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// Many companies name nobody on their site: a hotel, a hospital, a factory. Three search
// companies offer programs a free search without an account, so touchgrass asks those: Exa
// first, then Parallel and You.com when it has had enough for the day. They receive the
// company's name, its domain and the kind of job. Nothing about the user is sent, and
// LinkedIn is not opened.
const (
	exaMCP      = "https://mcp.exa.ai/mcp"
	youMCP      = "https://api.you.com/mcp?profile=free"
	parallelMCP = "https://search.parallel.ai/mcp"
)

// resting remembers which service asked for a break, and until when. It is kept, not worked around.
var resting = struct {
	sync.Mutex
	until map[string]time.Time
}{until: map[string]time.Time{}}

// ErrTired means every free search has had enough for now.
var ErrTired = errors.New("the free web searches have had enough for now: try again in an hour or two, or add your own free Exa key in Settings")

// hit is one search result.
type hit struct{ URL, Title, Text, Date string }

var errNoSearch = errors.New("the web search is turned off")

// search asks Exa, then the others. plain is the same question for a search engine that matches words.
func (f *Fetcher) search(ctx context.Context, question, plain string, n int) ([]hit, error) {
	if f.NoSearch {
		return nil, errNoSearch
	}
	text, _, err := f.tool(ctx, exaMCP, "web_search_exa", map[string]any{"query": question, "numResults": n, "objective": question})
	if err == nil {
		if hits := exaHits(text); len(hits) > 0 {
			return hits, nil
		}
	}
	if err != nil { // else Exa answered, and there may just be nothing to find
		if hits, perr := f.parallel(ctx, question, plain); perr == nil && len(hits) > 0 {
			return first(hits, n), nil
		}
	}
	_, data, yerr := f.tool(ctx, youMCP, "you-search", map[string]any{"query": plain, "count": n})
	if yerr != nil {
		if err == nil {
			return nil, nil
		}
		if ctx.Err() == nil && errors.Is(err, ErrTired) {
			return nil, ErrTired
		}
		return nil, yerr
	}
	var got struct {
		Results struct {
			Web []struct {
				URL, Title, Description string
				Snippets                []string
			}
		}
	}
	if err := json.Unmarshal(data, &got); err != nil {
		return nil, err
	}
	var out []hit
	for _, w := range got.Results.Web {
		out = append(out, hit{URL: w.URL, Title: w.Title, Text: strings.Join(append([]string{w.Description}, w.Snippets...), "\n")})
	}
	return out, nil
}

var (
	quotes    = strings.NewReplacer(`"`, "", " OR ", " ")
	sitePath  = regexp.MustCompile(`(site:[^\s/]+)/\S*`)
	oneSite   = regexp.MustCompile(`site:\S+`)
	profField = regexp.MustCompile(`(?m)^(Company Name|Title|Locality|Country Iso|Position): (.+)$`)
	isoDay    = regexp.MustCompile(`\d{4}-\d\d-\d\d`)
	roleFirst = regexp.MustCompile(`(?m)^[ *+]*### ([^\n]+)\n\s*#### \[([^\]]+)\]\(([^)]*)\)\s*\n\s*((?:\w{3} )?\d{4} - (Present|(?:\w{3} )?\d{4}))`)
)

var (
	escaped  = regexp.MustCompile(`\\([\\.*_#+\-!\[\]()&>])`)
	gitUser  = regexp.MustCompile(`^# User: .*\(@([\w-]+)\)`)
	firstTop = regexp.MustCompile(`(?m)^# (.+)$`)
)

// headOf is the heading of a page that came without a title.
func headOf(text string) string {
	if m := firstTop.FindStringSubmatch(text); m != nil {
		return oneLine(m[1])
	}
	for _, l := range textLines(text) {
		if len(l) > 15 && !strings.Contains(l, "](") {
			return clip(oneLine(strings.TrimLeft(l, "#*- ")), 140)
		}
	}
	return ""
}

// parallelSession is one random name for this run of touchgrass: they count free searches by it.
var parallelSession = sync.OnceValue(func() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
})

// parallel asks Parallel. It wants short word queries without quotes, one site each.
func (f *Fetcher) parallel(ctx context.Context, question, plain string) ([]hit, error) {
	words := sitePath.ReplaceAllString(quotes.Replace(plain), "$1")
	sites := oneSite.FindAllString(words, 3)
	rest := oneLine(oneSite.ReplaceAllString(words, ""))
	asks := []string{rest}
	for i, s := range sites {
		if i == 0 {
			asks = nil
		}
		asks = append(asks, rest+" "+s)
	}
	_, data, err := f.tool(ctx, parallelMCP, "web_search", map[string]any{"objective": strings.TrimPrefix(question, "category:people "), "search_queries": asks, "session_id": parallelSession()})
	if err != nil {
		return nil, err
	}
	var got struct {
		Results []struct {
			URL, Title string
			Date       string `json:"publish_date"`
			Excerpts   []string
		}
	}
	if err := json.Unmarshal(data, &got); err != nil {
		return nil, err
	}
	var out []hit
	for _, w := range got.Results {
		h := hit{URL: w.URL, Title: w.Title, Date: w.Date, Text: escaped.ReplaceAllString(strings.Join(w.Excerpts, "\n...\n"), "$1")}
		if h.Title == "" || strings.HasPrefix(h.Title, "http") {
			h.Title = headOf(h.Text)
		}
		if profileURL.MatchString(h.URL) {
			h.Text = likeExa(h.Text)
		}
		if strings.HasPrefix(h.URL, "https://github.com/") {
			h.Text = likeExaGit(h.Text)
		}
		out = append(out, h)
	}
	return out, nil
}

// likeExaGit writes a GitHub profile the way readOwn reads it.
func likeExaGit(text string) string {
	if m := gitUser.FindStringSubmatch(text); m != nil {
		return "- Login: " + m[1] + "\n" + strings.ReplaceAll(text, "\n- Website: ", "\n- Blog: ")
	}
	return text
}

// likeExa writes a profile the way readWorker reads it: "### Role - [Company](link) (Current)".
func likeExa(text string) string {
	text = roleFirst.ReplaceAllStringFunc(text, func(s string) string {
		m := roleFirst.FindStringSubmatch(s)
		now := ""
		if m[5] == "Present" {
			now = " (Current)"
		}
		return "### " + oneLine(m[1]) + " - [" + m[2] + "](" + m[3] + ")" + now + "\n" + m[4]
	})
	is := map[string]string{}
	for _, m := range profField.FindAllStringSubmatch(text, -1) {
		if is[m[1]] == "" {
			is[m[1]] = strings.TrimSpace(m[2])
		}
	}
	if is["Company Name"] == "" || is["Title"] == "" {
		return text
	}
	head := ""
	if is["Locality"] != "" && len(is["Country Iso"]) == 2 {
		head = is["Locality"] + " (" + is["Country Iso"] + ")\n"
	}
	head += "### " + is["Title"] + " - [" + is["Company Name"] + "]() (Current)\n"
	if t, err := time.Parse("2006-01-02", isoDay.FindString(is["Position"])); err == nil {
		head += t.Format("Jan 2006") + " - Present\n"
	}
	return head + text
}

// tool calls one tool of a public MCP server.
func (f *Fetcher) tool(ctx context.Context, server, name string, args map[string]any) (string, json.RawMessage, error) {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
	if err != nil {
		return "", nil, err
	}
	// One question at a time, and when they ask for a pause they get it.
	f.asking.Lock()
	defer f.asking.Unlock()
	who := server
	if server == exaMCP {
		who += " " + f.ExaKey
	}
	resting.Lock()
	until := resting.until[who]
	resting.Unlock()
	if time.Now().Before(until) {
		return "", nil, ErrTired
	}
	rest := func(d time.Duration) {
		resting.Lock()
		resting.until[who] = time.Now().Add(min(d, 6*time.Hour))
		resting.Unlock()
	}
	var resp *http.Response
	for try := 0; ; try++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, server, bytes.NewReader(body))
		if err != nil {
			return "", nil, err
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if server == exaMCP && f.ExaKey != "" {
			req.Header.Set("Authorization", "Bearer "+f.ExaKey)
		}
		if resp, err = f.HTTP.Do(req); err != nil {
			return "", nil, err
		}
		wait, werr := strconv.Atoi(resp.Header.Get("Retry-After"))
		if resp.StatusCode == http.StatusTooManyRequests && (werr != nil || wait > 10) { // the free searches are used up
			resp.Body.Close()
			if werr != nil {
				wait = 600
			}
			rest(time.Duration(wait) * time.Second)
			return "", nil, ErrTired
		}
		if resp.StatusCode != http.StatusTooManyRequests || try == 3 {
			break
		}
		resp.Body.Close()
		select {
		case <-time.After(time.Duration(wait+try) * time.Second):
		case <-ctx.Done():
			return "", nil, ctx.Err()
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil, errors.New(resp.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return "", nil, err
	}
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) { // an event stream: the answer is its last event
		last := []byte(nil)
		for _, line := range bytes.Split(raw, []byte("\n")) {
			if d, ok := bytes.CutPrefix(line, []byte("data:")); ok {
				last = d
			}
		}
		raw = last
	}
	var got struct {
		Error  *struct{ Message string }
		Result struct {
			IsError bool
			Content []struct{ Text string }
			Data    json.RawMessage `json:"structuredContent"`
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		return "", nil, fmt.Errorf("unexpected answer: %w", err)
	}
	text := ""
	for _, c := range got.Result.Content {
		text += c.Text + "\n"
	}
	text = strings.TrimSpace(text)
	if got.Error != nil {
		return "", nil, errors.New(got.Error.Message)
	}
	if got.Result.IsError && strings.Contains(strings.ToLower(text), "rate limit") {
		rest(10 * time.Minute)
		return "", nil, ErrTired
	}
	if got.Result.IsError {
		return "", nil, errors.New(clip(oneLine(text), 120))
	}
	return text, got.Result.Data, nil
}

var (
	exaHit  = regexp.MustCompile(`(?m)^Title: (.*)\nURL: (\S+)$`)
	exaDate = regexp.MustCompile(`^\s*Published: (\d{4}-\d\d-\d\d)`)
)

func exaHits(text string) []hit {
	var out []hit
	at := exaHit.FindAllStringSubmatchIndex(text, -1)
	for i, m := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		h := hit{URL: text[m[4]:m[5]], Title: text[m[2]:m[3]], Text: strings.TrimRight(text[m[1]:end], "\n- ")}
		if d := exaDate.FindStringSubmatch(h.Text); d != nil {
			h.Date = d[1]
		}
		out = append(out, h)
	}
	return out
}

// ---------- people ----------

// findPeople adds people a web search says work there now. It returns how many.
func (f *Fetcher) findPeople(ctx context.Context, r *Research, q Query, home parsed) (int, error) {
	at := r.Company
	if r.Domain != "" {
		at += " (" + r.Domain + ")"
	}
	work := jobWords(q.Title)
	type ask struct {
		who, words string
		n          int
	}
	asks := []ask{{"recruiter or talent acquisition or human resources", "recruiter", 12}}
	if work != "" {
		asks = append(asks, ask{work + " who has worked there for 3 to 5 years,", work, 20}, ask{"manager or head of the team hiring a " + work, work + " manager", 8})
	}
	near := ""
	if q.Place != "" && !strings.Contains(strings.ToLower(q.Place), "remote") {
		near = " in " + clip(oneLine(q.Place), 60)
	}
	got, errs := make([][]hit, len(asks)), make([]error, len(asks))
	for i, a := range asks {
		got[i], errs[i] = f.search(ctx, "category:people "+a.who+" at "+at+near, `site:linkedin.com/in "`+r.Company+`" `+a.words, a.n)
	}

	// The company's own LinkedIn page tells it from others of the same name. When its site
	// does not link there, most of the people found by its name and domain show which it is.
	page := ""
	for _, l := range home.links {
		if s := companyPage(l.url); s != "" {
			page = s
			break
		}
	}
	var found []worker
	votes := map[string]int{}
	for _, same := range []func(a, b string) bool{sameName, sameCompany} {
		for _, hits := range got {
			for _, h := range hits {
				if w, ok := readWorker(h, r.Company, page, same); ok {
					found = append(found, w)
					votes[w.page]++
				}
			}
		}
		if len(found) > 0 { // else "Theobroma" may be "Theobroma Foods" there
			break
		}
	}
	if page == "" {
		for p, n := range votes {
			if p != "" && (n > votes[page] || page == "" || n == votes[page] && p < page) {
				page = p
			}
		}
	}
	before := len(r.People)
	for _, w := range found {
		if w.page != "" && page != "" && w.page != page {
			continue // the same name, another company
		}
		if q.School != "" && strings.Contains(strings.ToLower(w.text), strings.ToLower(q.School)) {
			w.Shared = q.School
		}
		w.Near = nearness(w.Place, q.Place)
		w.readProfile(w.text, r.Domain)
		r.Add(w.Person)
	}
	for _, err := range errs {
		if err == nil {
			return len(r.People) - before, nil
		}
	}
	return 0, errs[0]
}

type worker struct {
	Person
	page string // the LinkedIn page of the company they work at
	text string
}

var (
	profileURL  = regexp.MustCompile(`^https?://(?:[a-z]{2,3}\.)?linkedin\.com/in/([^/?#]+)`)
	companyURL  = regexp.MustCompile(`linkedin\.com/(?:company|school|showcase)/([^/?#)\s]+)`)
	linkRe      = regexp.MustCompile(`\[([^\]]+)\]\(([^)]*)\)`)
	placeRe     = regexp.MustCompile(`(?m)^([^\n#]{2,80}) \([A-Z]{2}\)$`)
	capitals    = regexp.MustCompile(`\p{Lu}{2,}`)
	currentRe   = regexp.MustCompile(`\s*\(Current\)\s*$`)
	seniorWords = regexp.MustCompile(`(?i)\([^)]*\)|\b(senior|sr|junior|jr|intern(ship)?|trainee|graduate|entry.level|staff|principal|lead|associate|remote|hybrid|full.?time|part.?time|contract|i{1,3}|iv|new grad|20\d\d)\b\.?`)
	otherScript = regexp.MustCompile(`^[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}\p{Thai}\p{Arabic}\p{Hebrew}\p{Devanagari}\p{Bengali}\p{Tamil}\p{Telugu}ー・\s]{2,30}$`)
)

var internRe = regexp.MustCompile(`(?i)\b(intern|internship|trainee|apprentice|working student|werkstudent)\b`)

// tidyName keeps the letters of a name and writes "REENA GONSALVES" the usual way.
func tidyName(name string) string {
	name = oneLine(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsMark(r) || strings.ContainsRune(" .'’-ー・", r) {
			return r
		}
		return -1
	}, name))
	if strings.ToUpper(name) == name && strings.ToLower(name) != name {
		name = capitals.ReplaceAllStringFunc(name, func(s string) string {
			r := []rune(s)
			return string(r[0]) + strings.ToLower(string(r[1:]))
		})
	}
	return name
}

func sameName(a, b string) bool { return plainName(a) != "" && plainName(a) == plainName(b) }

// nearness is 2 when somebody is in the job's own city, 1 when in its country.
func nearness(place, job string) int {
	city, _, _ := strings.Cut(job, ",")
	country := places.Of(job)
	switch {
	case place == "" || job == "":
	case len(city) > 3 && !strings.EqualFold(city, places.Title(country)) && strings.Contains(strings.ToLower(place), strings.ToLower(strings.TrimSpace(city))):
		return 2
	case country != "" && places.Of(place) == country:
		return 1
	}
	return 0
}

func companyPage(raw string) string {
	if m := companyURL.FindStringSubmatch(raw); m != nil {
		s, err := url.PathUnescape(m[1])
		if err != nil {
			s = m[1]
		}
		return strings.ToLower(s)
	}
	return ""
}

// jobWords is a job title without its level, its place or anything after a dash.
func jobWords(title string) string {
	title = seniorWords.ReplaceAllString(title, " ")
	if i := strings.IndexFunc(title, func(r rune) bool { return strings.ContainsRune(",|/:–—@", r) }); i > 3 {
		title = title[:i]
	}
	title, _, _ = strings.Cut(title, " - ")
	return clip(strings.Trim(oneLine(title), " -"), 60)
}

// readWorker reads a search result about a person: name, current job and profile link. ok is
// false unless it says that they work at this company now.
func readWorker(h hit, company, page string, same func(a, b string) bool) (worker, bool) {
	m := profileURL.FindStringSubmatch(h.URL)
	if m == nil {
		return worker{}, false
	}
	w := worker{text: h.Text}
	w.LinkedIn = "https://www.linkedin.com/in/" + m[1]
	w.From = []string{w.LinkedIn}
	w.Searched = true
	name, rest, dashed := strings.Cut(h.Title, " - ") // "Jo Lee - Chef - Acme | LinkedIn", or just the name
	name, _, _ = strings.Cut(name, " | ")
	name, _, _ = strings.Cut(name, ",") // "Jo Lee, PhD"
	w.Name = tidyName(name)
	if m := placeRe.FindStringSubmatch(clip(h.Text, 700)); m != nil {
		w.Place = clip(m[1], 60)
	}
	if !looksLikeName(w.Name) && !otherScript.MatchString(w.Name) {
		return worker{}, false
	}
	theirs := func(name, link string) bool {
		if p := companyPage(link); p != "" && page != "" {
			return p == page
		}
		return same(name, company)
	}
	jobs, inName, inLink := 0, "", ""
	found, trainee := false, false
	var stay []stint
	here := func(role string, current bool) { // one of their jobs at this company
		trainee = internRe.MatchString(role)
		if current && !found {
			found = true
			w.Role, w.page = clip(strings.Trim(role, " -"), 90), companyPage(inLink)
		}
	}
	for _, line := range strings.Split(h.Text, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "#### "): // one of several jobs at the company above
			jobs++
			if theirs(inName, inLink) {
				here(currentRe.ReplaceAllString(line[5:], ""), currentRe.MatchString(line))
			}
		case strings.HasPrefix(line, "### "):
			head := currentRe.ReplaceAllString(line[4:], "")
			inName, inLink = head, ""
			role := ""
			if l := linkRe.FindStringSubmatchIndex(head); l != nil {
				inName, inLink = head[l[2]:l[3]], head[l[4]:l[5]]
				role = strings.TrimSuffix(strings.TrimSpace(head[:l[0]]), " -")
			} else if i := strings.LastIndex(head, " - "); i > 0 {
				role, inName = head[:i], head[i+3:]
			}
			if role == "" {
				continue
			}
			jobs++
			if theirs(inName, inLink) {
				here(role, currentRe.MatchString(line))
			}
		default:
			if s, ok := readStint(line); ok && found && !trainee && theirs(inName, inLink) {
				stay = append(stay, s)
			}
		}
	}
	if found {
		w.Since = since(stay)
		return w, true
	}
	if jobs > 0 {
		return worker{}, false // their jobs are listed, and this company is not a current one
	}
	if dashed {
		rest, _, _ = strings.Cut(rest, " | ")
		if i := strings.LastIndex(rest, " at "); i > 0 && same(rest[i+4:], company) {
			w.Role = clip(oneLine(rest[:i]), 90)
			return w, true
		}
		parts := strings.Split(rest, " - ")
		if last := parts[len(parts)-1]; same(last, company) {
			if len(parts) > 1 {
				w.Role = clip(oneLine(parts[0]), 90)
			}
			return w, true
		}
	}
	return worker{}, false
}

// ---------- addresses ----------

// sellsRe marks a page that sells or works out addresses instead of publishing its own.
var sellsRe = regexp.MustCompile(`(?i)email (?:format|pattern|finder|lookup)|(?:find|verified|business) emails?\b|email (?:address(?:es)? )?(?:&|and) phone`)

// findAddresses looks for addresses at the company that public pages show, such as a speaker's
// page, a press release or a paper, and gives each to the person it names.
func (f *Fetcher) findAddresses(ctx context.Context, r *Research) {
	hits, err := f.search(ctx, `contact "@`+r.Domain+`": pages that show an email address of somebody at `+r.Company+`, for example recruiters, speakers, authors or press contacts`, `"@`+r.Domain+`" contact`, 10)
	if err != nil {
		return
	}
	var found []address
	for _, h := range hits {
		host := domainOfURL(h.URL)
		if brokers.MatchString(host) || sellsRe.MatchString(h.Title+" "+h.Text) || host == "github.com" || strings.HasSuffix(host, "github.io") {
			continue
		}
		for _, e := range emailRe.FindAllString(h.Text, 40) {
			e = strings.ToLower(e)
			if _, at, _ := strings.Cut(e, "@"); domainOf(at) == r.Domain && !notForThis.MatchString(e) {
				found = append(found, address{email: e, from: h.URL})
			}
		}
	}
	r.giveAddresses(found, nil)
	r.Inboxes = first(r.Inboxes, 3)
}

// ---------- the company's site, and what someone wrote ----------

// findSite looks for the company's own website by name.
func (f *Fetcher) findSite(ctx context.Context, company string) []string {
	hits, err := f.search(ctx, company+" official company website", company+" official website", 6)
	if err != nil {
		return nil
	}
	var out []string
	for _, h := range hits {
		u, err := url.Parse(h.URL)
		if err != nil || u.Hostname() == "" || banned(u.Hostname()) {
			continue
		}
		d := domainOf(u.Hostname())
		if label, _, _ := strings.Cut(d, "."); notASite[d] || jobHosts.MatchString(d) || !sameCompany(label, company) {
			continue
		}
		out = union(out, []string{"https://" + d + "/"})
	}
	return out
}

// writing finds an article, talk or interview by or with somebody whose own site is not known.
// The page has to name both them and the company, because others share their name.
func (f *Fetcher) writing(ctx context.Context, x Person, company string) []Page {
	hits, err := f.search(ctx, "article, talk or interview by "+x.Name+" of "+company, `"`+x.Name+`" "`+company+`" interview OR talk OR article`, 6)
	if err != nil {
		return nil
	}
	var urls []string
	for _, h := range hits {
		u, err := url.Parse(h.URL)
		if err != nil || banned(u.Hostname()) || notASite[domainOf(u.Hostname())] || !strings.Contains(strings.ToLower(h.Title+" "+h.Text), strings.ToLower(x.Name)) {
			continue
		}
		if brokers.MatchString(domainOf(u.Hostname())) {
			continue
		}
		urls = append(urls, h.URL)
	}
	var out []Page
	for _, p := range f.readAll(ctx, first(urls, 4)) {
		low := strings.ToLower(p.text)
		i := strings.Index(low, strings.ToLower(x.Name))
		if i < 0 || !strings.Contains(plainName(p.text), plainName(company)) || len(p.text) < 600 || len(out) == 2 {
			continue
		}
		page := Page{URL: p.url, Title: firstOf(p.title, x.Name), Kind: "names " + x.Name, Date: p.date, Text: clip(p.text, pageText)}
		if i > pageText-300 { // the part about them is further down
			from := strings.LastIndexByte(low[:i-200], '\n') + 1
			if from < len(p.text) && len(low) == len(p.text) {
				page.Text = clip(p.text[from:], pageText)
			}
		}
		for _, a := range p.authors {
			if personID(a.Name) == x.ID {
				page.Kind, page.Author = "person", x.Name
			}
		}
		out = append(out, page)
	}
	return out
}
