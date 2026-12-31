package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
)

func newServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	ws, _, err := workspace.Init(dir, map[string]string{workspace.Marker: config.SettingsTemplate, "companies.yml": config.CompaniesTemplate, "cv.md": config.CVTemplate})
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.OpenWorkspace(ws)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return &Server{App: a}, dir
}

func TestGuard(t *testing.T) {
	s, _ := newServer(t)
	h := s.Handler()
	do := func(method, path, host string, hdr map[string]string) int {
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Host = host
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := do("GET", "/api/status", "localhost:7777", nil); c != 200 {
		t.Fatalf("local GET: %d", c)
	}
	if c := do("GET", "/api/status", "evil.example:7777", nil); c != 403 {
		t.Fatalf("DNS rebinding host must be refused: %d", c)
	}
	if c := do("POST", "/api/scan", "localhost:7777", nil); c != 403 {
		t.Fatalf("POST without header must be refused: %d", c)
	}
	if c := do("POST", "/api/ping", "localhost:7777", map[string]string{"X-Touchgrass": "1", "Origin": "https://evil.example"}); c != 403 {
		t.Fatalf("cross-site origin must be refused: %d", c)
	}
	if c := do("POST", "/api/ping", "127.0.0.1:7777", map[string]string{"X-Touchgrass": "1", "Origin": "http://127.0.0.1:7777"}); c != 200 {
		t.Fatalf("same-origin POST: %d", c)
	}
	if c := do("GET", "/", "localhost:7777", nil); c != 200 {
		t.Fatalf("dashboard page: %d", c)
	}
}

func TestRepliesAreListsEvenWhenEmpty(t *testing.T) {
	s, _ := newServer(t)
	r := httptest.NewRequest("GET", "/api/replies", nil)
	r.Host = "localhost:7777"
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	for _, want := range []string{`"replies":[]`, `"suggestions":[]`, `"connected":false`} {
		if !strings.Contains(strings.ReplaceAll(w.Body.String(), " ", ""), want) {
			t.Errorf("missing %s in %s", want, w.Body)
		}
	}
}

func TestMailIsNotConnectedWithoutAWorkingSignIn(t *testing.T) {
	s, dir := newServer(t)
	for _, body := range []string{`{"user":"nobody","password":"x"}`, `{"user":"a@b.example","password":""}`, `{"user":"a@b.example","password":"x\ny","host":"127.0.0.1"}`} {
		r := httptest.NewRequest("POST", "/api/mail/connect", strings.NewReader(body))
		r.Host = "localhost:7777"
		r.Header.Set("X-Touchgrass", "1")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != 400 {
			t.Errorf("%s: %d", body, w.Code)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "ai-keys.env")); strings.Contains(string(b), "IMAP_USER=a@") {
		t.Error("settings that do not work were kept")
	}
}

func TestFileServingStaysInOutput(t *testing.T) {
	s, dir := newServer(t)
	os.WriteFile(filepath.Join(dir, "output", "a.pdf"), []byte("%PDF"), 0o644)
	h := s.Handler()
	get := func(p string) int {
		r := httptest.NewRequest("GET", p, nil)
		r.Host = "localhost"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := get("/files/output/a.pdf"); c != 200 {
		t.Fatalf("output file: %d", c)
	}
	for _, p := range []string{"/files/ai-keys.env", "/files/touchgrass.yml", "/files/output/../ai-keys.env", "/files/.touchgrass/touchgrass.db"} {
		if c := get(p); c == 200 {
			t.Fatalf("%s must not be served", p)
		}
	}
}

func TestSetKey(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.env")
	os.WriteFile(p, []byte("# comment\nGROQ_API_KEY=\nOTHER=1\n"), 0o600)
	if err := SetKey(p, "GROQ_API_KEY", "gsk_x"); err != nil {
		t.Fatal(err)
	}
	if err := SetKey(p, "NTFY_URL", "https://ntfy.sh/me"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	want := "# comment\nGROQ_API_KEY=gsk_x\nOTHER=1\nNTFY_URL=https://ntfy.sh/me\n"
	if string(b) != want {
		t.Fatalf("got %q", b)
	}
}

func TestSaveKeyRejectsUnknownNames(t *testing.T) {
	s, _ := newServer(t)
	r := httptest.NewRequest("POST", "/api/keys", strings.NewReader(`{"Name":"PATH","Value":"x"}`))
	r.Host = "localhost"
	r.Header.Set("X-Touchgrass", "1")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("got %d", w.Code)
	}
}

func TestOnlyTheUsersOwnChangesAreSaved(t *testing.T) {
	m := func(kv ...any) map[string]any {
		out := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			out[kv[i].(string)] = kv[i+1]
		}
		return out
	}
	now := m("sources", []any{"index"}, "candidate", m("name", "Asha", "phone", "1"), "old", "x")
	base := m("sources", []any{"index", "hn"}, "candidate", m("name", "Asha", "phone", ""), "old", "x")
	mine := m("sources", []any{"index", "hn"}, "candidate", m("name", "Asha Rao", "phone", ""))
	applyChanges(now, base, mine)
	c := now["candidate"].(map[string]any)
	if len(now["sources"].([]any)) != 1 || c["name"] != "Asha Rao" || c["phone"] != "1" || now["old"] != nil {
		t.Errorf("%v", now)
	}
}
