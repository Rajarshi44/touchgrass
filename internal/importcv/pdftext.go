package importcv

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ---------- fonts ----------

type cmapRange struct {
	lo, hi []byte
	dst    []byte   // UTF-16BE of lo, incremented across the range
	list   [][]byte // or one destination per code
}

type pdfFont struct {
	codeLens  []int             // code byte lengths from the codespace, longest first
	twoByte   bool              // composite font without a codespace: 2-byte codes
	uni       map[string]string // code bytes -> text (ToUnicode bfchar)
	ranges    []cmapRange
	enc       [256]string // simple fonts: byte -> text
	hasEnc    bool
	widths    map[int]float64 // code -> width in 1/1000 em
	dw        float64
	bold      bool
	drawn     bool // Type3: each glyph is a small drawing
	unmapped  int
	decodedOK int
}

// texBoldRe: LaTeX's own bold fonts say "BX" or "B" instead of "Bold" ("CMBX10", "SFBX1000", "CMSSBX10").
var texBoldRe = regexp.MustCompile(`(?:^|\+)(?:cm|sf|ec|la)(?:ss)?b(?:x|xti|xsl|csc)?\d+$`)

func (d *pdfDoc) loadFont(v any) *pdfFont {
	fd := d.dictOf(v)
	f := &pdfFont{uni: map[string]string{}, widths: map[int]float64{}, dw: 500}
	if fd == nil {
		f.setStandard()
		return f
	}
	base, _ := d.get(fd["BaseFont"]).(pdfName)
	lb := strings.ToLower(string(base))
	f.bold = strings.Contains(lb, "bold") || strings.Contains(lb, "black") || strings.Contains(lb, "heavy") || strings.Contains(lb, "semibold") || strings.HasSuffix(lb, ",b") || strings.Contains(lb, "-bd") || texBoldRe.MatchString(lb)
	subtype, _ := d.get(fd["Subtype"]).(pdfName)
	f.drawn = subtype == "Type3"
	if subtype == "Type0" {
		f.twoByte = true
		f.dw = 1000
		if desc := d.arr(fd["DescendantFonts"]); len(desc) > 0 {
			dd := d.dictOf(desc[0])
			if dw, ok := d.get(dd["DW"]).(float64); ok {
				f.dw = dw
			}
			f.readW(d, d.arr(dd["W"]))
		}
	} else {
		f.setStandard()
		first := int(d.num(fd["FirstChar"]))
		for i, w := range d.arr(fd["Widths"]) {
			f.widths[first+i] = d.num(w)
		}
		f.dw = 0
		if len(f.widths) == 0 {
			f.dw = 500
		}
		f.readEncoding(d, fd["Encoding"])
	}
	if s, ok := d.get(fd["ToUnicode"]).(*pdfStream); ok {
		f.readCMap(d.decode(s))
	}
	return f
}

func (f *pdfFont) readW(d *pdfDoc, w []any) {
	for i := 0; i < len(w); {
		start, ok := d.get(w[i]).(float64)
		if !ok || i+1 >= len(w) {
			return
		}
		if list, ok := d.get(w[i+1]).([]any); ok {
			for k, x := range list {
				f.widths[int(start)+k] = d.num(x)
			}
			i += 2
			continue
		}
		if i+2 >= len(w) {
			return
		}
		end, width := d.num(w[i+1]), d.num(w[i+2])
		for c := int(start); c <= int(end) && c-int(start) < 65536; c++ {
			f.widths[c] = width
		}
		i += 3
	}
}

func (f *pdfFont) setStandard() {
	for c := 32; c < 127; c++ {
		f.enc[c] = string(rune(c))
	}
	for c := 160; c < 256; c++ {
		f.enc[c] = string(rune(c))
	}
	f.enc[160] = " "
	for _, c := range []int{127, 129, 141, 143, 144, 157} { // unused in WinAnsi, where the PDF standard says: a bullet
		f.enc[c] = "•"
	}
	for c, s := range winAnsiHigh {
		f.enc[c] = s
	}
	f.hasEnc = true
}

func (f *pdfFont) readEncoding(d *pdfDoc, v any) {
	ed, ok := d.get(v).(pdfDict)
	if !ok {
		return // a named base encoding: the Latin default above covers the readable range
	}
	diffs := d.arr(ed["Differences"])
	code := 0
	for _, x := range diffs {
		switch t := d.get(x).(type) {
		case float64:
			code = int(t)
		case pdfName:
			if code >= 0 && code < 256 {
				f.enc[code] = glyphText(string(t))
			}
			code++
		}
	}
}

func (f *pdfFont) readCMap(b []byte) {
	if len(b) == 0 {
		return
	}
	l := &lexer{b: b}
	var stack []any
	mode := ""
	lens := map[int]bool{}
	for {
		v, err := l.value()
		if err != nil {
			break
		}
		op, isOp := v.(pdfOp)
		if !isOp {
			if mode != "" {
				stack = append(stack, v)
			}
			continue
		}
		switch op {
		case "begincodespacerange", "beginbfchar", "beginbfrange":
			mode, stack = string(op), nil
		case "endcodespacerange":
			for i := 0; i+1 < len(stack); i += 2 {
				if lo, ok := stack[i].(pdfString); ok && len(lo) > 0 {
					lens[len(lo)] = true
				}
			}
			mode = ""
		case "endbfchar":
			for i := 0; i+1 < len(stack); i += 2 {
				src, ok1 := stack[i].(pdfString)
				dst, ok2 := stack[i+1].(pdfString)
				if ok1 && ok2 {
					f.uni[string(src)] = utf16Text(dst)
				} else if ok1 {
					if n, ok := stack[i+1].(pdfName); ok {
						f.uni[string(src)] = glyphText(string(n))
					}
				}
			}
			mode = ""
		case "endbfrange":
			for i := 0; i+2 < len(stack); i += 3 {
				lo, ok1 := stack[i].(pdfString)
				hi, ok2 := stack[i+1].(pdfString)
				if !ok1 || !ok2 || len(lo) != len(hi) {
					continue
				}
				r := cmapRange{lo: lo, hi: hi}
				switch t := stack[i+2].(type) {
				case pdfString:
					r.dst = t
				case []any:
					for _, x := range t {
						s, _ := x.(pdfString)
						r.list = append(r.list, s)
					}
				}
				f.ranges = append(f.ranges, r)
			}
			mode = ""
		default:
			if mode != "" {
				stack = append(stack, v)
			}
		}
	}
	for n := range lens {
		f.codeLens = append(f.codeLens, n)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(f.codeLens)))
}

func utf16Text(b []byte) string {
	if len(b)%2 == 1 {
		b = append(b, 0)
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
	}
	return string(utf16.Decode(u))
}

func codeVal(b []byte) int {
	v := 0
	for _, c := range b {
		v = v<<8 | int(c)
	}
	return v
}

func (f *pdfFont) lookupRange(code []byte) (string, bool) {
	for _, r := range f.ranges {
		if len(r.lo) != len(code) {
			continue
		}
		c, lo, hi := codeVal(code), codeVal(r.lo), codeVal(r.hi)
		if c < lo || c > hi {
			continue
		}
		off := c - lo
		if r.list != nil {
			if off < len(r.list) {
				return utf16Text(r.list[off]), true
			}
			return "", false
		}
		dst := append([]byte(nil), r.dst...)
		// add off to the last two bytes of the destination
		if len(dst) >= 2 {
			v := int(dst[len(dst)-2])<<8 | int(dst[len(dst)-1])
			v += off
			dst[len(dst)-2], dst[len(dst)-1] = byte(v>>8), byte(v)
		} else if len(dst) == 1 {
			dst[0] += byte(off)
		}
		return utf16Text(dst), true
	}
	return "", false
}

type glyph struct {
	text  string
	width float64 // 1/1000 em
	space bool    // the single-byte code 32 (word spacing applies)
}

// decode splits a shown string into glyphs.
func (f *pdfFont) decode(s []byte) []glyph {
	var out []glyph
	for i := 0; i < len(s); {
		n := 1
		if len(f.codeLens) > 0 {
			n = f.codeLens[len(f.codeLens)-1]
			for _, l := range f.codeLens {
				if i+l > len(s) {
					continue
				}
				if _, ok := f.uni[string(s[i:i+l])]; ok {
					n = l
					break
				}
				if _, ok := f.lookupRange(s[i : i+l]); ok {
					n = l
					break
				}
			}
		} else if f.twoByte {
			n = 2
		}
		if i+n > len(s) {
			n = len(s) - i
		}
		code := s[i : i+n]
		i += n
		g := glyph{width: f.dw}
		if w, ok := f.widths[codeVal(code)]; ok {
			g.width = w
		}
		if t, ok := f.uni[string(code)]; ok {
			g.text = t
		} else if t, ok := f.lookupRange(code); ok {
			g.text = t
		} else if n == 1 && f.hasEnc {
			g.text = f.enc[code[0]]
		}
		if n == 1 && code[0] == 32 {
			g.space = true
		}
		if g.text == "" && !(n == 1 && code[0] < 32) {
			f.unmapped++
		} else {
			f.decodedOK++
		}
		out = append(out, g)
	}
	return out
}

var winAnsiHigh = map[int]string{
	0x80: "€", 0x82: "‚", 0x83: "ƒ", 0x84: "„", 0x85: "…", 0x86: "†", 0x87: "‡", 0x88: "ˆ", 0x89: "‰",
	0x8A: "Š", 0x8B: "‹", 0x8C: "Œ", 0x8E: "Ž", 0x91: "‘", 0x92: "’", 0x93: "“", 0x94: "”", 0x95: "•",
	0x96: "–", 0x97: "—", 0x98: "˜", 0x99: "™", 0x9A: "š", 0x9B: "›", 0x9C: "œ", 0x9E: "ž", 0x9F: "Ÿ",
}

var glyphNames = map[string]string{
	"space": " ", "exclam": "!", "quotedbl": "\"", "numbersign": "#", "dollar": "$", "percent": "%",
	"ampersand": "&", "quotesingle": "'", "parenleft": "(", "parenright": ")", "asterisk": "*", "plus": "+",
	"comma": ",", "hyphen": "-", "minus": "-", "period": ".", "slash": "/", "zero": "0", "one": "1", "two": "2",
	"three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "colon": ":",
	"semicolon": ";", "less": "<", "equal": "=", "greater": ">", "question": "?", "at": "@",
	"bracketleft": "[", "backslash": "\\", "bracketright": "]", "asciicircum": "^", "underscore": "_",
	"grave": "`", "quoteleft": "‘", "quoteright": "’", "braceleft": "{", "bar": "|", "braceright": "}",
	"asciitilde": "~", "bullet": "•", "endash": "–", "emdash": "—", "quotedblleft": "“", "quotedblright": "”",
	"quotesinglbase": "‚", "quotedblbase": "„", "ellipsis": "…", "fi": "fi", "fl": "fl", "ff": "ff", "ffi": "ffi",
	"ffl": "ffl", "copyright": "©", "registered": "®", "trademark": "™", "degree": "°", "periodcentered": "·",
	"middot": "·", "nbspace": " ", "nonbreakingspace": " ", "section": "§", "paragraph": "¶", "dagger": "†",
	"daggerdbl": "‡", "euro": "€", "sterling": "£", "yen": "¥", "cent": "¢", "rupee": "₹", "plusminus": "±",
	"multiply": "×", "divide": "÷", "arrowright": "→", "arrowleft": "←", "dotlessi": "ı", "germandbls": "ß",
	"ae": "æ", "AE": "Æ", "oe": "œ", "OE": "Œ", "oslash": "ø", "Oslash": "Ø", "aring": "å", "Aring": "Å",
	"ccedilla": "ç", "Ccedilla": "Ç", "eacute": "é", "Eacute": "É", "egrave": "è", "agrave": "à",
	"aacute": "á", "iacute": "í", "oacute": "ó", "uacute": "ú", "ntilde": "ñ", "udieresis": "ü",
	"odieresis": "ö", "adieresis": "ä", "Udieresis": "Ü", "Odieresis": "Ö", "Adieresis": "Ä",
	"circumflex": "ˆ", "tilde": "˜", "acute": "´", "dieresis": "¨", "macron": "¯", "cedilla": "¸",
	"checkmark": "✓", "a3": "→", "a20": "✔", "a71": "●", "a110": "■", "uni2022": "•",
}

func glyphText(name string) string {
	if i := strings.IndexByte(name, '.'); i > 0 { // "a.sc", "one.oldstyle"
		name = name[:i]
	}
	if t, ok := glyphNames[name]; ok {
		return t
	}
	if utf8.RuneCountInString(name) == 1 {
		return name
	}
	if strings.HasPrefix(name, "uni") && len(name) >= 7 {
		var out []rune
		for k := 3; k+4 <= len(name); k += 4 {
			v, err := strconv.ParseUint(name[k:k+4], 16, 32)
			if err != nil {
				return ""
			}
			out = append(out, rune(v))
		}
		return string(out)
	}
	if strings.HasPrefix(name, "u") && len(name) >= 5 && len(name) <= 7 {
		if v, err := strconv.ParseUint(name[1:], 16, 32); err == nil {
			return string(rune(v))
		}
	}
	return ""
}

// ---------- content streams ----------

type matrix [6]float64

var identity = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4], m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

// frag is a run of text placed on the page.
type frag struct {
	x0, x1, y float64
	size      float64
	bold      bool
	text      string
}

type textState struct {
	font           *pdfFont
	size           float64
	tc, tw, th, tl float64
	rise           float64
}

type pageReader struct {
	doc   *pdfDoc
	fonts map[string]*pdfFont
	frags []frag
	all   []*pdfFont
	cur   int // index of the fragment being extended, -1 for none
	depth int
	path  *box   // the shape being drawn
	dots  []frag // small filled shapes: list bullets, when text follows them
}

type box struct{ x0, y0, x1, y1 float64 }

func (pr *pageReader) point(x, y float64, ctm matrix) {
	x, y = x*ctm[0]+y*ctm[2]+ctm[4], x*ctm[1]+y*ctm[3]+ctm[5]
	if pr.path == nil {
		pr.path = &box{x, y, x, y}
		return
	}
	b := pr.path
	b.x0, b.y0, b.x1, b.y1 = min(b.x0, x), min(b.y0, y), max(b.x1, x), max(b.y1, y)
}

// fill ends a shape. Browsers draw the bullets of a list as small round shapes, not as text.
func (pr *pageReader) fill() {
	if b := pr.path; b != nil {
		if w, h := b.x1-b.x0, b.y1-b.y0; w >= 1 && w <= 6 && h >= w*0.8 && h <= w*1.25 {
			pr.dots = append(pr.dots, frag{x0: b.x0, x1: b.x1, y: (b.y0+b.y1)/2 - 0.9*w, size: 3 * w, text: "•"})
		}
	}
	pr.path = nil
}

// bullets keeps the small shapes that stand alone in front of a line of text.
func (pr *pageReader) bullets() []frag {
	var out []frag
	for _, d := range pr.dots {
		after, before := false, false
		for _, f := range pr.frags {
			if strings.TrimSpace(f.text) == "" || math.Abs(f.y-d.y) > f.size*0.4 {
				continue
			}
			before = before || f.x0 < d.x0 && f.x1 > d.x0-3*f.size
			after = after || f.x0 >= d.x1 && f.x0 < d.x1+3*f.size
		}
		if after && !before {
			out = append(out, d)
		}
	}
	return out
}

func (d *pdfDoc) pageText(page pdfDict) ([]frag, []*pdfFont) {
	pr := &pageReader{doc: d, fonts: map[string]*pdfFont{}, cur: -1}
	pr.run(d.contents(page["Contents"]), d.dictOf(page["Resources"]), identity)
	return append(pr.frags, pr.bullets()...), pr.all
}

func (pr *pageReader) font(res pdfDict, name string) *pdfFont {
	fonts := pr.doc.dictOf(res["Font"])
	ref := fonts[pdfName(name)]
	key := name
	if r, ok := ref.(pdfRef); ok {
		key = "#" + strconv.Itoa(r.num)
	}
	if f, ok := pr.fonts[key]; ok {
		return f
	}
	f := pr.doc.loadFont(ref)
	pr.fonts[key] = f
	pr.all = append(pr.all, f)
	return f
}

func (pr *pageReader) run(content []byte, res pdfDict, ctm matrix) {
	if pr.depth > 6 || len(content) == 0 {
		return
	}
	pr.depth++
	defer func() { pr.depth-- }()
	l := &lexer{b: content}
	var args []any
	var stack []matrix
	ts := textState{th: 1, size: 10}
	tm, tlm := identity, identity
	num := func(i int) float64 {
		if i < len(args) {
			f, _ := args[i].(float64)
			return f
		}
		return 0
	}
	show := func(items []any) {
		if ts.font == nil {
			ts.font = pr.font(res, "")
		}
		for _, it := range items {
			switch t := it.(type) {
			case pdfString:
				for _, g := range ts.font.decode(t) {
					trm := matrix{ts.size * ts.th, 0, 0, ts.size, 0, ts.rise}.mul(tm).mul(ctm)
					adv := g.width/1000*ts.size + ts.tc
					if g.space {
						adv += ts.tw
					}
					adv *= ts.th
					pr.place(g.text, trm, matrix{1, 0, 0, 1, adv, 0}.mul(tm).mul(ctm), ts)
					tm = matrix{1, 0, 0, 1, adv, 0}.mul(tm)
				}
			case float64:
				adv := -t / 1000 * ts.size * ts.th
				if t < -180 { // a wide kerning gap is how many PDFs write a space
					pr.gap()
				}
				tm = matrix{1, 0, 0, 1, adv, 0}.mul(tm)
			}
		}
	}
	for {
		v, err := l.value()
		if err != nil {
			break
		}
		op, ok := v.(pdfOp)
		if !ok {
			args = append(args, v)
			continue
		}
		switch op {
		case "q":
			stack = append(stack, ctm)
		case "Q":
			if n := len(stack); n > 0 {
				ctm, stack = stack[n-1], stack[:n-1]
			}
		case "cm":
			ctm = matrix{num(0), num(1), num(2), num(3), num(4), num(5)}.mul(ctm)
		case "BT":
			tm, tlm = identity, identity
		case "Tf":
			if len(args) >= 2 {
				name, _ := args[0].(pdfName)
				ts.font = pr.font(res, string(name))
				ts.size = num(1)
			}
		case "Tc":
			ts.tc = num(0)
		case "Tw":
			ts.tw = num(0)
		case "Tz":
			ts.th = num(0) / 100
		case "TL":
			ts.tl = num(0)
		case "Ts":
			ts.rise = num(0)
		case "Td":
			tlm = matrix{1, 0, 0, 1, num(0), num(1)}.mul(tlm)
			tm = tlm
		case "TD":
			ts.tl = -num(1)
			tlm = matrix{1, 0, 0, 1, num(0), num(1)}.mul(tlm)
			tm = tlm
		case "Tm":
			tlm = matrix{num(0), num(1), num(2), num(3), num(4), num(5)}
			tm = tlm
		case "T*":
			tlm = matrix{1, 0, 0, 1, 0, -ts.tl}.mul(tlm)
			tm = tlm
		case "Tj":
			show(args)
		case "TJ":
			if len(args) > 0 {
				if a, ok := args[0].([]any); ok {
					show(a)
				}
			}
		case "'":
			tlm = matrix{1, 0, 0, 1, 0, -ts.tl}.mul(tlm)
			tm = tlm
			show(args)
		case "\"":
			ts.tw, ts.tc = num(0), num(1)
			tlm = matrix{1, 0, 0, 1, 0, -ts.tl}.mul(tlm)
			tm = tlm
			if len(args) > 2 {
				show(args[2:])
			}
		case "Do":
			if len(args) > 0 {
				name, _ := args[0].(pdfName)
				xo := pr.doc.dictOf(res["XObject"])
				if s, ok := pr.doc.get(xo[name]).(*pdfStream); ok && s.dict["Subtype"] == pdfName("Form") {
					m := identity
					if a := pr.doc.arr(s.dict["Matrix"]); len(a) == 6 {
						for i := range m {
							m[i] = pr.doc.num(a[i])
						}
					}
					sub := res
					if r := pr.doc.dictOf(s.dict["Resources"]); r != nil {
						sub = r
					}
					pr.cur = -1
					pr.run(pr.doc.decode(s), sub, m.mul(ctm))
					pr.cur = -1
				}
			}
		case "m", "l":
			pr.point(num(0), num(1), ctm)
		case "c":
			pr.point(num(0), num(1), ctm)
			pr.point(num(2), num(3), ctm)
			pr.point(num(4), num(5), ctm)
		case "v", "y":
			pr.point(num(0), num(1), ctm)
			pr.point(num(2), num(3), ctm)
		case "re":
			pr.point(num(0), num(1), ctm)
			pr.point(num(0)+num(2), num(1)+num(3), ctm)
		case "f", "F", "f*", "B", "B*", "b", "b*":
			pr.fill()
		case "n", "S", "s":
			pr.path = nil
		case "BI": // inline image: skip its binary data
			if k := indexEI(content, l.i); k > 0 {
				l.i = k
			}
		}
		args = args[:0]
	}
}

func indexEI(b []byte, from int) int {
	for i := from; i+2 < len(b); i++ {
		if b[i] == 'E' && b[i+1] == 'I' && isWS(b[i-1]) && (i+2 == len(b) || isWS(b[i+2])) {
			return i + 2
		}
	}
	return -1
}

// place appends one glyph, extending the current fragment when it continues on the same line.
func (pr *pageReader) place(text string, trm, end matrix, ts textState) {
	x, y := trm[4], trm[5]
	size := math.Hypot(trm[2], trm[3])
	if size < 0.5 {
		size = math.Abs(ts.size)
	}
	if text == "" {
		if ts.font != nil && ts.font.drawn && end[4]-x < 10 { // LaTeX draws some list bullets with a font that has no text
			pr.dots = append(pr.dots, frag{x0: x, x1: end[4], y: y, size: 5, text: "•"})
		}
		return
	}
	bold := ts.font != nil && ts.font.bold
	if pr.cur >= 0 && pr.extend(text, x, y, size, bold, end[4]) {
		return
	}
	pr.frags = append(pr.frags, frag{x0: x, x1: end[4], y: y, size: size, bold: bold, text: text})
	pr.cur = len(pr.frags) - 1
}

func (pr *pageReader) extend(text string, x, y, size float64, bold bool, x1 float64) bool {
	c := &pr.frags[pr.cur]
	if math.Abs(c.y-y) < size*0.3 && x >= c.x1-size*0.5 && x-c.x1 < size*1.2 && c.bold == bold {
		if x-c.x1 > size*0.18 && !strings.HasSuffix(c.text, " ") && text != " " {
			c.text += " "
		}
		c.text += text
		c.x1 = x1
		// A small bullet glyph must not set the size of the text that follows it.
		c.size = math.Max(c.size, size)
		return true
	}
	return false
}

func (pr *pageReader) gap() {
	if pr.cur >= 0 && !strings.HasSuffix(pr.frags[pr.cur].text, " ") {
		pr.frags[pr.cur].text += " "
	}
}
