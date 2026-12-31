package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDraftsAreNeverLost(t *testing.T) {
	answer, asked := "", ""
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		asked = req.Messages[len(req.Messages)-1].Content
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
	}))
	defer ai.Close()
	a := newApp(t, ai.URL)
	ctx := context.Background()
	j, _, err := a.AddText("Acme", "Backend Engineer", "Berlin", "", strings.Repeat("You will build services in Go. ", 12))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Revise(ctx, j.ID, "prep", "shorter"); err == nil {
		t.Error("there is nothing to change before the first draft")
	}
	answer = "First draft. " + strings.Repeat("Tell the story of the report. ", 5)
	first, err := a.Write(ctx, j.ID, "prep", "")
	if err != nil {
		t.Fatal(err)
	}
	answer = "Second draft. " + strings.Repeat("Shorter story. ", 5)
	if _, err := a.Revise(ctx, j.ID, "prep", "make it shorter"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(asked, "First draft.") || !strings.Contains(asked, "make it shorter") {
		t.Errorf("the AI gets the draft and the wish: %.200s", asked)
	}
	answer = "Sorry."
	if _, err := a.Revise(ctx, j.ID, "prep", "longer"); err == nil {
		t.Error("a fragment must not replace the document")
	}
	// Edited in the file with another program: kept too, once touchgrass writes again.
	os.WriteFile(first.MDPath, []byte("My own words."), 0o644)
	if _, err := a.EditDoc(ctx, j.ID, "prep", "Typed in the dashboard."); err != nil {
		t.Fatal(err)
	}
	ds, err := a.Drafts(j.ID, "prep")
	if err != nil {
		t.Fatal(err)
	}
	var how []string
	for _, d := range ds {
		how = append(how, d.How)
	}
	want := "Edited by you|Edited in the file|Changed: make it shorter|Written by AI"
	if got := strings.Join(how, "|"); got != want {
		t.Fatalf("versions: %s\nwant      %s", got, want)
	}
	back, err := a.RestoreDraft(ctx, j.ID, "prep", ds[3].ID)
	if err != nil || !strings.HasPrefix(back.Markdown, "First draft.") {
		t.Errorf("put back: %v %.40s", err, back.Markdown)
	}
	if b, _ := os.ReadFile(first.MDPath); !strings.HasPrefix(string(b), "First draft.") {
		t.Errorf("the file holds the version put back: %.40s", b)
	}
	if ds, _ = a.Drafts(j.ID, "prep"); len(ds) != 5 {
		t.Errorf("putting one back adds a version, %d", len(ds))
	}
	if err := a.DB.Delete(j.ID); err != nil {
		t.Fatal(err)
	}
	if ds, _ := a.DB.Drafts(j.ID, "prep"); len(ds) != 0 {
		t.Error("deleting a job deletes its drafts")
	}
}
