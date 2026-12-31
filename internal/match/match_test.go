package match

import "slices"
import (
	"strings"
	"testing"
)

func TestTerms(t *testing.T) {
	got := Terms("We go fast and react to change. Built services in Go and Python with PostgreSQL, React/Next.js, AWS, C++ and k8s. Benefits: 401k, PTO, EEO, WFH. FBI-cleared. World-Changing work. Rest of the team uses REST.")
	for _, want := range []string{"go", "python", "postgresql", "react", "next.js", "aws", "c++", "kubernetes", "rest"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, keys(got))
		}
	}
	for _, bad := range []string{"pto", "eeo", "401k", "wfh", "fbi", "world-changing"} {
		if got[bad] {
			t.Errorf("%s is not a technology", bad)
		}
	}
	if g := Terms("Let's go build, and react quickly. The rest is easy."); len(g) != 0 {
		t.Errorf("everyday words are not technologies: %v", keys(g))
	}
}

func TestScore(t *testing.T) {
	cv := Terms("Go, Python, PostgreSQL, React, Docker, AWS")
	r := Score(cv, "You will use Go, PostgreSQL, Kafka, Databricks and AWS daily.", "Databricks")
	if r.Percent != 50 || strings.Join(r.Missing, ",") != "kafka" {
		t.Fatalf("%+v", r)
	}
	if r := Score(cv, "Join our friendly team!", ""); r.Percent != -1 {
		t.Fatalf("too little tech to judge: %+v", r)
	}
}

func TestNamesOfTwoWords(t *testing.T) {
	got := Terms("Google Cloud Platform, Amazon Web Services, GitHub Actions, Spring Boot, React Native, Power BI, Hugging Face, scikit-learn, RESTful services and large language models.")
	for _, want := range []string{"gcp", "aws", "github-actions", "spring", "react-native", "powerbi", "huggingface", "sklearn", "rest", "llm"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, keys(got))
		}
	}
	if got["react"] {
		t.Error("React Native was also read as React")
	}
}

func TestLookAlikes(t *testing.T) {
	got := Terms("Graduating between December 2027 and Spring 2028. Spring/Summer internship. Python for our R&D and R&amp;D teams. Backed by American Express. C’est la vie. " +
		"Filters, beam splitters, fiber optics, customer bootstrap, Databricks with Unity Catalog, Series C.")
	for _, bad := range []string{"spring", "r", "c", "express", "beam", "fiber", "bootstrap", "unity"} {
		if got[bad] {
			t.Errorf("%s is not a technology here", bad)
		}
	}
	if got := Terms("Java with Spring, Python and R, C and C++"); !got["spring"] || !got["r"] || !got["c"] {
		t.Errorf("real mentions lost: %v", keys(got))
	}
}

func TestImplied(t *testing.T) {
	cv := Terms("TypeScript, PostgreSQL, GitHub Actions")
	r := Score(cv, "JavaScript, SQL, CI/CD and Kafka", "")
	if r.Percent != 50 || strings.Join(r.Missing, ",") != "kafka" {
		t.Fatalf("%+v", r)
	}
	if cv["sql"] || cv["javascript"] {
		t.Error("the CV itself must only list its own words")
	}
}

func keys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// A commerce student's CV and postings, with nothing about software in them.
func TestWorkOutsideSoftware(t *testing.T) {
	cv := Skills("Ran the café's social media, made posts in Canva, answered customers.\nSkills: MS Excel, Tally, content writing, customer service, GST returns")
	post := "We look for a marketing intern: social media marketing, Canva, SEO/SEM, copywriting, Excel and Google Ads. You talk to customers."
	r := Score(cv, post, "Acme")
	if want := []string{"canva", "content writing", "microsoft excel", "social media"}; !slices.Equal(r.Have, want) {
		t.Errorf("have %v", r.Have)
	}
	if want := []string{"google ads", "sem", "seo"}; !slices.Equal(r.Missing, want) {
		t.Errorf("missing %v", r.Missing)
	}
	if acc := Score(cv, "Accounts assistant: Tally, GST filing, bank reconciliation, MS Excel", "B"); acc.Percent <= r.Percent-10 || acc.Percent < 40 {
		t.Errorf("accounts %+v", acc)
	}
	// A software posting is still judged by its technologies alone.
	dev := Score(Skills("Go, React, PostgreSQL"), "Go, React, PostgreSQL and Docker. Agile team, customer service mindset, stakeholder management.", "C")
	if len(dev.Missing) != 1 || dev.Missing[0] != "docker" {
		t.Errorf("dev %+v", dev)
	}
}

// GCP is Google Cloud in one trade and good clinical practice in another.
func TestClinicalGCP(t *testing.T) {
	cv := Skills("Clinical data coordinator. ICH-GCP E6(R2), 2024. Clinical trials in Medidata Rave.")
	job := Skills("Clinical Data Manager. You know GCP and clinical research; recruitment of patients; Python is a plus.")
	if job["gcp"] || !job["good clinical practice"] || !cv["good clinical practice"] || !cv["research"] || job["recruitment"] || !job["python"] {
		t.Errorf("cv %v job %v", cv, job)
	}
	if dev := Skills("Data engineer: GCP, BigQuery, Terraform"); !dev["gcp"] || dev["good clinical practice"] {
		t.Errorf("a data engineer: %v", dev)
	}
}
