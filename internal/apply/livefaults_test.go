package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Two faults from the second run over live forms: a phone number refused for its spaces while it
// is typed, and a nameless address line that took the heading of the question above it.
func TestFaultsFromTheSecondLiveRun(t *testing.T) {
	sent := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodPost {
			sent <- r.FormValue("first") + "|" + r.FormValue("tel")
			fmt.Fprint(w, `<h1>Thank you for applying!</h1>`)
			return
		}
		fmt.Fprint(w, `<h1>Bewerbung</h1><form method=post>
<div class=g><label for=f class=control-label>Vorname:*</label><div><input id=f name=first required></div></div>
<div class=g><div role=radiogroup aria-labelledby=b16><label id=b16 class=control-label>16. Geburtstag erreicht:</label><div>
<label for=y><input type=radio id=y name=b value=1> Ja</label><label for=n><input type=radio id=n name=b value=0> Nein</label></div></div></div>
<div class=a><fieldset><div class=g><label for=a1 class=control-label>Adresse:</label><div><input id=a1 name=address1></div></div>
<div class=g><div><input id=a2 name=address2></div></div>
<div class=g><label for=c class=control-label>Ort:</label><div><input id=c name=city></div><label for=z class=control-label>PLZ:</label><div><input id=z name=zip></div></div></fieldset></div>
<div class=g><label for=t class=control-label>Telefon:*</label><div><input type=text id=t name=tel required><span id=t-error class=error></span></div></div>
<button>Bewerbung absenden</button></form><script>
t.oninput = t.onblur = () => { document.getElementById("t-error").textContent = !t.value || /^\+?\d{7,15}$/.test(t.value) ? "" : "Invalid phone number format"; };
document.forms[0].onsubmit = () => !document.getElementById("t-error").textContent;</script>`)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	p := Profile{FirstName: "Asha", LastName: "Rao", Phone: "+91 90000 12345", Country: "India", JobCountry: "Germany"}
	tab := newTab(t)
	page, err := Open(ctx, tab, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for _, f := range page.Fields {
		if f.Label == "16. Geburtstag erreicht:" {
			named++
		}
	}
	if named != 1 {
		t.Errorf("%d fields are called \"16. Geburtstag erreicht\": %+v", named, page.Fields)
	}
	approved := Plan(ctx, page, p)
	plan := func(pg Page, known []Answer) []Answer { return Plan(ctx, pg, p, known...) }
	// The number is put right while the form is filled in, before anything is pressed.
	ready := Run(ctx, tab, srv.URL, approved, plan, false)
	if got := said(ready.Answers); ready.State != "ready" || !strings.Contains(got, "+919000012345") {
		t.Errorf("before Submit: %s %s %s", ready.State, ready.Reason, got)
	}
	if o := Run(ctx, tab, srv.URL, approved, plan, true); o.State != "submitted" {
		t.Fatalf("%s %s %+v", o.State, o.Reason, o.Answers)
	}
	if got := <-sent; got != "Asha|+919000012345" {
		t.Errorf("sent %q", got)
	}
}
