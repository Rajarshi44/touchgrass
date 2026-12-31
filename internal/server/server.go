// Package server is the local dashboard: a JSON API plus an embedded single-page UI.
// It listens on 127.0.0.1 only and refuses requests from other websites.
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/evaluate"
	"github.com/Rajarshi44/touchgrass/internal/importcv"
	"github.com/Rajarshi44/touchgrass/internal/llm"
	"github.com/Rajarshi44/touchgrass/internal/scan"
	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/write"
)

//go:embed ui
var uiFS embed.FS

// Server is the dashboard.
type Server struct {
	App    *app.App
	Addr   string
	tasks  sync.Map // id → *task
	scanMu sync.Mutex
}

type task struct {
	mu       sync.Mutex
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	State    string    `json:"state"` // running, done, error
	Progress string    `json:"progress"`
	Result   any       `json:"result,omitempty"`
	Error    string    `json:"error,omitempty"`
	Started  time.Time `json:"started"`
}

func (t *task) set(f func(*task)) { t.mu.Lock(); f(t); t.mu.Unlock() }

func (t *task) snapshot() task {
	t.mu.Lock()
	defer t.mu.Unlock()
	return task{ID: t.ID, Kind: t.Kind, State: t.State, Progress: t.Progress, Result: t.Result, Error: t.Error, Started: t.Started}
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// start runs fn in the background and returns its task id.
func (s *Server) start(kind string, fn func(ctx context.Context, t *task) (any, error)) string {
	t := &task{ID: newID(), Kind: kind, State: "running", Started: time.Now()}
	s.tasks.Store(t.ID, t)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		res, err := fn(ctx, t)
		t.set(func(t *task) {
			if err != nil {
				t.State, t.Error = "error", plain(err)
			} else {
				t.State, t.Result = "done", res
			}
		})
	}()
	return t.ID
}

// Listen binds to 127.0.0.1 on the preferred port, or the next free one.
func Listen(port int) (net.Listener, error) {
	host := "127.0.0.1"
	if os.Getenv("TOUCHGRASS_IN_CONTAINER") == "1" { // the Dockerfile sets it: there, the published port decides who can connect
		host = ""
	}
	var last error
	for p := port; p < port+20; p++ {
		l, err := net.Listen("tcp", host+":"+strconv.Itoa(p))
		if err == nil {
			return l, nil
		}
		last = err
	}
	return nil, last
}

// Handler builds the HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(uiFS, "ui")
	static := http.FileServer(http.FS(sub))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/files/") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/" && r.URL.Path != "/setup/" && !strings.Contains(r.URL.Path, ".") {
			r.URL.Path = "/" // client-side routes
		}
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	})

	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("POST /api/ping", func(w http.ResponseWriter, r *http.Request) { s.App.Touch(); writeJSON(w, map[string]bool{"ok": true}) })
	mux.HandleFunc("GET /api/today", s.today)
	mux.HandleFunc("GET /api/jobs", s.listJobs)
	mux.HandleFunc("GET /api/jobs/{id}", s.getJob)
	mux.HandleFunc("POST /api/jobs/{id}/status", s.setStatus)
	mux.HandleFunc("POST /api/jobs/{id}/evaluate", s.evaluateJob)
	mux.HandleFunc("POST /api/jobs/{id}/write", s.writeDoc)
	mux.HandleFunc("POST /api/jobs/{id}/check", s.checkJob)
	mux.HandleFunc("POST /api/jobs/{id}/text", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		j, err := s.App.SetText(r.PathValue("id"), in.Text)
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"job": lightJob(j)})
	})
	s.reachRoutes(mux)
	s.companyRoutes(mux)
	s.draftRoutes(mux)
	s.practiceRoutes(mux)
	s.lookRoutes(mux)
	mux.HandleFunc("POST /api/jobs/{id}/followed-up", s.followedUp)
	mux.HandleFunc("POST /api/jobs/{id}/delete", s.deleteJob)
	mux.HandleFunc("POST /api/jobs", s.addJob)
	mux.HandleFunc("POST /api/scan", s.scanNow)
	mux.HandleFunc("GET /api/tasks/{id}", s.getTask)
	mux.HandleFunc("GET /api/index", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.App.IndexStatus()) })
	mux.HandleFunc("POST /api/index/build", func(w http.ResponseWriter, r *http.Request) {
		id := s.start("index", func(ctx context.Context, t *task) (any, error) {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Minute) // thousands of boards outlast the usual limit
			defer cancel()
			jobs, boards, err := s.App.BuildLocalIndex(ctx, func(done, total int) {
				t.set(func(t *task) { t.Progress = fmt.Sprintf("Read %d of %d company boards", done, total) })
			})
			return map[string]int{"jobs": jobs, "boards": boards}, err
		})
		writeJSON(w, map[string]string{"task": id})
	})
	mux.HandleFunc("GET /api/companies", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"companies": s.App.Companies(), "ats": ats.Names(), "sources": s.App.SourceList()})
	})
	mux.HandleFunc("POST /api/sources", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Sources []string `json:"sources"`
		}
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.SetSources(in.Sources); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"sources": s.App.SourceList()})
	})
	mux.HandleFunc("POST /api/companies", s.addCompany)
	mux.HandleFunc("POST /api/companies/remove", s.removeCompany)
	mux.HandleFunc("GET /api/insights", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.App.Insights()) })
	mux.HandleFunc("GET /api/compare", s.compare)
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("POST /api/settings", s.saveSettings)
	mux.HandleFunc("POST /api/keys", s.saveKey)
	mux.HandleFunc("GET /api/cv", s.getCV)
	mux.HandleFunc("POST /api/cv", s.saveCV)
	mux.HandleFunc("POST /api/cv/pdf", s.cvPDF)
	mux.HandleFunc("POST /api/cv/import", s.importCV)
	s.replyRoutes(mux)
	mux.HandleFunc("POST /api/extension/token", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ New bool }
		readJSON(r, &in)
		tok, err := s.App.ExtensionToken(in.New)
		if err != nil {
			fail(w, 500, err)
			return
		}
		writeJSON(w, map[string]string{"token": tok, "dashboard": "http://" + r.Host + "/"})
	})
	mux.HandleFunc("GET /api/visa", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{"sources": s.App.VisaSources()}
		if c := r.URL.Query().Get("company"); c != "" {
			out["matches"] = s.App.Visa(c)
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("POST /api/visa/download", func(w http.ResponseWriter, r *http.Request) {
		tid := s.start("visa", func(ctx context.Context, t *task) (any, error) {
			t.set(func(t *task) { t.Progress = "Downloading the US H-1B employer data and the UK sponsor register…" })
			src, err := s.App.DownloadVisaData(ctx, nil)
			return map[string]any{"sources": src}, err
		})
		writeJSON(w, map[string]string{"task": tid})
	})
	mux.HandleFunc("GET /api/backup", func(w http.ResponseWriter, r *http.Request) {
		keys := r.URL.Query().Get("keys") == "1"
		name := "touchgrass-backup-" + s.App.Now().Format("2006-01-02") + ".zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		if _, err := s.App.Backup("", w, keys); err != nil {
			// Headers are gone by now; an aborted download is the signal.
			panic(http.ErrAbortHandler)
		}
	})
	mux.HandleFunc("POST /api/mail/dismiss", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Key string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.DismissMail(in.Key); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/connections", s.importConnections)
	mux.HandleFunc("POST /api/import/tracker", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
		if err != nil {
			fail(w, 400, err)
			return
		}
		res, err := s.App.ImportTracker(string(b))
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("GET /api/export/list", s.exportList)
	mux.HandleFunc("POST /api/notify/test", s.notifyTest)
	mux.HandleFunc("GET /files/{path...}", s.file)
	s.extRoutes(mux)
	s.applyRoutes(mux)
	s.trustRoutes(mux)
	s.homeRoutes(mux)
	return s.guard(mux)
}

// guard blocks DNS-rebinding (bad Host) and cross-site requests (no custom header on writes).
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "127.0.0.1" && host != "localhost" && host != "[::1]" && host != "::1" {
			http.Error(w, "touchgrass only answers on localhost", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, extPrefix) {
			// The browser extension: its own origin rules, and a pairing token instead of X-Touchgrass.
			if s.extGuard(w, r) {
				next.ServeHTTP(w, r)
			}
			return
		}
		if o := r.Header.Get("Origin"); o != "" && !strings.HasPrefix(o, "http://127.0.0.1:") && !strings.HasPrefix(o, "http://localhost:") {
			http.Error(w, "cross-site request refused", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Touchgrass") != "1" {
			http.Error(w, "missing X-Touchgrass header", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.App.Refresh()
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	enc.Encode(v)
}

func fail(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": plain(err)})
}

func readJSON(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	return json.Unmarshal(body, v)
}

var md = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Linkify)) // raw HTML stays escaped

func mdHTML(s string) string {
	var b bytes.Buffer
	if err := md.Convert([]byte(s), &b); err != nil {
		return ""
	}
	return b.String()
}

var stars = regexp.MustCompile(`\*{1,2}([^*\s](?:[^*]{0,120}[^*\s])?)\*{1,2}(?: ([,.;:)]))?`)

// starred shows a posting's *words like this* as emphasis.
func starred(s string) string {
	return stars.ReplaceAllString(html.EscapeString(s), "<em>$1</em>$2")
}

// textHTML lays out a posting's plain text: paragraphs, and lists where lines start with a bullet.
func textHTML(s string) string {
	var b strings.Builder
	inList := false
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && strings.Trim(l, "-=_*~ ") == "" {
			continue // a drawn line
		}
		item := strings.TrimLeft(l, "•·-*–▪◦● ")
		isItem := item != l && item != ""
		if isItem != inList && l != "" {
			b.WriteString(map[bool]string{true: "<ul>", false: "</ul>"}[isItem])
			inList = isItem
		}
		switch {
		case isItem:
			b.WriteString("<li>" + starred(item) + "</li>")
		case l != "" && len(l) < 70 && !strings.HasSuffix(l, ".") && !strings.HasSuffix(l, ","):
			b.WriteString("<h3>" + starred(l) + "</h3>")
		case l != "":
			b.WriteString("<p>" + starred(l) + "</p>")
		}
	}
	if inList {
		b.WriteString("</ul>")
	}
	return b.String()
}

// ---------- handlers ----------

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	e, err := s.App.Engine()
	engine := map[string]any{"ready": err == nil, "label": e.Label(), "why": e.Why, "offer": e.OfferLabel(), "offer_provider": e.OfferProvider()}
	if err != nil {
		engine["problem"] = err.Error()
	}
	counts, _ := s.App.DB.Counts()
	st := s.App.Settings()
	writeJSON(w, map[string]any{"version": app.Version, "workspace": s.App.WS.Root, "engine": engine, "counts": counts,
		"name": st.Candidate.Name, "statuses": store.Statuses, "kinds": write.Kinds, "demo": s.App.IsDemo()})
}

func (s *Server) today(w http.ResponseWriter, r *http.Request) {
	wb, _ := s.App.Wellbeing()
	writeJSON(w, map[string]any{"wellbeing": wb, "actions": s.App.NextActions(12), "doctor": s.App.Doctor()})
}

func lightJob(j store.Job) store.Job {
	j.Description, j.Report, j.EvalJSON = "", "", ""
	return j
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.Filter{Query: q.Get("q"), Order: q.Get("order"), OpenOnly: q.Get("open") == "1"}
	if st := q.Get("status"); st != "" {
		f.Statuses = strings.Split(st, ",")
	}
	if m, err := strconv.ParseFloat(q.Get("min_score"), 64); err == nil {
		f.MinScore = m
	}
	f.Limit, _ = strconv.Atoi(q.Get("limit"))
	if f.Limit <= 0 || f.Limit > 2000 {
		f.Limit = 500
	}
	jobs, err := s.App.DB.List(f)
	if err != nil {
		fail(w, 500, err)
		return
	}
	out := make([]store.Job, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, lightJob(j))
	}
	writeJSON(w, map[string]any{"jobs": out})
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	j, err := s.App.DB.Get(r.PathValue("id"))
	if err != nil {
		fail(w, 404, err)
		return
	}
	ev, _ := s.App.DB.Events(j.ID, time.Time{})
	var eval *evaluate.Result
	if j.EvalJSON != "" {
		var e evaluate.Result
		if json.Unmarshal([]byte(j.EvalJSON), &e) == nil {
			eval = &e
		}
	}
	type docOut struct {
		app.Doc
		HTML string `json:"html"`
		PDF  string `json:"pdf_url,omitempty"`
		Page string `json:"html_url,omitempty"`
	}
	var docs []docOut
	for _, d := range s.App.Docs(j.ID) {
		docs = append(docs, docOut{Doc: d, HTML: mdHTML(d.Markdown), PDF: s.fileURL(d.PDFPath), Page: s.fileURL(d.HTMLPath)})
	}
	report := j.Report
	if i := strings.Index(report, "\n---\n\n## Posting as evaluated"); i > 0 {
		report = report[:i]
	}
	writeJSON(w, map[string]any{
		"job": j, "via": app.Via(j.Source), "report_html": mdHTML(report), "eval": eval, "history": ev, "docs": docs,
		"visa": s.App.Visa(j.Company), "visa_data": len(s.App.VisaSources()) > 0,
		"contacts": s.App.Referrals(j.Company), "dimensions": evaluate.Dimensions,
		"eligibility": s.App.Eligibility(j), "cost": s.App.JobCost(j.ID),
		"description_html": textHTML(j.Description), "rank": s.App.Rank(lightJob(j)), "twins": s.App.Twins(j), "interview": s.App.Interview(j.ID),
	})
}

func (s *Server) fileURL(p string) string {
	if p == "" {
		return ""
	}
	rel, err := filepath.Rel(s.App.WS.Root, p)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	return "/files/" + filepath.ToSlash(rel)
}

func (s *Server) setStatus(w http.ResponseWriter, r *http.Request) {
	var in struct{ Status, Note string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	j, nudge, err := s.App.SetStatus(r.PathValue("id"), in.Status, in.Note)
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]any{"job": lightJob(j), "nudge": nudge})
}

func (s *Server) evaluateJob(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Notes string
		Force bool
	}
	readJSON(r, &in)
	id := r.PathValue("id")
	if _, err := s.App.Engine(); err != nil {
		fail(w, 409, err)
		return
	}
	tid := s.start("evaluate", func(ctx context.Context, t *task) (any, error) {
		t.set(func(t *task) { t.Progress = "Reading the posting and your CV…" })
		eval := s.App.Evaluate
		if in.Force {
			eval = s.App.EvaluateForce
		}
		j, sc, err := eval(ctx, id, in.Notes)
		if err != nil {
			return nil, err
		}
		return map[string]any{"job": lightJob(j), "score": sc}, nil
	})
	writeJSON(w, map[string]string{"task": tid})
}

func (s *Server) writeDoc(w http.ResponseWriter, r *http.Request) {
	var in struct{ Kind, Notes string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	if _, err := s.App.Engine(); err != nil {
		fail(w, 409, err)
		return
	}
	id := r.PathValue("id")
	tid := s.start("write", func(ctx context.Context, t *task) (any, error) {
		t.set(func(t *task) { t.Progress = "Writing…" })
		d, err := s.App.Write(ctx, id, in.Kind, in.Notes)
		if err != nil {
			return nil, err
		}
		return map[string]any{"doc": d, "pdf_url": s.fileURL(d.PDFPath)}, nil
	})
	writeJSON(w, map[string]string{"task": tid})
}

func (s *Server) checkJob(w http.ResponseWriter, r *http.Request) {
	j, res, err := s.App.Check(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]any{"job": lightJob(j), "result": res})
}

func (s *Server) followedUp(w http.ResponseWriter, r *http.Request) {
	if err := s.App.MarkFollowedUp(r.PathValue("id")); err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) deleteJob(w http.ResponseWriter, r *http.Request) {
	if err := s.App.DB.Delete(r.PathValue("id")); err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) addJob(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL, Text, Company, Title, Location string
		Evaluate                            bool
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	tid := s.start("add", func(ctx context.Context, t *task) (any, error) {
		t.set(func(t *task) { t.Progress = "Reading the job…" })
		var j store.Job
		var err error
		if strings.TrimSpace(in.Text) != "" {
			j, _, err = s.App.AddText(in.Company, in.Title, in.Location, in.URL, in.Text)
		} else {
			j, _, err = s.App.AddURL(ctx, in.URL)
		}
		if err != nil {
			return nil, err
		}
		out := map[string]any{"job": lightJob(j)}
		if in.Evaluate {
			if _, eerr := s.App.Engine(); eerr == nil {
				t.set(func(t *task) { t.Progress = "Scoring it against your CV…" })
				j2, sc, err := s.App.Evaluate(ctx, j.ID, "")
				if err != nil {
					out["evaluate_error"] = err.Error()
				} else {
					out["job"], out["score"] = lightJob(j2), sc
				}
			}
		}
		return out, nil
	})
	writeJSON(w, map[string]string{"task": tid})
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}

func (s *Server) scanNow(w http.ResponseWriter, r *http.Request) {
	tid, err := s.startScan()
	if err != nil {
		fail(w, 409, err)
		return
	}
	writeJSON(w, map[string]string{"task": tid})
}

// Background keeps the promises made in the settings while touchgrass is open, with or
// without a page in front of the user: scan again when it is time, and read the mail.
func (s *Server) Background(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
		if s.scanDue() {
			s.startScan()
		} else if s.mailDue() {
			s.checkMail()
		}
	}
}

func (s *Server) scanDue() bool {
	every, last := s.App.Settings().Search.AutoScanHours, s.App.DB.LastScan()
	return every >= 0 && !s.App.IsDemo() && !last.IsZero() && time.Since(last) >= time.Duration(every)*time.Hour // the very first scan is the user's to start
}

func (s *Server) mailDue() bool {
	last, _ := time.Parse(time.RFC3339, s.App.DB.KV("mail:last"))
	_, err := s.App.MailConfig()
	return err == nil && !s.App.IsDemo() && s.App.Settings().Search.AutoScanHours >= 0 && time.Since(last) >= mailEvery && s.scanTask() == "" // a scan reads the mail itself
}

func (s *Server) startScan() (string, error) {
	if !s.scanMu.TryLock() {
		return "", errors.New("a scan is already running")
	}
	return s.start("scan", func(ctx context.Context, t *task) (any, error) {
		defer s.scanMu.Unlock()
		res, err := s.App.Scan(ctx, scan.Options{Progress: func(done, total int, company string) {
			t.set(func(t *task) {
				if t.Progress = "Reading " + company; total > 0 {
					t.Progress = fmt.Sprintf("Read %d of %d sources (%s)", done, total, company)
				}
			})
		}})
		if err != nil && s.App.Settings().Apply.Mode != "auto" { // jobs found earlier can still be applied to
			return nil, err
		}
		if !s.App.IsDemo() && err == nil {
			go s.App.ReadMore(context.Background()) // the scan is done for the user; the rest of the list fills in behind it
		}
		for i := range res.NewJobs {
			res.NewJobs[i] = lightJob(res.NewJobs[i])
		}
		out := map[string]any{"result": res, "top_drops": res.TopDrops(6)}
		if s.App.Settings().Apply.Mode == "auto" {
			applyMu.Lock()
			ar, aerr := s.App.AutoApply(ctx, func(p string) { t.set(func(t *task) { t.Progress = "Auto-apply: " + p }) })
			applyMu.Unlock()
			if aerr == nil {
				out["auto_apply"] = s.batchJSON(ar)
			} else {
				out["auto_apply_error"] = aerr.Error()
			}
		}
		if err != nil {
			out["scan_error"] = err.Error()
		}
		return out, nil
	}), nil
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	v, ok := s.tasks.Load(r.PathValue("id"))
	if !ok {
		fail(w, 404, errors.New("no such task"))
		return
	}
	writeJSON(w, v.(*task).snapshot())
}

func (s *Server) addCompany(w http.ResponseWriter, r *http.Request) {
	var in struct{ URL, Name string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	c, n, sample, err := s.App.AddCompany(r.Context(), in.URL, in.Name)
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]any{"company": c, "open_postings": n, "sample": sample})
}

func (s *Server) removeCompany(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	if err := s.App.RemoveCompany(in.Name); err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	ids := strings.Split(r.URL.Query().Get("ids"), ",")
	c, err := s.App.Compare(ids)
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, c)
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	e, eerr := s.App.Engine()
	engine := map[string]any{"ready": eerr == nil, "label": e.Label(), "why": e.Why, "offer": e.OfferLabel(), "offer_provider": e.OfferProvider()}
	if eerr != nil {
		engine["problem"] = eerr.Error()
	}
	notify := map[string]bool{}
	for _, k := range []string{"NTFY_URL", "DISCORD_WEBHOOK_URL", "SLACK_WEBHOOK_URL", "TELEGRAM_BOT_TOKEN",
		"TOUCHGRASS_IMAP_USER", "TOUCHGRASS_IMAP_PASSWORD", "TOUCHGRASS_IMAP_HOST", "ADZUNA_APP_ID", "ADZUNA_APP_KEY",
		"JSEARCH_API_KEY", "RAPIDAPI_KEY", "SERPAPI_API_KEY", "JOOBLE_API_KEY", "JOOBLE_COUNTRY", "REED_API_KEY", "SEARXNG_URL", "HUNTER_API_KEY", "EXA_API_KEY"} {
		notify[k] = s.App.Key(k) != ""
	}
	writeJSON(w, map[string]any{"settings": s.App.Settings(), "providers": s.App.ProviderStatus(), "engine": engine,
		"doctor": s.App.Doctor(), "notify": notify, "keys_file": s.App.WS.Keys()})
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	// The page sends the settings as it got them and as the user left them. Only what the user
	// changed is saved, so that a change made elsewhere meanwhile survives.
	var in struct{ Base, Settings map[string]any }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	var now map[string]any
	b, _ := json.Marshal(s.App.Settings())
	json.Unmarshal(b, &now)
	applyChanges(now, in.Base, in.Settings)
	var st config.Settings
	b, _ = json.Marshal(now)
	if err := json.Unmarshal(b, &st); err != nil {
		fail(w, 400, err)
		return
	}
	if err := st.Check(); err != nil {
		fail(w, 400, err)
		return
	}
	if err := s.App.SaveSettings(st); err != nil {
		fail(w, 400, err)
		return
	}
	s.getSettings(w, r)
}

// applyChanges sets in now what differs between base and mine.
func applyChanges(now, base, mine map[string]any) {
	for k, v := range mine {
		from, a := base[k].(map[string]any)
		to, b := v.(map[string]any)
		at, c := now[k].(map[string]any)
		if a && b && c {
			applyChanges(at, from, to)
		} else if old, had := base[k]; !had || !reflect.DeepEqual(old, v) {
			now[k] = v
		}
	}
	for k := range base {
		if _, still := mine[k]; !still {
			delete(now, k)
		}
	}
}

// allowedKeys are the only names the dashboard may write into ai-keys.env.
var allowedKeys = map[string]bool{"AI_PROVIDER": true, "AI_MODEL": true, "AI_BASE_URL": true, "AI_API_KEY": true, "AI_TOOL": true,
	"NTFY_URL": true, "DISCORD_WEBHOOK_URL": true, "SLACK_WEBHOOK_URL": true, "TELEGRAM_BOT_TOKEN": true, "TELEGRAM_CHAT_ID": true, "OLLAMA_HOST": true,
	"ADZUNA_APP_ID": true, "ADZUNA_APP_KEY": true, "JSEARCH_API_KEY": true, "RAPIDAPI_KEY": true, "SERPAPI_API_KEY": true,
	"JOOBLE_API_KEY": true, "JOOBLE_COUNTRY": true, "REED_API_KEY": true, "SEARXNG_URL": true, "HUNTER_API_KEY": true, "EXA_API_KEY": true,
	"TOUCHGRASS_IMAP_USER": true, "TOUCHGRASS_IMAP_PASSWORD": true, "TOUCHGRASS_IMAP_HOST": true, "TOUCHGRASS_IMAP_PORT": true, "TOUCHGRASS_MS_CLIENT_ID": true}

func init() {
	for _, p := range llm.Providers {
		if p.KeyEnv != "" {
			allowedKeys[p.KeyEnv] = true
		}
	}
}

func (s *Server) saveKey(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Value string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	if !allowedKeys[in.Name] {
		fail(w, 400, fmt.Errorf("%s is not a touchgrass setting", in.Name))
		return
	}
	if strings.ContainsAny(in.Value, "\r\n") {
		fail(w, 400, errors.New("a key cannot contain line breaks"))
		return
	}
	if err := SetKey(s.App.WS.Keys(), in.Name, strings.TrimSpace(in.Value)); err != nil {
		fail(w, 500, err)
		return
	}
	s.App.Reload()
	if in.Value != "" {
		s.App.EnableKeyedSources(in.Name)
	}
	s.getSettings(w, r)
}

// SetKey writes NAME=value into a keys file, replacing an existing line.
func SetKey(path, name, value string) error { return app.WriteKey(path, name, value) }

func changedSince(path string, t time.Time) bool {
	st, err := os.Stat(path)
	return err == nil && st.ModTime().After(t)
}

func (s *Server) getCV(w http.ResponseWriter, r *http.Request) {
	b, _ := os.ReadFile(s.App.WS.CV())
	pdf := filepath.Join(s.App.WS.Output(), "cv.pdf")
	out := map[string]any{"markdown": string(b), "html": mdHTML(string(b))}
	if st, err := os.Stat(pdf); err == nil && !changedSince(s.App.WS.CV(), st.ModTime()) {
		out["pdf_url"] = s.fileURL(pdf)
	}
	writeJSON(w, out)
}

func (s *Server) saveCV(w http.ResponseWriter, r *http.Request) {
	var in struct{ Markdown string }
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, err)
		return
	}
	if err := s.App.SaveCV(in.Markdown, true); err != nil { // the user is editing it here: replace, keep a .bak
		fail(w, 400, err)
		return
	}
	s.getCV(w, r)
}

func (s *Server) cvPDF(w http.ResponseWriter, r *http.Request) {
	d, err := s.App.RenderBaseCV(r.Context())
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]any{"pdf_url": s.fileURL(d.PDFPath), "html_url": s.fileURL(d.HTMLPath), "warning": d.Warning})
}

// importCV converts an uploaded CV file to Markdown for the user to check; it saves nothing.
func (s *Server) importCV(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(io.LimitReader(r.Body, importcv.MaxSize+1))
	if err != nil {
		fail(w, 400, err)
		return
	}
	res, err := s.App.ImportCV(r.URL.Query().Get("name"), data)
	if err != nil {
		fail(w, 400, err)
		return
	}
	writeJSON(w, map[string]any{"markdown": res.Markdown, "format": res.Format, "pages": res.Pages,
		"warnings": res.Warnings, "html": mdHTML(res.Markdown), "has_cv": s.App.HasCV()})
}

func (s *Server) importConnections(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
	if err != nil {
		fail(w, 400, err)
		return
	}
	tmp, err := os.CreateTemp("", "connections-*.csv")
	if err != nil {
		fail(w, 500, err)
		return
	}
	tmp.Write(body)
	tmp.Close()
	defer os.Remove(tmp.Name())
	n, err := s.App.ImportConnections(tmp.Name())
	if err != nil {
		fail(w, 400, err)
		return
	}
	m := s.App.ReferralMap()
	writeJSON(w, map[string]any{"contacts": n, "companies_with_contacts": len(m), "map": m})
}

func (s *Server) exportList(w http.ResponseWriter, r *http.Request) {
	levels := strings.Split(r.URL.Query().Get("levels"), ",")
	if r.URL.Query().Get("levels") == "" {
		levels = []string{"intern", "entry"}
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="jobs.md"`)
	io.WriteString(w, s.App.ExportList(levels, r.URL.Query().Get("title")))
}

func (s *Server) notifyTest(w http.ResponseWriter, r *http.Request) {
	sent := s.App.Notify(r.Context(), "touchgrass test", "Notifications work. New matching jobs will show up here after each scan.")
	writeJSON(w, map[string]any{"sent": sent})
}

// file serves generated documents from the workspace's output/ and reports/ folders only.
func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	rel := filepath.FromSlash(r.PathValue("path"))
	full := filepath.Join(s.App.WS.Root, rel)
	ok := false
	for _, dir := range []string{s.App.WS.Output(), s.App.WS.Reports()} {
		if rr, err := filepath.Rel(dir, full); err == nil && !strings.HasPrefix(rr, "..") && !filepath.IsAbs(rr) {
			ok = true
		}
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	if strings.HasSuffix(full, ".html") {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	}
	http.ServeFile(w, r, full)
}
