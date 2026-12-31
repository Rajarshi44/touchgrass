package cv

import (
	"regexp"
	"sort"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/lang"
	"github.com/Rajarshi44/touchgrass/internal/match"
)

// The rules for claims are written for English. For a CV or letter in one of these languages,
// the words that carry a claim (numbers, units, "led", "award", "fluent") are first written in
// English. The rest stays as it is. A star stands for any ending.
var glossary = map[string]string{
	"Polish": `dwa=two dwie=two dwóch=two trzy=three trzech=three cztery=four czterech=four pięć=five pięciu=five sześć=six sześciu=six siedem=seven siedmiu=seven osiem=eight ośmiu=eight dziewięć=nine dziewięciu=nine
		dziesięć=ten dziesięciu=ten dwanaście=twelve piętnaście=fifteen dwadzieścia=twenty dwudziestu=twenty trzydzieści=thirty rok=year roku=year lata=years lat=years miesi*=months tydzień=week tygodni*=weeks dni=days godzin*=hours minut*=minutes
		osób=people osoby=people osobami=people ludzi=people analityk*=analysts programist*=engineers inżynier*=engineers pracownik*=staff zespół=team zespoł*=team klient*=customers użytkownik*=users milion*=million
		kierowa*=led kieruj*=led zarządza*=managed nadzorowa*=supervised przewodzi*=led zbudowa*=built stworzy*=created zaprojektowa*=designed wdroży*=implemented opracowa*=developed pomaga*=helped pomog*=helped wspiera*=supported uczestniczy*=participated
		szkoli*=trained przeszkoli*=trained założył*=founded zatrudni*=hired opublikowa*=published wybrał*=chose zmniejszy*=reduced obniży*=reduced skróci*=reduced zwiększy*=increased spadł*=fell wzrós*=rose wzrosł*=rose
		magist*=master's licencja*=bachelor's doktor*=doctorate nagrod*=award nagród*=award zdoby*=won wygra*=won certyfikat*=certificate obywatel*=citizen budżet*=budget zarząd=board zarządu=board zarządowi=board samodzielnie=single-handedly
		biegle=fluent biegł*=fluent płynnie=fluent ojczyst*=native podstawow*=basic zaawansowan*=advanced początkując*=beginner komunikatywn*=conversational ekspert*=expert
		niemieck*=German angielsk*=English francusk*=French hiszpańsk*=Spanish włosk*=Italian rosyjsk*=Russian ukraińsk*=Ukrainian polsk*=Polish czesk*=Czech japońsk*=Japanese mówię=speak język*=language
		ja=I mój=my moja=my moje=my moim=my mam=I_have jestem=I_am państw*=you pan=you pana=you pani=you wymaga*=requires`,
	"German": `zwei=two drei=three vier=four fünf=five sechs=six sieben=seven acht=eight neun=nine zehn=ten zwölf=twelve fünfzehn=fifteen zwanzig=twenty dreißig=thirty jahr=year jahre=years jahren=years jahres=year monat*=months woche=week wochen=weeks tag=day tage=days tagen=days stunde=hour stunden=hours minuten=minutes
		personen=people menschen=people leute*=people entwickler*=developers ingenieur*=engineers analyst*=analysts mitarbeiter*=staff mitarbeitende*=staff kund*=customers nutzer*=users benutzer*=users million*=million
		leitete=led geleitet=led leite=lead leitung=lead führe=lead führte=led geführt=led stationsleit*=head_nurse teamleit*=team_lead abteilungsleit*=department_head gruppenleit*=team_lead befördert=promoted doktortitel=doctorate pflegekr*=nurses patient*=patients verantwort*=responsible gebaut=built baute=built entwickelt=developed entwickelte=developed erstellt*=created entworfen=designed entwarf=designed eingeführt=introduced unterstütz*=supported geholfen=helped half=helped mitgearbeitet=participated mitgewirkt=participated
		geschult=trained schulte=trained gegründet=founded gründete=founded veröffentlicht*=published auszeichnung*=award ausgezeichnet=awarded gewonnen=won gewann=won masterabschluss=master's masterstudium=master's promotion=doctorate promoviert=doctorate zertifi*=certificate
		fließend*=fluent fliessend*=fluent muttersprach*=native grundkenntnis*=basic verhandlungssicher*=professional fortgeschritten*=advanced anfänger*=beginner expert*=expert englisch*=English französisch*=French spanisch*=Spanish polnisch*=Polish italienisch*=Italian russisch*=Russian niederländisch*=Dutch
		spreche=speak sprache*=language ich=I mein=my meine=my meinem=my meiner=my meinen=my ihr=you ihre=you ihrem=you ihren=you ihrer=you ihnen=you erforder*=requires verlang*=requires allein=alone alleine=alone reduzier*=reduced senkte=reduced gesenkt=reduced gesteigert=increased steigerte=increased sank=fell gesunken=fell stieg=rose vorstand=board`,
	"French": `deux=two trois=three quatre=four cinq=five sept=seven huit=eight neuf=nine dix=ten douze=twelve quinze=fifteen vingt=twenty trente=thirty an=year ans=years année=year années=years mois=months semaine*=weeks jour=day jours=days heure=hour heures=hours personnes=people ingénieur*=engineers développeur*=developers analyste*=analysts
		collaborateur*=staff employé*=staff salarié*=staff équipe*=team client*=customers utilisateur*=users million*=million dirigé*=led encadré*=led piloté*=led géré*=managed supervisé*=supervised construit*=built développé*=developed créé*=created conçu*=designed aidé*=helped participé*=participated soutenu*=supported
		formé*=trained fondé*=founded publié*=published recruté*=hired embauché*=hired remporté*=won gagné*=won lauréat*=award récompens*=award doctorat=doctorate certifi*=certificate couramment=fluent bilingue=bilingual maternelle=native notions=basic débutant*=beginner avancé*=advanced
		allemand*=German anglais*=English espagnol*=Spanish italien*=Italian polonais*=Polish néerlandais*=Dutch parle=speak langue*=language je=I j=I mon=my ma=my mes=my vous=you votre=you vos=you exige*=requires requiert=requires seul=alone seule=alone réduit*=reduced augmenté*=increased baissé*=fell`,
	"Spanish": `dos=two tres=three cuatro=four cinco=five seis=six siete=seven ocho=eight nueve=nine diez=ten doce=twelve quince=fifteen veinte=twenty treinta=thirty año=year años=years mes=month meses=months semana*=weeks día=day días=days hora=hour horas=hours personas=people ingenier*=engineers desarrollador*=developers analista*=analysts
		empleado*=staff equipo*=team cliente*=customers usuario*=users millón=million millones=million dirigí=led dirigido=led lideré=led liderado=led liderando=leading gestioné=managed gestionado=managed supervis*=supervised construí=built construido=built desarrollé=developed desarrollado=developed creé=created creado=created diseñé=designed diseñado=designed
		ayudé=helped ayudado=helped participé=participated participado=participated apoyé=supported entrené=trained fundé=founded publiqué=published publicado=published contraté=hired gané=won ganado=won premio*=award máster=master's maestría=master's doctorado=doctorate certificad*=certificate
		fluido=fluent fluida=fluent soltura=fluent nativ*=native materna=native básic*=basic avanzad*=advanced principiante=beginner alemán=German inglés=English francés=French italiano=Italian portugués=Portuguese hablo=speak idioma*=language yo=I mi=my mis=my usted*=you vuestr*=you requiere*=requires exige*=requires reduje=reduced reducido=reduced aumenté=increased bajó=fell presupuesto*=budget`,
	"Portuguese": `dois=two duas=two três=three quatro=four cinco=five seis=six sete=seven oito=eight nove=nine dez=ten doze=twelve quinze=fifteen vinte=twenty trinta=thirty ano=year anos=years mês=month meses=months semana*=weeks dia=day dias=days hora=hour horas=hours pessoas=people engenheir*=engineers desenvolvedor*=developers analista*=analysts
		funcionári*=staff equipe*=team equipa*=team cliente*=customers usuári*=users utilizador*=users milhão=million milhões=million liderei=led liderado=led lidero=lead dirigi=led gerenciei=managed gerenciado=managed geri=managed construí=built construído=built desenvolvi=developed desenvolvido=developed criei=created criado=created projetei=designed
		ajudei=helped participei=participated apoiei=supported treinei=trained fundei=founded publiquei=published publicado=published contratei=hired ganhei=won venci=won prêmio*=award prémio*=award mestrado=master's mestre=master's doutorado=doctorate doutoramento=doctorate certifica*=certificate
		fluente*=fluent nativ*=native materna=native básic*=basic avançad*=advanced iniciante=beginner alemão=German inglês=English francês=French espanhol=Spanish italiano=Italian falo=speak idioma*=language língua*=language eu=I meu=my minha=my meus=my minhas=my você*=you exige*=requires requer=requires sozinh*=alone reduzi=reduced aumentei=increased caiu=fell orçamento*=budget`,
	"Italian": `due=two tre=three quattro=four cinque=five sette=seven otto=eight nove=nine dieci=ten dodici=twelve quindici=fifteen venti=twenty trenta=thirty anno=year anni=years mese=month mesi=months settiman*=weeks giorno=day giorni=days ore=hours persone=people ingegner*=engineers sviluppator*=developers analist*=analysts dipendenti=staff
		squadra=team client*=customers utenti=users milion*=million guidato=led diretto=led gestito=managed supervis*=supervised costruito=built sviluppato=developed creato=created progettato=designed aiutato=helped partecipato=participated fondato=founded pubblicat*=published assunto=hired vinto=won premio=award premi=award
		magistrale=master's dottorato=doctorate certificat*=certificate fluente*=fluent madrelingua=native avanzat*=advanced principiante=beginner tedesco=German inglese=English francese=French spagnolo=Spanish parlo=speak lingua=language lingue=language io=I mio=my mia=my miei=my ho=I_have vostr*=you voi=you richied*=requires ridotto=reduced aumentato=increased`,
	"Dutch": `twee=two drie=three vier=four vijf=five zes=six zeven=seven acht=eight negen=nine tien=ten twaalf=twelve vijftien=fifteen twintig=twenty dertig=thirty jaar=years jaren=years maand*=months weken=weeks dag=day dagen=days uur=hours uren=hours minuten=minutes mensen=people personen=people ingenieur*=engineers ontwikkelaar*=developers analist*=analysts
		medewerker*=staff klant*=customers gebruiker*=users miljoen*=million geleid=led leidde=led leiding=lead teamleider*=team_lead afdelingshoofd=department_head bevorderd=promoted doctorstitel=doctorate verpleegkundige*=nurses patiënt*=patients aangestuurd=managed gebouwd=built bouwde=built ontwikkeld=developed ontwikkelde=developed ontworpen=designed geholpen=helped hielp=helped ondersteun*=supported meegewerkt=participated opgeleid=trained opgericht=founded
		gepubliceerd=published gewonnen=won masterdiploma=master's gepromoveerd=doctorate gecertificeerd=certified certificaat=certificate vloeiend=fluent moedertaal*=native basiskennis=basic gevorderd*=advanced beginner=beginner duits*=German engels*=English frans*=French spaans*=Spanish italiaans*=Italian spreek=speak taal=language
		ik=I mijn=my uw=you jullie=you jouw=you vereis*=requires verlaagd=reduced verminderd=reduced verhoogd=increased daalde=fell`,
}

type gloss struct {
	word map[string]string
	stem []string // longest first
}

var glosses = map[string]gloss{}

func init() {
	for l, list := range glossary {
		g := gloss{word: map[string]string{}}
		for _, x := range strings.Fields(list) {
			w, en, _ := strings.Cut(x, "=")
			en = strings.ReplaceAll(en, "_", " ")
			g.word[w] = en
			if strings.HasSuffix(w, "*") {
				g.stem = append(g.stem, strings.TrimSuffix(w, "*"))
			}
		}
		sort.Slice(g.stem, func(i, j int) bool { return len(g.stem[i]) > len(g.stem[j]) })
		glosses[l] = g
	}
}

// Reads tells whether claims in this language are checked in full. For any other language only
// numbers and names are.
func Reads(code string) bool { _, ok := glosses[code]; return ok || code == "" || code == "English" }

var anyWord = regexp.MustCompile(`\pL+`)

// english writes the claim words of a line in English and remembers what stood there.
func english(s, code string) (string, map[string]string) {
	g, ok := glosses[code]
	if !ok {
		return s, nil
	}
	was := map[string]string{}
	return anyWord.ReplaceAllStringFunc(s, func(w string) string {
		lw := strings.ToLower(w)
		en := g.word[lw]
		for _, st := range g.stem {
			if en == "" && strings.HasPrefix(lw, st) {
				en = g.word[st+"*"]
			}
		}
		if en == "" {
			return w
		}
		was[strings.ToLower(en)] = w
		if v := wordVal[en]; v != "" {
			was[v] = w
		}
		return en
	}), was
}

// ---------- how well ----------

var (
	levels = []struct {
		word        *regexp.Regexp
		claims, own int // "fluent" claims B2 at least, and stands for more when the CV says it
	}{
		{re(`\b(?:native|mother tongue|first language|bilingual)\b`), 7, 7},
		{re(`\bC2\b|\bnear[- ]native\b`), 6, 6},
		{re(`\bC1\b`), 5, 5},
		{re(`\b(?:advanced|full professional|excellent|proficien\w*|expert\w*|professional|business)\b`), 5, 6},
		{re(`\b(?:fluen\w*|very good)\b`), 4, 6},
		{re(`\bB2\b`), 4, 4},
		{re(`\b(?:good|strong|upper[- ]intermediate)\b`), 4, 5},
		{re(`\bB1\b|\b(?:conversational|intermediate|limited working)\b`), 3, 4},
		{re(`\bA2\b`), 2, 2},
		{re(`\bA1\b`), 1, 1},
		{re(`\b(?:basics?|beginner|elementary|introductory|some)\b`), 1, 2},
	}
	tongues   = append(append([]*regexp.Regexp{}, lang.Res...), re(`\benglish\b`))
	tongue    = append(append([]string{}, lang.Names...), "English")
	workIn    = re(`\b(?:work\w*|present\w*|negotiat\w*|meetings?|clients?|customers?|wr[io]te\w*|taught|lead|led)\b[^,.;]{0,24}\bin\s+$`)
	between   = regexp.MustCompile(`(?i)^\s*(?:(?:in|at|level|speaker|command|knowledge|of|spoken|written|and|speak\w*|\pL{1,3})\s*){0,5}$`)
	isLevel   = re(`^.?\s*(?:is|at|skills? (?:is|are|at))\b[^,;]{0,20}$`)
	levelWord = re(`^(?:native|mother tongue|first language|bilingual|[abc][12]|fluent|advanced|excellent|proficient|professional|business|good|very good|strong|conversational|intermediate|basics?|beginner|elementary|level|speaker|fluency|proficiency)$`)
)

// spoken reads how well a text says that languages are known: German → 2 for "German (A2)".
func spoken(text string, claim bool) map[string]int {
	out := map[string]int{}
	for _, line := range regexp.MustCompile(`[\n;]|\.\s`).Split(text, -1) {
		type at struct {
			name     string
			from, to int
		}
		var ls []at
		for i, r := range tongues {
			for _, m := range r.FindAllStringIndex(line, -1) {
				ls = append(ls, at{tongue[i], m[0], m[1]})
			}
		}
		if len(ls) == 0 {
			continue
		}
		sort.Slice(ls, func(i, j int) bool { return ls[i].from < ls[j].from })
		set := func(name string, n int) {
			if claim && n > out[name] || !claim && (out[name] == 0 || n > out[name]) {
				out[name] = n
			}
		}
		taken := map[int]bool{}
		for _, lv := range levels {
			n := lv.own
			if claim {
				n = lv.claims
			}
			for _, m := range lv.word.FindAllStringIndex(line, -1) {
				if taken[m[0]] {
					continue
				}
				taken[m[0]] = true
				before, after := -1, -1
				for i, l := range ls {
					if l.to <= m[0]+1 {
						before = i
					}
					if l.from >= m[1]-1 && after < 0 {
						after = i
					}
				}
				switch {
				case before >= 0 && isLevel.MatchString(line[ls[before].to-1:m[0]]):
					set(ls[before].name, n)
				case after >= 0 && between.MatchString(line[m[1]:max(m[1], ls[after].from)]) && (before < 0 || !strings.Contains("(:–-", lastSign(line[ls[before].to-1:m[0]]))):
					set(ls[after].name, n)
				case before >= 0 && m[0]-ls[before].to < 60:
					set(ls[before].name, n)
				case after >= 0 && ls[after].from-m[1] < 40:
					set(ls[after].name, n)
				}
			}
		}
		if claim {
			for _, l := range ls {
				if workIn.MatchString(line[:l.from] + " ") {
					set(l.name, 4)
				}
			}
		}
	}
	return out
}

// lastSign is the sign that joins a level to the name before it, as in "German (A2" or "German: A2".
func lastSign(s string) string {
	s = strings.TrimSpace(s)
	for i := len(s) - 1; i >= 0; i-- {
		if strings.ContainsRune("(:-", rune(s[i])) {
			return s[i : i+1]
		}
		if s[i] == ',' {
			return "\x00"
		}
	}
	return "\x00"
}

var (
	lowRe    = re(`\b(?:basics?(?: of| in)?|beginner(?:'s)?(?: in| at)?|some|familiar\w* with|elementary|introductory|exposure to)\s+((?:[\pL\d+#./-]+[ ]?){1,4})|((?:[\pL\d+#./-]+ ?){1,2})\((?:[^()]*\b)?(?:basics?|beginner|elementary|familiar)\b`)
	highRe   = re(`\b(?:advanced|expert(?:ise)?(?: in| with| at)?|strong|deep|extensive|excellent|proficien\w*(?: in| with)?|master(?:y of|ed)|fluent in)\s+((?:[\pL\d+#./-]+[ ]?){1,4})|((?:[\pL\d+#./-]+ ?){1,2})\((?:[^()]*\b)?(?:advanced|expert|excellent|proficient|strong)\b`)
	notSkill = map[string]bool{}
)

func init() {
	for _, w := range strings.Fields("knowledge experience skill skills understanding level command working user use background and with for the interest track record") {
		notSkill[stem(w)] = true
	}
}

// graded are the skills a text puts under one of those words.
func graded(r *regexp.Regexp, text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range r.FindAllStringSubmatch(text, -1) {
		what := m[1] + m[2]
		for w := range content(what) {
			if !notSkill[w] {
				out[w] = true
			}
		}
		for t := range match.Terms("Python " + what) { // "R" counts only beside another language
			if t != "python" || match.Terms(what)["python"] {
				out[t] = true
			}
		}
	}
	return out
}

// howWell finds a level that is higher than the one the CV gives.
func (s source) howWell(line string) []Problem {
	var out []Problem
	for name, n := range spoken(line, true) {
		if have, ok := s.speaks[name]; ok && n > have {
			out = append(out, Problem{Token: name, Why: "Your CV gives a lower level for " + name + "."})
		}
	}
	var up []string
	for w := range graded(highRe, line) {
		if s.low[w] && !s.high[w] {
			up = append(up, w)
		}
	}
	if len(up) > 0 {
		sort.Strings(up)
		out = append(out, Problem{Token: asWritten(line, up[0]), Why: "Your CV calls this basic."})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Token < out[j].Token })
	return out
}

var englishWord = regexp.MustCompile(`(?i)\b(?:the|of|to|and|with|my|I|for|our)\b`)

// textIn tells the language of a whole text, also of a short answer on a form.
func textIn(text string) string {
	if l := lang.Of(text); l != "" {
		return l
	}
	return lineIn(text)
}

// lineIn tells the language of one line, also of a short one, by the claim words it holds.
// Lines in English, and those that can't be told, give "".
func lineIn(line string) string {
	if l := lang.Of(line); l != "" {
		if Reads(l) && l != "English" {
			return l
		}
		return ""
	}
	if englishWord.MatchString(line) {
		return ""
	}
	best, n := "", 1
	for l := range glosses {
		_, was := english(line, l)
		if len(was) == 2 && was["i"] == "" && was["my"] == "" {
			continue // two words alone may be a coincidence, unless one of them is "I"
		}
		if len(was) > n || len(was) == n && best != "" && l < best {
			best, n = l, len(was)
		}
	}
	return best
}
