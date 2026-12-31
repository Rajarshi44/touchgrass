package app

import (
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/llm"
)

// keysMu: a scan may renew the mail token while the user saves a key. Another touchgrass process
// is not held up by it.
var keysMu sync.Mutex

// WriteKey sets one line of ai-keys.env and leaves the others as they are.
func WriteKey(path, name, value string) error {
	keysMu.Lock()
	defer keysMu.Unlock()
	_, err := writeKey(path, name, value, nil)
	return err
}

// SwapKey is WriteKey for a value that takes the place of another: when the file holds something
// else by now, it stays as it is.
func SwapKey(path, name, old, value string) (bool, error) {
	keysMu.Lock()
	defer keysMu.Unlock()
	return writeKey(path, name, value, &old)
}

func writeKey(path, name, value string, old *string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err // written now, the file would lose every other key
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	done := false
	for i, l := range lines {
		n, v, ok := llm.ParseKeyLine(l)
		if ok && n == name {
			if old != nil && v != *old {
				return false, nil
			}
			lines[i] = name + "=" + value
			done = true
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if !done && old != nil {
		return false, nil
	}
	if !done {
		lines = append(lines, name+"="+value)
	}
	return true, config.WriteWhole(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// SetKey writes a key and uses it from now on.
func (a *App) SetKey(name, value string) error {
	if err := WriteKey(a.WS.Keys(), name, value); err != nil {
		return err
	}
	return a.Reload()
}
