package apply

import (
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// Topic is a question most forms ask in their own words. The user answers it once, in
// Settings or on a form, and every wording of it gets that answer. touchgrass never
// fills one in by itself: they are facts, promises and legal statements about a person.
type Topic struct {
	Key     string   `json:"key"`
	Ask     string   `json:"ask"`
	Options []string `json:"options,omitempty"` // empty: the user writes it
	re, not *regexp.Regexp
}

// aboutCompany are topics where "No" holds everywhere but "Yes" is true of some companies only.
var aboutCompany = map[string]bool{"worked_here": true, "applied_before": true, "relatives": true, "referred": true}

var yn = []string{"Yes", "No"}

// Topics are the questions worth asking the user ahead of time, most common first.
var Topics = []Topic{
	{Key: "over_18", Ask: "Are you 18 or older?", Options: yn,
		re: regexp.MustCompile(`(?i)\b18 years|\b(over|above|least) (the age of )?18\b|\b18 (or|and) (older|over|above)`), not: regexp.MustCompile(`(?i)\b(under|below|younger|less)\b`)},
	{Key: "citizenship", Ask: "Which country are you a citizen of?",
		re: regexp.MustCompile(`(?i)^are you (currently |presently )?an? [\w. ]{2,30} citizen\W*$|(^|: )nationality\W*$|^\W*(staatsangehörigkeit|nationalité|nacionalidad|nacionalidade|nazionalità|nationaliteit|obywatelstwo|国籍|국적)\W*$|^(what is your |your )?(country of )?citizenship\W*$|^(in |of )?which countr\S* .{0,20}citizen`)},
	{Key: "non_compete", Ask: "Are you bound by a non-compete or a similar agreement?", Options: yn,
		re: regexp.MustCompile(`(?i)non-?\s?compet|restrictive covenant|post-employment`), not: regexp.MustCompile(`(?i)\bagree to\b`)},
	{Key: "relatives", Ask: "Does a relative of yours work at the company?", Options: yn,
		re: regexp.MustCompile(`(?i)\b(relatives?|family members?)\b.{0,80}\b(employ|work)|^are you related to (any|an|a|one)\b.{0,40}\b(employees?|staff)`), not: regexp.MustCompile(`(?i)friend|acquaint|relationship with|personal relationship|government|official`)},
	{Key: "worked_here", Ask: "Do you work, or have you ever worked, for the company you are applying to?", Options: yn,
		re:  regexp.MustCompile(`(?i)\b(ever|previously|currently|presently) (been )?(employed|work(ed)?) (by|at|for|with)\b|\b(been )?employed (by|at|with)\b|^have you worked (at|for)\b|^are you (a )?(currently? )?(an? )?[\w&. ]{2,40} employee\W*$|^are you (currently )?an? (current )?employee (at|of)\b`),
		not: regexp.MustCompile(`(?i)competitor|client|customer|partner|supplier|dealer|audit|government|\b(relatives?|friends?|family|anyone|someone|relationship)\b|^(which|what|who)\b|warehouse|start-?up|industry`)},
	{Key: "applied_before", Ask: "Have you applied to the company before?", Options: yn,
		re: regexp.MustCompile(`(?i)\b(previously|ever|before) applied\b|\bapplied (to|with|at|for)\b.{0,60}\b(before|previously|in the past)\b`)},
	{Key: "on_site", Ask: "Would you work in the office or hybrid for the jobs you apply to?", Options: yn,
		re:  regexp.MustCompile(`(?i)\b(willing|able|comfortable|committed|open|meet this requirement)\b.*\b(on-?\s?site|office|hybrid)\b|\b(on-?\s?site|office|hybrid)\b.*\b(willing|able|comfortable|committed|open)\b`),
		not: regexp.MustCompile(`(?i)currently (located|based|live)|\breside|commut|without restriction|\brelocat|share where|which (of|location|office)|contractor|\bshifts?\b|rotation|24/7|weekend|overnight|\b(are|be) you (currently )?(located|based|living)|you be located|\d+[- ](consecutive )?(week|month)|` + monthWord + ` \d`)},
	{Key: "background", Ask: "Do you agree to a background check or drug test after an offer?", Options: yn,
		re: regexp.MustCompile(`(?i)background (check|screen|investigation)|drug (test|screen)|consumer reports?`), not: regexp.MustCompile(`(?i)\b(accurate|true and|truthful)\b|public trust|clearance|citizen|reside`)},
	{Key: "truthful", Ask: "May touchgrass confirm for you that what you send is true and complete?", Options: yn,
		re: regexp.MustCompile(`(?i)\b(certify|confirm|affirm|attest|declare|acknowledge)\b.{0,120}\b(true|accurate|correct|truthful)\b`)},
	{Key: "clearance", Ask: "Do you hold a government security clearance?", Options: yn,
		re: regexp.MustCompile(`(?i)\b(hold|have)\b.*\bclearance\b|^active security clearance`), not: regexp.MustCompile(`(?i)in the past|eligib|obtain`)},
	{Key: "address", Ask: "What is your street address?",
		re: regexp.MustCompile(`(?i)^\s*(what is your )?((home|street|mailing|physical|current|permanent|residential|full) )*address( \(?line 1\)?)?\W*$|^\W*(anschrift|straße( und| &)? ?(haus)?nummer|straße|adresse( postale)?|rue|direcci[óo]n|domicilio|endere[çc]o|morada|indirizzo|via|adres|straat( en huisnummer)?|ulica|gateadresse|gatuadress|katuosoite|住所|주소|地址)\W*$`)},
	{Key: "gpa", Ask: "What is your GPA or average grade?",
		re: regexp.MustCompile(`(?i)\bGPA\b|grade point average`), not: regexp.MustCompile(`(?i)scale|above|below|at least|minimum|higher|explain|why|\d`)},
	{Key: "referred", Ask: "Were you referred by someone at the company?", Options: yn,
		re: regexp.MustCompile(`(?i)\b(were|have|been) (you )?(been )?referred\b|\bwho referred you|^if\b.{0,20}employee referral.{0,80}\bname\b`), not: regexp.MustCompile(`(?i)how (did )?you hear?d? about this position|government`)},
	{Key: "sms", Ask: "May companies text you about your application?", Options: yn,
		re: regexp.MustCompile(`(?i)\bsms\b|text messages?|\b(updates?|messages?|notifications?)\b.{0,80}\b(mobile|cell|phone) ?(phone|number)`)},
	{Key: "future_roles", Ask: "May companies keep your details for other openings?", Options: yn,
		re: regexp.MustCompile(`(?i)future (opportunit|opening|role|position)|other open positions|all open positions`), not: regexp.MustCompile(`(?i)third[- ]part`)},
	{Key: "education", Ask: "What is your highest finished level of education?", Options: []string{"High school", "Bachelor's", "Master's", "Doctorate"},
		re: regexp.MustCompile(`(?i)highest (\w+ ){0,3}(education|degree|qualification)|(level of )?education (level )?(achieved|completed)|titulaci[oó]n m[aá]s alta|nivel de estudios|h[öo]chster? (\w*abschluss|bildungsstand)|niveau d.[ée]tudes|hoogst\w* (\w+ )?opleiding|titolo di studio|escolaridade|habilita[çc][õo]es( liter[áa]rias| acad[ée]micas)?\W*$|n[íi]vel de ensino|formaci[óo]n acad[ée]mica|wykszta[łl]cenie|最終学歴`)},
	{Key: "notice", Ask: "What is your notice period?",
		re: regexp.MustCompile(`(?i)notice period`)},
	{Key: "employer", Ask: "Who is your current or most recent employer?",
		re: regexp.MustCompile(`(?i)(current|most recent|present|latest)\)? (company|employer)\W*$|^\W*(現所属|現職|勤務先|aktueller arbeitgeber|employeur actuel|entreprise actuelle|empresa actual|empresa atual|azienda attuale|huidige werkgever|obecny pracodawca)(（.*）|\(.*\))?\W*$`), not: regexp.MustCompile(`(?i)notice|how (much|long|many)|contact|manager|address`)},
	{Key: "job_title", Ask: "What is your current or most recent job title?",
		re: regexp.MustCompile(`(?i)(current|most recent|present|latest) (job )?(title|role|position)\W*$|^\W*(aktuelle (position|stelle|funktion)|poste actuel|puesto actual|cargo atual|cargo actual|posizione attuale|huidige functie|obecne stanowisko)\W*$`)},
	{Key: "postal_code", Ask: "What is your postal code?",
		re: regexp.MustCompile(`(?i)^\s*(what is your )?(current )?(postal|zip|post) ?(code)?( ?/ ?(postal|zip|post) ?code)?\W*$|^\W*(plz|postleitzahl|code postal|c[óo]digo postal|cep|cap|codice postale|postcode|postnummer|postinumero|kod pocztowy|psč|郵便番号|邮编|우편번호)\W*$`)},
}

// pledge is a promise about how the application was written. Only the user can make it, and
// an answer touchgrass or an AI drafted may already have broken it.
var pledge = regexp.MustCompile(`(?i)plagiari|\bown words\b|\bAI\b.{0,60}\b(generat|assist|tool|content|use)|(use|used|using|help) (of )?(an? )?(AI|artificial|chatgpt|llm)|generated content`)

// TopicOf says which topic a question is about, or "".
func TopicOf(label string) string {
	l := strings.TrimSpace(requiredMark.ReplaceAllString(strings.TrimSpace(label), ""))
	if pledge.MatchString(l) || several(l) || twoInOne.MatchString(l) {
		return ""
	}
	last := l // the question itself, after what leads up to it
	if s := split(l); len(s) > 1 && strings.HasSuffix(l, "?") {
		last = strings.TrimSpace(s[len(s)-1])
	}
	found := ""
	for _, t := range Topics {
		if (t.re.MatchString(l) || t.re.MatchString(last)) && (t.not == nil || !t.not.MatchString(l)) {
			if aboutCompany[found] && aboutCompany[t.Key] && found != t.Key && orRe.MatchString(l) {
				return "" // "worked here or applied before?" is two questions
			}
			if found == "" {
				found = t.Key
			}
		}
	}
	if found != "referred" && follows.MatchString(l) {
		return "" // it hangs on an answer given above it
	}
	return found
}

var (
	twoInOne = regexp.MustCompile(`(?i).{30,}\bor (do|have|are|did|will) you\b`)
	follows  = regexp.MustCompile(`(?i)^if (you answered|yes|no|so)\b`)
)

var orRe = regexp.MustCompile(`(?i)\bor\b`)

// firstSay: the label wants something said besides the yes or no.
var firstSay = regexp.MustCompile(`(?i)^\s*(?:please )?(?:mention|state|share|provide|list|give|name|tell us|let us know)\b[^?]*?[.,;:]\s+\S|\bif (?:so|yes),? (?:please )?(?:explain|specify|describe|provide|give|tell)\b`)

// choose turns the user's answer to a topic into this form's own wording. With options it
// answers only when exactly one of them says the same thing.
func choose(f Field, topic, fact string) string {
	fact = strings.TrimSpace(fact)
	if topic == "citizenship" {
		if country := places.In(f.Label); country != "" { // "Are you a U.S. citizen?"
			mine := places.In(fact)
			if mine == "" {
				return ""
			}
			fact = yesNo(mine == country)
		}
	}
	if fact == "" {
		return ""
	}
	if topic == "truthful" {
		switch {
		case !strings.EqualFold(fact, "yes"):
			return ""
		case f.Kind == "checkbox":
			return "yes"
		case len(f.Options) > 0:
			return pick(f.Options, agreeRe)
		}
	}
	if len(f.Options) == 0 {
		low := strings.ToLower(f.Label)
		asked, yn := yesNoQuestion(f), strings.EqualFold(fact, "yes") || strings.EqualFold(fact, "no")
		if asked && !yn && topic != "education" { // "May we contact your current employer?"
			return ""
		}
		if yn && firstSay.MatchString(f.Label) || topic == "referred" && strings.Contains(low, "heard") { // "Mention your location. Are you open to hybrid work?"
			return ""
		}
		if yn && !asked && topic != "referred" && topic != "truthful" && !strings.Contains(low, "n/a") && !strings.Contains(low, "yes or no") {
			return ""
		}
		if strings.EqualFold(fact, "no") && (topic == "referred" && !strings.HasPrefix(low, "were") || strings.Contains(low, "n/a")) {
			return "N/A"
		}
		return fact
	}
	low := strings.ToLower(fact)
	var re *regexp.Regexp
	switch {
	case low == "yes":
		re = regexp.MustCompile(`(?i)^\s*yes\b`)
	case low == "no":
		re = regexp.MustCompile(`(?i)^\s*(no|none|n/a)\b|\b(have|has) (not|never)\b|\bam not\b`)
	case topic == "education":
		stem := map[string]string{"h": `high ?school|secondary|abitur|baccalaur[ée]at|bachillerato|ensino secund|12\.?[ºo] ano|maturit|matura|高校`, "b": `bachelor|licen[cs]iatura|\blicen[cs]e\b|\bgrado\b|laurea triennale|licencjat|kandidat|学士`, "m": `master|mestrado|m[áa]ster|ma[îi]trise|magister|laurea magistrale|修士`, "d": `doctor|ph\.?d|doutor|doktor|dottorat|博士`}[low[:1]]
		if stem == "" {
			return ""
		}
		re = regexp.MustCompile(`(?i)` + stem)
	default:
		re = regexp.MustCompile(`(?i)^\s*` + regexp.QuoteMeta(fact) + `\s*$`)
	}
	hit := ""
	for _, o := range f.Options {
		if re.MatchString(o) {
			if hit != "" {
				return ""
			}
			hit = o
		}
	}
	return hit
}

var livesIn = regexp.MustCompile(`(?i)^(?:this [^.?!]{0,80}[.!] )?(?:are you|do you)(?: currently| presently)? (?:located|based|living|live|reside|residing) in (?:the )?([^,?]{2,40}?)\s*\?*$`)

// livesHere answers "Are you currently based in Spain?" from where the user lives. A city or
// region in their own country stays open: the form may mean a commute.
func (p Profile) livesHere(label string) string {
	m := livesIn.FindStringSubmatch(strings.TrimSpace(requiredMark.ReplaceAllString(strings.TrimSpace(label), "")))
	home := places.In(p.Country)
	if m == nil || home == "" {
		return ""
	}
	there := places.In(m[1])
	if there == "" {
		there = places.Of(m[1])
	}
	switch {
	case there == "":
		return ""
	case there != home:
		return "No"
	}
	name := strings.TrimSpace(m[1])
	if places.In(name) != "" && (!strings.Contains(name, " ") || strings.EqualFold(name, places.Title(there)) || strings.EqualFold(name, "United States of America")) {
		return "Yes"
	}
	return ""
}
