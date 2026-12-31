package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteWhole(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "touchgrass.yml")
	for _, want := range []string{"first", "second, longer", "3"} {
		if err := WriteWhole(p, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != want {
			t.Errorf("%q, want %q", b, want)
		}
	}
	// still saved while another program reads the file
	f, _ := os.Open(p)
	defer f.Close()
	if err := WriteWhole(p, []byte("fourth"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "fourth" {
		t.Errorf("%q", b)
	}
	if l, _ := os.ReadDir(dir); len(l) != 1 {
		t.Errorf("left behind: %v", l)
	}
}
