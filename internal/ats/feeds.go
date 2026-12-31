package ats

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// A Feed is a job site with a public API or feed that lists jobs from many companies.
// Every feed here allows personal use as long as jobs link back to it and name it,
// which touchgrass does: each job keeps the site's URL and shows "via <site>".
type Feed interface {
	Name() string
	Label() string
	Home() string            // the site, for attribution
	Interval() time.Duration // don't ask more often than this
	Keys() []string          // keys it needs from ai-keys.env; none = free
	Search(ctx context.Context, c *Client, q Query) ([]Posting, error)
}

// Query is what a scan asks feeds for.
type Query struct {
	Keywords  []string            // search words (feeds that search server-side use a few of them)
	Countries []string            // ISO country codes, lower case (in, us, gb...)
	Home      string              // the user's own country code, searched first when any country will do
	Levels    []string            // levels wanted (intern, entry, mid...); empty = all
	Key       func(string) string // reads keys from ai-keys.env / the environment
}

// FeedBase holds each feed's base URL, replaceable in tests.
var FeedBase = map[string]string{
	"simplify":       "https://raw.githubusercontent.com/SimplifyJobs",
	"vansh":          "https://raw.githubusercontent.com/vanshb03",
	"speedyapply":    "https://raw.githubusercontent.com/speedyapply",
	"jobtech":        "https://jobsearch.api.jobtechdev.se",
	"hn":             "https://hn.algolia.com/api/v1",
	"remotive":       "https://remotive.com/api",
	"remoteok":       "https://remoteok.com/api",
	"himalayas":      "https://himalayas.app/jobs/api",
	"jobicy":         "https://jobicy.com/api",
	"arbeitnow":      "https://www.arbeitnow.com/api",
	"weworkremotely": "https://weworkremotely.com",
	"workingnomads":  "https://www.workingnomads.com/api",
	"amazon":         "https://www.amazon.jobs",
	"adzuna":         "https://api.adzuna.com/v1/api",
	"jsearch":        "https://api.openwebninja.com/jsearch",
	"jsearch-rapid":  "https://jsearch.p.rapidapi.com",
	"google-jobs":    "https://serpapi.com",
	"jooble":         "https://%sjooble.org/api",
	"reed":           "https://www.reed.co.uk/api/1.0",
	"freehire":       "https://freehire.me/api/v1",
	"linkedin":       "https://www.linkedin.com",
	"indeed":         "https://", // + the country's host
	"index":          "https://github.com/Rajarshi44/touchgrass/releases/download/job-index/jobs.json.gz",
}

// Feeds by name, in the order they're listed to users.
var Feeds = map[string]Feed{}
var feedOrder []string

func registerFeed(f Feed) { Feeds[f.Name()] = f; feedOrder = append(feedOrder, f.Name()) }

// FeedNames lists all feeds.
func FeedNames() []string { return append([]string(nil), feedOrder...) }

// DefaultFeeds are the feeds used when touchgrass.yml doesn't list any: all free ones,
// except those the user has to turn on themselves.
func DefaultFeeds() []string {
	var out []string
	for _, n := range feedOrder {
		if _, ask := Feeds[n].(OptIn); !ask && len(Feeds[n].Keys()) == 0 {
			out = append(out, n)
		}
	}
	return out
}

var nonWord = regexp.MustCompile(`[^\p{L}\p{N}+#]+`)

func init() {
	registerFeed(indexFeed{})
	registerFeed(freehire{})
	registerFeed(offerFeed{})
	registerFeed(simplify{name: "simplify-internships", label: "Simplify internship list", repo: "Summer2027-Internships"})
	registerFeed(simplify{name: "simplify-newgrad", label: "Simplify new-grad list", repo: "New-Grad-Positions"})
	registerFeed(vanshList{})
	registerFeed(speedyapply{})
	registerFeed(jobtech{})
	registerFeed(eures{})
	registerFeed(nhs{})
	registerFeed(teaching{})
	registerFeed(jobbank{})
	registerFeed(amazon{})
	registerFeed(hn{})
	registerFeed(himalayas{})
	registerFeed(remoteok{})
	registerFeed(remotive{})
	registerFeed(jobicy{})
	registerFeed(weworkremotely{})
	registerFeed(workingnomads{})
	registerFeed(arbeitnow{})
	registerWorldFeeds()
	registerFeed(adzuna{})
	registerFeed(jsearch{})
	registerFeed(googleJobs{})
	registerFeed(jooble{})
	registerFeed(reed{})
	registerFeed(webSearch{})
	registerFeed(linkedin{})
	registerFeed(indeed{})
}

// firstN returns up to n non-empty keywords.
func firstN(words []string, n int) []string {
	var out []string
	for _, w := range words {
		if w = strings.TrimSpace(w); w != "" && len(out) < n {
			out = append(out, w)
		}
	}
	return out
}

func unixTime(sec int64) *time.Time {
	if sec <= 0 {
		return nil
	}
	if sec > 1e12 { // milliseconds
		sec /= 1000
	}
	t := time.Unix(sec, 0).UTC()
	return &t
}

// ---------- Simplify's GitHub lists of internships and new-grad roles ----------

type simplify struct{ name, label, repo string }

func (s simplify) Name() string          { return s.name }
func (s simplify) Label() string         { return s.label }
func (s simplify) Home() string          { return "https://github.com/SimplifyJobs/" + s.repo }
func (simplify) Interval() time.Duration { return 6 * time.Hour }
func (simplify) Keys() []string          { return nil }

func (s simplify) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	return studentList(ctx, c, s.name, FeedBase["simplify"]+"/"+s.repo+"/dev/.github/scripts/listings.json", q)
}

// listing is one entry of the listings.json file these lists share.
type listing struct {
	CompanyName string   `json:"company_name"`
	Title       string   `json:"title"`
	URL         string   `json:"url"`
	Locations   []string `json:"locations"`
	Active      bool     `json:"active"`
	Visible     *bool    `json:"is_visible"`
	DatePosted  int64    `json:"date_posted"`
	Sponsorship string   `json:"sponsorship"`
	Category    string   `json:"category"`
	Terms       []string `json:"terms"`
	Season      string   `json:"season"`
	Degrees     []string `json:"degrees"`
}

func studentList(ctx context.Context, c *Client, source, link string, q Query) ([]Posting, error) {
	var list []listing
	if err := c.GetJSON(ctx, link, &list); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range list {
		if !j.Active || (j.Visible != nil && !*j.Visible) || j.URL == "" {
			continue
		}
		if len(j.Terms) == 0 && j.Season != "" && j.Season != "null" {
			j.Terms = []string{j.Season}
		}
		line := func(label, v string) string { // an empty fact says nothing, so it gets no line
			if v == "" {
				return ""
			}
			return label + ": " + v
		}
		sponsorship := func(v string) string {
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "", "other": // the list's word for "not known"
				return ""
			case "u.s. citizenship is required":
				return v
			}
			return "Visa sponsorship: " + v
		}
		loc := strings.Join(j.Locations, " · ")
		p := Posting{
			Source: source, Company: j.CompanyName, Title: j.Title, Location: loc, Remote: isRemote(loc),
			URL: j.URL, PostedAt: unixTime(j.DatePosted),
			Description: joinNonEmpty("\n", line("Category", j.Category), line("Season", strings.Join(j.Terms, ", ")),
				sponsorship(j.Sponsorship), line("Degrees", strings.Join(j.Degrees, ", "))),
		}
		switch strings.ToLower(j.Sponsorship) {
		case "offers sponsorship":
			p.Flags = append(p.Flags, "sponsors-visa")
		case "does not offer sponsorship", "u.s. citizenship is required":
			p.Flags = append(p.Flags, "no-visa")
		}
		out = append(out, p)
	}
	return out, nil
}

// ---------- Amazon's own job search ----------

type amazon struct{}

func (amazon) Name() string            { return "amazon" }
func (amazon) Label() string           { return "Amazon jobs" }
func (amazon) Home() string            { return "https://www.amazon.jobs" }
func (amazon) Interval() time.Duration { return 3 * time.Hour }
func (amazon) Keys() []string          { return nil }

var amazonCountry = map[string]string{"in": "IND", "us": "USA", "gb": "GBR", "de": "DEU", "ca": "CAN", "ie": "IRL", "sg": "SGP", "jp": "JPN", "au": "AUS", "nl": "NLD", "fr": "FRA", "es": "ESP", "it": "ITA", "pl": "POL", "lu": "LUX", "il": "ISR", "ae": "ARE", "br": "BRA", "mx": "MEX", "cr": "CRI", "za": "ZAF"}

func (amazon) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	for _, kw := range firstN(q.Keywords, 4) {
		v := url.Values{"base_query": {kw}, "result_limit": {"100"}, "sort": {"recent"}, "offset": {"0"}}
		for _, cc := range q.Countries {
			if code, ok := amazonCountry[cc]; ok {
				v.Add("normalized_country_code[]", code)
			}
		}
		var resp struct {
			Jobs []struct {
				ID                      string `json:"id_icims"`
				Title                   string `json:"title"`
				NormalizedLocation      string `json:"normalized_location"`
				JobPath                 string `json:"job_path"`
				PostedDate              string `json:"posted_date"`
				Description             string `json:"description"`
				BasicQualifications     string `json:"basic_qualifications"`
				PreferredQualifications string `json:"preferred_qualifications"`
				Team                    any    `json:"team"`
			} `json:"jobs"`
		}
		if err := c.GetJSON(ctx, FeedBase["amazon"]+"/en/search.json?"+v.Encode(), &resp); err != nil {
			lastErr = err
			continue
		}
		for _, j := range resp.Jobs {
			if seen[j.JobPath] || j.JobPath == "" {
				continue
			}
			seen[j.JobPath] = true
			var posted *time.Time
			if t, err := time.Parse("January 2, 2006", j.PostedDate); err == nil {
				posted = &t
			}
			out = append(out, Posting{
				Source: "amazon", Company: "Amazon", ExternalID: j.ID, Title: j.Title, Location: j.NormalizedLocation,
				Remote: isRemote(j.NormalizedLocation), URL: FeedBase["amazon"] + j.JobPath, PostedAt: posted,
				Description: textutil.HTMLToText(j.Description + "<h3>Basic qualifications</h3>" + j.BasicQualifications +
					"<h3>Preferred qualifications</h3>" + j.PreferredQualifications),
			})
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return out, nil
}

// ---------- Hacker News "Who is hiring?" (monthly thread, via the Algolia HN API) ----------

type hn struct{}

func (hn) Name() string            { return "hn" }
func (hn) Label() string           { return "Hacker News: Who is hiring?" }
func (hn) Home() string            { return "https://news.ycombinator.com/submitted?id=whoishiring" }
func (hn) Interval() time.Duration { return 6 * time.Hour }
func (hn) Keys() []string          { return nil }

func (hn) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var stories struct {
		Hits []struct {
			ObjectID string `json:"objectID"`
			Title    string `json:"title"`
		} `json:"hits"`
	}
	if err := c.GetJSON(ctx, FeedBase["hn"]+"/search_by_date?tags=story,author_whoishiring&hitsPerPage=5", &stories); err != nil {
		return nil, err
	}
	thread := ""
	for _, h := range stories.Hits {
		if strings.HasPrefix(strings.ToLower(h.Title), "ask hn: who is hiring") {
			thread = h.ObjectID
			break
		}
	}
	if thread == "" {
		return nil, nil
	}
	var item struct {
		Children []struct {
			ID        int64  `json:"id"`
			Text      string `json:"text"`
			CreatedAt string `json:"created_at"`
		} `json:"children"`
	}
	if err := c.GetJSON(ctx, FeedBase["hn"]+"/items/"+thread, &item); err != nil {
		return nil, err
	}
	var out []Posting
	for _, ch := range item.Children {
		if strings.TrimSpace(ch.Text) == "" {
			continue
		}
		text := textutil.HTMLToText(ch.Text)
		head := strings.TrimSpace(strings.SplitN(text, "\n", 2)[0])
		company, title, loc := splitHNHeader(head)
		if company == "" || title == "" {
			continue
		}
		out = append(out, Posting{
			Source: "hn", Company: company, Title: title, Location: loc, Remote: isRemote(head),
			URL: fmt.Sprintf("https://news.ycombinator.com/item?id=%d", ch.ID), PostedAt: parseTime(ch.CreatedAt),
			Description: text, ExternalID: strconv.FormatInt(ch.ID, 10),
		})
	}
	return out, nil
}

var roleHint = []string{"engineer", "developer", "intern", "scientist", "designer", "researcher", "analyst", "manager", "lead", "architect", "sre", "devops", "swe", "programmer", "founding", "head of", "specialist"}

// splitHNHeader reads the usual "Company | Role(s) | Location | Remote | ..." first line.
func splitHNHeader(head string) (company, title, location string) {
	parts := strings.Split(head, "|")
	if len(parts) < 2 {
		return "", "", ""
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	company = parts[0]
	if i := strings.IndexAny(company, "(["); i > 0 {
		company = strings.TrimSpace(company[:i])
	}
	if len(company) > 60 {
		return "", "", ""
	}
	ti := -1
	for i := 1; i < len(parts) && ti < 0; i++ {
		l := strings.ToLower(parts[i])
		for _, w := range roleHint {
			if strings.Contains(l, w) {
				ti = i
				break
			}
		}
	}
	if ti < 0 {
		ti = 1
	}
	title = textutil.Truncate(parts[ti], 140)
	// The other parts come in any order: places, contract, pay, visa, tools. Only places are the location.
	var where, unknown []string
	for i := 1; i < len(parts); i++ {
		switch p := parts[i]; {
		case i == ti || p == "" || len(p) >= 80 || strings.HasPrefix(p, "http"):
		case hnNotPlace.MatchString(p) && !hnAtWork.MatchString(p):
		case places.Of(p) != "" || hnAtWork.MatchString(p):
			where = append(where, p)
		case len(p) < 40 && !strings.Contains(p, ","): // "Zug" yes, "Nodejs, AWS, Plaid" no
			unknown = append(unknown, p)
		}
	}
	if len(where) == 0 {
		where = firstN(unknown, 1)
	}
	return company, title, strings.Join(where, " · ")
}

var (
	hnAtWork   = regexp.MustCompile(`(?i)\b(remote|on-?\s?site|hybrid|in[- ]person|in[- ]office|worldwide|anywhere)\b`)
	hnNotPlace = regexp.MustCompile(`(?i)[$€£₹¥]|\d\s?k\b|\b(full|part)[- ]?time\b|\b(contract|permanent|equity|interns?|visa|salary|lpa|starting|series [a-e]|seed|yc)\b`)
)

// ---------- Himalayas (remote jobs) ----------

type himalayas struct{}

func (himalayas) Name() string            { return "himalayas" }
func (himalayas) Label() string           { return "Himalayas (remote)" }
func (himalayas) Home() string            { return "https://himalayas.app" }
func (himalayas) Interval() time.Duration { return 3 * time.Hour }
func (himalayas) Keys() []string          { return nil }

func (himalayas) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	for _, kw := range firstN(q.Keywords, 5) {
		for page := 1; page <= 2; page++ {
			var resp struct {
				Jobs []struct {
					Title                string   `json:"title"`
					CompanyName          string   `json:"companyName"`
					EmploymentType       string   `json:"employmentType"`
					Seniority            []string `json:"seniority"`
					LocationRestrictions []string `json:"locationRestrictions"`
					MinSalary            float64  `json:"minSalary"`
					MaxSalary            float64  `json:"maxSalary"`
					Currency             string   `json:"currency"`
					Description          string   `json:"description"`
					PubDate              int64    `json:"pubDate"`
					GUID                 string   `json:"guid"`
					ApplicationLink      string   `json:"applicationLink"`
				} `json:"jobs"`
			}
			u := fmt.Sprintf("%s/search?q=%s&page=%d", FeedBase["himalayas"], url.QueryEscape(kw), page)
			if err := c.GetJSON(ctx, u, &resp); err != nil {
				lastErr = err
				break
			}
			for _, j := range resp.Jobs {
				link := j.GUID
				if !strings.HasPrefix(link, "http") {
					link = j.ApplicationLink
				}
				if link == "" || seen[link] {
					continue
				}
				seen[link] = true
				loc := "Remote"
				if len(j.LocationRestrictions) > 0 {
					loc = "Remote (" + strings.Join(j.LocationRestrictions, ", ") + ")"
				}
				p := Posting{Source: "himalayas", Company: j.CompanyName, Title: j.Title, Location: loc, Remote: true,
					URL: link, PostedAt: unixTime(j.PubDate), Description: textutil.HTMLToText(j.Description)}
				if j.MaxSalary > 0 {
					p.Salary = fmt.Sprintf("%s %.0f–%.0f", j.Currency, j.MinSalary, j.MaxSalary)
				}
				out = append(out, p)
			}
			if len(resp.Jobs) < 20 {
				break
			}
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return out, nil
}

// ---------- Remote OK ----------

type remoteok struct{}

func (remoteok) Name() string            { return "remoteok" }
func (remoteok) Label() string           { return "Remote OK" }
func (remoteok) Home() string            { return "https://remoteok.com" }
func (remoteok) Interval() time.Duration { return 3 * time.Hour }
func (remoteok) Keys() []string          { return nil }

func (remoteok) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var raw []json.RawMessage
	if err := c.GetJSON(ctx, FeedBase["remoteok"], &raw); err != nil {
		return nil, err
	}
	var out []Posting
	for i, r := range raw {
		if i == 0 { // the first element is their terms notice
			continue
		}
		var j struct {
			Position    string   `json:"position"`
			Company     string   `json:"company"`
			Location    string   `json:"location"`
			Tags        []string `json:"tags"`
			Description string   `json:"description"`
			URL         string   `json:"url"`
			Date        string   `json:"date"`
			SalaryMin   float64  `json:"salary_min"`
			SalaryMax   float64  `json:"salary_max"`
		}
		if json.Unmarshal(r, &j) != nil || j.URL == "" {
			continue
		}
		loc := "Remote"
		if j.Location != "" {
			loc = "Remote (" + j.Location + ")"
		}
		p := Posting{Source: "remoteok", Company: j.Company, Title: j.Position, Location: loc, Remote: true,
			URL: j.URL, PostedAt: parseTime(j.Date),
			Description: textutil.HTMLToText(j.Description) + "\n\nTags: " + strings.Join(j.Tags, ", ")}
		if j.SalaryMax > 0 {
			p.Salary = fmt.Sprintf("USD %.0f–%.0f", j.SalaryMin, j.SalaryMax)
		}
		out = append(out, p)
	}
	return out, nil
}

// ---------- Remotive ----------

type remotive struct{}

func (remotive) Name() string            { return "remotive" }
func (remotive) Label() string           { return "Remotive (remote)" }
func (remotive) Home() string            { return "https://remotive.com" }
func (remotive) Interval() time.Duration { return 6 * time.Hour } // they ask for at most 4 fetches a day
func (remotive) Keys() []string          { return nil }

func (remotive) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var resp struct {
		Jobs []struct {
			URL                       string `json:"url"`
			Title                     string `json:"title"`
			CompanyName               string `json:"company_name"`
			PublicationDate           string `json:"publication_date"`
			CandidateRequiredLocation string `json:"candidate_required_location"`
			Salary                    string `json:"salary"`
			Description               string `json:"description"`
		} `json:"jobs"`
	}
	if err := c.GetJSON(ctx, FeedBase["remotive"]+"/remote-jobs", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Jobs))
	for _, j := range resp.Jobs {
		out = append(out, Posting{Source: "remotive", Company: j.CompanyName, Title: j.Title,
			Location: "Remote (" + j.CandidateRequiredLocation + ")", Remote: true, URL: j.URL,
			PostedAt: parseTime(j.PublicationDate), Salary: j.Salary, Description: textutil.HTMLToText(j.Description)})
	}
	return out, nil
}

// ---------- Jobicy (remote) ----------

type jobicy struct{}

func (jobicy) Name() string            { return "jobicy" }
func (jobicy) Label() string           { return "Jobicy (remote)" }
func (jobicy) Home() string            { return "https://jobicy.com" }
func (jobicy) Interval() time.Duration { return 3 * time.Hour }
func (jobicy) Keys() []string          { return nil }

func (jobicy) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	tags := firstN(q.Keywords, 4)
	if len(tags) == 0 {
		tags = []string{""}
	}
	for _, kw := range tags {
		var resp struct {
			Jobs []struct {
				URL            string `json:"url"`
				JobTitle       string `json:"jobTitle"`
				CompanyName    string `json:"companyName"`
				JobGeo         string `json:"jobGeo"`
				JobLevel       string `json:"jobLevel"`
				JobDescription string `json:"jobDescription"`
				PubDate        string `json:"pubDate"`
			} `json:"jobs"`
		}
		u := FeedBase["jobicy"] + "/jobs?count=100"
		if kw != "" {
			u += "&tag=" + url.QueryEscape(kw)
		}
		if err := c.GetJSON(ctx, u, &resp); err != nil {
			lastErr = err
			continue
		}
		for _, j := range resp.Jobs {
			if seen[j.URL] {
				continue
			}
			seen[j.URL] = true
			out = append(out, Posting{Source: "jobicy", Company: j.CompanyName, Title: j.JobTitle,
				Location: "Remote (" + j.JobGeo + ")", Remote: true, URL: j.URL, PostedAt: parseTime(j.PubDate),
				Description: textutil.HTMLToText(j.JobDescription)})
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return out, nil
}

// ---------- We Work Remotely (RSS) ----------

type weworkremotely struct{}

func (weworkremotely) Name() string            { return "weworkremotely" }
func (weworkremotely) Label() string           { return "We Work Remotely" }
func (weworkremotely) Home() string            { return "https://weworkremotely.com" }
func (weworkremotely) Interval() time.Duration { return 3 * time.Hour }
func (weworkremotely) Keys() []string          { return nil }

func (weworkremotely) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	data, err := c.GetBytes(ctx, FeedBase["weworkremotely"]+"/remote-jobs.rss")
	if err != nil {
		return nil, err
	}
	var rss struct {
		Items []struct {
			Title       string `xml:"title"`
			Region      string `xml:"region"`
			Country     string `xml:"country"`
			Category    string `xml:"category"`
			Type        string `xml:"type"`
			Description string `xml:"description"`
			PubDate     string `xml:"pubDate"`
			Link        string `xml:"link"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(data, &rss); err != nil {
		return nil, fmt.Errorf("weworkremotely: unexpected feed: %w", err)
	}
	var out []Posting
	for _, it := range rss.Items {
		company, title, ok := strings.Cut(it.Title, ":")
		if !ok {
			continue
		}
		var posted *time.Time
		if t, err := time.Parse(time.RFC1123Z, strings.TrimSpace(it.PubDate)); err == nil {
			posted = &t
		}
		out = append(out, Posting{Source: "weworkremotely", Company: strings.TrimSpace(company), Title: strings.TrimSpace(title),
			Location: "Remote (" + joinNonEmpty(", ", it.Region, it.Country) + ")", Remote: true, URL: strings.TrimSpace(it.Link),
			PostedAt: posted, Description: textutil.HTMLToText(it.Description)})
	}
	return out, nil
}

// ---------- Working Nomads ----------

type workingnomads struct{}

func (workingnomads) Name() string            { return "workingnomads" }
func (workingnomads) Label() string           { return "Working Nomads (remote)" }
func (workingnomads) Home() string            { return "https://www.workingnomads.com" }
func (workingnomads) Interval() time.Duration { return 3 * time.Hour }
func (workingnomads) Keys() []string          { return nil }

func (workingnomads) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var list []struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Description string `json:"description"`
		CompanyName string `json:"company_name"`
		Location    string `json:"location"`
		PubDate     string `json:"pub_date"`
	}
	if err := c.GetJSON(ctx, FeedBase["workingnomads"]+"/exposed_jobs/", &list); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(list))
	for _, j := range list {
		out = append(out, Posting{Source: "workingnomads", Company: j.CompanyName, Title: j.Title,
			Location: "Remote (" + j.Location + ")", Remote: true, URL: j.URL, PostedAt: parseTime(j.PubDate),
			Description: textutil.HTMLToText(j.Description)})
	}
	return out, nil
}

// ---------- Arbeitnow (mostly Germany and remote Europe) ----------

type arbeitnow struct{}

func (arbeitnow) Name() string            { return "arbeitnow" }
func (arbeitnow) Label() string           { return "Arbeitnow (Germany, Europe)" }
func (arbeitnow) Home() string            { return "https://www.arbeitnow.com" }
func (arbeitnow) Interval() time.Duration { return 3 * time.Hour }
func (arbeitnow) Keys() []string          { return nil }

func (arbeitnow) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var out []Posting
	for page := 1; page <= 2; page++ {
		var resp struct {
			Data []struct {
				CompanyName string `json:"company_name"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Remote      bool   `json:"remote"`
				URL         string `json:"url"`
				Location    string `json:"location"`
				CreatedAt   int64  `json:"created_at"`
			} `json:"data"`
		}
		if err := c.GetJSON(ctx, fmt.Sprintf("%s/job-board-api?page=%d", FeedBase["arbeitnow"], page), &resp); err != nil {
			if len(out) > 0 {
				break
			}
			return nil, err
		}
		for _, j := range resp.Data {
			loc := j.Location
			if j.Remote {
				loc = joinNonEmpty(" · ", j.Location, "Remote")
			}
			out = append(out, Posting{Source: "arbeitnow", Company: j.CompanyName, Title: j.Title, Location: loc,
				Remote: j.Remote, URL: j.URL, PostedAt: unixTime(j.CreatedAt), Description: textutil.HTMLToText(j.Description)})
		}
		if len(resp.Data) == 0 {
			break
		}
	}
	return out, nil
}

// ---------- Adzuna (search engine covering India, US, UK and 16 more countries; free key) ----------

type adzuna struct{}

func (adzuna) Name() string            { return "adzuna" }
func (adzuna) Label() string           { return "Adzuna (India, US, UK and more; free key)" }
func (adzuna) Home() string            { return "https://www.adzuna.com" }
func (adzuna) Interval() time.Duration { return 6 * time.Hour }
func (adzuna) Keys() []string          { return []string{"ADZUNA_APP_ID", "ADZUNA_APP_KEY"} }

var adzunaCountries = map[string]bool{"gb": true, "us": true, "at": true, "au": true, "be": true, "br": true, "ca": true, "ch": true, "de": true, "es": true, "fr": true, "in": true, "it": true, "mx": true, "nl": true, "nz": true, "pl": true, "sg": true, "za": true}

func (adzuna) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	id, key := q.Key("ADZUNA_APP_ID"), q.Key("ADZUNA_APP_KEY")
	if id == "" || key == "" {
		return nil, fmt.Errorf("needs ADZUNA_APP_ID and ADZUNA_APP_KEY in ai-keys.env (free at developer.adzuna.com)")
	}
	want := q.Countries
	if len(want) == 0 {
		want = q.countriesOr(3)
	}
	var countries []string
	for _, cc := range want {
		if adzunaCountries[cc] {
			countries = append(countries, cc)
		}
	}
	if len(countries) == 0 {
		return nil, fmt.Errorf("Adzuna has no jobs for your countries; it covers the US, UK, India and 16 others")
	}
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	for _, cc := range firstN(countries, 4) {
		for _, kw := range firstN(q.Keywords, 3) {
			v := url.Values{"app_id": {id}, "app_key": {key}, "what": {kw}, "results_per_page": {"50"},
				"max_days_old": {"30"}, "sort_by": {"date"}, "content-type": {"application/json"}}
			var resp struct {
				Results []struct {
					ID          string  `json:"id"`
					Title       string  `json:"title"`
					Description string  `json:"description"`
					RedirectURL string  `json:"redirect_url"`
					Created     string  `json:"created"`
					SalaryMin   float64 `json:"salary_min"`
					SalaryMax   float64 `json:"salary_max"`
					Company     struct {
						DisplayName string `json:"display_name"`
					} `json:"company"`
					Location struct {
						DisplayName string `json:"display_name"`
					} `json:"location"`
				} `json:"results"`
			}
			if err := c.GetJSON(ctx, fmt.Sprintf("%s/jobs/%s/search/1?%s", FeedBase["adzuna"], cc, v.Encode()), &resp); err != nil {
				lastErr = err
				continue
			}
			for _, j := range resp.Results {
				if seen[j.ID] {
					continue
				}
				seen[j.ID] = true
				p := Posting{Source: "adzuna", ExternalID: j.ID, Company: j.Company.DisplayName,
					Title: textutil.HTMLToText(j.Title), Location: j.Location.DisplayName, Remote: isRemote(j.Location.DisplayName, j.Title),
					URL: j.RedirectURL, PostedAt: parseTime(j.Created), Description: textutil.HTMLToText(j.Description)}
				if j.SalaryMax > 0 {
					p.Salary = fmt.Sprintf("%.0f–%.0f (Adzuna estimate, local currency)", j.SalaryMin, j.SalaryMax)
				}
				out = append(out, p)
			}
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, redactKey(lastErr, key)
	}
	return out, nil
}

// redactKey keeps API keys out of error messages (they end up in scan logs).
func redactKey(err error, key string) error {
	if key == "" {
		return err
	}
	return fmt.Errorf("%s", strings.ReplaceAll(err.Error(), key, "***"))
}

// ---------- countries ----------

// CountryCodes turns place names ("India", "Lagos", "Europe") into country codes, in order.
func CountryCodes(where ...string) []string { return places.Codes(where...) }

// countriesOr returns up to n countries to search. With none chosen it is the user's
// own country, then the two biggest English-language job markets.
func (q Query) countriesOr(n int) []string {
	if len(q.Countries) > 0 {
		return firstN(q.Countries, n)
	}
	var out []string
	for _, c := range []string{q.Home, "us", "gb"} {
		if c != "" && (len(out) == 0 || out[0] != c) {
			out = append(out, c)
		}
	}
	return firstN(out, n)
}
