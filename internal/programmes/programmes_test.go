package programmes

import (
	"strings"
	"testing"
	"time"
)

func TestShippedListIsValid(t *testing.T) {
	ps, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, p := range ps {
		if err := p.Validate(); err != nil {
			t.Error(err)
		}
		if other := seen[p.Key()]; other != "" {
			t.Errorf("%s and %s have the same page", other, p.Name)
		}
		seen[p.Key()] = p.Name
	}
	if len(ps) < 50 {
		t.Errorf("only %d programmes", len(ps))
	}
}

func TestStateFollowsTheDates(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name string
		p    Programme
		want string
	}{
		{"deadline passed", Programme{Closes: "2026-12-21", Status: "open", Checked: "2026-12-01"}, Closed},
		{"last day still counts", Programme{Closes: "2026-12-22", Status: "open", Checked: "2026-12-01"}, Open},
		{"opens later", Programme{Opens: "2027-01-07", Closes: "2027-01-31", Status: "upcoming", Checked: "2026-12-22"}, Upcoming},
		{"has opened since it was checked", Programme{Opens: "2026-12-20", Closes: "2027-01-31", Status: "upcoming", Checked: "2026-12-01"}, Open},
		{"rolling", Programme{Status: "rolling", Checked: "2026-12-01"}, Open},
		{"rolling, but read too long ago", Programme{Status: "rolling", Checked: "2026-06-01"}, Unknown},
		{"closed says the page", Programme{Status: "closed", Checked: "2026-12-01"}, Closed},
		{"a next deadline alone does not mean open", Programme{Closes: "2027-11-28", Status: "closed", Checked: "2026-12-01"}, Closed},
	} {
		if got := c.p.State(now); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestNoticeSeesWhatMatters(t *testing.T) {
	old := Notice(`<h1>Summer programme</h1><p>Applications for 2026 are closed.</p><p>Visitors today: 41</p><script>var a="apply now 2027"</script>`)
	same := Notice(`<h1>Summer programme</h1><p>Applications for 2026  are closed.</p><p>Visitors today: 97</p>`)
	if c := Changed(old, same); c != "" {
		t.Errorf("a visitor counter is not news: %q", c)
	}
	now := Notice(`<h1>Summer programme</h1><p>Applications for 2027 open on 7 January.</p>`)
	if c := Changed(old, now); !strings.Contains(c, "2027 open") {
		t.Errorf("missed the change, got %q", c)
	}
}
