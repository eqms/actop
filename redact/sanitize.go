package redact

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// Line strips ANSI escape sequences (CSI/OSC/DCS/...), all control characters
// except tab, and Unicode's bidirectional controls from s. Container output
// crosses a trust boundary: a process can emit OSC 52 (clipboard write),
// title-set or query sequences that the host terminal would act on when the
// line is rendered. The bidi controls reorder what is drawn, so a name could
// read as a different one in a delete prompt; right-to-left letters
// themselves are kept.
func Line(s string) string {
	s = ansi.Strip(s)
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return r
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f,
			unicode.Is(unicode.Bidi_Control, r):
			return -1
		}
		return r
	}, s)
}
