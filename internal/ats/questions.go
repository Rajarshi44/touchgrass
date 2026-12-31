package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/textutil"
)

// Question is one thing a company's application form asks, as its job board publishes it.
type Question struct {
	Label    string
	Kind     string // the kinds of apply.Field: text, textarea, select, checkboxes, file
	Required bool
	Options  []string
}

// Asks are the systems whose forms can be read without opening them.
var Asks = map[string]bool{"greenhouse": true, "workable": true, "recruitee": true, "lever": true}

var (
	workableJob  = regexp.MustCompile(`^https://apply\.workable\.com/(?:[^/]+/)?j/([A-Za-z0-9]{6,16})`)
	recruiteeJob = regexp.MustCompile(`^(https://[^/]+)/(?:[a-z]{2}/)?o/([^/?#]+)`)
)

// FormOf finds the form behind the links of a job. source is the system its board was read from:
// many employers show their Recruitee pages under their own address.
func FormOf(source string, links ...string) (Ref, bool) {
	for _, l := range links {
		if r, ok := Detect(l); ok && Asks[r.ATS] && r.JobID != "" {
			return r, true
		}
		if m := workableJob.FindStringSubmatch(l); m != nil {
			return Ref{ATS: "workable", JobID: m[1]}, true
		}
		if m := recruiteeJob.FindStringSubmatch(l); m != nil && source == "recruitee" {
			return Ref{ATS: "recruitee", Board: m[1], JobID: m[2]}, true
		}
	}
	return Ref{}, false
}

// Questions reads what the application form of a posting asks. Greenhouse, Workable and
// Recruitee publish it as data, Lever writes it into the public form page. Nothing is filled in
// or sent.
func Questions(ctx context.Context, c *Client, r Ref) ([]Question, error) {
	switch r.ATS {
	case "greenhouse":
		return greenhouseForm(ctx, c, r.Board, r.JobID)
	case "workable":
		return workableForm(ctx, c, r.JobID)
	case "recruitee":
		return recruiteeForm(ctx, c, r.Board, r.JobID)
	case "lever":
		return leverForm(ctx, c, r.Board, r.JobID)
	}
	return nil, errors.New(r.ATS + " does not show its forms before they are opened")
}

func workableForm(ctx context.Context, c *Client, id string) ([]Question, error) {
	var in []struct {
		Fields []struct {
			Label    string `json:"label"`
			Type     string `json:"type"`
			Required bool   `json:"required"`
			Single   bool   `json:"singleOption"`
			Options  []struct {
				Text string `json:"value"`
			} `json:"options"`
			// "value" is left alone: for the address it is a guess from the visitor's network.
		} `json:"fields"`
	}
	if err := c.GetJSON(ctx, WorkableBase+"/api/v1/jobs/"+url.PathEscape(id)+"/form", &in); err != nil {
		return nil, err
	}
	kinds := map[string]string{"text": "text", "email": "email", "phone": "tel", "paragraph": "textarea", "file": "file", "dropdown": "select",
		"boolean": "select", "multiple": "checkboxes", "date": "text", "number": "text"}
	var out []Question
	for _, s := range in {
		for _, f := range s.Fields {
			q := Question{Label: textutil.Tidy(f.Label), Kind: kinds[f.Type], Required: f.Required}
			if f.Single && f.Type == "multiple" {
				q.Kind = "select"
			}
			if f.Type == "boolean" {
				q.Options = []string{"Yes", "No"}
			}
			for _, o := range f.Options {
				q.Options = append(q.Options, o.Text)
			}
			if q.Kind != "" && q.Label != "" {
				out = append(out, q)
			}
		}
	}
	return out, nil
}

func recruiteeForm(ctx context.Context, c *Client, board, id string) ([]Question, error) {
	var in struct {
		Offers []struct {
			ID       int64  `json:"id"`
			Slug     string `json:"slug"`
			CV       string `json:"options_cv"`
			Letter   string `json:"options_cover_letter"`
			Phone    string `json:"options_phone"`
			Question []struct {
				Body     string `json:"body"`
				Kind     string `json:"kind"`
				Required bool   `json:"required"`
				Options  []struct {
					Body string `json:"body"`
				} `json:"open_question_options"`
			} `json:"open_questions"`
		} `json:"offers"`
	}
	if err := c.GetJSON(ctx, recruiteeSite(board)+"/api/offers/", &in); err != nil {
		return nil, err
	}
	kinds := map[string]string{"string": "text", "text": "textarea", "boolean": "select", "single_choice": "select", "multi_choice": "checkboxes",
		"file": "file", "date": "text", "number": "text", "salary": "text", "legal": "checkbox", "video": "file"}
	for _, o := range in.Offers {
		if !strings.EqualFold(o.Slug, id) && fmt.Sprint(o.ID) != id {
			continue
		}
		out := []Question{{Label: "Full name", Kind: "text", Required: true}, {Label: "Email", Kind: "email", Required: true}}
		for _, f := range []struct{ label, kind, is string }{{"Phone", "tel", o.Phone}, {"CV", "file", o.CV}, {"Cover letter", "file", o.Letter}} {
			if f.is == "required" || f.is == "optional" {
				out = append(out, Question{Label: f.label, Kind: f.kind, Required: f.is == "required"})
			}
		}
		for _, q := range o.Question {
			x := Question{Label: textutil.Tidy(textutil.HTMLToText(q.Body)), Kind: kinds[q.Kind], Required: q.Required}
			if q.Kind == "boolean" {
				x.Options = []string{"Yes", "No"}
			}
			for _, a := range q.Options {
				x.Options = append(x.Options, strings.TrimSpace(a.Body))
			}
			if x.Kind != "" && x.Label != "" {
				out = append(out, x)
			}
		}
		return out, nil
	}
	return nil, ErrNotFound
}

var (
	LeverForms = "https://jobs.lever.co"
	leverCard  = regexp.MustCompile(`(?is)<input[^>]*\bvalue="([^"]*)"[^>]*\bname="cards\[[^\]]*\]\[baseTemplate\]"`)
	leverCard2 = regexp.MustCompile(`(?is)<input[^>]*\bname="cards\[[^\]]*\]\[baseTemplate\]"[^>]*\bvalue="([^"]*)"`)
)

func leverForm(ctx context.Context, c *Client, board, id string) ([]Question, error) {
	status, _, page, err := c.GetText(ctx, LeverForms+"/"+url.PathEscape(board)+"/"+url.PathEscape(id)+"/apply")
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, ErrNotFound
	}
	if status != 200 || !strings.Contains(page, `name="email"`) {
		return nil, errors.New("lever did not show the form")
	}
	out := []Question{{Label: "Full name", Kind: "text", Required: true}, {Label: "Email", Kind: "email", Required: true}}
	for _, f := range []struct{ name, label, kind string }{{"resume", "Resume/CV", "file"}, {"phone", "Phone", "tel"}, {"location", "Current location", "text"}, {"org", "Current company", "text"},
		{"urls[LinkedIn]", "LinkedIn URL", "url"}, {"urls[GitHub]", "GitHub URL", "url"}, {"urls[Portfolio]", "Portfolio URL", "url"}} {
		if tag := regexp.MustCompile(`(?is)<input[^>]*\bname="` + regexp.QuoteMeta(f.name) + `"[^>]*>`).FindString(page); tag != "" {
			out = append(out, Question{Label: f.label, Kind: f.kind, Required: strings.Contains(tag, "required")})
		}
	}
	kinds := map[string]string{"text": "text", "textarea": "textarea", "dropdown": "select", "multiple-choice": "select", "multiple-select": "checkboxes", "file-upload": "file", "university": "text"}
	for _, m := range append(leverCard.FindAllStringSubmatch(page, -1), leverCard2.FindAllStringSubmatch(page, -1)...) {
		var card struct {
			Fields []struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				Required bool   `json:"required"`
				Options  []struct {
					Text string `json:"text"`
				} `json:"options"`
			} `json:"fields"`
		}
		if json.Unmarshal([]byte(html.UnescapeString(m[1])), &card) != nil {
			continue
		}
		for _, f := range card.Fields {
			q := Question{Label: textutil.Tidy(f.Text), Kind: kinds[f.Type], Required: f.Required}
			for _, o := range f.Options {
				q.Options = append(q.Options, o.Text)
			}
			if q.Kind != "" && q.Label != "" {
				out = append(out, q)
			}
		}
	}
	return out, nil
}

func greenhouseForm(ctx context.Context, c *Client, board, id string) ([]Question, error) {
	type field struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Values []struct {
			Label any `json:"label"`
		} `json:"values"`
	}
	type question struct {
		Label    string  `json:"label"`
		Required bool    `json:"required"`
		Fields   []field `json:"fields"`
		// the demographic questions have another shape
		Type    string `json:"type"`
		Options []struct {
			Label string `json:"label"`
		} `json:"answer_options"`
	}
	var in struct {
		Questions  []question `json:"questions"`
		Location   []question `json:"location_questions"`
		Compliance []struct {
			Questions []question `json:"questions"`
		} `json:"compliance"`
		Demographic struct {
			Questions []question `json:"questions"`
		} `json:"demographic_questions"`
	}
	link := GreenhouseBase + "/v1/boards/" + url.PathEscape(board) + "/jobs/" + url.PathEscape(id) + "?questions=true"
	if err := c.GetJSON(ctx, link, &in); err != nil {
		return nil, err
	}
	all := append(in.Questions, in.Location...)
	for _, x := range in.Compliance {
		all = append(all, x.Questions...)
	}
	all = append(all, in.Demographic.Questions...)
	kinds := map[string]string{"input_text": "text", "textarea": "textarea", "input_file": "file",
		"multi_value_single_select": "select", "multi_value_multi_select": "checkboxes"}
	var out []Question
	for _, q := range all {
		x := Question{Label: strings.TrimSpace(q.Label), Required: q.Required}
		typ := q.Type
		for _, f := range q.Fields { // a CV can be a file or pasted text: the file is what the form shows first
			if f.Type == "input_hidden" {
				continue
			}
			typ = f.Type
			for _, v := range f.Values {
				if s, ok := v.Label.(string); ok {
					x.Options = append(x.Options, s)
				}
			}
			break
		}
		for _, o := range q.Options {
			x.Options = append(x.Options, o.Label)
		}
		if x.Kind = kinds[typ]; x.Kind == "" || x.Label == "" {
			continue
		}
		out = append(out, x)
	}
	return out, nil
}
