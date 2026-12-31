// Package importcv turns an existing CV (PDF, Word .docx, plain text or
// Markdown) into the Markdown cv.md touchgrass works from.
//
// It only rearranges text that is already in the file: it never adds,
// rewrites or guesses content. Structure (the name, section headings, bullet
// points) is inferred from font sizes, bold text, Word styles and common
// section names, and everything it is unsure about stays a plain paragraph.
package importcv

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Result is a converted CV.
type Result struct {
	Markdown string   `json:"markdown"`
	Text     string   `json:"text"` // the plain text as extracted, one line per line
	Format   string   `json:"format"`
	Pages    int      `json:"pages,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// ToMarkdown converts the CV file at path to Markdown.
func ToMarkdown(path string) (string, error) {
	r, err := Convert(path)
	return r.Markdown, err
}

// Convert reads the CV file at path.
func Convert(path string) (Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	return FromBytes(filepath.Base(path), data)
}

// MaxSize is the largest file accepted (CVs are small; this keeps a stray video out).
const MaxSize = 25 << 20

// FromBytes converts CV data; name (a file name) helps pick the format.
func FromBytes(name string, data []byte) (Result, error) {
	if len(data) > MaxSize {
		return Result{}, fmt.Errorf("the file is %d MB; a CV should be well under %d MB", len(data)>>20, MaxSize>>20)
	}
	ext := strings.ToLower(filepath.Ext(name))
	trimmed := bytes.TrimLeft(data, " \t\r\n\xef\xbb\xbf")
	switch {
	case bytes.HasPrefix(trimmed, []byte("%PDF")) || ext == ".pdf":
		return fromPDF(data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")) && (ext == ".docx" || ext == "" || ext == ".zip"):
		return fromDOCX(data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return Result{}, fmt.Errorf("%s is not a format touchgrass reads; save the CV as .docx or PDF", ext)
	case bytes.HasPrefix(data, []byte("\xd0\xcf\x11\xe0")) || ext == ".doc":
		return Result{}, errors.New("this is an old Word .doc file; open it in Word or Google Docs and save it as .docx or PDF")
	case bytes.HasPrefix(trimmed, []byte("{\\rtf")) || ext == ".rtf":
		return Result{}, errors.New("RTF is not supported; save the CV as .docx or PDF")
	case ext == ".pages" || ext == ".odt":
		return Result{}, fmt.Errorf("%s files are not supported yet; export the CV as .docx or PDF", ext)
	}
	if !isText(data) {
		return Result{}, errors.New("this does not look like a CV document; use PDF, .docx, .txt or .md")
	}
	text := normalizeText(string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	if ext == ".md" || ext == ".markdown" || looksMarkdown(text) {
		return Result{Markdown: strings.TrimSpace(text) + "\n", Text: text, Format: "markdown"}, nil
	}
	var lines []line
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, line{text: l})
	}
	r := Result{Format: "text", Text: text}
	r.Markdown = render(lines)
	return r, nil
}

func isText(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	n := min(len(b), 4096)
	bad := 0
	for _, c := range b[:n] {
		if c < 9 || (c > 13 && c < 32) {
			bad++
		}
	}
	return bad*50 < n
}

func looksMarkdown(s string) bool {
	head := s
	if len(head) > 4000 {
		head = head[:4000]
	}
	return regexp.MustCompile(`(?m)^#{1,3} \S`).MatchString(head)
}

func normalizeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, " ", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return s
}

// ---------- PDF ----------

func fromPDF(data []byte) (Result, error) {
	doc, err := parsePDF(data)
	if err != nil {
		return Result{}, err
	}
	pages := doc.pages()
	r := Result{Format: "pdf", Pages: len(pages)}
	var lines []line
	unmapped, ok := 0, 0
	for i, p := range pages {
		frags, fonts := doc.pageText(p)
		for _, f := range fonts {
			unmapped += f.unmapped
			ok += f.decodedOK
		}
		if i > 0 && len(lines) > 0 {
			lines = append(lines, line{})
		}
		lines = append(lines, layout(frags)...)
	}
	var text []string
	chars := 0
	for _, l := range lines {
		text = append(text, l.text)
		chars += len(strings.TrimSpace(l.text))
	}
	r.Text = strings.Join(text, "\n")
	switch {
	case chars < 40:
		return r, errors.New("no readable text in this PDF; it is probably a scanned image. Export the CV from the program you wrote it in, or paste its text into cv.md")
	case unmapped > ok/4 && unmapped > 30:
		r.Warnings = append(r.Warnings, "Some characters in this PDF use a font without a text map, so parts may be missing or garbled. Compare cv.md with your CV.")
	}
	stripRepeated(lines, len(pages))
	r.Markdown = render(lines)
	return r, nil
}

// stripRepeated blanks running headers and footers such as "Page 1 of 2".
func stripRepeated(lines []line, pages int) {
	pageRe := regexp.MustCompile(`(?i)^(page\s*)?\d+(\s*(/|of)\s*\d+)?$`)
	for i := range lines {
		if pageRe.MatchString(strings.TrimSpace(lines[i].text)) {
			lines[i].text = ""
		}
	}
	if pages < 2 {
		return
	}
	count := map[string]int{}
	for _, l := range lines {
		if t := strings.TrimSpace(l.text); len(t) > 3 {
			count[t]++
		}
	}
	first := map[string]bool{}
	for i := range lines {
		t := strings.TrimSpace(lines[i].text)
		if count[t] >= pages && !first[t] {
			first[t] = true // keep the first copy (it may be the name)
			continue
		}
		if count[t] >= pages {
			lines[i].text = ""
		}
	}
}

// layout turns placed fragments into reading-order lines, reading a
// two-column page one column at a time.
func layout(frags []frag) []line {
	var fs []frag
	for _, f := range frags {
		if strings.TrimSpace(f.text) != "" {
			if f.x1 < f.x0 {
				f.x0, f.x1 = f.x1, f.x0
			}
			fs = append(fs, f)
		}
	}
	if len(fs) == 0 {
		return nil
	}
	split, ok := columnSplit(fs)
	if !ok {
		return groupLines(fs)
	}
	var full, left, right []frag
	for _, f := range fs {
		switch {
		case f.x0 < split-2 && f.x1 > split+2:
			full = append(full, f)
		case f.x1 <= split+2:
			left = append(left, f)
		default:
			right = append(right, f)
		}
	}
	top := math.Inf(-1)
	for _, f := range append(append([]frag{}, left...), right...) {
		top = math.Max(top, f.y)
	}
	var above, below []frag
	for _, f := range full {
		if f.y > top {
			above = append(above, f)
		} else {
			below = append(below, f)
		}
	}
	out := groupLines(above)
	out = append(out, groupLines(left)...)
	out = append(out, line{})
	out = append(out, groupLines(right)...)
	return append(out, groupLines(below)...)
}

func columnSplit(fs []frag) (float64, bool) {
	minX, maxX := math.Inf(1), math.Inf(-1)
	total := 0
	for _, f := range fs {
		minX, maxX = math.Min(minX, f.x0), math.Max(maxX, f.x1)
		total += len(f.text)
	}
	w := maxX - minX
	if w <= 0 {
		return 0, false
	}
	best, bestCross := 0.0, math.MaxInt
	for _, c := range fs {
		s := c.x0
		if s < minX+0.22*w || s > minX+0.78*w {
			continue
		}
		cross, leftC, rightC := 0, 0, 0
		leftY, rightY := map[int]bool{}, map[int]bool{}
		for _, f := range fs {
			switch {
			case f.x0 < s-2 && f.x1 > s+2:
				cross += len(f.text)
			case f.x1 <= s+2:
				leftC += len(f.text)
				leftY[int(f.y)] = true
			default:
				rightC += len(f.text)
				rightY[int(f.y)] = true
			}
		}
		if cross*12 > total || leftC*6 < total || rightC*6 < total || len(leftY) < 5 || len(rightY) < 5 {
			continue
		}
		// Right-aligned dates on a one-column CV look like a thin second column:
		// a real column holds several words per line.
		if float64(rightC)/float64(len(rightY)) < 14 || float64(leftC)/float64(len(leftY)) < 14 {
			continue
		}
		if cross < bestCross {
			best, bestCross = s, cross
		}
	}
	return best, bestCross != math.MaxInt
}

type line struct {
	text    string
	size    float64
	bold    bool
	heading int  // from Word styles: 1 = title, 2 = section, 3 = sub
	bullet  bool // from Word numbering
	x, x1   float64
	pdf     bool // x and x1 are real positions
}

// hyphenGapRe: "PR -ready" is a layout artefact of "PR-ready".
var hyphenGapRe = regexp.MustCompile(`(\p{L}) -(\p{Ll})`)

func groupLines(fs []frag) []line {
	if len(fs) == 0 {
		return nil
	}
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].y > fs[j].y })
	var groups [][]frag
	for _, f := range fs {
		if n := len(groups); n > 0 {
			g := groups[n-1]
			tol := math.Max(1.5, 0.45*math.Min(f.size, g[0].size))
			if math.Abs(g[0].y-f.y) < tol {
				groups[n-1] = append(g, f)
				continue
			}
		}
		groups = append(groups, []frag{f})
	}
	var out []line
	for i := 0; i < len(groups); i++ {
		g := groups[i]
		sort.SliceStable(g, func(i, j int) bool { return g[i].x0 < g[j].x0 })
		// A large name with an address in small print at the other margin is two lines.
		if len(g) > 1 && g[0].size >= 1.4*g[1].size && g[1].x0-g[0].x1 > 2.5*g[1].size {
			groups = append(groups[:i+1], append([][]frag{g[1:]}, groups[i+1:]...)...)
			g = g[:1]
		}
		var b strings.Builder
		size, boldChars, chars := 0.0, 0, 0
		for k, f := range g {
			t := f.text
			if k > 0 {
				gap := f.x0 - g[k-1].x1
				prev := b.String()
				switch {
				case gap > 2.5*f.size:
					b.WriteString("  ")
				case gap > 0.15*f.size && !strings.HasSuffix(prev, " ") && !strings.HasPrefix(t, " "):
					b.WriteString(" ")
				}
			}
			b.WriteString(t)
			size = math.Max(size, f.size)
			n := len(strings.TrimSpace(t))
			chars += n
			if f.bold {
				boldChars += n
			}
		}
		// A line is bold when nearly all of it is, or when it opens with bold text
		// that is most of the line ("Role, Company" in bold, then a plain date).
		// Or when what follows the bold text sits at the other margin ("Company      Place"),
		// or comes after a bar ("Project | Go, SQLite").
		aside := len(g) > 1 && !g[1].bold && (len(g) == 2 && g[1].x0-g[0].x1 > 5*g[0].size || strings.HasPrefix(strings.TrimSpace(g[1].text), "|"))
		bold := chars > 0 && (boldChars*10 >= chars*8 || g[0].bold && (boldChars*2 >= chars || aside))
		text := hyphenGapRe.ReplaceAllString(collapseSpaces(b.String()), "$1-$2")
		out = append(out, line{text: text, size: size, bold: bold, x: g[0].x0, x1: g[len(g)-1].x1, pdf: true})
	}
	return out
}

// collapseSpaces keeps a wide gap (two spaces, e.g. before a date) but drops runs.
func collapseSpaces(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	spaces := 0
	for _, r := range s {
		if r == ' ' {
			spaces++
			continue
		}
		if spaces > 0 {
			if spaces >= 2 {
				b.WriteString("  ")
			} else {
				b.WriteByte(' ')
			}
			spaces = 0
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------- structure ----------

var sectionNames = map[string]string{}

func init() {
	for _, s := range []string{
		"summary", "professional summary", "profile", "professional profile", "about", "about me", "objective", "career objective",
		"experience", "work experience", "professional experience", "employment", "employment history", "work history", "relevant experience", "internships", "internship experience",
		"education", "academic background", "academics", "education and training",
		"skills", "technical skills", "core skills", "key skills", "skills and tools", "tools", "technologies", "tech stack", "core competencies", "competencies",
		"projects", "personal projects", "academic projects", "selected projects", "key projects", "open source",
		"certifications", "certificates", "licenses and certifications", "courses", "coursework", "relevant coursework", "training",
		"publications", "research", "research experience", "papers", "patents",
		"awards", "honors", "honours", "achievements", "awards and achievements", "honors and awards", "accomplishments", "scholarships",
		"leadership", "leadership experience", "activities", "extracurricular activities", "extracurriculars", "positions of responsibility",
		"volunteering", "volunteer experience", "volunteer work", "community",
		"languages", "interests", "hobbies", "references", "contact", "contact information", "links", "hackathons", "talks", "achievements and awards",
	} {
		sectionNames[s] = s
	}
}

func normHeading(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimRight(s, ":.—–- ")
	s = strings.ReplaceAll(s, "&", " and ")
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }), " ")
}

func isSection(s string) bool {
	_, ok := sectionNames[normHeading(s)]
	return ok
}

var bulletRe = regexp.MustCompile(`^\s*([•●▪■◦‣∙·○◆◇►▶➢➤✓✔❖\-\*–—]|o)\s+`)
var contactRe = regexp.MustCompile(`@|\+?\d[\d\s().-]{7,}\d|linkedin\.com|github\.com|https?://|www\.`)

func titleCase(s string) string {
	if strings.ToUpper(s) != s {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	small := map[string]bool{"and": true, "of": true, "the": true, "in": true, "for": true, "to": true, "&": true}
	for i, w := range words {
		if i > 0 && small[w] {
			continue
		}
		rs := []rune(w)
		rs[0] = unicode.ToUpper(rs[0])
		words[i] = string(rs)
	}
	return strings.Join(words, " ")
}

func isAllCaps(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsLower(r) {
				return false
			}
		}
	}
	return letters >= 3
}

func looksLikeName(s string) bool {
	w := strings.Fields(s)
	if len(w) == 0 || len(w) > 5 || contactRe.MatchString(s) || len(s) > 60 {
		return false
	}
	for _, r := range s {
		if unicode.IsDigit(r) || r == '|' || r == ',' || r == ':' {
			return false
		}
	}
	return !isSection(s)
}

// render builds Markdown from lines. It only adds Markdown markers and line
// breaks; the words are exactly those extracted.
func render(lines []line) string {
	// most common size, weighted by characters
	hist := map[float64]int{}
	for _, l := range lines {
		if l.size > 0 {
			hist[math.Round(l.size*2)/2] += len(l.text)
		}
	}
	body, best := 0.0, -1
	for s, n := range hist {
		if n > best || (n == best && s < body) {
			body, best = s, n
		}
	}
	var out []string
	blank := func() {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
	}
	right := 0.0 // where the text of a PDF page ends
	for _, l := range lines {
		if l.pdf && math.Abs(l.size-body) < 0.3 {
			right = math.Max(right, l.x1)
		}
	}
	for i := range lines[:max(len(lines)-1, 0)] {
		// A bold line that ran out of room is the start of a paragraph, not a title.
		if l := &lines[i]; l.bold && math.Abs(l.size-body) < 0.3 && !strings.Contains(l.text, "  ") {
			plain := *l
			plain.bold = false
			next := lines[i+1]
			next.bold = false
			if filled(plain, next, right) {
				l.bold = false
			}
		}
	}
	nameDone := false
	inBullets := false
	inSection := false
	bulletX, bulletSize := 0.0, 0.0
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		t := strings.TrimSpace(l.text)
		if t == "" {
			if inBullets {
				inBullets = false
			}
			blank()
			continue
		}
		bigger := body > 0 && l.size >= body*1.15
		if !nameDone {
			nameDone = true
			if l.heading == 1 || (looksLikeName(t) && (bigger || l.bold || l.heading == 0 && i < 3)) {
				out = append(out, "# "+t)
				out = append(out, "")
				continue
			}
		}
		// In a PDF, a line indented past the bullet above it continues that bullet.
		if inBullets && l.pdf && bulletSize > 0 && l.x > bulletX+0.4*bulletSize && !l.bold && bulletRe.FindStringIndex(t) == nil {
			out[len(out)-1] = joinWrapped(out[len(out)-1], t)
			continue
		}
		words := len(strings.Fields(t))
		switch {
		case l.heading == 2 || (l.heading == 0 && isSection(t)) ||
			(l.heading == 0 && words <= 5 && !contactRe.MatchString(t) && !strings.HasSuffix(t, ".") && !strings.Contains(strings.TrimRight(t, ": "), ":") &&
				(isAllCaps(t) && !strings.ContainsAny(t, "0123456789") && (bigger || l.bold || len(lines) < 4 || isSectionish(lines, i)) || bigger && l.size >= body*1.25)):
			blank()
			out = append(out, "## "+titleCase(strings.TrimRight(t, ": ")))
			out = append(out, "")
			inSection = true
			inBullets = false
			continue
		case l.heading >= 3:
			blank()
			out = append(out, "### "+t)
			inBullets = false
			continue
		}
		m := bulletRe.FindStringIndex(t)
		if m != nil && isDash(t) && startsLower(strings.TrimSpace(t[m[1]:])) && !dashList(lines, i) && len(out) > 0 && out[len(out)-1] != "" && !endsSentence(out[len(out)-1]) && !strings.HasPrefix(out[len(out)-1], "#") {
			out[len(out)-1] = joinWrapped(out[len(out)-1], t) // "— replacing generic AI…" continues the line above
			continue
		}
		if m != nil && len(t) > m[1] || l.bullet || inSection && l.pdf && !l.bold && labelled(lines, i) {
			bulletX, bulletSize = l.x, l.size
			if m != nil {
				t = strings.TrimSpace(t[m[1]:])
			}
			if !inBullets {
				blank()
			}
			out = append(out, "- "+escapeStart(t))
			inBullets = true
			continue
		}
		// A wrapped line continues the bullet or paragraph above it.
		if n := len(out); n > 0 && out[n-1] != "" && (continues(out[n-1], t, l) || i > 0 && !strings.HasPrefix(out[n-1], "#") && filled(lines[i-1], l, right)) {
			out[n-1] = joinWrapped(out[n-1], t)
			continue
		}
		if inBullets {
			inBullets = false
		}
		blank()
		if l.bold && words <= 24 && !strings.HasSuffix(t, ".") && !contactRe.MatchString(t) {
			out = append(out, "### "+strings.ReplaceAll(t, "  ", " — "))
			continue
		}
		if l.pdf {
			t = strings.ReplaceAll(t, "  ", " — ")
		}
		out = append(out, escapeStart(t))
	}
	s := strings.Join(out, "\n")
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(s) + "\n"
}

// isSectionish: an all-caps line is a heading when other all-caps short lines
// appear too (a consistent heading style), not when it is a lone acronym line.
func isSectionish(lines []line, i int) bool {
	n := 0
	for k, l := range lines {
		t := strings.TrimSpace(l.text)
		if k != i && t != "" && len(strings.Fields(t)) <= 5 && isAllCaps(t) && !contactRe.MatchString(t) {
			n++
		}
	}
	return n >= 2
}

// joinWrapped joins a wrapped line. A line ending in a hyphen keeps it:
// "step-" + "by-step" is "step-by-step", and guessing which hyphens were
// only line-break hyphens would change words.
func joinWrapped(prev, cur string) string {
	if strings.HasSuffix(prev, "-") && !strings.HasSuffix(prev, " -") {
		return prev + cur
	}
	return prev + " " + cur
}

func isDash(t string) bool {
	t = strings.TrimSpace(t)
	return strings.HasPrefix(t, "-") || strings.HasPrefix(t, "–") || strings.HasPrefix(t, "—")
}

// dashList: the line is one of several in a row that open with the same dash, so it is an
// item of a list and not the rest of the sentence above.
func dashList(lines []line, i int) bool {
	mark := func(k int) string {
		if t := strings.TrimSpace(lines[k].text); isDash(t) {
			return string([]rune(t)[:1])
		}
		return ""
	}
	return i > 0 && mark(i-1) == mark(i) || i+1 < len(lines) && mark(i+1) == mark(i)
}

func endsSentence(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || strings.ContainsAny(s[len(s)-1:], ".!?:;)")
}

var labelRe = regexp.MustCompile(`^[\p{Lu}][^:.]{0,40}: `)

// labelled: one of several lines that each open with their own label, the way
// CVs list skills ("Languages: ...", then "Frontend: ...").
func labelled(lines []line, i int) bool {
	if !labelRe.MatchString(strings.TrimSpace(lines[i].text)) {
		return false
	}
	for k := max(i-3, 0); k < min(i+4, len(lines)); k++ {
		if k != i && math.Abs(lines[k].x-lines[i].x) < 1.5 && labelRe.MatchString(strings.TrimSpace(lines[k].text)) {
			return true
		}
	}
	return false
}

// filled: the line above ended only because the next word had no room, so cur is
// the same paragraph. A line that opens with its own label ("Frontend: ...") is not.
func filled(prev, cur line, right float64) bool {
	t := strings.TrimSpace(cur.text)
	if !prev.pdf || !cur.pdf || prev.bold || cur.bold || t == "" || strings.TrimSpace(prev.text) == "" || labelRe.MatchString(t) ||
		math.Abs(prev.x-cur.x) > 1.5 || math.Abs(prev.size-cur.size) > 0.3 {
		return false
	}
	if strings.Count(prev.text, ",") > 2 && strings.Count(t, ",") > 0 && !endsSentence(prev.text) && prev.x1 > 0.7*right {
		return true // a list of skills goes on in the next line
	}
	return prev.x1+0.45*cur.size*float64(len([]rune(strings.Fields(t)[0]))+1) > right
}

func startsLower(s string) bool {
	for _, r := range s {
		return unicode.IsLower(r)
	}
	return false
}

func continues(prev, cur string, l line) bool {
	if strings.HasPrefix(prev, "#") || l.bold {
		return false
	}
	if contactRe.MatchString(cur) && (!startsLower(cur) || contactRe.MatchString(prev) && !strings.HasPrefix(prev, "- ")) {
		return false
	}
	if w := strings.Fields(cur); len(w) > 0 && contactRe.MatchString(w[0]) && !strings.HasPrefix(prev, "- ") && !strings.HasSuffix(prev, "|") {
		return false // an address on its own line under the town
	}
	if startsLower(cur) {
		return true
	}
	p := strings.TrimSpace(prev)
	for _, suf := range []string{",", ";", "&", "-", "/", "(", " and", " of", " the", " with", " to", " for", " in", " a", " an", " using"} {
		if strings.HasSuffix(p, suf) && !strings.HasSuffix(p, " -") {
			return true
		}
	}
	return false
}

// escapeStart stops a line that begins with "1." or "#" from becoming a list or heading by accident.
func escapeStart(s string) string {
	if strings.HasPrefix(s, "#") || strings.HasPrefix(s, ">") || strings.HasPrefix(s, "+ ") {
		return `\` + s
	}
	if m := regexp.MustCompile(`^(\d+)\. `).FindStringSubmatch(s); m != nil && len(m[1]) == 4 {
		return m[1] + `\.` + s[len(m[1])+1:] // "2024. ..." is a year, not item 2024
	}
	return s
}
