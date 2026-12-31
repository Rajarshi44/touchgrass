package app

import (
	"context"
	"errors"

	"github.com/Rajarshi44/touchgrass/internal/apply"
)

// FormAnswer is what touchgrass would put in one field of the form in the user's own browser.
type FormAnswer struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Required bool   `json:"required"`
	Answer   string `json:"answer,omitempty"`
	File     string `json:"file,omitempty"` // resume or cover: the extension fetches it with FormFile
	Source   string `json:"source,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Need     string `json:"need,omitempty"` // why the user has to answer it
}

// FormAnswers is the plan for a form.
type FormAnswers struct {
	Answers []FormAnswer `json:"answers"`
	Open    int          `json:"open"`      // questions without an answer
	CanAsk  bool         `json:"can_draft"` // an AI is set up that could draft them from the CV
}

// FormAnswers plans the form the browser extension read from the user's own tab, with the same
// rules as applying through touchgrass: from settings, remembered answers and, when asked for,
// the CV. Fields the user has already filled in are left out. Nothing is entered or sent here.
func (a *App) FormAnswers(ctx context.Context, jobID, location string, page apply.Page, ai bool) (FormAnswers, error) {
	var out FormAnswers
	if len(page.Fields) == 0 {
		return out, errors.New("there is no form on this page")
	}
	if len(page.Fields) > 300 {
		return out, errors.New("this page has too many fields to be an application form")
	}
	j, err := a.DB.Get(jobID)
	if err != nil { // not saved: where the job is still decides the work-permit questions
		j.Location = location
	}
	p, _ := a.applyProfile(ctx, j)
	out.CanAsk = p.Ask != nil && j.ID != ""
	if !ai || !out.CanAsk {
		p.Ask = nil
	}
	var fields []apply.Field
	for _, f := range page.Fields {
		if f.Value == "" {
			fields = append(fields, f)
		}
	}
	page.Fields = fields
	for _, x := range a.planner(ctx, p)(page, nil) {
		f := FormAnswer{ID: x.ID, Label: x.Label, Kind: x.Kind, Required: x.Required, Answer: x.Answer, Source: x.Source, Evidence: x.Evidence, Need: x.Need}
		if x.Kind == "file" && x.Answer != "" {
			f.Answer, f.File = "", "resume" // never a path on this computer
			if x.Key == "cover" {
				f.File = "cover"
			}
		}
		if f.Answer == "" && f.File == "" && (x.Need != "" || x.Kind == "textarea") {
			out.Open++
		}
		out.Answers = append(out.Answers, f)
	}
	return out, nil
}

// FormFile is the CV or cover letter the extension attaches to a form.
func (a *App) FormFile(ctx context.Context, jobID, what string) (string, error) {
	j, _ := a.DB.Get(jobID)
	p, err := a.applyProfile(ctx, j)
	if err != nil {
		return "", err
	}
	if f := map[string]string{"resume": p.Resume, "cover": p.CoverFile}[what]; f != "" {
		return f, nil
	}
	return "", errors.New("there is no such file for this job")
}
