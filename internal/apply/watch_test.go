package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// After the user signs in, each form page is filled for them. Their own typing stays, and
// only they press the buttons.
func TestFillsAfterTheUserSignedIn(t *testing.T) {
	var sent atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/job":
			fmt.Fprint(w, `<h1>Sign in</h1><input type=email aria-label=Email><input type=password aria-label=Password><button onclick="location.href='/one'">Sign in</button>`)
		case "/one":
			fmt.Fprint(w, `<label for=a>First name *</label><input id=a><label for=b>Email *</label><input id=b value="typed@by.me"><label for=x>Please leave this field blank</label><input id=x><button onclick="location.href='/two'">Next</button>`)
		case "/two":
			fmt.Fprint(w, `<label for=c>Telefoonnummer *</label><input id=c><button onclick="location.href='/sent'">Submit application</button>`)
		case "/sent":
			sent.Add(1)
			fmt.Fprint(w, `<h1>Thank you for applying!</h1>`)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tab := newTab(t)
	p := Profile{FirstName: "Asha", Email: "asha@example.com", Phone: "+91 1"}
	pg, err := Open(ctx, tab, srv.URL+"/job")
	if err != nil || !pg.Login {
		t.Fatalf("%+v %v", pg, err)
	}
	got := make(chan string, 1)
	go func() {
		got <- Watch(ctx, tab, 100*time.Second, func(pg Page) { Fill(ctx, tab, OnlyEmpty(Plan(ctx, pg, p))) })
	}()
	value := func(id string) string {
		var v string
		for i := 0; i < 120; i++ {
			tab.Eval(ctx, `document.getElementById("`+id+`")?.value || ""`, &v)
			if v != "" {
				return v
			}
			time.Sleep(250 * time.Millisecond)
		}
		return ""
	}
	press := func() { tab.Eval(ctx, `document.querySelector("button").click()`, nil) }
	press()
	if v := value("a"); v != "Asha" {
		t.Errorf("first name: %q", v)
	}
	if v := value("b"); v != "typed@by.me" {
		t.Errorf("the user's own typing was changed to %q", v)
	}
	var trap string
	tab.Eval(ctx, `document.getElementById("x").value`, &trap)
	if trap != "" {
		t.Errorf("the trap field was filled: %q", trap)
	}
	press()
	if v := value("c"); v != "+91 1" {
		t.Errorf("phone: %q", v)
	}
	if sent.Load() != 0 {
		t.Error("something was sent before the user pressed the button")
	}
	press()
	if c := <-got; c == "" || sent.Load() != 1 {
		t.Errorf("confirmation %q, sent %d", c, sent.Load())
	}
}
