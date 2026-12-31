package ats

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCrawlBoards(t *testing.T) {
	old := crawlPause
	crawlPause = 0
	gz := func(lines ...string) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		fmt.Fprintln(w, strings.Join(lines, "\n"))
		w.Close()
		return b.Bytes()
	}
	// The first block starts before Greenhouse's addresses and ends inside them.
	b1 := gz(`io,example)/x 20261201 {"url":"https://example.io/x"}`,
		`io,greenhouse,boards)/acme/jobs/1 20261201 {"url": "https://boards.greenhouse.io/acme/jobs/1"}`)
	b2 := gz(`io,greenhouse,boards)/embed/job_board?for=globex 20261201 {"url": "https://boards.greenhouse.io/embed/job_board?for=globex"}`,
		`io,greenhouse,boards)/robots.txt 20261201 {"url": "https://boards.greenhouse.io/robots.txt"}`,
		`io,other)/evil 20261201 {"url": "https://other.io/evil"}`)
	b3 := gz(`com,recruitee,initech)/o/dev 20261201 {"url": "https://initech.recruitee.com/o/dev"}`)
	var toc strings.Builder
	for i := 0; i < 2000; i++ { // enough lines that the search has to jump
		fmt.Fprintf(&toc, "aaa,site%06d)/ 20261201\tcdx-0.gz\t0\t1\t%d\n", i, i)
	}
	fmt.Fprintf(&toc, "com,recruitee,initech)/o/dev 20261201\tcdx-1.gz\t%d\t%d\t1\n", len(b1)+len(b2), len(b3))
	fmt.Fprintf(&toc, "io,example)/x 20261201\tcdx-1.gz\t0\t%d\t2\n", len(b1))
	fmt.Fprintf(&toc, "io,greenhouse,boards)/embed 20261201\tcdx-1.gz\t%d\t%d\t3\n", len(b1), len(b2))
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&toc, "zzz,site%06d)/ 20261201\tcdx-0.gz\t0\t1\t%d\n", i, i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "collinfo.json"):
			w.Write([]byte(`[{"id":"CC-1"}]`))
		case strings.HasSuffix(r.URL.Path, "cluster.idx"):
			http.ServeContent(w, r, "", time.Time{}, strings.NewReader(toc.String()))
		case strings.HasSuffix(r.URL.Path, "cdx-1.gz"):
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(append(append(append([]byte{}, b1...), b2...), b3...)))
		case strings.HasSuffix(r.URL.Path, "cdx-0.gz"): // the block before the first match may be looked at
			w.WriteHeader(404)
		default:
			t.Errorf("asked for %s", r.URL.Path)
		}
	}))
	i0, d0 := CrawlInfo, CrawlData
	CrawlInfo, CrawlData = srv.URL+"/collinfo.json", srv.URL+"/"
	t.Cleanup(func() { srv.Close(); crawlPause, CrawlInfo, CrawlData = old, i0, d0 })
	got, err := CrawlBoards(context.Background(), NewClient(5*time.Second), 1, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range got {
		names = append(names, b.ATS+"/"+b.Board)
	}
	if s := strings.Join(names, " "); s != "greenhouse/acme greenhouse/globex recruitee/initech" {
		t.Errorf("boards: %s", s)
	}
}

func TestLocalIndexIsUsed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json.gz")
	ix := Index{Built: time.Now(), Jobs: []IndexJob{{Source: "greenhouse", Board: "acme", Company: "Acme", Title: "Software Engineer", URL: "https://boards.greenhouse.io/acme/jobs/1"}}}
	if err := SaveIndex(path, ix); err != nil {
		t.Fatal(err)
	}
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asked++; w.WriteHeader(404) }))
	t.Cleanup(srv.Close)
	withBase(t, "index", srv.URL)
	LocalIndex = path
	t.Cleanup(func() { LocalIndex = "" })
	q := Query{Keywords: []string{"software engineer"}}
	c := NewClient(5 * time.Second)
	if p := mustSearch(t, "index", c, q); len(p) != 1 || asked != 0 {
		t.Errorf("fresh local index: %d postings, %d downloads", len(p), asked)
	}
	ix.Built = time.Now().Add(-7 * 24 * time.Hour)
	if err := SaveIndex(path, ix); err != nil {
		t.Fatal(err)
	}
	if p := mustSearch(t, "index", c, q); len(p) != 1 || asked != 1 {
		t.Errorf("old local index with none published: %d postings, %d downloads", len(p), asked)
	}
}
