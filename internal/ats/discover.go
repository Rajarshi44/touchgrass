package ats

import (
	"context"
	"sort"
	"strings"
	"sync"
)

// Found is a job board discovered for a company name.
type Found struct {
	Ref
	Postings int
}

// discoverable are the systems whose board names usually follow the company name.
var discoverable = []string{"greenhouse", "lever", "ashby", "smartrecruiters", "workable", "recruitee", "bamboohr", "personio",
	"teamtailor", "breezy", "pinpoint", "jazzhr", "rippling", "gem", "jobvite", "softgarden", "join", "traffit", "hirehive", "homerun",
	"trakstar", "freshteam", "zoho", "kula", "hrmos", "herp"}

// Slugs guesses board names from a company name: "Scale AI" → scaleai, scale-ai, scale.
func Slugs(name string) []string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	if len(words) == 0 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, s := range []string{strings.Join(words, ""), strings.Join(words, "-"), words[0]} {
		if len(s) >= 2 && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Discover tries every guessable board for a company name and returns the ones with open
// postings, most postings first.
func Discover(ctx context.Context, c *Client, name string) []Found {
	var mu sync.Mutex
	var out []Found
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, sys := range discoverable {
		for _, slug := range Slugs(name) {
			wg.Add(1)
			go func(sys, slug string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				posts, err := Providers[sys].List(ctx, c, slug, name)
				if Enough(err) != nil || len(posts) == 0 {
					return
				}
				mu.Lock()
				out = append(out, Found{Ref: Ref{ATS: sys, Board: slug}, Postings: len(posts)})
				mu.Unlock()
			}(sys, slug)
		}
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Postings != out[j].Postings {
			return out[i].Postings > out[j].Postings
		}
		return out[i].ATS+out[i].Board < out[j].ATS+out[j].Board
	})
	return out
}
