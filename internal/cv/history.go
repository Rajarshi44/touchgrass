package cv

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// Job is one position from the work section of a CV. A month of 0 means only the year is known.
type Job struct {
	Title, Company                       string
	FromYear, FromMonth, ToYear, ToMonth int
	Now                                  bool // a job with a known last month still to come keeps that month
	Duties                               string
}

var (
	workSection = regexp.MustCompile(`(?i)\b(experience|employment|work history|career history|professional background|positions held|berufserfahrung|werdegang|berufspraxis|exp[ée]riences? (professionnelles?)?|parcours|experiencia|trayectoria|werkervaring|loopbaan|esperienz\w*|experi[êe]ncia|do[śs]wiadczenie|erfaring|erfarenhet)\b|職務|職歴|経歴|경력|工作经(历|验)`)
	notWork     = regexp.MustCompile(`(?i)\b(volunteer\w*|projects?|education|ehrenamt\w*|b[ée]n[ée]vol\w*|voluntari\w*|projekte?|projets?|proyectos?|leadership|other)\b`)
	// words that end a job title in the languages CVs are mostly written in
	jobWord       = regexp.MustCompile(`(?i)\b(\w*(engineer|developer|programmer|manager|analyst|planner|designer|architect|consultant|assistant|intern|internship|trainee|apprentice|officer|specialist|coordinator|co-ordinator|administrator|director|lead|leader|head|nurse|teacher|tutor|lecturer|professor|researcher|scientist|technician|operator|driver|clerk|accountant|auditor|buyer|agent|advis[eo]r|associate|representative|supervisor|executive|founder|president|writer|editor|journalist|translator|chef|cook|commis|p[âa]tissi[èe]re?|cuisini[èe]re?|serveu(?:r|se)|baker|barista|waiter|waitress|cashier|cleaner|carer|caretaker|therapist|pharmacist|doctor|physician|surgeon|dentist|midwife|lawyer|solicitor|paralegal|secretary|receptionist|recruiter|marketer|strategist|producer|photographer|electrician|plumber|carpenter|welder|mechanic|machinist|fitter|foreman|hand|labou?rer|picker|packer|loader|porter|worker|helper|attendant|guard|aide|curator|archivist|farmer|gardener|butcher|tailor|sailor|captain|controller|inspector|tester|instructor|trainer|coach|librarian|economist|statistician|chemist|biologist|physicist|geologist|buchhalter|leiter|entwickler|ingenieur|berater|kaufmann|kauffrau|mitarbeiter|sachbearbeiter|praktikant|werkstudent|krankenpfleger|verk[äa]ufer|fahrer|lehrer|techniker|medewerker|adviseur|verpleegkundige|ontwikkelaar))(in|innen|s)?\b|\b(ing[ée]nieur|d[ée]veloppeu(r|se)|responsable|charg[ée]e?|stagiaire|technicien(ne)?|comptable|infirmi[èe]re?|vendeu(r|se)|ingenier[oa]|desarrollador\w*|analista|gerente|encargad[oa]|auxiliar|t[ée]cnic[oa]|enfermer[oa]|contable|becari[oa]|desenvolvedor\w*|engenheir[oa]|estagi[áa]ri[oa]|sviluppat\w+|impiegat[oa]|infermier[ea])\b|エンジニア|インターン|マネージャー|担当`)
	strongSep     = regexp.MustCompile(`\s+(?:--|—|–|\||·|@)\s+|\s+at\s+|\t+`)
	remark        = regexp.MustCompile(`(?i)\((?:(?:now|formerly|previously|ex) [^()]*|[^()\s]+(?:\s+[^()\s]+){4,})\)`)          // "(now NHS Leeds)", "(tour stopped early because of the pandemic)"
	joins         = regexp.MustCompile(`(?i)^(?:from|to|until|till|since|and|bis|von|seit|de|a|à|al|du|au|do|od|tot|van|date)$`) // what is left of "March 2020 to present"
	emptyBrackets = regexp.MustCompile(`\([\s,–—-]*\)`)
	brackets      = regexp.MustCompile(`\s*\((?:remote|hybrid|on-?site|freelance|part[- ]time|full[- ]time|contract|internship)\)\s*$`)
)

// NamesAJob says that a few words name a job, such as "Night baker".
func NamesAJob(s string) bool { return jobWord.MatchString(s) }

// History reads the jobs of a CV, newest first as they stand there. It gives nil when one of
// them can't be read with certainty: a list with a job missing or mixed up is worse than none.
func History(md string) []Job {
	type raw struct {
		head []string
		body []string
	}
	var all []raw
	in, cur, hashed := false, -1, false
	for _, line := range strings.Split(md, "\n") {
		l := strings.TrimSpace(line)
		switch {
		case l == "":
		case strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "# "):
			in, cur, hashed = workSection.MatchString(l) && !notWork.MatchString(l), -1, false
		case !in:
		case strings.HasPrefix(l, "### "):
			all, hashed = append(all, raw{head: []string{strings.TrimSpace(l[4:])}}), true
			cur = len(all) - 1
		case boldLine.MatchString(l) && !hashed, cur >= 0 && boldLine.MatchString(l) && len(all[cur].body) > 0:
			head := []string{l}
			if hashed { // a second position at the same employer
				head = []string{all[cur].head[0], l}
			}
			all = append(all, raw{head: head})
			cur = len(all) - 1
		case cur >= 0 && (bulletRe.MatchString(line) || len(all[cur].body) > 0):
			all[cur].body = append(all[cur].body, strings.TrimSpace(bulletRe.ReplaceAllString(line, "")))
		case cur >= 0:
			all[cur].head = append(all[cur].head, l)
		}
	}
	// "Title, Company, City": the last part is a place in one entry, so it is one in all of them
	placeLast := false
	split := make([][]string, len(all))
	for i, r := range all {
		for _, h := range r.head {
			h = remark.ReplaceAllString(strings.NewReplacer("**", "", "__", "", "*", "").Replace(h), " ")
			h = nowRe.ReplaceAllString(dateRe.ReplaceAllString(h, " "), " ")
			h = emptyBrackets.ReplaceAllString(h, " ")
			for _, part := range strongSep.Split(" "+h+" ", -1) {
				part = strings.Trim(part, " \t,;:–—-|·")
				if strings.IndexFunc(part, func(r rune) bool { return r > '@' }) >= 0 && !joins.MatchString(part) {
					split[i] = append(split[i], part)
				}
			}
		}
		if len(split[i]) == 1 {
			if c := strings.Split(split[i][0], ", "); len(c) == 3 && places.Of(c[2]) != "" {
				placeLast = true
			}
		}
	}
	usual := -1 // where the title stands
	for i := range all {
		if _, at, ok := nameJob(split[i], placeLast, -1); ok {
			if usual >= 0 && usual != at {
				usual = -1
				break
			}
			usual = at
		}
	}
	var out []Job
	for i, r := range all {
		j, _, ok := nameJob(split[i], placeLast, usual)
		if !ok {
			return nil
		}
		for d := range datesIn(remark.ReplaceAllString(strings.Join(r.head, "\n"), " ")) {
			if d == "present" {
				j.Now = true
				continue
			}
			y, m, _ := strings.Cut(d, "-")
			yy, _ := strconv.Atoi(y)
			mm, _ := strconv.Atoi(m)
			if mm == 0 && strings.Contains(joinKeys(datesIn(strings.Join(r.head, "\n"))), y+"-") {
				continue // the same year stands there with its month
			}
			at := yy*12 + mm
			if j.FromYear == 0 || at < j.FromYear*12+j.FromMonth {
				j.FromYear, j.FromMonth = yy, mm
			}
			if at > j.ToYear*12+j.ToMonth {
				j.ToYear, j.ToMonth = yy, mm
			}
		}
		if j.FromYear == 0 {
			return nil
		}
		if t := time.Now(); j.ToYear*12+j.ToMonth > t.Year()*12+int(t.Month()) && j.ToMonth > 0 {
			j.Now = true // it ends on a day still to come
		} else if j.Now {
			j.ToYear, j.ToMonth = 0, 0
		}
		j.Duties = strings.Join(r.body, "\n")
		out = append(out, j)
	}
	// Newest first, in whatever order the CV has them: a form's first block is the present job.
	end := func(j Job) int {
		if j.Now {
			return 1 << 30
		}
		return j.ToYear*12 + j.ToMonth
	}
	slices.SortStableFunc(out, func(a, b Job) int {
		return cmp.Or(cmp.Compare(end(b), end(a)), cmp.Compare(b.FromYear*12+b.FromMonth, a.FromYear*12+a.FromMonth))
	})
	return out
}

func joinKeys(m map[string]bool) string {
	s := " "
	for k := range m {
		s += k + " "
	}
	return s
}

// nameJob tells the title from the company. A title in words it does not know is taken from
// its place, when that is where every other entry of the CV has its title.
func nameJob(parts []string, placeLast bool, usual int) (j Job, at int, ok bool) {
	if len(parts) == 1 {
		c := strings.Split(parts[0], ", ")
		switch {
		case len(c) == 2 && places.Of(c[1]) == "":
			parts = c
		case len(c) == 3 && placeLast:
			parts = c[:2]
		default:
			return j, 0, false
		}
	}
	at = -1
	for i, p := range parts {
		if jobWord.MatchString(brackets.ReplaceAllString(p, "")) {
			if at >= 0 { // "Lead Media | Head of Sales": no telling
				return j, 0, false
			}
			at = i
		}
	}
	if at < 0 {
		at = usual
	}
	if at < 0 || at >= len(parts) {
		return j, 0, false
	}
	for i, p := range parts {
		p = brackets.ReplaceAllString(p, "")
		if i == at {
			j.Title = p
		} else if j.Company == "" {
			j.Company = p
		}
	}
	if c := strings.Split(j.Company, ", "); len(c) > 1 && places.Of(c[len(c)-1]) != "" {
		j.Company = strings.Join(c[:len(c)-1], ", ")
	}
	return j, at, j.Title != "" && j.Company != ""
}
