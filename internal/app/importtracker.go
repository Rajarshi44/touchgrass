package app

import (
	"encoding/csv"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// TrackerImport is what came of reading a list of applications kept elsewhere.
type TrackerImport struct {
	Rows    int      `json:"rows"`
	Added   int      `json:"added"`
	Updated int      `json:"updated"` // already here, and moved to a later stage
	Skipped []string `json:"skipped"` // rows without a company and a title
	NoDate  int      `json:"no_date"` // rows whose date could not be read for certain: they count from today
}

var slashDate = regexp.MustCompile(`^(\d{1,2})[/.-](\d{1,2})[/.-]\d{4}$`)

// notedPlace is a place written at the end of the notes, by tools without a column for it.
var notedPlace = regexp.MustCompile(`(?i)(?:^|;)\s*location:\s*(.+)$`)

var tableLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)\)`)

// trackerColumns maps the headings people use to what they mean.
var trackerColumns = map[string][]string{
	"company": {"company", "employer", "organisation", "organization"},
	"title":   {"role", "title", "position", "job", "job title"},
	"status":  {"status", "stage", "state"},
	"date":    {"date", "applied", "applied on", "date applied", "applied date", "added"},
	"url":     {"url", "link", "job link", "posting", "job url"},
	"place":   {"location", "place", "city"},
	"score":   {"score", "rating"},
	"notes":   {"notes", "note", "comment", "comments"},
}

// ImportTracker reads a table of applications (CSV, or a Markdown table) kept in a
// spreadsheet or another tool, and adds each row to the tracker at its stage.
func (a *App) ImportTracker(text string) (TrackerImport, error) {
	out := TrackerImport{Skipped: []string{}}
	rows := markdownRows(text)
	if len(rows) == 0 {
		r := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
		r.FieldsPerRecord, r.LazyQuotes = -1, true
		first, _, _ := strings.Cut(text, "\n")
		switch {
		case strings.Contains(first, "\t"):
			r.Comma = '\t'
		case strings.Count(first, ";") > strings.Count(first, ","):
			r.Comma = ';'
		}
		var err error
		if rows, err = r.ReadAll(); err != nil {
			return out, err
		}
	}
	head, col := -1, map[string]int{}
	for i := 0; i < len(rows) && i < 10 && head < 0; i++ { // a title line or two may come first
		c := map[string]int{}
		for k, cell := range rows[i] {
			name := strings.ToLower(strings.Trim(strings.TrimSpace(cell), "*_ "))
			for what, names := range trackerColumns {
				for _, n := range names {
					if _, done := c[what]; !done && n == name {
						c[what] = k
					}
				}
			}
		}
		_, hasCo := c["company"]
		if _, hasTitle := c["title"]; hasCo && hasTitle {
			head, col = i, c
		}
	}
	if head < 0 {
		return out, errors.New("no table with a Company and a Role (or Title) column was found")
	}
	now := a.Now()
	layouts := []string{"2006-01-02", "2 Jan 2006", "Jan 2, 2006", "2006/01/02", "2 January 2006", "January 2, 2006"}
	dayFirst, monthFirst := false, false // 12/05/2026 is clear only when another row has a day above 12
	for _, row := range rows[head+1:] {
		if i, ok := col["date"]; ok && i < len(row) {
			if m := slashDate.FindStringSubmatch(strings.TrimSpace(row[i])); m != nil {
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				dayFirst, monthFirst = dayFirst || x > 12, monthFirst || y > 12
			}
		}
	}
	switch {
	case dayFirst && !monthFirst:
		layouts = append(layouts, "2/1/2006", "2.1.2006", "2-1-2006")
	case monthFirst && !dayFirst:
		layouts = append(layouts, "1/2/2006", "1-2-2006")
	default:
		layouts = append(layouts, "2.1.2006") // dots are day first everywhere
	}
	for _, row := range rows[head+1:] {
		get := func(what string) string {
			if i, ok := col[what]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		plain := func(s string) string { return strings.Trim(tableLink.ReplaceAllString(s, "$1"), "*_ ") }
		company, title := plain(get("company")), plain(get("title"))
		if company == "" && title == "" {
			continue
		}
		out.Rows++
		if company == "" || title == "" {
			out.Skipped = append(out.Skipped, strings.TrimSpace(company+" "+title))
			continue
		}
		link := get("url")
		for _, c := range []string{link, get("title"), get("company")} {
			if m := tableLink.FindStringSubmatch(c); m != nil {
				link = m[2]
				break
			}
		}
		if !strings.HasPrefix(link, "http") {
			link = "imported://" + store.CompanyKey(company) + "/" + strings.Join(words(title), "-")
		}
		at := now
		dated := false
		for _, layout := range layouts {
			if t, err := time.ParseInLocation(layout, plain(get("date")), now.Location()); err == nil {
				at, dated = t, true
				break
			}
		}
		if !dated && get("date") != "" {
			out.NoDate++
		}
		place, note := plain(get("place")), plain(get("notes"))
		if m := notedPlace.FindStringSubmatchIndex(note); m != nil && place == "" {
			place, note = note[m[2]:m[3]], strings.TrimSpace(note[:m[0]])
		}
		note = clipRunes(note, 300)
		j := store.Job{Source: "import", Company: company, Title: title, Location: place, URL: link, Level: filter.Level(title), Status: store.StatusShortlisted}
		saved, fresh, err := a.DB.InsertManual(j, at)
		if err != nil {
			return out, err
		}
		if fresh {
			out.Added++
		} else if saved.Location == "" && place != "" {
			if err := a.DB.SetLocation(saved.ID, place); err != nil {
				return out, err
			}
		}
		if s := outOfFive(plain(get("score"))); s > 0 && saved.Score == nil {
			a.DB.SetScore(saved.ID, s, verdictFor(s), "")
		}
		stage := stageOf(get("status"))
		if s := outOfFive(plain(get("score"))); stage == store.StatusEvaluated && s >= 3 {
			stage = store.StatusShortlisted // scored, not turned down and not sent yet: that is a saved job here
		}
		if stage != "" && saved.Status != stage && (fresh || rank(stage) > rank(saved.Status)) {
			if _, err := a.DB.SetStatus(saved.ID, stage, note, at); err != nil {
				return out, err
			}
			if !fresh {
				out.Updated++
			}
		} else if note != "" && saved.Notes == "" {
			if _, err := a.DB.SetStatus(saved.ID, saved.Status, note, at); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

func markdownRows(text string) [][]string {
	var rows [][]string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "|") || strings.Trim(l, "|-: ") == "" {
			continue
		}
		l = strings.TrimSuffix(strings.TrimPrefix(strings.ReplaceAll(l, `\|`, "\x00"), "|"), "|")
		cells := strings.Split(l, "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(strings.ReplaceAll(cells[i], "\x00", "|"))
		}
		rows = append(rows, cells)
	}
	return rows
}

// stageOf reads the words other trackers use for a stage.
func stageOf(s string) string {
	s = strings.ToLower(s)
	for _, x := range []struct{ words, stage string }{
		{"hired|accepted|joined", store.StatusHired},
		{"offer", store.StatusOffer},
		{"reject|declined|no longer", store.StatusRejected},
		{"withdr", store.StatusWithdrawn},
		{"interview|screen|assessment|onsite|phone", store.StatusInterview},
		{"skip|discard|not interested|pass", store.StatusSkipped},
		{"closed|expired", store.StatusClosed},
		{"applied|submitted|sent|respond|ghost|waiting", store.StatusApplied},
		{"evaluat|scored", store.StatusEvaluated},
		{"saved|wish|to apply|bookmark|interested", store.StatusShortlisted},
	} {
		for _, w := range strings.Split(x.words, "|") {
			if strings.Contains(s, w) {
				return x.stage
			}
		}
	}
	return ""
}

var scoreRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*(?:/\s*(\d+)|(%))?`)

// outOfFive turns "4.3/5", "8/10", "86%" or "4.3" into a score out of five; 0 = none.
func outOfFive(s string) float64 {
	m := scoreRe.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	top := 5.0
	switch {
	case m[2] != "":
		top, _ = strconv.ParseFloat(m[2], 64)
	case m[3] != "":
		top = 100
	}
	if top <= 0 || v <= 0 || v > top {
		return 0
	}
	return v / top * 5
}

func verdictFor(score float64) string {
	switch {
	case score >= 4:
		return "apply"
	case score >= 3.3:
		return "consider"
	}
	return "skip"
}
