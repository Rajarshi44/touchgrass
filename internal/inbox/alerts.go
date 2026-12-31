package inbox

import (
	"net/url"
	"regexp"
	"strings"
)

// Job-alert emails. LinkedIn, Indeed, Naukri, Glassdoor and Wellfound forbid reading
// their sites with a program, but each will email the user the jobs that match a saved
// search. Reading the user's own email is theirs to allow, so this is how jobs from
// those sites reach touchgrass: set up alerts there, and `touchgrass mail` picks them up.
//
// The emails have no published format. What is stable is the sender's domain and the
// shape of a job link; the title, company and place are read from the lines just above
// each link, which is best effort.

// Alert is one job found in a job-alert email.
type Alert struct {
	Site     string `json:"site"` // LinkedIn, Indeed, Naukri, Glassdoor, Wellfound
	Title    string `json:"title"`
	Company  string `json:"company"`
	Location string `json:"location"`
	URL      string `json:"url"` // cleaned of tracking
}

type alertSite struct {
	name    string
	domains []string       // sender domains
	link    *regexp.Regexp // a job link in the email
	clean   func(m []string, raw string) string
}

var alertSites = []alertSite{
	{"LinkedIn", []string{"linkedin.com"}, regexp.MustCompile(`https?://(?:[a-z]+\.)?linkedin\.com/(?:comm/)?jobs/view/(?:[^\s/?"<>]*-)?(\d{6,})[^\s"<>]*`),
		func(m []string, _ string) string { return "https://www.linkedin.com/jobs/view/" + m[1] }},
	{"Indeed", []string{"indeed.com", "indeedemail.com", "indeedmail.com"}, regexp.MustCompile(`https?://(?:[a-z]+\.)?indeed\.com/[^\s"<>]*[?&]jk=([0-9a-f]{12,20})[^\s"<>]*`),
		func(m []string, raw string) string {
			host := "www.indeed.com"
			if u, err := url.Parse(raw); err == nil && strings.HasSuffix(u.Host, "indeed.com") && !strings.HasPrefix(u.Host, "click.") && !strings.HasPrefix(u.Host, "cts.") {
				host = u.Host
			}
			return "https://" + host + "/viewjob?jk=" + m[1]
		}},
	{"Naukri", []string{"naukri.com"}, regexp.MustCompile(`https?://(?:www\.)?naukri\.com/job-listings-[^\s?"<>]+`),
		func(m []string, _ string) string { return m[0] }},
	{"Glassdoor", []string{"glassdoor.com", "glassdoor.co.in", "glassdoor.co.uk"}, regexp.MustCompile(`https?://(?:www\.)?glassdoor\.[a-z.]+/(?:job-listing|partner/jobListing)[^\s"<>]*?(?:jl=|jobListingId=)(\d{6,})[^\s"<>]*`),
		func(m []string, _ string) string { return "https://www.glassdoor.com/job-listing/?jl=" + m[1] }},
	{"Wellfound", []string{"wellfound.com"}, regexp.MustCompile(`https?://(?:www\.)?wellfound\.com/jobs/(\d{5,}[^\s?"<>]*)`),
		func(m []string, _ string) string { return "https://wellfound.com/jobs/" + m[1] }},
}

// jobSiteLink matches links worth keeping when an HTML email is turned into text.
var jobSiteLink = regexp.MustCompile(`(?i)<a\b[^>]*?href\s*=\s*["'](https?://[^"']*(?:linkedin\.com/(?:comm/)?jobs/view|indeed\.com/[^"']*jk=|naukri\.com/job-listings-|glassdoor\.[a-z.]+/(?:job-listing|partner)|wellfound\.com/jobs/\d)[^"']*)["'][^>]*>`)

func siteFor(domain string) *alertSite {
	domain = strings.ToLower(domain)
	for i, s := range alertSites {
		for _, d := range s.domains {
			if domain == d || strings.HasSuffix(domain, "."+d) {
				return &alertSites[i]
			}
		}
	}
	return nil
}

var (
	noiseLine = regexp.MustCompile(`(?i)^(view job|apply|apply now|easy apply|see all jobs|see more|new|promoted|actively (recruiting|hiring)|be an early applicant|\d+ (school )?alumni?.*|\d+ connections?.*|posted .*|\d+ (day|hour|week|month)s? ago|just posted|today|-+|=+|\*+|[•·|]+)$`)
	placeHint = regexp.MustCompile(`(?i)\b(remote|hybrid|on-?site|work from home)\b|,\s*[A-Z][\p{L}. ]+$|\b(india|united states|united kingdom|germany|canada|singapore|bengaluru|bangalore|hyderabad|pune|mumbai|delhi|kolkata|chennai|gurugram|noida|london|berlin)\b`)
)

// Alerts reads the jobs out of job-alert emails. Only mail really sent from a job
// site's own domain is read, so a look-alike sender cannot plant links.
func Alerts(msgs []Message) []Alert {
	var out []Alert
	seen := map[string]bool{}
	for _, m := range msgs {
		site := siteFor(m.FromDomain)
		if site == nil {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(m.Text, "\r\n", "\n"), "\n")
		var above []string // meaningful lines since the last job link
		for _, raw := range lines {
			line := strings.TrimSpace(raw)
			lm := site.link.FindStringSubmatch(line)
			if lm == nil {
				if line != "" && !noiseLine.MatchString(line) && !strings.Contains(line, "http") {
					above = append(above, line)
				}
				continue
			}
			// Text on the same line before the link is part of the block ("Title https://…").
			if pre := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line[:strings.Index(line, lm[0])]), ":")); pre != "" && !noiseLine.MatchString(pre) {
				above = append(above, pre)
			}
			u := site.clean(lm, lm[0])
			a := Alert{Site: site.name, URL: u}
			a.Title, a.Company, a.Location = block(above)
			above = nil
			if a.Title == "" || seen[u] {
				continue
			}
			seen[u] = true
			out = append(out, a)
		}
	}
	return out
}

// block reads title, company and place from the last lines above a job link:
// "Title", then "Company", then "Place"; or "Title", then "Company · Place".
func block(above []string) (title, company, location string) {
	if len(above) > 3 {
		above = above[len(above)-3:]
	}
	switch len(above) {
	case 0:
		return
	case 1:
		return above[0], "", ""
	}
	title = above[0]
	rest := above[1:]
	if len(rest) == 1 {
		for _, sep := range []string{" · ", " • ", " | ", " - ", " – "} {
			if i := strings.Index(rest[0], sep); i > 0 {
				return title, strings.TrimSpace(rest[0][:i]), strings.TrimSpace(rest[0][i+len(sep):])
			}
		}
		if placeHint.MatchString(rest[0]) && len(above) == 2 {
			return title, "", rest[0]
		}
		return title, rest[0], ""
	}
	return title, rest[0], rest[1]
}
