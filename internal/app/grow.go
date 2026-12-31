package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/index"
	"github.com/Rajarshi44/touchgrass/internal/ats"
)

// touchgrass finds new companies by itself. A posting on a job site or a student list
// usually links to the company's own job board; each scan notes the boards it had not
// seen before, and from then on reads them directly, with every other job they list.

// grownBoard is a company board found through a posting.
type grownBoard struct {
	ats.IndexBoard
	Found time.Time `json:"found"`
	Via   string    `json:"via"` // the source whose posting led to it
}

var grownMu sync.Mutex

func (a *App) grownPath() string { return filepath.Join(a.WS.StateDir(), "boards.json") }

func (a *App) grownBoards() []grownBoard {
	var out []grownBoard
	if b, err := os.ReadFile(a.grownPath()); err == nil {
		json.Unmarshal(b, &out)
	}
	return out
}

func boardKey(b ats.IndexBoard) string { return strings.ToLower(b.ATS + "/" + b.Board) }

// boardLog notes, during a scan, the boards that postings link to.
type boardLog struct {
	mu    sync.Mutex
	known map[string]bool
	now   time.Time
	found []grownBoard
}

func (a *App) newBoardLog() *boardLog {
	l := &boardLog{known: map[string]bool{}, now: a.Now()}
	for _, b := range a.knownBoards() {
		l.known[boardKey(b)] = true
	}
	return l
}

func (l *boardLog) read(p ats.Posting, company string) {
	p.Company = company
	b, ok := ats.BoardOf(p)
	if !ok {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if k := boardKey(b); !l.known[k] {
		l.known[k] = true
		l.found = append(l.found, grownBoard{IndexBoard: b, Found: l.now, Via: p.Source})
	}
}

// save adds the new boards to the list on this computer and says how many there were.
func (a *App) saveBoards(l *boardLog) (int, error) {
	if len(l.found) == 0 {
		return 0, nil
	}
	grownMu.Lock() // the scan and the reading of its best matches both add boards
	defer grownMu.Unlock()
	all, have, n := a.grownBoards(), map[string]bool{}, 0
	for _, g := range all {
		have[boardKey(g.IndexBoard)] = true
	}
	for _, g := range l.found {
		if k := boardKey(g.IndexBoard); !have[k] {
			have[k] = true
			all = append(all, g)
			n++
		}
	}
	if n == 0 {
		return 0, nil
	}
	b, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return 0, err
	}
	return n, writeWhole(a.grownPath(), b)
}

// writeWhole replaces a file only once the new one is complete.
func writeWhole(path string, b []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// knownBoards is every board touchgrass can read in bulk: the lists it ships with, the
// user's companies and the ones found through postings.
func (a *App) knownBoards() []ats.IndexBoard {
	out, _ := index.Boards()
	var more []ats.IndexBoard
	for _, c := range a.Companies() {
		more = append(more, ats.IndexBoard{Name: c.Name, ATS: c.ATS, Board: c.Board})
	}
	for _, g := range a.grownBoards() {
		more = append(more, g.IndexBoard)
	}
	return index.Merge(out, more)
}

// FreshenBoards reads the n boards not read for the longest time, newly found ones first,
// into the job index on this computer. Run with every scan, it goes round all of them.
func (a *App) FreshenBoards(ctx context.Context, n int) (read, jobs int, err error) {
	if n <= 0 || !indexMu.TryLock() { // already being read in full
		return 0, 0, nil
	}
	defer indexMu.Unlock()
	var ix ats.Index
	if data, err := os.ReadFile(a.localIndex()); err == nil {
		if ix, err = ats.ReadIndex(data); err != nil {
			ix = ats.Index{} // unreadable: start it again
		}
	}
	now := a.Now()
	if ix.Read == nil && now.Sub(ix.Built) < 24*time.Hour {
		return 0, 0, nil // everything was read a moment ago
	}
	mine := map[string]bool{} // read in every scan as companies of the user's own
	for _, c := range a.Companies() {
		mine[boardKey(ats.IndexBoard{ATS: c.ATS, Board: c.Board})] = c.IsEnabled()
	}
	found := map[string]bool{}
	for _, g := range a.grownBoards() {
		found[boardKey(g.IndexBoard)] = true
	}
	last := func(b ats.IndexBoard) int64 {
		if at := max(ix.Read[boardKey(b)], ix.Tried[boardKey(b)]); at > 0 {
			return at
		}
		if found[boardKey(b)] {
			return -1
		}
		return 0
	}
	var due []ats.IndexBoard
	for _, b := range a.knownBoards() {
		if at := last(b); !mine[boardKey(b)] && (at <= 0 || now.Sub(time.Unix(at, 0)) > 20*time.Hour) && b.ATS != "workable" {
			due = append(due, b)
		}
	}
	sort.SliceStable(due, func(i, k int) bool { return last(due[i]) < last(due[k]) })
	due = due[:min(n, len(due))]
	if len(due) == 0 {
		return 0, 0, nil
	}
	read, jobs = ix.Refresh(ctx, ats.NewClient(20*time.Second), due, now)
	if read == 0 {
		return 0, 0, nil
	}
	return read, jobs, ats.SaveIndex(a.localIndex(), ix)
}

// GrowthInfo says how many company boards touchgrass knows and how the list is growing.
type GrowthInfo struct {
	Boards  int            `json:"boards"`   // known in all
	Found   int            `json:"found"`    // of those, found by this user's scans
	Week    int            `json:"week"`     // found in the last seven days
	ReadDay int            `json:"read_day"` // read in the last 24 hours
	Via     map[string]int `json:"via,omitempty"`
}

// Growth reports on the board list.
func (a *App) Growth() GrowthInfo {
	in := GrowthInfo{Boards: len(a.knownBoards()), Via: map[string]int{}}
	for _, g := range a.grownBoards() {
		in.Found++
		in.Via[g.Via]++
		if a.Now().Sub(g.Found) < 7*24*time.Hour {
			in.Week++
		}
	}
	in.ReadDay = atoi(a.DB.KV("boards:read:" + a.Now().Format("2006-01-02")))
	return in
}
