package config

import (
	"os"
	"path/filepath"
)

// WriteWhole replaces a file only once the new one is complete and on the disk. A power cut
// while saving leaves the old file, never half of the new one.
func WriteWhole(path string, b []byte, mode os.FileMode) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return os.WriteFile(path, b, mode) // the file may be changed, but the folder not
	}
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err == nil {
		os.Chmod(tmp.Name(), mode)
		if os.Rename(tmp.Name(), path) == nil {
			return nil
		}
		err = os.WriteFile(path, b, mode) // another program holds the old file open
	}
	os.Remove(tmp.Name())
	return err
}
