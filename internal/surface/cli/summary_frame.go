package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// summaryFrame reads where a summary (internal/surface/cli/summary) is drawn
// on w: the window's width (term.Size: the terminal's, else COLUMNS, else
// 80; the renderer draws at most 52 columns of it), the colour rung (Mono off
// a terminal, and on one the ladder NO_COLOR, TERM=dumb and noColor bring to
// Mono), the locale (no UTF-8, the ASCII glyphs), and whether a link is drawn
// as a hyperlink (frameOf). It is the one place a summary's frame is read, so
// every adopting command draws alike.
func summaryFrame(w io.Writer, noColor bool) summary.Frame {
	var f *os.File
	if file, ok := streamOf(w).(*os.File); ok {
		f = file
	}
	cols, _ := term.Size(f, os.Getenv)
	return frameOf(cols, bannerTTY(w), os.Getenv, noColor)
}

// frameOf is the frame for a window cols wide, on a terminal or not: a
// terminal takes the colour ladder, anything else is Mono, and a link is a
// hyperlink only on a terminal the ladder leaves painted. TERM=dumb,
// NO_COLOR and --no-color each make the frame Mono, and a Mono frame carries
// no escape byte, an OSC 8 hyperlink's included.
func frameOf(cols int, tty bool, getenv func(string) string, noColor bool) summary.Frame {
	mode := term.Mono
	if tty {
		mode = term.ResolveColorMode(getenv, noColor)
	}
	return summary.Frame{Width: cols, Mode: mode, ASCII: !term.UTF8Locale(getenv), Links: tty && mode != term.Mono}
}

// writeSummary draws m on w in the frame summaryFrame reads.
func writeSummary(w io.Writer, m summary.Model, noColor bool) {
	for _, l := range summary.Render(m, summaryFrame(w, noColor)) {
		fmt.Fprintln(w, l)
	}
}
