package insights

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func days(n int) time.Time { return now.AddDate(0, 0, -n) }

// app builds an applied job: posted and applied n days ago, with an optional reply.
func app(id string, appliedDaysAgo int, outcome string, replyAfter int) Job {
	j := Job{ID: id, Company: "Co" + id, Title: "Engineer", Level: "entry", Source: "greenhouse", Status: "applied",
		AppliedAt: ptr(days(appliedDaysAgo)), Events: []Event{{At: days(appliedDaysAgo), To: "applied"}}}
	if outcome != "" {
		j.Status = outcome
		j.Events = append(j.Events, Event{At: days(appliedDaysAgo - replyAfter), To: outcome})
	}
	return j
}

func TestFunnelAndRates(t *testing.T) {
	jobs := []Job{
		{ID: "a", Status: "new"},
		{ID: "b", Status: "evaluated", Score: ptr(4.2)},
		app("c", 10, "interview", 4),
		app("d", 30, "rejected", 6),
		app("e", 40, "", 0),           // ghosted
		app("f", 5, "", 0),            // waiting
		app("g", 20, "offer", 10),     // offer
		{ID: "h", Status: "rejected"}, // from an imported tracker that gives only the end: it was an application
	}
	r := Compute(jobs, now)
	if r.Total != 8 || r.Applied != 6 || r.Interviews != 2 || r.Offers != 1 || r.Responses != 4 {
		t.Fatalf("counts: %+v", r)
	}
	if r.Ghosted != 1 || r.Waiting != 1 {
		t.Fatalf("ghosted %d waiting %d", r.Ghosted, r.Waiting)
	}
	if r.ReplyRate != 0.667 || r.InterviewRate != 0.333 {
		t.Fatalf("rates %v %v", r.ReplyRate, r.InterviewRate)
	}
	if r.MedianReplyDays != 6 {
		t.Fatalf("median reply days %v", r.MedianReplyDays)
	}
	names := []string{}
	for _, s := range r.Funnel {
		names = append(names, fmt.Sprintf("%s=%d", s.Name, s.Count))
	}
	if got := strings.Join(names, " "); got != "Found=8 Scored=1 Applied=6 Interview=2 Offer=1 Hired=0" {
		t.Fatalf("funnel %s", got)
	}
	if r.Funnel[2].Conversion != 0.75 || r.Funnel[3].Conversion != 0.333 {
		t.Fatalf("interview conversion %v", r.Funnel[3].Conversion)
	}
	if len(r.Findings) != 1 || !strings.Contains(r.Findings[0].Text, "Not enough applications") {
		t.Fatalf("few applications should give no conclusions: %+v", r.Findings)
	}
}

func TestFindings(t *testing.T) {
	var jobs []Job
	// 10 tailored, fresh, high-scored: 5 interviews
	for i := 0; i < 10; i++ {
		j := app(fmt.Sprint("t", i), 30, "", 0)
		if i < 5 {
			j = app(fmt.Sprint("t", i), 30, "interview", 5)
		}
		j.Tailored, j.Score, j.PostedAt = true, ptr(4.5), ptr(days(31))
		j.Missing = []string{"Kubernetes", "Go"}
		jobs = append(jobs, j)
	}
	// 10 base CV, stale, low-scored: 1 rejection, the rest silent
	for i := 0; i < 10; i++ {
		j := app(fmt.Sprint("b", i), 30, "", 0)
		if i == 0 {
			j = app("b0", 30, "rejected", 8)
		}
		j.Score, j.PostedAt, j.Level = ptr(3.1), ptr(days(60)), "senior"
		j.Missing = []string{"Kubernetes"}
		jobs = append(jobs, j)
	}
	// 5 senior applications that all got rejected
	for i := 0; i < 5; i++ {
		j := app(fmt.Sprint("s", i), 25, "rejected", 3)
		j.Level, j.Score = "senior", ptr(3.0)
		jobs = append(jobs, j)
	}
	r := Compute(jobs, now)
	text := ""
	for _, f := range r.Findings {
		text += f.Kind + ": " + f.Text + "\n"
	}
	for _, want := range []string{
		"do-more: Tailored CVs led to interviews 50% of the time, your base CV 0%",
		"do-more: Applying within 3 days of posting led to interviews 50%",
		"do-more: Jobs scored 4 or higher led to interviews 50% of the time",
		"do-less: 15 senior-level applications, no interviews",
		"do-more: Kubernetes is missing from your CV",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing finding %q in:\n%s", want, text)
		}
	}
	if r.Calibration.Interviewed != 5 || r.Calibration.Rejected != 6 || !strings.Contains(r.Calibration.Verdict, "works for you") {
		t.Fatalf("calibration %+v", r.Calibration)
	}
	if r.LearnNext[0].Name != "Kubernetes" || r.LearnNext[0].Jobs != 20 {
		t.Fatalf("learn next %+v", r.LearnNext)
	}
	if len(r.Rejections) == 0 || r.Rejections[0].Key != "senior" {
		t.Fatalf("rejections %+v", r.Rejections)
	}
}

func TestSmallGroupsAreNotCompared(t *testing.T) {
	var jobs []Job
	for i := 0; i < 8; i++ {
		j := app(fmt.Sprint(i), 30, "", 0)
		j.Tailored = i < 2 // only 2 tailored: too few to compare
		if i < 2 {
			j = app(fmt.Sprint(i), 30, "interview", 2)
			j.Tailored = true
		}
		jobs = append(jobs, j)
	}
	for _, f := range Compute(jobs, now).Findings {
		if strings.Contains(f.Text, "Tailored") {
			t.Fatalf("compared a group of 2: %s", f.Text)
		}
	}
}

func TestWeeks(t *testing.T) {
	jobs := []Job{app("a", 1, "interview", 1), app("b", 8, "", 0), app("c", 200, "", 0)}
	w := Compute(jobs, now).Weeks
	if len(w) != 12 || w[11].Applied != 1 || w[11].Interviews != 1 || w[10].Applied != 1 {
		t.Fatalf("weeks %+v", w)
	}
	total := 0
	for _, x := range w {
		total += x.Applied
	}
	if total != 2 {
		t.Fatalf("old application should fall outside the 12 weeks: %d", total)
	}
	if w[11].Start != "2026-12-14" {
		t.Fatalf("week start %s", w[11].Start)
	}
}

func TestEmpty(t *testing.T) {
	r := Compute(nil, now)
	if r.Total != 0 || len(r.Funnel) != 6 || len(r.Findings) != 1 {
		t.Fatalf("%+v", r)
	}
}
