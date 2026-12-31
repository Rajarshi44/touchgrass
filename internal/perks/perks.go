// Package perks reads what a posting offers beyond the job itself: visa help, housing,
// relocation, stated pay, and care for the people who work there. It uses plain rules,
// no AI, and keeps the posting's own sentence as proof of everything it reports.
package perks

import (
	_ "embed"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// The factors, most valuable to someone moving abroad first.
const (
	Visa    = "visa"
	Housing = "housing"
	Move    = "move"
	Pay     = "pay"
	Care    = "care"
)

// Factors lists every factor with its label and its share of a company's 100 points.
var Factors = []struct {
	Key, Label string
	Weight     float64
}{
	{Visa, "Visa", 25}, {Housing, "Housing", 20}, {Move, "Relocation & flights", 15}, {Pay, "Pay", 20}, {Care, "Care & flexibility", 20},
}

// Evidence is one sentence of a posting that settles a factor.
type Evidence struct {
	Factor string `json:"factor"`
	Kind   string `json:"kind,omitempty"` // for care: which sort (flexible hours, parental leave…)
	Holds  bool   `json:"holds"`          // false: the posting says it does not offer this
	Quote  string `json:"quote"`
}

type rule struct {
	factor, kind string
	yes          *regexp.Regexp
}

// stems holds, for each rule, words of which a sentence must contain one before the rule can
// match (lower case, parts of words). Looking for them first is what makes reading fast:
// most sentences have none. A rule that gains an alternative needs its word here too.
var stems = map[string][]string{
	Visa + "/":                           {"visa", "permit", "visum", "ビザ", "在留資格", "签证"},
	Housing + "/":                        {"housing", "accom", "lodging", "rent", "apartment", "住宅", "家賃", "社宅", "寮", "宿泊", "nhà ở", "mietzuschuss", "dienstwohnung", "wohnungssuche", "logement", "alojamiento", "住宿", "宿舍", "住房", "숙소", "기숙사"},
	Move + "/":                           {"relocat", "flight", "airfare", "ticket", "引越", "赴任", "渡航", "航空券", "vé máy bay", "umzug", "이주"},
	Care + "/flexible hours":             {"flex", "フレックス", "gleitzeit", "탄력"},
	Care + "/remote work":                {"work from", "hybrid", "remote", "home", "リモート", "在宅"},
	Care + "/parental leave & childcare": {"parental", "maternity", "paternity", "child", "育休", "育児休", "産休", "elternzeit", "kita", "육아"},
	Care + "/generous time off":          {"pto", "vacation", "holiday", "leave", "time off", "day", "sabbatical", "年間休日", "tage"},
	Care + "/learning budget":            {"budget", "allowance", "stipend", "reimbursement", "tuition", "書籍", "学習", "資格"},
	Care + "/language lessons":           {"language", "japanese", "german", "english", "french", "dutch", "日本語", "英語", "語学", "kurs"},
	Care + "/health & mental health":     {"health", "medical"},
}

// mayMatch reports whether a rule has a chance on a text given in lower case.
func (r rule) mayMatch(low string) bool {
	for _, w := range stems[r.factor+"/"+r.kind] {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

var rules = []rule{
	{Visa, "", regexp.MustCompile(`(?i)\b(visas?|work permits?)\b.{0,60}\b(sponsor\w*|support\w*|assist\w*|provided|available|covered|arranged|process(ing|ed) (is|for)|free)|\b(sponsor\w*|support\w*|provid\w*|assist\w*|help\w*|cover\w*|free|arrange\w*)\b.{0,50}\b(visas?|work permits?)\b|(ビザ|visa|在留資格).{0,12}(サポート|支援|取得|手配|補助)|\bvisum.{0,40}(unterstütz|hilf|übern)|(unterstütz|hilf).{0,40}\bvisum|hỗ trợ.{0,30}visa|chi trả.{0,30}visa|签证.{0,8}(支持|协助|办理)`)},
	{Housing, "", regexp.MustCompile(`(?i)\b(housing|accomm?odations?|lodging|rent(al)?|apartments?)\b.{0,20}\b(allowance|provided|support|assistance|stipend|subsid\w+|included|covered|arrange\w*|expenses|package)\b|\b(housing|accomm?odation)\b.{0,45}\bprovided\b|\b(provid\w*|free|company[- ]paid|furnished|temporary|subsidi[sz]ed|corporate|arrange)\b.{0,25}\b(housing|accomm?odation|apartments?|lodging)\b|住宅手当|家賃補助|家賃手当|借上.{0,2}社宅|社宅|社員寮|独身寮|寮完備|寮あり|住宅補助|宿泊先.{0,4}手配|hỗ trợ.{0,12}nhà ở|mietzuschuss|dienstwohnung|wohnungssuche|aide au logement|logement fourni|alojamiento (incluido|proporcionado)|提供.{0,4}(住宿|宿舍)|住房补贴|숙소 (제공|지원)|기숙사`)},
	{Move, "", regexp.MustCompile(`(?i)\brelocation\b.{0,20}\b(package|support|assistance|bonus|allowance|budget|provided|benefits?|covered|reimburs\w+|stipend|expenses|costs?|offered|available)\b|\b(support|help|assist\w*|cover|pay|reimburse|sponsor|paid|offer|provide)\b.{0,40}\brelocat\w+|\b(flights?|airfare|(air|flight|plane) tickets?)\b.{0,40}\b(provided|covered|paid|reimburs\w+|allowance|home|included)\b|\b(free|annual|paid|cover\w*|provide\w*)\b.{0,20}\b(flights?|airfare|(air|flight|plane) tickets?)\b|引越.{0,8}(支援|補助|手当|費用|サポート)|赴任(旅費|手当|費用)|渡航(費|サポート|支援)|航空券|vé máy bay|umzug.{0,25}(unterstütz|kosten|hilf|paket)|unterstütz.{0,25}umzug|이주 지원`)},
	{Care, "flexible hours", regexp.MustCompile(`(?i)\bflex(ible|time)?[- ]?(working )?(hours|time|schedules?)\b|\bflextime\b|フレックス|gleitzeit|flexible arbeitszeit|horario flexible|horaires flexibles|탄력근무`)},
	{Care, "remote work", regexp.MustCompile(`(?i)\b(work from (home|anywhere)|hybrid (work|working|model|policy)|remote[- ]first)\b|リモートワーク|在宅勤務|フルリモート|homeoffice|home[- ]office`)},
	{Care, "parental leave & childcare", regexp.MustCompile(`(?i)\b(parental|maternity|paternity) leave\b|\bchild ?care\b|育休|育児休|産休|elternzeit|kita|육아휴직`)},
	{Care, "generous time off", regexp.MustCompile(`(?i)\b(unlimited|generous|2[5-9]|3\d) (days )?(of )?(paid )?(pto|vacation|holidays?|annual leave|time off|leave)\b|\bfour[- ]day (work ?)?week\b|\bsabbatical|年間休日1[2-9]\d日|(2[8-9]|3\d) (tage|urlaubstage)`)},
	{Care, "learning budget", regexp.MustCompile(`(?i)\b(learning|training|education|conference|development)( and \w+| & \w+)? (budget|allowance|stipend|reimbursement)\b|\btuition (reimbursement|assistance)|書籍購入|学習支援|資格取得支援|weiterbildungsbudget`)},
	{Care, "language lessons", regexp.MustCompile(`(?i)\b(language|japanese|german|english|french|dutch) (lessons?|classes|courses?|learning (support|program\w*)|training)\b|(日本語|英語|語学).{0,6}(学習|研修|レッスン|支援)|(deutsch|sprach)kurs`)},
	{Care, "health & mental health", regexp.MustCompile(`(?i)\bmental health\b|\b(private|full|comprehensive|premium|global) (medical|health) (insurance|cover\w*|care)|\bhealth insurance\b.{0,30}\b(family|dependents)`)},
}

var (
	// Words that turn an offer into its opposite.
	negated = regexp.MustCompile(`(?i)\b(no|not|cannot|can't|can’t|unable|won't|won’t|unavailable|don't|don’t|doesn't|doesn’t|isn't|isn’t|aren't|aren’t|without|neither|nor|unfortunately|ineligible)\b|(不可|ありません|できません|対象外|なし)|\bkeine?\b`)
	// "Accommodation" in most US, UK and Canadian postings means help for disabled applicants.
	notHousing = regexp.MustCompile(`(?i)disab|reasonable|adjustment|(need|required|requir\w+) (an? |any |your )?accomm|accommodations? (or|and) (other )?(adjust|assist)|application process|(order|help\w*) to apply|regulations|rental car|car rental|workspace|onboarding logistics|mortgage|applicant|recruit|interview|hiring process|selection process|religio|special needs|accessib|accommodations? (request|for (qualified|individuals|candidates))|request\w* (an )?accomm|business (trip|travel)|client site|outstation|hotel|secondment|travel will be|work-related travel|travel and accomm|travel expenses`)
	// "Requires relocation" and "must relocate" ask; they don't offer.
	notMove   = regexp.MustCompile(`(?i)\b(must|require[sd]?|willing\w*|able|ready|open) (to )?(be )?(relocat|(for )?relocation)|relocation (is )?required|willing\w* .{0,20}relocat`)
	flightJob = regexp.MustCompile(`(?i)flight (software|control|test|hardware|dynamics|safety|operations|simulat|computer|systems?|crew)`)
	// "Must already have a visa" is a demand.
	notVisa = regexp.MustCompile(`(?i)\b(must (have|hold|possess)|valid|existing|current|require[sd]?|need) .{0,25}\b(visa|work permit)\b.{0,20}$|(credit|debit) card|visa (inc|direct|network)\b|visa,? (mastercard|amex)|application are not eligible`)
	// A heading, a form field left open, a question or product work: none of them is an offer.
	noVisaClaim = regexp.MustCompile(`(?i)^visa sponsorship( details)?\W*$|^visa sponsorship\W{1,4}(other|unknown|unclear|not (stated|specified|sure)|n/?a|tbd)\b|\bbin sponsorship|^do you\b|\bfuture require|\bbefore visa\b|\b(check|confirm|ask|discuss) with (the |your )?(employer|recruiter|hiring)|\bvisa processing (faster|simpler|easier)`)
	// Refusals that put the "no" far from the word visa.
	visaRefused = regexp.MustCompile(`(?i)\bnot (\w+ )?(available|offered|provided) as standard|\b(unable|not able|cannot|can't|can’t) (to )?(consider|hire|accept|employ)\b|^visa sponsorship\W{1,4}u\.?s\b|\bsupport future h-?1b sponsorship at this time`)
	breaks      = regexp.MustCompile(`[\n。！!？?；;]+|\.\s+|\s[•·●■▪|]\s?`)
	spaces      = regexp.MustCompile(`\s+`)
	markup      = regexp.MustCompile(`^[\s*#•·●■▪◆・※\-–>]+|[\s*]+$|\*\*`)
)

// Read returns the evidence in a posting, at most one sentence per factor and kind.
// Where a posting contradicts itself, the refusal wins.
func Read(text string) []Evidence {
	var likely []rule
	low := strings.ToLower(text)
	for _, r := range rules {
		if r.mayMatch(low) {
			likely = append(likely, r)
		}
	}
	if len(likely) == 0 {
		return nil
	}
	at := map[string]int{}
	var out []Evidence
	for _, s := range breaks.Split(text, -1) {
		if s = strings.TrimSpace(markup.ReplaceAllString(spaces.ReplaceAllString(s, " "), "")); len(s) < 4 {
			continue
		}
		low := strings.ToLower(s)
		for _, r := range likely {
			if !r.mayMatch(low) {
				continue
			}
			m := r.yes.FindStringIndex(s)
			if m == nil {
				continue
			}
			holds := true
			switch r.factor {
			case Visa:
				if noVisaClaim.MatchString(s) || notVisa.MatchString(s) && !strings.Contains(strings.ToLower(s), "sponsor") {
					continue
				}
				holds = !visaRefused.MatchString(s) && !negated.MatchString(near(s, m, 60))
			case Housing:
				if notHousing.MatchString(s) {
					continue
				}
				holds = !negated.MatchString(near(s, m, 25))
			case Move:
				if notMove.MatchString(s) || flightJob.MatchString(s) {
					continue
				}
				holds = !negated.MatchString(near(s, m, 40))
			default:
				if strings.Contains(s, "コアタイムなし") { // "no core time" is the good kind of no
					break
				}
				if negated.MatchString(near(s, m, 20)) {
					continue // a missing extra is no black mark
				}
			}
			e := Evidence{r.factor, r.kind, holds, clip(s, m)}
			k := r.factor + "/" + r.kind
			if i, ok := at[k]; !ok {
				at[k] = len(out)
				out = append(out, e)
			} else if out[i].Holds && !holds {
				out[i] = e
			}
		}
	}
	return out
}

// notRequired is a "no" that is good news and says nothing about the offer beside it.
var notRequired = regexp.MustCompile(`(?i)\bno\b[^,;(]{0,40}\b(required|needed|necessary)\b`)

// near is the match with n bytes of context on each side.
func near(s string, m []int, n int) string {
	return notRequired.ReplaceAllString(s[max(0, m[0]-n):min(len(s), m[1]+n)], "")
}

// clip keeps a quote readable: the part of a long sentence around the match.
func clip(s string, m []int) string {
	r := []rune(s)
	if len(r) <= 220 {
		return s
	}
	mid := len([]rune(s[:m[0]]))
	from := max(0, mid-80)
	to := min(len(r), from+220)
	q := strings.TrimSpace(string(r[from:to]))
	if from > 0 {
		q = "…" + q
	}
	if to < len(r) {
		q += "…"
	}
	return q
}

// ---------- warnings ----------

var (
	noExperience = regexp.MustCompile(`(?i)\bno (prior |previous |work )?experience (is )?(required|needed|necessary)|\b(someone|anyone|people|candidates|applicants|those) without (any )?experience`)
	tooEasy      = regexp.MustCompile(`(?i)looking to gain experience|no english (is )?(required|needed)|(perfect|ideal|suitable) for (recent |fresh )?graduates|open to all nationalities`)
	feeAsked     = regexp.MustCompile(`(?i)\b(processing|registration|application|security|training|placement|agency) (fee|deposit)s?\b.{0,60}\b(pay\w*|required|refundable|charged|applicant|candidate)|\bpay\b.{0,30}\b(visa|processing|registration) (fee|cost)`)
	noFee        = regexp.MustCompile(`(?i)\b(never|not|no|don't|do not|without)\b.{0,60}\b(fee|deposit|pay)`)
	chatContact  = regexp.MustCompile(`(?i)\b(whats ?app|telegram)\b.{0,30}(\+?\d[\d\s-]{7,}|@\w+|wa\.me|t\.me)|(wa\.me|t\.me)/|\b[\w.+-]+@(gmail|yahoo|hotmail|outlook)\.com`)
	agency       = regexp.MustCompile(`(?i)\b(recruit\w*|staffing|manpower|talent (services|solutions|acquisition|partners)|headhunt\w*|employment agency|personnel|work corp)\b|\btalents?\s*$|人材|リクルート|転職|ギークリー`)
	// Names of agencies that post other companies' jobs, and sites that post them again as their own.
	reposter  = regexp.MustCompile(`(?i)\b(hiring|hr solutions|consultancy services)\b|^(jobgether|crossing hurdles|lensa|jobs via dice|dice|hirefly|talentify|jobot|cybercoders|hardware-interview\.com)\b`)
	ourClient = regexp.MustCompile(`(?i)\b(our|my) client\b|\bon behalf of (our|a) client|\bclient company\b`)
)

// Warnings lists signs that an offer is not what it seems. The first one is the pattern
// of overseas job fraud: everything free, and nothing asked.
func Warnings(title, text string, found []Evidence) []string {
	var out []string
	all := title + "\n" + text
	free, housing := 0, false
	for _, e := range found {
		if e.Holds && (e.Factor == Visa || e.Factor == Housing || e.Factor == Move) {
			free++
			housing = housing || e.Factor == Housing
		}
	}
	// "Healthcare experience is not required" is a normal thing to say; needing no
	// experience at all and getting a home for it is not.
	if housing && (noExperience.MatchString(all) || free >= 2 && tooEasy.MatchString(all)) {
		out = append(out, "offers free housing and asks for little or no experience, a common pattern in job fraud")
	}
	if m := feeAsked.FindString(all); m != "" && !noFee.MatchString(sentenceWith(all, m)) {
		out = append(out, "seems to ask you for a fee or deposit; real employers don't")
	}
	if free >= 1 && chatContact.MatchString(all) {
		out = append(out, "asks you to apply by chat app or a free email address")
	}
	return out
}

func sentenceWith(text, part string) string {
	i := strings.Index(text, part)
	return text[max(0, i-80):min(len(text), i+len(part)+40)]
}

// Middleman reports whether a company's name says it fills other companies' jobs.
func Middleman(company string) bool {
	return agency.MatchString(company) || reposter.MatchString(company)
}

// Agency reports whether a recruiter posted this for someone else: the perks are then
// another company's.
func Agency(company, text string) bool {
	return Middleman(company) || ourClient.MatchString(text)
}

// ---------- pay ----------

//go:embed money.csv
var moneyCSV string // country, currency, currency units per US dollar, units that buy what $1 buys in the US (World Bank)

type money struct{ perUSD, ppp float64 }

var (
	moneyIn  = map[string]money{}   // by country
	currency = map[string]float64{} // by currency code: units per US dollar
)

func init() {
	for _, l := range strings.Fields(moneyCSV) {
		f := strings.Split(l, ",")
		fx, _ := strconv.ParseFloat(f[2], 64)
		ppp, _ := strconv.ParseFloat(f[3], 64)
		moneyIn[f[0]] = money{fx, ppp}
		if currency[f[1]] == 0 || f[0] == "de" {
			currency[f[1]] = fx
		}
	}
}

var salaryRe = regexp.MustCompile(`^(\d+)–(\d+) ([A-Z]{3}) a (year|month|week|day|hour)$`)

// BuyingPower turns a stated salary ("6000000–9000000 JPY a year") paid in a place into
// a year's pay in US-dollar buying power: what it buys there, not what it exchanges for.
// 0 = it can't be told.
func BuyingPower(salary, location string) float64 {
	m := salaryRe.FindStringSubmatch(strings.TrimSpace(salary))
	cc := places.Codes(location)
	if m == nil || len(cc) != 1 || moneyIn[cc[0]].ppp == 0 || currency[m[3]] == 0 {
		return 0
	}
	lo, _ := strconv.ParseFloat(m[1], 64)
	hi, _ := strconv.ParseFloat(m[2], 64)
	if lo <= 0 {
		lo = hi
	}
	year := (lo + hi) / 2 * map[string]float64{"year": 1, "month": 12, "week": 50, "day": 240, "hour": 1900}[m[4]]
	here := moneyIn[cc[0]]
	v := year / currency[m[3]] * here.perUSD / here.ppp
	if v < 1000 || v > 1500000 { // a mistyped period or currency
		return 0
	}
	return v
}

// PayPoints rates buying power from 0 ($25k a year) to 1 ($120k).
func PayPoints(v float64) float64 { return min(1, max(0, (v-25000)/95000)) }
