package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/index"
	"github.com/Rajarshi44/touchgrass/internal/ats"
)

func (a *App) localIndex() string { return filepath.Join(a.WS.StateDir(), "jobs.json.gz") }

// IndexInfo says how many boards touchgrass knows and when they were last read here.
type IndexInfo struct {
	Boards int    `json:"boards"`
	Built  string `json:"built,omitempty"`
}

// IndexStatus reports on the job index kept on this computer.
func (a *App) IndexStatus() IndexInfo {
	b, _ := index.Boards()
	in := IndexInfo{Boards: len(b)}
	if st, err := os.Stat(a.localIndex()); err == nil {
		in.Built = st.ModTime().UTC().Format(time.RFC3339)
	}
	return in
}

var indexMu sync.Mutex

// BuildLocalIndex reads every known company board now and keeps the result on this
// computer; the "index" source then uses it, so nothing has to be published anywhere.
func (a *App) BuildLocalIndex(ctx context.Context, progress func(done, total int)) (jobs, boards int, err error) {
	if !indexMu.TryLock() {
		return 0, 0, errors.New("the company boards are already being read")
	}
	defer indexMu.Unlock()
	list, err := index.Boards()
	if err != nil {
		return 0, 0, err
	}
	ix := ats.BuildIndex(ctx, ats.NewClient(45*time.Second), list, func(done, total int, _ string, _ int, _ error) {
		if progress != nil {
			progress(done, total)
		}
	})
	if ctx.Err() != nil {
		return 0, 0, fmt.Errorf("stopped before all boards were read: %w", ctx.Err())
	}
	if ix.Boards == 0 {
		return 0, 0, errors.New("no company board could be read; check your connection")
	}
	if err := ats.SaveIndex(a.localIndex(), ix); err != nil {
		return 0, 0, err
	}
	a.DB.SetKV("feed:index", "") // the next scan reads the new file
	return len(ix.Jobs), ix.Boards, nil
}
