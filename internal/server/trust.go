package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/perks"
)

// sendBlock turns a pre-send check into an answer the dashboard can offer "send anyway" on.
func sendBlock(err error) (map[string]any, bool) {
	var b *app.SendBlock
	if errors.As(err, &b) {
		return map[string]any{"blocked": b.Kind, "why": b.Why}, true
	}
	return nil, false
}

func (s *Server) trustRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/offers", func(w http.ResponseWriter, r *http.Request) {
		must := strings.FieldsFunc(r.URL.Query().Get("must"), func(c rune) bool { return c == ',' })
		cs, err := s.App.BestCompanies(must, strings.TrimSpace(r.URL.Query().Get("place")), 100)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"companies": cs, "factors": perks.Factors})
	})
	mux.HandleFunc("POST /api/offers/dig", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Place string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if !s.scanMu.TryLock() {
			fail(w, 409, errors.New("a scan is already running"))
			return
		}
		tid := s.start("dig", func(ctx context.Context, t *task) (any, error) {
			defer s.scanMu.Unlock()
			var places []string
			if p := strings.TrimSpace(in.Place); p != "" {
				places = []string{p}
			}
			res, err := s.App.DigOffers(ctx, places, func(m string) { t.set(func(t *task) { t.Progress = m }) })
			if err == nil && len(res.Errors) > 0 && res.Seen == 0 {
				err = errors.New(res.Errors[0])
			}
			return map[string]int{"read": res.Seen, "added": res.Added}, err
		})
		writeJSON(w, map[string]string{"task": tid})
	})
	mux.HandleFunc("GET /api/outbound", func(w http.ResponseWriter, r *http.Request) {
		log, sum := s.App.Outbound(200)
		writeJSON(w, map[string]any{"recent": log, "last_30_days": sum})
	})
	mux.HandleFunc("POST /api/outbound/clear", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DB.ClearOutbound(); err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/learning", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.App.Learning()) })
	mux.HandleFunc("POST /api/learning", func(w http.ResponseWriter, r *http.Request) {
		l, moved := s.App.Relearn()
		writeJSON(w, map[string]any{"learning": l, "moved": moved})
	})
	mux.HandleFunc("GET /api/formmemory", func(w http.ResponseWriter, r *http.Request) {
		mem, asks := s.App.FormMemory()
		writeJSON(w, map[string]any{"remembered": mem, "unanswered": asks})
	})
	mux.HandleFunc("POST /api/formmemory", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Key, Answer string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.SetFormAnswer(in.Key, in.Answer); err != nil {
			fail(w, 400, err)
			return
		}
		mem, asks := s.App.FormMemory()
		writeJSON(w, map[string]any{"remembered": mem, "unanswered": asks})
	})
	mux.HandleFunc("GET /api/score/unscored", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]int{"unscored": len(s.App.Unscored())})
	})
	mux.HandleFunc("POST /api/score/batch", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ N int }
		readJSON(r, &in)
		if in.N <= 0 || in.N > 50 {
			in.N = 10
		}
		if _, err := s.App.Engine(); err != nil {
			fail(w, 409, err)
			return
		}
		tid := s.start("score", func(ctx context.Context, t *task) (any, error) {
			t.set(func(t *task) { t.Progress = "Scoring the best matches first…" })
			done := 0
			run, err := s.App.ScoreTop(ctx, in.N, func(line string) {
				done++
				t.set(func(t *task) { t.Progress = line })
			})
			if err != nil && done == 0 {
				return nil, err
			}
			return map[string]any{"run": run}, nil
		})
		writeJSON(w, map[string]string{"task": tid})
	})
}
