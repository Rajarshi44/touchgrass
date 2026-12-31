package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/eligible"
)

// addTrustTools registers the tools that keep scoring and applying checkable: rules
// before AI, scoring in bulk, learning from results, remembered form answers and
// the record of what left the computer.
func addTrustTools(s *mcp.Server, a *app.App) {
	type idIn struct {
		ID string `json:"id" jsonschema:"job id (first 6 characters are enough)"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "check_eligibility", Description: "Rules the posting states that the user does not meet (no visa sponsorship, citizenship or clearance, graduation year, current-student only, years of experience), found with plain code and no AI, each with the posting's own sentence. block=true means the posting rules the user out. Call this before spending effort on a job."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, any, error) {
			j, err := a.DB.Get(in.ID)
			if err != nil {
				return nil, nil, err
			}
			if j, err = a.EnsureDescription(ctx, j); err != nil {
				return nil, nil, err
			}
			fs := a.Eligibility(j)
			return nil, map[string]any{"job": brief(j), "ruled_out": eligible.Blocked(fs), "findings": fs}, nil
		})

	type bestIn struct {
		Must  []string `json:"must,omitempty" jsonschema:"factors a company has to state: visa, housing, move (relocation and flights), pay, care (flexible hours, leave, learning, language lessons)"`
		Place string   `json:"place,omitempty" jsonschema:"country or region, e.g. Japan or Europe; empty = everywhere"`
		Dig   bool     `json:"dig,omitempty" jsonschema:"search for more companies first (about a minute); do this when the list is empty or the place is new"`
		N     int      `json:"n,omitempty" jsonschema:"how many companies (default 15)"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "best_companies", Description: "Companies ranked by what they give beyond the job: visa help, housing, relocation and flights, pay (compared by local buying power) and care for staff. Each factor is yes, no or not stated, and carries the sentence from the company's own posting that proves it. Never tell the user a company offers something that is not stated here. Companies with warnings show signs of job fraud: pass the warning on. Culture itself cannot be read from postings; look for staff reviews separately if asked."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in bestIn) (*mcp.CallToolResult, any, error) {
			if in.Dig {
				var where []string
				if in.Place != "" {
					where = []string{in.Place}
				}
				if _, err := a.DigOffers(ctx, where, nil); err != nil {
					return nil, nil, err
				}
			}
			if in.N <= 0 {
				in.N = 15
			}
			cs, err := a.BestCompanies(in.Must, in.Place, in.N)
			return nil, map[string]any{"companies": cs}, err
		})

	type topIn struct {
		N int `json:"n,omitempty" jsonschema:"how many jobs (default 10, at most 50)"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "score_top", Description: "Score the best-matching unscored jobs in one go, best local CV match first. Jobs a stated rule excludes the user from are marked without any AI. With touchgrass's own AI connected this does the scoring and returns the results and their cost. In harness mode it returns the ordered job ids: call evaluate_job on each in that order."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in topIn) (*mcp.CallToolResult, any, error) {
			if in.N <= 0 || in.N > 50 {
				in.N = 10
			}
			if useOwnEngine(a, "") {
				run, err := a.ScoreTop(ctx, in.N, nil)
				return nil, run, err
			}
			var todo []map[string]any
			for i, j := range a.Unscored() {
				if i >= in.N {
					break
				}
				todo = append(todo, brief(j))
			}
			return nil, map[string]any{"mode": "harness", "next": "call evaluate_job for each id, in this order", "jobs": todo}, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "learn_from_results", Description: "Re-weight the score from the user's own results: the parts of the score that were higher on applications that led to interviews count for more. Needs at least 10 scored applications with a result. Returns the weights, what moved, and how many open jobs changed score."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			l, moved := a.Relearn()
			return nil, map[string]any{"learning": l, "scores_changed": moved}, nil
		})

	type memIn struct {
		Key    string `json:"key,omitempty" jsonschema:"to save or forget an answer: the question's key from this tool's list"`
		Answer string `json:"answer,omitempty" jsonschema:"the user's own answer, in their words; empty with a key forgets it. Never invent one"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "form_answers", Description: "Answers the user gave on earlier application forms (reused on every later form that asks the same thing, with no AI call) and the questions forms asked that are still unanswered. With key and answer, saves the user's answer to one of those questions: ask the user, never answer for them."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in memIn) (*mcp.CallToolResult, any, error) {
			if in.Key != "" {
				if err := a.SetFormAnswer(in.Key, in.Answer); err != nil {
					return nil, nil, err
				}
			}
			mem, asks := a.FormMemory()
			return nil, map[string]any{"remembered": mem, "unanswered": asks}, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "outbound_log", Description: "What touchgrass sent off the user's computer in the last 30 days: which sites, why, how many requests and how many bytes. Contents are never kept. Use it to answer 'what did this send, and where?'."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			recent, sum := a.Outbound(30)
			return nil, map[string]any{"last_30_days": sum, "recent": recent}, nil
		})
}

// ruledOutText tells a harness AI that touchgrass already settled a job with plain rules.
func ruledOutText(id string, fs []eligible.Finding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "touchgrass did not ask you to score job %s: the posting states a rule the user does not meet. It is saved as \"skip\" and no AI was used.\n", id)
	for _, f := range fs {
		if f.Block {
			fmt.Fprintf(&b, "- %s The posting says: \"%s\"\n", f.Why, f.Quote)
		}
	}
	b.WriteString("Tell the user the reason. If they say the rule is wrong, call evaluate_job again with force=true.")
	return b.String()
}
