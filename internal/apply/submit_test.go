package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/browser"
)

// Submit is pressed once, whatever the site answers: a second press sends a second application.
func TestSubmitIsPressedOnce(t *testing.T) {
	old := confirmWait
	confirmWait = 4 * time.Second
	defer func() { confirmWait = old }()

	const form = `<form method=post action="/send%s"><label for=a>First name *</label><input id=a name=first required><label for=b>Email *</label><input id=b type=email name=email required>%s<button>Submit application</button></form>`
	const drawn = `<label id=l>Country you live in *</label><div role=combobox id=c aria-labelledby=l aria-controls=o tabindex=0>Select…</div><ul id=o role=listbox hidden><li role=option>Chile</li><li role=option>India</li></ul><input type=hidden name=country id=h>
<script>c.onclick=()=>{o.hidden=!o.hidden};o.querySelectorAll('li').forEach(x=>x.onclick=()=>{c.textContent=h.value=x.textContent;o.hidden=true})</script>`
	var mu sync.Mutex
	hits, country := map[string]int{}, ""
	page := map[string]string{
		"/silent": fmt.Sprintf(form, "/silent", ""), "/broken": fmt.Sprintf(form, "/broken", ""), "/refuse": fmt.Sprintf(form, "/refuse", ""),
		"/late": fmt.Sprintf(form, "/late", ""), "/drawn": fmt.Sprintf(form, "/drawn", drawn), "/inner": fmt.Sprintf(form, "/inner", ""),
		"/lost": fmt.Sprintf(form, "/lost", ""), "/no": fmt.Sprintf(form, "/no", ""),
		"/ta": fmt.Sprintf(form, "/ta", ""), "/notsent": fmt.Sprintf(form, "/notsent", ""), "/nein": fmt.Sprintf(form, "/nein", ""), "/gone": fmt.Sprintf(form, "/gone", ""), "/check": fmt.Sprintf(form, "/check", ""),
		"/frame": `<p>Come and work here.</p><iframe src="/inner" width=600 height=500></iframe>`,
		"/tab":   `<p>Thank you for your interest in Acme. We build boats.</p><a role=button target=_blank href="/inner">Apply now</a>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method != http.MethodPost {
			fmt.Fprint(w, page[r.URL.Path])
			return
		}
		what := strings.TrimPrefix(r.URL.Path, "/send")
		mu.Lock()
		hits[what]++
		if what == "/drawn" {
			country = r.FormValue("country")
		}
		mu.Unlock()
		switch what {
		case "/silent":
			fmt.Fprint(w, page["/silent"])
		case "/broken":
			http.Error(w, "<h1>500 Internal Server Error</h1>", 500)
		case "/refuse":
			fmt.Fprint(w, `<p role=alert>This email address is not valid</p>`+page["/refuse"])
		case "/lost":
			fmt.Fprint(w, `<h1>Unfortunately, we are unable to process your application</h1><p>Please try again later.</p>`)
		case "/no":
			fmt.Fprint(w, `<h1>We have your details</h1><p>Unfortunately, you do not meet the requirements for this role.</p>`)
		case "/ta":
			fmt.Fprint(w, `<h1>Ta-da, thanks!</h1><p>Talk soon.</p>`)
		case "/notsent":
			fmt.Fprint(w, `<h1>Thanks for your interest</h1><p>Your application has not been sent. Please fix the following:</p><ul class=errors><li>Postcode is missing</li></ul>`)
		case "/nein":
			fmt.Fprint(w, `<h1>Ihre Bewerbung wurde nicht gesendet</h1><div role=alert>Bitte Telefonnummer angeben</div>`)
		case "/gone":
			fmt.Fprint(w, `<h1>Thanks, but this one is taken</h1><p>The role is now filled.</p>`)
		case "/check":
			fmt.Fprint(w, `<h1>Thanks!</h1><p>Please confirm your email to finish: we sent you a link.</p>`)
		case "/late":
			time.Sleep(2500 * time.Millisecond)
			fmt.Fprint(w, `<h1>Application received</h1>`)
		default:
			fmt.Fprint(w, `<h1>Thank you for applying!</h1>`)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tabs := newTabs(t, 3) // three sites at a time: most of the test is waiting for them
	p := Profile{FirstName: "Asha", Email: "asha@example.com", Country: "India"}
	plan := func(pg Page, done []Answer) []Answer { return Plan(ctx, pg, p, done...) }
	type site struct{ path, sent, state string }
	lanes := make([][]site, len(tabs))
	for i, c := range []site{
		{"/silent", "/silent", "unconfirmed"}, {"/broken", "/broken", "unconfirmed"}, {"/refuse", "/refuse", "failed"},
		{"/late", "/late", "submitted"}, {"/lost", "/lost", "unconfirmed"}, {"/no", "/no", "submitted"}, {"/ta", "/ta", "submitted"}, {"/notsent", "/notsent", "failed"}, {"/nein", "/nein", "failed"}, {"/gone", "/gone", "failed"}, {"/check", "/check", "unconfirmed"}, {"/drawn", "/drawn", "submitted"}, {"/frame", "/inner", "submitted"}, {"/tab", "/inner", "submitted"},
	} {
		if c.sent == "/inner" { // two ways to one form, which counts them together
			i = 0
		}
		lanes[i%len(tabs)] = append(lanes[i%len(tabs)], c)
	}
	check := func(tab *browser.Tab, c site) {
		mu.Lock()
		before := hits[c.sent]
		mu.Unlock()
		if o := Run(ctx, tab, srv.URL+c.path, nil, plan, false); o.State != "ready" {
			t.Errorf("%s preview: %s %s", c.path, o.State, o.Reason)
		}
		mu.Lock()
		if hits[c.sent] != before {
			t.Errorf("%s: the preview sent something", c.path)
		}
		mu.Unlock()
		o := Run(ctx, tab, srv.URL+c.path, nil, plan, true)
		mu.Lock()
		if o.State != c.state || hits[c.sent] != before+1 {
			t.Errorf("%s: %s (%s), sent %d times; want %s, once", c.path, o.State, o.Reason, hits[c.sent]-before, c.state)
		}
		mu.Unlock()
	}
	var wg sync.WaitGroup
	for i, lane := range lanes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, c := range lane {
				check(tabs[i], c)
			}
		}()
	}
	wg.Wait()
	if country != "India" {
		t.Errorf("the drawn dropdown sent %q", country)
	}
}
