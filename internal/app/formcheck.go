package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/apply"
	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// FormCheck says how many of the questions on real application forms touchgrass can answer
// for this user. It reads the questions that Greenhouse, Lever, Workable and Recruitee publish;
// nothing is filled in or sent, and no AI is used.
type FormCheck struct {
	Forms    int       `json:"forms"`
	Complete int       `json:"complete"` // every required question answered
	Required int       `json:"required"`
	Answered int       `json:"answered"`
	Essays   int       `json:"essays"` // unanswered ones that want a written answer
	Asked    []AskedBy `json:"asked"`  // unanswered required questions, most common first
	Failed   int       `json:"failed,omitempty"`
	Given    []Given   `json:"-"` // every answer it would give, to be read through
}

// Given is one answer touchgrass would give on a form.
type Given struct {
	Company, Question, Answer, Source string
	Required                          bool
}

// AskedBy is a question no answer was found for, and how many forms ask it.
type AskedBy struct {
	Question string `json:"question"`
	Why      string `json:"why"`
	Forms    int    `json:"forms"`
}

// CheckForms plans the forms of up to n open jobs, best fit first, one per company.
// The questions left over join "Questions forms asked you", so answering one there once
// fills it in on every later form.
func (a *App) CheckForms(ctx context.Context, n int) (FormCheck, error) {
	var out FormCheck
	jobs, err := a.DB.List(store.Filter{Statuses: []string{store.StatusShortlisted, store.StatusEvaluated, store.StatusNew}, OpenOnly: true, Order: "match", Light: true})
	if err != nil {
		return out, err
	}
	type form struct {
		job store.Job
		ref ats.Ref
		qs  []ats.Question
		err error
	}
	var forms []*form
	seen := map[string]bool{}
	for _, j := range jobs {
		if len(forms) == n {
			break
		}
		ref, ok := ats.FormOf(j.Source, j.URL, j.ApplyURL)
		if !ok {
			continue
		}
		if who := ref.ATS + ":" + firstNonEmpty(ref.Board, strings.ToLower(j.Company)); !seen[who] {
			seen[who] = true
			forms = append(forms, &form{job: j, ref: ref})
		}
	}
	if len(forms) == 0 {
		return out, errors.New("no open job yet whose form can be read in advance (Greenhouse, Lever, Workable or Recruitee): scan first")
	}
	c := ats.NewClient(20 * time.Second)
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for _, f := range forms {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			f.qs, f.err = ats.Questions(ctx, c, f.ref)
		}()
	}
	wg.Wait()
	asked := map[string]*AskedBy{}
	for _, f := range forms {
		if f.err != nil || len(f.qs) == 0 {
			out.Failed++
			continue
		}
		p, err := a.applyProfile(ctx, f.job)
		if err != nil {
			return out, err
		}
		p.Ask = nil
		page := apply.Page{URL: f.job.URL}
		for i, q := range f.qs {
			page.Fields = append(page.Fields, apply.Field{ID: fmt.Sprint("q", i), Kind: q.Kind, Label: q.Label, Required: q.Required, Options: q.Options})
		}
		x := Application{JobURL: f.job.URL, Answers: a.planner(ctx, p)(page, nil)}
		a.noteAsks(x)
		out.Forms++
		whole := true
		for _, an := range x.Answers {
			if an.Answer != "" && an.Need == "" {
				g := Given{Company: f.job.Company, Question: cleanLabel(an.Label), Answer: an.Answer, Source: an.Source, Required: an.Required}
				if an.Kind == "file" {
					g.Answer = filepath.Base(an.Answer)
				}
				out.Given = append(out.Given, g)
			}
			if !an.Required {
				continue
			}
			out.Required++
			if an.Answer != "" && an.Need == "" {
				out.Answered++
				continue
			}
			whole = false
			if an.Kind == "textarea" {
				out.Essays++
			}
			k := apply.AnswerKey("", an.Label)
			if asked[k] == nil {
				asked[k] = &AskedBy{Question: cleanLabel(an.Label), Why: an.Need}
			}
			asked[k].Forms++
		}
		if whole {
			out.Complete++
		}
	}
	for _, q := range asked {
		out.Asked = append(out.Asked, *q)
	}
	sort.Slice(out.Asked, func(i, k int) bool {
		if out.Asked[i].Forms != out.Asked[k].Forms {
			return out.Asked[i].Forms > out.Asked[k].Forms
		}
		return out.Asked[i].Question < out.Asked[k].Question
	})
	return out, nil
}
