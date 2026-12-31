package ats

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// freehire.me is an open-source aggregator with a documented public API. Its catalogue
// includes postings published on LinkedIn and Indeed. No key is needed for personal use
// ("your own job search, or a tool you run for yourself"); republishing its postings to
// others needs their plan, so nothing read here may go into the shared job index.
type freehire struct{}

func (freehire) Name() string { return "freehire" }
func (freehire) Label() string {
	return "freehire: LinkedIn, Indeed and hundreds of other sites (free, no key)"
}
func (freehire) Home() string            { return "https://freehire.me" }
func (freehire) Interval() time.Duration { return 3 * time.Hour }
func (freehire) Keys() []string          { return nil }

// freehireLevels translates touchgrass's levels.
var freehireLevels = map[string]string{"intern": "intern", "entry": "junior", "mid": "middle", "senior": "senior",
	"staff": "staff", "principal": "principal", "manager": "lead", "director": "c_level"}

var freehirePause = 250 * time.Millisecond // they allow 300 requests a minute; this is 240

// freehireGate spaces out requests from both freehire sources together, whoever sends them.
var freehireGate struct {
	sync.Mutex
	next time.Time
}

func freehireTurn(ctx context.Context) error {
	freehireGate.Lock()
	at := time.Now()
	if freehireGate.next.After(at) {
		at = freehireGate.next
	}
	freehireGate.next = at.Add(freehirePause)
	freehireGate.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(at)):
		return nil
	}
}

// share is a part of the world and how many pages of its newest postings to read.
type share struct {
	countries string
	pages     int
}

// freehireShares splits a search over places. Asked for the whole world at once, the site
// answers with the newest postings, and nearly all of those are in the United States; a
// share for each part of the world is what makes "anywhere" mean it.
func freehireShares(q Query) []share {
	codes := func(places ...string) string { return strings.Join(CountryCodes(places...), ",") }
	switch n := len(q.Countries); {
	case n > 3: // "Europe": all of it together
		return []share{{strings.Join(q.Countries, ","), 5}}
	case n > 0:
		var out []share
		for _, c := range q.Countries {
			out = append(out, share{c, 5})
		}
		return out
	}
	out := []share{{codes("Europe"), 2}, {codes("Asia Pacific"), 2}, {codes("Africa", "Middle East", "Latin America"), 2}, {"", 3}}
	if q.Home != "" {
		out = append([]share{{q.Home, 5}}, out...)
	}
	return out
}

func (freehire) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var levels []string
	for _, l := range q.Levels {
		if v := freehireLevels[l]; v != "" {
			levels = append(levels, v)
		}
	}
	var alts []string // one query can hold five alternatives
	for _, kw := range firstN(q.Keywords, 10) {
		alts = append(alts, `title:"`+strings.ReplaceAll(kw, `"`, "")+`"`)
	}
	var queries []string
	for len(alts) > 0 {
		n := min(5, len(alts))
		queries = append(queries, strings.Join(alts[:n], " OR "))
		alts = alts[n:]
	}
	if len(queries) == 0 {
		queries = []string{""}
	}
	type ask struct {
		share
		query, source string
		posts         []Posting
		err           error
	}
	var asks []*ask
	for _, sh := range freehireShares(q) {
		for _, query := range queries {
			// LinkedIn and Indeed get their own share, or bigger sources would crowd them out.
			for _, source := range []string{"linkedin", "indeed", ""} {
				asks = append(asks, &ask{share: sh, query: query, source: source})
			}
		}
	}
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for _, k := range asks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			for page := 0; page < k.pages; page++ {
				if k.err = freehireTurn(ctx); k.err != nil {
					return
				}
				v := url.Values{"sort": {"posted_at"}, "posted_within_days": {"30"}}
				for name, s := range map[string]string{"q": k.query, "countries": k.countries, "source": k.source, "seniority": strings.Join(levels, ",")} {
					if s != "" {
						v.Set(name, s)
					}
				}
				if len(levels) > 0 {
					v.Set("seniority_include_unspecified", "true")
				}
				var posts []Posting
				if posts, k.err = freehirePage(ctx, c, v, page); k.err != nil {
					return
				}
				k.posts = append(k.posts, posts...)
				if len(posts) < 100 {
					return
				}
			}
		}()
	}
	wg.Wait()
	var out []Posting
	var firstErr error
	seen := map[string]bool{}
	for _, k := range asks {
		if k.err != nil && firstErr == nil {
			firstErr = k.err
		}
		for _, p := range k.posts {
			if !seen[p.URL] {
				seen[p.URL] = true
				out = append(out, p)
			}
		}
	}
	if len(out) > 0 { // keep what was read
		return out, nil
	}
	return nil, firstErr
}

// offerFeed digs for postings that say they help you move: visa, housing, relocation.
// Seniority is left open, because what a company offers its seniors tells you about the company.
type offerFeed struct{ freehire }

func (offerFeed) Name() string { return "offers" }
func (offerFeed) Label() string {
	return "Jobs that state visa help, housing or relocation (through freehire; free, no key)"
}
func (offerFeed) Interval() time.Duration { return 12 * time.Hour }

// offerWords are how postings word it, for a full-text search next to the role.
var offerWords = map[string][]string{
	"":   {"housing allowance", "accommodation provided", "visa support accommodation", "relocation package", "flight tickets provided"},
	"jp": {"住宅手当", "社宅", "ビザサポート", "家賃補助", "visa support"},
	"de": {"Umzug Unterstützung", "Visum Unterstützung", "relocation support", "visa sponsorship", "housing support"},
}

func (offerFeed) Search(ctx context.Context, c *Client, q Query) ([]Posting, error) {
	var titles []string
	for _, kw := range firstN(q.Keywords, 5) {
		titles = append(titles, `title:"`+strings.ReplaceAll(kw, `"`, "")+`"`)
	}
	var asks []url.Values
	ask := func(pages int, kv ...string) {
		for p := 0; p < pages; p++ {
			v := url.Values{"sort": {"posted_at"}, "page": {fmt.Sprint(p)}}
			for i := 0; i+1 < len(kv); i += 2 {
				if kv[i+1] != "" {
					v.Set(kv[i], kv[i+1])
				}
			}
			asks = append(asks, v)
		}
	}
	where := firstN(q.Countries, 6)
	if len(q.Countries) > 6 {
		where = []string{strings.Join(q.Countries, ",")}
	}
	if len(where) == 0 {
		where = []string{""}
	}
	for _, place := range where {
		ask(3, "q", strings.Join(titles, " OR "), "countries", place, "visa_sponsorship", "true")
		ask(3, "q", strings.Join(titles, " OR "), "countries", place, "relocation", "supported")
		words := offerWords[place]
		if words == nil {
			words = offerWords[""]
		}
		for _, kw := range firstN(q.Keywords, 3) {
			var alts []string
			for _, w := range words {
				alts = append(alts, `"`+strings.ReplaceAll(kw, `"`, "")+" "+w+`"`)
			}
			ask(1, "q", strings.Join(alts, " OR "), "countries", place)
		}
	}
	var out []Posting
	seen, done := map[string]bool{}, map[string]bool{}
	for _, v := range asks {
		page := 0
		fmt.Sscan(v.Get("page"), &page)
		v.Del("page")
		k := v.Encode()
		if done[k] {
			continue
		}
		if freehireTurn(ctx) != nil {
			return out, nil
		}
		posts, err := freehirePage(ctx, c, v, page)
		if err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		done[k] = len(posts) < 100
		for _, p := range posts {
			if !seen[p.URL] {
				seen[p.URL] = true
				out = append(out, p)
			}
		}
	}
	return out, nil
}

// freehirePage reads one page of a hundred postings.
func freehirePage(ctx context.Context, c *Client, v url.Values, page int) ([]Posting, error) {
	v.Set("limit", "100")
	v.Set("offset", fmt.Sprint(page*100))
	v.Set("description_format", "text")
	var resp struct {
		Data []struct {
			Slug        string   `json:"public_slug"`
			Source      string   `json:"source"`
			ExternalID  string   `json:"external_id"`
			Title       string   `json:"title"`
			Company     string   `json:"company"`
			Location    string   `json:"location"`
			Countries   []string `json:"countries"`
			WorkMode    string   `json:"work_mode"`
			ApplyURL    string   `json:"apply_url"`
			Description string   `json:"description"`
			PostedAt    string   `json:"posted_at"`
			Enrichment  struct {
				Min      float64 `json:"salary_min"`
				Max      float64 `json:"salary_max"`
				Currency string  `json:"salary_currency"`
				Period   string  `json:"salary_period"`
			} `json:"enrichment"`
		} `json:"data"`
	}
	if err := c.GetJSON(ctx, FeedBase["freehire"]+"/agent/jobs/search?"+v.Encode(), &resp); err != nil {
		return nil, err
	}
	var out []Posting
	for _, j := range resp.Data {
		p := Posting{Source: "freehire", ExternalID: j.Slug, Company: strings.TrimSpace(j.Company), Title: strings.TrimSpace(j.Title),
			Location: j.Location, Remote: j.WorkMode == "remote" || isRemote(j.Location), URL: "https://freehire.me/jobs/" + j.Slug,
			ApplyURL: j.ApplyURL, PostedAt: parseTime(j.PostedAt), Description: textutil.Tidy(j.Description), Flags: viaSite(j.Source)}
		if j.Source == "linkedin" && allDigits(j.ExternalID) {
			p.URL, p.Flags = "https://www.linkedin.com/jobs/view/"+j.ExternalID, viaSite("LinkedIn") // the same job from another source is then kept once
		}
		if j.Source == "indeed" {
			p.Flags = viaSite("Indeed")
		}
		if len(j.Countries) == 1 && places.In(p.Location) == "" { // "Lagos" → "Lagos, Nigeria"
			p.Location = joinNonEmpty(", ", p.Location, places.Name(j.Countries[0]))
		}
		if e := j.Enrichment; e.Max > 0 {
			p.Salary = strings.TrimSpace(fmt.Sprintf("%.0f–%.0f %s a %s", e.Min, e.Max, e.Currency, firstNonEmptyStr(e.Period, "year")))
		}
		out = append(out, p)
	}
	return out, nil
}

func allDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}
