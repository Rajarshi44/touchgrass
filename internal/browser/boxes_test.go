package browser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/testdir"
)

// While a message box is open a page stands still. touchgrass must close it, keep what it
// said, and never agree to something that is the user's to decide.
func TestMessageBoxes(t *testing.T) {
	exe := cv.FindBrowser()
	if exe == "" {
		t.Skip("no browser installed")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<h1>Form</h1>`)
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
	for _, c := range []struct {
		js   string
		want bool
	}{
		{`alert("The file was added."), true`, true},
		{`confirm("Do you want to continue?")`, true},
		{`confirm("You have already applied. Do you want to apply again?")`, false},
		{`confirm("Delete your application?")`, false},
	} {
		var got bool
		if err := tab.Eval(ctx, c.js, &got); err != nil || got != c.want {
			t.Errorf("%s: %v %v, want %v", c.js, got, err, c.want)
		}
	}
	if !slices.Contains(tab.Said(), "The file was added.") {
		t.Errorf("not kept: %q", tab.Said())
	}
	if tab.Hush(); len(tab.Said()) != 0 {
		t.Errorf("not forgotten: %q", tab.Said())
	}
}
