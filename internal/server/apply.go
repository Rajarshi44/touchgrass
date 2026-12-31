package server

import (
	"context"
	"net/http"
	"sync"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/apply"
)

// applyMu keeps one application run at a time: they share touchgrass's browser.
var applyMu sync.Mutex

type appOut struct {
	app.Application
	ShotURL string `json:"screenshot_url,omitempty"`
	CVURL   string `json:"sent_cv_url,omitempty"`
}

func (s *Server) appJSON(x app.Application) appOut {
	return appOut{Application: x, ShotURL: s.fileURL(x.Shot), CVURL: s.fileURL(x.SentCV)}
}

func (s *Server) appList(xs []app.Application) []appOut {
	out := make([]appOut, 0, len(xs))
	for _, x := range xs {
		out = append(out, s.appJSON(x))
	}
	return out
}

func (s *Server) applyRoutes(mux *http.ServeMux) {
	run := func(kind, progress string, fn func(ctx context.Context, t *task) (any, error)) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			tid := s.start(kind, func(ctx context.Context, t *task) (any, error) {
				t.set(func(t *task) { t.Progress = "Waiting for the browser…" })
				applyMu.Lock()
				defer applyMu.Unlock()
				t.set(func(t *task) { t.Progress = progress })
				return fn(ctx, t)
			})
			writeJSON(w, map[string]string{"task": tid})
		}
	}
	one := func(x app.Application, err error) (any, error) {
		if out, ok := sendBlock(err); ok { // not a failure: the dashboard asks "send anyway?"
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		return map[string]any{"application": s.appJSON(x)}, nil
	}

	mux.HandleFunc("GET /api/applications", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var xs []app.Application
		if q.Get("waiting") == "1" {
			xs = s.App.WaitingApplications("")
		} else {
			xs = s.App.Applications(q.Get("job"))
		}
		writeJSON(w, map[string]any{"applications": s.appList(xs), "mode": s.App.Settings().Apply.Mode, "candidates": len(s.App.AutoCandidates()), "auto_locked": s.App.AutoLocked()})
	})
	mux.HandleFunc("POST /api/jobs/{id}/apply", func(w http.ResponseWriter, r *http.Request) {
		id, force := r.PathValue("id"), r.URL.Query().Get("force") == "1"
		run("apply", "Checking the posting is still open, then filling in the form (nothing is sent)…", func(ctx context.Context, t *task) (any, error) {
			return one(s.App.PrepareApplication(ctx, id, force))
		})(w, r)
	})
	mux.HandleFunc("POST /api/applications/{id}/answers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Answers map[string]string `json:"answers"`
		}
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		x, err := s.App.SetAnswers(r.PathValue("id"), in.Answers)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"application": s.appJSON(x)})
	})
	mux.HandleFunc("POST /api/applications/{id}/submit", func(w http.ResponseWriter, r *http.Request) {
		id, force := r.PathValue("id"), r.URL.Query().Get("force") == "1"
		run("apply", "Filling in and sending your application…", func(ctx context.Context, t *task) (any, error) {
			return one(s.App.SubmitApplication(ctx, id, force))
		})(w, r)
	})
	mux.HandleFunc("POST /api/applications/{id}/open", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		run("apply", "Opening the form in the touchgrass browser window…", func(ctx context.Context, t *task) (any, error) {
			return one(s.App.OpenInBrowser(context.Background(), id))
		})(w, r)
	})
	mux.HandleFunc("POST /api/applications/{id}/done", func(w http.ResponseWriter, r *http.Request) {
		x, err := s.App.MarkSubmitted(r.PathValue("id"))
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"application": s.appJSON(x)})
	})
	mux.HandleFunc("POST /api/applications/{id}/discard", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DiscardApplication(r.PathValue("id")); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/apply/batch", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			IDs []string `json:"ids"`
		}
		if err := readJSON(r, &in); err != nil || len(in.IDs) == 0 {
			fail(w, 400, errString("pick at least one job"))
			return
		}
		run("apply", "Applying…", func(ctx context.Context, t *task) (any, error) {
			res, err := s.App.ApplyBatch(ctx, in.IDs, func(p string) { t.set(func(t *task) { t.Progress = p }) })
			return s.batchJSON(res), err
		})(w, r)
	})
	mux.HandleFunc("POST /api/apply/auto", func(w http.ResponseWriter, r *http.Request) {
		run("apply", "Applying to your best matches…", func(ctx context.Context, t *task) (any, error) {
			res, err := s.App.AutoApply(ctx, func(p string) { t.set(func(t *task) { t.Progress = p }) })
			return s.batchJSON(res), err
		})(w, r)
	})

	mux.HandleFunc("GET /api/forms/topics", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]any{"topics": apply.Topics}) })
	mux.HandleFunc("POST /api/forms/check", run("forms", "Reading the forms of your best matches (nothing is filled in or sent)…", func(ctx context.Context, t *task) (any, error) {
		return s.App.CheckForms(ctx, 40)
	}))

	mux.HandleFunc("GET /api/sites", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"sites": s.App.Sites()})
	})
	mux.HandleFunc("POST /api/sites", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ URL string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		site, err := s.App.ConnectSite(r.Context(), in.URL)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"site": site})
	})
	mux.HandleFunc("POST /api/sites/remove", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Host string }
		readJSON(r, &in)
		s.App.RemoveSite(in.Host)
		writeJSON(w, map[string]any{"sites": s.App.Sites()})
	})
	mux.HandleFunc("POST /api/sites/check", func(w http.ResponseWriter, r *http.Request) {
		run("sites", "Checking your connected sites…", func(ctx context.Context, t *task) (any, error) {
			sug, sites, err := s.App.CheckSites(ctx)
			return map[string]any{"suggestions": sug, "sites": sites}, err
		})(w, r)
	})
}

func (s *Server) batchJSON(r app.BatchResult) map[string]any {
	return map[string]any{"sent": s.appList(r.Sent), "waiting": s.appList(r.Waiting), "failed": s.appList(r.Failed), "skipped": r.Skipped}
}

type errString string

func (e errString) Error() string { return string(e) }
