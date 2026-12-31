package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/Rajarshi44/touchgrass/internal/app"
	"github.com/Rajarshi44/touchgrass/internal/cv"
	"github.com/Rajarshi44/touchgrass/internal/workspace"
)

// cmdStart is what a double click does: the dashboard, with a workspace made on the first run.
func cmdStart(ctx context.Context) error {
	cwd, _ := os.Getwd()
	if _, err := workspace.Find(cwd); errors.Is(err, workspace.ErrNotFound) {
		w, _, err := initWorkspace(workspace.DefaultDir())
		if err != nil {
			return err
		}
		fmt.Println("Created your workspace:", w.Root)
	}
	fmt.Println("Every command: touchgrass help")
	return cmdUI(ctx, []string{"--window"})
}

// openWindow shows the dashboard in a window of its own, or in the browser when there is no Chromium.
func openWindow(url string) {
	if exe := cv.FindBrowser(); exe != "" && exec.Command(exe, "--app="+url).Start() == nil {
		return
	}
	openBrowser(url)
}

// cmdShortcut puts touchgrass where the system keeps its apps, for the current user only.
func cmdShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	var path string
	switch runtime.GOOS {
	case "windows":
		path = filepath.Join(os.Getenv("AppData"), `Microsoft\Windows\Start Menu\Programs\touchgrass.lnk`)
		// Paths go in as environment variables, so no character in them can change the command.
		cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
			`$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:TG_LNK); $s.TargetPath = $env:TG_EXE; $s.WorkingDirectory = $env:TG_DIR; $s.Description = 'Job search'; $s.WindowStyle = 7; $s.Save()`)
		cmd.Env = append(os.Environ(), "TG_LNK="+path, "TG_EXE="+exe, "TG_DIR="+home)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("making the shortcut: %v %s", err, strings.TrimSpace(string(out)))
		}
	case "darwin":
		path = filepath.Join(home, "Applications", "touchgrass.command")
		script := "#!/bin/sh\ncd ~ && exec '" + strings.ReplaceAll(exe, "'", `'\''`) + "'\n"
		if err := writeLauncher(path, script, 0o755); err != nil {
			return err
		}
	default:
		path = filepath.Join(home, ".local/share/applications/touchgrass.desktop")
		quoted := `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%").Replace(exe) + `"`
		entry := "[Desktop Entry]\nType=Application\nName=touchgrass\nComment=Job search\nExec=" + quoted + "\nPath=" + home + "\nTerminal=true\nCategories=Office;\n"
		if err := writeLauncher(path, entry, 0o644); err != nil {
			return err
		}
	}
	fmt.Println("Added:", path)
	fmt.Println("It starts", exe+". Run this again if you move that file.")
	return nil
}

func writeLauncher(path, content string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), mode)
}

func cmdInterview(a *app.App, args []string) error {
	fs := flag.NewFlagSet("interview", flag.ContinueOnError)
	where := fs.String("where", "", "address, video link or phone number")
	minutes := fs.Int("minutes", 60, "how long")
	if err := fs.Parse(reorder(args)); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		return errors.New(`usage: touchgrass interview <id> "2027-01-05 14:00" [--where ...] [--minutes 45]   or   interview <id> none`)
	}
	iv := app.Interview{Minutes: *minutes, Where: *where}
	if when := strings.Join(fs.Args()[1:], " "); when != "none" {
		at, err := app.ParseWhen(when, a.Now().Location())
		if err != nil {
			return err
		}
		iv.At = at
	}
	if !iv.At.IsZero() && iv.At.Before(a.Now()) {
		return fmt.Errorf("%s has passed: check the date", iv.At.Format("Monday 2 January 2006 15:04"))
	}
	j, err := a.SetInterview(fs.Arg(0), iv)
	if err != nil {
		return err
	}
	if iv.At.IsZero() {
		fmt.Printf("%s — %s: no interview set.\n", j.Company, j.Title)
		return nil
	}
	fmt.Printf("%s — %s: interview on %s.\nFor your calendar: touchgrass calendar --out dates.ics\n", j.Company, j.Title, iv.At.Format("Monday 2 January 2006 15:04"))
	return nil
}

func cmdCalendar(a *app.App, args []string) error {
	fs := flag.NewFlagSet("calendar", flag.ContinueOnError)
	out := fs.String("out", "", "write an .ics file for a calendar app")
	if err := fs.Parse(args); err != nil {
		return err
	}
	events := a.Calendar()
	if *out != "" {
		if err := os.WriteFile(*out, []byte(app.ICS(events, a.Now())), 0o644); err != nil {
			return err
		}
		fmt.Printf("%d dates in %s. Open it with your calendar app.\n", len(events), *out)
		return nil
	}
	for _, e := range events {
		fmt.Printf("  %-28s %s\n", e.When(a.Now().Location()), e.Title)
	}
	if len(events) == 0 {
		fmt.Println("No dates yet: save jobs with a last day to apply, or add an interview (touchgrass interview).")
	}
	return nil
}

func cmdQuestions(ctx context.Context, a *app.App, args []string) error {
	n := 40
	answers := slices.Contains(args, "--answers")
	args = slices.DeleteFunc(args, func(s string) bool { return s == "--answers" })
	if len(args) > 0 {
		if v, err := strconv.Atoi(args[0]); err == nil && v > 0 && v <= 200 {
			n = v
		} else {
			return errors.New("usage: touchgrass questions [how many forms, up to 200] [--answers]")
		}
	}
	fmt.Fprintln(os.Stderr, "Reading the application forms of your best matches. Nothing is filled in or sent…")
	r, err := a.CheckForms(ctx, n)
	if err != nil {
		return err
	}
	if r.Required == 0 {
		return errors.New("none of those forms could be read: try again later")
	}
	fmt.Printf("%d forms from %d companies. touchgrass can answer %d of %d required questions (%d%%) without AI; %d forms need nothing more from you.\n",
		r.Forms, r.Forms, r.Answered, r.Required, r.Answered*100/r.Required, r.Complete)
	if answers {
		company := ""
		for _, g := range r.Given {
			if g.Company != company {
				company = g.Company
				fmt.Printf("\n%s\n", company)
			}
			must := ""
			if g.Required {
				must = " *"
			}
			fmt.Printf("  %s%s\n      → %s   (%s)\n", short(g.Question, 160), must, short(g.Answer, 120), g.Source)
		}
	}
	if len(r.Asked) > 0 {
		fmt.Printf("\nAsked most often and still open (%d want a written answer):\n", r.Essays)
		for i, q := range r.Asked {
			if i == 15 {
				break
			}
			fmt.Printf("  %3d×  %s\n", q.Forms, short(q.Question, 100))
		}
		fmt.Println("\nAnswer one once and it is filled in on every form: touchgrass memory, or Settings → Applying.")
	}
	return nil
}
