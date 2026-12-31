package scan

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestFindPlaces(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var asked atomic.Int32
	old := readPage
	defer func() { readPage = old }()
	readPage = func(_ context.Context, _ *ats.Client, url string) (ats.Posting, error) {
		asked.Add(1)
		switch url {
		case "https://a.example/1":
			return ats.Posting{Location: "Pune, India", Description: "Go"}, nil
		case "https://a.example/2":
			return ats.Posting{Description: "says nothing"}, nil
		}
		return ats.Posting{}, errors.New("down")
	}
	s := config.Search{Roles: []string{"Software Engineer"}, Levels: []string{"intern", "entry", "mid"}, Locations: []string{"India"}}
	list := func() []ats.Posting {
		return []ats.Posting{
			{Title: "Software Engineer", URL: "https://a.example/1"},
			{Title: "Software Engineer", URL: "https://a.example/2"},
			{Title: "Software Engineer", URL: "https://a.example/3"},
			{Title: "Pastry Chef", URL: "https://a.example/4"},                          // no fit: its page is not opened
			{Title: "Software Engineer", URL: "https://a.example/5", Location: "Paris"}, // has a place
		}
	}
	now := time.Now()
	run := func() []ats.Posting {
		ps := list()
		findPlaces(context.Background(), nil, db, s, "careersite/a", ps, now)
		return ps
	}
	ps := run()
	if ps[0].Location != "Pune, India" || ps[0].Description != "Go" || ps[1].Location != "" || ps[4].Location != "Paris" || asked.Load() != 3 {
		t.Fatalf("first scan: %+v, %d pages", ps, asked.Load())
	}
	// The second scan knows the first two; only the page that did not answer is asked again.
	if ps = run(); ps[0].Location != "Pune, India" || ps[1].Location != "" || asked.Load() != 4 {
		t.Fatalf("second scan: %+v, %d pages", ps, asked.Load())
	}
	var long []ats.Posting
	for i := range 100 {
		long = append(long, ats.Posting{Title: "Software Engineer", URL: fmt.Sprintf("https://b.example/%d", i)})
	}
	asked.Store(0)
	findPlaces(context.Background(), nil, db, s, "careersite/b", long, now)
	if asked.Load() != placesPerScan {
		t.Fatalf("%d pages of one source in one scan", asked.Load())
	}
	s.Locations = nil
	asked.Store(0)
	if findPlaces(context.Background(), nil, db, s, "careersite/a", list(), now); asked.Load() != 0 {
		t.Fatal("whoever takes any place needs no page read")
	}
}
