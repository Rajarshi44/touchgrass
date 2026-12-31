package wellbeing

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestWeekStart(t *testing.T) {
	sat := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) // Saturday
	if ws := WeekStart(sat); ws.Weekday() != time.Monday || ws.Day() != 14 {
		t.Fatal(ws)
	}
	mon := time.Date(2026, 12, 14, 0, 30, 0, 0, time.UTC)
	if WeekStart(mon).Day() != 14 {
		t.Fatal("monday is its own week start")
	}
}

func TestCapAndStreak(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.Local) // Friday
	for i := 0; i < 5; i++ {
		u := fmt.Sprintf("https://x/%d", i)
		db.UpsertScanned(store.Job{URL: u, Company: "C", Title: "T"}, now)
		db.SetStatus(store.JobID(u), store.StatusApplied, "", now.Add(time.Duration(i)*time.Minute))
	}
	for i := 0; i < 3; i++ {
		db.SetStatus(store.JobID(fmt.Sprintf("https://x/%d", i)), store.StatusRejected, "", now.Add(time.Hour+time.Duration(i)*time.Minute))
	}
	w := config.Wellbeing{WeeklyApplicationCap: 5, RejectionStreakBreak: 3}
	st, err := Compute(db, w, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if st.AppliedThisWeek != 5 || st.RejectionStreak != 3 || st.Level != "stop" || len(st.Nudges) != 2 {
		t.Fatalf("%+v", st)
	}
	// An interview breaks the streak.
	db.SetStatus(store.JobID("https://x/4"), store.StatusInterview, "", now.Add(3*time.Hour))
	st, _ = Compute(db, w, now.Add(4*time.Hour))
	if st.RejectionStreak != 0 {
		t.Fatalf("streak should reset after an interview: %+v", st)
	}
	rest := config.Wellbeing{RestDays: []string{"friday"}}
	if st, _ := Compute(db, rest, now); !st.RestDay || st.Level != "stop" {
		t.Fatalf("rest day: %+v", st)
	}
}
