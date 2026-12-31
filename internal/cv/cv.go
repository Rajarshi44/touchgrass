// Package cv renders a Markdown CV to HTML and PDF, and checks that a tailored CV adds no
// facts the original does not contain.
package cv

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/Rajarshi44/touchgrass/internal/match"
)

const pageCSS = `
@page { size: A4; margin: 14mm 15mm; }
* { box-sizing: border-box; }
body { font-family: "Inter", "Segoe UI", "Helvetica Neue", Arial, sans-serif; font-size: 10.2pt; line-height: 1.38; color: #1a1a1a; margin: 0; }
h1 { font-size: 20pt; margin: 0 0 2pt; letter-spacing: -0.01em; }
h1 + p { margin: 0 0 8pt; color: #444; font-size: 9.4pt; }
h2 { font-size: 10.5pt; text-transform: uppercase; letter-spacing: 0.08em; color: var(--accent); border-bottom: 1px solid #cfd8d3; padding-bottom: 2pt; margin: 11pt 0 5pt; }
h3 { font-size: 10.4pt; margin: 7pt 0 2pt; }
p { margin: 2pt 0 4pt; }
ul { margin: 2pt 0 5pt; padding-left: 14pt; }
li { margin: 0 0 2pt; }
a { color: inherit; text-decoration: none; }
strong { font-weight: 600; }
table { border-collapse: collapse; } td, th { padding: 1pt 6pt 1pt 0; text-align: left; vertical-align: top; }
@media screen { body { max-width: 210mm; margin: 24px auto; padding: 14mm 15mm; box-shadow: 0 2px 18px rgba(0,0,0,.12); } }
`

var page = template.Must(template.New("cv").Parse(`<!doctype html>
<html lang="{{.Lang}}"><head><meta charset="utf-8"><title>{{.Title}}</title>
<style>{{.CSS}}</style></head><body>{{.Body}}</body></html>`))

// HTML renders Markdown to a full, print-ready HTML page.
func HTML(markdown, title, lang string, look Look) (string, error) {
	md := goldmark.New(goldmark.WithExtensions(extension.Table, extension.Linkify))
	var body bytes.Buffer
	if err := md.Convert([]byte(keepLines(markdown)), &body); err != nil {
		return "", err
	}
	if lang == "" {
		lang = "en"
	}
	var out bytes.Buffer
	err := page.Execute(&out, map[string]any{
		"Title": title, "Lang": lang, "CSS": template.CSS(look.css()), "Body": template.HTML(body.String()),
	})
	return out.String(), err
}

var startsBlock = regexp.MustCompile(`^\s*(?:[-*+]\s|\d+[.)]\s|#|\||>|$)`)

var yearFirst = regexp.MustCompile(`^(?:\d\d?[./])?(?:19|20)\d\d\b`)

// keepLines keeps the line breaks somebody meant. Markdown would print "Kind regards," and the name
// below it, or two jobs on two lines, as one line. A line that was only broken to fit the page is
// long, or goes on in small letters.
func keepLines(md string) string {
	ls := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	for i := 0; i+1 < len(ls); i++ {
		t := strings.TrimSpace(ls[i])
		next := strings.TrimLeft(strings.TrimSpace(ls[i+1]), "*_[(“\"")
		if t == "" || next == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") || startsBlock.MatchString(ls[i+1]) {
			continue
		}
		if len([]rune(t)) >= 70 && !yearFirst.MatchString(next) && !(strings.Contains(t, " | ") && strings.Contains(next, " | ")) { // in a paragraph the lines around it are as long
			from, to, short := i, i, 0
			for from > 0 && !startsBlock.MatchString(ls[from-1]) {
				from--
			}
			for to+1 < len(ls) && !startsBlock.MatchString(ls[to+1]) {
				to++
			}
			for _, l := range ls[from : to+1] {
				if len([]rune(strings.TrimSpace(l))) < 60 {
					short++
				}
			}
			if to-from < 4 || 3*short < 2*(to-from+1) {
				continue
			}
		}
		if c := []rune(next)[0]; !unicode.IsLower(c) || strings.ContainsAny(strings.Fields(next)[0], "@/") {
			ls[i] = strings.TrimRight(ls[i], " \t") + "  "
		}
	}
	return strings.Join(ls, "\n")
}

// FindBrowser locates Chrome, Edge, Brave or Chromium. $TOUCHGRASS_BROWSER wins.
func FindBrowser() string {
	if p := os.Getenv("TOUCHGRASS_BROWSER"); p != "" {
		return p
	}
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			if base == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, `Google\Chrome\Application\chrome.exe`),
				filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
				filepath.Join(base, `BraveSoftware\Brave-Browser\Application\brave.exe`),
				filepath.Join(base, `Chromium\Application\chrome.exe`))
		}
	case "darwin":
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// ErrNoBrowser means no Chromium-based browser was found for PDF printing.
var ErrNoBrowser = errors.New("no Chrome, Edge, Brave or Chromium found to print the PDF: open the .html file and print it to PDF, or set TOUCHGRASS_BROWSER")

// PDF prints an HTML file to PDF with a headless browser.
func PDF(ctx context.Context, htmlPath, pdfPath string) error {
	browser := FindBrowser()
	if browser == "" {
		return ErrNoBrowser
	}
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	outAbs, err := filepath.Abs(pdfPath)
	if err != nil {
		return err
	}
	profile, err := os.MkdirTemp("", "touchgrass-print-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	fileURL := "file:///" + strings.TrimPrefix(filepath.ToSlash(abs), "/")
	cmd := exec.CommandContext(ctx, browser, "--headless=new", "--disable-gpu", "--no-first-run",
		"--no-default-browser-check", "--user-data-dir="+profile, "--no-pdf-header-footer",
		"--print-to-pdf="+outAbs, fileURL)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	os.Remove(outAbs)
	if err := cmd.Run(); err != nil {
		if _, statErr := os.Stat(outAbs); statErr != nil {
			return fmt.Errorf("printing failed: %v %s", err, strings.TrimSpace(lastLine(stderr.String())))
		}
	}
	if fi, err := os.Stat(outAbs); err != nil || fi.Size() == 0 {
		return fmt.Errorf("the browser did not write a PDF: %s", strings.TrimSpace(lastLine(stderr.String())))
	}
	return nil
}

var pdfPageRe = regexp.MustCompile(`/Type\s*/Page\b`)

func pageCount(pdfPath string) int {
	b, err := os.ReadFile(pdfPath)
	if err != nil {
		return 0
	}
	return len(pdfPageRe.FindAll(b, -1))
}

// tighter settings to try, in order, when a page spills over: the type never goes below about 8.8pt.
var tighter = []struct {
	scale          float64
	above, besides int // margins in mm
	css            string
}{
	{0.95, 12, 13, ""},
	{0.90, 11, 12, "body { line-height: 1.32; }"},
	{0.87, 9, 11, "body { line-height: 1.24; } h2 { margin: 7pt 0 3pt; } h3 { margin: 5pt 0 1pt; } li { margin: 0 0 1pt; } ul { margin: 1pt 0 3pt; } p { margin: 1pt 0 2pt; }"},
}

// PDFOnePage prints like PDF, and when the text runs onto a second page it sets the type and
// margins a little tighter to fit one. What still doesn't fit is printed at its normal size.
func PDFOnePage(ctx context.Context, htmlPath, pdfPath string) error {
	if err := PDF(ctx, htmlPath, pdfPath); err != nil || pageCount(pdfPath) != 2 {
		return err
	}
	normal, err := os.ReadFile(htmlPath)
	if err != nil {
		return nil // printed already
	}
	for _, t := range tighter {
		css := fmt.Sprintf("<style>@media print { @page { margin: %dmm %dmm; } body { zoom: %.2f; } %s }</style></head>", t.above, t.besides, t.scale, t.css)
		if err := os.WriteFile(htmlPath, bytes.Replace(normal, []byte("</head>"), []byte(css), 1), 0o644); err != nil {
			break
		}
		if err := PDF(ctx, htmlPath, pdfPath); err == nil && pageCount(pdfPath) == 1 {
			return nil
		}
	}
	if err := os.WriteFile(htmlPath, normal, 0o644); err != nil {
		return err
	}
	return PDF(ctx, htmlPath, pdfPath)
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		return s[i+1:]
	}
	return s
}

// Problem is a fact in a tailored CV that the original CV does not support.
type Problem struct {
	Token string `json:"token"`
	Line  string `json:"line"`
	Hard  bool   `json:"hard"`          // must be fixed, or the user has to say that it is true
	Why   string `json:"why,omitempty"` // in plain words
}

var (
	numberRe = regexp.MustCompile(`\d(?:[\d,.]*\d)?(?:\s?(?:\+|%|[kKMxX]\b))?`)
	wordRe   = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+#./-]*[A-Za-z0-9+#]|[A-Za-z]`)
)

// softAllowed are Title-case words a tailored CV may add (section names, plain wording).
var softAllowed = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`Relevant Selected Key Core Technical Professional Summary Profile Skills Additional
		Experience Projects Education Achievements Awards Certifications Publications Languages Frameworks Tools
		Other Highlights Interests Leadership Volunteering Open Source Contributions Coursework Objective About
		Work History Employment Personal Present Current Remote Hybrid Onsite Internship Intern Freelance Contract
		Jan Feb Mar Apr May Jun Jul Aug Sep Sept Oct Nov Dec January February March April June July August
		September October November December I A An The And Or Of For In On At With To By As Built Led Designed
		Developed Created Improved Reduced Increased Shipped Owned Wrote Implemented Delivered Launched Managed
		Mentored Automated Optimized Optimised Migrated Integrated Deployed Architected Collaborated Worked Used
		Strong Experienced Skilled Passionate Focused Software Engineer Developer Engineering Data Backend Frontend
		Full Stack Machine Learning AI ML Web Mobile Cloud DevOps Systems Applied Research Product Team Teams E-commerce Ecommerce`) {
		softAllowed[strings.ToLower(w)] = true
	}
}

// Verify compares a text with everything it may rest on (a CV, a posting, somebody's pages) and
// lists what is in none of it. For a CV use VerifyCV, and for what a letter says about the user Claims.
func Verify(original, tailored string) []Problem {
	src := strings.ToLower(original)
	srcNums := map[string]bool{}
	for _, n := range numberRe.FindAllString(percentRe.ReplaceAllString(original, "$1%"), -1) {
		srcNums[normNum(n)] = true
	}
	for d := range datesIn(original) { // "March 2024" is also "03/2024"
		if _, mo, ok := strings.Cut(d, "-"); ok {
			srcNums[mo], srcNums["0"+mo], srcNums[mo+"."+d[:4]], srcNums["0"+mo+"."+d[:4]] = true, true, true, true
		}
	}
	own := readSource(original)
	nouns := textIn(tailored) == "German" // every noun has a capital
	seen, named, shown := map[string]bool{}, match.Terms(original), match.Shown(original)
	var out []Problem
	for _, line := range strings.Split(tailored, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "---") {
			continue
		}
		// A heading of the third level or a bold line names an employer, a job, a school or a
		// degree: every name in it counts, also the first word.
		entry := strings.HasPrefix(l, "###") || strings.HasPrefix(l, "**") && strings.HasSuffix(l, "**")
		if strings.HasPrefix(l, "## ") {
			continue
		}
		for _, n := range numberRe.FindAllString(percentRe.ReplaceAllString(l, "$1%"), -1) {
			k := normNum(n)
			if k == "" || srcNums[k] || srcNums[k+"%"] && strings.Contains(percentRe.ReplaceAllString(l, "$1%"), "%") || own.comesOut(l, k) || srcNums[strings.TrimSuffix(k, "+")] || seen["n:"+k] {
				continue
			}
			seen["n:"+k] = true
			out = append(out, Problem{Token: strings.TrimSpace(n), Line: l, Hard: true})
		}
		for _, p := range own.twisted(l) { // also when the CV has the number itself
			if !seen["t:"+p.Token] {
				seen["t:"+p.Token] = true
				out = append(out, p)
			}
		}
		for t := range match.Terms(l) { // whole names: a CV with JavaScript does not show Java, one with PostgreSQL shows SQL
			if !named[t] && !(shown[t] && (umbrella[t] || strings.Contains(src, t))) && !seen["w:"+t] && !match.Everyday(t) {
				seen["w:"+t] = true
				out = append(out, Problem{Token: asWritten(l, t), Line: l, Hard: true})
			}
		}
		words := wordRe.FindAllStringIndex(l, -1)
		for i, idx := range words {
			w := strings.Trim(l[idx[0]:idx[1]], "./-")
			if w == "" || seen["w:"+strings.ToLower(w)] {
				continue
			}
			lw := strings.ToLower(w)
			tech := isTechToken(w)
			if idx[1] < len(l) && l[idx[1]] >= 0x80 || idx[0] > 0 && l[idx[0]-1] >= 0x80 { // half of a word with an umlaut
				continue
			}
			proper := !tech && !nouns && isTitle(w) && (entry || i > 0 && !sentenceStart(l, idx[0]))
			if !tech && !proper {
				continue
			}
			if strings.Contains(src, lw) || softAllowed[lw] || letterWords[lw] && greeting.MatchString(l) || (proper && len(w) <= 2) {
				continue
			}
			if nouns && !entry && twoNouns.MatchString(w) {
				continue
			}
			seen["w:"+lw] = true
			out = append(out, Problem{Token: w, Line: l, Hard: tech || entry})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Hard && !out[j].Hard })
	return out
}

// twoNouns is how German joins words: Herzinsuffizienz-Register. No product is called that.
var twoNouns = regexp.MustCompile(`^\p{Lu}\p{Ll}{3,}(?:-\p{Lu}\p{Ll}{3,})+$`)

// greeting is the first line of a letter: "Dear Acme Hiring Team".
var greeting = regexp.MustCompile(`(?i)^(?:dear|hello|hi|madame|monsieur|bonjour|chers?|sehr geehrte\w*|guten tag|hallo|lieber?|beste|geachte|estimad[oa]s?|hola|gentil[ei]|egregi[oa]?|prezad[oa]s?|caro|szanown[ay])\b`)

// comesOut says whether a share follows from two numbers the source gives ("9 days to 5" is 44%).
func (s source) comesOut(line, val string) bool {
	for _, n := range numbers(noDates(line)) {
		if normNum(n.val) == strings.TrimSuffix(val, "%") && (n.kind == "%" || n.kind == "points") && s.counted(n, s.lines, content(line)) {
			return true
		}
	}
	// "60 orders a week, or 240 in four weeks" multiplies out in the sentence itself.
	if v, err := strconv.ParseFloat(val, 64); err == nil && v >= 10 {
		var fs []float64
		for _, w := range regexp.MustCompile(`\d[\d,.]*|\pL+`).FindAllString(strings.ToLower(line), -1) {
			f, err := strconv.ParseFloat(firstOf(wordVal[w], normNum(w)), 64)
			if err == nil && f > 1 && f < v {
				fs = append(fs, f)
			}
		}
		for i, a := range fs {
			for _, b := range fs[i+1:] {
				if a*b == v && (s.has(a) || s.has(b)) {
					return true
				}
			}
		}
	}
	return false
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (s source) has(v float64) bool {
	for _, l := range s.lines {
		for _, n := range l.nums {
			if f, err := strconv.ParseFloat(n.val, 64); err == nil && f == v {
				return true
			}
		}
	}
	return false
}

func asWritten(line, term string) string {
	if i := strings.Index(strings.ToLower(line), term); i >= 0 && i+len(term) <= len(line) {
		return line[i : i+len(term)]
	}
	return term
}

// What a number counts. The same number may not turn from one of these into another:
// "12 APIs" is not "12 years".
var countOf = map[string]string{}

func init() {
	for class, ws := range map[string]string{
		"years": "year years yr yrs", "months": "month months", "weeks": "week weeks", "days": "day days", "hours": "hour hours", "minutes": "minute minutes", "seconds": "second seconds", "people": "people person persons",
		"audience": "user users customer customers client clients subscriber subscribers visitor visitors students shoppers readers players patients",
		"staff":    "engineer engineers developer developers intern interns colleague colleagues analyst analysts volunteers staff employee employees worker workers", "points": "point points", "teams": "team teams squad squads",
		"requests": "request requests call calls query queries transactions", "software": "api apis service services app apps application applications endpoint endpoints project projects website websites",
		"companies": "company companies startup startups", "sites": "centres centers sites warehouses plants factories stores shops branches offices hubs depots", "stars": "star stars"} {
		for _, w := range strings.Fields(ws) {
			countOf[w] = class
		}
	}
}

var decimal = regexp.MustCompile(`^(\d{1,3}),(\d{1,2})(\D*)$`)

var pointed = regexp.MustCompile(`^[1-9]\d{0,2}(?:\.\d{3})+$`)

func normNum(n string) string {
	n = decimal.ReplaceAllString(strings.TrimSpace(n), "$1.$2$3") // 4,8 is how much of the world writes 4.8
	n = strings.ToLower(strings.ReplaceAll(n, ",", ""))
	n = strings.TrimRight(n, ".")
	n = strings.ReplaceAll(n, " ", "")
	if pointed.MatchString(n) { // 2.300 is how many countries write 2,300
		n = strings.ReplaceAll(n, ".", "")
	}
	if len(n) == 4 && (strings.HasPrefix(n, "19") || strings.HasPrefix(n, "20")) {
		return n // a year: still must match exactly
	}
	return n
}

// isTechToken: camelCase / ALLCAPS / names with digits or symbols (PostgreSQL, AWS, Node.js, C++, S3).
func isTechToken(w string) bool {
	if len(w) < 2 {
		return false
	}
	upper, lowerAfterUpper, hasSym := 0, false, false
	for i, r := range w {
		switch {
		case r >= 'A' && r <= 'Z':
			upper++
			if i > 0 {
				lowerAfterUpper = true
			}
		case strings.ContainsRune("+#.0123456789", r):
			hasSym = true
		}
	}
	if upper >= 2 && upper == countLetters(w) {
		return true // ALLCAPS like AWS, RAG
	}
	if lowerAfterUpper && upper >= 2 {
		return true // GitHub, PostgreSQL, FastAPI
	}
	return hasSym && countLetters(w) >= 1
}

func countLetters(w string) int {
	n := 0
	for _, r := range w {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			n++
		}
	}
	return n
}

func isTitle(w string) bool {
	if len(w) < 2 {
		return false
	}
	return w[0] >= 'A' && w[0] <= 'Z' && strings.ToLower(w[1:]) == w[1:]
}

func sentenceStart(line string, at int) bool {
	before := strings.TrimRight(line[:at], " *_(\"'`")
	if before == "" || strings.HasSuffix(before, "-") && len(strings.TrimSpace(before)) <= 1 {
		return true
	}
	last := before[len(before)-1]
	return strings.ContainsRune(".:;!?|—–-•>", rune(last))
}
