package ats

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Search engines that list postings from many job sites, LinkedIn, Indeed, Glassdoor
// and Naukri among them. Each of these is a licensed API the user brings their own key
// for, and every job keeps the name of the site it was published on. (Reading LinkedIn
// and Indeed directly is in scrape.go, and is off unless the user turns it on.)

// viaSite records which job site a posting was published on, as a flag the dashboard shows.
func viaSite(site string) []string {
	site = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(site), "via "))
	if site == "" {
		return nil
	}
	return []string{"via:" + strings.Join(strings.Fields(site), "_")} // flags are space-separated
}

// preferDirect picks the employer's own link when the engine offers one, else the first.
func preferDirect(links []struct {
	site, link string
	direct     bool
}) (string, string) {
	for _, l := range links {
		if l.direct && l.link != "" {
			return l.link, l.site
		}
	}
	for _, l := range links {
		if l.link != "" {
			return l.link, l.site
		}
	}
	return "", ""
}

// ---------- JSearch (Google for Jobs: LinkedIn, Indeed, Glassdoor, ZipRecruiter and more; key) ----------

type jsearch struct{}

func (jsearch) Name() string            { return "jsearch" }
func (jsearch) Label() string           { return "JSearch: LinkedIn, Indeed, Glassdoor and more (free key)" }
func (jsearch) Home() string            { return "https://www.openwebninja.com/api/jsearch" }
func (jsearch) Interval() time.Duration { return 12 * time.Hour } // free plans are small: two reads a day
func (jsearch) Keys() []string          { return []string{"JSEARCH_API_KEY"} }

func (jsearch) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	base, hdr := FeedBase["jsearch"], map[string]string{}
	key := q.Key("JSEARCH_API_KEY")
	if rk := q.Key("RAPIDAPI_KEY"); key == "" && rk != "" { // the same API, bought through RapidAPI
		key, base = rk, FeedBase["jsearch-rapid"]
		hdr["x-rapidapi-key"], hdr["x-rapidapi-host"] = rk, "jsearch.p.rapidapi.com"
	} else {
		hdr["x-api-key"] = key
	}
	if key == "" {
		return nil, fmt.Errorf("needs JSEARCH_API_KEY in ai-keys.env (free at openwebninja.com), or RAPIDAPI_KEY if you subscribed to JSearch on RapidAPI")
	}
	countries := q.countriesOr(3)
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	for _, cc := range countries {
		for _, kw := range firstN(q.Keywords, 2) {
			v := url.Values{"query": {kw}, "country": {cc}, "date_posted": {"month"}, "num_pages": {"1"}}
			var resp struct {
				Data struct {
					Jobs []struct {
						ID          string  `json:"job_id"`
						Title       string  `json:"job_title"`
						Employer    string  `json:"employer_name"`
						Publisher   string  `json:"job_publisher"`
						ApplyLink   string  `json:"job_apply_link"`
						Direct      bool    `json:"job_apply_is_direct"`
						Description string  `json:"job_description"`
						Remote      *bool   `json:"job_is_remote"`
						PostedUnix  int64   `json:"job_posted_at_timestamp"`
						Location    string  `json:"job_location"`
						City        string  `json:"job_city"`
						State       string  `json:"job_state"`
						Country     string  `json:"job_country"`
						MinSalary   float64 `json:"job_min_salary"`
						MaxSalary   float64 `json:"job_max_salary"`
						Period      string  `json:"job_salary_period"`
						Options     []struct {
							Publisher string `json:"publisher"`
							Link      string `json:"apply_link"`
							Direct    bool   `json:"is_direct"`
						} `json:"apply_options"`
					} `json:"jobs"`
				} `json:"data"`
			}
			if err := c.GetJSONWith(ctx, base+"/search-v2?"+v.Encode(), hdr, &resp); err != nil {
				lastErr = err
				continue
			}
			for _, j := range resp.Data.Jobs {
				if j.ID == "" || seen[j.ID] || j.ApplyLink == "" {
					continue
				}
				seen[j.ID] = true
				loc := j.Location
				if loc == "" {
					loc = joinNonEmpty(", ", j.City, j.State)
				}
				if j.Country != "" && !strings.Contains(strings.ToUpper(loc), strings.ToUpper(j.Country)) {
					loc = joinNonEmpty(", ", loc, strings.ToUpper(j.Country))
				}
				links := []struct {
					site, link string
					direct     bool
				}{{j.Publisher, j.ApplyLink, j.Direct}}
				for _, o := range j.Options {
					links = append(links, struct {
						site, link string
						direct     bool
					}{o.Publisher, o.Link, o.Direct})
				}
				apply, _ := preferDirect(links)
				p := Posting{Source: "jsearch", ExternalID: j.ID, Company: j.Employer, Title: j.Title, Location: loc,
					Remote: j.Remote != nil && *j.Remote || isRemote(loc, j.Title), URL: j.ApplyLink, ApplyURL: apply,
					PostedAt: unixTime(j.PostedUnix), Description: textutil.HTMLToText(j.Description), Flags: viaSite(j.Publisher)}
				if j.MaxSalary > 0 {
					p.Salary = fmt.Sprintf("%.0f–%.0f per %s (as listed, local currency)", j.MinSalary, j.MaxSalary, strings.ToLower(j.Period))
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

// ---------- Google Jobs through SerpApi (LinkedIn, Indeed, Naukri, Glassdoor…; free key) ----------

type googleJobs struct{}

func (googleJobs) Name() string { return "google-jobs" }
func (googleJobs) Label() string {
	return "Google Jobs via SerpApi: LinkedIn, Indeed, Naukri and more (free key)"
}
func (googleJobs) Home() string            { return "https://serpapi.com/google-jobs-api" }
func (googleJobs) Interval() time.Duration { return 12 * time.Hour } // the free plan is 250 searches a month
func (googleJobs) Keys() []string          { return []string{"SERPAPI_API_KEY"} }

var relAgo = regexp.MustCompile(`(?i)(\d+)\+?\s*(hour|day|week|month)s?\s+ago`)

// agoTime turns "4 days ago" into a time (Google gives no date).
func agoTime(s string, now time.Time) *time.Time {
	m := relAgo.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	n := 0
	fmt.Sscan(m[1], &n)
	unit := map[string]time.Duration{"hour": time.Hour, "day": 24 * time.Hour, "week": 7 * 24 * time.Hour, "month": 30 * 24 * time.Hour}[strings.ToLower(m[2])]
	t := now.Add(-time.Duration(n) * unit).UTC()
	return &t
}

func (googleJobs) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	key := q.Key("SERPAPI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("needs SERPAPI_API_KEY in ai-keys.env (free at serpapi.com, 250 searches a month)")
	}
	countries := q.countriesOr(2)
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	now := time.Now()
	for _, cc := range countries {
		for _, kw := range firstN(q.Keywords, 2) {
			v := url.Values{"engine": {"google_jobs"}, "q": {kw}, "gl": {cc}, "hl": {"en"}, "api_key": {key}}
			var resp struct {
				Jobs []struct {
					Title       string `json:"title"`
					Company     string `json:"company_name"`
					Location    string `json:"location"`
					Via         string `json:"via"`
					ShareLink   string `json:"share_link"`
					Description string `json:"description"`
					JobID       string `json:"job_id"`
					Detected    struct {
						PostedAt string `json:"posted_at"`
						Salary   string `json:"salary"`
						WFH      bool   `json:"work_from_home"`
					} `json:"detected_extensions"`
					Options []struct {
						Title string `json:"title"`
						Link  string `json:"link"`
					} `json:"apply_options"`
				} `json:"jobs_results"`
				Error string `json:"error"`
			}
			if err := c.GetJSON(ctx, FeedBase["google-jobs"]+"/search.json?"+v.Encode(), &resp); err != nil {
				lastErr = err
				continue
			}
			if resp.Error != "" && len(resp.Jobs) == 0 {
				if !strings.Contains(strings.ToLower(resp.Error), "hasn't returned any results") {
					lastErr = fmt.Errorf("SerpApi: %s", resp.Error)
				}
				continue
			}
			for _, j := range resp.Jobs {
				link := j.ShareLink
				if len(j.Options) > 0 && j.Options[0].Link != "" {
					link = j.Options[0].Link
				}
				id := j.JobID
				if id == "" {
					id = base64.RawURLEncoding.EncodeToString([]byte(j.Company + "|" + j.Title + "|" + j.Location))
				}
				if link == "" || seen[id] {
					continue
				}
				seen[id] = true
				out = append(out, Posting{Source: "google-jobs", ExternalID: id, Company: j.Company, Title: j.Title,
					Location: j.Location, Remote: j.Detected.WFH || isRemote(j.Location, j.Title), URL: link,
					PostedAt: agoTime(j.Detected.PostedAt, now), Description: textutil.HTMLToText(j.Description),
					Salary: j.Detected.Salary, Flags: viaSite(j.Via)})
			}
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, redactKey(lastErr, key)
	}
	return out, nil
}

// ---------- Jooble (aggregator, one free key per country) ----------

type jooble struct{}

func (jooble) Name() string            { return "jooble" }
func (jooble) Label() string           { return "Jooble: many job sites in 60+ countries (free key)" }
func (jooble) Home() string            { return "https://jooble.org" }
func (jooble) Interval() time.Duration { return 6 * time.Hour }
func (jooble) Keys() []string          { return []string{"JOOBLE_API_KEY"} }

func (jooble) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	key := q.Key("JOOBLE_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("needs JOOBLE_API_KEY in ai-keys.env (free at jooble.org/api/about)")
	}
	// A Jooble key belongs to one country's site; JOOBLE_COUNTRY (in, gb, de…) names it. Empty = jooble.org (US).
	sub := strings.ToLower(strings.TrimSpace(q.Key("JOOBLE_COUNTRY")))
	if sub != "" && sub != "us" {
		sub += "."
	} else {
		sub = ""
	}
	endpoint := fmt.Sprintf(FeedBase["jooble"], sub) + "/" + key
	var out []Posting
	seen := map[string]bool{}
	var lastErr error
	for _, kw := range firstN(q.Keywords, 3) {
		var resp struct {
			Jobs []struct {
				ID       json.Number `json:"id"`
				Title    string      `json:"title"`
				Location string      `json:"location"`
				Snippet  string      `json:"snippet"`
				Salary   string      `json:"salary"`
				Source   string      `json:"source"`
				Link     string      `json:"link"`
				Company  string      `json:"company"`
				Updated  string      `json:"updated"`
			} `json:"jobs"`
		}
		if err := c.PostJSON(ctx, endpoint, map[string]any{"keywords": kw, "page": 1}, &resp); err != nil {
			lastErr = err
			continue
		}
		for _, j := range resp.Jobs {
			id := j.ID.String()
			if j.Link == "" || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, Posting{Source: "jooble", ExternalID: id, Company: j.Company, Title: textutil.HTMLToText(j.Title),
				Location: j.Location, Remote: isRemote(j.Location, j.Title), URL: j.Link, PostedAt: looseTime(j.Updated),
				Description: textutil.HTMLToText(j.Snippet), Salary: j.Salary, Flags: viaSite(j.Source)})
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, redactKey(lastErr, key)
	}
	return out, nil
}

// looseTime reads the date formats these engines use, with or without a zone.
func looseTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.9999999", "2006-01-02T15:04:05", "2006-01-02", "02/01/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			t = t.UTC()
			return &t
		}
	}
	return nil
}

// ---------- Reed (UK; free key) ----------

type reed struct{}

func (reed) Name() string            { return "reed" }
func (reed) Label() string           { return "Reed (UK; free key)" }
func (reed) Home() string            { return "https://www.reed.co.uk" }
func (reed) Interval() time.Duration { return 6 * time.Hour }
func (reed) Keys() []string          { return []string{"REED_API_KEY"} }

func (reed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	key := q.Key("REED_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("needs REED_API_KEY in ai-keys.env (free at reed.co.uk/developers)")
	}
	hdr := map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(key+":"))}
	var out []Posting
	seen := map[int64]bool{}
	var lastErr error
	for _, kw := range firstN(q.Keywords, 3) {
		v := url.Values{"keywords": {kw}, "resultsToTake": {"100"}}
		var resp struct {
			Results []struct {
				ID          int64   `json:"jobId"`
				Employer    string  `json:"employerName"`
				Title       string  `json:"jobTitle"`
				Location    string  `json:"locationName"`
				Min         float64 `json:"minimumSalary"`
				Max         float64 `json:"maximumSalary"`
				Currency    string  `json:"currency"`
				Date        string  `json:"date"`
				Description string  `json:"jobDescription"`
				URL         string  `json:"jobUrl"`
			} `json:"results"`
		}
		if err := c.GetJSONWith(ctx, FeedBase["reed"]+"/search?"+v.Encode(), hdr, &resp); err != nil {
			lastErr = err
			continue
		}
		for _, j := range resp.Results {
			if j.URL == "" || seen[j.ID] {
				continue
			}
			seen[j.ID] = true
			loc := j.Location
			if !strings.Contains(strings.ToLower(loc), "kingdom") {
				loc = joinNonEmpty(", ", loc, "United Kingdom")
			}
			p := Posting{Source: "reed", ExternalID: fmt.Sprint(j.ID), Company: j.Employer, Title: j.Title, Location: loc,
				Remote: isRemote(j.Location, j.Title), URL: j.URL, PostedAt: looseTime(j.Date), Description: textutil.HTMLToText(j.Description)}
			if j.Max > 0 {
				p.Salary = fmt.Sprintf("%.0f–%.0f %s a year", j.Min, j.Max, firstNonEmptyStr(j.Currency, "GBP"))
			}
			out = append(out, p)
		}
	}
	if len(out) == 0 && lastErr != nil {
		return nil, redactKey(lastErr, key)
	}
	return out, nil
}

func firstNonEmptyStr(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}
