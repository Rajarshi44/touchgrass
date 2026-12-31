package ats

import "testing"

func TestBoardWord(t *testing.T) {
	for in, want := range map[string]string{"careers.acme.com": "acme", "www.careers.acme.com": "acme", "acme.in": "acme", "acme/06.004": "acme",
		"acme.wd5.myworkdayjobs.com/Site": "acme", "jobs.flight": "jobs", "acme": "acme", "search.jobs.acme": "jobs"} {
		if got := BoardWord(in); got != want {
			t.Errorf("BoardWord(%q) = %q, want %q", in, got, want)
		}
	}
}
