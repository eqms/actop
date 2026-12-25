package ui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
	"github.com/eqms/actop/config"
	"github.com/eqms/actop/update"
)

const (
	readTimeout   = 4 * time.Second
	actionTimeout = 15 * time.Second
)

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func fetchListCmd(c cli.Client, all bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		items, err := c.List(ctx, all)
		return listResultMsg{items: items, err: err}
	}
}

func fetchStatsCmd(c cli.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		entries, err := c.Stats(ctx)
		return statsResultMsg{entries: entries, ts: time.Now(), err: err}
	}
}

func fetchSystemStatusCmd(c cli.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		st, err := c.SystemStatus(ctx)
		return systemStatusMsg{status: st, err: err}
	}
}

func fetchVolumesCmd(c cli.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		vols, err := c.Volumes(ctx)
		return volumesResultMsg{volumes: vols, err: err}
	}
}

func fetchImagesCmd(c cli.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		imgs, err := c.Images(ctx)
		return imagesResultMsg{images: imgs, err: err}
	}
}

func volumeDeleteCmd(c cli.Client, name string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), actionTimeout)
		defer cancel()
		return actionDoneMsg{action: "volume delete", id: name, err: c.VolumeDelete(ctx, name)}
	}
}

func imageDeleteCmd(c cli.Client, ref string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), actionTimeout)
		defer cancel()
		return actionDoneMsg{action: "image delete", id: ref, err: c.ImageDelete(ctx, ref)}
	}
}

// actionCmd runs a container lifecycle action. Apple Container has neither a
// restart command nor a delete for running containers without --force, so
// "restart" and "remove" are two CLI calls each; the second only runs when
// the stop succeeded. Every call gets its own timeout, since a graceful stop
// alone can use most of one.
func actionCmd(c cli.Client, action, id string) tea.Cmd {
	return func() tea.Msg {
		run := func(f func(context.Context, string) error) error {
			ctx, cancel := context.WithTimeout(context.Background(), actionTimeout)
			defer cancel()
			return f(ctx, id)
		}
		var err error
		switch action {
		case "start":
			err = run(c.Start)
		case "stop":
			err = run(c.Stop)
		case "kill":
			err = run(c.Kill)
		case "delete":
			err = run(c.Delete)
		case "restart":
			if err = run(c.Stop); err == nil {
				err = run(c.Start)
			}
		case "remove":
			if err = run(c.Stop); err == nil {
				err = run(c.Delete)
			}
		}
		return actionDoneMsg{action: action, id: id, err: err}
	}
}

// openURLCmd opens the URL in the default browser via macOS open(1). The URL
// is assembled from CLI-reported ports and addresses, and open(1) launches an
// application or file just as readily as it opens a browser, so the scheme is
// verified before the value is handed over.
func openURLCmd(rawURL string) tea.Cmd {
	return func() tea.Msg {
		u, err := url.Parse(rawURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return actionDoneMsg{action: "open", id: rawURL,
				err: fmt.Errorf("refusing to open %q: not an http(s) URL", rawURL)}
		}
		// #nosec G204 -- fixed binary, one argument past "--", scheme checked
		err = exec.Command("open", "--", u.String()).Start()
		return actionDoneMsg{action: "open", id: rawURL, err: err}
	}
}

// defaultShellProbe picks the best available shell inside the container.
// Fixed string, no user input is ever interpolated.
const defaultShellProbe = `if command -v fish >/dev/null 2>&1; then exec fish; ` +
	`elif command -v zsh >/dev/null 2>&1; then exec zsh; ` +
	`elif command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi`

// shellArgs resolves the configured shell (whitelisted) or the probe chain.
func shellArgs(cfg config.Config) []string {
	if cfg.Shell != "" && config.ShellAllowed(cfg.Shell) {
		return []string{cfg.Shell}
	}
	return []string{"sh", "-c", defaultShellProbe}
}

// execShellCmd suspends the TUI and attaches an interactive shell.
func execShellCmd(c cli.Client, cfg config.Config, id string) tea.Cmd {
	cmd := c.ExecCmd(id, shellArgs(cfg)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return execFinishedMsg{err: err}
	})
}

const (
	// maxLogLine cuts single log lines; the rest of the line is skipped.
	maxLogLine = 4 << 10
	// logBatchDelay is how long lines are collected into one message. Each
	// message redraws the whole buffer, so this bounds the redraws per second
	// no matter how fast a container logs.
	logBatchDelay = 50 * time.Millisecond
)

// logSession streams `container logs --follow` line by line.
type logSession struct {
	lines  chan string
	err    error // why the stream ended; set before lines is closed
	cancel func()
}

func startLogSession(c cli.Client, id string) (*logSession, tea.Cmd, error) {
	cmd := c.LogsCmd(id, true)
	explain := cli.CaptureStderr(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	done := make(chan struct{})
	s := &logSession{
		lines: make(chan string, 256),
		// Runs in the update loop, so it must not wait for the process: the
		// reader below does. Closing the pipe unblocks it even if a
		// descendant of the killed process still holds the other end.
		cancel: func() {
			close(done)
			_ = cmd.Process.Kill()
			_ = stdout.Close()
		},
	}
	go func() {
		defer close(s.lines)
		r := bufio.NewReaderSize(stdout, maxLogLine)
		for {
			line, err := readLogLine(r)
			if err != nil {
				s.err = explain(cmd.Wait())
				if s.err == nil && !errors.Is(err, io.EOF) {
					s.err = err
				}
				return
			}
			select {
			// lines are sanitized where they enter the screen buffer
			// (logsScreen.update), so every rendering path is covered
			case s.lines <- line:
			case <-done:
				_ = cmd.Wait()
				return
			}
		}
	}()
	return s, waitForLogCmd(s), nil
}

// readLogLine returns the next line without its line break. An oversized one
// is cut and marked instead of failing the stream: reopening the view would
// only run into the same line again.
func readLogLine(r *bufio.Reader) (string, error) {
	b, more, err := r.ReadLine()
	if err != nil {
		return "", err
	}
	line := string(b)
	if !more {
		return line, nil
	}
	for more && err == nil {
		_, more, err = r.ReadLine()
	}
	return strings.ToValidUTF8(line, "") + "…", nil
}

// waitForLogCmd delivers the next batch of log lines; the logs screen
// re-issues it after every message (standard Bubble Tea channel consumption).
func waitForLogCmd(s *logSession) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-s.lines
		if !ok {
			return logStreamEndMsg{session: s, err: s.err}
		}
		batch, size := []string{line}, len(line)
		flush := time.After(logBatchDelay)
		for len(batch) < maxLogLines && size < maxLogBytes {
			select {
			case line, ok := <-s.lines:
				if !ok {
					return logLinesMsg{session: s, lines: batch}
				}
				batch = append(batch, line)
				size += len(line)
			case <-flush:
				return logLinesMsg{session: s, lines: batch}
			}
		}
		// A full batch still waits its turn. Meanwhile the pipe fills up and
		// holds back the CLI, which only reads a file.
		<-flush
		return logLinesMsg{session: s, lines: batch}
	}
}

// updateCheckTimeout bounds the whole release check. It runs off the update
// loop, so a slow answer delays nothing visible.
const updateCheckTimeout = 10 * time.Second

// checkUpdatesCmd asks the CLI for the installed container version and the
// checker for the latest releases. It returns nil when the user opted out,
// so no HTTP client is constructed and the CLI is never touched.
func checkUpdatesCmd(c cli.Client, cfg config.Config, version string, ck *update.Checker) tea.Cmd {
	if !cfg.UpdateCheckEnabled() {
		return nil
	}
	if ck == nil {
		ck = &update.Checker{}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
		defer cancel()
		local := map[string]string{"actop": version}
		// A missing or broken container CLI only drops that one component;
		// Run skips entries it cannot parse.
		if v, err := c.Version(ctx); err == nil {
			local["container"] = v
		}
		return updatesMsg{result: ck.Run(ctx, local)}
	}
}
