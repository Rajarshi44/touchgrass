package reach

import (
	"encoding/json"
	"encoding/xml"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// parsed is what one HTML page says.
type parsed struct {
	url     string
	title   string
	site    string // og:site_name
	date    string // YYYY-MM-DD
	authors []Person
	people  []Person // named with a role in the page's own structured data
	text    string
	links   []link
	feeds   []string
	doc     *html.Node
}

type link struct {
	url, text string
	node      *html.Node
}

func parse(pageURL, body string) parsed {
	p := parsed{url: pageURL}
	base, _ := url.Parse(pageURL)
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil || base == nil {
		return p
	}
	p.doc = doc
	var article, mainEl *html.Node
	walk(doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		switch n.Data {
		case "title":
			if p.title == "" {
				p.title = oneLine(inner(n))
			}
		case "base":
			if b, err := base.Parse(attr(n, "href")); err == nil && attr(n, "href") != "" {
				base = b
			}
		case "meta":
			k, v := strings.ToLower(firstOf(attr(n, "property"), attr(n, "name"))), strings.TrimSpace(attr(n, "content"))
			switch k {
			case "og:site_name":
				p.site = v
			case "og:title":
				if v != "" {
					p.title = v
				}
			case "author", "article:author", "twitter:creator":
				if looksLikeName(v) {
					p.authors = append(p.authors, Person{Name: v})
				}
			case "article:published_time", "date", "publish-date":
				p.date = firstOf(p.date, day(v))
			}
		case "link":
			if strings.Contains(attr(n, "rel"), "alternate") && (strings.Contains(attr(n, "type"), "rss") || strings.Contains(attr(n, "type"), "atom")) {
				if u := absolute(base, attr(n, "href")); u != "" {
					p.feeds = append(p.feeds, u)
				}
			}
		case "time":
			p.date = firstOf(p.date, day(attr(n, "datetime")))
		case "article":
			if article == nil {
				article = n
			}
		case "main":
			if mainEl == nil {
				mainEl = n
			}
		case "script":
			if strings.Contains(attr(n, "type"), "ld+json") {
				var v any
				if json.Unmarshal([]byte(inner(n)), &v) == nil {
					p.structured(v, false)
				}
			}
			return false
		case "a":
			if u := absolute(base, attr(n, "href")); u != "" {
				p.links = append(p.links, link{u, oneLine(firstOf(textOf(n), attr(n, "aria-label"), attr(n, "title"))), n})
			}
			if strings.Contains(attr(n, "rel"), "author") && looksLikeName(oneLine(textOf(n))) {
				p.authors = append(p.authors, Person{Name: oneLine(textOf(n))})
			}
		}
		return true
	})
	p.text = textOf(doc)
	for _, n := range []*html.Node{mainEl, article} { // the page without its menus, when it says where that is
		if n != nil {
			if t := textOf(n); len(t) > 400 {
				p.text = t
			}
		}
	}
	return p
}

// structured reads schema.org data: people with their job titles, and who wrote an article.
func (p *parsed) structured(v any, author bool) {
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			p.structured(x, author)
		}
	case map[string]any:
		typ := asString(t["@type"])
		if strings.EqualFold(typ, "Person") || author && t["name"] != nil && !strings.EqualFold(typ, "Organization") {
			x := Person{Name: oneLine(asString(t["name"])), Role: clip(oneLine(asString(t["jobTitle"])), 80)}
			for _, u := range append(asStrings(t["sameAs"]), asString(t["url"])) {
				x.addLink(u, domainOfURL(p.url))
			}
			if looksLikeName(x.Name) {
				if author {
					p.authors = append(p.authors, x)
				} else if x.Role != "" {
					p.people = append(p.people, x)
				}
			}
			return
		}
		p.date = firstOf(p.date, day(asString(t["datePublished"])))
		for k, x := range t {
			switch x.(type) {
			case map[string]any, []any:
				p.structured(x, k == "author" || k == "creator")
			}
		}
	}
}

// ---------- blog feeds ----------

// Post is an entry of a blog feed.
type Post struct {
	URL, Title, Summary, Author, Date string
}

type feedXML struct {
	Items   []feedItem `xml:"channel>item"`
	RDF     []feedItem `xml:"item"`
	Entries []struct {
		Title   string `xml:"title"`
		Updated string `xml:"updated"`
		Pub     string `xml:"published"`
		Summary string `xml:"summary"`
		Content string `xml:"content"`
		Author  string `xml:"author>name"`
		Links   []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

type feedItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	Desc    string `xml:"description"`
	Date    string `xml:"pubDate"`
	Creator string `xml:"creator"`
	Author  string `xml:"author"`
}

func parseFeed(feedURL, body string) []Post {
	var f feedXML
	d := xml.NewDecoder(strings.NewReader(body))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	if d.Decode(&f) != nil {
		return nil
	}
	base, err := url.Parse(feedURL)
	if err != nil {
		return nil
	}
	var out []Post
	add := func(u, title, summary, author, date string) {
		u = absolute(base, strings.TrimSpace(u))
		title = oneLine(textutil.HTMLToText(title))
		if u == "" || title == "" {
			return
		}
		author = oneLine(author)
		if i := strings.IndexByte(author, '('); i > 0 && strings.Contains(author[:i], "@") { // "jo@acme.com (Jo Lee)"
			author = strings.Trim(author[i:], "() ")
		}
		if !looksLikeName(author) {
			author = ""
		}
		out = append(out, Post{u, title, clip(oneLine(textutil.HTMLToText(summary)), 400), author, day(date)})
	}
	for _, x := range append(f.Items, f.RDF...) {
		add(x.Link, x.Title, x.Desc, firstOf(x.Creator, x.Author), x.Date)
	}
	for _, e := range f.Entries {
		href := ""
		for _, l := range e.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				href = firstOf(href, l.Href)
			}
		}
		add(href, e.Title, firstOf(e.Summary, e.Content), e.Author, firstOf(e.Pub, e.Updated))
	}
	return out
}

// ---------- small helpers ----------

func walk(n *html.Node, f func(*html.Node) bool) {
	if !f(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, f)
	}
}

func attr(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if a.Key == k {
			return a.Val
		}
	}
	return ""
}

// inner is the raw text inside a node (for title and script).
func inner(n *html.Node) string {
	var b strings.Builder
	walk(n, func(x *html.Node) bool {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
		return true
	})
	return b.String()
}

var lineTags = map[string]bool{"p": true, "div": true, "br": true, "li": true, "ul": true, "ol": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "tr": true, "td": true, "section": true, "article": true, "header": true, "footer": true, "figcaption": true, "figure": true,
	"blockquote": true, "pre": true, "hr": true, "dt": true, "dd": true, "a": false}

// textOf is the readable text of a node, one block per line.
func textOf(n *html.Node) string {
	var b strings.Builder
	var last rune
	var rec func(*html.Node)
	rec = func(x *html.Node) {
		if x.Type == html.TextNode {
			t := strings.ReplaceAll(x.Data, "\n", " ")
			// Two styled spans with nothing between them are two lines: "Jo LeeFounder".
			if r, _ := utf8.DecodeRuneInString(t); unicode.IsUpper(r) && unicode.IsLower(last) {
				b.WriteString("\n")
			}
			b.WriteString(t)
			last, _ = utf8.DecodeLastRuneInString(t)
			return
		}
		if x.Type == html.ElementNode {
			switch x.Data {
			case "script", "style", "noscript", "svg", "template", "head", "iframe", "nav":
				return
			}
			if lineTags[x.Data] {
				b.WriteString("\n")
				last = 0
			}
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			rec(c)
		}
		if x.Type == html.ElementNode && lineTags[x.Data] {
			b.WriteString("\n")
			last = 0
		}
	}
	rec(n)
	return textutil.Tidy(b.String())
}

func absolute(base *url.URL, href string) string {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") {
		return ""
	}
	u, err := base.Parse(href)
	if err != nil {
		return ""
	}
	if u.Scheme == "mailto" {
		return u.String()
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	u.Fragment = ""
	return u.String()
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		if len(t) > 0 {
			return asString(t[0])
		}
	}
	return ""
}

func asStrings(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		var out []string
		for _, x := range t {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func firstOf(xs ...string) string {
	for _, x := range xs {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}

// day reads the date out of the formats pages and feeds use.
func day(s string) string {
	s = strings.TrimSpace(s)
	for _, f := range []string{time.RFC3339, time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "January 2, 2006", "Jan 2, 2006"} {
		if t, err := time.Parse(f, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	if len(s) >= 10 {
		if _, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return s[:10]
		}
	}
	return ""
}

// notInNames are words that show a capitalised phrase is not somebody's name.
var notInNames = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the our we us you your meet join team teams about contact careers career jobs job blog news press privacy policy terms service
		services company product products platform engineering engineer engineers software design designer marketing sales operations finance people head chief officer
		director manager lead leader leadership vp president founder founders cofounder ceo cto coo cfo cpo board advisor investors investor recruiter talent partner
		open source learn more read view see all get started sign log in up out book demo request pricing docs documentation support help center resources customers
		case studies study privacy security status home hello welcome why how what when where who new york san francisco los angeles london berlin india united states
		kingdom remote office offices inc llc ltd gmbh corp labs technologies systems ai data cloud web mobile full stack senior junior staff principal intern
		internship and of for with to at by from on is are a an linkedin twitter github facebook instagram youtube copyright rights reserved cookie cookies
		admin editor guest author staff writer global general managing executive assistant associate analyst scientist research student community developer relations`) {
		notInNames[w] = true
	}
}

// looksLikeName says whether s reads as one person's name, in any script that has capitals.
func looksLikeName(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 4 || len([]rune(s)) > 40 || strings.ContainsAny(s, "0123456789@/|:;!?&+()[]{}<>\"_#=") {
		return false
	}
	words := strings.Fields(strings.ReplaceAll(s, ",", ""))
	if len(words) < 2 || len(words) > 4 {
		return false
	}
	caps := 0
	for _, w := range words {
		if notInNames[strings.ToLower(strings.Trim(w, ".'’"))] {
			return false
		}
		r := []rune(w)
		if unicode.IsUpper(r[0]) {
			caps++
		} else if !nameParticle[strings.ToLower(w)] {
			return false
		}
		if len(r) > 3 && strings.ToUpper(w) == w { // "ABOUT ACME"
			return false
		}
	}
	return caps >= 2
}

var nameParticle = map[string]bool{"van": true, "von": true, "de": true, "der": true, "den": true, "del": true, "della": true, "da": true, "di": true, "dos": true, "du": true, "la": true, "le": true, "bin": true, "ibn": true, "al": true, "el": true, "ten": true, "ter": true}

var roleRe = regexp.MustCompile(`(?i)\b(founder|co-?founder|founding|ceo|cto|coo|cfo|cpo|cmo|cio|ciso|chief|president|vp|vice president|head of|director|manager|lead|engineer|developer|scientist|researcher|designer|architect|recruit\w*|talent|people (ops|operations|partner)|human resources?|hr\b|analyst|marketing|sales|counsel|legal|operations|product|partner|advisor|devrel|developer (advocate|relations)|sre|support|success|editor|writer|intern)\b`)
