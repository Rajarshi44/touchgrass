package backup

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func workspace(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "touchgrass")
	files := map[string]string{
		"touchgrass.yml":                "candidate:\n  name: Test\n",
		"companies.yml":                 "- name: Acme\n",
		"cv.md":                         "# Test\n",
		"ai-keys.env":                   "ANTHROPIC_API_KEY=sk-secret\n",
		".touchgrass/touchgrass.db":     "SQLITE",
		".touchgrass/touchgrass.db-wal": "WAL",
		".touchgrass/visa/us-h1b.csv":   "big cache",
		"reports/001-acme.md":           "report",
		"output/acme-cv.pdf":            "%PDF",
		"my-notes.txt":                  "not created by touchgrass",
	}
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func paths(m Manifest) []string {
	var out []string
	for _, f := range m.Files {
		out = append(out, f.Path)
	}
	sort.Strings(out)
	return out
}

func TestExportLeavesOutKeysAndCaches(t *testing.T) {
	root := workspace(t)
	dst := filepath.Join(t.TempDir(), "backup.zip")
	m, err := ExportFile(root, dst, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(paths(m), " ")
	want := ".touchgrass/touchgrass.db companies.yml cv.md my-notes.txt output/acme-cv.pdf reports/001-acme.md touchgrass.yml"
	if got != want {
		t.Fatalf("files:\n got %s\nwant %s", got, want)
	}
	if m.IncludesKeys || len(m.Skipped) != 1 || !strings.Contains(m.Skipped[0], "ai-keys.env") {
		t.Fatalf("keys: %+v", m)
	}
	// the archive itself must not contain the key either
	zr, _ := zip.OpenReader(dst)
	for _, f := range zr.File {
		if f.Name == "ai-keys.env" {
			t.Fatal("ai-keys.env is in the archive")
		}
	}
	zr.Close()
	if _, err := ExportFile(root, dst, Options{}); err == nil {
		t.Fatal("ExportFile must not overwrite an existing file")
	}
	if _, err := Inspect(dst); err != nil {
		t.Fatal(err)
	}
}

func TestExportWithKeysAndSnapshot(t *testing.T) {
	root := workspace(t)
	snap := filepath.Join(t.TempDir(), "snap.db")
	os.WriteFile(snap, []byte("CONSISTENT"), 0o600)
	cleaned := false
	var buf bytes.Buffer
	m, err := Export(root, &buf, Options{IncludeKeys: true, Snapshot: func() (string, func(), error) {
		return snap, func() { cleaned = true }, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !m.IncludesKeys || !strings.Contains(strings.Join(paths(m), " "), "ai-keys.env") || !cleaned {
		t.Fatalf("%+v cleaned=%v", m, cleaned)
	}
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	for _, f := range zr.File {
		if f.Name == ".touchgrass/touchgrass.db" {
			rc, _ := f.Open()
			var b bytes.Buffer
			b.ReadFrom(rc)
			rc.Close()
			if b.String() != "CONSISTENT" {
				t.Fatalf("database came from the live file: %q", b.String())
			}
		}
	}
}

func TestRestore(t *testing.T) {
	root := workspace(t)
	dst := filepath.Join(t.TempDir(), "b.zip")
	if _, err := ExportFile(root, dst, Options{IncludeKeys: true}); err != nil {
		t.Fatal(err)
	}
	// into an empty folder, without keys
	target := filepath.Join(t.TempDir(), "restored")
	res, err := Restore(dst, target, RestoreOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(target, "cv.md")); string(b) != "# Test\n" {
		t.Fatalf("cv: %q", b)
	}
	if _, err := os.Stat(filepath.Join(target, "ai-keys.env")); err == nil {
		t.Fatal("keys restored without IncludeKeys")
	}
	if len(res.Skipped) != 1 {
		t.Fatalf("skipped: %+v", res)
	}
	// again: everything exists now, so nothing is written
	os.WriteFile(filepath.Join(target, "cv.md"), []byte("# Edited\n"), 0o644)
	if _, err := Restore(dst, target, RestoreOptions{}); !errors.Is(err, ErrExists) {
		t.Fatalf("want ErrExists, got %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(target, "cv.md")); string(b) != "# Edited\n" {
		t.Fatal("a refused restore changed a file")
	}
	// with Overwrite and keys
	if _, err := Restore(dst, target, RestoreOptions{Overwrite: true, IncludeKeys: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(target, "cv.md")); string(b) != "# Test\n" {
		t.Fatal("overwrite did not restore cv.md")
	}
	if b, _ := os.ReadFile(filepath.Join(target, "ai-keys.env")); !strings.Contains(string(b), "sk-secret") {
		t.Fatal("keys not restored with IncludeKeys")
	}
}

// craft builds a zip with the given entries and a manifest listing manifestFiles.
func craft(t *testing.T, entries map[string]string, manifest string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "evil.zip")
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for name, body := range entries {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	w, _ := zw.Create(manifestN)
	w.Write([]byte(manifest))
	zw.Close()
	f.Close()
	return p
}

func TestRestoreRejectsBadArchives(t *testing.T) {
	target := filepath.Join(t.TempDir(), "t")
	slip := craft(t, map[string]string{"../escape.txt": "x", "touchgrass.yml": "a"},
		`{"format":1,"app":"touchgrass","files":[{"path":"touchgrass.yml","size":1,"sha256":"ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb"},{"path":"../escape.txt","size":1,"sha256":"x"}]}`)
	if _, err := Restore(slip, target, RestoreOptions{}); err == nil || !strings.Contains(err.Error(), "unsafe path") {
		t.Fatalf("zip slip: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(target), "escape.txt")); err == nil {
		t.Fatal("file escaped the target")
	}
	tampered := craft(t, map[string]string{"touchgrass.yml": "b"},
		`{"format":1,"app":"touchgrass","files":[{"path":"touchgrass.yml","size":1,"sha256":"ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb"}]}`)
	if _, err := Restore(tampered, target, RestoreOptions{}); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("tampered: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "touchgrass.yml")); err == nil {
		t.Fatal("a damaged backup wrote files")
	}
	unlisted := craft(t, map[string]string{"touchgrass.yml": "a", "extra.sh": "rm -rf"},
		`{"format":1,"app":"touchgrass","files":[{"path":"touchgrass.yml","size":1,"sha256":"ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb"}]}`)
	if _, err := Restore(unlisted, target, RestoreOptions{}); err == nil || !strings.Contains(err.Error(), "not in the backup's manifest") {
		t.Fatalf("unlisted: %v", err)
	}
	notOurs := craft(t, map[string]string{"a.txt": "a"}, `{"format":1,"app":"other"}`)
	if _, err := Restore(notOurs, target, RestoreOptions{}); err == nil {
		t.Fatal("foreign archive accepted")
	}
}

func TestWipe(t *testing.T) {
	root := workspace(t)
	res, err := Wipe(root, WipeOptions{KeepKeys: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"touchgrass.yml", "cv.md", ".touchgrass", "reports", "output", "companies.yml"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Errorf("%s still exists", gone)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "ai-keys.env")); err != nil {
		t.Error("KeepKeys removed the keys")
	}
	if _, err := os.Stat(filepath.Join(root, "my-notes.txt")); err != nil {
		t.Error("wipe removed a file touchgrass did not create")
	}
	if len(res.Kept) != 2 {
		t.Errorf("kept: %+v", res.Kept)
	}
	// no marker any more: a second wipe refuses
	if _, err := Wipe(root, WipeOptions{}); err == nil {
		t.Fatal("wipe of a non-workspace must refuse")
	}
	// a plain folder with files is never touched
	plain := t.TempDir()
	os.WriteFile(filepath.Join(plain, "cv.md"), []byte("mine"), 0o644)
	if _, err := Wipe(plain, WipeOptions{}); err == nil {
		t.Fatal("wiped a folder with no touchgrass.yml")
	}
	if _, err := os.Stat(filepath.Join(plain, "cv.md")); err != nil {
		t.Fatal("refused wipe deleted a file")
	}
}

func TestWipeRemovesEmptyRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ws")
	os.MkdirAll(filepath.Join(root, ".touchgrass"), 0o755)
	os.WriteFile(filepath.Join(root, "touchgrass.yml"), []byte("x"), 0o644)
	if _, err := Wipe(root, WipeOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); err == nil {
		t.Fatal("empty workspace folder should be removed")
	}
}

func TestExportRefusesNonWorkspace(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Export(t.TempDir(), &buf, Options{}); err == nil {
		t.Fatal("exported a folder that is not a workspace")
	}
}
