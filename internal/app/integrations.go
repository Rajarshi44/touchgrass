package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/backup"
	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/insights"
	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/visa"
)

// ---------- progress report ----------

// Report computes what's working in the search, from every job and its history.
func (a *App) Report() insights.Report {
	jobs, _ := a.DB.List(store.Filter{})
	events, _ := a.DB.Events("", time.Time{})
	byJob := map[string][]insights.Event{}
	for _, e := range events {
		if e.To != "" {
			byJob[e.JobID] = append(byJob[e.JobID], insights.Event{At: e.At, To: e.To})
		}
	}
	known := map[string]bool{}
	for c := range a.ReferralMap() {
		known[normCompany(c)] = true
	}
	wrote := map[string]*time.Time{}
	for _, m := range a.Replies() {
		if m.Kind != "application" || !answers(m.What) || m.At.IsZero() {
			continue
		}
		if at := m.At; wrote[m.JobID] == nil || at.Before(*wrote[m.JobID]) {
			wrote[m.JobID] = &at
		}
	}
	r := a.ranker()
	in := make([]insights.Job, 0, len(jobs))
	for _, j := range jobs {
		var missing []string
		decided := !slices.Contains([]string{store.StatusNew, store.StatusEvaluated, store.StatusSkipped}, j.Status)
		wants := decided || j.Status != store.StatusSkipped && (r.role(j.Title) >= 1 || j.Score != nil && *j.Score >= 4)
		for _, m := range strings.Split(j.Missing, ",") {
			if m = strings.TrimSpace(m); m != "" && wants {
				missing = append(missing, m)
			}
		}
		in = append(in, insights.Job{
			ID: j.ID, Company: j.Company, Title: j.Title, Level: j.Level, Source: j.Source, Status: j.Status,
			Score: j.Score, Match: j.Match, Missing: missing, PostedAt: j.PostedAt, AppliedAt: j.AppliedAt,
			Events: byJob[j.ID], Tailored: a.sentTailored(j.ID), Referral: known[normCompany(j.Company)],
			Remote: j.Remote, Wrote: wrote[j.ID],
		})
	}
	return insights.Compute(in, a.Now())
}

// answers tells whether an email of this kind is an answer to an application, and not only a
// receipt a machine sends.
func answers(kind string) bool {
	switch kind {
	case inbox.KindInterview, inbox.KindAssessment, inbox.KindOffer, inbox.KindRejection, inbox.KindDocuments:
		return true
	}
	return false
}

// ---------- email replies ----------

// MailSuggestion is an employer reply found in the user's email, matched to a tracked job.
// It is only a suggestion: the user accepts it to change the job's status.
type MailSuggestion struct {
	Key        string    `json:"key"` // for dismissing it
	JobID      string    `json:"job_id"`
	Company    string    `json:"company"`
	Title      string    `json:"title"`
	Current    string    `json:"current_status"`
	Suggested  string    `json:"suggested_status"`
	Kind       string    `json:"kind"`
	Confidence float64   `json:"confidence"`
	Evidence   string    `json:"evidence"`
	Subject    string    `json:"subject"`
	From       string    `json:"from"`
	Date       time.Time `json:"date"`
	// When an invitation names one day and time: that moment as written, and the zone it names.
	InterviewAt   *time.Time `json:"interview_at,omitempty"`
	InterviewZone string     `json:"interview_zone,omitempty"`
	InterviewMin  int        `json:"interview_minutes,omitempty"`
}

// MailConfig reads the email settings from ai-keys.env (never touchgrass.yml):
// TOUCHGRASS_IMAP_USER, TOUCHGRASS_IMAP_PASSWORD (an app password), optional TOUCHGRASS_IMAP_HOST.
func (a *App) MailConfig() (inbox.Config, error) {
	cfg := inbox.Config{User: a.Key("TOUCHGRASS_IMAP_USER"), Password: a.Key("TOUCHGRASS_IMAP_PASSWORD"), Host: a.Key("TOUCHGRASS_IMAP_HOST")}
	cfg.Renew = func(p string) {
		// Only in place of the one this check began with: the user may have disconnected meanwhile.
		note := ""
		if done, err := SwapKey(a.WS.Keys(), "TOUCHGRASS_IMAP_PASSWORD", cfg.Password, p); err != nil {
			note = err.Error()
		} else if done {
			a.Reload()
		}
		a.DB.SetKV("mail:renew", note)
	}
	if cfg.Host == "" {
		cfg.Host = inbox.HostFor(cfg.User)
	}
	if p, err := strconv.Atoi(a.Key("TOUCHGRASS_IMAP_PORT")); err == nil {
		cfg.Port = p
	}
	if cfg.User == "" || cfg.Password == "" {
		return cfg, errors.New("your mailbox is not connected yet. Connect it under Settings, Email and alerts (or put TOUCHGRASS_IMAP_USER and TOUCHGRASS_IMAP_PASSWORD, an app password, into ai-keys.env)")
	}
	if cfg.Host == "" {
		return cfg, errors.New("can't tell your mail server from " + cfg.User + ": add TOUCHGRASS_IMAP_HOST to ai-keys.env")
	}
	return cfg, nil
}

// CheckMail reads recent email (read-only) and suggests status changes for tracked jobs.
// With file set, it reads an exported .mbox / .eml file or folder instead of a mail server.
func (a *App) CheckMail(ctx context.Context, file string) ([]MailSuggestion, error) {
	var msgs, sent []inbox.Message
	var err error
	if file != "" {
		msgs, err = inbox.ReadFile(file)
		msgs, sent = a.splitSent(msgs)
	} else {
		cfg, cerr := a.MailConfig()
		if cerr != nil {
			return nil, cerr
		}
		msgs, sent, err = inbox.FetchWithSent(ctx, cfg)
	}
	if err != nil {
		return nil, err
	}
	a.DB.SetKV("mail:last", a.Now().UTC().Format(time.RFC3339))
	a.importAlerts(msgs)
	return a.readMail(msgs, sent), nil
}

// splitSent separates the user's own messages in an export of a whole mailbox.
func (a *App) splitSent(msgs []inbox.Message) (received, sent []inbox.Message) {
	mine := []string{a.Settings().Candidate.Email, a.Key("TOUCHGRASS_IMAP_USER")}
	for _, m := range msgs {
		if m.From != "" && slices.ContainsFunc(mine, func(s string) bool { return s != "" && sameMailbox(s, m.From) }) {
			sent = append(sent, m)
		} else {
			received = append(received, m)
		}
	}
	return received, sent
}

// keepMail stores what replies suggest, so the home page still shows them after a restart.
func (a *App) keepMail(sug []MailSuggestion) {
	have := map[string]bool{}
	for _, m := range sug {
		have[m.Key] = true
	}
	for _, m := range a.PendingMail() {
		if !have[m.Key] {
			sug = append(sug, m)
		}
	}
	if b, err := json.Marshal(sug); err == nil {
		a.DB.SetKV("mail:pending", string(b))
	}
}

// PendingMail lists the replies the user has not said yes or no to.
func (a *App) PendingMail() []MailSuggestion {
	var all []MailSuggestion
	out := []MailSuggestion{} // never null: the dashboard goes through it
	json.Unmarshal([]byte(a.DB.KV("mail:pending")), &all)
	for _, m := range all {
		if a.DB.KV(m.Key) != "" {
			continue // handled
		}
		if j, err := a.DB.Get(m.JobID); err != nil || j.Status == m.Suggested || rank(m.Suggested) < rank(j.Status) {
			continue // the job is gone, or already there
		}
		out = append(out, m)
	}
	return out
}

// suggest matches classified replies to jobs the user applied to. The second list has every
// reply, also those that change nothing.
func (a *App) suggest(msgs []inbox.Message) ([]MailSuggestion, []Reply) {
	tracked, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusApplied, store.StatusInterview, store.StatusOffer, store.StatusEvaluated, store.StatusShortlisted}})
	byCompany := map[string][]store.Job{}
	var names []string
	for _, j := range tracked {
		if _, ok := byCompany[j.Company]; !ok {
			names = append(names, j.Company)
		}
		byCompany[j.Company] = append(byCompany[j.Company], j)
	}
	var out []MailSuggestion
	var replies []Reply
	asked := map[string]bool{} // one question per job and stage: the newest message
	texts := map[string]string{}
	for _, m := range msgs {
		texts[m.MessageID] = m.Subject + "\n" + m.Text
	}
	for _, r := range inbox.Scan(msgs, names) {
		next := inbox.StatusFor(r.Kind)
		jobs := byCompany[r.Company]
		if len(jobs) == 0 {
			continue
		}
		// The most advanced job at that company is the one the reply is most likely about.
		sort.Slice(jobs, func(i, k int) bool { return rank(jobs[i].Status) > rank(jobs[k].Status) })
		j := jobs[0]
		if len(jobs) > 1 { // several jobs there: the one the message names, when it names exactly one
			if named := namedIn(jobs, texts[r.MessageID]); named != nil {
				j = *named
			}
		}
		if r.Kind == inbox.KindReceived && a.confirmByEmail(j.ID, r.Date) {
			j.Status = store.StatusApplied
		}
		key := "mail:" + j.ID + ":" + r.Kind + ":" + r.MessageID
		wrong := a.DB.KV(key) == wrongReply
		if wrong {
			continue
		}
		if rank(j.Status) >= rank(store.StatusApplied) || next != "" && next != store.StatusApplied {
			replies = append(replies, Reply{Key: key, Kind: "application", JobID: j.ID, Company: j.Company, Title: j.Title, What: r.Kind,
				Text: r.Evidence, Subject: r.Subject, From: r.From, At: r.Date})
		}
		if next == "" || j.Status == next || rank(next) < rank(j.Status) { // rejected ranks highest, so it always shows
			continue // nothing new to suggest
		}
		if a.DB.KV(key) != "" {
			continue // dismissed or accepted before
		}
		if asked[j.ID+next] {
			continue
		}
		asked[j.ID+next] = true
		var when *time.Time
		zone, long := "", 0
		if r.Kind == inbox.KindInterview {
			if at, z, ok := inbox.When(texts[r.MessageID], a.Now(), a.Now().Location()); ok {
				when, zone, long = &at, z, inbox.Minutes(texts[r.MessageID])
			}
		}
		out = append(out, MailSuggestion{InterviewAt: when, InterviewZone: zone, InterviewMin: long, Key: key, JobID: j.ID, Company: j.Company, Title: j.Title, Current: j.Status,
			Suggested: next, Kind: r.Kind, Confidence: r.Confidence, Evidence: r.Evidence, Subject: r.Subject, From: r.From, Date: r.Date})
	}
	return out, replies
}

// namedIn returns the only job whose title stands in the text, longest title first; nil when unsure.
func namedIn(jobs []store.Job, text string) *store.Job {
	plain := func(s string) string { return " " + strings.Join(words(s), " ") + " " }
	text = plain(text)
	var hit *store.Job
	for i := range jobs {
		t := plain(jobs[i].Title)
		if len(strings.TrimSpace(t)) < 4 || !strings.Contains(text, t) {
			continue
		}
		switch {
		case hit == nil || strings.Contains(t, plain(hit.Title)) && t != plain(hit.Title):
			hit = &jobs[i]
		case strings.Contains(plain(hit.Title), t) && t != plain(hit.Title):
		default:
			return nil // two different titles, or two postings with the same one
		}
	}
	return hit
}

// DismissMail remembers a suggestion was handled so it isn't shown again.
func (a *App) DismissMail(key string) error {
	if !strings.HasPrefix(key, "mail:") {
		return errors.New("not a mail suggestion")
	}
	return a.DB.SetKV(key, a.Now().UTC().Format(time.RFC3339))
}

func rank(status string) int {
	return map[string]int{store.StatusNew: 0, store.StatusShortlisted: 1, store.StatusEvaluated: 2, store.StatusApplied: 3,
		store.StatusInterview: 4, store.StatusOffer: 5, store.StatusHired: 6, store.StatusRejected: 7}[status]
}

// ---------- visa sponsorship history ----------

func (a *App) visaDir() string { return filepath.Join(a.WS.StateDir(), "visa") }

// visaData loads the cached sponsor registers once. Nothing is fetched here.
func (a *App) visaData() *visa.DB {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.visa == nil {
		db, err := visa.Load(a.visaDir())
		if err != nil || db == nil {
			db = &visa.DB{}
		}
		a.visa = db
	}
	return a.visa
}

// VisaSources lists the sponsor data downloaded so far (empty until the user downloads it).
func (a *App) VisaSources() []visa.Source { return a.visaData().Sources }

// Visa says whether a company sponsored work visas before, from public government registers.
// It is history, not a promise that this job sponsors.
func (a *App) Visa(company string) []visa.Match {
	db := a.visaData()
	if db.Empty() {
		return nil
	}
	return db.Lookup(company)
}

// DownloadVisaData fetches the US H-1B employer data and the UK sponsor register (or the given countries).
// Only ever run when the user asks.
func (a *App) DownloadVisaData(ctx context.Context, countries []string) ([]visa.Source, error) {
	_, err := visa.Download(ctx, a.visaDir(), countries, nil)
	a.reloadVisa()
	return a.VisaSources(), err // loaded ones carry the employer counts
}

// ImportVisaData adds a CSV the user exported themselves (e.g. a newer H-1B year).
func (a *App) ImportVisaData(country, path, period string) (visa.Source, error) {
	src, err := visa.Import(a.visaDir(), country, path, period)
	a.reloadVisa()
	for _, s := range a.VisaSources() {
		if s.Country == src.Country && s.File == src.File {
			src = s
		}
	}
	return src, err
}

func (a *App) reloadVisa() {
	a.mu.Lock()
	a.visa = nil
	a.mu.Unlock()
}

// ---------- backup ----------

// Backup writes the workspace to a zip at dst, or to w when dst is "".
// API keys are left out unless includeKeys. The database is copied consistently while in use.
func (a *App) Backup(dst string, w io.Writer, includeKeys bool) (backup.Manifest, error) {
	opt := backup.Options{IncludeKeys: includeKeys, Now: a.Now(), Snapshot: func() (string, func(), error) {
		dir, err := os.MkdirTemp("", "touchgrass-backup-")
		if err != nil {
			return "", nil, err
		}
		p := filepath.Join(dir, "touchgrass.db")
		if err := a.DB.Snapshot(p); err != nil {
			os.RemoveAll(dir)
			return "", nil, err
		}
		return p, func() { os.RemoveAll(dir) }, nil
	}}
	if dst == "" {
		return backup.Export(a.WS.Root, w, opt)
	}
	return backup.ExportFile(a.WS.Root, dst, opt)
}

// confirmByEmail notes on a sent application that the company's "we received it" email arrived.
// It reports whether that settled an application the site had not confirmed.
func (a *App) confirmByEmail(jobID string, at time.Time) bool {
	for _, x := range a.Applications(jobID, "submitted", "unconfirmed") {
		if x.EmailSeen == nil {
			t := at.UTC()
			x.EmailSeen = &t
			if x.State == "unconfirmed" && at.After(x.Created.Add(-5*time.Minute)) { // the site never said so; the company's email does
				x.State, x.Reason, x.SubmittedAt, x.SubmittedBy = "submitted", "", &t, "touchgrass"
				a.rememberAnswers(x)
				a.saveApp(&x)
				a.SetStatus(jobID, store.StatusApplied, "applied through touchgrass, confirmed by email")
				return true
			}
			a.saveApp(&x)
		}
		return false
	}
	return false
}
