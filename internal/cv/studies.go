package cv

import (
	"regexp"
	"strings"
)

// Study is the newest school or university of a CV. A part that can't be told is empty.
type Study struct{ School, Degree, Subject, From, To string }

var (
	studySection = regexp.MustCompile(`(?i)^#+\s*(education|academic (background|history)|qualifications|studies|ausbildung|bildung(sweg)?|studium|formation|formaci[óo]n|educaci[óo]n|opleiding(en)?|istruzione|formazione|forma[çc][ãa]o|educa[çc][ãa]o|wykszta[łl]cenie|utbildning|uddannelse|utdanning|学歴)\b`)
	schoolName   = regexp.MustCompile(`(?i)universit|college|institut|academy|polytechnic|\bschool\b|hochschule|akademie|[ée]cole|politecnic|escuela|escola|uniwersytet|högskola|høgskole|大学|\b(IIT|NIT|MIT|IIIT)\b`)
	degreeName   = regexp.MustCompile(`(?i)^(b\.? ?(sc|tech|e|eng|a|s|com|ba|ed)\b\.?|m\.? ?(sc|tech|e|eng|a|s|com|ba|phil|ed)\b\.?|ph\.? ?d\b\.?|bachelor(['’]?s)?( of [\p{L}]+)?( degree)?|master(['’]?s)?( of [\p{L}]+)?( degree)?|doctorate|diploma|licence|licenciatura|diplom)(\s*\(hons?\.?\))?`)
	studyYear    = regexp.MustCompile(`\b(19|20)\d\d\b`)
	studyMarks   = regexp.MustCompile(`[*_` + "`" + `]+`)
	studySplit   = regexp.MustCompile(`\s+[|–—·-]\s+|,\s+|\t+|\s{3,}`)
	onlyDates    = regexp.MustCompile(`(?i)^[\W\d]*((jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*|present|expected|now|[\W\d])*$`)
)

// Studies reads the first entry of the education section. ok is false when it names no school.
func Studies(md string) (Study, bool) {
	var s Study
	in := false
	years := []string{}
	for _, line := range strings.Split(md, "\n") {
		l := strings.TrimSpace(studyMarks.ReplaceAllString(line, ""))
		if strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "## ") {
			if in {
				break
			}
			in = studySection.MatchString(l)
			continue
		}
		if !in || l == "" {
			continue
		}
		l = strings.TrimSpace(bulletRe.ReplaceAllString(strings.TrimLeft(l, "# "), ""))
		other := false
		for _, part := range studySplit.Split(l, -1) {
			part = strings.TrimSpace(part)
			switch deg := degreeName.FindString(part); {
			case part == "" || onlyDates.MatchString(part):
			case deg != "" && s.Degree != "", schoolName.MatchString(part) && s.School != "" && deg == "":
				other = true // the next entry begins
			case deg != "":
				s.Degree = strings.TrimSpace(deg)
				rest := strings.TrimSpace(strings.TrimPrefix(part, deg))
				if i := strings.Index(strings.ToLower(rest), " at "); i > 0 {
					rest = rest[:i]
				}
				s.Subject = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rest, "in "), "of "))
			case schoolName.MatchString(part):
				s.School = strings.TrimSpace(studyYear.ReplaceAllString(part, ""))
			}
			if other {
				break
			}
		}
		if other {
			break
		}
		if len(years) == 0 {
			years = studyYear.FindAllString(l, -1)
		}
		if s.School != "" && s.Degree != "" && len(years) > 0 {
			break
		}
	}
	switch len(years) {
	case 1:
		s.To = years[0]
	case 2:
		s.From, s.To = years[0], years[1]
	}
	return s, s.School != ""
}
