package inbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/outbound"
)

// Outlook.com, Hotmail and Live refuse passwords for reading mail, app passwords too. What they
// offer instead is a sign-in on Microsoft's own page: touchgrass shows a short code, the user types
// it at microsoft.com and allows "Read your mail". touchgrass gets a token that can read mail and
// nothing else, never the password, and the user can take it back in their Microsoft account.
//
// Microsoft wants every program that asks for this to be registered (free, by whoever publishes
// it). Without that number the sign-in is not offered.

// MicrosoftApp is the number of the registration, set when touchgrass is built. The key
// TOUCHGRASS_MS_CLIENT_ID comes first.
var MicrosoftApp = ""

// Where Microsoft is; tests put their own server here.
var (
	microsoftLogin = "https://login.microsoftonline.com/common/oauth2/v2.0"
	microsoftGraph = "https://graph.microsoft.com/v1.0"
)

const (
	microsoftScope = "offline_access https://graph.microsoft.com/Mail.Read"
	// A token is kept in the place of the password, marked as one.
	microsoftMark = "microsoft:"
)

// IsMicrosoft says whether a mail server is one of those that refuse passwords.
func IsMicrosoft(host string) bool {
	h, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(host)), ":")
	return h == "outlook.office365.com" || h == "imap-mail.outlook.com" || h == "outlook.office.com"
}

// SignIn is a sign-in the user has to finish on Microsoft's page.
type SignIn struct {
	Code string `json:"user_code"`
	Page string `json:"verification_uri"`

	Device string `json:"device_code"`
	Every  int    `json:"interval"`
	Lives  int    `json:"expires_in"`
	client string
}

type microsoftAnswer struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Error   string `json:"error"`
	Why     string `json:"error_description"`
}

func microsoftPost(ctx context.Context, path string, form url.Values, out any) error {
	r, err := http.NewRequestWithContext(ctx, "POST", microsoftLogin+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := outbound.Client("email sign-in (Microsoft)", 30*time.Second).Do(r)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

// StartMicrosoft asks for a code to show.
func StartMicrosoft(ctx context.Context, client string) (*SignIn, error) {
	var out struct {
		SignIn
		microsoftAnswer
	}
	if err := microsoftPost(ctx, "/devicecode", url.Values{"client_id": {client}, "scope": {microsoftScope}}, &out); err != nil {
		return nil, err
	}
	if out.Code == "" || !strings.HasPrefix(out.Page, "https://") {
		return nil, errors.New("Microsoft did not start the sign-in: " + firstLine(out.Why, out.Error))
	}
	out.client = client
	return &out.SignIn, nil
}

// Wait waits until the user has finished, and gives what goes in the place of the password.
func (s *SignIn) Wait(ctx context.Context) (string, error) {
	every := time.Duration(max(s.Every, 1)) * time.Second
	ctx, cancel := context.WithTimeout(ctx, time.Duration(max(s.Lives, 60))*time.Second)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return "", errors.New("the code was not used in time. Start again to get a new one")
		case <-time.After(every):
		}
		var a microsoftAnswer
		if err := microsoftPost(ctx, "/token", url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "client_id": {s.client}, "device_code": {s.Device}}, &a); err != nil {
			continue // a dropped connection: the code is still good
		}
		switch {
		case a.Refresh != "":
			return microsoftMark + s.client + ":" + a.Refresh, nil
		case a.Error == "authorization_pending":
		case a.Error == "slow_down":
			every += 5 * time.Second
		case a.Error == "authorization_declined":
			return "", errors.New("you did not allow it on Microsoft's page, so nothing was connected")
		default:
			return "", errors.New("Microsoft refused: " + firstLine(a.Why, a.Error))
		}
	}
}

func firstLine(ss ...string) string {
	for _, s := range ss {
		if s = strings.TrimSpace(strings.SplitN(s, "\n", 2)[0]); s != "" {
			return s
		}
	}
	return "no reason given"
}

type graphMail struct {
	ID      string    `json:"internetMessageId"`
	Subject string    `json:"subject"`
	At      time.Time `json:"receivedDateTime"`
	Sent    time.Time `json:"sentDateTime"`
	From    graphWho  `json:"from"`
	To      []graphWho
	Cc      []graphWho `json:"ccRecipients"`
	Body    struct {
		Type string `json:"contentType"`
		Text string `json:"content"`
	} `json:"body"`
	Headers []struct{ Name, Value string } `json:"internetMessageHeaders"`
}

func (m *graphMail) UnmarshalJSON(b []byte) error {
	type plain graphMail
	x := struct {
		*plain
		To []graphWho `json:"toRecipients"`
	}{plain: (*plain)(m)}
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	m.To = x.To
	return nil
}

type graphWho struct {
	Address struct{ Name, Address string } `json:"emailAddress"`
}

func fetchMicrosoft(ctx context.Context, cfg Config, withSent bool) (received, sent []Message, err error) {
	client, refresh, ok := strings.Cut(strings.TrimPrefix(cfg.Password, microsoftMark), ":")
	if !ok {
		return nil, nil, ErrAuth
	}
	var a microsoftAnswer
	if err := microsoftPost(ctx, "/token", url.Values{"grant_type": {"refresh_token"}, "client_id": {client}, "refresh_token": {refresh}, "scope": {microsoftScope}}, &a); err != nil {
		return nil, nil, fmt.Errorf("could not reach Microsoft: %w", err)
	}
	if a.Access == "" && a.Error != "invalid_grant" && a.Error != "interaction_required" {
		return nil, nil, fmt.Errorf("Microsoft did not answer as expected (%s). Your sign-in is kept, and the next check tries again", firstLine(a.Why, a.Error))
	}
	if a.Access == "" {
		return nil, nil, errors.New("Microsoft no longer accepts the sign-in. Connect your email again under Settings, Email and alerts")
	}
	if a.Refresh != "" && a.Refresh != refresh && cfg.Renew != nil {
		cfg.Renew(microsoftMark + client + ":" + a.Refresh) // they are good for 90 days from the last use
	}
	if received, err = graphFolder(ctx, a.Access, "inbox", cfg, true); err != nil || !withSent {
		return received, nil, err
	}
	sent, _ = graphFolder(ctx, a.Access, "sentitems", cfg, false)
	return received, sent, nil
}

func graphFolder(ctx context.Context, token, folder string, cfg Config, text bool) ([]Message, error) {
	fields := "internetMessageId,subject,receivedDateTime,sentDateTime,from,toRecipients,ccRecipients"
	if text {
		fields += ",body,internetMessageHeaders"
	}
	next := microsoftGraph + "/me/mailFolders/" + folder + "/messages?" + url.Values{"$select": {fields}, "$top": {"50"}, "$orderby": {"receivedDateTime desc"},
		"$filter": {"receivedDateTime ge " + cfg.Since.UTC().Format("2006-01-02T15:04:05Z")}}.Encode()
	hc := outbound.Client("email (read-only)", 60*time.Second)
	var out []Message
	for next != "" && len(out) < cfg.Max {
		if !strings.HasPrefix(next, microsoftGraph+"/") { // the token goes to Microsoft only
			return out, errors.New("Microsoft pointed to another address for the next page")
		}
		r, err := http.NewRequestWithContext(ctx, "GET", next, nil)
		if err != nil {
			return out, err
		}
		r.Header.Set("Authorization", "Bearer "+token)
		res, err := hc.Do(r)
		if err != nil {
			return out, err
		}
		var page struct {
			Value []graphMail
			Next  string `json:"@odata.nextLink"`
			Error struct{ Message string }
		}
		err = json.NewDecoder(io.LimitReader(res.Body, 64<<20)).Decode(&page)
		res.Body.Close()
		if res.StatusCode != 200 {
			return out, fmt.Errorf("Microsoft answered %d: %s", res.StatusCode, firstLine(page.Error.Message))
		}
		if err != nil {
			return out, err
		}
		for _, m := range page.Value {
			if x, err := Parse(m.raw()); err == nil {
				out = append(out, x)
			}
		}
		next = page.Next
	}
	if len(out) > cfg.Max {
		out = out[:cfg.Max]
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out, nil
}

// raw writes the message the way mail travels, so that one reader serves every provider.
func (m graphMail) raw() []byte {
	var b bytes.Buffer
	clean := strings.NewReplacer("\r", " ", "\n", " ")
	head := func(k, v string) {
		if v != "" {
			b.WriteString(k + ": " + clean.Replace(v) + "\r\n")
		}
	}
	who := func(ws ...graphWho) string {
		var out []string
		for _, w := range ws {
			if w.Address.Address != "" {
				out = append(out, mime.QEncoding.Encode("utf-8", strings.ReplaceAll(w.Address.Name, `"`, ""))+" <"+w.Address.Address+">")
			}
		}
		return strings.Join(out, ", ")
	}
	at := m.At
	if at.IsZero() {
		at = m.Sent
	}
	head("From", who(m.From))
	head("To", who(m.To...))
	head("Cc", who(m.Cc...))
	head("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	head("Date", at.Format(time.RFC1123Z))
	head("Message-Id", m.ID)
	for _, h := range m.Headers {
		switch strings.ToLower(h.Name) {
		case "in-reply-to", "references", "auto-submitted", "x-failed-recipients":
			head(h.Name, h.Value)
		}
	}
	kind := "text/plain"
	if strings.EqualFold(m.Body.Type, "html") {
		kind = "text/html"
	}
	b.WriteString("Content-Type: " + kind + "; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + m.Body.Text)
	return b.Bytes()
}
