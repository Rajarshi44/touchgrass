package ats

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Finding company boards without knowing the company's name: Common Crawl, a public
// archive of the web, publishes a sorted list of every address it has seen. The part
// under boards.greenhouse.io (and the like) names the boards that exist. The list is
// huge, so only the slices needed are downloaded: a table of contents (cluster.idx)
// says which compressed block starts at which address.

// CrawlInfo and CrawlData are Common Crawl's servers, replaceable in tests.
var (
	CrawlInfo = "https://index.commoncrawl.org/collinfo.json"
	CrawlData = "https://data.commoncrawl.org/cc-index/collections/"
)

// boardHosts are the sites whose addresses name a company's board. key is how the
// sorted list writes the host: labels reversed. Where sub is set the board is the subdomain.
var boardHosts = []struct {
	key, ats string
	sub      bool
}{
	{"io,greenhouse,boards)/", "greenhouse", false},
	{"io,greenhouse,job-boards)/", "greenhouse", false},
	{"co,lever,jobs)/", "lever", false},
	{"com,ashbyhq,jobs)/", "ashby", false},
	{"com,smartrecruiters,jobs)/", "smartrecruiters", false},
	{"com,recruitee,", "recruitee", true},
	{"com,workable,apply)/", "workable", false},
	{"com,traffit,", "traffit", true},
	{"com,dvinci-hr,", "dvinci", true},
	{"com,hirehive,", "hirehive", true},
	{"com,easycruit,", "easycruit", true},
	{"co,homerun,", "homerun", true},
	{"com,trakstar,hire,", "trakstar", true},
	{"com,varbi,", "varbi", true},
	{"io,softgarden,", "softgarden", true},
	{"com,freshteam,", "freshteam", true},
	{"co,welcomekit,", "welcomekit", true},
	{"com,comeet)/jobs", "comeet", false},
	{"com,jobvite,jobs)/", "jobvite", false},
	{"com,talentio,open)/r", "talentio", false},
	{"ai,kula,careers)/", "kula", false},
	{"co,hrmos)/pages", "hrmos", false},
	{"careers,herp)/v1", "herp", false},
}

var (
	boardName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,60}$`)
	worldName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,80}$`)
	notABoard  = regexp.MustCompile(`(?i)^(embed|api|assets?|static|favicon.*|robots.*|sitemap.*|.*\.(txt|xml|js|css|png|ico|json|php|html?)|users?|login|jobs?|search|oneclick-ui|internal|v1|undefined|null|www|app|docs|support|help|blog|careers|status|cdn|mail)$`)
	crawlPause = 200 * time.Millisecond
)

// boardIn returns the board an address belongs to, or "".
func boardIn(raw, system string, sub bool) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if _, ok := Providers[system].(*worldBoard); ok { // these know their own addresses
		r, ok := detectWorld(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), strings.FieldsFunc(u.Path, isSlash))
		if !ok || r.ATS != system || !worldName.MatchString(r.Board) || notABoard.MatchString(r.Board) {
			return ""
		}
		return r.Board
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	if sub {
		name, _, _ = strings.Cut(u.Hostname(), ".")
	} else if name == "embed" { // boards.greenhouse.io/embed/job_board?for=acme
		name = u.Query().Get("for")
	}
	if !boardName.MatchString(name) || notABoard.MatchString(name) {
		return ""
	}
	return name
}

// part downloads n bytes of a file from byte offset at.
func part(ctx context.Context, c *Client, link string, at, n int64) ([]byte, error) {
	ctx = context.WithValue(ctx, headerKey{}, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", at, at+n-1)})
	b, err := c.GetBytes(ctx, link)
	if err != nil && strings.Contains(err.Error(), "HTTP 416") { // past the end
		return nil, nil
	}
	return b, err
}

type crawlBlock struct {
	file  string
	at, n int64
}

// crawlBlocks finds the blocks that hold addresses starting with key.
func crawlBlocks(ctx context.Context, c *Client, toc, key string) ([]crawlBlock, error) {
	const step = 16 << 10
	lineKey := func(l string) string { k, _, _ := strings.Cut(l, " "); return k }
	// Binary search for the last slice whose first whole line sorts before key.
	lo, hi := int64(0), int64(1<<30)
	for hi-lo > step {
		mid := (lo + hi) / 2
		b, err := part(ctx, c, toc, mid, step)
		if err != nil {
			return nil, err
		}
		ls := strings.Split(string(b), "\n")
		if len(ls) < 3 || lineKey(ls[1]) >= key { // ls[0] is cut
			hi = mid
		} else {
			lo = mid
		}
	}
	b, err := part(ctx, c, toc, lo, 1<<20) // room for thousands of blocks
	if err != nil {
		return nil, err
	}
	ls := strings.Split(string(b), "\n")
	if lo > 0 {
		ls = ls[1:]
	}
	var out []crawlBlock
	for _, l := range ls {
		f := strings.Split(l, "\t")
		if len(f) < 4 {
			continue
		}
		at, e1 := strconv.ParseInt(f[2], 10, 64)
		n, e2 := strconv.ParseInt(f[3], 10, 64)
		if e1 != nil || e2 != nil {
			continue
		}
		k := lineKey(f[0])
		if k >= key && !strings.HasPrefix(k, key) {
			break
		}
		if k < key { // the block before the first match can end with matches
			out = out[:0]
		}
		out = append(out, crawlBlock{f[1], at, n})
	}
	return out, nil
}

// CrawlBoards lists the company boards seen by the latest crawls (at most three).
// Some have closed since: BuildIndex finds out which still answer.
// only limits the search to some systems ("hrmos,herp"); "" means all.
func CrawlBoards(ctx context.Context, c *Client, crawls int, only string, progress func(msg string)) ([]IndexBoard, error) {
	var info []struct {
		ID string `json:"id"`
	}
	if err := c.GetJSON(ctx, CrawlInfo, &info); err != nil {
		return nil, fmt.Errorf("Common Crawl: %w", err)
	}
	found := map[string]IndexBoard{}
	var lastErr error
	for i := 0; i < len(info) && i < min(crawls, 3); i++ {
		dir := CrawlData + info[i].ID + "/indexes/"
		for _, h := range boardHosts {
			if only != "" && !slices.Contains(strings.Split(only, ","), h.ats) {
				continue
			}
			blocks, err := crawlBlocks(ctx, c, dir+"cluster.idx", h.key)
			if err != nil {
				lastErr = err
				continue
			}
			for _, bl := range blocks {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(crawlPause):
				}
				data, err := part(ctx, c, dir+bl.file, bl.at, bl.n)
				if err != nil {
					lastErr = err
					continue
				}
				gz, err := gzip.NewReader(bytes.NewReader(data))
				if err != nil {
					lastErr = err
					continue
				}
				sc := bufio.NewScanner(gz)
				sc.Buffer(nil, 4<<20)
				for sc.Scan() {
					l := sc.Text()
					j := strings.Index(l, "{")
					if j < 0 || !strings.HasPrefix(l, h.key) {
						continue
					}
					var row struct {
						URL string `json:"url"`
					}
					if json.Unmarshal([]byte(l[j:]), &row) != nil {
						continue
					}
					if b := boardIn(row.URL, h.ats, h.sub); b != "" {
						k := h.ats + "/" + strings.ToLower(b)
						if _, ok := found[k]; !ok {
							found[k] = IndexBoard{Name: prettyBoard(b), ATS: h.ats, Board: b}
						}
					}
				}
			}
			if progress != nil {
				progress(fmt.Sprintf("%s: %s, %d blocks, %d boards so far", info[i].ID, h.ats, len(blocks), len(found)))
			}
		}
	}
	if len(found) == 0 {
		return nil, errors.Join(errors.New("Common Crawl gave no boards; try again later"), lastErr)
	}
	out := make([]IndexBoard, 0, len(found))
	for _, b := range found {
		out = append(out, b)
	}
	sort.Slice(out, func(i, k int) bool {
		return out[i].ATS+"/"+strings.ToLower(out[i].Board) < out[k].ATS+"/"+strings.ToLower(out[k].Board)
	})
	return out, nil
}
