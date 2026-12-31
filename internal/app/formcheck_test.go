package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/ats"
)

func TestCheckFormsReadsOnly(t *testing.T) {
	a, _ := homeApp(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/boards/acme/jobs/12" || r.URL.Query().Get("questions") != "true" {
			t.Errorf("asked for %s %s", r.Method, r.URL)
		}
		w.Write([]byte(`{"questions":[
			{"label":"First Name","required":true,"fields":[{"name":"first_name","type":"input_text","values":[]}]},
			{"label":"Resume/CV","required":true,"fields":[{"name":"resume","type":"input_file","values":[]},{"name":"resume_text","type":"textarea","values":[]}]},
			{"label":"Why Acme?","required":true,"fields":[{"name":"question_1","type":"textarea","values":[]}]},
			{"label":"Favourite colour","required":false,"fields":[{"name":"question_2","type":"input_text","values":[]}]}],
			"compliance":[{"type":"eeoc","questions":[{"label":"Gender","required":true,"fields":[{"name":"gender","type":"multi_value_single_select","values":[{"label":"Male","value":1},{"label":"Decline To Self Identify","value":3}]}]}]}]}`))
	}))
	defer srv.Close()
	old := ats.GreenhouseBase
	ats.GreenhouseBase = srv.URL
	t.Cleanup(func() { ats.GreenhouseBase = old })
	s := a.Settings()
	s.Candidate.Name = "Asha Rao"
	a.SaveSettings(s)
	os.MkdirAll(a.WS.Output(), 0o755)
	os.WriteFile(filepath.Join(a.WS.Output(), "cv.pdf"), []byte("%PDF-1.4"), 0o644)
	if _, _, err := a.AddText("Acme", "Engineer", "Lagos, Nigeria", "https://boards.greenhouse.io/acme/jobs/12", "Go."); err != nil {
		t.Fatal(err)
	}
	r, err := a.CheckForms(context.Background(), 5)
	if err != nil || r.Forms != 1 || r.Required != 4 || r.Answered != 3 || r.Essays != 1 || r.Complete != 0 || r.Asked[0].Question != "Why Acme?" {
		t.Fatalf("%+v %v", r, err)
	}
}
