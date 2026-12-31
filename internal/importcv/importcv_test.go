package importcv

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// buildPDF assembles a PDF from numbered object bodies (1-based), with an xref
// table, the way real writers do.
func buildPDF(objs []string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, x)
	return b.Bytes()
}

func stream(dict, data string) string {
	return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(data), data)
}

func deflate(s string) string {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write([]byte(s))
	w.Close()
	return b.String()
}

// A one-column CV in Helvetica (WinAnsi), uncompressed.
func simplePDF() []byte {
	content := `BT /F2 22 Tf 72 770 Td (Priya Sharma) Tj ET
BT /F1 10 Tf 72 752 Td (priya@example.com | +91 98765 43210 | github.com/priya) Tj ET
BT /F2 13 Tf 72 720 Td (EXPERIENCE) Tj ET
BT /F2 10.5 Tf 72 702 Td (Software Engineer Intern, Acme Labs) Tj ET
BT /F1 10 Tf 430 702 Td (Jun 2025 \226 Aug 2025) Tj ET
BT /F1 10 Tf 72 688 Td (\225 Cut API latency by 38% by caching ) Tj 0 -13 Td (hot queries in Redis) Tj ET
BT /F1 10 Tf 72 662 Td [(\225 Built a dashboard in React) -250 (and TypeScript)] TJ ET
BT /F2 13 Tf 72 630 Td (EDUCATION) Tj ET
BT /F1 10 Tf 72 612 Td (B.Tech Computer Science, IIT Kharagpur, 2027) Tj ET
BT /F2 13 Tf 72 590 Td (SKILLS) Tj ET
BT /F1 10 Tf 72 572 Td (Go, Python, PostgreSQL, Docker) Tj ET
BT /F1 8 Tf 300 40 Td (1 / 1) Tj ET`
	return buildPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 6 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		stream("", content),
	})
}

func TestSimplePDF(t *testing.T) {
	r, err := FromBytes("cv.pdf", simplePDF())
	if err != nil {
		t.Fatal(err)
	}
	md := r.Markdown
	for _, want := range []string{
		"# Priya Sharma",
		"priya@example.com | +91 98765 43210 | github.com/priya",
		"## Experience",
		"### Software Engineer Intern, Acme Labs",
		"Jun 2025 – Aug 2025",
		"- Cut API latency by 38% by caching hot queries in Redis",
		"- Built a dashboard in React and TypeScript",
		"## Education",
		"## Skills",
		"Go, Python, PostgreSQL, Docker",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	if strings.Contains(md, "1 / 1") {
		t.Errorf("page number kept:\n%s", md)
	}
	noInvention(t, r)
}

// A browser-style PDF: a Type0 font with 2-byte glyph codes, a ToUnicode map,
// compressed streams, the font dictionary inside an object stream, and a
// flipped coordinate system.
func TestType0CompressedPDF(t *testing.T) {
	// glyph ids 1..: "Ada Lovelace" "Analyst" mapped through bfrange/bfchar
	text := "Ada LovelacenyAPIts"
	gid := map[rune]int{}
	var bfchar strings.Builder
	n := 0
	for _, r := range text {
		if _, ok := gid[r]; !ok {
			n++
			gid[r] = n
			fmt.Fprintf(&bfchar, "<%04X> <%04X>\n", n, r)
		}
	}
	enc := func(s string) string {
		var b strings.Builder
		for _, r := range s {
			fmt.Fprintf(&b, "%04X", gid[r])
		}
		return "<" + b.String() + ">"
	}
	cmap := "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n1 begincodespacerange <0000> <FFFF> endcodespacerange\n" +
		fmt.Sprintf("%d beginbfchar\n%sendbfchar\n", n, bfchar.String()) +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
	content := "1 0 0 -1 0 842 cm\n" +
		"BT /F1 20 Tf 1 0 0 -1 60 80 Tm " + enc("Ada Lovelace") + " Tj ET\n" +
		"BT /F1 10 Tf 1 0 0 -1 60 110 Tm [" + enc("Analyst") + " -300 " + enc("at") + " -300 " + enc("Ace") + "] TJ ET\n" +
		"BT /F1 10 Tf 1 0 0 -1 60 124 Tm " + enc("Lean data pipelines") + " Tj ET\n"
	// object 5 (the font) lives in object stream 8
	fontObj := "<< /Type /Font /Subtype /Type0 /BaseFont /AAAAAA+Inter /Encoding /Identity-H /DescendantFonts [6 0 R] /ToUnicode 7 0 R >>"
	objStm := "5 0 " + fontObj
	first := len("5 0 ")
	pdf := buildPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		stream("/Filter /FlateDecode", deflate(content)),
		"null", // placeholder: the real object 5 is in the object stream
		"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /AAAAAA+Inter /DW 600 /W [1 [620 580 600]] >>",
		stream("/Filter /FlateDecode", deflate(cmap)),
		stream(fmt.Sprintf("/Type /ObjStm /N 1 /First %d /Filter /FlateDecode", first), deflate(objStm)),
	})
	// remove the placeholder so the object stream supplies object 5
	pdf = bytes.Replace(pdf, []byte("5 0 obj\nnull\nendobj\n"), []byte(""), 1)
	r, err := FromBytes("cv.pdf", pdf)
	if err != nil {
		t.Fatal(err)
	}
	// "Lean data pipelines" has letters outside the map: those are dropped, not invented.
	if !strings.Contains(r.Markdown, "# Ada Lovelace") || !strings.Contains(r.Markdown, "Analyst at Ace") {
		t.Fatalf("got:\n%s\ntext:\n%s", r.Markdown, r.Text)
	}
	noInvention(t, r)
}

func TestTwoColumns(t *testing.T) {
	var c strings.Builder
	c.WriteString("BT /F2 22 Tf 40 790 Td (Jordan Lee) Tj ET\n")
	left := []string{"SKILLS", "Go and Rust programming", "Kubernetes and Terraform", "SQL and data modelling", "LANGUAGES", "English and Hindi fluent"}
	right := []string{"EXPERIENCE", "Backend Engineer at Northwind", "Designed the billing service end to end", "Reduced cloud spend by a fifth", "Mentored three junior engineers", "Led the migration to gRPC services"}
	for i, s := range left {
		fmt.Fprintf(&c, "BT /F1 10 Tf 40 %d Td (%s) Tj ET\n", 740-i*16, s)
	}
	for i, s := range right {
		fmt.Fprintf(&c, "BT /F1 10 Tf 260 %d Td (%s) Tj ET\n", 740-i*16, s)
	}
	pdf := buildPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> /Contents 6 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
		stream("", c.String()),
	})
	r, err := FromBytes("cv.pdf", pdf)
	if err != nil {
		t.Fatal(err)
	}
	md := r.Markdown
	if strings.Contains(md, "programming Backend") || strings.Contains(md, "Go and Rust programming  Backend") {
		t.Fatalf("columns were merged:\n%s", md)
	}
	if !(strings.Index(md, "English and Hindi") < strings.Index(md, "Backend Engineer")) {
		t.Fatalf("left column should come first:\n%s", md)
	}
	noInvention(t, r)
}

func TestEncryptedPDF(t *testing.T) {
	pdf := simplePDF()
	pdf = bytes.Replace(pdf, []byte("/Root 1 0 R"), []byte("/Root 1 0 R /Encrypt 9 0 R"), 1)
	if _, err := FromBytes("cv.pdf", pdf); !errors.Is(err, ErrEncrypted) {
		t.Fatalf("want ErrEncrypted, got %v", err)
	}
}

func TestScannedPDF(t *testing.T) {
	pdf := buildPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		stream("", "q 595 0 0 842 0 0 cm /Im1 Do Q"),
	})
	if _, err := FromBytes("cv.pdf", pdf); err == nil || !strings.Contains(err.Error(), "scanned") {
		t.Fatalf("want a scanned-image error, got %v", err)
	}
}

func TestGarbage(t *testing.T) {
	if _, err := FromBytes("cv.pdf", []byte("%PDF-1.4 nothing here")); err == nil {
		t.Fatal("want an error")
	}
	if _, err := FromBytes("cv.doc", []byte("\xd0\xcf\x11\xe0junk")); err == nil || !strings.Contains(err.Error(), ".docx") {
		t.Fatalf("want a .doc hint, got %v", err)
	}
	if _, err := FromBytes("x.bin", []byte{0, 1, 2, 3, 0, 0, 0, 5}); err == nil {
		t.Fatal("want an error for binary data")
	}
}

func docx(t *testing.T, document, styles, header string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	add := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	add("[Content_Types].xml", `<?xml version="1.0"?><Types/>`)
	add("word/document.xml", document)
	if styles != "" {
		add("word/styles.xml", styles)
	}
	if header != "" {
		add("word/header1.xml", header)
	}
	zw.Close()
	return b.Bytes()
}

const wns = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`

func p(style, text string, opts ...string) string {
	ppr := ""
	if style != "" {
		ppr = `<w:pStyle w:val="` + style + `"/>`
	}
	for _, o := range opts {
		if o == "list" {
			ppr += `<w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr>`
		}
	}
	rpr := ""
	for _, o := range opts {
		if o == "bold" {
			rpr = `<w:rPr><w:b/></w:rPr>`
		}
	}
	return `<w:p><w:pPr>` + ppr + `</w:pPr><w:r>` + rpr + `<w:t xml:space="preserve">` + text + `</w:t></w:r></w:p>`
}

func TestDOCX(t *testing.T) {
	styles := `<w:styles ` + wns + `>
<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:rPr><w:sz w:val="48"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:rPr><w:b/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="CVSection"><w:name w:val="CV Section"/><w:basedOn w:val="Heading1"/></w:style>
<w:style w:type="paragraph" w:styleId="ListBullet"><w:name w:val="List Bullet"/><w:pPr><w:numPr><w:numId w:val="1"/></w:numPr></w:pPr></w:style>
</w:styles>`
	body := `<w:document ` + wns + `><w:body>` +
		p("", "sam.k@example.org · Bengaluru") +
		p("CVSection", "Work Experience") +
		p("", "Data Analyst — Zeta Corp", "bold") +
		p("", "Automated weekly reports with Python and Airflow", "list") +
		p("", "Built churn model with 0.81 AUC", "list") +
		p("ListBullet", "Trained four analysts") +
		p("Heading1", "Education") +
		p("", "M.Sc. Statistics, University of Delhi, 2024") +
		`<w:p><w:r><w:t>Line one</w:t><w:br/><w:t>Line two</w:t></w:r></w:p>` +
		`</w:body></w:document>`
	header := `<w:hdr ` + wns + `>` + p("Title", "Sam Kapoor") + `</w:hdr>`
	r, err := FromBytes("cv.docx", docx(t, body, styles, header))
	if err != nil {
		t.Fatal(err)
	}
	md := r.Markdown
	for _, want := range []string{
		"# Sam Kapoor",
		"sam.k@example.org · Bengaluru",
		"## Work Experience",
		"### Data Analyst — Zeta Corp",
		"- Automated weekly reports with Python and Airflow",
		"- Built churn model with 0.81 AUC",
		"- Trained four analysts",
		"## Education",
		"M.Sc. Statistics, University of Delhi, 2024",
		"Line one\n\nLine two",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	noInvention(t, r)
}

func TestPlainText(t *testing.T) {
	in := "Riya Patel\nriya@mail.com\n\nPROJECTS\n• touchgrass — a job search tool written\nin Go with SQLite\n• Weather bot\n\nSkills:\nGo, Rust\n"
	r, err := FromBytes("cv.txt", []byte(in))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Riya Patel", "## Projects", "- touchgrass — a job search tool written in Go with SQLite", "- Weather bot", "## Skills"} {
		if !strings.Contains(r.Markdown, want) {
			t.Errorf("missing %q in:\n%s", want, r.Markdown)
		}
	}
	noInvention(t, r)
}

func TestMarkdownPassesThrough(t *testing.T) {
	in := "# Name\n\n## Experience\n\n- did things\n"
	r, err := FromBytes("cv.md", []byte(in))
	if err != nil || r.Markdown != in {
		t.Fatalf("got %q, %v", r.Markdown, err)
	}
}

var wordRe = regexp.MustCompile(`[\p{L}\p{N}][\p{L}\p{N}.+#'%-]*`)

// noInvention checks that every word in the Markdown was in the extracted text.
func noInvention(t *testing.T, r Result) {
	t.Helper()
	// a word wrapped after its hyphen ("step-" / "by-step") is one word
	src := strings.ToLower(strings.ReplaceAll(r.Text, "-\n", "-"))
	for _, w := range wordRe.FindAllString(r.Markdown, -1) {
		w = strings.TrimRight(strings.ToLower(w), ".-")
		if w != "" && !strings.Contains(src, w) {
			t.Errorf("word %q is not in the source text", w)
		}
	}
}

// TestRealFiles converts CVs given in TOUCHGRASS_CV_SAMPLES (a folder) and prints them.
func TestRealFiles(t *testing.T) {
	dir := os.Getenv("TOUCHGRASS_CV_SAMPLES")
	if dir == "" {
		t.Skip("set TOUCHGRASS_CV_SAMPLES to a folder of real CVs")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, f := range files {
		r, err := Convert(f)
		if err != nil {
			t.Logf("%s: %v", filepath.Base(f), err)
			continue
		}
		t.Logf("==== %s (%s, %d pages, warnings %v)\n%s", filepath.Base(f), r.Format, r.Pages, r.Warnings, r.Markdown)
		noInvention(t, r)
	}
}

func TestDrawnBullets(t *testing.T) {
	pr := &pageReader{frags: []frag{{x0: 36, x1: 200, y: 100, size: 12, text: "Built an API"}, {x0: 20, x1: 60, y: 50, size: 12, text: "Python"}}}
	dot := func(x, y float64) {
		pr.point(x, y, identity)
		pr.point(x+4, y+4, identity)
		pr.fill()
	}
	dot(24, 101.6) // in front of the first line
	dot(70, 51.6)  // a skill rating behind a word
	dot(24, 300)   // decoration
	pr.point(0, 0, identity)
	pr.point(500, 1, identity)
	pr.fill() // a rule across the page
	if b := pr.bullets(); len(b) != 1 || b[0].x0 != 24 || b[0].y > 101 || b[0].y < 99 {
		t.Errorf("%+v", b)
	}
}

// The common one-column LaTeX résumé: Computer Modern fonts whose names never
// say "bold", contacts beside the name, the place at the far margin, and
// projects written as "Name | tools" over a paragraph that opens in bold.
func TestLaTeXResume(t *testing.T) {
	text := func(font string, size, x, y float64, s string) string {
		s = strings.NewReplacer("(", `\(`, ")", `\)`).Replace(s)
		return fmt.Sprintf("BT /%s %g Tf %g %g Td (%s) Tj ET\n", font, size, x, y, s)
	}
	content := text("F1", 24, 30, 760, "Meera Nair") + text("F1", 9, 480, 760, "meera@example.com") +
		text("F1", 9, 30, 747, "meera.example | github.com/meera") + text("F1", 9, 520, 747, "Pune, India") +
		text("F1", 12, 30, 720, "Experience") +
		text("F2", 10, 40, 700, "Northwind Labs") + text("F1", 10, 480, 700, "Pune, India (Hybrid)") +
		text("F3", 9, 40, 688, "Backend Intern") + text("F1", 9, 480, 688, "Jan 2026 \\226 Jun 2026") +
		text("F1", 9, 53, 676, "\\225 Cut the nightly report from two hours to nine minutes.") +
		text("F1", 12, 30, 650, "Projects") +
		text("F2", 9, 40, 630, "Tidepool") + text("F1", 9, 84, 630, "| Go, SQLite, Docker") + text("F1", 9, 540, 630, "GitHub") +
		text("F2", 9, 40, 618, "A tide calendar for small harbours that keeps working with no signal, built with two fishing cooperatives on the coast near") +
		text("F1", 9, 40, 606, "Ratnagiri. It is used by forty boats.") +
		text("F1", 12, 30, 580, "Skills") +
		text("F2", 9, 40, 560, "Languages") + text("F1", 9, 81, 560, ": Go, Python, SQL") +
		text("F2", 9, 40, 549, "Tools") + text("F1", 9, 63, 549, ": Docker, Git, Linux")
	r, err := FromBytes("cv.pdf", buildPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 /Resources << /Font << /F1 4 0 R /F2 5 0 R /F3 6 0 R >> >> >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 7 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+CMR10 /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+CMBX10 /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+CMTI9 /Encoding /WinAnsiEncoding >>",
		stream("", content),
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Meera Nair\n\nmeera@example.com\n\nmeera.example | github.com/meera — Pune, India\n",
		"### Northwind Labs — Pune, India (Hybrid)\n\nBackend Intern — Jan 2026 – Jun 2026\n\n- Cut the nightly",
		"### Tidepool | Go, SQLite, Docker — GitHub\n\nA tide calendar",
		"coast near Ratnagiri. It is used by forty boats.\n",
		"- Languages: Go, Python, SQL\n- Tools: Docker, Git, Linux",
	} {
		if !strings.Contains(r.Markdown, want) {
			t.Errorf("missing %q in:\n%s", want, r.Markdown)
		}
	}
	noInvention(t, r)
}

// A CV typed into a plain text file: dashes for bullets, a grade in capitals, the address
// under the town.
func TestTypedTextCV(t *testing.T) {
	r, err := FromBytes("cv.txt", []byte("Ana Reis\nLisbon, Portugal\nana@example.com | +351 900 000 000\n\nEDUCATION\nB.Com, City College, 2024 - 2027\nCGPA 8.1 / 10\n\nEXPERIENCE\nMarketing Intern, Tea House, Lisbon, May 2026 - July 2026\n- Planned and posted 45 posts\n- Kept a weekly Excel sheet\n- wrote replies to reviews\n\nSKILLS\nExcel, Canva\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nMarketing Intern, Tea House, Lisbon, May 2026 - July 2026\n\n- Planned and posted 45 posts\n- Kept a weekly Excel sheet\n- wrote replies to reviews\n",
		"\nCGPA 8.1 / 10\n", "\nana@example.com | +351 900 000 000\n", "\n## Experience\n", "\nLisbon, Portugal\n"} {
		if !strings.Contains(r.Markdown, want) {
			t.Errorf("lacks %q:\n%s", want, r.Markdown)
		}
	}
}
