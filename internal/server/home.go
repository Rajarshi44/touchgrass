package server

import (
	"context"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/app"
)

// homeRoutes serve the first page, the job list and the internship programmes.
func (s *Server) homeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/home", func(w http.ResponseWriter, r *http.Request) {
		var skip []string
		if v := r.URL.Query().Get("skip"); v != "" {
			skip = strings.Split(v, ",")
		}
		h, err := s.App.Home(skip)
		if err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, map[string]any{"home": h, "demo": s.App.IsDemo()})
	})
	// A calendar app on this computer can also subscribe to this address.
	mux.HandleFunc("GET /calendar.ics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="job-search.ics"`)
		io.WriteString(w, app.ICS(s.App.Calendar(), s.App.Now()))
	})
	mux.HandleFunc("POST /api/jobs/{id}/interview", func(w http.ResponseWriter, r *http.Request) {
		var in app.Interview
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		j, err := s.App.SetInterview(r.PathValue("id"), in)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"job": lightJob(j)})
	})
	mux.HandleFunc("GET /api/needs", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]any{"needs": s.App.Needs()}) })
	mux.HandleFunc("GET /api/search", func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		q := app.JobQuery{Text: v.Get("q"), All: v.Get("all") != "", Level: v.Get("level"), Country: strings.ToLower(v.Get("country")),
			Visa: v.Get("visa") == "1", Deadline: v.Get("deadline") == "1", Sort: v.Get("sort")}
		if st := v.Get("status"); st != "" {
			q.Statuses = strings.Split(st, ",")
		}
		q.Days, _ = strconv.Atoi(v.Get("days"))
		q.Offset, _ = strconv.Atoi(v.Get("offset"))
		q.Limit, _ = strconv.Atoi(v.Get("limit"))
		q.Limit = min(q.Limit, 200)
		page, err := s.App.Jobs(q)
		if err != nil {
			fail(w, 500, err)
			return
		}
		counts, _ := s.App.DB.Counts()
		writeJSON(w, map[string]any{"page": page, "counts": counts})
	})
	mux.HandleFunc("POST /api/jobs/{id}/pass", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string
			Undo   bool
		}
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		act := func() (any, error) { return s.App.Pass(r.PathValue("id"), in.Reason) }
		if in.Undo {
			act = func() (any, error) { return s.App.UndoPass(r.PathValue("id")) }
		}
		before := s.App.Taste().Words
		if _, err := act(); err != nil {
			fail(w, 400, err)
			return
		}
		lowered := []string{} // the words of the title that count against others from now on
		for w, n := range s.App.Taste().Words {
			if n > before[w] {
				lowered = append(lowered, "“"+w+"”")
			}
		}
		sort.Strings(lowered)
		writeJSON(w, map[string]any{"ok": true, "lowered": lowered})
	})
	mux.HandleFunc("GET /api/taste", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.App.Taste()) })
	mux.HandleFunc("POST /api/taste/never", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Companies []string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.NeverShow(in.Companies); err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, s.App.Taste())
	})
	mux.HandleFunc("POST /api/taste/forget", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Kind, Key string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.Unteach(in.Kind, in.Key); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, s.App.Taste())
	})
	mux.HandleFunc("GET /api/programmes", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"programmes": s.App.Programmes()})
	})
	mux.HandleFunc("POST /api/programmes", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ URL, Do string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		var err error
		out := map[string]any{"ok": true}
		switch in.Do {
		case "track":
			j, terr := s.App.TrackProgramme(in.URL)
			out["job"], err = lightJob(j), terr
		case "pass", "unpass":
			err = s.App.PassProgramme(in.URL, in.Do == "pass")
		case "looked":
			err = s.App.LookedAtProgramme(in.URL)
		default:
			fail(w, 400, errUnknown("action", in.Do))
			return
		}
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("POST /api/programmes/check", func(w http.ResponseWriter, r *http.Request) {
		id := s.start("programmes", func(ctx context.Context, t *task) (any, error) {
			t.set(func(t *task) { t.Progress = "Reading the programmes' own pages" })
			read, changed, failed := s.App.WatchProgrammes(ctx)
			return map[string]int{"read": read, "changed": changed, "failed": failed}, nil
		})
		writeJSON(w, map[string]string{"task": id})
	})
	mux.HandleFunc("GET /api/growth", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.App.Growth()) })
	// The dashboard asks this when it opens: scan if the last one is old, or join a running one.
	mux.HandleFunc("POST /api/scan/auto", func(w http.ResponseWriter, r *http.Request) {
		if id := s.scanTask(); id != "" {
			writeJSON(w, map[string]string{"task": id})
			return
		}
		if !s.scanDue() {
			writeJSON(w, map[string]string{"task": ""})
			return
		}
		s.scanNow(w, r)
	})
}

type errUnknownValue struct{ what, got string }

func (e errUnknownValue) Error() string { return "unknown " + e.what + " " + strconv.Quote(e.got) }
func errUnknown(what, got string) error { return errUnknownValue{what, got} }

// scanTask is the running scan's task id, or "".
func (s *Server) scanTask() string {
	id := ""
	s.tasks.Range(func(k, v any) bool {
		if t := v.(*task).snapshot(); t.Kind == "scan" && t.State == "running" {
			id = t.ID
			return false
		}
		return true
	})
	return id
}
