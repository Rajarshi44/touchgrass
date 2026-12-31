// Package workspace locates and initialises a touchgrass workspace: the folder
// that holds the user's CV, settings, AI keys and the local database.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Marker is the settings file whose presence makes a folder a workspace.
const Marker = "touchgrass.yml"

// Workspace is a resolved workspace folder and the paths inside it.
type Workspace struct {
	Root string
}

func (w Workspace) Settings() string  { return filepath.Join(w.Root, Marker) }
func (w Workspace) Companies() string { return filepath.Join(w.Root, "companies.yml") }
func (w Workspace) CV() string        { return filepath.Join(w.Root, "cv.md") }
func (w Workspace) Keys() string      { return filepath.Join(w.Root, "ai-keys.env") }
func (w Workspace) StateDir() string  { return filepath.Join(w.Root, ".touchgrass") }
func (w Workspace) DB() string        { return filepath.Join(w.StateDir(), "touchgrass.db") }
func (w Workspace) Reports() string   { return filepath.Join(w.Root, "reports") }
func (w Workspace) Output() string    { return filepath.Join(w.Root, "output") }

// Find resolves the workspace: $TOUCHGRASS_HOME if set, else the nearest
// folder at or above dir that contains touchgrass.yml.
func Find(dir string) (Workspace, error) {
	if home := os.Getenv("TOUCHGRASS_HOME"); home != "" {
		abs, err := filepath.Abs(home)
		if err != nil {
			return Workspace{}, err
		}
		if _, err := os.Stat(filepath.Join(abs, Marker)); err != nil {
			return Workspace{}, fmt.Errorf("TOUCHGRASS_HOME=%s has no %s: run `touchgrass init` there", abs, Marker)
		}
		return Workspace{Root: abs}, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Workspace{}, err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, Marker)); err == nil {
			return Workspace{Root: d}, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	// AI tools start the MCP server from their own folder: fall back to ~/touchgrass.
	if d := DefaultDir(); d != "" {
		if _, err := os.Stat(filepath.Join(d, Marker)); err == nil {
			return Workspace{Root: d}, nil
		}
	}
	return Workspace{}, ErrNotFound
}

// DefaultDir is ~/touchgrass, the suggested workspace location.
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "touchgrass")
}

// ErrNotFound means no workspace was found from the current folder.
var ErrNotFound = errors.New("no touchgrass workspace found here or in ~/touchgrass: run `touchgrass init ~/touchgrass` (or set TOUCHGRASS_HOME)")

// Init creates the workspace skeleton in dir, writing only files that do not exist yet.
// It returns the paths it created.
func Init(dir string, files map[string]string) (Workspace, []string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Workspace{}, nil, err
	}
	w := Workspace{Root: abs}
	for _, d := range []string{w.Root, w.StateDir(), w.Reports(), w.Output()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return w, nil, err
		}
	}
	var created []string
	for name, content := range files {
		p := filepath.Join(w.Root, name)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return w, created, err
		}
		created = append(created, name)
	}
	return w, created, nil
}
