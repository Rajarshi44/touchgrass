package filter

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/Rajarshi44/touchgrass/internal/config"
)

// rankWords say how high or in what capacity somebody works, not what the work is.
var rankWords = setOf("executive assistant manager associate specialist analyst officer coordinator consultant representative trainee intern internship apprentice lead head chief " +
	"director administrator supervisor operator agent advisor adviser partner expert professional technician staff member senior junior principal graduate entry level mid sr jr vp " +
	"of the and for in a an i ii iii remote part full time")

// workWords are words that name a line of work by themselves, with the words titles in it use.
var workWords = map[string]string{
	"marketing": "marketing", "sales": "sales", "finance": "financ", "financial": "financ", "accounts": "accounts|accounting|accountant", "accounting": "accounts|accounting|accountant",
	"accountant": "accounts|accounting|accountant", "accountants": "accounts|accounting|accountant", "audit": "audit", "auditor": "audit", "tax": "tax", "hr": "hr|human resources|people", "human": "hr|human resources|people",
	"recruiter": "recruit|talent acquisition", "recruitment": "recruit|talent acquisition", "recruiting": "recruit|talent acquisition", "talent": "recruit|talent", "data": "data", "product": "product",
	"project": "project", "design": "design", "designer": "design", "ux": "ux|ui|design", "ui": "ux|ui|design", "operations": "operations", "logistics": "logistics|supply chain", "supply": "supply chain|logistics",
	"procurement": "procurement|purchasing|buyer", "legal": "legal|counsel|lawyer", "lawyer": "legal|counsel|lawyer|attorney", "content": "content", "media": "media", "research": "research", "researcher": "research",
	"scientist": "scientist|science", "writer": "writer|writing|content", "copywriter": "copywrit|content", "editor": "editor", "teacher": "teacher|teaching", "tutor": "tutor", "nurse": "nurse|nursing", "banking": "bank",
	"insurance": "insurance", "seo": "seo", "brand": "brand", "communications": "communication", "retail": "retail|store", "security": "security", "support": "support", "qa": "qa|quality|test", "tester": "qa|quality|test",
	"administrative": "administrat|admin", "admin": "administrat|admin", "accountancy": "accounts|accounting|accountant",
}

// anywhere are work words found in every industry: "Clinical Data Manager" is not about data
// in general, so the word before it decides.
var anywhere = setOf("data research researcher project product operations support content media security scientist writer editor communications supply")

// industries are words before them that stand for a field by themselves, with its other names.
var industries = map[string]string{
	"clinical":     "clinical|study coordinator|study nurse|trial coordinator|klinische|studienkoordinat|recherche clinique|investigación clínica|ricerca clinica|pesquisa clínica|klinisch onderzoek|臨床",
	"construction": "construction|bauleiter|bauprojekt", "laboratory": "laboratory|labor", "lab": "laboratory|lab", "environmental": "environmental", "pharmacy": "pharmacy|pharmacist", "pharmaceutical": "pharma",
	"regulatory": "regulatory", "veterinary": "veterinar", "dental": "dental", "nuclear": "nuclear", "maritime": "maritime|marine", "aviation": "aviation|airport|airline", "automotive": "automotive",
	"agricultural": "agricultur|agronom", "hospitality": "hospitality|hotel", "event": "event", "events": "event", "biomedical": "biomedical", "epidemiology": "epidemiolog", "policy": "policy",
}

// colour words before a line of work do not change it: "Digital Product Manager".
var colour = setOf("technical digital global business general regional national customer client online new strategic creative visual big applied it web mobile cloud corporate commercial internal external growth core")

// Software is written about in many ways and languages; one title rarely has the same word as the next.
const softwareWords = "engineer|developer|programmer|software|sde|swe|full stack|full-stack|fullstack|frontend|front-end|backend|back-end|web development|devops|architect|エンジニア|開発|entwickler|développeur|ingénieur|desarrollador|ingenier|desenvolvedor|engenheir|开发|工程师|개발|엔지니어"

var (
	builds = regexp.MustCompile(`(?i)\b(developer|programmer|sde|swe|devops|software|coder)\b|エンジニア|開発|entwickler|développeur|desarrollador|desenvolvedor|工程师|개발|엔지니어`)
	smart  = regexp.MustCompile(`(?i)\b(ai|ml|machine learning|data|llm|nlp|deep learning|computer vision|genai)\b`)
	trades = regexp.MustCompile(`(?i)\b(civil|mechanical|chemical|structural|electrical|manufacturing|marine|mining|process|industrial|biomedical|aerospace|petroleum|environmental|sales|sound|audio|audit|field)\b`)
	titled sync.Map // roles joined with newlines -> []string
)

func setOf(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// TitleWords are the words one of which a job title must contain for the search: the user's
// own list, or else words taken from the roles they want. Nil = any title.
func TitleWords(s config.Search) []string {
	if len(s.IncludeKeywords) > 0 {
		if slices.Contains(s.IncludeKeywords, "*") {
			return nil
		}
		return s.IncludeKeywords
	}
	key := strings.Join(s.Roles, "\n")
	if v, ok := titled.Load(key); ok {
		return v.([]string)
	}
	var out []string
	add := func(words string) {
		for _, w := range strings.Split(words, "|") {
			if w != "" && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	for _, role := range s.Roles {
		add(roleWords(role))
	}
	titled.Store(key, out)
	return out
}

// InternTitle is what an internship in a role is called: "Marketing Executive" becomes "marketing intern".
func InternTitle(role string) string {
	var rest []string
	for _, w := range strings.Fields(strings.ToLower(role)) {
		if !rankWords[w] {
			rest = append(rest, w)
		}
	}
	if len(rest) == 0 {
		return role + " intern"
	}
	return strings.Join(rest, " ") + " intern"
}

func roleWords(role string) string {
	role = strings.ToLower(strings.TrimSpace(role))
	engineer := strings.Contains(role, "engineer") || strings.Contains(role, "architect")
	if builds.MatchString(role) || engineer && !trades.MatchString(role) {
		if smart.MatchString(role) {
			return softwareWords + "|machine learning|ai|ml|llm|data"
		}
		return softwareWords
	}
	var rest []string
	for _, w := range strings.FieldsFunc(role, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && r != '+' && r != '#'
	}) {
		if !rankWords[w] {
			rest = append(rest, w)
		}
	}
	var special, common []string
	narrow := true
	for _, w := range rest {
		switch {
		case anywhere[w]:
			common = append(common, w)
		case workWords[w] != "":
			narrow = false
		case !colour[w]:
			special = append(special, w)
		}
	}
	if narrow && len(special) > 0 && len(common) > 0 {
		var out []string
		for _, s := range special {
			if v := industries[s]; v != "" {
				out = append(out, v)
			}
		}
		if len(out) > 0 {
			return strings.Join(out, "|")
		}
		field := strings.Join(special, " ")
		for _, w := range common { // "medical writer" is also "medical writing"
			for _, v := range strings.Split(workWords[w], "|") {
				out = append(out, field+" "+v)
			}
		}
		return strings.Join(out, "|")
	}
	words := []string{}
	for _, w := range rest {
		if v := workWords[w]; v != "" {
			words = append(words, v)
		}
	}
	switch {
	case role == "business analyst":
		return "business analy|business intelligence"
	case len(rest) == 0:
		return role // "Executive Assistant"
	case len(words) > 0:
		return strings.Join(words, "|")
	case len(rest) == 1 && rest[0] != "business" && rest[0] != "office" && rest[0] != "general":
		return rest[0]
	case len(rest) == 1:
		return role
	}
	return strings.Join(rest[len(rest)-2:], " ")
}
