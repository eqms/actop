// actop — a ctop-like terminal UI for Apple Container.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
	"github.com/eqms/actop/config"
	"github.com/eqms/actop/redact"
	"github.com/eqms/actop/ui"
	"github.com/eqms/actop/update"
	"github.com/eqms/actop/upgrade"
)

var (
	version = "dev"
	build   = "unknown"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "update-container" {
		os.Exit(runUpdateContainer(os.Args[2:]))
	}

	showVersion := flag.Bool("v", false, "print version and exit")
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		_, _ = fmt.Fprintf(out, "Usage:\n  actop [-v]\n  actop update-container [-y]   update Apple Container, restarting running containers\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("actop version %s, build %s\n", version, build)
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v (using defaults)\n", err)
	}

	app := ui.NewApp(cli.New(), cfg, version)
	// alt-screen is requested by the model's View in Bubble Tea v2
	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "actop: %v\n", err)
		os.Exit(1)
	}
}

// runUpdateContainer wires upgrade.Runner to the real CLI, GitHub and the
// terminal, and returns the exit code: 0 when everything came back, 1 when
// the report needs attention or the run was refused.
func runUpdateContainer(args []string) int {
	fs := flag.NewFlagSet("update-container", flag.ContinueOnError)
	yes := fs.Bool("y", false, "do not ask before stopping running containers")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	// Ctrl+C and a closed terminal window (SIGHUP) reach the whole foreground
	// process group. Apple's updater should stop on them; actop must not, or
	// the service stays down -- the Runner decides what a cancelled context
	// still allows. A handler (unlike signal.Ignore) is reset on exec, so the
	// updater still gets the default behaviour.
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	// With the output piped, Ctrl+C also ends the reader. Go would then kill
	// actop on its next line of progress; registered, the write just fails.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)

	r := &upgrade.Runner{
		Client: cli.New(),
		Latest: func(ctx context.Context) (string, bool) {
			return (&update.Checker{}).Latest(ctx, "container")
		},
		Script: update.ContainerScript,
		RunScript: func(ctx context.Context, path string) error {
			// #nosec G204 -- path is the update.ContainerScript constant
			cmd := exec.CommandContext(ctx, path)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			return cmd.Run()
		},
		Confirm: confirmer(ctx, os.Stdin, os.Stdout, *yes),
		Out:     os.Stdout,
	}

	rep, err := r.Run(ctx)
	if err != nil {
		printError(os.Stderr, err)
		return 1
	}
	rep.Write(os.Stdout)
	if !rep.OK() {
		return 1
	}
	return 0
}

// confirmer returns the yes/no prompt for the Runner. Cancelling ctx answers
// no: a blocked terminal read cannot be interrupted, so it is left behind.
func confirmer(ctx context.Context, in io.Reader, out io.Writer, yes bool) func(string) bool {
	return func(q string) bool {
		if yes {
			return true
		}
		_, _ = fmt.Fprintf(out, "%s [y/N] ", q)
		answer := make(chan string, 1)
		go func() {
			s, _ := bufio.NewReader(in).ReadString('\n')
			answer <- s
		}()
		select {
		case s := <-answer:
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "y", "yes", "j", "ja":
				return true
			}
		case <-ctx.Done():
			_, _ = fmt.Fprintln(out)
		}
		return false
	}
}

// printError sanitizes: the error can quote CLI stderr, and with it text that
// containers chose.
func printError(w io.Writer, err error) {
	_, _ = fmt.Fprintf(w, "actop update-container: %s\n", redact.Line(err.Error()))
}
