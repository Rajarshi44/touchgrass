package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestCalendar(t *testing.T) {
	a, now := homeApp(t)
	saved := put(t, a, "Acme", "Backend Engineer", "Lagos, Nigeria", "", 80)
	a.DB.AddFlag(saved.ID, "until:"+now.AddDate(0, 0, 3).Format("2006-01-02"))
	put(t, a, "Notsaved", "Backend Engineer", "Lagos, Nigeria", "", 80) // not on the calendar
	a.SetStatus(saved.ID, store.StatusShortlisted, "")
	sent := put(t, a, "Globex", "Go Engineer", "Lagos, Nigeria", "", 80)
	a.SetStatus(sent.ID, store.StatusApplied, "")
	talk := put(t, a, "Initech; Ltd", "Platform Engineer, "+strings.Repeat("très long ", 12), "Lagos, Nigeria", "", 80)
	at := now.Add(26 * time.Hour)
	j, err := a.SetInterview(talk.ID, Interview{At: at, Where: "https://meet.example.com/x"})
	if err != nil || j.Status != store.StatusInterview {
		t.Fatalf("an interview date sets the stage: %s %v", j.Status, err)
	}
	es := a.Calendar()
	if len(es) != 3 || es[0].Kind != "interview" || es[0].Minutes != 60 || es[1].Kind != "deadline" || es[2].Kind != "followup" {
		t.Fatalf("events: %+v", es)
	}
	for _, f := range a.Followups() {
		if f.Kind == "thankyou" {
			t.Errorf("no thank-you before the interview: %+v", f)
		}
	}
	ics := ICS(es, now)
	for _, want := range []string{"BEGIN:VCALENDAR\r\n", "DTSTART:" + at.UTC().Format("20060102T150405Z") + "\r\n", "SUMMARY:Interview: Initech\\; Ltd\r\n", "LOCATION:https://meet.example.com/x", "END:VCALENDAR\r\n"} {
		if !strings.Contains(ics, want) {
			t.Errorf("no %q in\n%s", want, ics)
		}
	}
	for _, l := range strings.Split(ics, "\r\n") {
		if len(l) > 75 || strings.Contains(l, "\n") || !strings.HasPrefix(strings.ToValidUTF8(l, "?"), l) {
			t.Errorf("line too long or cut inside a letter: %q", l)
		}
	}
	if a.SetInterview(talk.ID, Interview{}); a.Interview(talk.ID) != nil {
		t.Error("a zero time removes it")
	}
}
