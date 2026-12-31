// Package index holds the lists of public company boards the job index is built from,
// inside the program, so that anyone can build the index without the repository.
package index

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/ats"
	"gopkg.in/yaml.v3"
)

//go:embed boards.yml
var curated []byte

//go:embed boards-found.yml
var found []byte

// Parse reads a board list file.
func Parse(b []byte) ([]ats.IndexBoard, error) {
	var list struct {
		Boards []ats.IndexBoard `yaml:"boards"`
	}
	err := yaml.Unmarshal(b, &list)
	return list.Boards, err
}

// Boards returns every known board: the hand-kept list, then the ones `touchgrass index
// discover` found that are not already in it.
func Boards() ([]ats.IndexBoard, error) {
	out, err := Parse(curated)
	if err != nil {
		return nil, err
	}
	more, err := Parse(found)
	if err != nil {
		return nil, err
	}
	return Merge(out, more), nil
}

// Merge adds the boards of b that a does not have.
func Merge(a, b []ats.IndexBoard) []ats.IndexBoard {
	seen := map[string]bool{}
	var out []ats.IndexBoard
	for _, x := range append(append([]ats.IndexBoard(nil), a...), b...) {
		if k := strings.ToLower(x.ATS + "/" + x.Board); !seen[k] {
			seen[k] = true
			out = append(out, x)
		}
	}
	return out
}

// Page is index/README.md: how many companies are read, on which systems, and the newest ones.
func Page(all, added []ats.IndexBoard, day time.Time) string {
	count := map[string]int{}
	for _, b := range all {
		count[b.ATS]++
	}
	systems := make([]string, 0, len(count))
	for s := range count {
		systems = append(systems, s)
	}
	sort.Slice(systems, func(i, k int) bool {
		if count[systems[i]] != count[systems[k]] {
			return count[systems[i]] > count[systems[k]]
		}
		return systems[i] < systems[k]
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# Where touchgrass looks\n\n**%d company job boards.** This list updates itself: a workflow looks for new companies every day and adds those with open jobs. Last change: %s.\n\n| System | Boards |\n|---|---|\n", len(all), day.Format("2 January 2006"))
	for _, s := range systems {
		fmt.Fprintf(&b, "| %s | %d |\n", s, count[s])
	}
	if len(added) > 0 {
		fmt.Fprintf(&b, "\n## Added last (%d)\n\n", len(added))
		var names []string
		seen := map[string]bool{} // one company can have several boards
		for _, x := range added {
			if name := plain.Replace(x.Name); !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
		b.WriteString(strings.Join(names[:min(len(names), 60)], ", "))
		if n := len(names) - 60; n > 0 {
			fmt.Fprintf(&b, " and %d more", n)
		}
		b.WriteString(".\n")
	}
	b.WriteString("\nThis page and [boards-found.yml](boards-found.yml) are written by `touchgrass index discover`. To add a company yourself, put one line in [boards.yml](boards.yml).\n")
	return b.String()
}

// plain keeps a company's name, which comes from other sites, from acting as Markdown or HTML.
var plain = strings.NewReplacer("[", "", "]", "", "<", "", ">", "", "`", "", "*", "", "_", " ", "|", "", "\n", " ", "\\", "", "://", " ", "@", "", "&", "and")
