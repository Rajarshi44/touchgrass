package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestMailSuggestsAndRemembers(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j, _, err := a.AddText("Northwind Labs", "Software Engineer Intern", "Remote", "", "Write Go services for logistics. "+string(make([]byte, 0)))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.SetStatus(j.ID, store.StatusApplied, ""); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	eml := "From: Priya <priya@northwindlabs.com>\r\nTo: asha@example.com\r\nSubject: Interview invitation - Software Engineer Intern\r\n" +
		"Date: Mon, 14 Dec 2026 10:00:00 +0530\r\nMessage-ID: <abc123@northwindlabs.com>\r\nContent-Type: text/plain\r\n\r\n" +
		"Hi Asha,\r\n\r\nThanks for applying to Northwind Labs. We would like to invite you to an interview for the Software Engineer Intern role. " +
		"Please pick a time that works for you for a 45 minute call next week.\r\n\r\nBest,\r\nPriya, Recruiting\r\n"
	if err := os.WriteFile(filepath.Join(dir, "invite.eml"), []byte(eml), 0o600); err != nil {
		t.Fatal(err)
	}
	sug, err := a.CheckMail(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(sug) != 1 || sug[0].JobID != j.ID || sug[0].Suggested != store.StatusInterview {
		t.Fatalf("suggestions: %+v", sug)
	}
	// Nothing changes until the user accepts.
	if got, _ := a.DB.Get(j.ID); got.Status != store.StatusApplied {
		t.Fatalf("status changed on its own: %s", got.Status)
	}
	if err := a.DismissMail(sug[0].Key); err != nil {
		t.Fatal(err)
	}
	if again, _ := a.CheckMail(context.Background(), dir); len(again) != 0 {
		t.Fatalf("dismissed suggestion came back: %+v", again)
	}
	if a.DismissMail("ext:token") == nil {
		t.Fatal("DismissMail must only write mail: keys")
	}
	if rep := a.Report(); rep.Applied != 1 {
		t.Fatalf("report applied = %d", rep.Applied)
	}
}

func TestFormProfileSplitsNameAndLinks(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	s := a.Settings()
	s.Candidate.Name = "Asha Devi Rao"
	s.Candidate.Links = []string{"github.com/asha", "https://www.linkedin.com/in/asha", "asha.dev"}
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	p := a.FormProfile()
	if p.FirstName != "Asha Devi" || p.LastName != "Rao" || p.GitHub != "https://github.com/asha" ||
		p.LinkedIn != "https://www.linkedin.com/in/asha" || p.Website != "https://asha.dev" {
		t.Fatalf("%+v", p)
	}
}
