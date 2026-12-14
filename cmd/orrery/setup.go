package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yulunwang/orrery/core/setup"
)

func runSetup(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runPlan(ctx, fs, args, out, setup.SetupPlan, "Setup")
}

func runUninstall(ctx context.Context, fs *flag.FlagSet, args []string, out output) int {
	return runPlan(ctx, fs, args, out, setup.UninstallPlan, "Uninstall")
}

func runPlan(ctx context.Context, fs *flag.FlagSet, args []string, out output, plan setup.Planner, verb string) int {
	dryRun := fs.Bool("dry-run", false, "show what would change without changing anything")
	yes := fs.Bool("yes", false, "apply every step without asking")
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	sys := setup.OS{}
	observe := func(ctx context.Context) (setup.Host, error) { return setup.Observe(ctx, sys) }
	run := &setup.Run{Sys: sys}

	if *dryRun {
		h, err := observe(ctx)
		if err != nil {
			return out.fail(err)
		}
		steps := plan(h, run)
		if *out.json {
			return out.writeJSON(map[string]any{"steps": steps})
		}
		printSteps(out.stdout, steps)
		return 0
	}
	if *out.json && !*yes {
		return out.fail(errors.New("--json needs --yes or --dry-run, because it cannot ask before each step"))
	}

	in := bufio.NewReader(os.Stdin)
	opts := setup.Options{Logf: func(format string, a ...any) {
		if !*out.json {
			fmt.Fprintf(out.stdout, "==> "+format+"\n", a...)
		}
	}}
	if !*yes {
		opts.Confirm = func(s setup.Step) bool { return confirm(out.stdout, in, s) }
	}
	manual, err := setup.Execute(ctx, run, observe, plan, opts)
	if err != nil {
		return out.fail(err)
	}
	if *out.json {
		return out.writeJSON(map[string]any{"done": true, "manual": manual})
	}
	fmt.Fprintf(out.stdout, "%s finished.\n", verb)
	for _, s := range manual {
		fmt.Fprintf(out.stdout, "Still to do yourself: %s. %s\n", s.Title, s.Detail)
	}
	return 0
}

func printSteps(w io.Writer, steps []setup.Step) {
	for _, s := range steps {
		mark := "todo"
		switch {
		case s.Done:
			mark = "done"
		case s.Manual:
			mark = "you "
		}
		fmt.Fprintf(w, "[%s] %s\n", mark, s.Title)
		if s.Detail != "" && !s.Done {
			fmt.Fprintf(w, "       %s\n", s.Detail)
		}
	}
}

func confirm(w io.Writer, in *bufio.Reader, s setup.Step) bool {
	fmt.Fprintf(w, "%s\n", s.Title)
	if s.Detail != "" {
		fmt.Fprintf(w, "  %s\n", s.Detail)
	}
	fmt.Fprint(w, "Apply this step? [y/N] ")
	line, _ := in.ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}
