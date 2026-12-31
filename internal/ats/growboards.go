package ats

import (
	"context"
	"sort"
	"strings"
)

// indexable are the systems whose boards can be read in bulk: one or a few plain requests
// each. Workable is left out because it limits bursts, SuccessFactors because one list can be 25 MB.
var indexable = map[string]bool{"greenhouse": true, "lever": true, "ashby": true, "smartrecruiters": true,
	"recruitee": true, "workday": true, "oracle": true, "ukg": true, "bamboohr": true, "personio": true,
	"teamtailor": true, "breezy": true, "pinpoint": true, "jazzhr": true, "rippling": true, "gem": true, "manatal": true, "careersite": true}

// BoardOf says which company board a posting was published on, whatever site it was found
// on: a link inside an aggregator's posting is how touchgrass learns about new companies.
func BoardOf(p Posting) (IndexBoard, bool) {
	for _, link := range []string{p.URL, p.ApplyURL} {
		r, ok := Detect(link)
		if !ok || r.Board == "" || !indexable[r.ATS] {
			continue
		}
		name := strings.TrimSpace(p.Company)
		if name == "" {
			name = prettyBoard(r.Board)
		}
		return IndexBoard{Name: name, ATS: r.ATS, Board: r.Board}, true
	}
	return IndexBoard{}, false
}

// ListBoards collects the company boards named in the public student lists, closed jobs
// included: a company that hired through a board last month still uses it.
func ListBoards(ctx context.Context, c *Client) ([]IndexBoard, error) {
	seen := map[string]bool{}
	var out []IndexBoard
	add := func(p Posting) {
		if b, ok := BoardOf(p); ok && !seen[strings.ToLower(b.ATS+"/"+b.Board)] {
			seen[strings.ToLower(b.ATS+"/"+b.Board)] = true
			out = append(out, b)
		}
	}
	var lastErr error
	for _, repo := range []string{"Summer2027-Internships", "New-Grad-Positions"} {
		var list []listing
		if err := c.GetJSON(ctx, FeedBase["simplify"]+"/"+repo+"/dev/.github/scripts/listings.json", &list); err != nil {
			lastErr = err
			continue
		}
		for _, j := range list {
			add(Posting{URL: j.URL, Company: j.CompanyName})
		}
	}
	posts, err := speedyapply{}.Search(ctx, c, Query{})
	if err != nil {
		lastErr = err
	}
	for _, p := range posts {
		add(p)
	}
	if len(out) == 0 {
		return nil, lastErr
	}
	sort.Slice(out, func(i, k int) bool { return out[i].ATS+out[i].Board < out[k].ATS+out[k].Board })
	return out, nil
}
