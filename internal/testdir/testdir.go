// Package testdir gives tests that start a browser a folder of their own.
package testdir

import (
	"os"
	"testing"
	"time"
)

// New is t.TempDir for a folder that holds a browser profile. On Linux the browser's helper
// processes can still write for a moment after it has ended, so removing it may take a few tries.
func New(t testing.TB) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "touchgrass-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for range 50 {
			if err = os.RemoveAll(dir); err == nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Logf("left behind: %v", err)
	})
	return dir
}
