package ats

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// webSearch finds postings on LinkedIn, Indeed and Naukri through a SearXNG instance
// the user runs. It reads only what search engines already show (title, link, snippet)
// and never opens the job sites, so what it knows about a job is short.
type webSearch struct{}

func (webSearch) Name() string { return "web-search" }
func (webSearch) Label() string {
	return "Web search through your own SearXNG: LinkedIn, Indeed, Naukri"
}
func (webSearch) Home() string            { return "https://docs.searxng.org" }
func (webSearch) Interval() time.Duration { return 12 * time.Hour }
func (webSearch) Keys() []string          { return []string{"SEARXNG_URL"} }

// webSites are the job sites asked for, one query each.
var webSites = []string{"linkedin.com/jobs/view", "indeed.com/viewjob", "naukri.com/job-listings"}

var (
	naukriJobURL = regexp.MustCompile(`^https?://(?:www\.)?naukri\.com/(job-listings-[^\s?#]*?-(\d{6,}))(?:[?#]|$)`)
	liHiring     = regexp.MustCompile(`^(.+?) hiring (.+?)(?: in ([^|]+?))?\s*(?:\|\s*LinkedIn.*)?$`)
	yearsPart    = regexp.MustCompile(`(?i)\d+\s*(?:to|-)\s*\d+\s*years?`)
)

func (webSearch) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	base := strings.TrimRight(q.Key("SEARXNG_URL"), "/")
	if base == "" {
		return nil, fmt.Errorf("needs SEARXNG_URL in ai-keys.env: the address of your SearXNG, e.g. http://localhost:8080")
	}
	if u, err := url.Parse(base); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("SEARXNG_URL must be a web address such as http://localhost:8080")
	}
	var where []string
	for _, cc := range q.countriesOr(2) {
		if n := places.Name(cc); n != "" {
			where = append(where, n)
		}
	}
	if len(where) == 0 {
		where = []string{""}
	}
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	first := true
	for _, place := range where {
		for _, kw := range firstN(q.Keywords, 2) {
			for _, site := range webSites {
				if !first { // the search engines behind SearXNG limit bursts
					if err := pause(ctx); err != nil {
						return out, err
					}
				}
				first = false
				v := url.Values{"q": {strings.TrimSpace("site:" + site + " " + kw + " " + place)}, "format": {"json"}, "time_range": {"month"}}
				var resp struct {
					Results []struct {
						URL       string `json:"url"`
						Title     string `json:"title"`
						Content   string `json:"content"`
						Published string `json:"publishedDate"`
					} `json:"results"`
					Unresponsive [][]any `json:"unresponsive_engines"`
				}
				if err := c.GetJSON(ctx, base+"/search?"+v.Encode(), &resp); err != nil {
					if strings.Contains(err.Error(), "HTTP 403") {
						return out, fmt.Errorf("your SearXNG refused JSON: add json to search.formats in its settings.yml")
					}
					return out, fmt.Errorf("could not read your SearXNG at %s: %w", base, err)
				}
				if len(resp.Results) == 0 && len(resp.Unresponsive) > 0 {
					lastErr = fmt.Errorf("the search engines behind your SearXNG did not answer (%v)", resp.Unresponsive[0])
				}
				for _, r := range resp.Results {
					p, ok := webPosting(r.URL, r.Title)
					if !ok || seen[p.URL] {
						continue
					}
					seen[p.URL] = true
					p.Description = strings.Join(strings.Fields(r.Content), " ")
					p.PostedAt = looseTime(r.Published)
					p.Remote = isRemote(p.Location, p.Title)
					out = append(out, p)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil, lastErr
	}
	return out, nil
}

// webPosting reads a posting from a search result's link and title. Links to search
// pages, company pages and other sites are not postings.
func webPosting(link, title string) (Posting, bool) {
	title = strings.Join(strings.Fields(title), " ")
	p := Posting{Source: "web-search"}
	if m := liJobURL.FindStringSubmatch(link); m != nil {
		h := liHiring.FindStringSubmatch(title) // "Acme hiring Engineer in Pune, India | LinkedIn"
		if h == nil {
			return p, false
		}
		p.ExternalID, p.URL, p.Flags = m[1], "https://www.linkedin.com/jobs/view/"+m[1], viaSite("LinkedIn")
		p.Company, p.Title, p.Location = h[1], h[2], h[3]
		return p, true
	}
	if m := indeedJobURL.FindStringSubmatch(link); m != nil { // "Engineer - Pune, Maharashtra - Indeed.com"
		parts := strings.Split(title, " - ")
		if n := len(parts); n > 1 && strings.Contains(strings.ToLower(parts[n-1]), "indeed") {
			parts = parts[:n-1]
		}
		if n := len(parts); n > 1 {
			p.Location, parts = parts[n-1], parts[:n-1]
		}
		p.ExternalID, p.URL, p.Flags = m[2], "https://"+m[1]+"/viewjob?jk="+m[2], viaSite("Indeed")
		p.Title = strings.Join(parts, " - ")
		// Results don't name the employer. The id keeps two unknown employers from looking like one.
		p.Company = "Unknown employer (Indeed " + m[2][:6] + ")"
		return p, p.Title != ""
	}
	if m := naukriJobURL.FindStringSubmatch(link); m != nil { // "Engineer - Pune - Acme - 0 to 2 years of experience"
		parts := strings.Split(title, " - ")
		for i, s := range parts {
			if yearsPart.MatchString(s) {
				parts = parts[:i]
				break
			}
		}
		n := len(parts)
		if n < 3 {
			return p, false
		}
		p.ExternalID, p.URL, p.Flags = m[2], "https://www.naukri.com/"+m[1], viaSite("Naukri")
		p.Title, p.Location, p.Company = strings.Join(parts[:n-2], " - "), parts[n-2], parts[n-1]
		return p, true
	}
	return p, false
}
