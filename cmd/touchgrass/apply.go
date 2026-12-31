package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/apply"
)

func cmdApply(ctx context.Context, a *app.App, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "batch":
			if len(args) < 2 {
				return errors.New("usage: touchgrass apply batch <id> <id> ...")
			}
			var ids []string
			for _, x := range args[1:] {
				j, err := a.DB.Get(x)
				if err != nil {
					return err
				}
				ids = append(ids, j.ID)
			}
			r, err := a.ApplyBatch(ctx, ids, func(p string) { fmt.Fprintln(os.Stderr, p) })
			printBatch(r)
			return err
		case "auto":
			r, err := a.AutoApply(ctx, func(p string) { fmt.Fprintln(os.Stderr, p) })
			printBatch(r)
			return err
		}
	}
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "send without asking (still stops for questions it can't answer)")
	inBrowser := fs.Bool("browser", false, "fill it in the touchgrass browser window and let me finish it there")
	force := fs.Bool("force", false, "apply even if touchgrass says you already applied or the posting has closed")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: touchgrass apply <job id> [--yes] [--browser]   |   apply batch <id>...   |   apply auto")
	}
	j, err := a.DB.Get(fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Opening the application form for %s — %s and filling it in (nothing is sent yet)…\n", j.Company, j.Title)
	x, err := a.PrepareApplication(ctx, j.ID, *force)
	var block *app.SendBlock
	if errors.As(err, &block) {
		return fmt.Errorf("%s\nTo apply anyway: touchgrass apply %s --force", block.Why, j.ID[:6])
	}
	if err != nil {
		return err
	}
	printAnswers(x)
	if *inBrowser || x.State == "sign_in" || x.State == "captcha" {
		return finishInBrowser(ctx, a, x)
	}
	if x.State == "failed" {
		return fmt.Errorf("couldn't fill it: %s (try --browser)", x.Reason)
	}
	in := bufio.NewReader(os.Stdin)
	if x.State == "needs_you" {
		fmt.Println("\nThese need your answer (Enter to skip an optional one):")
		answers := map[string]string{}
		for _, an := range apply.Missing(x.Answers) {
			hint := ""
			if len(an.Options) > 0 {
				hint = " [" + strings.Join(an.Options, " / ") + "]"
			}
			fmt.Printf("  %s%s: ", an.Label, hint)
			line, _ := in.ReadString('\n')
			answers[an.ID] = strings.TrimSpace(line)
		}
		if x, err = a.SetAnswers(x.ID, answers); err != nil {
			return err
		}
		if x.State != "ready" {
			fmt.Println("Still missing answers. Finish it in the browser with: touchgrass apply", j.ID[:6], "--browser")
			return nil
		}
	}
	if !*yes {
		fmt.Printf("\nSend this application to %s now? [y/N] ", j.Company)
		line, _ := in.ReadString('\n')
		if !strings.EqualFold(strings.TrimSpace(line), "y") && !strings.EqualFold(strings.TrimSpace(line), "yes") {
			fmt.Println("Not sent. It stays ready on the dashboard (the job's page).")
			return nil
		}
	}
	x, err = a.SubmitApplication(ctx, x.ID, *force)
	if err != nil {
		return err
	}
	switch x.State {
	case "submitted":
		fmt.Printf("Sent. %s is marked as applied.\n", j.Company)
		if x.Shot != "" {
			fmt.Println("Screenshot:", x.Shot)
		}
		return nil
	case "in_browser":
		return waitForUser(ctx, a, x)
	}
	return fmt.Errorf("not sent: %s", x.Reason)
}

func finishInBrowser(ctx context.Context, a *app.App, x app.Application) error {
	x, err := a.OpenInBrowser(ctx, x.ID)
	if err != nil {
		return err
	}
	return waitForUser(ctx, a, x)
}

// waitForUser keeps the command alive while the user finishes in the browser window.
func waitForUser(ctx context.Context, a *app.App, x app.Application) error {
	fmt.Println("\nThe form is open in the touchgrass browser window. Sign in, solve any CAPTCHA, check the answers and press Submit there.")
	fmt.Println("touchgrass records it when the site confirms (Ctrl+C to stop waiting; you can also mark it on the dashboard).")
	end := time.Now().Add(45 * time.Minute)
	for time.Now().Before(end) {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(3 * time.Second):
		}
		if y, err := a.GetApplication(x.ID); err == nil && y.State == "submitted" {
			fmt.Printf("Recorded: you applied to %s.\n", y.Company)
			return nil
		}
	}
	return nil
}

func printAnswers(x app.Application) {
	fmt.Printf("\n%s — %s: %s", x.Company, x.Title, x.State)
	if x.Reason != "" {
		fmt.Printf(" (%s)", x.Reason)
	}
	fmt.Println()
	for _, an := range x.Answers {
		if an.Source == "skipped" && !an.Required {
			continue
		}
		v := an.Answer
		if an.Kind == "file" {
			v = filepath.Base(v)
		}
		mark := " "
		if an.Need != "" || an.Failed != "" {
			mark = "!"
			v = firstNonEmptyStr(an.Need, an.Failed)
		}
		fmt.Printf(" %s %-48s %-40s %s\n", mark, short(an.Label, 48), short(v, 40), an.Source)
	}
	if x.Shot != "" {
		fmt.Println("Filled form:", x.Shot)
	}
}

func firstNonEmptyStr(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

func printBatch(r app.BatchResult) {
	for _, x := range r.Sent {
		fmt.Printf("sent     %s — %s\n", x.Company, x.Title)
	}
	for _, x := range r.Waiting {
		fmt.Printf("waiting  %s — %s: %s\n", x.Company, x.Title, firstNonEmptyStr(x.Reason, x.State))
	}
	for _, x := range r.Failed {
		fmt.Printf("failed   %s — %s: %s\n", x.Company, x.Title, x.Reason)
	}
	for _, s := range r.Skipped {
		fmt.Println("skipped ", s)
	}
}

func cmdApplications(a *app.App) error {
	xs := a.Applications("")
	if len(xs) == 0 {
		fmt.Println("No applications through touchgrass yet. Try: touchgrass apply <job id>")
		return nil
	}
	for _, x := range xs {
		when := x.Updated.Local().Format("2 Jan 15:04")
		if x.SubmittedAt != nil {
			when = x.SubmittedAt.Local().Format("2 Jan 15:04")
		}
		mail := ""
		if x.EmailSeen != nil {
			mail = " · email confirmed"
		}
		fmt.Printf("%-10s %-12s %s — %s%s\n", x.State, when, short(x.Company, 24), short(x.Title, 50), mail)
	}
	return nil
}

func cmdSites(ctx context.Context, a *app.App, args []string) error {
	if len(args) == 0 {
		sites := a.Sites()
		if len(sites) == 0 {
			fmt.Println("No connected sites. Add one: touchgrass sites add <careers site address>")
		}
		for _, s := range sites {
			state := "not checked yet"
			if s.LastCheck != nil {
				state = map[bool]string{true: "signed in", false: "signed out"}[s.SignedIn]
			}
			fmt.Printf("%-40s %-10s %-16s %s\n", s.Host, s.Kind, state, s.Note)
		}
		return nil
	}
	switch args[0] {
	case "add":
		if len(args) != 2 {
			return errors.New("usage: touchgrass sites add <address>")
		}
		s, err := a.ConnectSite(ctx, args[1])
		if err != nil {
			return err
		}
		fmt.Printf("Opened %s in the touchgrass browser window. Sign in (or create an account) there; touchgrass remembers it.\n", s.Host)
		return nil
	case "remove":
		if len(args) != 2 {
			return errors.New("usage: touchgrass sites remove <host>")
		}
		return a.RemoveSite(args[1])
	case "check":
		sug, _, err := a.CheckSites(ctx)
		if err != nil {
			return err
		}
		if len(sug) == 0 {
			fmt.Println("No status changes on your connected sites.")
		}
		for _, s := range sug {
			fmt.Printf("%s — %s: %s → %s\n  %s\n  accept: touchgrass status %s %s && touchgrass mail dismiss %q\n", s.Company, s.Title, s.Current, s.Suggested, s.Evidence, s.JobID[:6], s.Suggested, s.Key)
		}
		return nil
	}
	return errors.New("usage: touchgrass sites [add <address> | check | remove <host>]")
}
