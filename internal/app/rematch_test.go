package app

import (
	"os"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/match"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Stored numbers follow the CV and the rules, and a text read meanwhile is not overwritten.
func TestRematch(t *testing.T) {
	a := newApp(t, "")
	if err := os.WriteFile(a.WS.CV(), []byte("# A\n\nGo, PostgreSQL, Docker\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	j, _, err := a.DB.InsertManual(store.Job{Title: "Engineer", Company: "Acme", URL: "https://acme.example/1", Description: "Go, SQL, Docker and Kafka"}, a.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Rematch(); err != nil {
		t.Fatal(err)
	}
	got, _ := a.DB.Get(j.ID)
	if got.Match == nil || *got.Match != 50 || got.Missing != "kafka" {
		t.Fatalf("match %v missing %q", got.Match, got.Missing)
	}
	if a.DB.KV("match:rules") != match.Rules {
		t.Error("the version of the rules was not noted")
	}
	n := 99
	if err := a.DB.SetMatches([]store.MatchRow{{ID: j.ID, Text: "an older text", Percent: &n}}); err != nil {
		t.Fatal(err)
	}
	if got, _ = a.DB.Get(j.ID); *got.Match != 50 {
		t.Error("a score for an older text replaced the newer one")
	}
}
