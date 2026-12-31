package write

import (
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/store"
)

// How the user wants letters to read goes into letters, and only there.
func TestLettersFollowTheUser(t *testing.T) {
	s := config.Settings{Writing: config.Writing{Letters: "Tone: Warm.", Avoid: "synergy", Stories: []config.Story{{Did: "Moved the night desk", Hard: "no staff", Result: "waits fell by half"}, {}}}}
	for _, c := range []struct {
		kind string
		want bool
	}{{"cover", true}, {"cv", false}} {
		k, _ := KindByKey(c.kind)
		_, user := Prompt(k, store.Job{Company: "Acme", Title: "Nurse"}, "# A", s, "", "", "")
		for _, part := range []string{"Tone: Warm.", "synergy", "Moved the night desk", "waits fell by half"} {
			if strings.Contains(user, part) != c.want {
				t.Errorf("%s: %q wanted %v", c.kind, part, c.want)
			}
		}
	}
}
