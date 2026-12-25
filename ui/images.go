package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/eqms/actop/cli"
)

// imagesScreen is the images tab: a read-only list with delete action.
type imagesScreen struct {
	app    *App
	cursor listCursor
}

func newImagesScreen(app *App) *imagesScreen {
	return &imagesScreen{app: app}
}

func (s *imagesScreen) rows() []cli.Image {
	imgs := make([]cli.Image, len(s.app.images))
	copy(imgs, s.app.images)
	sort.Slice(imgs, func(i, j int) bool {
		return imgs[i].Configuration.Name < imgs[j].Configuration.Name
	})
	return imgs
}

func imageNames(rows []cli.Image) []string {
	names := make([]string, len(rows))
	for i, r := range rows {
		names[i] = r.Configuration.Name
	}
	return names
}

func (s *imagesScreen) selected() *cli.Image {
	rows := s.rows()
	if len(rows) == 0 {
		return nil
	}
	return &rows[s.cursor.index(imageNames(rows))]
}

func (s *imagesScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	if s.cursor.key(key.String(), imageNames(s.rows())) {
		return s, nil
	}
	switch key.String() {
	case "q", "ctrl+c":
		return s, tea.Quit
	case "h", "?":
		return s, s.app.push(newHelpScreen())
	case "enter":
		if img := s.selected(); img != nil {
			return s, s.app.push(newImageMenu(s.app, img.Configuration.Name))
		}
	case "D":
		if img := s.selected(); img != nil {
			return s, s.app.push(imageDeleteConfirm(s.app, img.Configuration.Name))
		}
	}
	return s, nil
}

// imageDeleteConfirm is shared by the D hotkey and the enter menu.
func imageDeleteConfirm(app *App, ref string) *confirmScreen {
	q := fmt.Sprintf("delete image %q?", safe(ref))
	return newConfirmScreen(q, imageDeleteCmd(app.client, ref))
}

func (s *imagesScreen) view(width, height int) string {
	rows := s.rows()

	refWidth := 12
	for _, img := range rows {
		if w := displayWidth(img.Configuration.Name); w > refWidth {
			refWidth = w
		}
	}

	var b strings.Builder
	head := []string{pad("REFERENCE", refWidth), pad("DIGEST", 12), pad("CREATED", 17), "VARIANTS"}
	b.WriteString(styleColHead.Render(strings.Join(head, "  ")))
	b.WriteString("\n")

	names := imageNames(rows)
	selected := s.cursor.index(names)
	start, end := s.cursor.window(names, height, 1)
	for i, img := range rows[start:end] {
		cells := []string{
			pad(img.Configuration.Name, refWidth),
			pad(img.ShortDigest(), 12),
			pad(img.Configuration.CreationDate.Local().Format("2006-01-02 15:04"), 17),
			fmt.Sprintf("%d", len(img.Variants)),
		}
		line := strings.Join(cells, "  ")
		if start+i == selected {
			line = styleSelected.Render(line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	if len(rows) == 0 {
		b.WriteString(styleDim.Render("no images"))
		b.WriteString("\n")
	}
	return b.String()
}
