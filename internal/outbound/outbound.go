// Package outbound records every request touchgrass sends off this computer, so the
// user can see exactly what left it: where to, why and how much. Bodies are never kept.
package outbound

import (
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Entry is one request that left this computer.
type Entry struct {
	At       time.Time `json:"at"`
	Purpose  string    `json:"purpose"` // jobs, ai, notify, visa data, email, apply
	Method   string    `json:"method"`  // GET, POST, IMAP, BROWSER, CLI
	Host     string    `json:"host"`
	Path     string    `json:"path"` // no query string: keys travel there
	Status   int       `json:"status,omitempty"`
	Sent     int64     `json:"sent_bytes"`
	Received int64     `json:"received_bytes"`
	Err      string    `json:"error,omitempty"`
}

var (
	mu   sync.RWMutex
	sink func(Entry)
)

// SetSink sets where entries go (nil stops recording).
func SetSink(f func(Entry)) { mu.Lock(); sink = f; mu.Unlock() }

// Record stores one entry. Requests to this computer itself are not outbound.
func Record(e Entry) {
	if Local(e.Host) {
		return
	}
	mu.RLock()
	f := sink
	mu.RUnlock()
	if f == nil {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	f(e)
}

// Local says whether host is this computer.
func Local(host string) bool {
	h := host
	if hh, _, err := net.SplitHostPort(host); err == nil {
		h = hh
	}
	h = strings.Trim(strings.ToLower(h), "[]")
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

type transport struct {
	purpose string
	base    http.RoundTripper
}

// Transport wraps base (nil = the default) so each request is recorded under purpose.
func Transport(purpose string, base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return transport{purpose, base}
}

// Client is an http.Client whose requests are recorded.
func Client(purpose string, timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: Transport(purpose, nil)}
}

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) {
	e := Entry{At: time.Now(), Purpose: t.purpose, Method: r.Method, Host: r.URL.Host, Path: r.URL.Path}
	if r.ContentLength > 0 {
		e.Sent = r.ContentLength
	}
	resp, err := t.base.RoundTrip(r)
	if err != nil {
		e.Err = "failed"
		Record(e)
		return resp, err
	}
	e.Status = resp.StatusCode
	resp.Body = &counted{ReadCloser: resp.Body, e: e}
	return resp, nil
}

// counted records the entry once the reply has been read, with its real size.
type counted struct {
	io.ReadCloser
	e    Entry
	once sync.Once
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.e.Received += int64(n)
	return n, err
}

func (c *counted) Close() error {
	c.once.Do(func() { Record(c.e) })
	return c.ReadCloser.Close()
}
