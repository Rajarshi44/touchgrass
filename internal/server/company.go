package server

import (
	"context"
	"net/http"
)

// companyRoutes serve the page about one company and the steps on the job page.
func (s *Server) companyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/company", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.App.Company(r.URL.Query().Get("name"))
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, v)
	})
	mux.HandleFunc("POST /api/company/read", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, Job string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]string{"task": s.start("company", func(ctx context.Context, t *task) (any, error) {
			return s.App.ReadInsights(ctx, in.Name, in.Job, t.say)
		})})
	})
	mux.HandleFunc("POST /api/company/sum", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if _, err := s.App.Engine(); err != nil {
			fail(w, 409, err)
			return
		}
		writeJSON(w, map[string]string{"task": s.start("company", func(ctx context.Context, _ *task) (any, error) {
			return s.App.SumUpInsights(ctx, in.Name)
		})})
	})
	mux.HandleFunc("GET /api/jobs/{id}/path", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.App.Path(r.PathValue("id"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		writeJSON(w, v)
	})
}
