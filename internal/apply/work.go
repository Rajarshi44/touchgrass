package apply

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/browser"
)

// Many employers want the work history typed in again, one block for each job, though it
// stands in the CV. touchgrass copies it from there, block by block.

// Job is one position from the user's CV. A month of 0 means that only the year is known.
type Job struct {
	Title, Company                       string
	FromYear, FromMonth, ToYear, ToMonth int
	Now                                  bool
	Duties                               string
}

type workKey struct {
	key string
	re  *regexp.Regexp
}

const lead, tail = `(?i)^\W*(?:name of (?:the |your )?|your |the )?(?:`, `)(?: name)?(?: \((?:mm|yyyy|month|year)[^)]*\))?\W*$`

var workKeys = []workKey{
	{"work_employer", regexp.MustCompile(lead + `employer|(?:current|present|most recent|last|latest)(?: or (?:most recent|last|previous))? (?:employer|company)|company|company or organi[sz]ation|organi[sz]ation|arbeitgeber|firma|unternehmen|employeur|entreprise|soci[ée]t[ée]|empresa|empleador|werkgever|bedrijf|azienda|datore di lavoro|empregador|pracodawca|arbetsgivare|arbejdsgiver|arbeidsgiver|会社名|企業名|勤務先|회사명|公司名称` + tail)},
	{"work_title", regexp.MustCompile(lead + `job title|position|position title|position held|role|role title|title|stelle|stellenbezeichnung|t[äa]tigkeit|berufsbezeichnung|poste|poste occup[ée]|intitul[ée] du poste|puesto|cargo|functie|functietitel|mansione|ruolo|stanowisko|befattning|stilling|役職|職種|직책|职位|departments? ?/ ?title|部署・役職` + tail)},
	{"work_from", regexp.MustCompile(lead + `from|from date|date from|employed from|employed since|in post since|start|start date|start month|started|started in|von|ab|beginn|startdatum|du|d[ée]but|date de d[ée]but|desde|fecha de inicio|inicio|van|begindatum|dal|data di inizio|data de in[íi]cio|od|fr[åa]n|fra|入社年月|開始|시작일|开始时间` + tail)},
	{"work_to", regexp.MustCompile(lead + `to|to date|date to|until|end|end date|end month|ended|ended in|employed to|employed until|bis|ende|enddatum|au|fin|date de fin|hasta|fecha de fin|fin|tot|einddatum|al|data di fine|data de t[ée]rmino|do|till|til|退社年月|終了|종료일|结束时间` + tail)},
	{"work_now", regexp.MustCompile(`(?i)\b(currently|still|presently) (work|employed|here)|\b(current|present) (job|position|role|employer|employment)\b|derzeit(ige)?\b|aktuelle (stelle|position)|poste actuel|en poste|trabajo actual|actualmente|huidige (baan|functie|werkgever)|attualmente|trabalho atual|在職中|재직`)},
	{"work_duties", regexp.MustCompile(`(?i)^\W*((main|key|your) )?(duties|responsibilities|tasks|job description|role description|description|what did you do|aufgaben|missions?|funciones|taken|mansioni)( and (duties|responsibilities|achievements))?\W*$`)},
}

var otherBlock = regexp.MustCompile(`(?i)\b(school|universit|college|institution|degree|course|qualification|hochschule|schule|abschluss|[ée]cole|dipl[ôo]me|universidad|titulaci|opleiding|referee?|reference|licen[cs]e|certificat)`)

var yearOrMonth = regexp.MustCompile(`(?i)^(.+): (year|month)$`)

func workKeyOf(f Field) string {
	if len(f.Label) > 90 {
		return ""
	}
	label := strings.TrimSpace(requiredMark.ReplaceAllString(f.Label, ""))
	if m := yearOrMonth.FindStringSubmatch(label); m != nil && len(f.Options) > 0 { // two lists for one date
		k := workKeyOf(Field{Label: m[1], Kind: "text"})
		if k == "work_from" || k == "work_to" {
			if strings.EqualFold(m[2], "month") {
				k += "_month"
			}
			return k
		}
	}
	for _, k := range workKeys {
		if (k.key == "work_now") == (f.Kind == "checkbox") && k.re.MatchString(label) {
			return k.key
		}
	}
	return ""
}

// AboutOneJob says that a question belongs to one block of a work history: its answer is
// right for that block only and never for another form.
func AboutOneJob(f Field) bool { return f.Nth > 0 || workKeyOf(f) != "" }

// workBlocks gives, for each field, its part in the work history and the block it stands in.
// Without an employer, a job title and a start date there is no work history on the page.
func workBlocks(fields []Field) (keys []string, block []int, n int) {
	keys, block = make([]string, len(fields)), make([]int, len(fields))
	in, seen, has := false, map[string]bool{}, map[string]bool{}
	for i, f := range fields {
		k := workKeyOf(f)
		switch {
		case otherBlock.MatchString(f.Label):
			in = false
			continue
		case k == "":
			continue
		case k == "work_employer" || k == "work_title":
			if !in || seen[k] {
				in, seen = true, map[string]bool{}
				n++
			}
		case !in:
			continue
		}
		if seen[k] {
			continue
		}
		seen[k], has[k] = true, true
		keys[i], block[i] = k, n-1
	}
	if !has["work_employer"] || !has["work_title"] || !has["work_from"] {
		return make([]string, len(fields)), block, 0
	}
	// A block without an employer is no job: "Title" at the top of a form means Mr or Ms, and
	// counting it would move every job of the CV by one.
	real, place := map[int]bool{}, map[int]int{}
	for i, k := range keys {
		real[block[i]] = real[block[i]] || k == "work_employer"
	}
	for i, k := range keys {
		if k == "" {
			continue
		}
		if !real[block[i]] {
			keys[i], block[i] = "", 0
			continue
		}
		if _, ok := place[block[i]]; !ok {
			place[block[i]] = len(place)
		}
		block[i] = place[block[i]]
	}
	return keys, block, len(place)
}

const cvJobs = "cv: your work history"

// fillWork answers the blocks of a work history from the jobs in the CV.
func (p Profile) fillWork(keyed []Answer) {
	fields := make([]Field, len(keyed))
	for i, a := range keyed {
		fields[i] = a.Field
	}
	keys, block, n := workBlocks(fields)
	if n == 0 {
		return
	}
	// What stands between an employer's name and the end of that job is about the employer: its
	// town and its phone number, not the user's.
	first, last := map[int]int{}, map[int]int{}
	for i, k := range keys {
		if k == "" {
			continue
		}
		if _, ok := first[block[i]]; !ok {
			first[block[i]] = i
		}
		last[block[i]] = i
	}
	for b := range first {
		for i := first[b] + 1; i < last[b]; i++ {
			if a := &keyed[i]; keys[i] == "" && a.Kind != "file" && a.Kind != "checkbox" {
				if a.Key = "work_other"; a.Required {
					a.Need = "it asks about the employer, and your CV doesn't say: write it yourself"
				} else {
					a.Source = "skipped"
				}
			}
		}
	}
	tick := map[int]bool{} // blocks with a box for "I still work here"
	for i, k := range keys {
		tick[block[i]] = tick[block[i]] || k == "work_now"
	}
	for i := range keyed {
		a, k := &keyed[i], keys[i]
		if k == "" {
			continue
		}
		a.Key = k
		if len(p.Jobs) == 0 {
			if a.Required && k != "work_now" {
				a.Need = "touchgrass could not read every job in your CV with certainty: write this one yourself"
			}
			continue
		}
		if block[i] >= len(p.Jobs) {
			if a.Required && k != "work_now" {
				a.Need = "your CV has no further job for this block"
			}
			continue
		}
		j, v := p.Jobs[block[i]], ""
		switch k {
		case "work_employer":
			v = j.Company
		case "work_title":
			v = j.Title
		case "work_from":
			v = monthFor(a.Field, j.FromYear, j.FromMonth)
		case "work_to":
			switch {
			case !j.Now || j.ToYear > 0 && !tick[block[i]]:
				v = monthFor(a.Field, j.ToYear, j.ToMonth)
			case tick[block[i]] || !a.Required:
				a.Source = cvJobs // left empty: the box says it
				continue
			case a.Kind == "text" && a.Shows == "":
				v = "Present"
			default:
				a.Need = "you still work there, and the form has no box for that: choose what to put"
				continue
			}
		case "work_from_month":
			v = monthOption(a.Options, j.FromMonth)
		case "work_to_month":
			if j.Now {
				if a.Source = cvJobs; !tick[block[i]] && a.Required {
					a.Source, a.Need = "", "you still work there, and the form has no box for that: choose what to put"
				}
				continue
			}
			v = monthOption(a.Options, j.ToMonth)
		case "work_now":
			if !j.Now {
				a.Source = "skipped"
				continue
			}
			v = "yes"
		case "work_duties":
			v = j.Duties
			if a.Max > 0 && len([]rune(v)) > a.Max {
				v = wholeLines(v, a.Max)
			}
		}
		if len(a.Options) > 0 && a.Kind != "checkbox" {
			v = option(a.Options, v)
		}
		if v != "" {
			a.Answer, a.Source = v, cvJobs
		} else if a.Required {
			a.Need = "your CV doesn't say this exactly enough for this form"
		} else {
			a.Source = "skipped"
		}
	}
}

// wholeLines keeps as many lines as fit.
func wholeLines(s string, limit int) string {
	out := ""
	for _, l := range strings.Split(s, "\n") {
		if len([]rune(out))+len([]rune(l))+1 > limit {
			break
		}
		out = strings.TrimPrefix(out+"\n"+l, "\n")
	}
	return out
}

// monthFor writes a month the way the field takes it, or "" when it wants more than is known.
func monthFor(f Field, y, m int) string {
	ask := strings.ToLower(f.Label + " " + f.Hint + " " + f.Shows)
	switch {
	case y == 0:
		return ""
	case f.Kind == "date" || dayShape.MatchString(ask): // the day stands in no CV
		return ""
	case len(f.Options) > 0, f.Kind == "number", regexp.MustCompile(`\b(year|yyyy|jahr|ann[ée]e|año|jaar)\b`).MatchString(ask) && !regexp.MustCompile(`mm|month|monat|mois|mes\b|maand`).MatchString(ask):
		return fmt.Sprint(y)
	case m == 0:
		if strings.Contains(ask, "yyyy-mm") || strings.Contains(ask, "mm") {
			return ""
		}
		return fmt.Sprint(y)
	case strings.Contains(ask, "yyyy-mm"):
		return fmt.Sprintf("%d-%02d", y, m)
	case regexp.MustCompile(`mm ?[/.-] ?(yy|jj|aa)`).MatchString(ask):
		sep := regexp.MustCompile(`mm ?([/.-])`).FindStringSubmatch(ask)[1]
		return fmt.Sprintf("%02d%s%d", m, sep, y)
	}
	return fmt.Sprintf("%s %d", time.Month(m).String()[:3], y)
}

// monthOption finds a month in a list of 1 to 12, or of names.
func monthOption(options []string, m int) string {
	if m < 1 || m > 12 {
		return ""
	}
	name := time.Month(m).String()
	return firstNon(option(options, fmt.Sprint(m)), option(options, fmt.Sprintf("%02d", m)), option(options, name), option(options, name[:3]))
}

type jobsKey struct{}

// WithJobs tells a run how many jobs the CV holds, so that it can ask the form for more blocks.
func WithJobs(ctx context.Context, n int) context.Context {
	return context.WithValue(ctx, jobsKey{}, n)
}

// moreBlocks presses "Add another position" until the page has a block for every job.
func moreBlocks(ctx context.Context, tab *browser.Tab, page Page) Page {
	want, _ := ctx.Value(jobsKey{}).(int)
	for try := 0; try < 12; try++ {
		if _, _, n := workBlocks(page.Fields); n == 0 || n >= want {
			return page
		}
		if _, err := Click(ctx, tab, "more"); err != nil {
			return page
		}
		next, err := changed(ctx, tab, page, 3*time.Second)
		if err != nil || len(next.Fields) <= len(page.Fields) {
			return page
		}
		page = next
	}
	return page
}
