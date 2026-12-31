package ats

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Base hosts, replaceable in tests.
var (
	teamtailorURL = func(board string) string { return "https://" + board + ".teamtailor.com" }
	breezyURL     = func(board string) string { return "https://" + board + ".breezy.hr" }
	pinpointURL   = func(board string) string { return "https://" + board + ".pinpointhq.com" }
	jazzFeeds     = "https://app.jazz.co/feeds/export/jobs/"
)

func init() {
	register(teamtailor{})
	register(breezy{})
	register(pinpoint{})
	register(jazz{})
	register(successFactors{})
}

// openPage reads a posting's own page and says where it ended up. A page that is gone is ErrNotFound.
func openPage(ctx context.Context, c *Client, link string) (final *url.URL, body string, err error) {
	status, at, body, err := c.GetText(ctx, link)
	switch {
	case err != nil:
		return nil, "", err
	case status == 404 || status == 410:
		return nil, "", ErrNotFound
	case status == 429:
		return nil, "", fmt.Errorf("%s: HTTP 429: %w", link, ErrBusy)
	case status >= 400:
		return nil, "", fmt.Errorf("%s: could not be read (HTTP %d)", link, status)
	}
	final, err = url.Parse(at)
	return final, body, err
}

// nodeText is the readable text of one part of a page.
func nodeText(n *xhtml.Node) string {
	var b strings.Builder
	if xhtml.Render(&b, n) != nil {
		return ""
	}
	return textutil.HTMLToText(b.String())
}

// ---------- Teamtailor (board = the company's subdomain) ----------

type teamtailor struct{}

func (teamtailor) Name() string { return "teamtailor" }

func (teamtailor) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var out []Posting
	seen := map[string]bool{}
	for {
		data, err := c.GetBytes(ctx, fmt.Sprintf("%s/jobs.rss?per_page=100&offset=%d", teamtailorURL(board), len(out)))
		if err != nil {
			return nil, err // never a part of the board: a job missing from the list counts as closed
		}
		var feed struct {
			Items []struct {
				Title        string `xml:"title"`
				Link         string `xml:"link"`
				PubDate      string `xml:"pubDate"`
				Description  string `xml:"description"`
				RemoteStatus string `xml:"remoteStatus"`
				Locations    []struct {
					Name    string `xml:"name"`
					City    string `xml:"city"`
					Country string `xml:"country"`
				} `xml:"locations>location"`
			} `xml:"channel>item"`
		}
		if err := xml.Unmarshal(data, &feed); err != nil {
			return nil, fmt.Errorf("teamtailor %s: unexpected reply: %w", board, err)
		}
		before := len(out)
		for _, j := range feed.Items {
			link := strings.TrimSpace(j.Link)
			if link == "" || seen[link] {
				continue
			}
			seen[link] = true
			var locs []string
			for _, l := range j.Locations {
				loc := joinNonEmpty(", ", l.City, l.Country)
				if loc == "" {
					loc = l.Name
				}
				locs = append(locs, loc)
			}
			loc := joinNonEmpty("; ", locs...)
			p := Posting{
				Source: "teamtailor", Board: board, ExternalID: teamtailorID(link), Company: company, Title: strings.TrimSpace(j.Title),
				Location: loc, Remote: strings.EqualFold(j.RemoteStatus, "fully") || isRemote(j.RemoteStatus, loc),
				URL: link, ApplyURL: link, Description: textutil.HTMLToText(j.Description),
			}
			if t, err := time.Parse(time.RFC1123Z, strings.TrimSpace(j.PubDate)); err == nil {
				p.PostedAt = &t
			}
			out = append(out, p)
		}
		if len(out) == before || len(feed.Items) < 50 {
			return out, nil
		}
	}
}

// teamtailorID reads the number out of .../jobs/8660838-software-engineer.
func teamtailorID(link string) string {
	_, rest, _ := strings.Cut(link, "/jobs/")
	return leading(rest)
}

// leading is the part of an address before its first dash, slash or question mark.
func leading(s string) string {
	if i := strings.IndexAny(s, "-/?#"); i >= 0 {
		return s[:i]
	}
	return s
}

// ---------- Breezy HR (board = the company's subdomain) ----------

type breezy struct{}

func (breezy) Name() string { return "breezy" }

func (breezy) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	type place struct {
		Name    string `json:"name"`
		City    string `json:"city"`
		Remote  bool   `json:"is_remote"` // also true for hybrid work
		Details struct {
			Value string `json:"value"`
		} `json:"remote_details"`
		Country struct {
			Name string `json:"name"`
		} `json:"country"`
		State struct {
			Name string `json:"name"`
		} `json:"state"`
	}
	var resp []struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		URL       string  `json:"url"`
		Published string  `json:"published_date"`
		Salary    string  `json:"salary"`
		Location  place   `json:"location"`
		Locations []place `json:"locations"`
		Company   struct {
			Name string `json:"name"`
		} `json:"company"`
	}
	if err := c.GetJSON(ctx, breezyURL(board)+"/json", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp))
	for _, j := range resp {
		places := j.Locations
		if len(places) == 0 {
			places = []place{j.Location}
		}
		var locs []string
		remote := false
		for _, l := range places {
			loc := joinNonEmpty(", ", l.City, l.State.Name, l.Country.Name)
			if loc == "" {
				loc = l.Name
			}
			locs = append(locs, loc)
			remote = remote || l.Remote && l.Details.Value != "hybrid"
		}
		loc := joinNonEmpty("; ", locs...)
		p := Posting{
			Source: "breezy", Board: board, ExternalID: j.ID, Company: company, Title: strings.TrimSpace(j.Name),
			Location: loc, Remote: remote || isRemote(loc), URL: j.URL, ApplyURL: j.URL,
			PostedAt: parseTime(j.Published), Salary: strings.TrimSpace(j.Salary),
		}
		if n := strings.TrimSpace(j.Company.Name); n != "" && ctx.Value(lightKey{}) != nil {
			p.Company = n
		}
		out = append(out, p)
	}
	return out, nil
}

// Describe reads the posting's page: its schema.org data, or the part marked as the
// description where a company has switched that data off. A closed posting
// answers 404 or sends the visitor to the front page.
func (breezy) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	final, body, err := openPage(ctx, c, breezyURL(p.Board)+"/p/"+url.PathEscape(leading(p.ExternalID)))
	if err != nil {
		return "", err
	}
	if strings.Trim(final.Path, "/") == "" {
		return "", ErrNotFound
	}
	for _, m := range ldJSON.FindAllStringSubmatch(body, -1) {
		if jp, ok := parseJobPosting(m[1]); ok && jp.Description != "" {
			return jp.Description, nil
		}
	}
	doc, err := xhtml.Parse(strings.NewReader(body))
	if err != nil {
		return "", err
	}
	for n := range doc.Descendants() {
		for _, a := range n.Attr {
			if a.Key == "class" && a.Val == "description" {
				if text := nodeText(n); text != "" {
					return text, nil
				}
			}
		}
	}
	return "", errors.New("the breezy page shows no job description")
}

// ---------- Pinpoint (board = the company's subdomain) ----------

type pinpoint struct{}

func (pinpoint) Name() string { return "pinpoint" }

func (pinpoint) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Data []struct {
			ID                  string `json:"id"`
			Title               string `json:"title"`
			URL                 string `json:"url"`
			Workplace           string `json:"workplace_type"`
			Description         string `json:"description"`
			DutiesHeader        string `json:"key_responsibilities_header"`
			Duties              string `json:"key_responsibilities"`
			SkillsHeader        string `json:"skills_knowledge_expertise_header"`
			Skills              string `json:"skills_knowledge_expertise"`
			BenefitsHeader      string `json:"benefits_header"`
			Benefits            string `json:"benefits"`
			Compensation        string `json:"compensation"`
			CompensationVisible bool   `json:"compensation_visible"`
			Location            struct {
				Name     string `json:"name"`
				City     string `json:"city"`
				Province string `json:"province"`
			} `json:"location"`
		} `json:"data"`
	}
	if err := c.GetJSON(ctx, pinpointURL(board)+"/postings.json", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Data))
	for _, j := range resp.Data {
		loc := joinNonEmpty(", ", j.Location.City, j.Location.Province)
		if loc == "" || isRemote(j.Location.Name) {
			loc = joinNonEmpty(", ", j.Location.Name, loc)
		}
		desc := textutil.HTMLToText(j.Description)
		for _, part := range [][2]string{{j.DutiesHeader, j.Duties}, {j.SkillsHeader, j.Skills}, {j.BenefitsHeader, j.Benefits}} {
			if text := textutil.HTMLToText(part[1]); text != "" {
				desc += "\n\n" + strings.TrimSpace(part[0]) + "\n" + text
			}
		}
		id := j.URL[strings.LastIndex(j.URL, "/")+1:] // the id in the link, not the internal number
		if id == "" {
			id = j.ID
		}
		p := Posting{
			Source: "pinpoint", Board: board, ExternalID: id, Company: company, Title: strings.TrimSpace(j.Title),
			Location: loc, Remote: strings.EqualFold(j.Workplace, "remote") || isRemote(loc), URL: j.URL, ApplyURL: j.URL,
			Description: textutil.Tidy(desc),
		}
		if j.CompensationVisible {
			p.Salary = strings.TrimSpace(j.Compensation)
		}
		out = append(out, p)
	}
	return out, nil
}

// ---------- JazzHR (board = the company's subdomain of applytojob.com) ----------

type jazz struct{}

func (jazz) Name() string { return "jazzhr" }

func (jazz) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	data, err := c.GetBytes(ctx, jazzFeeds+url.PathEscape(board))
	if err != nil {
		return nil, err
	}
	var feed struct {
		Company string `xml:"company"`
		Jobs    []struct {
			ID          string `xml:"id"`
			Status      string `xml:"status"`
			Title       string `xml:"title"`
			URL         string `xml:"url"`
			City        string `xml:"city"`
			State       string `xml:"state"`
			Country     string `xml:"country"`
			Description string `xml:"description"`
		} `xml:"job"`
	}
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("jazzhr %s: unexpected reply: %w", board, err)
	}
	if n := strings.TrimSpace(feed.Company); n != "" && ctx.Value(lightKey{}) != nil {
		company = n
	}
	out := make([]Posting, 0, len(feed.Jobs))
	for _, j := range feed.Jobs {
		if j.Status != "" && !strings.EqualFold(strings.TrimSpace(j.Status), "open") {
			continue
		}
		link := strings.TrimSpace(j.URL)
		id := strings.TrimSpace(j.ID)
		if _, rest, ok := strings.Cut(link, "/apply/"); ok { // the code in the link, not the internal number
			id = leading(rest)
		}
		loc := joinNonEmpty(", ", j.City, j.State, j.Country)
		out = append(out, Posting{
			Source: "jazzhr", Board: board, ExternalID: id, Company: company, Title: strings.TrimSpace(j.Title),
			Location: loc, Remote: isRemote(loc, j.Title), URL: link, ApplyURL: link,
			Description: textutil.HTMLToText(j.Description),
		})
	}
	return out, nil
}

// ---------- SAP SuccessFactors career sites (board = the site's own host, e.g. careers.acme.com) ----------

// These sites publish their open jobs in one file for search engines, /sitemal.xml (the
// name is SAP's). Their RSS under /services/ is closed to programs by robots.txt, so it
// is not used.
type successFactors struct{}

func (successFactors) Name() string { return "successfactors" }

func (successFactors) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	host := strings.Trim(board, "/")
	data, err := c.GetBytes(ctx, boardScheme+"://"+host+"/sitemal.xml")
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%s has no SuccessFactors job list", host)
	}
	if err != nil {
		return nil, err
	}
	var feed struct {
		XMLName xml.Name `xml:"rss"`
		Items   []struct {
			ID          string `xml:"id"`
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Employer    string `xml:"employer"`
			Location    string `xml:"location"`
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("successfactors %s: unexpected reply: %w", host, err)
	}
	out := make([]Posting, 0, len(feed.Items))
	for _, j := range feed.Items {
		loc, link := strings.TrimSpace(j.Location), strings.TrimSpace(j.Link)
		p := Posting{
			Source: "successfactors", Board: board, ExternalID: strings.TrimSpace(j.ID), Company: company,
			Title:    strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(j.Title), "("+loc+")")), // the feed repeats the place there
			Location: loc, Remote: isRemote(loc, j.Title), URL: link, ApplyURL: link, Description: textutil.HTMLToText(j.Description),
		}
		if n := strings.TrimSpace(j.Employer); n != "" && ctx.Value(lightKey{}) != nil {
			p.Company = n
		}
		out = append(out, p)
	}
	return out, nil
}

// Describe reads one page, where the whole list can be 25 MB.
func (s successFactors) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	got, err := s.One(ctx, c, p.Board, p.URL)
	return got.Description, err
}

// One reads a posting's page, which marks its parts with schema.org names.
func (successFactors) One(ctx context.Context, c *Client, board, link string) (Posting, error) {
	final, body, err := openPage(ctx, c, link)
	if err != nil {
		return Posting{}, err
	}
	if strings.HasPrefix(final.Path, "/errorpage") {
		return Posting{}, ErrNotFound
	}
	doc, err := xhtml.Parse(strings.NewReader(body))
	if err != nil {
		return Posting{}, err
	}
	marks := map[string]string{}
	for n := range doc.Descendants() {
		name, content := "", ""
		for _, a := range n.Attr {
			switch a.Key {
			case "itemprop":
				name = a.Val
			case "content":
				content = a.Val
			}
		}
		if name == "" || marks[name] != "" {
			continue
		}
		if content == "" && (name == "title" || name == "description") {
			content = nodeText(n)
		}
		marks[name] = strings.TrimSpace(content)
	}
	if marks["title"] == "" || marks["description"] == "" {
		if strings.Contains(body, "this position has been filled") {
			return Posting{}, ErrNotFound
		}
		return Posting{}, errors.New("the page does not show a SuccessFactors posting")
	}
	u, _ := url.Parse(link)
	loc := joinNonEmpty(", ", marks["addressLocality"], marks["addressRegion"], marks["addressCountry"])
	if loc == "" {
		loc = marks["streetAddress"]
	}
	p := Posting{
		Source: "successfactors", Board: board, ExternalID: successFactorsID(strings.FieldsFunc(u.Path, isSlash)), Company: marks["hiringOrganization"],
		Title: marks["title"], Location: loc, Remote: isRemote(loc, marks["title"]), URL: link, ApplyURL: link, Description: marks["description"],
	}
	if p.Company == "" {
		p.Company = prettyBoard(board)
	}
	if t, err := time.Parse(time.UnixDate, marks["datePosted"]); err == nil {
		p.PostedAt = &t
	}
	return p, nil
}

func isSlash(r rune) bool { return r == '/' }

var longNumber = regexp.MustCompile(`^\d{9,10}$`)

// successFactorsID returns the posting's number when a path has the shape these sites use:
// /job/Salem-Engineer-OR-97302/1431485300/, at most with one word before it. The sites live
// on the companies' own domains, so the shape is all there is to go by.
func successFactorsID(seg []string) string {
	n := len(seg)
	if (n == 3 || n == 4) && seg[n-3] == "job" && longNumber.MatchString(seg[n-1]) {
		return seg[n-1]
	}
	return ""
}

// notCompanies are subdomains the vendors keep for themselves.
var notCompanies = map[string]bool{"app": true, "api": true, "docs": true, "support": true, "help": true, "status": true, "marketing": true, "developers": true,
	"accounts": true, "knowledgebase": true, "feed": true, "cdn": true, "static": true, "blog": true, "www": true, "demo": true}

// detectPublic recognises links of the boards in this file.
func detectPublic(host string, seg []string) (Ref, bool) {
	after := func(word string) string { // the part of the path that follows a word
		for i := range seg {
			if seg[i] == word && i+1 < len(seg) {
				return seg[i+1]
			}
		}
		return ""
	}
	for _, s := range []struct{ ats, domain string }{
		{"teamtailor", ".teamtailor.com"}, {"breezy", ".breezy.hr"}, {"pinpoint", ".pinpointhq.com"}, {"jazzhr", ".applytojob.com"},
	} {
		board, ok := strings.CutSuffix(host, s.domain)
		if !ok {
			continue
		}
		if board == "" || notCompanies[board] {
			return Ref{}, false
		}
		r := Ref{ATS: s.ats, Board: board}
		switch s.ats {
		case "teamtailor": // /jobs/8660838-software-engineer
			if id := leading(after("jobs")); id != "" && strings.Trim(id, "0123456789") == "" {
				r.JobID = id
			}
		case "breezy": // /p/16cbc991ca25-software-engineer/apply
			r.JobID = leading(after("p"))
		case "pinpoint": // /en/postings/e3b63a8a-129f-4ffa-abe9-fde35e6e6974
			r.JobID = after("postings")
		case "jazzhr": // /apply/DOJtAS383K/Software-Engineer or /apply/jobs/details/DOJtAS383K
			if r.JobID = after("details"); r.JobID == "" {
				r.JobID = after("apply")
			}
			if r.JobID == "jobs" {
				r.JobID = ""
			}
		}
		return r, true
	}
	if id := successFactorsID(seg); id != "" {
		return Ref{ATS: "successfactors", Board: host, JobID: id}, true
	}
	if strings.HasSuffix(host, ".jobs2web.com") {
		return Ref{ATS: "successfactors", Board: host}, true
	}
	return Ref{}, false
}
