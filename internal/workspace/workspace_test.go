package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindWalksUpAndHonoursHome(t *testing.T) {
	t.Setenv("TOUCHGRASS_HOME", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	root := t.TempDir()
	w, created, err := Init(root, map[string]string{Marker: "x: 1\n"})
	if err != nil || len(created) != 1 {
		t.Fatal(created, err)
	}
	deep := filepath.Join(root, "a", "b")
	os.MkdirAll(deep, 0o755)
	got, err := Find(deep)
	if err != nil || got.Root != w.Root {
		t.Fatalf("walk up: %v %v", got, err)
	}
	if _, err := Find(t.TempDir()); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	t.Setenv("TOUCHGRASS_HOME", root)
	if got, err := Find(t.TempDir()); err != nil || got.Root != w.Root {
		t.Fatalf("TOUCHGRASS_HOME: %v %v", got, err)
	}
	// Init never overwrites.
	os.WriteFile(filepath.Join(root, Marker), []byte("mine\n"), 0o644)
	Init(root, map[string]string{Marker: "template\n"})
	if b, _ := os.ReadFile(filepath.Join(root, Marker)); string(b) != "mine\n" {
		t.Fatal("init overwrote a user file")
	}
}
