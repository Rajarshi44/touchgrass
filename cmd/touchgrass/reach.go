package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/reach"
)

func progressLine(s string) { fmt.Fprintln(os.Stderr, s+"…") }

func cmdPeople(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("people", flag.ContinueOnError)
	site := fs.String("site", "", "the company's own website, when touchgrass finds the wrong one")
	refresh := fs.Bool("refresh", false, "read their pages again")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: touchgrass people <id> [--site acme.com] [--refresh]")
	}
	v, err := a.Reach(fs.Arg(0))
	if err != nil {
		return err
	}
	if !v.Done || *site != "" || *refresh {
		if v, err = a.FindPeople(ctx, fs.Arg(0), *site, progressLine); err != nil {
			return err
		}
	}
	sure := ""
	if v.Site != "" && !v.SiteSure {
		sure = "  (found by name only: check that this is them, or pass --site)"
	}
	fmt.Printf("%s: %s%s\n\n", v.Company, v.Site, sure)
	for _, n := range v.Notes {
		fmt.Println(n)
	}
	for _, x := range v.People {
		fmt.Println(strings.TrimSuffix(x.Name+", "+x.Role, ", "))
		if x.Months >= 12 {
			fmt.Printf("   %d years or more there\n", x.Months/12)
		}
		if x.Why != "" {
			fmt.Println("   " + x.Why)
		}
		if x.Email != "" {
			from := "shown on " + x.EmailFrom
			if x.EmailFrom == "you" {
				from = "added by you"
			}
			fmt.Printf("   %s  (%s)\n", x.Email, from)
		} else {
			fmt.Println("   no public email")
		}
		for _, l := range []string{x.LinkedIn, x.GitHub, x.Site} {
			if l != "" {
				fmt.Println("   " + l)
			}
		}
	}
	if len(v.People) == 0 {
		fmt.Println("Their pages name nobody.")
	}
	for _, i := range v.Inboxes {
		fmt.Printf("\nShared inbox: %s  (shown on %s)\n", i.Email, i.From)
	}
	fmt.Println("\nLook for others yourself:")
	for _, s := range v.Searches {
		fmt.Printf("   %s: %s\n", s.Label, s.URL)
	}
	fmt.Printf("\nDraft a message: touchgrass message %s \"<name>\" [--referral]\n", fs.Arg(0))
	return nil
}

// cmdInsights shows what employees say about a company.
func cmdInsights(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("company insights", flag.ContinueOnError)
	refresh := fs.Bool("refresh", false, "ask the web again")
	sum := fs.Bool("sum", false, "have your AI say what the reviews agree on (one AI call)")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("usage: touchgrass company insights <name> [--refresh] [--sum]")
	}
	name := strings.Join(fs.Args(), " ")
	v, err := a.Company(name)
	if err == nil && (v.Insights == nil || *refresh) {
		v, err = a.ReadInsights(ctx, name, "", progressLine)
	}
	if err == nil && *sum {
		v, err = a.SumUpInsights(ctx, name)
	}
	if err != nil {
		return err
	}
	in := v.Insights
	fmt.Println(v.Name)
	if in.Empty() {
		fmt.Println("Nobody seems to have written about working there.")
	}
	for _, r := range in.Ratings {
		of := ""
		if r.Of != "" {
			of = " (listed as " + r.Of + ")"
		}
		fmt.Printf("  %.1f of 5 on %s, %d reviews%s  %s\n", r.Score, r.Site, r.Count, of, r.URL)
	}
	if s := in.Summary; s != nil {
		for _, x := range s.Like {
			fmt.Println("  + " + x.Text)
		}
		for _, x := range s.Dislike {
			fmt.Println("  - " + x.Text)
		}
		for _, q := range s.Ask {
			fmt.Println("  Ask: " + q)
		}
	}
	section := func(title string, n int) {
		if n > 0 {
			fmt.Println("\n" + title)
		}
	}
	section("People who offer referrals", len(in.Offers))
	for _, o := range in.Offers {
		fmt.Printf("  %s (%s, %s)\n    %s\n", o.Title, o.Site, o.Date, o.URL)
	}
	section("Reviews", len(in.Voices))
	for _, x := range in.Voices {
		fmt.Printf("  %s (%s)\n", x.Title, strings.Trim(strings.Join([]string{x.Site, x.Role, x.Date}, ", "), ", "))
		for _, l := range [][2]string{{"+ ", x.Good}, {"- ", x.Bad}, {"  ", x.Text}} {
			if l[1] != "" {
				fmt.Println("    " + l[0] + l[1])
			}
		}
	}
	for _, l := range []struct {
		title string
		notes []reach.Note
	}{{"Pay", in.Pay}, {"Interviews", in.Interviews}, {"News", in.News}} {
		section(l.title, len(l.notes))
		for _, x := range l.notes {
			fmt.Printf("  %s (%s)\n", x.Title, strings.Trim(x.Site+", "+x.Date, ", "))
			if x.Text != "" {
				fmt.Println("    " + x.Text)
			}
			fmt.Println("    " + x.URL)
		}
	}
	return nil
}

func cmdMessage(ctx context.Context, a *app.App, args []string) error {
	fs := flag.NewFlagSet("message", flag.ContinueOnError)
	referral := fs.Bool("referral", false, "ask for a referral, or for a short talk when you don't know them")
	note := fs.String("note", "", "what you think about their work, in your own words")
	prompt := fs.Bool("prompt", false, "print the prompt instead of calling an AI (paste it into any chat)")
	save := fs.String("save", "", "check and save the JSON answer you got from any AI chat, from this file")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		return errors.New(`usage: touchgrass message <id> "<name>" [--referral] [--note ...] [--prompt] [--save answer.json]`)
	}
	id, who, kind := fs.Arg(0), strings.Join(fs.Args()[1:], " "), reach.Cold
	if *referral {
		kind = reach.Referral
	}
	var d reach.Draft
	switch {
	case *prompt:
		sys, user, err := a.ReachPrompt(ctx, id, who, kind, *note)
		if err != nil {
			return err
		}
		fmt.Println(sys + "\n\n" + user)
		return nil
	case *save != "":
		b, err := os.ReadFile(*save)
		if err != nil {
			return err
		}
		if d, err = a.SaveReach(ctx, id, who, kind, *note, string(b)); err != nil {
			return err
		}
	default:
		var err error
		if d, err = a.DraftReach(ctx, id, who, kind, *note, progressLine); err != nil {
			return err
		}
	}
	fmt.Printf("%s\n\nRead these before you send it:\n", d.Angle)
	for _, r := range d.Read {
		fmt.Printf("  %s\n  %s\n  %s\n\n", r.Title, r.URL, r.Why)
	}
	fmt.Printf("--- Email\nSubject: %s\n\n%s\n\n--- LinkedIn note (%d characters)\n%s\n\n--- One follow-up, a week later\n%s\n", d.Subject, d.Email, len([]rune(d.LinkedIn)), d.LinkedIn, d.FollowUp)
	if d.Blurb != "" {
		fmt.Printf("\n--- For their referral form\n%s\n", d.Blurb)
	}
	if len(d.Claims) > 0 {
		fmt.Println("\n--- Where each statement comes from")
		for _, c := range d.Claims {
			from := c.Source
			if c.URL != "" {
				from = c.URL
			}
			fmt.Printf("  “%s”\n     %s: “%s”\n", c.Text, from, c.Quote)
		}
	}
	if len(d.Problems) > 0 {
		fmt.Println("\nCheck before sending:")
		for _, p := range d.Problems {
			fmt.Println("  - " + p)
		}
	}
	fmt.Println("\ntouchgrass does not send messages. Copy it, make it yours, and send it yourself.")
	return nil
}
