package app

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/places"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// What the user has said no to. Every "Not for me" can carry a reason, and the reason is
// applied in the open: the lists below are shown in Settings and each line can be undone.

// Taste is what the user has told touchgrass about the jobs it showed.
type Taste struct {
	Companies map[string]string `json:"companies,omitempty"` // company key → name: never shown again
	Levels    map[string]int    `json:"levels,omitempty"`    // level → how often it was the reason
	Places    map[string]int    `json:"places,omitempty"`    // country → how often
	Words     map[string]int    `json:"words,omitempty"`     // a word of the job title → how often
}

const tasteKey = "taste"

// Taste returns what is remembered.
func (a *App) Taste() Taste {
	t := Taste{Companies: map[string]string{}, Levels: map[string]int{}, Places: map[string]int{}, Words: map[string]int{}}
	json.Unmarshal([]byte(a.DB.KV(tasteKey)), &t)
	return t
}

func (a *App) saveTaste(t Taste) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return a.DB.SetKV(tasteKey, string(b))
}

// PassReasons are why a job is not for the user.
var PassReasons = map[string]string{
	"":        "Not for me",
	"level":   "Wrong level",
	"place":   "Wrong place",
	"field":   "Not my kind of work",
	"company": "Not this company",
	"pay":     "Pays too little",
	"closed":  "Already closed",
}

// Pass takes a job out of every list for good, and learns from the reason.
func (a *App) Pass(id, reason string) (store.Job, error) {
	label, ok := PassReasons[reason]
	if !ok {
		return store.Job{}, errors.New("unknown reason " + reason)
	}
	j, err := a.DB.Get(id)
	if err != nil {
		return j, err
	}
	if j.Status == store.StatusSkipped && a.DB.KV("passed:"+j.ID) != "" { // the reason comes after the pass, or changes
		if j, err = a.UndoPass(id); err != nil {
			return j, err
		}
	}
	if j.Status != store.StatusNew && j.Status != store.StatusShortlisted && j.Status != store.StatusEvaluated {
		return j, errors.New("you already applied to this one: change its stage on the job's page")
	}
	a.teach(j, reason, 1)
	a.DB.SetKV("passed:"+j.ID, j.Status+"|"+reason)
	status := store.StatusSkipped
	if reason == "closed" {
		status = store.StatusClosed
		a.DB.SetOpen(j.ID, false, a.Now())
	}
	return a.DB.SetStatus(j.ID, status, label, a.Now())
}

// UndoPass puts a job back where it was and forgets what it taught.
func (a *App) UndoPass(id string) (store.Job, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return j, err
	}
	was, reason, ok := strings.Cut(a.DB.KV("passed:"+j.ID), "|")
	if !ok {
		return j, errors.New("there is nothing to undo for this job")
	}
	a.teach(j, reason, -1)
	if reason == "closed" {
		a.DB.SetOpen(j.ID, true, a.Now())
	}
	a.DB.SetKV("passed:"+j.ID, "")
	return a.DB.SetStatus(j.ID, was, "", a.Now())
}

func (a *App) teach(j store.Job, reason string, by int) {
	t := a.Taste()
	bump := func(m map[string]int, k string) {
		if k == "" {
			return
		}
		if m[k] += by; m[k] <= 0 {
			delete(m, k)
		}
	}
	switch reason {
	case "company":
		if by > 0 {
			t.Companies[store.CompanyKey(j.Company)] = j.Company
		} else {
			delete(t.Companies, store.CompanyKey(j.Company))
		}
	case "level":
		bump(t.Levels, j.Level)
	case "place":
		bump(t.Places, places.Of(j.Location))
	case "field":
		for _, w := range a.fieldWords(j.Title) {
			bump(t.Words, w)
		}
	default:
		return
	}
	a.saveTaste(t)
}

// NeverShow hides companies by name, as "Not for me: the company" does.
func (a *App) NeverShow(names []string) error {
	t := a.Taste()
	for _, n := range names {
		if n = strings.TrimSpace(n); store.CompanyKey(n) != "" {
			t.Companies[store.CompanyKey(n)] = n
		}
	}
	return a.saveTaste(t)
}

// Unteach removes one remembered line: kind is companies, levels, places or words.
func (a *App) Unteach(kind, key string) error {
	t := a.Taste()
	switch kind {
	case "companies":
		delete(t.Companies, key)
	case "levels":
		delete(t.Levels, key)
	case "places":
		delete(t.Places, key)
	case "words":
		delete(t.Words, key)
	default:
		return errors.New("unknown kind " + kind)
	}
	return a.saveTaste(t)
}

// fieldWords are the words of a title that say what kind of work it is: not the ones the
// user searches for, and not the level.
func (a *App) fieldWords(title string) []string {
	skip := map[string]bool{}
	s := a.Settings().Search
	for _, line := range append(append([]string{}, s.Roles...), s.IncludeKeywords...) {
		for _, w := range words(line) {
			skip[w] = true
		}
	}
	var out []string
	for _, w := range words(title) {
		if len([]rune(w)) > 2 && !skip[w] && !commonTitleWords[w] && !strings.ContainsAny(w, "0123456789") {
			out = append(out, w)
		}
	}
	sort.Strings(out)
	return out
}

var commonTitleWords = map[string]bool{"intern": true, "internship": true, "engineer": true, "engineering": true, "developer": true, "software": true,
	"junior": true, "senior": true, "lead": true, "graduate": true, "entry": true, "level": true, "summer": true, "winter": true, "fall": true, "spring": true,
	"remote": true, "hybrid": true, "onsite": true, "full": true, "part": true, "time": true, "new": true, "grad": true, "program": true, "programme": true,
	"trainee": true, "associate": true, "student": true, "the": true, "and": true, "for": true, "with": true, "team": true, "co": true, "mid": true}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '#' || r > 127)
	})
}
