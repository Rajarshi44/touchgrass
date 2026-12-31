package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Sources that read a job site's own public pages, with no API and no permission.
// LinkedIn's and Indeed's terms forbid this, so both are off until the user turns
// them on, and both stay gentle: no sign-in, a few pages per scan, a pause between
// pages, and a full stop the moment the site refuses.

// OptIn marks a source that is never on by default. Risk is shown before it is turned on.
type OptIn interface{ Risk() string }

// ReadPage opens url in touchgrass's visible browser and returns what the script js
// evaluates to. The app sets it; it is nil where there is no browser (tests, CI).
// js must return a JSON string {"blocked": bool, ...}; while blocked is true the
// window is shown to the user, who clears the site's check themselves.
var ReadPage func(ctx context.Context, url, js string) (json.RawMessage, error)

// scrapePause is the wait between two pages of the same site.
var scrapePause = 4 * time.Second

func pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(scrapePause):
		return nil
	}
}

// ---------- LinkedIn (public job search pages; off by default) ----------

type linkedin struct{}

func (linkedin) Name() string            { return "linkedin" }
func (linkedin) Label() string           { return "LinkedIn: public job search, read directly" }
func (linkedin) Home() string            { return "https://www.linkedin.com/jobs" }
func (linkedin) Interval() time.Duration { return 6 * time.Hour }
func (linkedin) Keys() []string          { return nil }
func (linkedin) Risk() string {
	return "LinkedIn's terms forbid automated reading. touchgrass reads only the public search pages, without your account, a few pages per scan. LinkedIn may still block your network for a while."
}

var (
	liCard    = regexp.MustCompile(`(?s)<li[ >].*?</li>`)
	liID      = regexp.MustCompile(`urn:li:jobPosting:(\d+)`)
	liTitle   = regexp.MustCompile(`(?s)base-search-card__title[^>]*>(.*?)</h3>`)
	liCompany = regexp.MustCompile(`(?s)base-search-card__subtitle[^>]*>(.*?)</h4>`)
	liPlace   = regexp.MustCompile(`(?s)job-search-card__location[^>]*>(.*?)</span>`)
	liDate    = regexp.MustCompile(`datetime="(\d{4}-\d{2}-\d{2})"`)
	liJobURL  = regexp.MustCompile(`linkedin\.com/jobs/view/(?:[^/?#]*-)?(\d{6,})`)

	liOneTitle   = regexp.MustCompile(`(?s)top-card-layout__title[^>]*>(.*?)</h[1-4]>`)
	liOneCompany = regexp.MustCompile(`(?s)topcard__org-name-link[^>]*>(.*?)</a>`)
	liOnePlace   = regexp.MustCompile(`(?s)topcard__flavor topcard__flavor--bullet[^>]*>(.*?)</span>`)
	liOneBody    = regexp.MustCompile(`(?s)show-more-less-html__markup[^>]*>(.*?)</div>`)
)

// inner returns the text inside the first match of re, tags and entities removed.
func inner(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(m[1], " "))), " ")
}

var tagRe = regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`)

// getOnce fetches a page with a single request: a refusal is never retried.
func getOnce(ctx context.Context, c *Client, site, link string) (string, error) {
	status, _, body, err := c.GetText(ctx, link)
	switch {
	case err != nil:
		return "", err
	case status == 404 || status == 410:
		return "", ErrNotFound
	case status >= 400:
		return "", fmt.Errorf("%s refused the request (HTTP %d). touchgrass stopped; it will try again at the next scan", site, status)
	}
	return body, nil
}

func (linkedin) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	where := []string{""} // anywhere, after the user's own country
	if n := places.Name(q.Home); n != "" {
		where = []string{n, ""}
	}
	if cc := firstN(q.Countries, 2); len(cc) > 0 {
		where = nil
		for _, code := range cc {
			if n := places.Name(code); n != "" {
				where = append(where, n)
			}
		}
		if len(where) == 0 {
			where = []string{""}
		}
	}
	var out []Posting
	seen := map[string]bool{}
	first := true
	for _, place := range where {
		for _, kw := range firstN(q.Keywords, 2) {
			for page := 0; page < 2; page++ { // 10 jobs a page
				if !first {
					if err := pause(ctx); err != nil {
						return out, err
					}
				}
				first = false
				v := url.Values{"keywords": {kw}, "f_TPR": {"r604800"}, "sortBy": {"DD"}, "start": {fmt.Sprint(page * 10)}}
				if place != "" {
					v.Set("location", place)
				}
				body, err := getOnce(ctx, c, "LinkedIn", FeedBase["linkedin"]+"/jobs-guest/jobs/api/seeMoreJobPostings/search?"+v.Encode())
				if errors.Is(err, ErrNotFound) {
					break
				}
				if err != nil {
					if len(out) > 0 { // keep what was read before the site said stop
						return out, nil
					}
					return nil, err
				}
				cards := liCard.FindAllString(body, -1)
				for _, card := range cards {
					m := liID.FindStringSubmatch(card)
					title := inner(liTitle, card)
					if m == nil || title == "" || seen[m[1]] {
						continue
					}
					seen[m[1]] = true
					p := Posting{Source: "linkedin", Board: "linkedin", ExternalID: m[1], Title: title, Company: inner(liCompany, card),
						Location: inner(liPlace, card), URL: "https://www.linkedin.com/jobs/view/" + m[1], Flags: viaSite("LinkedIn")}
					p.Remote = strings.Contains(strings.ToLower(p.Location+" "+p.Title), "remote")
					if d := liDate.FindStringSubmatch(card); d != nil {
						if t, err := time.Parse("2006-01-02", d[1]); err == nil {
							p.PostedAt = &t
						}
					}
					out = append(out, p)
				}
				if len(cards) < 10 {
					break
				}
			}
		}
	}
	return out, nil
}

// linkedinOne reads one public LinkedIn posting, description included.
func linkedinOne(ctx context.Context, c *Client, id string) (Posting, error) {
	s, err := getOnce(ctx, c, "LinkedIn", FeedBase["linkedin"]+"/jobs-guest/jobs/api/jobPosting/"+id)
	if errors.Is(err, ErrNotFound) {
		return Posting{}, errors.New("this posting is no longer on LinkedIn (it may be closed)")
	}
	if err != nil {
		return Posting{}, err
	}
	p := Posting{Source: "linkedin", Board: "linkedin", ExternalID: id, Title: inner(liOneTitle, s), Company: inner(liOneCompany, s),
		Location: inner(liOnePlace, s), URL: "https://www.linkedin.com/jobs/view/" + id, Flags: viaSite("LinkedIn")}
	if m := liOneBody.FindStringSubmatch(s); m != nil {
		p.Description = textutil.HTMLToText(m[1])
	}
	if p.Title == "" && p.Description == "" {
		return p, errors.New("LinkedIn did not show this posting without signing in")
	}
	return p, nil
}

// ---------- Indeed (search pages, read in touchgrass's own browser window; off by default) ----------

type indeed struct{}

func (indeed) Name() string            { return "indeed" }
func (indeed) Label() string           { return "Indeed: job search, read in touchgrass's browser window" }
func (indeed) Home() string            { return "https://www.indeed.com" }
func (indeed) Interval() time.Duration { return 12 * time.Hour }
func (indeed) Keys() []string          { return nil }
func (indeed) Risk() string {
	return "Indeed's terms forbid automated reading, and it refuses plain requests. touchgrass opens Indeed in its own browser window and reads the results you'd see there. If Indeed asks to confirm you're human, you do that yourself; touchgrass never does."
}

// indeedHost is the Indeed site for a country code.
func indeedHost(cc string) string {
	switch cc = strings.ToLower(cc); cc {
	case "", "us":
		return "www.indeed.com"
	case "gb":
		return "uk.indeed.com"
	}
	return cc + ".indeed.com"
}

// indeedListJS returns the job cards on an Indeed results page: from the page's own
// data when it is there, else from the cards on screen.
const indeedListJS = `(() => {
  const t = (document.title || "").toLowerCase();
  if (/just a moment|security check|verify|blocked|attention required/.test(t) || document.querySelector("#challenge-form, .cf-turnstile, iframe[src*='captcha']"))
    return JSON.stringify({blocked: true});
  const txt = (el) => el ? el.textContent.replace(/\s+/g, " ").trim() : "";
  let jobs = [];
  try {
    const r = window.mosaic.providerData["mosaic-provider-jobcards"].metaData.mosaicProviderJobCardsModel.results;
    jobs = r.map((j) => ({id: j.jobkey, title: j.displayTitle || j.title, company: j.company, location: j.formattedLocation,
      remote: !!j.remoteLocation, posted: j.pubDate || 0, salary: (j.salarySnippet && j.salarySnippet.text) || "",
      snippet: (j.snippet || "").replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").trim()}));
  } catch (e) {}
  if (!jobs.length)
    jobs = [...document.querySelectorAll("a[data-jk]")].map((a) => {
      const card = a.closest("li, .job_seen_beacon, td") || a;
      return {id: a.getAttribute("data-jk"), title: txt(a), company: txt(card.querySelector("[data-testid='company-name']")),
        location: txt(card.querySelector("[data-testid='text-location']")), remote: false, posted: 0, salary: "", snippet: ""};
    });
  const ready = document.readyState === "complete";
  return JSON.stringify({blocked: false, ready, jobs: jobs.filter((j) => j.id && j.title)});
})()`

const indeedOneJS = `(() => {
  const t = (document.title || "").toLowerCase();
  if (/just a moment|security check|verify|blocked|attention required/.test(t) || document.querySelector("#challenge-form, .cf-turnstile, iframe[src*='captcha']"))
    return JSON.stringify({blocked: true});
  const txt = (s) => { const el = document.querySelector(s); return el ? el.innerText.trim() : ""; };
  return JSON.stringify({blocked: false, ready: document.readyState === "complete",
    title: txt("h1, [data-testid='jobsearch-JobInfoHeader-title']").replace(/\s*- job post$/i, ""),
    company: txt("[data-testid='inlineHeader-companyName'], [data-company-name='true']"),
    location: txt("[data-testid='inlineHeader-companyLocation'], [data-testid='job-location']"),
    description: txt("#jobDescriptionText")});
})()`

var errNoBrowser = errors.New("Indeed is read in touchgrass's browser window, which is not available here: run the scan from `touchgrass` on your own computer with Chrome, Edge or Brave installed")

func (indeed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if ReadPage == nil {
		return nil, errNoBrowser
	}
	countries := q.countriesOr(2)
	var out []Posting
	seen := map[string]bool{}
	first := true
	for _, cc := range countries {
		host := indeedHost(cc)
		for _, kw := range firstN(q.Keywords, 2) {
			if !first {
				if err := pause(ctx); err != nil {
					return out, err
				}
			}
			first = false
			raw, err := ReadPage(ctx, FeedBase["indeed"]+host+"/jobs?"+url.Values{"q": {kw}, "fromage": {"7"}, "sort": {"date"}}.Encode(), indeedListJS)
			if err != nil {
				if len(out) > 0 {
					return out, nil
				}
				return nil, fmt.Errorf("Indeed: %w", err)
			}
			var page struct {
				Jobs []struct {
					ID, Title, Company, Location, Salary, Snippet string
					Remote                                        bool
					Posted                                        int64
				}
			}
			if err := json.Unmarshal(raw, &page); err != nil {
				return out, fmt.Errorf("Indeed: could not read the results page: %w", err)
			}
			for _, j := range page.Jobs {
				if seen[j.ID] {
					continue
				}
				seen[j.ID] = true
				p := Posting{Source: "indeed", Board: "indeed", ExternalID: j.ID, Title: j.Title, Company: j.Company, Location: j.Location,
					Remote: j.Remote || strings.Contains(strings.ToLower(j.Location), "remote"), Salary: j.Salary, Description: j.Snippet,
					URL: "https://" + host + "/viewjob?jk=" + url.QueryEscape(j.ID), Flags: viaSite("Indeed")}
				if j.Posted > 0 {
					t := time.UnixMilli(j.Posted).UTC()
					p.PostedAt = &t
				}
				out = append(out, p)
			}
		}
	}
	return out, nil
}

var indeedJobURL = regexp.MustCompile(`^https?://([a-z]+\.indeed\.com)/(?:viewjob|rc/clk|pagead/clk)?[^#]*[?&]jk=([0-9a-f]{8,})`)

// indeedOne reads one Indeed posting in the browser window.
func indeedOne(ctx context.Context, host, id string) (Posting, error) {
	if ReadPage == nil {
		return Posting{}, errNoBrowser
	}
	u := "https://" + host + "/viewjob?jk=" + id
	raw, err := ReadPage(ctx, FeedBase["indeed"]+host+"/viewjob?jk="+id, indeedOneJS)
	if err != nil {
		return Posting{}, fmt.Errorf("Indeed: %w", err)
	}
	var j struct{ Title, Company, Location, Description string }
	if err := json.Unmarshal(raw, &j); err != nil {
		return Posting{}, err
	}
	if j.Description == "" {
		return Posting{}, errors.New("Indeed did not show this posting (it may be closed)")
	}
	return Posting{Source: "indeed", Board: "indeed", ExternalID: id, Title: j.Title, Company: j.Company, Location: j.Location,
		Description: textutil.Tidy(j.Description), URL: u, Flags: viaSite("Indeed")}, nil
}

// scrapedOne reads a single LinkedIn or Indeed posting by its link; ok is false for any other link.
func scrapedOne(ctx context.Context, c *Client, raw string) (p Posting, ok bool, err error) {
	if m := liJobURL.FindStringSubmatch(raw); m != nil {
		p, err = linkedinOne(ctx, c, m[1])
		return p, true, err
	}
	if m := indeedJobURL.FindStringSubmatch(raw); m != nil {
		p, err = indeedOne(ctx, m[1], m[2])
		return p, true, err
	}
	return Posting{}, false, nil
}
