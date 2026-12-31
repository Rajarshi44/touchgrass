package eligible

import (
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/lang"
)

// MarksRules names the version of what Marks reads. Raise it when that changes, so that the
// postings already stored are read again.
const MarksRules = "2"

// Marks says in single words what a posting states about itself, whoever reads it. They are
// stored with the job, so a list of thousands can show them without reading every text again:
// closed, unpaid, office (hybrid or in person), asks-money, chat-interview, no-visa, sponsors-visa, until:DATE, in:German
// (written in it) and needs:German (asks for it).
func Marks(title, text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	var out []string
	all := title + "\n" + text
	if filter.Closed(all) != "" {
		out = append(out, "closed")
	}
	if d := filter.Deadline(all); d != nil {
		out = append(out, "until:"+d.Format("2006-01-02"))
	}
	if q := Unpaid(all); q != "" && !partRe.MatchString(q) {
		out = append(out, "unpaid")
	}
	if AsksForMoney(all) != "" {
		out = append(out, "asks-money")
	}
	if unless(all, chatRe, notChat) != "" {
		out = append(out, "chat-interview")
	}
	if filter.OfficeToo(title, text) {
		out = append(out, "office")
	}
	switch says, _ := Sponsors(all); says {
	case "no":
		out = append(out, "no-visa")
	case "yes":
		out = append(out, "sponsors-visa")
	}
	written := lang.Of(text)
	if written != "" && written != "English" {
		out = append(out, "in:"+written)
	}
	for _, f := range languageGaps(all, "-") { // "-" is a CV that shows no language
		for i, l := range lang.Names {
			if l != written && l != "English" && lang.Res[i].MatchString(f.Why) {
				out = append(out, "needs:"+l)
			}
		}
	}
	return strings.Join(out, " ")
}

// Speaks reports whether a CV shows a language: it names it or is written in it.
func Speaks(cv, language string) bool { return speaks(cv, language) }
