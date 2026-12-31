// Package places knows the world's countries: their codes, the names people write them
// by, and their main hiring cities. Every part of touchgrass that has to recognise a
// place uses this one table.
package places

import (
	"regexp"
	"slices"
	"strings"
)

// Each line: code | name, other names | cities. Cities that share a name with a
// better-known place elsewhere are left out.
const table = `
ad|Andorra|
ae|United Arab Emirates, UAE, U.A.E., Emirates|dubai, abu dhabi, sharjah
af|Afghanistan|kabul
ag|Antigua and Barbuda|
al|Albania|tirana
am|Armenia|yerevan
ao|Angola|luanda
ar|Argentina|buenos aires, rosario, mendoza
at|Austria, Österreich|vienna, wien, graz, linz, salzburg, innsbruck
au|Australia|sydney, melbourne, brisbane, perth, adelaide, canberra, gold coast, new south wales, queensland, tasmania
az|Azerbaijan|baku
ba|Bosnia and Herzegovina, Bosnia|sarajevo, banja luka
bb|Barbados|bridgetown
bd|Bangladesh|dhaka, chittagong, chattogram, sylhet
be|Belgium, Belgique, België|brussels, bruxelles, antwerp, ghent, leuven
bf|Burkina Faso|ouagadougou
bg|Bulgaria|sofia, plovdiv, varna
bh|Bahrain|manama
bi|Burundi|bujumbura
bj|Benin|cotonou
bn|Brunei|bandar seri begawan
bo|Bolivia|la paz, santa cruz de la sierra
br|Brazil, Brasil|são paulo, sao paulo, rio de janeiro, belo horizonte, curitiba, porto alegre, brasília, brasilia, florianópolis, florianopolis, recife, campinas
bs|Bahamas|nassau
bt|Bhutan|thimphu
bw|Botswana|gaborone
by|Belarus|minsk
bz|Belize|
ca|Canada|toronto, vancouver, montreal, montréal, ottawa, waterloo, calgary, edmonton, winnipeg, mississauga, quebec, ontario, british columbia, alberta, québec, manitoba, saskatchewan, nova scotia, new brunswick
cd|DR Congo, Democratic Republic of the Congo, Democratic Republic of Congo|kinshasa, lubumbashi
cf|Central African Republic|bangui
cg|Republic of the Congo, Congo|brazzaville
ch|Switzerland, Schweiz, Suisse|zurich, zürich, geneva, genève, basel, lausanne, bern, zug
ci|Ivory Coast, Côte d'Ivoire, Cote d'Ivoire|abidjan
cl|Chile|valparaíso, valparaiso, concepción
cm|Cameroon|douala, yaoundé, yaounde
cn|China|beijing, shanghai, shenzhen, guangzhou, hangzhou, chengdu, suzhou, nanjing, wuhan
co|Colombia|bogotá, bogota, medellín, medellin, cali, barranquilla
cr|Costa Rica|heredia
cu|Cuba|havana
cv|Cape Verde, Cabo Verde|praia
cy|Cyprus|nicosia, limassol, larnaca
cz|Czechia, Czech Republic|prague, praha, brno, ostrava
de|Germany, Deutschland|berlin, munich, münchen, hamburg, frankfurt, cologne, köln, stuttgart, düsseldorf, dusseldorf, leipzig, dresden, nuremberg, karlsruhe, frankfurt am main, münster, braunschweig
dj|Djibouti|
dk|Denmark, Danmark|copenhagen, københavn, aarhus, odense, aalborg
do|Dominican Republic|santo domingo
dz|Algeria|algiers, oran
ec|Ecuador|quito, guayaquil, cuenca
ee|Estonia|tallinn, tartu
eg|Egypt|cairo, giza
er|Eritrea|asmara
es|Spain, España|madrid, barcelona, málaga, malaga, seville, sevilla, bilbao, zaragoza
et|Ethiopia|addis ababa
fi|Finland, Suomi|helsinki, espoo, tampere, turku, oulu
fj|Fiji|suva
fr|France|paris, lyon, toulouse, nantes, bordeaux, lille, marseille, grenoble, montpellier, sophia antipolis
ga|Gabon|libreville
gb|United Kingdom, UK, U.K., GBR, Great Britain, Britain, England, Scotland, Wales, Northern Ireland|london, manchester, edinburgh, glasgow, bristol, leeds, belfast, cardiff, sheffield, liverpool, cambridge, oxford
ge|Georgia|tbilisi, batumi
gh|Ghana|accra, kumasi
gm|Gambia|banjul
gn|Guinea|conakry
gr|Greece|athens, thessaloniki
gt|Guatemala|guatemala city
gy|Guyana|
hk|Hong Kong|kowloon
hn|Honduras|tegucigalpa, san pedro sula
hr|Croatia, Hrvatska|zagreb, rijeka
ht|Haiti|port-au-prince
hu|Hungary|budapest, debrecen, szeged
id|Indonesia|jakarta, bandung, surabaya, yogyakarta, denpasar
ie|Ireland, Republic of Ireland|dublin, galway, limerick, cork
il|Israel|tel aviv, haifa, jerusalem, herzliya
in|India|bengaluru, bangalore, hyderabad, pune, mumbai, new delhi, delhi, gurugram, gurgaon, noida, chennai, kolkata, ahmedabad, kochi, jaipur, chandigarh, indore, coimbatore, thiruvananthapuram, bhubaneswar
iq|Iraq|baghdad, erbil, basra
ir|Iran|tehran
is|Iceland|reykjavik, reykjavík
it|Italy, Italia|rome, roma, milan, milano, turin, torino, bologna, florence, naples, padova
jm|Jamaica|kingston
jo|Jordan|amman
jp|Japan|tokyo, osaka, kyoto, yokohama, fukuoka, nagoya
ke|Kenya|nairobi, mombasa
kg|Kyrgyzstan|bishkek
kh|Cambodia|phnom penh
kr|South Korea, Korea, Republic of Korea|seoul, busan, pangyo, incheon
kw|Kuwait|kuwait city
kz|Kazakhstan|almaty, astana
la|Laos|vientiane
lb|Lebanon|beirut
li|Liechtenstein|vaduz
lk|Sri Lanka|colombo, kandy
lr|Liberia|monrovia
ls|Lesotho|maseru
lt|Lithuania|vilnius, kaunas
lu|Luxembourg|
lv|Latvia|riga
ly|Libya|tripoli, benghazi
ma|Morocco, Maroc|casablanca, rabat, marrakech, tangier
mc|Monaco|
md|Moldova|chisinau, chișinău
me|Montenegro|podgorica
mg|Madagascar|antananarivo
mk|North Macedonia, Macedonia|skopje
ml|Mali|bamako
mm|Myanmar, Burma|yangon, mandalay
mn|Mongolia|ulaanbaatar
mo|Macau, Macao|
mr|Mauritania|nouakchott
mt|Malta|valletta, sliema, st. julian's
mu|Mauritius|port louis, ebene
mv|Maldives|
mw|Malawi|lilongwe, blantyre
mx|Mexico, México|mexico city, ciudad de méxico, cdmx, guadalajara, monterrey, querétaro, queretaro, tijuana
my|Malaysia|kuala lumpur, penang, petaling jaya, cyberjaya, johor bahru, selangor
mz|Mozambique|maputo
na|Namibia|windhoek
ne|Niger|niamey
ng|Nigeria|lagos, abuja, ibadan, port harcourt, kano
ni|Nicaragua|managua
nl|Netherlands, The Netherlands, Nederland, Holland|amsterdam, rotterdam, utrecht, eindhoven, the hague, den haag, delft, groningen
no|Norway, Norge|oslo, bergen, trondheim, stavanger
np|Nepal|kathmandu, pokhara, lalitpur
nz|New Zealand, Aotearoa|auckland, christchurch, wellington
om|Oman|muscat
pa|Panama, Panamá|panama city
pe|Peru, Perú|lima, arequipa
pg|Papua New Guinea|port moresby
ph|Philippines, Pilipinas|manila, makati, taguig, quezon city, cebu, davao, pasig
pk|Pakistan|karachi, lahore, islamabad, rawalpindi, faisalabad, peshawar
pl|Poland, Polska|warsaw, warszawa, krakow, kraków, wroclaw, wrocław, gdansk, gdańsk, poznan, poznań, katowice, łódź, lodz
pr|Puerto Rico|
ps|Palestine|ramallah, gaza, nablus
pt|Portugal|lisbon, lisboa, porto, braga, coimbra, aveiro
py|Paraguay|asunción, asuncion
qa|Qatar|doha
ro|Romania, România|bucharest, bucurești, cluj-napoca, cluj, timisoara, timișoara, iasi, iași, brasov
rs|Serbia, Srbija|belgrade, beograd, novi sad
ru|Russia, Russian Federation|moscow, saint petersburg, novosibirsk, kazan
rw|Rwanda|kigali
sa|Saudi Arabia, KSA|riyadh, jeddah, dammam, khobar
sc|Seychelles|
sd|Sudan|khartoum
se|Sweden, Sverige|stockholm, gothenburg, göteborg, malmö, malmo, uppsala, linköping, lund
sg|Singapore|
si|Slovenia|ljubljana, maribor
sk|Slovakia|bratislava, košice, kosice
sl|Sierra Leone|freetown
sn|Senegal|dakar
so|Somalia|mogadishu
sr|Suriname|paramaribo
ss|South Sudan|juba
sv|El Salvador|san salvador
sy|Syria|damascus, aleppo
sz|Eswatini, Swaziland|mbabane
td|Chad|n'djamena
tg|Togo|lomé, lome
th|Thailand|bangkok, chiang mai, phuket
tj|Tajikistan|dushanbe
tl|Timor-Leste, East Timor|dili
tm|Turkmenistan|ashgabat
tn|Tunisia, Tunisie|tunis, sfax, sousse
tr|Türkiye, Turkey|istanbul, ankara, izmir, antalya, bursa
tt|Trinidad and Tobago|port of spain
tw|Taiwan|taipei, hsinchu, taichung, kaohsiung
tz|Tanzania|dar es salaam, dodoma, arusha
ua|Ukraine|kyiv, kiev, lviv, kharkiv, odesa, dnipro
ug|Uganda|kampala
us|United States, United States of America, USA, U.S.A., U.S., America|new york, san francisco, seattle, austin, boston, chicago, los angeles, denver, atlanta, dallas, houston, san diego, san jose, washington dc, philadelphia, miami, california, texas, new jersey, massachusetts, new york city, nyc, bay area, palo alto, mountain view, sunnyvale, menlo park, santa clara, cupertino, redmond, bellevue, pittsburgh, salt lake city, phoenix, minneapolis, detroit, nashville, raleigh, charlotte, honolulu, washington d.c., washington d.c, alabama, alaska, arizona, arkansas, colorado, connecticut, delaware, florida, hawaii, idaho, illinois, indiana, iowa, kansas, kentucky, louisiana, maine, maryland, michigan, minnesota, mississippi, missouri, montana, nebraska, nevada, new hampshire, north carolina, north dakota, ohio, oklahoma, oregon, pennsylvania, rhode island, south carolina, south dakota, tennessee, utah, vermont, virginia, washington, west virginia, wisconsin, wyoming
uy|Uruguay|montevideo
uz|Uzbekistan|tashkent, samarkand
ve|Venezuela|caracas
vn|Vietnam, Viet Nam|ho chi minh city, hồ chí minh, hanoi, hà nội, ha noi, da nang, đà nẵng
xk|Kosovo|pristina, prishtina
ye|Yemen|sanaa, aden
za|South Africa|johannesburg, cape town, pretoria, durban, stellenbosch, sandton
zm|Zambia|lusaka
zw|Zimbabwe|harare, bulawayo
`

// regions list countries biggest job market first, since some sources search only a few.
var regions = map[string]string{
	"europe":         "de gb fr nl es pl it ie se ch pt be at dk no fi cz ro hu gr bg hr sk si lt lv ee lu cy mt ua rs is al ba md me mk xk by",
	"european union": "de fr nl es pl it ie se pt be at dk fi cz ro hu gr bg hr sk si lt lv ee lu cy mt",
	"nordics":        "se dk no fi is",
	"north america":  "us ca mx",
	"latin america":  "br mx ar cl co pe cr uy ec do gt pa bo py ve sv hn ni",
	"south america":  "br ar cl co pe uy ec bo py ve",
	"asia":           "in jp sg cn kr id my ph vn th hk tw pk bd lk np kz uz mm kh la mn",
	"southeast asia": "sg id my ph vn th mm kh la bn",
	"asia pacific":   "in jp au sg cn kr id my ph vn th hk tw nz pk bd lk np",
	"middle east":    "ae sa il qa kw bh om jo lb iq eg tr",
	"africa":         "za ng eg ke ma gh tn et ug rw tz sn ci cm dz zm zw mu",
	"oceania":        "au nz fj pg",
}

var regionNames = map[string]string{"eu": "european union", "e.u.": "european union", "eea": "european union", "emea": "europe",
	"latam": "latin america", "apac": "asia pacific", "asia-pacific": "asia pacific", "sea": "southeast asia", "mena": "middle east",
	"scandinavia": "nordics", "gulf": "middle east", "gcc": "middle east"}

type country struct {
	code, name    string
	names, cities []string // lower case; names[0] is name
}

var (
	countries []country
	byCode    = map[string]*country{}
	byName    = map[string]*country{}
	byCity    = map[string]*country{}
)

func init() {
	list := func(s string) (out []string) {
		for _, x := range strings.Split(s, ",") {
			if x = strings.ToLower(strings.TrimSpace(x)); x != "" {
				out = append(out, x)
			}
		}
		return
	}
	lines := strings.Split(strings.TrimSpace(table), "\n")
	countries = make([]country, 0, len(lines))
	for _, l := range lines {
		f := strings.Split(l, "|")
		name, _, _ := strings.Cut(f[1], ",")
		countries = append(countries, country{code: f[0], name: name, names: list(f[1]), cities: list(f[2])})
	}
	for i := range countries {
		c := &countries[i]
		byCode[c.code] = c
		for _, n := range c.names {
			byName[n] = c
		}
		for _, n := range c.cities {
			byCity[n] = c
		}
	}
	byName["us"] = byCode["us"]
}

// Name is a country's English name, or "" for an unknown code.
func Name(code string) string {
	if c := byCode[strings.ToLower(code)]; c != nil {
		return c.name
	}
	return ""
}

func region(name string) []string {
	if r, ok := regionNames[name]; ok {
		name = r
	}
	return strings.Fields(regions[name])
}

// Codes turns places the user typed ("Lagos, Nigeria", "Berlin", "Europe") into country
// codes, in the order given. "Remote" and unknown places give none.
func Codes(places ...string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(codes ...string) {
		for _, c := range codes {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	for _, p := range places {
		parts := strings.Split(strings.ToLower(p), ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		found := false
		for i := len(parts) - 1; i >= 0 && !found; i-- { // the country comes last: "London, Ontario, Canada"
			c := byName[parts[i]]
			if c == nil || c.code == "ge" && i > 0 && byCity[parts[0]] != c { // "Atlanta, Georgia" is the state
				continue
			}
			add(c.code)
			found = true
		}
		for i := len(parts) - 1; i >= 0 && !found; i-- { // "Paris, Texas" is in Texas
			if c := byCity[parts[i]]; c != nil {
				add(c.code)
				found = true
			}
		}
		for _, part := range parts {
			if r := region(part); r != nil && !found {
				add(r...)
				found = true
			}
		}
	}
	return out
}

// Terms lists what a posting's location may say when it is in the wanted place: a
// country's names and cities, or those of every country in a region. Unknown = nil.
func Terms(place string) []string {
	place = strings.ToLower(strings.TrimSpace(place))
	if c := byName[place]; c != nil {
		return append(append([]string(nil), c.names...), c.cities...)
	}
	r := region(place)
	if r == nil {
		return nil
	}
	out := []string{place}
	for short, full := range regionNames { // "EMEA" also satisfies "Europe"
		if full == place || full == regionNames[place] || short == place {
			out = append(out, short, full)
		}
	}
	for _, code := range r {
		out = append(append(out, byCode[code].names...), byCode[code].cities...)
	}
	return out
}

var (
	separators = regexp.MustCompile(`[^\p{L}\p{N}.'-]+`)
	usWord     = regexp.MustCompile(`\bUS\b|\bU\.S\.`) // capitals only: "tell us" is not a country
	usState    = regexp.MustCompile(`(?i)\bnew (mexico|jersey)\b|\b(atlanta|savannah|augusta|athens|alpharetta), georgia\b|\bgeorgia, (usa?|united states)\b`)
)

// In finds the country a sentence or location names (not guessed from a city), as its
// lower-case English name; the first one named wins. "european union" counts too.
func In(s string) string {
	low := " " + strings.ToLower(separators.ReplaceAllString(usState.ReplaceAllString(s, " USA "), " ")) + " "
	low = strings.ReplaceAll(low, ". ", " . ") // a full stop ends a word, but "u.s." keeps its dots
	best, at, size := "", len(low)+1, 0
	try := func(word, name string) {
		i := strings.Index(low, " "+word+" ")
		if i < 0 {
			i = strings.Index(low, " "+strings.TrimSuffix(word, ".")+" . ")
			if i < 0 {
				return
			}
		}
		if i < at || i == at && len(word) > size { // "south sudan" over "sudan"
			best, at, size = name, i, len(word)
		}
	}
	for i := range countries {
		for _, n := range countries[i].names {
			try(n, countries[i].names[0])
		}
	}
	for _, n := range []string{"european union", "eu", "eea"} {
		try(n, "european union")
	}
	if usWord.MatchString(s) {
		try("us", "united states")
	}
	return best
}

// Covers reports whether a permission for one place ("Germany", "EU") holds in a
// country, both as In names them.
func Covers(permit, country string) bool {
	p := In(permit)
	if p == "" {
		if c := Codes(permit); len(c) == 1 { // only a city given: "Berlin"
			p = byCode[c[0]].names[0]
		}
	}
	if p == "" || country == "" {
		return p == "" && country != "" && strings.EqualFold(strings.TrimSpace(permit), country)
	}
	if p == country {
		return true
	}
	c := byName[country]
	return p == "european union" && c != nil && strings.Contains(" "+regions[p]+" ", " "+c.code+" ")
}

// Of is the country a posting's location is in, guessed from its cities and US or
// Canadian state codes when no country is named: lower-case English name, or "".
// Of several places it is the first one known.
func Of(location string) string {
	if all := All(location); len(all) > 0 {
		return all[0]
	}
	return ""
}

// All lists the countries of a location that names several places: "London, UK · Paris"
// is in two. Places it does not know are left out.
func All(location string) []string {
	var out []string
	for _, part := range severalPlaces.Split(location, -1) {
		if c := one(part); c != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

func one(place string) string {
	m := stateEnd.FindStringSubmatch(place)
	if m != nil { // before country names: "Macedonia, OH" and "Lebanon, PA" are towns
		city := byCity[strings.ToLower(strings.TrimSpace(place[:strings.Index(place, ",")]))]
		switch {
		case city != nil && city.code == strings.ToLower(m[1]): // "Berlin, DE", "Pune, IN"
			return city.names[0]
		case strings.Contains(" ON QC BC AB MB SK NS NB NL PE ", " "+m[1]+" "):
			return "canada"
		}
		if c := In(place[strings.Index(place, ","):]); c != "" { // "Fortaleza, CE, Brazil"
			return c
		}
		return "united states"
	}
	if c := In(place); c != "" {
		return c
	}
	if usShort.MatchString(place) {
		return "united states"
	}
	if strings.HasPrefix(place, "UK-") {
		return "united kingdom"
	}
	try := func(s string) string {
		s = strings.Trim(strings.Join(strings.Fields(officeWords.ReplaceAllString(s, " ")), " "), " ,.-")
		if cc := Codes(s); len(cc) == 1 {
			return byCode[cc[0]].names[0]
		}
		return ""
	}
	if c := try(place); c != "" {
		return c
	}
	for _, part := range innerParts.Split(place, -1) { // "Hybrid - San Francisco", "On-site (Pune)"
		if c := try(part); c != "" {
			return c
		}
	}
	return ""
}

var (
	severalPlaces = regexp.MustCompile(`[·;|/\n]|\s(?:or|OR)\s`)
	innerParts    = regexp.MustCompile(`[()]|\s?-\s?|,`)
	officeWords   = regexp.MustCompile(`(?i)\b(offices?|hq|headquarters|on-?site|hybrid|remote|greater|metropolitan|metro|area|region|full-time|in)\b`)
	usShort       = regexp.MustCompile(`^US[-A]|\b(NYC|SF|LA)\b`) // capitals only
)

var stateEnd = regexp.MustCompile(`,\s*(A[BKLRZ]|BC|C[AOT]|D[CE]|FL|GA|HI|I[ADLN]|K[SY]|LA|M[ABDEINOST]|N[BCDEHJLMSVY]|O[HKNR]|P[AE]|QC|RI|S[CDK]|T[NX]|UT|V[AT]|W[AIVY])\b`)

// Title is a country's name as people write it: "united states" → "United States".
func Title(country string) string {
	if c := byName[country]; c != nil {
		return c.name
	}
	return country
}
