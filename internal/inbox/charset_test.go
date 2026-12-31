package inbox

import "testing"

func TestCharsets(t *testing.T) {
	for _, c := range []struct{ charset, raw, want string }{
		{"ISO-2022-JP", "\x1b$BA*9M7k2L\x1b(B", "選考結果"},
		{"Shift_JIS", "\x91I\x8dl\x8c\x8b\x89\xca", "選考結果"},
		{"iso-8859-1", "M\xfcller", "Müller"},
		{"iso-8859-1", "Müller", "Müller"}, // labelled wrongly
		{"windows-1251", "\xcf\xf0\xe8\xe2\xe5\xf2", "Привет"},
		{"utf-8", "Müller", "Müller"},
		{"x-unheard-of", "plain words", "plain words"},
	} {
		if got := decodeCharset(c.charset, []byte(c.raw)); got != c.want {
			t.Errorf("%s: %q, want %q", c.charset, got, c.want)
		}
	}
	for _, n := range []string{"Sent", "INBOX.Sent", "Sent Items", "Gesendet", "Gesendete Elemente", "&AMk-l&AOk-ments envoy&AOk-s", "Elementos enviados", "Posta inviata", "Verzonden items"} {
		if !sentNames.MatchString(n) {
			t.Errorf("%q is a folder of sent mail", n)
		}
	}
	for _, n := range []string{"INBOX", "Presents", "Drafts", "Consent"} {
		if sentNames.MatchString(n) {
			t.Errorf("%q is not a folder of sent mail", n)
		}
	}
}
