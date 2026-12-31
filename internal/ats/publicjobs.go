package ats

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Public employment services. They list jobs of every trade, not only office work, and most
// employers in their countries have to or choose to post there.

func init() {
	FeedBase["eures"] = "https://europa.eu/eures"
	FeedBase["nhs"] = "https://www.jobs.nhs.uk"
	FeedBase["teaching"] = "https://teaching-vacancies.service.gov.uk"
	FeedBase["jobbank"] = "https://www.jobbank.gc.ca"
}

// asked reports whether the user looks for work in one of these countries. No country at all
// means anywhere, and then their own country decides.
func asked(q Query, codes ...string) bool {
	if len(q.Countries) == 0 {
		return slices.Contains(codes, q.Home)
	}
	return slices.ContainsFunc(q.Countries, func(c string) bool { return slices.Contains(codes, c) })
}

func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// publicGap is the pause between two requests to the same public service, replaceable in tests.
var publicGap = time.Second

// ---------- EURES: the public employment services of the EU, Norway, Iceland, Liechtenstein, Switzerland ----------

type eures struct{}

func (eures) Name() string { return "eures" }
func (eures) Label() string {
	return "EURES, European Labour Authority: jobs of the public employment services of 31 countries"
}
func (eures) Home() string            { return "https://eures.europa.eu" }
func (eures) Interval() time.Duration { return 6 * time.Hour }
func (eures) Keys() []string          { return nil }

var euresCountries = strings.Fields("at be bg hr cy cz dk ee fi fr de gr hu ie it lv lt lu mt nl pl pt ro sk si es se no is li ch")

func (eures) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var where []string
	for _, cc := range q.Countries {
		if slices.Contains(euresCountries, cc) {
			where = append(where, strings.Replace(cc, "gr", "el", 1)) // EURES writes Greece the way the EU does
		}
	}
	if len(where) == 0 && asked(q, euresCountries...) {
		where = []string{strings.Replace(q.Home, "gr", "el", 1)}
	}
	if len(where) == 0 {
		return nil, nil
	}
	var out []Posting
	seen := map[string]bool{}
	for i, kw := range firstN(q.Keywords, 6) {
		if i > 0 {
			if err := wait(ctx, publicGap); err != nil {
				return out, err
			}
		}
		none := []string{}
		body := map[string]any{"resultsPerPage": 50, "page": 1, "sortSearch": "MOST_RECENT", "publicationPeriod": "LAST_WEEK",
			"keywords":      []map[string]string{{"keyword": kw, "specificSearchCode": "EVERYWHERE"}},
			"locationCodes": where, "sessionId": "touchgrass", "requestLanguage": "en", "minNumberPost": nil,
			"occupationUris": none, "skillUris": none, "requiredExperienceCodes": none, "positionScheduleCodes": none, "sectorCodes": none,
			"educationAndQualificationLevelCodes": none, "positionOfferingCodes": none, "euresFlagCodes": none, "otherBenefitsCodes": none, "requiredLanguages": none}
		var res struct {
			Jobs []struct {
				ID          string              `json:"id"`
				Title       string              `json:"title"`
				Description string              `json:"description"`
				Created     int64               `json:"creationDate"`
				Where       map[string][]string `json:"locationMap"`
				Employer    struct {
					Name string `json:"name"`
				} `json:"employer"`
			} `json:"jvs"`
		}
		if err := c.PostJSON(ctx, FeedBase["eures"]+"/api/jv-searchengine/public/jv-search/search", body, &res); err != nil {
			if len(out) > 0 {
				return out, nil // what the first words brought is worth keeping
			}
			return nil, err
		}
		for _, j := range res.Jobs {
			if j.ID == "" || seen[j.ID] || j.Title == "" {
				continue
			}
			seen[j.ID] = true
			var in []string
			for cc := range j.Where {
				if cc = strings.ToLower(cc); cc == "el" {
					cc = "gr"
				}
				if n := places.Name(cc); n != "" {
					in = append(in, places.Title(n))
				}
			}
			slices.Sort(in)
			company := strings.TrimSpace(j.Employer.Name)
			if company == "" {
				company = "Employer not named"
			}
			out = append(out, Posting{Source: "eures", ExternalID: j.ID, Company: company, Title: textutil.Tidy(textutil.HTMLToText(j.Title)),
				Location: strings.Join(in, " · "), URL: "https://europa.eu/eures/portal/jv-se/jv-details/" + url.PathEscape(j.ID) + "?lang=en",
				PostedAt: unixTime(j.Created), Description: textutil.HTMLToText(j.Description)})
		}
	}
	return out, nil
}

// ---------- NHS Jobs: health care in England and Wales (its API for outside programs) ----------

type nhs struct{}

func (nhs) Name() string            { return "nhs-jobs" }
func (nhs) Label() string           { return "NHS Jobs: health care in England and Wales" }
func (nhs) Home() string            { return "https://www.jobs.nhs.uk" }
func (nhs) Interval() time.Duration { return 6 * time.Hour }
func (nhs) Keys() []string          { return nil }

func (nhs) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if !asked(q, "gb") {
		return nil, nil
	}
	var out []Posting
	seen := map[string]bool{}
	for i, kw := range firstN(q.Keywords, 4) {
		for page := 1; page <= 3; page++ { // ten a page, newest matches first
			if i+page > 1 {
				if err := wait(ctx, publicGap); err != nil {
					return out, err
				}
			}
			data, err := c.GetBytes(ctx, fmt.Sprintf("%s/api/v1/search_xml?keyword=%s&page=%d", FeedBase["nhs"], url.QueryEscape(kw), page))
			if err != nil {
				if len(out) > 0 {
					return out, nil
				}
				return nil, err
			}
			var res struct {
				Jobs []struct {
					ID          string   `xml:"id"`
					Title       string   `xml:"title"`
					Description string   `xml:"description"`
					Employer    string   `xml:"employer"`
					Type        string   `xml:"type"`
					Salary      string   `xml:"salary"`
					Closes      string   `xml:"closeDate"`
					Posted      string   `xml:"postDate"`
					URL         string   `xml:"url"`
					Where       []string `xml:"locations>location"`
				} `xml:"vacancyDetails"`
			}
			if err := xml.Unmarshal(data, &res); err != nil {
				return out, fmt.Errorf("nhs-jobs: unexpected answer: %w", err)
			}
			for _, j := range res.Jobs {
				if j.URL == "" || seen[j.ID] {
					continue
				}
				seen[j.ID] = true
				p := Posting{Source: "nhs-jobs", ExternalID: j.ID, Company: strings.TrimSpace(j.Employer), Title: textutil.Tidy(j.Title), Salary: strings.TrimSpace(j.Salary),
					Location: joinNonEmpty(", ", strings.Join(j.Where, " · "), "United Kingdom"), URL: j.URL, Description: textutil.HTMLToText(j.Description)}
				if j.Closes != "" { // the text ends in "...", so its page is read before anything is scored
					p.Description += "\n\nContract: " + j.Type + "\nClosing date: " + j.Closes
				}
				if len(j.Posted) >= 10 {
					if t, err := time.Parse("2006-01-02", j.Posted[:10]); err == nil {
						p.PostedAt = &t
					}
				}
				out = append(out, p)
			}
			if len(res.Jobs) < 10 {
				break
			}
		}
	}
	return out, nil
}

// ---------- Teaching Vacancies: schools in England (Department for Education, Open Government Licence) ----------

type teaching struct{}

func (teaching) Name() string { return "teaching-vacancies" }
func (teaching) Label() string {
	return "Teaching Vacancies: schools in England (Department for Education)"
}
func (teaching) Home() string            { return "https://teaching-vacancies.service.gov.uk" }
func (teaching) Interval() time.Duration { return 12 * time.Hour }
func (teaching) Keys() []string          { return nil }

var schoolWork = regexp.MustCompile(`(?i)teach|school|educat|tutor|classroom|lectur|pupil|pastoral|safeguard|send\b|nursery|early years|headteacher|curriculum|caretaker|exam`)

func (teaching) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if !asked(q, "gb") || !slices.ContainsFunc(q.Keywords, schoolWork.MatchString) { // its list cannot be searched, and a cook need not download it
		return nil, nil
	}
	var out []Posting
	for page := 1; page <= 10; page++ { // the newest thousand
		if page > 1 {
			if err := wait(ctx, publicGap); err != nil {
				return out, err
			}
		}
		var res struct {
			Data []struct {
				Title       string `json:"title"`
				Posted      string `json:"datePosted"`
				Until       string `json:"validThrough"`
				Description string `json:"description"`
				URL         string `json:"url"`
				Place       struct {
					Address struct {
						Town   string `json:"addressLocality"`
						Region string `json:"addressRegion"`
					} `json:"address"`
				} `json:"jobLocation"`
				Pay struct {
					Value struct {
						Value any `json:"value"`
					} `json:"value"`
				} `json:"baseSalary"`
				School struct {
					Name string `json:"name"`
				} `json:"hiringOrganization"`
			} `json:"data"`
			Meta struct {
				Pages int `json:"totalPages"`
			} `json:"meta"`
		}
		if err := c.GetJSON(ctx, fmt.Sprintf("%s/api/v1/jobs.json?page=%d", FeedBase["teaching"], page), &res); err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		for _, j := range res.Data {
			if j.URL == "" || j.Title == "" {
				continue
			}
			p := Posting{Source: "teaching-vacancies", ExternalID: j.URL[strings.LastIndex(j.URL, "/")+1:], Company: j.School.Name, Title: strings.TrimSpace(j.Title),
				Location: joinNonEmpty(", ", j.Place.Address.Town, j.Place.Address.Region, "United Kingdom"), URL: j.URL, Description: textutil.HTMLToText(j.Description)}
			if s, ok := j.Pay.Value.Value.(string); ok {
				p.Salary = strings.ReplaceAll(strings.TrimSpace(strings.TrimPrefix("GBP "+s, "GBP £")), "£", "")
				if !strings.HasPrefix(p.Salary, "GBP") {
					p.Salary = "GBP " + p.Salary
				}
			}
			if len(j.Until) >= 10 {
				p.Description += "\n\nClosing date: " + j.Until[:10]
			}
			if t, err := time.Parse("2006-01-02", j.Posted); err == nil {
				p.PostedAt = &t
			}
			out = append(out, p)
		}
		if page >= res.Meta.Pages {
			break
		}
	}
	return out, nil
}

// ---------- Job Bank: the Government of Canada's job site ----------

type jobbank struct{}

func (jobbank) Name() string            { return "jobbank-canada" }
func (jobbank) Label() string           { return "Job Bank: the Government of Canada's job site" }
func (jobbank) Home() string            { return "https://www.jobbank.gc.ca" }
func (jobbank) Interval() time.Duration { return 6 * time.Hour }
func (jobbank) Keys() []string          { return nil }

var bankLine = regexp.MustCompile(`(?is)<strong>\s*([^<:]+):\s*</strong>\s*([^<]*)`)

func (jobbank) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if !asked(q, "ca") {
		return nil, nil
	}
	var out []Posting
	seen := map[string]bool{}
	for i, kw := range firstN(q.Keywords, 4) {
		if i > 0 {
			if err := wait(ctx, 5*publicGap); err != nil { // the pause its robots.txt asks for
				return out, err
			}
		}
		data, err := c.GetBytes(ctx, FeedBase["jobbank"]+"/jobsearch/feed/jobSearchRSSfeed?searchstring="+url.QueryEscape(kw)+"&locationstring=")
		if err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		var feed struct {
			Entries []struct {
				Title string `xml:"title"`
				Link  struct {
					Href string `xml:"href,attr"`
				} `xml:"link"`
				Updated string `xml:"updated"`
				Summary string `xml:"summary"`
			} `xml:"entry"`
		}
		if err := xml.Unmarshal(data, &feed); err != nil {
			return out, fmt.Errorf("jobbank-canada: unexpected feed: %w", err)
		}
		for _, e := range feed.Entries {
			if e.Link.Href == "" || seen[e.Link.Href] {
				continue
			}
			seen[e.Link.Href] = true
			at := map[string]string{}
			for _, m := range bankLine.FindAllStringSubmatch(e.Summary, -1) {
				at[strings.ToLower(m[1])] = textutil.Tidy(textutil.HTMLToText(m[2]))
			}
			p := Posting{Source: "jobbank-canada", ExternalID: e.Link.Href[strings.LastIndex(e.Link.Href, "/")+1:], Company: at["employer"], Title: strings.TrimSpace(e.Title),
				Location: joinNonEmpty(", ", at["location"], "Canada"), Salary: strings.ReplaceAll(at["salary"], "$", "CA$"), URL: e.Link.Href}
			if p.Company == "" {
				p.Company = "Employer not named"
			}
			if t, err := time.Parse(time.RFC3339, e.Updated); err == nil {
				p.PostedAt = &t
			}
			out = append(out, p)
		}
	}
	return out, nil
}
