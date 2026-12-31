package cv

import (
	"fmt"
	"strings"
	"testing"
)

func TestHistory(t *testing.T) {
	show := func(js []Job) string {
		out := []string{}
		for _, j := range js {
			out = append(out, fmt.Sprintf("%s @ %s %d-%d %d-%d %v", j.Title, j.Company, j.FromYear, j.FromMonth, j.ToYear, j.ToMonth, j.Now))
		}
		return strings.Join(out, "; ")
	}
	for name, c := range map[string]struct{ md, want string }{
		"title, company, place": {"## Experience\n### Night Baker, Corvane Bakery, Leeds\nApr 2022 – Present\n- Bake 400 loaves\n### Kitchen Assistant, Pell & Marsh, Otley\nJan 2020 – Mar 2022\n- Washed up",
			"Night Baker @ Corvane Bakery 2022-4 0-0 true; Kitchen Assistant @ Pell & Marsh 2020-1 2022-3 false"},
		"company, then title": {"## Work Experience\n### Orrin Glass, Kilnworks (Est. Works) -- Kolkata, India (Hybrid)\n\n**Data Analyst Intern**\nMar 2025 - Jun 2025\n- x\n\n### Tannhof Pvt. Ltd. -- Pune, India (Remote)\n**Web Developer**\nMay 2023 - Jan 2025\n- y",
			"Data Analyst Intern @ Orrin Glass, Kilnworks (Est. Works) 2025-3 2025-6 false; Web Developer @ Tannhof Pvt. Ltd. 2023-5 2025-1 false"},
		"bold with a bar": {"## Employment\n**Port Agent** | Lysgard Shipping | 03/2021 – 11/2023\n- z", "Port Agent @ Lysgard Shipping 2021-3 2023-11 false"},
		"German":          {"## Berufserfahrung\n### Buchhalterin — Quarrel GmbH\n2019 – 2023\n- a", "Buchhalterin @ Quarrel GmbH 2019-0 2023-0 false"},
		"two positions at one employer": {"## Experience\n### Lysgard Shipping\n**Port Agent**\nJan 2023 – Present\n- a\n**Port Assistant**\nJan 2021 – Dec 2022\n- b",
			"Port Agent @ Lysgard Shipping 2023-1 0-0 true; Port Assistant @ Lysgard Shipping 2021-1 2022-12 false"},
		"it ends later":                    {"## Experience\n### Deck Officer, Lysgard Shipping\nJan 2020 – Mar 2099", "Deck Officer @ Lysgard Shipping 2020-1 2099-3 true"},
		"a title it does not know":         {"## Experience\n### Deckhand, Lysgard Shipping\nJan 2020 – Mar 2021\n- a\n### Port Agent, Orrin Lines\nJan 2018 – Dec 2019", "Deckhand @ Lysgard Shipping 2020-1 2021-3 false; Port Agent @ Orrin Lines 2018-1 2019-12 false"},
		"projects and studies are no jobs": {"## Projects\n### Web Developer, Swag Store\n2024\n- a\n## Education\n### Teacher Training, Leeds College\n2020 – 2021", ""},
		// one that can't be read with certainty: none at all
		"no telling which is which": {"## Experience\n### Nightfall, Corvane\nApr 2022 – Present\n- a\n### Moonlight, Sunrise\n2020 – 2021\n- b", ""},
		"a title with a comma":      {"## Experience\n### Engineer, Payments, Corvane\nApr 2022 – Present\n- a", ""},
		"no dates":                  {"## Experience\n### Night Baker, Corvane Bakery\n- a", ""},
	} {
		if got := show(History(c.md)); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
}

func TestHistoryIsNewestFirst(t *testing.T) {
	md := "## Experience\n\n### Kitchen Assistant, Pell & Marsh\nJan 2020 - Mar 2022\n- Washed up\n\n### Night Baker, Corvane Bakery\nApr 2022 - Present\n- Baked\n"
	if h := History(md); len(h) != 2 || h[0].Company != "Corvane Bakery" || !h[0].Now || h[1].ToYear != 2022 {
		t.Errorf("%+v", h)
	}
}

// Dates in words and remarks in brackets are no employers, and "to date" is no end.
func TestHistoryIsNotFooledByDates(t *testing.T) {
	for head, want := range map[string]Job{
		"### Ward Nurse, Lakeview County Hospital, Nakuru\n*March 2020 to present*":                                          {Company: "Lakeview County Hospital", Now: true},
		"**Orchid Parcel Systems** — Software Engineer — Jul 2022 to date":                                                   {Company: "Orchid Parcel Systems", Now: true},
		"### Followspot Operator, Drakens Touring Company\nMar 2019 – Nov 2020 (tour stopped early because of the pandemic)": {Company: "Drakens Touring Company", ToYear: 2020},
		"### Nurse, City Hospital (now NHS Leeds)\n2016 - 2018":                                                              {Company: "City Hospital", ToYear: 2018},
	} {
		got := History("## Experience\n" + head + "\n- Did this and that\n")
		if len(got) == 0 {
			continue // not certain, so nothing: that is allowed
		}
		if g := got[0]; g.Company != want.Company || g.Now != want.Now || g.ToYear != want.ToYear {
			t.Errorf("%q: %+v", head, g)
		}
	}
}
