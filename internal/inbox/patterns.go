package inbox

import "regexp"

// Employers say the same thing in endless wordings, so beside the fixed phrases these patterns
// look for how such a sentence is built, in the languages most often written to applicants.

type pattern struct {
	re     *regexp.Regexp
	weight int
}

func rx(weight int, list ...string) []pattern {
	out := make([]pattern, len(list))
	for i, s := range list {
		out[i] = pattern{regexp.MustCompile(s), weight}
	}
	return out
}

// papers are what an employer asks an applicant to send afterwards.
const papers = `(?:cop(?:y|ies)|certificates?|transcripts?|referees?|references?|diplomas?|degree|passport|proof|documents?|documentation|portfolio|payslips?|(?:work )?permit|visa|salary expectations?|expected salary|start date|notice period|date of birth|id card|scan|results?)`

var patterns = map[string][]pattern{
	KindRejection: rx(3,
		// will not move forward, are unable to progress, have decided against proceeding, won't be taking your application further
		`(?:\bnot\b|n't\b|unable to|no longer|against)(?: \w+){0,4} (?:mov(?:e|ing)|proceed(?:ing)?|progress(?:ing)?|continu(?:e|ing)|advanc(?:e|ing)|go(?:ing)?|tak(?:e|ing))\b(?: \w+){0,5} (?:forward|ahead|further|(?:with )?your (?:application|candidacy|profile)|to the next (?:stage|round|step))\b`,
		`\b(?:move|moving|moved|proceed|proceeding|go|going|gone|progress|progressing|continue|continuing)(?: \w+){0,2} with (?:an?other|other|different|someone|candidates)\b`,
		`\b(?:application|candidacy|profile|you|cv|resume)\b(?: \w+){0,3} (?:not|unsuccessful|n't)\b(?: \w+){0,3}(?: (?:selected|successful|shortlisted|retained|chosen|accepted|progressed|considered))?\b(?: \w+){0,4} (?:this time|this occasion|this role|this position|the next (?:stage|round|step)|further|position|role|interview)`,
		`\b(?:position|role|vacancy|opening|requisition) (?:has|have|is|was)(?: \w+){0,2} (?:filled|closed|cancelled|canceled|put on hold|withdrawn)\b`,
		`\b(?:withdrawn|withdrew|cancelled|canceled|closed|frozen) (?:this|the) (?:position|role|vacancy|opening|requisition|recruitment)\b`, `\b(?:not|n't|no longer) (?:be )?(?:filling|recruiting|hiring)\b(?: \w+){0,3} (?:it|position|role|vacancy|post)\b`,
		`\byou (?:have|were|had|are)(?: not|n't)(?: \w+){0,2} (?:shortlisted|selected|chosen|successful|retained)\b`,
		`\b(?:chose|chosen|selected|picked|hired|offered (?:the|this) (?:role|position|job) to|decided on|opted for)(?: \w+){0,2} (?:an?other|different|other|someone else|someone)\b`,
		`\bunfortunately\b[^.!?]{0,140}\b(?:not|unable|n't|unsuccessful|another candidate|other candidates|no longer|declin\w+)\b[^.!?]{0,80}\b(?:application|candidate|candidates|candidacy|role|position|interview|forward|further|offer|selected|successful|you)\b`,
		`\b(?:decline|declined|declining|reject|rejected) your (?:application|candidacy)\b`,
		// German, French, Spanish, Portuguese, Italian, Dutch, Polish, Japanese
		`\bleider\b[^.!?]{0,200}\b(?:nicht|absag\w*|kein\w*|ander\w+)\b`, `\babsage\b`, `anderen (?:bewerber|kandidat)`, `\bbewerbung (?:leider )?nicht (?:weiter|berücksichtig|in die engere)`,
		`(?:malheureusement|regret)[^.!?]{0,200}(?:pas|défavorable|négative)`, `candidature n'a pas (?:été )?reten`, `ne (?:pouvons|pourrons|sommes) pas[^.!?]{0,80}(?:suite|candidature)`,
		`(?:lamentablemente|lamentamos|desafortunadamente|sentimos)[^.!?]{0,200}(?:no |otr[oa]s? |descart)`, `(?:infelizmente|lamentamos)[^.!?]{0,200}(?:não|outr[oa]s?)`,
		`(?:purtroppo|siamo spiacenti|ci dispiace)[^.!?]{0,200}(?:non|altr[io])`, `\bhelaas\b[^.!?]{0,200}(?:niet|andere)`, `niestety[^.!?]{0,200}(?:nie |inn)`,
		`\bkeine (?:zusage|positive\w* (?:nachricht|rückmeldung|antwort)|bessere\w* nachricht)\b`, `\bbedauer\w+[^.!?]{0,120}\b(?:nicht|kein\w*|absag\w*|abgelehnt)\b`,
		`\b(?:gaan|gaat) (?:we |wij )?(?:helaas )?niet (?:met je |met u )?(?:verder|door)\b`, `\bverder (?:te )?gaan met (?:andere |een andere )?kandidat?en\b|\bverder met (?:andere|een andere)\b|\bnodig(?:en)? (?:je|u|jou)[^.!?]{0,30}\bniet uit\b`,
		`\bandere (?:kandidaten|kandidaat) (?:sloten|sluit|sluiten|past|pasten)\b`,
		`\bclosing (?:all |the )?(?:\w+ )?applications\b`,
		`お見送り|見送らせて|不採用|ご期待に(?:沿|添)えない|採用を見合わせ`),
	KindInterview: rx(3,
		`\b(?:invit(?:e|ing)|like|love|want|happy|keen|excited|pleased)\b(?: \w+){0,6} (?:interview|chat|call|conversation|speak|talk|meet)\b(?: \w+){0,6}(?: (?:you|with you|with us|with our|about|on|to discuss|this week|next week))\b`,
		`\b(?:book|pick|choose|select|find|propose|suggest)(?: \w+){0,3} (?:time|slot|times|slots)\b`, `\bwhen (?:are|would) you (?:be )?(?:free|available)\b`,
		`\bwhat (?:times?|days?)(?: \w+){0,3} (?:work|suit)`, `\binterview (?:with|on|at|for)\b[^.!?]{0,60}\b(?:\d|monday|tuesday|wednesday|thursday|friday)`,
		`\b(?:vorstellungsgespräch|bewerbungsgespräch|kennenlern\w+)\b`, `\bentretien\b`, `\bentrevista\b`, `\bcolloquio\b`, `\bsollicitatiegesprek\b`, `\b(?:uitnodig\w*|nodig\w*)\b[^.!?]{0,40}\bgesprek\b`, `\beinlad\w*\b[^.!?]{0,40}\bgespräch\b|\bgespräch\b[^.!?]{0,40}\beinlad\w*`, `\brozm[oó]w\pL* (?:kwalifikacyjn|rekrutacyjn)\w+`, `\b(?:zaprasza\pL*|zaprosić|zaproszenie)\b[^.!?]{0,30}\bna rozmowę`, `面接|面談|カジュアル面談`,
		`\bwould you be (?:free|available|up|open)\b[^.!?]{0,60}\b(?:call|chat|talk|conversation|meet\w*|interview|coffee)\b`, `\bare you (?:free|available)\b[^.!?]{0,50}\b(?:call|chat|talk|meet\w*|interview|on \w+day|next week|this week|tomorrow)\b`,
		`\blet (?:me|us) know (?:which|what|if|when)[^.!?]{0,40}\b(?:works|suits|work|suit)\b`, `\b(?:would|will|does|do|might) (?:that |this |either |one |it )?(?:suit|work for) (?:us|you|me)\b`,
		`\bpass(?:t|en|te) (?:es )?(?:ihnen|dir)\b`, `\blad(?:en|e) (?:wir )?(?:sie|dich)\b[^.!?]{0,60}\b\w*gespräch\b`, `\bterminvorschl\w+|\bfachgespräch\b|\btelefoninterview\b|\bprobearbeit\w*`,
		`\bkennismaking\w*\b|\b(?:maken|maak) (?:graag |wij |we )*kennis\b`, `\b(?:nodig\w*|uitnodig\w*)\b[^.!?]{0,60}\b\w*gesprek\b`, `\bheb je tijd\b|\bkun je (?:op|om|volgende)\b`,
		`\b(?:seriez|êtes)-vous disponible\b`, `\b(?:tendrías|tienes) disponibilidad\b`, `\b(?:sei|sarebbe) disponibile\b`, `\bczy (?:pasuje|odpowiada)\b`),
	KindDocuments: rx(3,
		`\b(?:could|can|would|please|kindly|need you to)\b[^.!?]{0,40}\b(?:send|provide|share|upload|submit|forward|attach|supply|give)\b[^.!?]{0,90}\b`+papers+`\b`,
		`\b(?:we|i)\b[^.!?]{0,20}\b(?:need|require|missing|lack)\b[^.!?]{0,90}\b`+papers+`\b`, `\bmissing (?:documents?|information|details|paperwork)\b`,
		`\bfehl(?:en|t|ende\w*)\b[^.!?]{0,90}(?:unterlage|zeugnis|nachweis|kopie|angabe|dokument|lebenslauf|abschluss|anschreiben)`,
		`\b(?:bräuchten|benötigen|brauchen|benötigten)\b[^.!?]{0,90}(?:unterlage|zeugnis|nachweis|kopie|angabe|dokument|gehaltsvorstellung|eintrittstermin|lebenslauf)`,
		`\b(?:reichen|senden|schicken) sie\b[^.!?]{0,90}(?:unterlage|zeugnis|nachweis|kopie|lebenslauf|dokument)`,
		`\b(?:aanvullende|ontbrekende) (?:gegevens|documenten|informatie)\b`, `\b(?:hebben|ontvangen|missen)\b[^.!?]{0,40}\bnog\b[^.!?]{0,60}(?:kopie|diploma|document|bewijs|uitslag|certificaat|referent)`,
		`pièces? (?:manquantes?|complémentaires?)|il (?:nous )?manque|(?:merci de|pourriez-vous)[^.!?]{0,30}(?:envoyer|transmettre|fournir)[^.!?]{0,80}(?:document|copie|diplôme|justificatif|attestation|références)`,
		`(?:falta\w*|necesitamos|podrías|podría)[^.!?]{0,90}(?:documento|copia|certificado|título|referencias)`, `(?:manca\w*|abbiamo bisogno|potresti|potrebbe)[^.!?]{0,90}(?:document|copia|certificat|referenz)`,
		`(?:faltam?|precisamos|poderia)[^.!?]{0,90}(?:document|cópia|certificad|diploma)`, `(?:brakuje|prosimy o (?:przesłanie|dosłanie|uzupełnienie)|potrzebujemy)[^.!?]{0,90}(?:dokument|kopi|zaświadcz|dyplom|certyfikat)`,
		`書類(?:の)?不足|追加(?:の)?書類|ご提出(?:いただ|くださ|をお願い)`),
	KindAssessment: rx(3,
		`\b(?:complete|take|submit|finish|send)(?: \w+){0,5} (?:test|challenge|assessment|exercise|assignment|quiz|task)\b`, `\b(?:short|small|technical|coding|online|practical)(?: \w+){0,1} (?:exercise|challenge|test|task|quiz)\b`,
		`適性検査|コーディングテスト|webテスト`, `prueba técnica`, `test technique`),
	KindOffer: rx(4,
		`\b(?:like|pleased|happy|delighted|excited|thrilled|glad) to (?:make|extend|present|send|offer)(?: \w+){0,5} (?:offer|position|role|job|internship)\b`,
		`\b(?:attached|enclosed|find)\b[^.!?]{0,60}\boffer\b`,
		`\b(?:love|like|delighted|happy|thrilled|pleased) (?:for you )?(?:to have|having|to welcome|to see) you (?:on|in|to|join)\b[^.!?]{0,30}\b(?:team|as|us)\b`, `\b(?:draw|drawing|write|writing|send|sending|prepare|preparing)(?: you)?(?: up| over)? (?:the|your|a) (?:employment )?contract\b`, `内定|オファーレター`, `\b(?:like|love|happy|delighted|pleased|thrilled|want) you to join(?: [\w&'-]+){1,5} as\b`, `\b(?:contract|agreement|employment contract) is (?:attached|enclosed)\b|\battached (?:is )?(?:your|the) (?:employment )?contract\b`,
		`\b(?:stelle|position|praktikum\w*|vertrag)\b[^.!?]{0,80}\b(?:anbieten|anzubieten)\b`, `\barbeitsvertrag\b[^.!?]{0,40}\b(?:anhang|anbei|beigefügt|angehängt)`, `\bzusage und\b|\bvertragsunterlagen\b`,
		`\b(?:bieden|aanbieden|aan te bieden)\b[^.!?]{0,80}\b(?:functie|baan|contract|stage)\b|\b(?:functie|baan|contract|stage)\b[^.!?]{0,80}\b(?:aanbieden|aan te bieden)\b|\barbeidsovereenkomst\b`,
		`plaisir de vous (?:proposer|offrir) (?:le|ce|un) (?:poste|stage|contrat)|promesse d'embauche`, `(?:nos complace|encantados de|nos alegra) (?:ofrecer|ofrecerte|ofrecerle)`, `(?:lieti|felici) di offrir\w+`, `prazer (?:em|de)(?: lhe| te)? oferecer`, `przyjemność (?:zaproponować|zaoferować)`,
		`\b(?:vertragsangebot|proposition d'embauche|oferta de (?:trabajo|empleo))\b`),
	KindReceived: rx(3,
		`\b(?:confirm\w*|acknowledg\w*) (?:the )?receipt of your (?:application|cv|resume|submission)\b`, `\b(?:got|received|confirm\w*(?: \w+){0,3}) your (?:application|cv|resume|submission)\b`, `\bapplication (?:for|to)\b[^.!?]{0,80}\b(?:received|submitted|arrived|complete)\b`,
		`(?:vielen dank|danke) für (?:ihre|deine) bewerbung`, `merci (?:pour|d'avoir)[^.!?]{0,40}(?:candidature|postul)`, `gracias por (?:tu|su|enviar|postular)[^.!?]{0,40}`,
		`obrigad[oa] (?:pela|por)[^.!?]{0,40}candidat`, `\byour (?:submission|application|candidacy)\b[^.!?]{0,110}\b(?:completed|received|submitted|registered|recorded|reached us|arrived|came through|with us)\b`,
		`\bbewerbung\b[^.!?]{0,90}\b(?:eingegangen|angekommen|erhalten|eingetroffen)\b|\beingangsbestätigung\b|\bunterlagen erhalten\b`, `\bbedankt voor (?:je|jouw|uw) sollicitatie\b|\bsollicitatie\b[^.!?]{0,80}\bontvangen\b|\b(?:cv|motivatiebrief)\b[^.!?]{0,50}\bontvangen\b`,
		`candidature[^.!?]{0,60}(?:bien reçue?|bien été (?:reçue|enregistrée))`, `hemos recibido (?:tu|su)`, `recebemos (?:a )?(?:sua|tua)`, `abbiamo ricevuto (?:la tua|la sua)|grazie per (?:la tua|la sua|aver inviato)`, `dziękujemy za (?:przesłanie|aplikacj\pL*|zgłoszenie|zainteresowanie)`,
		`ご応募(?:いただき|ありがとう|を受け付け)|応募を受け付け`),
}

// conditional is a sentence about what may still happen: "if we decide not to move forward, you
// will hear from us" rejects nobody.
var conditional = regexp.MustCompile(`\b(?:if|should|in case|in the event|whether|unless|even if)\b[^.!?]*$` +
	`|\b(?:ob|falls|wenn|sofern|sobald) (?:wir|ihre?|deine?|das|die|es|alles)\b[^.!?]*$|\b(?:of|als|wanneer|zodra) (?:we|wij|je|jij|u|uw|jouw|het|jouw)\b[^.!?]*$` +
	`|\bsi (?:nous|votre|vous êtes|su|tu|te|le)\b[^.!?]*$|\bse (?:il|la|o|a|seu|tuo|suo|sarai)\b[^.!?]*$|\b(?:jeśli|jeżeli|gdy)\b[^.!?]*$`)

func scorePatterns(text, kind string) (int, string) {
	total, best, bestW := 0, "", 0
	for _, p := range patterns[kind] {
		for _, m := range p.re.FindAllStringIndex(text, -1) {
			start := lastStop(text[:m[0]])
			before := text[start:m[0]]
			if conditional.MatchString(before) || kind != KindRejection && kind != KindReceived && (maybeRe.MatchString(before+text[m[0]:m[1]]) || negated(text, m[0]) || denied.MatchString(text[m[0]:m[1]])) {
				continue
			}
			total += p.weight
			if p.weight > bestW {
				best, bestW = text[m[0]:m[1]], p.weight
			}
			break
		}
	}
	return total, best
}

var denied = regexp.MustCompile(`\bnot\b|n't\b|unable|other candidates|\bnicht\b|\bkein(?:e|en|er|em)?\b|\bniet\b|\bgeen\b|\bpas\b|\bnon\b|\bnão\b|\bnie\b|\bzonder\b`)

func lastStop(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' || s[i] == '!' || s[i] == '?' {
			return i + 1
		}
	}
	return 0
}
