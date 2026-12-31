package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// More job sites that need no key: public services and local sites for single countries, and
// the feeds that smaller sites publish so that other programs can read them.

func init() {
	FeedBase["mycareersfuture"] = "https://api.mycareersfuture.gov.sg"
	FeedBase["job-room"] = "https://www.job-room.ch"
	FeedBase["nav"] = "https://arbeidsplassen.nav.no"
	FeedBase["getonbrd"] = "https://www.getonbrd.com"
	FeedBase["thehub"] = "https://thehub.io"
	FeedBase["remotefirstjobs"] = "https://jobscollider.com"
	FeedBase["tokyodev"] = "https://www.tokyodev.com"
	FeedBase["japandev"] = "https://japan-dev.com"
	for _, f := range siteFeeds {
		FeedBase[f.name] = f.url
	}
}

func registerWorldFeeds() {
	for _, f := range countryFeeds {
		registerFeed(f)
	}
	for _, f := range siteFeeds {
		registerFeed(f)
	}
}

// ---------- sites and services of single countries ----------

// countryFeed is a site that is only asked when the user looks for work in its countries.
type countryFeed struct {
	name, label, home string
	in                []string // country codes; none = any country
	words             int      // how many search words to ask for, one request each; 0 = one request for all
	ask               func(ctx context.Context, c *Client, base, word string, q Query) ([]Posting, error)
}

func (f *countryFeed) Name() string            { return f.name }
func (f *countryFeed) Label() string           { return f.label }
func (f *countryFeed) Home() string            { return f.home }
func (f *countryFeed) Interval() time.Duration { return 6 * time.Hour }
func (f *countryFeed) Keys() []string          { return nil }

func (f *countryFeed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if len(f.in) > 0 && !asked(q, f.in...) {
		return nil, nil
	}
	words := []string{""}
	if f.words > 0 {
		words = firstN(q.Keywords, f.words)
	}
	var out []Posting
	seen := map[string]bool{}
	for i, w := range words {
		if i > 0 {
			if err := wait(ctx, publicGap); err != nil {
				return out, nil
			}
		}
		jobs, err := f.ask(ctx, c, FeedBase[f.name], w, q)
		if err != nil {
			if len(out) > 0 {
				return out, nil // what the first words brought is worth keeping
			}
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}
		for _, p := range jobs {
			p.Title = textutil.Tidy(p.Title)
			if p.Title == "" || p.URL == "" || seen[p.URL] {
				continue
			}
			seen[p.URL] = true
			p.Source = f.name
			if p.Company = strings.TrimSpace(p.Company); p.Company == "" {
				p.Company = "Employer not named"
			}
			p.Remote = p.Remote || isRemote(p.Location)
			out = append(out, p)
		}
	}
	return out, nil
}

var countryFeeds = []*countryFeed{
	{name: "mycareersfuture", label: "MyCareersFuture: the public job service of Singapore", home: "https://www.mycareersfuture.gov.sg", in: []string{"sg"}, words: 6, ask: askSingapore},
	{name: "job-room", label: "Job-Room: the public job service of Switzerland", home: "https://www.job-room.ch", in: []string{"ch"}, words: 6, ask: askSwitzerland},
	{name: "nav", label: "Arbeidsplassen: the public job service of Norway", home: "https://arbeidsplassen.nav.no", in: []string{"no"}, words: 6, ask: askNorway},
	{name: "thehub", label: "The Hub: startups in the Nordic countries", home: "https://thehub.io", in: []string{"dk", "se", "no", "fi", "is"}, words: 4, ask: askTheHub},
	{name: "getonbrd", label: "Get on Board: tech jobs in Latin America", home: "https://www.getonbrd.com", in: strings.Fields("cl ar co mx pe uy ec bo py cr pa gt do sv hn ni ve br"), words: 5, ask: askGetOnBoard},
	{name: "tokyodev", label: "TokyoDev: tech jobs in Japan for English speakers", home: "https://www.tokyodev.com", in: []string{"jp"}, ask: askTokyoDev},
	{name: "japandev", label: "Japan Dev: tech jobs in Japan for English speakers", home: "https://japan-dev.com", in: []string{"jp"}, ask: askJapanDev},
	{name: "remotefirstjobs", label: "Remote First Jobs", home: "https://remotefirstjobs.com", words: 4, ask: askRemoteFirst},
}

func askSingapore(ctx context.Context, c *Client, base, word string, _ Query) ([]Posting, error) {
	var res struct {
		Results []struct {
			ID          string `json:"uuid"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Company     struct {
				Name string `json:"name"`
			} `json:"postedCompany"`
			Meta struct {
				Posted string `json:"newPostingDate"`
				Page   string `json:"jobDetailsUrl"`
				Hidden bool   `json:"isHideSalary"`
			} `json:"metadata"`
			Salary struct {
				Low  float64 `json:"minimum"`
				High float64 `json:"maximum"`
				Type struct {
					Per string `json:"salaryType"`
				} `json:"type"`
			} `json:"salary"`
		} `json:"results"`
	}
	if err := c.GetJSON(ctx, base+"/v2/jobs?"+url.Values{"search": {word}, "limit": {"100"}, "page": {"0"}, "sortBy": {"new_posting_date"}}.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range res.Results {
		p := Posting{ExternalID: j.ID, Title: j.Title, Company: j.Company.Name, Location: "Singapore", URL: j.Meta.Page, PostedAt: parseTime(j.Meta.Posted),
			Description: textutil.HTMLToText(j.Description)}
		if j.Salary.High > 0 && !j.Meta.Hidden {
			p.Salary = strings.TrimSpace(fmt.Sprintf("SGD %.0f to %.0f %s", j.Salary.Low, j.Salary.High, strings.ToLower(j.Salary.Type.Per)))
		}
		out = append(out, p)
	}
	return out, nil
}

func askSwitzerland(ctx context.Context, c *Client, base, word string, _ Query) ([]Posting, error) {
	none := []string{}
	body := map[string]any{"workloadPercentageMin": 10, "workloadPercentageMax": 100, "permanent": nil, "companyName": nil, "onlineSince": 14,
		"displayRestricted": false, "professionCodes": none, "keywords": []string{word}, "communalCodes": none, "cantonCodes": none}
	var res []struct {
		Ad struct {
			ID      string `json:"id"`
			Created string `json:"createdTime"`
			Content struct {
				Texts []struct {
					Lang  string `json:"languageIsoCode"`
					Title string `json:"title"`
					Text  string `json:"description"`
				} `json:"jobDescriptions"`
				Company struct {
					Name string `json:"name"`
				} `json:"company"`
				Location struct {
					City string `json:"city"`
					Land string `json:"countryIsoCode"`
				} `json:"location"`
			} `json:"jobContent"`
		} `json:"jobAdvertisement"`
	}
	if err := c.PostJSON(ctx, base+"/jobadservice/api/jobAdvertisements/_search?page=0&size=100&sort=date_desc", body, &res); err != nil {
		return nil, err
	}
	var out []Posting
	for _, r := range res {
		j := r.Ad
		if j.ID == "" || len(j.Content.Texts) == 0 {
			continue
		}
		t, land := j.Content.Texts[0], "Switzerland"
		if n := places.Name(strings.ToLower(j.Content.Location.Land)); n != "" {
			land = places.Title(n) // Liechtenstein uses the same service
		}
		p := Posting{ExternalID: j.ID, Title: textutil.HTMLToText(t.Title), Company: j.Content.Company.Name,
			Location: joinNonEmpty(", ", j.Content.Location.City, land), URL: "https://www.job-room.ch/job-search/" + url.PathEscape(j.ID),
			Description: textutil.HTMLToText(t.Text)}
		if at, err := time.Parse("2006-01-02T15:04:05.999", j.Created); err == nil {
			p.PostedAt = &at
		}
		out = append(out, p)
	}
	return out, nil
}

func askNorway(ctx context.Context, c *Client, base, word string, _ Query) ([]Posting, error) {
	var res struct {
		Hits struct {
			Hits []struct {
				ID string `json:"_id"`
				Ad struct {
					Title     string `json:"title"`
					Business  string `json:"businessName"`
					Published string `json:"published"`
					Employer  struct {
						Name string `json:"name"`
					} `json:"employer"`
					Places []struct {
						City    string `json:"city"`
						County  string `json:"county"`
						Country string `json:"country"`
					} `json:"locationList"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := c.GetJSON(ctx, base+"/stillinger/api/search?"+url.Values{"q": {word}, "size": {"100"}, "sort": {"published"}}.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Posting
	for _, h := range res.Hits.Hits {
		var where []string
		for _, l := range h.Ad.Places {
			land := l.Country
			if strings.EqualFold(land, "NORGE") || land == "" {
				land = "Norway"
			}
			city := l.City
			if city == "" {
				city = l.County
			}
			where = append(where, joinNonEmpty(", ", capital(city), land))
		}
		name := h.Ad.Business
		if name == "" {
			name = h.Ad.Employer.Name
		}
		loc := joinNonEmpty("; ", where...)
		if loc == "" {
			loc = "Norway"
		}
		out = append(out, Posting{ExternalID: h.ID, Title: h.Ad.Title, Company: name, Location: loc, PostedAt: parseTime(h.Ad.Published),
			URL: "https://arbeidsplassen.nav.no/stillinger/stilling/" + url.PathEscape(h.ID)})
	}
	return out, nil
}

// capital writes "OSLO" as "Oslo".
func capital(s string) string {
	if s != strings.ToUpper(s) {
		return s
	}
	ws := strings.Fields(strings.ToLower(s))
	for i, w := range ws {
		r := []rune(w)
		ws[i] = strings.ToUpper(string(r[:1])) + string(r[1:])
	}
	return strings.Join(ws, " ")
}

func askTheHub(ctx context.Context, c *Client, base, word string, q Query) ([]Posting, error) {
	var out []Posting
	for _, land := range []string{"DK", "SE", "NO", "FI", "IS"} {
		if !asked(q, strings.ToLower(land)) {
			continue
		}
		var res struct {
			Jobs []struct {
				ID       string `json:"id"`
				Title    string `json:"title"`
				Remote   bool   `json:"isRemote"`
				Location struct {
					City    string `json:"locality"`
					Country string `json:"country"`
				} `json:"location"`
				Company struct {
					Name string `json:"name"`
				} `json:"company"`
			} `json:"docs"`
		}
		if err := c.GetJSON(ctx, base+"/api/v2/jobs?"+url.Values{"page": {"1"}, "countryCode": {land}, "search": {word}}.Encode(), &res); err != nil {
			return out, err
		}
		for _, j := range res.Jobs {
			out = append(out, Posting{ExternalID: j.ID, Title: j.Title, Company: j.Company.Name, Remote: j.Remote,
				Location: joinNonEmpty(", ", j.Location.City, j.Location.Country), URL: "https://thehub.io/jobs/" + url.PathEscape(j.ID)})
		}
	}
	return out, nil
}

func askGetOnBoard(ctx context.Context, c *Client, base, word string, _ Query) ([]Posting, error) {
	var res struct {
		Data []struct {
			ID  string `json:"id"`
			Job struct {
				Title     string   `json:"title"`
				Text      string   `json:"description"`
				Functions string   `json:"functions"`
				Desirable string   `json:"desirable"`
				Benefits  string   `json:"benefits"`
				Countries []string `json:"countries"`
				Modality  string   `json:"remote_modality"`
				Low       float64  `json:"min_salary"`
				High      float64  `json:"max_salary"`
				Published int64    `json:"published_at"`
				Company   struct {
					Data struct {
						About struct {
							Name string `json:"name"`
						} `json:"attributes"`
					} `json:"data"`
				} `json:"company"`
			} `json:"attributes"`
			Links struct {
				Page string `json:"public_url"`
			} `json:"links"`
		} `json:"data"`
	}
	if err := c.GetJSON(ctx, base+"/api/v0/search/jobs?"+url.Values{"query": {word}, "per_page": {"100"}, "expand": {`["company"]`}}.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Posting
	for _, d := range res.Data {
		j := d.Job
		p := Posting{ExternalID: d.ID, Title: j.Title, Company: j.Company.Data.About.Name, Location: strings.Join(j.Countries, "; "), URL: d.Links.Page,
			PostedAt: unixTime(j.Published), Remote: j.Modality == "fully_remote" || j.Modality == "remote_local",
			Description: textutil.HTMLToText(strings.Join([]string{j.Text, j.Functions, j.Desirable, j.Benefits}, "<br>"))}
		if j.High > 0 {
			p.Salary = fmt.Sprintf("USD %.0f to %.0f a month", j.Low, j.High)
		}
		out = append(out, p)
	}
	return out, nil
}

func askRemoteFirst(ctx context.Context, c *Client, base, word string, _ Query) ([]Posting, error) {
	var res struct {
		Jobs []struct {
			ID        string      `json:"id"`
			URL       string      `json:"url"`
			Company   string      `json:"company_name"`
			Title     string      `json:"title"`
			Text      string      `json:"description"`
			Low       json.Number `json:"salary_min"`
			High      json.Number `json:"salary_max"`
			Locations []string    `json:"locations"`
			Published string      `json:"published_at"`
		} `json:"jobs"`
	}
	if err := c.GetJSON(ctx, base+"/api/search-jobs?"+url.Values{"query": {word}}.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range res.Jobs {
		p := Posting{ExternalID: j.ID, Title: j.Title, Company: j.Company, URL: j.URL, Remote: true, Location: remoteIn(strings.Join(j.Locations, ", ")),
			Description: textutil.HTMLToText(j.Text)}
		if at, err := time.Parse("2006-01-02T15:04:05", j.Published); err == nil {
			p.PostedAt = &at
		}
		if high, _ := j.High.Float64(); high > 0 {
			p.Salary = "up to " + j.High.String()
			if low, _ := j.Low.Float64(); low > 0 {
				p.Salary = j.Low.String() + " to " + j.High.String()
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func remoteIn(where string) string {
	if where = strings.TrimSpace(where); where == "" || strings.EqualFold(where, "remote") {
		return "Remote"
	}
	return "Remote (" + where + ")"
}

func askTokyoDev(ctx context.Context, c *Client, base, _ string, _ Query) ([]Posting, error) {
	body, err := c.GetBytes(ctx, base+"/jobs")
	if err != nil {
		return nil, err
	}
	at, _ := url.Parse(base + "/jobs")
	ks, err := cards(at, body, regexp.MustCompile(`^/companies/([^/]+/jobs/[^/]+)$`))
	if err != nil {
		return nil, err
	}
	var out []Posting
	for _, k := range ks {
		board, _, _ := strings.Cut(k.id, "/")
		p := Posting{ExternalID: k.id, Title: k.text, URL: k.link, Company: prettyBoard(board), Location: "Japan"}
		for d := range k.box.Descendants() { // the tags below the title
			if d.Type != xhtml.ElementNode || d.Data != "a" {
				continue
			}
			switch t := flat(d); {
			case strings.HasPrefix(t, "¥"):
				p.Salary = t
			case strings.EqualFold(t, "Fully remote"):
				p.Remote = true
			case strings.EqualFold(t, "Japan residents only"):
				p.Flags = append(p.Flags, "no-visa")
			}
		}
		out = append(out, p)
	}
	return named(out, body, "alt=\"", " logo\""), nil
}

// named replaces a company name guessed from an address by the way the page itself writes it.
func named(out []Posting, body []byte, before, behind string) []Posting {
	plain := func(s string) string {
		return strings.ToLower(strings.Map(func(r rune) rune {
			if r == ' ' || r == '-' || r == '.' || r == ',' || r == '&' {
				return -1
			}
			return r
		}, s))
	}
	names := map[string]string{}
	for _, m := range regexp.MustCompile(regexp.QuoteMeta(before)+`([^"<>]{2,60})`+regexp.QuoteMeta(behind)).FindAllSubmatch(body, -1) {
		n := textutil.HTMLToText(string(m[1]))
		names[plain(n)] = n
	}
	for i := range out {
		if n := names[plain(out[i].Company)]; n != "" {
			out[i].Company = n
		}
	}
	return out
}

func askJapanDev(ctx context.Context, c *Client, base, _ string, _ Query) ([]Posting, error) {
	body, err := c.GetBytes(ctx, base+"/jobs")
	if err != nil {
		return nil, err
	}
	at, _ := url.Parse(base + "/jobs")
	ks, err := cards(at, body, regexp.MustCompile(`^/jobs/([^/]+/[^/]+)$`))
	if err != nil {
		return nil, err
	}
	var out []Posting
	for _, k := range ks {
		board, _, _ := strings.Cut(k.id, "/")
		p := Posting{ExternalID: k.id, Title: k.text, URL: k.link, Company: prettyBoard(board), Location: "Japan"}
		if h := tagText(k.box, "h2"); h != "" {
			p.Title = h
		}
		if who, _, ok := strings.Cut(partFlat(k.box, "job-item__contract-type"), "・"); ok {
			p.Company = who
		}
		for d := range k.box.Descendants() {
			if d.Type != xhtml.ElementNode || d.Data != "li" {
				continue
			}
			switch t := flat(d); {
			case strings.HasPrefix(t, "¥"):
				p.Salary = t
			case strings.EqualFold(t, "Full Remote"), strings.EqualFold(t, "Fully Remote"):
				p.Remote = true
			case strings.Contains(t, "Residents Only"):
				p.Flags = append(p.Flags, "no-visa")
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// ---------- sites with an RSS or Atom feed ----------

// siteFeed is a site's own feed of its newest jobs.
type siteFeed struct {
	name, label, home, url string
	in                     []string // country codes; none = any country
	remote                 bool     // the site lists remote jobs only
	read                   func(it feedItem, p *Posting)
}

func (f *siteFeed) Name() string            { return f.name }
func (f *siteFeed) Label() string           { return f.label }
func (f *siteFeed) Home() string            { return f.home }
func (f *siteFeed) Interval() time.Duration { return 6 * time.Hour }
func (f *siteFeed) Keys() []string          { return nil }

func (f *siteFeed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if len(f.in) > 0 && len(q.Countries) > 0 && !slices.ContainsFunc(q.Countries, func(cc string) bool { return slices.Contains(f.in, cc) }) {
		return nil, nil
	}
	body, err := c.GetBytes(ctx, FeedBase[f.name])
	if err != nil {
		return nil, err
	}
	items, err := feedItems(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.name, err)
	}
	var out []Posting
	for _, it := range items {
		p := Posting{Source: f.name, Title: textutil.Tidy(textutil.HTMLToText(textutil.HTMLToText(it.Title))), URL: strings.TrimSpace(it.Link),
			Company: strings.TrimSpace(it.Company), Location: it.place(), PostedAt: it.posted(), Description: it.text()}
		p.ExternalID = p.URL
		if f.read != nil {
			f.read(it, &p)
		}
		p.Company, p.Title, p.Location = textutil.Tidy(p.Company), textutil.Tidy(p.Title), textutil.Tidy(p.Location)
		if p.Title == "" || p.Company == "" || p.URL == "" {
			continue // without an employer nobody can judge the job
		}
		if f.remote {
			p.Remote, p.Location = true, remoteIn(p.Location)
		}
		p.Remote = p.Remote || isRemote(p.Location)
		out = append(out, p)
	}
	return out, nil
}

// lastCut splits "Engineer, Data at Acme at Home" at the last " at ".
func lastCut(s, sep string) (before, behind string) {
	if i := strings.LastIndex(s, sep); i > 0 {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+len(sep):])
	}
	return s, ""
}

func titleAtCompany(_ feedItem, p *Posting) { p.Title, p.Company = lastCut(p.Title, " at ") }

var (
	inBrackets = regexp.MustCompile(`^(.*\S)\s*\(([^()]+)\)\s*$`)
	remoteNote = regexp.MustCompile(`(?i)\s*\(remote\)\s*`)
	basedIn    = regexp.MustCompile(`can be based in ([^.]+)\.`)
	legalForm  = regexp.MustCompile(`(?i)^(inc|llc|ltd|gmbh|corp|co|pbc|plc)\.?$`)
	strongTag  = regexp.MustCompile(`(?is)<strong>(.*?)</strong>`)
)

var siteFeeds = []*siteFeed{
	{name: "python-jobs", label: "Python.org job board", home: "https://www.python.org/jobs/", url: "https://www.python.org/jobs/feed/rss/",
		read: func(it feedItem, p *Posting) {
			p.Title, p.Company = lastCut(p.Title, ", ")
			if legalForm.MatchString(p.Company) { // "Engineer, Acme, Inc."
				form := p.Company
				p.Title, p.Company = lastCut(p.Title, ", ")
				p.Company += ", " + form
			}
			if where, _, ok := strings.Cut(it.Text, "<p>"); ok && len(where) < 120 {
				p.Location = where
			}
		}},
	{name: "golangprojects", label: "Golang Projects: jobs for Go developers", home: "https://www.golangprojects.com", url: "https://www.golangprojects.com/rss.xml",
		read: func(it feedItem, p *Posting) {
			p.Title, p.Company = lastCut(p.Title, " @ ")
			if where, _, ok := strings.Cut(it.Text, " - "); ok && len(where) < 80 {
				p.Location = where
			}
			p.Remote = strings.Contains(p.URL, "remotework")
		}},
	{name: "hasjob", label: "Hasjob: jobs at startups in India", home: "https://hasjob.co", url: "https://hasjob.co/feed", in: []string{"in"},
		read: func(it feedItem, p *Posting) {
			if m := strongTag.FindStringSubmatch(it.Body); m != nil {
				p.Company = textutil.HTMLToText(m[1])
			}
		}},
	{name: "authenticjobs", label: "Authentic Jobs: design and web work", home: "https://authenticjobs.com", url: "https://authenticjobs.com/?feed=job_feed", read: titleAtCompany},
	{name: "higheredjobs", label: "HigherEdJobs: computer science at universities", home: "https://www.higheredjobs.com", url: "https://www.higheredjobs.com/rss/categoryFeed.cfm?catID=102",
		read: func(_ feedItem, p *Posting) {
			if m := inBrackets.FindStringSubmatch(p.Description); m != nil {
				p.Company, p.Location, p.Description = m[1], m[2], ""
			}
		}},
	{name: "jobspresso", label: "Jobspresso (remote)", home: "https://jobspresso.co", url: "https://jobspresso.co/?feed=job_feed", remote: true,
		read: func(it feedItem, p *Posting) {
			who, where, _ := strings.Cut(it.Creator, "<br>")
			p.Company, p.Location = textutil.HTMLToText(who), strings.TrimSpace(strings.Trim(textutil.HTMLToText(where), "⚲ \u00a0"))
		}},
	{name: "remotely", label: "Remotely: jobs in tech", home: "https://tryremotely.com", url: "https://empllo.com/feeds/remote-jobs.rss",
		read: func(it feedItem, p *Posting) {
			if n, err := strconv.ParseFloat(it.High, 64); err == nil && n > 0 {
				p.Salary = "up to " + it.High
				if low, err := strconv.ParseFloat(it.Low, 64); err == nil && low > 0 {
					p.Salary = it.Low + " to " + it.High
				}
			}
			p.Remote = strings.EqualFold(it.Model, "remote")
		}},
	{name: "realworkfromanywhere", label: "Real Work From Anywhere (remote, no country limit)", home: "https://www.realworkfromanywhere.com", url: "https://www.realworkfromanywhere.com/rss.xml", remote: true,
		read: func(it feedItem, p *Posting) {
			titleAtCompany(it, p)
			p.Title = remoteNote.ReplaceAllString(p.Title, "")
		}},
	{name: "nodesk", label: "Nodesk (remote)", home: "https://nodesk.co", url: "https://nodesk.co/remote-jobs/index.xml", remote: true, read: titleAtCompany},
	{name: "cryptocurrencyjobs", label: "Cryptocurrency Jobs", home: "https://cryptocurrencyjobs.co", url: "https://cryptocurrencyjobs.co/index.xml",
		read: func(it feedItem, p *Posting) {
			titleAtCompany(it, p)
			if m := basedIn.FindStringSubmatch(p.Description); m != nil {
				p.Location = m[1]
			}
			p.Remote = strings.Contains(p.Description, "is remote") || strings.Contains(p.Description, "100% remote")
			if strings.Contains(p.Description, "no geographical restrictions") {
				p.Location = "Remote (worldwide)"
			}
		}},
	{name: "cryptojobslist", label: "Crypto Jobs List", home: "https://cryptojobslist.com", url: "https://api.cryptojobslist.com/jobs.rss",
		read: func(it feedItem, p *Posting) { p.Company = textutil.HTMLToText(it.Creator) }},
}
