package outbound

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type fake struct{}

func (fake) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("hello")), Header: http.Header{}}, nil
}

func TestRecordsHostAndSizeNotQuery(t *testing.T) {
	var got []Entry
	SetSink(func(e Entry) { got = append(got, e) })
	defer SetSink(nil)
	c := &http.Client{Transport: Transport("jobs", fake{})}
	for _, u := range []string{"https://api.example.com/v1/jobs?app_key=SECRET", "http://127.0.0.1:9/x", "http://localhost/x"} {
		resp, err := c.Post(u, "text/plain", strings.NewReader("abc"))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	if len(got) != 1 {
		t.Fatalf("want 1 entry (local requests are not outbound), got %d", len(got))
	}
	e := got[0]
	if e.Host != "api.example.com" || e.Path != "/v1/jobs" || e.Sent != 3 || e.Received != 5 || e.Status != 200 || e.Purpose != "jobs" {
		t.Fatalf("%+v", e)
	}
	if strings.Contains(e.Path+e.Host, "SECRET") {
		t.Fatal("the query string must not be kept")
	}
}
