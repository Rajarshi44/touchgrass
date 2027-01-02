package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// Several programs may open a database that does not exist yet.
func TestOpenNewFileFromManyPrograms(t *testing.T) {
	if p := os.Getenv("TOUCHGRASS_TEST_DB"); p != "" {
		at, _ := strconv.ParseInt(os.Getenv("TOUCHGRASS_TEST_AT"), 10, 64)
		time.Sleep(time.Until(time.UnixMilli(at))) // all in the same moment
		db, err := Open(p)
		if err != nil {
			t.Fatal(err)
		}
		db.Close()
		return
	}
	for range 3 {
		path, done := filepath.Join(t.TempDir(), "new.db"), make(chan string, 8)
		at := strconv.FormatInt(time.Now().Add(time.Second).UnixMilli(), 10)
		for range cap(done) {
			go func() {
				c := exec.Command(os.Args[0], "-test.run=^TestOpenNewFileFromManyPrograms$")
				c.Env = append(os.Environ(), "TOUCHGRASS_TEST_DB="+path, "TOUCHGRASS_TEST_AT="+at)
				if out, err := c.CombinedOutput(); err != nil {
					done <- string(out)
					return
				}
				done <- ""
			}()
		}
		for range cap(done) {
			if out := <-done; out != "" {
				t.Error(out)
			}
		}
	}
}
