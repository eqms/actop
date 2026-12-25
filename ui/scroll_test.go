package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
)

const termHeight = 24

func containers(ids ...string) []cli.ListItem {
	items := make([]cli.ListItem, 0, len(ids))
	for _, id := range ids {
		items = append(items, cli.ListItem{ID: id, Status: &cli.Status{State: "running"}})
	}
	return items
}

// longApp has 60 rows in every table, named row00 to row59.
func longApp(tab int) *App {
	app, _ := testApp()
	app.Update(tea.WindowSizeMsg{Width: 160, Height: termHeight})
	ids := make([]string, 0, 60)
	var vols []cli.Volume
	var imgs []cli.Image
	for i := range 60 {
		id := fmt.Sprintf("row%02d", i)
		ids = append(ids, id)
		v, im := cli.Volume{}, cli.Image{}
		v.Configuration.Name, im.Configuration.Name = id, id
		vols, imgs = append(vols, v), append(imgs, im)
	}
	app.Update(listResultMsg{items: containers(ids...)})
	app.Update(volumesResultMsg{volumes: vols})
	app.Update(imagesResultMsg{images: imgs})
	app.switchTab(tab)
	return app
}

func assertVisible(t *testing.T, app *App, what, row string) {
	t.Helper()
	body := app.Body()
	if n := strings.Count(strings.TrimSuffix(body, "\n"), "\n") + 1; n > termHeight {
		t.Errorf("%s: frame has %d lines on a %d-line terminal", what, n, termHeight)
	}
	if !strings.Contains(body, row) {
		t.Errorf("%s: %s is not on screen", what, row)
	}
}

func TestTablesScrollWithSelection(t *testing.T) {
	for tab, name := range tabNames[:3] {
		t.Run(name, func(t *testing.T) {
			app := longApp(tab)
			assertVisible(t, app, "at start", "row00")
			for i := 1; i < 60; i++ {
				app.Update(key('j'))
				assertVisible(t, app, "moving down", fmt.Sprintf("row%02d", i))
			}
			for i := 58; i >= 0; i-- {
				app.Update(key('k'))
				assertVisible(t, app, "moving up", fmt.Sprintf("row%02d", i))
			}
		})
	}
}

// ctop pages with pgup/pgdn and ctrl+up/down.
func TestTablesPage(t *testing.T) {
	for tab, name := range tabNames[:3] {
		t.Run(name, func(t *testing.T) {
			app := longApp(tab)
			app.Body()
			app.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
			if body := app.Body(); strings.Contains(body, "row00") || !strings.Contains(body, "row22") {
				t.Errorf("pgdown did not move by a page:\n%s", body)
			}
			for range 5 {
				app.Update(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModCtrl})
				app.Body()
			}
			assertVisible(t, app, "paged to the end", "row59")
			for range 5 {
				app.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
				app.Body()
			}
			assertVisible(t, app, "paged to the start", "row00")
		})
	}
}

func TestFilterLineStaysOnScreen(t *testing.T) {
	app := longApp(0)
	app.Update(key('G'))
	app.Update(key('f'))
	assertVisible(t, app, "filtering", "filter: ")
	assertVisible(t, app, "filtering", "row59")
}

// A status or error line takes one row from the table.
func TestStatusLineLeavesSelectionVisible(t *testing.T) {
	app := longApp(0)
	app.Update(key('G'))
	app.statusMsg = "something happened"
	assertVisible(t, app, "with status line", "row59")
}

func TestTableOnTinyTerminal(t *testing.T) {
	app := longApp(0)
	for h := 1; h <= 6; h++ {
		app.Update(tea.WindowSizeMsg{Width: 80, Height: h})
		app.Update(key('j'))
		app.Body() // must not panic
	}
}

func selectedID(t *testing.T, app *App) string {
	t.Helper()
	c := app.tabs[0].(*gridScreen).selected()
	if c == nil {
		t.Fatal("nothing selected")
	}
	return c.ID
}

// As in ctop the selection belongs to a container, not to a row: otherwise
// the next key hits whichever container the last poll moved there.
func TestSelectionFollowsContainer(t *testing.T) {
	app, _ := testApp()
	app.Update(listResultMsg{items: containers("b", "c", "d")})
	app.Update(key('j'))
	if got := selectedID(t, app); got != "c" {
		t.Fatalf("selected %q, want c", got)
	}
	app.Update(listResultMsg{items: containers("a", "b", "c", "d")})
	if got := selectedID(t, app); got != "c" {
		t.Errorf("after a container appeared: selected %q, want c", got)
	}
	app.Update(key('r'))
	if got := selectedID(t, app); got != "c" {
		t.Errorf("after reversing the sort: selected %q, want c", got)
	}
}

// The first row counts as selected before any key is pressed, too.
func TestInitialSelectionFollowsContainer(t *testing.T) {
	app, _ := testApp()
	app.Update(listResultMsg{items: containers("b", "c")})
	app.Body()
	app.Update(listResultMsg{items: containers("a", "b", "c")})
	if got := selectedID(t, app); got != "b" {
		t.Errorf("selected %q, want b", got)
	}
}

// ctop goes back to the top when the selected container is gone.
func TestSelectionResetsWhenContainerIsGone(t *testing.T) {
	app, _ := testApp()
	app.Update(listResultMsg{items: containers("a", "b", "c")})
	app.Update(key('G'))
	app.Update(listResultMsg{items: containers("a", "b")})
	if got := selectedID(t, app); got != "a" {
		t.Errorf("selected %q, want a", got)
	}
}
