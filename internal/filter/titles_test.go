package filter

import (
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/config"
)

func TestTitleWordsComeFromTheRoles(t *testing.T) {
	for _, c := range []struct {
		role     string
		yes, not []string
	}{
		{"Marketing Executive", []string{"Marketing Intern", "Digital Marketing Specialist"}, []string{"Sales Executive", "Executive Assistant", "Software Engineer"}},
		{"Accounts Assistant", []string{"Accounting Intern", "Junior Accountant", "Accounts Payable Clerk"}, []string{"Account Executive", "Shop Assistant"}},
		{"Full Stack Developer", []string{"Software Engineer Intern", "SDE Intern", "ソフトウェアエンジニア", "Software Development Intern", "Backend Engineer"}, []string{"Marketing Intern", "Business Development Executive"}},
		{"Business Development Executive", []string{"Business Development Intern"}, []string{"Software Development Intern", "Chief Executive"}},
		{"Machine Learning Engineer", []string{"AI Intern", "Data Scientist"}, []string{"Retail Associate"}},
		{"Civil Engineer", []string{"Civil Engineering Intern"}, []string{"Software Developer"}},
		{"Executive Assistant", []string{"Executive Assistant to the CEO"}, []string{"Shop Assistant"}},
		{"HR Manager", []string{"HR Intern", "Human Resources Intern"}, []string{"Chrome Engineer"}},
		{"Graphic Designer", []string{"Graphic Design Intern"}, []string{"Accountant"}},
		{"Clinical Data Manager", []string{"Clinical Data Coordinator", "Data Coordinator, Clinical Operations", "Studienkoordinatorin", "Clinical Research Associate"},
			[]string{"Data Scientist (m/w/d)", "Software/Data Engineer", "Backend Engineer, Datalake", "Hoofd Monteur - Beveiligingstechniek - Datacenters", "FDE Data (m/f/d)"}},
		{"Clinical Research Associate", []string{"Clinical Study Assistant", "CRA, Clinical Research"}, []string{"Research Engineer, Agentic Systems", "Market Research Analyst"}},
		{"Construction Project Manager", []string{"Project Manager, Construction"}, []string{"IT Project Manager"}},
		{"Medical Writer", []string{"Senior Medical Writer"}, []string{"Content Marketing Manager"}},
		{"Data Analyst", []string{"Data Scientist", "Marketing Data Analyst"}, []string{"Sales Associate"}},
		{"Technical Product Manager", []string{"Product Manager, Payments"}, []string{"Project Coordinator"}},
		{"Registered Nurse", []string{"Nurse, Night Ward"}, []string{"Doctor"}},
	} {
		s := config.Search{Roles: []string{c.role}}
		for _, x := range c.yes {
			if why := Outside(s, x, "", "", false, 0); why != "" {
				t.Errorf("%s: %q left out: %s", c.role, x, why)
			}
		}
		for _, x := range c.not {
			if Outside(s, x, "", "", false, 0) == "" {
				t.Errorf("%s: %q let in by %q", c.role, x, TitleWords(s))
			}
		}
	}
	if Outside(config.Search{Roles: []string{"Nurse"}, IncludeKeywords: []string{"*"}}, "Baker", "", "", false, 0) != "" {
		t.Error("* means any title")
	}
	if got := InternTitle("Marketing Executive") + "/" + InternTitle("Software Engineer"); got != "marketing intern/software engineer intern" {
		t.Error(got)
	}
	if Outside(config.Search{Roles: []string{"Sales Engineer"}, ExcludeKeywords: []string{"sales"}}, "Sales Engineer", "", "", false, 0) != "" {
		t.Error("a chosen role is never excluded")
	}
	nurse := config.Search{Roles: []string{"Nurse"}, ExcludeKeywords: []string{"senior", "staff"}, Levels: []string{"entry", "mid"}}
	if why := Outside(nurse, "Staff Nurse, Cardiology", Level("Staff Nurse, Cardiology"), "", false, 0); why != "" {
		t.Error("a staff nurse is an ordinary nurse:", why)
	}
	if Level("Staff Software Engineer") != "staff" || Level("Chief of Staff") != "director" || Level("Member of Technical Staff") != "mid" {
		t.Error("staff levels")
	}
	if Outside(config.Search{}, "Baker", "", "", false, 0) != "" {
		t.Error("no roles means any title")
	}
}
