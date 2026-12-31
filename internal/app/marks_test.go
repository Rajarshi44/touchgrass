package app

import (
	"errors"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/llm"
	"os"
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/store"
)

// What a posting states about itself shows in the list and moves the job down, and a closed
// one is not offered at all.
func TestPostingsThatSayNo(t *testing.T) {
	a := newApp(t, "")
	if err := os.WriteFile(a.WS.CV(), []byte("# Ana Reis\nLisbon\n\n## Skills\nCanva, SEO, copywriting, social media\n\n## Languages\nEnglish, Portuguese\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := a.Settings()
	s.Search.Roles, s.Search.IncludeKeywords, s.Search.ExcludeKeywords = []string{"Marketing Intern"}, nil, nil
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	body := "We look for someone to do social media, SEO, copywriting and Canva for our shop. " + strings.Repeat("You work with a kind team and learn a lot. ", 8)
	for title, extra := range map[string]string{
		"Marketing Intern A": "",
		"Marketing Intern B": "\nStipend: Unpaid.",
		"Marketing Intern C": "\nYou will pay a refundable training kit deposit of 50 euros.",
		"Marketing Intern D": "\nFluent German is required.",
		"Marketing Intern E": "\nThis position has been filled.",
	} {
		_, _, err := a.DB.InsertManual(store.Job{URL: "https://x.example/" + title, Company: "Firm " + title[len(title)-1:], Title: title, Location: "Lisbon, Portugal", Level: "intern", Description: body + extra, Status: store.StatusNew}, a.Now())
		if err != nil {
			t.Fatal(err)
		}
	}
	a.CatchUp()
	p, err := a.Jobs(JobQuery{})
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]string{}
	for _, x := range p.Jobs {
		for _, w := range x.Why {
			why[x.Job.Title] += w.Text + "; "
		}
	}
	if len(p.Jobs) != 4 || p.Jobs[0].Job.Title != "Marketing Intern A" || !p.Jobs[0].Compared {
		t.Errorf("the plain one comes first and the closed one is left out: %+v", why)
	}
	for title, want := range map[string]string{"Marketing Intern B": "not paid", "Marketing Intern C": "pay something", "Marketing Intern D": "German"} {
		if !strings.Contains(why[title], want) {
			t.Errorf("%s: %q lacks %q", title, why[title], want)
		}
	}
}

// Changing the places in the settings changes the list at once, not only what later scans find.
func TestTheListFollowsTheSettings(t *testing.T) {
	a, _ := homeApp(t)
	put(t, a, "Acme", "Software Engineer Intern", "Pune, India", "intern", 60)
	put(t, a, "Globex", "Software Engineer Intern", "Berlin, Germany", "intern", 90)
	put(t, a, "Mine", "Software Engineer Intern", "Berlin, Germany", "intern", 90, func(j *store.Job) { j.Source = "manual" })
	s := a.Settings()
	s.Search.Locations = []string{"Pune, India"}
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	p, _ := a.Jobs(JobQuery{})
	if got := names(p.Jobs); strings.Contains(got, "Globex") || !strings.Contains(got, "Acme") || !strings.Contains(got, "Mine") || p.Outside != 1 {
		t.Errorf("list %q, outside %d", got, p.Outside)
	}
	if p, _ = a.Jobs(JobQuery{All: true}); len(p.Jobs) != 3 {
		t.Errorf("all: %q", names(p.Jobs))
	}
}

// An AI tool that happens to be installed is not used before the user says yes to it.
func TestInstalledToolIsAskedFor(t *testing.T) {
	a := newApp(t, "")
	was := llm.LookPath
	llm.LookPath = func(name string) (string, error) {
		if name == "claude" {
			return "claude", nil
		}
		return "", os.ErrNotExist
	}
	defer func() { llm.LookPath = was }()
	s := a.Settings()
	s.AI = config.AI{Provider: "auto"}
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	e, err := a.Engine()
	if err == nil || !errors.Is(err, llm.ErrNoEngine) || e.OfferLabel() != "Claude" {
		t.Errorf("used without asking: %+v %v", e, err)
	}
	s.AI.Provider = "claude"
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if e, err = a.Engine(); err != nil || e.Tool != "claude" {
		t.Errorf("not used after a yes: %+v %v", e, err)
	}
}

// Somebody in marketing is not shown programmes for software people as theirs.
func TestProgrammesOfTheUsersField(t *testing.T) {
	a := newApp(t, "")
	for role, want := range map[string][2]bool{"Marketing Intern": {false, true}, "Software Engineer": {true, true}, "Financial Analyst": {false, true}, "Civil Engineer": {false, true}} {
		s := a.Settings()
		s.Search.Roles = []string{role}
		if err := a.SaveSettings(s); err != nil {
			t.Fatal(err)
		}
		mine := a.fields()
		if got := [2]bool{fits([]string{"software", "ai"}, mine), fits([]string{"any"}, mine)}; got != want {
			t.Errorf("%s: %v", role, got)
		}
	}
}
