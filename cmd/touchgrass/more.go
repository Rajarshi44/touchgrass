package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/index"
	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/formbench"
)

// cmdDemo opens the dashboard on made-up sample data: no CV, no key, nothing sent.
func cmdDemo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	dir := fs.String("dir", filepath.Join(os.TempDir(), "touchgrass-demo"), "where to put the demo data")
	port := fs.Int("port", 7778, "port to listen on (127.0.0.1 only)")
	noOpen := fs.Bool("no-open", false, "do not open the browser")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ws, err := app.SeedDemo(*dir)
	if err != nil {
		return err
	}
	fmt.Printf("Demo data (all made up) is in %s. Delete that folder when you are done.\n", ws.Root)
	os.Setenv("TOUCHGRASS_HOME", ws.Root)
	ui := []string{"--port", strconv.Itoa(*port)}
	if *noOpen {
		ui = append(ui, "--no-open")
	}
	return cmdUI(ctx, ui)
}

// cmdIndex builds the shared job index from a list of public company boards.
func cmdIndex(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "discover" {
		return cmdIndexDiscover(ctx, args[1:])
	}
	if len(args) == 0 || args[0] != "build" {
		return errors.New("usage: touchgrass index build [--boards file.yml] [--out jobs.json.gz], or touchgrass index discover")
	}
	fs := flag.NewFlagSet("index build", flag.ContinueOnError)
	boardsFile := fs.String("boards", "", "a list of boards to read (default: every board touchgrass knows)")
	out := fs.String("out", "jobs.json.gz", "where to write the index")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	boards, err := index.Boards()
	if *boardsFile != "" {
		var b []byte
		if b, err = os.ReadFile(*boardsFile); err == nil {
			boards, err = index.Parse(b)
		}
	}
	if err != nil {
		return err
	}
	if len(boards) == 0 {
		return errors.New("the list has no boards")
	}
	ix := ats.BuildIndex(ctx, ats.NewClient(60*time.Second), boards, func(done, total int, name string, n int, err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %d/%d %-22s failed: %v\n", done, total, name, err)
			return
		}
		fmt.Fprintf(os.Stderr, "  %d/%d %-22s %d jobs\n", done, total, name, n)
	})
	if ix.Boards == 0 {
		return errors.New("no board could be read; the index was not written")
	}
	if err := ats.SaveIndex(*out, ix); err != nil {
		return err
	}
	st, _ := os.Stat(*out)
	fmt.Printf("%d jobs from %d boards → %s (%d KB)\n", len(ix.Jobs), ix.Boards, *out, st.Size()/1024)
	if n := len(ix.Failed); n > 0 {
		fmt.Printf("%d boards could not be read, for example: %s\n", n, strings.Join(ix.Failed[:min(n, 10)], ", "))
	}
	return nil
}

// cmdIndexDiscover looks for company boards in Common Crawl, keeps those that have
// open jobs now, and writes them to index/boards-found.yml.
func cmdIndexDiscover(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("index discover", flag.ContinueOnError)
	out := fs.String("out", filepath.Join("index", "boards-found.yml"), "where to write the boards")
	crawls := fs.Int("crawls", 2, "how many monthly crawls to look through (1 to 3)")
	lists := fs.Bool("lists", false, "add the boards that the public student job lists link to; keeps the rest of the file")
	add := fs.Bool("add", false, "add the new boards seen by Common Crawl; keeps the rest of the file")
	minutes := fs.Int("minutes", 20, "with --lists or --add: stop checking boards after this long and keep what was found")
	only := fs.String("only", "", "look for the boards of one or more systems (e.g. hrmos,herp) and keep the rest of the file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c := ats.NewClient(60 * time.Second)
	if *lists {
		cand, err := ats.ListBoards(ctx, c)
		if err != nil {
			return err
		}
		return addBoards(ctx, c, cand, *out, *minutes)
	}
	cand, err := ats.CrawlBoards(ctx, c, *crawls, *only, func(m string) { fmt.Fprintln(os.Stderr, "  "+m) })
	if err != nil {
		return err
	}
	if *add {
		if *only == "" { // Workable limits how fast its boards can be read
			cand = slices.DeleteFunc(cand, func(b ats.IndexBoard) bool { return b.ATS == "workable" })
		}
		return addBoards(ctx, c, cand, *out, *minutes)
	}
	fmt.Fprintf(os.Stderr, "Checking %d boards…\n", len(cand))
	ix := ats.BuildIndex(ctx, c, cand, func(done, total int, _ string, _ int, _ error) {
		if done%250 == 0 || done == total {
			fmt.Fprintf(os.Stderr, "  %d/%d\n", done, total)
		}
	})
	names := map[string]string{} // boards with open jobs → company name
	for _, j := range ix.Jobs {
		names[j.Source+"/"+j.Board] = j.Company
	}
	var b strings.Builder
	b.WriteString("# Company boards with open jobs, written by `touchgrass index discover` from Common Crawl's\n# public list of web addresses. Don't edit: add boards by hand to boards.yml.\nboards:\n")
	n := 0
	if old, err := os.ReadFile(*out); err == nil && *only != "" {
		kept, err := index.Parse(old)
		if err != nil {
			return err
		}
		for _, x := range kept {
			if !slices.Contains(strings.Split(*only, ","), x.ATS) {
				fmt.Fprintf(&b, "  - {name: %q, ats: %s, board: %q}\n", x.Name, x.ATS, x.Board)
			}
		}
	}
	for _, x := range cand {
		if name, ok := names[x.ATS+"/"+x.Board]; ok {
			fmt.Fprintf(&b, "  - {name: %q, ats: %s, board: %q}\n", name, x.ATS, x.Board)
			n++
		}
	}
	if n == 0 {
		return errors.New("none of the boards could be read; the list was not written")
	}
	if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d boards with %d open jobs → %s\n", n, len(ix.Jobs), *out)
	return nil
}

// addBoards adds the boards of cand that are new and have open jobs now to the file out, and
// rewrites the page next to it that lists the sources. It never takes a board away, so it can
// run unattended. Boards are checked in random order, so that when the time runs out before
// the end, later runs reach the others.
func addBoards(ctx context.Context, c *ats.Client, cand []ats.IndexBoard, out string, minutes int) error {
	old, err := os.ReadFile(out)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	kept, err := index.Parse(old)
	if err != nil {
		return err
	}
	known, err := index.Boards()
	if err != nil {
		return err
	}
	known = index.Merge(known, kept)
	fresh := index.Merge(known, cand)[len(known):]
	fmt.Fprintf(os.Stderr, "%d boards found, %d of them new. Checking those…\n", len(cand), len(fresh))
	rand.Shuffle(len(fresh), func(i, k int) { fresh[i], fresh[k] = fresh[k], fresh[i] })
	ctx, stop := context.WithTimeout(ctx, time.Duration(minutes)*time.Minute)
	defer stop()
	open := ats.CheckBoards(ctx, c, fresh, func(done, total int) {
		if done%200 == 0 || done == total {
			fmt.Fprintf(os.Stderr, "  %d/%d\n", done, total)
		}
	})
	sort.Slice(fresh, func(i, k int) bool {
		return strings.ToLower(fresh[i].ATS+fresh[i].Board) < strings.ToLower(fresh[k].ATS+fresh[k].Board)
	})
	b := strings.TrimRight(string(old), "\n") + "\n"
	if len(kept) == 0 {
		b = "boards:\n"
	}
	var added []ats.IndexBoard
	for _, x := range fresh {
		if seen := open[strings.ToLower(x.ATS+"/"+x.Board)]; seen.Jobs > 0 {
			if seen.Name != "" {
				x.Name = seen.Name
			}
			b += fmt.Sprintf("  - {name: %q, ats: %s, board: %q}\n", x.Name, x.ATS, x.Board)
			added = append(added, x)
		}
	}
	if len(added) > 0 {
		if err := os.WriteFile(out, []byte(b), 0o644); err != nil {
			return err
		}
		page := index.Page(index.Merge(known, added), added, time.Now().UTC())
		if err := os.WriteFile(filepath.Join(filepath.Dir(out), "README.md"), []byte(page), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("%d new boards with open jobs → %s\n", len(added), out)
	return nil
}

// cmdBench fills the benchmark application forms and prints how many fields came out right.
func cmdBench(ctx context.Context, args []string) error {
	exe := cv.FindBrowser()
	if exe == "" {
		return errors.New("the benchmark needs Chrome, Edge or Chromium installed")
	}
	fmt.Fprintln(os.Stderr, "Filling six application forms served from this computer (about a minute)…")
	sum, err := formbench.Run(ctx, exe, func(r formbench.Result) {
		fmt.Fprintf(os.Stderr, "  %-16s %d of %d fields right\n", r.System, r.Right, r.Fields)
		for _, w := range r.Wrong {
			fmt.Fprintf(os.Stderr, "      %s\n", w)
		}
	})
	if err != nil {
		return err
	}
	fmt.Println(formbench.Table(sum))
	fmt.Println("These forms are models of each system's form, written for this test; they are not the live sites.")
	return nil
}

// cmdEmployers serves the invented employers, so anyone can watch touchgrass apply without
// bothering a real company.
func cmdEmployers(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("practice-companies", flag.ContinueOnError)
	port := fs.Int("port", 8130, "port to listen on (127.0.0.1 only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return fmt.Errorf("port %d is in use: choose another with --port", *port)
	}
	base := "http://" + l.Addr().String()
	fmt.Printf("Twelve invented employers are open at %s\n\n", base)
	for _, c := range formbench.EmployerList {
		fmt.Printf("  %s/%s\n      %s: %s\n", base, c.Slug, c.Name, c.Rule)
	}
	fmt.Println("\nIn touchgrass press Add a job, paste one of these addresses, then apply. Nothing leaves this computer.\nWhat a company received is at its address with /inbox behind it. Ctrl+C closes them all.")
	srv := &http.Server{Handler: formbench.NewEmployers(), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func cmdOutbound(a *app.App, args []string) error {
	if len(args) > 0 && args[0] == "clear" {
		return a.DB.ClearOutbound()
	}
	log, sum := a.Outbound(40)
	if hasFlag(args, "--json") {
		return printJSON(map[string]any{"recent": log, "last_30_days": sum})
	}
	if len(sum) == 0 {
		fmt.Println("Nothing has left this computer yet.")
		return nil
	}
	fmt.Println("Last 30 days, by site:")
	for _, s := range sum {
		fmt.Printf("  %-22s %-40s %5d requests  sent %s  received %s\n", s.Purpose, short(s.Host, 40), s.Count, bytesHuman(s.Sent), bytesHuman(s.Received))
	}
	fmt.Println("\nMost recent:")
	for _, e := range log {
		fmt.Printf("  %s  %-8s %-18s %s%s\n", e.At.Local().Format("2 Jan 15:04:05"), e.Method, e.Purpose, e.Host, short(e.Path, 60))
	}
	fmt.Println("\nOnly where each request went and its size are kept, never its contents. `touchgrass outbound clear` empties the log.")
	return nil
}

func bytesHuman(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func cmdLearn(a *app.App, args []string) error {
	l, moved := a.Relearn()
	if hasFlag(args, "--json") {
		return printJSON(l)
	}
	if l.Weights == nil {
		fmt.Println("Not enough results to learn from yet.")
		fmt.Println(l.Need)
		return nil
	}
	fmt.Printf("Learned from %d scored applications (%d led to an interview).\n\n", l.Outcomes, l.Positives)
	for _, s := range l.Shifts {
		fmt.Printf("  %-22s %4.0f%% → %4.0f%%   (interviews scored %+.2f on this)\n", s.Label, s.From*100, s.To*100, s.Gap)
	}
	if moved > 0 {
		fmt.Printf("\n%d job score%s changed.\n", moved, plural(moved))
	}
	return nil
}

// cmdBest ranks companies by what their postings offer.
func cmdBest(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("best", flag.ContinueOnError)
	must := fs.String("must", "", "factors a company has to state: visa,housing,move,pay,care")
	dig := fs.Bool("dig", false, "search for more companies first")
	n := fs.Int("n", 20, "how many to show")
	asJSON := fs.Bool("json", false, "JSON output")
	var place []string
	for len(args) > 0 { // flags may come before or after the place
		if err := fs.Parse(args); err != nil {
			return err
		}
		if args = fs.Args(); len(args) > 0 {
			place, args = append(place, args[0]), args[1:]
		}
	}
	where := strings.Join(place, " ")
	if *dig {
		var in []string
		if where != "" {
			in = []string{where}
		}
		res, err := a.DigOffers(ctx, in, func(m string) { fmt.Fprintln(os.Stderr, m+"…") })
		if err != nil {
			return err
		}
		for _, e := range res.Errors {
			fmt.Fprintln(os.Stderr, "  ! ", e)
		}
		fmt.Fprintf(os.Stderr, "Read %d postings, %d new jobs matched.\n\n", res.Seen, res.Added)
	}
	cs, err := a.BestCompanies(strings.FieldsFunc(*must, func(r rune) bool { return r == ',' || r == ' ' }), where, *n)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(cs)
	}
	if len(cs) == 0 {
		fmt.Println("No companies yet. Look for some with: touchgrass best --dig")
		return nil
	}
	for _, c := range cs {
		note := ""
		if c.Agency {
			note = "  (recruiter: its client's perks)"
		}
		fmt.Printf("%3d  %s%s  %s\n", c.Score, c.Name, note, strings.Join(c.Places, " · "))
		for _, w := range c.Warnings {
			fmt.Printf("     ! Check carefully: it %s\n", w)
		}
		for _, f := range c.Factors {
			if f.State == "" {
				continue
			}
			quote := f.Note
			if len(f.Proof) > 0 && f.Key != "pay" {
				quote = "\"" + short(f.Proof[0].Quote, 110) + "\""
			}
			fmt.Printf("     %s %-21s %s\n", map[string]string{"yes": "✓", "no": "✗"}[f.State], f.Label, quote)
		}
		for _, j := range c.Jobs {
			fmt.Printf("       %s  %s\n", j.ID[:6], short(j.Title, 70))
		}
	}
	fmt.Println("\nNot listed = not stated, which is not a no.")
	return nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// cmdMemory lists remembered form answers and the questions forms keep asking.
func cmdMemory(a *app.App, args []string) error {
	if len(args) >= 2 && (args[0] == "set" || args[0] == "forget") {
		mem, asks := a.FormMemory()
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 1 {
			return errors.New("usage: touchgrass memory set <number> <answer> | forget <number>")
		}
		var keys []string
		for _, q := range asks {
			keys = append(keys, q.Key)
		}
		for _, m := range mem {
			keys = append(keys, m.Key)
		}
		if n > len(keys) {
			return fmt.Errorf("there is no number %d; run `touchgrass memory`", n)
		}
		answer := ""
		if args[0] == "set" {
			if answer = strings.Join(args[2:], " "); answer == "" {
				return errors.New("usage: touchgrass memory set <number> <answer>")
			}
		}
		return a.SetFormAnswer(keys[n-1], answer)
	}
	mem, asks := a.FormMemory()
	if hasFlag(args, "--json") {
		return printJSON(map[string]any{"remembered": mem, "unanswered": asks})
	}
	n := 0
	if len(asks) > 0 {
		fmt.Println("Questions forms asked that touchgrass could not answer:")
		for _, q := range asks {
			n++
			opts := ""
			if len(q.Options) > 0 {
				opts = "  [" + strings.Join(q.Options, " | ") + "]"
			}
			fmt.Printf("  %2d. %s  (asked %d×)%s\n", n, q.Label, q.Count, opts)
		}
		fmt.Println("  Answer once and every later form gets it: touchgrass memory set <number> <answer>")
	}
	if len(mem) > 0 {
		fmt.Println("\nAnswers touchgrass remembers:")
		for _, m := range mem {
			n++
			fmt.Printf("  %2d. %s → %s  (used %d×)\n", n, m.Label, m.Answer, m.Uses)
		}
		fmt.Println("  Forget one: touchgrass memory forget <number>")
	}
	if n == 0 {
		fmt.Println("Nothing yet. Answers you type on an application are remembered when it is sent.")
	}
	return nil
}

// cmdScoreTop scores the best-matching unscored jobs.
func cmdScoreTop(ctx context.Context, a *app.App, n int) error {
	if n <= 0 {
		n = 10
	}
	left := len(a.Unscored())
	if left == 0 {
		fmt.Println("Every open job is scored.")
		return nil
	}
	if n > left {
		n = left
	}
	fmt.Fprintf(os.Stderr, "Scoring %d of %d unscored jobs, best CV match first…\n", n, left)
	run, err := a.ScoreTop(ctx, n, func(s string) { fmt.Println("  " + s) })
	fmt.Printf("\n%d scored by AI, %d ruled out by the posting's own rules (no AI), %d weak on a quick look, %d failed.\n", run.Scored, run.RuledOut, run.Quick, run.Failed)
	if run.Cost != nil {
		fmt.Printf("AI used: %d tokens, about $%.4f.\n", run.Tokens, *run.Cost)
	} else if run.Tokens > 0 {
		fmt.Printf("AI used: %d tokens. Set ai.price_in_per_million and ai.price_out_per_million in touchgrass.yml to see the cost.\n", run.Tokens)
	}
	return err
}
