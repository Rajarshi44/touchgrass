package ats

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Hiring systems used mostly outside the United States, plus a few American ones. Each has a
// public list of a company's open jobs: a feed, or the careers page itself. All of them are
// read the same way, so one type does it and a table says what differs.

// worldBoard is one system. Where the list has no job texts, Describe reads the job's own page.
type worldBoard struct {
	name  string
	host  string                                            // jobs live on <board>.host, or on host itself when it has no leading dot
	list  func(board string, page int) string               // address of a page of the list
	pages int                                               // most pages to read; 0 = there is only one
	read  func(at *url.URL, body []byte) ([]Posting, error) // the jobs on it
	html  bool                                              // read from a page made for people: an empty answer proves nothing
	part  string                                            // class or id of the job text, for pages without schema.org data
	job   func(seg []string) (board, id string)             // what a path says, for links people paste
	who   *regexp.Regexp                                    // finds the employer's own name on the page of the list
	text  bool                                              // the list has the whole text of every job
	index bool                                              // light enough to read in bulk
}

func (b *worldBoard) Name() string { return b.name }

// employer is the name the employer gives itself on its page, or "".
func (b *worldBoard) employer(body []byte) string {
	if b.who == nil {
		return ""
	}
	m := b.who.FindSubmatch(body)
	if m == nil {
		return ""
	}
	name := textutil.Tidy(html.UnescapeString(string(m[1])))
	if n := len([]rune(name)); n < 2 || n > 80 || strings.HasSuffix(name, "...") || strings.HasSuffix(name, "…") {
		return ""
	}
	return name
}

func (b *worldBoard) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var out []Posting
	seen := map[string]bool{}
	for page := 1; ; page++ {
		link := b.list(board, page)
		at, err := url.Parse(link)
		if err != nil {
			return nil, fmt.Errorf("%s: %q is not a board name", b.name, board)
		}
		if page > 1 {
			if err := wait(ctx, publicGap); err != nil {
				return out, ErrPart
			}
		}
		body, err := c.GetBytes(ctx, link)
		var jobs []Posting
		if err == nil {
			jobs, err = b.read(at, body)
		}
		if err != nil {
			if page > 1 {
				return out, ErrPart
			}
			return nil, fmt.Errorf("%s %s: %w", b.name, board, err)
		}
		if page == 1 && (company == "" || company == prettyBoard(board)) {
			company = firstNonEmptyStr(b.employer(body), company) // better than a name guessed from the address
		}
		before := len(out)
		for _, p := range jobs {
			p.Title = textutil.Tidy(p.Title)
			if p.ExternalID == "" || p.Title == "" || p.URL == "" || seen[p.ExternalID] {
				continue
			}
			seen[p.ExternalID] = true
			p.Source, p.Board = b.name, board
			if p.Company == "" || company != "" && company != prettyBoard(board) {
				p.Company = company
			}
			if p.ApplyURL == "" {
				p.ApplyURL = p.URL
			}
			p.Location = textutil.Tidy(p.Location)
			p.Remote = p.Remote || isRemote(p.Location, p.Title)
			out = append(out, p)
		}
		switch {
		case len(out) == before && b.html && page == 1:
			return nil, ErrPart // no jobs, or a page that has changed
		case len(out) == before || b.pages <= 1:
			return out, nil
		case page == b.pages || ctx.Value(probeKey{}) != nil:
			return out, ErrPart
		}
	}
}

// Describe reads the job's own page: its schema.org data, or the part that holds the text.
func (b *worldBoard) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	if b.text {
		list, err := b.List(ctx, c, p.Board, "")
		for _, j := range list {
			if j.ExternalID == p.ExternalID || j.URL == p.URL {
				return j.Description, nil
			}
		}
		if err == nil {
			err = ErrNotFound
		}
		return "", err
	}
	final, body, err := openPage(ctx, c, p.URL)
	if err != nil {
		return "", err
	}
	if p.ExternalID != "" && strings.Contains(p.URL, p.ExternalID) && !strings.Contains(final.String(), p.ExternalID) {
		return "", ErrNotFound // a closed job sends the visitor to the list
	}
	for _, m := range ldJSON.FindAllStringSubmatch(body, -1) {
		if jp, ok := parseJobPosting(m[1]); ok && jp.Description != "" {
			if jp.Location != "" {
				return PlaceMark + jp.Location + "\n\n" + jp.Description, nil
			}
			return jp.Description, nil
		}
	}
	if b.name == "zoho" {
		if text := zohoText(body); text != "" {
			return text, nil
		}
	}
	if b.part != "" {
		if doc, err := xhtml.Parse(strings.NewReader(body)); err == nil {
			if text := partText(doc, b.part); text != "" {
				return text, nil
			}
		}
	}
	return "", fmt.Errorf("the %s page shows no job description", b.name)
}

// ---------- reading pages ----------

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// partNode finds the first element below n with one of these classes (or as its id).
func partNode(n *xhtml.Node, names ...string) *xhtml.Node {
	for _, name := range names {
		for d := range n.Descendants() {
			if d.Type != xhtml.ElementNode {
				continue
			}
			if attr(d, "id") == name || strings.Contains(" "+strings.Join(strings.Fields(attr(d, "class")), " ")+" ", " "+name+" ") {
				return d
			}
		}
	}
	return nil
}

func partText(n *xhtml.Node, names ...string) string {
	if d := partNode(n, names...); d != nil {
		return strings.TrimSpace(nodeText(d))
	}
	return ""
}

// tagText is the text of the first element of a kind.
func tagText(n *xhtml.Node, tag string) string {
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && d.Data == tag {
			if t := flat(d); t != "" {
				return t
			}
		}
	}
	return ""
}

// flat is the plain text of an element on one line, without marks for lists and tables.
func flat(n *xhtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == xhtml.TextNode && d.Parent != nil && d.Parent.Data != "style" && d.Parent.Data != "script" {
			b.WriteString(d.Data + " ")
		}
	}
	return strings.Trim(strings.Join(strings.Fields(b.String()), " "), " ,")
}

func partFlat(n *xhtml.Node, names ...string) string {
	if d := partNode(n, names...); d != nil {
		return flat(d)
	}
	return ""
}

// oneLine is the first line of a text.
func oneLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(s)
}

// card is one job in a list page: its link, and the box around it that has no other job's link.
type card struct {
	id, link, text string // text of the link itself
	box            *xhtml.Node
}

// cards finds the jobs a page links. re matches a path; its first group is the job's id.
func cards(at *url.URL, body []byte, re *regexp.Regexp) ([]card, error) {
	doc, err := xhtml.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	idOf := map[*xhtml.Node]string{}
	var out []card
	where := map[string]int{}
	for n := range doc.Descendants() {
		if n.Type != xhtml.ElementNode || n.Data != "a" {
			continue
		}
		u, err := at.Parse(strings.TrimSpace(attr(n, "href")))
		if err != nil || !strings.EqualFold(u.Host, at.Host) {
			continue
		}
		m := re.FindStringSubmatch(u.Path)
		if m == nil {
			continue
		}
		idOf[n] = m[1]
		text := flat(n)
		if i, ok := where[m[1]]; ok {
			if out[i].text == "" {
				out[i].text = text
			}
			continue
		}
		where[m[1]] = len(out)
		u.RawQuery, u.Fragment = "", ""
		out = append(out, card{id: m[1], link: u.String(), text: text, box: n})
	}
	// Which boxes hold links of more than one job?
	owner := map[*xhtml.Node]string{}
	for n, id := range idOf {
		for p := n; p != nil; p = p.Parent {
			if was, ok := owner[p]; ok && was != id {
				owner[p] = "*"
			} else {
				owner[p] = id
			}
		}
	}
	for i := range out {
		for p := out[i].box.Parent; p != nil && owner[p] == out[i].id && p.Data != "body"; p = p.Parent {
			out[i].box = p
		}
	}
	return out, nil
}

// fromCards turns the cards of a page into postings; fill adds what the box says.
func fromCards(re *regexp.Regexp, fill func(k card, p *Posting)) func(*url.URL, []byte) ([]Posting, error) {
	return func(at *url.URL, body []byte) ([]Posting, error) {
		ks, err := cards(at, body, re)
		if err != nil {
			return nil, err
		}
		out := make([]Posting, 0, len(ks))
		for _, k := range ks {
			p := Posting{ExternalID: k.id, URL: k.link, Title: k.text}
			fill(k, &p)
			out = append(out, p)
		}
		return out, nil
	}
}

// beside is the text next to an icon with this name.
func beside(n *xhtml.Node, icon string) string {
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && d.Data == "svg" && attr(d, "name") == icon && d.Parent != nil {
			return flat(d.Parent)
		}
	}
	return ""
}

// ---------- reading feeds ----------

// feedItem has the parts that RSS and Atom job feeds use, whatever their namespace.
type feedItem struct {
	Title    string `xml:"title"`
	Link     string `xml:"link"`
	Guid     string `xml:"guid"`
	ID       string `xml:"id"`
	Text     string `xml:"description"`
	Content  string `xml:"encoded"`
	Body     string `xml:"content"`
	Date     string `xml:"pubDate"`
	Updated  string `xml:"updated"`
	Creator  string `xml:"creator"`
	Company  string `xml:"company"`
	City     string `xml:"locationCity"`
	State    string `xml:"locationState"`
	Country  string `xml:"locationCountry"`
	Location struct {
		Name string `xml:"name"`
		Text string `xml:",chardata"`
	} `xml:"location"`
	Low   string `xml:"min_salary"`
	High  string `xml:"max_salary"`
	Model string `xml:"work_model"`
}

func (it feedItem) posted() *time.Time {
	for _, s := range []string{it.Date, it.Updated} {
		s = strings.TrimSpace(s)
		for _, layout := range []string{time.RFC1123Z, time.RFC1123, "Mon, 02 Jan 2006 15:04:05 Z", "Mon, 2 Jan 2006 15:04:05 -0700"} {
			if t, err := time.Parse(layout, s); err == nil {
				return &t
			}
		}
		if t := parseTime(s); t != nil {
			return t
		}
	}
	return nil
}

func (it feedItem) place() string {
	if s := joinNonEmpty(", ", it.City, it.State, it.Country); s != "" {
		return s
	}
	if s := strings.TrimSpace(it.Location.Name); s != "" {
		return s
	}
	return strings.TrimSpace(it.Location.Text)
}

// text is the longest text the feed gives for the job.
func (it feedItem) text() string {
	best := ""
	for _, s := range []string{it.Text, it.Content, it.Body} {
		if len(s) > len(best) {
			best = s
		}
	}
	return textutil.HTMLToText(best)
}

var atomLink = regexp.MustCompile(`<link([^>]*)>\s*</link>|<link([^>]*)/>`)
var hrefOf = regexp.MustCompile(`href="([^"]+)"`)

// feedItems reads RSS 2.0 or Atom.
func feedItems(body []byte) ([]feedItem, error) {
	// Atom keeps the address in an attribute; as text both kinds read the same.
	body = atomLink.ReplaceAllFunc(body, func(m []byte) []byte {
		if h := hrefOf.FindSubmatch(m); h != nil {
			return []byte("<link>" + string(h[1]) + "</link>")
		}
		return m
	})
	var f struct {
		XMLName xml.Name
		Items   []feedItem `xml:"channel>item"`
		Entries []feedItem `xml:"entry"`
	}
	d := xml.NewDecoder(strings.NewReader(string(body)))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	if err := d.Decode(&f); err != nil {
		return nil, fmt.Errorf("unexpected feed: %w", err)
	}
	if n := f.XMLName.Local; n != "rss" && n != "feed" {
		return nil, errors.New("the answer is not a feed")
	}
	return append(f.Items, f.Entries...), nil
}

// fromFeed reads a company's feed. id finds the job's id in its address.
func fromFeed(id *regexp.Regexp, fill func(it feedItem, p *Posting)) func(*url.URL, []byte) ([]Posting, error) {
	return func(_ *url.URL, body []byte) ([]Posting, error) {
		items, err := feedItems(body)
		if err != nil {
			return nil, err
		}
		var out []Posting
		for _, it := range items {
			link := strings.TrimSpace(it.Link)
			m := id.FindStringSubmatch(link)
			if m == nil {
				continue
			}
			p := Posting{ExternalID: m[1], URL: link, Title: textutil.HTMLToText(it.Title), Location: it.place(), PostedAt: it.posted(), Description: it.text()}
			if fill != nil {
				fill(it, &p)
			}
			out = append(out, p)
		}
		return out, nil
	}
}

func fromJSON[T any](make func(at *url.URL, v T) []Posting) func(*url.URL, []byte) ([]Posting, error) {
	return func(at *url.URL, body []byte) ([]Posting, error) {
		var v T
		if err := json.Unmarshal(body, &v); err != nil {
			return nil, fmt.Errorf("unexpected reply: %w", err)
		}
		return make(at, v), nil
	}
}

// inPage takes a JSON value that starts right after mark out of a page.
func inPage(body []byte, mark string, v any) error {
	_, rest, ok := strings.Cut(string(body), mark)
	if !ok {
		return errors.New("the page has no job list")
	}
	return json.NewDecoder(strings.NewReader(rest)).Decode(v)
}

// ---------- the systems ----------

// sub is a system that gives every company its own subdomain.
func sub(host, path string) func(string, int) string {
	return func(board string, _ int) string { return "https://" + board + host + path }
}

// after returns the part of a path that follows a word.
func after(word string) func([]string) (string, string) {
	return func(seg []string) (string, string) {
		for i := range seg {
			if seg[i] == word && i+1 < len(seg) {
				return "", seg[i+1]
			}
		}
		return "", ""
	}
}

var numbers = regexp.MustCompile(`\d+`)

// paged adds ?page=2 and so on.
func paged(link string, page int) string {
	if page > 1 {
		return link + "?page=" + strconv.Itoa(page)
	}
	return link
}

func region(name, state, country string) string { return joinNonEmpty(", ", name, state, country) }

type zohoJob struct {
	ID      string `json:"id"`
	Title   string `json:"Posting_Title"`
	Name    string `json:"Job_Opening_Name"`
	City    string `json:"City"`
	State   string `json:"State"`
	Country string `json:"Country"`
	Remote  bool   `json:"Remote_Job"`
	Opened  string `json:"Date_Opened"`
	Text    string `json:"Job_Description"`
}

// zohoHost: boards are on zohorecruit.com, or on .in, .eu and so on: "acme.in".
func zohoHost(board string) string {
	name, land, ok := strings.Cut(board, ".")
	if !ok {
		land = "com"
	}
	return "https://" + name + ".zohorecruit." + land
}

func readZoho(at *url.URL, body []byte) ([]Posting, error) {
	doc, err := xhtml.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	var out []Posting
	for n := range doc.Descendants() {
		if n.Type != xhtml.ElementNode || n.Data != "input" || !strings.Contains(attr(n, "value"), `"Posting_Title"`) {
			continue
		}
		var jobs []zohoJob
		if json.Unmarshal([]byte(attr(n, "value")), &jobs) != nil {
			continue
		}
		for _, j := range jobs {
			title := j.Title
			if title == "" {
				title = j.Name
			}
			if j.ID == "" {
				continue
			}
			out = append(out, Posting{ExternalID: j.ID, Title: title, Location: region(j.City, j.State, j.Country), Remote: j.Remote, PostedAt: parseTime(j.Opened),
				URL: "https://" + at.Host + "/jobs/Careers/" + j.ID, Description: textutil.HTMLToText(j.Text)})
		}
	}
	return out, nil
}

var scriptEscape = regexp.MustCompile(`\\(x[0-9A-Fa-f]{2}|u[0-9A-Fa-f]{4}|.)`)

// zohoText finds the job's text on its own page: JSON inside a script's string.
func zohoText(body string) string {
	_, rest, ok := strings.Cut(body, `Job_Description\x22:\x22`)
	if !ok {
		return ""
	}
	rest = scriptEscape.ReplaceAllStringFunc(rest[:min(len(rest), 200<<10)], func(m string) string {
		if len(m) > 2 {
			n, _ := strconv.ParseInt(m[2:], 16, 32)
			return string(rune(n))
		}
		return m[1:]
	})
	var html string
	if json.NewDecoder(strings.NewReader(`"`+rest)).Decode(&html) != nil {
		return ""
	}
	return textutil.HTMLToText(html)
}

type comeetJob struct {
	UID      string `json:"uid"`
	Name     string `json:"name"`
	Page     string `json:"url_comeet_hosted_page"`
	Updated  string `json:"time_updated"`
	Location struct {
		Name    string `json:"name"`
		City    string `json:"city"`
		Country string `json:"country"`
		Remote  bool   `json:"is_remote"`
	} `json:"location"`
	Fields struct {
		Details []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"details"`
	} `json:"custom_fields"`
}

func readComeet(_ *url.URL, body []byte) ([]Posting, error) {
	var jobs []comeetJob
	if err := inPage(body, "COMPANY_POSITIONS_DATA = ", &jobs); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range jobs {
		var text []string
		for _, d := range j.Fields.Details {
			if t := textutil.HTMLToText(d.Value); t != "" {
				text = append(text, d.Name+"\n"+t)
			}
		}
		out = append(out, Posting{ExternalID: j.UID, Title: j.Name, URL: j.Page, Location: j.Location.Name, Remote: j.Location.Remote,
			PostedAt: parseTime(j.Updated), Description: strings.Join(text, "\n\n")})
	}
	return out, nil
}

func readPaylocity(at *url.URL, body []byte) ([]Posting, error) {
	var data struct {
		Jobs []struct {
			ID        int64  `json:"JobId"`
			Title     string `json:"JobTitle"`
			Published string `json:"PublishedDate"`
			Internal  bool   `json:"IsInternal"`
			Remote    bool   `json:"IsRemote"`
			Place     string `json:"LocationName"`
			Location  struct {
				City    string `json:"City"`
				State   string `json:"State"`
				Country string `json:"Country"`
			} `json:"JobLocation"`
		} `json:"Jobs"`
	}
	if err := inPage(body, "window.pageData = ", &data); err != nil {
		return nil, err
	}
	company := ""
	if m := titleTag.FindSubmatch(body); m != nil { // "Acme Inc - All Available Jobs"
		company, _, _ = strings.Cut(textutil.HTMLToText(string(m[1])), " - ")
		if notAName.MatchString(company) {
			company = ""
		}
	}
	var out []Posting
	for _, j := range data.Jobs {
		if j.Internal {
			continue
		}
		loc := region(j.Location.City, j.Location.State, strings.Replace(j.Location.Country, "USA", "United States", 1))
		if loc == "" {
			loc = j.Place
		}
		id := strconv.FormatInt(j.ID, 10)
		out = append(out, Posting{ExternalID: id, Title: j.Title, Company: company, Location: loc, Remote: j.Remote, PostedAt: parseTime(j.Published),
			URL: "https://" + at.Host + "/Recruiting/Jobs/Details/" + id})
	}
	return out, nil
}

// readTalentio reads the list a Japanese careers page keeps in an attribute.
func readTalentio(_ *url.URL, body []byte) ([]Posting, error) {
	doc, err := xhtml.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	type page struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		URL  string `json:"publishedUrl"`
	}
	var out []Posting
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, x := range v {
				walk(x)
			}
		case map[string]any:
			if link, _ := v["publishedUrl"].(string); strings.Contains(link, "/pages/") {
				raw, _ := json.Marshal(v)
				var j page
				if json.Unmarshal(raw, &j) == nil && j.ID != 0 {
					out = append(out, Posting{ExternalID: strconv.FormatInt(j.ID, 10), Title: j.Name, URL: j.URL, Location: inJapan})
				}
				return
			}
			for _, x := range v {
				walk(x)
			}
		}
	}
	for n := range doc.Descendants() {
		for _, a := range n.Attr {
			if strings.Contains(a.Val, `"publishedUrl"`) {
				var v any
				if json.Unmarshal([]byte(a.Val), &v) == nil {
					walk(v)
				}
			}
		}
	}
	return out, nil
}

// inJapan stands where a Japanese list names no place; the job's own page has the address.
const inJapan = "Japan (see the posting)"

type easyVacancies struct {
	List []struct {
		ID       string `xml:"id,attr"`
		Start    string `xml:"date_start,attr"`
		Versions []struct {
			Title    string `xml:"Title"`
			Heading  string `xml:"TitleHeading"`
			Location string `xml:"Location"`
			Country  []struct {
				Name string `xml:"name,attr"`
			} `xml:"Region>Country"`
		} `xml:"Versions>Version"`
		Departments []struct {
			URL string `xml:"VacancyURL"`
		} `xml:"Departments>Department"`
	} `xml:"Vacancy"`
}

func readEasycruit(_ *url.URL, body []byte) ([]Posting, error) {
	var v easyVacancies
	if err := xml.Unmarshal(body, &v); err != nil {
		return nil, fmt.Errorf("unexpected reply: %w", err)
	}
	var out []Posting
	for _, j := range v.List {
		if len(j.Versions) == 0 || len(j.Departments) == 0 {
			continue
		}
		x := j.Versions[0]
		loc := x.Location
		for _, c := range x.Country {
			loc = joinNonEmpty(", ", loc, c.Name)
		}
		out = append(out, Posting{ExternalID: j.ID, Title: x.Title, Location: loc, URL: j.Departments[0].URL, PostedAt: parseTime(j.Start)})
	}
	return out, nil
}

type traffitJob struct {
	ID      int64          `json:"id"`
	URL     string         `json:"url"`
	Start   string         `json:"valid_start"`
	Options map[string]any `json:"options"`
	Advert  struct {
		Name   string `json:"name"`
		Values []struct {
			Field string `json:"field_id"`
			Value any    `json:"value"`
		} `json:"values"`
		Locations []json.RawMessage `json:"locations"`
	} `json:"advert"`
}

func readTraffit(_ *url.URL, jobs []traffitJob) []Posting {
	var out []Posting
	for _, j := range jobs {
		p := Posting{ExternalID: strconv.FormatInt(j.ID, 10), Title: j.Advert.Name, URL: j.URL, PostedAt: parseTime(j.Start)}
		p.Remote = j.Options["remote"] == "1"
		var where, text []string
		for _, raw := range j.Advert.Locations {
			var l struct {
				City    string `json:"locality"`
				Region  string `json:"region1"`
				Country string `json:"country"`
			}
			if json.Unmarshal(raw, &l) == nil {
				where = append(where, region(l.City, "", l.Country))
			}
		}
		for _, v := range j.Advert.Values {
			s, _ := v.Value.(string)
			if v.Field == "geolocation" && len(where) == 0 && s != "" {
				var l struct {
					City    string `json:"locality"`
					Country string `json:"country"`
				}
				if json.Unmarshal([]byte(s), &l) == nil {
					where = append(where, region(l.City, "", l.Country))
				}
				continue
			}
			if t := textutil.HTMLToText(s); len(t) > 40 {
				text = append(text, t)
			}
		}
		p.Location, p.Description = joinNonEmpty("; ", where...), strings.Join(text, "\n\n")
		out = append(out, p)
	}
	return out
}

type dvinciJob struct {
	ID       int64  `json:"id"`
	Position string `json:"position"`
	URL      string `json:"jobPublicationURL"`
	Start    string `json:"startDate"`
	Intro    string `json:"introduction"`
	Tasks    string `json:"tasks"`
	Profile  string `json:"profile"`
	Offer    string `json:"weOffer"`
	Closing  string `json:"closingText"`
	Opening  struct {
		Location  string `json:"location"`
		Salary    string `json:"salaryRange"`
		Created   string `json:"createdDate"`
		Locations []struct {
			Name    string `json:"name"`
			Country struct {
				Name string `json:"name"`
			} `json:"country"`
			Address struct {
				City string `json:"city"`
			} `json:"address"`
		} `json:"locations"`
	} `json:"jobOpening"`
}

func readDvinci(_ *url.URL, jobs []dvinciJob) []Posting {
	var out []Posting
	for _, j := range jobs {
		var where []string
		for _, l := range j.Opening.Locations {
			city := l.Address.City
			if city == "" {
				city = l.Name
			}
			where = append(where, region(city, "", l.Country.Name))
		}
		if len(where) == 0 {
			where = []string{j.Opening.Location}
		}
		out = append(out, Posting{ExternalID: strconv.FormatInt(j.ID, 10), Title: j.Position, URL: j.URL, Location: joinNonEmpty("; ", where...),
			Salary: j.Opening.Salary, PostedAt: parseTime(j.Opening.Created),
			Description: textutil.HTMLToText(strings.Join([]string{j.Intro, j.Tasks, j.Profile, j.Offer, j.Closing}, "<br>"))})
	}
	return out
}

type hireHiveList struct {
	Jobs []struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Location  string `json:"location"`
		State     string `json:"stateCode"`
		Salary    string `json:"salary"`
		URL       string `json:"hostedUrl"`
		Published int64  `json:"publishedDate"`
		Country   struct {
			Name string `json:"name"`
		} `json:"country"`
		Text struct {
			HTML string `json:"html"`
		} `json:"description"`
	} `json:"jobs"`
}

func readHireHive(_ *url.URL, v hireHiveList) []Posting {
	var out []Posting
	for _, j := range v.Jobs {
		out = append(out, Posting{ExternalID: strconv.FormatInt(j.ID, 10), Title: j.Title, URL: j.URL, Location: region(j.Location, j.State, j.Country.Name),
			Salary: j.Salary, PostedAt: unixTime(j.Published), Description: textutil.HTMLToText(j.Text.HTML)})
	}
	return out
}

// shortDate reads "30.12.26".
func shortDate(s string) *time.Time {
	if t, err := time.Parse("02.01.06", strings.TrimSpace(s)); err == nil {
		return &t
	}
	return nil
}

var worldBoards = []*worldBoard{
	{name: "traffit", text: true, host: ".traffit.com", list: sub(".traffit.com", "/public/job_posts/published"), read: fromJSON(readTraffit), index: true},
	{name: "dvinci", text: true, host: ".dvinci-hr.com", list: sub(".dvinci-hr.com", "/jobPublication/list.json"), read: fromJSON(readDvinci), index: true, job: after("jobs")},
	{name: "hirehive", text: true, host: ".hirehive.com", pages: 20, read: fromJSON(readHireHive), index: true,
		list: func(b string, page int) string {
			return fmt.Sprintf("https://%s.hirehive.com/api/v1/jobs?skip=%d", b, (page-1)*30)
		}},
	{name: "easycruit", host: ".easycruit.com", list: sub(".easycruit.com", "/export/xml/vacancy/list.xml"), read: readEasycruit, part: "jd-description", index: true, job: after("vacancy")},
	{name: "homerun", text: true, host: ".homerun.co", list: func(b string, _ int) string { return "https://feed.homerun.co/" + b }, index: true,
		read: fromFeed(regexp.MustCompile(`^https?://[^/]+/([^/?#]+)`), nil), job: func(seg []string) (string, string) {
			if len(seg) == 1 {
				return "", seg[0]
			}
			return "", ""
		}},
	{name: "trakstar", text: true, host: ".hire.trakstar.com", index: true, job: after("jobs"),
		list: func(b string, _ int) string { return "https://" + b + ".hire.trakstar.com/jobfeeds/" + b },
		read: fromFeed(regexp.MustCompile(`/jobs/(\w+)`), func(_ feedItem, p *Posting) { p.URL = strings.Replace(p.URL, "http://", "https://", 1) })},
	{name: "varbi", text: true, host: ".varbi.com", list: sub(".varbi.com", "/en/what:rssfeed"), index: true,
		read: fromFeed(regexp.MustCompile(`jobID:(\d+)`), nil),
		job: func(seg []string) (string, string) {
			for _, s := range seg {
				if id, ok := strings.CutPrefix(s, "jobID:"); ok {
					return "", id
				}
			}
			return "", ""
		}},
	{name: "pageup", text: true, host: "careers.pageuppeople.com", list: func(b string, _ int) string { return "https://careers.pageuppeople.com/" + b + "/cw/en/rss" },
		read: fromFeed(regexp.MustCompile(`/job/(\d+)`), func(it feedItem, p *Posting) {
			at := strings.Split(it.Location.Text, "|")
			p.Location = strings.TrimSpace(at[len(at)-1])
		}),
		job: func(seg []string) (string, string) {
			if len(seg) < 2 || numbers.FindString(seg[0]) != seg[0] {
				return "", ""
			}
			_, id := after("job")(seg)
			return seg[0], id
		}},
	{name: "zoho", host: ".zohorecruit.com", list: func(b string, _ int) string { return zohoHost(b) + "/jobs/Careers" }, read: readZoho, html: true, job: after("Careers")},
	{name: "comeet", who: regexp.MustCompile(`content="Job opportunities at ([^"]+)"`), text: true, host: "www.comeet.com", list: func(b string, _ int) string { return "https://www.comeet.com/jobs/" + b }, read: readComeet, html: true, index: true,
		job: func(seg []string) (string, string) { // /jobs/acme/06.004/some-title/F0.778
			if len(seg) < 3 || seg[0] != "jobs" {
				return "", ""
			}
			if len(seg) > 4 {
				return seg[1] + "/" + seg[2], seg[4]
			}
			return seg[1] + "/" + seg[2], ""
		}},
	{name: "paylocity", host: "recruiting.paylocity.com", list: func(b string, _ int) string {
		return "https://recruiting.paylocity.com/recruiting/jobs/All/" + b + "/jobs"
	},
		read: readPaylocity, html: true, index: true,
		job: func(seg []string) (string, string) {
			if len(seg) > 3 && strings.EqualFold(seg[2], "All") {
				return seg[3], ""
			}
			return "", ""
		}},
	{name: "talentio", host: "open.talentio.com", list: func(b string, _ int) string { return "https://open.talentio.com/r/1/c/" + b }, read: readTalentio, html: true, index: true,
		job: func(seg []string) (string, string) { // /r/1/c/acme/homes/4039; a job's own address does not name the list
			if len(seg) > 5 && seg[4] == "homes" {
				return strings.Join(seg[3:6], "/"), ""
			}
			return "", ""
		}},
	{name: "join", host: "join.com", pages: 12, html: true, list: func(b string, page int) string { return paged("https://join.com/companies/"+b, page) },
		read: fromCards(regexp.MustCompile(`/companies/[^/]+/(\d+)-`), func(k card, p *Posting) {
			p.Title, p.Location = tagText(k.box, "h3"), beside(k.box, "LocationPinIcon")
		}),
		job: func(seg []string) (string, string) {
			if len(seg) > 1 && seg[0] == "companies" {
				if len(seg) > 2 {
					return seg[1], leading(seg[2])
				}
				return seg[1], ""
			}
			return "", ""
		}},
	{name: "softgarden", who: regexp.MustCompile(`<title>[^<|]* Board \| ([^<]+)`), host: ".softgarden.io", list: sub(".softgarden.io", "/de/vacancies"), html: true, index: true, job: after("job"),
		read: fromCards(regexp.MustCompile(`/job/(\d+)`), func(k card, p *Posting) {
			p.Location = partFlat(k.box, "location-container", "ProjectGeoLocationCity")
			p.Company = partFlat(k.box, "sg_company_id")
			p.PostedAt = shortDate(partFlat(k.box, "date"))
		})},
	{name: "jobvite", who: regexp.MustCompile(`<title>\s*([^<|]+?) Careers\s*</title>`), host: "jobs.jobvite.com", html: true, index: true, part: "jv-job-detail-description",
		list: func(b string, _ int) string { return "https://jobs.jobvite.com/" + b + "/jobs/alljobs" },
		read: fromCards(regexp.MustCompile(`/job/(\w+)`), func(k card, p *Posting) {
			p.Location = partFlat(k.box, "jv-job-list-location", "jv-featured-job-location")
		}),
		job: func(seg []string) (string, string) {
			if len(seg) == 0 {
				return "", ""
			}
			if seg[0] == "careers" && len(seg) > 1 {
				seg = seg[1:]
			}
			_, id := after("job")(seg)
			return seg[0], id
		}},
	{name: "freshteam", host: ".freshteam.com", list: sub(".freshteam.com", "/jobs"), html: true, index: true, job: after("jobs"),
		read: fromCards(regexp.MustCompile(`/jobs/([\w-]{10,})/`), func(k card, p *Posting) {
			p.Title, p.Location = partFlat(k.box, "job-title"), oneLine(partText(k.box, "location-info"))
		})},
	{name: "welcomekit", host: ".welcomekit.co", part: "job-content", list: sub(".welcomekit.co", "/"), html: true, index: true, job: after("jobs"),
		read: fromCards(regexp.MustCompile(`/jobs/([^/]+)$`), func(k card, p *Posting) {
			p.Title, p.Location = partFlat(k.box, "jobs-list-item-title"), partFlat(k.box, "jobs-list-item-office")
		})},
	{name: "cats", host: ".catsone.com", list: sub(".catsone.com", "/careers/"), html: true, part: "job-description",
		read: fromCards(regexp.MustCompile(`/jobs/(\d+)`), func(k card, p *Posting) {
			p.Title = partFlat(k.box, "title-cell")
			for d := range k.box.Descendants() {
				if attr(d, "data-label") == "Location" {
					p.Location = flat(d)
				}
			}
		}),
		job: func(seg []string) (string, string) { _, id := after("jobs")(seg); return "", leading(id) }},
	{name: "kula", host: "careers.kula.ai", list: func(b string, _ int) string { return "https://careers.kula.ai/" + b }, html: true, index: true,
		read: fromCards(regexp.MustCompile(`^/[^/]+/(\d+)`), func(k card, p *Posting) {
			var lines []string
			for d := range k.box.Descendants() {
				if d.Type == xhtml.ElementNode && d.Data == "p" {
					lines = append(lines, flat(d))
				}
			}
			p.Title = ""
			if len(lines) > 0 {
				p.Title = lines[0]
			}
			if len(lines) > 1 {
				p.Location = lines[1]
			}
		}),
		job: func(seg []string) (string, string) {
			switch len(seg) {
			case 0:
				return "", ""
			case 1:
				return seg[0], ""
			}
			return seg[0], leading(seg[1])
		}},
	{name: "hrmos", who: regexp.MustCompile(`<title[^>]*>([^<|]+)`), host: "hrmos.co", pages: 8, html: true, index: true,
		list: func(b string, page int) string { return paged("https://hrmos.co/pages/"+b+"/jobs", page) },
		read: fromCards(regexp.MustCompile(`^/pages/[^/]+/jobs/([\w-]+)$`), func(k card, p *Posting) {
			p.Title, p.Location = tagText(k.box, "h2"), joinNonEmpty(", ", partFlat(k.box, "sg-tag-location"), "Japan")
		}),
		job: func(seg []string) (string, string) {
			if len(seg) > 1 && seg[0] == "pages" {
				_, id := after("jobs")(seg)
				return seg[1], id
			}
			return "", ""
		}},
	{name: "herp", who: regexp.MustCompile(`property="og:site_name" content="([^"]+)"`), host: "herp.careers", html: true, index: true, list: func(b string, _ int) string { return "https://herp.careers/v1/" + b },
		read: fromCards(regexp.MustCompile(`^/v1/[^/]+/([\w-]{8,16})$`), func(k card, p *Posting) {
			p.Title, p.Location = partFlat(k.box, "requisition-list-card__header"), inJapan
		}),
		job: func(seg []string) (string, string) {
			if len(seg) > 1 && seg[0] == "v1" {
				if len(seg) > 2 && seg[2] != "requisition-groups" {
					return seg[1], seg[2]
				}
				return seg[1], ""
			}
			return "", ""
		}},
}

func init() {
	for _, b := range worldBoards {
		register(b)
		if b.index {
			indexable[b.name] = true
		}
	}
}

// detectWorld recognises links of the systems in this file.
func detectWorld(host string, seg []string) (Ref, bool) {
	for _, b := range worldBoards {
		board, ok := "", false
		if strings.HasPrefix(b.host, ".") {
			if board, ok = strings.CutSuffix(host, b.host); !ok && b.name == "zoho" {
				if name, land, is := strings.Cut(host, ".zohorecruit."); is {
					board, ok = name+"."+land, true
				}
			}
			if !ok || board == "" || notCompanies[board] || strings.Contains(board, ".") && b.name != "zoho" {
				continue
			}
			r := Ref{ATS: b.name, Board: board}
			if b.job != nil {
				_, r.JobID = b.job(seg)
			}
			return r, true
		}
		if host != strings.TrimPrefix(b.host, "www.") || b.job == nil {
			continue
		}
		var id string
		if board, id = b.job(seg); board != "" && !notABoard.MatchString(board) {
			return Ref{ATS: b.name, Board: board, JobID: id}, true
		}
	}
	return Ref{}, false
}
