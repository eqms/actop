package ui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
)

// The log buffer is bounded in lines and in bytes: the viewport measures all
// of it on every refresh.
const (
	maxLogLines = cli.LogTail
	maxLogBytes = 1 << 20
)

// logsScreen streams `container logs --follow` into a viewport.
type logsScreen struct {
	app     *App
	id      string
	session *logSession
	lines   []string
	size    int // bytes in lines
	vp      viewport.Model
	ready   bool
	ended   bool
	err     error
}

func newLogsScreen(app *App, id string) *logsScreen {
	return &logsScreen{app: app, id: id}
}

// start is called by App right after pushing the screen.
func (l *logsScreen) start() tea.Cmd {
	session, wait, err := startLogSession(l.app.client, l.id)
	if err != nil {
		l.ended, l.err = true, err
		return nil
	}
	l.session = session
	return wait
}

func (l *logsScreen) close() {
	if l.session != nil {
		l.session.cancel()
		l.session = nil
	}
}

func (l *logsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		switch m.String() {
		case "q", "esc":
			l.close()
			return nil, nil
		}
	case logLinesMsg:
		if m.session != l.session {
			return l, nil
		}
		l.append(m.lines)
		return l, waitForLogCmd(l.session)
	case logStreamEndMsg:
		if m.session == l.session {
			l.ended, l.err = true, m.err
		}
		return l, nil
	case tea.WindowSizeMsg:
		l.ready = false
	}
	var cmd tea.Cmd
	l.vp, cmd = l.vp.Update(msg)
	return l, cmd
}

// append adds lines to the buffer, drops the oldest beyond its bounds and
// refreshes the viewport: following if it was at the end, otherwise with the
// same text in view.
func (l *logsScreen) append(lines []string) {
	for _, line := range lines {
		// Container stdout is untrusted: strip escape sequences and control
		// chars before the line reaches the terminal renderer.
		line = safe(line)
		l.lines = append(l.lines, line)
		l.size += len(line)
	}
	drop := 0
	for len(l.lines)-drop > maxLogLines || l.size > maxLogBytes {
		l.size -= len(l.lines[drop])
		drop++
	}
	l.lines = slices.Delete(l.lines, 0, drop)
	if !l.ready {
		return
	}
	atBottom, offset := l.vp.AtBottom(), l.vp.YOffset()
	l.vp.SetContent(strings.Join(l.lines, "\n"))
	if atBottom {
		l.vp.GotoBottom()
	} else {
		l.vp.SetYOffset(offset - drop)
	}
}

func (l *logsScreen) view(width, height int) string {
	if !l.ready {
		l.vp = viewport.New()
		l.vp.SetWidth(width)
		l.vp.SetHeight(max(height-2, 1))
		l.vp.SetContent(strings.Join(l.lines, "\n"))
		l.vp.GotoBottom()
		l.ready = true
	}
	status := styleDim.Render("logs: " + safe(l.id) + " · q/esc back · j/k scroll")
	if l.ended {
		suffix := "stream ended"
		if l.err != nil {
			// the error text can quote CLI stderr, which the container writes
			suffix = "stream error: " + safe(l.err.Error())
		}
		status = styleWarn.Render(suffix) + " " + status
	}
	return l.vp.View() + "\n" + status
}
