package ats

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Community lists of internships and first jobs kept on GitHub, besides Simplify's.
// Each posting names the list it was found on.

// ---------- vanshb03's list (MIT licence; the same file layout as Simplify's) ----------

// Its links go through the list's own short addresses; Unshorten finds the employer's.
type vanshList struct{}

// shortHosts are the short-link services the lists use.
var shortHosts = map[string]bool{"go.vansh.nyc": true}

// Short reports a short link of one of the lists.
func Short(link string) bool {
	u, err := url.Parse(link)
	return err == nil && shortHosts[u.Host]
}

// Unshorten returns the address a list's short link leads to, without opening it.
func Unshorten(ctx context.Context, c *Client, link string) (string, bool) {
	u, err := url.Parse(link)
	if err != nil || !shortHosts[u.Host] {
		return "", false
	}
	req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("User-Agent", UserAgent)
	stay := *c.HTTP
	stay.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := stay.Do(req)
	if err != nil {
		return "", false
	}
	resp.Body.Close()
	to := resp.Header.Get("Location")
	if t, err := url.Parse(to); err != nil || t.Scheme != "https" || t.Host == "" {
		return "", false
	}
	return to, true
}

func (vanshList) Name() string            { return "vansh-internships" }
func (vanshList) Label() string           { return "Summer 2027 internships, kept by vanshb03 and Ouckah" }
func (vanshList) Home() string            { return "https://github.com/vanshb03/Summer2027-Internships" }
func (vanshList) Interval() time.Duration { return 6 * time.Hour }
func (vanshList) Keys() []string          { return nil }

func (l vanshList) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	return studentList(ctx, c, l.Name(), FeedBase["vansh"]+"/Summer2027-Internships/dev/.github/scripts/listings.json", q)
}

// ---------- speedyapply's tables ----------

// speedyapply keeps tables by kind and region. The international ones matter most here:
// the other lists cover mainly the United States and Canada.
type speedyapply struct{}

func (speedyapply) Name() string { return "speedyapply" }
func (speedyapply) Label() string {
	return "speedyapply: internships and new-grad jobs, in the US and worldwide"
}
func (speedyapply) Home() string            { return "https://github.com/speedyapply/2027-SWE-College-Jobs" }
func (speedyapply) Interval() time.Duration { return 12 * time.Hour }
func (speedyapply) Keys() []string          { return nil }

var speedyPages = []struct{ path, kind string }{
	{"2027-SWE-College-Jobs/main/INTERN_INTL.md", "Internship"},
	{"2027-SWE-College-Jobs/main/NEW_GRAD_INTL.md", "New graduate"},
	{"2027-SWE-College-Jobs/main/README.md", "Internship"},
	{"2027-SWE-College-Jobs/main/NEW_GRAD_USA.md", "New graduate"},
	{"2027-AI-College-Jobs/main/INTERN_INTL.md", "Internship"},
	{"2027-AI-College-Jobs/main/README.md", "Internship"},
}

func (s speedyapply) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var out []Posting
	var firstErr error
	read := 0
	for _, pg := range speedyPages {
		b, err := c.GetBytes(ctx, FeedBase["speedyapply"]+"/"+pg.path)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		read++
		for _, p := range speedyRows(string(b), pg.kind, time.Now()) {
			if titleHasAny(p.Title, q.Keywords) || levelNamed(p.Title) {
				out = append(out, p)
			}
		}
	}
	if read == 0 {
		return nil, firstErr
	}
	return out, nil
}

var (
	hrefRe = regexp.MustCompile(`href="([^"]+)"`)
	ageRe  = regexp.MustCompile(`^(\d+)\s*(d|h|mo?)$`)
)

// speedyRows reads the Markdown tables: Company | Position | Location | [Salary] | Posting | Age.
func speedyRows(md, kind string, now time.Time) []Posting {
	var out []Posting
	var head []string
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			head = nil
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if head == nil {
			for _, h := range cells {
				head = append(head, strings.ToLower(h))
			}
			continue
		}
		if len(cells) != len(head) || strings.HasPrefix(cells[0], "---") {
			continue
		}
		p := Posting{Source: "speedyapply", Description: kind}
		var age string
		for i, h := range head {
			switch text := textutil.Tidy(textutil.HTMLToText(cells[i])); h {
			case "company":
				p.Company = text
			case "position":
				p.Title = text
			case "location":
				p.Location, p.Remote = text, isRemote(text)
			case "salary":
				p.Salary = text
			case "posting":
				if m := hrefRe.FindStringSubmatch(cells[i]); m != nil {
					p.URL = strings.ReplaceAll(m[1], "&amp;", "&")
				}
			case "age":
				age = text
			}
		}
		if p.URL == "" || p.Company == "" || p.Title == "" {
			continue
		}
		if m := ageRe.FindStringSubmatch(age); m != nil {
			n, _ := strconv.Atoi(m[1])
			unit := 24 * time.Hour
			switch {
			case m[2] == "h":
				unit = time.Hour
			case strings.HasPrefix(m[2], "m"):
				unit = 30 * 24 * time.Hour
			}
			at := now.Add(-time.Duration(n) * unit).UTC().Truncate(time.Hour)
			p.PostedAt = &at
		}
		// The table says it is an internship even when the title does not.
		if kind == "Internship" && !levelNamed(p.Title) {
			p.Title += " (Internship)"
		}
		out = append(out, p)
	}
	return out
}

var levelNameRe = regexp.MustCompile(`(?i)\b(intern(ship)?|co-?op|trainee|working student|werkstudent|graduate|new grad|apprentice)\b`)

func levelNamed(title string) bool { return levelNameRe.MatchString(title) }

// ---------- JobTech: every job at Sweden's public employment service ----------

type jobtech struct{}

func (jobtech) Name() string { return "jobtech-sweden" }
func (jobtech) Label() string {
	return "Arbetsförmedlingen: Sweden's public employment service (open data)"
}
func (jobtech) Home() string            { return "https://jobsearch.api.jobtechdev.se" }
func (jobtech) Interval() time.Duration { return 6 * time.Hour }
func (jobtech) Keys() []string          { return nil }

func (jobtech) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	if len(q.Countries) > 0 && !slices.Contains(q.Countries, "se") {
		return nil, nil
	}
	var out []Posting
	seen := map[string]bool{}
	for _, kw := range firstN(q.Keywords, 6) {
		var res struct {
			Hits []struct {
				ID       string `json:"id"`
				URL      string `json:"webpage_url"`
				Headline string `json:"headline"`
				Deadline string `json:"application_deadline"`
				Posted   string `json:"publication_date"`
				Employer struct {
					Name string `json:"name"`
				} `json:"employer"`
				Description struct {
					Text string `json:"text"`
				} `json:"description"`
				Apply struct {
					URL string `json:"url"`
				} `json:"application_details"`
				Address struct {
					City    string `json:"municipality"`
					Country string `json:"country"`
				} `json:"workplace_address"`
			} `json:"hits"`
		}
		if err := c.GetJSON(ctx, FeedBase["jobtech"]+"/search?limit=100&q="+url.QueryEscape(kw), &res); err != nil {
			return out, err
		}
		for _, h := range res.Hits {
			if seen[h.ID] || h.URL == "" {
				continue
			}
			seen[h.ID] = true
			p := Posting{Source: "jobtech-sweden", ExternalID: h.ID, Company: h.Employer.Name, Title: h.Headline, URL: h.URL, ApplyURL: h.Apply.URL,
				Location: joinNonEmpty(", ", h.Address.City, "Sweden"), Description: h.Description.Text, PostedAt: parseTime(h.Posted)}
			if c := strings.TrimSpace(h.Address.Country); c != "" && c != "Sverige" {
				p.Location = joinNonEmpty(", ", h.Address.City, c)
			}
			if len(h.Deadline) >= 10 {
				p.Flags = append(p.Flags, "until:"+h.Deadline[:10])
			}
			out = append(out, p)
		}
	}
	return out, nil
}
