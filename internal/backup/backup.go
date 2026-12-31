// Package backup saves a touchgrass workspace to one .zip file, restores it,
// and deletes it.
//
// Safety rules:
//   - Export never includes ai-keys.env unless IncludeKeys is set.
//   - Restore never overwrites an existing file unless Overwrite is set, and
//     checks every file against the archive's manifest before writing any.
//   - Wipe is separate: Export and Restore never call it. It removes only the
//     files and folders touchgrass itself creates.
package backup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Workspace entries touchgrass owns.
const (
	marker    = "touchgrass.yml"
	keysFile  = "ai-keys.env"
	stateDir  = ".touchgrass"
	dbFile    = ".touchgrass/touchgrass.db"
	manifestN = "touchgrass-backup.json"
)

// owned lists what Wipe may delete.
var owned = []string{marker, "companies.yml", "cv.md", keysFile, stateDir, "reports", "output", "connections.csv"}

// skipped are never exported: re-downloadable caches and SQLite side files.
var skipped = []string{".touchgrass/visa", ".touchgrass/cache", ".touchgrass/touchgrass.db-wal", ".touchgrass/touchgrass.db-shm", ".touchgrass/touchgrass.db-journal"}

// MaxFile is the largest single file exported.
const MaxFile = 256 << 20

// File is one entry of a backup.
type File struct {
	Path   string `json:"path"` // slash-separated, relative to the workspace
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest describes a backup.
type Manifest struct {
	Format       int       `json:"format"`
	App          string    `json:"app"`
	Created      time.Time `json:"created"`
	IncludesKeys bool      `json:"includes_keys"`
	Files        []File    `json:"files"`
	Skipped      []string  `json:"skipped,omitempty"` // left out, with the reason
}

// Options control Export.
type Options struct {
	IncludeKeys bool // include ai-keys.env (API keys): off unless the user asks
	// Snapshot, when set, returns a consistent copy of the database to export
	// in place of the live file (for example made with SQLite VACUUM INTO while
	// the dashboard is running). cleanup is called after the copy is read.
	Snapshot func() (path string, cleanup func(), err error)
	Now      time.Time
}

func isSkipped(rel string) bool {
	for _, s := range skipped {
		if rel == s || strings.HasPrefix(rel, s+"/") {
			return true
		}
	}
	return false
}

// Export writes the workspace at root to w as a zip archive.
func Export(root string, w io.Writer, opt Options) (Manifest, error) {
	return export(root, w, opt, "")
}

// ExportFile writes a backup to the file at dst (created; never overwritten).
func ExportFile(root, dst string, opt Options) (Manifest, error) {
	absDst, err := filepath.Abs(dst)
	if err != nil {
		return Manifest{}, err
	}
	f, err := os.OpenFile(absDst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return Manifest{}, fmt.Errorf("%s already exists; choose another name", dst)
		}
		return Manifest{}, err
	}
	m, err := export(root, f, opt, absDst)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(absDst)
	}
	return m, err
}

func export(root string, w io.Writer, opt Options, self string) (Manifest, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Manifest{}, err
	}
	if _, err := os.Stat(filepath.Join(abs, marker)); err != nil {
		return Manifest{}, fmt.Errorf("%s is not a touchgrass workspace (no %s)", abs, marker)
	}
	now := opt.Now
	if now.IsZero() {
		now = time.Now()
	}
	m := Manifest{Format: 1, App: "touchgrass", Created: now.UTC(), IncludesKeys: opt.IncludeKeys}
	type item struct{ rel, src string }
	var items []item
	err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entries are left out
		}
		rel, _ := filepath.Rel(abs, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if isSkipped(rel) || rel == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || isSkipped(rel) || p == self {
			return nil
		}
		if rel == keysFile && !opt.IncludeKeys {
			m.Skipped = append(m.Skipped, keysFile+" (API keys; export again with keys included to keep them)")
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Size() > MaxFile {
			m.Skipped = append(m.Skipped, fmt.Sprintf("%s (%d MB, too large)", rel, info.Size()>>20))
			return nil
		}
		items = append(items, item{rel, p})
		return nil
	})
	if err != nil {
		return m, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].rel < items[j].rel })
	if opt.Snapshot != nil {
		snap, cleanup, err := opt.Snapshot()
		if err != nil {
			return m, fmt.Errorf("could not snapshot the database: %w", err)
		}
		if cleanup != nil {
			defer cleanup()
		}
		found := false
		for i := range items {
			if items[i].rel == dbFile {
				items[i].src, found = snap, true
			}
		}
		if !found {
			items = append(items, item{dbFile, snap})
		}
	}
	zw := zip.NewWriter(w)
	for _, it := range items {
		f, err := os.Open(it.src)
		if err != nil {
			m.Skipped = append(m.Skipped, it.rel+" (could not read: "+err.Error()+")")
			continue
		}
		hdr := &zip.FileHeader{Name: it.rel, Method: zip.Deflate, Modified: now}
		zf, err := zw.CreateHeader(hdr)
		if err != nil {
			f.Close()
			return m, err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(zf, h), f)
		f.Close()
		if err != nil {
			return m, fmt.Errorf("%s: %w", it.rel, err)
		}
		m.Files = append(m.Files, File{Path: it.rel, Size: n, SHA256: hex.EncodeToString(h.Sum(nil))})
	}
	mf, err := zw.Create(manifestN)
	if err != nil {
		return m, err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	if _, err := mf.Write(b); err != nil {
		return m, err
	}
	return m, zw.Close()
}

// Inspect reads a backup's manifest without extracting anything.
func Inspect(zipPath string) (Manifest, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("could not open the backup: %w", err)
	}
	defer zr.Close()
	return readManifest(&zr.Reader)
}

func readManifest(zr *zip.Reader) (Manifest, error) {
	for _, f := range zr.File {
		if f.Name != manifestN {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return Manifest{}, err
		}
		defer rc.Close()
		var m Manifest
		if err := json.NewDecoder(io.LimitReader(rc, 16<<20)).Decode(&m); err != nil {
			return Manifest{}, fmt.Errorf("the backup's manifest is damaged: %w", err)
		}
		if m.App != "touchgrass" || m.Format != 1 {
			return Manifest{}, errors.New("this is not a touchgrass backup")
		}
		return m, nil
	}
	return Manifest{}, errors.New("this is not a touchgrass backup (no manifest)")
}

// RestoreOptions control Restore.
type RestoreOptions struct {
	Overwrite   bool // replace files that already exist; off by default
	IncludeKeys bool // also restore ai-keys.env when the backup has it
}

// RestoreResult lists what Restore did.
type RestoreResult struct {
	Written []string `json:"written"`
	Skipped []string `json:"skipped,omitempty"`
}

// ErrExists means Restore found files it would overwrite; nothing was written.
var ErrExists = errors.New("files already exist")

// safeRel checks an archive path cannot escape the destination.
func safeRel(name string) (string, bool) {
	if name == "" || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
		return "", false
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != name {
		return "", false
	}
	return clean, true
}

// Restore extracts a backup into root (created if missing). It checks every
// file first and writes nothing if any check fails or, without Overwrite,
// if any file already exists.
func Restore(zipPath, root string, opt RestoreOptions) (RestoreResult, error) {
	var res RestoreResult
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return res, fmt.Errorf("could not open the backup: %w", err)
	}
	defer zr.Close()
	m, err := readManifest(&zr.Reader)
	if err != nil {
		return res, err
	}
	want := map[string]File{}
	hasMarker := false
	for _, f := range m.Files {
		want[f.Path] = f
		if f.Path == marker {
			hasMarker = true
		}
	}
	if !hasMarker {
		return res, errors.New("this backup has no touchgrass.yml, so it is not a full workspace")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return res, err
	}
	type entry struct {
		zf  *zip.File
		rel string
		dst string
	}
	var plan []entry
	var conflicts []string
	for _, zf := range zr.File {
		if zf.Name == manifestN || strings.HasSuffix(zf.Name, "/") {
			continue
		}
		rel, ok := safeRel(zf.Name)
		if !ok {
			return res, fmt.Errorf("unsafe path in backup: %q; nothing was restored", zf.Name)
		}
		mf, listed := want[rel]
		if !listed {
			return res, fmt.Errorf("%s is not in the backup's manifest; nothing was restored", rel)
		}
		if int64(zf.UncompressedSize64) != mf.Size {
			return res, fmt.Errorf("%s has the wrong size; the backup is damaged and nothing was restored", rel)
		}
		if rel == keysFile && !opt.IncludeKeys {
			res.Skipped = append(res.Skipped, keysFile+" (API keys; restore with keys included to bring them back)")
			continue
		}
		dst := filepath.Join(abs, filepath.FromSlash(rel))
		if !strings.HasPrefix(dst, abs+string(filepath.Separator)) {
			return res, fmt.Errorf("unsafe path in backup: %q; nothing was restored", zf.Name)
		}
		if _, err := os.Lstat(dst); err == nil && !opt.Overwrite {
			conflicts = append(conflicts, rel)
		}
		plan = append(plan, entry{zf, rel, dst})
	}
	inZip := map[string]bool{}
	for _, zf := range zr.File {
		inZip[zf.Name] = true
	}
	for p := range want {
		if !inZip[p] {
			return res, fmt.Errorf("%s is listed in the manifest but missing from the backup; nothing was restored", p)
		}
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		show := conflicts
		if len(show) > 8 {
			show = append(show[:8:8], fmt.Sprintf("and %d more", len(conflicts)-8))
		}
		return res, fmt.Errorf("%w in %s: %s. Nothing was restored; restore into an empty folder, or allow overwriting", ErrExists, abs, strings.Join(show, ", "))
	}
	// verify every checksum before writing anything
	for _, e := range plan {
		sum, err := hashZip(e.zf)
		if err != nil {
			return res, err
		}
		if sum != want[e.rel].SHA256 {
			return res, fmt.Errorf("%s does not match its checksum; the backup is damaged and nothing was restored", e.rel)
		}
	}
	for _, e := range plan {
		if err := writeAtomic(e.zf, e.dst, e.rel == keysFile); err != nil {
			return res, fmt.Errorf("%s: %w (restored so far: %d files)", e.rel, err, len(res.Written))
		}
		res.Written = append(res.Written, e.rel)
	}
	return res, nil
}

func hashZip(zf *zip.File) (string, error) {
	rc, err := zf.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(rc, MaxFile+1)); err != nil {
		return "", fmt.Errorf("%s: %w", zf.Name, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeAtomic(zf *zip.File, dst string, private bool) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	mode := os.FileMode(0o644)
	if private {
		mode = 0o600
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".restore-*")
	if err != nil {
		return err
	}
	if _, err := io.Copy(tmp, io.LimitReader(rc, MaxFile+1)); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	os.Chmod(tmp.Name(), mode)
	if err := os.Rename(tmp.Name(), dst); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// WipeOptions control Wipe.
type WipeOptions struct {
	KeepKeys bool // leave ai-keys.env in place
}

// WipeResult lists what Wipe did.
type WipeResult struct {
	Removed []string `json:"removed"`
	Kept    []string `json:"kept,omitempty"` // files touchgrass did not create, left alone
}

// Wipe deletes the touchgrass data in the workspace at root: settings,
// company list, CV, database, reports and generated documents (and the AI
// keys unless KeepKeys). Files touchgrass did not create stay. It refuses
// a folder that is not a workspace, and a home or drive root.
func Wipe(root string, opt WipeOptions) (WipeResult, error) {
	var res WipeResult
	abs, err := filepath.Abs(root)
	if err != nil {
		return res, err
	}
	if _, err := os.Stat(filepath.Join(abs, marker)); err != nil {
		return res, fmt.Errorf("%s is not a touchgrass workspace (no %s); nothing was deleted", abs, marker)
	}
	if home, _ := os.UserHomeDir(); home != "" && sameDir(abs, home) || filepath.Dir(abs) == abs {
		return res, fmt.Errorf("refusing to wipe %s: it is a home or drive folder, not a touchgrass workspace folder", abs)
	}
	// While touchgrass runs, Windows does not let its database go. Find out before anything is deleted.
	if db := filepath.Join(abs, stateDir, "touchgrass.db"); fileExists(db) {
		if err := os.Rename(db, db+".wiping"); err != nil {
			return res, errors.New("touchgrass is still running in this workspace: close the dashboard and try again. Nothing was deleted")
		}
		if err := os.Rename(db+".wiping", db); err != nil {
			return res, err
		}
	}
	for _, name := range owned {
		if name == keysFile && opt.KeepKeys {
			continue
		}
		p := filepath.Join(abs, name)
		if _, err := os.Lstat(p); err != nil {
			continue
		}
		if err := os.RemoveAll(p); err != nil {
			return res, fmt.Errorf("could not delete %s: %w", name, err)
		}
		res.Removed = append(res.Removed, name)
	}
	if left, _ := os.ReadDir(abs); len(left) == 0 {
		os.Remove(abs)
	} else {
		for _, e := range left {
			res.Kept = append(res.Kept, e.Name())
		}
	}
	return res, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func sameDir(a, b string) bool {
	ca, _ := filepath.Abs(a)
	cb, _ := filepath.Abs(b)
	return strings.EqualFold(filepath.Clean(ca), filepath.Clean(cb))
}
