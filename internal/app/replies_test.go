package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/reach"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// mailbox sets up one job at Acme with drafts to three people, and a clock.
func mailbox(t *testing.T) (*App, store.Job, func(days int) time.Time) {
	t.Helper()
	a := newApp(t, "http://127.0.0.1:1")
	day0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	a.Now = func() time.Time { return day0 }
	j, _, err := a.AddText("Acme", "Backend Engineer", "Remote", "", strings.Repeat("We run job queues in Go. ", 12))
	if err != nil {
		t.Fatal(err)
	}
	r := reach.Research{Company: "Acme", Domain: "acme.dev", At: day0}
	r.Add(reach.Person{Name: "Mei Tanaka", Email: "mei.tanaka@acme.dev"}, reach.Person{Name: "Jo Lindqvist", LinkedIn: "https://www.linkedin.com/in/jo"},
		reach.Person{Name: "Sam Ortiz", Email: "sam.ortiz@acme.dev"})
	if err := a.saveReach("Acme", savedReach{Research: r}); err != nil {
		t.Fatal(err)
	}
	for _, d := range []reach.Draft{{Person: "mei-tanaka", Name: "Mei Tanaka", Kind: reach.Cold, Subject: "Fair queues"},
		{Person: "jo-lindqvist", Name: "Jo Lindqvist", Kind: reach.Referral, Subject: "The scheduler team"},
		{Person: "sam-ortiz", Name: "Sam Ortiz", Kind: reach.Cold, Subject: "Your hiring post"}} {
		if err := a.keepDraft(j.ID, d); err != nil {
			t.Fatal(err)
		}
	}
	return a, j, func(days int) time.Time { return day0.AddDate(0, 0, days) }
}

func draftFor(t *testing.T, a *App, job, person string) reach.Draft {
	t.Helper()
	for _, d := range a.drafts(job) {
		if d.Person == person {
			return d
		}
	}
	t.Fatalf("no draft for %s", person)
	return reach.Draft{}
}

func TestOutreachIsFollowedInTheMailbox(t *testing.T) {
	a, j, on := mailbox(t)
	sent := []inbox.Message{
		{MessageID: "s1@me", ToAddrs: []string{"mtanaka@acme.dev"}, Subject: "Fair queues", Date: on(1)}, // another form of the address than the known one
		{MessageID: "s2@me", ToAddrs: []string{"sam.ortiz@acme.dev"}, Subject: "Your hiring post", Date: on(1)},
		{MessageID: "s0@me", ToAddrs: []string{"mei@elsewhere.example"}, Subject: "Lunch", Date: on(1)},
	}
	received := []inbox.Message{
		{MessageID: "r1", From: "mei@personal.example", FromName: "M", FromDomain: "personal.example", Subject: "Re: Fair queues", Refs: []string{"s1@me"}, Date: on(2), Text: "Happy to talk on Tuesday."},
		{MessageID: "r2", From: "mailer-daemon@googlemail.com", FromDomain: "googlemail.com", Subject: "Delivery Status Notification (Failure)", Failed: []string{"sam.ortiz@acme.dev"}, Date: on(1).Add(time.Minute)},
		{MessageID: "r3", From: "messages-noreply@linkedin.com", FromDomain: "linkedin.com", Subject: "Jo Lindqvist just messaged you", Date: on(3), Text: "LinkedIn boilerplate"},
		{MessageID: "r4", From: "updates-noreply@linkedin.com", FromDomain: "linkedin.com", Subject: "Sam Ortiz shared a post", Date: on(3)},
		{MessageID: "r5", From: "news@acme.dev", FromName: "Acme News", FromDomain: "acme.dev", Subject: "Our December update", Date: on(3), Text: "Unsubscribe here"},
	}
	for range 2 { // looking again changes nothing
		a.readMail(received, sent)
	}
	if d := draftFor(t, a, j.ID, "mei-tanaka"); !d.Replied || d.SentTo != "mtanaka@acme.dev" || !strings.HasPrefix(d.SentAt, "2026-12-02") || d.AgainAt != "" || d.Answer != "Happy to talk on Tuesday." {
		t.Errorf("Mei: %+v", d)
	}
	if d := draftFor(t, a, j.ID, "sam-ortiz"); d.Replied || d.Bounced != "sam.ortiz@acme.dev" {
		t.Errorf("Sam: %+v", d)
	}
	if d := draftFor(t, a, j.ID, "jo-lindqvist"); !d.Replied || strings.Contains(d.Answer, "boilerplate") {
		t.Errorf("Jo: %+v", d)
	}
	rs := a.Replies()
	if len(rs) != 3 || rs[0].Person != "Jo Lindqvist" || rs[0].Kind != reach.Referral || rs[1].What != repAnswered || rs[2].What != repBounced {
		t.Fatalf("replies: %+v", rs)
	}
	n := 0
	for _, x := range a.Needs() {
		if x.Kind == "answer" {
			n++
		}
	}
	if n != 3 {
		t.Errorf("home shows %d answers, want 3", n)
	}
	a.Now = func() time.Time { return on(20) }
	if f := a.reachFollowups(); len(f) != 0 {
		t.Errorf("nobody here needs a reminder: %+v", f)
	}

	// "Not about this" undoes the match and it stays undone.
	if err := a.WrongMail(rs[1].Key); err != nil {
		t.Fatal(err)
	}
	a.readMail(received, sent)
	if d := draftFor(t, a, j.ID, "mei-tanaka"); d.Replied || len(a.Replies()) != 2 {
		t.Errorf("a wrong match came back: %+v", d)
	}
	// Sent again to an address that works.
	a.readMail(received, append(sent, inbox.Message{MessageID: "s3@me", ToAddrs: []string{"sam@acme.dev"}, Subject: "Your hiring post", Date: on(4)}))
	if d := draftFor(t, a, j.ID, "sam-ortiz"); d.Bounced != "" || d.SentTo != "sam@acme.dev" {
		t.Errorf("sent again: %+v", d)
	}
}

func TestOtherMailIsNotAnAnswer(t *testing.T) {
	a, j, on := mailbox(t)
	a.readMail([]inbox.Message{
		{MessageID: "x1", From: "mei.tanaka@acme.dev", FromName: "Mei Tanaka", FromDomain: "acme.dev", Subject: "Old thread", Date: on(-5), Text: "From before the draft"},
		{MessageID: "x2", From: "sam.ortiz@other.example", FromName: "Sam Ortiz", FromDomain: "other.example", Subject: "Hello", Date: on(2), Text: "Another Sam"},
		{MessageID: "x3", From: "jo.lindqvist@acme.dev", FromName: "Lindqvist, Jo", FromDomain: "acme.dev", Subject: "Out of office", AutoReply: true, Date: on(2), Text: "Back on Monday."},
	}, nil)
	for _, p := range []string{"mei-tanaka", "sam-ortiz", "jo-lindqvist"} {
		if d := draftFor(t, a, j.ID, p); d.Replied {
			t.Errorf("%s did not answer: %+v", p, d)
		}
	}
	if d := draftFor(t, a, j.ID, "jo-lindqvist"); d.Away != "Back on Monday." {
		t.Errorf("away note: %+v", d)
	}
	if rs := a.Replies(); len(rs) != 1 || rs[0].New {
		t.Errorf("an away note needs nothing from the user: %+v", rs)
	}
}

func TestSomebodyAtTheCompanyWrites(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j, _, err := a.AddText("Northwind Labs", "Software Engineer", "Remote", "", "Write Go services.")
	if err != nil {
		t.Fatal(err)
	}
	a.SetStatus(j.ID, store.StatusApplied, "")
	now := time.Now()
	sug := a.readMail([]inbox.Message{
		{MessageID: "m1", From: "priya@northwindlabs.com", FromName: "Priya", FromDomain: "northwindlabs.com", Subject: "Quick question", Date: now, Text: "Hi Asha, what is your notice period?"},
		{MessageID: "m2", From: "news@northwindlabs.com", FromDomain: "northwindlabs.com", Subject: "Product news", Date: now.Add(time.Minute), Text: "New features. Unsubscribe"},
	}, nil)
	if len(sug) != 0 {
		t.Errorf("a question changes no stage: %+v", sug)
	}
	rs := a.Replies()
	if len(rs) != 1 || rs[0].What != inbox.KindMessage || !rs[0].New || !strings.Contains(rs[0].Text, "notice period") {
		t.Fatalf("%+v", rs)
	}
	if err := a.DismissMail(rs[0].Key); err != nil || a.Replies()[0].New {
		t.Error("done means it is no longer new")
	}
	if a.WrongMail("ext:token") == nil {
		t.Error("only mail keys may be written")
	}
}

func TestSameMailbox(t *testing.T) {
	if !sameMailbox("Asha.Rao+jobs@gmail.com", "asharao@googlemail.com") || sameMailbox("asha.rao@work.example", "asharao@work.example") {
		t.Error("Gmail ignores dots and what follows a plus; others do not")
	}
}
