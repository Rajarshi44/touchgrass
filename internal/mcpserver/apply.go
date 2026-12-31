package mcpserver

import (
	"context"
	"errors"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func addApplyTools(s *mcp.Server, a *app.App) {
	type jobIn struct {
		ID         string `json:"job_id" jsonschema:"the job's id (first 6 characters are enough)"`
		SendAnyway bool   `json:"send_anyway,omitempty" jsonschema:"true only after touchgrass refused (already applied, a repost, or a closed posting), you told the user why, and they still want to go on"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "prepare_application", Description: "Open the job's real application form in touchgrass's browser, fill it from the user's profile and CV, and return every planned answer. Nothing is sent. Show the user the answers, especially any with `need` set (questions they must answer) and any drafted from the CV."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in jobIn) (*mcp.CallToolResult, any, error) {
			j, err := a.DB.Get(in.ID)
			if err != nil {
				return nil, nil, err
			}
			x, err := a.PrepareApplication(ctx, j.ID, in.SendAnyway)
			return nil, x, err
		})

	type answersIn struct {
		ID      string            `json:"application_id"`
		Answers map[string]string `json:"answers" jsonschema:"field id → answer. Use only answers the user gave you or facts from their CV; never invent"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "answer_application", Description: "Set answers on a prepared application, by field id: the user's own answers, or ones you drafted from their CV and they approved."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in answersIn) (*mcp.CallToolResult, any, error) {
			x, err := a.SetAnswers(in.ID, in.Answers)
			return nil, x, err
		})

	type submitIn struct {
		ID          string `json:"application_id"`
		UserSaidYes bool   `json:"user_said_yes" jsonschema:"true only if the user saw the answers and told you to send it"`
		SendAnyway  bool   `json:"send_anyway,omitempty" jsonschema:"true only after touchgrass refused (already applied, a repost, or a closed posting), you told the user why, and they still want it sent"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "submit_application", Description: "Send a prepared application. In approve mode (the default) call this only after the user has seen the answers and told you to send it, and set user_said_yes. If the site needs a sign-in or shows a CAPTCHA, touchgrass opens the form in a visible browser window for the user to finish."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in submitIn) (*mcp.CallToolResult, any, error) {
			if a.Settings().Apply.Mode == "approve" && !in.UserSaidYes {
				return nil, nil, errors.New("the user's apply mode is approve: show them the answers and send only when they say so")
			}
			x, err := a.SubmitApplication(app.ByTool(ctx), in.ID, in.SendAnyway)
			return nil, x, err
		})

	type openIn struct {
		ID string `json:"application_id"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "open_application_in_browser", Description: "Fill the application in a visible touchgrass browser window and leave it for the user to finish (sign in, CAPTCHA, last answers, Submit). touchgrass records it when the site confirms."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in openIn) (*mcp.CallToolResult, any, error) {
			x, err := a.OpenInBrowser(context.Background(), in.ID)
			return nil, x, err
		})

	type batchIn struct {
		IDs []string `json:"job_ids"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "apply_batch", Description: "Prepare and send applications to several jobs without asking again (the user's batch choice). Ones needing the user are left waiting. Respects the daily cap. Only when the user picked these jobs and asked for it."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in batchIn) (*mcp.CallToolResult, any, error) {
			var ids []string
			for _, id := range in.IDs {
				j, err := a.DB.Get(id)
				if err != nil {
					return nil, nil, err
				}
				ids = append(ids, j.ID)
			}
			r, err := a.ApplyBatch(app.ByTool(ctx), ids, nil)
			return nil, r, err
		})

	type listIn struct {
		JobID string `json:"job_id,omitempty"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "applications", Description: "Applications through touchgrass: sent (with confirmation and whether the company's email arrived) and waiting for the user."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in listIn) (*mcp.CallToolResult, any, error) {
			id := in.JobID
			if id != "" {
				j, err := a.DB.Get(id)
				if err != nil {
					return nil, nil, err
				}
				id = j.ID
			}
			return nil, map[string]any{"applications": a.Applications(id), "mode": a.Settings().Apply.Mode}, nil
		})

	type siteIn struct {
		URL string `json:"url"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "connect_site", Description: "Open a careers site (a Workday tenant, a candidate portal, any site) in a visible touchgrass browser window so the user can sign in once. Never ask for their password: they type it in the window."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in siteIn) (*mcp.CallToolResult, any, error) {
			site, err := a.ConnectSite(ctx, in.URL)
			return nil, site, err
		})
	type none struct{}
	mcp.AddTool(s, &mcp.Tool{Name: "check_sites", Description: "Visit the user's connected sites' 'My applications' pages and suggest status changes. Show them to the user; call set_status only for ones they confirm, then dismiss_email_suggestion with the key."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ none) (*mcp.CallToolResult, any, error) {
			sug, sites, err := a.CheckSites(ctx)
			return nil, map[string]any{"suggestions": sug, "sites": sites}, err
		})
}
