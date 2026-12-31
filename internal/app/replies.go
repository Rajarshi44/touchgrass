package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/inbox"
	"github.com/Rajarshi44/touchgrass/internal/reach"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Reply is something that came back: from a company about an application, or from a person
// the user wrote to. It holds the start of the message; the rest stays in the mailbox.
type Reply struct {
	Key     string    `json:"key"`
	Kind    string    `json:"kind"` // application, referral, cold
	JobID   string    `json:"job_id"`
	Company string    `json:"company"`
	Title   string    `json:"title"`
	Person  string    `json:"person,omitempty"` // who answered, for a referral or cold message
	What    string    `json:"what"`             // interview, assessment, offer, rejection, received, message, answered, accepted, away, bounced
	Text    string    `json:"text,omitempty"`
	Subject string    `json:"subject"`
	From    string    `json:"from"`
	At      time.Time `json:"at"`
	New     bool      `json:"new"` // the user has not dealt with it yet
}

// What an answer to an outreach message can be.
const (
	repAnswered = "answered"
	repAccepted = "accepted" // took the LinkedIn invitation
	repAway     = "away"
	repBounced  = "bounced"
)

const (
	maxReplies = 200
	wrongReply = "wrong" // KV value: the user said the match is not right
)

// readMail works out what recent mail means for applications and outreach, and keeps it.
func (a *App) readMail(received, sent []inbox.Message) []MailSuggestion {
	sug, replies := a.suggest(received)
	a.keepMail(sug)
	people := a.matchOutreach(received, sent)
	taken := map[string]bool{} // an answer from a person is listed once, under that person
	for _, r := range people {
		taken[r.From+r.At.String()+r.Subject] = true
	}
	replies = slices.DeleteFunc(replies, func(r Reply) bool {
		return r.What == inbox.KindMessage && taken[r.From+r.At.String()+r.Subject]
	})
	a.keepReplies(append(replies, people...))
	return sug
}

func (a *App) keepReplies(fresh []Reply) {
	have := map[string]bool{}
	for _, r := range fresh {
		have[r.Key] = true
	}
	var old []Reply
	json.Unmarshal([]byte(a.DB.KV("mail:replies")), &old)
	for _, r := range old {
		if !have[r.Key] {
			fresh = append(fresh, r)
		}
	}
	sort.SliceStable(fresh, func(i, k int) bool { return fresh[i].At.After(fresh[k].At) })
	if b, err := json.Marshal(fresh[:min(len(fresh), maxReplies)]); err == nil {
		a.DB.SetKV("mail:replies", string(b))
	}
}

// Replies lists what came back, newest first.
func (a *App) Replies() []Reply {
	var all []Reply
	json.Unmarshal([]byte(a.DB.KV("mail:replies")), &all)
	pending := map[string]bool{}
	for _, m := range a.PendingMail() {
		pending[m.Key] = true
	}
	out := []Reply{}
	for _, r := range all {
		done := a.DB.KV(r.Key)
		if done == wrongReply {
			continue
		}
		if _, err := a.DB.Get(r.JobID); err != nil {
			continue
		}
		switch {
		case r.Kind == "application" && !toAnswer(r.What):
			r.New = pending[r.Key]
		default:
			r.New = done == "" && r.What != repAway
		}
		out = append(out, r)
	}
	return out
}

// toAnswer are employer emails that move no job to another stage, but wait for an answer.
func toAnswer(what string) bool { return what == inbox.KindMessage || what == inbox.KindDocuments }

// WrongMail says that a reply was matched to the wrong job or person, and undoes the match.
func (a *App) WrongMail(key string) error {
	if !strings.HasPrefix(key, "mail:") {
		return errors.New("not a reply")
	}
	if err := a.DB.SetKV(key, wrongReply); err != nil {
		return err
	}
	parts := strings.SplitN(key, ":", 5) // mail:reach:<job>:<kind>~<person>:<message>
	if len(parts) < 5 || parts[1] != "reach" {
		return nil
	}
	kind, person, _ := strings.Cut(parts[3], "~")
	reachMu.Lock()
	defer reachMu.Unlock()
	ds := a.drafts(parts[2])
	for i := range ds {
		if ds[i].Kind == kind && ds[i].Person == person {
			ds[i].Replied, ds[i].Answer, ds[i].Bounced, ds[i].Accepted, ds[i].Away = false, "", "", "", ""
		}
	}
	return a.saveDrafts(parts[2], ds)
}

// MailNote warns when the connected mailbox is not the address on the user's applications.
func (a *App) MailNote() string {
	cfg, err := a.MailConfig()
	if why := a.DB.KV("mail:renew"); why != "" && err == nil {
		return "The renewed sign-in could not be saved, so your mailbox may have to be connected again: " + why
	}
	mine := strings.TrimSpace(a.Settings().Candidate.Email)
	if err != nil || mine == "" || !strings.Contains(cfg.User, "@") || sameMailbox(cfg.User, mine) {
		return ""
	}
	return fmt.Sprintf("Your applications give %s, but the connected mailbox is %s. Replies show here only if the first forwards to the second.", mine, cfg.User)
}

func sameMailbox(a, b string) bool {
	plain := func(s string) string {
		local, host, _ := strings.Cut(strings.ToLower(strings.TrimSpace(s)), "@")
		local, _, _ = strings.Cut(local, "+")
		if host == "googlemail.com" {
			host = "gmail.com"
		}
		if host == "gmail.com" {
			local = strings.ReplaceAll(local, ".", "")
		}
		return local + "@" + host
	}
	return plain(a) == plain(b)
}

// ---------- outreach ----------

// written is one draft with the person it is for.
type written struct {
	job    store.Job
	d      *reach.Draft
	to     reach.Person
	domain string
}

var rePrefix = regexp.MustCompile(`(?i)^\s*((re|aw|sv|fwd?|wg|tr|rv|res|antw)\s*:\s*)+`)

func plainSubject(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(rePrefix.ReplaceAllString(s, "")), " "))
}

// matchOutreach notices in the user's mail which drafts were sent and who answered.
func (a *App) matchOutreach(received, sent []inbox.Message) []Reply {
	reachMu.Lock()
	defer reachMu.Unlock()
	var ids []string
	json.Unmarshal([]byte(a.DB.KV(draftedKey)), &ids)
	all, before := map[string][]reach.Draft{}, map[string]string{}
	var ws []*written
	for _, id := range ids {
		j, err := a.DB.Get(id)
		ds := a.drafts(id)
		if err != nil || len(ds) == 0 {
			continue
		}
		all[id], before[id] = ds, a.DB.KV("reachdrafts:"+id)
		saved, _ := a.loadReach(j.Company)
		for i := range ds {
			w := &written{job: j, d: &ds[i], domain: saved.Domain, to: reach.Person{ID: ds[i].Person, Name: ds[i].Name}}
			for _, x := range saved.People {
				if x.ID == w.to.ID {
					w.to = x
				}
			}
			for _, c := range a.Referrals(j.Company) {
				w.to.Known = w.to.Known || reach.SamePerson(c.Name, w.to.Name)
			}
			ws = append(ws, w)
		}
	}
	if len(ws) == 0 {
		return nil
	}
	oldestFirst := func(ms []inbox.Message) []inbox.Message {
		ms = slices.Clone(ms)
		sort.SliceStable(ms, func(i, k int) bool { return ms[i].Date.Before(ms[k].Date) })
		return ms
	}
	for _, m := range oldestFirst(sent) {
		noteSent(ws, m)
	}
	var out []Reply
	for _, m := range oldestFirst(received) {
		w, what := answered(ws, m)
		if w == nil {
			continue
		}
		id := m.MessageID
		if id == "" {
			id = m.Date.UTC().Format(time.RFC3339)
		}
		r := Reply{Key: "mail:reach:" + w.job.ID + ":" + w.d.Kind + "~" + w.d.Person + ":" + id, Kind: w.d.Kind, JobID: w.job.ID, Company: w.job.Company,
			Title: w.job.Title, Person: w.to.Name, What: what, Subject: m.Subject, From: m.From, At: m.Date}
		if a.DB.KV(r.Key) == wrongReply {
			continue
		}
		switch when := m.Date.UTC().Format(time.RFC3339); what {
		case repBounced:
			w.d.Bounced = w.d.SentTo
			r.Text = w.d.SentTo + " could not be reached."
		case repAway:
			w.d.Away = inbox.Snippet(m.Text, 220)
			r.Text = w.d.Away
		case repAccepted:
			w.d.Accepted = when
		default:
			w.d.Replied = true
			if !fromLinkedIn(m) { // LinkedIn's notice wraps the message in its own text
				r.Text = inbox.Snippet(m.Text, 220)
			}
			w.d.Answer = firstNonEmpty(r.Text, m.Subject)
		}
		out = append(out, r)
	}
	for id, ds := range all {
		if b, err := json.Marshal(ds); err == nil && string(b) != before[id] {
			a.saveDrafts(id, ds)
		}
	}
	return out
}

// noteSent marks the draft a sent message carries.
func noteSent(ws []*written, m inbox.Message) {
	var best *written
	to := ""
	subject := plainSubject(m.Subject)
	for _, w := range ws {
		same := subject != "" && subject == plainSubject(w.d.Subject)
		// Somebody the user knows gets other mail too, so there the subject has to match.
		if !same && (w.to.Known || m.Date.Before(w.d.At)) {
			continue
		}
		addr := ""
		for _, x := range m.ToAddrs {
			if x != "" && (strings.EqualFold(x, w.to.Email) || reach.NamedAfter(x, w.to.Name, w.domain)) {
				addr = x
			}
		}
		if addr == "" {
			continue
		}
		if slices.Contains(w.d.SentIDs, m.MessageID) {
			return
		}
		better := best == nil || same && subject != plainSubject(best.d.Subject) ||
			same == (subject == plainSubject(best.d.Subject)) && w.d.At.After(best.d.At)
		if better {
			best, to = w, addr
		}
	}
	if best == nil {
		return
	}
	d, when := best.d, m.Date.UTC().Format(time.RFC3339)
	first, _ := time.Parse(time.RFC3339, d.SentAt)
	switch {
	case d.SentAt == "" || d.Bounced != "" && to != d.Bounced: // sent, or sent again to another address
		d.SentAt, d.SentTo, d.Bounced = when, to, ""
	case len(d.SentIDs) == 0 && m.Date.Sub(first) < 24*time.Hour: // the one the user already ticked off
		d.SentTo = to
	case d.AgainAt == "" && !d.Replied:
		d.AgainAt = when
	}
	if m.MessageID != "" {
		d.SentIDs = append(d.SentIDs, m.MessageID)
	}
}

func fromLinkedIn(m inbox.Message) bool {
	return m.FromDomain == "linkedin.com" || strings.HasSuffix(m.FromDomain, ".linkedin.com")
}

var (
	linkedInMessage = regexp.MustCompile(`(?i)^(messag|hit-reply|inmail)`)
	linkedInAccept  = regexp.MustCompile(`(?i)accepted your invitation|your new connection`)
)

// answered finds the draft a received message is an answer to, and what kind of answer it is.
func answered(ws []*written, m inbox.Message) (*written, string) {
	if len(m.Failed) > 0 {
		for _, w := range ws {
			if w.d.SentTo != "" && slices.Contains(m.Failed, strings.ToLower(w.d.SentTo)) {
				return w, repBounced
			}
		}
		return nil, ""
	}
	what := repAnswered
	if m.AutoReply {
		what = repAway
	}
	for _, w := range ws {
		for _, id := range m.Refs {
			if slices.Contains(w.d.SentIDs, id) {
				return w, what
			}
		}
	}
	var best *written
	linkedin := fromLinkedIn(m)
	for _, w := range ws {
		since, sentKnown := w.d.At, false
		if t, err := time.Parse(time.RFC3339, w.d.SentAt); err == nil {
			since, sentKnown = t, true
		}
		if m.Date.Before(since) || w.to.Known && !sentKnown {
			continue
		}
		is := false
		if linkedin {
			is = reach.Mentions(m.FromName+" "+m.Subject, w.to.Name)
		} else {
			is = m.From != "" && (strings.EqualFold(m.From, w.d.SentTo) || strings.EqualFold(m.From, w.to.Email)) ||
				reach.OnDomain(m.FromDomain, w.domain) && reach.SamePerson(m.FromName, w.to.Name)
		}
		if !is {
			continue
		}
		mine := plainSubject(m.Subject) == plainSubject(w.d.Subject)
		if best == nil || mine && plainSubject(m.Subject) != plainSubject(best.d.Subject) || w.d.SentAt > best.d.SentAt {
			best = w
		}
	}
	if best == nil || !linkedin {
		return best, what
	}
	local, _, _ := strings.Cut(m.From, "@")
	switch {
	case linkedInAccept.MatchString(m.Subject):
		return best, repAccepted
	case linkedInMessage.MatchString(local):
		return best, repAnswered
	}
	return nil, "" // "Mei Tanaka shared a post" is not an answer
}

// replyLine says in one sentence what came back.
func replyLine(r Reply) string {
	asked := "your message"
	if r.Kind == reach.Referral {
		asked = "your referral message"
	}
	switch r.What {
	case repAnswered:
		return r.Person + " at " + r.Company + " answered " + asked
	case repAccepted:
		return r.Person + " at " + r.Company + " accepted your LinkedIn invitation"
	case repAway:
		return r.Person + " at " + r.Company + " is away"
	case repBounced:
		return "Your message to " + r.Person + " at " + r.Company + " did not arrive"
	case inbox.KindMessage:
		return r.Company + " wrote to you about your application"
	case inbox.KindDocuments:
		return r.Company + " needs something from you before they go on"
	}
	return r.Company + " wrote: " + mailMeaning(r.What)
}

// Line is replyLine for other packages.
func (r Reply) Line() string { return replyLine(r) }
