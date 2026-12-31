// Package ats reads public job-board APIs of applicant tracking systems
// (Greenhouse, Lever, Ashby, SmartRecruiters, Recruitee, Workable, Workday,
// Oracle, UKG, BambooHR, Personio, Teamtailor, Breezy, Pinpoint, JazzHR, Rippling, Gem, Manatal,
// SuccessFactors, and 22 more in boards_world.go) and public job-site feeds (see feeds.go and
// feeds_world.go).
// Every endpoint used here is the public, unauthenticated feed each vendor
// offers for embedding a company's careers page.
package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"io"
	"net/http"
	"strings"
	"time"
)

// Posting is one job as read from a board.
type Posting struct {
	Source      string // ats name
	Board       string
	ExternalID  string
	Company     string
	Title       string
	Location    string
	Remote      bool
	URL         string
	ApplyURL    string
	PostedAt    *time.Time
	Description string // plain text; may be empty when the list API omits it
	Salary      string
	Flags       []string // e.g. sponsors-visa, no-visa
}

// Provider reads one ATS.
type Provider interface {
	Name() string
	// List returns all open postings on a board.
	List(ctx context.Context, c *Client, board, company string) ([]Posting, error)
}

// Describer fetches a full description for providers whose list API omits it.
type Describer interface {
	Describe(ctx context.Context, c *Client, p Posting) (string, error)
}

// Providers by name.
var Providers = map[string]Provider{}

func register(p Provider) { Providers[p.Name()] = p }

// Names lists supported ATS names.
func Names() []string {
	names := []string{"greenhouse", "lever", "ashby", "smartrecruiters", "recruitee", "workable", "workday", "oracle", "ukg", "bamboohr", "personio",
		"teamtailor", "breezy", "pinpoint", "jazzhr", "successfactors", "rippling", "gem", "manatal", "careersite"}
	for _, b := range worldBoards {
		names = append(names, b.name)
	}
	return names
}

// UserAgent identifies touchgrass to job boards.
const UserAgent = "touchgrass/0.1 (+https://github.com/Rajarshi44/touchgrass; personal job search)"

// Client is a small HTTP client with sane timeouts.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a client with a per-request timeout.
func NewClient(timeout time.Duration) *Client {
	return &Client{HTTP: outbound.Client("jobs", timeout)}
}

// ErrNotFound means the board or posting does not exist (HTTP 404/410).
var ErrNotFound = errors.New("not found")

// GetJSONWith is GetJSON with extra request headers (API keys some sources want there).
func (c *Client) GetJSONWith(ctx context.Context, url string, headers map[string]string, v any) error {
	ctx = context.WithValue(ctx, headerKey{}, headers)
	return c.do(ctx, http.MethodGet, url, nil, v)
}

type headerKey struct{}

// GetJSON fetches url and decodes JSON into v.
func (c *Client) GetJSON(ctx context.Context, url string, v any) error {
	return c.do(ctx, http.MethodGet, url, nil, v)
}

// PostJSON posts body as JSON and decodes the reply into v.
func (c *Client) PostJSON(ctx context.Context, url string, body, v any) error {
	return c.do(ctx, http.MethodPost, url, body, v)
}

func (c *Client) do(ctx context.Context, method, url string, body, v any) error {
	data, err := c.fetch(ctx, method, url, body, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: unexpected reply: %w", url, err)
	}
	return nil
}

// GetBytes fetches url with retries (for XML and RSS feeds).
func (c *Client) GetBytes(ctx context.Context, url string) ([]byte, error) {
	return c.fetch(ctx, http.MethodGet, url, nil, "application/xml, application/rss+xml, text/xml, */*")
}

func (c *Client) fetch(ctx context.Context, method, url string, body any, accept string) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = strings.NewReader(string(b))
	}
	var lastErr error
	tries := 3
	if ctx.Value(onceKey{}) != nil {
		tries = 1
	}
	for attempt := 0; attempt < tries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt*attempt) * time.Second):
			}
			if body != nil {
				b, _ := json.Marshal(body)
				rd = strings.NewReader(string(b))
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, url, rd)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Accept", accept)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if h, ok := ctx.Value(headerKey{}).(map[string]string); ok {
			for k, v := range h {
				req.Header.Set(k, v)
			}
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		switch {
		case resp.StatusCode == 404 || resp.StatusCode == 410:
			return nil, ErrNotFound
		case resp.StatusCode == 429:
			lastErr = fmt.Errorf("%s says it had too many requests (HTTP 429): %w", req.URL.Hostname(), ErrBusy)
			continue
		case resp.StatusCode >= 500:
			lastErr = answered(req.URL.Hostname(), resp.StatusCode)
			continue
		case resp.StatusCode >= 400:
			return nil, answered(req.URL.Hostname(), resp.StatusCode)
		}
		return data, nil
	}
	return nil, lastErr
}

// answered puts an error page in words, without the long address that says nothing to a reader.
func answered(host string, status int) error {
	switch {
	case status == 401 || status == 403:
		return fmt.Errorf("%s refused to answer (HTTP %d). Often this passes by itself; the next scan tries again", host, status)
	case status >= 500:
		return fmt.Errorf("%s has a problem of its own right now (HTTP %d). The next scan tries again", host, status)
	}
	return fmt.Errorf("%s did not accept the request (HTTP %d)", host, status)
}

// GetText fetches a page and returns its body (for liveness checks and generic pages).
func (c *Client) GetText(ctx context.Context, url string) (status int, finalURL, body string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, "", "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; "+UserAgent+")")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, "", "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	return resp.StatusCode, resp.Request.URL.String(), string(data), err
}

func parseTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.000-0700", "2006-01-02T15:04:05Z0700", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}

func millis(ms int64) *time.Time {
	if ms <= 0 {
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

func isRemote(parts ...string) bool {
	for _, p := range parts {
		l := strings.ToLower(p)
		if strings.Contains(l, "remote") || strings.Contains(l, "anywhere") || strings.Contains(l, "work from home") {
			return true
		}
	}
	return false
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}
