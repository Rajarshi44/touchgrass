// Package lang knows the languages job postings are written in and ask for.
package lang

import (
	"regexp"
	"strings"
	"unicode"
)

// languages a posting may ask for. English is left out: a posting that asks for it is
// nearly always written in it, and so is the CV.
var languages = []struct{ name, words string }{
	{"German", `german|deutsch\w*|niemieck\w*|allemand\w*|alem[áa]n|tedesc\w*|duits\w*`}, {"French", `french|fran[çc]ais\w*|francusk\w*|französisch\w*|francés|francese`}, {"Japanese", `japanese|日本語`},
	{"Spanish", `spanish|espa[ñn]ol\w*|hiszpańsk\w*|spanisch\w*`}, {"Dutch", `dutch|nederlands\w*`}, {"Italian", `italian\w*|włosk\w*|italienisch\w*`},
	{"Portuguese", `portuguese|portugu[êe]s\w*`}, {"Korean", `korean|한국어`}, {"Mandarin", `mandarin|chinese|中文|普通话`},
	{"Cantonese", `cantonese|廣東話`}, {"Catalan", `catalan|catal[àa]`}, {"Polish", `(?-i:Polish)|polsk\w*|polnisch\w*`}, {"Swedish", `swedish|svenska`},
	{"Danish", `danish|dansk`}, {"Norwegian", `norwegian|norsk`}, {"Finnish", `finnish|suome\w*`},
	{"Czech", `czech|[čc]e[šs]tin\w*`}, {"Hebrew", `hebrew`}, {"Arabic", `arabic`}, {"Turkish", `turkish|türkçe`},
	{"Russian", `russian|rosyjsk\w*|russisch\w*`}, {"Ukrainian", `ukrainian|ukraińsk\w*`}, {"Hindi", `hindi`}, {"Bengali", `bengali|bangla`},
	{"Tamil", `tamil`}, {"Telugu", `telugu`}, {"Marathi", `marathi`}, {"Kannada", `kannada`},
	{"Vietnamese", `vietnamese`}, {"Thai", `thai`}, {"Indonesian", `bahasa indonesia|indonesian`}, {"Greek", `greek`},
	{"Hungarian", `hungarian`}, {"Romanian", `romanian`},
}

// Names are the languages this package knows, without English.
var Names []string

// Res finds the name of each language of Names, in English and in the language itself.
var Res = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(languages))
	for i, l := range languages {
		var parts []string
		for _, w := range strings.Split(l.words, "|") {
			if r := []rune(w)[0]; r < 0x3000 { // scripts written without spaces have no word ends
				w = `(?:^|[^\pL])` + w + `(?:$|[^\pL])`
			}
			parts = append(parts, w)
		}
		out[i] = regexp.MustCompile(`(?i)` + strings.Join(parts, "|"))
	}
	return out
}()

func init() {
	for _, l := range languages {
		Names = append(Names, l.name)
	}
}

// The small words of a language are most of its words, and they hardly ever turn up in another.
var small = map[string]map[string]bool{}

func init() {
	for l, ws := range map[string]string{
		"English":    "the and of to in for with you we our is are your on will as be or that this",
		"German":     "und der die das wir mit für sie eine einen ist zu im auf dich du bei den dem von oder deine ihre unser ich habe bin mein meine meiner nicht als",
		"Dutch":      "en het een van je wij voor met bij ben op te dat zijn onze jouw als aan ook naar of wordt",
		"French":     "et les des vous nous une un pour dans avec est au aux sur le la du votre notre nos vos en",
		"Spanish":    "y los las para una un con el del nuestro tu en se por la de más como nuestros buscamos",
		"Portuguese": "e os as para uma um com você nossa não em do da dos das no na por mais como nosso",
		"Italian":    "e per il che una un con di della siamo nel lo gli le dei sei tuo nostro del alla",
		"Swedish":    "och att som för vi är med du en ett av på till har dig vår",
		"Danish":     "og at som for vi er med du en et af på til har dig vores",
		"Norwegian":  "og å som for vi er med du en et av på til har deg vår",
		"Polish":     "i w z na do się dla oraz jest nie jak lub ze pracy naszej o po od że są mam moje przez który której których jako",
		"Finnish":    "ja on ei sekä että olet meillä sinulla tai kanssa työ myös",
		"Czech":      "a v na se pro je nebo jako práce naše jsme zkušenosti ve",
		"Turkish":    "ve bir için ile bu olarak olan iş veya en",
		"Indonesian": "dan yang untuk dengan di dari kami anda dalam atau pada",
		"Romanian":   "și în de la cu pentru este un o sau din care ai",
	} {
		small[l] = map[string]bool{}
		for _, w := range strings.Fields(ws) {
			small[l][w] = true
		}
	}
}

// Of tells the language a text is written in, or "" when it can't be told.
func Of(text string) string {
	kana, han, hangul, letters := 0, 0, 0, 0
	other := map[string]int{}
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		letters++
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			kana++
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.Is(unicode.Hangul, r):
			hangul++
		case unicode.Is(unicode.Hebrew, r):
			other["Hebrew"]++
		case unicode.Is(unicode.Arabic, r):
			other["Arabic"]++
		case unicode.Is(unicode.Thai, r):
			other["Thai"]++
		case unicode.Is(unicode.Greek, r):
			other["Greek"]++
		case unicode.Is(unicode.Cyrillic, r):
			if strings.ContainsRune("іїєґІЇЄҐ", r) {
				other["Ukrainian"] += 20
			}
			other["Russian"]++
		}
	}
	if letters < 40 {
		return ""
	}
	most := func(n int) bool { return n*4 > letters } // tools keep their Latin names in every language
	switch {
	case most(kana+han) && kana*10 > han:
		return "Japanese"
	case most(han):
		return "Mandarin"
	case most(hangul):
		return "Korean"
	}
	best, n := "", 0
	for l, c := range other {
		if c > n {
			best, n = l, c
		}
	}
	if most(n) {
		return best
	}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	if len(words) < 25 {
		return ""
	}
	best, n = "", 0
	second := 0
	for l, set := range small {
		c := 0
		for _, w := range words {
			if set[w] {
				c++
			}
		}
		if c > n || c == n && l < best {
			best, n, second = l, c, max(second, n)
		} else if c > second {
			second = c
		}
	}
	if n*10 < len(words) || n < second+2 {
		return ""
	}
	return best
}
