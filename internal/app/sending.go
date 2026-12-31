package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// An application may never go out twice. The dashboard, the command line and every AI tool can
// have the same workspace open at once, so what must not overlap is held in the database, where
// they all see it. A holder that stops working loses it after a minute and a half.

const (
	holdFor   = 90 * time.Second
	holdFresh = 20 * time.Second
)

// ErrBusy means another part of touchgrass is working on the same thing.
var ErrBusy = errors.New("touchgrass is still busy with another application, maybe in another window or AI tool: try again in a minute")

// hold waits until nobody else holds the name, then keeps it until release is called.
func (a *App) hold(ctx context.Context, name string) (release func(), err error) {
	me := newAppID()
	for !a.DB.Hold(name, me, time.Now(), holdFor) {
		select {
		case <-ctx.Done():
			return nil, errors.Join(ErrBusy, ctx.Err())
		case <-time.After(150 * time.Millisecond):
		}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(holdFresh)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				a.DB.Hold(name, me, time.Now(), holdFor)
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(stop); <-done; a.DB.Release(name, me) }) }, nil
}

type toolKey struct{}

// ByTool marks what an AI tool does for the user, as opposed to what they press themselves.
func ByTool(ctx context.Context) context.Context { return context.WithValue(ctx, toolKey{}, true) }

func byTool(ctx context.Context) bool { return ctx.Value(toolKey{}) != nil }

// send fills and sends one application. Everything that decides whether it may go is read while
// nobody else can send, so two requests at the same moment give one application.
func (a *App) send(ctx context.Context, id string, force bool) (Application, error) {
	wait, cancel := context.WithTimeout(ctx, 10*time.Minute)
	release, err := a.hold(wait, "sending")
	cancel()
	if err != nil {
		return Application{}, err
	}
	defer release()
	mine, err := a.hold(ctx, "application:"+id) // no answer may change under it
	if err != nil {
		return Application{}, err
	}
	defer mine()

	x, err := a.GetApplication(id)
	if err != nil {
		return x, err
	}
	switch x.State {
	case "submitted":
		return x, errors.New("already sent")
	case "discarded":
		return x, errors.New("this application was discarded: prepare a new one")
	}
	if a.capLeft() <= 0 {
		return x, ErrDailyCap
	}
	j, err := a.DB.Get(x.JobID)
	if err != nil {
		return x, err
	}
	if !force {
		if err := a.sendCheck(ctx, j); err != nil {
			return x, err
		}
	}
	p, err := a.applyProfile(ctx, j)
	if err != nil {
		return x, err
	}
	b, err := a.Browser(ctx, false)
	if err != nil {
		return x, err
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		return x, err
	}
	defer tab.Close()
	noteBrowser("apply (sent)", x.JobURL)
	x.Tool = byTool(ctx)
	a.beforeSend(&x, p.Resume)
	var o apply.Outcome
	run := apply.WithJobs(ctx, len(p.Jobs))
	if x.Auto || x.Batch {
		o = apply.Run(run, tab, x.JobURL, x.Answers, a.planner(ctx, p), true)
	} else { // the user approves this one: no answer goes out that they have not seen
		o = apply.RunSeen(run, tab, x.JobURL, x.Answers, a.planner(ctx, p))
	}
	a.applyOutcome(ctx, &x, o, tab, "sent")
	if err := a.saveApp(&x); err != nil {
		return x, err
	}
	if x.State == "submitted" {
		_, _, err = a.SetStatus(j.ID, store.StatusApplied, "applied through touchgrass")
		if err == nil && o.Turned {
			_, _, err = a.SetStatus(j.ID, store.StatusRejected, "their site said no right after it arrived")
		}
	}
	return x, err
}

// textID names a pasted posting by its words: the same text is the same job, and two different
// texts never are, whatever language they are written in.
func textID(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p + "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
