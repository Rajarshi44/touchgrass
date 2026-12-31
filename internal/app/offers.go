package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/perks"
	"github.com/Rajarshi44/touchgrass/internal/scan"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// offerLog collects, during a scan, what each posting says its company offers.
type offerLog struct {
	mu  sync.Mutex
	now time.Time
	out []store.Offer
}

func (l *offerLog) read(p ats.Posting, company string) {
	key := store.CompanyKey(company)
	if key == "" || p.URL == "" {
		return
	}
	add := func(factor, kind string, holds bool, quote string, power float64) {
		l.out = append(l.out, store.Offer{Company: key, Name: company, Factor: factor, Kind: kind, Holds: holds, Quote: quote,
			URL: p.URL, Title: p.Title, Location: p.Location, Power: power, Seen: l.now})
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	found := perks.Read(p.Description)
	for _, e := range found {
		add(e.Factor, e.Kind, e.Holds, e.Quote, 0)
	}
	if v := perks.BuyingPower(p.Salary, p.Location); v > 0 {
		add(perks.Pay, "", true, p.Salary, v)
	}
	for _, w := range perks.Warnings(p.Title, p.Description, found) {
		add("warning", w, true, w, 0)
	}
	if len(found) > 0 && perks.Agency(company, p.Description) {
		add("agency", "", true, "", 0)
	}
}

// DigOffers searches for postings that state visa help, housing or relocation, for the
// user's roles, and records what every company offers. Matching jobs are kept as usual.
func (a *App) DigOffers(ctx context.Context, countries []string, progress func(string)) (scan.Result, error) {
	q := a.FeedQuery()
	if len(countries) > 0 {
		if q.Countries = ats.CountryCodes(countries...); len(q.Countries) == 0 {
			return scan.Result{}, fmt.Errorf("no country called %q", strings.Join(countries, ", "))
		}
	}
	if progress != nil {
		progress("Reading postings that state visa help, housing or relocation")
	}
	return a.Scan(ctx, scan.Options{Only: []string{"offers"}, Feeds: []string{"offers"}, Force: true, Query: q})
}

// CompanyOffer is one company and what its own postings say it offers.
type CompanyOffer struct {
	Name     string        `json:"name"`
	Score    int           `json:"score"` // of 100
	Factors  []OfferFactor `json:"factors"`
	Postings int           `json:"postings"` // how many of its postings gave proof
	Places   []string      `json:"places"`
	Jobs     []OfferJob    `json:"jobs"` // open jobs that match the user's search
	JobCount int           `json:"job_count"`
	Agency   bool          `json:"agency,omitempty"`
	Warnings []string      `json:"warnings,omitempty"`
}

// OfferFactor is the state of one factor: yes, no, or not stated.
type OfferFactor struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	State  string  `json:"state"`
	Points float64 `json:"points"` // 0 to 1
	Proof  []Proof `json:"proof,omitempty"`
	Note   string  `json:"note,omitempty"`
}

// Proof is a sentence and the posting it is from.
type Proof struct {
	Kind  string `json:"kind,omitempty"`
	Quote string `json:"quote"`
	Title string `json:"title,omitempty"`
	Place string `json:"place,omitempty"`
	URL   string `json:"url,omitempty"`
}

// OfferJob is an open job at the company.
type OfferJob struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Location string `json:"location"`
}

// BestCompanies ranks companies by what their postings offer. must lists factors a
// company has to state (visa, housing, move, pay, care); place limits it to a country or region.
func (a *App) BestCompanies(must []string, place string, limit int) ([]CompanyOffer, error) {
	known := map[string]bool{}
	for _, f := range perks.Factors {
		known[f.Key] = true
	}
	for _, m := range must {
		if !known[m] {
			return nil, errors.New("factors are visa, housing, move, pay and care; there is no " + m)
		}
	}
	all, err := a.DB.Offers(a.Now().AddDate(0, 0, -120))
	if err != nil {
		return nil, err
	}
	by := map[string][]store.Offer{}
	var keys []string
	for _, o := range all {
		if by[o.Company] == nil {
			keys = append(keys, o.Company)
		}
		by[o.Company] = append(by[o.Company], o)
	}
	jobs := map[string][]OfferJob{}
	open, _ := a.DB.List(store.Filter{OpenOnly: true, Statuses: []string{store.StatusNew, store.StatusShortlisted, store.StatusEvaluated, store.StatusApplied, store.StatusInterview, store.StatusOffer}})
	for _, j := range open {
		if place == "" || filter.LocationMatches(j.Location, j.Remote, []string{place}) {
			k := store.CompanyKey(j.Company)
			jobs[k] = append(jobs[k], OfferJob{j.ID, j.Title, j.Location})
		}
	}
	repeated := repeatedAds(all)
	registers := a.visaData()
	var out []CompanyOffer
	for _, k := range keys {
		os := by[k]
		c := CompanyOffer{Name: properName(os), JobCount: len(jobs[k]), Jobs: jobs[k][:min(3, len(jobs[k]))]}
		here, urls, seenPlace := place == "", map[string]bool{}, map[string]bool{}
		for _, o := range os {
			urls[o.URL] = true
			if place != "" && filter.LocationMatches(o.Location, false, []string{place}) {
				here = true
			}
			if o.Location != "" && !seenPlace[o.Location] && len(c.Places) < 3 {
				seenPlace[o.Location] = true
				c.Places = append(c.Places, clipRunes(o.Location, 60))
			}
			c.Agency = c.Agency || o.Factor == "agency"
			if o.Factor == "warning" && !containsStr(c.Warnings, o.Quote) {
				c.Warnings = append(c.Warnings, o.Quote)
			}
		}
		if !here {
			continue
		}
		if n := repeated[k]; n > 0 {
			c.Warnings = append(c.Warnings, fmt.Sprintf("posts the same housing-included job in the same town as %d other company names", n-1))
		}
		c.Postings = len(urls)
		score, stated, ok := 0.0, false, map[string]bool{}
		for _, f := range perks.Factors {
			of := offerFactor(f.Key, f.Label, os)
			if f.Key == perks.Visa && of.State == "" {
				for _, m := range registers.Lookup(c.Name) {
					// It sponsored before, which is weaker than offering it now, and counts only for that country.
					if m.Exact && (place == "" && hiresIn(os, m.Country) || place != "" && filter.LocationMatches(m.Country, false, []string{place})) {
						of.State, of.Points, of.Note = "yes", 0.6, m.Country+": "+m.Summary
						break
					}
				}
			}
			ok[f.Key] = of.State == "yes"
			stated = stated || ok[f.Key]
			score += of.Points * f.Weight
			c.Factors = append(c.Factors, of)
		}
		keep := stated
		for _, m := range must {
			keep = keep && ok[m]
		}
		if !keep {
			continue
		}
		if c.Agency || perks.Middleman(c.Name) { // the perks belong to a client that may change
			score /= 2
		}
		c.Score = int(score + 0.5)
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, k int) bool {
		x, y := out[i], out[k]
		if (len(x.Warnings) > 0) != (len(y.Warnings) > 0) {
			return len(x.Warnings) == 0 // doubtful offers never rank above honest ones
		}
		if x.Score != y.Score {
			return x.Score > y.Score
		}
		if x.JobCount != y.JobCount {
			return x.JobCount > y.JobCount
		}
		return x.Name < y.Name
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// repeatedAds finds one ad run under many names: the same job, in the same town, with
// housing, from four or more companies that say nothing about how they treat people.
// It returns how many names share the ad, for each of them.
func repeatedAds(all []store.Offer) map[string]int {
	cares := map[string]bool{}
	for _, o := range all {
		cares[o.Company] = cares[o.Company] || o.Factor == perks.Care
	}
	names := map[string]map[string]bool{}
	for _, o := range all {
		if o.Factor != perks.Housing || !o.Holds || cares[o.Company] || o.Location == "" {
			continue
		}
		town, _, _ := strings.Cut(strings.ToLower(o.Location), ",")
		ad := town + "|" + adTitle(o.Title, town)
		if names[ad] == nil {
			names[ad] = map[string]bool{}
		}
		names[ad][o.Company] = true
	}
	out := map[string]int{}
	for _, cs := range names {
		if len(cs) >= 4 {
			for c := range cs {
				out[c] = max(out[c], len(cs))
			}
		}
	}
	return out
}

// adTitle is the bare job in a title: "Junior Computer Engineer (Lusail, Qatar)" → "computer engineer".
func adTitle(title, town string) string {
	t := strings.ToLower(title)
	if i := strings.IndexAny(t, "(–—:"); i > 0 {
		t = t[:i]
	}
	t, _, _ = strings.Cut(t, " - ")
	t, _, _ = strings.Cut(t, " in "+town)
	var out []string
	for _, w := range strings.Fields(strings.ReplaceAll(t, "entry-level", "")) {
		switch w {
		case "junior", "jr", "jr.", "entry", "level", "contract", "senior", "graduate", "trainee":
		default:
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// properName prefers a spelling with capitals: "Mercari" over "mercari".
func properName(os []store.Offer) string {
	for _, o := range os {
		if o.Name != strings.ToLower(o.Name) {
			return o.Name
		}
	}
	n := os[0].Name
	if n != "" && n[0] >= 'a' && n[0] <= 'z' {
		n = strings.ToUpper(n[:1]) + n[1:]
	}
	return n
}

func clipRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n])) + "…"
	}
	return s
}

// hiresIn reports whether any of a company's postings is in a country.
func hiresIn(os []store.Offer, country string) bool {
	return slices.ContainsFunc(os, func(o store.Offer) bool {
		return o.Location != "" && filter.LocationMatches(o.Location, false, []string{country})
	})
}

func offerFactor(key, label string, os []store.Offer) OfferFactor {
	of := OfferFactor{Key: key, Label: label}
	yes, no := 0, 0
	kinds := map[string]bool{}
	var power []float64
	var refusal Proof
	for _, o := range os {
		if o.Factor != key {
			continue
		}
		p := Proof{Kind: o.Kind, Quote: o.Quote, Title: o.Title, Place: o.Location, URL: o.URL}
		if !o.Holds {
			no++
			refusal = p
			continue
		}
		yes++
		if o.Power > 0 {
			power = append(power, o.Power)
		}
		if !kinds[o.Kind] && len(of.Proof) < 6 {
			kinds[o.Kind] = true
			of.Proof = append(of.Proof, p)
		}
	}
	switch {
	case yes == 0 && no == 0:
		return of
	case no > yes:
		of.State, of.Proof = "no", []Proof{refusal}
		return of
	}
	of.State = "yes"
	switch key {
	case perks.Pay:
		sort.Float64s(power)
		mid := power[len(power)/2]
		of.Points = perks.PayPoints(mid)
		of.Note = fmt.Sprintf("about $%.0fk a year in US buying power", mid/1000)
	case perks.Care:
		of.Points = min(1, float64(len(kinds))/4)
	default:
		of.Points = 1
		if no > 0 {
			of.Points = 0.6
			of.Note = fmt.Sprintf("%d of its postings say yes, %d say no: check the one you want", yes, no)
		}
	}
	return of
}
