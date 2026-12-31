package apply

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContactQuestionsInOtherLanguages(t *testing.T) {
	p := Profile{FirstName: "Asha", LastName: "Rao", FullName: "Asha Rao", Email: "a@example.com", Phone: "+91 1", City: "Kolkata", Country: "India", AvailableFrom: "June 2027"}
	ask := func(fs ...Field) []string {
		for i := range fs {
			fs[i].ID = string(rune('a' + i))
			if fs[i].Kind == "" {
				fs[i].Kind = "text"
			}
		}
		var out []string
		for _, a := range Plan(context.Background(), Page{Fields: fs}, p) {
			out = append(out, a.Answer)
		}
		return out
	}
	for _, c := range []struct {
		labels, want []string
	}{
		{[]string{"Volledige naam *", "Telefoonnummer *", "E-mailadres"}, []string{"Asha Rao", "+91 1", "a@example.com"}},
		{[]string{"Vorname*", "Nachname (Pflichtfeld)", "Wohnort"}, []string{"Asha", "Rao", "Kolkata"}},
		{[]string{"Prénom", "Nom", "Téléphone"}, []string{"Asha", "Rao", "+91 1"}},
		{[]string{"Nombre", "Correo electrónico"}, []string{"Asha Rao", "a@example.com"}},
		{[]string{"Nombre", "Apellidos"}, []string{"Asha", "Rao"}},
		{[]string{"Frühestmöglicher Eintrittstermin", "入社可能日 必須"}, []string{"June 2027", "June 2027"}},
		{[]string{"氏名 必須", "電話番号"}, []string{"Asha Rao", "+91 1"}},
		{[]string{"Naam van je huidige werkgever", "Nom de votre responsable", "Name des Unternehmens"}, []string{"", "", ""}},
	} {
		var fs []Field
		for _, l := range c.labels {
			fs = append(fs, Field{Label: l})
		}
		for i, got := range ask(fs...) {
			if got != c.want[i] {
				t.Errorf("%s: %q, want %q", c.labels[i], got, c.want[i])
			}
		}
	}
	if got := ask(Field{Label: "Koko nimi", Auto: "name"}, Field{Label: "Emergency contact", Auto: "tel"}); got[0] != "Asha Rao" || got[1] != "" {
		t.Errorf("autocomplete: %v", got)
	}
}

// What the small print says about files is checked before anything is sent.
func TestFileRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cv.pdf")
	if err := os.WriteFile(path, make([]byte, 60<<10), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		accept, label, hint, says string
	}{
		{".pdf", "CV", "PDF only, 20 KB at most", "at most 20 KB"},
		{".pdf", "CV", "PDF, max. 5 MB", ""},
		{".pdf,.docx", "Lebenslauf (max. 0,05 MB)", "", "at most 0,05 MB"},
		{".doc,.docx", "CV", "", "only .doc, .docx"},
		{"application/pdf", "CV", "", ""},
		{"", "CV", "", ""},
	} {
		got := tooLong(Field{Kind: "file", Accept: c.accept, Label: c.label, Hint: c.hint}, path)
		if (c.says == "") != (got == "") || !strings.Contains(got, c.says) {
			t.Errorf("%+v: %q", c, got)
		}
	}
}
