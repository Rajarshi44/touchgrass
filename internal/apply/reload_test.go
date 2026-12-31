package apply

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Some sites load the page again once they have the CV. Others end with a check that only a
// person can pass: the answers are ready all the same.
func TestReloadAfterCVAndCheckAtTheEnd(t *testing.T) {
	sent := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch {
		case r.Method == http.MethodPost:
			r.ParseMultipartForm(1 << 20)
			sent <- r.FormValue("first") + "|" + r.FormValue("mail") + "|" + r.PostFormValue("has")
			fmt.Fprint(w, `<h1>Thank you for applying!</h1>`)
		case r.URL.Path == "/check":
			fmt.Fprint(w, `<h1>Apply</h1><form method=post><label>First name *<input name=first required></label><label>Email *<input name=mail required></label>
<label>Type the characters you see<input name=captcha_code class=captcha required></label><button>Submit application</button></form>`)
		default:
			cv := `<label>Resume *<input type=file name=cv required onchange="location='/?has=1'"></label>`
			if r.URL.Query().Get("has") != "" {
				cv = `<p>Your CV: cv.pdf</p><input type=hidden name=has value=yes>`
			}
			fmt.Fprint(w, `<h1>Apply</h1><form method=post enctype=multipart/form-data>`+cv+`<label>First name *<input name=first required></label><label>Email *<input name=mail required></label><button>Submit application</button></form>`)
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	resume := filepath.Join(t.TempDir(), "cv.pdf")
	os.WriteFile(resume, []byte("%PDF-1.4\n%%EOF\n"), 0o600)
	p := Profile{FirstName: "Asha", LastName: "Rao", Email: "asha.rao@example.com", Resume: resume}
	plan := func(pg Page, known []Answer) []Answer { return Plan(ctx, pg, p, known...) }
	if o := Run(ctx, newTab(t), srv.URL+"/", nil, plan, true); o.State != "submitted" {
		t.Errorf("reload: %s %s", o.State, o.Reason)
	} else if got := <-sent; got != "Asha|asha.rao@example.com|yes" {
		t.Errorf("reload sent %q", got)
	}
	o := Run(ctx, newTab(t), srv.URL+"/check", nil, plan, true)
	if o.State != "captcha" || len(o.Answers) != 2 || o.Answers[0].Answer != "Asha" {
		t.Errorf("check: %s %s %+v", o.State, o.Reason, o.Answers)
	}
	if len(sent) > 0 {
		t.Error("a form with a check was sent")
	}
}
