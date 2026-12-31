package server

import (
	"net/http"

	"github.com/Rajarshi44/touchgrass/internal/cv"
)

// lookRoutes serve the CV page's choice of theme.
func (s *Server) lookRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/cv/look", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"look": s.App.Settings().CV, "themes": cv.Themes})
	})
	// The user's CV set in a look that is not saved yet, as the page the PDF is printed from.
	mux.HandleFunc("POST /api/cv/look/preview", func(w http.ResponseWriter, r *http.Request) {
		var in cv.Look
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := in.Check(); err != nil {
			fail(w, 400, err)
			return
		}
		md, _ := s.App.CV() // the template shows a theme too
		html, err := cv.HTML(md, "CV", s.App.Settings().AI.Language, in)
		if err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, map[string]string{"html": html})
	})
	mux.HandleFunc("POST /api/cv/look", func(w http.ResponseWriter, r *http.Request) {
		st := s.App.Settings()
		if err := readJSON(r, &st.CV); err != nil {
			fail(w, 400, err)
			return
		}
		if err := st.CV.Check(); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.SaveSettings(st); err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, map[string]any{"look": st.CV})
	})
}
