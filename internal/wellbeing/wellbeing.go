// Package wellbeing keeps the job search humane: a weekly application cap, a nudge after a
// run of rejections, a daily time budget and rest days. It nudges; it never blocks.
package wellbeing

import (
	"fmt"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Status is the current state and what to say about it.
type Status struct {
	AppliedThisWeek int      `json:"applied_this_week"`
	WeeklyCap       int      `json:"weekly_cap"`
	RejectionStreak int      `json:"rejection_streak"`
	StreakBreak     int      `json:"streak_break"`
	MinutesToday    int      `json:"minutes_today"`
	DailyLimit      int      `json:"daily_limit"`
	RestDay         bool     `json:"rest_day"`
	Wins            []string `json:"wins"`
	Nudges          []string `json:"nudges"`
	Level           string   `json:"level"` // ok, nudge, stop
	Headline        string   `json:"headline"`
}

// WeekStart is Monday 00:00 local time of the week containing t.
func WeekStart(t time.Time) time.Time {
	wd := (int(t.Weekday()) + 6) % 7
	y, m, d := t.Date()
	return time.Date(y, m, d-wd, 0, 0, 0, 0, t.Location())
}

// Compute reads the database and settings and returns the wellbeing status.
func Compute(db *store.DB, w config.Wellbeing, now time.Time) (Status, error) {
	st := Status{WeeklyCap: w.WeeklyApplicationCap, StreakBreak: w.RejectionStreakBreak, DailyLimit: w.DailyMinutesLimit, Level: "ok", Wins: []string{}, Nudges: []string{}}
	week := WeekStart(now)
	events, err := db.Events("", week.AddDate(0, 0, -60))
	if err != nil {
		return st, err
	}
	interviews, offers := 0, 0
	for _, e := range events {
		if e.Kind != "status" || e.At.Before(week) {
			continue
		}
		switch e.To {
		case store.StatusApplied:
			st.AppliedThisWeek++
		case store.StatusInterview:
			interviews++
		case store.StatusOffer, store.StatusHired:
			offers++
		}
	}
	// Rejection streak: outcome events newest first, until something good happened.
	for _, e := range events {
		if e.Kind != "status" {
			continue
		}
		if e.To == store.StatusRejected {
			st.RejectionStreak++
			continue
		}
		if e.To == store.StatusInterview || e.To == store.StatusOffer || e.To == store.StatusHired {
			break
		}
	}
	secs, _ := db.SecondsOn(now.Format("2006-01-02"))
	st.MinutesToday = secs / 60
	today := strings.ToLower(now.Weekday().String())
	for _, d := range w.RestDays {
		if strings.ToLower(strings.TrimSpace(d)) == today {
			st.RestDay = true
		}
	}

	if st.AppliedThisWeek > 0 {
		st.Wins = append(st.Wins, fmt.Sprintf("%d application%s sent this week", st.AppliedThisWeek, plural(st.AppliedThisWeek)))
	}
	if interviews > 0 {
		st.Wins = append(st.Wins, fmt.Sprintf("%d interview%s this week", interviews, plural(interviews)))
	}
	if offers > 0 {
		st.Wins = append(st.Wins, fmt.Sprintf("%d offer%s this week 🎉", offers, plural(offers)))
	}

	if st.RestDay {
		st.Nudges = append(st.Nudges, "It's your rest day. The jobs will still be here tomorrow.")
		st.Level = "stop"
	}
	if w.WeeklyApplicationCap > 0 {
		switch {
		case st.AppliedThisWeek >= w.WeeklyApplicationCap:
			st.Nudges = append(st.Nudges, fmt.Sprintf("You've hit your cap of %d applications this week. Fewer, better applications beat volume: spend the time on follow-ups or rest.", w.WeeklyApplicationCap))
			st.Level = "stop"
		case st.AppliedThisWeek >= w.WeeklyApplicationCap*8/10:
			st.Nudges = append(st.Nudges, fmt.Sprintf("%d of %d applications used this week. Save the rest for your best matches.", st.AppliedThisWeek, w.WeeklyApplicationCap))
			st.Level = maxLevel(st.Level, "nudge")
		}
	}
	if w.RejectionStreakBreak > 0 && st.RejectionStreak >= w.RejectionStreakBreak {
		st.Nudges = append(st.Nudges, fmt.Sprintf("%d rejections in a row. That's the market, not your worth. Take a day off, then ask one person for feedback or a referral.", st.RejectionStreak))
		st.Level = maxLevel(st.Level, "nudge")
	}
	if w.DailyMinutesLimit > 0 && st.MinutesToday >= w.DailyMinutesLimit {
		st.Nudges = append(st.Nudges, fmt.Sprintf("You've spent %s on the job search today. Go outside. Seriously: touch grass.", hm(st.MinutesToday)))
		st.Level = "stop"
	}
	switch st.Level {
	case "stop":
		st.Headline = "Time for a break"
	case "nudge":
		st.Headline = "Pace yourself"
	default:
		st.Headline = "You're pacing well"
	}
	return st, nil
}

func maxLevel(a, b string) string {
	rank := map[string]int{"ok": 0, "nudge": 1, "stop": 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func hm(min int) string {
	if min < 60 {
		return fmt.Sprintf("%d minutes", min)
	}
	return fmt.Sprintf("%dh %02dm", min/60, min%60)
}
