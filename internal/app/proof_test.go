package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// What an AI writes about the user reaches a document only in the user's own words.
func TestOnlyTheUsersWords(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	ctx := context.Background()
	j := addJob(t, a, "Acme", "Backend Intern")
	lies := []string{"I led 12 engineers at Google.", "I have used Kafka in production.", "I built a Go service on PostgreSQL that cut report time by 75%.", "I have always loved Acme.", "At Lumen Labs, I shipped a Next.js dashboard used by 1,200 people."}
	letter := "Dear Acme team,\n\nI am applying for the Backend Intern role. " + strings.Join(lies, " ") + "\n\nAs Software Engineer Intern at Lumen Labs, I built a Go service on PostgreSQL that cut report time by 40%. I would be glad to talk.\n\nKind regards,\nAsha Rao"
	d, err := a.SaveDoc(ctx, j, "cover", letter)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lies {
		if strings.Contains(d.Markdown, l) {
			t.Errorf("in the letter: %s", l)
		}
	}
	if d.Made != madeOwn || d.Held != "" || len(d.LeftOut) != len(lies)+1 || !strings.Contains(d.Markdown, "cut report time by 40%") {
		t.Errorf("made %q, held %q, left out %q\n%s", d.Made, d.Held, d.LeftOut, d.Markdown)
	}
	if got := a.Docs(j.ID); len(got) != 1 || got[0].Made != madeOwn || len(got[0].LeftOut) != len(lies)+1 || got[0].Held != "" {
		t.Errorf("shown differently later: %+v", got)
	}

	// Another program changes the file: it is no longer known to be true.
	os.WriteFile(d.MDPath, []byte(strings.Replace(d.Markdown, "40%", "90%", 1)), 0o644)
	if got := a.Docs(j.ID); got[0].Made != madeWorded || got[0].Held == "" {
		t.Errorf("a changed file passed: %+v", got[0])
	}

	// Sentences the user typed stay theirs when the AI changes the letter afterwards.
	mine := "My visa runs until 2030."
	if d, err = a.EditDoc(ctx, j.ID, "cover", strings.Replace(d.Markdown, "I would be glad to talk.", mine+" I would be glad to talk.", 1)); err != nil || d.Made != madeTyped {
		t.Fatalf("%v %q", err, d.Made)
	}
	if d, err = a.SaveDoc(ctx, j, "cover", strings.Replace(d.Markdown, mine, mine+" "+lies[0], 1)); err != nil || !strings.Contains(d.Markdown, mine) || strings.Contains(d.Markdown, "Google") {
		t.Errorf("%v\n%s", err, d.Markdown)
	}

	// With the AI's own wording switched on, nothing is changed and everything waits for the user.
	s := a.Settings()
	s.Writing.Reword = true
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if d, err = a.SaveDoc(ctx, j, "cover", letter); err != nil || !strings.Contains(d.Markdown, "Google") {
		t.Fatalf("%v", err)
	}
	if got := a.Docs(j.ID); got[0].Made != madeWorded || got[0].Held == "" {
		t.Errorf("AI wording goes out unread: %+v", got[0])
	}
	if err := a.Vouch(j.ID, "cover"); err != nil {
		t.Fatal(err)
	}
	if got := a.Docs(j.ID); got[0].Held != "" {
		t.Errorf("still held after the user's word: %q", got[0].Held)
	}
}

// A letter in another language cannot be proven, so it waits for the user.
func TestOtherLanguagesWait(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	j := addJob(t, a, "Acme", "Backend Intern")
	d, err := a.SaveDoc(context.Background(), j, "cover", "Sehr geehrte Damen und Herren,\n\nich habe einen Go-Dienst auf PostgreSQL gebaut, der die Berichtszeit um 40 % verkürzt hat. Über ein Gespräch würde ich mich sehr freuen.\n\nMit freundlichen Grüßen\nAsha Rao")
	if err != nil {
		t.Fatal(err)
	}
	if got := a.Docs(j.ID); d.Made != madeWorded || len(got) != 1 || got[0].Held == "" {
		t.Errorf("made %q, %+v", d.Made, got)
	}
}

// What the user typed is theirs, but a claim in it that the CV does not bear out waits for their
// word, also after the AI has changed the rest.
func TestTypedClaimsStayHeld(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	ctx := context.Background()
	j := addJob(t, a, "Acme", "Backend Intern")
	d, err := a.SaveDoc(ctx, j, "cover", "Dear Acme team,\n\nI am applying for the Backend Intern role. As Software Engineer Intern at Lumen Labs, I built a Go service on PostgreSQL that cut report time by 40%. I would be glad to talk.\n\nKind regards,\nAsha Rao")
	if err != nil {
		t.Fatal(err)
	}
	claim := "I led 12 engineers at Google using Kafka."
	if d, err = a.EditDoc(ctx, j.ID, "cover", strings.Replace(d.Markdown, "I would be glad to talk.", claim+" I would be glad to talk.", 1)); err != nil {
		t.Fatal(err)
	}
	if got := a.Docs(j.ID)[0]; got.Held == "" {
		t.Fatal("a typed claim is not held at all")
	}
	if d, err = a.SaveDoc(ctx, j, "cover", strings.Replace(d.Markdown, " I would be glad to talk.", "", 1)); err != nil || !strings.Contains(d.Markdown, "Google") {
		t.Fatalf("%v\n%s", err, d.Markdown)
	}
	if got := a.Docs(j.ID)[0]; got.Held == "" || got.Made == madeOwn {
		t.Errorf("released by the AI's change: made %q, held %q", got.Made, got.Held)
	}

	// A save that fails changes nothing about the document that stays.
	if d, err = a.EditDoc(ctx, j.ID, "cover", d.Markdown+"\n\nPS: I read your posting twice."); err != nil {
		t.Fatal(err)
	}
	before := a.Docs(j.ID)[0]
	if _, err := a.EditDoc(ctx, j.ID, "cover", "  \n"); err == nil {
		t.Error("saved an empty letter")
	}
	if now := a.Docs(j.ID)[0]; now.Made != before.Made || now.Held != before.Held || before.Made != madeTyped {
		t.Errorf("was %q %q, is %q %q", before.Made, before.Held, now.Made, now.Held)
	}

	// A workspace from before these marks: the list of versions says who wrote it.
	a.DB.SetKV("typed:"+j.ID+":cover", "")
	if now := a.Docs(j.ID)[0]; now.Made != madeTyped {
		t.Errorf("an older edit counts as the AI's: %q", now.Made)
	}
}

func TestKeysAreNeverLost(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ai-keys.env")
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := WriteKey(path, fmt.Sprintf("KEY_%d", i), "v"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), "=v"); n != 20 {
		t.Errorf("%d of 20 keys left:\n%s", n, b)
	}
	// The mailbox was disconnected, or another one connected, while a check was running.
	if done, err := SwapKey(path, "KEY_3", "older", "renewed"); done || err != nil {
		t.Errorf("took the place of a value it does not know: %v", err)
	}
	if done, _ := SwapKey(path, "GONE", "v", "renewed"); done {
		t.Error("brought a removed key back")
	}
	if done, _ := SwapKey(path, "KEY_3", "v", "renewed"); !done {
		t.Error("a renewed value is kept")
	}
	if err := WriteKey(t.TempDir(), "A", "b"); err == nil { // a folder can't be read as a file
		t.Error("wrote although the old keys could not be read")
	}
}
