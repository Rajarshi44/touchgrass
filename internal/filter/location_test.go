package filter

import "testing"

func TestLocationWholeWords(t *testing.T) {
	cases := []struct {
		loc    string
		wanted string
		want   bool
	}{
		{"Indianapolis, IN", "India", false},
		{"Indiana", "India", false},
		{"Bengaluru, Karnataka, IND", "India", true},
		{"Pune, India", "India", true},
		{"Remote (India)", "India", true},
		{"Kyiv, Ukraine", "UK", false},
		{"London, UK", "UK", true},
		{"Edinburgh, Scotland, GBR", "United Kingdom", true},
		{"Austin, TX", "United States", true},
		{"Sacramento, CA", "United States", true},
		{"Toronto, Canada", "United States", false},
		{"München", "Germany", true},
		{"Remote (Anywhere in the World)", "Remote", true},
	}
	for _, c := range cases {
		if got := LocationMatches(c.loc, false, []string{c.wanted}); got != c.want {
			t.Errorf("%q in %q = %v, want %v", c.wanted, c.loc, got, c.want)
		}
	}
}
