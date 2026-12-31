package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/Rajarshi44/touchgrass/internal/app"
)

// fitText shows the fit only when it was worked out from the CV.
func fitText(x app.Ranked) string {
	if !x.Compared {
		return "-"
	}
	return strconv.Itoa(x.Fit)
}

func printRanked(xs []app.Ranked) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tFIT\tCOMPANY\tTITLE\tPLACE\tLEVEL\tAPPLY BY\tWHY")
	for _, x := range xs {
		why := make([]string, 0, len(x.Why))
		for _, r := range x.Why {
			why = append(why, r.Text)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", x.Job.ID[:6], fitText(x), short(x.Job.Company, 22), short(x.Job.Title, 46), short(x.Job.Location, 24), x.Job.Level, x.Until, short(strings.Join(why, "; "), 70))
	}
	tw.Flush()
}

func cmdToday(a *app.App) error {
	h, err := a.Home(nil)
	if err != nil {
		return err
	}
	if len(h.Needs) > 0 {
		fmt.Println("Needs you:")
		for _, n := range h.Needs {
			fmt.Printf("  - %s (%s)\n", n.Text, n.Note)
		}
		if h.MoreNeeds > 0 {
			fmt.Printf("  and %d more\n", h.MoreNeeds)
		}
		fmt.Println()
	}
	if len(h.Picks) > 0 {
		if a.HasCV() {
			fmt.Printf("Picked for you from %d jobs:\n", h.Unseen)
		} else {
			fmt.Printf("%d jobs match your titles and places. These are recent ones, in no measured order of fit.\nAdd your CV to see what fits you: touchgrass cv import resume.pdf\n\n", h.Unseen)
		}
		printRanked(h.Picks)
	} else {
		fmt.Println("No jobs to show yet. Run `touchgrass scan`.")
	}
	if len(h.Closing) > 0 {
		fmt.Println("\nClosing soon:")
		for _, c := range h.Closing {
			fmt.Printf("  %s  %s, %s (%s)\n", c.Date, c.Name, c.Org, c.Place)
		}
	}
	return nil
}

func cmdPass(a *app.App, args []string) error {
	undo := hasFlag(args, "--undo")
	var rest []string
	for _, x := range args {
		if x != "--undo" {
			rest = append(rest, x)
		}
	}
	if len(rest) == 0 {
		return errors.New("usage: touchgrass pass <id> [level|place|field|company|pay|closed]   or   touchgrass pass --undo <id>")
	}
	if undo {
		j, err := a.UndoPass(rest[0])
		if err == nil {
			fmt.Printf("%s, %s is back in your list.\n", j.Company, j.Title)
		}
		return err
	}
	reason := ""
	if len(rest) > 1 {
		reason = rest[1]
	}
	j, err := a.Pass(rest[0], reason)
	if err == nil {
		fmt.Printf("%s, %s will not be shown again. Undo: touchgrass pass --undo %s\n", j.Company, j.Title, j.ID[:6])
	}
	return err
}

func cmdProgrammes(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("internships", flag.ContinueOnError)
	open := fs.Bool("open", false, "only those open now")
	country := fs.String("country", "", "a country, or remote")
	track := fs.String("track", "", "save the programme with this link among your jobs")
	check := fs.Bool("check", false, "read the programmes' pages now and say which changed")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *track != "" {
		j, err := a.TrackProgramme(*track)
		if err == nil {
			fmt.Printf("Saved: %s, %s (%s)\n", j.Company, j.Title, j.ID[:6])
		}
		return err
	}
	if *check {
		read, changed, failed := a.WatchProgrammes(ctx)
		fmt.Printf("Read %d pages, %d changed, %d did not open.\n", read, changed, failed)
	}
	var ps []app.ProgrammeView
	for _, p := range a.Programmes() {
		if *open && p.State != "open" || *country != "" && !strings.EqualFold(p.Place, *country) {
			continue
		}
		ps = append(ps, p)
	}
	if *asJSON {
		return printJSON(ps)
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "STATE\tCLOSES\tPROGRAMME\tBY\tPLACE\tPAY\tGIVES\tLINK")
	for _, p := range ps {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", p.State, p.Closes, short(p.Name, 44), short(p.Org, 26), p.Place, p.Pay, strings.Join(p.Gives, ","), p.URL)
	}
	tw.Flush()
	fmt.Println("\nDates come from each programme's own page on the day it was checked. Read the page before you apply.")
	return nil
}

func cmdGrowth(a *app.App, args []string) error {
	g := a.Growth()
	if hasFlag(args, "--json") {
		return printJSON(g)
	}
	fmt.Printf("%d company boards known, %d of them found by your own scans (%d in the last week). %d read in the last 24 hours.\n", g.Boards, g.Found, g.Week, g.ReadDay)
	return nil
}
