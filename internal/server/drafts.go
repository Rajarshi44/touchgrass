package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rajarshi44/touchgrass/internal/app"
)

// draftRoutes serve the versions of a document: list them, change the newest one by
// asking the AI, save an edit made by hand, put an old one back.
func (s *Server) draftRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/jobs/{id}/drafts/{kind}", func(w http.ResponseWriter, r *http.Request) {
		ds, err := s.App.Drafts(r.PathValue("id"), r.PathValue("kind"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		out := make([]map[string]any, 0, len(ds))
		for _, d := range ds {
			out = append(out, map[string]any{"id": d.ID, "at": d.At, "how": d.How, "html": mdHTML(d.Markdown)})
		}
		writeJSON(w, map[string]any{"drafts": out})
	})
	mux.HandleFunc("POST /api/jobs/{id}/drafts/{kind}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Ask      string `json:"ask"`      // change it this way (uses the AI)
			Markdown string `json:"markdown"` // or: this is my own edit
			Restore  int64  `json:"restore"`  // or: put this version back
			Vouch    bool   `json:"vouch"`    // or: I read it, and what was flagged is true
		}
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		id, kind := r.PathValue("id"), r.PathValue("kind")
		if in.Vouch {
			if err := s.App.Vouch(id, kind); err != nil {
				fail(w, 400, err)
				return
			}
			writeJSON(w, map[string]bool{"ok": true})
			return
		}
		var work func(ctx context.Context) (app.Doc, error)
		say := "Saving"
		switch {
		case in.Ask != "":
			if _, err := s.App.Engine(); err != nil {
				fail(w, 409, err)
				return
			}
			say = "Changing the draft"
			work = func(ctx context.Context) (app.Doc, error) { return s.App.Revise(ctx, id, kind, in.Ask) }
		case in.Restore > 0:
			work = func(ctx context.Context) (app.Doc, error) { return s.App.RestoreDraft(ctx, id, kind, in.Restore) }
		case in.Markdown != "":
			work = func(ctx context.Context) (app.Doc, error) { return s.App.EditDoc(ctx, id, kind, in.Markdown) }
		default:
			fail(w, 400, errors.New("say what to change"))
			return
		}
		tid := s.start("write", func(ctx context.Context, t *task) (any, error) {
			t.set(func(t *task) { t.Progress = say })
			d, err := work(ctx)
			return map[string]any{"doc": d}, err
		})
		writeJSON(w, map[string]string{"task": tid})
	})
}
