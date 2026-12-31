// Package liveness checks whether a posting still accepts applications.
package liveness

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Result of one check.
type Result struct {
	Open   bool   `json:"open"`
	Sure   bool   `json:"sure"`
	Reason string `json:"reason"`
}

var closedText = regexp.MustCompile(`(?i)(no longer (accepting|available|open)|position (has been|is) (filled|closed)|job (is )?(not found|closed|expired)|this (job|posting|role|position) (has )?(expired|been removed|closed|is no longer)|page (you('|’)re looking for )?(can('|’)t|cannot) be found|applications (are )?closed|we('|’)re sorry,? (but )?this job)`)

// Check looks at a posting URL.
func Check(ctx context.Context, c *ats.Client, url string) Result {
	if r, ok := ats.Detect(url); ok && r.JobID != "" {
		err := ats.Listed(ctx, c, r, url)
		switch {
		case err == nil:
			return Result{Open: true, Sure: true, Reason: "still listed on the " + r.ATS + " board"}
		case errors.Is(err, ats.ErrNotFound):
			return Result{Open: false, Sure: true, Reason: "removed from the " + r.ATS + " board"}
		case errors.Is(err, ats.ErrBusy):
			return Result{Open: true, Sure: false, Reason: "the board is busy; try again in a few minutes"}
		}
	}
	status, final, body, err := c.GetText(ctx, url)
	if err != nil {
		return Result{Open: true, Sure: false, Reason: "could not reach the page: " + err.Error()}
	}
	if status == 404 || status == 410 {
		return Result{Open: false, Sure: true, Reason: "the page is gone"}
	}
	if status >= 400 {
		return Result{Open: true, Sure: false, Reason: "the page answered with an error; check by hand"}
	}
	text := textutil.HTMLToText(body) // what a reader sees: scripts carry every message a site can show
	if len(text) > 400000 {
		text = text[:400000]
	}
	if closedText.MatchString(text) {
		return Result{Open: false, Sure: true, Reason: "the page says the job is closed"}
	}
	if redirectedAway(url, final) {
		return Result{Open: false, Sure: false, Reason: "the link now sends you to a general careers page"}
	}
	return Result{Open: true, Sure: false, Reason: "the page loads and does not say it is closed"}
}

func redirectedAway(orig, final string) bool {
	if final == "" || final == orig {
		return false
	}
	o, f := strings.ToLower(orig), strings.ToLower(final)
	if strings.Contains(f, "error=true") || strings.HasSuffix(strings.TrimRight(f, "/"), "/jobs") || strings.HasSuffix(strings.TrimRight(f, "/"), "/careers") {
		return true
	}
	return len(f) < len(o)/2
}
