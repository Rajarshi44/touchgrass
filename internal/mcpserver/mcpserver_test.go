package mcpserver

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/llm"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
)

func TestToolsOverMCP(t *testing.T) {
	old := llm.LookPath
	llm.LookPath = func(string) (string, error) { return "", context.Canceled } // no local AI tools: harness mode
	defer func() { llm.LookPath = old }()
	for _, p := range llm.Providers {
		if p.KeyEnv != "" {
			t.Setenv(p.KeyEnv, "")
		}
	}
	t.Setenv("TOUCHGRASS_BROWSER", filepath.Join(t.TempDir(), "none"))
	dir := t.TempDir()
	ws, _, err := workspace.Init(dir, map[string]string{workspace.Marker: config.SettingsTemplate, "cv.md": "# Asha Rao\n\n## Skills\n\nGo, Python\n"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.OpenWorkspace(ws)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	server := New(a)
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tl := range tools.Tools {
		names[tl.Name] = true
	}
	for _, want := range []string{"touchgrass_status", "scan_jobs", "list_jobs", "get_job", "add_job", "evaluate_job", "save_evaluation", "write_document", "save_document", "set_status", "check_job", "wellbeing", "followups", "compare_jobs", "add_company", "check_eligibility", "best_companies", "score_top", "learn_from_results", "form_answers", "outbound_log", "today", "find_jobs", "not_for_me", "internship_programmes", "import_tracker", "sources_growth"} {
		if !names[want] {
			t.Errorf("missing tool %s", want)
		}
	}

	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.IsError {
			t.Fatalf("%s returned error: %s", name, textOf(r))
		}
		return r
	}

	r := call("touchgrass_status", nil)
	if !strings.Contains(textOf(r), "harness") {
		t.Fatalf("status should report harness mode: %s", textOf(r))
	}
	r = call("add_job", map[string]any{"text": strings.Repeat("Go services and Python data work. ", 12), "company": "Acme", "title": "Backend Intern"})
	var added map[string]any
	json.Unmarshal([]byte(textOf(r)), &added)
	id, _ := added["id"].(string)
	if id == "" {
		t.Fatalf("no id: %s", textOf(r))
	}
	r = call("evaluate_job", map[string]any{"id": id})
	if !strings.Contains(textOf(r), "HARNESS MODE") || !strings.Contains(textOf(r), "save_evaluation") {
		t.Fatalf("harness prompt expected: %.200s", textOf(r))
	}
	result := map[string]any{"summary": "fits", "scores": map[string]any{}}
	for _, k := range []string{"role_fit", "skills", "level", "pay", "logistics", "growth", "posting"} {
		result["scores"].(map[string]any)[k] = map[string]any{"score": 4, "why": "ok"}
	}
	r = call("save_evaluation", map[string]any{"id": id, "result": result})
	if !strings.Contains(textOf(r), `"verdict":"apply"`) {
		t.Fatalf("save: %s", textOf(r))
	}
	r = call("write_document", map[string]any{"id": id, "kind": "cover"})
	if !strings.Contains(textOf(r), "save_document") {
		t.Fatalf("write prompt: %.200s", textOf(r))
	}
	r = call("save_document", map[string]any{"id": id, "kind": "cover", "markdown": "Dear Acme,\n\nI write Go and Python.\n"})
	if !strings.Contains(textOf(r), "md_path") {
		t.Fatalf("save doc: %s", textOf(r))
	}
	r = call("set_status", map[string]any{"id": id, "status": "applied"})
	if !strings.Contains(textOf(r), `"status":"applied"`) {
		t.Fatalf("status: %s", textOf(r))
	}
	// A job the posting rules the user out of is settled by code, not handed to the AI.
	r = call("add_job", map[string]any{"text": "Lead our platform team. 8+ years of professional experience with distributed systems required.", "company": "Globex", "title": "Staff Engineer"})
	var senior map[string]any
	json.Unmarshal([]byte(textOf(r)), &senior)
	sid, _ := senior["id"].(string)
	r = call("check_eligibility", map[string]any{"id": sid})
	if !strings.Contains(textOf(r), `"ruled_out":true`) || !strings.Contains(textOf(r), "8+ years of professional experience") {
		t.Fatalf("eligibility: %s", textOf(r))
	}
	r = call("score_top", nil)
	if !strings.Contains(textOf(r), `"mode":"harness"`) || !strings.Contains(textOf(r), sid) {
		t.Fatalf("score_top in harness mode lists what to score: %s", textOf(r))
	}
	r = call("evaluate_job", map[string]any{"id": sid})
	if strings.Contains(textOf(r), "HARNESS MODE") || !strings.Contains(textOf(r), "no AI was used") {
		t.Fatalf("a ruled-out job must not be handed to the AI: %.300s", textOf(r))
	}
	if r = call("evaluate_job", map[string]any{"id": sid, "force": true}); !strings.Contains(textOf(r), "HARNESS MODE") {
		t.Fatalf("force must hand it over: %.200s", textOf(r))
	}
	for _, name := range []string{"learn_from_results", "form_answers", "outbound_log"} {
		if r = call(name, nil); textOf(r) == "" {
			t.Fatalf("%s returned nothing", name)
		}
	}
	r = call("import_tracker", map[string]any{"text": "Company,Role,Status,URL\nInitech,Go Developer Intern,Evaluated,https://jobs.lever.co/initech/7\n"})
	if !strings.Contains(textOf(r), `"added":1`) {
		t.Fatalf("import: %s", textOf(r))
	}
	r = call("find_jobs", map[string]any{"text": "initech"})
	var found struct {
		Jobs []struct {
			ID  string   `json:"id"`
			Why []string `json:"why"`
		} `json:"jobs"`
	}
	json.Unmarshal([]byte(textOf(r)), &found)
	if len(found.Jobs) != 1 {
		t.Fatalf("find: %s", textOf(r))
	}
	call("not_for_me", map[string]any{"id": found.Jobs[0].ID, "reason": "field"})
	if r = call("find_jobs", map[string]any{"text": "initech"}); !strings.Contains(textOf(r), `"total":0`) {
		t.Fatalf("a job turned down must not come back: %s", textOf(r))
	}
	call("not_for_me", map[string]any{"id": found.Jobs[0].ID, "undo": true})
	if r = call("today", nil); !strings.Contains(textOf(r), "Go Developer Intern") {
		t.Fatalf("today: %s", textOf(r))
	}
	if r = call("internship_programmes", map[string]any{"text": "hennge"}); !strings.Contains(textOf(r), `"count":1`) {
		t.Fatalf("programmes: %s", textOf(r))
	}
	call("sources_growth", nil)
	r, _ = cs.CallTool(ctx, &mcp.CallToolParams{Name: "set_status", Arguments: map[string]any{"id": id, "status": "bogus"}})
	if !r.IsError {
		t.Fatal("bad status should be a tool error")
	}
}

func textOf(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}
