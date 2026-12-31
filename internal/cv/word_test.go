package cv

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestWord(t *testing.T) {
	b, err := Word("# Ana <Ruiz> & Co\nana@example.com | [Site](https://example.com/?a=1&b=2)\n\n## Work\n- **Built** a *fast* API with `Go`, 5 * 3 = 15\n---\nPlain line")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	for _, f := range z.File {
		r, _ := f.Open()
		raw, _ := io.ReadAll(r)
		d := xml.NewDecoder(bytes.NewReader(raw))
		for {
			if _, err := d.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s is not valid XML: %v", f.Name, err)
			}
		}
		if f.Name == "word/document.xml" {
			doc = string(raw)
		}
	}
	for _, want := range []string{"Ana &lt;Ruiz&gt; &amp; Co", `w:val="Title"`, `w:val="Heading2"`, `w:val="ListBullet"`, "<w:b/>", "<w:i/>", "<w:hyperlink", "5 * 3 = 15", "Plain line"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(doc, "**") || strings.Contains(doc, "---") {
		t.Error("Markdown marks left in the text")
	}
}
