package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

const defaultBinary = "container"

const (
	// defaultMaxOutput caps the JSON a single CLI call may produce. Labels,
	// env and process arguments come from whoever built the image, so an
	// oversized response has to fail the poll rather than grow the process
	// until the OS kills it.
	defaultMaxOutput = 64 << 20 // 64 MiB
	// maxStderr bounds the diagnostic text kept for error classification.
	maxStderr = 64 << 10 // 64 KiB
	// waitDelay bounds Wait once the process itself is done or killed. A
	// child that spawned its own children leaves them holding the inherited
	// pipes; without this, Wait blocks on those descendants indefinitely and
	// takes the calling goroutine -- for log sessions, the UI -- with it.
	waitDelay = time.Second
	// LogTail is how many of the last log lines LogsCmd replays before it
	// follows. Without a limit the CLI prints the whole log first.
	LogTail = 2000
)

// ErrOutputTooLarge indicates a CLI call produced more output than allowed.
var ErrOutputTooLarge = errors.New("container CLI output exceeds limit")

// ExecClient runs the real container CLI. The zero value is usable; New
// exists for symmetry with the other constructors.
type ExecClient struct {
	// binary and maxOutput are overridden in tests; empty/zero means default.
	binary    string
	maxOutput int
}

func New() *ExecClient { return &ExecClient{} }

func (c *ExecClient) bin() string {
	if c.binary == "" {
		return defaultBinary
	}
	return c.binary
}

func (c *ExecClient) limit() int {
	if c.maxOutput <= 0 {
		return defaultMaxOutput
	}
	return c.maxOutput
}

// run executes the CLI and returns stdout, bounded by limit(). Errors are
// mapped to ErrAPIServerDown / ErrNotFound where stderr allows it.
func (c *ExecClient) run(ctx context.Context, args ...string) ([]byte, error) {
	// #nosec G204 -- fixed binary, args passed as an array (never a shell);
	// caller-supplied names are guarded by the POSIX "--" terminator below
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	cmd.WaitDelay = waitDelay
	// Out of the terminal's foreground group: only ctx ends these calls, not a
	// Ctrl+C that hits `system start` while it brings the service back. They
	// have no terminal input, so being in the background does not matter.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	explain := CaptureStderr(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("container %v: %w", args, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("container %v: %w", args, err)
	}

	// Read one byte past the cap so "exactly at the limit" stays valid and
	// only genuine overflow is rejected.
	limit := c.limit()
	out, readErr := io.ReadAll(io.LimitReader(stdout, int64(limit)+1))
	if readErr == nil && len(out) > limit {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("container %v: %w", args, ErrOutputTooLarge)
	}

	err = cmd.Wait()
	if readErr != nil {
		return nil, fmt.Errorf("container %v: read output: %w", args, readErr)
	}
	if err != nil {
		return nil, explain(err)
	}
	return out, nil
}

// CaptureStderr keeps a bounded copy of cmd's stderr. The returned function
// turns the error of cmd.Wait into ErrAPIServerDown, ErrNotFound or a
// CLIError quoting it. Call it before cmd is started.
func CaptureStderr(cmd *exec.Cmd) func(error) error {
	stderr := &capBuffer{cap: maxStderr}
	cmd.Stderr = stderr
	return func(err error) error {
		if err == nil {
			return nil
		}
		args := cmd.Args[1:]
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			// context timeout, pipes still held after WaitDelay, ...
			return fmt.Errorf("container %v: %w", args, err)
		}
		// ee.Stderr is only populated by Output(); use the captured buffer
		s := stderr.String()
		if mapped := classifyStderr(s); mapped != nil {
			return mapped
		}
		return &CLIError{Args: args, Stderr: s, ExitCode: ee.ExitCode()}
	}
}

// capBuffer keeps at most cap bytes and discards the rest, reporting every
// write as successful so a chatty process is truncated, not aborted.
type capBuffer struct {
	buf bytes.Buffer
	cap int
}

func (b *capBuffer) Write(p []byte) (int, error) {
	if room := b.cap - b.buf.Len(); room > 0 {
		if len(p) > room {
			b.buf.Write(p[:room])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

func (b *capBuffer) String() string { return b.buf.String() }

func (c *ExecClient) List(ctx context.Context, all bool) ([]ListItem, error) {
	args := []string{"ls", "--format", "json"}
	if all {
		args = []string{"ls", "-a", "--format", "json"}
	}
	out, err := c.run(ctx, args...)
	if err != nil {
		return nil, err
	}
	var items []ListItem
	if err := json.Unmarshal(out, &items); err != nil {
		return nil, fmt.Errorf("parse ls output: %w", err)
	}
	return items, nil
}

func (c *ExecClient) Stats(ctx context.Context) ([]StatsEntry, error) {
	out, err := c.run(ctx, "stats", "--no-stream", "--format", "json")
	if err != nil {
		return nil, err
	}
	var entries []StatsEntry
	if err := json.Unmarshal(out, &entries); err != nil {
		return nil, fmt.Errorf("parse stats output: %w", err)
	}
	return entries, nil
}

func (c *ExecClient) Inspect(ctx context.Context, id string) (*ListItem, error) {
	out, err := c.run(ctx, "inspect", "--", id)
	if err != nil {
		return nil, err
	}
	// inspect returns a single-element array
	var items []ListItem
	if err := json.Unmarshal(out, &items); err != nil {
		return nil, fmt.Errorf("parse inspect output: %w", err)
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return &items[0], nil
}

func (c *ExecClient) SystemStatus(ctx context.Context) (*SystemStatus, error) {
	out, err := c.run(ctx, "system", "status", "--format", "json")
	if err != nil {
		return nil, err
	}
	var st SystemStatus
	if err := json.Unmarshal(out, &st); err != nil {
		return nil, fmt.Errorf("parse system status: %w", err)
	}
	return &st, nil
}

func (c *ExecClient) Volumes(ctx context.Context) ([]Volume, error) {
	out, err := c.run(ctx, "volume", "ls", "--format", "json")
	if err != nil {
		return nil, err
	}
	var vols []Volume
	if err := json.Unmarshal(out, &vols); err != nil {
		return nil, fmt.Errorf("parse volume ls output: %w", err)
	}
	return vols, nil
}

func (c *ExecClient) Images(ctx context.Context) ([]Image, error) {
	out, err := c.run(ctx, "image", "ls", "--format", "json")
	if err != nil {
		return nil, err
	}
	var imgs []Image
	if err := json.Unmarshal(out, &imgs); err != nil {
		return nil, fmt.Errorf("parse image ls output: %w", err)
	}
	return imgs, nil
}

// Names and IDs are user-chosen and could start with "-"; the POSIX "--"
// terminator keeps the CLI from parsing them as flags.

func (c *ExecClient) VolumeDelete(ctx context.Context, name string) error {
	_, err := c.run(ctx, "volume", "delete", "--", name)
	return err
}

func (c *ExecClient) ImageDelete(ctx context.Context, ref string) error {
	_, err := c.run(ctx, "image", "delete", "--", ref)
	return err
}

func (c *ExecClient) Start(ctx context.Context, id string) error {
	_, err := c.run(ctx, "start", "--", id)
	return err
}

func (c *ExecClient) Stop(ctx context.Context, id string) error {
	_, err := c.run(ctx, "stop", "--", id)
	return err
}

func (c *ExecClient) Kill(ctx context.Context, id string) error {
	_, err := c.run(ctx, "kill", "--", id)
	return err
}

func (c *ExecClient) Delete(ctx context.Context, id string) error {
	_, err := c.run(ctx, "delete", "--", id)
	return err
}

func (c *ExecClient) SystemStop(ctx context.Context) error {
	_, err := c.run(ctx, "system", "stop")
	return err
}

// SystemStart declines the default-kernel install instead of prompting:
// output is captured and there is no terminal to answer on, so the prompt
// would stall until the context expires. After an update the kernel is
// already in place.
func (c *ExecClient) SystemStart(ctx context.Context) error {
	_, err := c.run(ctx, "system", "start", "--disable-kernel-install")
	return err
}

func (c *ExecClient) LogsCmd(id string, follow bool) *exec.Cmd {
	args := []string{"logs"}
	if follow {
		args = append(args, "--follow")
	}
	args = append(args, "-n", strconv.Itoa(LogTail), "--", id)
	// #nosec G204 -- fixed binary, args as an array, id behind "--"
	cmd := exec.Command(c.bin(), args...)
	// the logs screen may kill this while descendants hold its pipes
	cmd.WaitDelay = waitDelay
	return cmd
}

func (c *ExecClient) ExecCmd(id string, shell ...string) *exec.Cmd {
	args := append([]string{"exec", "-it", "--", id}, shell...)
	// #nosec G204 -- fixed binary, args as an array; shell comes from the
	// config allowlist (config.ShellAllowed) or a fixed probe string
	cmd := exec.Command(c.bin(), args...)
	cmd.WaitDelay = waitDelay
	return cmd
}

// versionPattern pulls the three-component version out of the CLI banner,
// which also carries build and commit information.
var versionPattern = regexp.MustCompile(`\d+\.\d+\.\d+`)

// Version returns the container CLI version. apiServerVersion from
// `system status` is deliberately not reused: it is empty while the API
// server is stopped, which is exactly the state a user is in right after
// `container system stop` -- immediately before updating.
func (c *ExecClient) Version(ctx context.Context) (string, error) {
	out, err := c.run(ctx, "--version")
	if err != nil {
		return "", err
	}
	v := versionPattern.FindString(string(out))
	if v == "" {
		return "", fmt.Errorf("parse container version: no version in %q", string(out))
	}
	return v, nil
}
