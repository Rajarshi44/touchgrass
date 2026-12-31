package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Rajarshi44/touchgrass/internal/programmes"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Interview is when and where the next conversation about a job is.
type Interview struct {
	At      time.Time `json:"at"`
	Minutes int       `json:"minutes"`
	Where   string    `json:"where,omitempty"` // an address, a video link, a phone number
}

// Event is one date in the user's search.
type Event struct {
	Kind    string    `json:"kind"` // interview, deadline, followup
	JobID   string    `json:"job_id,omitempty"`
	Title   string    `json:"title"`
	Note    string    `json:"note,omitempty"`
	Where   string    `json:"where,omitempty"`
	URL     string    `json:"url,omitempty"`
	At      time.Time `json:"at"`
	AllDay  bool      `json:"all_day"`
	Minutes int       `json:"minutes,omitempty"`
}

func interviewKey(id string) string { return "interview:" + id }

// Interview returns the interview set for a job, or nil.
func (a *App) Interview(id string) *Interview {
	var iv Interview
	if json.Unmarshal([]byte(a.DB.KV(interviewKey(id))), &iv) != nil || iv.At.IsZero() {
		return nil
	}
	return &iv
}

// SetInterview records when an interview is, and moves the job to that stage if it was not
// there yet. A zero time removes it.
func (a *App) SetInterview(id string, iv Interview) (store.Job, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, err
	}
	if iv.At.IsZero() {
		return j, a.DB.SetKV(interviewKey(j.ID), "")
	}
	if iv.Minutes <= 0 || iv.Minutes > 24*60 {
		iv.Minutes = 60
	}
	iv.At, iv.Where = iv.At.UTC(), strings.TrimSpace(iv.Where)
	b, _ := json.Marshal(iv)
	if err := a.DB.SetKV(interviewKey(j.ID), string(b)); err != nil {
		return j, err
	}
	a.DB.SetKV("thanks:"+j.ID, "") // a new conversation gets its own thank-you
	switch j.Status {
	case store.StatusInterview, store.StatusOffer, store.StatusHired:
		return j, nil
	}
	j, _, err = a.SetStatus(j.ID, store.StatusInterview, "interview set for "+iv.At.In(a.Now().Location()).Format("2 January 15:04"))
	return j, err
}

// ParseWhen reads "2027-01-05 14:00" (local time) or an RFC 3339 time.
func ParseWhen(s string, loc *time.Location) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(s), loc); err == nil {
			return t, nil
		}
	}
	if t, err := time.Parse(time.RFC3339, strings.TrimSpace(s)); err == nil {
		return t, nil
	}
	return time.Time{}, errors.New(`write the time like "2027-01-05 14:00"`)
}

// Calendar lists the dates that matter, soonest first: interviews, last days to apply for
// jobs and programmes the user saved, and the day to follow up on an application.
func (a *App) Calendar() []Event {
	now := a.Now()
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	out := []Event{}
	day := func(date string) (time.Time, bool) {
		t, err := time.ParseInLocation("2006-01-02", date, now.Location())
		return t, err == nil && !t.Before(today)
	}
	seen := map[string]bool{}
	jobs, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusShortlisted, store.StatusApplied, store.StatusInterview, store.StatusOffer}, Light: true})
	for _, j := range jobs {
		link, _ := jobLink(j)
		switch j.Status {
		case store.StatusShortlisted:
			if t, ok := day(until(j.Flags)); ok && j.Open {
				seen[j.ID] = true
				out = append(out, Event{Kind: "deadline", JobID: j.ID, Title: "Last day to apply: " + j.Title + ", " + j.Company, URL: link, At: t, AllDay: true})
			}
		case store.StatusApplied:
			if j.AppliedAt == nil || a.DB.KV("followup:"+j.ID) != "" {
				continue
			}
			ay, am, ad := j.AppliedAt.In(now.Location()).Date()
			if t := time.Date(ay, am, ad+7, 0, 0, 0, 0, now.Location()); !t.Before(today) {
				out = append(out, Event{Kind: "followup", JobID: j.ID, Title: "Follow up with " + j.Company, Note: "You applied for " + j.Title + " a week ago. Skip this if they answered.", URL: link, At: t, AllDay: true})
			}
		case store.StatusOffer:
			if o := a.Offer(j.ID); o != nil {
				if t := o.AnswerBy(now); t != nil && !t.Before(today) {
					y, m, d := t.Date()
					out = append(out, Event{Kind: "offer", JobID: j.ID, Title: "Last day to answer the offer: " + j.Company, Note: j.Title, URL: link, At: time.Date(y, m, d, 0, 0, 0, 0, now.Location()), AllDay: true})
				}
			}
		case store.StatusInterview:
			if iv := a.Interview(j.ID); iv != nil && iv.At.After(now.Add(-24*time.Hour)) {
				out = append(out, Event{Kind: "interview", JobID: j.ID, Title: "Interview: " + j.Company, Note: j.Title, Where: iv.Where, URL: link, At: iv.At, Minutes: iv.Minutes})
			}
		}
	}
	for _, p := range a.Programmes() {
		if t, ok := day(p.Closes); ok && p.State == programmes.Open && p.Stage == store.StatusShortlisted && !seen[p.JobID] {
			out = append(out, Event{Kind: "deadline", JobID: p.JobID, Title: "Last day to apply: " + p.Name, Note: p.Org, URL: p.URL, At: t, AllDay: true})
		}
	}
	sort.SliceStable(out, func(i, k int) bool { return out[i].At.Before(out[k].At) })
	return out
}

// ICS writes events as an iCalendar file, which every calendar app opens or subscribes to.
func ICS(events []Event, now time.Time) string {
	var b strings.Builder
	line := func(s string) { // lines are at most 75 bytes; longer ones continue after a space
		for limit := 75; len(s) > limit; limit = 74 {
			cut := limit
			for !utf8.RuneStart(s[cut]) {
				cut--
			}
			b.WriteString(s[:cut] + "\r\n ")
			s = s[cut:]
		}
		b.WriteString(s + "\r\n")
	}
	text := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", "")
	const utc = "20060102T150405Z"
	for _, s := range []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//touchgrass//job search//EN", "CALSCALE:GREGORIAN", "METHOD:PUBLISH", "X-WR-CALNAME:Job search", "REFRESH-INTERVAL;VALUE=DURATION:PT1H", "X-PUBLISHED-TTL:PT1H"} {
		line(s)
	}
	for _, e := range events {
		id := e.JobID
		if id == "" {
			id = store.JobID(e.URL)
		}
		line("BEGIN:VEVENT")
		line("UID:" + e.Kind + "-" + id + "@touchgrass.local")
		line("DTSTAMP:" + now.UTC().Format(utc))
		alarm := "-PT15H" // nine in the morning the day before
		if e.AllDay {
			line("DTSTART;VALUE=DATE:" + e.At.Format("20060102"))
			line("DTEND;VALUE=DATE:" + e.At.AddDate(0, 0, 1).Format("20060102"))
			line("TRANSP:TRANSPARENT")
		} else {
			line("DTSTART:" + e.At.UTC().Format(utc))
			line("DTEND:" + e.At.Add(time.Duration(e.Minutes)*time.Minute).UTC().Format(utc))
			alarm = "-PT1H"
		}
		line("SUMMARY:" + text.Replace(e.Title))
		if e.Note != "" {
			line("DESCRIPTION:" + text.Replace(e.Note))
		}
		if e.Where != "" {
			line("LOCATION:" + text.Replace(e.Where))
		}
		if strings.HasPrefix(e.URL, "http") && !strings.ContainsAny(e.URL, "\r\n") {
			line("URL:" + e.URL)
		}
		if e.Kind != "followup" {
			line("BEGIN:VALARM")
			line("ACTION:DISPLAY")
			line("DESCRIPTION:" + text.Replace(e.Title))
			line("TRIGGER:" + alarm)
			line("END:VALARM")
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return b.String()
}

// When says when an event is, in words.
func (e Event) When(loc *time.Location) string {
	if e.AllDay {
		return e.At.Format("Mon 2 Jan")
	}
	return fmt.Sprintf("%s (%d min)", e.At.In(loc).Format("Mon 2 Jan 15:04"), e.Minutes)
}
