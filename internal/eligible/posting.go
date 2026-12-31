package eligible

import (
	"github.com/Rajarshi44/touchgrass/internal/filter"
	"github.com/Rajarshi44/touchgrass/internal/lang"
	"regexp"
	"strings"
	"time"
)

// What else a posting can say that a person should know before spending an evening on it: it
// has closed, it pays nothing, it asks for money, or it is written in a language the CV does
// not show.

var (
	unpaidRe = regexp.MustCompile(`(?i)\bunpaid\b|\bvolunteer (?:position|role|basis|opportunity)\b|\b(?:on a )?voluntary basis\b|\bequity[- ]only\b|\bcommission[- ]only\b|\b(?:there is |is )?no (?:salary|pay|stipend|remuneration|monetary compensation)\b|\bwithout (?:pay|salary|remuneration)\b|\bunbezahlt\w*|\bunvergütet\w*|\bnon rémunéré\w*|\bno remunerad\w*|\bnão remunerad\w*|\bnon retribuit\w*|\bonbetaald\w*|(?:praktyk\w*|staż\w*)[^.\n]{0,25}(?:bezpłatn\w+|nieodpłatn\w+)|(?:bezpłatn\w+|nieodpłatn\w+) (?:praktyk\w*|staż\w*)|\b(?:voluntary|volunteer) (?:role|position|internship|placement|post)\b|無給`)
	notWage  = regexp.MustCompile(`(?i)\bunpaid (?:leave|time off|overtime|holiday|break|vacation|parental|sabbatical|invoice|care)|\bpaid (?:and|or|/) ?unpaid\b|\bno pay (?:gap|cut)|\b(?:assessment|assignment|test|task|challenge|exercise|training time|travel time|interview)\b[^.\n]{0,30}\bunpaid\b|\b(?:sabbaticals?|leave|away|time off|holidays?|vacation|break)\b[^.\n]{0,70}\bunpaid\b|\bunpaid (?:assessment|assignment|test|task|challenge|exercise|training time)|\b(?:documents?|information|data|disclos\w+|survey|questions?|provide|answer|self-identif\w+)\b[^.\n]{0,60}\bvoluntary basis\b|\b(?:never|not|no) unpaid\b|\bwithout pay(?:ing|ment)?\b[^.\n]{0,20}\b(?:fees?|extra)\b`)

	// Money that goes from the applicant to the employer.
	payUsRe = regexp.MustCompile(`(?i)\b(?:you|candidates?|applicants?|interns?|employees?|trainees?|students?|joinees?|selected)\b(?: \w+){0,3} (?:pay|transfer|deposit|remit)\b[^.\n]{0,60}\b(?:deposit|fees?|charges?|kit)\b|\b(?:deposit|fees?|charges?)\b[^.\n]{0,50}\b(?:payable by|paid by|collected from|borne by|due from) (?:the |you|all |each )?(?:intern|candidate|applicant|employee|trainee|student|joinee)?|\b(?:refundable|registration|onboarding|training|joining|processing|security|kit|laptop|equipment|enrolment|enrollment|verification)\b(?: \w+){0,3} (?:deposit|fees?|charges?)\b[^.\n]{0,60}\b(?:required|payable|must|to be paid|before (?:the )?(?:joining|start|first)|refundable|refunded|via|by (?:upi|bank|wire|gift))\b|\bpay\b[^.\n]{0,30}\b(?:refundable|registration|onboarding|training|joining|processing|security|placement)\b[^.\n]{0,30}\b(?:deposit|fees?|charges?)\b|\b(?:buy|purchase|send)\b[^.\n]{0,40}\bgift cards?\b`)
	freeRe  = regexp.MustCompile(`(?i)\b(?:never|not|no|don't|do not|does not|doesn't|won't|will not|without|free of|waive\w*)\b[^.\n]{0,70}\b(?:pay|fees?|charges?|deposit)\b|\bwe (?:will )?(?:pay|cover|reimburse|refund)\b|\b(?:company|employer) (?:pays|covers|reimburses)\b|\b(?:we|company|employer)\b[^.\n]{0,20}\b(?:pays?|covers?) (?:your|the|all|any)\b|\bif (?:you are|you're|anyone|someone|a person)\b[^.\n]{0,30}\b(?:asks?|asked|requests?|requested)\b|\breport (?:this|it|any)\b|\b(?:scam|fraud|impersonat)\w*`)
	chatRe  = regexp.MustCompile(`(?i)\binterviews?\b[^.\n]{0,40}\b(?:telegram|whats ?app|signal)\b(?: only)?`)
	notChat = regexp.MustCompile(`(?i)\b(?:never|not|don't|won't|no)\b|\b(?:scam|fraud|impersonat)\w*`)
	partRe  = regexp.MustCompile(`(?i)\b(?:first|initial|months? \d|weeks? \d|evaluation|probation|trial|training)\b`)
	heldRe  = regexp.MustCompile(`(?i)\b(?:salary|stipend|pay|wages?)\b[^.\n]{0,60}\b(?:withheld|held back|retained|kept back|released only|paid only (?:after|on|upon) (?:completion|completing))\b`)
)

// AsksForMoney returns the sentence in which an employer wants to be paid by the applicant.
func AsksForMoney(text string) string { return unless(text, payUsRe, freeRe) }

// HoldsBackPay returns the sentence in which pay is kept until later.
func HoldsBackPay(text string) string { return sentence(text, heldRe) }

// Unpaid returns the sentence that says the work is not paid.
func Unpaid(text string) string { return unless(text, unpaidRe, notWage) }

// unless returns the first sentence that matches re and not except.
func unless(text string, re, except *regexp.Regexp) string {
	for _, line := range strings.Split(text, "\n") {
		for from := 0; from < len(line); {
			m := re.FindStringIndex(line[from:])
			if m == nil {
				break
			}
			if s := sentenceAt(line, from+m[0], from+m[1]); !except.MatchString(s) {
				return s
			}
			from += m[1]
		}
	}
	return ""
}

func aboutPosting(j Job, now time.Time) []Finding {
	var out []Finding
	text := j.Title + "\n" + j.Description
	if q := filter.Closed(text); q != "" {
		out = append(out, Finding{"closed", true, "The posting says it no longer takes applications.", sentence(text, regexp.MustCompile(regexp.QuoteMeta(q)))})
	} else if d := j.lastDay(text); d != nil && d.Add(36*time.Hour).Before(now) { // the day has ended everywhere on earth
		out = append(out, Finding{"closed", true, "The last day to apply was " + d.Format("2 January 2006") + ".", ""})
	}
	if q := AsksForMoney(text); q != "" {
		out = append(out, Finding{"fraud", false, "The posting asks you to pay something. Real employers don't: be very careful.", q})
	}
	if q := unless(text, chatRe, notChat); q != "" {
		out = append(out, Finding{"fraud", false, "The interview is held over a chat app, which is common in job fraud. Check that the company is real.", q})
	}
	if q := Unpaid(text); q != "" {
		why := "The posting says this work is not paid."
		if partRe.MatchString(q) {
			why = "The posting says part of this work is not paid."
		}
		out = append(out, Finding{"unpaid", false, why, q})
	}
	if l := lang.Of(j.Description); l != "" && l != "English" && strings.TrimSpace(j.CV) != "" && !speaks(j.CV, l) {
		out = append(out, Finding{"language", false, "The posting is written in " + l + " and your CV does not mention it, so the work is probably in " + l + " too.", ""})
	}
	return out
}

// lastDay is the date the page itself gives in its data, else the one in the text: a typing
// error in the text must not close a job that is open.
func (j Job) lastDay(text string) *time.Time {
	if t, err := time.Parse("2006-01-02", j.Until); err == nil {
		return &t
	}
	return filter.Deadline(text)
}

func speaks(cv, language string) bool {
	if lang.Of(cv) == language {
		return true
	}
	for i, l := range lang.Names {
		if l == language {
			return lang.Res[i].MatchString(cv)
		}
	}
	return false
}
