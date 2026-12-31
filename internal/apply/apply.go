// Package apply fills in and submits job application forms in touchgrass's browser.
//
// It plans every answer before anything is typed: details come from the
// user's settings, files are their CV and cover letter, and open questions are
// answered from their CV only. Anything it cannot answer truthfully goes back
// to the user. It never solves CAPTCHAs, never types passwords and never
// creates accounts: those pages are handed to the user in a visible window.
package apply

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/browser"
	"github.com/Rajarshi44/touchgrass/internal/places"
)

//go:embed form.js
var formJS string

// Field is one question on the page, as the form reader saw it.
type Field struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`                  // text, email, tel, url, number, date, textarea, select, combobox, radio, checkbox, checkboxes, file
	Digits   bool     `json:"digits,omitempty"`      // the page wants only digits
	Shows    string   `json:"placeholder,omitempty"` // the grey example in the empty field
	Label    string   `json:"label"`
	Nth      int      `json:"nth,omitempty"`     // the same question again on this page, as in the second block of a work history
	Error    string   `json:"error,omitempty"`   // what the site says is wrong with it
	Blocked  string   `json:"blocked,omitempty"` // why the browser does not let the form go
	Name     string   `json:"name,omitempty"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
	Value    string   `json:"value,omitempty"`
	Accept   string   `json:"accept,omitempty"` // the kinds of file it takes
	Max      int      `json:"max,omitempty"`    // the most characters the field takes
	Hint     string   `json:"hint,omitempty"`   // the small print under the field
	Prefix   string   `json:"prefix,omitempty"` // the calling code printed beside it
	Auto     string   `json:"auto,omitempty"`   // what the page tells browsers belongs here (autocomplete)
}

// Page is what the form reader found.
type Page struct {
	URL          string   `json:"url"`
	Title        string   `json:"title"`
	Fields       []Field  `json:"fields"`
	Captcha      bool     `json:"captcha"`
	Login        bool     `json:"login"`
	Errors       []string `json:"errors"`
	Submit       bool     `json:"submit"`
	Next         bool     `json:"next"`
	Apply        bool     `json:"apply"`
	Confirmation bool     `json:"confirmation"`
	Broken       bool     `json:"broken"`  // the site shows an error of its own
	Code         bool     `json:"code"`    // it wants a code it sent by email
	Closed       bool     `json:"closed"`  // the job takes no more applications
	Already      bool     `json:"already"` // the site has an earlier application
	Turned       bool     `json:"turned"`  // the site said no
	Refused      bool     `json:"refused"` // it says that nothing was sent, and what to correct
	Lone         bool     `json:"lone"`    // its only button is not known to be the last one: "Proceed to confirmation"
	Busy         bool     `json:"busy"`    // Submit is switched off while something loads
	Frame        string   `json:"frame"`   // the biggest frame on the page, where an embedded form lives
	Text         string   `json:"text"`
}

// Answer is one planned answer.
type Answer struct {
	Field
	Key    string `json:"key,omitempty"` // what touchgrass thinks the question is: email, sponsorship, …
	Answer string `json:"answer"`        // the value to enter (a file path for files)
	Source string `json:"source"`        // profile, settings, saved answer, remembered, cv (AI), file, you, skipped
	// Evidence is the line of the CV an AI-drafted answer rests on; empty when none was found.
	Evidence string `json:"evidence,omitempty"`
	Worded   bool   `json:"worded,omitempty"` // an AI's choice that nothing proves: never sent before the user read it
	Need     string `json:"need,omitempty"`   // why the user has to answer it; empty when answered
	Failed   string `json:"failed,omitempty"` // why filling it failed
	New      bool   `json:"new,omitempty"`    // it stood on a later page, so the user has not seen it yet
}

// Question is an open question for the AI, answered only from the CV.
type Question struct {
	ID       string   `json:"id"`
	Label    string   `json:"question"`
	Kind     string   `json:"kind"`
	Options  []string `json:"options,omitempty"`
	Required bool     `json:"required"`
	Limit    string   `json:"limit,omitempty"` // "at most 400 characters"
}

// Profile is everything the planner may use.
type Profile struct {
	FirstName, LastName, FullName, Email, Phone string
	Location, City, Country                     string
	LinkedIn, GitHub, Website                   string
	School, Degree, Graduation                  string
	Major, EduFrom                              string // the subject and the first year, as the CV has them
	CurrentCompany, CurrentTitle                string
	Authorized                                  []string // countries the user may already work in
	NeedsSponsorship                            bool     // elsewhere
	Salary, AvailableFrom, HowHeard, Pronouns   string
	Relocate, AcceptNotices                     bool
	Answers                                     map[string]string // the user's own answers, keyed by words in the question
	Facts                                       map[string]string // the user's answers to Topics, by key
	WorkedHere                                  bool              // the CV names this company, so "never worked here" can't be assumed
	AppliedHere                                 bool              // touchgrass knows of an earlier application to this company
	JobCountry                                  string
	wholePhone                                  string // with its calling code, while Phone fits the form
	Jobs                                        []Job  // the work history, as the CV has it
	Resume, CoverFile, CoverText                string
	Ask                                         func(ctx context.Context, qs []Question) (map[string]Draft, error) // nil: no AI
}

// Draft is an AI-drafted answer and the CV line it rests on.
type Draft struct {
	Answer   string
	Evidence string
	Worded   bool // the AI chose words or an option that nothing proves: the user reads it first
}

// fits says whether a stored answer can be given to this field: for a question
// with options it must be one of them.
func fits(f Field, answer string) bool {
	if len(f.Options) == 0 || answer == "" || f.Kind == "checkboxes" {
		return true
	}
	for _, o := range f.Options {
		if strings.EqualFold(strings.TrimSpace(o), strings.TrimSpace(answer)) {
			return true
		}
	}
	return false
}

// ---------- recognising questions ----------

type rule struct {
	key string
	re  *regexp.Regexp
	not *regexp.Regexp // the same words asking something else
}

var coverRe = regexp.MustCompile(`(?i)cover[ _-]?letter|motivation(al)? letter|lettre d.{0,3}(motivation|accompagnement)|anschreiben|motivationsschreiben|carta de (apresenta|presenta|motiva)|lettera (di|motivazionale)|motivatiebrief`)

// referee are the words over a block about another person: a referee, or somebody to call.
const referee = `\breferees?\b|\breferences?\b|emergency contact|in case of emergency|next of kin|\bguardian\b|referenz(en|geber|person)|notfallkontakt|r[ée]f[ée]rent|r[ée]f[ée]rences professionnelles|personnes? [àa] contacter|\breferencias?\b|contacto de emergencia|refer[êe]ncias|\breferenti\b|\breferenties\b|noodcontact|osoba do kontaktu|推薦者|緊急連絡先`

var aboutReferee = regexp.MustCompile(`(?i)` + referee)

// A name, address or number of another person is never the user's own.
var someoneElse = regexp.MustCompile(`(?i)\breferr|` + referee + `|\breferences?\b|\bemployee\b|manager|person who|emergency|supervisor|relationship|\bpessoa\b|indicou|recommand|empfohlen`)

var notLink = regexp.MustCompile(`(?i)password|what else|not (reflected|shown|mentioned)|portfolio (compan|manage|of (companies|clients|products))|compan(y|ies).{0,12}portfolio`)

// privacyWords are privacy notices and consents in other languages.
const privacyWords = `datenschutz|einwillig|\bich (?:stimme|akzeptiere|willige)\b|confidentialit|protection des donn[ée]es|\bj['’]accepte|je consens|privacidad|protecci[óo]n de datos|\bacepto\b|\bconsiento\b|` +
	`personvern|jeg aksepterer|eg aksepterer|jag godk[äa]nner|jeg accepterer|hyv[äa]ksyn|tietosuoja|privacidade|prote[çc][ãa]o de dados|\baceito\b|\bconcordo\b|riservatezza|trattamento dei dati|\bacconsento\b|\baccetto\b|persoonsgegevens|ga akkoord|toestemming|prywatno[śs]c|danych osobowych|` +
	`wyra[żz]am zgod|integritetspolicy|samtycke|samtykke|personuppgifter|persondata|personopplysninger|個人情報|プライバシー|同意|개인정보|隐私`

// readings is how a name is said in Japanese. The Latin letters are no answer to that.
var readings = regexp.MustCompile(`(?i)カナ|かな|ふりがな|フリガナ|furigana|katakana|hiragana`)

// The right to work, and the need for a permit, in other languages. The two are opposites, so
// "Benötigen Sie eine Arbeitserlaubnis?" is never read as "Haben Sie eine Arbeitserlaubnis?".
const (
	workAbroad = `permiso (para|de) trabaj\w*|autorizad\w* (para|a) trabajar|arbeitserlaubnis|(darfst du|d[üu]rfen sie|berechtigt)[^?]{0,60}\barbeiten|autoris[ée]\w* [àa] travailler|droit de travailler|permis de travail|` +
		`\bmag (je|u)\b[^?]{0,60}\bwerken\b|werkvergunning|autorizzat\w* a lavorare|permesso di lavoro|autorizad\w* a trabalhar|(autoriza[çc][ãa]o|visto) de trabalho|en droit de travailler|pozwoleni\w* na prac|arbetstillst[åa]nd|就労(可能|資格)`
	permitNeeded = `\b(ben[öo]tig\w*|brauch\w*|necesit\w*|requier\w*|precis\w*|bisogno|richied\w*|besoin|nodig|potrzebuj\w*|beh[öo]ver)\b[^?]{0,80}(arbeitserlaubnis|visum|visa|visado|\bvisto\b|\bwiz[aęy]\b|permiso de trabajo|permis de travail|autorisation de travail|autoriza[çc][ãa]o de (trabalho|resid)|autorizaci[óo]n de (trabajo|resid)|werkvergunning|permesso di (lavoro|soggiorno)|pozwoleni\w* na prac|arbetstillst[åa]nd|sponsor)|` +
		`(arbeitserlaubnis|visum|visado|permiso de trabajo|werkvergunning)[^?]{0,20}\b(ben[öo]tig\w*|brauch\w*|nodig)\b`
)

// A security clearance has a "sponsor" too, and its own rules about citizenship.
const clearance = `(?i)\bclearances?\b|public trust`

var needsIt = regexp.MustCompile(`(?i)require|need|will you|` + permitNeeded)

var rules = []rule{
	{"privacy", regexp.MustCompile(`(?i)privacy|consent|\bi (agree|acknowledge|accept|confirm|certify|understand)\b|terms (and|&) conditions|gdpr|data (processing|retention|protection)|` + privacyWords), nil},
	{"eeo", regexp.MustCompile(`(?i)gender|\brace\b|ethnic|hispanic|latin[oax]|veteran|disab|sexual orientation|transgender|lgbt|\bsex\b`), nil},
	{"pronouns", regexp.MustCompile(`(?i)pronoun`), nil},
	{"full_name", regexp.MustCompile(`(?i)\bfirst (and|&) last names?\b|\bfull (legal )?name\b`), someoneElse},
	{"first_name", regexp.MustCompile(`(?i)\b(first|given|fore)[ -]?name\b|preferred (first )?name|nickname`), someoneElse},
	{"last_name", regexp.MustCompile(`(?i)\b(last|family|sur)[ -]?name\b|surname`), someoneElse},
	{"full_name", regexp.MustCompile(`(?i)^\s*(your |full |legal |candidate )?name\b|^(what is )?your full (legal )?name\W*$`), regexp.MustCompile(`(?i)pronunciation|pronounce|phonetic|^\W*name (of|des|der|vom|deines|ihres|du|de|van|del)\b|` + someoneElse.String())},
	{"email", regexp.MustCompile(`(?i)e-?mail`), regexp.MustCompile(`(?i)(university|school|college|student|work|company|employer.{0,3}|business|office) e-?mail|` + someoneElse.String())},
	{"phone", regexp.MustCompile(`(?i)phone|^\s*(your )?(mobile|cell)\b[^?]{0,12}\b(country|area) code|\bmobile( number| no\b|\W*$)|\bcell( number|\W*$)|contact number|whatsapp|^\s*(\p{L}{1,9}\.? ){0,2}(tele(fon|foon|fono|fone)|téléphone|teléfono|puhelin|matkapuhelin|mobil(e|nummer|nr|telefon)?|handy|komórk)\p{L}*( \p{L}+){0,2}\W*$`), regexp.MustCompile(`(?i)^if you (wish|want|would like)|company|employer|business|office|firm|dienst|arbeit|entreprise|empresa|azienda|(phone|device|number) type|type of|(if|when) (it.?s |it is )?different|` + someoneElse.String())},
	{"linkedin", regexp.MustCompile(`(?i)linked\s?in`), notLink},
	{"github", regexp.MustCompile(`(?i)git\s?hub`), notLink},
	{"website", regexp.MustCompile(`(?i)website|portfolio|personal (site|url|page)|\bblog\b|other (url|link)s?|^urls?$|^\W*(site (web|internet)|(p[áa]gina|sitio) web|sito( web)?|webseite|homepage|website|strona (www|internetowa)|hjemmeside|hemsida|ウェブサイト)\W*$`), regexp.MustCompile(`(?i)(company|employer|business|school|university)('?s)? (web ?site|url|page)|` + notLink.String())},
	{"cover", coverRe, nil},
	{"resume", regexp.MustCompile(`(?i)resume|résumé|\bcv\b|curriculum`), nil},
	{"limits", regexp.MustCompile(`(?i)\b(restrictions?|limit(s|ations?)?|restricted|limited|conditions)\b[^?]{0,40}\b(right|eligib\w+|permission|authori[sz]ation|permit(ted)?|able|ability|allowed)\b[^?]{0,12}\bto (legally )?work\b|\b(right|eligibility|permission|authori[sz]ation) to work\b[^?]{0,40}\b(restrict(ed|ions?)|limit(ed|s|ations?)?|conditions?|time-?limited)\b`), regexp.MustCompile(`(?i)without (any )?(restriction|limit)|un(restricted|limited)|no (restriction|limit)|not (restricted|limited)|\bfree (of|from)\b`)},
	{"sponsorship", regexp.MustCompile(`(?i)\b(require|need(ing)?)\b[^?]{0,200}(sponsor|\bvisa\b|immigration)`), regexp.MustCompile(`(?i)without (requiring|needing|the need)|authori[sz]ed to [^?]{0,60}without|` + clearance + `|` + legalStatus.String())},
	{"authorized", regexp.MustCompile(`(?i)authori[sz]ed to (lawfully |legally )?work|authori[sz]ation to (lawfully |legally )?work|legally (able|eligible|permitted|allowed|entitled) to work|right to work|eligib(le|ility) to (lawfully |legally )?work|right to (live|reside) and work|(allowed|permitted|entitled) to (legally |lawfully )?work|\bwork\b[^?]{0,80}\bwithout\b[^?]{0,40}(sponsor|\bvisa\b|permit|restriction)|work (permit|authori[sz]ation)|permission to work|` + workAbroad), regexp.MustCompile(legalStatus.String() + `|` + permitNeeded)},
	{"sponsorship", regexp.MustCompile(`(?i)sponsor|\bvisa\b|\bh-?1b\b|immigration (case|support)|` + permitNeeded), regexp.MustCompile(clearance + `|` + legalStatus.String())},
	{"salary", regexp.MustCompile(`(?i)salary|compensation|(pay|payment) expectation|desired pay|expected (ctc|pay|stipend)|\bctc\b|stipend expectation|pretensi[oó]n\w* (salarial|econ[oó]mica)\w*|expectativas? salarial\w*|aspiraci[oó]n salarial|gehalts(vorstellung|wunsch|erwartung)\w*|pr[ée]tentions? salariale\w*|r[ée]mun[ée]ration souhait\w*|salaris(wens|indicatie|verwachting)\w*|pretens[ãa]o salarial|(retribuzione|stipendio) (desiderat|richiest)\w*|oczekiwania finansowe|wymagania finansowe|oczekiwan\p{L}* (finansow|płacow)\p{L}*|(gewünschtes |wunsch-?|ziel-?)(jahres|brutto|monats)*gehalt|(jahres|monats)gehalt|salaire (souhait|attendu)\p{L}*|(sueldo|salario) (desead|pretendid|esperad)\p{L}*|gewenst salaris|palkka(toive|pyyntö)|plat(ov[áaé] (představa|očekávání))|løn(forventning|ønske)\w*|l[öo]neanspr[åa]k|希望(年収|給与|年俸)|희망\s?연봉|期望薪资`), regexp.MustCompile(`(?i)(current|present|previous|last|starting|ending|final) (\w+ ){0,2}(salary|compensation|ctc|pay)\b|history|aktuelles gehalt|salaire actuel|salario actual|salario attuale|huidig salaris|現在の(年収|給与)|現年収|현재\s?연봉`)},
	{"start", regexp.MustCompile(`(?i)start date|available to (start|join)|availability to (start|join)|when (can|could) you (start|join)|earliest|available to begin|^\W*(i am )?available from\b`), regexp.MustCompile(`(?i)(hours|days) (per|a|each|of)|notice period|before the [^?]*start date|skill ?bridge|co-?op|semester`)},
	{"relocate", regexp.MustCompile(`(?i)relocat|\b(willing|able|prepared|ready|happy|open|would you)\b[^?]{0,24}\bmov(e|ing) (house )?(to|for)\b`), regexp.MustCompile(`(?i)relocation (assistance|support|package)|on your own|commut|(need|require|have) to relocate|require relocation`)},
	{"how_heard", regexp.MustCompile(`(?i)how(/where)? (did )?you (first )?(get to |come to )?(hear|heard|find|found|learn|know|come across)|where did you (first )?(hear|see|find)|referral source|^source$|\bwie (hast|haben|bist|sind) (du|sie)\b[^?]{0,80}(gefunden|erfahren|geh[öo]rt|aufmerksam|gesto[ßs]en)|aufmerksam geworden|(über|durch) welche[nrs]? (kanal|weg|medium|quelle)|comment (avez|as)-(vous|tu) (connu|entendu|d[ée]couvert|trouv[ée])|c[óo]mo (te enteraste|nos (conociste|encontraste)|supiste|se enter[óo]|(has|ha) conocido)|como (soube|ficou sabendo|(nos )?conheceu|encontrou)|come (hai|ha) (saputo|conosciuto|trovato)|come ci (hai|ha) (conosciuto|trovato)|hoe (heb je|hebt u|ben je|bent u)\b[^?]{0,80}(gevonden|gehoord|terecht|bekend)|sk[ąa]d (dowiedzia|wiesz|zna)|jak trafi[łl]|hur (hittade|fick|hörde) du|hvor (hørte|fant|fandt|så) du|hvordan (hørte|fant|fandt) du|mistä (kuulit|löysit|sait)|応募(の)?(きっかけ|経路|媒体)|どこで(知|見)|何で(知|お知り)`), regexp.MustCompile(`(?i)^if\b`)},
	{"city", regexp.MustCompile(`(?i)^\s*(current |home |your )?(city|town|town or city|city or town)( ?/ ?(city|town))?( (where|in which|that) you (currently |now )?(live|reside)( in)?( now| currently| at present)?)?\s*\*?\s*$|^\s*city of residence|^\s*address \((city|town|town or city)\)`), nil},
	{"country", regexp.MustCompile(`(?i)^\s*country\b|^\W*(current |present )?(place of )?residence\W*$|country of residence|^(in )?(which|what) country\S* (do|are) you (currently |presently )?(live|living|reside|residing|based|located|work)`), nil},
	{"location", regexp.MustCompile(`(?i)^\s*(current )?(location|city)\b|^what is your (current )?location\W*$|where are you (currently )?(located|based)\W*$|^where do you (currently )?live\W*$|current residen\S* location|city,? (state|country)|^\s*city\b|^(lokalizacja|localisation|localiza[çc][ãa]o|ubicaci[óo]n( actual)?|huidige locatie)\W*$`), regexp.MustCompile(`(?i)address|preferred|working location|zip|postal|postcode`)},
	{"school", regexp.MustCompile(`(?i)^\W*(\w+ ){0,2}(school|university|college|institution)( or (school|university|college|institution))?( name| attended)?\W*$|\b(what|which|name|attend\w*|enter|select|your|study|enrolled|candidate)\b.{0,60}\b(school|university|college|institution)\b|\b(school|university|college|institution)\b.{0,40}\b(attend|enrol|name|study)`), regexp.MustCompile(`(?i)high ?school|secondary|grade|gpa|score|transcript|area\b|how (many|long)|describe|e-?mail|\b(why|when|level|address|dates?|hours|days|graduat\w*)\b`)},
	{"school_from", regexp.MustCompile(`(?i)\b(year|date) (entered|enrolled|started|of (entry|enrol\w+))|\b(entrance|entry|enrol\w+) (year|date)\b`), regexp.MustCompile(`(?i)company|employ|job|work|join`)},
	{"degree", regexp.MustCompile(`(?i)\bdegree\b|field of study|\bmajor\b|discipline|qualification`), regexp.MustCompile(`(?i)grade|gpa|score|how (many|long)|describe|disciplinary|second(ary)?\b|\bminor\b|qualification name|licen[cs]e|certificat|vocational|professional qual`)},
	{"graduation", regexp.MustCompile(`(?i)graduat|\b(year|date) (awarded|obtained|completed|conferred|of (award|completion))|expected (date of )?completion|class of`), regexp.MustCompile(`(?i)high ?school|secondary|grade|gpa|score|describe|plans?\b`)},
	{"company", regexp.MustCompile(`(?i)current (company|employer)|most recent (company|employer)|^\s*company\s*\*?$`), regexp.MustCompile(`(?i)notice|how (much|long|many)|contact|reason|leav|manager|address`)},
	{"title", regexp.MustCompile(`(?i)current (job )?title|current role|most recent (job )?(title|role)`), nil},
}

var (
	workRight = regexp.MustCompile(`(?i)authori[sz]ed to|right to work|eligible to work|sponsor`)
	cvFile    = regexp.MustCompile(`(?i)r[eé]sum[eé]|\bcvs?\b|curr[ií]cul|lebenslauf|vitae|hoja de vida|履歴書|職務経歴書|レジュメ|简历|이력서|[żz]yciorys|ansioluettelo|životopis|önéletrajz|meritförteckning|^(応募|提出)?書類\W*$|bewerbungsunterlagen|application documents?|dossier de candidature`)
	anyFile   = regexp.MustCompile(`(?i)^[^\p{L}\p{N}]*((attach|upload|browse|choose|select|add|drop|drag|files?|documents?|your|an?|the|here|or|and|to|from|computer|device|application)[^\p{L}\p{N}]*)*$`)
	// A second place for the CV whose only use is that the site reads it and fills the form in.
	autofill = regexp.MustCompile(`(?i)auto-?\s?fill|pre-?fill|autocomplet|parse|import|(apply|fill)\b.{0,24}\bwith\b.{0,12}\b(r[eé]sum[eé]|cv)`)
)

// Questions that mention work permits but ask about export rules, or what kind of permit it is.
var legalStatus = regexp.MustCompile(`(?i)\bexport\b|\bITAR\b|u\.?s\.? persons?\b|since obtaining|permanent resident in|(what|which) (type|kind)|(any )?other context|(can|could|able)\b[^?]{0,20}\b(submit|provide|show|furnish) (verification|proof|evidence|documentation)|^if [^,]{0,20}under\b|\banything\b|indefinite|expir(e|y|ation)\b[^)]*\?`)

// Classify says what a question asks, or "" when it is an open question.
func Classify(f Field) string {
	l := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(f.Label), "*"))
	if f.Kind == "file" {
		switch {
		case coverRe.MatchString(l) || coverRe.MatchString(f.Name):
			return "cover"
		case cvFile.MatchString(l) || anyFile.MatchString(l):
			return "resume"
		default:
			if strings.TrimSpace(f.Label) == f.Name && regexp.MustCompile(`(?i)^(cv|resume|lebenslauf)([_-]?(file|upload|datei|pdf))?$`).MatchString(f.Name) {
				return "resume" // the page names it nowhere but in its code
			}
			return "" // a transcript, a certificate, a proposal: only the user has it
		}
	}
	for _, r := range rules {
		if r.key == "privacy" && f.Kind != "checkbox" && f.Kind != "checkboxes" && !notice(f) {
			continue
		}
		if r.re.MatchString(l) && (r.not == nil || !r.not.MatchString(l)) {
			if r.key == "cover" && f.Kind != "textarea" {
				continue
			}
			if strings.HasSuffix(r.key, "_name") && (len(f.Options) > 0 || f.Kind == "select" || f.Kind == "combobox" || f.Kind == "radio") { // "Mr / Ms" in the row of the first name
				continue
			}
			if factKeys[r.key] && (f.Kind == "checkbox" || f.Kind == "checkboxes") { // "Email me about other jobs" wants a tick
				continue
			}
			if r.key == "resume" { // only a file field takes the CV; a text box that mentions it is an open question
				continue
			}
			return r.key
		}
	}
	return contactKey(f)
}

// Consent tells whether a field is a notice or agreement with one company. A tick given to one
// says nothing about the next, so it is never remembered.
func Consent(f Field) bool {
	return Classify(f) == "privacy" || (f.Kind == "checkbox" || f.Kind == "checkboxes") && (agrees.MatchString(f.Label) || shares.MatchString(f.Label))
}

// notice reports a privacy notice drawn as a choice instead of a box to tick: one option to
// accept, or Yes and No.
func notice(f Field) bool {
	if f.Kind != "select" && f.Kind != "radio" || pick(f.Options, agreeRe) == "" {
		return false
	}
	if len(f.Options) == 1 {
		return true
	}
	// With Yes and No the label itself must be the agreement, and nothing else may be asked in it:
	// "Yes" can also mean "screen me out".
	return len(f.Options) == 2 && aboutData.MatchString(f.Label) && agrees.MatchString(f.Label) && !hidden.MatchString(f.Label) && !several(f.Label)
}

var (
	aboutData = regexp.MustCompile(`(?i)privacy|data (processing|protection)|gdpr|` + privacyWords)
	agrees    = regexp.MustCompile(`(?i)\b(i|you) (hereby )?(agree|accept|consent|acknowledge|confirm|understand)\b|by (selecting|clicking|checking|submitting)|\bich\b[^.]{0,120}\b(stimme|akzeptiere|willige|erteile)\b|\bj['’]accepte|\bacepto\b|\bacconsento\b|ga akkoord|同意`)
	hidden    = regexp.MustCompile(`(?i)screened out|opt[- ]?out|sponsor|\bvisa\b|authori[sz]ed to work|disqualif`)

	agreeRe = regexp.MustCompile(`(?i)^\s*(yes|i (agree|accept|acknowledge|consent|confirm|understand)|acknowledge|agree|accept|confirm|(ja|oui|s[íì]|si|sim|tak|kyllä)([^\p{L}]|$)|はい|同意)`)
	// Passing data on to others is a choice of its own, not a notice.
	shares = regexp.MustCompile(`(?i)\b(receive|get|send me|stay|keep me)\b[^.]{0,80}\b(updates?|messages?|texts?|notifications?|informed|offers|news|alerts?)\b|third[- ]part|share your data|visible (to|in|inside|on)\b|linkedin|marketing|newsletter|talent-?\s?(?:pool|community|network|bank)|(bewerber|kandidaten)(pool|kreis)|\bvivier\b|cvth[èe]que|banco de (talentos|curr)|base de (talentos|curr)|bolsa de|(keep|store|retain|hold)[^.]{0,160}(future|extended|longer|job opportunit|other (roles|jobs|openings|positions|vacancies))|futur(e|es|as|os|i|e)? (vacanc|opening|opportunit|oportunidad|vagas|posi|offres|selezion)|(weitere|andere) stellen|zuk[üu]nftige stellen|toekomstige vacatures|przysz[łl]ych rekrutac|other jobs|an dritte|werbung|[àa] des tiers|a terceros|a terzi|aan derden|stronom trzecim|第三者`)
)

var outside = regexp.MustCompile(`(?i)\b(outside|not (in|located|based))\b`)

// countryOption finds the user's country among the options, or "" when it is not clear.
// codeOption picks the user's calling code from a list that stands beside a phone field.
func codeOption(options []string, phone string) string {
	if !coded(options) {
		return ""
	}
	hits := []string{}
	for _, o := range options {
		code := callingCode.FindString(o)
		if code == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(strings.TrimSpace(phone), code); ok && (rest == "" || rest[0] < '0' || rest[0] > '9') {
			hits = append(hits, o)
		}
	}
	if len(hits) != 1 { // "+1" stands for several countries
		return ""
	}
	return hits[0]
}

// coded says that a list holds calling codes.
func coded(options []string) bool {
	n := 0
	for _, o := range options {
		if callingCode.MatchString(o) {
			n++
		}
	}
	return n > 2 && n >= len(options)-3
}

func countryOption(options []string, country string) string {
	home, other := places.In(country), ""
	for _, o := range options {
		there, out := firstNon(places.In(o), foreignCountry(bareCode.ReplaceAllString(o, ""))), outside.MatchString(o)
		if home != "" && there != "" && (there == home) != out && (there == home || out) {
			return o // "Germany", or "Outside of the US" for someone in Germany
		}
		if regexp.MustCompile(`(?i)^\s*(other( country| location)?|outro( pa[íi]s)?|otro( pa[íi]s)?|autre( pays)?|andere[sr]?( land)?|altro( paese)?|inny( kraj)?|annat( land)?)( \(.*\))?\s*$`).MatchString(o) {
			other = o
		}
	}
	if len(options) <= 5 { // "United States / Other"
		return other
	}
	return ""
}

// CountryIn finds the country a question or place talks about.
func CountryIn(s string) string { return places.In(s) }

// citizenOf says that the user may work in a country as a citizen, without any condition.
func (p Profile) citizenOf(country string) bool {
	mine := places.In(p.Facts["citizenship"])
	return mine != "" && (mine == country || places.Covers("EU", mine) && places.Covers("EU", country) || // free movement
		mine == "ireland" && country == "united kingdom" || mine == "united kingdom" && country == "ireland") // Common Travel Area
}

func (p Profile) authorizedIn(country string) bool {
	if p.citizenOf(country) {
		return true
	}
	for _, a := range p.Authorized {
		if places.Covers(a, country) {
			return true
		}
	}
	return false
}

var declineRe = regexp.MustCompile(`(?i)decline|prefer not|don'?t (wish|want)|do not (wish|want)|not (to )?(say|answer|disclose|specify)|rather not|choose not|keine angabe|(möchte|will) (ich )?(das |dies |dazu )?nicht|ne (souhaite|veux) pas|préf[èe]re ne pas|prefiero no|no deseo|prefiro não|não (quero|desejo)|preferisco non|liever niet|wil ik niet|wolę nie|nie chc[ęe]|vil ikke|ønsker ikke|vill (inte|ej)|en halua|回答しない|答えない|(どちらも)?選ばない|選択しない|指定しない|無回答|未回答|응답하지|不愿`)

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

func pick(options []string, re *regexp.Regexp) string {
	for _, o := range options {
		if re.MatchString(o) {
			return o
		}
	}
	return ""
}

// AnswerKey identifies a question across pages and sites: its kind and its wording.
func AnswerKey(kind, label string) string {
	l := strings.ToLower(strings.Join(strings.Fields(label), " "))
	l = strings.TrimSpace(requiredMark.ReplaceAllString(l, "")) // "Notice period *" and "Notice period (required)" are one question
	return kind + "|" + l
}

func keyOf(f Field) string {
	if f.Nth > 0 {
		return AnswerKey(f.Kind, f.Label) + "#" + strconv.Itoa(f.Nth)
	}
	return AnswerKey(f.Kind, f.Label)
}

var requiredMark = regexp.MustCompile(`[\s*✱:]+$|\s*\((required|optional)\)\s*$`)

// Plan decides every answer for a page. Nothing is typed yet. known are answers
// the user already approved: they are used as they are, never asked again.
func Plan(ctx context.Context, page Page, p Profile, known ...Answer) []Answer {
	approved := map[string]Answer{}
	for _, k := range known {
		if k.Answer != "" || k.Source == "skipped" && !k.Required { // a blank for a required question settles nothing
			approved[keyOf(k.Field)] = k
		}
	}
	out := make([]Answer, 0, len(page.Fields))
	var open []Question
	keyed := make([]Answer, len(page.Fields))
	real := 0 // fields that take the CV itself
	for i, f := range page.Fields {
		keyed[i] = Answer{Field: f, Key: Classify(f)}
		if keyed[i].Key == "resume" && !autofill.MatchString(f.Label) {
			real++
		}
	}
	for i := range keyed {
		if a := &keyed[i]; a.Key == "resume" && real > 0 && autofill.MatchString(a.Label) && !a.Required {
			a.Key, a.Source = "", "skipped" // the site would write its own reading of the CV over the answers
		}
	}
	settleNames(keyed)
	p.wholePhone = p.Phone
	p.fillWork(keyed)
	if len(places.All(p.JobCountry)) == 0 { // "Will you need a visa?" beside "May you work in the United States?"
		named := map[string]bool{}
		for _, a := range keyed {
			if c := places.In(a.Label); c != "" && (a.Key == "authorized" || a.Key == "sponsorship") {
				named[c] = true
			}
		}
		if len(named) == 1 {
			for c := range named {
				p.JobCountry = c
			}
		}
	}
	for i, f := range page.Fields {
		a := keyed[i]
		if k, ok := approved[keyOf(f)]; ok && fits(f, k.Answer) {
			a.Answer, a.Source, a.Evidence, a.Need = k.Answer, k.Source, k.Evidence, ""
			out = append(out, a)
			continue
		}
		if strings.HasPrefix(a.Key, "work_") { // copied from the CV, or for the user to write
			out = append(out, a)
			continue
		}
		if a.Source == "" {
			p.Phone = phoneFor(page.Fields, i, p.wholePhone)
			if f.Nth > 0 && !f.Required && (a.Key == "website" || a.Key == "linkedin" || a.Key == "github") { // "Add another link" is for another link
				a.Source = "skipped"
				out = append(out, a)
				continue
			}
			p.answer(&a)
			p.settle(&a)
		}
		if a.Answer == "" && a.Need == "" && a.Source == "" {
			if f.Kind != "file" && f.Kind != "checkbox" {
				open = append(open, Question{ID: f.ID, Label: f.Label, Kind: f.Kind, Options: f.Options, Required: f.Required, Limit: Limit(f)})
			}
		}
		out = append(out, a)
	}
	if len(open) > 0 && p.Ask != nil {
		got, err := p.Ask(ctx, open)
		for i := range out {
			if d, ok := got[out[i].ID]; ok && err == nil {
				v := strings.TrimSpace(d.Answer)
				if v != "" && !strings.EqualFold(v, "NEEDS_USER") {
					if len(out[i].Options) > 0 && out[i].Kind != "checkboxes" {
						if v = option(out[i].Options, v); v == "" {
							continue
						}
					}
					out[i].Answer, out[i].Source, out[i].Evidence, out[i].Worded = v, "cv (AI)", d.Evidence, d.Worded
				}
			}
		}
	}
	// Beside a consent the form needs, an optional one is a favour to the company: for the user to grant.
	needed := false
	for _, a := range out {
		needed = needed || a.Key == "privacy" && a.Kind == "checkbox" && a.Required
	}
	for i := range out {
		if a := &out[i]; needed && a.Key == "privacy" && a.Kind == "checkbox" && !a.Required && strings.HasPrefix(a.Source, "settings") {
			a.Answer, a.Source = "", "skipped"
		}
	}
	for i := range out {
		a := &out[i]
		if why := tooLong(a.Field, a.Answer); why != "" && a.Need == "" {
			a.Need = why
		}
		if a.Answer == "" && a.Need == "" && a.Source != cvJobs {
			if a.Required {
				a.Need = "touchgrass can't answer this from your CV or settings"
				if a.Kind == "file" {
					a.Need = "attach this file yourself: touchgrass has only your CV and cover letter"
				} else if p.Ask == nil {
					a.Need += " (no AI is set up to draft it)"
				}
			} else if a.Source == "" {
				a.Source = "skipped"
			}
		}
	}
	return out
}

// today is the date beside a signature.
var today = regexp.MustCompile(`(?i)^\W*(today.?s date|date (signed|of signature|of signing|of application)|signature date|signed on|current date|heutiges datum|date du jour|date d.aujourd.hui|fecha (de hoy|actual)|data (odierna|de hoje)|datum van vandaag|dzisiejsza data|本日の日付|記入日)\W*`)

var subject = regexp.MustCompile(`(?i)^\W*(your )?(major|(main )?subject|field of study|discipline|course of study|speciali[sz]ation)\b`)

var plainAddress = regexp.MustCompile(`(?i)^\W*address\W*$`)

var clearanceRe = regexp.MustCompile(clearance)

var ageAndMore = map[string]bool{"over_18": true, "on_site": true, "worked_here": true}

func (p Profile) answer(a *Answer) {
	set := func(v, src string) {
		if strings.TrimSpace(v) != "" {
			a.Answer, a.Source = v, src
		}
	}
	// The user's own saved answers win.
	low := strings.ToLower(a.Label)
	for k, v := range p.Answers {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" && strings.Contains(low, k) {
			set(v, "saved answer")
			return
		}
	}
	if readings.MatchString(a.Label) && (a.Kind == "text" || a.Kind == "") {
		if a.Source = "skipped"; a.Required {
			a.Source, a.Need = "", "how your name is read, in Japanese letters: write it once and it is kept for the next form"
		}
		return
	}
	if pledge.MatchString(a.Label) {
		if a.Required {
			a.Need = "a promise about how you wrote this application: only you can make it"
		} else {
			a.Source = "skipped"
		}
		return
	}
	if aboutReferee.MatchString(a.Label) && (a.Kind == "text" || a.Kind == "email" || a.Kind == "tel" || a.Kind == "url") {
		if a.Source = "skipped"; a.Required {
			a.Source, a.Need = "", "it asks about another person, and only you know who: ask them first if you may name them"
		}
		return
	}
	if today.MatchString(a.Label) && (a.Kind == "text" || a.Kind == "date") {
		if v, ok := dayFor(a.Field, time.Now().Format("2006-01-02")); ok && v != "" {
			set(v, "today")
			return
		}
	}
	t := TopicOf(a.Label)
	if t == "" && clearanceRe.MatchString(a.Label) {
		if a.Source = "skipped"; a.Required {
			a.Source, a.Need = "", "it asks about a security clearance: only you know whether you meet its rules"
		}
		return
	}
	if ageAndMore[t] && workRight.MatchString(a.Label) { // "Are you over 18 and authorized to work here?"
		if a.Need = "it asks two things at once: answer it yourself"; !a.Required {
			a.Need, a.Source = "", "skipped"
		}
		return
	}
	if t != "" {
		if t == "worked_here" && p.WorkedHere {
			a.Need = "your CV mentions this company, so answer this one yourself"
			return
		}
		if aboutCompany[t] && strings.EqualFold(p.Facts[t], "yes") {
			a.Need = "you said this is true for some companies: answer it for this one"
			return
		}
		if t == "applied_before" && p.AppliedHere {
			a.Need = "touchgrass has a record of you applying to this company, so answer this one yourself"
			return
		}
		if set(choose(a.Field, t, p.Facts[t]), topicSource); a.Answer != "" {
			return
		}
		if t == "address" && p.Facts[t] == "" && plainAddress.MatchString(a.Label) { // city and country are a true, if short, address
			if set(p.Location, "profile"); a.Answer != "" {
				return
			}
		}
		if t == "employer" && p.CurrentCompany != "" && a.Kind == "text" {
			set(p.CurrentCompany, "your CV")
			return
		}
		if t == "job_title" && p.CurrentTitle != "" && a.Kind == "text" {
			set(p.CurrentTitle, "your CV")
			return
		}
		if a.Required || a.Key == "" || a.Key == "privacy" { // facts about a person are not for an AI to guess
			if a.Required {
				a.Need = "answer it once and every form gets it: Settings → Applying"
			} else {
				a.Source = "skipped"
			}
			return
		}
	}
	if v := p.livesHere(a.Label); v != "" && a.Key != "relocate" { // "Are you there, or willing to relocate?"
		set(v, "profile: where you live")
		return
	}
	switch a.Key {
	case "first_name":
		set(p.FirstName, "profile")
	case "last_name":
		set(p.LastName, "profile")
	case "full_name":
		set(p.FullName, "profile")
	case "email":
		set(p.Email, "profile")
	case "phone":
		set(p.Phone, "profile")
	case "linkedin":
		set(p.LinkedIn, "profile")
	case "github":
		set(p.GitHub, "profile")
	case "website":
		set(firstNon(p.Website, p.GitHub, p.LinkedIn), "profile")

	case "location":
		if len(a.Options) > 0 {
			set(firstNon(cityOption(a.Options, p.City), countryOption(a.Options, p.Country)), "profile") // "Where do you live?" over a list of countries
		} else {
			set(firstNon(p.Location, p.City), "profile")
		}
	case "city":
		set(firstNon(p.City, p.Location), "profile")
	case "country":
		if o := codeOption(a.Options, p.wholePhone); o != "" {
			set(o, "profile")
		} else if len(a.Options) > 0 {
			set(countryOption(a.Options, p.Country), "profile")
		} else {
			set(p.Country, "profile")
		}
	case "school":
		set(p.School, "profile")
	case "degree":
		if subject.MatchString(a.Label) && p.Major != "" {
			set(p.Major, "profile")
		} else {
			set(p.Degree, "profile")
		}
	case "school_from":
		set(p.EduFrom, "profile")
	case "graduation":
		set(p.Graduation, "profile")
	case "company":
		set(p.CurrentCompany, "profile")
	case "title":
		set(p.CurrentTitle, "profile")
	case "salary":
		if home := places.In(p.Country); homePay(p.Salary) && (p.jobAbroad() || p.rupeesElsewhere(a.Label)) && !currencies[2].MatchString(a.Label+" "+a.Hint+" "+a.Shows) {
			where := "in a country touchgrass could not tell"
			if all := places.All(p.JobCountry); len(all) > 0 {
				where = "in " + places.Title(all[0])
			}
			a.Need = "your salary wish in Settings is for " + places.Title(home) + ", and this job is " + where + ": write the amount for this one"
			if !a.Required {
				a.Need, a.Source = "", "skipped"
			}
			return
		}
		set(p.Salary, "settings")
	case "start":
		set(p.AvailableFrom, "settings")
	case "relocate":
		if p.Relocate { // unset is not a "no": that answer is left to the user
			set("Yes", "settings")
		}
	case "pronouns":
		if set(p.Pronouns, "settings"); p.Pronouns == "" {
			set(pick(a.Options, declineRe), "settings: decline to answer")
		}
	case "how_heard": // "Other" is true when the list has no better match
		if len(a.Options) > 0 {
			set(heardOption(a.Options, p.HowHeard), "settings")
		} else {
			set(p.HowHeard, "settings")
		}
	case "resume":
		if p.Resume == "" {
			a.Need = "no CV PDF yet: run touchgrass cv pdf"
		} else {
			set(p.Resume, "file")
		}
	case "cover":
		if a.Kind == "file" {
			if p.CoverFile != "" {
				set(p.CoverFile, "file")
			} else if a.Required {
				a.Need = "write a cover letter for this job first"
			} else {
				a.Source = "skipped"
			}
		} else {
			if p.CoverText != "" {
				set(p.CoverText, "cover letter")
			} else if a.Required {
				a.Need = "write a cover letter for this job first"
			} else {
				a.Source = "skipped"
			}
		}
	case "eeo":
		if o := pick(a.Options, declineRe); o != "" {
			set(o, "settings: decline to answer")
		} else if len(a.Options) == 0 {
			if a.Required {
				set("Prefer not to say", "settings: decline to answer")
			} else {
				a.Source = "skipped"
			}
		} else if !a.Required {
			a.Source = "skipped"
		} else {
			a.Need = "a demographic question with no 'prefer not to say' option"
		}
	case "privacy":
		if p.AcceptNotices && !shares.MatchString(a.Label) {
			yes := "yes"
			if a.Kind == "select" || a.Kind == "radio" || a.Kind == "checkboxes" {
				yes = pick(a.Options, agreeRe)
			}
			set(yes, "settings: accept notices")
			if a.Answer == "" {
				a.Need = "a notice or consent to accept: read it and answer it yourself"
			}
		} else if a.Required {
			a.Need = "a notice or consent to accept: read it and tick it yourself, or allow it in Settings → Applying"
		} else {
			a.Source = "skipped"
		}
	case "limits": // "Any restrictions on your right to work?": a citizen has none, a permit may carry some
		if country, _, known := p.authorizedFor(a.Label); known && p.citizenOf(country) {
			set("No", "settings: citizenship")
		} else {
			a.Need = "a permit can carry conditions, such as an end date or a limit on hours: only you know yours"
		}
	case "authorized", "sponsorship":
		if bothVisa.MatchString(a.Label) {
			a.Need = "it asks two things at once, your right to work and whether you need a visa, so one word could be read either way"
			return
		}
		country, ok, known := p.authorizedFor(a.Label)
		if !known {
			if a.Need = "it doesn't say which country, and the job's location is unclear or covers several"; !a.Required && (a.Kind == "text" || a.Kind == "textarea") { // "Details, if any"
				a.Need, a.Source = "", "skipped"
			}
			return
		}
		if country == "european union" && !ok && len(p.Authorized) > 0 {
			for _, c := range p.Authorized { // a permit for one member state may or may not cover the EU
				if places.Covers("EU", places.In(c)) {
					a.Need = "you can work in " + c + "; whether that covers the whole EU depends on your status"
					return
				}
			}
		}
		if !ok && !p.NeedsSponsorship { // "not allowed to work there" and "no visa needed" cannot both be true
			a.Need = "Settings don't say you may work in " + places.Title(country) + ", nor that you need a visa abroad: set one of them once"
			return
		}
		if a.Key == "authorized" {
			set(yesNo(ok), "settings: work authorization ("+country+")")
			return
		}
		if needsIt.MatchString(requiredMark.ReplaceAllString(a.Label, "")) { // the "required" of "Sponsorship? (required)" asks nothing
			set(yesNo(!ok && p.NeedsSponsorship), "settings: sponsorship ("+country+")")
		}
		// other visa questions ("which visa do you hold?") stay open
	}
}

// bothVisa is "Do you have the right to work here, and will you need sponsorship?"
var bothVisa = regexp.MustCompile(`(?i)\bwork\b[^?]{0,80}(\?|\b(and|or)\b)[^?]{0,20}\b(will|do|would|are) you\b[^?]{0,80}(sponsor|\bvisa\b)`)

func firstNon(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// ---------- running the form ----------

// Inject loads the form reader into the page.
func Inject(ctx context.Context, tab *browser.Tab) error { return tab.Eval(ctx, formJS+";true", nil) }

var (
	arrived  = regexp.MustCompile(`(?i)thank(s| you)\b|(application|bewerbung|candidature|candidatura|solicitud|sollicitatie|aplikacja)[^.!?]{0,60}(sent|submitted|received|eingegangen|gesendet|envoy[ée]e|re[çc]ue|enviada|recibida|recebida|inviata|verzonden|ontvangen|wys[łl]ana)|応募(が|を)?(完了|受け付け)`)
	troubled = regexp.MustCompile(`(?i)\b(not|error|fail\w*|cannot|can't|couldn't|unable|please|before|nicht|fehler|bitte|erreur|pas|no|non|niet|nie|błąd)\b|エラー|できません`)
)

// Scan reads the page.
func Scan(ctx context.Context, tab *browser.Tab) (Page, error) {
	if err := Inject(ctx, tab); err != nil {
		return Page{}, err
	}
	var p Page
	err := tab.Eval(ctx, "window.__tg.scan()", &p)
	for _, said := range tab.Said() { // in a message box, where the page itself shows nothing
		if arrived.MatchString(said) && !troubled.MatchString(said) {
			p.Confirmation = true
		} else {
			p.Errors = append(p.Errors, short(said, 300))
		}
	}
	n := map[string]int{}
	for i, f := range p.Fields {
		k := AnswerKey(f.Kind, f.Label)
		p.Fields[i].Nth = n[k]
		n[k]++
	}
	return p, err
}

// FormURL is where a job's application form lives, for boards with a known layout.
func FormURL(jobURL string) string {
	u := strings.TrimRight(jobURL, "/")
	switch {
	case strings.Contains(u, "jobs.lever.co/") && !strings.HasSuffix(u, "/apply"):
		return u + "/apply"
	case strings.Contains(u, "jobs.ashbyhq.com/") && !strings.HasSuffix(u, "/application"):
		return u + "/application"
	}
	return jobURL
}

// Open goes to the application form, pressing "Apply" when the form is behind it.
func Open(ctx context.Context, tab *browser.Tab, jobURL string) (Page, error) {
	if err := tab.Navigate(ctx, FormURL(jobURL)); err != nil {
		return Page{}, err
	}
	p, err := ready(ctx, tab, 9*time.Second)
	pressed := false
	for i := 0; err == nil && i < 4 && !p.Login && !p.Captcha && countAsk(p) < 2; i++ {
		switch {
		case p.Frame != "" && (pressed || !p.Apply):
			if err = tab.Navigate(ctx, p.Frame); err != nil {
				return p, err
			}
		case p.Apply:
			if _, err = Click(ctx, tab, "apply"); err != nil {
				return p, err
			}
			pressed = true
			if p, err = changed(ctx, tab, p, 6*time.Second); err != nil {
				return p, err
			}
			if !p.Apply && !shows(p) {
				p, err = ready(ctx, tab, 6*time.Second)
			}
			continue
		case len(p.Fields) == 0 && p.Next && !p.Submit && !p.Closed && !p.Already: // an introduction before the first question
			if _, err = Click(ctx, tab, "next"); err != nil {
				return p, err
			}
			if p, err = changed(ctx, tab, p, 6*time.Second); err != nil || len(p.Fields) == 0 {
				return p, err
			}
			continue
		default:
			return p, nil
		}
		p, err = ready(ctx, tab, 9*time.Second)
	}
	return p, err
}

// shows says whether a page has something to go on with.
func shows(p Page) bool { return countAsk(p) >= 2 || p.Login || p.Captcha }

// ready reads the page as soon as it shows a form or a way to one. Many careers pages draw
// themselves seconds after they have loaded.
func ready(ctx context.Context, tab *browser.Tab, limit time.Duration) (Page, error) {
	for start := time.Now(); ; {
		p, err := Scan(ctx, tab)
		waited := time.Since(start)
		if err == nil && (shows(p) || p.Apply || p.Frame != "" && waited > limit/3) || ctx.Err() != nil || waited > limit {
			return p, err
		}
		time.Sleep(400 * time.Millisecond)
	}
}

// FillPage fills a page that a person will finish. Some sites load the page again once they
// have the CV, and then it has to be read and filled again.
func FillPage(ctx context.Context, tab *browser.Tab, page Page, plan func(Page) []Answer) error {
	for again := 0; ; again++ {
		err := Fill(ctx, tab, plan(page))
		if !errors.Is(err, ErrReloaded) || again == 2 {
			return err
		}
		if page, err = ready(ctx, tab, 9*time.Second); err != nil {
			return err
		}
	}
}

func countAsk(p Page) int {
	n := 0
	for _, f := range p.Fields {
		if f.Kind != "checkbox" {
			n++
		}
	}
	return n
}

// Click presses the apply, next or submit button and returns what the button said.
func Click(ctx context.Context, tab *browser.Tab, which string) (string, error) {
	if err := Inject(ctx, tab); err != nil {
		return "", err
	}
	tab.Hush()
	var said string
	if err := tab.Eval(ctx, fmt.Sprintf("window.__tg.click(%q)", which), &said); err != nil {
		return "", err
	}
	if said == "" {
		return "", fmt.Errorf("no %s button on the page", which)
	}
	return said, nil
}

// ErrReloaded means that the page went somewhere else while it was being filled in.
var ErrReloaded = errors.New("the page loaded again while it was being filled in")

// Fill types the planned answers. Files go in through the browser, never by reading them in the page.
func Fill(ctx context.Context, tab *browser.Tab, answers []Answer) error {
	if err := Inject(ctx, tab); err != nil {
		return err
	}
	values := map[string]any{}
	for i := range answers {
		a := &answers[i]
		a.Failed = ""
		if a.Answer == "" || a.Need != "" {
			continue
		}
		if a.Kind == "file" {
			var id string
			if tab.Eval(ctx, "window.__tg.fileField("+strconv.Quote(a.ID)+")", &id); id == "" {
				id = a.ID
			}
			if err := tab.SetFilesAt(ctx, "window.__tg.at("+strconv.Quote(id)+")", []string{a.Answer}); err != nil {
				a.Failed = err.Error()
			} else {
				tab.Eval(ctx, `(e => { e && e.dispatchEvent(new Event("change", {bubbles: true})); true })(window.__tg.at(`+strconv.Quote(id)+`))`, nil)
			}
			continue
		}
		if a.Kind == "checkboxes" {
			values[a.ID] = splitList(a.Answer)
		} else {
			values[a.ID] = a.Answer
		}
	}
	js, _ := json.Marshal(values)
	failed := map[string]string{}
	if err := tab.Eval(ctx, "window.__tg.fill("+string(js)+")", &failed); err != nil {
		// Some sites load the page again as soon as they have the CV, with what they read in it.
		gone := false
		tab.WaitLoad(ctx, 3*time.Second)
		if tab.Eval(ctx, "!window.__tg", &gone); gone {
			return ErrReloaded
		}
		return err
	}
	for i := range answers {
		if why, ok := failed[answers[i].ID]; ok {
			answers[i].Failed = why
		}
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ";") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Merge carries the user's approved answers onto a fresh read of the same page.
func Merge(planned []Answer, approved []Answer) []Answer {
	byKey := map[string]Answer{}
	for _, a := range approved {
		byKey[keyOf(a.Field)] = a
	}
	for i, a := range planned {
		if ap, ok := byKey[keyOf(a.Field)]; ok && (ap.Answer != "" || ap.Source == "skipped") {
			planned[i].Answer, planned[i].Source, planned[i].Need, planned[i].Evidence = ap.Answer, ap.Source, "", ap.Evidence
		}
	}
	return planned
}

// Missing lists required answers the user still has to give.
func Missing(answers []Answer) []Answer {
	var out []Answer
	for _, a := range answers {
		if a.Need != "" || a.Required && a.Failed != "" {
			out = append(out, a)
		}
	}
	return out
}

// Outcome of a run.
type Outcome struct {
	State        string   `json:"state"` // ready, needs_you, sign_in, captcha, submitted, unconfirmed, failed
	Reason       string   `json:"reason,omitempty"`
	Answers      []Answer `json:"answers"`
	Steps        int      `json:"steps"`
	Confirmation string   `json:"confirmation,omitempty"`
	URL          string   `json:"url"`
	Closed       bool     `json:"closed,omitempty"` // the job takes no more applications
	Turned       bool     `json:"turned,omitempty"` // it arrived, and the site said no at once
}

// ErrStopped means the run stopped for the user; Outcome says why.
var ErrStopped = errors.New("stopped for you")

// Run fills the form page by page. With submit false it stops after filling the
// first page (a preview); with submit true it presses Next and finally Submit.
// approved are answers the user already saw; later pages are planned with plan.
func Run(ctx context.Context, tab *browser.Tab, jobURL string, approved []Answer, plan func(Page, []Answer) []Answer, submit bool) Outcome {
	return run(ctx, tab, jobURL, approved, plan, submit, false)
}

// RunSeen is Run for a user who approves every application: it goes through all pages, but
// stops before the last button when an answer is about to go out that the user has not seen.
func RunSeen(ctx context.Context, tab *browser.Tab, jobURL string, approved []Answer, plan func(Page, []Answer) []Answer) Outcome {
	return run(ctx, tab, jobURL, approved, plan, true, true)
}

var onlyDigits = regexp.MustCompile(`(?i)digits|numbers? only|only numbers|numeric|whole number|without (letters|symbols)|nur (zahlen|ziffern)|chiffres|cifras|n[úu]meros|cijfers|solo numeri|数字`)

// appeared are the questions of now that were not on the page before.
func appeared(was, now Page) []Field {
	old := map[string]bool{}
	for _, f := range was.Fields {
		old[keyOf(f)] = true
	}
	var out []Field
	for _, f := range now.Fields {
		if !old[keyOf(f)] {
			out = append(out, f)
		}
	}
	return out
}

// moved finds the answers whose field the page has replaced with a new, empty one, and points
// them at it.
func moved(cur []Answer, now Page) []Answer {
	var lost []Answer
	there := map[string]bool{}
	for _, f := range now.Fields {
		there[f.ID] = true
	}
	for i := range cur {
		if there[cur[i].ID] {
			continue
		}
		for _, f := range now.Fields {
			if keyOf(f) != keyOf(cur[i].Field) {
				continue
			}
			if cur[i].ID = f.ID; f.Value == "" && cur[i].Answer != "" && cur[i].Need == "" {
				lost = append(lost, cur[i])
			}
			break
		}
	}
	return lost
}

func markComplaint(all []Answer, f Answer) {
	for i := len(all) - 1; i >= 0; i-- {
		if keyOf(all[i].Field) == keyOf(f.Field) {
			all[i].Answer, all[i].Need = f.Answer, "the site says: "+f.Error
			return
		}
	}
}

// complaints puts what the site says about single answers beside those answers, and counts
// them. fixed are phone numbers it would not take with spaces, written without.
func complaints(all []Answer, page Page) (n int, fixed []Answer) {
	for _, f := range page.Fields {
		if f.Error == "" {
			continue
		}
		for i := len(all) - 1; i >= 0; i-- { // the newest page's own fields come last
			if keyOf(all[i].Field) == keyOf(f) && all[i].Kind != "file" {
				if bare := barePhone(all[i]); bare != "" {
					a := all[i]
					a.Answer, a.Error = bare, f.Error
					fixed = append(fixed, a)
					break
				}
				all[i].Need = "the site says: " + f.Error
				if all[i].Key == "salary" && onlyDigits.MatchString(f.Error) {
					want := all[i].Field
					want.Digits = true
					all[i].Answer = firstNon(salaryFor(want, all[i].Answer), all[i].Answer)
				}
				n++
				break
			}
		}
	}
	return n, fixed
}

// barePhone is a phone number without the spaces and signs people put in, or "" when it has none.
func barePhone(a Answer) string {
	if a.Key != "phone" {
		return ""
	}
	bare := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "", "/", "").Replace(a.Answer)
	if bare == a.Answer {
		return ""
	}
	return bare
}

// unseen marks the answers that were not among the approved ones, and counts them.
func unseen(all, approved []Answer) int {
	seen := map[string]Answer{}
	for _, a := range approved {
		seen[keyOf(a.Field)] = a
	}
	n := 0
	for i, a := range all {
		was, ok := seen[keyOf(a.Field)]
		same := a
		same.Answer = was.Answer
		if a.Answer != "" && (!ok || a.Kind != "file" && was.Answer != a.Answer && was.Answer != barePhone(a) && barePhone(same) != a.Answer) {
			all[i].New = true
			n++
		}
	}
	return n
}

// Some forms show one question at a time.
const maxPages = 40

func run(ctx context.Context, tab *browser.Tab, jobURL string, approved []Answer, plan func(Page, []Answer) []Answer, submit, checked bool) Outcome {
	page, err := Open(ctx, tab, jobURL)
	if err != nil {
		return Outcome{State: "failed", Reason: err.Error()}
	}
	var all []Answer
	// Pages number their fields from the start again, so an answer is named by its page too.
	onPage := func(step int, cur []Answer) []Answer {
		out := append([]Answer(nil), cur...)
		for i := range out {
			if step > 0 {
				out[i].ID = fmt.Sprintf("p%d-%s", step+1, out[i].ID)
			}
		}
		return out
	}
	step, again, reloads := 0, false, 0
	stop := func(state, why string, cur []Answer) Outcome {
		cur = onPage(step, cur)
		if checked && len(all) > 0 {
			unseen(cur, approved)
		}
		return Outcome{State: state, Reason: why, Answers: append(all, cur...), Steps: 0, URL: page.URL, Closed: page.Closed}
	}
	for ; step < maxPages; step++ {
		switch {
		case page.Captcha && countAsk(page) == 0:
			return stop("captcha", "the site shows a CAPTCHA", nil)
		case page.Login:
			return stop("sign_in", "the site asks you to sign in or create an account", nil)
		case page.Code:
			return stop("captcha", codeWhy, nil)
		case page.Already && len(page.Fields) == 0:
			return stop("failed", alreadyWhy, nil)
		case page.Closed && !page.Submit:
			return stop("failed", closedWhy, nil)
		case len(page.Fields) == 0 && (step == 0 || !page.Submit && !page.Next):
			return stop("failed", "touchgrass can't find an application form on this page", nil)
		}
		// Approved answers apply on every page: a question on page three was approved too.
		page = moreBlocks(ctx, tab, page)
		cur := plan(page, approved)
		if miss := Missing(cur); len(miss) > 0 {
			return stop("needs_you", fmt.Sprintf("%d question(s) need your answer", len(miss)), cur)
		}
		if page.Captcha { // the check stands under the form: everything else can be ready
			return stop("captcha", "the form ends with a check that only you can pass. Open it in the browser: touchgrass fills in the answers below, then you pass the check and press Submit", cur)
		}
		if err := Fill(ctx, tab, cur); errors.Is(err, ErrReloaded) && reloads < 2 {
			reloads++
			if page, err = ready(ctx, tab, 9*time.Second); err != nil {
				return stop("failed", err.Error(), cur)
			}
			step--
			continue
		} else if err != nil {
			return stop("failed", err.Error(), cur)
		}
		ReadBack(ctx, tab, cur)
		if miss := Missing(cur); len(miss) > 0 {
			return stop("needs_you", fmt.Sprintf("%d answer(s) could not be entered", len(miss)), cur)
		}
		// "No" to one question can open another one below it.
		for i := 0; i < 5; i++ {
			now, err := Scan(ctx, tab)
			if err != nil {
				break
			}
			if lost := moved(cur, now); len(lost) > 0 && i < 4 { // an answer changed the form, and it drew these fields anew
				if err := Fill(ctx, tab, lost); err != nil {
					return stop("failed", err.Error(), cur)
				}
				ReadBack(ctx, tab, lost)
				continue
			}
			more := appeared(page, now)
			if len(more) == 0 {
				break
			}
			page = now
			now.Fields = more
			add := plan(now, approved)
			if len(Missing(add)) == 0 {
				if err := Fill(ctx, tab, add); err != nil {
					return stop("failed", err.Error(), append(cur, add...))
				}
				ReadBack(ctx, tab, add)
			}
			cur = append(cur, add...)
			if miss := Missing(cur); len(miss) > 0 {
				return stop("needs_you", fmt.Sprintf("%d question(s) need your answer", len(miss)), cur)
			}
		}
		if !submit {
			return Outcome{State: "ready", Answers: cur, Steps: step, URL: page.URL}
		}
		before := len(all)
		all = append(all, onPage(step, cur)...)
		which := "submit"
		if page.Next && !page.Submit {
			which = "next"
		}
		if checked && which == "submit" {
			if n := unseen(all, approved); n > 0 {
				return stop("ready", fmt.Sprintf("this form had more questions than the first page showed. %d new answer(s) are marked below. Nothing was sent: read them, then press Send application again", n), nil)
			}
		}
		said, err := Click(ctx, tab, which)
		if err != nil {
			return stop("failed", err.Error(), nil)
		}
		if which == "submit" {
			// "Apply" can also open the next part of a form; every other word is final.
			next, state, why := afterSubmit(ctx, tab, page, page.Lone || goesOn.MatchString(said))
			page = next
			switch state {
			case "submitted":
				return Outcome{State: state, Answers: all, Steps: step + 1, Confirmation: short(page.Text, 400), URL: page.URL, Turned: page.Turned}
			case "":
				continue
			}
			n, fixed := complaints(all, page)
			if state == "failed" && n == 0 && len(fixed) > 0 && !again {
				// The site said that it sent nothing and only wants the same number written another
				// way. That needs nobody's decision, so it goes in once more.
				again = true
				approved = append(approved, fixed...)
				all = all[:before]
				step--
				continue
			}
			for _, f := range fixed {
				if n++; f.Need == "" {
					markComplaint(all, f)
				}
			}
			if state == "failed" && n > 0 {
				return stop("needs_you", fmt.Sprintf("the site did not take it yet: %d answer(s) to correct, marked below. Then press Send application again", n), nil)
			}
			return stop(state, why, nil)
		}
		next, err := changed(ctx, tab, page, 15*time.Second)
		if err != nil {
			return stop("failed", err.Error(), nil)
		}
		if sameForm(page, next) {
			page = next
			if n, fixed := complaints(all, next); n+len(fixed) > 0 {
				for _, f := range fixed {
					markComplaint(all, f)
				}
				n += len(fixed)
				return stop("needs_you", fmt.Sprintf("the form does not accept %d answer(s) yet, marked below", n), nil)
			}
			if len(next.Errors) > 0 {
				return stop("failed", "the form says: "+strings.Join(next.Errors, "; "), nil)
			}
			return stop("failed", "the form did not go on to its next page", nil)
		}
		page = next
	}
	return stop("failed", "the form kept going for more than "+strconv.Itoa(maxPages)+" pages", nil)
}

// confirmWait is how long a site gets to answer after Submit was pressed.
var confirmWait = 45 * time.Second

// afterSubmit waits for the site's answer to a pressed Submit. It never presses anything:
// a second press could send the application twice. States: submitted, failed (the form
// refused it), captcha, sign_in, unconfirmed (it may have arrived), or "" when the button
// only opened the next part of the form.
func afterSubmit(ctx context.Context, tab *browser.Tab, was Page, mayGoOn bool) (Page, string, string) {
	old := map[string]bool{}
	for _, e := range was.Errors {
		old[e] = true
	}
	cur, held := was, false
	for end := time.Now().Add(confirmWait); ; {
		tab.WaitLoad(ctx, 1500*time.Millisecond)
		if p, err := Scan(ctx, tab); err == nil {
			cur = p
			var fresh []string
			for _, e := range p.Errors {
				if !old[e] {
					fresh = append(fresh, e)
				}
			}
			switch {
			case p.Code && !was.Code:
				return p, "captcha", codeWhy
			case p.Already && !was.Already:
				return p, "failed", alreadyWhy
			case p.Refused && !was.Refused && len(p.Fields) == 0:
				return p, "failed", "the site says it was not sent: " + firstNon(strings.Join(fresh, "; "), short(p.Text, 240))
			case confirmed(was, p), p.Turned && !was.Turned:
				return p, "submitted", ""
			case p.Closed && !was.Closed:
				return p, "failed", closedWhy
			case p.Captcha:
				return p, "captcha", "the site shows a CAPTCHA after Submit"
			case p.Login:
				return p, "sign_in", "the site asks you to sign in after Submit"
			case p.Broken:
				return p, "unconfirmed", "the site showed an error after Submit, so it may or may not have your application. It said: " + short(p.Text, 160)
			case len(fresh) > 0 && len(p.Fields) > 0:
				return p, "failed", "the form says: " + strings.Join(fresh, "; ")
			case mayGoOn && (len(p.Fields) > 0 && !sameForm(was, p) || len(p.Fields) == 0 && len(was.Fields) > 0 && p.Submit && !p.Lone): // the next part, or a page that shows everything once more
				return p, "", ""
			}
		}
		if ctx.Err() != nil || time.Now().After(end) {
			for i, f := range cur.Fields {
				if f.Blocked != "" {
					cur.Fields[i].Error, held = f.Blocked, true
				}
			}
			if held {
				return cur, "failed", "the form was not sent: the browser holds it back because of an answer"
			}
			return cur, "unconfirmed", "Submit was pressed, but the site never said that it has your application"
		}
	}
}

const (
	codeWhy    = "the site emails you a code to finish. Open it in the browser: touchgrass fills the form again, then you press Submit and type in the code"
	alreadyWhy = "the site says you already applied for this job, and it did not take a second application"
	closedWhy  = "this job no longer takes applications"
)

// confirmed says whether a page tells that the application arrived. Job ads thank people for
// their interest too, so the words count only when they are new, or when nothing is left to press.
func confirmed(was, now Page) bool {
	return now.Confirmation && (!was.Confirmation || !now.Submit && !now.Apply && !now.Next)
}

// changed waits until the page shows something else than it did: other questions, new
// errors, another address. It returns the last reading when the time is up.
func changed(ctx context.Context, tab *browser.Tab, was Page, limit time.Duration) (Page, error) {
	for end := time.Now().Add(limit); ; {
		tab.WaitLoad(ctx, 700*time.Millisecond)
		p, err := Scan(ctx, tab)
		if err == nil && (p.URL != was.URL || len(p.Fields) != len(was.Fields) || len(p.Fields) > 0 && !sameForm(was, p) ||
			len(p.Errors) > len(was.Errors) || p.Login != was.Login || p.Captcha != was.Captcha) {
			tab.Settle(ctx)
			return Scan(ctx, tab)
		}
		if ctx.Err() != nil || time.Now().After(end) {
			return p, err
		}
	}
}

// formSign tells one page of questions from another.
func formSign(p Page) string {
	var b strings.Builder
	for _, f := range p.Fields {
		b.WriteString(f.Kind + ":" + f.Label + "\n")
	}
	return b.String()
}

// OnlyEmpty leaves out answers to fields that already hold something: what the user typed stays.
func OnlyEmpty(answers []Answer) []Answer {
	var out []Answer
	for _, a := range answers {
		if a.Value == "" {
			out = append(out, a)
		}
	}
	return out
}

// goesOn matches buttons that send a short form on one site and open the form on the next.
var goesOn = regexp.MustCompile(`(?i)^(apply|jetzt bewerben|postuler|solliciteer|応募する|지원)`)

// sameForm says whether two readings show the same questions.
func sameForm(a, b Page) bool {
	if len(a.Fields) != len(b.Fields) {
		return false
	}
	for i := range a.Fields {
		if a.Fields[i].Label != b.Fields[i].Label || a.Fields[i].Kind != b.Fields[i].Kind {
			return false
		}
	}
	return len(a.Fields) > 0
}

// Watch waits for the user to finish a form in the visible window. It returns
// the confirmation text, or "" when the tab closed or the time ran out.
//
// Each time a form page shows up that was not there before (the user signed in, passed a
// human check or pressed Next), fill is called for it once. It may be nil.
func Watch(ctx context.Context, tab *browser.Tab, limit time.Duration, fill func(Page)) string {
	end := time.Now().Add(limit)
	was, _ := Scan(ctx, tab)
	seen := map[string]bool{}
	if shows(was) {
		seen[formSign(was)] = true
	}
	for time.Now().Before(end) {
		select {
		case <-ctx.Done():
			return ""
		case <-tab.Closed():
			return ""
		case <-time.After(3 * time.Second):
		}
		p, err := Scan(ctx, tab)
		if err != nil {
			continue
		}
		if confirmed(was, p) && (p.URL == was.URL || !p.Submit && !p.Apply && !p.Next) {
			return short(p.Text, 400)
		}
		// A page is read twice before it is filled, so that a half-drawn form is left alone.
		if k := formSign(p); fill != nil && !seen[k] && k == formSign(was) && !p.Login && !p.Captcha && countAsk(p) > 0 {
			seen[k] = true
			fill(p)
		}
		was = p
	}
	return ""
}

func short(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
