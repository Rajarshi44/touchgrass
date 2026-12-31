// Package app is touchgrass's core: one place that the CLI, the dashboard and the MCP
// server all call, so every surface behaves the same.
package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/eligible"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/browser"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/evaluate"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/ground"
	"github.com/Rajarshi44/touchgrass/internal/importcv"
	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/liveness"
	"github.com/Rajarshi44/touchgrass/internal/llm"
	"github.com/Rajarshi44/touchgrass/internal/match"
	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/scan"
	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
	"github.com/Rajarshi44/touchgrass/internal/visa"
	"github.com/Rajarshi44/touchgrass/internal/wellbeing"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
	"github.com/Rajarshi44/touchgrass/internal/write"
)

// Version is set at build time.
var Version = "0.1.0"

// App holds an open workspace.
type App struct {
	WS        workspace.Workspace
	DB        *store.DB
	mu        sync.RWMutex
	settings  config.Settings
	companies []config.Company
	keys      llm.Keys
	engine    llm.Engine
	engineErr error
	Now       func() time.Time
	visa      *visa.DB                  // loaded once, on first use; replaced after a download
	seen      atomic.Pointer[fileStamp] // the files as they were when last read
	brMu      sync.Mutex
	br        *browser.Browser // touchgrass's browser for applying, started on demand
	brReading bool             // the window was opened only to read a job site: close it when done
}

func init() { evaluate.SetExtractor(llm.ExtractJSON) }

// Open finds the workspace from dir and opens it.
func Open(dir string) (*App, error) {
	ws, err := workspace.Find(dir)
	if err != nil {
		return nil, err
	}
	return OpenWorkspace(ws)
}

// OpenWorkspace opens a known workspace.
func OpenWorkspace(ws workspace.Workspace) (*App, error) {
	db, err := store.Open(ws.DB())
	if err != nil {
		return nil, fmt.Errorf("opening the database: %w", err)
	}
	a := &App{WS: ws, DB: db, Now: time.Now}
	ats.ReadPage = a.readPage
	ats.LocalIndex = a.localIndex()
	outbound.SetSink(func(e outbound.Entry) {
		db.RecordOutbound(store.Outbound{At: e.At, Purpose: e.Purpose, Method: e.Method, Host: e.Host, Path: e.Path,
			Status: e.Status, Sent: e.Sent, Received: e.Received, Err: e.Err})
	})
	if err := a.Reload(); err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}

// Close releases the database.
func (a *App) Close() error {
	outbound.SetSink(nil)
	ats.ReadPage, ats.LocalIndex = nil, ""
	a.closeBrowser()
	return a.DB.Close()
}

// fileStamp tells whether the files behind an open workspace were changed by someone else:
// the command line, an AI tool, or the user's editor.
type fileStamp struct {
	settings, companies, keys, visa time.Time
	checked                         time.Time
}

func (a *App) stamp() fileStamp {
	at := func(p string) time.Time {
		if st, err := os.Stat(p); err == nil {
			return st.ModTime()
		}
		return time.Time{}
	}
	return fileStamp{at(a.WS.Settings()), at(a.WS.Companies()), at(a.WS.Keys()), at(a.visaDir()), time.Now()}
}

// Refresh reads the workspace files again if they changed on disk since they were last read,
// so that a long-running dashboard neither shows nor saves an old state.
func (a *App) Refresh() {
	old := a.seen.Load()
	if old == nil {
		return
	}
	now := a.stamp()
	if !now.visa.Equal(old.visa) {
		a.reloadVisa()
	}
	// A file saved twice within one tick of the clock has the same time both times. So one that
	// had only just been saved when it was read is read once more.
	fresh := func(t time.Time) bool { return !t.IsZero() && old.checked.Sub(t) < 100*time.Millisecond }
	if !now.settings.Equal(old.settings) || !now.companies.Equal(old.companies) || !now.keys.Equal(old.keys) ||
		fresh(old.settings) || fresh(old.companies) || fresh(old.keys) {
		if a.Reload() != nil {
			return // half written, or a mistake in it: keep what works and look again next time
		}
	}
	a.seen.Store(&now)
}

// Reload re-reads settings, companies and keys from disk.
func (a *App) Reload() error {
	now := a.stamp()
	s, err := config.LoadSettings(a.WS.Settings())
	if err != nil {
		return err
	}
	cs, err := config.LoadCompanies(a.WS.Companies())
	if err != nil {
		return err
	}
	keyPaths := []string{}
	if p := os.Getenv("TOUCHGRASS_KEYS_FILE"); p != "" {
		keyPaths = append(keyPaths, p)
	}
	keyPaths = append(keyPaths, a.WS.Keys())
	if home, err := os.UserConfigDir(); err == nil {
		keyPaths = append(keyPaths, filepath.Join(home, "touchgrass", "ai-keys.env"))
	}
	keys := llm.LoadKeys(keyPaths...)
	e, eerr := llm.Resolve(s.AI.Provider, s.AI.Model, s.AI.BaseURL, keys)
	if e.Kind == "tool" && s.AI.Provider != "tool" && (s.AI.Provider == "" || s.AI.Provider == "auto") && keys.Get("AI_TOOL") == "" && keys.Get("AI_PROVIDER") == "" && !a.usedTool() {
		// An AI tool that happens to be installed counts against the user's plan there, so it is
		// not used before they say yes.
		e, eerr = llm.Engine{Kind: "none", Offer: e.Tool}, llm.AskFirst(e.Tool)
	}
	a.mu.Lock()
	a.settings, a.companies, a.keys, a.engine, a.engineErr = s, cs, keys, e, eerr
	a.mu.Unlock()
	a.seen.Store(&now)
	return nil
}

// usedTool: an installed AI tool has done work in this workspace before, so the user knows.
func (a *App) usedTool() bool {
	us, _ := a.DB.UsageSince(time.Time{})
	return slices.ContainsFunc(us, func(u store.Usage) bool {
		return slices.ContainsFunc(llm.LocalTools, func(t llm.LocalTool) bool { return t.Name == u.Provider })
	})
}

// Settings returns the current settings.
func (a *App) Settings() config.Settings { a.mu.RLock(); defer a.mu.RUnlock(); return a.settings }

// Companies returns the current company list.
func (a *App) Companies() []config.Company {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]config.Company{}, a.companies...)
}

// Engine returns the AI engine and why it may be unavailable.
func (a *App) Engine() (llm.Engine, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.engine, a.engineErr
}

// Key reads a value from the environment or the keys file.
func (a *App) Key(name string) string { a.mu.RLock(); defer a.mu.RUnlock(); return a.keys.Get(name) }

// CV reads cv.md.
func (a *App) CV() (string, error) {
	b, err := os.ReadFile(a.WS.CV())
	if err != nil {
		return "", fmt.Errorf("no cv.md in %s: write your CV there in Markdown (`touchgrass init` made a template)", a.WS.Root)
	}
	s := strings.TrimSpace(string(b))
	if s == "" || strings.Contains(s, "your.email@example.com") {
		return s, errors.New("cv.md is still the template: replace it with your real CV")
	}
	return s, nil
}

// HasCV reports whether cv.md holds a real CV (not missing, empty or the template).
func (a *App) HasCV() bool {
	_, err := a.CV()
	return err == nil
}

// ErrCVExists stops an import from replacing a CV the user already wrote.
var ErrCVExists = errors.New("cv.md already has your CV: add --force to replace it (the old one is kept as cv.md.bak)")

// ImportCV reads a CV file (PDF, Word .docx, text or Markdown) and turns it into Markdown.
// Nothing is saved; show it to the user, then SaveCV.
func (a *App) ImportCV(name string, data []byte) (importcv.Result, error) {
	return importcv.FromBytes(name, data)
}

// SaveCV writes cv.md (keeping the previous one as cv.md.bak) and refreshes match scores.
func (a *App) SaveCV(markdown string, force bool) error {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return errors.New("the CV is empty")
	}
	if a.HasCV() {
		if !force {
			return ErrCVExists
		}
		if old, err := os.ReadFile(a.WS.CV()); err == nil {
			os.WriteFile(a.WS.CV()+".bak", old, 0o644)
		}
	}
	if err := config.WriteWhole(a.WS.CV(), []byte(markdown+"\n"), 0o644); err != nil {
		return err
	}
	go a.Rematch()
	return nil
}

// chat calls the engine and records token usage.
func (a *App) chat(ctx context.Context, purpose, system, user string, maxTokens int, jobID ...string) (string, error) {
	e, err := a.Engine()
	if err != nil {
		return "", err
	}
	return a.chatWith(ctx, e, purpose, system, user, maxTokens, jobID...)
}

func (a *App) chatWith(ctx context.Context, e llm.Engine, purpose, system, user string, maxTokens int, jobID ...string) (string, error) {
	r, err := e.Chat(ctx, []llm.Message{{Role: "system", Content: system}, {Role: "user", Content: user}}, maxTokens)
	if err != nil {
		return "", err
	}
	prov := e.Tool
	if e.Kind == "api" {
		prov = e.Provider.Name
	}
	a.DB.RecordUsage(a.Now(), prov, e.Model, purpose, r.InputTokens, r.OutputTokens, jobID...)
	return r.Text, nil
}

// ---------- scanning ----------

// Scan reads every enabled board.
func (a *App) Scan(ctx context.Context, opt scan.Options) (scan.Result, error) {
	began := time.Now()
	cs := a.Companies()
	if opt.Feeds == nil {
		opt.Feeds = a.Sources()
	}
	if len(cs) == 0 && len(opt.Feeds) == 0 {
		return scan.Result{}, errors.New("there is nowhere to look: turn on job sites or add a company under Settings, Where jobs come from (or run `touchgrass sources on`)")
	}
	if cvText, err := a.CV(); err == nil && opt.CVTerms == nil {
		opt.CVTerms = match.Skills(cvText)
	}
	a.CatchUp()
	if opt.Query.Key == nil {
		opt.Query = a.FeedQuery()
	}
	for _, n := range opt.Only {
		n = strings.TrimSpace(n)
		_, feed := ats.Feeds[n]
		if !feed && !slices.ContainsFunc(cs, func(c config.Company) bool { return strings.EqualFold(c.Name, n) }) {
			return scan.Result{}, fmt.Errorf("%q is neither a source nor a company you follow (see `touchgrass sources` and `touchgrass company list`)", n)
		}
	}
	full := len(opt.Only) == 0
	if full && slices.Contains(opt.Feeds, "index") {
		// A share of all known company boards with every scan, so that they all come round.
		// It takes a minute, so the job sites are read meanwhile and the index is searched last.
		ready := make(chan struct{})
		opt.After = map[string]<-chan struct{}{"index": ready}
		go func() {
			defer close(ready)
			fctx, cancel := context.WithTimeout(ctx, freshenFor)
			defer cancel()
			if read, _, ferr := a.FreshenBoards(fctx, freshenBoards); ferr == nil && read > 0 {
				day := "boards:read:" + a.Now().Format("2006-01-02")
				a.DB.SetKV(day, strconv.Itoa(atoi(a.DB.KV(day))+read))
				a.DB.SetKV("feed:index", "") // there is something new in it, whenever it was last searched
			}
		}()
	}
	var side sync.WaitGroup // what runs next to the scan
	changed := 0
	if full {
		side.Add(1)
		go func() {
			defer side.Done()
			wctx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			_, changed, _ = a.WatchProgrammes(wctx)
		}()
	}
	// The best of the first matches are read in full while slower sources are still coming in,
	// so that the home page has real picks within seconds.
	early, earlyGone, stored := 0, 0, 0
	if full && !a.IsDemo() && opt.Stored == nil {
		opt.Stored = func(_ string, added int) {
			if stored += added; stored < earlyAfter || stored-added >= earlyAfter {
				return
			}
			side.Add(1)
			go func() { defer side.Done(); early, earlyGone = a.ReadBest(ctx) }()
		}
	}
	log, boards := &offerLog{now: a.Now()}, a.newBoardLog()
	opt.Seen = func(p ats.Posting, company string) { log.read(p, company); boards.read(p, company) }
	res, err := scan.Run(ctx, a.DB, a.Settings(), cs, opt)
	if serr := a.markJobs(); serr != nil && err == nil {
		res.Errors = append(res.Errors, "what postings state: "+serr.Error())
	}
	if n, serr := a.saveBoards(boards); serr != nil {
		res.Errors = append(res.Errors, "new company boards: "+serr.Error())
	} else {
		res.NewBoards = n
	}
	if serr := a.DB.SaveOffers(log.out); serr != nil && err == nil {
		res.Errors = append(res.Errors, "what companies offer: "+serr.Error())
	}
	// A full scan also reads the job-alert emails LinkedIn, Indeed and others send, when
	// email is connected: that is how those sites' jobs arrive with nobody pressing anything.
	if cfg, cerr := a.MailConfig(); err == nil && cerr == nil && len(opt.Only) == 0 {
		mctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		msgs, sent, merr := inbox.FetchWithSent(mctx, cfg)
		cancel()
		if merr != nil {
			res.Errors = append(res.Errors, "job-alert emails: "+merr.Error())
		} else {
			a.DB.SetKV("mail:last", a.Now().UTC().Format(time.RFC3339))
			res.AlertJobs = a.importAlerts(msgs)
			known := len(a.Replies())
			a.readMail(msgs, sent)
			if n := len(a.Replies()) - known; n > 0 { // no names: a notification may pass through a public service
				a.Notify(ctx, "touchgrass", fmt.Sprintf("%d new in your replies. Open touchgrass to read more.", n))
			}
		}
	}
	side.Wait()
	res.ProgrammesChanged = changed
	if err == nil && full && !a.IsDemo() {
		if opt.Progress != nil {
			opt.Progress(0, 0, "the best matches in full")
		}
		read, gone := a.ReadBest(ctx)
		res.Read, res.Closed = early+read, res.Closed+earlyGone+gone
	}
	res.Duration = time.Since(began).Round(time.Second).String() // all of it, not only the reading of boards
	if err == nil && res.Added > 0 {
		a.notify(ctx, res)
	}
	return res, err
}

// How much of the board list one scan reads, and for how long at most.
const (
	freshenBoards = 1500
	freshenFor    = 75 * time.Second
	earlyAfter    = 30 // matches saved before the best of them are read in full
)

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// Sources are the job-site feeds to search: the settings list, or every free one when it's
// missing (plus Adzuna when its key is set).
func (a *App) Sources() []string {
	if src := a.Settings().Sources; src != nil {
		return src
	}
	out := ats.DefaultFeeds()
	for _, n := range ats.FeedNames() { // sources that need a key are on once the key is there
		if f := ats.Feeds[n]; len(f.Keys()) > 0 && len(a.missingKeys(f)) == 0 {
			out = append(out, n)
		}
	}
	return out
}

// EnableKeyedSources turns on, in a settings file that lists its sources, every source
// whose key has just been saved. Saving a key says the user wants that source.
func (a *App) EnableKeyedSources(justSaved string) error {
	s := a.Settings()
	if s.Sources == nil {
		return nil // no list: Sources() already includes them
	}
	changed := false
	for _, n := range ats.FeedNames() {
		f := ats.Feeds[n]
		mine := f.Name() == "jsearch" && justSaved == "RAPIDAPI_KEY"
		for _, k := range f.Keys() {
			mine = mine || k == justSaved
		}
		on := false
		for _, x := range s.Sources {
			on = on || x == n
		}
		if mine && !on && len(a.missingKeys(f)) == 0 {
			s.Sources, changed = append(s.Sources, n), true
		}
	}
	if !changed {
		return nil
	}
	return a.SaveSettings(s)
}

func (a *App) missingKeys(f ats.Feed) []string {
	if f.Name() == "jsearch" && a.Key("RAPIDAPI_KEY") != "" {
		return nil
	}
	var miss []string
	for _, k := range f.Keys() {
		if a.Key(k) == "" {
			miss = append(miss, k)
		}
	}
	return miss
}

// SourceInfo describes every job-site source for the dashboard and the AI tools.
type SourceInfo struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Home        string   `json:"home"`
	On          bool     `json:"on"`
	MissingKeys []string `json:"missing_keys,omitempty"`
	New         bool     `json:"new,omitempty"`  // free, off, and added to touchgrass after the user chose their sources
	Risk        string   `json:"risk,omitempty"` // set for sources that are never on by default
	LastRead    string   `json:"last_read,omitempty"`
}

// SourceList lists all sources and whether each is on.
func (a *App) SourceList() []SourceInfo {
	on := map[string]bool{}
	for _, n := range a.Sources() {
		on[n] = true
	}
	known, free := " "+a.DB.KV("sources:known")+" ", map[string]bool{}
	for _, n := range ats.DefaultFeeds() {
		free[n] = true
	}
	var out []SourceInfo
	for _, n := range ats.FeedNames() {
		f := ats.Feeds[n]
		si := SourceInfo{Name: n, Label: f.Label(), Home: f.Home(), On: on[n], LastRead: a.DB.KV("feed:" + n), MissingKeys: a.missingKeys(f)}
		if o, ok := f.(ats.OptIn); ok {
			si.Risk = o.Risk()
		}
		si.New = free[n] && !on[n] && !strings.Contains(known, " "+n+" ")
		out = append(out, si)
	}
	return out
}

// SetSources saves which job-site sources to search.
func (a *App) SetSources(names []string) error {
	clean := []string{}
	for _, n := range names {
		if _, ok := ats.Feeds[n]; !ok {
			return fmt.Errorf("unknown source %q", n)
		}
		clean = append(clean, n)
	}
	a.DB.SetKV("sources:known", strings.Join(ats.FeedNames(), " ")) // the user has seen these and chose
	s := a.Settings()
	s.Sources = clean
	return a.SaveSettings(s)
}

// Via names the job site a job came from, for attribution; empty for company boards.
func Via(source string) map[string]string {
	if f, ok := ats.Feeds[source]; ok {
		return map[string]string{"label": f.Label(), "home": f.Home()}
	}
	return nil
}

// FeedQuery builds what sources are asked for: the target roles (an internship search
// first when interns are wanted) and the countries in the location settings.
func (a *App) FeedQuery() ats.Query {
	s := a.Settings()
	var kw []string
	if len(s.Search.Roles) > 0 {
		for _, l := range s.Search.Levels {
			if strings.EqualFold(l, "intern") {
				kw = append(kw, filter.InternTitle(s.Search.Roles[0]))
				break
			}
		}
	}
	kw = append(kw, s.Search.Roles...)
	if len(kw) == 0 {
		kw = append(kw, s.Search.IncludeKeywords...)
	}
	if len(kw) == 0 {
		kw = []string{"software engineer"}
	}
	home := ""
	if cc := ats.CountryCodes(s.Candidate.Location); len(cc) > 0 {
		home = cc[0]
	}
	return ats.Query{Home: home, Keywords: kw, Levels: s.Search.Levels, Countries: ats.CountryCodes(wantedLands(s.Search.Locations)...), Key: a.Key}
}

// wantedLands turns "Remote in India" into "India".
func wantedLands(wanted []string) []string {
	out := make([]string, len(wanted))
	for i, w := range wanted {
		if out[i] = w; len(w) > 10 && strings.EqualFold(w[:10], "remote in ") {
			out[i] = w[10:]
		}
	}
	return out
}

// ErrAlreadyListed means the board is already in companies.yml.
var ErrAlreadyListed = errors.New("already in your company list")

// AddCompany detects a board from a careers URL and appends it to companies.yml.
// The returned sample is up to 5 of its postings, so the user can check it's the right company.
func (a *App) AddCompany(ctx context.Context, raw, name string) (config.Company, int, []string, error) {
	ref, ok := ats.Detect(raw)
	if !ok && !strings.Contains(raw, "/") && !strings.Contains(raw, ".") {
		// A plain company name: look for its board on the common systems.
		dctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		found := ats.Discover(dctx, ats.NewClient(20*time.Second), raw)
		cancel()
		if len(found) == 0 {
			return config.Company{}, 0, nil, fmt.Errorf("found no public job board for %q on %s. Paste its careers-page link instead", raw, "the hiring systems that name their boards after the company (Greenhouse, Lever, Ashby, SmartRecruiters, Workable and others)")
		}
		ref, ok = found[0].Ref, true
		if name == "" {
			name = strings.TrimSpace(raw)
		}
	}
	if !ok {
		return config.Company{}, 0, nil, fmt.Errorf("could not tell which job system %s uses. Supported: %s. Paste the company's job-board link (for example https://jobs.lever.co/acme), or just its name", raw, strings.Join(ats.Names(), ", "))
	}
	guessed := name == ""
	if guessed {
		if ref.ATS == "oracle" || ref.ATS == "ukg" || ref.ATS == "successfactors" {
			return config.Company{}, 0, nil, fmt.Errorf("this %s link doesn't say which company it is: add its name (--name \"Acme\")", ref.ATS)
		}
		name = prettyName(ref.Board)
	}
	c := config.Company{Name: name, ATS: ref.ATS, Board: ref.Board}
	p := ats.Providers[ref.ATS]
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	posts, err := p.List(cctx, ats.NewClient(45*time.Second), ref.Board, name)
	if ats.Enough(err) != nil {
		if errors.Is(err, ats.ErrNotFound) {
			return c, 0, nil, fmt.Errorf("%s has no %s board called %q", name, ref.ATS, ref.Board)
		}
		return c, 0, nil, err
	}
	if guessed && len(posts) > 0 && posts[0].Company != "" { // what the employer calls itself
		c.Name = posts[0].Company
	}
	var sample []string
	for _, p := range posts {
		if len(sample) == 5 {
			break
		}
		sample = append(sample, strings.TrimSpace(p.Title+" — "+p.Location))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, x := range a.companies {
		if x.ATS == c.ATS && strings.EqualFold(x.Board, c.Board) {
			return x, len(posts), sample, fmt.Errorf("%s is %w", x.Name, ErrAlreadyListed)
		}
	}
	a.companies = append(a.companies, c)
	if err := config.SaveCompanies(a.WS.Companies(), a.companies); err != nil {
		return c, len(posts), sample, err
	}
	return c, len(posts), sample, nil
}

// RemoveCompany drops a company from companies.yml by name.
func (a *App) RemoveCompany(name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := a.companies[:0]
	found := false
	for _, c := range a.companies {
		if strings.EqualFold(c.Name, name) {
			found = true
			continue
		}
		out = append(out, c)
	}
	if !found {
		return fmt.Errorf("no company called %q in companies.yml", name)
	}
	a.companies = out
	return config.SaveCompanies(a.WS.Companies(), a.companies)
}

func prettyName(board string) string {
	b := ats.BoardWord(board)
	b = strings.NewReplacer("-", " ", "_", " ").Replace(b)
	words := strings.Fields(b)
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

// ---------- adding jobs ----------

// AddURL reads a job from a link and puts it on the shortlist.
func (a *App) AddURL(ctx context.Context, raw string) (store.Job, bool, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return store.Job{}, false, errors.New("that is not a web link (it should start with https://)")
	}
	if j, err := a.DB.Get(store.JobID(raw)); err == nil {
		return j, false, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	p, err := ats.FetchOne(cctx, ats.NewClient(45*time.Second), raw)
	if err != nil && p.Title == "" {
		return store.Job{}, false, err
	}
	j, created, err := a.addPosting(p, raw)
	if err == nil && created { // the page may say it is over in words that are not part of the posting
		if k, live, cerr := a.Check(ctx, j.ID); cerr == nil && live.Sure && !live.Open {
			j = k
		}
	}
	return j, created, err
}

// AddText stores a job the user pasted by hand.
func (a *App) AddText(company, title, location, link, text string) (store.Job, bool, error) {
	if strings.TrimSpace(text) == "" {
		return store.Job{}, false, errors.New("paste the job description")
	}
	if link == "" {
		link = "manual://" + textutil.Slug(company+"-"+title) + "-" + textID(company, title, location, textutil.Tidy(text))
	}
	return a.addPosting(ats.Posting{Source: "manual", Company: company, Title: title, Location: location, URL: link, Description: textutil.Tidy(text)}, link)
}

func (a *App) addPosting(p ats.Posting, link string) (store.Job, bool, error) {
	if p.URL == "" {
		p.URL = link
	}
	if p.Company == "" {
		p.Company = store.UnknownCompany
	}
	if p.Title == "" {
		p.Title = store.UntitledRole
	}
	j := store.Job{
		ID: store.JobID(p.URL), Source: p.Source, Company: p.Company, Title: p.Title, Location: p.Location,
		Remote: p.Remote, URL: p.URL, ApplyURL: p.ApplyURL, PostedAt: p.PostedAt, Description: p.Description,
		Salary: p.Salary, Level: filter.Level(p.Title), YearsRequired: filter.YearsRequired(p.Description),
		Status: store.StatusShortlisted,
	}
	got, created, err := a.DB.InsertManual(j, a.Now())
	if err == nil {
		if created {
			for _, f := range p.Flags {
				a.DB.AddFlag(got.ID, f)
			}
		}
		a.matchOne(got.ID, got.Company, got.Title+"\n"+got.Description)
		got, _ = a.DB.Get(got.ID)
	}
	return got, created, err
}

// CatchUp works out again what an older touchgrass stored about the jobs, when its rules
// have changed since.
func (a *App) CatchUp() {
	if a.DB.KV("match:rules") != match.Rules {
		a.Rematch()
	}
	if a.DB.KV("marks:rules") != eligible.MarksRules {
		a.markJobs()
	}
}

// markJobs reads the postings that are new or changed for what they state about themselves:
// closed, unpaid, a language, no visa. All of them again when those rules changed.
func (a *App) markJobs() error {
	rows, err := a.DB.Unmarked(a.DB.KV("marks:rules") != eligible.MarksRules)
	if err != nil {
		return err
	}
	eachRow(rows, func(r *store.MatchRow) {
		r.Missing, r.Years = eligible.Marks(r.Title, r.Text), filter.YearsRequired(r.Text)
	})
	if err := a.DB.SetMarks(rows); err != nil {
		return err
	}
	return a.DB.SetKV("marks:rules", eligible.MarksRules)
}

// eachRow works through rows on all processors.
func eachRow(rows []store.MatchRow, do func(*store.MatchRow)) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for i := range next {
				do(&rows[i])
			}
		})
	}
	for i := range rows {
		next <- i
	}
	close(next)
	wg.Wait()
}

func (a *App) matchOne(id, company, text string) {
	if j, err := a.DB.Get(id); err == nil {
		a.DB.SetMarks([]store.MatchRow{{ID: id, Text: j.Description, Missing: eligible.Marks(j.Title, j.Description), Years: filter.YearsRequired(j.Description)}})
	}
	cvText, err := a.CV()
	if err != nil {
		return
	}
	m := match.Score(match.Skills(cvText), text, company)
	var p *int
	if m.Percent >= 0 {
		v := m.Percent
		p = &v
	}
	a.DB.SetMatch(id, p, strings.Join(m.Missing, ", "))
}

// Rematch recomputes the local match score of every open job (after the CV changes).
func (a *App) Rematch() (int, error) {
	cvText, err := a.CV()
	if err != nil {
		return 0, err
	}
	terms := match.Skills(cvText)
	rows, err := a.DB.MatchRows()
	if err != nil {
		return 0, err
	}
	changed := make(map[string]bool)
	var mu sync.Mutex
	eachRow(rows, func(r *store.MatchRow) {
		m := match.Score(terms, r.Title+"\n"+r.Text, r.Company)
		was, missing := -1, strings.Join(m.Missing, ", ")
		if r.Percent != nil {
			was = *r.Percent
		}
		if m.Percent == was && missing == r.Missing {
			return
		}
		mu.Lock()
		changed[r.ID] = true
		mu.Unlock()
		r.Missing, r.Percent = missing, nil
		if m.Percent >= 0 {
			r.Percent = &m.Percent
		}
	})
	var write []store.MatchRow
	for _, r := range rows {
		if changed[r.ID] {
			write = append(write, r)
		}
	}
	if err := a.DB.SetMatches(write); err != nil {
		return 0, err
	}
	a.DB.SetKV("match:rules", match.Rules)
	return len(rows), nil
}

// EnsureDescription fetches a posting's full text if the scan did not include it.
func (a *App) EnsureDescription(ctx context.Context, j store.Job) (store.Job, error) {
	if len(strings.TrimSpace(j.Description)) >= 200 || strings.HasPrefix(j.URL, "manual://") {
		return j, nil
	}
	if !strings.HasPrefix(j.URL, "http") && !strings.HasPrefix(j.ApplyURL, "http") { // from a spreadsheet, without a link
		if strings.TrimSpace(j.Description) != "" {
			return j, nil
		}
		return j, errors.New("touchgrass has no text for this job: paste the posting under “The posting” on its page")
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	c := ats.NewClient(45 * time.Second)
	link := j.URL
	if _, known := ats.Detect(j.URL); !known && strings.HasPrefix(j.ApplyURL, "http") {
		link = j.ApplyURL // the employer's own page says more than the site it was found on
	}
	var desc string
	if ref, ok := ats.Detect(link); ok {
		if d, ok := ats.Providers[ref.ATS].(ats.Describer); ok {
			id := ref.JobID
			if id == "" {
				parts := strings.Split(strings.TrimRight(link, "/"), "/")
				id = parts[len(parts)-1]
			}
			var err error
			desc, err = d.Describe(cctx, c, ats.Posting{Board: ref.Board, ExternalID: id, URL: link})
			if errors.Is(err, ats.ErrNotFound) {
				return j, fmt.Errorf("the posting is no longer on the %s board: %w", ref.ATS, err)
			}
			if err != nil && !errors.Is(err, ats.ErrBusy) { // the board's own page may still show it
				if p, perr := ats.FetchPage(cctx, c, link); perr == nil {
					desc, err = p.Description, nil
				}
			}
			if err != nil {
				return j, fmt.Errorf("could not read the job description: %w", err)
			}
			if where, _, ok := strings.Cut(desc, "\n"); ok && (ref.ATS == "careersite" || j.Location == "") && (places.Of(j.Location) == "" || strings.Contains(j.Location, "(probably ")) && strings.HasPrefix(where, ats.PlaceMark) {
				j.Location = clipRunes(strings.TrimPrefix(where, ats.PlaceMark), 200) // the address had the town, the page has the country
				a.DB.SetLocation(j.ID, j.Location)
			}
		}
	}
	if desc == "" {
		p, err := ats.FetchOne(cctx, c, link)
		if err != nil && p.Description == "" {
			return j, fmt.Errorf("could not read the job description: %w", err)
		}
		desc = p.Description
	}
	return a.saveText(j, desc), nil
}

// SetText stores the text of a posting the user pasted for a job that has none.
func (a *App) SetText(id, text string) (store.Job, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, err
	}
	if text = textutil.Tidy(text); len(text) < 40 {
		return j, errors.New("paste the whole job description")
	}
	j.Description = ""
	return a.saveText(j, text), nil
}

// saveText stores the full text of a posting and what follows from it.
func (a *App) saveText(j store.Job, desc string) store.Job {
	if known := strings.TrimSpace(j.Description); known != "" && desc != "" { // what the list said about season or visa stays
		desc += "\n\n" + known
	}
	j.Description = desc
	a.DB.SetDescription(j.ID, desc)
	if n := filter.YearsRequired(desc); n > 0 {
		j.YearsRequired = n
		a.DB.SetYears(j.ID, n)
	}
	j.Remote = j.Remote && !filter.OfficeToo(j.Title, desc)
	a.matchOne(j.ID, j.Company, j.Title+"\n"+desc)
	return j
}

// ---------- evaluation ----------

// EvalPrompt returns the evaluation prompt (used by AI tools through MCP, which then call SaveEvaluation).
func (a *App) EvalPrompt(ctx context.Context, id, notes string) (store.Job, string, string, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, "", "", err
	}
	if j, err = a.EnsureDescription(ctx, j); err != nil {
		return j, "", "", err
	}
	cvText, err := a.CV()
	if err != nil {
		return j, "", "", err
	}
	if fs := a.Eligibility(j); len(fs) > 0 { // tell the model what plain rules already found
		notes = strings.TrimSpace(notes + "\n\ntouchgrass's rule check, done with code before you, found:\n" + findingLines(fs) +
			"\nWeigh these in the level and logistics scores, and list a rule that rules the candidate out under blockers.")
	}
	sys, user := evaluate.Prompt(evaluate.Input{Job: j, CV: cvText, Settings: a.Settings(), Extra: notes})
	return j, sys, user, nil
}

// Evaluate scores a job and saves the report. A job the posting's own rules exclude the
// user from (see package eligible) is marked without spending an AI call; when a cheaper
// triage model is set, it takes a first look and weak fits stop there.
func (a *App) Evaluate(ctx context.Context, id, notes string) (store.Job, evaluate.Score, error) {
	return a.evaluate(ctx, id, notes, false)
}

// EvaluateForce scores with the full model whatever the rule check and triage say.
func (a *App) EvaluateForce(ctx context.Context, id, notes string) (store.Job, evaluate.Score, error) {
	if j, err := a.DB.Get(id); err == nil {
		a.Force(j.ID, true)
	}
	return a.evaluate(ctx, id, notes, true)
}

// Force remembers that the user wants a job scored although a stated rule excludes them.
func (a *App) Force(id string, on bool) {
	v := ""
	if on {
		v = "1"
	}
	a.DB.SetKV("forced:"+id, v)
}

func (a *App) evaluate(ctx context.Context, id, notes string, force bool) (store.Job, evaluate.Score, error) {
	j, sys, user, err := a.EvalPrompt(ctx, id, notes)
	if err != nil {
		return j, evaluate.Score{}, err
	}
	if !force {
		a.Force(j.ID, false)
		if fs := a.Eligibility(j); eligible.Blocked(fs) {
			return a.saveResult(j, ruledOut(fs), "touchgrass rules (no AI used)")
		}
		if r, label, ok := a.triage(ctx, j); ok {
			return a.saveResult(j, r, label)
		}
	}
	text, err := a.chat(ctx, "evaluate", sys, user, 4000, j.ID)
	if err != nil {
		return j, evaluate.Score{}, err
	}
	r, err := evaluate.Parse(text)
	if err != nil {
		// One retry with a reminder of the format.
		text, err2 := a.chat(ctx, "evaluate", sys, user+"\n\nReturn ONLY the JSON object described, nothing else.", 4000, j.ID)
		if err2 != nil {
			return j, evaluate.Score{}, err
		}
		if r, err = evaluate.Parse(text); err != nil {
			return j, evaluate.Score{}, err
		}
	}
	r, doubt := a.verified(j, r)
	if doubt { // it misread something: show it what, and ask once more
		again := user + "\n\nYour previous answer did not fit the CV and the posting:\n- " + strings.Join(r.Checked, "\n- ") +
			"\nRead both again, score only what they show, and return the whole JSON object."
		if text, err := a.chat(ctx, "evaluate", sys, again, 4000, j.ID); err == nil {
			if r2, err := evaluate.Parse(text); err == nil {
				first := r.Checked
				r, _ = a.verified(j, r2)
				r.Checked = append([]string{fmt.Sprintf("The AI's first answer had %s that did not fit the posting or your CV, so it was asked again.", countOf(len(first), "point", "points"))}, r.Checked...)
			}
		}
	}
	e, _ := a.Engine()
	return a.saveResult(j, r, e.Label())
}

// Corrections are the points of the last evaluation touchgrass changed, because the CV or the
// posting did not bear them out.
func (a *App) Corrections(j store.Job) []string {
	var r evaluate.Result
	json.Unmarshal([]byte(j.EvalJSON), &r)
	return r.Checked
}

// verified holds an AI's evaluation against the CV and the posting.
func (a *App) verified(j store.Job, r evaluate.Result) (evaluate.Result, bool) {
	cvText, err := a.CV()
	if err != nil {
		return r, false
	}
	rules := a.Eligibility(j)
	r, notes, doubt := evaluate.Verify(r, cvText, j, a.known(j, rules))
	if a.DB.KV("forced:"+j.ID) == "" {
		for _, f := range rules { // what a posting rules out stays ruled out when the AI overlooks it
			if f.Block && !strings.Contains(strings.Join(r.Blockers, "\n"), first40(f.Quote)) {
				r.Blockers = append(r.Blockers, f.Why+" The posting says: \""+f.Quote+"\"")
				notes = append(notes, "Added by touchgrass, because the AI did not list it: "+f.Why)
			}
		}
	}
	r.Checked = notes
	return r, doubt
}

func first40(s string) string {
	if s == "" {
		return "\x00"
	}
	return clipRunes(s, 40)
}

// known gathers what plain rules can say about a job before an AI's answer is believed.
func (a *App) known(j store.Job, rules []eligible.Finding) evaluate.Known {
	s := a.Settings()
	k := evaluate.Known{Rules: map[string]string{}, Years: s.Candidate.YearsExperience, Asked: filter.YearsRequired(j.Description),
		MayWork: eligible.MayWork(s.Candidate, s.Apply, j.Location)}
	for _, f := range rules {
		k.Rules[f.Rule] = firstNonEmpty(f.Quote, f.Why) + " (" + f.Why + ")"
	}
	k.Sponsors, k.SponsorQuote = eligible.Sponsors(j.Description)
	return k
}

// SaveEvaluation stores an evaluation produced elsewhere (for example by the AI tool calling MCP).
func (a *App) SaveEvaluation(id, resultJSON, engineLabel string) (store.Job, evaluate.Score, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, evaluate.Score{}, err
	}
	r, err := evaluate.Parse(resultJSON)
	if err != nil {
		return j, evaluate.Score{}, err
	}
	if engineLabel == "" {
		engineLabel = "your AI tool"
	}
	for _, d := range evaluate.Dimensions { // the AI that made it is still there to correct it
		if x, ok := r.Scores[d.Key]; ok && (x.Score < 1 || x.Score > 5) {
			return j, evaluate.Score{}, fmt.Errorf("the score for %s is %d; every score is a whole number from 1 (bad) to 5 (very good). Correct it and save again", d.Key, x.Score)
		}
	}
	r, _ = a.verified(j, r)
	return a.saveResult(j, r, engineLabel)
}

func (a *App) saveResult(j store.Job, r evaluate.Result, engine string) (store.Job, evaluate.Score, error) {
	if sig := evaluate.InjectionSignals(j.Description); len(sig) > 0 {
		if r.InjectionNotice == "" {
			r.InjectionNotice = "touchgrass found: " + strings.Join(sig, "; ")
		}
		a.DB.AddFlag(j.ID, "ai-bait")
	}
	sc := evaluate.ComputeWith(r, a.weights())
	now := a.Now()
	report := evaluate.Report(j, r, sc, engine, now.Format("2006-01-02"))
	raw, _ := json.Marshal(r)
	j2, err := a.DB.SaveEvaluation(j.ID, sc.Overall, sc.Verdict, report, string(raw), now)
	if err != nil {
		return j, sc, err
	}
	if strings.EqualFold(r.Visa.Sponsorship, "no") {
		a.DB.AddFlag(j.ID, "no-visa")
	}
	os.MkdirAll(a.WS.Reports(), 0o755)
	name := fmt.Sprintf("%s-%s-%s.md", now.Format("2006-01-02"), textutil.Slug(j.Company+" "+j.Title), j.ID[:6])
	os.WriteFile(filepath.Join(a.WS.Reports(), name), []byte(report), 0o644)
	return j2, sc, nil
}

// ---------- documents ----------

// Doc is a generated document.
type Doc struct {
	Kind     string       `json:"kind"`
	Markdown string       `json:"markdown"`
	MDPath   string       `json:"md_path"`
	HTMLPath string       `json:"html_path,omitempty"`
	PDFPath  string       `json:"pdf_path,omitempty"`
	Problems []cv.Problem `json:"problems,omitempty"`
	Made     string       `json:"made,omitempty"`     // own, worded or typed: how the text came about
	LeftOut  []string     `json:"left_out,omitempty"` // what the AI wrote and touchgrass took out or put back into the user's words
	Without  []string     `json:"without,omitempty"`  // lines of the user's CV that this version does not have
	Held     string       `json:"held,omitempty"`     // not attached to applications: it claims this, and the user's CV does not
	Dropped  []string     `json:"dropped,omitempty"`  // asked for, on the user's own CV, and missing from this one
	Warning  string       `json:"warning,omitempty"`
	Unread   string       `json:"unread,omitempty"` // the language it is in, when the fact check knows only numbers and names there
	ATS      *ATSRead     `json:"ats,omitempty"`    // what a tracking system reads out of the PDF
}

// WritePrompt returns the prompt for a document (for AI tools through MCP).
func (a *App) WritePrompt(ctx context.Context, id, kind, notes string) (store.Job, string, string, error) {
	k, ok := write.KindByKey(kind)
	if !ok {
		return store.Job{}, "", "", fmt.Errorf("unknown document %q (use %s)", kind, kindKeys())
	}
	j, err := a.DB.Get(id)
	if err != nil {
		return j, "", "", err
	}
	if j, err = a.EnsureDescription(ctx, j); err != nil {
		return j, "", "", err
	}
	cvText, err := a.CV()
	if err != nil {
		return j, "", "", err
	}
	switch kind {
	case "screen": // a recruiter reads what would be sent: the tailored CV when there is one
		if b, err := os.ReadFile(a.DB.KV("doc:" + j.ID + ":cv")); err == nil && len(b) > 0 {
			cvText = string(b)
		}
	case "prep": // they ask about the CV they have
		cvText = firstNonEmpty(a.sentText(j.ID), cvText)
		notes += a.interviewReports(j.Company)
	case "cover":
		notes += a.companyFacts(j.Company)
	case "referral":
		var who []string
		for _, c := range a.Referrals(j.Company) {
			who = append(who, "- "+strings.TrimSpace(c.Name+", "+c.Position))
		}
		if len(who) > 0 {
			notes = strings.TrimSpace(notes + "\n\nPeople the candidate knows at " + j.Company + ":\n" + strings.Join(who, "\n"))
		}
	}
	own := ""
	if toOthers[kind] && !a.Settings().Writing.Reword && ground.Vouched(cvText) {
		own = a.sayings() + a.quotes(j, kind)
	}
	sys, user := write.Prompt(k, j, cvText, a.Settings(), notes, j.Report, own)
	return j, sys, user, nil
}

// Write generates a document with the connected AI. A tailored CV is checked for invented facts
// (with one automatic retry) and printed to PDF.
func (a *App) Write(ctx context.Context, id, kind, notes string) (Doc, error) {
	j, sys, user, err := a.WritePrompt(ctx, id, kind, notes)
	if err != nil {
		return Doc{}, err
	}
	md, err := a.draft(ctx, j, kind, sys, user)
	if err != nil {
		return Doc{}, err
	}
	return a.SaveDoc(ctx, j, kind, md)
}

// aboutMe are the sentences of a text that speak about the user: only those need the CV
// behind them. A message may say what the company does in the posting's own words.
func aboutMe(kind, md string) string {
	var out []string
	inStories := false
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "#") {
			inStories = strings.Contains(strings.ToLower(line), "stories")
			continue
		}
		if kind == "prep" {
			if inStories {
				out = append(out, line)
			}
			continue
		}
		for _, s := range sentenceEnd.Split(line, -1) {
			if firstPerson.MatchString(s) {
				out = append(out, s)
			}
		}
	}
	return strings.Join(out, "\n")
}

var (
	sentenceEnd = regexp.MustCompile(`[.!?](\s+|$)`)
	youDid      = regexp.MustCompile(`(?im)(^[\s>*•-]*|[.!?:]\s+)you(?:'ve| have)? (led|built|ran|wrote|won|made|grew|cut|taught|sold|managed|[a-z]{3,}ed)\b`)
	firstPerson = regexp.MustCompile(`(?i)\b(I|I've|I'd|I'm|my|me|we|our)\b`)
)

// factProblems lists what a document says about the user that their own CV does not.
func (a *App) factProblems(j store.Job, kind, md string) []cv.Problem {
	orig, _ := a.CV()
	if (kind == "cv" || toOthers[kind]) && !a.typed(j.ID, kind, md) {
		if provable(kind, md, orig) {
			return a.unproven(j, kind, md)
		}
		return merge(a.claimed(j, kind, md), []cv.Problem{{Token: "a letter in another language", Hard: true,
			Why: "touchgrass can prove a letter only in English and from an English CV. Read every sentence, then say that it is true."}})
	}
	return a.claimed(j, kind, md)
}

// claimed looks for claims the CV does not bear out, by the rules of internal/cv. It finds much
// and not everything, so it only guides the user through what they wrote or confirm themselves.
func (a *App) claimed(j store.Job, kind, md string) []cv.Problem {
	orig, _ := a.CV()
	if kind == "cv" {
		return cv.VerifyCV(orig, md, a.knownDetails())
	}
	job := j.Company + "\n" + j.Title + "\n" + j.Location // a letter may name these
	mine := orig + "\n\n## More\n" + a.Settings().Writing.StoryText()
	said := md
	if kind == "prep" { // it speaks to the user: "You led a team of 40" is a claim about them
		said = youDid.ReplaceAllString(md, "${1}I $2")
	}
	claims := cv.Claims(mine, job, said)
	md = cv.WithoutAsks(cv.WithoutGaps(md))
	if kind != "cover" {
		var out []cv.Problem
		for _, p := range cv.Verify(mine+"\n"+job, aboutMe(kind, cv.WithoutGaps(md))) {
			if p.Hard { // names of people and places are the message's own
				out = append(out, p)
			}
		}
		return merge(claims, out)
	}
	out := merge(claims, a.aboutThem(j, md, cv.Verify(mine+"\n"+job, cv.WithoutGaps(md))))
	have := match.Terms(orig)
	at := map[string]int{}
	for i, p := range out {
		at[strings.ToLower(p.Token)] = i
	}
	var terms []string
	for t := range match.Terms(md) {
		if !have[t] {
			terms = append(terms, t)
		}
	}
	slices.Sort(terms)
	for _, t := range terms { // tools with a plain name, such as Rust or Kafka; a letter may speak of the company's
		if _, ok := at[strings.ToLower(t)]; !ok && strings.Contains(strings.ToLower(aboutMe(kind, md)), t) && len(claims) == 0 {
			out = append(out, cv.Problem{Token: t, Why: "The letter speaks of it and your CV does not show it. Read that sentence once more."})
		}
	}
	return out
}

// knownDetails are the contact details in the settings: a CV may carry them too.
func (a *App) knownDetails() string {
	c, fp := a.Settings().Candidate, a.FormProfile()
	return strings.Join(append([]string{c.Email, c.Phone, c.Location, fp.LinkedIn, fp.GitHub, fp.Website}, c.Links...), "\n")
}

// merge joins two lists of problems and keeps one for each word, the first.
func merge(a, b []cv.Problem) []cv.Problem {
	seen := map[string]bool{}
	var out []cv.Problem
	for _, p := range append(a, b...) {
		if k := strings.ToLower(p.Token); !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}

func hard(ps []cv.Problem) []cv.Problem {
	var out []cv.Problem
	for _, p := range ps {
		if p.Hard {
			out = append(out, p)
		}
	}
	return out
}

// held names the first thing a CV or letter claims that the user's own CV does not show, if
// they have not said that it is true. Such a document is never attached to an application.
func (a *App) held(jobID string, d Doc) string {
	ps := hard(d.Problems)
	if d.Kind != "cv" && d.Kind != "cover" || len(ps) == 0 || a.DB.KV("vouch:"+jobID+":"+d.Kind) == textHash(d.Markdown) {
		return ""
	}
	return ps[0].Token
}

func textHash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

// Vouch records that the user read a flagged CV or letter and says it is true. It counts for
// this text only: a changed one is checked again.
func (a *App) Vouch(jobID, kind string) error {
	for _, d := range a.Docs(jobID) {
		if d.Kind == kind {
			return a.DB.SetKV("vouch:"+jobID+":"+kind, textHash(d.Markdown))
		}
	}
	return errors.New("no such document for this job")
}

// noteCV says why a document written for the job will not go with the application.
func (a *App) noteCV(x *Application) {
	x.CVNote = ""
	if !x.Waiting() {
		return
	}
	for _, d := range a.Docs(x.JobID) {
		if d.Held == "" {
			continue
		}
		if d.Kind == "cv" {
			x.CVNote = "Your general CV is attached. The one written for this job says “" + d.Held + "”, which your own CV does not."
		} else if x.CVNote == "" {
			x.CVNote = "The letter for this job is left out. It says “" + d.Held + "”, which your CV does not."
		}
	}
}

// newer reports whether a made file exists and is not older than what it was made from.
func newer(made string, from ...string) bool {
	m, err := os.Stat(made)
	if err != nil {
		return false
	}
	for _, f := range from {
		if s, err := os.Stat(f); err == nil && s.ModTime().After(m.ModTime()) {
			return false
		}
	}
	return true
}

// SaveDoc stores a document written by any engine, as a new version.
func (a *App) SaveDoc(ctx context.Context, j store.Job, kind, md string) (Doc, error) {
	if kind == "prep" {
		md = strings.TrimSpace(md) + a.interviewSources(j.Company, md)
	}
	return a.saveAI(ctx, j, kind, md, "Written by AI")
}

// saveAI stores what an AI wrote, after everything that is not proven was taken out of it.
func (a *App) saveAI(ctx context.Context, j store.Job, kind, md, how string) (Doc, error) {
	if _, ok := write.KindByKey(kind); !ok {
		return Doc{}, fmt.Errorf("unknown document %q (use %s)", kind, kindKeys())
	}
	if md = write.CleanMarkdown(md); md == "" {
		return Doc{}, errors.New("the document is empty")
	}
	out, left := a.grounded(j, kind, md)
	if strings.TrimSpace(out) == "" {
		return Doc{}, errors.New("nothing in the AI's text could be traced to your CV or the posting, so nothing was saved: try again")
	}
	a.keepLeft(j.ID, kind, left)
	return a.saveVersion(ctx, j, kind, out, how)
}

// writeDoc writes a document's files; for a CV or letter it also renders HTML and PDF.
func (a *App) writeDoc(ctx context.Context, j store.Job, kind, md string) (Doc, error) {
	if _, ok := write.KindByKey(kind); !ok {
		return Doc{}, fmt.Errorf("unknown document %q (use %s)", kind, kindKeys())
	}
	md = write.CleanMarkdown(md)
	if md == "" {
		return Doc{}, errors.New("the document is empty")
	}
	if err := os.MkdirAll(a.WS.Output(), 0o755); err != nil {
		return Doc{}, err
	}
	base := filepath.Join(a.WS.Output(), textutil.Slug(j.Company+" "+j.Title)+"-"+j.ID[:6]+"-"+kind)
	d := Doc{Kind: kind, Markdown: md, MDPath: base + ".md"}
	if kind != "screen" { // that one talks about what the CV lacks
		d.Problems = a.factProblems(j, kind, md)
		d.Unread = partlyRead(kind, md)
		if len(hard(d.Problems)) > 0 {
			d.Warning = "Some of this is not in your own words. Check the list before you send it."
		}
	}
	d.Made, d.LeftOut, d.Without = a.made(j.ID, kind, md), a.leftOut(j.ID, kind), a.notInCV(kind, md)
	if kind == "cv" {
		d.Dropped = a.dropped(j, md)
		if own := a.own(); d.Warning == "" && own.Flat() {
			d.Warning = "touchgrass can't tell for certain where the parts of your CV begin, so it is used as it is, unchanged. To get versions made for a job, open your CV here and begin each part with “## ”, such as “## Experience”, and each job with “### ”."
		} else if in := own.Unsure(); d.Warning == "" && len(in) > 0 {
			d.Warning = "Under “" + strings.Join(in, "”, “") + "” it is not certain where one entry ends and the next begins, so nothing was moved there. Begin each job in your CV with “### ”, and put its dates on the line below."
		}
	}
	if err := os.WriteFile(d.MDPath, []byte(md), 0o644); err != nil {
		return d, err
	}
	if kind == "cv" || kind == "cover" {
		name := a.Settings().Candidate.Name
		title := strings.TrimSpace(name + " — " + j.Company)
		html, err := cv.HTML(md, title, a.Settings().AI.Language, a.Settings().CV)
		if err != nil {
			return d, err
		}
		d.HTMLPath = base + ".html"
		if err := os.WriteFile(d.HTMLPath, []byte(html), 0o644); err != nil {
			return d, err
		}
		pdf := base + ".pdf"
		if err := cv.PDFOnePage(ctx, d.HTMLPath, pdf); err != nil {
			d.Warning = strings.TrimSpace(d.Warning + " " + err.Error())
		} else {
			d.PDFPath = pdf
			if kind == "cv" {
				r := readBack(pdf, md, a.Settings().Candidate)
				d.ATS = &r
				b, _ := json.Marshal(r)
				a.DB.SetKV("ats:"+j.ID, string(b))
			}
		}
	}
	a.DB.SetKV("doc:"+j.ID+":"+kind, d.MDPath)
	return d, nil
}

// partlyRead names the language of a text the fact check reads only in part, or "".
func partlyRead(kind, md string) string {
	l := lang.Of(md)
	if !cv.Reads(l) {
		return l
	}
	if ws := strings.Fields(md); kind != "cv" && l == "" && len(ws) >= 40 && len(plainEnglish.FindAllString(md, -1))*12 < len(ws) {
		return "a language it could not tell"
	}
	return ""
}

var plainEnglish = regexp.MustCompile(`(?i)\b(?:the|and|of|to|in|for|with|my|I|is|at|on|that|you|your)\b`)

// Docs lists documents already generated for a job.
func (a *App) Docs(id string) []Doc {
	j, err := a.DB.Get(id)
	if err != nil {
		return nil
	}
	var out []Doc
	for _, k := range write.Kinds {
		p := a.DB.KV("doc:" + j.ID + ":" + k.Key)
		if p == "" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		d := Doc{Kind: k.Key, Markdown: string(b), MDPath: p}
		if k.Key != "screen" {
			d.Problems = a.factProblems(j, k.Key, d.Markdown)
			d.Held = a.held(j.ID, d)
			d.Unread = partlyRead(k.Key, d.Markdown)
		}
		d.Made, d.LeftOut, d.Without = a.made(j.ID, k.Key, write.CleanMarkdown(d.Markdown)), a.leftOut(j.ID, k.Key), a.notInCV(k.Key, d.Markdown)
		if k.Key == "cv" {
			d.Dropped = a.dropped(j, d.Markdown)
		}
		base := strings.TrimSuffix(p, ".md")
		if _, err := os.Stat(base + ".pdf"); err == nil {
			d.PDFPath = base + ".pdf"
		}
		if _, err := os.Stat(base + ".html"); err == nil {
			d.HTMLPath = base + ".html"
		}
		if v := a.DB.KV("ats:" + j.ID); k.Key == "cv" && v != "" {
			var r ATSRead
			if json.Unmarshal([]byte(v), &r) == nil {
				d.ATS = &r
			}
		}
		out = append(out, d)
	}
	return out
}

// RenderBaseCV prints the untailored cv.md to PDF.
func (a *App) RenderBaseCV(ctx context.Context) (Doc, error) {
	md, err := a.CV()
	if err != nil {
		return Doc{}, err
	}
	os.MkdirAll(a.WS.Output(), 0o755)
	base := filepath.Join(a.WS.Output(), "cv")
	html, err := cv.HTML(md, a.Settings().Candidate.Name+" — CV", a.Settings().AI.Language, a.Settings().CV)
	if err != nil {
		return Doc{}, err
	}
	d := Doc{Kind: "cv", Markdown: md, MDPath: a.WS.CV(), HTMLPath: base + ".html"}
	if err := os.WriteFile(d.HTMLPath, []byte(html), 0o644); err != nil {
		return d, err
	}
	if err := cv.PDFOnePage(ctx, d.HTMLPath, base+".pdf"); err != nil {
		d.Warning = err.Error()
		return d, nil
	}
	d.PDFPath = base + ".pdf"
	r := readBack(d.PDFPath, md, a.Settings().Candidate)
	d.ATS = &r
	return d, nil
}

// ---------- tracking ----------

// SetStatus moves a job and returns a wellbeing nudge when one applies.
func (a *App) SetStatus(id, status, note string) (store.Job, string, error) {
	j, err := a.DB.SetStatus(id, strings.ToLower(strings.TrimSpace(status)), note, a.Now())
	if err != nil {
		return j, "", err
	}
	switch j.Status { // a result came in: learn from it
	case store.StatusInterview, store.StatusOffer, store.StatusHired, store.StatusRejected:
		a.Relearn()
	}
	nudge := ""
	if st, err := a.Wellbeing(); err == nil && len(st.Nudges) > 0 && (status == store.StatusApplied || status == store.StatusRejected) {
		nudge = st.Nudges[0]
		if status == store.StatusApplied && strings.HasPrefix(nudge, "It's your rest day") {
			nudge = "That one's in. It's your rest day, so call it there for today."
		}
	}
	return j, nudge, nil
}

// Check tests whether a posting is still open and records it.
func (a *App) Check(ctx context.Context, id string) (store.Job, liveness.Result, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, liveness.Result{}, err
	}
	if !strings.HasPrefix(j.URL, "http") {
		return j, liveness.Result{Open: true, Reason: "added by hand; no link to check"}, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	r := liveness.Check(cctx, ats.NewClient(45*time.Second), j.URL)
	if r.Sure || r.Open {
		a.DB.SetOpen(j.ID, r.Open, a.Now())
		j.Open = r.Open
	}
	return j, r, nil
}

// Wellbeing returns the current wellbeing status.
func (a *App) Wellbeing() (wellbeing.Status, error) {
	return wellbeing.Compute(a.DB, a.Settings().Wellbeing, a.Now())
}

// Touch records activity (called by the dashboard while it is open).
func (a *App) Touch() { a.DB.TouchActivity(a.Now()) }
