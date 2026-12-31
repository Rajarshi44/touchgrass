package apply

import (
	"regexp"
	"strings"
)

// Contact questions in other languages. A label must be exactly one of these, so a longer
// question that only mentions a name or a phone is never answered by mistake.
var otherWords = func() map[string]string {
	m := map[string]string{}
	for key, words := range map[string]string{
		"full_name": "nimi|koko nimi|jméno a příjmení|meno a priezvisko|teljes név|név|nume și prenume|ad soyad|adı soyadı|volledige naam|naam|vollständiger name|name, vorname|vor- und nachname|vor- und zuname|nom complet|nom et prénom|prénom et nom|nombre completo|nombre y apellido|nombre y apellidos|" +
			"nome completo|nome e cognome|nome e sobrenome|fullständigt namn|namn|fullt navn|navn|fulde navn|för- och efternamn|for- og etternavn|imię i nazwisko|氏名|お名前|名前|姓名|이름|성명",
		"first_name": "etunimi|jméno|křestní jméno|keresztnév|prenume|ad|tên|voornaam|vorname|vornamen|rufname|prénom|prénoms|nombre|nombres|nome|förnamn|fornavn|imię|名|이름(명)",
		"last_name":  "sukunimi|příjmení|priezvisko|vezetéknév|nume|nume de familie|soyad|soyadı|họ|achternaam|familienaam|nachname|familienname|zuname|nom|nom de famille|apellido|apellidos|primer apellido|cognome|sobrenome|apelido|efternamn|etternavn|efternavn|nazwisko|姓|성",
		"email": "sähköposti|sähköpostiosoite|e-mailadres|e-mail-adresse|email-adresse|emailadresse|adresse e-mail|adresse email|adresse mail|adresse électronique|courriel|adresse de courriel|correo|correo electrónico|dirección de correo electrónico|" +
			"indirizzo e-mail|indirizzo email|endereço de e-mail|e-postadress|e-post|epost|e-postadresse|adres e-mail|メールアドレス|メール|邮箱|电子邮箱|电子邮件|이메일",
		"phone": "telefoon|telefoonnummer|mobiel nummer|mobiele nummer|telefon|telefonnummer|handynummer|mobilnummer|rufnummer|téléphone|numéro de téléphone|téléphone portable|téléphone mobile|teléfono|" +
			"número de teléfono|teléfono móvil|móvil|celular|telefono|numero di telefono|cellulare|telefone|número de telefone|telemóvel|mobilnummer|telefonnummer|mobiltelefon|numer telefonu|電話番号|携帯電話番号|手机|手机号|手机号码|电话|联系电话|전화번호|휴대폰 번호|연락처",
		"city": "kaupunki|kotipaikkakunta|paikkakunta|město|mesto|város|localitate|oraș|şehir|şehir|poststed|postort|localidade|localidade de residência|cidade de residência|ciudad de residencia|localidad|località|città di residenza|comune di residenza|miejscowość|miejsce zamieszkania|miasto zamieszkania|stadt / ort|bostadsort|居住地|woonplaats|stad|wohnort|stadt|ville|ville de résidence|ciudad|città|cidade|ort|bostadsort|by|sted|miasto|城市|所在城市|도시",
		"start": "eintrittsdatum|eintrittstermin|frühestmöglicher eintrittstermin|frühestes eintrittsdatum|frühester eintrittstermin|startdatum|möglicher starttermin|verfügbar ab|beschikbaar vanaf|date de début|date de disponibilité|disponible à partir du|" +
			"fecha de inicio|fecha de incorporación|disponible desde|data di inizio|disponibile da|data de início|disponível a partir de|tillträdesdatum|tiltredelse|入社可能日|入社希望日|到岗时间|입사 가능일",
		"country": "maa|země|krajina|ország|țara|ülke|wohnsitzland|land van verblijf|país de residência|país de residencia|paese di residenza|kraj zamieszkania|bostadsland|bopælsland|bostedsland|居住国|land|pays|pays de résidence|país|paese|nazione|kraj|国|国家|국가",
	} {
		for _, w := range strings.Split(words, "|") {
			m[w] = key
		}
	}
	return m
}()

// In these a lone word is the whole name on one form and the first name on the next.
var eitherName = map[string]bool{"nombre": true, "nome": true, "이름": true, "nom": true, "nume": true, "név": true, "jméno": true, "ad": true}

var (
	labelTail = regexp.MustCompile(`(?i)[\s*✱:：]+$|\s*[(（](required|optional|verplicht|optioneel|pflichtfeld|erforderlich|optional|obligatoire|facultatif|obligatorio|opcional|obbligatorio|obrigatório|obligatoriskt|obligatorisk|wymagane|必須|任意|必填|필수)[)）]\s*$|\s*(必須|必填|필수|任意|选填)$`)
	autoKeys  = map[string]string{"name": "full_name", "given-name": "first_name", "family-name": "last_name", "email": "email", "tel": "phone", "address-level2": "city", "country-name": "country"}
)

func plainLabel(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for {
		t := labelTail.ReplaceAllString(s, "")
		if t == s {
			return s
		}
		s = t
	}
}

var (
	placePart = regexp.MustCompile(`^(?:lokalizacja|location|standort|wohnort|ort|lieu|localisation|ubicación|localização|località|locatie|adresse|adres|adress|sted|plats) ?[(（:/-] ?([\p{L} ]+?)[)）]?$`)
	// Mr or Ms: a question about gender in other words
	titles = regexp.MustCompile(`^(anrede|geschlecht|salutation|civilité|sexe|genre|sexo|género|tratamiento|tratamento|sesso|titolo di cortesia|aanhef|geslacht|płeć|kön|kjønn|køn|sukupuoli|pohlaví|cinsiyet|性別|성별|mr\.?|mrs\.?|ms\.?)$`)
)

// contactKey says which contact fact a field asks for when its label is in another language,
// or when the page itself tells browsers what belongs there (autocomplete).
func contactKey(f Field) string {
	switch f.Kind {
	case "text", "email", "tel", "select", "combobox", "radio":
	default:
		return ""
	}
	l := plainLabel(f.Label)
	if m := placePart.FindStringSubmatch(l); m != nil { // "Lokalizacja (Kraj)", "Standort (Stadt)"
		if k := map[string]string{"country": "country", "city": "city", "town": "city"}[firstNon(otherWords[m[1]], m[1])]; k != "" {
			return k
		}
	}
	if coded(f.Options) { // "Prefix: Germany (+49), India (+91), …"
		return "country"
	}
	if f.Kind != "text" && f.Kind != "email" && f.Kind != "tel" {
		if titles.MatchString(l) || len(f.Options) > 0 && titles.MatchString(plainLabel(f.Options[len(f.Options)-1])) {
			return "eeo"
		}
	}
	if k := otherWords[l]; k != "" {
		return k
	}
	if !someoneElse.MatchString(f.Label) {
		return autoKeys[f.Auto]
	}
	return ""
}

// settleNames decides what a lone "Nombre" or "Nom" means from the fields beside it.
func settleNames(as []Answer) {
	has := map[string]int{}
	for _, a := range as {
		has[a.Key]++
	}
	for i := range as {
		if eitherName[plainLabel(as[i].Label)] && (as[i].Key == "first_name" && has["last_name"] == 0 || as[i].Key == "last_name" && has["first_name"] == 0) {
			as[i].Key = "full_name"
		}
	}
}
