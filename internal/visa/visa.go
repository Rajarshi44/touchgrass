// Package visa answers "does this employer sponsor work visas?" from the
// governments' own published data:
//
//   - United States: the USCIS H-1B Employer Data Hub (petitions approved and
//     denied per employer and fiscal year).
//   - United Kingdom: the Home Office register of licensed sponsors (workers).
//
// Nothing is downloaded until the user asks (Download). Files are cached in
// the workspace, and every answer names its source and date, because the
// data is historical: past sponsorship is a good sign, not a promise.
package visa

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Countries with data.
const (
	US = "US"
	UK = "UK"
)

// Source describes one cached data file.
type Source struct {
	Country   string    `json:"country"`
	Name      string    `json:"name"`          // e.g. "USCIS H-1B Employer Data Hub"
	Period    string    `json:"period"`        // e.g. "FY2023" or "register of 2026-12-18"
	URL       string    `json:"url,omitempty"` // where it came from ("" for an imported file)
	File      string    `json:"file"`          // cached file name
	Fetched   time.Time `json:"fetched"`       // when it was downloaded or imported
	Employers int       `json:"employers"`     // distinct employers in it
}

// Label is a one-line citation for display.
func (s Source) Label() string {
	return fmt.Sprintf("%s, %s (fetched %s)", s.Name, s.Period, s.Fetched.Format("2006-01-02"))
}

// Sponsor is one employer's record in one source.
type Sponsor struct {
	Country   string   `json:"country"`
	Name      string   `json:"name"` // as registered
	City      string   `json:"city,omitempty"`
	Approvals int      `json:"approvals,omitempty"`         // US: initial + continuing approvals
	Initial   int      `json:"initial_approvals,omitempty"` // US: new petitions approved
	Denials   int      `json:"denials,omitempty"`           // US
	Rating    string   `json:"rating,omitempty"`            // UK: e.g. "Worker (A rating)"
	Routes    []string `json:"routes,omitempty"`            // UK: Skilled Worker, …
	Filings   bool     `json:"filings,omitempty"`           // US counts are LCA filings, not approvals
	source    int
}

// Match is a lookup result.
type Match struct {
	Sponsor
	Exact   bool   `json:"exact"` // the names match; otherwise only up to words like "Technologies"
	Source  Source `json:"source"`
	Summary string `json:"summary"`
}

// DB is the loaded data.
type DB struct {
	Sources []Source
	byKey   map[string][]*Sponsor
	soft    map[string][]string // first word → full keys, for the near match
}

// ---------- names ----------

// legal words dropped from both sides before comparing.
var legal = map[string]bool{"inc": true, "incorporated": true, "llc": true, "llp": true, "lp": true, "ltd": true, "limited": true,
	"corp": true, "corporation": true, "co": true, "company": true, "plc": true, "pvt": true, "private": true, "pllc": true,
	"pc": true, "the": true, "gmbh": true, "ag": true, "sa": true, "bv": true, "nv": true, "sarl": true, "pty": true, "us": true,
	"usa": true, "uk": true, "gb": true}

// softWords may follow a company's short name in its legal name. Only words
// about the legal entity, not the business: "Meta" may be "Meta Platforms",
// but must not become "Meta Data Systems".
var softWords = map[string]bool{"platforms": true, "technologies": true, "technology": true, "labs": true,
	"services": true, "holdings": true, "group": true, "international": true, "com": true, "io": true,
	"america": true, "americas": true, "india": true, "europe": true, "payments": true, "enterprises": true, "operations": true}

var parenRe = regexp.MustCompile(`\([^)]*\)`)
var aliasRe = regexp.MustCompile(`(?i)\s+(?:t/a|d/b/a|dba|trading as|aka)\s+`)

// Key normalises a company name for matching: "Google (UK) Limited" and "GOOGLE LLC" both give "google".
func Key(name string) string {
	s := parenRe.ReplaceAllString(strings.ToLower(name), " ")
	s = strings.ReplaceAll(s, "&", " and ")
	s = strings.ReplaceAll(s, ".com", " com")
	words := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out []string
	for _, w := range words {
		if !legal[w] {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

func aliases(name string) []string {
	parts := aliasRe.Split(name, -1)
	var out []string
	for _, p := range parts {
		if k := Key(p); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// ---------- download ----------

// Options points Download at its sources (tests replace them).
type Options struct {
	Client *http.Client
	USURLs []string // tried in order; the first that answers with CSV wins
	UKPage string   // gov.uk page that links the current register CSV
	Now    time.Time
}

func defaultOptions() Options {
	var us []string
	for y := time.Now().Year(); y >= 2023; y-- {
		us = append(us, fmt.Sprintf("https://www.uscis.gov/sites/default/files/document/data/h1b_datahubexport-%d.csv", y))
	}
	return Options{
		Client: outbound.Client("visa data", 2*time.Minute),
		USURLs: us,
		UKPage: "https://www.gov.uk/government/publications/register-of-licensed-sponsors-workers",
	}
}

const metaFile = "sources.json"
const userAgent = "touchgrass (personal job search; +https://github.com/Rajarshi44/touchgrass)"

func get(ctx context.Context, c *http.Client, url string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	return b, resp.Header.Get("Content-Type"), err
}

var ukCSVRe = regexp.MustCompile(`https://assets\.publishing\.service\.gov\.uk/[^"'\s]+\.csv`)
var dateRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`)
var fyRe = regexp.MustCompile(`(20\d{2})\.csv$`)

// Download fetches the given countries' data (US, UK; both when empty) into dir.
// It runs only when the user asks for it.
func Download(ctx context.Context, dir string, countries []string, opt *Options) ([]Source, error) {
	o := defaultOptions()
	if opt != nil {
		if opt.Client != nil {
			o.Client = opt.Client
		}
		if opt.USURLs != nil {
			o.USURLs = opt.USURLs
		}
		if opt.UKPage != "" {
			o.UKPage = opt.UKPage
		}
		o.Now = opt.Now
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if len(countries) == 0 {
		countries = []string{US, UK}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var got []Source
	var errs []string
	for _, c := range countries {
		var s Source
		var err error
		switch strings.ToUpper(c) {
		case US:
			s, err = downloadUS(ctx, dir, o)
		case UK:
			s, err = downloadUK(ctx, dir, o)
		default:
			err = fmt.Errorf("no visa data for %q (have US and UK)", c)
		}
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		got = append(got, s)
	}
	if len(got) > 0 {
		if err := saveMeta(dir, got); err != nil {
			return got, err
		}
	}
	if len(errs) > 0 {
		return got, errors.New(strings.Join(errs, "; "))
	}
	return got, nil
}

func downloadUS(ctx context.Context, dir string, o Options) (Source, error) {
	var lastErr error
	for _, u := range o.USURLs {
		b, ctype, err := get(ctx, o.Client, u, 64<<20)
		if err != nil {
			lastErr = err
			continue
		}
		if strings.Contains(ctype, "html") || !strings.Contains(string(b[:min(len(b), 400)]), "Approval") {
			lastErr = fmt.Errorf("%s did not return the H-1B CSV", u)
			continue
		}
		period := "latest published year"
		if m := fyRe.FindStringSubmatch(u); m != nil {
			period = "FY" + m[1]
		}
		s := Source{Country: US, Name: "USCIS H-1B Employer Data Hub", Period: period, URL: u, File: "us-h1b.csv", Fetched: o.Now}
		return s, os.WriteFile(filepath.Join(dir, s.File), b, 0o644)
	}
	return Source{}, fmt.Errorf("could not download the USCIS H-1B data: %v", lastErr)
}

func downloadUK(ctx context.Context, dir string, o Options) (Source, error) {
	page, _, err := get(ctx, o.Client, o.UKPage, 4<<20)
	if err != nil {
		return Source{}, fmt.Errorf("could not open the UK sponsor register page: %w", err)
	}
	link := ukCSVRe.Find(page)
	if link == nil {
		return Source{}, errors.New("the UK sponsor register page has no CSV link (the page may have changed)")
	}
	b, _, err := get(ctx, o.Client, string(link), 128<<20)
	if err != nil {
		return Source{}, fmt.Errorf("could not download the UK sponsor register: %w", err)
	}
	period := "current register"
	if m := dateRe.FindStringSubmatch(string(link)); m != nil {
		period = "register of " + m[1]
	}
	s := Source{Country: UK, Name: "UK Home Office register of licensed sponsors", Period: period, URL: string(link), File: "uk-sponsors.csv", Fetched: o.Now}
	return s, os.WriteFile(filepath.Join(dir, s.File), b, 0o644)
}

func loadMeta(dir string) []Source {
	b, err := os.ReadFile(filepath.Join(dir, metaFile))
	if err != nil {
		return nil
	}
	var s []Source
	json.Unmarshal(b, &s)
	return s
}

// saveMeta merges sources by country (newest replaces older).
func saveMeta(dir string, add []Source) error {
	cur := loadMeta(dir)
	for _, a := range add {
		replaced := false
		for i := range cur {
			if cur[i].Country == a.Country && cur[i].File == a.File {
				cur[i], replaced = a, true
			}
		}
		if !replaced {
			cur = append(cur, a)
		}
	}
	b, _ := json.MarshalIndent(cur, "", "  ")
	return os.WriteFile(filepath.Join(dir, metaFile), b, 0o644)
}

// Import adds a CSV the user downloaded themselves, such as a newer fiscal
// year exported from the USCIS H-1B hub. It is copied into dir.
func Import(dir, country, path, period string) (Source, error) {
	country = strings.ToUpper(country)
	if country != US && country != UK {
		return Source{}, errors.New("country must be US or UK")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Source{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Source{}, err
	}
	name := "USCIS H-1B Employer Data Hub (imported)"
	file := "us-h1b-import.csv"
	if country == UK {
		name, file = "UK register of licensed sponsors (imported)", "uk-sponsors-import.csv"
	}
	if period == "" {
		period = "imported " + filepath.Base(path)
	}
	s := Source{Country: country, Name: name, Period: period, File: file, Fetched: time.Now()}
	// parse first, so a wrong file is refused before it replaces anything
	db := &DB{byKey: map[string][]*Sponsor{}, soft: map[string][]string{}}
	if n, err := db.parse(s, b, 0); err != nil || n == 0 {
		if err == nil {
			err = errors.New("no employers found")
		}
		return Source{}, fmt.Errorf("%s does not look like %s sponsor data: %w", filepath.Base(path), country, err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), b, 0o644); err != nil {
		return Source{}, err
	}
	return s, saveMeta(dir, []Source{s})
}

// ---------- load ----------

// Load reads the cached data in dir. With nothing cached it returns an empty DB and no error.
func Load(dir string) (*DB, error) {
	db := &DB{byKey: map[string][]*Sponsor{}, soft: map[string][]string{}}
	for _, s := range loadMeta(dir) {
		b, err := os.ReadFile(filepath.Join(dir, s.File))
		if err != nil {
			continue
		}
		n, err := db.parse(s, b, len(db.Sources))
		if err != nil {
			return db, fmt.Errorf("%s: %w", s.File, err)
		}
		s.Employers = n
		db.Sources = append(db.Sources, s)
	}
	return db, nil
}

// Empty reports whether no data is loaded.
func (db *DB) Empty() bool { return db == nil || len(db.Sources) == 0 }

func header(rec []string) map[string]int {
	h := map[string]int{}
	for i, c := range rec {
		k := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(c, "\ufeff")))
		h[k] = i
	}
	return h
}

func col(h map[string]int, names ...string) int {
	for _, n := range names {
		if i, ok := h[n]; ok {
			return i
		}
	}
	for k, i := range h { // loose: "employer (petitioner) name"
		for _, n := range names {
			if strings.Contains(k, n) {
				return i
			}
		}
	}
	return -1
}

func field(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func num(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(s), ",", ""))
	return n
}

// parse loads one file; it returns the number of distinct employers.
func (db *DB) parse(s Source, b []byte, idx int) (int, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff")))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	head, err := r.Read()
	if err != nil {
		return 0, err
	}
	h := header(head)
	nameCol := col(h, "employer", "employer (petitioner) name", "organisation name", "organization name", "employer_name")
	if nameCol < 0 {
		return 0, errors.New("no employer name column")
	}
	ia, id := col(h, "initial approval", "initial approvals"), col(h, "initial denial", "initial denials")
	ca, cd := col(h, "continuing approval", "continuing approvals"), col(h, "continuing denial", "continuing denials")
	cityCol := col(h, "city", "town/city", "petitioner city")
	rating, route := col(h, "type & rating", "type and rating"), col(h, "route")
	isLCA := ia < 0 && s.Country == US // e.g. DOL LCA disclosure exports: one row per filing
	agg := map[string]*Sponsor{}
	var order []string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		name := field(rec, nameCol)
		if name == "" {
			continue
		}
		k := strings.ToLower(strings.Join(strings.Fields(name), " "))
		sp, ok := agg[k]
		if !ok {
			sp = &Sponsor{Country: s.Country, Name: strings.TrimSpace(name), City: field(rec, cityCol), source: idx}
			agg[k] = sp
			order = append(order, k)
		}
		switch s.Country {
		case US:
			if isLCA {
				sp.Approvals++
				sp.Filings = true
				continue
			}
			sp.Initial += num(field(rec, ia))
			sp.Approvals += num(field(rec, ia)) + num(field(rec, ca))
			sp.Denials += num(field(rec, id)) + num(field(rec, cd))
		case UK:
			if rt := field(rec, rating); rt != "" && (sp.Rating == "" || strings.Contains(rt, "A")) {
				sp.Rating = rt
			}
			if ro := field(rec, route); ro != "" && !contains(sp.Routes, ro) {
				sp.Routes = append(sp.Routes, ro)
			}
		}
	}
	for _, k := range order {
		sp := agg[k]
		for _, key := range aliases(sp.Name) {
			if len(db.byKey[key]) == 0 {
				if f := strings.Fields(key); len(f) > 1 {
					db.soft[f[0]] = append(db.soft[f[0]], key)
				}
			}
			db.byKey[key] = append(db.byKey[key], sp)
		}
	}
	return len(order), nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ---------- lookup ----------

// Lookup finds sponsor records for a company name, at most one per country
// and source (records of the same employer under one key are added up).
func (db *DB) Lookup(company string) []Match {
	if db.Empty() {
		return nil
	}
	key := Key(company)
	if key == "" {
		return nil
	}
	// Exact names first; a source with no exact name may use a near one.
	exactIn := map[int]bool{}
	type hit struct {
		sp    *Sponsor
		exact bool
	}
	var found []hit
	for _, sp := range db.byKey[key] {
		exactIn[sp.source] = true
		found = append(found, hit{sp, true})
	}
	first := strings.Fields(key)[0]
	for _, k := range db.soft[first] {
		if strings.HasPrefix(k, key+" ") && allSoft(strings.Fields(k[len(key)+1:])) {
			for _, sp := range db.byKey[k] {
				if !exactIn[sp.source] {
					found = append(found, hit{sp, false})
				}
			}
		}
	}
	bySource := map[int]*Match{}
	for _, h := range found {
		sp := h.sp
		m, ok := bySource[sp.source]
		if !ok {
			m = &Match{Sponsor: *sp, Exact: h.exact, Source: db.Sources[sp.source]}
			m.Routes = append([]string(nil), sp.Routes...)
			bySource[sp.source] = m
			continue
		}
		// same employer registered under several entities: add the US counts, merge UK routes
		if sp.Approvals > m.Approvals {
			m.Name, m.City = sp.Name, sp.City
		}
		m.Approvals += sp.Approvals
		m.Initial += sp.Initial
		m.Denials += sp.Denials
		for _, r := range sp.Routes {
			if !contains(m.Routes, r) {
				m.Routes = append(m.Routes, r)
			}
		}
		if m.Rating == "" {
			m.Rating = sp.Rating
		}
	}
	var out []Match
	for _, m := range bySource {
		m.Summary = summary(*m)
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Country > out[j].Country }) // US before UK
	return out
}

func allSoft(words []string) bool {
	if len(words) == 0 || len(words) > 3 {
		return false
	}
	for _, w := range words {
		if !softWords[w] {
			return false
		}
	}
	return true
}

func summary(m Match) string {
	var s string
	switch m.Country {
	case US:
		if m.Filings {
			s = fmt.Sprintf("%d H-1B filings (LCA) in %s", m.Approvals, m.Source.Period)
		} else {
			s = fmt.Sprintf("%d H-1B petitions approved in %s (%d new)", m.Approvals, m.Source.Period, m.Initial)
		}
	case UK:
		s = "Licensed UK visa sponsor"
		if m.Rating != "" {
			s += ", " + m.Rating
		}
		if len(m.Routes) > 0 {
			s += ": " + strings.Join(m.Routes, ", ")
		}
	}
	if !m.Exact {
		s += " — registered as \"" + m.Name + "\"; check it is the same company"
	}
	return s
}

// Signal condenses matches into a short flag for a job list: "sponsors US visas", or "".
func Signal(ms []Match) string {
	var parts []string
	for _, m := range ms {
		switch {
		case m.Country == US && m.Approvals > 0:
			parts = append(parts, "US H-1B")
		case m.Country == UK:
			parts = append(parts, "UK sponsor")
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "Sponsored visas before: " + strings.Join(parts, ", ")
}
