// Package reach helps someone write to a person at a company: it reads what the company and
// its people publish about themselves, lists who could be written to and how, and checks a
// drafted message against the pages it is based on. It never sends anything.
package reach

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/Rajarshi44/touchgrass/internal/outbound"
)

// UserAgent says who is asking, so that a site can refuse.
const UserAgent = "touchgrass/0.1 (+https://github.com/Rajarshi44/touchgrass; reads a company's public pages for one job seeker)"

// neverRead are sites that forbid programs, or where reading people's profiles is not ours to
// do. Links to them are shown to the user, who opens them.
var neverRead = []string{"linkedin.com", "indeed.com", "naukri.com", "glassdoor.com", "glassdoor.co.in", "internshala.com", "wellfound.com",
	"angel.co", "facebook.com", "instagram.com", "threads.net", "x.com", "twitter.com", "tiktok.com", "crunchbase.com"}

var errRefused = errors.New("this site does not want programs to read it")

// Fetcher reads public web pages: it follows robots.txt, takes a few at a time and gives up early.
type Fetcher struct {
	HTTP       *http.Client
	AllowLocal bool       // tests only: pages may link to this computer or its network
	NoSearch   bool       // do not ask a web search who works at a company
	ExaKey     string     // optional: the user's own Exa key, for more searches a day
	asking     sync.Mutex // one web search at a time
	slots      chan struct{}
	mu         sync.Mutex
	robots     map[string]*robotsFile
}

// NewFetcher returns a Fetcher whose requests show on the Privacy page.
func NewFetcher() *Fetcher {
	f := &Fetcher{slots: make(chan struct{}, 5), robots: map[string]*robotsFile{}}
	// A page is untrusted, so its links must not reach the user's own network.
	dial := &net.Dialer{Timeout: 8 * time.Second}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if f.AllowLocal {
			return dial.DialContext(ctx, network, addr)
		}
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		last := fmt.Errorf("%s has no public address", host)
		for _, ip := range ips {
			if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast() {
				continue
			}
			c, err := dial.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return c, nil
			}
			last = err
		}
		return nil, last
	}
	f.HTTP = &http.Client{Timeout: 15 * time.Second, Transport: outbound.Transport("company research", base),
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 6 || banned(r.URL.Hostname()) {
				return http.ErrUseLastResponse
			}
			return nil
		}}
	return f
}

func banned(host string) bool {
	host = strings.ToLower(host)
	for _, b := range neverRead {
		if host == b || strings.HasSuffix(host, "."+b) {
			return true
		}
	}
	return false
}

// Get reads one page. final is its address after redirects.
func (f *Fetcher) Get(ctx context.Context, raw string) (final, body string, err error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", fmt.Errorf("%q is not a web address", raw)
	}
	if banned(u.Hostname()) || !f.allowed(ctx, u) {
		return "", "", errRefused
	}
	return f.get(ctx, raw, "text/html,application/xhtml+xml,application/rss+xml,application/atom+xml,application/xml;q=0.9,application/json;q=0.8")
}

func (f *Fetcher) get(ctx context.Context, raw, accept string) (final, body string, err error) {
	select {
	case f.slots <- struct{}{}:
	case <-ctx.Done():
		return "", "", ctx.Err()
	}
	defer func() { <-f.slots }()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", accept)
	resp, err := f.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if t := resp.Header.Get("Content-Type"); t != "" && !strings.Contains(t, "text") && !strings.Contains(t, "xml") && !strings.Contains(t, "json") {
		return "", "", fmt.Errorf("not a page: %s", t)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	u := *resp.Request.URL
	if p := u.Port(); p == "443" && u.Scheme == "https" || p == "80" && u.Scheme == "http" {
		u.Host = u.Hostname()
	}
	return u.String(), string(b), err
}

// ---------- robots.txt ----------

type robotsFile struct {
	once  sync.Once
	rules []robotsRule
}

type robotsRule struct {
	path  string
	allow bool
}

func (f *Fetcher) allowed(ctx context.Context, u *url.URL) bool {
	key := u.Scheme + "://" + u.Host
	f.mu.Lock()
	r := f.robots[key]
	if r == nil {
		r = &robotsFile{}
		f.robots[key] = r
	}
	f.mu.Unlock()
	r.once.Do(func() {
		if _, body, err := f.get(ctx, key+"/robots.txt", "text/plain"); err == nil {
			r.rules = parseRobots(body)
		}
	})
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	ok, best := true, -1
	for _, x := range r.rules { // the longest matching rule decides; Allow wins a tie
		if n := len(x.path); robotsMatch(x.path, path) && (n > best || n == best && x.allow) {
			ok, best = x.allow, n
		}
	}
	return ok
}

// parseRobots returns the rules for touchgrass by name if there are any, else those for everyone.
func parseRobots(body string) []robotsRule {
	var all, mine []robotsRule
	named := false
	var agents []string
	inRules := true
	for _, line := range strings.Split(body, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if inRules {
				agents, inRules = nil, false
			}
			agents = append(agents, strings.ToLower(v))
			named = named || strings.EqualFold(v, "touchgrass")
		case "allow", "disallow":
			inRules = true
			if v == "" {
				continue
			}
			for _, a := range agents {
				switch a {
				case "*":
					all = append(all, robotsRule{v, k == "allow"})
				case "touchgrass":
					mine = append(mine, robotsRule{v, k == "allow"})
				}
			}
		}
	}
	if named {
		return mine
	}
	return all
}

func robotsMatch(pattern, path string) bool {
	end := strings.HasSuffix(pattern, "$")
	parts := strings.Split(strings.TrimSuffix(pattern, "$"), "*")
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}
	rest := path[len(parts[0]):]
	for i, p := range parts[1:] {
		if end && i == len(parts)-2 {
			return strings.HasSuffix(rest, p)
		}
		at := strings.Index(rest, p)
		if at < 0 {
			return false
		}
		rest = rest[at+len(p):]
	}
	return !end || rest == ""
}

// domainOf returns the part of a host someone registers: "blog.acme.co.uk" gives "acme.co.uk".
func domainOf(host string) string {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if net.ParseIP(host) != nil {
		return host
	}
	if d, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return d
	}
	return host
}

func domainOfURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return domainOf(u.Hostname())
}
