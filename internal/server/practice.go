package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/cv"
)

// practiceRoutes serve interview practice, reading an offer, and the Word copy of a document.
func (s *Server) practiceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/jobs/{id}/practice", func(w http.ResponseWriter, r *http.Request) {
		j, err := s.App.DB.Get(r.PathValue("id"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		writeJSON(w, map[string]any{"practice": s.App.Practice(j.ID), "asked": s.App.Asked(j), "offer": s.App.Offer(j.ID)})
	})
	mux.HandleFunc("POST /api/jobs/{id}/practice", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Question int    `json:"question"`
			Answer   string `json:"answer"` // empty: a new round of questions
		}
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if _, err := s.App.Engine(); err != nil {
			fail(w, 409, err)
			return
		}
		id := r.PathValue("id")
		writeJSON(w, map[string]string{"task": s.start("practice", func(ctx context.Context, t *task) (any, error) {
			var p app.Practice
			var err error
			if in.Answer == "" {
				p, err = s.App.StartPractice(ctx, id)
			} else {
				p, err = s.App.AnswerPractice(ctx, id, in.Question, in.Answer)
			}
			return map[string]any{"practice": p}, err
		})})
	})
	mux.HandleFunc("POST /api/jobs/{id}/debrief", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Questions string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		n, err := s.App.Debrief(r.PathValue("id"), in.Questions)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]int{"saved": n})
	})
	mux.HandleFunc("POST /api/jobs/{id}/offer", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		id := r.PathValue("id")
		writeJSON(w, map[string]string{"task": s.start("offer", func(ctx context.Context, t *task) (any, error) {
			o, err := s.App.CheckOffer(ctx, id, in.Text)
			return map[string]any{"offer": o}, err
		})})
	})
	mux.HandleFunc("GET /api/jobs/{id}/word/{kind}", func(w http.ResponseWriter, r *http.Request) {
		for _, d := range s.App.Docs(r.PathValue("id")) {
			if d.Kind != r.PathValue("kind") {
				continue
			}
			b, err := cv.Word(d.Markdown)
			if err != nil {
				fail(w, 500, err)
				return
			}
			sendWord(w, d.Kind, b)
			return
		}
		fail(w, 404, errors.New("no such document for this job"))
	})
	mux.HandleFunc("GET /api/cv/word", func(w http.ResponseWriter, r *http.Request) {
		md, err := s.App.CV()
		if err != nil {
			fail(w, 404, err)
			return
		}
		b, err := cv.Word(md)
		if err != nil {
			fail(w, 500, err)
			return
		}
		sendWord(w, "cv", b)
	})
}

func sendWord(w http.ResponseWriter, name string, b []byte) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.docx"`)
	w.Write(b)
}
