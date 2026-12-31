package ats

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// The shared job index: one small file listing every open job on a few hundred public
// company boards, rebuilt each night by a GitHub Action in the touchgrass repository
// and published as a release file. A scan downloads that one file in place of asking
// each board, so it is fast and puts no load on the boards. Nothing about the user is
// sent to get it: it is a plain download, the same for everyone.

// IndexJob is one posting in the index (short keys keep the file small).
type IndexJob struct {
	Source   string `json:"s"`
	Board    string `json:"b"`
	ID       string `json:"i,omitempty"`
	Company  string `json:"c"`
	Title    string `json:"t"`
	Location string `json:"l,omitempty"`
	Remote   bool   `json:"r,omitempty"`
	URL      string `json:"u"`
	Posted   int64  `json:"p,omitempty"` // unix seconds
}

// Index is the published file.
type Index struct {
	Built time.Time `json:"built"` // when every board was last read; zero for a copy grown a part at a time
	// Read says when each board ("ats/board") was last read, in unix seconds, in a local copy.
	Read   map[string]int64 `json:"read,omitempty"`
	Boards int              `json:"boards"`
	Failed []string         `json:"failed,omitempty"`
	Jobs   []IndexJob       `json:"jobs"`
	Tried  map[string]int64 `json:"tried,omitempty"` // boards that could not be read, and when that was last seen
	cut    []string         // not reached before the time was up
}

// IndexBoard is one board to index.
type IndexBoard struct {
	Name  string `yaml:"name" json:"name"`
	ATS   string `yaml:"ats" json:"ats"`
	Board string `yaml:"board" json:"board"`
}

// CheckBoards says how many jobs each board lists, reading as little of it as it can
// ("ats/board" in lower case → jobs, at least 1).
func CheckBoards(ctx context.Context, c *Client, boards []IndexBoard, progress func(done, total int)) map[string]Checked {
	ix := BuildIndex(context.WithValue(ctx, probeKey{}, true), c, boards, func(done, total int, _ string, _ int, _ error) {
		if progress != nil {
			progress(done, total)
		}
	})
	open := map[string]Checked{}
	for _, j := range ix.Jobs {
		k := strings.ToLower(j.Source + "/" + j.Board)
		open[k] = Checked{Jobs: open[k].Jobs + 1, Name: firstNonEmptyStr(open[k].Name, j.Company)}
	}
	return open
}

// Checked is what a look at a board showed: how many jobs, and what the employer calls itself.
type Checked struct {
	Jobs int
	Name string
}

// BuildIndex reads every board (a few at a time from each system) and returns the index.
func BuildIndex(ctx context.Context, c *Client, boards []IndexBoard, progress func(done, total int, name string, n int, err error)) Index {
	ix := Index{Built: time.Now().UTC()}
	var mu sync.Mutex
	sems := map[string]chan struct{}{} // one queue per system, so a slow one holds up only itself
	for _, b := range boards {
		if sems[b.ATS] == nil {
			n := 8
			switch b.ATS {
			case "workable", "jazzhr": // one limits bursts, the other serves every company from one address
				n = 3
			case "workday": // every company has its own address, so this is about one request each
				n = 16
			}
			if w, ok := Providers[b.ATS].(*worldBoard); ok && !strings.HasPrefix(w.host, ".") {
				n = 3 // all its companies are on one server
			}
			sems[b.ATS] = make(chan struct{}, n)
		}
	}
	var wg sync.WaitGroup
	done := 0
	for _, b := range boards {
		wg.Add(1)
		go func(b IndexBoard) {
			defer wg.Done()
			sem := sems[b.ATS]
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				mu.Lock()
				ix.cut = append(ix.cut, b.ATS+"/"+b.Board)
				mu.Unlock()
				return
			}
			var posts []Posting
			err := fmt.Errorf("unknown ats %q", b.ATS)
			if p, ok := Providers[strings.ToLower(b.ATS)]; ok {
				bctx, cancel := context.WithTimeout(context.WithValue(ctx, lightKey{}, true), 2*time.Minute)
				posts, err = p.List(bctx, c, b.Board, b.Name)
				err = Enough(err)
				cancel()
			}
			mu.Lock()
			defer mu.Unlock()
			done++
			if ctx.Err() != nil { // time ran out while reading it: neither read nor broken
				ix.cut = append(ix.cut, b.ATS+"/"+b.Board)
			} else if err != nil {
				ix.Failed = append(ix.Failed, b.ATS+"/"+b.Board)
			} else {
				ix.Boards++
				for _, p := range posts {
					j := IndexJob{Source: p.Source, Board: b.Board, ID: p.ExternalID, Company: firstNonEmptyStr(p.Company, b.Name),
						Title: p.Title, Location: p.Location, Remote: p.Remote, URL: p.URL}
					if p.PostedAt != nil {
						j.Posted = p.PostedAt.Unix()
					}
					if j.URL != "" && j.Title != "" {
						ix.Jobs = append(ix.Jobs, j)
					}
				}
			}
			if progress != nil {
				progress(done, len(boards), b.Name, len(posts), err)
			}
		}(b)
	}
	wg.Wait()
	sort.Slice(ix.Jobs, func(i, k int) bool { return ix.Jobs[i].URL < ix.Jobs[k].URL })
	sort.Strings(ix.Failed)
	return ix
}

// WriteIndex writes the index as gzipped JSON.
func WriteIndex(w io.Writer, ix Index) error {
	gz := gzip.NewWriter(w)
	if err := json.NewEncoder(gz).Encode(ix); err != nil {
		return err
	}
	return gz.Close()
}

// SaveIndex writes the index to a file, replacing the old one only when it is complete.
func SaveIndex(path string, ix Index) error {
	f, err := os.CreateTemp(filepath.Dir(path), "index-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := WriteIndex(f, ix); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// LocalIndex is the index kept on this computer, if any. The app sets it.
var LocalIndex string

// boardStale is how long a board's jobs in the local index are believed without reading it again.
const boardStale = 14 * 24 * time.Hour

// Refresh reads some boards and puts what they list now in place of what the index held
// for them. Jobs of boards not read for two weeks are dropped: many will have closed.
func (ix *Index) Refresh(ctx context.Context, c *Client, boards []IndexBoard, now time.Time) (read, jobs int) {
	key := func(source, board string) string { return strings.ToLower(source + "/" + board) }
	if ix.Read == nil {
		ix.Read = map[string]int64{}
		for _, j := range ix.Jobs { // a copy from before reads were recorded: all read when it was built
			ix.Read[key(j.Source, j.Board)] = ix.Built.Unix()
		}
	}
	got := BuildIndex(ctx, c, boards, nil)
	missed := map[string]bool{}
	for _, f := range got.cut {
		missed[strings.ToLower(f)] = true
	}
	if ix.Tried == nil {
		ix.Tried = map[string]int64{}
	}
	for _, f := range got.Failed {
		missed[strings.ToLower(f)] = true
		ix.Tried[strings.ToLower(f)] = now.Unix() // a broken board waits its turn like the others
	}
	fresh := map[string]bool{}
	for _, b := range boards {
		if k := key(b.ATS, b.Board); !missed[k] {
			fresh[k] = true
			delete(ix.Tried, k)
			ix.Read[k] = now.Unix()
		}
	}
	keep := ix.Jobs[:0]
	for _, j := range ix.Jobs {
		k := key(j.Source, j.Board)
		if !fresh[k] && now.Sub(time.Unix(ix.Read[k], 0)) < boardStale {
			keep = append(keep, j)
		}
	}
	for _, j := range got.Jobs {
		if fresh[key(j.Source, j.Board)] {
			keep = append(keep, j)
			jobs++
		}
	}
	ix.Jobs, ix.Boards = keep, 0
	for _, at := range ix.Read {
		if now.Sub(time.Unix(at, 0)) < boardStale {
			ix.Boards++
		}
	}
	return len(fresh), jobs
}

// loadIndexes returns the index kept here and the published one. The published one is
// asked for only when this computer has not read every board itself in the last two days.
func loadIndexes(ctx context.Context, c *Client) ([]Index, error) {
	var out []Index
	if data, err := os.ReadFile(LocalIndex); err == nil {
		if ix, err := ReadIndex(data); err == nil {
			out = append(out, ix)
			if time.Since(ix.Built) < 48*time.Hour {
				return out, nil
			}
		}
	}
	data, err := c.GetBytes(ctx, FeedBase["index"])
	if err != nil {
		if errors.Is(err, ErrNotFound) || len(out) > 0 { // not published yet, or the copy here will do
			return out, nil
		}
		return nil, err
	}
	ix, err := ReadIndex(data)
	if err != nil {
		return out, fmt.Errorf("the job index is unreadable: %w", err)
	}
	return append(out, ix), nil
}

// ReadIndex reads a gzipped index.
func ReadIndex(data []byte) (Index, error) {
	var ix Index
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return ix, err
	}
	defer gz.Close()
	err = json.NewDecoder(io.LimitReader(gz, 512<<20)).Decode(&ix)
	return ix, err
}

type indexFeed struct{}

func (indexFeed) Name() string  { return "index" }
func (indexFeed) Label() string { return "touchgrass job index: thousands of company boards" }
func (indexFeed) Home() string {
	return "https://github.com/Rajarshi44/touchgrass/releases/tag/job-index"
}
func (indexFeed) Interval() time.Duration { return 12 * time.Hour }
func (indexFeed) Keys() []string          { return nil }

func (indexFeed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	list, err := loadIndexes(ctx, c)
	if err != nil {
		return nil, err
	}
	var out []Posting
	seen := map[string]bool{}
	for _, ix := range list {
		for _, j := range ix.Jobs {
			if seen[j.URL] || !titleHasAny(j.Title, q.Keywords) {
				continue
			}
			seen[j.URL] = true
			p := Posting{Source: j.Source, Board: j.Board, ExternalID: j.ID, Company: j.Company, Title: j.Title,
				Location: j.Location, Remote: j.Remote, URL: j.URL}
			if j.Posted > 0 {
				p.PostedAt = unixTime(j.Posted)
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// titleHasAny reports whether a title holds every word of at least one keyword
// ("software engineer intern" matches "Software Engineer, Intern (Summer)"). No keywords = everything.
func titleHasAny(title string, keywords []string) bool {
	if len(keywords) == 0 {
		return true
	}
	t := " " + strings.ToLower(nonWord.ReplaceAllString(title, " ")) + " "
	for _, k := range keywords {
		words := strings.Fields(strings.ToLower(nonWord.ReplaceAllString(k, " ")))
		all := len(words) > 0
		for _, w := range words {
			if !strings.Contains(t, " "+w) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}
