package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/write"
)

// Every version of a document is kept, so asking for a change can never lose the text
// that was there: the job page lists the versions and puts any of them back.

// currentDoc returns the text of a document as it is on disk now, or "".
func (a *App) currentDoc(jobID, kind string) string {
	p := a.DB.KV("doc:" + jobID + ":" + kind)
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return write.CleanMarkdown(string(b))
}

// saveVersion stores a new version, after keeping what is there now if it was edited outside touchgrass.
func (a *App) saveVersion(ctx context.Context, j store.Job, kind, md, how string) (Doc, error) {
	if now := a.currentDoc(j.ID, kind); now != "" {
		last := "Edited in the file"
		if ds, _ := a.DB.Drafts(j.ID, kind); len(ds) == 0 {
			last = "Before versions were kept"
		}
		if err := a.DB.AddDraft(j.ID, kind, last, now, a.Now()); err != nil {
			return Doc{}, err
		}
	}
	d, err := a.writeDoc(ctx, j, kind, md)
	if err != nil {
		return d, err
	}
	return d, a.DB.AddDraft(j.ID, kind, how, d.Markdown, a.Now())
}

// Drafts lists the versions of a document, newest first.
func (a *App) Drafts(id, kind string) ([]store.Draft, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return nil, err
	}
	return a.DB.Drafts(j.ID, kind)
}

// EditDoc saves the user's own edit of a document as a new version.
func (a *App) EditDoc(ctx context.Context, id, kind, md string) (Doc, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return Doc{}, err
	}
	return a.marked(j.ID, kind, md, func() (Doc, error) {
		if write.CleanMarkdown(md) == a.currentDoc(j.ID, kind) { // nothing was typed
			return a.saveVersion(ctx, j, kind, md, "Edited by you")
		}
		a.keepTyped(j.ID, kind, a.currentDoc(j.ID, kind), write.CleanMarkdown(md))
		a.keepLeft(j.ID, kind, nil)
		return a.saveVersion(ctx, j, kind, md, "Edited by you")
	})
}

// marked saves a document together with the marks that say whose words it holds. When it can't be
// saved, the marks of the one that stays are put back.
func (a *App) marked(jobID, kind, md string, save func() (Doc, error)) (Doc, error) {
	if write.CleanMarkdown(md) == "" {
		return Doc{}, errors.New("the document is empty")
	}
	old := map[string]string{}
	for _, k := range []string{"typed:", "mine:", "left:"} {
		old[k+jobID+":"+kind] = a.DB.KV(k + jobID + ":" + kind)
	}
	d, err := save()
	if err != nil {
		for k, v := range old {
			a.DB.SetKV(k, v)
		}
	}
	return d, err
}

// RestoreDraft puts an earlier version back. The one it replaces stays in the list.
func (a *App) RestoreDraft(ctx context.Context, id, kind string, draft int64) (Doc, error) {
	j, err := a.DB.Get(id)
	if err != nil {
		return Doc{}, err
	}
	ds, err := a.DB.Drafts(j.ID, kind)
	if err != nil {
		return Doc{}, err
	}
	for _, x := range ds {
		if x.ID == draft {
			return a.marked(j.ID, kind, x.Markdown, func() (Doc, error) {
				a.keepLeft(j.ID, kind, nil)
				if strings.HasPrefix(x.How, "Edited") {
					a.DB.SetKV("typed:"+j.ID+":"+kind, textHash(write.CleanMarkdown(x.Markdown)))
				}
				return a.saveVersion(ctx, j, kind, x.Markdown, "Put back from "+x.At.In(a.Now().Location()).Format("2 Jan, 15:04"))
			})
		}
	}
	return Doc{}, fmt.Errorf("no version %d of this document", draft)
}

// Revise changes a document the way the user asks ("shorter", "lead with the Go work"),
// under the same rule as writing it: nothing that is not in the CV.
func (a *App) Revise(ctx context.Context, id, kind, ask string) (Doc, error) {
	if ask = strings.TrimSpace(ask); ask == "" {
		return Doc{}, errors.New("say what to change")
	}
	j, sys, user, err := a.WritePrompt(ctx, id, kind, "")
	if err != nil {
		return Doc{}, err
	}
	now := a.currentDoc(j.ID, kind)
	if now == "" {
		return Doc{}, errors.New("there is no draft to change yet: write it first")
	}
	user += "\n\n## Your current draft\n" + now + "\n\n## What the candidate wants changed\n" + ask +
		"\n\nMake that change and leave the rest of the draft as it is. If the change needs a fact the CV does not have, leave that part out. Output the whole document."
	md, err := a.draft(ctx, j, kind, sys, user)
	if err != nil {
		return Doc{}, err
	}
	if len(md) < len(now)/5 { // an apology or a fragment is not the document
		return Doc{}, errors.New("the AI did not return the whole document, so nothing was changed: try wording it differently")
	}
	return a.saveAI(ctx, j, kind, md, "Changed: "+clipRunes(ask, 90))
}

// draft asks the AI for a document and, when plain rules find something to improve (an invented
// fact, a skill left out, a worn phrase), once more. The second version is kept unless it is worse.
func (a *App) draft(ctx context.Context, j store.Job, kind, sys, user string) (string, error) {
	text, err := a.chat(ctx, "write:"+kind, sys, user, 4000, j.ID)
	if err != nil {
		return "", err
	}
	md := write.CleanMarkdown(text)
	if kind == "screen" || kind == "cv" && !a.Settings().Writing.Reword { // the CV is put together from the user's lines, so there is nothing to ask again
		return md, nil
	}
	wishes := a.wishes(j, kind, md)
	if len(wishes) == 0 {
		return md, nil
	}
	fix := user + "\n\n## Your previous draft\n" + md + "\n\n## What to change in it\n- " + strings.Join(wishes, "\n- ") +
		"\nChange that, add no new facts, and output the whole document again."
	if text2, err := a.chat(ctx, "write:"+kind, sys, fix, 4000, j.ID); err == nil {
		md2 := write.CleanMarkdown(text2)
		before, after := len(hard(a.factProblems(j, kind, md))), len(hard(a.factProblems(j, kind, md2)))
		if len(md2) > len(md)/3 && (after < before || after == before && len(a.wishes(j, kind, md2)) <= len(wishes)) {
			md = md2
		}
	}
	return md, nil
}
