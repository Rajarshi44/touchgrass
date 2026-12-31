package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A field that is given the words of another question gets a wrong answer. These are the
// shapes that real application systems use.
func TestEachFieldGetsItsOwnQuestion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<h1>Apply</h1><form>
<div><p>Resume*</p><div><div><button type=button>Choose File*</button><p>No file selected</p></div><input name=cv type=file aria-label="file-input"></div></div>
<h2>Personal details</h2>
<h3><span>Full name</span><span>*</span></h3><input name=full><div class="error-container" style="display:none"><span>A full name is required</span></div>
<h3>Email address</h3><input name=mail>
<div><h3>Describe a project where people pushed back. What did you change?</h3><div class="question-body"><p>Please keep responses to 250 words or less.</p></div><textarea name=story></textarea></div>
<fieldset><legend>3. Questions</legend>
<div><label for="q1"><span>Are you a former employee?</span></label><div><div id=l1 hidden>Are you a former employee? yes</div><input type=radio id=q1_true name=former aria-labelledby=l1 value=true><label aria-labelledby=l1 for=q1_true>Yes</label></div><div><input type=radio id=q1_false name=former value=false><label for=q1_false>No</label></div></div>
<div><label for="q2"><span>Are you a current employee?</span></label><div><input type=radio id=q2_true name=current value=true><label for=q2_true>Yes</label></div><div><input type=radio id=q2_false name=current value=false><label for=q2_false>No</label></div></div>
</fieldset>
<div><h3>What are your pay expectations?*</h3><ul><li><label><input type=radio name=pay value=a><span>Under 50,000</span></label></li><li><label><input type=radio name=pay value=b><span>Over 50,000</span></label></li></ul></div>
<ul><li><input type=checkbox name=sms><span>Send me text messages about my application</span></li></ul>
<button>Submit application</button></form>`)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pg, err := Open(ctx, newTab(t), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Field{}
	for _, f := range pg.Fields {
		got[f.Name] = f
	}
	for name, want := range map[string]string{
		"cv":      "Resume*",
		"full":    "Full name*",
		"mail":    "Email address",
		"story":   "Describe a project where people pushed back. What did you change? Please keep responses to 250 words or less.",
		"former":  "Are you a former employee?",
		"current": "Are you a current employee?",
		"pay":     "What are your pay expectations?*",
		"sms":     "Send me text messages about my application",
	} {
		if got[name].Label != want {
			t.Errorf("%s: %q, want %q", name, got[name].Label, want)
		}
	}
	if n := len(got["former"].Options); n != 2 {
		t.Errorf("yes/no question has %d options", n)
	}
}
