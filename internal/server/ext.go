package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// The browser extension API: /api/ext/v1/*. It is the only place an extension
// origin is accepted, and every call needs the pairing token.

var extOrigin = regexp.MustCompile(`^(chrome-extension|moz-extension|safari-web-extension)://[A-Za-z0-9._-]+$`)

const extPrefix = "/api/ext/"

// extGuard answers CORS for extension origins and checks the token. It returns false when it has replied.
func (s *Server) extGuard(w http.ResponseWriter, r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		if !extOrigin.MatchString(o) && !strings.HasPrefix(o, "http://127.0.0.1:") && !strings.HasPrefix(o, "http://localhost:") {
			http.Error(w, "cross-site request refused", http.StatusForbidden)
			return false
		}
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Vary", "Origin")
	}
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !s.App.ExtensionAllowed(strings.TrimSpace(tok)) {
		fail(w, http.StatusUnauthorized, errors.New("pair the extension: run touchgrass extension pair"))
		return false
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	return true
}

func (s *Server) extRoutes(mux *http.ServeMux) {
	dash := func(r *http.Request) string { return "http://" + r.Host + "/" }
	jobURL := func(r *http.Request, id string) string { return dash(r) + "#/jobs/" + id }
	readExt := func(r *http.Request, v any) error {
		body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20+1))
		if err != nil {
			return err
		}
		if len(body) > 2<<20 {
			return errors.New("request too large")
		}
		return json.Unmarshal(body, v)
	}

	mux.HandleFunc("GET /api/ext/v1/hello", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "version": app.Version, "name": s.App.Settings().Candidate.Name, "dashboard": dash(r)})
	})
	mux.HandleFunc("GET /api/ext/v1/profile", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.App.FormProfile())
	})
	mux.HandleFunc("GET /api/ext/v1/tasks/{id}", s.getTask)

	// The form on the page the user is looking at: which answers touchgrass has for it. The
	// extension enters them when the user presses the button; sending the form stays theirs.
	mux.HandleFunc("POST /api/ext/v1/answers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			JobID    string     `json:"job_id"`
			Location string     `json:"location"`
			Page     apply.Page `json:"page"`
			AI       bool       `json:"ai"`
		}
		if err := readExt(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
		defer cancel()
		out, err := s.App.FormAnswers(ctx, in.JobID, in.Location, in.Page, in.AI)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("GET /api/ext/v1/file/{what}", func(w http.ResponseWriter, r *http.Request) {
		path, err := s.App.FormFile(r.Context(), r.URL.Query().Get("job"), r.PathValue("what"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		b, err := os.ReadFile(path)
		if err != nil {
			fail(w, 404, errors.New("that file is gone"))
			return
		}
		writeJSON(w, map[string]any{"name": filepath.Base(path), "data": b}) // base64
	})

	mux.HandleFunc("POST /api/ext/v1/lookup", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ URL, Company, Title string }
		if err := readExt(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		j, ok := store.Job{}, false
		if in.URL != "" {
			if got, err := s.App.DB.Get(store.JobID(in.URL)); err == nil {
				j, ok = got, true
			}
		}
		if !ok && in.Company != "" && in.Title != "" {
			j, ok = s.App.DB.FindByFingerprint(in.Company, in.Title)
		}
		if !ok {
			writeJSON(w, map[string]any{"tracked": false, "job": nil})
			return
		}
		writeJSON(w, map[string]any{"tracked": true, "job": lightJob(j), "dashboard_url": jobURL(r, j.ID)})
	})

	mux.HandleFunc("POST /api/ext/v1/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL, Title, Company, Location, Text, Salary string
			PostedAt                                    string `json:"posted_at"`
			Evaluate                                    bool
		}
		if err := readExt(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if len(in.Text) > 200<<10 {
			in.Text = in.Text[:200<<10]
		}
		var j store.Job
		var created bool
		var err error
		if strings.TrimSpace(in.Text) != "" {
			if strings.TrimSpace(in.Company) == "" || strings.TrimSpace(in.Title) == "" {
				fail(w, 400, errors.New("company and title are needed with the page text"))
				return
			}
			link := in.URL
			if !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
				link = ""
			}
			j, created, err = s.App.AddText(in.Company, in.Title, in.Location, link, in.Text)
		} else {
			j, created, err = s.App.AddURL(r.Context(), in.URL)
		}
		if err != nil {
			fail(w, 400, err)
			return
		}
		if created && (in.Salary != "" || in.PostedAt != "") {
			var posted *time.Time
			if t, perr := time.Parse(time.RFC3339, in.PostedAt); perr == nil {
				posted = &t
			}
			s.App.DB.SetExtras(j.ID, in.Salary, posted)
			j, _ = s.App.DB.Get(j.ID)
		}
		out := map[string]any{"created": created, "job": lightJob(j), "dashboard_url": jobURL(r, j.ID), "referrals": s.App.Referrals(j.Company)}
		var visa []string
		for _, m := range s.App.Visa(j.Company) {
			visa = append(visa, m.Summary)
			if out["visa_source"] == nil {
				out["visa_source"] = m.Source.Label()
			}
		}
		out["visa"] = visa
		if in.Evaluate {
			if _, eerr := s.App.Engine(); eerr == nil {
				id := j.ID
				out["task"] = s.start("evaluate", func(ctx context.Context, t *task) (any, error) {
					t.set(func(t *task) { t.Progress = "Scoring against your CV…" })
					j, sc, err := s.App.Evaluate(ctx, id, "")
					if err != nil {
						return nil, err
					}
					return map[string]any{"job": lightJob(j), "score": sc}, nil
				})
			}
		}
		writeJSON(w, out)
	})

	mux.HandleFunc("POST /api/ext/v1/status", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID, Status string }
		if err := readExt(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		switch in.Status {
		case store.StatusApplied, "withdrawn", "skipped":
		default:
			fail(w, 400, errors.New("the extension may only set applied, withdrawn or skipped"))
			return
		}
		j, nudge, err := s.App.SetStatus(in.ID, in.Status, "from browser extension")
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"job": lightJob(j), "nudge": nudge, "dashboard_url": jobURL(r, j.ID)})
	})
}
