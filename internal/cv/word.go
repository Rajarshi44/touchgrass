package cv

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"
)

// Word turns a Markdown CV or letter into a .docx: real headings, real bullets, one column,
// no tables or text boxes, which is what tracking systems read best.
func Word(md string) ([]byte, error) {
	var body strings.Builder
	links := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		style, text := "", t
		switch {
		case t == "" || regexp.MustCompile(`^(-{3,}|\*{3,}|_{3,})$`).MatchString(t):
			continue
		case strings.HasPrefix(t, "#"):
			n := len(t) - len(strings.TrimLeft(t, "#"))
			style, text = fmt.Sprintf("Heading%d", min(n, 3)), strings.TrimSpace(t[n:])
			if n == 1 {
				style = "Title"
			}
		case strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "+ "):
			style, text = "ListBullet", strings.TrimSpace(t[2:])
		}
		body.WriteString("<w:p>")
		if style != "" {
			body.WriteString(`<w:pPr><w:pStyle w:val="` + style + `"/></w:pPr>`)
		}
		wordRuns(&body, text, "", &links)
		body.WriteString("</w:p>")
	}
	rels := `<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>`
	for i, l := range links {
		rels += fmt.Sprintf(`<Relationship Id="link%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="%s" TargetMode="External"/>`, i, xmlText(l))
	}
	const head = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	const w = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	const pkg = `xmlns="http://schemas.openxmlformats.org/package/2006/`
	files := [][2]string{
		{"[Content_Types].xml", head + `<Types ` + pkg + `content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/></Types>`},
		{"_rels/.rels", head + `<Relationships ` + pkg + `relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", head + `<Relationships ` + pkg + `relationships">` + rels + `</Relationships>`},
		{"word/numbering.xml", head + `<w:numbering ` + w + `><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="360" w:hanging="240"/></w:pPr></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`},
		{"word/styles.xml", head + `<w:styles ` + w + `><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/><w:sz w:val="21"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="80" w:line="259" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>` +
			`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>` +
			wordStyle("Title", "Title", `<w:spacing w:after="60"/>`, 36) + wordStyle("Heading1", "heading 1", `<w:spacing w:before="200" w:after="60"/>`, 30) +
			wordStyle("Heading2", "heading 2", `<w:pBdr><w:bottom w:val="single" w:sz="4" w:space="1" w:color="999999"/></w:pBdr><w:spacing w:before="200" w:after="80"/>`, 25) + wordStyle("Heading3", "heading 3", `<w:spacing w:before="120" w:after="40"/>`, 22) +
			`<w:style w:type="paragraph" w:styleId="ListBullet"><w:name w:val="List Bullet"/><w:basedOn w:val="Normal"/><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr><w:spacing w:after="40"/></w:pPr></w:style></w:styles>`},
		{"word/document.xml", head + `<w:document ` + w + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` + body.String() + `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1000" w:right="1000" w:bottom="1000" w:left="1000" w:header="500" w:footer="500" w:gutter="0"/></w:sectPr></w:body></w:document>`},
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, f := range files {
		x, err := z.Create(f[0])
		if err != nil {
			return nil, err
		}
		if _, err := x.Write([]byte(f[1])); err != nil {
			return nil, err
		}
	}
	err := z.Close()
	return out.Bytes(), err
}

func wordStyle(id, name, para string, size int) string {
	return fmt.Sprintf(`<w:style w:type="paragraph" w:styleId="%s"><w:name w:val="%s"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/>%s</w:pPr><w:rPr><w:b/><w:sz w:val="%d"/></w:rPr></w:style>`, id, name, para, size)
}

var wordMark = regexp.MustCompile(`\*\*(.+?)\*\*|__(.+?)__|\[([^\]]+)\]\(([^)\s]+)\)|\*([^*\s][^*]*?)\*`)

// wordRuns writes text with its bold, italic and linked parts.
func wordRuns(b *strings.Builder, s, props string, links *[]string) {
	plain := func(t string) {
		if t != "" {
			b.WriteString(`<w:r><w:rPr>` + props + `</w:rPr><w:t xml:space="preserve">` + xmlText(strings.NewReplacer("`", "", `\`, "").Replace(t)) + `</w:t></w:r>`)
		}
	}
	at := 0
	for _, m := range wordMark.FindAllStringSubmatchIndex(s, -1) {
		plain(s[at:m[0]])
		at = m[1]
		part := func(i int) string { return s[m[2*i]:m[2*i+1]] }
		switch {
		case m[2] >= 0:
			wordRuns(b, part(1), props+"<w:b/>", links)
		case m[4] >= 0:
			wordRuns(b, part(2), props+"<w:b/>", links)
		case m[6] >= 0:
			fmt.Fprintf(b, `<w:hyperlink r:id="link%d">`, len(*links))
			*links = append(*links, part(4))
			wordRuns(b, part(3), props+`<w:color w:val="1F4E9E"/>`, links)
			b.WriteString(`</w:hyperlink>`)
		default:
			wordRuns(b, part(5), props+"<w:i/>", links)
		}
	}
	plain(s[at:])
}

func xmlText(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}
