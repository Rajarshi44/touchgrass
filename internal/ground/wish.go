package ground

import (
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The sentences of a letter that are neither the user's own line nor a greeting. Two attacks got
// through rules that allowed a harmless beginning and then "harmless words": whatever may follow
// freely can be used to claim something. So a sentence has to match one of these patterns from its
// first word to its last. Three gaps in them are filled from outside, and each is checked:
//
//	a topic      "your …" with words that stand together, in that order, right after "our" in the posting
//	an address   the user's own e-mail or phone number
//	the posting  "you are looking for …" with an unbroken piece of the posting that no "not" belongs to
type wisher struct {
	x       Around
	company string // a pattern for its name
	job     string
	about   string
	whole   []*regexp.Regexp // S, complete
	open    []*regexp.Regexp // S with one gap at the end: topic, start, address
	asks    []*regexp.Regexp // the same for questions
	askOpen *regexp.Regexp   // a question about the employer, ending in a piece of the posting
	theirs  []line           // the posting, sentence by sentence
	frame   *regexp.Regexp
	literal map[string]string // the employer's sentences as a letter may print them, by their key
	quotes  []string          // what stands in quotation marks in the sentence at hand
	print   string            // the literal sentence the last call of employer found
}

// line is one sentence of the posting.
type line struct {
	ts   []string
	asks bool   // it says what they look for; "nice to have", what they offer and all the rest does not
	say  string // how a letter quotes it; "" when it is not worth or not fit for quoting
}

// Wishes are sentences the patterns let through, for the AI that writes: <role> and <company> stand
// for the names of the job.
var Wishes = []string{
	"I am applying for the <role> role at <company>.",
	"This is my application for the <role> role.",
	"I am writing about the <role> role at <company>.",
	"I am interested in the <role> role.",
	"I am interested in working at <company>.",
	"I would like to join your team.",
	"I would like to talk about the role and how I can help your team.",
	"I would be glad to learn more about your work.",
	"I would welcome the chance to discuss my application.",
	"I am happy to answer any questions.",
	"I look forward to hearing from you.",
	"I look forward to discussing the role with you.",
	"My CV is attached.",
	"I have attached my CV for your review.",
	"If you have any questions, please let me know.",
	"Please feel free to contact me at any time.",
	"Could we talk for fifteen minutes next week?",
	"Would you be open to a short call about the role?",
	"Would you be comfortable referring me?",
	"Could you tell me who I should ask?",
	"No problem if not.",
	"Please let me know if you need anything else from me.",
	"Thank you for your time and consideration.",
	"Thank you for reading my application.",
}

const never = `\x00`

const (
	adv     = `(?: (?:also|really|very much|just|simply|gladly))?`
	paper   = `(?:cv|résumé|resume|application|cover letter|letter)`
	when    = `(?:,? (?:(?:some ?time )?(?:this|next) week|next month|in the (?:coming|next few) (?:days|weeks)|soon|at (?:a|any) time that (?:suits|works for) you|when(?:ever)? it suits you|when(?:ever)? you have time|at your convenience|(?:at )?any time|in (?:more |further )?detail|in person(?: or by (?:phone|video))?|by phone|by email|by video|in a conversation|in an interview|briefly|for (?:ten|fifteen|twenty|thirty|a few|10|15|20|30) minutes)){0,3}`
	roleW   = `(?:role|job|position|post|opening|vacancy|internship|opportunity|posting|programme|program|apprenticeship|traineeship|scheme|place)`
	teamW   = `(?:team|company|organi[sz]ation|work|office|school|clinic|hospital|studio|shop|product|products|project|projects|colleagues|unit|ward|department|branch|practice|lab|laboratory|group|site|kitchen|yard|farm|home|theatre|theater|foundation|restaurant|bakery|garage|warehouse|factory|plant|store|museum|library|agency|hotel|vineyard|estate|centre|center|gallery|surgery|nursery|college|university|firm|business|department|crew)`
	aCall   = `an? (?:short |quick |brief )?(?:call|chat|conversation|talk|meeting|word|visit)`
	reading = `(?:this|it|this (?:letter|email|note|message|application)|my (?:application|letter|cv|résumé|resume|email|note|message))`
	ifYou   = `(?:if|when|should) you (?:have (?:any )?(?:further |more |other )?questions(?: about (?:my application|my cv|me))?|need (?:anything|anything else|more|more details|more information|any(?:thing)? (?:more|further|else)|further (?:details|information))(?: from me)?|(?:would like|want|wish) to (?:talk|speak|meet|know more)|are (?:interested|open to (?:it|this|that|` + aCall + `))|have (?:time|a moment|a few minutes))`
	know    = `(?:(?:if|whether|when|what|which|how) (?:you (?:need|want|have|would like|think)(?: (?:anything(?: else)?|any (?:further |more |other )?(?:questions|details|information|documents)|more(?: details| information)?|to (?:talk|speak|meet|know more)))?(?: from me)?|(?:that|this|it|a call|a chat|there) (?:is|would be|works|suits you|would suit you|would work(?: for you)?)(?: (?:a good time|a better time|possible|of interest|okay|ok|someone else(?: (?:i should|to) (?:ask|write to|talk to|speak to))?|anything else(?: you need)?|any news))?|(?:we|i) (?:can|could|may) (?:talk|speak|meet|help|call you)|(?:day|time) (?:suits|works for|would suit) you|the next steps are)|what (?:day|time|day and time) (?:suits|works for|would suit) you|the next steps)`
)

func newWisher(x Around) *wisher {
	w := &wisher{x: x, company: never, literal: map[string]string{}}
	if ts := tokens(x.Company); len(ts) > 0 {
		for i := range ts {
			ts[i] = regexp.QuoteMeta(ts[i])
		}
		w.company = strings.Join(ts, `[\s,.&-]+`)
	}
	place := never
	if parts := pattern(regexp.MustCompile(`[,;/|()]`).Split(x.Place, -1)); len(parts) > 0 { // "New York, Leeds" is no "New Leeds"
		one := `(?:` + strings.Join(parts, "|") + `)`
		place = one + `(?:[\s,()/]+` + one + `){0,4}\)?`
	}
	to := never
	if ts := tokens(x.To); len(ts) > 0 {
		for i := range ts {
			ts[i] = regexp.QuoteMeta(ts[i])
		}
		to = `(?:` + strings.Join(ts, "|") + `)`
	}
	you := `(?:you|you and your team|your team|the team|the hiring team|the hiring manager|your colleagues|someone (?:in|on|from) (?:your|the) team|the team at ` + w.company + `|` + w.company + `|` + to + `)`
	us := `(?:you|your team|the team|your company|the team at ` + w.company + `|` + w.company + `)`
	job := `(?:(?:the|this|your|that|an?) )?(?:open )?` + roleW + `(?: (?:at|with) (?:` + w.company + `|your (?:company|team|organi[sz]ation)))?(?: (?:on|in) (?:your|the) team)?(?: (?:in|at) ` + place + `)?(?: at ` + w.company + `)?(?: (?:at|in|on) your (?:` + place + ` )?` + teamW + `)?(?: in ` + place + `)?`
	thing := `(?:` + job + `|(?:your|the) ` + teamW + `(?: at ` + w.company + `)?|` + w.company + `(?:'s (?:work|team|products?))?|working (?:with|for|at) ` + us + `|joining ` + us + `|my application|my cv|the next steps|how i (?:can|could|might) (?:help|contribute)(?: (?:you|(?:to )?your team))?|how (?:you|your team|the team|` + w.company + `) works?|what (?:you|your team) needs?)`
	about := thing + `(?: and ` + thing + `)?`
	talk := `(?:talk|speak|chat|meet|connect|have ` + aCall + `)(?: (?:to|with) ` + you + `)?|meet ` + you + `(?: and (?:your|the) team)?`
	discuss := `(?:talk|speak|chat|hear more|learn more|hear|learn|know more|have ` + aCall + `)(?: (?:to|with) ` + you + `)? about `
	answer := `answer (?:any |your |any of your )?(?:further |other |more )?questions(?: (?:you (?:may |might )?have))?(?: about (?:my application|my cv))?`
	gentle := `(?:` + talk + `|` + discuss + about + `|discuss ` + about + `(?: with ` + you + `)?|explain my application(?: in person)?|` + answer + `|hear from ` + you + `|(?:learn|hear|know) more|come (?:by|in)(?: for ` + aCall + `)?|visit (?:` + you + `|(?:your|the) ` + teamW + `)|come to (?:` + place + `|your ` + teamW + `|you) for (?:an interview|a trial day|a visit|` + aCall + `)|send (?:you )?(?:my cv|more details|further details)|tell you (?:more|more about my application|about how i can help))` + when
	gentle += `(?: and ` + gentle + `)?`
	join := `(?:(?:join|work (?:with|for|at)|be (?:a )?part of|become (?:a )?part of) ` + us + `|(?:apply|be considered) for ` + job + `|help(?: ` + us + `)?|learn from ` + us + `)`
	would := `i(?:'d| would| should)` + adv
	wish := `(?:` + would + ` (?:like|love) to|` + would + ` be (?:very )?(?:glad|happy|pleased|delighted|keen|excited|grateful) to|i` + adv + ` (?:hope|want|wish) to|(?:` + would + ` (?:welcome|appreciate|love)|i look forward to) (?:the|a|any) (?:chance|opportunity) to)`
	contact := `(?:contact|call|email|write to|reach|ask|reply to|message)`
	thanks := `(?:thank you|thanks|many thanks)(?: (?:very|so) much)?(?: in advance)?`
	forWhat := `(?:your (?:time|consideration|attention|help|time and consideration|time and attention)|reading(?: ` + reading + `)?|considering (?:` + reading + `|me(?: for ` + job + `)?)|(?:taking )?the time(?: to (?:read|consider|look at) ` + reading + `)?|looking at my (?:application|cv)|any (?:help|advice|pointers))`
	past := never
	if x.Met {
		past = `(?:(?:meeting|speaking|talking)(?: (?:with|to))?(?: me)?|(?:taking )?the time(?: to (?:meet|speak|talk)(?: (?:with|to))?(?: me)?)?|(?:the|our|your) (?:call|chat|conversation|meeting|interview|talk|time))(?: (?:today|yesterday|this week|last week|earlier|this morning|this afternoon|about ` + about + `))?`
	}
	send := `(?:for your (?:review|consideration|reference|information)|to this (?:email|letter|message|note)|below|here|with this (?:email|letter))`
	apply := `(?:i(?:'m| am| would like to| want to| wish to| should like to)?(?: hereby| also)? (?:apply|applying|be considered) (?:for|as)|i(?:'m| am) writing (?:to you )?(?:to (?:apply for|ask about|enquire about|inquire about|express my interest in)|about)|i(?:'m| am)(?: also| very| really)? interested in|i(?:'m| am) (?:very )?(?:excited|keen|happy|glad|pleased|eager) to apply for|i(?:'d| would) be (?:glad|happy|pleased) to be considered for|please (?:consider|accept) (?:me|my application|this (?:letter|email|note) as my application) for|(?:this|here) is my application for|(?:this|my) (?:letter|email|note|message) is my application for|my application is for|i(?:'d| would) like to put my name forward for)`
	for _, s := range []string{
		wish + ` (?:` + gentle + `|` + join + `)`,
		would + ` (?:welcome|appreciate|love|like|be (?:glad|happy|grateful) (?:for|of)) (?:` + aCall + `|your (?:reply|answer|advice|help|thoughts)|any (?:help|advice|pointers)|the (?:chance|opportunity))` + when,
		`i(?:'m| am)` + adv + ` (?:very )?(?:glad|happy|pleased|keen|eager) to ` + gentle,
		`i(?:'m| am)` + adv + ` (?:very )?(?:keen|eager) to ` + join,
		`i (?:can|could|will|'ll) (?:` + answer + `|send (?:you )?(?:my cv|more details|further details))` + when,
		`i(?:(?:'m| am) (?:really |very much )?looking| (?:really |very much )?look) forward to (?:hearing(?: back)? from ` + you + `|(?:talking|speaking)(?: (?:to|with) ` + you + `)?|meeting ` + you + `(?: and (?:your|the) team)?(?: in person)?|your (?:reply|answer|response|thoughts)|discussing ` + about + `(?: with ` + you + `)?|(?:learning|hearing) more(?: about ` + about + `)?|` + aCall + `(?: with ` + you + `)?)(?: soon)?`,
		`i hope (?:we (?:can|could) (?:talk|speak|meet)` + when + `|you are well|this (?:finds you well|is of interest|is useful)|to hear from you(?: soon)?)`,
		apply + ` ` + job,
		`i(?:'m| am)(?: also| very| really)? interested in ` + about,
		`i(?:'m| am) curious (?:about|to (?:hear|learn|know) (?:more )?about) ` + about,
		`i(?:'m| am) (?:writing|asking|applying)(?: to you)?`,
		`i(?:'ve| have)?(?: also)? (?:attach|attached|enclose|enclosed|included) my ` + paper + `(?: and (?:my )?` + paper + `)?(?: ` + send + `)?`,
		`my ` + paper + `(?: and (?:my )?` + paper + `)? (?:is|are) (?:attached|enclosed|below)(?: ` + send + `)?`,
		`(?:please find )?(?:attached|enclosed) (?:is |are )?my ` + paper + `(?: and (?:my )?` + paper + `)?(?: ` + send + `)?`,
		`please find my ` + paper + `(?: and (?:my )?` + paper + `)? (?:attached|enclosed|below)(?: ` + send + `)?`,
		`(?:my ` + paper + ` (?:has|gives|holds) more details?|you (?:can|will) find more details in my ` + paper + `)`,
		`i(?:'m| am) available for (?:an interview|` + aCall + `)` + when,
		`my (?:email(?: address)?|phone number|contact details|details)(?: and (?:my )?(?:email(?: address)?|phone number))? (?:is|are) (?:below|above)`,
		`(?:please |just |do )?let me know(?: ` + know + `)?`,
		`(?:please |just |do )?(?:tell|send|ask) me (?:` + know + `|anything you want to know)`,
		`(?:please )?(?:feel free to |do not hesitate to |don't hesitate to )?` + contact + ` me(?: with any (?:further )?questions)?` + when,
		`you can` + adv + ` ` + contact + ` me(?: (?:below|at the (?:number|address|email address|email) (?:below|above)))?` + when,
		`please get in touch(?: with me)?(?: with any (?:further )?questions)?` + when,
		thanks + `(?: for ` + forWhat + `(?: and (?:for )?` + forWhat + `)?)?`,
		`(?:thank you|thanks|many thanks)(?: (?:very|so) much| again){0,2} for ` + past,
		`(?:there is |it is )?no (?:(?:need to (?:reply|answer)|hurry)(?: if (?:not|this is not a good time|you would rather not))?|problem(?: at all)? if (?:not|this is not a good time|you would rather not))`,
	} {
		w.whole = append(w.whole, regexp.MustCompile(`(?i)^(?:`+s+`)$`))
	}
	for _, s := range []string{
		wish + ` (?:` + discuss + `|discuss )your (?P<topic>.+)`,
		`i(?:'m| am)` + adv + ` (?:very )?(?:glad|happy|pleased|keen|eager) to (?:` + discuss + `|discuss )your (?P<topic>.+)`,
		`i(?:'m| am)(?: also| very| really)? (?:interested in|curious about) your (?P<topic>.+)`,
		`i(?:(?:'m| am) looking| look) forward to (?:discussing|learning more about|hearing more about) your (?P<topic>.+)`,
		apply + ` ` + job + ` (?:on|in|at|with|within) your (?P<topic>.+?)(?: in ` + place + `)?`,
		wish + ` (?:hear|learn|know|find out)(?: more)? about (?P<their>.+)`,
		wish + ` (?:` + talk + `|` + gentle + `) and (?:hear|learn|know|find out)(?: more)? about (?P<their>.+)`,
		apply + ` ` + job + ` (?P<start>starting .+)`,
		`(?:please )?(?:feel free to )?(?:you can )?` + contact + ` me (?:at|on|under|via|by (?:email|phone) (?:at|on|under)) (?P<address>\S.+)`,
	} {
		w.open = append(w.open, regexp.MustCompile(`(?i)^(?:`+s+`)$`))
	}
	if x.Applied {
		for _, s := range []string{
			`i(?:'m| am| would like to| want to| wanted to)(?: just)? follow(?:ing)? up (?:on|about) my application(?: for ` + job + `)?`,
			`i (?:want|wanted|would like) to (?:ask|check) (?:if|whether) (?:there is any news|you need anything(?: else| more)?(?: from me)?|you have had time to look at it)(?: (?:about|on) my application(?: for ` + job + `)?)?`,
			`i(?:'m| am) still (?:very |really )?interested in ` + about,
		} {
			w.whole = append(w.whole, regexp.MustCompile(`(?i)^(?:`+s+`)$`))
		}
	}
	if x.Read {
		post := `(?:post|article|talk|blog|page|piece|interview|story|repository|repo|paper|video)`
		w.whole = append(w.whole, regexp.MustCompile(`(?i)^i (?:just |also |recently )?(?:read|watched|listened to|saw) your `+post+`$`))
		w.open = append(w.open, regexp.MustCompile(`(?i)^i (?:just |also |recently )?(?:read|watched|listened to|saw) your `+post+` (?:about|on) (?P<piece>.+)$`))
	}
	w.job, w.about = job, about
	paperOf := `(?: (?:posting|job posting|advert|job advert|ad|job ad|listing|page|website|careers page|team|company))`
	w.frame = regexp.MustCompile(`(?i)^(?:(?:and|but|also|so),? )?(?:you|it|your` + paperOf + `|` + w.company + `(?:'s` + paperOf + `)?|(?:the|this)(?: (?:role|job|position|post|internship)|` + paperOf + `))(?: also)? (?:(?P<need>asks? for|(?:is|are) asking for|looks? for|(?:is|are) (?:also )?looking for|needs?|wants?|requires?|calls? for|involves?|includes?)|(?P<say>mentions?(?: that)?|describes?|lists?|names?|says?(?: that)?|states?(?: that)?)) (.+)$`)
	head := "" // the line above a list: "Nice to have", "What you do not need"
	ls := unwrapped(clean(x.Theirs))
	listed, gap := false, false // the heading has its points already; an empty line came after them
	for n, l := range ls {
		if strings.TrimSpace(l) == "" {
			gap = true
			continue
		}
		if bulletRe.MatchString(l) {
			listed, gap = true, false
		} else if listed && gap && !denies(tokens(head)) { // what follows the list is no part of it
			head, listed = "", false
		}
		marked, text := bulletRe.MatchString(l), strings.TrimSpace(strings.TrimLeft(bulletRe.ReplaceAllString(l, ""), "# "))
		if text == "" {
			continue
		}
		open := !strings.ContainsAny(text[len(text)-1:], ".!?")
		if !marked {
			next := ""
			for k := n + 1; k < len(ls) && next == ""; k++ {
				next = strings.TrimSpace(ls[k])
			}
			short := len(strings.Fields(text)) <= 9 && !strings.HasSuffix(text, ".")
			title := strings.HasSuffix(text, ":") || offerRe.MatchString(text) || maybeRe.MatchString(text) || denies(tokens(text)) ||
				strings.HasPrefix(strings.TrimSpace(l), "#") || boldHead.MatchString(strings.TrimSpace(l)) || bulletRe.MatchString(next)
			switch {
			case strings.HasSuffix(text, ":") || short && title:
				head, listed, gap = text, false, false
				w.theirs = append(w.theirs, line{ts: tokens(text)}) // it can be spoken of, but not quoted
				continue
			case !short && !denies(tokens(head)) && !maybeRe.MatchString(head): // a paragraph ends the list
				head = ""
			}
		}
		if denies(tokens(head)) {
			continue
		}
		parts := split(text)
		for n, s := range parts {
			ts := tokens(s)
			if len(ts) == 0 {
				continue
			}
			asks := !offerRe.MatchString(head) && !maybeRe.MatchString(head+" "+s) && !awayRe.MatchString(s) && (marked || needRe.MatchString(s) || needRe.MatchString(head))
			whole := s
			if marked {
				whole = text
			} else {
				for _, more := range parts[n+1:] { // "We sponsor visas. This is for doctors only."
					if !leansRe.MatchString(more) && !limitRe.MatchString(more) && !takesBack.MatchString(more) && !backRe.MatchString(more) && len(tokens(more)) > 4 {
						break
					}
					whole += " " + more
				}
			}
			l := line{ts: ts, asks: asks}
			if marked || open && head != "" { // a point of a list, with or without a mark, is named with its heading
				l.say = literal(whole, strings.TrimSpace(strings.TrimRight(plain(head), ": ")), true, x)
			} else if head == "" || !maybeRe.MatchString(head) {
				l.say = literal(whole, "", false, x)
			}
			if l.say != "" {
				w.literal[key(l.say)] = l.say
				if m := underRe.FindStringSubmatch(l.say); m != nil {
					w.literal[key("You also list "+m[2])] = l.say
				}
			}
			w.theirs = append(w.theirs, l)
		}
	}
	call := aCall + `(?: with ` + you + `)?(?: about ` + about + `)?`
	who := `(?:who (?:i should|i could|i can|to) (?:ask|write to|talk to|speak to|contact)|the right person to (?:ask|write to|talk to|speak to|contact)|who (?:is hiring|leads the team|the hiring manager is|looks after ` + job + `))`
	refer := `(?:refer me(?: for ` + job + `)?|introduce me(?: to ` + you + `)?|pass (?:on )?my (?:cv|application|name)(?: on)?(?: to ` + you + `)?|look at my (?:cv|application)|point me to ` + who + `|tell me ` + who + `|tell me (?:more )?about ` + about + `|share (?:any )?(?:advice|pointers)|let me know(?: ` + know + `)?|spare (?:me )?(?:a few|five|ten|fifteen|twenty|10|15|20) minutes)`
	for _, s := range []string{
		`(?:could|can|may|might|shall) (?:we|i) (?:` + gentle + `|have ` + call + when + `|ask (?:you )?(?:a question|a few questions|two questions|something)(?: about ` + about + `)?` + when + `|send (?:you )?(?:my cv|more details|it))`,
		`(?:could|would|can|will) you (?:please |perhaps |maybe |also |be able to )?` + refer + when,
		`(?:would|are) you (?:be )?(?:open to|free for|up for|available for|interested in) (?:` + call + `|a referral|referring me(?: for ` + job + `)?)` + when,
		`would you be (?:comfortable|willing|happy|able|open) (?:to ` + refer + `|(?:with )?(?:referring|introducing) me(?: for ` + job + `| to ` + you + `)?)` + when,
		`would you (?:like|want|prefer) (?:to (?:talk|speak|meet|chat)|` + call + `|more (?:details|information)|me to send (?:you )?(?:my cv|more details))` + when,
		`would ` + call + ` (?:be possible|suit you|work(?: for you)?|be of interest)` + when,
		`(?:do|would) you have (?:time|a moment|(?:a few|five|ten|fifteen|twenty|10|15|20) minutes)(?: (?:for ` + call + `|to (?:talk|speak|chat)(?: about ` + about + `)?))?` + when,
		`(?:when|what (?:day|time|day and time)|which (?:day|time)) (?:would|could|can|might|may) (?:suit you|work for you|be (?:a )?(?:good|best)(?: time)?(?: for you)?|we (?:talk|speak|meet))` + when,
		`(?:is|are) (?:` + job + `|it|this) still (?:open|available)`,
		`is there (?:any news(?: (?:on|about) my application)?|anything (?:else )?(?:you need(?: from me)?|i (?:can|could|should) send(?: you)?)|(?:someone|anyone)(?: else)? (?:i should|i could|to) (?:ask|write to|talk to|speak to)|a (?:good|better) time to (?:talk|speak|call))`,
		`(?:who|whom) (?:should|could|can) i (?:ask|write to|talk to|speak to|contact)(?: about ` + about + `)?`,
		`who is the (?:right|best) person to (?:ask|write to|talk to|speak to|contact)(?: about ` + about + `)?`,
		`what are the next steps(?: for ` + job + `)?`,
		`how (?:does|do) ` + us + ` work`,
		`what (?:is|'s) it like to (?:work (?:at|for|with|in) ` + us + `|join ` + us + `)`,
		`what does (?:a|the) (?:normal |typical |first )?(?:day|week|month) (?:look like )?(?:in|on|at|with) ` + us + `(?: look like)?`,
		`what (?:would|do) you (?:look for|expect)(?: (?:in|from) (?:` + job + `|the first (?:week|month|months|weeks)))?`,
	} {
		w.asks = append(w.asks, regexp.MustCompile(`(?i)^(?:`+s+`)$`))
	}
	w.askOpen = regexp.MustCompile(`(?i)^(?:(?:how|what|when|where|which|why) )?(?:do|does|did|is|are|will|has|have) (?:you|your team|the team|` + w.company + `) (?:(?:use|handle|run|plan|choose|decide|organi[sz]e|test|build|measure|mean by|think about|work with|deal with|look after)(?: (?:the|your|all|these|those))?) (.+)$`)
	return w
}

var (
	leadIn  = regexp.MustCompile(`(?i)^(?:so|also|and|but|finally|of course|either way|with (?:great |much )?interest|with this (?:letter|email|note)),? `)
	ifFirst = regexp.MustCompile(`(?i)^` + ifYou + `, `)
	ifLast  = regexp.MustCompile(`(?i),? ` + ifYou + `$`)
	causeRe = regexp.MustCompile(`(?i)^(?:because|since) ([^,]*), `)
	causeIn = regexp.MustCompile(`(?i)^(i(?:'m| am) .*?) because (.*)$`)
	whyRe   = regexp.MustCompile(`(?i)^(?:that|this|which) is(?: also| just)? why (i\b.*)$`)
	thenRe  = regexp.MustCompile(`(?i),?\s+(?:and|so|but)\s+(i|i'\w+|my|please|would|will|hope|look|am|thank|thanks)\b`)
	bareVb  = regexp.MustCompile(`(?i)^(?:would|will|hope|look|am)\b`)
)

var backRe = regexp.MustCompile(`(?i)^(?:no|except|just kidding|kidding|only|or not|well|actually|unless|yet|still|instead|please (?:do not|don't))\b`)

// postMark is what stands before a point in a posting that came as plain text.
var postMark = regexp.MustCompile(`^(\s*)[▪◦‣➢➤●○■□–—·∙✓✔✅»›\x{F0B7}\x{F0A7}]\s*`)

// inset counts the lines below "Tasks:" that are points of a list which only standing further in
// marks. All of them begin alike, in small letters or capitals; in a sentence broken to fit the
// page only the first has a capital.
func inset(ls []string, i int) int {
	n, small := 0, 0
	for k := i + 1; k < len(ls) && strings.TrimSpace(ls[k]) != ""; k++ {
		t := strings.TrimSpace(ls[k])
		if indent(ls[k]) < indent(ls[i])+2 {
			break
		}
		if bulletRe.MatchString(ls[k]) || postMark.MatchString(ls[k]) || len(t) > 90 || strings.HasSuffix(t, ",") || indent(ls[k]) != indent(ls[i+1]) {
			return 0
		}
		n++
		if unicode.IsLower([]rune(t)[0]) {
			small++
		}
	}
	if n < 2 || small > 0 && small < n {
		return 0
	}
	return n
}

// unwrapped joins the lines that were only broken to fit a page: half a sentence can say the
// opposite of the whole.
func unwrapped(s string) []string {
	var out []string
	circles := strings.Count("\n"+s, "\no ") > 1
	ls := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := range ls {
		if strings.HasSuffix(strings.TrimSpace(ls[i]), ":") {
			for k := range inset(ls, i) {
				ls[i+1+k] = "- " + strings.TrimSpace(ls[i+1+k])
			}
		}
	}
	for _, l := range ls {
		l = postMark.ReplaceAllString(l, "$1- ")
		if circles && strings.HasPrefix(l, "o ") {
			l = "- " + l[2:]
		}
		t := strings.TrimSpace(l)
		if n := len(out); n > 0 && t != "" && !bulletRe.MatchString(l) {
			up, r := strings.TrimSpace(out[n-1]), []rune(plain(t) + " ")[0]
			if up != "" && !strings.ContainsAny(up[len(up)-1:], ".!?:") && (unicode.IsLower(r) || bulletRe.MatchString(out[n-1]) && l != t) {
				out[n-1] += " " + t
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// pattern makes regular expressions of names, their words in order.
func pattern(names []string) []string {
	var out []string
	for _, n := range names {
		ts := tokens(n)
		for i := range ts {
			ts[i] = regexp.QuoteMeta(ts[i])
		}
		if len(ts) > 0 {
			out = append(out, strings.Join(ts, `[\s,()/&.–-]+`))
		}
	}
	slices.SortFunc(out, func(a, b string) int { return len(b) - len(a) })
	return out
}

// titles are the ways a letter may name the job: its title, and each unbroken piece of it that
// holds the job itself. "Junior Engineer (reports to a Senior Engineer)" is no Senior Engineer.
func titles(title string) []string {
	bare, _, _ := strings.Cut(title, "(")
	ws := strings.Fields(bare)
	out := []string{title, bare}
	for i := range ws {
		if cv.NamesAJob(strings.Trim(ws[i], ",;:-–|/")) {
			for a := max(0, i-6); a <= i; a++ {
				for b := i; b < min(len(ws), i+7); b++ {
					out = append(out, strings.Join(ws[a:b+1], " "))
				}
			}
			break
		}
	}
	return pattern(out)
}

// jobName turns "the Senior Nurse role" and "apply for Senior Nurse" into "the role". Anywhere
// else the name of the job would be read as what the applicant already is.
func jobName(s, title string) string {
	names := titles(title)
	if len(names) == 0 {
		return s
	}
	run := `(?:` + strings.Join(names, "|") + `)\)?`
	s = regexp.MustCompile(`(?i)\b(?:(the|this|your|an?|our) )?`+run+`,? (role|job|position|post|opening|vacancy|internship|opportunity|posting|advert|programme|program|apprenticeship|traineeship|scheme|place)\b`).ReplaceAllStringFunc(s, func(m string) string {
		ws := strings.Fields(m)
		if a := strings.ToLower(ws[0]); a == "the" || a == "this" || a == "your" || a == "a" || a == "an" || a == "our" {
			return "the " + ws[len(ws)-1]
		}
		return ws[len(ws)-1]
	})
	return regexp.MustCompile(`(?i)\b((?:apply|applying|application|considered|interested|vacancy|opening|job|position|post|role) (?:for|to|as|in|of)(?: the| an?| your)?) `+run+`(\W|$)`).ReplaceAllString(s, "$1 role$2")
}

var (
	sameJob = regexp.MustCompile(`(?i)\b((?:role|job|position|post|opening|vacancy|internship|opportunity)) (?:for|as|of) (?:the |an? )?role\b`)
	spaces  = regexp.MustCompile(`\s+`)
)

// wish says whether a sentence is one of the patterns, alone or two of them joined.
func (w *wisher) wish(s string, depth int) bool {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(spaces.ReplaceAllString(s, " ")), ".!?,"))
	if s == "" || depth > 4 {
		return false
	}
	s = sameJob.ReplaceAllString(s, "$1")
	for _, re := range w.whole {
		if re.MatchString(s) {
			return true
		}
	}
	for _, re := range w.open {
		if m := re.FindStringSubmatch(s); m != nil && w.fills(re.SubexpNames()[1], m[1]) {
			return true
		}
	}
	if m := leadIn.FindStringIndex(s); m != nil && w.wish(s[m[1]:], depth+1) {
		return true
	}
	if m := ifFirst.FindStringIndex(s); m != nil {
		return w.wish(s[m[1]:], depth+1)
	}
	if m := ifLast.FindStringIndex(s); m != nil && w.wish(s[:m[0]], depth+1) {
		return true
	}
	if m := causeRe.FindStringSubmatchIndex(s); m != nil {
		return false // the reason would stand there unquoted
	}
	if m := causeIn.FindStringSubmatch(s); m != nil {
		return w.wish(m[1], depth+1) && w.wish(m[2], depth+1)
	}
	if m := whyRe.FindStringSubmatch(s); m != nil {
		return w.wish(m[1], depth+1)
	}
	for _, m := range thenRe.FindAllStringSubmatchIndex(s, -1) {
		rest := s[m[2]:]
		if bareVb.MatchString(rest) {
			rest = "I " + rest
		}
		if w.wish(s[:m[0]], depth+1) && w.wish(rest, depth+1) {
			return true
		}
	}
	return false
}

// fills checks what stands in the gap of a pattern.
func (w *wisher) fills(gap, s string) bool {
	switch gap {
	case "address":
		top := squeeze(w.x.Contact)
		for _, a := range regexp.MustCompile(`(?i)\s+(?:or|and)(?: on| at)?\s+`).Split(s, -1) {
			q := squeeze(strings.TrimRight(a, ".,"))
			if !strings.Contains(q, "@") && len(regexp.MustCompile(`\d`).FindAllString(q, -1)) < 6 || !strings.Contains(top, q) {
				return false
			}
		}
		return true
	case "start":
		return whenRe.MatchString(s) && w.piece(s, false)
	case "their": // to hear about something claims nothing, as long as it is theirs
		ok := !strings.ContainsAny(s, "0123456789")
		for _, p := range between.Split(s, -1) {
			ok = ok && w.piece(whoRe.ReplaceAllString(p, ""), false)
		}
		return ok
	case "piece":
		return len(tokens(s)) <= 12 && w.piece(s, false)
	}
	run := tokens(s)
	if len(run) == 0 || len(run) > 6 || small[run[len(run)-1]] || strings.ContainsAny(s, "0123456789") || slices.ContainsFunc(run, func(t string) bool { return stopHere[t] }) {
		return false
	}
	name := tokens(w.x.Company)
	for _, l := range w.theirs {
		t := l.ts
		for i := range t {
			if (t[i] == "our" || t[i] == "the" && slices.ContainsFunc(run, teamRe.MatchString)) && same(t[i+1:], run) && !denies(t) {
				return true
			}
			if len(name) > 0 && i+len(name) <= len(t) && strings.TrimSuffix(strings.Join(t[i:i+len(name)], " "), "'s") == strings.Join(name, " ") && strings.HasSuffix(t[i+len(name)-1], "'s") && same(t[i+len(name):], run) && !denies(t) {
				return true
			}
		}
	}
	return false
}

var (
	stopHere = words(`with as who whom that which having for after before since because if when while without per via through until`)
	offerRe  = regexp.MustCompile(`(?i)\b(?:offer|benefits?|perks?|we give|you get|you(?:'ll| will) (?:get|receive)|why (?:join|work|us)|about us|who we are|in return|package|equal opportunit\w*|wir bieten|nous offrons|ofrecemos)\b`)
	maybeRe  = regexp.MustCompile(`(?i)\b(?:optional\w*|nice[- ]to[- ]have\w*|bonus|a plus|pluses|preferred|preferabl\w*|desirable|desired|ideally|advantage\w*|would be (?:good|great|nice|helpful)|helpful|welcome|von vorteil|wünschenswert|un plus|deseable)\b`)
	awayRe   = regexp.MustCompile(`(?i)\b(?:regardless|irrespective|free (?:from|of)|avoid\w*|refus\w*|stop(?:s|ped|ping)?|lack\w*|against|rather|hate\w*|used to|previously|formerly|moved from|raised|founded|if you|discriminat\w*|race|gender|religion|harassment)\b`)
	needRe   = regexp.MustCompile(`(?i)\b(?:you|your|yours|candidates?|applicants?|somebody|someone|looking for|look for|needs?|requires?|required|requirements?|must|seek(?:ing)?|ideal|responsib\w*|tasks|duties|includes?|involves?|skills?|experience|knowledge|years? of|the (?:role|job|position|post))\b`)
	whenRe   = regexp.MustCompile(`(?i)^starting (?:(?:in|on|from|at|as|the|of|early|mid|late|spring|summer|autumn|fall|winter|january|february|march|april|may|june|july|august|september|october|november|december|immediately|now|soon|possible|\d{1,4}(?:st|nd|rd|th)?)(?:\s+|$))+$`)
)

var teamRe = regexp.MustCompile(`^` + teamW + `$`)

func same(have, run []string) bool {
	if len(run) > len(have) {
		return false
	}
	for i := range run {
		if run[i] != have[i] && strings.TrimSuffix(run[i], "s") != strings.TrimSuffix(have[i], "s") {
			return false
		}
	}
	return true
}

var noRe = regexp.MustCompile(`(?i)^(?:no|not|never|none|nobody|nothing|neither|nor|without|unless|except|hardly|rarely|cannot|until|instead|unlike|dont|doesnt|didnt|wont|cant|isnt|arent|\w+n't)$`)

// denies: a "not" stands in these words, so a piece of them could say the opposite.
func denies(ts []string) bool {
	for _, t := range ts {
		if noRe.MatchString(t) {
			return true
		}
	}
	return false
}

// piece: these words stand together in one sentence of the posting, and nothing around them says "not".
// asked: and it is something they look for.
func (w *wisher) piece(s string, asked bool) bool {
	run := tokens(s)
	for i := range run { // "your payments team" is what they call "our payments team"
		if run[i] == "your" {
			run[i] = "our"
		} else if run[i] == "you" && i == 0 {
			run[i] = "we"
		}
	}
	means := false
	for _, t := range run {
		means = means || !small[t]
	}
	for _, l := range w.theirs {
		t := l.ts
		for i := range t {
			if means && (l.asks || !asked) && same(t[i:], run) && !denies(t[:i]) && !denies(t[i+len(run):]) {
				return true
			}
		}
	}
	return false
}

var (
	whoRe   = regexp.MustCompile(`(?i)^(?:(?:someone|somebody|a person|people) (?:who can|who could|who|to|with)|that|an?|the)(?: |$)`)
	between = regexp.MustCompile(`(?i)\s*,\s*(?:and |or |as well as )?|\s+(?:and|or|as well as)\s+`)
)

// quoted stands for words in quotation marks, which are checked before.
const quoted = "§quoted"

// employer: "You are looking for <a piece of the posting>", or a sentence of the posting with
// "we" turned into "you", whole.
func (w *wisher) employer(s string) bool {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(spaces.ReplaceAllString(s, " ")), ".!"))
	flat := " " + key(s) + " "
	for _, t := range tokens(w.x.Name) {
		if len(t) > 2 && strings.Contains(flat, " "+t+" ") {
			return false
		}
	}
	for _, t := range tokens(w.x.Title) { // "Zulu trusts this nurse"
		for _, d := range []string{"this", "that", "one", "another", "such", "me"} {
			if strings.Contains(flat, " "+d+" "+t+" ") {
				return false
			}
		}
	}
	w.print = ""
	rest := s
	if m := regexp.MustCompile(`(?i)^(?:in|at|on) (?:your (?:posting|advert|ad|page|website)|` + w.company + `),? `).FindStringIndex(s); m != nil {
		rest = s[m[1]:]
	}
	if m := w.frame.FindStringSubmatch(rest); m != nil {
		if found := w.lines(m[3]); found != "" {
			w.print = found
			return true
		}
		all := map[string]bool{}
		var out []string
		for _, p := range between.Split(m[3], -1) {
			found := w.lines(p)
			if found == "" {
				all = nil
				break
			}
			if !all[found] {
				all[found], out = true, append(out, found)
			}
		}
		if len(all) > 0 && len(out) <= 2 {
			w.print = strings.Join(out, " ")
			return true
		}
	}
	if m := regexp.MustCompile(`(?i)^(?:the )?` + w.company + `(?:'s)? `).FindString(rest); m != "" {
		rest = map[bool]string{true: "our ", false: "we "}[strings.Contains(m, "'s ")] + rest[len(m):]
	} else if !regexp.MustCompile(`(?i)^(?:you|your|(?:the|this) (?:role|job|position|post|team|company|internship|work))\b`).MatchString(rest) {
		return false
	}
	run := tokens(rest)
	for i := range run {
		run[i] = strings.NewReplacer("yours", "ours", "your", "our", "you", "we").Replace(run[i])
	}
	name := tokens(w.x.Company)
	for _, l := range w.theirs {
		t := l.ts
		if len(name) > 0 && same(t, name) { // "Zulu runs …" and "We run …"
			t = append([]string{"we"}, t[len(name):]...)
		}
		if l.say != "" && len(run) > 2 && len(run) == len(t) && same(t, run) {
			w.print = l.say
			return true
		}
	}
	return false
}

// lines finds the sentence of the posting that a piece comes from and gives it back as a quote. An
// unbroken piece can say the opposite of the whole ("We value attitude over experience"), so the
// piece only says which sentence is meant.
func (w *wisher) lines(piece string) string {
	piece = strings.TrimSpace(piece)
	if piece == quoted && len(w.quotes) == 1 {
		piece = w.quotes[0]
	} else if strings.Contains(piece, quoted) {
		return ""
	}
	run := tokens(whoRe.ReplaceAllString(piece, ""))
	for i := range run {
		if run[i] == "your" {
			run[i] = "our"
		} else if run[i] == "you" && i == 0 {
			run[i] = "we"
		}
	}
	if !slices.ContainsFunc(run, func(t string) bool { return !small[t] }) {
		return ""
	}
	for _, l := range w.theirs {
		if l.say == "" || denies(l.ts) || awayRe.MatchString(l.say) {
			continue
		}
		for i := range l.ts {
			if same(l.ts[i:], run) {
				return l.say
			}
		}
	}
	return ""
}

var (
	lookRe   = regexp.MustCompile(`^We(?: are|'re|’re) (?:currently |now |also )?(?:looking for|seeking|searching for|hiring) ((?:an?|the|our|\d+|two|three|four|five|six|several|new|someone|somebody|people) .+?)[.!]?$`)
	reader   = regexp.MustCompile(`(?i)\b(?:we|us|our|ours|you|your|yours|i|me|my|they|them|their)\b`)
	oneQuote = strings.NewReplacer("“", "‘", "”", "’", `"`, "'", "«", "‘", "»", "’", "„", "‘")
)

// underRe: a heading of the posting is named once in a letter, after that "You also list “…”."
var underRe = regexp.MustCompile(`^(Under “[^“”]*”, you list )(.+)$`)

// literal is a sentence of the posting as a letter may print it: whole and in quotation marks, so
// that it says what they wrote and nothing else. Only "We are looking for a nurse" is turned into
// "You are looking for a nurse", when nothing in it changes its meaning by that.
func literal(s, head string, marked bool, x Around) string {
	s = strings.TrimSpace(spaces.ReplaceAllString(plain(s), " "))
	ts := tokens(s)
	if len(ts) == 0 || len(ts) > 45 || !marked && len(ts) < 5 || regexp.MustCompile(`(?i)\b(?:i|i'm|i've|me|my|mine|myself)\b`).MatchString(s) {
		return ""
	}
	if k := key(s); k == key(x.Title) || k == key(x.Company) || k == key(x.Place) || strings.HasSuffix(s, ":") {
		return ""
	}
	for _, t := range tokens(x.Name) { // a quote with the applicant's name in it would speak of them
		if len(t) > 2 && slices.Contains(ts, t) {
			return ""
		}
	}
	if m := lookRe.FindStringSubmatch(s); m != nil && !marked && !strings.Contains(s, "?") && !reader.MatchString(m[1]) && !denies(tokens(m[1])) && len(split(s)) == 1 {
		return "You are looking for " + m[1] + "."
	}
	s = strings.NewReplacer(" , ", ", ", " . ", ". ", " ; ", "; ").Replace(oneQuote.Replace(s))
	if marked {
		s = strings.TrimRight(s, " .;,")
		if head != "" {
			return "Under “" + oneQuote.Replace(head) + "”, you list “" + s + "”."
		}
		return "You list “" + s + "”."
	}
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return "You write: “" + s + "”"
}

// Quotes are the sentences about the job and the employer that a letter may hold, for the AI that
// writes: what they look for first.
func (o *Own) Quotes(x Around, most int) []string {
	var first, then []string
	seen := map[string]bool{}
	for _, l := range o.wisher(x).theirs {
		if l.say == "" || seen[l.say] || denies(l.ts) || len(strings.Fields(l.say)) > 32 {
			continue
		}
		seen[l.say] = true
		if l.asks {
			first = append(first, l.say)
		} else {
			then = append(then, l.say)
		}
	}
	out := append(first, then...)
	return out[:min(most, len(out))]
}

// question: like a statement it has to match a whole pattern. "Do you know that I can do everything
// you list?" is made of nothing but harmless words.
func (w *wisher) question(s string) bool {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(spaces.ReplaceAllString(s, " ")), "?!. "))
	s = sameJob.ReplaceAllString(leadIn.ReplaceAllString(s, ""), "$1")
	if m := ifFirst.FindStringIndex(s); m != nil {
		s = s[m[1]:]
	}
	s = ifLast.ReplaceAllString(s, "")
	for _, re := range w.asks {
		if re.MatchString(s) {
			return true
		}
	}
	if m := w.askOpen.FindStringSubmatch(s); m != nil { // "How do you handle <a piece of the posting>"
		return w.fills("their", m[1])
	}
	return false
}
