package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboardFilesAndRoutes(t *testing.T) {
	s, _ := newServer(t)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	do := func(method, path, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("X-Touchgrass", "1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	_, page := do("GET", "/", "")
	for _, part := range strings.Split(page, `"/`)[1:] { // every script, style and picture the page names is there
		path, _, _ := strings.Cut(part, `"`)
		if code, _ := do("GET", "/"+path, ""); code != 200 {
			t.Errorf("/%s: %d", path, code)
		}
	}
	for path, want := range map[string]string{"/api/home": `"picks":`, "/api/search?level=intern&days=7&visa=1": `"countries":`, "/api/programmes": `"programmes":`,
		"/api/growth": `"boards":`, "/api/taste": "{", "/api/needs": `"needs":`} {
		if code, body := do("GET", path, ""); code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d %.200s", path, code, body)
		}
	}
	if code, body := do("POST", "/api/scan/auto", "{}"); code != 200 || !strings.Contains(body, `"task":""`) {
		t.Errorf("the first scan is the user's to start: %d %s", code, body)
	}
	for path, body := range map[string]string{"/api/programmes": `{"do":"explode"}`, "/api/jobs/nope99/pass": `{}`, "/api/taste/forget": `{"kind":"x"}`, "/api/import/tracker": "nothing"} {
		if code, _ := do("POST", path, body); code != 400 {
			t.Errorf("POST %s: %d, want 400", path, code)
		}
	}
}

func TestPostingTextIsLaidOutAndSafe(t *testing.T) {
	got := textHTML("About us\n------\nWe build <script>alert(1)</script> things, and we ship them often.\n• One\n- Two\nDone.")
	want := "<h3>About us</h3><p>We build &lt;script&gt;alert(1)&lt;/script&gt; things, and we ship them often.</p><ul><li>One</li><li>Two</li></ul><p>Done.</p>"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
