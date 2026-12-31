package ats

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPublicServices(t *testing.T) {
	publicGap = 0
	defer func() { publicGap = time.Second }()
	srv, got := fakeSite(t, map[string]string{
		"/api/jv-searchengine/": `{"numberRecords":2,"jvs":[{"id":"MjE2","title":"Aide-soignant &amp; co (H/F)","description":"Soins aux 62 r\u00e9sidents","creationDate":1795600253000,"locationMap":{"FR":["FRK13"]},"employer":{"name":"EHPAD Notre Dame"}},{"id":"X2","title":"Cook","creationDate":1795600253000,"locationMap":{"EL":[]},"employer":{"name":null}}]}`,
		"/api/v1/search_xml":    `<?xml version='1.0' encoding='UTF-8'?><nhsJobs><vacancyDetails><id>5</id><title>Triage Nurse</title><description>Join us...</description><employer>Oxford Health</employer><type>Permanent</type><salary>£32073.00 to £39043.00</salary><closeDate>2027-01-06</closeDate><postDate>2026-12-24T12:18:22.774502268</postDate><url>https://beta.jobs.nhs.uk/candidate/jobadvert/C9</url><locations><location>Abingdon, OX14 1AG</location></locations></vacancyDetails></nhsJobs>`,
		"/api/v1/jobs.json":     `{"data":[{"title":"Maths Teacher","datePosted":"2026-12-30","validThrough":"2027-01-20T12:00:00","description":"<p>Teach</p>","url":"https://teaching-vacancies.service.gov.uk/jobs/maths-teacher-x","jobLocation":{"address":{"addressLocality":"Uxbridge","addressRegion":"London"}},"baseSalary":{"value":{"value":"30,291 per annum"}},"hiringOrganization":{"name":"Uxbridge High School"}}],"meta":{"totalPages":1}}`,
		"/jobsearch/feed/":      `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><entry><title type="html"><![CDATA[nurse]]></title><link rel="alternate" href="https://www.jobbank.gc.ca/jobsearch/jobposting/51014595"/><updated>2026-12-30T00:00:00Z</updated><summary type="html"><![CDATA[<strong>Job number:</strong> 63<br /><strong>Location:</strong> Kenora (ON)  <br /><strong>Employer:</strong> Backline<br /><strong>Salary:</strong> $30.55 to $50.25 hourly]]></summary></entry></feed>`,
	})
	for _, n := range []string{"eures", "nhs", "teaching", "jobbank"} {
		withBase(t, n, srv.URL)
	}
	ctx, c := context.Background(), NewClient(5*time.Second)
	q := func(words string, cc ...string) Query {
		return Query{Keywords: strings.Split(words, ","), Countries: cc}
	}

	ps, err := Feeds["eures"].Search(ctx, c, q("nurse", "fr", "gr"))
	p := one(t, ps, err, 2)
	if p.Company != "EHPAD Notre Dame" || p.Location != "France" || p.Title != "Aide-soignant & co (H/F)" || p.PostedAt == nil || !strings.Contains(p.URL, "/jv-details/MjE2") || ps[1].Location != "Greece" || ps[1].Company == "" {
		t.Errorf("eures: %+v", ps)
	}
	ps, err = Feeds["nhs-jobs"].Search(ctx, c, q("nurse", "gb"))
	if p = one(t, ps, err, 1); p.Location != "Abingdon, OX14 1AG, United Kingdom" || !strings.Contains(p.Description, "Closing date: 2027-01-06") || p.PostedAt == nil {
		t.Errorf("nhs: %+v", p)
	}
	ps, err = Feeds["teaching-vacancies"].Search(ctx, c, q("maths teacher", "gb"))
	if p = one(t, ps, err, 1); p.Company != "Uxbridge High School" || p.Salary != "GBP 30,291 per annum" || !strings.Contains(p.Description, "Closing date: 2027-01-20") {
		t.Errorf("teaching: %+v", p)
	}
	ps, err = Feeds["jobbank-canada"].Search(ctx, c, q("nurse", "ca"))
	if p = one(t, ps, err, 1); p.Company != "Backline" || p.Location != "Kenora (ON), Canada" || p.Salary != "CA$30.55 to CA$50.25 hourly" || p.ExternalID != "51014595" {
		t.Errorf("job bank: %+v", p)
	}
	n := len(*got)
	for _, f := range []string{"eures", "nhs-jobs", "teaching-vacancies", "jobbank-canada"} { // nobody asks them for somewhere else
		if ps, err := Feeds[f].Search(ctx, c, q("nurse,teacher", "in", "us")); err != nil || len(ps) != 0 {
			t.Errorf("%s: %v %v", f, ps, err)
		}
	}
	if _, err := Feeds["teaching-vacancies"].Search(ctx, c, q("go developer", "gb")); err != nil || len(*got) != n {
		t.Errorf("asked although nothing fits: %v", (*got)[n:])
	}
}
