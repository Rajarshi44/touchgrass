package inbox

import (
	"testing"
	"time"
)

func TestWhen(t *testing.T) {
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for text, want := range map[string]string{
		"invite you to an interview on Tuesday, 5 January 2027 at 14:00.":            "2027-01-05 14:00 ",
		"Your call is on Jan 7th, 2:30 PM JST with Mei":                              "2027-01-07 14:30 JST",
		"Meet us January 12, 2027 from 10:00 to 11:00 CET":                           "2027-01-12 10:00 CET",
		"Date: 2027-01-08 Time: 9am":                                                 "2027-01-08 09:00 ",
		"The 3rd of February at 12 pm works for us":                                  "2027-02-03 12:00 ",
		"Choose 5 January at 14:00 or 6 January at 15:00":                            "", // two days: the reader picks
		"5 January, 14:00 or 16:00?":                                                 "",
		"We will invite you soon. Position posted 5 January.":                        "", // no time
		"Interview on 05/06/2027 at 14:00":                                           "", // May or June?
		"You applied on 2 December 2026 at 10:00. We would like to talk to you soon": "", // over
		"31 February at 14:00":                                                       "",
	} {
		got := ""
		if at, zone, ok := When(text, now, time.UTC); ok {
			got = at.Format("2006-01-02 15:04 ") + zone
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestMinutes(t *testing.T) {
	for text, want := range map[string]int{
		"It takes 45 minutes.": 45, "a 30-minute call": 30, "from 14:00 to 15:30": 90, "about an hour with the team": 60, "half an hour": 30,
		"30 minutes with Mei, then 45 minutes with the team": 0, "Please answer within 24 hours.": 0, "We look forward to meeting you.": 0,
		"14:00 - 14:45 (45 min)": 45, "Das Gespräch dauert 60 Minuten.": 60,
	} {
		if got := Minutes(text); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}
