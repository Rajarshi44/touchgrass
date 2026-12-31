// Command touchgrass is a local, private, AI-assisted job search that keeps you sane.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/ats"
	"github.com/Rajarshi44/touchgrass/internal/backup"
	"github.com/Rajarshi44/touchgrass/internal/config"
	"github.com/Rajarshi44/touchgrass/internal/mcpserver"
	"github.com/Rajarshi44/touchgrass/internal/scan"
	"github.com/Rajarshi44/touchgrass/internal/server"
	"github.com/Rajarshi44/touchgrass/internal/store"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
	"github.com/Rajarshi44/touchgrass/internal/write"
)

const usage = `touchgrass — find jobs, score them against your CV, apply well, and stay sane.

Start:
  touchgrass                        open the dashboard; the first time it creates your workspace (~/touchgrass)
  touchgrass shortcut               put touchgrass in your Start menu, app launcher or Applications folder
  touchgrass init [folder]          create a workspace (default ~/touchgrass): settings, CV template, company list
  touchgrass ui [--window]          open the dashboard in your browser, or in a window of its own
  touchgrass demo                   try the dashboard on made-up sample data: no CV, no key, nothing sent
  touchgrass doctor                 check your setup

Find jobs:
  touchgrass cv import <file>         turn your CV (PDF, Word, text) into cv.md; --force replaces an existing one
  touchgrass mail [--file inbox.mbox] read answers to applications, referral asks and cold messages from your email (read-only)
  touchgrass sources [on|off <name>] job sites searched besides company boards (on/off, what needs a key)
  touchgrass scan [--only A,B] [--every 6h] [--force] [--deep] [--boards-only]   read boards and job sites, keep matches
  touchgrass internships [--open] [--country japan] [--track <link>] [--check]   programmes that are on no job board (HENNGE GIP, GSoC, research and government schemes)
  touchgrass growth                 where jobs come from, and how the list of company boards grows by itself
  touchgrass add <job link>         save one job from any careers page
  touchgrass company insights <name> what employees say: ratings, pay, interviews, referral offers
  touchgrass company add <link>     add a company's job board (Greenhouse, Lever, Ashby, Workday, ...)
  touchgrass company list | remove <name>

Apply through touchgrass (fills the real form in touchgrass's browser; never solves CAPTCHAs or types passwords):
  touchgrass apply <id> [--yes] [--browser]   fill it, show every answer, send when you say so
  touchgrass apply batch <id> <id> ...        send several without asking again
  touchgrass apply auto                       apply to scored jobs above your minimum (mode: auto)
  touchgrass applications                     what was sent, what waits for you
  touchgrass sites [add <address> | check | remove <host>]   sign in once to Workday and other careers sites
  touchgrass memory [set <n> <answer> | forget <n>]   answers remembered across forms, and questions still unanswered
  touchgrass questions [40] [--answers]       read the forms of your best matches (nothing is filled in or sent): what touchgrass can answer, what to answer once
  touchgrass bench                            fill six test forms and print how many fields came out right
  touchgrass practice-companies               twelve invented employers with real rules on this computer, to try applying

Decide:
  touchgrass today                  what needs you, new jobs picked for you, what closes soon
  touchgrass jobs [--status new] [--min 4] [--order fit|match|score|recent|deadline] [--level intern] [--country japan] [--days 7] [--visa] [--deadline] [--q text]
  touchgrass pass <id> [level|place|field|company|pay|closed]   not for me: never shown again (pass --undo <id> brings it back)
  touchgrass show <id>              one job with its report
  touchgrass eval <id> [--notes ...] [--force] [--prompt]   score a job against your CV (1-5); rules the posting states are checked first, free
  touchgrass eval --top 10          score the ten best-matching unscored jobs in one go
  touchgrass best [place] [--must visa,housing,move,pay,care] [--dig]   companies ranked by visa help, housing, relocation, pay and care, with proof
  touchgrass learn                  re-weight scores from your own results (which scores led to interviews)
  touchgrass compare <id> <id> ...  side by side
  touchgrass check <id>             is the posting still open?

Apply:
  touchgrass write <id> cv|cover|outreach|prep|followup|answers|screen|referral [--notes ...]
                                    screen = how a recruiter would read your CV for this job; referral = an ask to people you know there
  touchgrass write <id> cv --change "shorter, lead with the Go work"   change what is there; --versions lists every version, --restore <n> puts one back
  touchgrass cv pdf                 print your base CV to PDF
  touchgrass status <id> <status> [note]   new, shortlisted, evaluated, applied, interview, offer, hired, rejected, withdrawn, skipped, closed
  touchgrass interview <id> "2027-01-05 14:00" [--where <link or address>] [--minutes 45]   or: interview <id> none
  touchgrass calendar [--out dates.ics]   interviews, last days to apply and follow-ups, for any calendar app
  touchgrass followups              who to chase, who to thank
  touchgrass people <id> [--site acme.com] [--refresh]   who to write to: read from the company's own pages, with where each address is shown
  touchgrass message <id> "<name>" [--referral] [--note "what you think"] [--prompt] [--save answer.json]
                                    a personal message built on what they published, every claim checked; you send it
  touchgrass referrals import <Connections.csv> | referrals [company]

  touchgrass import tracker <file.csv|file.md>   bring in applications you tracked in a spreadsheet or another tool

Browser extension:
  touchgrass extension pair [--new] print the token that connects the browser extension

Visas:
  touchgrass visa download          fetch public sponsor data (US H-1B employers, UK licensed sponsors)
  touchgrass visa <company>         did this company sponsor visas before? (with the source)
  touchgrass visa import US|UK <file.csv> [--period FY2025]   add a newer file you downloaded yourself

Your data:
  touchgrass backup [file.zip] [--keys]   save everything to a zip (API keys only with --keys)
  touchgrass restore <file.zip> [--into folder] [--overwrite] [--keys]
  touchgrass wipe [--keep-keys]     delete this workspace's data (asks you to type the folder name)
  touchgrass outbound [clear]       every request that left this computer: where to, why, how big
  touchgrass index local             read every company board touchgrass knows, now; the next scan uses it
  touchgrass index build|discover    (maintainers) build the shared job index; look for new company boards

Stay sane:
  touchgrass grass                  your pace this week, and whether to stop for today
  touchgrass insights               funnel, reply rate, AI use

Share and connect:
  touchgrass export list [--levels intern,entry] [--out LIST.md]
  touchgrass mcp                    serve touchgrass to Claude Code, Codex, Cursor, Gemini CLI... over MCP
  touchgrass version

Job ids can be shortened to their first 6 characters. Add --json to jobs/show/insights for machine output.
`

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // SIGTERM: the window was closed, or Docker stops it
	defer cancel()
	if len(os.Args) < 2 { // a double click, or just "touchgrass"
		if err := cmdStart(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "touchgrass:", err)
			fmt.Fprint(os.Stderr, "Press Enter to close.")
			fmt.Scanln()
			os.Exit(1)
		}
		return
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "help", "-h", "--help":
		fmt.Print(usage)
	case "version", "--version":
		fmt.Println("touchgrass", app.Version)
	case "init":
		err = cmdInit(args)
	case "mcp":
		// AI tools start this with no folder of ours: create ~/touchgrass on first run.
		// Only stderr here, stdout is the MCP protocol.
		cwd, _ := os.Getwd()
		if _, ferr := workspace.Find(cwd); errors.Is(ferr, workspace.ErrNotFound) {
			if w, _, ierr := initWorkspace(workspace.DefaultDir()); ierr == nil {
				fmt.Fprintln(os.Stderr, "touchgrass: created a workspace in", w.Root)
			}
		}
		err = withApp(func(a *app.App) error { return mcpserver.Run(ctx, a) })
	case "ui", "dashboard":
		err = cmdUI(ctx, args)
	case "shortcut":
		err = cmdShortcut()
	case "demo":
		err = cmdDemo(ctx, args)
	case "index":
		if len(args) > 0 && args[0] == "local" {
			err = withApp(func(a *app.App) error { return run(ctx, a, cmd, args) })
			break
		}
		err = cmdIndex(ctx, args)
	case "bench", "benchmark":
		err = cmdBench(ctx, args)
	case "practice-companies":
		err = cmdEmployers(ctx, args)
	case "restore":
		err = cmdRestore(args)
	case "wipe":
		err = cmdWipe(args)
	default:
		err = withApp(func(a *app.App) error { return run(ctx, a, cmd, args) })
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "touchgrass:", err)
		os.Exit(1)
	}
}

func withApp(f func(*app.App) error) error {
	cwd, _ := os.Getwd()
	a, err := app.Open(cwd)
	if err != nil {
		return err
	}
	defer a.Close()
	return f(a)
}

func run(ctx context.Context, a *app.App, cmd string, args []string) error {
	switch cmd {
	case "index":
		jobs, boards, err := a.BuildLocalIndex(ctx, func(done, total int) {
			if done%100 == 0 || done == total {
				fmt.Fprintf(os.Stderr, "\r  %d/%d company boards", done, total)
			}
		})
		fmt.Fprintln(os.Stderr)
		if err == nil {
			fmt.Printf("%d open jobs from %d companies. Run `touchgrass scan` to keep the ones that fit you.\n", jobs, boards)
		}
		return err
	case "doctor":
		ok := true
		for _, c := range a.Doctor() {
			mark := "✓"
			if !c.OK {
				mark, ok = "✗", false
			}
			fmt.Printf("%s %-18s %s\n", mark, c.Name, c.Info)
		}
		if !ok {
			fmt.Println("\nFix the ✗ lines, then run `touchgrass ui`.")
		}
		return nil
	case "scan":
		return cmdScan(ctx, a, args)
	case "apply":
		return cmdApply(ctx, a, args)
	case "applications":
		return cmdApplications(a)
	case "sites":
		return cmdSites(ctx, a, args)
	case "add":
		return cmdAdd(ctx, a, args)
	case "company", "companies":
		return cmdCompany(ctx, a, args)
	case "sources":
		if len(args) == 2 && (args[0] == "on" || args[0] == "off") {
			return cmdSourceSwitch(a, args[1], args[0] == "on")
		}
		return cmdSources(a)
	case "mail", "email":
		return cmdMail(ctx, a, args)
	case "visa":
		return cmdVisa(ctx, a, args)
	case "extension":
		if len(args) == 0 || args[0] != "pair" {
			return errors.New("usage: touchgrass extension pair [--new]")
		}
		tok, err := a.ExtensionToken(hasFlag(args, "--new"))
		if err != nil {
			return err
		}
		fmt.Println("Paste this token into the touchgrass browser extension (keep it private; --new makes a fresh one):")
		fmt.Println(tok)
		fmt.Println("Then start the dashboard with: touchgrass ui")
		return nil
	case "backup":
		return cmdBackup(a, args)
	case "today", "home":
		return cmdToday(a)
	case "internships", "programmes", "programs":
		return cmdProgrammes(ctx, a, args)
	case "pass":
		return cmdPass(a, args)
	case "growth":
		return cmdGrowth(a, args)
	case "import":
		if len(args) != 2 || args[0] != "tracker" {
			return errors.New("usage: touchgrass import tracker <file.csv|file.md>")
		}
		b, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		r, err := a.ImportTracker(string(b))
		if err != nil {
			return err
		}
		fmt.Printf("Read %d rows: %d added, %d moved to a later stage, %d skipped (no company or title).\n", r.Rows, r.Added, r.Updated, len(r.Skipped))
		if r.NoDate > 0 {
			fmt.Printf("%d dates could not be read for certain, so today is used. Write them like 2026-12-05.\n", r.NoDate)
		}
		return nil
	case "jobs", "ls", "list":
		return cmdJobs(a, args)
	case "show":
		return cmdShow(a, args)
	case "outbound", "sent":
		return cmdOutbound(a, args)
	case "people":
		return cmdPeople(ctx, a, args)
	case "message":
		return cmdMessage(ctx, a, args)
	case "best":
		return cmdBest(ctx, a, args)
	case "learn":
		return cmdLearn(a, args)
	case "memory", "answers":
		return cmdMemory(a, args)
	case "eval", "evaluate", "score":
		return cmdEval(ctx, a, args)
	case "write":
		return cmdWrite(ctx, a, args)
	case "cv":
		if len(args) > 0 && args[0] == "import" {
			return cmdImportCV(a, args[1:])
		}
		if len(args) == 0 || args[0] != "pdf" {
			return errors.New("usage: touchgrass cv pdf   or   touchgrass cv import <file> [--force]")
		}
		d, err := a.RenderBaseCV(ctx)
		if err != nil {
			return err
		}
		if d.PDFPath == "" {
			fmt.Println("HTML:", d.HTMLPath, "\n", d.Warning)
			return nil
		}
		fmt.Println("PDF:", d.PDFPath)
		return nil
	case "status", "set":
		if len(args) < 2 {
			return errors.New("usage: touchgrass status <id> <status> [note]")
		}
		j, nudge, err := a.SetStatus(args[0], args[1], strings.Join(args[2:], " "))
		if err != nil {
			return err
		}
		fmt.Printf("%s — %s is now %s.\n", j.Company, j.Title, j.Status)
		if nudge != "" {
			fmt.Println("\n🌱", nudge)
		}
		return nil
	case "interview":
		return cmdInterview(a, args)
	case "questions":
		return cmdQuestions(ctx, a, args)
	case "calendar":
		return cmdCalendar(a, args)
	case "check":
		if len(args) < 1 {
			return errors.New("usage: touchgrass check <id>")
		}
		j, r, err := a.Check(ctx, args[0])
		if err != nil {
			return err
		}
		state := "open"
		if !r.Open {
			state = "closed"
		}
		fmt.Printf("%s — %s: %s (%s)\n", j.Company, j.Title, state, r.Reason)
		return nil
	case "compare":
		if len(args) < 2 {
			return errors.New("usage: touchgrass compare <id> <id> [...]")
		}
		c, err := a.Compare(args)
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprint(tw, "\t")
		for _, j := range c.Jobs {
			fmt.Fprintf(tw, "%s\t", short(j.Job.Company+" "+j.Job.Title, 28))
		}
		fmt.Fprint(tw, "\nOverall\t")
		for _, j := range c.Jobs {
			fmt.Fprintf(tw, "%s\t", scoreText(j.Job))
		}
		for _, row := range c.Rows {
			fmt.Fprintf(tw, "\n%s\t", row)
			for _, j := range c.Jobs {
				fmt.Fprintf(tw, "%d\t", j.Scores[row])
			}
		}
		fmt.Fprint(tw, "\nVisa\t")
		for _, j := range c.Jobs {
			fmt.Fprintf(tw, "%s\t", orDash(j.Visa))
		}
		fmt.Fprintln(tw)
		return tw.Flush()
	case "followups":
		fs := a.Followups()
		if len(fs) == 0 {
			fmt.Println("Nobody to chase right now.")
			return nil
		}
		for _, f := range fs {
			fmt.Printf("%s  %s\n", f.JobID[:6], f.Text)
		}
		fmt.Println("\nWrite the note: touchgrass write <id> followup")
		return nil
	case "referrals":
		if len(args) >= 2 && args[0] == "import" {
			n, err := a.ImportConnections(args[1])
			if err != nil {
				return err
			}
			fmt.Printf("Saved %d contacts (kept only on this computer).\n", n)
			args = nil
		}
		if len(args) == 1 {
			for _, c := range a.Referrals(args[0]) {
				fmt.Printf("%s — %s\n", c.Name, c.Position)
			}
			return nil
		}
		m := a.ReferralMap()
		if len(m) == 0 {
			fmt.Println("No contacts at companies in your list yet. Import LinkedIn's Connections.csv: touchgrass referrals import Connections.csv")
		}
		for co, cs := range m {
			fmt.Printf("%s:\n", co)
			for _, c := range cs {
				fmt.Printf("  %s — %s\n", c.Name, c.Position)
			}
		}
		return nil
	case "rematch":
		n, err := a.Rematch()
		if err != nil {
			return err
		}
		fmt.Printf("Re-matched %d open jobs against your CV.\n", n)
		return nil
	case "grass", "wellbeing", "pace":
		st, err := a.Wellbeing()
		if err != nil {
			return err
		}
		fmt.Printf("🌱 %s\n\n", st.Headline)
		if st.WeeklyCap > 0 {
			fmt.Printf("Applications this week: %d of %d\n", st.AppliedThisWeek, st.WeeklyCap)
		}
		fmt.Printf("Rejections in a row:    %d\nTime today:             %d min\n", st.RejectionStreak, st.MinutesToday)
		for _, w := range st.Wins {
			fmt.Println("✓", w)
		}
		for _, n := range st.Nudges {
			fmt.Println("\n→", n)
		}
		return nil
	case "insights", "stats":
		in := a.Insights()
		if hasFlag(args, "--json") {
			return printJSON(in)
		}
		for _, f := range in.Funnel {
			fmt.Printf("%-10s %4d\n", f.Stage, f.Count)
		}
		fmt.Printf("\nLed to an interview: %.0f%%   Average score: %.1f   Last scan: %s\n", in.ResponseRate*100, in.AvgScore, in.LastScan)
		for _, u := range in.Usage {
			fmt.Printf("AI: %s %s — %d calls, %d/%d tokens\n", u.Provider, u.Model, u.Calls, u.Input, u.Output)
		}
		rep := a.Report()
		if len(rep.Findings) > 0 {
			fmt.Println("\nWhat's working:")
			for _, f := range rep.Findings {
				fmt.Printf("  [%s] %s\n", f.Kind, f.Text)
			}
		}
		if len(rep.LearnNext) > 0 {
			fmt.Println("\nSkills to learn next (postings asking / strong fits):")
			for i, k := range rep.LearnNext {
				if i == 8 {
					break
				}
				fmt.Printf("  %-20s %3d / %d\n", k.Name, k.Jobs, k.StrongJobs)
			}
		}
		return nil
	case "export":
		fs := flag.NewFlagSet("export", flag.ContinueOnError)
		levels := fs.String("levels", "intern,entry", "levels to include")
		out := fs.String("out", "", "write to this file instead of the screen")
		title := fs.String("title", "", "list title")
		if len(args) == 0 || args[0] != "list" {
			return errors.New("usage: touchgrass export list [--levels intern,entry] [--out LIST.md]")
		}
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		md := a.ExportList(strings.Split(*levels, ","), *title)
		if *out == "" {
			fmt.Print(md)
			return nil
		}
		return os.WriteFile(*out, []byte(md), 0o644)
	}
	return fmt.Errorf("unknown command %q (run `touchgrass help`)", cmd)
}

func initWorkspace(dir string) (workspace.Workspace, []string, error) {
	w, created, err := workspace.Init(dir, map[string]string{
		workspace.Marker: config.SettingsTemplate,
		"companies.yml":  config.CompaniesTemplate,
		"cv.md":          config.CVTemplate,
		"ai-keys.env":    config.KeysTemplate,
		".gitignore":     config.GitignoreTemplate,
	})
	if err == nil {
		os.Chmod(w.Keys(), 0o600)
	}
	return w, created, err
}

func cmdInit(args []string) error {
	dir := workspace.DefaultDir()
	if len(args) > 0 {
		dir = args[0]
	}
	w, created, err := initWorkspace(dir)
	if err != nil {
		return err
	}
	fmt.Printf("touchgrass workspace ready in %s\n", w.Root)
	for _, c := range created {
		fmt.Println("  created", c)
	}
	fmt.Printf(`
Next: touchgrass ui
The dashboard opens and asks for your CV and the jobs you want.

Without the dashboard:
  1. touchgrass cv import resume.pdf   (or write %s yourself)
  2. Set your name, roles and places in touchgrass.yml.
  3. Connect an AI: paste a key into ai-keys.env, or install Claude Code / Codex / Gemini CLI,
     or skip this and use touchgrass from your AI tool through MCP.
`, filepath.Join(w.Root, "cv.md"))
	return nil
}

func cmdScan(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	only := fs.String("only", "", "comma-separated company or source names")
	every := fs.Duration("every", 0, "keep running and scan again after this long (e.g. 6h)")
	force := fs.Bool("force", false, "read every source now, even ones read in the last few hours")
	deep := fs.Bool("deep", false, "then read the 500 best matches in full, so that far more are compared with your CV (takes minutes)")
	noSources := fs.Bool("boards-only", false, "only the company boards in companies.yml, no job sites")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var names []string
	if *only != "" {
		names = strings.Split(*only, ",")
	}
	for {
		opt := scan.Options{Only: names, Force: *force, Progress: func(done, total int, c string) {
			fmt.Fprintf(os.Stderr, "\r  read %d/%d  %-30s", done, total, short(c, 30))
		}}
		if *noSources {
			opt.Feeds = []string{}
		}
		res, err := a.Scan(ctx, opt)
		fmt.Fprint(os.Stderr, "\r"+strings.Repeat(" ", 60)+"\r")
		if err != nil {
			return err
		}
		fmt.Printf("%d new · %d matched · %d postings from %d boards and %d job sites · %d already seen elsewhere · %d closed · %s\n",
			res.Added, res.Kept, res.Seen, res.Boards, res.Sources, res.Duplicates, res.Closed, res.Duration)
		if *deep {
			fmt.Fprint(os.Stderr, "  reading the best matches in full, up to 8 minutes…\r")
			read, gone := a.ReadMore(ctx)
			fmt.Printf("%d more postings read in full, %d of them already closed\n", read, gone)
		}
		if len(res.Waiting) > 0 {
			fmt.Println("read recently, skipped (use --force):", strings.Join(res.Waiting, ", "))
		}
		if d := res.TopDrops(4); len(d) > 0 {
			fmt.Println("left out:", strings.Join(d, ", "))
		}
		for _, e := range res.Errors {
			fmt.Println("  ! ", e)
		}
		for i, j := range store.OnePerOpening(res.NewJobs) {
			if i == 25 {
				fmt.Printf("  …and %d more: touchgrass jobs --status new\n", len(res.NewJobs)-25)
				break
			}
			fmt.Printf("  %s  %-26s %s  (%s)\n", j.ID[:6], short(j.Company, 26), short(j.Title, 60), short(j.Location, 30))
		}
		if res.AlertJobs > 0 {
			fmt.Printf("  +%d from job-alert emails (LinkedIn, Indeed, Naukri, Glassdoor, Wellfound)\n", res.AlertJobs)
		}
		if a.Settings().Apply.Mode == "auto" {
			fmt.Println("\nAuto-apply:")
			r, err := a.AutoApply(ctx, func(p string) { fmt.Fprintln(os.Stderr, "  "+p) })
			printBatch(r)
			if err != nil {
				fmt.Println("  ! ", err)
			}
		}
		if *every <= 0 {
			return nil
		}
		fmt.Printf("next scan at %s (Ctrl+C to stop)\n", time.Now().Add(*every).Format("15:04"))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(*every):
			a.Reload()
		}
	}
}

func cmdMail(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("mail", flag.ContinueOnError)
	file := fs.String("file", "", "read an exported .mbox / .eml file or folder instead of the mail server")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() == 2 && fs.Arg(0) == "dismiss" {
		return a.DismissMail(fs.Arg(1))
	}
	if fs.NArg() == 2 && fs.Arg(0) == "wrong" {
		return a.WrongMail(fs.Arg(1))
	}
	fmt.Fprintln(os.Stderr, "Reading email (read-only)…")
	sug, err := a.CheckMail(ctx, *file)
	if err != nil {
		return err
	}
	if n := a.DB.KV("mail:alerts"); n != "" && n != "0" {
		fmt.Printf("Added %s new job(s) from job-alert emails (LinkedIn, Indeed, Naukri, Glassdoor, Wellfound): touchgrass jobs --status new\n", n)
	}
	if n := a.MailNote(); n != "" {
		fmt.Println("Note: " + n)
	}
	seen := 0
	for _, r := range a.Replies() {
		if r.New && (r.Kind != "application" || r.What == "message") {
			seen++
			fmt.Printf("\n%s  (%s)\n", r.Line(), r.At.Format("2 Jan"))
			if t := strings.TrimSpace(r.Text); t != "" {
				fmt.Printf("  \"%s\"\n", short(t, 200))
			}
			fmt.Printf("  seen it:        touchgrass mail dismiss %q\n  not about this: touchgrass mail wrong %q\n", r.Key, r.Key)
		}
	}
	if len(sug)+seen == 0 {
		fmt.Println("Nothing new from companies you applied to or people you wrote to.")
		return nil
	}
	for _, s := range sug {
		fmt.Printf("\n%s — %s: looks like %s (%s → %s, %.0f%% sure)\n", s.Company, s.Title, s.Kind, s.Current, s.Suggested, s.Confidence*100)
		fmt.Printf("  %s · %s\n  \"%s\"\n", s.Date.Format("2 Jan"), s.Subject, short(s.Evidence, 160))
		fmt.Printf("  accept:  touchgrass status %s %s \"email: %s\" && touchgrass mail dismiss %q\n", s.JobID[:6], s.Suggested, short(s.Subject, 50), s.Key)
		fmt.Printf("  ignore:  touchgrass mail dismiss %q\n", s.Key)
	}
	return nil
}

func cmdVisa(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("visa", flag.ContinueOnError)
	period := fs.String("period", "", "for import: what the file covers, e.g. FY2025")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	switch fs.Arg(0) {
	case "download":
		var countries []string
		for _, c := range fs.Args()[1:] {
			countries = append(countries, strings.ToUpper(c))
		}
		fmt.Fprintln(os.Stderr, "Downloading public sponsor data (US H-1B employers, UK licensed sponsors)…")
		src, err := a.DownloadVisaData(ctx, countries)
		for _, s := range src {
			fmt.Printf("%s: %d employers — %s\n", s.Country, s.Employers, s.Label())
		}
		return err
	case "import":
		if fs.NArg() != 3 {
			return errors.New("usage: touchgrass visa import US|UK <file.csv> [--period FY2025]")
		}
		s, err := a.ImportVisaData(strings.ToUpper(fs.Arg(1)), fs.Arg(2), *period)
		if err == nil {
			fmt.Printf("Imported %d employers — %s\n", s.Employers, s.Label())
		}
		return err
	case "":
		src := a.VisaSources()
		if len(src) == 0 {
			fmt.Println("No sponsor data yet. Run: touchgrass visa download")
			return nil
		}
		for _, s := range src {
			fmt.Printf("%s: %d employers — %s\n", s.Country, s.Employers, s.Label())
		}
		return nil
	}
	company := strings.Join(fs.Args(), " ")
	if len(a.VisaSources()) == 0 {
		return errors.New("no sponsor data yet: run touchgrass visa download")
	}
	ms := a.Visa(company)
	if len(ms) == 0 {
		fmt.Printf("%s is not in the downloaded registers. That does not mean it never sponsors; it may be registered under another name.\n", company)
		return nil
	}
	fmt.Printf("%s — past visa sponsorship (not a promise for any one job):\n", company)
	for _, m := range ms {
		fmt.Printf("  %s: %s\n    source: %s\n", m.Country, m.Summary, m.Source.Label())
	}
	return nil
}

func cmdBackup(a *app.App, args []string) error {
	keys := hasFlag(args, "--keys")
	dst := ""
	for _, x := range args {
		if !strings.HasPrefix(x, "--") {
			dst = x
		}
	}
	if dst == "" {
		dst = "touchgrass-backup-" + a.Now().Format("2006-01-02-1504") + ".zip"
	}
	m, err := a.Backup(dst, nil, keys)
	if err != nil {
		return err
	}
	fmt.Printf("Saved %d files to %s", len(m.Files), dst)
	if keys {
		fmt.Print(" (includes your API keys: keep this file private)")
	}
	fmt.Println()
	for _, s := range m.Skipped {
		fmt.Println("  left out:", s)
	}
	return nil
}

// cmdRestore runs without opening the workspace: it may be replacing the database.
func cmdRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	overwrite := fs.Bool("overwrite", false, "replace files that already exist")
	keys := fs.Bool("keys", false, "also restore ai-keys.env if the backup has it")
	into := fs.String("into", "", "folder to restore into (default: this workspace, or ~/touchgrass)")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: touchgrass restore <backup.zip> [--into folder] [--overwrite] [--keys]")
	}
	m, err := backup.Inspect(fs.Arg(0))
	if err != nil {
		return err
	}
	root := *into
	if root == "" {
		cwd, _ := os.Getwd()
		if ws, ferr := workspace.Find(cwd); ferr == nil {
			root = ws.Root
		} else {
			root = workspace.DefaultDir()
		}
	}
	fmt.Printf("Backup from %s: %d files%s. Restoring into %s\n", m.Created.Local().Format("2 Jan 2006 15:04"), len(m.Files),
		map[bool]string{true: ", includes API keys"}[m.IncludesKeys], root)
	res, err := backup.Restore(fs.Arg(0), root, backup.RestoreOptions{Overwrite: *overwrite, IncludeKeys: *keys})
	if errors.Is(err, backup.ErrExists) {
		return fmt.Errorf("%w\nNothing was changed. Close the dashboard, then add --overwrite to replace them", err)
	}
	if err != nil {
		return err
	}
	fmt.Printf("Restored %d files.\n", len(res.Written))
	for _, s := range res.Skipped {
		fmt.Println("  not restored:", s)
	}
	return nil
}

// cmdWipe deletes the workspace's own files after the user types the folder's name.
func cmdWipe(args []string) error {
	cwd, _ := os.Getwd()
	ws, err := workspace.Find(cwd)
	if err != nil {
		return err
	}
	name := filepath.Base(ws.Root)
	fmt.Printf("This deletes your touchgrass data in %s: settings, CV, company list, jobs database, reports and documents%s.\n",
		ws.Root, map[bool]string{false: ", and your API keys", true: " (your API keys are kept)"}[hasFlag(args, "--keep-keys")])
	fmt.Println("Other files in the folder are left alone. It cannot be undone; run touchgrass backup first if unsure.")
	fmt.Printf("Type the folder name (%s) to confirm: ", name)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(line) != name {
		return errors.New("not confirmed; nothing deleted")
	}
	res, err := backup.Wipe(ws.Root, backup.WipeOptions{KeepKeys: hasFlag(args, "--keep-keys")})
	if err != nil {
		return err
	}
	fmt.Printf("Deleted %d items.\n", len(res.Removed))
	for _, k := range res.Kept {
		fmt.Println("  kept:", k)
	}
	return nil
}

func cmdImportCV(a *app.App, args []string) error {
	fs := flag.NewFlagSet("cv import", flag.ContinueOnError)
	force := fs.Bool("force", false, "replace the CV already in cv.md (the old one is kept as cv.md.bak)")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("usage: touchgrass cv import <file.pdf|.docx|.txt|.md> [--force]")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	res, err := a.ImportCV(filepath.Base(fs.Arg(0)), data)
	if err != nil {
		return err
	}
	if err := a.SaveCV(res.Markdown, *force); err != nil {
		return err
	}
	fmt.Printf("Imported %s (%s) into %s.\n", filepath.Base(fs.Arg(0)), res.Format, a.WS.CV())
	for _, w := range res.Warnings {
		fmt.Println("  ! ", w)
	}
	fmt.Println("Open it and fix anything that came out wrong (or use the dashboard: touchgrass ui → My CV).")
	return nil
}

// cmdSourceSwitch turns one source on or off, keeping the rest as they are.
func cmdSourceSwitch(a *app.App, name string, on bool) error {
	if _, ok := ats.Feeds[name]; !ok {
		return fmt.Errorf("unknown source %q (see `touchgrass sources`)", name)
	}
	var keep []string
	for _, n := range a.Sources() {
		if n != name {
			keep = append(keep, n)
		}
	}
	if on {
		keep = append(keep, name)
	}
	if err := a.SetSources(keep); err != nil {
		return err
	}
	if o, ok := ats.Feeds[name].(ats.OptIn); ok && on {
		fmt.Println("Note:", o.Risk())
	}
	fmt.Printf("%s is %s.\n", name, map[bool]string{true: "on", false: "off"}[on])
	return nil
}

func cmdSources(a *app.App) error {
	on := map[string]bool{}
	for _, n := range a.Sources() {
		on[n] = true
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "SOURCE\tON\tWHAT\tSITE")
	for _, n := range ats.FeedNames() {
		f := ats.Feeds[n]
		mark := "-"
		if on[n] {
			mark = "yes"
		}
		what := f.Label()
		var missing []string
		for _, k := range f.Keys() {
			if a.Key(k) == "" {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			what += " — needs " + strings.Join(missing, ", ")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", n, mark, what, f.Home())
	}
	tw.Flush()
	fmt.Println("\nTurn one on or off with `touchgrass sources on <name>` / `off <name>`, or on the Settings page.")
	q := a.FeedQuery()
	fmt.Printf("Searched with: %s", strings.Join(q.Keywords, ", "))
	if len(q.Countries) > 0 {
		fmt.Printf("  · countries: %s", strings.Join(q.Countries, ", "))
	}
	fmt.Println()
	return nil
}

func cmdAdd(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	textFile := fs.String("text", "", "file with the job description (use - for stdin)")
	company := fs.String("company", "", "company name (with --text)")
	title := fs.String("title", "", "job title (with --text)")
	evalNow := fs.Bool("eval", false, "score it right away")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	var j store.Job
	var created bool
	var err error
	if *textFile != "" {
		var b []byte
		if *textFile == "-" {
			b, err = io.ReadAll(os.Stdin)
		} else {
			b, err = os.ReadFile(*textFile)
		}
		if err != nil {
			return err
		}
		link := ""
		if fs.NArg() > 0 {
			link = fs.Arg(0)
		}
		j, created, err = a.AddText(*company, *title, "", link, string(b))
	} else {
		if fs.NArg() == 0 {
			return errors.New("usage: touchgrass add <job link>   or   touchgrass add --text job.txt --company X --title Y")
		}
		j, created, err = a.AddURL(ctx, fs.Arg(0))
	}
	if err != nil {
		return err
	}
	verb := "Saved"
	if !created {
		verb = "Already tracking"
	}
	fmt.Printf("%s %s — %s (%s)  id %s\n", verb, j.Company, j.Title, orDash(j.Location), j.ID[:6])
	if *evalNow {
		return cmdEval(ctx, a, []string{j.ID})
	}
	fmt.Printf("Score it: touchgrass eval %s\n", j.ID[:6])
	return nil
}

func cmdCompany(ctx context.Context, a *app.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "COMPANY\tSYSTEM\tBOARD")
		for _, c := range a.Companies() {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", c.Name, c.ATS, c.Board)
		}
		return tw.Flush()
	}
	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("company add", flag.ContinueOnError)
		name := fs.String("name", "", "company name")
		if err := fs.Parse(reorder(args[1:])); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			return errors.New("usage: touchgrass company add <job board link or company name> [--name X]")
		}
		c, n, sample, err := a.AddCompany(ctx, fs.Arg(0), *name)
		if err != nil {
			return err
		}
		defer func() {
			for _, x := range sample {
				fmt.Println("   ", x)
			}
			if len(sample) > 0 && !strings.Contains(fs.Arg(0), "/") {
				fmt.Println("Not the right company? touchgrass company remove", strconv.Quote(c.Name), "and add its careers link instead.")
			}
		}()
		fmt.Printf("Added %s (%s/%s): %d open posting%s now.\n", c.Name, c.ATS, c.Board, n, map[bool]string{true: "", false: "s"}[n == 1])
		return nil
	case "insights":
		return cmdInsights(ctx, a, args[1:])
	case "remove", "rm":
		if len(args) < 2 {
			return errors.New("usage: touchgrass company remove <name>")
		}
		if err := a.RemoveCompany(strings.Join(args[1:], " ")); err != nil {
			return err
		}
		fmt.Println("Removed.")
		return nil
	}
	return errors.New("usage: touchgrass company add|list|insights|remove")
}

func cmdJobs(a *app.App, args []string) error {
	fs := flag.NewFlagSet("jobs", flag.ContinueOnError)
	status := fs.String("status", "", "comma-separated statuses")
	q := fs.String("q", "", "search text")
	min := fs.Float64("min", 0, "minimum score")
	order := fs.String("order", "", "fit, match, score, recent, deadline or company")
	level := fs.String("level", "", "intern, entry, mid, senior...")
	country := fs.String("country", "", "a country, or remote")
	days := fs.Int("days", 0, "posted within this many days")
	visaOK := fs.Bool("visa", false, "only where you may work already or the company helps with the visa")
	deadline := fs.Bool("deadline", false, "only postings with a last day to apply")
	limit := fs.Int("limit", 40, "max rows")
	open := fs.Bool("open", false, "open postings only")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	for _, s := range strings.Split(*status, ",") {
		if s != "" && !store.ValidStatus(s) {
			return fmt.Errorf("unknown status %q (use %s)", s, strings.Join(store.Statuses, ", "))
		}
	}
	if *order == "fit" || *order == "deadline" || *level != "" || *country != "" || *days > 0 || *visaOK || *deadline {
		jq := app.JobQuery{Text: *q, Level: *level, Country: strings.ToLower(*country), Days: *days, Visa: *visaOK, Deadline: *deadline, Sort: *order, Limit: *limit}
		if *order == "recent" {
			jq.Sort = "new"
		}
		jq.Statuses = []string{store.StatusNew, store.StatusShortlisted, store.StatusEvaluated}
		if *status != "" {
			jq.Statuses = strings.Split(*status, ",")
		}
		page, err := a.Jobs(jq)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(page)
		}
		printRanked(page.Jobs)
		fmt.Printf("\n%d of %d.\n", len(page.Jobs), page.Total)
		return nil
	}
	f := store.Filter{Query: *q, MinScore: *min, Order: *order, Limit: *limit, OpenOnly: *open}
	if *status != "" {
		f.Statuses = strings.Split(*status, ",")
	}
	if *order == "" && *min > 0 {
		f.Order = "score"
	}
	jobs, err := a.DB.List(f)
	if err != nil {
		return err
	}
	jobs = store.OnePerOpening(jobs)
	if *asJSON {
		for i := range jobs {
			jobs[i].Description, jobs[i].Report, jobs[i].EvalJSON = "", "", ""
		}
		return printJSON(jobs)
	}
	if len(jobs) == 0 {
		fmt.Println("No jobs match. Run `touchgrass scan` or `touchgrass add <link>`.")
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSCORE\tMATCH\tCOMPANY\tTITLE\tLOCATION\tLEVEL\tSTATUS")
	for _, j := range jobs {
		m := "–"
		if j.Match != nil {
			m = fmt.Sprintf("%d%%", *j.Match)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", j.ID[:6], scoreText(j), m, short(j.Company, 22), short(j.Title, 50), short(j.Location, 28), j.Level, j.Status)
	}
	return tw.Flush()
}

func cmdShow(a *app.App, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: touchgrass show <id>")
	}
	j, err := a.DB.Get(args[0])
	if err != nil {
		return err
	}
	if hasFlag(args, "--json") {
		return printJSON(j)
	}
	if j.Report != "" {
		fmt.Println(j.Report)
	} else {
		scored := "Not scored yet"
		if j.Score != nil {
			scored = fmt.Sprintf("Scored %.1f elsewhere; for a report here", *j.Score)
		}
		fmt.Printf("%s — %s\n%s · %s · %s\n%s\n\n%s: touchgrass eval %s\n", j.Company, j.Title, orDash(j.Location), j.Level, j.Status, j.URL, scored, j.ID[:6])
	}
	for _, f := range a.Eligibility(j) {
		mark := "Check"
		if f.Block {
			mark = "Rules you out"
		}
		fmt.Printf("\n%s: %s\n  The posting says: \"%s\"\n", mark, f.Why, f.Quote)
	}
	if cs := a.Referrals(j.Company); len(cs) > 0 {
		fmt.Printf("\nPeople you know at %s: %d\n", j.Company, len(cs))
		for _, c := range cs {
			fmt.Printf("  %s — %s\n", c.Name, c.Position)
		}
	}
	return nil
}

func cmdEval(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	notes := fs.String("notes", "", "anything to weigh")
	promptOnly := fs.Bool("prompt", false, "print the evaluation prompt instead of calling an AI (paste it into any chat)")
	save := fs.String("save", "", "save an evaluation JSON answer from this file (after --prompt)")
	top := fs.Int("top", 0, "score this many unscored jobs, best CV match first")
	force := fs.Bool("force", false, "use the full AI scoring even when a stated rule excludes you or the quick look says no")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if *top > 0 {
		return cmdScoreTop(ctx, a, *top)
	}
	if fs.NArg() == 0 {
		return errors.New("usage: touchgrass eval <id> [--notes ...] [--force] [--prompt] [--save answer.json]   or   touchgrass eval --top 10")
	}
	id := fs.Arg(0)
	if *save != "" {
		b, err := os.ReadFile(*save)
		if err != nil {
			return err
		}
		j, sc, err := a.SaveEvaluation(id, string(b), "pasted answer")
		if err != nil {
			return err
		}
		fmt.Printf("%s — %s: %.1f (%s)\n", j.Company, j.Title, sc.Overall, sc.Verdict)
		return nil
	}
	if *promptOnly {
		_, sys, user, err := a.EvalPrompt(ctx, id, *notes)
		if err != nil {
			return err
		}
		fmt.Println(sys + "\n\n" + user)
		fmt.Fprintf(os.Stderr, "\nPaste this into any AI chat, save its JSON answer to a file, then: touchgrass eval %s --save answer.json\n", id)
		return nil
	}
	if _, err := a.Engine(); err != nil {
		return fmt.Errorf("%w\nOr run `touchgrass eval %s --prompt` and paste it into any AI chat", err, id)
	}
	fmt.Fprintln(os.Stderr, "Scoring… (usually 20-60 seconds)")
	eval := a.Evaluate
	if *force {
		eval = a.EvaluateForce
	}
	j, sc, err := eval(ctx, id, *notes)
	if err != nil {
		return err
	}
	if c := a.JobCost(j.ID); c.Calls == 0 {
		fmt.Fprintf(os.Stderr, "No AI was used. To score it anyway: touchgrass eval %s --force\n", j.ID[:6])
	} else if c.USD != nil {
		fmt.Fprintf(os.Stderr, "AI used on this job so far: %d tokens, about $%.4f.\n", c.Input+c.Output, *c.USD)
	} else if c.Input+c.Output > 0 {
		fmt.Fprintf(os.Stderr, "AI used on this job so far: %d tokens.\n", c.Input+c.Output)
	}
	fmt.Println(j.Report[:reportEnd(j.Report)])
	fmt.Printf("\n%s — %s: %.1f / 5 (%s)\n", j.Company, j.Title, sc.Overall, sc.Verdict)
	return nil
}

func reportEnd(r string) int {
	if i := strings.Index(r, "\n---\n\n## Posting as evaluated"); i > 0 {
		return i
	}
	return len(r)
}

func cmdWrite(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("write", flag.ContinueOnError)
	notes := fs.String("notes", "", "extra guidance, or application questions for 'answers'")
	promptOnly := fs.Bool("prompt", false, "print the writing prompt instead of calling an AI (paste it into any chat)")
	change := fs.String("change", "", "change the document there is, in your own words")
	versions := fs.Bool("versions", false, "list every version of the document")
	restore := fs.Int64("restore", 0, "put this version back")
	save := fs.String("save", "", "save a document you got from any AI chat, from this Markdown file")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		var kinds []string
		for _, k := range write.Kinds {
			kinds = append(kinds, k.Key)
		}
		return fmt.Errorf("usage: touchgrass write <id> %s [--notes ...] [--prompt] [--save doc.md]", strings.Join(kinds, "|"))
	}
	id, kind := fs.Arg(0), fs.Arg(1)
	var d app.Doc
	switch {
	case *versions:
		vs, err := a.Drafts(id, kind)
		if err != nil {
			return err
		}
		for i, v := range vs {
			now := ""
			if i == 0 {
				now = "  (now)"
			}
			fmt.Printf("%4d  %s  %s%s\n", v.ID, v.At.Local().Format("2 Jan 15:04"), v.How, now)
		}
		if len(vs) == 0 {
			fmt.Println("nothing written yet")
		}
		return nil
	case *restore > 0:
		var err error
		if d, err = a.RestoreDraft(ctx, id, kind, *restore); err != nil {
			return err
		}
	case *change != "":
		fmt.Fprintln(os.Stderr, "Changing it… (usually 20-90 seconds)")
		var err error
		if d, err = a.Revise(ctx, id, kind, *change); err != nil {
			return err
		}
	case *promptOnly:
		_, sys, user, err := a.WritePrompt(ctx, id, kind, *notes)
		if err != nil {
			return err
		}
		fmt.Println(sys + "\n\n" + user)
		fmt.Fprintf(os.Stderr, "\nPaste this into any AI chat, save its answer to a file, then: touchgrass write %s %s --save doc.md\n", id, kind)
		return nil
	case *save != "":
		b, err := os.ReadFile(*save)
		if err != nil {
			return err
		}
		j, err := a.DB.Get(id)
		if err != nil {
			return err
		}
		if d, err = a.SaveDoc(ctx, j, kind, string(b)); err != nil {
			return err
		}
	default:
		if _, err := a.Engine(); err != nil {
			return fmt.Errorf("%w\nOr run `touchgrass write %s %s --prompt` and paste it into any AI chat", err, id, kind)
		}
		fmt.Fprintln(os.Stderr, "Writing… (usually 20-90 seconds)")
		var err error
		if d, err = a.Write(ctx, id, kind, *notes); err != nil {
			return err
		}
	}
	fmt.Println("Markdown:", d.MDPath)
	if d.PDFPath != "" {
		fmt.Println("PDF:     ", d.PDFPath)
	}
	if len(d.LeftOut) > 0 {
		fmt.Println("\nLeft out, because it is not in your own words:")
		for _, l := range d.LeftOut {
			fmt.Println("  - " + l)
		}
	}
	if len(d.Problems) > 0 {
		fmt.Println("\nCheck these: they are not in your CV's own words.")
		for _, p := range d.Problems {
			mark := " "
			if p.Hard {
				mark = "!"
			}
			fmt.Printf(" %s %s   in: %s\n", mark, p.Token, short(p.Line, 90))
		}
	}
	if d.Warning != "" {
		fmt.Println("\n" + d.Warning)
	}
	return nil
}

func cmdUI(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	port := fs.Int("port", 7777, "port to listen on (127.0.0.1 only)")
	noOpen := fs.Bool("no-open", false, "do not open the browser")
	window := fs.Bool("window", false, "open it in a window of its own, without tabs (Chrome, Edge or Brave)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	openBrowser := openBrowser
	if *window {
		openBrowser = openWindow
	}
	cwd, _ := os.Getwd()
	ws, err := workspace.Find(cwd)
	if err != nil {
		return err
	}
	// Already running for this workspace? Just open it.
	if url := runningDashboard(*port, ws.Root); url != "" {
		fmt.Println("touchgrass is already running:", url)
		if !*noOpen {
			openBrowser(url)
		}
		return nil
	}
	a, err := app.OpenWorkspace(ws)
	if err != nil {
		return err
	}
	defer a.Close()
	l, err := server.Listen(*port)
	if err != nil {
		return err
	}
	s := &server.Server{App: a}
	go s.Background(ctx)
	url := "http://" + l.Addr().String() + "/"
	url = strings.Replace(url, "127.0.0.1", "localhost", 1)
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, c := context.WithTimeout(context.Background(), 3*time.Second)
		defer c()
		srv.Shutdown(sctx)
	}()
	fmt.Printf("touchgrass dashboard: %s\nworkspace: %s\nPress Ctrl+C to stop.\n", url, ws.Root)
	if !*noOpen {
		go func() { time.Sleep(300 * time.Millisecond); openBrowser(url) }()
	}
	go a.CatchUp()
	if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func runningDashboard(port int, root string) string {
	c := &http.Client{Timeout: 700 * time.Millisecond}
	for p := port; p < port+5; p++ {
		url := fmt.Sprintf("http://localhost:%d/", p)
		resp, err := c.Get(url + "api/status")
		if err != nil {
			continue
		}
		var st struct{ Workspace string }
		json.NewDecoder(resp.Body).Decode(&st)
		resp.Body.Close()
		if st.Workspace != "" && strings.EqualFold(filepath.Clean(st.Workspace), filepath.Clean(root)) {
			return url
		}
	}
	return ""
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Open this in your browser:", url)
	}
}

// reorder moves flags before positional arguments so "add <url> --eval" works with the flag package.
func reorder(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && !isBoolFlag(a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func isBoolFlag(f string) bool {
	switch strings.TrimLeft(f, "-") {
	case "eval", "prompt", "json", "open", "no-open", "force", "yes", "browser", "referral", "refresh":
		return true
	}
	return false
}

func hasFlag(args []string, f string) bool {
	for _, a := range args {
		if a == f {
			return true
		}
	}
	return false
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func scoreText(j store.Job) string {
	if j.Score == nil {
		return "–"
	}
	return fmt.Sprintf("%.1f", *j.Score)
}

func short(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n-1]) + "…"
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
