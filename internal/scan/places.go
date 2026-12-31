package scan

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

const (
	placesPerScan = 40               // job pages opened per source in one scan, only to learn the place
	noPlace       = "-"              // the page was read and names no place either
	unplaced      = "no place given" // the reason such a job is left out
)

var readPage = ats.FetchPage // replaceable in tests

// findPlaces fills in where a job is when its list does not say. It looks only at jobs that
// fit in every other way, on their own page, and remembers the answers, so that a long list
// is worked off over a few scans.
func findPlaces(ctx context.Context, c *ats.Client, db *store.DB, s config.Search, source string, posts []ats.Posting, now time.Time) {
	if len(s.Locations) == 0 {
		return // any place will do
	}
	anywhere := s
	anywhere.Locations = nil
	key := "places:" + source
	known, still := map[string]string{}, map[string]string{}
	json.Unmarshal([]byte(db.KV(key)), &known)
	var ask []int
	for i, p := range posts {
		if p.Location != "" {
			continue
		}
		id := store.JobID(p.URL)
		if at, ok := known[id]; ok {
			still[id] = at
			if at != noPlace {
				posts[i].Location = at
			}
			continue
		}
		if len(ask) < placesPerScan && filter.Check(anywhere, p.Title, "", p.Remote, p.Description, p.PostedAt, now).Keep &&
			!filter.LocationMatches("", p.Remote, s.Locations) {
			ask = append(ask, i)
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, i := range ask {
		sem <- struct{}{}
		if ctx.Err() != nil {
			<-sem
			break
		}
		wg.Add(1)
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			page, err := readPage(ctx, c, posts[i].URL)
			if err != nil {
				return // not an answer: the next scan asks again
			}
			mu.Lock()
			defer mu.Unlock()
			at := noPlace
			if page.Location != "" {
				at = page.Location
				posts[i].Location, posts[i].Remote = at, posts[i].Remote || page.Remote
			}
			if posts[i].Description == "" {
				posts[i].Description = page.Description
			}
			still[store.JobID(posts[i].URL)] = at
		}(i)
	}
	wg.Wait()
	if len(still) > 0 || len(known) > 0 {
		b, _ := json.Marshal(still)
		db.SetKV(key, string(b))
	}
}
