package server

import (
	"context"
	"net/http"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/reach"
)

// reachRoutes serve "People to write to" on the job page.
func (s *Server) reachRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/jobs/{id}/reach", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.App.Reach(r.PathValue("id"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		writeJSON(w, v)
	})
	mux.HandleFunc("POST /api/jobs/{id}/reach/find", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Site string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		id := r.PathValue("id")
		writeJSON(w, map[string]string{"task": s.start("reach", func(ctx context.Context, t *task) (any, error) {
			return s.App.FindPeople(ctx, id, in.Site, t.say)
		})})
	})
	mux.HandleFunc("POST /api/jobs/{id}/reach/person", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, Role, Email, Link, About string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		v, err := s.App.AddPerson(r.PathValue("id"), reach.Person{Name: in.Name, Role: in.Role, Email: in.Email, About: in.About}, in.Link)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, v)
	})
	mux.HandleFunc("POST /api/jobs/{id}/reach/contact", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Person, Text string } // Text: what the user copied from the person's profile
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		id := r.PathValue("id")
		writeJSON(w, map[string]string{"task": s.start("reach", func(ctx context.Context, t *task) (any, error) {
			if in.Text != "" {
				return s.App.PasteContact(ctx, id, in.Person, in.Text)
			}
			return s.App.LookContact(ctx, id, in.Person)
		})})
	})
	mux.HandleFunc("POST /api/jobs/{id}/reach/draft", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Person, Kind, Note string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if _, err := s.App.Engine(); err != nil {
			fail(w, 409, err)
			return
		}
		id := r.PathValue("id")
		writeJSON(w, map[string]string{"task": s.start("reach", func(ctx context.Context, t *task) (any, error) {
			return s.App.DraftReach(ctx, id, in.Person, in.Kind, in.Note, t.say)
		})})
	})
	mux.HandleFunc("POST /api/jobs/{id}/reach/edit", func(w http.ResponseWriter, r *http.Request) {
		var in app.ReachEdit
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		d, err := s.App.EditReach(r.Context(), r.PathValue("id"), in)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, d)
	})
}

func (t *task) say(p string) { t.set(func(t *task) { t.Progress = p }) }
