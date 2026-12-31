package app

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestAutoModeIsEarnedAndNarrow(t *testing.T) {
	a, now := homeApp(t)
	s := a.Settings()
	s.Apply.Mode, s.Apply.MinScore = "auto", 1
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	scored := func(company, title string, score float64) store.Job {
		j := put(t, a, company, title, "Lagos, Nigeria", "", 80, func(j *store.Job) { j.URL += "/" + strings.ReplaceAll(company+title, " ", "-") })
		if _, err := a.DB.SaveEvaluation(j.ID, score, "apply", "", "{}", now); err != nil {
			t.Fatal(err)
		}
		return j
	}
	best := scored("Acme", "Engineer A", 4.8)
	scored("Acme", "Engineer B", 4.7) // one per company
	scored("Weak", "Engineer", 3.0)   // under auto mode's own floor
	scored("Jobgether", "Engineer", 4.9)
	discarded := scored("Nope", "Engineer", 4.6)
	x := Application{ID: "d1", JobID: discarded.ID, State: "discarded"}
	a.saveApp(&x)
	applied := scored("Globex", "Old role", 4.5)
	a.DB.SetStatus(applied.ID, store.StatusApplied, "", now)
	scored("Globex", "New role", 4.5) // applied there this month

	if c := a.AutoCandidates(); len(c) != 1 || c[0].ID != best.ID {
		t.Fatalf("candidates: %+v", c)
	}
	if _, err := a.AutoApply(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "0 so far") {
		t.Fatalf("locked until the user has sent some: %v", err)
	}
	for i := range autoAfter + 1 {
		at := now.Add(-48 * time.Hour)
		x := Application{ID: fmt.Sprint("s", i), JobID: applied.ID, State: "submitted", SubmittedAt: &at, Auto: i == 0}
		a.saveApp(&x)
		if locked := a.AutoLocked() != ""; locked != (i < autoAfter) {
			t.Fatalf("after %d sent (the first by auto mode): locked %v", i+1, locked)
		}
	}
}

func TestAutoModeHoldsAnswersNothingBacksUp(t *testing.T) {
	x := Application{Answers: []apply.Answer{{Source: "profile"}, {Source: "cv (AI)", Evidence: "Built a Go service"}}}
	if why := unread(x); why != "" {
		t.Errorf("backed by the CV: %s", why)
	}
	x.Answers = append(x.Answers, apply.Answer{Field: apply.Field{Label: "Why us?"}, Source: "cv (AI)"})
	if why := unread(x); !strings.Contains(why, "Why us?") {
		t.Errorf("an unbacked answer waits: %q", why)
	}
}
