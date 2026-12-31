package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/evaluate"
	"github.com/Rajarshi44/touchgrass/internal/llm"
	"github.com/Rajarshi44/touchgrass/internal/scan"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// ---------- next actions ----------

// Action is one thing worth doing now.
type Action struct {
	Kind  string     `json:"kind"` // evaluate, apply, followup, thankyou, scan, setup, rest
	Text  string     `json:"text"`
	JobID string     `json:"job_id,omitempty"`
	Job   *store.Job `json:"job,omitempty"`
}

// NextActions lists what to do next, most useful first.
func (a *App) NextActions(limit int) []Action {
	out := []Action{}
	if _, err := a.CV(); err != nil {
		out = append(out, Action{Kind: "setup", Text: "Add your CV to cv.md so touchgrass can score jobs for you."})
	}
	if _, err := a.Engine(); err != nil {
		out = append(out, Action{Kind: "setup", Text: "Connect an AI: add a key to ai-keys.env, install Claude Code / Codex / Gemini CLI, or use touchgrass from your AI tool via MCP."})
	}
	if st, err := a.Wellbeing(); err == nil && st.Level == "stop" {
		out = append(out, Action{Kind: "rest", Text: st.Nudges[0]})
	}
	if last := a.DB.LastScan(); last.IsZero() || a.Now().Sub(last) > 24*time.Hour {
		out = append(out, Action{Kind: "scan", Text: "Scan for new jobs (last scan: " + ago(last, a.Now()) + ")."})
	}
	apply, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusEvaluated}, OpenOnly: true, MinScore: 4.0, Order: "score", Limit: 5})
	for i := range apply {
		j := apply[i]
		out = append(out, Action{Kind: "apply", JobID: j.ID, Job: &j, Text: fmt.Sprintf("Apply to %s — %s (scored %.1f).", j.Company, j.Title, deref(j.Score))})
	}
	for _, f := range a.Followups() {
		f := f
		out = append(out, f)
	}
	if counts, _ := a.DB.Counts(); counts[store.StatusNew] > 0 {
		best, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusNew}, OpenOnly: true, Order: "match", Limit: 1})
		text := fmt.Sprintf("Review %d new job%s from your scans. Best local match first.", counts[store.StatusNew], plural(counts[store.StatusNew]))
		if len(best) == 1 && best[0].Match != nil {
			text = fmt.Sprintf("Review %d new job%s. Best tech match: %s — %s (%d%%).", counts[store.StatusNew], plural(counts[store.StatusNew]), best[0].Company, best[0].Title, *best[0].Match)
		}
		out = append(out, Action{Kind: "review", Text: text})
	}
	short, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusShortlisted}, OpenOnly: true, Limit: 3})
	for i := range short {
		j := short[i]
		out = append(out, Action{Kind: "evaluate", JobID: j.ID, Job: &j, Text: fmt.Sprintf("Score %s — %s, which you saved.", j.Company, j.Title)})
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func deref(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

func ago(t, now time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := now.Sub(t)
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}

// Followups finds applications waiting too long and interviews needing a thank-you.
func (a *App) Followups() []Action {
	out := []Action{}
	now := a.Now()
	applied, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusApplied}})
	wrote := map[string]bool{} // they answered, so "no reply yet" is not true
	for _, r := range a.Replies() {
		if r.Kind == "application" && r.What != inbox.KindReceived {
			wrote[r.JobID] = true
		}
	}
	for i := range applied {
		j := applied[i]
		if j.AppliedAt == nil || wrote[j.ID] {
			continue
		}
		days := int(now.Sub(*j.AppliedAt).Hours() / 24)
		key := "followup:" + j.ID
		if days >= 7 && a.DB.KV(key) == "" {
			out = append(out, Action{Kind: "followup", JobID: j.ID, Job: &j, Text: fmt.Sprintf("Follow up with %s: applied %d days ago, no reply yet.", j.Company, days)})
		}
	}
	interviews, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusInterview}})
	for i := range interviews {
		j := interviews[i]
		key := "thanks:" + j.ID
		if iv := a.Interview(j.ID); iv != nil && now.Before(iv.At) {
			continue // it hasn't happened yet
		}
		if a.Interview(j.ID) == nil {
			if a.DB.KV(key) == "" {
				out = append(out, Action{Kind: "interviewdate", JobID: j.ID, Job: &j, Text: fmt.Sprintf("When is your interview with %s? Add the day and it goes into your calendar.", j.Company)})
			}
			continue
		}
		if a.DB.KV(key) == "" {
			out = append(out, Action{Kind: "thankyou", JobID: j.ID, Job: &j, Text: fmt.Sprintf("Send a thank-you note to %s after your interview.", j.Company)})
		}
	}
	return append(out, a.reachFollowups()...)
}

// MarkFollowedUp hides the follow-up reminder for a job.
func (a *App) MarkFollowedUp(id string) error {
	j, err := a.DB.Get(id)
	if err != nil {
		return err
	}
	k := "followup:"
	if j.Status == store.StatusInterview {
		k = "thanks:"
	}
	return a.DB.SetKV(k+j.ID, a.Now().Format(time.RFC3339))
}

// ---------- referrals ----------

// Contact is a person from a LinkedIn connections export.
type Contact struct {
	Name     string `json:"name"`
	Company  string `json:"company"`
	Position string `json:"position"`
	URL      string `json:"url,omitempty"`
}

// ImportConnections copies a LinkedIn "Connections.csv" export into the workspace.
func (a *App) ImportConnections(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	cs, err := parseConnections(b)
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(filepath.Join(a.WS.StateDir(), "connections.csv"), b, 0o600); err != nil {
		return 0, err
	}
	return len(cs), nil
}

func parseConnections(b []byte) ([]Contact, error) {
	// LinkedIn exports start with a few "Notes:" lines before the header row.
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	start := 0
	for i, l := range lines {
		if strings.Contains(l, "First Name") && strings.Contains(l, "Company") {
			start = i
			break
		}
	}
	r := csv.NewReader(strings.NewReader(strings.Join(lines[start:], "\n")))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read the connections file: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.TrimSpace(h)] = i
	}
	get := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	var out []Contact
	for _, row := range rows[1:] {
		c := Contact{Name: strings.TrimSpace(get(row, "First Name") + " " + get(row, "Last Name")), Company: get(row, "Company"), Position: get(row, "Position"), URL: get(row, "URL")}
		if c.Company != "" {
			out = append(out, c)
		}
	}
	return out, nil
}

// Referrals returns the user's connections at a company (fuzzy company-name match).
func (a *App) Referrals(company string) []Contact {
	b, err := os.ReadFile(filepath.Join(a.WS.StateDir(), "connections.csv"))
	if err != nil {
		return nil
	}
	cs, _ := parseConnections(b)
	want := normCompany(company)
	if want == "" {
		return nil
	}
	var out []Contact
	for _, c := range cs {
		got := normCompany(c.Company)
		if got == want || (len(want) >= 4 && strings.HasPrefix(got, want)) || (len(got) >= 4 && strings.HasPrefix(want, got)) {
			out = append(out, c)
		}
	}
	return out
}

// ReferralMap lists, for every open job company, the people the user knows there.
func (a *App) ReferralMap() map[string][]Contact {
	out := map[string][]Contact{}
	jobs, _ := a.DB.List(store.Filter{OpenOnly: true, Statuses: []string{store.StatusNew, store.StatusShortlisted, store.StatusEvaluated, store.StatusApplied}})
	seen := map[string]bool{}
	for _, j := range jobs {
		if seen[j.Company] {
			continue
		}
		seen[j.Company] = true
		if cs := a.Referrals(j.Company); len(cs) > 0 {
			out[j.Company] = cs
		}
	}
	return out
}

func normCompany(s string) string {
	s = strings.ToLower(s)
	for _, suf := range []string{" inc.", " inc", " llc", " ltd.", " ltd", " limited", " private", " pvt", " corp.", " corporation", " gmbh", " technologies", " technology", " labs", " ai", ".com", ".io"} {
		s = strings.TrimSuffix(strings.TrimSpace(s), suf)
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---------- insights ----------

// Insights summarises the search.
type Insights struct {
	Counts       map[string]int `json:"counts"`
	Funnel       []FunnelStep   `json:"funnel"`
	ResponseRate float64        `json:"response_rate"`
	AvgScore     float64        `json:"avg_score"`
	ByVerdict    map[string]int `json:"by_verdict"`
	TopCompanies []NameCount    `json:"top_companies"`
	Usage        []store.Usage  `json:"usage"`
	LastScan     string         `json:"last_scan"`
	Report       any            `json:"report"` // insights.Report: what's working, skills to learn
}

// FunnelStep is one stage of the application funnel.
type FunnelStep struct {
	Stage string `json:"stage"`
	Count int    `json:"count"`
}

// NameCount pairs a name with a count.
type NameCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Insights computes search statistics.
func (a *App) Insights() Insights {
	in := Insights{ByVerdict: map[string]int{}}
	in.Counts, _ = a.DB.Counts()
	rep := a.Report() // one count for every place that shows it
	for _, f := range rep.Funnel {
		in.Funnel = append(in.Funnel, FunnelStep{f.Name, f.Count})
	}
	in.ResponseRate = rep.InterviewRate
	scored, _ := a.DB.List(store.Filter{MinScore: 0.1})
	sum := 0.0
	companies := map[string]int{}
	for _, j := range scored {
		sum += deref(j.Score)
		in.ByVerdict[j.Verdict]++
		companies[j.Company]++
	}
	if len(scored) > 0 {
		in.AvgScore = float64(int(sum/float64(len(scored))*10)) / 10
	}
	for k, v := range companies {
		in.TopCompanies = append(in.TopCompanies, NameCount{k, v})
	}
	sort.Slice(in.TopCompanies, func(i, j int) bool { return in.TopCompanies[i].Count > in.TopCompanies[j].Count })
	if len(in.TopCompanies) > 8 {
		in.TopCompanies = in.TopCompanies[:8]
	}
	in.Usage, _ = a.DB.UsageSince(a.Now().AddDate(0, -1, 0))
	in.LastScan = ago(a.DB.LastScan(), a.Now())
	in.Report = rep
	return in
}

// ---------- compare ----------

// Comparison is a side-by-side view of evaluated jobs.
type Comparison struct {
	Jobs []ComparedJob `json:"jobs"`
	Rows []string      `json:"rows"`
}

// ComparedJob is one column.
type ComparedJob struct {
	Job    store.Job      `json:"job"`
	Scores map[string]int `json:"scores"`
	Pay    string         `json:"pay"`
	Visa   string         `json:"visa"`
	Gaps   int            `json:"gaps"`
}

// Compare lines up evaluated jobs dimension by dimension.
func (a *App) Compare(ids []string) (Comparison, error) {
	var c Comparison
	for _, d := range evaluate.Dimensions {
		c.Rows = append(c.Rows, d.Label)
	}
	for _, id := range ids {
		j, err := a.DB.Get(id)
		if err != nil {
			return c, fmt.Errorf("%s: %w", id, err)
		}
		cj := ComparedJob{Job: j, Scores: map[string]int{}}
		if j.EvalJSON != "" {
			var r evaluate.Result
			if json.Unmarshal([]byte(j.EvalJSON), &r) == nil {
				for _, d := range evaluate.Dimensions {
					cj.Scores[d.Label] = r.Scores[d.Key].Score
				}
				cj.Pay = firstNonEmpty(r.Pay.Stated, r.Pay.Estimate)
				cj.Visa = r.Visa.Sponsorship
				cj.Gaps = len(r.Gaps)
			}
		}
		j.Report, j.Description, j.EvalJSON = "", "", ""
		cj.Job = j
		c.Jobs = append(c.Jobs, cj)
	}
	return c, nil
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

// ---------- public list export ----------

// ExportList writes a Markdown table of open jobs at the given levels (for a public
// "internships / new grad" list repo, refreshed by a scheduled scan).
func (a *App) ExportList(levels []string, title string) string {
	jobs, _ := a.DB.List(store.Filter{OpenOnly: true, Order: "recent"})
	want := map[string]bool{}
	for _, l := range levels {
		want[strings.TrimSpace(strings.ToLower(l))] = true
	}
	var b strings.Builder
	if title == "" {
		title = "Open internships and new-grad roles"
	}
	fmt.Fprintf(&b, "# %s\n\nUpdated %s by [touchgrass](https://github.com/Rajarshi44/touchgrass). Links go straight to each company's own job page.\n\n", title, a.Now().Format("2 Jan 2006"))
	b.WriteString("| Company | Role | Location | Posted |\n|---|---|---|---|\n")
	n := 0
	for _, j := range jobs {
		if len(want) > 0 && !want[j.Level] {
			continue
		}
		// Not for a public list: what the user added or tracked themselves, and freehire, which is
		// free for personal use only.
		if !strings.HasPrefix(j.URL, "http") || j.Source == "import" || j.Source == "manual" || j.Source == "freehire" {
			continue
		}
		posted := "—"
		if j.PostedAt != nil {
			posted = j.PostedAt.Format("2 Jan")
		}
		loc := j.Location
		if j.Remote && !strings.Contains(strings.ToLower(loc), "remote") {
			loc = strings.TrimSpace(loc + " (remote)")
		}
		fmt.Fprintf(&b, "| %s | [%s](%s) | %s | %s |\n", md(j.Company), md(j.Title), j.URL, md(loc), posted)
		n++
	}
	fmt.Fprintf(&b, "\n%d roles.\n", n)
	return b.String()
}

func md(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "/"), "\n", " ") }

// ---------- notifications ----------

// notify posts a short digest of new matches to any configured channel
// (NTFY_URL, DISCORD_WEBHOOK_URL, SLACK_WEBHOOK_URL, TELEGRAM_BOT_TOKEN + TELEGRAM_CHAT_ID in ai-keys.env).
func (a *App) notify(ctx context.Context, res scan.Result) {
	text := Digest(res, 10)
	if text == "" {
		return
	}
	a.Notify(ctx, "touchgrass: new jobs", text)
}

// Digest is a plain-text summary of new jobs from a scan.
func Digest(res scan.Result, max int) string {
	res.NewJobs = store.OnePerOpening(res.NewJobs)
	if len(res.NewJobs) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d new job%s match your search:\n", len(res.NewJobs), map[bool]string{true: "", false: "s"}[len(res.NewJobs) == 1])
	for i, j := range res.NewJobs {
		if i == max {
			fmt.Fprintf(&b, "…and %d more in touchgrass.\n", len(res.NewJobs)-max)
			break
		}
		fmt.Fprintf(&b, "• %s — %s (%s) %s\n", j.Company, j.Title, j.Location, j.URL)
	}
	return b.String()
}

// Notify sends a message to every configured channel and returns which ones worked.
func (a *App) Notify(ctx context.Context, title, text string) []string {
	var sent []string
	post := func(name, u, ctype string, body []byte, hdr map[string]string) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", ctype)
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := outbound.Client("notify", 20*time.Second).Do(req)
		if err != nil {
			return
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode < 300 {
			sent = append(sent, name)
		}
	}
	if u := a.Key("NTFY_URL"); u != "" {
		post("ntfy", u, "text/plain", []byte(text), map[string]string{"Title": title})
	}
	if u := a.Key("DISCORD_WEBHOOK_URL"); u != "" {
		b, _ := json.Marshal(map[string]string{"content": "**" + title + "**\n" + trimTo(text, 1900)})
		post("discord", u, "application/json", b, nil)
	}
	if u := a.Key("SLACK_WEBHOOK_URL"); u != "" {
		b, _ := json.Marshal(map[string]string{"text": "*" + title + "*\n" + text})
		post("slack", u, "application/json", b, nil)
	}
	if tok, chat := a.Key("TELEGRAM_BOT_TOKEN"), a.Key("TELEGRAM_CHAT_ID"); tok != "" && chat != "" {
		form := url.Values{"chat_id": {chat}, "text": {title + "\n" + trimTo(text, 3900)}, "disable_web_page_preview": {"true"}}
		post("telegram", "https://api.telegram.org/bot"+tok+"/sendMessage", "application/x-www-form-urlencoded", []byte(form.Encode()), nil)
	}
	return sent
}

func trimTo(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ---------- doctor ----------

// Check is one setup check.
type Check struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Info string `json:"info"`
}

// Doctor checks the workspace setup.
func (a *App) Doctor() []Check {
	var out []Check
	s := a.Settings()
	out = append(out, Check{"Workspace", true, a.WS.Root})
	if _, err := a.CV(); err != nil {
		out = append(out, Check{"CV", false, err.Error()})
	} else {
		out = append(out, Check{"CV", true, a.WS.CV()})
	}
	out = append(out, Check{"Your name", s.Candidate.Name != "", firstNonEmpty(s.Candidate.Name, "set candidate.name in touchgrass.yml")})
	cs := a.Companies()
	out = append(out, Check{"Companies", len(cs) > 0, fmt.Sprintf("%d boards in companies.yml", len(cs))})
	e, err := a.Engine()
	if err != nil {
		out = append(out, Check{"AI", false, err.Error()})
	} else {
		out = append(out, Check{"AI", true, e.Label() + " (" + e.Why + ")"})
	}
	if b := cv.FindBrowser(); b != "" {
		out = append(out, Check{"PDF printing", true, b})
	} else {
		out = append(out, Check{"PDF printing", false, cv.ErrNoBrowser.Error()})
	}
	gi, _ := os.ReadFile(filepath.Join(a.WS.Root, ".gitignore"))
	out = append(out, Check{"Keys kept private", strings.Contains(string(gi), "ai-keys.env"), "ai-keys.env is listed in .gitignore"})
	return out
}

// ProviderStatus lists every AI provider and whether it is set up (for the dashboard).
func (a *App) ProviderStatus() []map[string]any {
	var out []map[string]any
	for _, p := range llm.Providers {
		ready := false // local servers (ollama, lmstudio) aren't probed
		switch {
		case p.Name == "custom":
			ready = a.Key("AI_BASE_URL") != "" || a.Settings().AI.BaseURL != ""
		case p.NeedsKey:
			ready = a.Key(p.KeyEnv) != ""
		}
		out = append(out, map[string]any{"name": p.Name, "label": p.Label, "key": p.KeyEnv, "ready": ready, "local": !p.NeedsKey && p.Name != "custom", "model": p.Model})
	}
	for _, t := range llm.LocalTools {
		_, err := llm.LookPath(t.Name)
		out = append(out, map[string]any{"name": t.Name, "label": t.Name + " (installed AI tool, no key)", "ready": err == nil, "tool": true})
	}
	return out
}

// SaveSettings writes touchgrass.yml and reloads.
func (a *App) SaveSettings(s config.Settings) error {
	if err := config.SaveSettings(a.WS.Settings(), s); err != nil {
		return err
	}
	a.dropStarters(s.Search.Roles)
	return a.Reload()
}

var techRole = regexp.MustCompile(`(?i)engineer|developer|programmer|devops|software|data scien|machine learning|architect|product|designer`)

// dropStarters empties the list of companies a new workspace starts with, all of them in
// software, for someone who looks for other work. A list the user touched stays.
func (a *App) dropStarters(roles []string) {
	if len(roles) == 0 || slices.ContainsFunc(roles, techRole.MatchString) {
		return
	}
	if b, err := os.ReadFile(a.WS.Companies()); err == nil && string(b) == config.CompaniesTemplate {
		head, _, _ := strings.Cut(config.CompaniesTemplate, "companies:")
		os.WriteFile(a.WS.Companies(), []byte(head+"companies: []\n"), 0o644)
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
