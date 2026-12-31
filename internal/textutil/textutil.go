// Package textutil turns HTML into readable plain text and tidies whitespace.
package textutil

import (
	"crypto/rand"
	"encoding/hex"
	"html"
	"regexp"
	"strings"

	xhtml "golang.org/x/net/html"
)

var blockTags = map[string]bool{
	"p": true, "div": true, "br": true, "li": true, "ul": true, "ol": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "tr": true, "section": true, "article": true,
	"header": true, "footer": true, "table": true, "blockquote": true, "pre": true, "hr": true,
}

var skipTags = map[string]bool{"script": true, "style": true, "noscript": true, "svg": true, "template": true, "head": true}

// HTMLToText converts an HTML fragment or page to plain text, keeping paragraph breaks
// and turning list items into "- " lines. Input that is HTML-escaped (as some job APIs
// return) is unescaped first.
func HTMLToText(s string) string {
	if strings.Contains(s, "&lt;") && !strings.Contains(s, "<") {
		s = html.UnescapeString(s)
	}
	if !strings.ContainsAny(s, "<>") {
		return Tidy(html.UnescapeString(s))
	}
	z := xhtml.NewTokenizer(strings.NewReader(s))
	var b strings.Builder
	skip := 0
	for {
		tt := z.Next()
		switch tt {
		case xhtml.ErrorToken:
			return Tidy(b.String())
		case xhtml.TextToken:
			if skip == 0 {
				b.WriteString(string(z.Text()))
			}
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if skipTags[tag] && tt == xhtml.StartTagToken {
				skip++
				continue
			}
			if tag == "li" {
				b.WriteString("\n- ")
			} else if blockTags[tag] {
				b.WriteString("\n")
			} else if tag == "td" || tag == "th" {
				b.WriteString(" | ")
			}
		case xhtml.EndTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if skipTags[tag] {
				if skip > 0 {
					skip--
				}
				continue
			}
			if blockTags[tag] && tag != "li" {
				b.WriteString("\n")
			}
		}
	}
}

var (
	spaces    = regexp.MustCompile(`[ \t\x{00a0}]+`)
	manyLines = regexp.MustCompile(`\n{3,}`)
)

// Fence puts someone else's text between tags whose name nobody can guess, so that the text
// cannot end them and go on as if it were the prompt. The name starts with kind and a dash.
func Fence(kind, text string) string {
	b := make([]byte, 6)
	rand.Read(b)
	tag := kind + "-" + hex.EncodeToString(b)
	return "<" + tag + ">\n" + text + "\n</" + tag + ">"
}

// Tidy collapses runs of spaces, trims each line and keeps at most one blank line in a row.
func Tidy(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\u200b", "", "\u2060", "", "\ufeff", "").Replace(s) // invisible, and never the space they are sometimes taken for
	s = spaces.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	s = strings.Join(lines, "\n")
	s = manyLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// Truncate shortens s to at most n runes, ending with "…" when cut.
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Slug makes a short lowercase file-name-safe slug.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	return out
}
