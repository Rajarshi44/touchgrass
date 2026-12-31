package server

import (
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// The first visit is one page of its own: everything it names must be there, and nothing
// may be asked from another site.
func TestSetupPage(t *testing.T) {
	s, _ := newServer(t)
	h := s.Handler()
	get := func(path string) (int, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1"+path, nil))
		return w.Code, w.Body.String()
	}
	code, page := get("/setup/")
	if code != 200 || !strings.Contains(page, "Set up touchgrass") {
		t.Fatalf("/setup/: %d %.80s", code, page)
	}
	if regexp.MustCompile(`<script>|\son\w+=`).MatchString(page) {
		t.Error("the content policy blocks scripts written into the page")
	}
	for _, m := range regexp.MustCompile(`(?:src|href)="([^"#]+)"`).FindAllStringSubmatch(page, -1) {
		if code, _ := get("/setup/" + m[1]); code != 200 {
			t.Errorf("%s: %d", m[1], code)
		}
	}
	files, _ := fs.Glob(uiFS, "ui/setup/*")
	for _, f := range files {
		b, _ := fs.ReadFile(uiFS, f)
		if m := regexp.MustCompile(`(?:src|href)=\\?"https?://|url\(https?:|fetch\("https?:|\bJOBS\b`).Find(b); m != nil {
			t.Errorf("%s reaches outside or names a job list: %s", f, m)
		}
	}
}

// finish.js fills these settings by name. A renamed field would be dropped without a word.
func TestSetupFieldsExist(t *testing.T) {
	b, _ := json.Marshal(config.Settings{})
	var have map[string]map[string]any
	var all map[string]any
	json.Unmarshal(b, &all)
	have = map[string]map[string]any{}
	for k, v := range all {
		if m, ok := v.(map[string]any); ok {
			have[k] = m
		}
	}
	js, _ := fs.ReadFile(uiFS, "ui/setup/finish.js")
	for part, keys := range map[string]string{
		"candidate":    "name email phone location links graduation_date years_experience headline needs_visa_sponsorship_abroad",
		"search":       "roles include_keywords exclude_keywords levels max_years_required locations wishes",
		"compensation": "currency floors",
		"apply":        "salary_expectation authorized_countries available_from willing_to_relocate school degree answers",
		"writing":      "letters messages avoid stories",
	} {
		for _, k := range strings.Fields(keys) {
			if _, ok := have[part][k]; !ok || !strings.Contains(string(js), k) {
				t.Errorf("%s.%s: in settings %v, in finish.js %v", part, k, ok, strings.Contains(string(js), k))
			}
		}
	}
}

func TestNeverShowCompanies(t *testing.T) {
	s, _ := newServer(t)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "http://127.0.0.1/api/taste/never", strings.NewReader(`{"companies":["Badco"," ",""]}`))
	r.Header.Set("X-Touchgrass", "1")
	s.Handler().ServeHTTP(w, r)
	if got := s.App.Taste().Companies; w.Code != 200 || len(got) != 1 || got[store.CompanyKey("Badco")] != "Badco" {
		t.Errorf("%d %v", w.Code, got)
	}
}
