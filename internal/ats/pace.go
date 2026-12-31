package ats

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrBusy means a site asked for fewer requests (HTTP 429). The posting may well be open.
var ErrBusy = errors.New("the site asks for fewer requests, try again later")

// ErrPart comes together with a list that is not the whole board: a page failed, or the board is
// longer than one reading. What is in it is good; what is missing may still be open.
var ErrPart = errors.New("only a part of the board could be read")

// Enough is for callers that can use a part of a board as well as all of it.
func Enough(err error) error {
	if errors.Is(err, ErrPart) {
		return nil
	}
	return err
}

// onceKey marks a request that must not be repeated at once when it is refused.
type onceKey struct{}

// pace spaces out the requests to a service that counts them. It slows down when the
// service refuses one, and returns to its normal speed step by step.
type pace struct {
	mu       sync.Mutex
	least    time.Duration
	most     time.Duration
	gap      time.Duration
	nextTurn time.Time
}

// Workday counts requests over all its customers' sites together.
var workdayPace = &pace{least: 1500 * time.Millisecond, most: 30 * time.Second}

func (p *pace) wait(ctx context.Context) error {
	p.mu.Lock()
	now := time.Now()
	at := p.nextTurn
	if at.Before(now) {
		at = now
	}
	p.nextTurn = at.Add(max(p.gap, p.least))
	p.mu.Unlock()
	t := time.NewTimer(at.Sub(now))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (p *pace) report(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if errors.Is(err, ErrBusy) {
		p.gap = min(max(p.gap, p.least)*2, p.most)
		p.nextTurn = time.Now().Add(p.gap)
	} else {
		p.gap = max(p.gap*4/5, p.least)
	}
}

// Whole lists the postings of a board that sends every posting with its full text in one
// reply. ok is false for the systems that do not.
func Whole(ats string) (Provider, bool) {
	switch ats {
	case "greenhouse", "lever", "ashby", "recruitee", "workable", "personio", "teamtailor", "pinpoint", "jazzhr", "gem", "manatal":
		return Providers[ats], true
	}
	if b, ok := Providers[ats].(*worldBoard); ok && b.text {
		return b, true
	}
	return nil, false
}

// Listed asks a posting's own board whether it is still there. The error is ErrNotFound
// when the board says it is not, and something else when that could not be settled.
func Listed(ctx context.Context, c *Client, r Ref, raw string) error {
	if d, ok := Providers[r.ATS].(Describer); ok { // one request, where a list can be long and cut short
		_, err := d.Describe(ctx, c, Posting{Board: r.Board, ExternalID: r.JobID, URL: raw})
		return err
	}
	_, err := fetchFromBoard(ctx, c, r, raw)
	return err
}
