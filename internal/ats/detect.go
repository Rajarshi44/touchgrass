package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Ref points at a board, and optionally one posting on it.
type Ref struct {
	ATS   string
	Board string
	JobID string
}

// Detect reads a careers-page or job URL and says which ATS board (and posting) it is.
func Detect(raw string) (Ref, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return Ref{}, false
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	seg := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	at := func(i int) string {
		if i < len(seg) {
			return seg[i]
		}
		return ""
	}
	q := u.Query()
	if r, ok := detectNew(u, host, seg); ok {
		return r, true
	}
	if r, ok := detectWorld(host, seg); ok {
		return r, true
	}
	switch {
	case strings.HasSuffix(host, "greenhouse.io"):
		// boards.greenhouse.io/acme/jobs/123, job-boards.greenhouse.io/acme/jobs/123,
		// boards.greenhouse.io/embed/job_board?for=acme&token=123, boards-api.greenhouse.io/v1/boards/acme/...
		if b := q.Get("for"); b != "" {
			return Ref{ATS: "greenhouse", Board: b, JobID: q.Get("token")}, true
		}
		if at(0) == "v1" && at(1) == "boards" {
			return Ref{ATS: "greenhouse", Board: at(2), JobID: at(4)}, at(2) != ""
		}
		if at(0) != "" && at(0) != "embed" {
			r := Ref{ATS: "greenhouse", Board: at(0)}
			if at(1) == "jobs" {
				r.JobID = at(2)
			}
			return r, true
		}
	case host == "jobs.lever.co" || host == "jobs.eu.lever.co":
		if at(0) != "" {
			return Ref{ATS: "lever", Board: at(0), JobID: strings.TrimSuffix(at(1), "apply")}, true
		}
	case host == "api.lever.co":
		if at(0) == "v0" && at(1) == "postings" {
			return Ref{ATS: "lever", Board: at(2), JobID: at(3)}, at(2) != ""
		}
	case host == "jobs.ashbyhq.com":
		if at(0) != "" {
			return Ref{ATS: "ashby", Board: at(0), JobID: at(1)}, true
		}
	case host == "jobs.smartrecruiters.com" || host == "careers.smartrecruiters.com":
		if at(0) != "" {
			id := at(1)
			if i := strings.Index(id, "-"); i > 0 {
				id = id[:i]
			}
			return Ref{ATS: "smartrecruiters", Board: at(0), JobID: id}, true
		}
	case strings.HasSuffix(host, ".recruitee.com"):
		r := Ref{ATS: "recruitee", Board: strings.TrimSuffix(host, ".recruitee.com")}
		if at(0) == "o" {
			r.JobID = at(1)
		}
		return r, true
	case host == "apply.workable.com":
		if at(0) != "" && at(0) != "j" { // a short link names the job, not the company
			r := Ref{ATS: "workable", Board: at(0)}
			if at(1) == "j" {
				r.JobID = at(2)
			}
			return r, true
		}
	case strings.Contains(host, ".myworkdayjobs.com"):
		site := at(0)
		rest := 1
		if len(site) == 5 && site[2] == '-' {
			site, rest = at(1), 2
		}
		if site != "" {
			r := Ref{ATS: "workday", Board: host + "/" + site}
			if at(rest) == "job" {
				r.JobID = strings.Join(seg[rest:], "/")
			}
			return r, true
		}
	default:
		return detectMore(host, seg, q)
	}
	return Ref{}, false
}

// FetchOne reads a single posting from any URL: the ATS API when the URL is a known
// board, otherwise the page itself (schema.org JobPosting data, then page text).
func FetchOne(ctx context.Context, c *Client, raw string) (Posting, error) {
	if p, ok, err := scrapedOne(ctx, c, raw); ok {
		return p, err
	}
	if r, ok := Detect(raw); ok && r.JobID != "" {
		p, err := fetchFromBoard(ctx, c, r, raw)
		if err == nil {
			return p, nil
		}
		if errors.Is(err, ErrNotFound) {
			return Posting{}, fmt.Errorf("this posting is no longer on the %s board (it may be closed)", r.ATS)
		}
	}
	return FetchPage(ctx, c, raw)
}

func fetchFromBoard(ctx context.Context, c *Client, r Ref, raw string) (Posting, error) {
	company := prettyBoard(r.Board)
	switch r.ATS {
	case "greenhouse":
		return greenhouse{}.One(ctx, c, r.Board, r.JobID, company)
	case "lever":
		return lever{}.One(ctx, c, r.Board, r.JobID, company)
	case "careersite": // the page itself says everything; the site map would be megabytes for one job
		p, err := FetchPage(ctx, c, raw)
		p.Source, p.Board, p.ExternalID = "careersite", r.Board, r.JobID
		return p, err
	case "successfactors":
		return successFactors{}.One(ctx, c, r.Board, raw)
	}
	p, ok := Providers[r.ATS]
	if !ok {
		return Posting{}, fmt.Errorf("unknown ats %q", r.ATS)
	}
	list, err := p.List(ctx, c, r.Board, company)
	if Enough(err) != nil {
		return Posting{}, err
	}
	want := strings.ToLower(r.JobID)
	for _, it := range list {
		if strings.ToLower(it.ExternalID) == want || strings.Contains(strings.ToLower(it.URL), want) {
			if it.Description == "" {
				if d, ok := p.(Describer); ok {
					it.Description, _ = d.Describe(ctx, c, it)
				}
			}
			return it, nil
		}
	}
	if d, ok := p.(Describer); ok { // a long board is listed only in part: ask for the posting itself
		desc, err := d.Describe(ctx, c, Posting{Board: r.Board, ExternalID: r.JobID, URL: raw})
		if err != nil {
			return Posting{}, err
		}
		it, _ := FetchPage(ctx, c, raw)
		it.Source, it.URL, it.Description = r.ATS, raw, desc
		if it.Title == "" {
			return Posting{}, fmt.Errorf("the %s posting has no title", r.ATS)
		}
		return it, nil
	}
	return Posting{}, ErrNotFound
}

// siteName takes the company from an address, "careers.acme.com": Acme. A word such as "apply"
// or a number is no name: then the whole address stands there, so that nobody takes it for one.
func siteName(host string) string {
	parts := strings.Split(strings.TrimPrefix(strings.ToLower(host), "www."), ".")
	for len(parts) > 2 && notAName.MatchString(parts[0]) {
		parts = parts[1:]
	}
	if strings.Trim(parts[0], "0123456789") == "" || notAName.MatchString(parts[0]) {
		return host
	}
	return prettyBoard(parts[0])
}

// BoardWord is the part of a board's name that says whose it is: "careers.acme.com" → acme.
func BoardWord(b string) string {
	parts := strings.Split(strings.Split(b, "/")[0], ".")
	for len(parts) > 2 && hostWord.MatchString(parts[0]) {
		parts = parts[1:]
	}
	return parts[0]
}

var hostWord = regexp.MustCompile(`(?i)^(?:www|careers?|jobs?|search|apply|work|talent|recruiting)$`)

func prettyBoard(b string) string {
	b = BoardWord(b)
	b = strings.NewReplacer("-", " ", "_", " ").Replace(b)
	if b == "" {
		return b
	}
	return strings.ToUpper(b[:1]) + b[1:]
}

var ldJSON = regexp.MustCompile(`(?is)<script[^>]+application/ld\+json[^>]*>(.*?)</script>`)
var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var ogTag = regexp.MustCompile(`(?is)<meta[^>]+property=["']og:(title|site_name)["'][^>]+content=["']([^"']+)["']`)

var h1Tag = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
var h2Tag = regexp.MustCompile(`(?is)<h2[^>]*>(.*?)</h2>`)

var (
	titleParts = regexp.MustCompile(`\s+[|–—·•-]\s+|:\s+`)
	jobAt      = regexp.MustCompile(`(?i)^(?:job )?application for (.+) at (.+)$`)
	plainWords = regexp.MustCompile(`[\p{L}\p{N}]+`)
	siteTail   = regexp.MustCompile(`(?i)\s+(careers?|jobs?|recruitment|karriere|vacatures|hiring)$`)
	headLead   = regexp.MustCompile(`(?i)^\s*(entry form|application form|application|apply|vacancy|job|bewerbung|candidature|candidatura|sollicitatie)\s*(:|\bfor\b|\bto\b|\bals\b)\s*`)
	notAName   = regexp.MustCompile(`(?i)^((career )?recruitment entry|entry( form)?|apply( now| here| online)?|boards?|recruit(ing|ment)?|hire|hiring|talent|career|application( form)?|careers?|jobs?|job (opening|details?|description)s?|vacanc(y|ies)|openings?|current openings|work (with|for) us|join us|home|solliciteren|vacatures?|bewerben|bewerbung|karriere|stellenangebote?|postuler|recrutement|offres? d.emploi|empleo|trabaja con nosotros|candidatura|lavora con noi|carreiras|vagas|kariera|praca|採用情報|採用|募集要項)$`)
)

// splitTitle takes "Apply: Inventory Planner | Saltmarsh Logistics" apart. Only the page's own
// heading can say which part is the job; without it the title is left as it is.
func splitTitle(title, heading string) (job, company string) {
	if m := jobAt.FindStringSubmatch(strings.TrimSpace(title)); m != nil {
		return m[1], m[2]
	}
	parts := titleParts.Split(title, -1)
	heading = strings.TrimSpace(headLead.ReplaceAllString(heading, ""))
	low := strings.ToLower(heading)
	plain := func(s string) string { return strings.Join(plainWords.FindAllString(strings.ToLower(s), -1), " ") }
	if len(parts) < 2 || low == "" {
		return title, ""
	}
	at := -1
	for i, s := range parts {
		if s = strings.ToLower(strings.TrimSpace(s)); len(s) > 2 && (strings.HasPrefix(low, s) || strings.HasPrefix(plain(low), plain(s))) && !notAName.MatchString(s) && (at < 0 || len(s) > len(parts[at])) {
			at = i
		}
	}
	if len(parts) == 2 && strings.Contains(low, strings.ToLower(strings.TrimSpace(parts[0]))) && strings.Contains(low, strings.ToLower(strings.TrimSpace(parts[1]))) {
		// The heading has both names: the one that names a job is the job.
		a, b := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch {
		case cv.NamesAJob(a) && !cv.NamesAJob(b):
			return a, b
		case cv.NamesAJob(b) && !cv.NamesAJob(a):
			return b, a
		}
	}
	if at < 0 {
		names := []string{}
		for _, s := range parts {
			if s = strings.TrimSpace(s); s != "" && !notAName.MatchString(s) {
				names = append(names, s)
			}
		}
		if len(names) == 1 && len(heading) < 120 && cv.NamesAJob(heading) && !strings.Contains(low, strings.ToLower(names[0])) {
			return heading, names[0] // the title says "Entry form - Company", the heading has the job
		}
		return title, ""
	}
	rest := []string{}
	for i, s := range parts {
		if s = strings.TrimSpace(s); i != at && s != "" && !notAName.MatchString(s) && !strings.Contains(low, strings.ToLower(s)) {
			rest = append(rest, s)
		}
	}
	if len(rest) == 1 { // two names left over: no telling which is the company
		company = strings.TrimSpace(siteTail.ReplaceAllString(rest[0], ""))
	}
	return strings.TrimSpace(parts[at]), company
}

// FetchPage reads a job from an arbitrary web page.
func FetchPage(ctx context.Context, c *Client, raw string) (Posting, error) {
	status, final, body, err := c.GetText(ctx, raw)
	if err != nil {
		return Posting{}, err
	}
	if status == 404 || status == 410 {
		return Posting{}, fmt.Errorf("the page says the job is gone (HTTP %d)", status)
	}
	if status >= 400 {
		return Posting{}, fmt.Errorf("could not open the page (HTTP %d)", status)
	}
	if final != raw { // a short link that led to a board touchgrass knows
		if r, ok := Detect(final); ok && r.JobID != "" {
			if p, err := fetchFromBoard(ctx, c, r, final); err == nil {
				return p, nil
			}
		}
	}
	p := Posting{Source: "web", URL: raw, ApplyURL: final}
	for _, m := range ldJSON.FindAllStringSubmatch(body, -1) {
		if jp, ok := parseJobPosting(m[1]); ok {
			jp.Source, jp.URL, jp.ApplyURL = "web", raw, final
			if jp.Description == "" {
				jp.Description = textutil.HTMLToText(body)
			}
			return jp, nil
		}
	}
	if m := titleTag.FindStringSubmatch(body); m != nil {
		p.Title = textutil.Tidy(textutil.HTMLToText(m[1]))
	}
	heading := ""
	if m := h1Tag.FindStringSubmatch(body); m != nil {
		heading = textutil.Tidy(textutil.HTMLToText(m[1]))
	}
	if notAName.MatchString(heading) { // "Work with us", and the job in the line below
		if m := h2Tag.FindStringSubmatch(body); m != nil {
			if h := textutil.Tidy(textutil.HTMLToText(m[1])); cv.NamesAJob(h) {
				heading = h
			}
		}
	}
	for _, m := range ogTag.FindAllStringSubmatch(body, -1) {
		if m[1] == "title" && m[2] != "" {
			p.Title = textutil.HTMLToText(m[2])
		}
		if m[1] == "site_name" {
			p.Company = textutil.HTMLToText(m[2])
		}
	}
	title, company := splitTitle(p.Title, heading)
	p.Title = title
	if p.Company == "" {
		p.Company = company
	}
	if p.Company == "" {
		if u, err := url.Parse(final); err == nil {
			p.Company = siteName(u.Hostname())
		}
	}
	p.Description = textutil.HTMLToText(body)
	if len(p.Description) < 200 {
		return p, fmt.Errorf("the page has almost no text (it may need JavaScript or a login): paste the job description instead")
	}
	return p, nil
}

// payRange writes the pay of a schema.org posting, or "" when it names no amount.
func payRange(currency string, low, high, one any, per string) string {
	amount := func(v any) string {
		switch t := v.(type) {
		case float64:
			if t > 0 {
				return strconv.FormatFloat(t, 'f', -1, 64)
			}
		case string:
			if t = strings.TrimSpace(t); strings.ContainsAny(t, "123456789") {
				return t
			}
		}
		return ""
	}
	a, b := amount(low), amount(high)
	switch {
	case a == "" && b == "":
		a = amount(one)
	case a == "":
		a = "up to " + b
	case b == "":
		a = "from " + a
	case a != b:
		a += "–" + b
	}
	if a == "" {
		return ""
	}
	if strings.ContainsAny(a, "$€£¥₹") {
		currency = ""
	}
	return strings.TrimSpace(strings.Join(strings.Fields(currency+" "+a+" "+per), " "))
}

func parseJobPosting(s string) (Posting, bool) {
	var any1 any
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &any1); err != nil {
		return Posting{}, false
	}
	var found map[string]any
	var walk func(v any)
	walk = func(v any) {
		if found != nil {
			return
		}
		switch t := v.(type) {
		case []any:
			for _, x := range t {
				walk(x)
			}
		case map[string]any:
			if typ, _ := t["@type"].(string); strings.EqualFold(typ, "JobPosting") {
				found = t
				return
			}
			if g, ok := t["@graph"]; ok {
				walk(g)
			}
		}
	}
	walk(any1)
	if found == nil {
		return Posting{}, false
	}
	str := func(v any) string {
		s, _ := v.(string)
		return strings.TrimSpace(s)
	}
	p := Posting{Title: textutil.HTMLToText(str(found["title"])), Description: textutil.HTMLToText(str(found["description"]))}
	if org, ok := found["hiringOrganization"].(map[string]any); ok {
		p.Company = str(org["name"])
	} else {
		p.Company = str(found["hiringOrganization"])
	}
	p.PostedAt = parseTime(str(found["datePosted"]))
	if t := parseTime(str(found["validThrough"])); t != nil && (p.PostedAt == nil || t.After(*p.PostedAt)) {
		p.Flags = append(p.Flags, "until:"+t.Format("2006-01-02"))
	}
	var locs []string
	addPlace := func(v any) {
		if m, ok := v.(map[string]any); ok {
			if a, ok := m["address"].(map[string]any); ok {
				country := a["addressCountry"]
				if cm, ok := country.(map[string]any); ok {
					country = cm["name"]
				}
				locs = append(locs, joinNonEmpty(", ", str(a["addressLocality"]), str(a["addressRegion"]), str(country)))
			}
		}
	}
	switch jl := found["jobLocation"].(type) {
	case []any:
		for _, x := range jl {
			addPlace(x)
		}
	default:
		addPlace(jl)
	}
	p.Location = joinNonEmpty("; ", locs...)
	if str(found["jobLocationType"]) == "TELECOMMUTE" {
		p.Remote = true
		p.Location = joinNonEmpty("; ", p.Location, "Remote")
	}
	if bs, ok := found["baseSalary"].(map[string]any); ok {
		cur := str(bs["currency"])
		if v, ok := bs["value"].(map[string]any); ok {
			p.Salary = payRange(cur, v["minValue"], v["maxValue"], v["value"], str(v["unitText"]))
		}
	}
	return p, p.Title != ""
}
