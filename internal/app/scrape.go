package app

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// readPage opens link in touchgrass's visible browser window and returns what js
// reports once the page is ready. If the site puts up an "are you human" check, the
// window comes to the front and touchgrass waits for the user to clear it; it never
// tries to itself. This is how sources that refuse plain requests (Indeed) are read.
func (a *App) readPage(ctx context.Context, link, js string) (json.RawMessage, error) {
	b, err := a.Browser(context.WithValue(ctx, readingKey{}, true), true)
	if err != nil {
		return nil, err
	}
	tab, err := b.NewTab(ctx)
	if err != nil {
		return nil, err
	}
	defer tab.Close()
	noteBrowser("jobs (read in the browser window)", link)
	if err := tab.Navigate(ctx, link); err != nil {
		return nil, err
	}
	tab.Settle(ctx)
	deadline, asked := time.Now().Add(90*time.Second), false
	for {
		var s string
		if err := tab.Eval(ctx, js, &s); err == nil {
			var st struct{ Blocked, Ready bool }
			if json.Unmarshal([]byte(s), &st) == nil {
				if !st.Blocked && st.Ready {
					return json.RawMessage(s), nil
				}
				if st.Blocked && !asked {
					asked = true
					tab.Front(ctx)
				}
			}
		}
		if time.Now().After(deadline) {
			if asked {
				return nil, errors.New("the site asked to confirm you're human and it wasn't done in time. Run the scan again and answer the check in the browser window touchgrass opens")
			}
			return nil, errors.New("the page did not finish loading")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tab.Closed():
			return nil, errors.New("the browser window was closed")
		case <-time.After(2 * time.Second):
		}
	}
}
