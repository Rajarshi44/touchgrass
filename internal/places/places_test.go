package places

import (
	"slices"
	"strings"
	"testing"
)

func TestTable(t *testing.T) {
	if len(countries) < 170 {
		t.Fatalf("only %d countries", len(countries))
	}
	names, cities := map[string]string{}, map[string]string{}
	for _, c := range countries {
		if len(c.code) != 2 || c.name == "" {
			t.Errorf("bad row %+v", c)
		}
		for _, n := range c.names {
			if o := names[n]; o != "" {
				t.Errorf("%q names both %s and %s", n, o, c.code)
			}
			names[n] = c.code
		}
		for _, n := range c.cities {
			if o := cities[n]; o != "" {
				t.Errorf("%q is a city of both %s and %s", n, o, c.code)
			}
			cities[n] = c.code
		}
	}
	for r, codes := range regions {
		for _, c := range strings.Fields(codes) {
			if byCode[c] == nil {
				t.Errorf("region %s has unknown code %s", r, c)
			}
		}
	}
}

func TestCodes(t *testing.T) {
	for in, want := range map[string]string{
		"Lagos, Nigeria": "ng", "Berlin": "de", "London, Ontario, Canada": "ca", "Remote": "", "US": "us", "uk": "gb",
		"São Paulo": "br", "Atlanta, Georgia": "us", "Tbilisi, Georgia": "ge", "Georgia": "ge", "Karachi": "pk", "Nowhere": "",
	} {
		if got := strings.Join(Codes(in), ","); got != want {
			t.Errorf("Codes(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Codes("Sweden", "Kenya", "Stockholm"); !slices.Equal(got, []string{"se", "ke"}) {
		t.Errorf("order or repeats: %v", got)
	}
	if got := Codes("Europe"); len(got) < 30 || got[0] != "de" {
		t.Errorf("Europe: %v", got)
	}
}

func TestIn(t *testing.T) {
	for in, want := range map[string]string{
		"Are you authorized to work in the US?":                      "united states",
		"Do you need a visa to work in the U.S.?":                    "united states",
		"Can you legally work in the U.S.":                           "united states",
		"Tell us why you want to join us":                            "",
		"Why do you want to work with us in Germany?":                "germany",
		"Are you legally authorized to work in Nigeria?":             "nigeria",
		"Right to work in South Sudan":                               "south sudan",
		"Do you have the right to work in the UK.":                   "united kingdom",
		"Belfast, Northern Ireland":                                  "united kingdom",
		"Atlanta, Georgia":                                           "united states",
		"Albuquerque, New Mexico":                                    "united states",
		"Are you authorised to work in Canada or the United States?": "canada",
		"Work permit for the EU":                                     "european union",
		"Bengaluru":                                                  "",
		"Romania":                                                    "romania",
	} {
		if got := In(in); got != want {
			t.Errorf("In(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCovers(t *testing.T) {
	for _, x := range []struct {
		permit, country string
		want            bool
	}{
		{"Nigeria", "nigeria", true}, {"Lagos, Nigeria", "nigeria", true}, {"Berlin", "germany", true}, {"EU", "germany", true},
		{"European Union", "united kingdom", false}, {"Germany", "france", false}, {"Germany", "european union", false},
		{"", "germany", false}, {"Germany", "", false},
	} {
		if got := Covers(x.permit, x.country); got != x.want {
			t.Errorf("Covers(%q, %q) = %v", x.permit, x.country, got)
		}
	}
}

// Locations as postings write them.
func TestOf(t *testing.T) {
	for in, want := range map[string]string{
		"NYC": "united states", "New York City Office": "united states", "Hybrid - San Francisco": "united states", "US-CA-Menlo Park": "united states",
		"McLean, Virginia": "united states", "Arizona": "united states", "Paris, Texas": "united states", "Austin, TX": "united states",
		"Macedonia, OH": "united states", "Berlin, DE": "germany", "Pune, IN": "india", "Florianópolis, SC, Brazil": "brazil",
		"London, Ontario": "canada", "Toronto, ON": "canada", "UK-London": "united kingdom", "DE-Berlin-Trion Building": "germany",
		"Greater Madrid Metropolitan Area": "spain", "ONSITE (hybrid) in Amsterdam": "netherlands", "Pune Office": "india", "Casablanca Metropolitan Area": "morocco",
		"Georgia": "georgia", "Remote": "", "Remote (Europe)": "", "Worldwide": "", "Hybrid": "",
	} {
		if got := Of(in); got != want {
			t.Errorf("Of(%q) = %q, want %q", in, got, want)
		}
	}
	if got := All("London, UK · Paris, France; Leeds, UK"); !slices.Equal(got, []string{"united kingdom", "france"}) {
		t.Errorf("All: %v", got)
	}
}
