package ats

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWorkdaySlowsDownWhenRefused(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.WriteHeader(429)
	}))
	defer srv.Close()
	oldScheme, oldPace := workdayScheme, workdayPace
	workdayScheme, workdayPace = "http", &pace{least: 20 * time.Millisecond, most: 60 * time.Millisecond}
	defer func() { workdayScheme, workdayPace = oldScheme, oldPace }()

	host := strings.TrimPrefix(srv.URL, "http://")
	p := Posting{Board: host + "/Careers", URL: srv.URL + "/Careers/job/Berlin/Engineer_R1"}
	_, err := workday{}.Describe(context.Background(), NewClient(time.Second), p)
	if !errors.Is(err, ErrBusy) || errors.Is(err, ErrNotFound) {
		t.Fatalf("a refusal is not a closed job: %v", err)
	}
	if asked != 1 {
		t.Errorf("a refused request was sent %d times", asked)
	}
	if workdayPace.gap != 40*time.Millisecond {
		t.Errorf("the pause should have doubled, it is %v", workdayPace.gap)
	}
	start := time.Now()
	if workdayPace.wait(context.Background()); time.Since(start) < 30*time.Millisecond {
		t.Error("the next request did not wait")
	}
}
