package ats

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// ---------- Large employers with a careers site of their own ----------
//
// Many of the largest employers have no public list of jobs, but a site map for search engines
// that links every opening, and each opening carries schema.org data. The links of two common
// systems say the title and the place, so a scan reads one file and opens only the jobs that fit:
//
//	https://jobs.citi.com/job/pune/data-analyst/287/90123456789                (Radancy)
//	https://apply.careers.microsoft.com/careers/job/19703-data-analyst-india-pune?domain=…  (Eightfold)
//
// A site whose robots.txt closes these pages to programs is not read.

type careerSite struct{}

func (careerSite) Name() string { return "careersite" }

var (
	careerSiteURL = func(host string) string { return "https://" + host }
	radancyJob    = regexp.MustCompile(`^/(?:[a-z]{2}(?:-[a-z]{2})?/)?job/([^/]+)/([^/]+)/\d+/(\d+)/?$`)
	phenomJob     = regexp.MustCompile(`^/[a-z]{2,6}/[a-z]{2}/job/([A-Za-z]{0,8}[-_]?\d[\w-]*)/([^/]+)/?$`) // the page has the place
	siteMapLine   = regexp.MustCompile(`(?im)^\s*sitemap:\s*(https?://\S+)`)
	eightfoldJob  = regexp.MustCompile(`^/careers/job/(\d+)-([^/]+)/?$`)
)

type siteMap struct {
	Maps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
	URLs []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

func (careerSite) List(ctx context.Context, c *Client, host, company string) ([]Posting, error) {
	base := careerSiteURL(host)
	robots := ""
	if status, _, txt, err := c.GetText(ctx, base+"/robots.txt"); err != nil {
		return nil, err
	} else if status == 200 {
		robots = txt
	}
	if closedTo(robots, "/job/", "/careers/job/") {
		return nil, fmt.Errorf("%s asks programs not to read its jobs", host)
	}
	start := base + "/sitemap.xml"
	if strings.HasSuffix(host, "careers.microsoft.com") {
		start = base + "/careers/sitemap.xml?domain=microsoft.com"
	}
	var out []Posting
	seen := map[string]bool{}
	queue, part, asked := []string{start}, false, false
	// Where the usual address has nothing, robots.txt often names the site map.
	inRobots := func() bool {
		if asked {
			return false
		}
		asked = true
		for _, m := range siteMapLine.FindAllStringSubmatch(robots, 6) {
			if u, err := url.Parse(m[1]); err == nil && (strings.EqualFold(u.Host, host) || strings.HasPrefix(m[1], base)) && !slices.Contains(queue, m[1]) {
				queue = append(queue, m[1])
			}
		}
		return len(queue) > 1
	}
	for n := 0; n < len(queue); n++ {
		if n == 12 {
			part = true
			break
		}
		if n > 0 {
			if err := wait(ctx, publicGap); err != nil {
				return out, err
			}
		}
		data, err := c.GetBytes(ctx, queue[n])
		if err != nil {
			if n > 0 {
				part = true
				continue
			}
			if inRobots() {
				continue
			}
			return nil, err
		}
		var m siteMap
		if err := xml.Unmarshal(data, &m); err != nil {
			if n > 0 {
				part = true
				continue
			}
			if inRobots() {
				continue
			}
			return out, fmt.Errorf("careersite: %s has no readable site map: %w", host, err)
		}
		for _, x := range m.Maps {
			if u, err := url.Parse(strings.TrimSpace(x.Loc)); err == nil && (strings.EqualFold(u.Host, host) || strings.HasPrefix(x.Loc, base)) {
				queue = append(queue, strings.TrimSpace(x.Loc))
			}
		}
		for _, x := range m.URLs {
			p, ok := fromLink(strings.TrimSpace(x.Loc))
			if !ok || seen[p.ExternalID] {
				continue
			}
			seen[p.ExternalID] = true
			if u, err := url.Parse(p.URL); err != nil || closedTo(robots, u.RequestURI()) { // its rules may close only some of the jobs
				continue
			}
			// lastmod is when the file was written on some sites, so it says nothing about the job.
			p.Source, p.Board, p.Company = "careersite", host, company
			out = append(out, p)
		}
		if n == len(queue)-1 && len(out) == 0 {
			inRobots()
		}
	}
	likelyCountry(out)
	if len(out) == 0 {
		return nil, fmt.Errorf("careersite: the site map of %s links no jobs touchgrass may read", host)
	}
	if part {
		return out, ErrPart
	}
	return out, nil
}

// likelyCountry helps where an address names only a small town. When nearly all towns of this
// employer that touchgrass knows are in one country, the others get it too, marked as a guess;
// reading the job's page replaces it.
func likelyCountry(ps []Posting) {
	in, known := map[string]int{}, 0
	for _, p := range ps {
		if c := places.Of(p.Location); c != "" {
			in[c]++
			known++
		}
	}
	for c, n := range in {
		if known < 20 || n*10 < known*8 {
			continue
		}
		for i := range ps {
			if ps[i].Location != "" && places.Of(ps[i].Location) == "" {
				ps[i].Location += " (probably " + places.Title(c) + ")"
			}
		}
	}
}

// fromLink reads title and place out of a job's address.
func fromLink(raw string) (Posting, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return Posting{}, false
	}
	p := Posting{URL: raw, ApplyURL: raw}
	if m := radancyJob.FindStringSubmatch(u.Path); m != nil {
		p.ExternalID, p.Location, p.Title = m[3], slugWords(m[1]), slugWords(m[2])
	} else if m := phenomJob.FindStringSubmatch(u.Path); m != nil {
		p.ExternalID, p.Title = m[1], slugWords(m[2])
	} else if m := eightfoldJob.FindStringSubmatch(u.Path); m != nil {
		p.ExternalID = m[1]
		ws := strings.Split(m[2], "-")
		at := len(ws)
		// "…-manager-czech-republic-prague": the last country named is the place, and in
		// "united-states-georgia-atlanta" the one right before it.
		for i := len(ws) - 1; i > 0; i-- {
			for n := 1; n <= min(4, at-i); n++ {
				land := places.In(strings.Join(ws[i:i+n], " "))
				if land == "" || n > 1 && places.In(strings.Join(ws[i+1:i+n], " ")) != "" {
					continue
				}
				if at < len(ws) && i+n != at {
					break // a country in the title: "India Sales Manager"
				}
				p.Location, at = joinNonEmpty(", ", slugWords(strings.Join(ws[i+n:], "-")), places.Title(land)), i
				break
			}
		}
		p.Title = slugWords(strings.Join(ws[:at], "-"))
	} else {
		return p, false
	}
	p.Remote = isRemote(p.Location) || isRemote(p.Title)
	return p, p.Title != ""
}

var shortWords = regexp.MustCompile(`(?i)^(?:it|hr|ai|ml|ui|ux|qa|sql|aws|sap|crm|erp|api|rn|lpn|cna|icu|er|pr|seo|vp|ii|iii|iv|us|uk|eu|bi|pm|gpu|cpu|sre|swe|sdet|ios)$`)

func slugWords(s string) string {
	if v, err := url.PathUnescape(s); err == nil {
		s = v
	}
	ws := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == ' ' })
	for i, w := range ws {
		if shortWords.MatchString(w) {
			ws[i] = strings.ToUpper(w)
		} else if r := []rune(w); i == 0 || !regexp.MustCompile(`^(?:and|or|of|the|in|for|to|at|with|de|la|du)$`).MatchString(w) {
			ws[i] = strings.ToUpper(string(r[:1])) + string(r[1:])
		}
	}
	return strings.Join(ws, " ")
}

// closedTo reports whether robots.txt closes one of these paths to all programs. Only the
// rules for everybody count, and an Allow that is at least as long wins.
func closedTo(robots string, paths ...string) bool {
	type rule struct {
		path  string
		allow bool
	}
	var rules []rule
	all, inAgents := false, false
	for _, l := range strings.Split(robots, "\n") {
		l, _, _ = strings.Cut(l, "#")
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if !inAgents {
				all = false
			}
			inAgents = true
			all = all || v == "*"
		case "allow", "disallow":
			inAgents = false
			if all && v != "" {
				rules = append(rules, rule{strings.TrimSuffix(v, "*"), k == "allow"})
			}
		default:
			inAgents = false
		}
	}
	closed := 0
	for _, p := range paths {
		long, allow := -1, true
		for _, r := range rules {
			if strings.HasPrefix(p, r.path) && (len(r.path) > long || len(r.path) == long && r.allow) {
				long, allow = len(r.path), r.allow
			}
		}
		if !allow {
			closed++
		}
	}
	return closed == len(paths)
}

// PlaceMark opens the line with the place a page names in its data; no other line is taken for one.
const PlaceMark = "Location: "

// Describe reads the job's own page.
func (careerSite) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	status, _, body, err := c.GetText(ctx, p.URL)
	if err != nil {
		return "", err
	}
	if status == 404 || status == 410 {
		return "", ErrNotFound
	}
	if status == 429 || status == 503 {
		return "", ErrBusy
	}
	for _, m := range ldJSON.FindAllStringSubmatch(body, -1) {
		if jp, ok := parseJobPosting(m[1]); ok && jp.Description != "" {
			head := jp.Salary
			if jp.Location != "" {
				head = joinNonEmpty("\n", PlaceMark+jp.Location, jp.Salary)
			}
			if head != "" {
				head += "\n\n"
			}
			return head + jp.Description, nil
		}
	}
	return "", errors.New("the page shows no job description")
}

// ---------- Rippling (board = the name in ats.rippling.com/<name>) ----------

type rippling struct{}

func (rippling) Name() string { return "rippling" }

var (
	ripplingURL = "https://api.rippling.com/platform/api/ats/v1/board/"
	gemURL      = "https://api.gem.com/job_board/v0/"
	manatalURL  = "https://www.careers-page.com/api/v1.0/c/"
)

func (rippling) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var list []struct {
		ID    string `json:"uuid"`
		Name  string `json:"name"`
		URL   string `json:"url"`
		Where struct {
			Label string `json:"label"`
		} `json:"workLocation"`
	}
	if err := c.GetJSON(ctx, ripplingURL+url.PathEscape(board)+"/jobs", &list); err != nil {
		return nil, err
	}
	var out []Posting
	at := map[string]int{}
	for _, j := range list { // one entry for each place
		if i, ok := at[j.ID]; ok {
			if n := strings.Count(out[i].Location, "·"); n < 7 {
				out[i].Location = joinNonEmpty(" · ", out[i].Location, j.Where.Label)
			}
			out[i].Remote = out[i].Remote || isRemote(j.Where.Label)
			continue
		}
		at[j.ID] = len(out)
		out = append(out, Posting{Source: "rippling", Board: board, ExternalID: j.ID, Company: company, Title: strings.TrimSpace(j.Name),
			Location: j.Where.Label, Remote: isRemote(j.Where.Label), URL: j.URL, ApplyURL: j.URL})
	}
	return out, nil
}

func (rippling) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	var j struct {
		Description map[string]string `json:"description"`
	}
	if err := c.GetJSON(ctx, ripplingURL+url.PathEscape(p.Board)+"/jobs/"+url.PathEscape(p.ExternalID), &j); err != nil {
		return "", err
	}
	text := joinNonEmpty("\n\n", textutil.HTMLToText(j.Description["role"]), textutil.HTMLToText(j.Description["company"]))
	if text == "" {
		return "", errors.New("rippling sent no job description")
	}
	return textutil.Tidy(text), nil
}

// ---------- Gem (board = the name in jobs.gem.com/<name>) ----------

type gem struct{}

func (gem) Name() string { return "gem" }

func (gem) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var list []struct {
		ID       any    `json:"id"`
		Title    string `json:"title"`
		URL      string `json:"absolute_url"`
		Content  string `json:"content"`
		Kind     string `json:"location_type"`
		Posted   string `json:"first_published_at"`
		Location struct {
			Name string `json:"name"`
		} `json:"location"`
	}
	if err := c.GetJSON(ctx, gemURL+url.PathEscape(board)+"/job_posts/", &list); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range list {
		p := Posting{Source: "gem", Board: board, ExternalID: j.URL[strings.LastIndex(j.URL, "/")+1:], Company: company, Title: strings.TrimSpace(j.Title),
			Location: j.Location.Name, Remote: strings.EqualFold(j.Kind, "remote") || isRemote(j.Location.Name), URL: j.URL, ApplyURL: j.URL, Description: textutil.HTMLToText(j.Content)}
		if t, err := time.Parse(time.RFC3339, j.Posted); err == nil {
			p.PostedAt = &t
		}
		out = append(out, p)
	}
	return out, nil
}

// ---------- Manatal (board = the name in www.careers-page.com/<name>) ----------

type manatal struct{}

func (manatal) Name() string { return "manatal" }

func (manatal) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var out []Posting
	for page := 1; page <= 20; page++ {
		var res struct {
			Next    string `json:"next"`
			Results []struct {
				Hash        string `json:"hash"`
				Title       string `json:"position_name"`
				Description string `json:"description"`
				Where       string `json:"location_display"`
				Country     string `json:"country"`
				Remote      bool   `json:"is_remote"`
			} `json:"results"`
		}
		if err := c.GetJSON(ctx, fmt.Sprintf("%s%s/jobs/?page=%d", manatalURL, url.PathEscape(board), page), &res); err != nil {
			if page > 1 {
				return out, ErrPart
			}
			return nil, err
		}
		for _, j := range res.Results {
			link := "https://www.careers-page.com/" + url.PathEscape(board) + "/job/" + url.PathEscape(j.Hash)
			loc := j.Where
			if loc == "" {
				loc = j.Country
			}
			out = append(out, Posting{Source: "manatal", Board: board, ExternalID: j.Hash, Company: company, Title: strings.TrimSpace(j.Title),
				Location: loc, Remote: j.Remote || isRemote(loc), URL: link, ApplyURL: link, Description: textutil.HTMLToText(j.Description)})
		}
		if res.Next == "" {
			return out, nil
		}
	}
	return out, ErrPart
}

func init() {
	register(careerSite{})
	register(rippling{})
	register(gem{})
	register(manatal{})
}

// detectNew recognises links of the systems in this file.
func detectNew(u *url.URL, host string, seg []string) (Ref, bool) {
	at := func(i int) string {
		if i < len(seg) {
			return seg[i]
		}
		return ""
	}
	switch host {
	case "ats.rippling.com": // /acme/jobs/<uuid>, /en-GB/acme/jobs/<uuid>
		if len(at(0)) == 5 && at(0)[2] == '-' {
			seg = seg[1:]
		}
		if at(0) != "" {
			r := Ref{ATS: "rippling", Board: at(0)}
			if at(1) == "jobs" {
				r.JobID = at(2)
			}
			return r, true
		}
	case "jobs.gem.com": // /acme/<id>
		if at(0) != "" {
			return Ref{ATS: "gem", Board: at(0), JobID: at(1)}, true
		}
	case "careers-page.com": // /acme/job/L9Y69V66
		if at(0) != "" && at(0) != "api" {
			r := Ref{ATS: "manatal", Board: at(0)}
			if at(1) == "job" {
				r.JobID = at(2)
			}
			return r, true
		}
	}
	if m := radancyJob.FindStringSubmatch(u.Path); m != nil {
		return Ref{ATS: "careersite", Board: strings.ToLower(u.Host), JobID: m[3]}, true
	}
	if m := phenomJob.FindStringSubmatch(u.Path); m != nil {
		return Ref{ATS: "careersite", Board: strings.ToLower(u.Host), JobID: m[1]}, true
	}
	if m := eightfoldJob.FindStringSubmatch(u.Path); m != nil {
		return Ref{ATS: "careersite", Board: strings.ToLower(u.Host), JobID: m[1]}, true
	}
	return Ref{}, false
}
