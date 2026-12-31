package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompanyPageAndSteps(t *testing.T) {
	s, _ := newServer(t)
	j, _, err := s.App.AddText("Lund & Søn", "Cook", "Oslo", "", strings.Repeat("We cook every day for our guests. ", 10))
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, body string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "localhost:7777"
		r.Header.Set("X-Touchgrass", "1")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w.Code, strings.ReplaceAll(w.Body.String(), " ", "")
	}
	if c, b := do("GET", "/api/company?name=Lund+%26+S%C3%B8n", ""); c != 200 || !strings.Contains(b, `"insights":null`) || !strings.Contains(b, `"posts":[]`) || !strings.Contains(b, j.ID) {
		t.Errorf("%d %s", c, b)
	}
	if c, _ := do("GET", "/api/company?name=", ""); c != 400 {
		t.Errorf("no name: %d", c)
	}
	if c, b := do("GET", "/api/jobs/"+j.ID+"/path", ""); c != 200 || strings.Count(b, `"key"`) != 5 {
		t.Errorf("%d %s", c, b)
	}
	if c, _ := do("GET", "/api/jobs/nope/path", ""); c != 404 {
		t.Errorf("unknown job: %d", c)
	}
	if c, _ := do("POST", "/api/company/read", "not json"); c != 400 {
		t.Errorf("broken body: %d", c)
	}
}
