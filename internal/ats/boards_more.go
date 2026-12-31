package ats

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Base hosts, replaceable in tests.
var (
	bambooURL   = func(board string) string { return "https://" + board + ".bamboohr.com/careers" }
	personioURL = func(board string) string { return "https://" + board + ".jobs.personio.de" }
	boardScheme = "https"
)

func init() {
	register(oracle{})
	register(ukg{})
	register(bamboo{})
	register(personio{})
}

// ---------- Oracle Recruiting Cloud (board = host/siteNumber, e.g. ewvl.fa.us8.oraclecloud.com/CX_1) ----------

type oracle struct{}

func (oracle) Name() string { return "oracle" }

func splitHostRest(board string, parts int) ([]string, error) {
	f := strings.Split(strings.Trim(board, "/"), "/")
	if len(f) != parts {
		return nil, fmt.Errorf("board %q should look like %s", board, map[int]string{2: "host/site", 3: "host/tenant/board-id"}[parts])
	}
	return f, nil
}

func (oracle) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	f, err := splitHostRest(board, 2)
	if err != nil {
		return nil, err
	}
	host, site := f[0], f[1]
	var out []Posting
	for offset := 0; offset < 1000; offset += 200 {
		var resp struct {
			Items []struct {
				TotalJobsCount  int `json:"TotalJobsCount"`
				RequisitionList []struct {
					ID                     string `json:"Id"`
					Title                  string `json:"Title"`
					PostedDate             string `json:"PostedDate"`
					PrimaryLocation        string `json:"PrimaryLocation"`
					PrimaryLocationCountry string `json:"PrimaryLocationCountry"`
					WorkplaceType          string `json:"WorkplaceType"`
					ShortDescriptionStr    string `json:"ShortDescriptionStr"`
				} `json:"requisitionList"`
			} `json:"items"`
		}
		u := fmt.Sprintf("%s://%s/hcmRestApi/resources/latest/recruitingCEJobRequisitions?onlyData=true&expand=requisitionList.secondaryLocations&finder=findReqs;siteNumber=%s,limit=200,offset=%d,sortBy=POSTING_DATES_DESC",
			boardScheme, host, url.QueryEscape(site), offset)
		if err := c.GetJSON(ctx, u, &resp); err != nil {
			if len(out) > 0 {
				return out, ErrPart
			}
			return nil, err
		}
		if len(resp.Items) == 0 || len(resp.Items[0].RequisitionList) == 0 {
			return out, nil
		}
		for _, r := range resp.Items[0].RequisitionList {
			out = append(out, Posting{
				Source: "oracle", Board: board, ExternalID: r.ID, Company: company, Title: r.Title,
				Location: r.PrimaryLocation, Remote: isRemote(r.WorkplaceType, r.PrimaryLocation),
				URL:      fmt.Sprintf("https://%s/hcmUI/CandidateExperience/en/sites/%s/job/%s", host, site, r.ID),
				PostedAt: parseTime(r.PostedDate), Description: textutil.HTMLToText(r.ShortDescriptionStr),
			})
		}
		if offset+200 >= resp.Items[0].TotalJobsCount {
			return out, nil
		}
	}
	return out, ErrPart
}

func (oracle) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	f, err := splitHostRest(p.Board, 2)
	if err != nil {
		return "", err
	}
	var resp struct {
		Items []map[string]any `json:"items"`
	}
	u := fmt.Sprintf("%s://%s/hcmRestApi/resources/latest/recruitingCEJobRequisitionDetails?expand=all&onlyData=true&finder=ById;Id=%%22%s%%22,siteNumber=%s",
		boardScheme, f[0], url.QueryEscape(p.ExternalID), url.QueryEscape(f[1]))
	if err := c.GetJSON(ctx, u, &resp); err != nil {
		return "", err
	}
	if len(resp.Items) == 0 {
		return "", ErrNotFound
	}
	var parts []string
	for _, k := range []string{"ExternalDescriptionStr", "ExternalResponsibilitiesStr", "ExternalQualificationsStr", "CorporateDescriptionStr"} {
		if s, _ := resp.Items[0][k].(string); s != "" {
			parts = append(parts, textutil.HTMLToText(s))
		}
	}
	return strings.Join(parts, "\n\n"), nil
}

// ---------- UKG Pro Recruiting / UltiPro (board = host/tenant/board-id) ----------

type ukg struct{}

func (ukg) Name() string { return "ukg" }

func (ukg) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	f, err := splitHostRest(board, 3)
	if err != nil {
		return nil, err
	}
	host, tenant, id := f[0], f[1], f[2]
	base := fmt.Sprintf("%s://%s/%s/JobBoard/%s", boardScheme, host, tenant, id)
	var out []Posting
	for skip := 0; skip < 1000; skip += 50 {
		body := map[string]any{
			"opportunitySearch": map[string]any{"Top": 50, "Skip": skip, "QueryString": "", "Filters": []any{},
				"OrderBy": []any{map[string]any{"Value": "postedDateDesc", "PropertyName": "PostedDate", "Ascending": false}}},
			"matchCriteria": map[string]any{"PreferredJobs": []any{}, "Educations": []any{}, "LicenseAndCertifications": []any{},
				"Skills": []any{}, "hasNoLicenses": false, "SkippedSkills": []any{}},
		}
		var resp struct {
			TotalCount    int `json:"totalCount"`
			Opportunities []struct {
				ID               string `json:"Id"`
				Title            string `json:"Title"`
				FullTime         bool   `json:"FullTime"`
				PostedDate       string `json:"PostedDate"`
				BriefDescription string `json:"BriefDescription"`
				Locations        []struct {
					LocalizedName string `json:"LocalizedName"`
					Address       struct {
						City  string `json:"City"`
						State struct {
							Code string `json:"Code"`
						} `json:"State"`
						Country struct {
							Name string `json:"Name"`
						} `json:"Country"`
					} `json:"Address"`
				} `json:"Locations"`
			} `json:"opportunities"`
		}
		if err := c.PostJSON(ctx, base+"/JobBoardView/LoadSearchResults", body, &resp); err != nil {
			if len(out) > 0 {
				break
			}
			return nil, err
		}
		for _, o := range resp.Opportunities {
			var locs []string
			for _, l := range o.Locations {
				locs = append(locs, joinNonEmpty(", ", l.Address.City, l.Address.State.Code, l.Address.Country.Name))
			}
			loc := joinNonEmpty(" · ", locs...)
			out = append(out, Posting{
				Source: "ukg", Board: board, ExternalID: o.ID, Company: company, Title: o.Title, Location: loc,
				Remote: isRemote(loc, o.Title), URL: base + "/OpportunityDetail?opportunityId=" + o.ID,
				PostedAt: parseTime(o.PostedDate), Description: textutil.HTMLToText(o.BriefDescription),
			})
		}
		if len(resp.Opportunities) < 50 || skip+50 >= resp.TotalCount {
			break
		}
	}
	return out, nil
}

// ---------- BambooHR (board = the company's subdomain) ----------

type bamboo struct{}

func (bamboo) Name() string { return "bamboohr" }

func (bamboo) base(board string) string { return bambooURL(board) }

func (b bamboo) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	var resp struct {
		Result []struct {
			ID                    string `json:"id"`
			JobOpeningName        string `json:"jobOpeningName"`
			DepartmentLabel       string `json:"departmentLabel"`
			EmploymentStatusLabel string `json:"employmentStatusLabel"`
			IsRemote              *bool  `json:"isRemote"`
			LocationType          string `json:"locationType"`
			Location              struct {
				City  string `json:"city"`
				State string `json:"state"`
			} `json:"location"`
			AtsLocation struct {
				Country string `json:"country"`
				State   string `json:"state"`
				City    string `json:"city"`
			} `json:"atsLocation"`
		} `json:"result"`
	}
	if err := c.GetJSON(ctx, b.base(board)+"/list", &resp); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(resp.Result))
	for _, j := range resp.Result {
		loc := joinNonEmpty(", ", j.AtsLocation.City, j.AtsLocation.State, j.AtsLocation.Country)
		if loc == "" {
			loc = joinNonEmpty(", ", j.Location.City, j.Location.State)
		}
		remote := isRemote(loc, j.LocationType) || (j.IsRemote != nil && *j.IsRemote)
		out = append(out, Posting{
			Source: "bamboohr", Board: board, ExternalID: j.ID, Company: company, Title: j.JobOpeningName,
			Location: loc, Remote: remote, URL: b.base(board) + "/" + j.ID,
		})
	}
	return out, nil
}

func (b bamboo) Describe(ctx context.Context, c *Client, p Posting) (string, error) {
	var resp struct {
		Result struct {
			JobOpening struct {
				Description string `json:"description"`
				DatePosted  string `json:"datePosted"`
			} `json:"jobOpening"`
		} `json:"result"`
	}
	if err := c.GetJSON(ctx, b.base(p.Board)+"/"+url.PathEscape(p.ExternalID)+"/detail", &resp); err != nil {
		return "", err
	}
	return textutil.HTMLToText(resp.Result.JobOpening.Description), nil
}

// ---------- Personio (board = the company's subdomain) ----------

type personio struct{}

func (personio) Name() string { return "personio" }

func (personio) List(ctx context.Context, c *Client, board, company string) ([]Posting, error) {
	base := personioURL(board)
	data, err := c.GetBytes(ctx, base+"/xml?language=en")
	if err != nil {
		return nil, err
	}
	var feed struct {
		Positions []struct {
			ID             string `xml:"id"`
			Subcompany     string `xml:"subcompany"`
			Office         string `xml:"office"`
			Department     string `xml:"department"`
			Name           string `xml:"name"`
			EmploymentType string `xml:"employmentType"`
			Seniority      string `xml:"seniority"`
			CreatedAt      string `xml:"createdAt"`
			Descriptions   []struct {
				Name  string `xml:"name"`
				Value string `xml:"value"`
			} `xml:"jobDescriptions>jobDescription"`
		} `xml:"position"`
	}
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("personio %s: unexpected reply: %w", board, err)
	}
	out := make([]Posting, 0, len(feed.Positions))
	for _, p := range feed.Positions {
		var desc []string
		for _, d := range p.Descriptions {
			desc = append(desc, d.Name+"\n"+textutil.HTMLToText(d.Value))
		}
		out = append(out, Posting{
			Source: "personio", Board: board, ExternalID: p.ID, Company: company, Title: p.Name,
			Location: p.Office, Remote: isRemote(p.Office, p.Name), URL: base + "/job/" + p.ID,
			PostedAt: parseTime(p.CreatedAt), Description: strings.Join(desc, "\n\n"),
		})
	}
	return out, nil
}

// detectMore recognises links of the boards in this file.
func detectMore(host string, seg []string, q url.Values) (Ref, bool) {
	at := func(i int) string {
		if i < len(seg) {
			return seg[i]
		}
		return ""
	}
	switch {
	case strings.Contains(host, ".oraclecloud.com"):
		// /hcmUI/CandidateExperience/en/sites/CX_1/job/2164
		for i := range seg {
			if seg[i] == "sites" && at(i+1) != "" {
				r := Ref{ATS: "oracle", Board: host + "/" + at(i+1)}
				if at(i+2) == "job" || at(i+2) == "requisitions" {
					r.JobID = at(i + 3)
				}
				return r, true
			}
		}
	case strings.HasSuffix(host, "ultipro.com") || strings.HasSuffix(host, "ukg.net"):
		// /TENANT/JobBoard/BOARD-ID/OpportunityDetail?opportunityId=...
		if len(seg) >= 3 && strings.EqualFold(at(1), "JobBoard") {
			return Ref{ATS: "ukg", Board: host + "/" + at(0) + "/" + at(2), JobID: q.Get("opportunityId")}, true
		}
	case strings.HasSuffix(host, ".bamboohr.com"):
		r := Ref{ATS: "bamboohr", Board: strings.TrimSuffix(host, ".bamboohr.com")}
		if at(0) == "careers" || at(0) == "jobs" {
			r.JobID = at(1)
			if r.JobID == "view.php" {
				r.JobID = q.Get("id")
			}
		}
		return r, true
	case strings.HasSuffix(host, ".jobs.personio.de") || strings.HasSuffix(host, ".jobs.personio.com"):
		b := strings.TrimSuffix(strings.TrimSuffix(host, ".jobs.personio.de"), ".jobs.personio.com")
		r := Ref{ATS: "personio", Board: b}
		if at(0) == "job" {
			r.JobID = at(1)
		}
		return r, true
	}
	return detectPublic(host, seg)
}
