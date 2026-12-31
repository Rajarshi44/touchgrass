package reach

import (
	"context"
	"strings"
	"testing"
	"time"
)

func profile(name, slug, about, jobs string) hit {
	return hit{URL: "https://linkedin.com/in/" + slug, Title: name, Text: "\n# " + name + "\n\nOslo, Norway (NO)\n\n## About\n\n" + about + "\n\nTotal Experience: 9 years\n\n## Experience\n\n" + jobs}
}

const lund = "[Hotel Lund](https://www.linkedin.com/company/hotel-lund)"

func TestTimeAtTheCompany(t *testing.T) {
	for name, x := range map[string]struct{ jobs, since string }{
		"one job":            {"### Cook - " + lund + " (Current)\n\nFeb 2023 - Present (3 years) in Oslo", "2023-02"},
		"promoted":           {"### " + lund + "\n\n#### Head Cook (Current)\n\nJan 2026 - Present\n\n#### Cook\n\nJul 2024 - Dec 2025 (1 year)\n\n#### Junior Cook\n\nOct 2022 - Jun 2024\n\n#### Kitchen Intern\n\nJan 2022 - Apr 2022", "2022-10"},
		"came back":          {"### Cook - " + lund + " (Current)\n\nMar 2025 - Present\n\n### Cook - " + lund + "\n\nJan 2015 - Jan 2018", "2025-03"},
		"another in between": {"### Cook - " + lund + " (Current)\n\nMar 2025 - Present\n\n### Cook - [Other](https://www.linkedin.com/company/other)\n\nJan 2015 - Mar 2025", "2025-03"},
		"not said":           {"### Cook - " + lund + " (Current)\n\nMakes soup", ""},
	} {
		w, ok := readWorker(profile("Eva Holm", "evaholm", "Cook.", x.jobs), "Hotel Lund", "", sameName)
		if !ok || w.Since != x.since {
			t.Errorf("%s: ok=%v since %q, want %q", name, ok, w.Since, x.since)
		}
	}
	if (Person{Since: "2023-02"}).monthsAt(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) != 46 {
		t.Error("months")
	}
}

func TestWhoComesFirst(t *testing.T) {
	ago := func(months int) string { return time.Now().AddDate(0, -months, -time.Now().Day()+1).Format("2006-01") }
	people := []Person{
		{Name: "Old Hand", Role: "Software Engineer", Since: ago(130), Near: 2, Site: "https://x.example", Email: "o@x.example"},
		{Name: "Four Years", Role: "Software Engineer", Since: ago(50)},
		{Name: "Four Years Elsewhere", Role: "Accountant", Since: ago(50)},
		{Name: "The Recruiter", Role: "Talent Acquisition Partner"},
		{Name: "Offers It", Role: "Accountant", Offer: &Offer{Refers: true}},
		{Name: "A Friend", Role: "Cook", Known: true},
	}
	for i := range people {
		people[i].ID = personID(people[i].Name)
	}
	for _, referral := range []bool{false, true} {
		var got []string
		for _, x := range Order(people, "Backend Engineer", referral) {
			got = append(got, x.Name)
		}
		s := strings.Join(got, ", ")
		if !strings.HasPrefix(s, "A Friend, Offers It, ") || strings.Index(s, "Old Hand") < strings.Index(s, "Four Years") || strings.Index(s, "Old Hand") < strings.Index(s, "The Recruiter") || got[5] != "Four Years Elsewhere" {
			t.Errorf("referral=%v: %s", referral, s)
		}
	}
}

func TestWhatAProfileSaysAboutWriting(t *testing.T) {
	read := func(about string) Person {
		x := Person{Name: "Eva Holm", LinkedIn: "https://www.linkedin.com/in/evaholm"}
		x.readProfile("\n## About\n\n"+about+"\n\nTotal Experience: 2 years\n\nhttps://evaholm.github.io/soup/?a=1 https://shop.example/eva", "hotellund.example")
		return x
	}
	if x := read("I cook. Write to eva@holm.example any time"); x.Email != "eva@holm.example" || !strings.Contains(x.EmailFrom, "linkedin.com/in/evaholm") {
		t.Errorf("%+v", x)
	}
	x := read("I cook. Contact: eva.h[at]holm.example")
	if x.Email != "" || !strings.Contains(x.Contact, "eva.h[at]holm.example") {
		t.Errorf("a hidden address is shown as it stands: %+v", x)
	}
	if x.Site != "https://evaholm.github.io/" {
		t.Errorf("site %q", x.Site)
	}
	if x := read("I cook."); x.Contact != "" || x.Email != "" {
		t.Errorf("%+v", x)
	}
}

func TestOwnSiteIsNotSomebodyElses(t *testing.T) {
	eva := Person{Name: "Eva Holm", LinkedIn: "https://www.linkedin.com/in/evaholm"}
	for _, x := range []struct {
		name string
		hit
		site, github string
	}{
		{"GitHub with the employer", hit{URL: "https://github.com/eh", Title: "Eva Holm", Text: "- Login: eh\n- Company: @hotel-lund\n- Blog: holm.example"}, "https://holm.example", "https://github.com/eh"},
		{"the same account name", hit{URL: "https://github.com/EvaHolm", Title: "soup", Text: "- Login: EvaHolm\n- EvaHolm/evaholm.github.io - site"}, "https://evaholm.github.io/", "https://github.com/EvaHolm"},
		{"a namesake elsewhere", hit{URL: "https://github.com/eva2", Title: "Eva Holm", Text: "- Login: eva2\n- Company: Otherco\n- Blog: https://eva2.example"}, "", ""},
		{"own domain", hit{URL: "https://www.eva-holm.example/about", Title: "Eva Holm", Text: "I cook at Hotel Lund"}, "https://www.eva-holm.example/", ""},
		{"own domain, another person", hit{URL: "https://eva-holm.example/", Title: "Eva Holm, lawyer", Text: "Law"}, "", ""},
		{"a broker", hit{URL: "https://rocketreach.co/eva", Title: "Eva Holm", Text: "Hotel Lund eva@gmail.example"}, "", ""},
		{"an article", hit{URL: "https://paper.example/2026/eva-holm", Title: "Eva Holm of Hotel Lund", Text: "Hotel Lund"}, "", ""},
	} {
		p := eva
		(&Fetcher{}).readOwn(&p, x.hit, "Hotel Lund", "hotellund.example", nil)
		if p.Site != x.site || p.GitHub != x.github || p.Email != "" {
			t.Errorf("%s: %+v", x.name, p)
		}
	}
}

func TestPostsByPeopleWhoWorkThere(t *testing.T) {
	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	post := func(slug, who, body, date string) hit {
		return hit{URL: "https://www.linkedin.com/posts/" + slug + "_hiring-activity-1", Title: strings.Split(body, "\n")[0] + " | x", Date: date, Text: "# x\n\n" + who + "\n\n---\n\n" + body}
	}
	for _, x := range []struct {
		name string
		hit
		ok, refers  bool
		role, email string
	}{
		{"offers a referral", post("eva-1", "**Eva Holm**: Head Cook at Hotel Lund for 3 years with 9 years of experience.", "Hotel Lund is hiring. Let me know if you want an referral", "2026-06-01"), true, true, "Head Cook", ""},
		{"in bold letters", post("eva-1", "**Eva Holm**: MBA | Head Cook @ Hotel Lund | soup", "Hotel Lund grows. I’d love to help you with a 𝐫𝐞𝐟𝐞𝐫𝐫𝐚𝐥", "2026-06-01"), true, true, "Head Cook", ""},
		{"gives their address", post("eva-1", "**Eva Holm**: HR person of the year.", "Hotel Lund: share your CV at eva.h2@hotellund.example", "2026-10-01"), true, false, "", "eva.h2@hotellund.example"},
		{"left the company", post("eva-1", "**Eva Holm**: Lead @Otherco || Ex-Hotel Lund.", "Hotel Lund is hiring, DM me for a referral", "2026-06-01"), false, false, "", ""},
		{"worked there before", post("eva-1", "**Eva Holm**: Cook at Otherco. Previous roles include Cook at Hotel Lund.", "Hotel Lund is hiring, DM me for a referral", "2026-06-01"), false, false, "", ""},
		{"too old", post("eva-1", "**Eva Holm**: Cook at Hotel Lund.", "Hotel Lund is hiring, DM me for a referral", "2023-06-01"), false, false, "", ""},
		{"closed", post("eva-1", "**Eva Holm**: Cook at Hotel Lund.", "Note: now closed. Hotel Lund is hiring, DM me for a referral", "2026-06-01"), false, false, "", ""},
		{"the company itself", post("hotel-lund", "**Hotel Lund**.", "We're hiring at Hotel Lund", "2026-06-01"), false, false, "", ""},
	} {
		p, _, ok := readPost(x.hit, "Hotel Lund", "hotellund.example", now)
		if ok != x.ok || ok && (p.Offer.Refers != x.refers || p.Role != x.role || p.Email != x.email || p.LinkedIn != "https://www.linkedin.com/in/eva-1") {
			t.Errorf("%s: ok=%v %+v %+v", x.name, ok, p, p.Offer)
		}
	}
}

func TestContactOnAPageOfItsOwn(t *testing.T) {
	x := Person{Name: "Eva Holm", Site: "https://holm.example/"}
	w := web{"holm.example/": `<title>Eva</title><a href="/contact">Contact</a>`, "holm.example/contact": `<p>Write to soup@mail.example</p>`}
	if fetcher(w).openSite(context.Background(), &x); x.Email != "soup@mail.example" || x.EmailFrom != "https://holm.example/contact" {
		t.Errorf("%+v", x)
	}
	x = Person{Name: "Eva Holm", Site: "https://holm.example/"}
	w["holm.example/contact"] = `<form>Message</form>`
	if fetcher(w).openSite(context.Background(), &x); x.Email != "" || x.Form != "https://holm.example/contact" {
		t.Errorf("%+v", x)
	}
}
