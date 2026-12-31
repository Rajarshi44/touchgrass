package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/app"
)

func TestExtensionAPI(t *testing.T) {
	s, _ := newServer(t)
	h := s.Handler()
	const ext = "chrome-extension://abcdefghijklmnop"
	do := func(method, path, body string, hdr map[string]string) (int, map[string]any, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "127.0.0.1:7777"
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out, w.Header().Get("Access-Control-Allow-Origin")
	}

	// Not paired yet: refused, even with a guessed token.
	if c, _, _ := do("GET", "/api/ext/v1/hello", "", map[string]string{"Origin": ext, "Authorization": "Bearer x"}); c != 401 {
		t.Fatalf("unpaired: %d", c)
	}
	tok, err := s.App.ExtensionToken(false)
	if err != nil || len(tok) != 64 {
		t.Fatalf("token %q %v", tok, err)
	}
	auth := map[string]string{"Origin": ext, "Authorization": "Bearer " + tok}

	if c, out, acao := do("GET", "/api/ext/v1/hello", "", auth); c != 200 || out["ok"] != true || acao != ext {
		t.Fatalf("hello: %d %v %q", c, out, acao)
	}
	last := "0"
	if tok[63:] == last { // a random token can end in 0 itself
		last = "1"
	}
	if c, _, _ := do("GET", "/api/ext/v1/hello", "", map[string]string{"Origin": ext, "Authorization": "Bearer " + tok[:63] + last}); c != 401 {
		t.Fatalf("wrong token: %d", c)
	}
	if c, _, _ := do("GET", "/api/ext/v1/hello", "", map[string]string{"Origin": "https://evil.example", "Authorization": "Bearer " + tok}); c != 403 {
		t.Fatalf("web origin with token: %d", c)
	}
	// Preflight answers without the token.
	if c, _, acao := do("OPTIONS", "/api/ext/v1/save", "", map[string]string{"Origin": ext}); c != 204 || acao != ext {
		t.Fatalf("preflight: %d %q", c, acao)
	}
	// Extension origins stay refused on the dashboard's own API, token or not.
	if c, _, _ := do("GET", "/api/status", "", auth); c != 403 {
		t.Fatalf("extension on /api/status: %d", c)
	}

	body := `{"url":"https://jobs.example.com/42","company":"Acme","title":"Software Engineer Intern","location":"Remote","text":"Build things in Go.","salary":"₹40k/month","posted_at":"2026-12-01T00:00:00Z"}`
	c, out, _ := do("POST", "/api/ext/v1/save", body, auth)
	if c != 200 || out["created"] != true {
		t.Fatalf("save: %d %v", c, out)
	}
	job := out["job"].(map[string]any)
	id := job["id"].(string)
	if job["salary"] != "₹40k/month" || !strings.Contains(out["dashboard_url"].(string), "#/jobs/"+id) {
		t.Fatalf("saved job: %v", out)
	}
	if c, out, _ := do("POST", "/api/ext/v1/save", body, auth); c != 200 || out["created"] != false {
		t.Fatalf("second save must find the same job: %d %v", c, out)
	}
	if _, out, _ := do("POST", "/api/ext/v1/lookup", `{"url":"https://other.example/x","company":"ACME Inc","title":"Software Engineer Intern"}`, auth); out["tracked"] != true {
		t.Fatalf("lookup by company and title: %v", out)
	}
	if c, _, _ := do("POST", "/api/ext/v1/status", `{"id":"`+id+`","status":"offer"}`, auth); c != 400 {
		t.Fatalf("extension must not set offer: %d", c)
	}
	if c, out, _ := do("POST", "/api/ext/v1/status", `{"id":"`+id+`","status":"applied"}`, auth); c != 200 || out["job"].(map[string]any)["status"] != "applied" {
		t.Fatalf("applied: %d %v", c, out)
	}

	// Rotating the token locks out the old one.
	if _, err := s.App.ExtensionToken(true); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := do("GET", "/api/ext/v1/profile", "", auth); c != 401 {
		t.Fatalf("old token after rotate: %d", c)
	}
}

func TestExtensionPlansAForm(t *testing.T) {
	s, _ := newServer(t)
	set := s.App.Settings()
	set.Candidate.Name, set.Candidate.Email, set.Candidate.Location = "Asha Rao", "asha@example.com", "Lagos, Nigeria"
	set.Candidate.NeedsSponsorship = true
	if err := s.App.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(s.App.WS.Output(), 0o755)
	os.WriteFile(filepath.Join(s.App.WS.Output(), "cv.pdf"), []byte("%PDF-1.4"), 0o644)
	tok, _ := s.App.ExtensionToken(false)
	call := func(method, path, body, token string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "127.0.0.1:7777"
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	form := `{"location":"Berlin, Germany","page":{"fields":[
		{"id":"f0","kind":"email","label":"Email *","required":true},
		{"id":"f1","kind":"text","label":"First name","value":"Typed by me"},
		{"id":"f2","kind":"file","label":"Resume *","required":true},
		{"id":"f3","kind":"radio","label":"Are you authorized to work in the country of this job? *","required":true,"options":["Yes","No"]},
		{"id":"f4","kind":"checkbox","label":"I agree to the privacy policy *","required":true}]}}`
	if c, _ := call("POST", "/api/ext/v1/answers", form, "wrong"); c != 401 {
		t.Fatalf("without the pairing code: %d", c)
	}
	c, body := call("POST", "/api/ext/v1/answers", form, tok)
	var out app.FormAnswers
	if err := json.Unmarshal([]byte(body), &out); c != 200 || err != nil {
		t.Fatalf("%d %s", c, body)
	}
	by := map[string]app.FormAnswer{}
	for _, a := range out.Answers {
		by[a.ID] = a
	}
	if _, touched := by["f1"]; touched || by["f0"].Answer != "asha@example.com" || by["f3"].Answer != "No" || by["f4"].Need == "" || by["f4"].Answer != "" {
		t.Errorf("plan: %+v", by)
	}
	if by["f2"].File != "resume" || strings.Contains(body, "cv.pdf") || strings.Contains(body, "_CV") {
		t.Errorf("files go by name, never by path: %s", body)
	}
	if c, body = call("GET", "/api/ext/v1/file/resume", "", tok); c != 200 || !strings.Contains(body, "Asha_Rao_CV.pdf") {
		t.Errorf("cv: %d %s", c, body)
	}
	for _, p := range []string{"cover", "..%2f..%2ftouchgrass.yml", "touchgrass.yml"} {
		if c, _ := call("GET", "/api/ext/v1/file/"+p, "", tok); c == 200 {
			t.Errorf("only the CV and a written letter: %s", p)
		}
	}
}
