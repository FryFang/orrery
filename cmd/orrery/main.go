// Command orrery manages streaming from one host to every screen in the home.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Usage: orrery <command> [flags]

Commands:
  status                        Show the tailnet and streaming engine state
  doctor                        Check that this host is set up correctly
  pair <PIN> --name N [--role R] Finish pairing a Moonlight client and set its permissions
  clients                       List paired clients and their permissions
  acl                           Print a Tailscale policy that opens only the streaming ports
  version                       Print the Orrery version

Every command accepts --json for machine-readable output.
`

// command is one subcommand. It receives its own flag set so it can add
// flags before parsing.
type command func(ctx context.Context, fs *flag.FlagSet, args []string, out output) int

var commands = map[string]command{
	"status":  runStatus,
	"doctor":  runDoctor,
	"pair":    runPair,
	"clients": runClients,
	"acl":     runACL,
	"version": runVersion,
}

// output carries the writers and the --json choice to a command.
type output struct {
	stdout, stderr io.Writer
	json           *bool
}

func (o output) writeJSON(v any) int {
	enc := json.NewEncoder(o.stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return 1
	}
	return 0
}

func (o output) fail(err error) int {
	if *o.json {
		o.writeJSON(map[string]string{"error": err.Error()})
	} else {
		fmt.Fprintln(o.stderr, "orrery:", err)
	}
	return 1
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	name := args[0]
	if name == "help" || name == "-h" || name == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "orrery: unknown command %q\n\n%s", name, usage)
		return 2
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := output{stdout: stdout, stderr: stderr, json: fs.Bool("json", false, "print machine-readable JSON")}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return cmd(ctx, fs, args[1:], out)
}

// parse parses flags that may appear before or after positional arguments and
// returns the positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

func runVersion(_ context.Context, fs *flag.FlagSet, args []string, out output) int {
	if _, err := parse(fs, args); err != nil {
		return 2
	}
	if *out.json {
		return out.writeJSON(map[string]string{"version": version})
	}
	fmt.Fprintln(out.stdout, "orrery", version)
	return 0
}
