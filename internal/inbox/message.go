package inbox

import (
	"golang.org/x/net/html/charset"

	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Message is one received email, reduced to what classification needs.
type Message struct {
	UID        int       `json:"uid,omitempty"`
	MessageID  string    `json:"message_id,omitempty"`
	From       string    `json:"from"`        // address
	FromName   string    `json:"from_name"`   // display name
	FromDomain string    `json:"from_domain"` // e.g. stripe.com
	To         string    `json:"to,omitempty"`
	ToAddrs    []string  `json:"to_addrs,omitempty"` // To and Cc
	Refs       []string  `json:"refs,omitempty"`     // ids of the messages this one answers
	AutoReply  bool      `json:"auto_reply,omitempty"`
	Failed     []string  `json:"failed,omitempty"` // addresses this message says could not be reached
	Subject    string    `json:"subject"`
	Date       time.Time `json:"date"`
	Text       string    `json:"text"` // plain text, quoted replies removed, at most MaxText bytes
}

// MaxText bounds the text kept per message.
const MaxText = 12000

var wordDecoder = &mime.WordDecoder{CharsetReader: charsetReader}

// Parse reads one RFC 5322 message (an .eml file).
func Parse(raw []byte) (Message, error) {
	m, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Message{}, err
	}
	h := m.Header
	out := Message{MessageID: strings.Trim(h.Get("Message-Id"), "<> ")}
	out.Subject = decodeHeader(h.Get("Subject"))
	if d, err := h.Date(); err == nil {
		out.Date = d
	}
	parser := mail.AddressParser{WordDecoder: wordDecoder}
	if a, err := parser.Parse(h.Get("From")); err == nil {
		out.From, out.FromName = strings.ToLower(a.Address), a.Name
	} else {
		out.From = strings.ToLower(strings.TrimSpace(decodeHeader(h.Get("From"))))
	}
	if i := strings.LastIndexByte(out.From, '@'); i >= 0 {
		out.FromDomain = strings.Trim(out.From[i+1:], "> ")
	}
	out.To = decodeHeader(h.Get("To"))
	for _, k := range []string{"To", "Cc"} {
		if as, err := parser.ParseList(h.Get(k)); err == nil {
			for _, a := range as {
				out.ToAddrs = append(out.ToAddrs, strings.ToLower(a.Address))
			}
		}
	}
	for _, f := range strings.Fields(h.Get("In-Reply-To") + " " + h.Get("References")) {
		if id := strings.Trim(f, "<>,"); strings.Contains(id, "@") {
			out.Refs = append(out.Refs, id)
		}
	}
	auto := strings.ToLower(h.Get("Auto-Submitted"))
	out.AutoReply = strings.HasPrefix(auto, "auto-replied") || awayRe.MatchString(out.Subject)
	body, _ := io.ReadAll(io.LimitReader(m.Body, 4<<20))
	text := bodyText(h.Get("Content-Type"), h.Get("Content-Transfer-Encoding"), body, 0)
	out.Text = trimText(stripQuoted(text))
	if bounceFrom.MatchString(out.From) {
		out.Failed = failed(h.Get("X-Failed-Recipients"), text+"\n"+string(body[:min(len(body), 32<<10)]))
	}
	return out, nil
}

var (
	awayRe     = regexp.MustCompile(`(?i)^(automatic reply|auto(matic)?[- ]?(reply|response)|out of (the )?office|automatische antwort|abwesenheit|réponse automatique|respuesta automática|自動返信|自动回复)`)
	bounceFrom = regexp.MustCompile(`(?i)^(mailer-daemon|postmaster)@`)
	finalRcpt  = regexp.MustCompile(`(?i)(?:final|original)-recipient:\s*rfc822;\s*<?([^\s<>;]+@[^\s<>;]+)`)
	notFound   = regexp.MustCompile(`(?is)(?:wasn't delivered to|not be delivered to|could not be delivered|couldn't be delivered|delivery to the following|following address(?:es)? failed|undeliverable to)[^@]{0,200}?([a-z0-9._%+'-]+@[a-z0-9.-]+\.[a-z]{2,})`)
	delayed    = regexp.MustCompile(`(?i)action:\s*delayed|will (?:keep trying|retry|be retried)`)
)

// failed lists the addresses a delivery failure is about. A delay is not a failure yet.
func failed(header, body string) []string {
	if delayed.MatchString(body) {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(a string) {
		if a = strings.ToLower(strings.Trim(a, " <>,.;")); strings.Contains(a, "@") && !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	for _, a := range strings.Split(header, ",") {
		add(a)
	}
	for _, re := range []*regexp.Regexp{finalRcpt, notFound} {
		for _, m := range re.FindAllStringSubmatch(body, 10) {
			add(m[1])
		}
	}
	return out
}

func decodeHeader(s string) string {
	if d, err := wordDecoder.DecodeHeader(s); err == nil {
		return strings.TrimSpace(d)
	}
	return strings.TrimSpace(s)
}

// charsetReader converts the charsets mail is written in, from Latin-1 to ISO-2022-JP and
// Shift JIS, which Japanese employers still use. An unknown one is passed through.
func charsetReader(name string, in io.Reader) (io.Reader, error) {
	e, known := charset.Lookup(strings.TrimSpace(name))
	if e == nil {
		return in, nil
	}
	if known == "windows-1252" { // often a wrong label on what is really UTF-8
		b, err := io.ReadAll(in)
		if err != nil {
			return nil, err
		}
		if in = bytes.NewReader(b); utf8.Valid(b) {
			return in, nil
		}
	}
	return e.NewDecoder().Reader(in), nil
}

// bodyText walks a MIME body and returns its best plain-text rendering.
func bodyText(ctype, cte string, body []byte, depth int) string {
	if depth > 6 {
		return ""
	}
	mt, params, err := mime.ParseMediaType(ctype)
	if err != nil {
		mt = "text/plain"
	}
	body = decodeTransfer(cte, body)
	switch {
	case strings.HasPrefix(mt, "multipart/"):
		mr := multipart.NewReader(bytes.NewReader(body), params["boundary"])
		var plain, htmlText string
		for {
			p, err := mr.NextRawPart()
			if err != nil {
				break
			}
			b, _ := io.ReadAll(io.LimitReader(p, 4<<20))
			pt := p.Header.Get("Content-Type")
			if pt == "" {
				pt = "text/plain"
			}
			if disp := p.Header.Get("Content-Disposition"); strings.HasPrefix(strings.ToLower(disp), "attachment") {
				continue
			}
			t := bodyText(pt, p.Header.Get("Content-Transfer-Encoding"), b, depth+1)
			pmt, _, _ := mime.ParseMediaType(pt)
			switch {
			case pmt == "text/plain" && plain == "":
				plain = t
			case pmt == "text/html" && htmlText == "":
				htmlText = t
			case strings.HasPrefix(pmt, "multipart/") && plain == "":
				plain = t
			}
		}
		if strings.TrimSpace(plain) != "" {
			return plain
		}
		return htmlText
	case mt == "text/html":
		return htmlToText(decodeCharset(params["charset"], body))
	case strings.HasPrefix(mt, "text/"):
		return decodeCharset(params["charset"], body)
	}
	return ""
}

func decodeTransfer(cte string, b []byte) []byte {
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "base64":
		clean := bytes.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, b)
		out := make([]byte, base64.StdEncoding.DecodedLen(len(clean)))
		n, err := base64.StdEncoding.Decode(out, clean)
		if err != nil && n == 0 { // truncated fetches end mid-block: keep what decoded
			return b
		}
		return out[:n]
	case "quoted-printable":
		out, _ := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(b)))
		return out
	}
	return b
}

func decodeCharset(charset string, b []byte) string {
	r, _ := charsetReader(charset, bytes.NewReader(b))
	out, _ := io.ReadAll(r)
	return strings.ToValidUTF8(string(out), "")
}

var (
	scriptRe = regexp.MustCompile(`(?is)<(script|style|head)[^>]*>.*?</(script|style|head)>`)
	breakRe  = regexp.MustCompile(`(?i)<(br|/p|/div|/tr|/li|/h[1-6])[^>]*>`)
	tagRe    = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRe  = regexp.MustCompile(`[ \t\x{00a0}]+`)
	blankRe  = regexp.MustCompile(`\n\s*\n+`)
)

func htmlToText(s string) string {
	s = scriptRe.ReplaceAllString(s, " ")
	// A job link is the one thing in an alert email that says which job it is: keep it as text.
	s = jobSiteLink.ReplaceAllString(s, "\n$1\n")
	s = breakRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	return blankRe.ReplaceAllString(s, "\n\n")
}

var onWroteRe = regexp.MustCompile(`(?i)^(on .{6,120} wrote:|-{2,} ?original message ?-{2,}|from: .+ sent: )`)

// stripQuoted drops quoted replies so a recruiter's message is judged on its own words.
func stripQuoted(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if onWroteRe.MatchString(t) {
			break
		}
		if strings.HasPrefix(t, ">") {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func trimText(s string) string {
	s = strings.TrimSpace(blankRe.ReplaceAllString(spaceRe.ReplaceAllString(s, " "), "\n\n"))
	if len(s) > MaxText {
		s = strings.ToValidUTF8(s[:MaxText], "")
	}
	return s
}

// ParseMbox reads an mbox file (Google Takeout and most mail apps export this).
func ParseMbox(r io.Reader) ([]Message, error) {
	br := bufio.NewReaderSize(r, 1<<20)
	var out []Message
	var cur bytes.Buffer
	started := false
	flush := func() {
		if cur.Len() > 0 {
			if m, err := Parse(cur.Bytes()); err == nil {
				out = append(out, m)
			}
		}
		cur.Reset()
	}
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			if bytes.HasPrefix(line, []byte("From ")) {
				flush()
				started = true
			} else if started {
				if bytes.HasPrefix(line, []byte(">From ")) { // mboxrd escaping
					line = line[1:]
				}
				if cur.Len() < 8<<20 {
					cur.Write(line)
				}
			}
		}
		if err != nil {
			break
		}
	}
	flush()
	if !started {
		return nil, errors.New("this is not an mbox file (it should start with a \"From \" line)")
	}
	return out, nil
}

// ReadFile reads a .mbox file, an .eml file, or a folder of .eml files.
func ReadFile(path string) ([]Message, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		files, _ := filepath.Glob(filepath.Join(path, "*.eml"))
		var out []Message
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			if m, err := Parse(b); err == nil {
				out = append(out, m)
			}
		}
		if len(out) == 0 {
			return nil, errors.New("no .eml files in this folder")
		}
		return out, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 5)
	n, _ := io.ReadFull(f, head)
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if string(head[:n]) == "From " {
		return ParseMbox(f)
	}
	b, err := io.ReadAll(io.LimitReader(f, 32<<20))
	if err != nil {
		return nil, err
	}
	m, err := Parse(b)
	if err != nil {
		return nil, err
	}
	return []Message{m}, nil
}
