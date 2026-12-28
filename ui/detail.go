package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/redact"
)

// detailScreen shows one container's configuration, metrics and
// (redacted) environment.
type detailScreen struct {
	app   *App
	id    string
	vp    viewport.Model
	ready bool
}

func newDetailScreen(app *App, id string) *detailScreen {
	return &detailScreen{app: app, id: id}
}

func (d *detailScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		switch m.String() {
		case "q", "esc":
			return nil, nil
		}
	case tea.WindowSizeMsg:
		d.ready = false
	}
	var cmd tea.Cmd
	d.vp, cmd = d.vp.Update(msg)
	return d, cmd
}

func (d *detailScreen) content() string {
	c, ok := d.app.store.Get(d.id)
	if !ok {
		return styleDim.Render("container disappeared")
	}
	var b strings.Builder
	line := func(k, v string) {
		fmt.Fprintf(&b, "%s %s\n", styleDim.Render(pad(k, 10)), v)
	}
	b.WriteString(styleTitle.Render(safe(c.ID)) + "\n\n")
	line("image", safe(c.Image))
	line("state", stateStyle(c.State).Render(safe(c.State)))
	line("created", c.Created.Local().Format("2006-01-02 15:04:05"))
	if !c.Started.IsZero() {
		line("started", c.Started.Local().Format("2006-01-02 15:04:05"))
	}
	line("ip", safe(c.IP))
	if len(c.Ports) > 0 {
		ports := make([]string, len(c.Ports))
		for i, p := range c.Ports {
			ports[i] = fmt.Sprintf("localhost:%d→%d/%s", p.HostPort, p.ContainerPort, safe(p.Proto))
		}
		line("ports", strings.Join(ports, ", "))
	}
	line("cpus", fmt.Sprintf("%d", c.CPUs))
	if c.Sample.MemLimit > 0 {
		line("memory", byteSize(c.Sample.MemUsage)+" / "+byteSize(c.Sample.MemLimit))
	}
	if c.Sample.PIDs > 0 {
		line("pids", fmt.Sprintf("%d", c.Sample.PIDs))
	}

	if c.History != nil && c.History.CPU.Len() > 1 {
		b.WriteString("\n" + styleColHead.Render("HISTORY (~2 min)") + "\n")
		line("cpu %", sparkline(c.History.CPU.Values(), 60, 10)+
			fmt.Sprintf("  %.1f%%", c.Sample.CPUPercent))
		line("mem %", sparkline(c.History.Mem.Values(), 60, 10)+
			fmt.Sprintf("  %.0f%%", lastValue(c.History.Mem.Values())))
	}

	b.WriteString("\n" + styleColHead.Render("ENV") + "\n")
	if len(c.Env) == 0 {
		b.WriteString(styleDim.Render("(none)") + "\n")
	}
	for _, env := range c.Env {
		key, value, found := strings.Cut(env, "=")
		if !found {
			b.WriteString(safe(env) + "\n")
			continue
		}
		// redact.Env masks secret-like values; safe strips escapes from the
		// rest, which redact.Env passes through verbatim.
		b.WriteString(safe(key) + "=" + safe(redact.Env(key, value)) + "\n")
	}
	return b.String()
}

func lastValue(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	return vs[len(vs)-1]
}

func (d *detailScreen) view(width, height int) string {
	if !d.ready {
		d.vp = viewport.New()
		d.vp.SetWidth(width)
		d.vp.SetHeight(max(height-2, 1))
		d.ready = true
	}
	d.vp.SetContent(d.content())
	return d.vp.View() + "\n" + styleDim.Render("q/esc back · j/k scroll")
}
