package ground

import (
	"regexp"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/match"
)

var (
	aboutYou = regexp.MustCompile(`(?i)\byou(?:r|'ve|'re)?\b|\b(?:the candidate|the applicant)\b`)
	// What a text to the user may say without a quote: what to do, what may come, what is missing.
	openRe  = regexp.MustCompile(`(?i)\b(?:would|will|could|can|should|may|might|if|must|need to|you'd|you'll|to|ask|expect|not|no|never|don't|doesn't|isn't|lacks?|missing|without|nothing)\b|\?`)
	claimRe = regexp.MustCompile(`(?i)\byou(?:'ve| have)? (?:also |once |already |previously |successfully )?(?:led|built|ran|wrote|won|made|grew|cut|taught|sold|kept|set|took|brought|drove|held|had|did|were|was|have|hold|speak|know|own|run|lead|manage|[a-z]{3,}ed)\b|\byour (?:\w+ ){0,3}(?:years|experience|background|degree|expertise|team|leadership|record|certificat\w+)\b|\b(?:the candidate|the applicant) (?:has|is|led|built|[a-z]{3,}ed)\b`)
	anyNum  = regexp.MustCompile(`\d[\d,.]*`)
	noShow  = regexp.MustCompile(`(?i)\b(?:no|not|don't|doesn't|lacks?|missing|without|nothing)\b`)
)

// Advice keeps the sentences of a text to the user (interview preparation, a recruiter's view)
// that can be checked. Words in quotation marks have to stand in the CV or in the other texts; a
// sentence that credits the user with something needs a quote of the CV in it. A tool the CV shows
// may not be called missing.
func Advice(text, own, theirs string) (string, []string) {
	have := match.Shown(own)
	both := own + "\n" + theirs
	nums := " " + strings.Join(anyNum.FindAllString(both, -1), " ") + " "
	var out, left []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			out = append(out, line)
			continue
		}
		lead := bulletRe.FindString(line)
		var keep []string
		for _, s := range split(strings.TrimSpace(line[len(lead):])) {
			p := strings.NewReplacer("’", "'", "‘", "'").Replace(plain(s))
			ok, proof := true, false
			for _, m := range quoteRe.FindAllStringSubmatch(p, -1) {
				q := strings.NewReplacer("…", " ", "...", " ").Replace(m[1])
				if len(tokens(q)) < 3 {
					continue // a single word in quotation marks is a manner of speaking
				}
				switch {
				case holds(own, q):
					proof = true
				case holds(theirs, q):
				case strings.HasSuffix(strings.TrimSpace(m[1]), "?") || !aboutYou.MatchString(p) && openRe.MatchString(p): // a question to expect, words to say
				default:
					ok = false
				}
			}
			bare := quoteRe.ReplaceAllString(p, " ")
			if claimRe.MatchString(bare) && !proof && !openRe.MatchString(bare) {
				ok = false
			}
			if ok && claimRe.MatchString(bare) && !proof {
				for _, n := range anyNum.FindAllString(bare, -1) { // "you have 9 years, so expect …"
					ok = ok && strings.Contains(nums, " "+n+" ")
				}
				for t := range match.Terms(bare) {
					if !have[t] && !noShow.MatchString(bare) && !match.Shown(theirs)[t] {
						ok = false
					}
				}
			}
			if ok && noShow.MatchString(bare) && aboutYou.MatchString(bare) && regexp.MustCompile(`(?i)\bcv\b|\bshow|\bexperience\b|\bmention`).MatchString(bare) {
				if ts := match.Terms(bare); len(ts) == 1 {
					for t := range ts {
						ok = !have[t]
					}
				}
			}
			if ok {
				keep = append(keep, s)
			} else {
				left = append(left, plain(s))
			}
		}
		if len(keep) > 0 {
			out = append(out, lead+strings.Join(keep, " "))
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n")), left
}
