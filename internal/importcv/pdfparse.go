package importcv

// A small, read-only PDF object parser: just enough to find pages, fonts and
// content streams in the CVs people export from Word, Google Docs, LaTeX,
// Canva and browsers. It never executes anything and ignores what it does not
// understand.

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/ascii85"
	"encoding/hex"
	"errors"
	"io"
	"regexp"
	"strconv"
)

type pdfName string

type pdfRef struct{ num, gen int }

type pdfString []byte

type pdfDict map[pdfName]any

type pdfStream struct {
	dict pdfDict
	raw  []byte
}

// pdfOp is a bare keyword: an operator in a content stream, or a delimiter.
type pdfOp string

var errEOF = errors.New("end of data")

type lexer struct {
	b    []byte
	i    int
	refs bool // recognise "n g R" references (object syntax, not content streams)
}

func isWS(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == 0
}

func isDelim(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func (l *lexer) skipWS() {
	for l.i < len(l.b) {
		c := l.b[l.i]
		if isWS(c) {
			l.i++
			continue
		}
		if c == '%' {
			for l.i < len(l.b) && l.b[l.i] != '\n' && l.b[l.i] != '\r' {
				l.i++
			}
			continue
		}
		return
	}
}

// value reads one object. Closing delimiters come back as pdfOp("]") or pdfOp(">>").
func (l *lexer) value() (any, error) {
	l.skipWS()
	if l.i >= len(l.b) {
		return nil, errEOF
	}
	c := l.b[l.i]
	switch {
	case c == '/':
		l.i++
		start := l.i
		for l.i < len(l.b) && !isWS(l.b[l.i]) && !isDelim(l.b[l.i]) {
			l.i++
		}
		return pdfName(decodeName(l.b[start:l.i])), nil
	case c == '(':
		l.i++
		return l.literal(), nil
	case c == '<':
		if l.i+1 < len(l.b) && l.b[l.i+1] == '<' {
			l.i += 2
			return l.dict()
		}
		l.i++
		start := l.i
		for l.i < len(l.b) && l.b[l.i] != '>' {
			l.i++
		}
		s := l.b[start:l.i]
		l.i++
		return pdfString(decodeHex(s)), nil
	case c == '>':
		if l.i+1 < len(l.b) && l.b[l.i+1] == '>' {
			l.i += 2
			return pdfOp(">>"), nil
		}
		l.i++
		return pdfOp(">"), nil
	case c == '[':
		l.i++
		var arr []any
		for {
			v, err := l.value()
			if err != nil {
				return arr, err
			}
			if op, ok := v.(pdfOp); ok && op == "]" {
				return arr, nil
			}
			arr = append(arr, v)
		}
	case c == ']':
		l.i++
		return pdfOp("]"), nil
	case c == '{' || c == '}' || c == ')':
		l.i++
		return pdfOp(string(c)), nil
	case c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9'):
		start := l.i
		l.i++
		for l.i < len(l.b) && (l.b[l.i] == '.' || l.b[l.i] >= '0' && l.b[l.i] <= '9') {
			l.i++
		}
		f, err := strconv.ParseFloat(string(l.b[start:l.i]), 64)
		if err != nil {
			f = 0
		}
		if l.refs && f >= 0 && f == float64(int(f)) {
			save := l.i
			if gen, ok := l.peekRef(); ok {
				return pdfRef{int(f), gen}, nil
			}
			l.i = save
		}
		return f, nil
	default:
		start := l.i
		for l.i < len(l.b) && !isWS(l.b[l.i]) && !isDelim(l.b[l.i]) {
			l.i++
		}
		if l.i == start { // stray byte
			l.i++
		}
		switch w := string(l.b[start:l.i]); w {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		default:
			return pdfOp(w), nil
		}
	}
}

// peekRef checks for "gen R" after an object number.
func (l *lexer) peekRef() (int, bool) {
	j := l.i
	for j < len(l.b) && isWS(l.b[j]) {
		j++
	}
	s := j
	for j < len(l.b) && l.b[j] >= '0' && l.b[j] <= '9' {
		j++
	}
	if j == s {
		return 0, false
	}
	gen, _ := strconv.Atoi(string(l.b[s:j]))
	for j < len(l.b) && isWS(l.b[j]) {
		j++
	}
	if j < len(l.b) && l.b[j] == 'R' && (j+1 == len(l.b) || isWS(l.b[j+1]) || isDelim(l.b[j+1])) {
		l.i = j + 1
		return gen, true
	}
	return 0, false
}

func (l *lexer) dict() (pdfDict, error) {
	d := pdfDict{}
	for {
		k, err := l.value()
		if err != nil {
			return d, err
		}
		if op, ok := k.(pdfOp); ok && op == ">>" {
			return d, nil
		}
		name, ok := k.(pdfName)
		if !ok {
			continue // malformed key: skip it
		}
		v, err := l.value()
		if err != nil {
			return d, err
		}
		if op, ok := v.(pdfOp); ok && op == ">>" {
			return d, nil
		}
		d[name] = v
	}
}

func (l *lexer) literal() pdfString {
	var out []byte
	depth := 1
	for l.i < len(l.b) {
		c := l.b[l.i]
		l.i++
		switch c {
		case '(':
			depth++
			out = append(out, c)
		case ')':
			depth--
			if depth == 0 {
				return out
			}
			out = append(out, c)
		case '\\':
			if l.i >= len(l.b) {
				return out
			}
			e := l.b[l.i]
			l.i++
			switch e {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case '\r':
				if l.i < len(l.b) && l.b[l.i] == '\n' {
					l.i++
				}
			case '\n':
			default:
				if e >= '0' && e <= '7' {
					v := int(e - '0')
					for k := 0; k < 2 && l.i < len(l.b) && l.b[l.i] >= '0' && l.b[l.i] <= '7'; k++ {
						v = v*8 + int(l.b[l.i]-'0')
						l.i++
					}
					out = append(out, byte(v))
				} else {
					out = append(out, e)
				}
			}
		default:
			out = append(out, c)
		}
	}
	return out
}

func decodeName(b []byte) string {
	if bytes.IndexByte(b, '#') < 0 {
		return string(b)
	}
	var out []byte
	for i := 0; i < len(b); i++ {
		if b[i] == '#' && i+2 < len(b) {
			if v, err := strconv.ParseUint(string(b[i+1:i+3]), 16, 8); err == nil {
				out = append(out, byte(v))
				i += 2
				continue
			}
		}
		out = append(out, b[i])
	}
	return string(out)
}

func decodeHex(s []byte) []byte {
	clean := make([]byte, 0, len(s))
	for _, c := range s {
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
			clean = append(clean, c)
		}
	}
	if len(clean)%2 == 1 {
		clean = append(clean, '0')
	}
	out := make([]byte, len(clean)/2)
	hex.Decode(out, clean)
	return out
}

// ---------- document ----------

type pdfDoc struct {
	objs map[int]any
}

var objRe = regexp.MustCompile(`(?:^|[\s>\]])(\d+)\s+(\d+)\s+obj\b`)
var encryptRe = regexp.MustCompile(`/Encrypt\s*(?:\d+\s+\d+\s+R|<<)`)

// ErrEncrypted means the PDF is password-protected or encrypted.
var ErrEncrypted = errors.New("this PDF is encrypted; open it and use Print → Save as PDF, or export it again from Word or Google Docs, then import that copy")

func parsePDF(data []byte) (*pdfDoc, error) {
	if !bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("%PDF")) && !bytes.Contains(data[:min(len(data), 1024)], []byte("%PDF")) {
		return nil, errors.New("not a PDF file")
	}
	if encryptRe.Match(data) {
		return nil, ErrEncrypted
	}
	d := &pdfDoc{objs: map[int]any{}}
	for _, m := range objRe.FindAllSubmatchIndex(data, -1) {
		num, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		l := &lexer{b: data, i: m[1], refs: true}
		v, err := l.value()
		if err != nil && v == nil {
			continue
		}
		if dict, ok := v.(pdfDict); ok {
			if s, ok := d.readStream(data, l.i, dict); ok {
				v = s
			}
		}
		d.objs[num] = v
	}
	// Objects packed inside object streams (PDF 1.5+).
	for _, v := range snapshot(d.objs) {
		s, ok := v.(*pdfStream)
		if !ok || s.dict["Type"] != pdfName("ObjStm") {
			continue
		}
		body := d.decode(s)
		n := int(d.num(s.dict["N"]))
		first := int(d.num(s.dict["First"]))
		if first <= 0 || first > len(body) {
			continue
		}
		hl := &lexer{b: body[:first]}
		type entry struct{ num, off int }
		var entries []entry
		for k := 0; k < n; k++ {
			a, err1 := hl.value()
			b, err2 := hl.value()
			if err1 != nil || err2 != nil {
				break
			}
			af, _ := a.(float64)
			bf, _ := b.(float64)
			entries = append(entries, entry{int(af), int(bf)})
		}
		for _, e := range entries {
			if _, exists := d.objs[e.num]; exists || first+e.off >= len(body) {
				continue
			}
			ol := &lexer{b: body, i: first + e.off, refs: true}
			if v, err := ol.value(); err == nil || v != nil {
				d.objs[e.num] = v
			}
		}
	}
	if len(d.objs) == 0 {
		return nil, errors.New("could not read this PDF")
	}
	return d, nil
}

func snapshot(m map[int]any) []any {
	out := make([]any, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

var streamKw = []byte("stream")
var endstreamKw = []byte("endstream")

func (d *pdfDoc) readStream(data []byte, i int, dict pdfDict) (*pdfStream, bool) {
	j := i
	for j < len(data) && isWS(data[j]) {
		j++
	}
	if !bytes.HasPrefix(data[j:], streamKw) {
		return nil, false
	}
	j += len(streamKw)
	if j < len(data) && data[j] == '\r' {
		j++
	}
	if j < len(data) && data[j] == '\n' {
		j++
	}
	if n, ok := dict["Length"].(float64); ok && n >= 0 && j+int(n) <= len(data) {
		end := j + int(n)
		k := end
		for k < len(data) && isWS(data[k]) {
			k++
		}
		if bytes.HasPrefix(data[k:], endstreamKw) {
			return &pdfStream{dict: dict, raw: data[j:end]}, true
		}
	}
	e := bytes.Index(data[j:], endstreamKw)
	if e < 0 {
		return &pdfStream{dict: dict, raw: data[j:]}, true
	}
	raw := data[j : j+e]
	raw = bytes.TrimSuffix(raw, []byte("\n"))
	raw = bytes.TrimSuffix(raw, []byte("\r"))
	return &pdfStream{dict: dict, raw: raw}, true
}

// get resolves references (a few levels deep).
func (d *pdfDoc) get(v any) any {
	for k := 0; k < 8; k++ {
		r, ok := v.(pdfRef)
		if !ok {
			return v
		}
		v = d.objs[r.num]
	}
	return nil
}

func (d *pdfDoc) dictOf(v any) pdfDict {
	switch t := d.get(v).(type) {
	case pdfDict:
		return t
	case *pdfStream:
		return t.dict
	}
	return nil
}

func (d *pdfDoc) num(v any) float64 {
	f, _ := d.get(v).(float64)
	return f
}

func (d *pdfDoc) arr(v any) []any {
	a, _ := d.get(v).([]any)
	return a
}

// decode returns a stream's decoded bytes; unknown filters give nil.
func (d *pdfDoc) decode(s *pdfStream) []byte {
	data := s.raw
	var filters []any
	switch f := d.get(s.dict["Filter"]).(type) {
	case pdfName:
		filters = []any{f}
	case []any:
		filters = f
	}
	for _, f := range filters {
		switch d.get(f) {
		case pdfName("FlateDecode"), pdfName("Fl"):
			data = inflate(data)
		case pdfName("ASCIIHexDecode"), pdfName("AHx"):
			data = decodeHex(bytes.TrimSuffix(bytes.TrimSpace(data), []byte(">")))
		case pdfName("ASCII85Decode"), pdfName("A85"):
			data = bytes.TrimSpace(data)
			data = bytes.TrimPrefix(data, []byte("<~"))
			data = bytes.TrimSuffix(data, []byte("~>"))
			out := make([]byte, len(data)*4/5+8)
			n, _, _ := ascii85.Decode(out, data, true)
			data = out[:n]
		default:
			return nil // images and exotic filters carry no text
		}
		if data == nil {
			return nil
		}
	}
	return data
}

func inflate(b []byte) []byte {
	if r, err := zlib.NewReader(bytes.NewReader(b)); err == nil {
		out, _ := io.ReadAll(r) // keep what decoded, even if the tail is damaged
		if len(out) > 0 {
			return out
		}
	}
	out, _ := io.ReadAll(flate.NewReader(bytes.NewReader(b)))
	if len(out) > 0 {
		return out
	}
	return nil
}

// pages returns page dictionaries in reading order, each with its inherited resources.
func (d *pdfDoc) pages() []pdfDict {
	var root pdfDict
	for _, n := range sortedKeys(d.objs) {
		if dict := d.dictOf(d.objs[n]); dict != nil && dict["Type"] == pdfName("Catalog") {
			root = dict
		}
	}
	var out []pdfDict
	seen := map[*pdfDict]bool{}
	var walk func(node pdfDict, res any, depth int)
	walk = func(node pdfDict, res any, depth int) {
		if node == nil || depth > 32 || seen[&node] {
			return
		}
		if r, ok := node["Resources"]; ok {
			res = r
		}
		if kids := d.arr(node["Kids"]); kids != nil {
			for _, k := range kids {
				walk(d.dictOf(k), res, depth+1)
			}
			return
		}
		if node["Type"] == pdfName("Page") || node["Contents"] != nil {
			p := pdfDict{}
			for k, v := range node {
				p[k] = v
			}
			p["Resources"] = res
			out = append(out, p)
		}
	}
	if root != nil {
		walk(d.dictOf(root["Pages"]), nil, 0)
	}
	if len(out) == 0 { // no usable page tree: take every page object in file order
		for _, n := range sortedKeys(d.objs) {
			if dict := d.dictOf(d.objs[n]); dict != nil && dict["Type"] == pdfName("Page") {
				out = append(out, dict)
			}
		}
	}
	return out
}

func sortedKeys(m map[int]any) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

// contents joins a page's content streams.
func (d *pdfDoc) contents(v any) []byte {
	var out []byte
	switch t := d.get(v).(type) {
	case *pdfStream:
		out = d.decode(t)
	case []any:
		for _, part := range t {
			if s, ok := d.get(part).(*pdfStream); ok {
				out = append(out, d.decode(s)...)
				out = append(out, '\n')
			}
		}
	}
	return out
}
