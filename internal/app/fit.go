package app

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/eligible"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/perks"
	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Reason is one plain fact behind a job's place in the list.
type Reason struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"` // good, warn or nothing
}

// Ranked is a job with where it stands and why.
type Ranked struct {
	Job store.Job `json:"job"`
	Fit int       `json:"fit"` // 0 to 100, worked out here without AI; the order of the list
	// Compared says whether Fit rests on the CV. When it does not, only the title, level,
	// place and date are known, and the number must not be shown as if it measured a fit.
	Compared bool     `json:"compared"`
	Why      []Reason `json:"why"`
	Country  string   `json:"country,omitempty"`
	Until    string   `json:"until,omitempty"` // last day to apply, YYYY-MM-DD
	Posted   string   `json:"posted,omitempty"`
	More     int      `json:"more,omitempty"` // the same role at the same company in the same country, listed again this many times
}

// ranker orders jobs by everything known without AI: the CV, the level and places the
// user wants, how fresh a posting is, what the company offers, and what the user said no to.
type ranker struct {
	s     config.Settings
	taste Taste
	gives map[string]map[string]map[string]bool // company key → factor → the countries its postings state it for
	own   map[string]map[string]bool            // posting address → what that posting itself states
	bad   map[string]bool                       // companies whose offers carry a fraud warning
	now   time.Time
	place map[string]string
	hasCV bool
	cv    string
	talks map[string]bool // language → the CV shows it
}

func (a *App) ranker() *ranker {
	r := &ranker{s: a.Settings(), taste: a.Taste(), gives: map[string]map[string]map[string]bool{}, own: map[string]map[string]bool{}, bad: map[string]bool{}, now: a.Now(), place: map[string]string{}, hasCV: a.HasCV(), talks: map[string]bool{}}
	if r.hasCV {
		r.cv, _ = a.CV()
	}
	offers, _ := a.DB.Offers(r.now.AddDate(0, 0, -120))
	for _, o := range offers {
		if o.Factor == "warning" {
			r.bad[o.Company] = true
		}
		if o.Holds {
			if r.own[o.URL] == nil {
				r.own[o.URL] = map[string]bool{}
			}
			r.own[o.URL][o.Factor] = true
			if r.gives[o.Company] == nil {
				r.gives[o.Company] = map[string]map[string]bool{}
			}
			if r.gives[o.Company][o.Factor] == nil {
				r.gives[o.Company][o.Factor] = map[string]bool{}
			}
			r.gives[o.Company][o.Factor][r.country(o.Location)] = true
		}
	}
	for k := range repeatedAds(offers) {
		r.bad[k] = true
	}
	return r
}

func (r *ranker) country(location string) string {
	if location == "" {
		return ""
	}
	c, ok := r.place[location]
	if !ok {
		c = places.Of(location)
		r.place[location] = c
	}
	return c
}

// mayWork reports whether the user can work in a country without a visa, as far as the settings say.
func (r *ranker) mayWork(country string) bool {
	permits := r.s.Apply.AuthorizedCountries
	if len(permits) == 0 {
		permits = []string{r.s.Candidate.Location}
	}
	for _, p := range permits {
		if strings.TrimSpace(p) != "" && places.Covers(p, country) {
			return true
		}
	}
	return false
}

// hidden says why a job should not be offered at all, or "".
func (r *ranker) hidden(j store.Job) string {
	k := store.CompanyKey(j.Company)
	switch {
	case r.taste.Companies[k] != "":
		return "a company you said no to"
	case r.bad[k]:
		return "signs of a fake job"
	}
	if t := until(j.Flags); t != "" && t < r.now.Format("2006-01-02") {
		return "its deadline has passed"
	}
	if marked(j.Flags, "closed") {
		return "it no longer takes applications"
	}
	return ""
}

// outside says why a job found earlier is not what the settings ask for now, or "". A job the
// user added or had scored stays.
func (r *ranker) outside(j store.Job) string {
	if j.Source == "manual" || j.Score != nil {
		return ""
	}
	return filter.Outside(r.s.Search, j.Title, j.Level, j.Location, j.Remote, j.YearsRequired)
}

func (r *ranker) rank(j store.Job) Ranked {
	out := Ranked{Job: j, Country: r.country(j.Location), Until: until(j.Flags), Compared: r.hasCV && j.Match != nil || j.Score != nil}
	add := func(tone, format string, args ...any) {
		out.Why = append(out.Why, Reason{Text: fmt.Sprintf(format, args...), Tone: tone})
	}
	p := 0.0
	if out.Until != "" && out.Until < r.now.Format("2006-01-02") { // one the user added: it stays, at the end
		p -= 50
		add("warn", "The last day to apply has passed")
	}

	// The CV: 45 points. A posting that names no skills says nothing either way.
	switch {
	case j.Match == nil || !r.hasCV:
		p += 18
	default:
		p += 45 * float64(*j.Match) / 100
		if *j.Match >= 60 {
			add("good", "%d%% of the skills it names are on your CV", *j.Match)
		} else if *j.Match < 30 {
			add("warn", "Few of the skills it names are on your CV")
		} else {
			add("", "%d%% of the skills it names are on your CV", *j.Match)
		}
	}

	// The kind of work: from 8 points for a title the user asked for to minus 6 for another trade.
	p += r.role(j.Title)

	// The level: 22 points, most for the one listed first in the settings.
	want := 0.35
	for i, l := range r.s.Search.Levels {
		if l == j.Level {
			want = max(0.4, 1-0.15*float64(i))
			break
		}
	}
	if len(r.s.Search.Levels) == 0 {
		want = 0.8
	}
	student := r.s.Candidate.GraduationDate > r.now.Format("2006-01")
	if student && j.Level == "intern" {
		want = 1
	}
	p += 22 * want
	if j.Level == "mid" && float64(j.YearsRequired) > r.s.Candidate.YearsExperience {
		p -= 4 * (float64(j.YearsRequired) - r.s.Candidate.YearsExperience)
		add("warn", "Asks for %d+ years", j.YearsRequired)
	}
	if n := r.taste.Levels[j.Level]; n > 0 {
		p -= min(18, 6*float64(n))
	}

	// How fresh it is: 15 points.
	at := j.FirstSeen
	if j.PostedAt != nil && !j.PostedAt.After(r.now) {
		at = *j.PostedAt
		out.Posted = at.Format(time.RFC3339)
	}
	switch days := r.now.Sub(at).Hours() / 24; {
	case days <= 1:
		p += 15
	case days <= 3:
		p += 13
	case days <= 7:
		p += 10
	case days <= 14:
		p += 6
	case days <= 30:
		p += 3
	}

	// The place: 10 points, and what the company does for people who have to move.
	// What the posting states itself, or what the company's others state for the same country.
	// An offer made in one country says nothing about a job in another.
	own, others := r.own[j.URL], r.gives[store.CompanyKey(j.Company)]
	visa := own[perks.Visa] || strings.Contains(j.Flags, "sponsors-visa")
	switch {
	case out.Country == "" && j.Remote:
		p += 9
	case out.Country == "":
		p += 4
	case r.mayWork(out.Country):
		p += 10
	case strings.Contains(j.Flags, "no-visa"):
		p -= 25
		add("warn", "Does not sponsor visas")
	case visa:
		p += 10
		add("good", "Helps with the visa")
	case out.Country != "" && others[perks.Visa][out.Country]:
		p += 7
		add("good", "The company's other postings here offer visa help")
	case j.Remote:
		p += 3
		add("warn", "Remote, but maybe only for people in %s", places.Title(out.Country))
	default:
		p += 4
		add("warn", "Visa help not stated")
	}
	if n := r.taste.Places[out.Country]; n > 0 && out.Country != "" {
		p -= min(18, 6*float64(n))
	}
	if own[perks.Housing] && !r.mayWork(out.Country) {
		p += 4
		add("good", "Offers housing")
	}
	if own[perks.Move] && !r.mayWork(out.Country) {
		p += 3
		add("good", "Pays for the move")
	}

	// What the posting states about itself.
	if marked(j.Flags, "asks-money") {
		p -= 30
		add("warn", "Asks you to pay something. Real employers don't")
	}
	if marked(j.Flags, "chat-interview") {
		p -= 15
		add("warn", "Interviews over a chat app, common in job fraud")
	}
	if marked(j.Flags, "unpaid") {
		p -= 12
		add("warn", "Says the work is not paid")
	}
	if r.hasCV {
		for _, f := range strings.Fields(j.Flags) {
			l, written := strings.CutPrefix(f, "in:")
			if !written {
				var needs bool
				if l, needs = strings.CutPrefix(f, "needs:"); !needs {
					continue
				}
			}
			if r.speaks(l) {
				continue
			}
			p -= 15
			if written {
				add("warn", "Written in %s, which your CV does not mention", l)
			} else {
				add("warn", "Asks for %s, which your CV does not mention", l)
			}
		}
	}

	// Words the user turned down before.
	if len(r.taste.Words) > 0 {
		minus := 0.0
		for _, w := range words(j.Title) {
			minus += 5 * float64(r.taste.Words[w])
		}
		p -= min(20, minus)
	}
	if perks.Middleman(j.Company) { // the employer is not named, and the job is often listed by it as well
		p -= 12
		add("warn", "Posted by a recruiter or job site, not the employer")
	}
	if strings.Contains(j.Flags, "reposted") {
		p -= 5
		add("warn", "Posted again and again")
	}
	if out.Until != "" {
		if t, err := time.Parse("2006-01-02", out.Until); err == nil {
			if d := int(math.Ceil(t.Sub(r.now).Hours() / 24)); d <= 14 {
				p += 5
			}
		}
	}
	if j.Score != nil { // a full scoring knows more than these rules
		p = 0.35*p + 0.65*20**j.Score
	}
	if !out.Compared { // every job says what its place in the list does not rest on
		if r.hasCV {
			add("", "Not compared with your CV: the text read so far names too few skills")
		} else {
			add("", "Not compared: add your CV first")
		}
	}
	out.Fit = int(max(0, min(100, p)) + 0.5)
	return out
}

// sameWork are words that name the same work in a job title.
var sameWork = map[string][]string{
	"developer": {"engineer"}, "programmer": {"engineer"}, "dev": {"engineer"}, "engineering": {"engineer"}, "development": {"engineer"},
	"sde": {"software", "engineer"}, "swe": {"software", "engineer"}, "programming": {"software", "engineer"},
	"fullstack": {"full", "stack", "software"}, "frontend": {"front", "end", "software"}, "backend": {"back", "end", "software"},
	"full": {"full", "software"}, "front": {"front", "software"}, "back": {"back", "software"}, "web": {"web", "software"},
	"android": {"android", "mobile", "software"}, "ios": {"ios", "mobile", "software"}, "ml": {"machine", "learning"}, "analytics": {"analyst"},
}

func workWords(title string) map[string]bool {
	out := map[string]bool{}
	for _, w := range words(title) {
		if same, ok := sameWork[w]; ok {
			for _, x := range same {
				out[x] = true
			}
			continue
		}
		out[w] = true
	}
	return out
}

// role compares a title with the roles the user wants. A title in another script than the
// roles can't be compared, which counts neither way.
func (r *ranker) role(title string) float64 {
	has, best, asked := workWords(title), 0.0, false
	for _, role := range r.s.Search.Roles {
		want, hit := workWords(role), 0
		if len(want) == 0 {
			continue
		}
		asked = true
		for w := range want {
			if has[w] {
				hit++
			}
		}
		best = max(best, float64(hit)/float64(len(want)))
	}
	if !asked || best == 0 && strings.IndexFunc(title, func(c rune) bool { return c > 0x2E7F }) >= 0 {
		return 1
	}
	return 14*best - 6
}

func (r *ranker) speaks(language string) bool {
	ok, known := r.talks[language]
	if !known {
		ok = eligible.Speaks(r.cv, language)
		r.talks[language] = ok
	}
	return ok
}

// marked reports whether a job carries a mark, as a whole word.
func marked(flags, mark string) bool { return slices.Contains(strings.Fields(flags), mark) }

func until(flags string) string {
	for _, f := range strings.Fields(flags) {
		if d, ok := strings.CutPrefix(f, "until:"); ok {
			return d
		}
	}
	return ""
}

// Rank says where one job stands and why.
func (a *App) Rank(j store.Job) Ranked { return a.ranker().rank(j) }

// ---------- the job list ----------

// JobQuery is what the job list is narrowed by. Everything is optional.
type JobQuery struct {
	Statuses []string
	Text     string
	Level    string
	Country  string // lower-case English name, or "remote"
	Days     int    // posted or first seen within this many days
	Visa     bool   // only where the user may work already, or the company helps with the visa
	All      bool   // also jobs outside the settings, found before those were changed
	Deadline bool   // only postings that state a last day to apply
	Sort     string // fit (default), new, deadline, score, company
	Offset   int
	Limit    int
}

// JobPage is one page of the job list and what can narrow it further.
type JobPage struct {
	Jobs      []Ranked       `json:"jobs"`
	Total     int            `json:"total"`
	Levels    map[string]int `json:"levels"`
	Countries []Count        `json:"countries"`
	Hidden    int            `json:"hidden"`  // left out: fake-job signs, companies turned down
	Outside   int            `json:"outside"` // left out: not what the settings ask for now
}

// Count is a name and how many jobs it has.
type Count struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	N     int    `json:"n"`
}

// Jobs lists jobs, best fit first unless asked otherwise.
func (a *App) Jobs(q JobQuery) (JobPage, error) {
	page := JobPage{Jobs: []Ranked{}, Levels: map[string]int{}, Countries: []Count{}}
	all, err := a.DB.List(store.Filter{Statuses: q.Statuses, Query: q.Text, Light: true})
	if err != nil {
		return page, err
	}
	r := a.ranker()
	undecided := map[string]bool{store.StatusNew: true, store.StatusEvaluated: true}
	var fits []Ranked
	for _, j := range all {
		if undecided[j.Status] && (!j.Open || r.hidden(j) != "") {
			if j.Open {
				page.Hidden++
			}
			continue
		}
		if undecided[j.Status] && !q.All && r.outside(j) != "" {
			page.Outside++
			continue
		}
		x := r.rank(j)
		if q.Days > 0 {
			at := j.FirstSeen
			if j.PostedAt != nil {
				at = *j.PostedAt
			}
			if r.now.Sub(at) > time.Duration(q.Days)*24*time.Hour {
				continue
			}
		}
		if q.Deadline && x.Until == "" {
			continue
		}
		if q.Visa && !r.visaFine(x) {
			continue
		}
		fits = append(fits, x)
	}
	sortRanked(fits, q.Sort)
	fits = together(fits, undecided)
	countries := map[string]int{}
	var out []Ranked
	for _, x := range fits {
		j := x.Job
		inLevel := q.Level == "" || j.Level == q.Level
		inPlace := q.Country == "" || x.Country == q.Country || q.Country == "remote" && j.Remote
		if inPlace { // each count says what choosing it would show
			page.Levels[j.Level]++
		}
		if inLevel {
			countries[x.Country]++
			if j.Remote {
				countries["remote"]++
			}
		}
		if inLevel && inPlace {
			out = append(out, x)
		}
	}
	for name, n := range countries {
		if name == "" {
			continue
		}
		label := places.Title(name)
		if name == "remote" {
			label = "Remote"
		}
		page.Countries = append(page.Countries, Count{name, label, n})
	}
	sort.Slice(page.Countries, func(i, k int) bool {
		x, y := page.Countries[i], page.Countries[k]
		return x.N > y.N || x.N == y.N && x.Name < y.Name
	})
	page.Total = len(out)
	lo := min(max(0, q.Offset), len(out))
	if q.Limit <= 0 {
		q.Limit = 50
	}
	page.Jobs = append(page.Jobs, out[lo:min(lo+q.Limit, len(out))]...)
	return page, nil
}

// together shows one opening once: a big employer lists the same title in the same country
// ten times over, one for each team or city. The first in the list stands for the others.
func together(xs []Ranked, undecided map[string]bool) []Ranked {
	first := map[string]int{}
	out := xs[:0]
	for _, x := range xs {
		if undecided[x.Job.Status] {
			k := store.OpeningKey(x.Job.Company, x.Job.Title) + "|" + x.Country
			if i, ok := first[k]; ok {
				out[i].More++
				continue
			}
			first[k] = len(out)
		}
		out = append(out, x)
	}
	return out
}

// Twins lists the other open postings of a job's role at the same company in the same country.
func (a *App) Twins(j store.Job) []store.Job {
	r := a.ranker()
	same, _ := a.DB.List(store.Filter{Statuses: []string{store.StatusNew, store.StatusEvaluated}, Query: j.Company, OpenOnly: true, Light: true})
	var out []store.Job
	for _, x := range same {
		if x.ID != j.ID && store.OpeningKey(x.Company, x.Title) == store.OpeningKey(j.Company, j.Title) && r.country(x.Location) == r.country(j.Location) {
			out = append(out, x)
		}
	}
	return out
}

func (r *ranker) visaFine(x Ranked) bool {
	if x.Country == "" {
		return x.Job.Remote
	}
	return r.mayWork(x.Country) || !strings.Contains(x.Job.Flags, "no-visa") &&
		(strings.Contains(x.Job.Flags, "sponsors-visa") || r.own[x.Job.URL][perks.Visa] || r.gives[store.CompanyKey(x.Job.Company)][perks.Visa][x.Country])
}

func when(x Ranked) time.Time {
	if x.Job.PostedAt != nil {
		return *x.Job.PostedAt
	}
	return x.Job.FirstSeen
}

func sortRanked(xs []Ranked, by string) {
	less := func(x, y Ranked) bool {
		if x.Fit != y.Fit {
			return x.Fit > y.Fit
		}
		return when(x).After(when(y))
	}
	switch by {
	case "new":
		less = func(x, y Ranked) bool { return when(x).After(when(y)) }
	case "deadline":
		fit := less
		less = func(x, y Ranked) bool {
			if (x.Until == "") != (y.Until == "") {
				return x.Until != ""
			}
			if x.Until != y.Until {
				return x.Until < y.Until
			}
			return fit(x, y)
		}
	case "score":
		fit := less
		less = func(x, y Ranked) bool {
			if sx, sy := deref(x.Job.Score), deref(y.Job.Score); sx != sy {
				return sx > sy
			}
			return fit(x, y)
		}
	case "stage": // what moved last comes first
		at := func(x Ranked) time.Time {
			if x.Job.AppliedAt != nil {
				return *x.Job.AppliedAt
			}
			return x.Job.FirstSeen
		}
		less = func(x, y Ranked) bool { return at(x).After(at(y)) }
	case "company":
		less = func(x, y Ranked) bool { return strings.ToLower(x.Job.Company) < strings.ToLower(y.Job.Company) }
	}
	sort.SliceStable(xs, func(i, k int) bool { return less(xs[i], xs[k]) })
}
