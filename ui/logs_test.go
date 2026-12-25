package ui

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
	"github.com/eqms/actop/config"
)

// scriptedLogs is a client whose `container logs` is a shell script.
type scriptedLogs struct {
	*cli.MockClient
	script string
}

func (s scriptedLogs) LogsCmd(string, bool) *exec.Cmd {
	return exec.Command("/bin/sh", "-c", s.script) // #nosec G204 -- fixed test scripts
}

func openLogs(t *testing.T, script string) (*logsScreen, tea.Cmd) {
	t.Helper()
	app := NewApp(scriptedLogs{&cli.MockClient{}, script}, config.Default(), "test")
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	l := newLogsScreen(app, "web")
	t.Cleanup(l.close)
	return l, l.start()
}

// pump feeds the stream to the screen the way Bubble Tea does, rendering
// after every message, until the stream ends. It returns the message count.
func pump(t *testing.T, l *logsScreen, cmd tea.Cmd) int {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	n := 0
	for cmd != nil && !l.ended {
		if time.Now().After(deadline) {
			t.Fatalf("stream did not end; %d messages, %d lines", n, len(l.lines))
		}
		_, cmd = l.update(cmd())
		l.view(120, 40)
		n++
	}
	return n
}

// Every message costs a redraw of the whole buffer, so a burst of lines must
// arrive as few messages, or the UI is dead until the last one is through.
func TestLogBurstArrivesInBatches(t *testing.T) {
	l, cmd := openLogs(t, `i=0; while [ $i -lt 5000 ]; do i=$((i+1)); echo "line $i"; done`)
	n := pump(t, l, cmd)
	if n > 100 {
		t.Errorf("5000 lines took %d messages, want a few batches", n)
	}
	if len(l.lines) != maxLogLines || l.lines[len(l.lines)-1] != "line 5000" {
		t.Errorf("kept %d lines ending in %q, want the last %d", len(l.lines), l.lines[len(l.lines)-1], maxLogLines)
	}
}

// A quiet container's single line must not wait for company.
func TestLogSingleLineShowsPromptly(t *testing.T) {
	l, cmd := openLogs(t, `echo hello; sleep 30`)
	start := time.Now()
	l.update(cmd())
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("line took %s to arrive", d)
	}
	if !strings.Contains(l.view(120, 40), "hello") {
		t.Error("line not shown")
	}
}

// One oversized line used to end the stream and, as reopening replays the
// log, hide everything after it for good.
func TestLogOversizedLineIsCutNotFatal(t *testing.T) {
	l, cmd := openLogs(t, `head -c 3000000 /dev/zero | tr '\0' x; echo; echo after`)
	pump(t, l, cmd)
	if l.err != nil {
		t.Errorf("stream error: %v", l.err)
	}
	if len(l.lines) != 2 || l.lines[1] != "after" {
		t.Fatalf("got %d lines, want the cut one and \"after\"", len(l.lines))
	}
	if n := len(l.lines[0]); n > 8<<10 || !strings.HasSuffix(l.lines[0], "…") {
		t.Errorf("oversized line kept %d bytes, want it cut and marked with …", n)
	}
}

// The line count alone does not bound memory or redraw time.
func TestLogBufferIsBoundedInBytes(t *testing.T) {
	l, cmd := openLogs(t, `l=$(head -c 4000 /dev/zero | tr '\0' x)
i=0; while [ $i -lt 1500 ]; do i=$((i+1)); echo "$i $l"; done`)
	pump(t, l, cmd)
	total := 0
	for _, s := range l.lines {
		total += len(s)
	}
	if total > 2<<20 {
		t.Errorf("buffer holds %d bytes, want at most 2 MiB", total)
	}
	if last := l.lines[len(l.lines)-1]; !strings.HasPrefix(last, "1500 ") {
		t.Errorf("newest line missing, last is %.10q", last)
	}
}

func TestLogFailureShowsReason(t *testing.T) {
	l, cmd := openLogs(t, `echo "disk on fire" >&2; exit 1`)
	pump(t, l, cmd)
	if v := l.view(120, 40); !strings.Contains(v, "disk on fire") {
		t.Errorf("the CLI's reason is missing:\n%s", v)
	}
}

// A message still in flight when its screen closes reaches whatever is on
// top next -- another container's log, for one.
func TestLogMessageFromClosedScreenIsIgnored(t *testing.T) {
	old, cmd := openLogs(t, `echo "from the old one"; sleep 30`)
	late := cmd()
	old.close()

	l, _ := openLogs(t, `sleep 30`)
	if _, next := l.update(late); next != nil {
		t.Error("a foreign message must not start a second reader")
	}
	if len(l.lines) != 0 {
		t.Errorf("shows another container's output: %q", l.lines)
	}
}

// Closing runs in the update loop, so a descendant that still holds the pipe
// must not block it.
func TestLogCloseDoesNotBlock(t *testing.T) {
	l, cmd := openLogs(t, `sleep 5 & echo up; wait`)
	l.update(cmd())
	start := time.Now()
	l.close()
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("close blocked the UI for %s", d)
	}
}

func TestLogKeepsScrollPosition(t *testing.T) {
	l, cmd := openLogs(t, `i=0; while [ $i -lt 200 ]; do i=$((i+1)); echo "line $i"; done; sleep 1; echo newest; sleep 30`)
	for len(l.lines) < 200 {
		_, cmd = l.update(cmd())
	}
	l.view(120, 40)
	l.update(key('k'))
	before := l.view(120, 40)
	l.update(cmd())
	if len(l.lines) != 201 {
		t.Fatalf("got %d lines, want 201", len(l.lines))
	}
	if after := l.view(120, 40); after != before {
		t.Error("a new line must not move a view that was scrolled up")
	}
}

// A container writing as fast as it can must not turn into redraws as fast
// as the machine can.
func TestLogFloodIsPaced(t *testing.T) {
	l, cmd := openLogs(t, `yes "all work and no play"`)
	n := 0
	for start := time.Now(); time.Since(start) < time.Second; n++ {
		_, cmd = l.update(cmd())
	}
	if n > 25 {
		t.Errorf("%d redraws in a second, want about 20 at most", n)
	}
}

// Once the buffer is full, every new line pushes an old one out; text the
// user scrolled up to must stay put regardless.
func TestLogKeepsScrollPositionWhenFull(t *testing.T) {
	l, _ := openLogs(t, `sleep 30`)
	l.view(120, 40)
	full := make([]string, maxLogLines)
	for i := range full {
		full[i] = fmt.Sprintf("line %d", i)
	}
	l.append(full)
	for range 5 {
		l.update(key('k'))
	}
	before := l.view(120, 40)
	l.append([]string{"new 1", "new 2", "new 3"})
	if after := l.view(120, 40); after != before {
		t.Error("the text moved although the view was scrolled up")
	}
}

// Sanitizing runs in the update loop, so a batch of long lines has to be
// bounded in bytes as well: more than the buffer holds is wasted time.
func TestLogBatchIsBoundedInBytes(t *testing.T) {
	_, cmd := openLogs(t, `yes "$(head -c 4000 /dev/zero | tr '\0' x)"`)
	msg, ok := cmd().(logLinesMsg)
	if !ok {
		t.Fatal("no lines")
	}
	total := 0
	for _, s := range msg.lines {
		total += len(s)
	}
	if limit := maxLogBytes + maxLogLine; total > limit {
		t.Errorf("batch holds %d bytes, want at most %d", total, limit)
	}
}
