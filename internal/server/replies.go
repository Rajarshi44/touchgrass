package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/inbox"
)

// mailEvery is how old the last look at the mailbox may be when the dashboard opens.
const mailEvery = time.Hour

// replyRoutes serve what came back from companies and from people the user wrote to.
func (s *Server) replyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/replies", func(w http.ResponseWriter, r *http.Request) {
		_, err := s.App.MailConfig()
		writeJSON(w, map[string]any{"connected": err == nil, "last": s.App.DB.KV("mail:last"), "note": s.App.MailNote(),
			"replies": s.App.Replies(), "suggestions": s.App.PendingMail()})
	})
	mux.HandleFunc("POST /api/mail/check", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"task": s.checkMail()})
	})
	// The dashboard asks this when it opens.
	mux.HandleFunc("POST /api/mail/auto", func(w http.ResponseWriter, r *http.Request) {
		if !s.mailDue() {
			writeJSON(w, map[string]string{"task": ""})
			return
		}
		writeJSON(w, map[string]string{"task": s.checkMail()})
	})
	// connect tries the sign-in first and keeps the settings only when it works.
	mux.HandleFunc("POST /api/mail/connect", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ User, Password, Host string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		cfg := inbox.Config{User: strings.TrimSpace(in.User), Password: strings.TrimSpace(in.Password), Host: strings.TrimSpace(in.Host)}
		if strings.ContainsAny(cfg.User+cfg.Password+cfg.Host, "\r\n") || !strings.Contains(cfg.User, "@") {
			fail(w, 400, errors.New("type your email address and an app password"))
			return
		}
		if cfg.Host == "" {
			if cfg.Host = inbox.FindHost(r.Context(), cfg.User); cfg.Host == "" {
				fail(w, 400, errors.New("could not tell which mail server this address uses. Type it under Mail server; your provider's help calls it the IMAP server"))
				return
			}
		}
		if inbox.IsMicrosoft(cfg.Host) { // no password works there: the user signs in on Microsoft's page
			s.connectMicrosoft(w, r, cfg)
			return
		}
		if cfg.Password == "" {
			fail(w, 400, errors.New("type your email address and an app password"))
			return
		}
		if cfg.Host == "imap.gmail.com" {
			cfg.Password = strings.ReplaceAll(cfg.Password, " ", "") // Google shows it in four groups
		}
		ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
		defer cancel()
		if err := inbox.Try(ctx, cfg); err != nil {
			if errors.Is(err, inbox.ErrAuth) {
				err = fmt.Errorf("%w. %s", err, inbox.AppPasswordHelp(cfg.Host))
			}
			fail(w, 400, err)
			return
		}
		s.keepMailKeys(w, r, cfg)
	})
	mux.HandleFunc("POST /api/mail/disconnect", func(w http.ResponseWriter, r *http.Request) {
		s.keepMailKeys(w, r, inbox.Config{})
	})
	mux.HandleFunc("POST /api/mail/wrong", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Key string }
		if err := readJSON(r, &in); err != nil {
			fail(w, 400, err)
			return
		}
		if err := s.App.WrongMail(in.Key); err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
}

func (s *Server) connectMicrosoft(w http.ResponseWriter, r *http.Request, cfg inbox.Config) {
	client := s.App.Key("TOUCHGRASS_MS_CLIENT_ID")
	if client == "" {
		client = inbox.MicrosoftApp
	}
	if client == "" {
		fail(w, 400, errors.New("Outlook, Hotmail and Microsoft 365 refuse every password for reading mail, and this copy of touchgrass has no Microsoft registration to sign in with instead. Let Outlook forward your job mail to an address that works, or see “Outlook” in the guide"))
		return
	}
	in, err := inbox.StartMicrosoft(r.Context(), client)
	if err != nil {
		fail(w, 400, err)
		return
	}
	id := s.start("mailsignin", func(ctx context.Context, t *task) (any, error) {
		t.say("Waiting for you on Microsoft's page")
		token, err := in.Wait(ctx)
		if err != nil {
			return nil, err
		}
		cfg.Password = token
		if err := inbox.Try(ctx, cfg); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, s.saveMailKeys(cfg)
	})
	writeJSON(w, map[string]string{"task": id, "code": in.Code, "page": in.Page})
}

func (s *Server) saveMailKeys(c inbox.Config) error {
	for _, k := range [][2]string{{"TOUCHGRASS_IMAP_USER", c.User}, {"TOUCHGRASS_IMAP_PASSWORD", c.Password}, {"TOUCHGRASS_IMAP_HOST", c.Host}} {
		if err := SetKey(s.App.WS.Keys(), k[0], k[1]); err != nil {
			return err
		}
	}
	return s.App.Reload()
}

func (s *Server) keepMailKeys(w http.ResponseWriter, r *http.Request, c inbox.Config) {
	if err := s.saveMailKeys(c); err != nil {
		fail(w, 500, err)
		return
	}
	s.getSettings(w, r)
}

func (s *Server) checkMail() string {
	return s.start("mail", func(ctx context.Context, t *task) (any, error) {
		t.say("Reading your email (read-only)")
		known := map[string]bool{}
		for _, r := range s.App.Replies() {
			known[r.Key] = true
		}
		if _, err := s.App.CheckMail(ctx, ""); err != nil {
			return nil, err
		}
		fresh := 0
		for _, r := range s.App.Replies() {
			if !known[r.Key] {
				fresh++
			}
		}
		n, _ := strconv.Atoi(s.App.DB.KV("mail:alerts"))
		return map[string]any{"new": fresh, "alert_jobs": n}, nil
	})
}
