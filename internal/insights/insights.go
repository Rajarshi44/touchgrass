// Package insights turns a job search's history into plain answers: how far
// applications get, what gets replies, whether the fit score predicts
// interviews, and which missing skills keep coming up.
//
// It is pure computation over a small Job type (no database import), and it
// says "not enough data yet" rather than drawing conclusions from a handful
// of applications.
package insights

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Event is one status change.
type Event struct {
	At time.Time `json:"at"`
	To string    `json:"to"`
}

// Job is what insights needs to know about one posting.
type Job struct {
	ID        string     `json:"id"`
	Company   string     `json:"company"`
	Title     string     `json:"title"`
	Level     string     `json:"level"`  // intern, entry, mid, senior…
	Source    string     `json:"source"` // greenhouse, lever, manual, simplify…
	Status    string     `json:"status"`
	Score     *float64   `json:"score,omitempty"` // 1..5
	Match     *int       `json:"match,omitempty"` // 0..100 local tech match
	Missing   []string   `json:"missing,omitempty"`
	PostedAt  *time.Time `json:"posted_at,omitempty"`
	AppliedAt *time.Time `json:"applied_at,omitempty"`
	Events    []Event    `json:"events,omitempty"`
	Tailored  bool       `json:"tailored,omitempty"` // a tailored CV was written for it
	Referral  bool       `json:"referral,omitempty"` // the user knows someone there
	Remote    bool       `json:"remote,omitempty"`
	Wrote     *time.Time `json:"wrote,omitempty"` // when an email from them came, read or not yet settled
}

// Pipeline stages in order. Terminal states (rejected, withdrawn, skipped,
// closed) keep whatever stage the job had reached before.
var stageRank = map[string]int{"new": 0, "shortlisted": 1, "evaluated": 2, "applied": 3, "interview": 4, "offer": 5, "hired": 6}

// MinGroup is the fewest applications a group needs before it is compared.
const MinGroup = 5

// GhostAfter is how long an application waits without any reply before it counts as ghosted.
const GhostAfter = 21 * 24 * time.Hour

// Report is the full set of insights.
type Report struct {
	Total           int     `json:"total"`
	Funnel          []Stage `json:"funnel"`
	Applied         int     `json:"applied"`
	Responses       int     `json:"responses"`  // any reply after applying: interview, offer or rejection
	Interviews      int     `json:"interviews"` // reached interview or beyond
	Offers          int     `json:"offers"`
	Ghosted         int     `json:"ghosted"` // no reply after GhostAfter
	Waiting         int     `json:"waiting"` // applied recently, no reply yet
	ReplyRate       float64 `json:"reply_rate"`
	InterviewRate   float64 `json:"interview_rate"`
	MedianReplyDays float64 `json:"median_reply_days"` // applied → first reply; 0 when unknown

	BySource    []Group `json:"by_source"`
	ByLevel     []Group `json:"by_level"`
	ByScore     []Group `json:"by_score"`
	ByMatch     []Group `json:"by_match"`
	ByFreshness []Group `json:"by_freshness"` // posting age when applied
	ByTailored  []Group `json:"by_tailored"`
	ByReferral  []Group `json:"by_referral"`

	Rejections []Group `json:"rejections"` // where rejections come from (by level and score band)

	Calibration Calibration `json:"calibration"`
	Weeks       []Week      `json:"weeks"` // last 12 weeks, oldest first
	LearnNext   []Skill     `json:"learn_next"`
	Findings    []Finding   `json:"findings"`
}

// Stage is one funnel step.
type Stage struct {
	Name       string  `json:"name"`
	Count      int     `json:"count"`
	Conversion float64 `json:"conversion"` // share of the previous stage that got here (Applied: of all found)
}

// Group is one slice of applications.
type Group struct {
	Dimension     string  `json:"dimension"`
	Key           string  `json:"key"`
	Applied       int     `json:"applied"`
	Responses     int     `json:"responses"`
	Interviews    int     `json:"interviews"`
	Rejected      int     `json:"rejected"`
	ReplyRate     float64 `json:"reply_rate"`
	InterviewRate float64 `json:"interview_rate"`
	Enough        bool    `json:"enough"` // at least MinGroup applications
}

// Calibration compares the fit score of jobs that led to interviews with those that ended in rejection.
type Calibration struct {
	InterviewedAvg float64 `json:"interviewed_avg"`
	RejectedAvg    float64 `json:"rejected_avg"`
	Interviewed    int     `json:"interviewed"`
	Rejected       int     `json:"rejected"`
	Verdict        string  `json:"verdict"`
}

// Week is activity in one ISO week.
type Week struct {
	Start      string `json:"start"` // Monday, YYYY-MM-DD
	Applied    int    `json:"applied"`
	Responses  int    `json:"responses"`
	Interviews int    `json:"interviews"`
}

// Skill is a technology postings ask for that the CV does not show.
type Skill struct {
	Name       string `json:"name"`
	Jobs       int    `json:"jobs"`        // postings asking for it
	StrongJobs int    `json:"strong_jobs"` // of those, ones scored 4+ or applied to
}

// Finding is one plain-language conclusion.
type Finding struct {
	Kind string `json:"kind"` // do-more, do-less, watch, info
	Text string `json:"text"`
}

type facts struct {
	j           Job
	maxStage    int
	applied     bool
	appliedAt   time.Time
	interviewed bool
	offered     bool
	rejected    bool // rejected after applying
	responded   bool
	scored      bool
	firstReply  time.Time
}

func analyse(j Job) facts {
	f := facts{j: j, maxStage: stageRank[j.Status], scored: j.Score != nil || j.Status == "evaluated"}
	rejectedEver := j.Status == "rejected"
	for _, e := range j.Events {
		if r, ok := stageRank[e.To]; ok && r > f.maxStage {
			f.maxStage = r
		}
		if e.To == "applied" && f.appliedAt.IsZero() {
			f.appliedAt = e.At
		}
		if e.To == "rejected" {
			rejectedEver = true
		}
		if e.To == "evaluated" {
			f.scored = true
		}
	}
	if j.AppliedAt != nil {
		f.appliedAt = *j.AppliedAt
	}
	rejectedEver = rejectedEver || j.Status == "rejected"
	f.scored = f.scored && j.Score != nil // a job brought in from elsewhere passes that stage without a score
	// Nobody is rejected without having applied: a tracker from elsewhere may give only the end.
	f.applied = f.maxStage >= stageRank["applied"] || !f.appliedAt.IsZero() || rejectedEver
	if f.applied && f.maxStage < stageRank["applied"] {
		f.maxStage = stageRank["applied"]
	}
	f.interviewed = f.maxStage >= stageRank["interview"]
	f.offered = f.maxStage >= stageRank["offer"]
	f.rejected = f.applied && rejectedEver
	f.responded = f.interviewed || f.rejected
	for _, e := range j.Events {
		if e.To == "interview" || e.To == "offer" || e.To == "hired" || e.To == "rejected" {
			if !f.appliedAt.IsZero() && e.At.Before(f.appliedAt) {
				continue
			}
			if f.firstReply.IsZero() || e.At.Before(f.firstReply) {
				f.firstReply = e.At
			}
		}
	}
	if w := j.Wrote; w != nil && !w.Before(f.appliedAt) { // the day it came, not the day it was ticked off
		f.responded = true
		if f.firstReply.IsZero() || w.Before(f.firstReply) {
			f.firstReply = *w
		}
	}
	return f
}

func rate(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return math.Round(float64(n)/float64(d)*1000) / 1000
}

// Compute builds the report. now anchors "ghosted" and the weekly view.
func Compute(jobs []Job, now time.Time) Report {
	r := Report{Total: len(jobs)}
	fs := make([]facts, len(jobs))
	for i, j := range jobs {
		fs[i] = analyse(j)
	}
	scored := 0
	var replyDays []float64
	for _, f := range fs {
		if f.scored {
			scored++
		}
		if !f.applied {
			continue
		}
		r.Applied++
		if f.responded {
			r.Responses++
		}
		if f.interviewed {
			r.Interviews++
		}
		if f.offered {
			r.Offers++
		}
		if !f.responded && f.j.Status == "applied" && !f.appliedAt.IsZero() {
			if now.Sub(f.appliedAt) > GhostAfter {
				r.Ghosted++
			} else {
				r.Waiting++
			}
		}
		if !f.firstReply.IsZero() && !f.appliedAt.IsZero() {
			replyDays = append(replyDays, f.firstReply.Sub(f.appliedAt).Hours()/24)
		}
	}
	hired := 0
	for _, f := range fs {
		if f.maxStage >= stageRank["hired"] {
			hired++
		}
	}
	counts := []struct {
		name string
		n    int
	}{{"Found", r.Total}, {"Scored", scored}, {"Applied", r.Applied}, {"Interview", r.Interviews}, {"Offer", r.Offers}, {"Hired", hired}}
	for i, c := range counts {
		s := Stage{Name: c.name, Count: c.n}
		if i > 0 {
			from := counts[i-1].n
			if c.name == "Applied" {
				from = r.Total // a job can be applied to without a score, so "of the scored" would pass 100%
			}
			s.Conversion = rate(c.n, from)
		}
		r.Funnel = append(r.Funnel, s)
	}
	r.ReplyRate = rate(r.Responses, r.Applied)
	r.InterviewRate = rate(r.Interviews, r.Applied)
	r.MedianReplyDays = median(replyDays)

	r.BySource = groupBy(fs, "source", func(f facts) string { return orUnknown(f.j.Source) })
	r.ByLevel = groupBy(fs, "level", func(f facts) string { return orUnknown(f.j.Level) })
	r.ByScore = groupBy(fs, "score", func(f facts) string { return scoreBand(f.j.Score) })
	r.ByMatch = groupBy(fs, "match", func(f facts) string { return matchBand(f.j.Match) })
	r.ByFreshness = groupBy(fs, "freshness", func(f facts) string { return freshness(f) })
	r.ByTailored = groupBy(fs, "tailored", func(f facts) string { return yesNo(f.j.Tailored, "tailored CV", "base CV") })
	r.ByReferral = groupBy(fs, "referral", func(f facts) string { return yesNo(f.j.Referral, "knew someone", "cold") })
	for _, g := range append(append([]Group{}, r.ByLevel...), r.ByScore...) {
		if g.Rejected > 0 {
			r.Rejections = append(r.Rejections, g)
		}
	}
	sort.SliceStable(r.Rejections, func(a, b int) bool { return r.Rejections[a].Rejected > r.Rejections[b].Rejected })

	r.Calibration = calibrate(fs)
	r.Weeks = weeks(fs, now)
	r.LearnNext = learnNext(fs)
	r.Findings = findings(r)
	return r
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown"
	}
	return strings.ToLower(s)
}

func yesNo(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func scoreBand(s *float64) string {
	switch {
	case s == nil:
		return "unscored"
	case *s >= 4.5:
		return "4.5–5"
	case *s >= 4:
		return "4–4.4"
	case *s >= 3:
		return "3–3.9"
	}
	return "under 3"
}

func matchBand(m *int) string {
	switch {
	case m == nil:
		return "unknown"
	case *m >= 70:
		return "70%+"
	case *m >= 40:
		return "40–69%"
	}
	return "under 40%"
}

func freshness(f facts) string {
	if f.j.PostedAt == nil || f.appliedAt.IsZero() {
		return "unknown"
	}
	d := f.appliedAt.Sub(*f.j.PostedAt).Hours() / 24
	switch {
	case d <= 3:
		return "within 3 days"
	case d <= 14:
		return "4–14 days"
	}
	return "after 2 weeks"
}

func groupBy(fs []facts, dim string, key func(facts) string) []Group {
	m := map[string]*Group{}
	var order []string
	for _, f := range fs {
		if !f.applied {
			continue
		}
		k := key(f)
		g, ok := m[k]
		if !ok {
			g = &Group{Dimension: dim, Key: k}
			m[k] = g
			order = append(order, k)
		}
		g.Applied++
		if f.responded {
			g.Responses++
		}
		if f.interviewed {
			g.Interviews++
		}
		if f.rejected {
			g.Rejected++
		}
	}
	out := make([]Group, 0, len(order))
	for _, k := range order {
		g := m[k]
		g.ReplyRate = rate(g.Responses, g.Applied)
		g.InterviewRate = rate(g.Interviews, g.Applied)
		g.Enough = g.Applied >= MinGroup
		out = append(out, *g)
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Applied > out[b].Applied })
	return out
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	m := s[len(s)/2]
	if len(s)%2 == 0 {
		m = (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	return math.Round(m*10) / 10
}

func calibrate(fs []facts) Calibration {
	var c Calibration
	si, sr := 0.0, 0.0
	for _, f := range fs {
		if f.j.Score == nil || !f.applied {
			continue
		}
		switch {
		case f.interviewed:
			c.Interviewed++
			si += *f.j.Score
		case f.rejected:
			c.Rejected++
			sr += *f.j.Score
		}
	}
	if c.Interviewed > 0 {
		c.InterviewedAvg = math.Round(si/float64(c.Interviewed)*10) / 10
	}
	if c.Rejected > 0 {
		c.RejectedAvg = math.Round(sr/float64(c.Rejected)*10) / 10
	}
	switch {
	case c.Interviewed < 3 || c.Rejected < 3:
		c.Verdict = "Not enough interviews and rejections yet to tell whether the score predicts results."
	case c.InterviewedAvg-c.RejectedAvg >= 0.4:
		c.Verdict = fmt.Sprintf("The score works for you: jobs that led to interviews averaged %.1f, rejections %.1f.", c.InterviewedAvg, c.RejectedAvg)
	case c.RejectedAvg-c.InterviewedAvg >= 0.4:
		c.Verdict = fmt.Sprintf("The score runs backwards for you (interviews %.1f, rejections %.1f). Check the pay floor, level and location settings it scores against.", c.InterviewedAvg, c.RejectedAvg)
	default:
		c.Verdict = fmt.Sprintf("The score barely separates interviews (%.1f) from rejections (%.1f) so far; treat it as a rough filter.", c.InterviewedAvg, c.RejectedAvg)
	}
	return c
}

func mondayOf(t time.Time) time.Time {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	return t.AddDate(0, 0, -(wd - 1))
}

func weeks(fs []facts, now time.Time) []Week {
	start := mondayOf(now).AddDate(0, 0, -7*11)
	out := make([]Week, 12)
	for i := range out {
		out[i].Start = start.AddDate(0, 0, 7*i).Format("2006-01-02")
	}
	idx := func(t time.Time) int {
		if t.IsZero() || t.Before(start) {
			return -1
		}
		i := int(mondayOf(t.In(now.Location())).Sub(start).Hours() / (24 * 7))
		if i >= len(out) {
			return -1
		}
		return i
	}
	for _, f := range fs {
		if i := idx(f.appliedAt); f.applied && i >= 0 {
			out[i].Applied++
		}
		if i := idx(f.firstReply); i >= 0 {
			out[i].Responses++
		}
		for _, e := range f.j.Events {
			if e.To == "interview" {
				if i := idx(e.At); i >= 0 {
					out[i].Interviews++
				}
				break
			}
		}
	}
	return out
}

func learnNext(fs []facts) []Skill {
	m := map[string]*Skill{}
	for _, f := range fs {
		strong := f.applied || (f.j.Score != nil && *f.j.Score >= 4)
		seen := map[string]bool{}
		for _, s := range f.j.Missing {
			s = strings.TrimSpace(s)
			k := strings.ToLower(s)
			if k == "" || seen[k] {
				continue
			}
			seen[k] = true
			sk, ok := m[k]
			if !ok {
				sk = &Skill{Name: s}
				m[k] = sk
			}
			sk.Jobs++
			if strong {
				sk.StrongJobs++
			}
		}
	}
	out := make([]Skill, 0, len(m))
	for _, s := range m {
		if s.Jobs >= 2 {
			out = append(out, *s)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].StrongJobs != out[b].StrongJobs {
			return out[a].StrongJobs > out[b].StrongJobs
		}
		if out[a].Jobs != out[b].Jobs {
			return out[a].Jobs > out[b].Jobs
		}
		return out[a].Name < out[b].Name
	})
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

func pct(x float64) string { return fmt.Sprintf("%.0f%%", x*100) }

// compare looks for a real difference between two groups of one dimension.
func compare(groups []Group, better, worse string) (Group, Group, bool) {
	var a, b Group
	var okA, okB bool
	for _, g := range groups {
		if g.Key == better {
			a, okA = g, true
		}
		if g.Key == worse {
			b, okB = g, true
		}
	}
	if !okA || !okB || !a.Enough || !b.Enough {
		return a, b, false
	}
	return a, b, true
}

func differs(hi, lo float64) bool {
	return hi-lo >= 0.10 && (lo == 0 || hi/lo >= 1.5)
}

// surer reports whether a gap this wide would rarely come from luck alone: Fisher's exact
// test, one-sided, at one in ten. One interview more or less proves nothing.
func surer(k1, n1, k2, n2 int) bool {
	if n1 <= 0 || n2 <= 0 {
		return false
	}
	lf := func(n int) float64 { v, _ := math.Lgamma(float64(n) + 1); return v }
	choose := func(n, k int) float64 { return lf(n) - lf(k) - lf(n-k) }
	k, p := k1+k2, 0.0
	for i := k1; i <= min(k, n1); i++ {
		if k-i <= n2 {
			p += math.Exp(choose(n1, i) + choose(n2, k-i) - choose(n1+n2, k))
		}
	}
	return p <= 0.10
}

func times(hi, lo float64) string {
	if lo == 0 {
		return ""
	}
	x := hi / lo
	if x >= 1.95 {
		return fmt.Sprintf(" — %.0f× as often", math.Round(x))
	}
	return ""
}

func findings(r Report) []Finding {
	var out []Finding
	if r.Applied < 2*MinGroup {
		return []Finding{{Kind: "info", Text: fmt.Sprintf("Not enough applications yet to see patterns (%d so far; they start to show after about %d).", r.Applied, 2*MinGroup)}}
	}
	binary := []struct {
		groups     []Group
		hi, lo     string
		more, less string
	}{
		{r.ByTailored, "tailored CV", "base CV", "Tailored CVs led to interviews %s of the time, your base CV %s%s. Tailor every application you care about.", "Your base CV led to more interviews than tailored ones (%s vs %s). Check that tailoring is not stripping your strengths."},
		{r.ByReferral, "knew someone", "cold", "Applications where you knew someone led to interviews %s of the time, cold ones %s%s. Ask for referrals first.", ""},
		{r.ByFreshness, "within 3 days", "after 2 weeks", "Applying within 3 days of posting led to interviews %s of the time, after two weeks %s%s. Check new jobs often and apply early.", ""},
	}
	for _, b := range binary {
		a, c, ok := compare(b.groups, b.hi, b.lo)
		if !ok {
			continue
		}
		switch {
		// Interviews, not replies, measure what works: a rejection is a reply too.
		case differs(a.InterviewRate, c.InterviewRate) && surer(a.Interviews, a.Applied, c.Interviews, c.Applied):
			out = append(out, Finding{"do-more", fmt.Sprintf(b.more, pct(a.InterviewRate), pct(c.InterviewRate), times(a.InterviewRate, c.InterviewRate))})
		case b.less != "" && differs(c.InterviewRate, a.InterviewRate) && surer(c.Interviews, c.Applied, a.Interviews, a.Applied):
			out = append(out, Finding{"watch", fmt.Sprintf(b.less, pct(c.InterviewRate), pct(a.InterviewRate))})
		}
	}
	// high-score jobs vs low-score jobs
	var hi, lo Group
	for _, g := range r.ByScore {
		switch g.Key {
		case "4.5–5", "4–4.4":
			hi.Applied += g.Applied
			hi.Interviews += g.Interviews
		case "3–3.9", "under 3":
			lo.Applied += g.Applied
			lo.Interviews += g.Interviews
		}
	}
	if hi.Applied >= MinGroup && lo.Applied >= MinGroup {
		h, l := rate(hi.Interviews, hi.Applied), rate(lo.Interviews, lo.Applied)
		if differs(h, l) && surer(hi.Interviews, hi.Applied, lo.Interviews, lo.Applied) {
			out = append(out, Finding{"do-more", fmt.Sprintf("Jobs scored 4 or higher led to interviews %s of the time, lower-scored ones %s%s. Spend your applications on the 4+ jobs.", pct(h), pct(l), times(h, l))})
		} else if lo.Applied > hi.Applied {
			out = append(out, Finding{"info", "Most of your applications go to jobs scored under 4. That is fine while you explore, but the 4+ jobs are where the score expects you to win."})
		}
	}
	// a level that never leads to interviews while others do
	for _, g := range r.ByLevel {
		others := r.Interviews - g.Interviews
		if g.Enough && g.Interviews == 0 && others > 0 && (g.Rejected*2 >= g.Applied || g.Applied >= 2*MinGroup) {
			out = append(out, Finding{"do-less", fmt.Sprintf("%d %s-level applications, no interviews and %d rejections, while other levels got %d interviews. Shift toward the levels that reply.", g.Applied, g.Key, g.Rejected, others)})
		}
	}
	// best source
	var best *Group
	for i, g := range r.BySource {
		if g.Enough && (best == nil || g.ReplyRate > best.ReplyRate) {
			best = &r.BySource[i]
		}
	}
	if replied := func(g float64, n int) int { return int(math.Round(g * float64(n))) }; best != nil && differs(best.ReplyRate, r.ReplyRate) &&
		surer(replied(best.ReplyRate, best.Applied), best.Applied, replied(r.ReplyRate, r.Applied)-replied(best.ReplyRate, best.Applied), r.Applied-best.Applied) {
		out = append(out, Finding{"do-more", fmt.Sprintf("Jobs from %s reply most: %s, against %s overall.", best.Key, pct(best.ReplyRate), pct(r.ReplyRate))})
	}
	if r.Ghosted > 0 && r.Ghosted*3 >= r.Applied {
		out = append(out, Finding{"watch", fmt.Sprintf("%d of %d applications got no reply in 3 weeks. Silence is normal and says little about you; a short follow-up helps on the ones you care about.", r.Ghosted, r.Applied)})
	}
	if r.MedianReplyDays > 0 {
		out = append(out, Finding{"info", fmt.Sprintf("Replies take %.0f days at the median, so wait about that long before following up.", math.Max(1, r.MedianReplyDays))})
	}
	if len(r.LearnNext) > 0 && r.LearnNext[0].StrongJobs >= 3 {
		s := r.LearnNext[0]
		out = append(out, Finding{"do-more", fmt.Sprintf("%s is missing from your CV but asked for in %d jobs you scored well or applied to. If you know it, add it; if not, it is the skill to learn next.", s.Name, s.StrongJobs)})
	}
	if len(out) == 0 {
		out = append(out, Finding{"info", "No clear patterns yet: the differences are small enough to be luck. Keep going; patterns usually appear after 20–30 applications."})
	}
	return out
}
