package eligible

import (
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/lang"
)

var (
	// "polish" and the like are also ordinary words, so a language counts only beside a word about speaking it.
	skillRe  = regexp.MustCompile(`(?i)fluen|proficien|native|business[- ]level|conversational|working knowledge|mother tongue|speak|spoken|written|language|JLPT|\bN[1-5]\b|\b[ABC][12]\b|flie(?:ß|ss)end|verhandlungssicher|kenntnisse|sprach|courant|ma[îi]trise|beheers|vloeiend|\btaal\b|idioma|fluente|lingual|\bin word? and|\bable to\b.{0,60}\bin\b|(?:meetings?|conversations?|communicat\w+|calls)\b.{0,20}\bin\b|ビジネスレベル|流暢|会話|能力試験|znajomoś\pL+|język\pL*|biegł\pL+`)
	softRe   = regexp.MustCompile(`(?i)\bplus\b|nice[- ]to[- ]have|advantage|\basset\b|bonus|prefer|ideal|desirable|not (?:required|necessary|needed|mandatory)|no \w+ (?:required|needed|necessary)|optional|beneficial|welcome|helpful|von vorteil|wünschenswert|un atout|serait un plus|mile widzian\pL+|atut\pL*|尚可|歓迎|不要|不問`)
	mustRe   = regexp.MustCompile(`(?i)\bmandatory\b|\brequired\b|\bmust\b|\bessential\b|\bfluent\b|zwingend|vorausgesetzt|obligatoire|obligatori|vereist|wymagan\pL+|必須`)
	clauseRe = regexp.MustCompile(`(?i)[,;]| but | while | aber `)
	cefrRe   = regexp.MustCompile(`\b([ABC][12])\b`)
	jlptRe   = regexp.MustCompile(`\bN([1-5])\b`)
	lineRe   = regexp.MustCompile(`[.!?;](?:\s|$)|\n|。`)
)

var (
	multiRe = regexp.MustCompile(`(?i)lingual`)
	codeRe  = regexp.MustCompile(`\b(?:NL|FR|DE|ES|IT|PT|JA|PL|SV)\b`)
	codes   = map[string]string{"NL": "Dutch", "FR": "French", "DE": "German", "ES": "Spanish", "IT": "Italian", "PT": "Portuguese", "JA": "Japanese", "PL": "Polish", "SV": "Swedish"}
)

// level reads a stated language level as 1 (A1, N5) to 6 (C2). 0 = none stated.
func level(s string) int {
	if m := cefrRe.FindString(s); m != "" {
		return int(m[0]-'A')*2 + int(m[1]-'0')
	}
	if m := jlptRe.FindStringSubmatch(s); m != nil {
		return 6 - int(m[1][0]-'0') // N1 is about C1, N5 about A1
	}
	return 0
}

var levelWords = []struct {
	re         *regexp.Regexp
	need, have int
}{
	{regexp.MustCompile(`(?i)\bnative\b|mother tongue|first language|bilingual|muttersprach|langue maternelle|ojczyst`), 6, 6},
	{regexp.MustCompile(`(?i)business[- ]level|professional|negotiation|verhandlungssicher|\badvanced\b|\bexcellent\b|zaawansowan`), 5, 5},
	{regexp.MustCompile(`(?i)fluen|flie(?:ß|ss)end|courant|vloeiend|fluid[oa]|biegł|very good|sehr gut|bardzo dobr`), 4, 5},
	{regexp.MustCompile(`(?i)conversational|komunikatywn`), 2, 3},
	{regexp.MustCompile(`(?i)intermediate|\bgood\b|\bgut\w*`), 3, 3},
	{regexp.MustCompile(`(?i)\bbasic\b|beginner|elementary|grundkenntnis|podstawow|\bnotions\b`), 1, 2},
}

// levelSaid is level, or what words such as "fluent" stand for.
func levelSaid(s string, need bool) int {
	if n := level(s); n > 0 {
		return n
	}
	for _, w := range levelWords {
		if w.re.MatchString(s) {
			if need {
				return w.need
			}
			return w.have
		}
	}
	return 0
}

// languageGaps finds languages the posting requires and the CV does not show at that level. It
// never rules a job out: the person may speak it and simply not have written it down.
func languageGaps(posting, cv string) []Finding {
	if strings.TrimSpace(cv) == "" {
		return nil
	}
	var out []Finding
	done := map[string]bool{}
	cvLines := lineRe.Split(cv, -1)
	for _, s := range lineRe.Split(posting, -1) {
		if softRe.MatchString(s) { // "English is a plus, fluent German is mandatory": only what is a must
			var must []string
			for _, c := range clauseRe.Split(s, -1) {
				if mustRe.MatchString(c) && !softRe.MatchString(c) {
					must = append(must, c)
				}
			}
			s = strings.Join(must, ",")
		}
		if multiRe.MatchString(s) { // "Trilingual: NL/FR/EN"
			s = codeRe.ReplaceAllStringFunc(s, func(c string) string { return codes[c] })
		}
		if !skillRe.MatchString(s) {
			continue
		}
		var gaps []Finding
		met := false
		for i, name := range lang.Names {
			if !lang.Res[i].MatchString(s) {
				continue
			}
			need, shown, have := levelSaid(s, true), false, 0
			for _, c := range cvLines {
				if lang.Res[i].MatchString(c) {
					shown = true
					for _, part := range strings.FieldsFunc(c, func(r rune) bool { return r == ',' || r == '|' || r == '·' }) {
						if lang.Res[i].MatchString(part) {
							have = max(have, levelSaid(part, false))
						}
					}
				}
			}
			switch {
			case !shown:
				gaps = append(gaps, Finding{"language", false, "The posting asks for " + name + " and your CV does not mention it. If you speak it, add it with your level.", clean(s)})
			case need > 0 && have > 0 && have < need:
				gaps = append(gaps, Finding{"language", false, "The posting asks for a higher level of " + name + " than your CV states.", clean(s)})
			default:
				met = true
			}
		}
		if met && regexp.MustCompile(`(?i)\bor\b|\boder\b|\bou\b`).MatchString(s) {
			continue // "French or German": one of them is enough
		}
		if len(gaps) > 0 && regexp.MustCompile(`(?i)\benglish (?:or|and/or)\b|\bor english\b`).MatchString(s) {
			continue
		}
		for _, g := range gaps {
			if !done[g.Why] {
				done[g.Why] = true
				out = append(out, g)
			}
		}
	}
	return out
}
