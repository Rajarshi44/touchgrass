package browser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/testdir"
)

// Needs a local Chrome-family browser; skipped without one.
func TestDriveAPage(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	got := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.ParseMultipartForm(1 << 20)
			_, fh, _ := r.FormFile("cv")
			name := ""
			if fh != nil {
				name = fh.Filename
			}
			got <- r.FormValue("name") + "|" + name
			fmt.Fprint(w, "<h1>Thanks</h1>")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<form method=post enctype=multipart/form-data><input name=name id=n><input type=file name=cv id=f><button>Send</button></form>`)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b, err := Launch(ctx, Options{Exe: exe, Profile: testdir.New(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	tab, err := b.NewTab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	if err := tab.Navigate(ctx, srv.URL); err != nil {
		t.Fatal(err)
	}
	cvFile := filepath.Join(t.TempDir(), "cv.pdf")
	os.WriteFile(cvFile, []byte("%PDF-1.4"), 0o600)
	if err := tab.SetFiles(ctx, "#f", []string{cvFile}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := tab.Eval(ctx, `document.querySelector("#n").value = "Asha"; document.querySelector("button").click(); true`, &ok); err != nil || !ok {
		t.Fatal(err)
	}
	select {
	case v := <-got:
		if v != "Asha|cv.pdf" {
			t.Fatalf("server got %q", v)
		}
	case <-ctx.Done():
		t.Fatal("form never arrived")
	}
	if png, err := tab.Screenshot(ctx); err != nil || len(png) < 100 {
		t.Fatalf("screenshot: %d bytes, %v", len(png), err)
	}
}
