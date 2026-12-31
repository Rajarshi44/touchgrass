package app

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/url"
	"strings"
)

// The browser extension talks to the local dashboard with a pairing token,
// kept in the database and shown to the user to paste into the extension.
const extTokenKey = "ext:token"

// ExtensionToken returns the pairing token, creating one if none exists (or a new one with rotate).
func (a *App) ExtensionToken(rotate bool) (string, error) {
	if t := a.DB.KV(extTokenKey); t != "" && !rotate {
		return t, nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	t := hex.EncodeToString(b)
	return t, a.DB.SetKV(extTokenKey, t)
}

// ExtensionAllowed checks a bearer token in constant time. No token stored means nothing is allowed.
func (a *App) ExtensionAllowed(token string) bool {
	want := a.DB.KV(extTokenKey)
	return want != "" && subtle.ConstantTimeCompare([]byte(want), []byte(token)) == 1
}

// Profile is what the extension may fill into application forms, from touchgrass.yml.
type Profile struct {
	Name             string `json:"name"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Location         string `json:"location"`
	LinkedIn         string `json:"linkedin"`
	GitHub           string `json:"github"`
	Website          string `json:"website"`
	Headline         string `json:"headline"`
	GraduationDate   string `json:"graduation_date"`
	NeedsSponsorship bool   `json:"needs_sponsorship"`
}

// FormProfile builds the Profile from the candidate settings.
func (a *App) FormProfile() Profile {
	c := a.Settings().Candidate
	p := Profile{Name: c.Name, Email: c.Email, Phone: c.Phone, Location: c.Location, Headline: c.Headline,
		GraduationDate: c.GraduationDate, NeedsSponsorship: c.NeedsSponsorship}
	name := strings.TrimSpace(c.Name)
	if i := strings.LastIndex(name, " "); i > 0 {
		p.FirstName, p.LastName = name[:i], name[i+1:]
	} else {
		p.FirstName = name
	}
	for _, l := range c.Links {
		link := strings.TrimSpace(l)
		if !strings.Contains(link, "://") {
			link = "https://" + link
		}
		u, err := url.Parse(link)
		if err != nil || u.Host == "" {
			continue
		}
		host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
		switch {
		case strings.HasSuffix(host, "linkedin.com"):
			if p.LinkedIn == "" {
				p.LinkedIn = link
			}
		case host == "github.com":
			if p.GitHub == "" {
				p.GitHub = link
			}
		default:
			if p.Website == "" {
				p.Website = link
			}
		}
	}
	return p
}
