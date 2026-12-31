package apply

import (
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/Rajarshi44/touchgrass/internal/places"
)

// foreignCountry finds the country a list names in the language of its page: "Irlanda",
// "Vereinigtes Königreich", "ドイツ".
func foreignCountry(option string) string {
	return countryNames()[strings.ToLower(strings.TrimSpace(option))]
}

// foreignCountryIn finds the one country a question names in another language.
func foreignCountryIn(label string) string {
	low := " " + strings.Join(strings.FieldsFunc(strings.ToLower(label), func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }), " ") + " "
	found := ""
	for name, country := range countryNames() {
		if len(name) < 4 || !strings.Contains(low, " "+name+" ") {
			continue
		}
		if found != "" && found != country {
			return ""
		}
		found = country
	}
	return found
}

var countryNames = sync.OnceValue(func() map[string]string {
	out, twice := map[string]string{}, map[string]bool{}
	english := display.English.Regions()
	for _, l := range []string{"de", "fr", "es", "pt", "pt-PT", "it", "nl", "pl", "sv", "da", "nb", "fi", "cs", "hu", "ro", "el", "tr", "uk", "ru", "ja", "ko", "zh", "ar", "he", "id", "vi", "th"} {
		names := display.Regions(language.MustParse(l))
		if names == nil {
			continue
		}
		for a := 'A'; a <= 'Z'; a++ {
			for b := 'A'; b <= 'Z'; b++ {
				r, err := language.ParseRegion(string(a) + string(b))
				if err != nil || !r.IsCountry() || r.String() != string(a)+string(b) {
					continue
				}
				country, name := places.In(english.Name(r)), strings.ToLower(names.Name(r))
				if country == "" || name == "" {
					continue
				}
				if was, ok := out[name]; ok && was != country {
					twice[name] = true
				}
				out[name] = country
			}
		}
	}
	for name := range twice { // the same word for two countries in two languages settles nothing
		delete(out, name)
	}
	return out
})
