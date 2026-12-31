package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/llm"
	"github.com/Rajarshi44/touchgrass/internal/perks"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Auto mode sends applications in the user's name without asking, and a bad one can cost
// them a company they wanted. So it has to be earned, and it stays narrow: these limits
// are not settings.
const (
	autoAfter    = 5                   // applications the user has read and sent, with their own press, before touchgrass may send alone
	autoPerDay   = 20                  // whatever daily_cap says
	autoMinScore = 3.5                 // whatever min_score says
	autoCompany  = 30 * 24 * time.Hour // one application per company in this time
)

// AutoLocked says why auto mode may not send yet, or "" when it may.
func (a *App) AutoLocked() string {
	n := 0
	for _, x := range a.Applications("", "submitted") {
		if !x.Auto && !x.Batch && !x.Tool {
			n++
		}
	}
	if n >= autoAfter {
		return ""
	}
	return fmt.Sprintf("Automatic mode starts once you have read and sent %d applications through touchgrass yourself (%d so far). Until then you approve each one", autoAfter, n)
}

// unread says why an application auto mode filled in has to be read by the user first.
func unread(x Application) string {
	for _, an := range x.Answers {
		if an.Source == "cv (AI)" && (an.Evidence == "" || an.Worded) {
			return "an AI wrote the answer to “" + an.Label + "” and nothing proves it word for word: read it before it goes"
		}
	}
	return ""
}

// tailorFor writes a CV for the job when it has none yet. Without one the general CV goes.
func (a *App) tailorFor(ctx context.Context, jobID string) {
	if a.Settings().Apply.AutoSameCV || a.DB.KV("doc:"+jobID+":cv") != "" {
		return
	}
	if _, err := a.Engine(); err != nil {
		return
	}
	if j, err := a.DB.Get(jobID); err != nil || a.sendCheck(ctx, j) != nil {
		return // it will not be sent, so nothing is spent on it
	}
	a.Write(ctx, jobID, "cv", "")
}

// AutoCandidates are the jobs auto mode would apply to now, best first: scored, high enough,
// posted by the employer, with nothing in the posting that speaks against it, never tried before,
// and one per company.
func (a *App) AutoCandidates() []store.Job {
	low := math.Max(a.Settings().Apply.MinScore, autoMinScore)
	jobs, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusEvaluated, store.StatusShortlisted, store.StatusNew}, MinScore: low, OpenOnly: true})
	sort.SliceStable(jobs, func(i, k int) bool { return *jobs[i].Score > *jobs[k].Score })
	company := func(name string) string { return store.Fingerprint(name, "") }
	recent := map[string]bool{}
	if len(jobs) > 0 {
		sent, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusApplied, store.StatusInterview, store.StatusOffer, store.StatusRejected}, Light: true})
		for _, j := range sent {
			if j.AppliedAt != nil && a.Now().Sub(*j.AppliedAt) < autoCompany {
				recent[company(j.Company)] = true
			}
		}
	}
	var out []store.Job
	for _, j := range jobs {
		if _, err := jobLink(j); err != nil || recent[company(j.Company)] || perks.Middleman(j.Company) {
			continue
		}
		// Sent, waiting for the user, failed or thrown away: what happens next is up to them.
		if len(a.Applications(j.ID)) > 0 {
			continue
		}
		// The score is an AI's opinion. A rule the posting states, a deadline that has passed, no pay
		// or a sign of fraud is not, and nobody is there to notice: those wait for the user.
		if len(a.Eligibility(j)) > 0 {
			continue
		}
		recent[company(j.Company)] = true
		out = append(out, j)
	}
	return out
}

// AutoApply applies to good matches when the apply mode is auto. It respects the
// daily cap, the weekly cap and rest days. First it scores the best new jobs, and before
// each application it writes a CV for the job, unless the settings say otherwise.
func (a *App) AutoApply(ctx context.Context, progress func(string)) (BatchResult, error) {
	if a.Settings().Apply.Mode != "auto" {
		return BatchResult{}, errors.New("apply mode is not auto (Settings → Applying)")
	}
	if why := a.AutoLocked(); why != "" {
		return BatchResult{}, errors.New(why)
	}
	if wb, err := a.Wellbeing(); err == nil {
		if wb.RestDay {
			return BatchResult{Skipped: []string{"rest day: nothing sent"}}, nil
		}
		if wb.WeeklyCap > 0 && wb.AppliedThisWeek >= wb.WeeklyCap {
			return BatchResult{Skipped: []string{"weekly cap reached: nothing sent"}}, nil
		}
	}
	dailyCap := a.Settings().Apply.DailyCap
	left := min(a.capLeft(), autoPerDay-(dailyCap-a.capLeft()))
	if left <= 0 {
		return BatchResult{Skipped: []string{ErrDailyCap.Error()}}, nil
	}
	if n := a.Settings().Apply.AutoScore; n > 0 {
		say := func(p string) {
			if progress != nil {
				progress("Scoring: " + p)
			}
		}
		if _, err := a.ScoreTop(ctx, n, say); err != nil && !errors.Is(err, llm.ErrNoEngine) {
			say(err.Error()) // jobs scored before can still be applied to
		}
	}
	var ids []string
	for _, j := range a.AutoCandidates() {
		if len(ids) == left {
			break
		}
		ids = append(ids, j.ID)
	}
	if len(ids) == 0 {
		return BatchResult{Skipped: []string{"no scored jobs above your minimum score to apply to"}}, nil
	}
	r, err := a.applyAll(ctx, ids, progress, true)
	if len(r.Sent)+len(r.Waiting) > 0 {
		var lines []string
		for _, x := range r.Sent {
			lines = append(lines, "Sent: "+x.Title+", "+x.Company)
		}
		for _, x := range r.Waiting {
			lines = append(lines, "Needs you: "+x.Title+", "+x.Company)
		}
		a.Notify(ctx, "touchgrass applied for you", strings.Join(lines, "\n"))
	}
	return r, err
}
