package importcv

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"sort"
	"strconv"
	"strings"
)

// fromDOCX reads paragraphs from a Word document: its text, heading styles,
// list numbering, bold and font size. Text in the page header comes first,
// because many CV templates keep the name there.
func fromDOCX(data []byte) (Result, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Result{}, errors.New("could not open this .docx file; it may be damaged. Save it again from Word or Google Docs")
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	doc, ok := files["word/document.xml"]
	if !ok {
		return Result{}, errors.New("this .docx has no document body")
	}
	styles := map[string]styleInfo{}
	if s, ok := files["word/styles.xml"]; ok {
		if b, err := readZip(s); err == nil {
			styles = parseStyles(b)
		}
	}
	var lines []line
	var headers []string
	for name := range files {
		if strings.HasPrefix(name, "word/header") && strings.HasSuffix(name, ".xml") {
			headers = append(headers, name)
		}
	}
	sort.Strings(headers)
	seen := map[string]bool{}
	for _, h := range headers {
		b, err := readZip(files[h])
		if err != nil {
			continue
		}
		for _, l := range parseParagraphs(b, styles) {
			if t := strings.TrimSpace(l.text); t != "" && !seen[t] {
				seen[t] = true
				lines = append(lines, l)
			}
		}
	}
	b, err := readZip(doc)
	if err != nil {
		return Result{}, err
	}
	lines = append(lines, parseParagraphs(b, styles)...)
	r := Result{Format: "docx"}
	var text []string
	chars := 0
	for _, l := range lines {
		text = append(text, l.text)
		chars += len(strings.TrimSpace(l.text))
	}
	r.Text = strings.Join(text, "\n")
	if chars < 40 {
		return r, errors.New("this .docx has almost no text; if the CV is an image or uses text boxes only, export it as PDF and import that")
	}
	r.Markdown = render(lines)
	return r, nil
}

func readZip(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 32<<20))
}

type styleInfo struct {
	heading int
	bold    bool
	size    float64
	bullet  bool // a list style
	basedOn string
}

func attr(se xml.StartElement, local string) (string, bool) {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

// on reads a Word on/off property such as <w:b/> or <w:b w:val="0"/>.
func on(se xml.StartElement) bool {
	v, ok := attr(se, "val")
	return !ok || (v != "0" && v != "false" && v != "off" && v != "none")
}

func headingLevel(id, name string) int {
	n := strings.ToLower(strings.ReplaceAll(name+" "+id, " ", ""))
	switch {
	case strings.Contains(n, "title") && !strings.Contains(n, "subtitle"):
		return 1
	case strings.Contains(n, "heading1"):
		return 2
	case strings.Contains(n, "heading2"):
		return 2
	case strings.Contains(n, "heading"):
		return 3
	}
	return 0
}

func parseStyles(b []byte) map[string]styleInfo {
	out := map[string]styleInfo{}
	dec := xml.NewDecoder(bytes.NewReader(b))
	var cur string
	var info styleInfo
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "style":
				cur, _ = attr(t, "styleId")
				info = styleInfo{}
			case "name":
				if cur != "" {
					v, _ := attr(t, "val")
					info.heading = headingLevel(cur, v)
				}
			case "basedOn":
				info.basedOn, _ = attr(t, "val")
			case "b":
				info.bold = on(t)
			case "sz":
				if v, ok := attr(t, "val"); ok {
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						info.size = f / 2
					}
				}
			case "numPr":
				info.bullet = true
			case "outlineLvl":
				if v, ok := attr(t, "val"); ok && info.heading == 0 {
					if n, err := strconv.Atoi(v); err == nil {
						info.heading = min(n+2, 3)
					}
				}
			}
		case xml.EndElement:
			if t.Name.Local == "style" && cur != "" {
				out[cur] = info
				cur = ""
			}
		}
	}
	// inherit from basedOn
	for id, s := range out {
		p := s
		for k := 0; k < 8 && p.basedOn != ""; k++ {
			parent, ok := out[p.basedOn]
			if !ok {
				break
			}
			if s.size == 0 {
				s.size = parent.size
			}
			if !s.bold {
				s.bold = parent.bold
			}
			if s.heading == 0 {
				s.heading = parent.heading
			}
			s.bullet = s.bullet || parent.bullet
			p = parent
		}
		out[id] = s
	}
	return out
}

func parseParagraphs(b []byte, styles map[string]styleInfo) []line {
	dec := xml.NewDecoder(bytes.NewReader(b))
	var out []line
	var (
		inP, inRPr, inPPr bool
		para              strings.Builder
		style             styleInfo
		numbered          bool
		runBold           bool
		runSize           float64
		chars, boldChars  int
		maxSize           float64
		depth             int // nested tables
	)
	flush := func() {
		t := collapseSpaces(strings.ReplaceAll(para.String(), "\t", "  "))
		l := line{text: t, heading: style.heading, bullet: numbered || style.bullet && style.heading == 0, size: maxSize}
		if l.size == 0 {
			l.size = style.size
		}
		l.bold = chars > 0 && (boldChars*10 >= chars*8 || style.bold)
		if t != "" || len(out) > 0 {
			out = append(out, l)
		}
		para.Reset()
		style, numbered, chars, boldChars, maxSize = styleInfo{}, false, 0, 0, 0
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tbl":
				depth++
			case "p":
				inP = true
				para.Reset()
			case "pPr":
				inPPr = true
			case "pStyle":
				if inPPr {
					id, _ := attr(t, "val")
					if s, ok := styles[id]; ok {
						style = s
					} else {
						style.heading = headingLevel(id, "")
					}
				}
			case "numPr":
				if inPPr {
					numbered = true
				}
			case "r":
				runBold, runSize = style.bold, 0
			case "rPr":
				inRPr = true
			case "b":
				if inRPr {
					runBold = on(t)
				}
			case "sz":
				if inRPr {
					if v, ok := attr(t, "val"); ok {
						if f, err := strconv.ParseFloat(v, 64); err == nil {
							runSize = f / 2
						}
					}
				}
			case "t":
				var s string
				if err := dec.DecodeElement(&s, &t); err == nil && inP {
					para.WriteString(s)
					n := len(strings.TrimSpace(s))
					chars += n
					if runBold {
						boldChars += n
					}
					if runSize > maxSize {
						maxSize = runSize
					}
				}
			case "tab", "ptab":
				if inP && !inPPr {
					para.WriteString("  ")
				}
			case "br", "cr":
				if inP {
					para.WriteString("\n")
				}
			case "noBreakHyphen":
				para.WriteString("-")
			case "sym":
				if v, ok := attr(t, "char"); ok {
					if n, err := strconv.ParseUint(v, 16, 32); err == nil && n >= 0xF000 {
						para.WriteString("•") // Symbol/Wingdings bullets
					}
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "pPr":
				inPPr = false
			case "rPr":
				inRPr = false
			case "p":
				if inP {
					// a manual line break inside a paragraph makes separate lines
					text := para.String()
					parts := strings.Split(text, "\n")
					if len(parts) > 1 {
						for k, part := range parts {
							para.Reset()
							para.WriteString(part)
							if k > 0 {
								style.heading = 0
							}
							flush()
						}
					} else {
						flush()
					}
				}
				inP = false
			case "tr":
				if depth > 0 {
					out = append(out, line{}) // a table row ends a block
				}
			case "tbl":
				depth--
			}
		}
	}
	return out
}
