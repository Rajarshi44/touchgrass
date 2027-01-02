// Package store is touchgrass's local database (SQLite, pure Go).
package store

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/places"
	_ "modernc.org/sqlite"
)

// Statuses a job moves through. "new" = found by a scan, not looked at yet.
const (
	StatusNew         = "new"
	StatusShortlisted = "shortlisted"
	StatusEvaluated   = "evaluated"
	StatusApplied     = "applied"
	StatusInterview   = "interview"
	StatusOffer       = "offer"
	StatusHired       = "hired"
	StatusRejected    = "rejected"
	StatusWithdrawn   = "withdrawn"
	StatusSkipped     = "skipped"
	StatusClosed      = "closed"
)

// Statuses lists every valid status, in pipeline order.
var Statuses = []string{StatusNew, StatusShortlisted, StatusEvaluated, StatusApplied, StatusInterview,
	StatusOffer, StatusHired, StatusRejected, StatusWithdrawn, StatusSkipped, StatusClosed}

// ValidStatus reports whether s is a known status.
func ValidStatus(s string) bool {
	for _, v := range Statuses {
		if v == s {
			return true
		}
	}
	return false
}

// Job is one posting and everything touchgrass knows about it.
type Job struct {
	ID            string     `json:"id"`
	Source        string     `json:"source"`
	Company       string     `json:"company"`
	Title         string     `json:"title"`
	Location      string     `json:"location"`
	Remote        bool       `json:"remote"`
	URL           string     `json:"url"`
	ApplyURL      string     `json:"apply_url,omitempty"`
	PostedAt      *time.Time `json:"posted_at,omitempty"`
	Description   string     `json:"description,omitempty"`
	Salary        string     `json:"salary,omitempty"`
	Level         string     `json:"level,omitempty"`
	YearsRequired int        `json:"years_required,omitempty"`
	FirstSeen     time.Time  `json:"first_seen"`
	LastSeen      time.Time  `json:"last_seen"`
	Open          bool       `json:"open"`
	Status        string     `json:"status"`
	Score         *float64   `json:"score,omitempty"`
	Verdict       string     `json:"verdict,omitempty"`
	Report        string     `json:"report,omitempty"`
	EvalJSON      string     `json:"-"`
	EvaluatedAt   *time.Time `json:"evaluated_at,omitempty"`
	AppliedAt     *time.Time `json:"applied_at,omitempty"`
	Notes         string     `json:"notes,omitempty"`
	Flags         string     `json:"flags,omitempty"`
	Match         *int       `json:"match,omitempty"`   // local CV fit 0-100, nil = not enough tech named
	Missing       string     `json:"missing,omitempty"` // technologies in the posting the CV does not show
}

// JobID is the stable id of a posting: a hash of its canonical URL.
func JobID(url string) string {
	u := strings.TrimRight(strings.TrimSpace(strings.ToLower(url)), "/")
	if i := strings.IndexAny(u, "?#"); i >= 0 && !keepsQuery(u[:i]) {
		u = u[:i] + jobNumber(u[:i], u[i:])
	}
	h := sha1.Sum([]byte(u))
	return hex.EncodeToString(h[:])[:12]
}

// jobParams are the names careers sites give the job's number in a link. Everything
// else after the "?" is tracking or display.
var jobParams = map[string]bool{"gh_jid": true, "ashby_jid": true, "token": true, "jid": true, "jk": true, "vjk": true, "id": true, "job": true, "jobid": true, "job_id": true,
	"jobreqid": true, "jobcode": true, "reqid": true, "req_id": true, "requisitionid": true, "opportunityid": true, "positionid": true, "postingid": true, "vacancyid": true, "vacancy": true, "offerid": true}

// jobNumber is the part of a link's query that says which job it is, or "": many
// companies serve every job from one page ("/careers/job?gh_jid=123").
func jobNumber(path, query string) string {
	query, _, _ = strings.Cut(strings.TrimPrefix(query, "?"), "#")
	var keep []string
	for _, kv := range strings.Split(query, "&") {
		k, v, _ := strings.Cut(kv, "=")
		if jobParams[k] && v != "" && !strings.Contains(path, v) { // the same number in the path already tells it apart
			keep = append(keep, kv)
		}
	}
	if len(keep) == 0 {
		return ""
	}
	sort.Strings(keep)
	return "?" + strings.Join(slices.Compact(keep), "&")
}

// keepsQuery: sites whose job id lives in the query string.
func keepsQuery(u string) bool {
	for _, h := range []string{"myworkdayjobs", "ultipro.com", "news.ycombinator.com", "indeed.com/viewjob"} {
		if strings.Contains(u, h) {
			return true
		}
	}
	return false
}

// OnePerOpening leaves out later postings of an undecided job that say the same company,
// title and place, or the same text in another place: employers post one opening several times.
func OnePerOpening(jobs []Job) []Job {
	seen := map[string]bool{}
	var out []Job
	for _, j := range jobs {
		if j.Status == StatusNew || j.Status == StatusEvaluated || j.Status == "" {
			k := OpeningKey(j.Company, j.Title) + "|"
			place, words := k+strings.ToLower(strings.TrimSpace(j.Location)), ""
			if len(j.Description) > 300 { // the same text for every city is one opening
				words = k + j.Description
			}
			if seen[place] || seen[words] {
				continue
			}
			seen[place] = true
			if words != "" {
				seen[words] = true
			}
		}
		out = append(out, j)
	}
	return out
}

var legalForm = regexp.MustCompile(`(?i)[\s,]+(?:sp\.? ?z ?o\.? ?o\.?|spółka z .*|spółka akcyjna|s\.? ?a\.?|a\.?g\.?|b\.?v\.?|n\.?v\.?|s\.?r\.?l\.?|s\.?a\.?r\.?l\.?|s\.?a\.?s\.?|plc|pvt\.?|private|limited|pty|k\.?k\.?|gmbh(?: & co\.? kg)?|se|oy|ab|a/s|group|holding|polska|poland|india|deutschland|germany|france|technology)\s*$`)

// bareName is a company's name without its legal form and country: "Upvanta sp. z o.o." and
// "Upvanta" post the same job.
func bareName(s string) string {
	for i := 0; i < 4; i++ {
		t := strings.TrimSpace(legalForm.ReplaceAllString(s, ""))
		if t == s || t == "" {
			break
		}
		s = t
	}
	return s
}

// OpeningKey is Fingerprint without the company's legal form, for showing one opening once.
func OpeningKey(company, title string) string { return Fingerprint(bareName(company), title) }

// Fingerprint identifies the same job listed on different sites.
func Fingerprint(company, title string) string {
	norm := func(s string) string {
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) { // any script: Japanese titles must not all look alike
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	c := norm(company)
	for _, suf := range []string{"inc", "llc", "ltd", "gmbh", "corp", "corporation", "technologies", "labs"} {
		c = strings.TrimSuffix(c, suf)
	}
	return c + "|" + norm(title)
}

// DB wraps the database handle.
type DB struct{ sql *sql.DB }

// Open opens (and migrates) the database at path.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(1)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	d := &DB{sql: db}
	// SQLite does not wait for another program while a new file is being set up, whatever busy_timeout
	// says. An AI tool can start touchgrass several times in the same moment.
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		err := d.migrate()
		if err == nil {
			return d, nil
		}
		if time.Now().After(end) || !strings.Contains(err.Error(), "SQLITE_BUSY") {
			db.Close()
			return nil, err
		}
	}
}

func (d *DB) Close() error { return d.sql.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS jobs (
  id TEXT PRIMARY KEY, source TEXT, company TEXT, title TEXT, location TEXT, remote INTEGER,
  url TEXT, apply_url TEXT, posted_at TEXT, description TEXT, salary TEXT, level TEXT,
  years_required INTEGER, first_seen TEXT, last_seen TEXT, open INTEGER DEFAULT 1,
  status TEXT DEFAULT 'new', score REAL, verdict TEXT, report TEXT, eval_json TEXT,
  evaluated_at TEXT, applied_at TEXT, notes TEXT, flags TEXT, match INTEGER, missing TEXT
);
CREATE INDEX IF NOT EXISTS jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS jobs_company ON jobs(company);
CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT, job_id TEXT, at TEXT, kind TEXT,
  from_status TEXT, to_status TEXT, note TEXT
);
CREATE INDEX IF NOT EXISTS events_job ON events(job_id);
CREATE TABLE IF NOT EXISTS activity (
  id INTEGER PRIMARY KEY AUTOINCREMENT, day TEXT, started TEXT, last TEXT, seconds INTEGER
);
CREATE TABLE IF NOT EXISTS llm_usage (
  id INTEGER PRIMARY KEY AUTOINCREMENT, at TEXT, provider TEXT, model TEXT, purpose TEXT,
  input_tokens INTEGER, output_tokens INTEGER
);
CREATE TABLE IF NOT EXISTS scans (
  id INTEGER PRIMARY KEY AUTOINCREMENT, at TEXT, boards INTEGER, seen INTEGER, added INTEGER,
  kept INTEGER, errors TEXT
);
CREATE TABLE IF NOT EXISTS kv (k TEXT PRIMARY KEY, v TEXT);
CREATE TABLE IF NOT EXISTS holds (name TEXT PRIMARY KEY, owner TEXT, until INTEGER);
CREATE TABLE IF NOT EXISTS applications (
  id TEXT PRIMARY KEY, job_id TEXT, state TEXT, created TEXT, updated TEXT, data TEXT
);
CREATE INDEX IF NOT EXISTS applications_job ON applications(job_id);
CREATE TABLE IF NOT EXISTS outbound (
  id INTEGER PRIMARY KEY AUTOINCREMENT, at TEXT, purpose TEXT, method TEXT, host TEXT, path TEXT,
  status INTEGER, sent INTEGER, received INTEGER, err TEXT
);
CREATE TABLE IF NOT EXISTS drafts (
  id INTEGER PRIMARY KEY AUTOINCREMENT, job_id TEXT, kind TEXT, at TEXT, how TEXT, markdown TEXT
);
CREATE INDEX IF NOT EXISTS drafts_job ON drafts(job_id, kind);
CREATE TABLE IF NOT EXISTS offers (
  company TEXT, name TEXT, factor TEXT, kind TEXT, holds INTEGER, quote TEXT, url TEXT, title TEXT, location TEXT,
  power REAL, seen TEXT, PRIMARY KEY (company, factor, kind, url)
);
`

func (d *DB) migrate() error {
	if _, err := d.sql.Exec(schema); err != nil {
		return err
	}
	// Columns added after the first release; "duplicate column" means already there.
	for _, col := range []string{"match INTEGER", "missing TEXT", "fp TEXT", "marks TEXT", "marked INTEGER"} {
		if _, err := d.sql.Exec("ALTER TABLE jobs ADD COLUMN " + col); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return err
		}
	}
	if _, err := d.sql.Exec("ALTER TABLE llm_usage ADD COLUMN job_id TEXT"); err != nil && !strings.Contains(err.Error(), "duplicate column") {
		return err
	}
	if _, err := d.sql.Exec(`CREATE INDEX IF NOT EXISTS jobs_fp ON jobs(fp)`); err != nil {
		return err
	}
	// The student lists' "Other" (not known) and "U.S. citizenship required" were once read as visa help.
	if _, err := d.sql.Exec(`DELETE FROM offers WHERE factor='visa' AND (quote='Visa sponsorship: Other' OR quote='Visa sponsorship: U.S')`); err != nil {
		return err
	}
	// Backfill fingerprints for jobs stored before they existed, or when they kept only Latin letters.
	rows, err := d.sql.Query(`SELECT id, company, title FROM jobs WHERE fp IS NULL OR fp LIKE '|%' OR fp LIKE '%|'`)
	if err != nil {
		return err
	}
	var fill [][2]string
	for rows.Next() {
		var id, c, t string
		if rows.Scan(&id, &c, &t) == nil {
			fill = append(fill, [2]string{id, Fingerprint(c, t)})
		}
	}
	rows.Close()
	for _, f := range fill {
		d.sql.Exec(`UPDATE jobs SET fp=? WHERE id=?`, f[1], f[0])
	}
	return nil
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func tsp(t *time.Time) any {
	if t == nil {
		return nil
	}
	return ts(*t)
}

func parseTS(s sql.NullString) *time.Time {
	if !s.Valid || s.String == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s.String)
	if err != nil {
		return nil
	}
	return &t
}

// UpsertResult says what an upsert did.
type UpsertResult int

const (
	Inserted UpsertResult = iota
	Updated
	Duplicate // the same job is already stored from another source
)

// DuplicateOf returns the id of an open job with the same company and title from another source.
func (d *DB) DuplicateOf(j Job) (string, bool) {
	var id string
	rows, err := d.sql.Query(`SELECT id, location FROM jobs WHERE fp=? AND source<>? AND open=1 AND id<>?`,
		Fingerprint(j.Company, j.Title), j.Source, j.ID)
	if err != nil {
		return "", false
	}
	defer rows.Close()
	here := places.Of(j.Location)
	for rows.Next() {
		var loc string
		if rows.Scan(&id, &loc) != nil {
			continue
		}
		// The same title in another country is another job, with its own visa rules and pay.
		if there := places.Of(loc); here == there || here == "" || there == "" {
			return id, true
		}
	}
	return "", false
}

// Thin reports whether a description is only the line or two a list gives, not the posting itself.
func Thin(description string) bool { return len(strings.TrimSpace(description)) < 200 }

// FillIn gives an open job that has only a title the text the same job has on another site.
// It returns the id of the job it filled in.
func (d *DB) FillIn(j Job) (string, bool) {
	if Thin(j.Description) {
		return "", false
	}
	id, ok := d.DuplicateOf(j)
	if !ok {
		return "", false
	}
	have, err := d.Get(id)
	if err != nil || !Thin(have.Description) {
		return "", false
	}
	desc := j.Description
	if known := strings.TrimSpace(have.Description); known != "" { // what the list said about season or visa stays
		desc += "\n\n" + known
	}
	_, err = d.sql.Exec(`UPDATE jobs SET description=?, salary=COALESCE(NULLIF(salary,''), ?), posted_at=COALESCE(posted_at, ?),
		years_required=MAX(COALESCE(years_required,0), ?) WHERE id=?`, desc, j.Salary, tsp(j.PostedAt), j.YearsRequired, id)
	return id, err == nil
}

// UpsertScanned stores a job found by a scan. New jobs are inserted with status "new";
// known jobs only get their posting fields and last_seen refreshed, never their status. A text
// read in full is never replaced by the line or two a list gives.
func (d *DB) UpsertScanned(j Job, now time.Time) (UpsertResult, error) {
	if j.ID == "" {
		j.ID = JobID(j.URL)
	}
	res, err := d.sql.Exec(`UPDATE jobs SET title=?, location=?, remote=?, apply_url=COALESCE(NULLIF(?,''), apply_url), posted_at=COALESCE(?, posted_at),
		years_required=CASE WHEN ? AND length(COALESCE(description,''))>=200 THEN MAX(COALESCE(years_required,0), ?) ELSE ? END,
		description=CASE WHEN ?='' OR (? AND length(COALESCE(description,''))>=200) THEN description ELSE ? END,
		salary=COALESCE(NULLIF(?,''), salary), level=?, last_seen=?, open=1 WHERE id=?`,
		j.Title, j.Location, b2i(j.Remote), j.ApplyURL, tsp(j.PostedAt), b2i(Thin(j.Description)), j.YearsRequired, j.YearsRequired,
		j.Description, b2i(Thin(j.Description)), j.Description, j.Salary, j.Level, ts(now), j.ID)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return Updated, nil
	}
	status := j.Status
	if status == "" {
		status = StatusNew
	}
	fp := Fingerprint(j.Company, j.Title)
	if other, dup := d.DuplicateOf(j); dup {
		d.sql.Exec(`UPDATE jobs SET last_seen=? WHERE id=?`, ts(now), other)
		return Duplicate, nil
	}
	_, err = d.sql.Exec(`INSERT INTO jobs (id, source, company, title, location, remote, url, apply_url, posted_at,
		description, salary, level, years_required, first_seen, last_seen, open, status, flags, fp)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,1,?,?,?)`,
		j.ID, j.Source, j.Company, j.Title, j.Location, b2i(j.Remote), j.URL, j.ApplyURL, tsp(j.PostedAt),
		j.Description, j.Salary, j.Level, j.YearsRequired, ts(now), ts(now), status, j.Flags, fp)
	return Inserted, err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

const jobCols = `id, source, company, title, location, remote, url, apply_url, posted_at, description, salary, level,
	years_required, first_seen, last_seen, open, status, score, verdict, report, eval_json, evaluated_at, applied_at, notes, TRIM(COALESCE(flags,'') || ' ' || COALESCE(marks,'')), match, missing`

func scanJob(row interface{ Scan(...any) error }) (Job, error) {
	var j Job
	var remote, open int
	var applyURL, posted, desc, salary, level, first, last, verdict, report, evalJSON, evaluated, applied, notes, flags sql.NullString
	var years, match sql.NullInt64
	var score sql.NullFloat64
	var missing sql.NullString
	if err := row.Scan(&j.ID, &j.Source, &j.Company, &j.Title, &j.Location, &remote, &j.URL, &applyURL, &posted,
		&desc, &salary, &level, &years, &first, &last, &open, &j.Status, &score, &verdict, &report, &evalJSON,
		&evaluated, &applied, &notes, &flags, &match, &missing); err != nil {
		return j, err
	}
	if match.Valid {
		m := int(match.Int64)
		j.Match = &m
	}
	j.Missing = missing.String
	j.Open = open == 1
	// The site may list a job as remote that calls itself hybrid or in person.
	j.Remote = remote == 1 && !strings.Contains(" "+flags.String+" ", " office ")
	j.ApplyURL, j.Description, j.Salary, j.Level = applyURL.String, desc.String, salary.String, level.String
	j.YearsRequired = int(years.Int64)
	j.PostedAt = parseTS(posted)
	if t := parseTS(first); t != nil {
		j.FirstSeen = *t
	}
	if t := parseTS(last); t != nil {
		j.LastSeen = *t
	}
	if score.Valid {
		v := score.Float64
		j.Score = &v
	}
	j.Verdict, j.Report, j.EvalJSON = verdict.String, report.String, evalJSON.String
	j.EvaluatedAt, j.AppliedAt = parseTS(evaluated), parseTS(applied)
	j.Notes, j.Flags = notes.String, flags.String
	return j, nil
}

// ErrNoJob means no job matched.
var ErrNoJob = errors.New("no such job")

// Get returns one job by id or id prefix (at least 4 characters).
func (d *DB) Get(id string) (Job, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if len(id) < 4 {
		return Job{}, fmt.Errorf("job id %q is too short: use at least 4 characters", id)
	}
	rows, err := d.sql.Query(`SELECT `+jobCols+` FROM jobs WHERE id >= ? AND id < ? LIMIT 2`, id, id+"\U0010FFFF") // LIKE would read the whole table
	if err != nil {
		return Job{}, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return Job{}, err
		}
		out = append(out, j)
	}
	switch len(out) {
	case 0:
		return Job{}, ErrNoJob
	case 1:
		return out[0], nil
	default:
		return Job{}, fmt.Errorf("job id %q matches more than one job: use more characters", id)
	}
}

// Filter selects jobs for List.
type Filter struct {
	Statuses []string
	Query    string // matches company, title or location
	OpenOnly bool
	MinScore float64
	Limit    int
	Order    string // "score", "recent" (default), "company"
	Light    bool   // leave out the long texts: description, report and evaluation
}

// List returns jobs matching f.
func (d *DB) List(f Filter) ([]Job, error) {
	var where []string
	var args []any
	if len(f.Statuses) > 0 {
		where = append(where, "status IN ("+strings.TrimSuffix(strings.Repeat("?,", len(f.Statuses)), ",")+")")
		for _, s := range f.Statuses {
			args = append(args, s)
		}
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		where = append(where, "(company LIKE ? OR title LIKE ? OR location LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if f.OpenOnly {
		where = append(where, "open=1")
	}
	if f.MinScore > 0 {
		where = append(where, "score >= ?")
		args = append(args, f.MinScore)
	}
	cols := jobCols
	if f.Light {
		cols = strings.NewReplacer("description", "''", "eval_json", "''", " report,", " '',").Replace(cols)
	}
	q := `SELECT ` + cols + ` FROM jobs`
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	switch f.Order {
	case "score":
		q += " ORDER BY score IS NULL, score DESC, match IS NULL, match DESC, first_seen DESC"
	case "company":
		q += " ORDER BY company, title"
	case "match":
		q += " ORDER BY score IS NULL, score DESC, match IS NULL, match DESC, first_seen DESC"
	default:
		q += " ORDER BY COALESCE(posted_at, first_seen) DESC"
	}
	if f.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", f.Limit)
	}
	rows, err := d.sql.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// SetStatus moves a job to a new status and records the change.
func (d *DB) SetStatus(id, status, note string, now time.Time) (Job, error) {
	if !ValidStatus(status) {
		return Job{}, fmt.Errorf("unknown status %q (use one of %s)", status, strings.Join(Statuses, ", "))
	}
	j, err := d.Get(id)
	if err != nil {
		return j, err
	}
	if j.Status == status && note == "" {
		return j, nil
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return j, err
	}
	defer tx.Rollback()
	set := `UPDATE jobs SET status=?`
	args := []any{status}
	if status == StatusApplied && j.AppliedAt == nil {
		set += `, applied_at=?`
		args = append(args, ts(now))
	}
	if note != "" {
		set += `, notes=TRIM(COALESCE(notes,'') || char(10) || ?)`
		args = append(args, now.Format("2006-01-02")+": "+note)
	}
	args = append(args, j.ID)
	if _, err := tx.Exec(set+` WHERE id=?`, args...); err != nil {
		return j, err
	}
	if _, err := tx.Exec(`INSERT INTO events (job_id, at, kind, from_status, to_status, note) VALUES (?,?,?,?,?,?)`,
		j.ID, ts(now), "status", j.Status, status, note); err != nil {
		return j, err
	}
	if err := tx.Commit(); err != nil {
		return j, err
	}
	return d.Get(j.ID)
}

// SaveEvaluation stores a scored evaluation and moves a new job to "evaluated"; a saved job stays saved.
func (d *DB) SaveEvaluation(id string, score float64, verdict, report, evalJSON string, now time.Time) (Job, error) {
	j, err := d.Get(id)
	if err != nil {
		return j, err
	}
	status := j.Status
	if status == StatusNew {
		status = StatusEvaluated
	}
	if _, err := d.sql.Exec(`UPDATE jobs SET score=?, verdict=?, report=?, eval_json=?, evaluated_at=?, status=? WHERE id=?`,
		score, verdict, report, evalJSON, ts(now), status, j.ID); err != nil {
		return j, err
	}
	if status != j.Status {
		d.sql.Exec(`INSERT INTO events (job_id, at, kind, from_status, to_status, note) VALUES (?,?,?,?,?,?)`,
			j.ID, ts(now), "status", j.Status, status, "evaluated")
	}
	return d.Get(j.ID)
}

// SetOpen marks a posting as still accepting applications or not.
func (d *DB) SetOpen(id string, open bool, now time.Time) error {
	_, err := d.sql.Exec(`UPDATE jobs SET open=?, last_seen=CASE WHEN ? THEN ? ELSE last_seen END WHERE id=?`,
		b2i(open), open, ts(now), id)
	return err
}

// AddFlag appends a short flag (e.g. "visa:unclear") to a job.
func (d *DB) AddFlag(id, flag string) error {
	_, err := d.sql.Exec(`UPDATE jobs SET flags=TRIM(COALESCE(flags,'') || ' ' || ?) WHERE id=? AND (flags IS NULL OR instr(flags, ?)=0)`,
		flag, id, flag)
	return err
}

// Event is one entry of a job's history.
type Event struct {
	At    time.Time `json:"at"`
	Kind  string    `json:"kind"`
	From  string    `json:"from,omitempty"`
	To    string    `json:"to,omitempty"`
	Note  string    `json:"note,omitempty"`
	JobID string    `json:"job_id"`
}

// Events returns status changes, newest first. jobID may be empty for all jobs.
func (d *DB) Events(jobID string, since time.Time) ([]Event, error) {
	q := `SELECT job_id, at, kind, COALESCE(from_status,''), COALESCE(to_status,''), COALESCE(note,'') FROM events WHERE at >= ?`
	args := []any{ts(since)}
	if jobID != "" {
		q += ` AND job_id = ?`
		args = append(args, jobID)
	}
	rows, err := d.sql.Query(q+` ORDER BY at DESC, id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var at string
		if err := rows.Scan(&e.JobID, &at, &e.Kind, &e.From, &e.To, &e.Note); err != nil {
			return nil, err
		}
		e.At, _ = time.Parse(time.RFC3339, at)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Counts returns the number of jobs per status.
func (d *DB) Counts() (map[string]int, error) {
	rows, err := d.sql.Query(`SELECT status, COUNT(*) FROM jobs GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		out[s] = n
	}
	return out, rows.Err()
}

// RecordScan logs one scan run.
func (d *DB) RecordScan(at time.Time, boards, seen, added, kept int, errs []string) error {
	_, err := d.sql.Exec(`INSERT INTO scans (at, boards, seen, added, kept, errors) VALUES (?,?,?,?,?,?)`,
		ts(at), boards, seen, added, kept, strings.Join(errs, "\n"))
	return err
}

// LastScan returns the time of the most recent scan, or zero.
func (d *DB) LastScan() time.Time {
	var at sql.NullString
	d.sql.QueryRow(`SELECT MAX(at) FROM scans`).Scan(&at)
	if t := parseTS(at); t != nil {
		return *t
	}
	return time.Time{}
}

// RecordUsage logs tokens spent on one AI call.
func (d *DB) RecordUsage(at time.Time, provider, model, purpose string, in, out int, jobID ...string) error {
	id := ""
	if len(jobID) > 0 {
		id = jobID[0]
	}
	_, err := d.sql.Exec(`INSERT INTO llm_usage (at, provider, model, purpose, input_tokens, output_tokens, job_id) VALUES (?,?,?,?,?,?,?)`,
		ts(at), provider, model, purpose, in, out, id)
	return err
}

// JobUsage is what the AI calls for one job used, per purpose.
func (d *DB) JobUsage(jobID string) ([]Usage, error) {
	rows, err := d.sql.Query(`SELECT purpose, model, COUNT(*), SUM(input_tokens), SUM(output_tokens) FROM llm_usage
		WHERE job_id=? GROUP BY purpose, model ORDER BY MIN(id)`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Usage
	for rows.Next() {
		var u Usage
		if err := rows.Scan(&u.Provider, &u.Model, &u.Calls, &u.Input, &u.Output); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// Usage is total tokens per provider and model.
type Usage struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Calls    int    `json:"calls"`
	Input    int    `json:"input_tokens"`
	Output   int    `json:"output_tokens"`
}

// UsageSince sums AI usage since a time.
func (d *DB) UsageSince(since time.Time) ([]Usage, error) {
	rows, err := d.sql.Query(`SELECT provider, model, COUNT(*), SUM(input_tokens), SUM(output_tokens) FROM llm_usage
		WHERE at >= ? GROUP BY provider, model ORDER BY 3 DESC`, ts(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Usage
	for rows.Next() {
		var u Usage
		if err := rows.Scan(&u.Provider, &u.Model, &u.Calls, &u.Input, &u.Output); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// TouchActivity records that the user is active now, extending today's session when the
// last ping was under 10 minutes ago. Returns seconds spent today.
func (d *DB) TouchActivity(now time.Time) (int, error) {
	day := now.Format("2006-01-02")
	var id int64
	var last string
	err := d.sql.QueryRow(`SELECT id, last FROM activity WHERE day=? ORDER BY id DESC LIMIT 1`, day).Scan(&id, &last)
	if err == nil {
		lt, _ := time.Parse(time.RFC3339, last)
		if gap := now.Sub(lt); gap >= 0 && gap < 10*time.Minute {
			_, err = d.sql.Exec(`UPDATE activity SET last=?, seconds=seconds+? WHERE id=?`, ts(now), int(gap.Seconds()), id)
		} else {
			_, err = d.sql.Exec(`INSERT INTO activity (day, started, last, seconds) VALUES (?,?,?,0)`, day, ts(now), ts(now))
		}
	} else if errors.Is(err, sql.ErrNoRows) {
		_, err = d.sql.Exec(`INSERT INTO activity (day, started, last, seconds) VALUES (?,?,?,0)`, day, ts(now), ts(now))
	}
	if err != nil {
		return 0, err
	}
	return d.SecondsOn(day)
}

// SecondsOn returns seconds of activity on a day (YYYY-MM-DD).
func (d *DB) SecondsOn(day string) (int, error) {
	var s sql.NullInt64
	err := d.sql.QueryRow(`SELECT SUM(seconds) FROM activity WHERE day=?`, day).Scan(&s)
	return int(s.Int64), err
}

// Get/Set small key-value state (consents, last-shown nudges).
func (d *DB) KV(k string) string {
	var v string
	d.sql.QueryRow(`SELECT v FROM kv WHERE k=?`, k).Scan(&v)
	return v
}

func (d *DB) SetKV(k, v string) error {
	_, err := d.sql.Exec(`INSERT INTO kv (k, v) VALUES (?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, v)
	return err
}

// MarkMissing closes postings from a board that a full scan no longer lists.
// Only jobs still untouched ("new") or merely shortlisted are closed; the rest just get open=0.
func (d *DB) MarkMissing(source, company string, seen map[string]bool, now time.Time) (int, error) {
	rows, err := d.sql.Query(`SELECT id FROM jobs WHERE source=? AND company=? AND open=1`, source, company)
	if err != nil {
		return 0, err
	}
	var gone []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		if !seen[id] {
			gone = append(gone, id)
		}
	}
	rows.Close()
	for _, id := range gone {
		if _, err := d.sql.Exec(`UPDATE jobs SET open=0 WHERE id=?`, id); err != nil {
			return 0, err
		}
		d.sql.Exec(`INSERT INTO events (job_id, at, kind, note) VALUES (?,?,?,?)`, id, ts(now), "closed", "no longer on the board")
	}
	return len(gone), nil
}

// SimilarCount returns how many other postings the same company has had with the same title,
// and the earliest time one was first seen. A role re-posted again and again can be a ghost job.
func (d *DB) SimilarCount(id, company, title string) (int, time.Time) {
	var n int
	var first sql.NullString
	d.sql.QueryRow(`SELECT COUNT(*), MIN(first_seen) FROM jobs WHERE company=? AND lower(title)=lower(?) AND id<>?`,
		company, title, id).Scan(&n, &first)
	if t := parseTS(first); t != nil {
		return n, *t
	}
	return n, time.Time{}
}

// SetDescription stores a fetched description.
func (d *DB) SetDescription(id, desc string) error {
	_, err := d.sql.Exec(`UPDATE jobs SET description=? WHERE id=?`, desc, id)
	return err
}

// SetLocation stores where a job is, for one that came without a place.
func (d *DB) SetLocation(id, place string) error {
	_, err := d.sql.Exec(`UPDATE jobs SET location=? WHERE id=?`, place, id)
	return err
}

// SetYears stores how many years of experience a posting asks for.
func (d *DB) SetYears(id string, years int) error {
	_, err := d.sql.Exec(`UPDATE jobs SET years_required=? WHERE id=?`, years, id)
	return err
}

// SetApplyURL stores the employer's own address of a posting found through another site.
func (d *DB) SetApplyURL(id, link string) error {
	_, err := d.sql.Exec(`UPDATE jobs SET apply_url=? WHERE id=?`, link, id)
	return err
}

// InsertManual stores a job the user added by hand, or returns the existing one.
func (d *DB) InsertManual(j Job, now time.Time) (Job, bool, error) {
	if j.ID == "" {
		j.ID = JobID(j.URL)
	}
	if existing, err := d.Get(j.ID); err == nil {
		if existing.Description == "" && j.Description != "" {
			d.SetDescription(existing.ID, j.Description)
			existing.Description = j.Description
		}
		return existing, false, nil
	}
	if j.Status == "" {
		j.Status = StatusShortlisted
	}
	r, err := d.UpsertScanned(j, now)
	if err != nil {
		return j, false, err
	}
	if r == Duplicate {
		other, _ := d.DuplicateOf(j)
		got, err := d.Get(other)
		return got, false, err
	}
	got, err := d.Get(j.ID)
	return got, true, err
}

// Delete removes a job and its history.
func (d *DB) Delete(id string) error {
	j, err := d.Get(id)
	if err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DELETE FROM events WHERE job_id=?`, j.ID); err != nil {
		return err
	}
	if _, err := d.sql.Exec(`DELETE FROM drafts WHERE job_id=?`, j.ID); err != nil {
		return err
	}
	_, err = d.sql.Exec(`DELETE FROM jobs WHERE id=?`, j.ID)
	return err
}

// SetMatch stores the local fit score for a job (nil percent = not enough to judge).
func (d *DB) SetMatch(id string, percent *int, missing string) error {
	var v any
	if percent != nil {
		v = *percent
	}
	_, err := d.sql.Exec(`UPDATE jobs SET match=?, missing=? WHERE id=?`, v, missing, id)
	return err
}

// MatchRow is what the local fit score of one open job is worked out from, and its result.
type MatchRow struct {
	ID, Title, Company, Text, Missing string
	Percent                           *int
	Years                             int // of experience the posting asks for
}

// Unmarked returns the open jobs whose text has not been read for what it states about
// itself, or has changed since. With all, every open job.
func (d *DB) Unmarked(all bool) ([]MatchRow, error) {
	rows, err := d.sql.Query(`SELECT id, title, COALESCE(description,'') FROM jobs WHERE open=1 AND (? OR marked IS NULL OR marked<>length(COALESCE(description,'')))`, all)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MatchRow
	for rows.Next() {
		var r MatchRow
		if err := rows.Scan(&r.ID, &r.Title, &r.Text); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SetMarks stores what postings state about themselves (see eligible.Marks), in Missing of
// each row. They show among the job's flags.
func (d *DB) SetMarks(rows []MatchRow) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range rows {
		if _, err := tx.Exec(`UPDATE jobs SET marks=?, marked=length(COALESCE(description,'')), years_required=CASE WHEN ?<>'' THEN ? ELSE years_required END WHERE id=? AND COALESCE(description,'')=?`, r.Missing, r.Text, r.Years, r.ID, r.Text); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MatchRows returns every open job with its stored fit score.
func (d *DB) MatchRows() ([]MatchRow, error) {
	rows, err := d.sql.Query(`SELECT id, title, company, COALESCE(description,''), match, COALESCE(missing,'') FROM jobs WHERE open=1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MatchRow
	for rows.Next() {
		var r MatchRow
		if err := rows.Scan(&r.ID, &r.Title, &r.Company, &r.Text, &r.Percent, &r.Missing); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SetMatches stores many fit scores in one go. A job whose text has changed since its row
// was read keeps the newer score.
func (d *DB) SetMatches(rows []MatchRow) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range rows {
		if _, err := tx.Exec(`UPDATE jobs SET match=?, missing=? WHERE id=? AND COALESCE(description,'')=?`, r.Percent, r.Missing, r.ID, r.Text); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Snapshot writes a consistent copy of the database to path (which must not exist),
// safe while the dashboard is writing. Used for backups.
func (d *DB) Snapshot(path string) error {
	_, err := d.sql.Exec(`VACUUM INTO ?`, path)
	return err
}

// FindByFingerprint returns the newest job with this company and title, from any source.
func (d *DB) FindByFingerprint(company, title string) (Job, bool) {
	var id string
	if d.sql.QueryRow(`SELECT id FROM jobs WHERE fp=? ORDER BY open DESC, first_seen DESC LIMIT 1`, Fingerprint(company, title)).Scan(&id) != nil {
		return Job{}, false
	}
	j, err := d.Get(id)
	return j, err == nil
}

// SetExtras fills a job's salary and posting date when they are still empty.
func (d *DB) SetExtras(id, salary string, posted *time.Time) error {
	_, err := d.sql.Exec(`UPDATE jobs SET salary=CASE WHEN COALESCE(salary,'')='' THEN ? ELSE salary END,
		posted_at=COALESCE(posted_at, ?) WHERE id=?`, salary, tsp(posted), id)
	return err
}

// Record is one stored application attempt; Data is its JSON (see package apply).
type Record struct {
	ID      string    `json:"id"`
	JobID   string    `json:"job_id"`
	State   string    `json:"state"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	Data    string    `json:"-"`
}

// SaveApplication inserts or updates an application record.
func (d *DB) SaveApplication(r Record) error {
	_, err := d.sql.Exec(`INSERT INTO applications (id, job_id, state, created, updated, data) VALUES (?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET state=excluded.state, updated=excluded.updated, data=excluded.data`,
		r.ID, r.JobID, r.State, ts(r.Created), ts(r.Updated), r.Data)
	return err
}

// Applications lists records, newest first: for one job when jobID is set, else in the given states (all when none).
func (d *DB) Applications(jobID string, states ...string) ([]Record, error) {
	q := `SELECT id, job_id, state, created, updated, data FROM applications`
	var where []string
	var args []any
	if jobID != "" {
		where, args = append(where, "job_id=?"), append(args, jobID)
	}
	if len(states) > 0 {
		where = append(where, "state IN (?"+strings.Repeat(",?", len(states)-1)+")")
		for _, s := range states {
			args = append(args, s)
		}
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := d.sql.Query(q+" ORDER BY updated DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var r Record
		var c, u string
		if err := rows.Scan(&r.ID, &r.JobID, &r.State, &c, &u, &r.Data); err != nil {
			return nil, err
		}
		r.Created, _ = time.Parse(time.RFC3339, c)
		r.Updated, _ = time.Parse(time.RFC3339, u)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Application returns one record.
func (d *DB) Application(id string) (Record, error) {
	var r Record
	var c, u string
	err := d.sql.QueryRow(`SELECT id, job_id, state, created, updated, data FROM applications WHERE id=?`, id).Scan(&r.ID, &r.JobID, &r.State, &c, &u, &r.Data)
	if err != nil {
		return r, fmt.Errorf("no application %s", id)
	}
	r.Created, _ = time.Parse(time.RFC3339, c)
	r.Updated, _ = time.Parse(time.RFC3339, u)
	return r, nil
}

// Outbound is one request that left this computer (see package outbound).
type Outbound struct {
	At       time.Time `json:"at"`
	Purpose  string    `json:"purpose"`
	Method   string    `json:"method"`
	Host     string    `json:"host"`
	Path     string    `json:"path"`
	Status   int       `json:"status,omitempty"`
	Sent     int64     `json:"sent_bytes"`
	Received int64     `json:"received_bytes"`
	Err      string    `json:"error,omitempty"`
	Count    int       `json:"count,omitempty"` // in summaries
}

// RecordOutbound logs one request. The log keeps its newest 20,000 rows.
func (d *DB) RecordOutbound(o Outbound) error {
	res, err := d.sql.Exec(`INSERT INTO outbound (at, purpose, method, host, path, status, sent, received, err) VALUES (?,?,?,?,?,?,?,?,?)`,
		ts(o.At), o.Purpose, o.Method, o.Host, o.Path, o.Status, o.Sent, o.Received, o.Err)
	if err != nil {
		return err
	}
	if id, _ := res.LastInsertId(); id%500 == 0 {
		d.sql.Exec(`DELETE FROM outbound WHERE id <= ?`, id-20000)
	}
	return nil
}

// OutboundLog returns the newest requests first.
func (d *DB) OutboundLog(limit int) ([]Outbound, error) {
	rows, err := d.sql.Query(`SELECT at, purpose, method, host, path, status, sent, received, COALESCE(err,'') FROM outbound ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Outbound
	for rows.Next() {
		var o Outbound
		var at string
		if err := rows.Scan(&at, &o.Purpose, &o.Method, &o.Host, &o.Path, &o.Status, &o.Sent, &o.Received, &o.Err); err != nil {
			return nil, err
		}
		o.At, _ = time.Parse(time.RFC3339, at)
		out = append(out, o)
	}
	return out, rows.Err()
}

// OutboundSummary totals requests per host and purpose since a time, busiest first.
func (d *DB) OutboundSummary(since time.Time) ([]Outbound, error) {
	rows, err := d.sql.Query(`SELECT purpose, host, COUNT(*), SUM(sent), SUM(received), MAX(at) FROM outbound
		WHERE at >= ? GROUP BY purpose, host ORDER BY 3 DESC`, ts(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Outbound
	for rows.Next() {
		var o Outbound
		var at string
		if err := rows.Scan(&o.Purpose, &o.Host, &o.Count, &o.Sent, &o.Received, &at); err != nil {
			return nil, err
		}
		o.At, _ = time.Parse(time.RFC3339, at)
		out = append(out, o)
	}
	return out, rows.Err()
}

// ClearOutbound empties the log.
func (d *DB) ClearOutbound() error { _, err := d.sql.Exec(`DELETE FROM outbound`); return err }

// SetScore replaces a job's score, verdict and report without touching when it was evaluated.
func (d *DB) SetScore(id string, score float64, verdict, report string) error {
	_, err := d.sql.Exec(`UPDATE jobs SET score=?, verdict=?, report=? WHERE id=?`, score, verdict, report, id)
	return err
}

// AppliedTwin finds another posting of the same role at the same company that the user
// already applied to (companies repost roles under new links).
// The same title in another city is another job, and jobs without a name say nothing.
func (d *DB) AppliedTwin(j Job) (Job, bool) {
	if j.Company == UnknownCompany || j.Title == UntitledRole {
		return Job{}, false
	}
	rows, err := d.sql.Query(`SELECT id, location FROM jobs WHERE fp=? AND id<>? AND applied_at IS NOT NULL ORDER BY applied_at DESC`, Fingerprint(j.Company, j.Title), j.ID)
	if err != nil {
		return Job{}, false
	}
	twin := ""
	for rows.Next() {
		var id, place string
		if rows.Scan(&id, &place) == nil && twin == "" && samePlace(place, j.Location) {
			twin = id
		}
	}
	rows.Close()
	if twin == "" {
		return Job{}, false
	}
	other, err := d.Get(twin)
	return other, err == nil
}

// What a job is called when nobody said.
const (
	UnknownCompany = "Unknown company"
	UntitledRole   = "Untitled role"
)

// samePlace: "Berlin" and "Berlin, Germany" are one place, Berlin and Munich are not. A place
// nobody stated could be any.
func samePlace(a, b string) bool {
	a, b = strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return true
	}
	first := func(s string) string {
		if i := strings.IndexAny(s, ",;/|("); i >= 0 {
			s = s[:i]
		}
		return strings.TrimSpace(s)
	}
	return strings.Contains(a, first(b)) || strings.Contains(b, first(a))
}

// Hold takes a name for owner until ttl from now, unless another owner holds it. The database
// decides in one step, so it is safe between processes. The same owner may take it again to
// keep it longer.
func (d *DB) Hold(name, owner string, now time.Time, ttl time.Duration) bool {
	r, err := d.sql.Exec(`INSERT INTO holds (name, owner, until) VALUES (?,?,?)
		ON CONFLICT(name) DO UPDATE SET owner=excluded.owner, until=excluded.until WHERE holds.until < ? OR holds.owner = excluded.owner`,
		name, owner, now.Add(ttl).Unix(), now.Unix())
	if err != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}

// Release gives a name back.
func (d *DB) Release(name, owner string) {
	d.sql.Exec(`DELETE FROM holds WHERE name=? AND owner=?`, name, owner)
}

// AppliedTo reports whether another job at this company was applied to before.
func (d *DB) AppliedTo(company, exceptID string) bool {
	rows, err := d.sql.Query(`SELECT company FROM jobs WHERE id<>? AND (applied_at<>'' OR status IN ('applied','interview','offer','rejected','hired','withdrawn'))`, exceptID)
	if err != nil {
		return false
	}
	defer rows.Close()
	want := CompanyKey(company)
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil && want != "" && CompanyKey(c) == want {
			return true
		}
	}
	return false
}
