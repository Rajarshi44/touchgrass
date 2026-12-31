package liveness

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
)

func TestClosedOnlyWhenTheReaderSeesIt(t *testing.T) {
	pages := map[string]string{
		"/open":   `<body><script>const messages = {gone: "This job is no longer available"}</script><h1>Engineer</h1><p>Apply now</p></body>`,
		"/closed": `<body><h1>Engineer</h1><p>This job is no longer available.</p></body>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p, ok := pages[r.URL.Path]; ok {
			w.Write([]byte(p))
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()
	c := ats.NewClient(2 * time.Second)
	for path, open := range map[string]bool{"/open": true, "/closed": false, "/gone": false} {
		if r := Check(context.Background(), c, srv.URL+path); r.Open != open {
			t.Errorf("%s: open %v (%s)", path, r.Open, r.Reason)
		}
	}
}
