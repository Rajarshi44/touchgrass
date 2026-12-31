package mcpserver

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/programmes"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func ranked(xs []app.Ranked) []map[string]any {
	out := make([]map[string]any, 0, len(xs))
	for _, x := range xs {
		m := brief(x.Job)
		if x.Compared {
			m["fit"] = x.Fit
		} else {
			m["fit"] = "not compared with the CV" // a number here would read as a measured fit
		}
		why := make([]string, 0, len(x.Why))
		for _, r := range x.Why {
			why = append(why, r.Text)
		}
		m["why"] = why
		if x.Until != "" {
			m["apply_by"] = x.Until
		}
		out = append(out, m)
	}
	return out
}

// addTodayTools registers what the dashboard's home page and lists are made of.
func addTodayTools(s *mcp.Server, a *app.App) {
	type todayIn struct {
		Skip []string `json:"skip,omitempty" jsonschema:"job ids already shown, to get other picks"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "today", Description: "The user's day in one call: what needs them (replies, forms waiting, deadlines on saved jobs, interviews), a few picked jobs from different companies with the reason for each, and what closes soon. Worked out without AI. Start here when the user asks what to do or what is new."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in todayIn) (*mcp.CallToolResult, any, error) {
			h, err := a.Home(in.Skip)
			if err != nil {
				return nil, nil, err
			}
			return nil, map[string]any{"needs": h.Needs, "more_needs": h.MoreNeeds, "picks": ranked(h.Picks), "closing_soon": h.Closing,
				"new_since_last_visit": h.New, "not_looked_at": h.Unseen, "counts": h.Counts, "setup_missing": h.Setup, "last_scan": h.LastScan}, nil
		})

	type searchIn struct {
		Text     string `json:"text,omitempty" jsonschema:"words in the title, company or place"`
		Status   any    `json:"status,omitempty" jsonschema:"one status or a list. default: new and evaluated"`
		Level    string `json:"level,omitempty" jsonschema:"intern, entry, mid, senior or lead"`
		Country  string `json:"country,omitempty" jsonschema:"country name in English, or remote"`
		Days     int    `json:"days,omitempty" jsonschema:"posted within this many days"`
		Visa     bool   `json:"visa,omitempty" jsonschema:"only where the user may work already or the posting does not rule out visa help"`
		Deadline bool   `json:"deadline,omitempty" jsonschema:"only postings that state a last day to apply"`
		Order    string `json:"order,omitempty" jsonschema:"fit (default), new, deadline, score or company"`
		Offset   int    `json:"offset,omitempty"`
		Limit    int    `json:"limit,omitempty" jsonschema:"default 20, at most 100"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "find_jobs", Description: "Search the jobs already found, best fit first, each with its reasons. Also says how many jobs each level and country has."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in searchIn) (*mcp.CallToolResult, any, error) {
			status := statuses(in.Status)
			if len(status) == 0 {
				status = []string{store.StatusNew, store.StatusEvaluated}
			}
			if in.Limit <= 0 {
				in.Limit = 20
			}
			page, err := a.Jobs(app.JobQuery{Statuses: status, Text: in.Text, Level: strings.ToLower(in.Level), Country: strings.ToLower(in.Country),
				Days: in.Days, Visa: in.Visa, Deadline: in.Deadline, Sort: in.Order, Offset: max(0, in.Offset), Limit: min(in.Limit, 100)})
			if err != nil {
				return nil, nil, err
			}
			return nil, map[string]any{"jobs": ranked(page.Jobs), "total": page.Total, "levels": page.Levels, "countries": page.Countries, "left_out": page.Hidden, "outside_settings": page.Outside}, nil
		})

	type passIn struct {
		ID     string `json:"id" jsonschema:"job id (first 6 characters are enough)"`
		Reason string `json:"reason,omitempty" jsonschema:"the user's reason, only if they gave one: level, place, field (kind of work), company, pay or closed"`
		Undo   bool   `json:"undo,omitempty" jsonschema:"take the no back"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "not_for_me", Description: "The user does not want this job: it never comes back, and similar jobs move down. Never call it on your own judgement."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in passIn) (*mcp.CallToolResult, any, error) {
			var j store.Job
			var err error
			if in.Undo {
				j, err = a.UndoPass(in.ID)
			} else {
				j, err = a.Pass(in.ID, in.Reason)
			}
			if err != nil {
				return nil, nil, err
			}
			return nil, brief(j), nil
		})

	type progIn struct {
		Country string `json:"country,omitempty" jsonschema:"part of a country name; programmes open to several countries are always included"`
		Kind    string `json:"kind,omitempty" jsonschema:"company, research, open-source, government or fellowship"`
		Text    string `json:"text,omitempty"`
		OpenNow bool   `json:"open_now,omitempty" jsonschema:"only those taking applications now"`
		Track   string `json:"track,omitempty" jsonschema:"a programme's url: save it to the user's list"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "internship_programmes", Description: "Internship programmes checked by hand against their own pages: who may apply, what they give (pay, visa help, flights, housing), dates and whether they take applications now. `checked` says when. Programmes run yearly: a closed one says when it usually opens. Tell the user to confirm the dates on the programme's page."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in progIn) (*mcp.CallToolResult, any, error) {
			if in.Track != "" {
				j, err := a.TrackProgramme(in.Track)
				if err != nil {
					return nil, nil, err
				}
				return nil, map[string]any{"saved": brief(j)}, nil
			}
			has := func(s, part string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(part)) }
			out := []app.ProgrammeView{}
			for _, p := range a.Programmes() {
				if in.OpenNow && p.State != programmes.Open || in.Kind != "" && !has(p.Kind, in.Kind) ||
					in.Country != "" && p.Country != "any" && !has(p.Place, in.Country) ||
					in.Text != "" && !has(p.Name+" "+p.Org+" "+p.Who+" "+p.Place, in.Text) {
					continue
				}
				out = append(out, p)
			}
			return nil, map[string]any{"programmes": out, "count": len(out)}, nil
		})

	type trackerIn struct {
		Text string `json:"text" jsonschema:"the whole table, as CSV or Markdown, with a header row"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "import_tracker", Description: "Bring in a job tracker kept elsewhere: a CSV export of a spreadsheet, or a Markdown table. Needs a company and a role column; reads status, date, link, score and notes when present. Reading the same table twice adds nothing."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in trackerIn) (*mcp.CallToolResult, any, error) {
			if strings.TrimSpace(in.Text) == "" {
				return nil, nil, errors.New("the table is empty")
			}
			r, err := a.ImportTracker(in.Text)
			return nil, r, err
		})

	mcp.AddTool(s, &mcp.Tool{Name: "sources_growth", Description: "How many company job boards touchgrass knows, how many it found by itself, how many were read lately, and what each scan adds."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			return nil, a.Growth(), nil
		})
}
