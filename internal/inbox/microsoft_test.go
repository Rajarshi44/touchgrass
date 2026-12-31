package inbox

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMicrosoftSignInAndReading(t *testing.T) {
	asked, auth := 0, ""
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login/devicecode", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_id") != "app-1" || !strings.Contains(r.FormValue("scope"), "Mail.Read") || strings.Contains(r.FormValue("scope"), "Send") || strings.Contains(r.FormValue("scope"), "ReadWrite") {
			t.Errorf("asked for %v", r.Form)
		}
		fmt.Fprint(w, `{"user_code":"ABCD-EFGH","verification_uri":"https://www.microsoft.com/link","device_code":"dev","interval":1,"expires_in":900}`)
	})
	mux.HandleFunc("POST /login/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") == "refresh_token" {
			if r.FormValue("refresh_token") == "busy" {
				w.WriteHeader(503)
				fmt.Fprint(w, `{"error":"temporarily_unavailable","error_description":"try later"}`)
				return
			}
			if r.FormValue("refresh_token") != "r1" {
				w.WriteHeader(400)
				fmt.Fprint(w, `{"error":"invalid_grant","error_description":"expired"}`)
				return
			}
			fmt.Fprint(w, `{"access_token":"a1","refresh_token":"r2"}`)
			return
		}
		if asked++; asked == 1 {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":"authorization_pending"}`)
			return
		}
		fmt.Fprint(w, `{"access_token":"a0","refresh_token":"r1"}`)
	})
	mux.HandleFunc("GET /graph/me/mailFolders/{f}/messages", func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if r.PathValue("f") == "sentitems" {
			if strings.Contains(r.URL.RawQuery, "body") {
				t.Error("the text of sent messages is not asked for")
			}
			fmt.Fprint(w, `{"value":[{"internetMessageId":"<s@x>","subject":"Hello","sentDateTime":"2026-12-02T10:00:00Z","toRecipients":[{"emailAddress":{"name":"Jo","address":"jo@acme.example"}}]}]}`)
			return
		}
		fmt.Fprint(w, `{"value":[{"internetMessageId":"<m@x>","subject":"Einladung zum Gespräch","receivedDateTime":"2026-12-03T10:00:00Z","from":{"emailAddress":{"name":"Zoë \"HR\"","address":"hr@acme.example"}},"toRecipients":[{"emailAddress":{"address":"me@outlook.com"}}],"body":{"contentType":"html","content":"<p>We would like to <b>invite</b> you.</p>"},"internetMessageHeaders":[{"name":"In-Reply-To","value":"<s@x>"}]}]}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	l, g := microsoftLogin, microsoftGraph
	defer func() { microsoftLogin, microsoftGraph = l, g }()
	microsoftLogin, microsoftGraph = srv.URL+"/login", srv.URL+"/graph"

	in, err := StartMicrosoft(context.Background(), "app-1")
	if err != nil || in.Code != "ABCD-EFGH" {
		t.Fatal(in, err)
	}
	token, err := in.Wait(context.Background())
	if err != nil || asked != 2 {
		t.Fatal(token, asked, err)
	}
	renewed := ""
	cfg := Config{User: "me@outlook.com", Password: token, Host: "outlook.office365.com", Since: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Renew: func(s string) { renewed = s }}
	got, sent, err := FetchWithSent(context.Background(), cfg)
	if err != nil || len(got) != 1 || len(sent) != 1 {
		t.Fatal(got, sent, err)
	}
	m := got[0]
	if m.From != "hr@acme.example" || m.Subject != "Einladung zum Gespräch" || !strings.Contains(m.Text, "invite") || strings.Contains(m.Text, "<b>") || len(m.Refs) != 1 || m.Date.IsZero() {
		t.Errorf("%+v", m)
	}
	if auth != "Bearer a1" || !strings.HasSuffix(renewed, ":r2") {
		t.Errorf("token %q, renewed %q", auth, renewed)
	}
	if len(sent[0].ToAddrs) != 1 || sent[0].ToAddrs[0] != "jo@acme.example" {
		t.Errorf("%+v", sent[0])
	}
	cfg.Password = strings.Replace(token, "r1", "old", 1)
	if _, err := Fetch(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "Connect your email again") {
		t.Error(err)
	}
	cfg.Password = strings.Replace(token, "r1", "busy", 1)
	if _, err := Fetch(context.Background(), cfg); err == nil || strings.Contains(err.Error(), "Connect your email again") || !strings.Contains(err.Error(), "try later") {
		t.Errorf("a server that is busy has not ended the sign-in: %v", err)
	}
	if !IsMicrosoft("Outlook.office365.com:993") {
		t.Error("a port does not make it another server")
	}
	if _, err := Fetch(context.Background(), Config{User: "me@hotmail.com", Password: "secret"}); err == nil || !strings.Contains(err.Error(), "refuse") {
		t.Errorf("a password is never sent to a server that refuses all of them: %v", err)
	}
}
