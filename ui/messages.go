package ui

import (
	"time"

	"github.com/eqms/actop/cli"
	"github.com/eqms/actop/update"
)

type tickMsg time.Time

type listResultMsg struct {
	items []cli.ListItem
	err   error
}

type statsResultMsg struct {
	entries []cli.StatsEntry
	ts      time.Time
	err     error
}

type systemStatusMsg struct {
	status *cli.SystemStatus
	err    error
}

type volumesResultMsg struct {
	volumes []cli.Volume
	err     error
}

type imagesResultMsg struct {
	images []cli.Image
	err    error
}

type actionDoneMsg struct {
	action string
	id     string
	err    error
}

type execFinishedMsg struct{ err error }

// The log messages name their session: one still in flight when its screen
// closes is delivered to whatever screen is on top by then.
type logLinesMsg struct {
	session *logSession
	lines   []string
}

type logStreamEndMsg struct {
	session *logSession
	err     error
}

type updatesMsg struct{ result update.Result }
