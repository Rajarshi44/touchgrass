package ats

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Base URLs, overridable in tests.
var (
	GreenhouseBase      = "https://boards-api.greenhouse.io"
	LeverBase           = "https://api.lever.co"
	AshbyBase           = "https://api.ashbyhq.com"
	SmartRecruitersBase = "https://api.smartrecruiters.com"
	RecruiteeHost       = "recruitee.com" // board.recruitee.com
	WorkableBase        = "https://apply.workable.com"
	workdayScheme       = "https"
)

func init() {
	register(greenhouse{})
	register(lever{})
	register(ashby{})
	register(smartRecruiters{})
	register(recruitee{})
	register(workable{})
	register(workday{})
}

// ---------- Greenhouse ----------

type greenhouse struct{}

func (greenhouse) Name() string { return "greenhouse" }

type ghJob struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	AbsoluteURL string `json:"absolute_url"`
	UpdatedAt   string `json:"updated_at"`
	FirstPub    string `json:"first_published"`
	Content     string `json:"content"`
	CompanyName string `json:"company_name"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
	Offices []struct {
		Name     string `json:"name"`
		Location string `json:"location"`
	} `json:"offices"`
}

func (g greenhouse) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Jobs []ghJob `json:"jobs"`
	}
	link := GreenhouseBase + "/v1/boards/" + url.PathEscape(board) + "/jobs"
	if ctx.Value(lightKey{}) == nil {
		link += "?content=true"
	}
	if err := c.GetJSON(ctx, link, &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Jobs))
	for _, j := range resp.Jobs {
		p := g.toPosting(j, board, company)
		if n := strings.TrimSpace(j.CompanyName); n != "" && ctx.Value(lightKey{}) != nil {
			p.Company = n // the index knows most boards only by their short name
		}
		out = append(out, p)
	}
	return out, nil
}

// lightKey marks a read that needs no descriptions, which is 20 times smaller.
type lightKey struct{}

// probeKey marks a read that only asks whether a board has open jobs.
type probeKey struct{}

func (greenhouse) toPosting(j ghJob, board, company string) Posting {
	loc := j.Location.Name
	var offices []string
	for _, o := range j.Offices {
		offices = append(offices, o.Location, o.Name)
	}
	if loc == "" {
		loc = joinNonEmpty("; ", offices...)
	}
	posted := parseTime(j.FirstPub)
	if posted == nil {
		posted = parseTime(j.UpdatedAt)
	}
	return Posting{
		Source: "greenhouse", Board: board, ExternalID: strconv.FormatInt(j.ID, 10), Company: company,
		Title: strings.TrimSpace(j.Title), Location: loc, Remote: isRemote(loc), URL: j.AbsoluteURL,
		ApplyURL: j.AbsoluteURL, PostedAt: posted, Description: textutil.HTMLToText(j.Content),
	}
}

// One fetches a single Greenhouse posting.
func (g greenhouse) One(ctx context.Context, c *Client, board, id, company string) (Posting, error) {
	var j ghJob
	if err := c.GetJSON(ctx, GreenhouseBase+"/v1/boards/"+url.PathEscape(board)+"/jobs/"+url.PathEscape(id), &j); err != nil {
		return Posting{}, err
	}
	return g.toPosting(j, board, company), nil
}

// ---------- Lever ----------

type lever struct{}

func (lever) Name() string { return "lever" }

type leverJob struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	HostedURL   string `json:"hostedUrl"`
	ApplyURL    string `json:"applyUrl"`
	CreatedAt   int64  `json:"createdAt"`
	Workplace   string `json:"workplaceType"`
	Description string `json:"descriptionPlain"`
	Additional  string `json:"additionalPlain"`
	Categories  struct {
		Location     string   `json:"location"`
		AllLocations []string `json:"allLocations"`
		Commitment   string   `json:"commitment"`
		Team         string   `json:"team"`
	} `json:"categories"`
	Lists []struct {
		Text    string `json:"text"`
		Content string `json:"content"`
	} `json:"lists"`
	Salary *struct {
		Currency string  `json:"currency"`
		Interval string  `json:"interval"`
		Min      float64 `json:"min"`
		Max      float64 `json:"max"`
	} `json:"salaryRange"`
}

func (l lever) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var jobs []leverJob
	if err := c.GetJSON(ctx, LeverBase+"/v0/postings/"+url.PathEscape(board)+"?mode=json", &jobs); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, l.toPosting(j, board, company))
	}
	return out, nil
}

func (lever) toPosting(j leverJob, board, company string) Posting {
	var b strings.Builder
	b.WriteString(j.Description)
	for _, li := range j.Lists {
		b.WriteString("\n\n" + li.Text + "\n" + textutil.HTMLToText(li.Content))
	}
	if j.Additional != "" {
		b.WriteString("\n\n" + j.Additional)
	}
	loc := j.Categories.Location
	if len(j.Categories.AllLocations) > 1 {
		loc = strings.Join(j.Categories.AllLocations, "; ")
	}
	salary := ""
	if s := j.Salary; s != nil && s.Max > 0 {
		salary = fmt.Sprintf("%s %.0f–%.0f %s", s.Currency, s.Min, s.Max, s.Interval)
	}
	return Posting{
		Source: "lever", Board: board, ExternalID: j.ID, Company: company, Title: strings.TrimSpace(j.Text),
		Location: loc, Remote: strings.EqualFold(j.Workplace, "remote") || isRemote(loc), URL: j.HostedURL,
		ApplyURL: j.ApplyURL, PostedAt: millis(j.CreatedAt), Description: textutil.Tidy(b.String()), Salary: salary,
	}
}

// One fetches a single Lever posting.
func (l lever) One(ctx context.Context, c *Client, board, id, company string) (Posting, error) {
	var j leverJob
	if err := c.GetJSON(ctx, LeverBase+"/v0/postings/"+url.PathEscape(board)+"/"+url.PathEscape(id)+"?mode=json", &j); err != nil {
		return Posting{}, err
	}
	return l.toPosting(j, board, company), nil
}

// ---------- Ashby ----------

type ashby struct{}

func (ashby) Name() string { return "ashby" }

func (ashby) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Jobs []struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Location    string `json:"location"`
			IsRemote    bool   `json:"isRemote"`
			Workplace   string `json:"workplaceType"`
			PublishedAt string `json:"publishedAt"`
			JobURL      string `json:"jobUrl"`
			ApplyURL    string `json:"applyUrl"`
			Description string `json:"descriptionPlain"`
			Listed      *bool  `json:"isListed"`
			Secondary   []struct {
				Location string `json:"location"`
			} `json:"secondaryLocations"`
			Compensation *struct {
				Summary string `json:"compensationTierSummary"`
			} `json:"compensation"`
		} `json:"jobs"`
	}
	if err := c.GetJSON(ctx, AshbyBase+"/posting-api/job-board/"+url.PathEscape(board)+"?includeCompensation=true", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Jobs))
	for _, j := range resp.Jobs {
		if j.Listed != nil && !*j.Listed {
			continue
		}
		locs := []string{j.Location}
		for _, s := range j.Secondary {
			locs = append(locs, s.Location)
		}
		loc := joinNonEmpty("; ", locs...)
		salary := ""
		if j.Compensation != nil {
			salary = j.Compensation.Summary
		}
		out = append(out, Posting{
			Source: "ashby", Board: board, ExternalID: j.ID, Company: company, Title: strings.TrimSpace(j.Title),
			Location: loc, Remote: j.IsRemote || strings.EqualFold(j.Workplace, "remote") || isRemote(loc),
			URL: j.JobURL, ApplyURL: j.ApplyURL, PostedAt: parseTime(j.PublishedAt), Description: textutil.Tidy(j.Description),
			Salary: salary,
		})
	}
	return out, nil
}

// ---------- SmartRecruiters ----------

type smartRecruiters struct{}

func (smartRecruiters) Name() string { return "smartrecruiters" }

func (smartRecruiters) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var out []Posting
	for offset := 0; offset < 2000; offset += 100 {
		var resp struct {
			Total   int `json:"totalFound"`
			Content []struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Released string `json:"releasedDate"`
				Location struct {
					City    string `json:"city"`
					Region  string `json:"region"`
					Country string `json:"country"`
					Remote  bool   `json:"remote"`
					Full    string `json:"fullLocation"`
				} `json:"location"`
			} `json:"content"`
		}
		u := fmt.Sprintf("%s/v1/companies/%s/postings?limit=100&offset=%d", SmartRecruitersBase, url.PathEscape(board), offset)
		if err := c.GetJSON(ctx, u, &resp); err != nil {
			return out, err
		}
		for _, j := range resp.Content {
			loc := j.Location.Full
			if loc == "" {
				loc = joinNonEmpty(", ", j.Location.City, j.Location.Region, strings.ToUpper(j.Location.Country))
			}
			link := "https://jobs.smartrecruiters.com/" + board + "/" + j.ID
			out = append(out, Posting{
				Source: "smartrecruiters", Board: board, ExternalID: j.ID, Company: company, Title: strings.TrimSpace(j.Name),
				Location: loc, Remote: j.Location.Remote || isRemote(loc), URL: link, ApplyURL: link,
				PostedAt: parseTime(j.Released),
			})
		}
		if len(resp.Content) < 100 || offset+100 >= resp.Total {
			return out, nil
		}
	}
	return out, ErrPart
}

func (smartRecruiters) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	var resp struct {
		JobAd struct {
			Sections map[string]struct {
				Title string `json:"title"`
				Text  string `json:"text"`
			} `json:"sections"`
		} `json:"jobAd"`
	}
	if err := c.GetJSON(ctx, SmartRecruitersBase+"/v1/companies/"+url.PathEscape(p.Board)+"/postings/"+url.PathEscape(p.ExternalID), &resp); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, k := range []string{"companyDescription", "jobDescription", "qualifications", "additionalInformation"} {
		if s, ok := resp.JobAd.Sections[k]; ok && s.Text != "" {
			b.WriteString(s.Title + "\n" + textutil.HTMLToText(s.Text) + "\n\n")
		}
	}
	return textutil.Tidy(b.String()), nil
}

// ---------- Recruitee ----------

type recruitee struct{}

func (recruitee) Name() string { return "recruitee" }

func (recruitee) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Offers []struct {
			ID           int64  `json:"id"`
			Title        string `json:"title"`
			CareersURL   string `json:"careers_url"`
			CareersApply string `json:"careers_apply_url"`
			Location     string `json:"location"`
			City         string `json:"city"`
			Country      string `json:"country"`
			Remote       bool   `json:"remote"`
			Published    string `json:"published_at"`
			Description  string `json:"description"`
			Requirements string `json:"requirements"`
			Salary       *struct {
				Min      string `json:"min"`
				Max      string `json:"max"`
				Currency string `json:"currency"`
				Period   string `json:"period"`
			} `json:"salary"`
		} `json:"offers"`
	}
	if err := c.GetJSON(ctx, recruiteeSite(board)+"/api/offers/", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Offers))
	for _, j := range resp.Offers {
		loc := j.Location
		if loc == "" {
			loc = joinNonEmpty(", ", j.City, j.Country)
		}
		salary := ""
		if s := j.Salary; s != nil && (s.Min != "" || s.Max != "") {
			salary = strings.TrimSpace(fmt.Sprintf("%s %s–%s %s", s.Currency, s.Min, s.Max, s.Period))
		}
		out = append(out, Posting{
			Source: "recruitee", Board: board, ExternalID: strconv.FormatInt(j.ID, 10), Company: company,
			Title: strings.TrimSpace(j.Title), Location: loc, Remote: j.Remote || isRemote(loc), URL: j.CareersURL,
			ApplyURL: j.CareersApply, PostedAt: parseTime(j.Published), Salary: salary,
			Description: textutil.Tidy(textutil.HTMLToText(j.Description) + "\n\n" + textutil.HTMLToText(j.Requirements)),
		})
	}
	return out, nil
}

// ---------- Workable ----------

type workable struct{}

func (workable) Name() string { return "workable" }

func (workable) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Name string `json:"name"`
		Jobs []struct {
			Title       string `json:"title"`
			Shortcode   string `json:"shortcode"`
			URL         string `json:"url"`
			Apply       string `json:"application_url"`
			Remote      bool   `json:"telecommuting"`
			Published   string `json:"published_on"`
			Created     string `json:"created_at"`
			City        string `json:"city"`
			State       string `json:"state"`
			Country     string `json:"country"`
			Description string `json:"description"`
			Locations   []struct {
				City    string `json:"city"`
				Region  string `json:"region"`
				Country string `json:"country"`
			} `json:"locations"`
		} `json:"jobs"`
	}
	link := WorkableBase + "/api/v1/widget/accounts/" + url.PathEscape(board)
	if ctx.Value(lightKey{}) == nil {
		link += "?details=true"
	}
	if err := c.GetJSON(ctx, link, &resp); err != nil {
		return nil, err
	}
	if n := strings.TrimSpace(resp.Name); n != "" && ctx.Value(lightKey{}) != nil {
		company = n
	}
	out := make([]Posting, 0, len(resp.Jobs))
	for _, j := range resp.Jobs {
		var locs []string
		for _, l := range j.Locations {
			locs = append(locs, joinNonEmpty(", ", l.City, l.Region, l.Country))
		}
		loc := joinNonEmpty("; ", locs...)
		if loc == "" {
			loc = joinNonEmpty(", ", j.City, j.State, j.Country)
		}
		link := j.URL
		if link == "" {
			link = WorkableBase + "/" + board + "/j/" + j.Shortcode + "/"
		}
		posted := parseTime(j.Published)
		if posted == nil {
			posted = parseTime(j.Created)
		}
		out = append(out, Posting{
			Source: "workable", Board: board, ExternalID: j.Shortcode, Company: company, Title: strings.TrimSpace(j.Title),
			Location: loc, Remote: j.Remote || isRemote(loc), URL: link, ApplyURL: j.Apply, PostedAt: posted,
			Description: textutil.HTMLToText(j.Description),
		})
	}
	return out, nil
}

// ---------- Workday ----------

// workday boards are written "host/site", e.g. "nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite".
type workday struct{}

func (workday) Name() string { return "workday" }

func splitWorkday(board string) (host, tenant, site string, err error) {
	board = strings.TrimPrefix(strings.TrimPrefix(board, "https://"), "http://")
	parts := strings.Split(strings.Trim(board, "/"), "/")
	if len(parts) < 2 {
		return "", "", "", fmt.Errorf("workday board %q must look like tenant.wd5.myworkdayjobs.com/SiteName", board)
	}
	host = parts[0]
	site = parts[len(parts)-1]
	if len(parts) >= 3 && len(parts[1]) == 5 && parts[1][2] == '-' { // locale segment like en-US
		site = parts[2]
	}
	tenant = strings.Split(host, ".")[0]
	return host, tenant, site, nil
}

func (w workday) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	host, tenant, site, err := splitWorkday(board)
	if err != nil {
		return nil, err
	}
	api := fmt.Sprintf("%s://%s/wday/cxs/%s/%s/jobs", workdayScheme, host, tenant, site)
	var out []Posting
	// shortcut: Workday pages 20 at a time; we read up to 1000 postings per board, enough for
	// keyword-filtered personal search. Raise the cap if a giant board needs full coverage.
	most := 1000
	if ctx.Value(lightKey{}) != nil { // one of thousands of boards: its newest postings are enough
		most = 200
	}
	if ctx.Value(probeKey{}) != nil {
		most = 20
	}
	for offset := 0; offset < most; offset += 20 {
		var resp struct {
			Total int `json:"total"`
			Jobs  []struct {
				Title     string   `json:"title"`
				Path      string   `json:"externalPath"`
				Locations string   `json:"locationsText"`
				PostedOn  string   `json:"postedOn"`
				Bullets   []string `json:"bulletFields"`
			} `json:"jobPostings"`
		}
		body := map[string]any{"appliedFacets": map[string]any{}, "limit": 20, "offset": offset, "searchText": ""}
		if err := c.PostJSON(ctx, api, body, &resp); err != nil {
			return out, err
		}
		for _, j := range resp.Jobs {
			link := fmt.Sprintf("%s://%s/%s%s", workdayScheme, host, site, j.Path)
			id := j.Path
			if len(j.Bullets) > 0 {
				id = j.Bullets[0]
			}
			out = append(out, Posting{
				Source: "workday", Board: board, ExternalID: id, Company: company, Title: strings.TrimSpace(j.Title),
				Location: j.Locations, Remote: isRemote(j.Locations), URL: link, ApplyURL: link,
				PostedAt: workdayPosted(j.PostedOn, time.Now()),
			})
		}
		if len(resp.Jobs) < 20 || (resp.Total > 0 && offset+20 >= resp.Total) {
			return out, nil
		}
	}
	return out, ErrPart
}

// workdayPosted reads "Posted Today", "Posted Yesterday", "Posted 3 Days Ago", "Posted 30+ Days Ago".
func workdayPosted(s string, now time.Time) *time.Time {
	l := strings.ToLower(s)
	days := -1
	switch {
	case strings.Contains(l, "today"):
		days = 0
	case strings.Contains(l, "yesterday"):
		days = 1
	default:
		var n int
		for _, f := range strings.Fields(l) {
			if v, err := strconv.Atoi(strings.TrimSuffix(f, "+")); err == nil {
				n = v
				break
			}
		}
		if n > 0 {
			days = n
		}
	}
	if days < 0 {
		return nil
	}
	t := now.AddDate(0, 0, -days).Truncate(24 * time.Hour)
	return &t
}

func (workday) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	host, tenant, site, err := splitWorkday(p.Board)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		return "", err
	}
	path := strings.TrimPrefix(strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/apply"), "/"+site)
	if i := strings.Index(path, "/job/"); i >= 0 {
		path = path[i:]
	}
	var resp struct {
		Info struct {
			Description string `json:"jobDescription"`
			Location    string `json:"location"`
			TimeType    string `json:"timeType"`
		} `json:"jobPostingInfo"`
	}
	if err := workdayPace.wait(ctx); err != nil {
		return "", err
	}
	err = c.GetJSON(context.WithValue(ctx, onceKey{}, true), fmt.Sprintf("%s://%s/wday/cxs/%s/%s%s", workdayScheme, host, tenant, site, path), &resp)
	workdayPace.report(err)
	if err != nil {
		return "", err
	}
	return textutil.HTMLToText(resp.Info.Description), nil
}

func recruiteeSite(board string) string {
	if strings.HasPrefix(board, "https://") { // an employer's own address
		return board
	}
	if strings.HasPrefix(RecruiteeHost, "http") {
		return RecruiteeHost + "/" + board
	}
	return "https://" + board + "." + RecruiteeHost
}
