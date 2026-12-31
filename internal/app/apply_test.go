package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

func TestApplyThroughTouchgrass(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	var mu sync.Mutex
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodPost {
			r.ParseMultipartForm(1 << 20)
			mu.Lock()
			for k, v := range r.MultipartForm.Value {
				got[k] = v[0]
			}
			if _, fh, err := r.FormFile("resume"); err == nil {
				got["resume"] = fh.Filename
			}
			mu.Unlock()
			fmt.Fprint(w, `<h1>Thank you for applying</h1>`)
			return
		}
		if r.URL.Path == "/jobs/short" {
			fmt.Fprint(w, `<form method=post enctype=multipart/form-data><label for=c>Email *</label><input id=c type=email name=short required><button type=submit>Submit application</button></form>`)
			return
		}
		fmt.Fprint(w, `<form method=post enctype=multipart/form-data>
<label for=a>First name *</label><input id=a name=first required>
<label for=b>Last name *</label><input id=b name=last required>
<label for=c>Email *</label><input id=c type=email name=email required>
<label for=d>Resume *</label><input id=d type=file name=resume required>
<label for=e>Are you authorized to work in India? *</label><select id=e name=auth required><option value="">Select</option><option>Yes</option><option>No</option></select>
<label for=f>Tell us about a project you are proud of *</label><textarea id=f name=project required></textarea>
<label><input type=checkbox name=ok required> I agree to the privacy policy</label>
<button type=submit>Submit application</button></form>`)
	}))
	defer srv.Close()

	noAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusBadRequest) }))
	defer noAI.Close()
	a := newApp(t, noAI.URL) // an AI that refuses: open questions go to the user
	t.Setenv("TOUCHGRASS_BROWSER", exe)
	t.Cleanup(a.closeBrowser)
	s := a.Settings()
	s.Candidate.Email, s.Candidate.Location = "asha@example.com", "Kolkata, India"
	s.Apply.AcceptNotices, s.Apply.DailyCap = true, 1
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(a.WS.Output(), 0o755)
	os.WriteFile(filepath.Join(a.WS.Output(), "cv.pdf"), []byte("%PDF-1.4"), 0o644)

	j, _, err := a.AddText("Acme", "Software Engineer Intern", "Bengaluru, India", srv.URL+"/jobs/1", "Build Go services.")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	x, err := a.PrepareApplication(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if x.State != "needs_you" || got["email"] != "" {
		t.Fatalf("prepare must stop for the project question and send nothing: %s %s", x.State, x.Reason)
	}
	var qid string
	for _, an := range x.Answers {
		if strings.Contains(an.Label, "project") {
			qid = an.ID
		}
		if an.Key == "authorized" && an.Answer != "Yes" {
			t.Fatalf("India authorization: %+v", an)
		}
	}
	x, err = a.SetAnswers(x.ID, map[string]string{qid: "touchgrass, a job search tool in Go."})
	if err != nil || x.State != "ready" {
		t.Fatalf("answers: %s %v", x.State, err)
	}
	x, err = a.SubmitApplication(ctx, x.ID)
	if err != nil || x.State != "submitted" || x.SubmittedBy != "touchgrass" {
		t.Fatalf("submit: %+v %v", x, err)
	}
	if got["first"] != "Asha" || got["last"] != "Rao" || got["resume"] != "Asha_Rao_CV.pdf" || got["auth"] != "Yes" || got["project"] != "touchgrass, a job search tool in Go." {
		t.Fatalf("sent: %v", got)
	}
	if j2, _ := a.DB.Get(j.ID); j2.Status != store.StatusApplied {
		t.Fatalf("job status: %s", j2.Status)
	}
	if x.Shot == "" {
		t.Fatal("no screenshot of the sent form")
	}

	// The daily cap stops the next one.
	j3, _, _ := a.AddText("Beta", "Backend Intern", "India", srv.URL+"/jobs/2", "Go.")
	y, err := a.PrepareApplication(ctx, j3.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SubmitApplication(ctx, y.ID); !errors.Is(err, ErrDailyCap) {
		t.Fatalf("cap: %v", err)
	}

	// "I approve each one" holds for a batch too; batch mode sends, and does not count as the user reading.
	s = a.Settings()
	s.Apply.DailyCap = 5
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	j4, _, _ := a.AddText("Gamma", "Go Intern", "India", srv.URL+"/jobs/short", "Go.")
	r, err := a.ApplyBatch(ctx, []string{j4.ID}, nil)
	if err != nil || len(r.Sent) != 0 || len(r.Waiting) != 1 || r.Waiting[0].State != "ready" || got["short"] != "" {
		t.Fatalf("approve mode sent without asking: %+v %v", r, err)
	}
	s.Apply.Mode = "batch"
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if r, err = a.ApplyBatch(ctx, []string{j4.ID}, nil); err != nil || len(r.Sent) != 1 || !r.Sent[0].Batch || got["short"] != "asha@example.com" {
		t.Fatalf("batch mode: %+v %v", r, err)
	}

	// A candidate portal saying no.
	sug := a.PortalUpdates("acme.wd5.myworkdayjobs.com", "My Applications\nSoftware Engineer Intern  Bengaluru  Status: No longer under consideration")
	if len(sug) != 1 || sug[0].Suggested != store.StatusRejected {
		t.Fatalf("portal: %+v", sug)
	}
}

func TestWorkdayHome(t *testing.T) {
	for in, want := range map[string]string{
		"https://acme.wd5.myworkdayjobs.com/en-US/External/job/Bengaluru/SWE_R123": "https://acme.wd5.myworkdayjobs.com/en-US/External/userHome",
		"https://acme.wd1.myworkdayjobs.com/Careers/job/x":                         "https://acme.wd1.myworkdayjobs.com/Careers/userHome",
	} {
		u, _ := url.Parse(in)
		if got := workdayHome(u); got != want {
			t.Errorf("%s → %s", in, got)
		}
	}
}
