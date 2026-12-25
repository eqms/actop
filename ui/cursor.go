package ui

import "slices"

// listCursor is the selection of a table, modelled on ctop's GridCursor: it
// belongs to a row's ID, not to its position, so a poll that adds, removes or
// reorders rows does not hand the next key to a different one. If the
// selected row is gone, the selection returns to the first.
type listCursor struct {
	id     string
	offset int // first visible row
	page   int // visible rows in the last frame
}

// index returns the position of the selected row in ids.
func (c *listCursor) index(ids []string) int {
	if i := slices.Index(ids, c.id); i >= 0 {
		return i
	}
	c.id, c.offset = "", 0
	if len(ids) > 0 {
		c.id = ids[0]
	}
	return 0
}

// key moves the selection and reports whether k is a movement key.
func (c *listCursor) key(k string, ids []string) bool {
	i, last, page := c.index(ids), len(ids)-1, max(c.page, 1)
	switch k {
	case "j", "down":
		i++
	case "k", "up":
		i--
	case "pgdown", "ctrl+down":
		i += page
		c.offset += page
	case "pgup", "ctrl+up":
		i -= page
		c.offset -= page
	case "g", "home":
		i = 0
	case "G", "end":
		i = last
	default:
		return false
	}
	if last >= 0 {
		c.id = ids[min(max(i, 0), last)]
	}
	return true
}

// window returns the range of rows to draw in the given number of lines,
// scrolled just far enough to contain the selection. height is what the
// screen got for the whole table, other the lines it needs besides the rows;
// before the terminal size is known, everything is drawn.
func (c *listCursor) window(ids []string, height, other int) (start, end int) {
	i, n := c.index(ids), len(ids)
	if height <= 0 {
		return 0, n
	}
	c.page = max(height-other, 1)
	c.offset = min(c.offset, n-c.page, i)
	c.offset = max(c.offset, i-c.page+1, 0)
	return c.offset, min(c.offset+c.page, n)
}
