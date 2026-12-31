package formbench

import (
	"context"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/cv"
)

// MinPercent is the accuracy a change must not drop below. Raise it when the number rises.
const MinPercent = 97.0

func TestFormAccuracy(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	sum, err := Run(ctx, exe, func(r Result) {
		t.Logf("%-16s %d/%d submitted=%v %s", r.System, r.Right, r.Fields, r.Submitted, r.Note)
		for _, w := range r.Wrong {
			t.Logf("    %s", w)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("\n%s", Table(sum))
	if sum.Percent() < MinPercent {
		t.Errorf("form accuracy %.1f%% is below %.0f%%", sum.Percent(), MinPercent)
	}
}
