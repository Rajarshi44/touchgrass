package textutil

import "testing"

func TestHTMLToText(t *testing.T) {
	cases := map[string]string{
		"<p>Hello <b>world</b></p><p>Next</p>":          "Hello world\n\nNext",
		"<ul><li>One</li><li>Two</li></ul>":             "- One\n- Two",
		"<div>Keep<script>alert(1)</script> this</div>": "Keep this",
		"&lt;p&gt;Escaped &amp;amp; fine&lt;/p&gt;":     "Escaped & fine",
		"Plain &amp; simple":                            "Plain & simple",
	}
	for in, want := range cases {
		if got := HTMLToText(in); got != want {
			t.Errorf("HTMLToText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSlug(t *testing.T) {
	if s := Slug("Acme, Inc. — Senior SWE (Remote)"); s != "acme-inc-senior-swe-remote" {
		t.Fatal(s)
	}
}
