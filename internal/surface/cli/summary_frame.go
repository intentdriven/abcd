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
// 80; the renderer draws at most 52 columns of it), the colour rung (Mono off a terminal, and on one the ladder NO_COLOR,
// TERM=dumb and noColor bring to Mono), the locale (no UTF-8, the ASCII
// glyphs), and whether a link is drawn as a hyperlink (only on a terminal). It is the one place a summary's frame is read, so every adopting
// command draws alike.
func summaryFrame(w io.Writer, noColor bool) summary.Frame {
	var f *os.File
	if file, ok := streamOf(w).(*os.File); ok {
		f = file
	}
	cols, _ := term.Size(f, os.Getenv)
	mode, tty := term.Mono, bannerTTY(w)
	if tty {
		mode = term.ResolveColorMode(os.Getenv, noColor)
	}
	return summary.Frame{Width: cols, Mode: mode, ASCII: !term.UTF8Locale(os.Getenv), Links: tty}
}

// writeSummary draws m on w in the frame summaryFrame reads.
func writeSummary(w io.Writer, m summary.Model, noColor bool) {
	for _, l := range summary.Render(m, summaryFrame(w, noColor)) {
		fmt.Fprintln(w, l)
	}
}
