// Package inbox reads replies from employers and recognises what they say:
// an interview invitation, a rejection, an offer, an assessment or an
// application receipt.
//
// It is strictly read-only. Mail is opened with IMAP EXAMINE (a read-only
// mailbox) and fetched with BODY.PEEK, so nothing is marked as read, moved,
// deleted or sent. It can also read a mailbox export (.mbox from Google
// Takeout, or .eml files) without connecting to anything.
package inbox

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"io"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Config says how to reach a mailbox.
type Config struct {
	Host     string    `json:"host" yaml:"host"`     // e.g. imap.gmail.com
	Port     int       `json:"port" yaml:"port"`     // default 993
	User     string    `json:"user" yaml:"user"`     // usually the email address
	Password string    `json:"-" yaml:"-"`           // an app password, never the account password
	Folder   string    `json:"folder" yaml:"folder"` // default INBOX
	Since    time.Time `json:"since" yaml:"since"`   // default: 60 days ago
	Max      int       `json:"max" yaml:"max"`       // newest messages to read, default 400
	// Plain allows an unencrypted connection, only to this computer
	// (for local bridges such as Proton Mail Bridge, and tests).
	Plain bool `json:"plain,omitempty" yaml:"plain,omitempty"`
	// Renew keeps a new Microsoft token in the place of the old one.
	Renew func(password string) `json:"-" yaml:"-"`
}

// Known IMAP hosts by email domain, so most people only enter their address.
var knownHosts = map[string]string{
	"gmail.com": "imap.gmail.com", "googlemail.com": "imap.gmail.com",
	"outlook.com": "outlook.office365.com", "hotmail.com": "outlook.office365.com", "live.com": "outlook.office365.com",
	"yahoo.com": "imap.mail.yahoo.com", "yahoo.co.in": "imap.mail.yahoo.com", "ymail.com": "imap.mail.yahoo.com",
	"icloud.com": "imap.mail.me.com", "me.com": "imap.mail.me.com", "mac.com": "imap.mail.me.com",
	"zoho.com": "imap.zoho.com", "zohomail.in": "imap.zoho.in", "aol.com": "imap.aol.com",
	"gmx.com": "imap.gmx.com", "gmx.de": "imap.gmx.net", "fastmail.com": "imap.fastmail.com",
	"proton.me": "127.0.0.1", "protonmail.com": "127.0.0.1", "rediffmail.com": "imap.rediffmail.com",
}

// HostFor guesses the IMAP host for an email address ("" when unknown).
func HostFor(email string) string {
	if i := strings.LastIndexByte(email, '@'); i >= 0 {
		return knownHosts[strings.ToLower(email[i+1:])]
	}
	return ""
}

// mailHosts maps who receives a domain's mail to where its owner reads it.
var mailHosts = []struct{ mx, imap string }{
	{"google.com", "imap.gmail.com"}, {"googlemail.com", "imap.gmail.com"}, {"outlook.com", "outlook.office365.com"},
	{"zoho.com", "imap.zoho.com"}, {"zoho.in", "imap.zoho.in"}, {"zoho.eu", "imap.zoho.eu"}, {"messagingengine.com", "imap.fastmail.com"},
	{"hostinger.com", "imap.hostinger.com"}, {"titan.email", "imap.titan.email"}, {"secureserver.net", "imap.secureserver.net"},
	{"privateemail.com", "mail.privateemail.com"}, {"icloud.com", "imap.mail.me.com"}, {"yandex.net", "imap.yandex.com"},
}

// FindHost is HostFor that also knows addresses on somebody's own domain, from its public mail record.
func FindHost(ctx context.Context, email string) string {
	if h := HostFor(email); h != "" {
		return h
	}
	_, domain, ok := strings.Cut(email, "@")
	if !ok || !strings.Contains(domain, ".") {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	mx, err := net.DefaultResolver.LookupMX(ctx, domain)
	if err != nil {
		return ""
	}
	return hostByMX(mx)
}

func hostByMX(mx []*net.MX) string {
	for _, m := range mx {
		h := strings.ToLower(strings.TrimSuffix(m.Host, "."))
		for _, k := range mailHosts {
			if h == k.mx || strings.HasSuffix(h, "."+k.mx) {
				return k.imap
			}
		}
	}
	return ""
}

// Try signs in and opens the mailbox, to see whether the settings work.
func Try(ctx context.Context, cfg Config) error {
	cfg.Since, cfg.Max = time.Now(), 1
	_, err := Fetch(ctx, cfg)
	return err
}

// AppPasswordHelp explains where to make an app password for a host.
func AppPasswordHelp(host string) string {
	switch {
	case strings.Contains(host, "gmail"):
		return "Gmail needs an app password: turn on 2-Step Verification, then create one at https://myaccount.google.com/apppasswords"
	case strings.Contains(host, "office365") || strings.Contains(host, "outlook"):
		return "Outlook.com, Hotmail and Microsoft 365 refuse every password for reading mail, app passwords too. Sign in on Microsoft's page instead, or let Outlook forward your job mail to an address that works, or export it and use `touchgrass mail --file`."
	case strings.Contains(host, "yahoo"):
		return "Yahoo needs an app password: Account Info → Account security → Generate app password"
	case strings.Contains(host, "me.com"):
		return "iCloud needs an app-specific password from https://account.apple.com"
	case strings.HasPrefix(host, "127.0.0.1") || strings.HasPrefix(host, "localhost"):
		return "Proton Mail works through Proton Mail Bridge; use the host, port and password the Bridge shows."
	}
	return "Use an app password if your provider offers one, not your main password."
}

// ErrAuth means the server refused the user name or password.
var ErrAuth = errors.New("the mail server refused the sign-in; check the address and use an app password")

func (c *Config) defaults(now time.Time) error {
	if c.Host == "" {
		c.Host = HostFor(c.User)
	}
	if c.Host == "" {
		return errors.New("no mail server: set the IMAP host (for example imap.gmail.com)")
	}
	if h, p, err := net.SplitHostPort(c.Host); err == nil { // typed as host:port
		n, err := strconv.Atoi(p)
		if err != nil {
			return errors.New("the part after the colon in the mail server must be a port number")
		}
		c.Host, c.Port = h, n
	}
	if isLoopback(c.Host) && c.Port != 993 {
		c.Plain = true // a bridge on this computer, such as Proton's; encrypted below when it offers that
		if c.Port == 0 {
			c.Port = 1143
		}
	}
	if c.User == "" || c.Password == "" {
		return errors.New("an email address and an app password are needed")
	}
	if c.Port == 0 {
		c.Port = 993
		if c.Plain {
			c.Port = 143
		}
	}
	if c.Folder == "" {
		c.Folder = "INBOX"
	}
	if c.Since.IsZero() {
		c.Since = now.AddDate(0, 0, -60)
	}
	if c.Max <= 0 {
		c.Max = 400
	}
	if c.Plain && !isLoopback(c.Host) {
		return errors.New("unencrypted IMAP is only allowed to this computer (127.0.0.1); use port 993 with TLS")
	}
	return nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Fetch reads messages received since cfg.Since, newest first. It never changes the mailbox.
func Fetch(ctx context.Context, cfg Config) ([]Message, error) {
	msgs, _, err := fetch(ctx, cfg, false)
	return msgs, err
}

// FetchWithSent also reads who the user's own sent messages went to, and when: their headers
// only, never their text.
func FetchWithSent(ctx context.Context, cfg Config) (received, sent []Message, err error) {
	return fetch(ctx, cfg, true)
}

func fetch(ctx context.Context, cfg Config, withSent bool) (received, sent []Message, err error) {
	if err := cfg.defaults(time.Now()); err != nil {
		return nil, nil, err
	}
	if strings.HasPrefix(cfg.Password, microsoftMark) {
		return fetchMicrosoft(ctx, cfg, withSent)
	}
	if IsMicrosoft(cfg.Host) {
		return nil, nil, errors.New(AppPasswordHelp(cfg.Host))
	}
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	outbound.Record(outbound.Entry{Purpose: "email (read-only)", Method: "IMAP", Host: cfg.Host, Path: "reads message headers and text; changes nothing"})
	d := net.Dialer{Timeout: 20 * time.Second}
	var conn net.Conn
	if cfg.Plain {
		conn, err = d.DialContext(ctx, "tcp", addr)
	} else {
		// TLS 1.3 is negotiated whenever the server offers it; 1.2 stays allowed
		// because this connects to whatever mail provider the user has.
		conn, err = (&tls.Dialer{NetDialer: &d, Config: &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}}).DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("could not reach %s: %w", addr, err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.SetDeadline(time.Now()) })
	defer stop()
	conn.SetDeadline(time.Now().Add(3 * time.Minute))
	c := &client{r: bufio.NewReaderSize(conn, 64<<10), w: conn}
	if _, err := c.readLine(); err != nil { // greeting
		return nil, nil, err
	}
	if cfg.Plain && c.offers("STARTTLS") {
		if _, err := c.cmd("STARTTLS"); err != nil {
			return nil, nil, err
		}
		// The bridge signs its own certificate, and the connection never leaves this computer.
		safe := tls.Client(conn, &tls.Config{InsecureSkipVerify: isLoopback(cfg.Host), ServerName: cfg.Host, MinVersion: tls.VersionTLS12})
		if err := safe.HandshakeContext(ctx); err != nil {
			return nil, nil, fmt.Errorf("could not encrypt the connection to %s: %w", addr, err)
		}
		c.r, c.w = bufio.NewReaderSize(safe, 64<<10), safe
	}
	if _, err := c.cmd("LOGIN " + quote(cfg.User) + " " + quote(cfg.Password)); err != nil {
		if errors.Is(err, errNo) {
			return nil, nil, ErrAuth
		}
		return nil, nil, err
	}
	defer c.cmd("LOGOUT")
	if received, err = c.folder(cfg, cfg.Folder, true); err != nil || !withSent {
		return received, nil, err
	}
	if name := c.sentFolder(); name != "" {
		sent, _ = c.folder(cfg, name, false) // without it, replies are still matched by address and name
	}
	return received, sent, nil
}

// offers says whether the server lists a capability.
func (c *client) offers(what string) bool {
	res, err := c.cmd("CAPABILITY")
	if err != nil {
		return false
	}
	for _, r := range res {
		if strings.Contains(strings.ToUpper(r.line), what) {
			return true
		}
	}
	return false
}

var (
	listRe    = regexp.MustCompile(`(?i)^\* LIST \(([^)]*)\) (?:"[^"]*"|NIL) (.+)$`)
	sentNames = regexp.MustCompile(`(?i)^(?:inbox[./])?(?:sent(?: (?:mail|items|messages))?|gesendete?\b.*|.*\benvoy(?:&aok-|e)s?|.*\benviad[oa]s|.*\binviata?|verzonden\b.*|skickat?\b.*|sendt\b.*)$`)
)

// sentFolder finds the folder of sent mail. Servers mark it, whatever language its name is in.
func (c *client) sentFolder() string {
	res, err := c.cmd(`LIST "" "*"`)
	if err != nil {
		return ""
	}
	byName := ""
	for _, r := range res {
		m := listRe.FindStringSubmatch(r.line)
		if m == nil {
			continue
		}
		name := strings.TrimSpace(m[2])
		if strings.HasPrefix(name, "{#") && len(r.literals) > 0 {
			name = string(r.literals[0])
		} else if len(name) > 1 && name[0] == '"' {
			name = strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(name[1 : len(name)-1])
		}
		if strings.Contains(strings.ToLower(m[1]), `\sent`) {
			return name
		}
		if sentNames.MatchString(name) {
			byName = name
		}
	}
	return byName
}

const headerFields = "FROM TO CC SUBJECT DATE MESSAGE-ID IN-REPLY-TO REFERENCES AUTO-SUBMITTED X-FAILED-RECIPIENTS CONTENT-TYPE CONTENT-TRANSFER-ENCODING"

// folder reads one folder without changing it, newest first.
func (c *client) folder(cfg Config, name string, text bool) ([]Message, error) {
	if _, err := c.cmd("EXAMINE " + quote(name)); err != nil {
		return nil, fmt.Errorf("could not open folder %q: %w", name, err)
	}
	res, err := c.cmd("UID SEARCH SINCE " + cfg.Since.Format("02-Jan-2006"))
	if err != nil {
		return nil, err
	}
	var uids []int
	for _, r := range res {
		if strings.HasPrefix(r.line, "* SEARCH") {
			for _, f := range strings.Fields(r.line[len("* SEARCH"):]) {
				if n, err := strconv.Atoi(f); err == nil {
					uids = append(uids, n)
				}
			}
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(uids)))
	if len(uids) > cfg.Max {
		uids = uids[:cfg.Max]
	}
	body := ""
	if text {
		body = " BODY.PEEK[TEXT]<0.32768>"
	}
	var out []Message
	for start := 0; start < len(uids); start += 50 {
		batch := uids[start:min(start+50, len(uids))]
		set := make([]string, len(batch))
		for i, u := range batch {
			set[i] = strconv.Itoa(u)
		}
		res, err := c.cmd("UID FETCH " + strings.Join(set, ",") +
			" (UID BODY.PEEK[HEADER.FIELDS (" + headerFields + ")]" + body + ")")
		if err != nil {
			return out, err
		}
		for _, r := range res {
			if m, ok := parseFetch(r); ok {
				out = append(out, m)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out, nil
}

type client struct {
	r   *bufio.Reader
	w   io.Writer
	tag int
}

// response is one untagged reply: its first line plus any literals it carried.
type response struct {
	line     string   // the text, with each literal replaced by {#k}
	literals [][]byte // literal data in order
}

var errNo = errors.New("refused")

var literalRe = regexp.MustCompile(`\{(\d+)\}$`)

func (c *client) readLine() (string, error) {
	s, err := c.r.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("mail server closed the connection: %w", err)
	}
	return strings.TrimRight(s, "\r\n"), nil
}

// readResponse reads one full response, following {n} literals.
func (c *client) readResponse() (response, error) {
	var r response
	var b strings.Builder
	for {
		line, err := c.readLine()
		if err != nil {
			return r, err
		}
		m := literalRe.FindStringSubmatch(line)
		if m == nil {
			b.WriteString(line)
			r.line = b.String()
			return r, nil
		}
		n, _ := strconv.Atoi(m[1])
		if n > 8<<20 {
			return r, errors.New("mail server sent an oversized message part")
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(c.r, buf); err != nil {
			return r, err
		}
		b.WriteString(line[:len(line)-len(m[0])])
		fmt.Fprintf(&b, "{#%d}", len(r.literals))
		r.literals = append(r.literals, buf)
	}
}

// cmd sends a command and collects untagged replies until its tagged status.
func (c *client) cmd(command string) ([]response, error) {
	c.tag++
	tag := fmt.Sprintf("t%d", c.tag)
	if _, err := io.WriteString(c.w, tag+" "+command+"\r\n"); err != nil {
		return nil, err
	}
	var out []response
	for {
		r, err := c.readResponse()
		if err != nil {
			return out, err
		}
		if strings.HasPrefix(r.line, tag+" ") {
			status := strings.Fields(r.line[len(tag)+1:])
			if len(status) > 0 && strings.EqualFold(status[0], "OK") {
				return out, nil
			}
			name := strings.Fields(command)[0]
			return out, fmt.Errorf("%w: %s: %s", errNo, name, r.line[len(tag)+1:])
		}
		out = append(out, r)
	}
}

// quote makes an IMAP quoted string.
func quote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

var uidRe = regexp.MustCompile(`\bUID (\d+)`)
var sectionRe = regexp.MustCompile(`BODY\[([A-Z.]+)[^\]]*\](?:<\d+>)? \{#(\d+)\}`)

func parseFetch(r response) (Message, bool) {
	if !strings.HasPrefix(r.line, "* ") || !strings.Contains(r.line, "FETCH") {
		return Message{}, false
	}
	var header, body []byte
	for _, m := range sectionRe.FindAllStringSubmatch(r.line, -1) {
		k, _ := strconv.Atoi(m[2])
		if k >= len(r.literals) {
			continue
		}
		switch {
		case strings.HasPrefix(m[1], "HEADER"):
			header = r.literals[k]
		case m[1] == "TEXT":
			body = r.literals[k]
		}
	}
	if header == nil {
		return Message{}, false
	}
	raw := append(append(append([]byte{}, header...), "\r\n"...), body...)
	msg, err := Parse(raw)
	if err != nil {
		return Message{}, false
	}
	if m := uidRe.FindStringSubmatch(r.line); m != nil {
		msg.UID, _ = strconv.Atoi(m[1])
	}
	return msg, true
}
