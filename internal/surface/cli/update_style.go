package cli

import (
	"fmt"
	"io"
	"os"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The plain output of `abcd update` is drawn in the CLI's short form
// (iss-2612041752017561): an empty line, the title with any mode in grey, an
// empty line, then the body, at most updateWidth columns, one fact per line
// with its context on a grey line beneath, and an empty line to close. What
// the person does not need on the line (the path, the origin, the digest, the
// provenance signer) is in --json, unchanged, and in --verbose.

// updateWidth is the widest a line of update's plain output runs: the margin
// included. A value that cannot be broken without breaking what it is (a
// digest, a signer's address, a command in backticks) stands whole on its line.
const updateWidth = 52

const (
	updateMargin = "  "
	updateIndent = "    "
)

// updateStyle is how one stream's plain output is painted: colour only on a
// terminal, and there only while the colour ladder (NO_COLOR, TERM=dumb) allows
// it.
type updateStyle struct{ colour bool }

// updateStyleFor resolves the style for the stream w.
func updateStyleFor(w io.Writer) updateStyle {
	return updateStyle{colour: bannerTTY(w) && term.ResolveColorMode(os.Getenv, false) != term.Mono}
}

func (s updateStyle) paint(code, text string) string {
	if !s.colour || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (s updateStyle) bold(text string) string  { return s.paint("1", text) }
func (s updateStyle) grey(text string) string  { return s.paint("2", text) }
func (s updateStyle) green(text string) string { return s.paint("32", text) }
func (s updateStyle) red(text string) string   { return s.paint("31", text) }
func (s updateStyle) amber(text string) string { return s.paint("33", text) }

// writeUpdateTitle writes the title block: an empty line, `abcd update` with
// the mode (if any) in grey, an empty line.
func writeUpdateTitle(w io.Writer, s updateStyle, mode string) {
	title := "abcd update"
	if mode != "" {
		title += " " + s.grey(mode)
	}
	fmt.Fprintf(w, "\n%s%s\n\n", updateMargin, title)
}

// updateHead is the opening of update's plain output, modelled on how a
// package manager's upgrade reads: the title block, `Current <version>`, and a
// grey `Checking …` line while the release is looked up. On a terminal the
// checking line is drawn in place and erased when the answer is ready, so the
// answer takes its place; elsewhere it is a plain line.
type updateHead struct {
	w         io.Writer
	st        updateStyle
	current   string // the version the Current line named; "" until named
	pending   bool   // the checking line is drawn and not yet erased
	transient bool   // the checking line is erased in place (a terminal)
}

// startUpdateHead writes the title block, the Current line when current is
// known before the check, and the checking line.
func startUpdateHead(w io.Writer, st updateStyle, mode, current, checking string) *updateHead {
	h := &updateHead{w: w, st: st, transient: updateTransient(w)}
	writeUpdateTitle(w, st, mode)
	if current != "" {
		h.writeCurrent(current)
	}
	if h.transient {
		fmt.Fprint(w, updateMargin+st.grey(checking))
		h.pending = true
	} else {
		fmt.Fprintln(w, updateMargin+st.grey(checking))
	}
	return h
}

func (h *updateHead) writeCurrent(v string) {
	fmt.Fprintf(h.w, "%sCurrent %s\n", updateMargin, h.st.bold(v))
	h.current = v
}

// done erases the checking line if it is still drawn, so what is written next
// takes its place. Safe on a nil head, which is a run that drew none (--json).
func (h *updateHead) done() {
	if h == nil || !h.pending {
		return
	}
	fmt.Fprint(h.w, "\r\x1b[2K")
	h.pending = false
}

// name writes the Current line once the check has said what the installed
// binary is, where it could not be named before the check (the running binary
// is not the file being updated, or is an unversioned build).
func (h *updateHead) name(v string) {
	if h == nil || h.current != "" || v == "" {
		return
	}
	h.done()
	h.writeCurrent(v)
}

// updateTransient reports whether a line written to w can be erased in place:
// a terminal that is not a dumb one.
func updateTransient(w io.Writer) bool {
	t := os.Getenv("TERM")
	return bannerTTY(w) && t != "" && t != "dumb"
}

// updateSub writes text as grey context lines beneath a fact, wrapped to the
// width.
func updateSub(w io.Writer, s updateStyle, text string) {
	for _, l := range updateWrap(text, updateWidth-len(updateIndent)) {
		fmt.Fprintln(w, updateIndent+s.grey(l))
	}
}

// updateLabelled writes one verbose detail as a grey line beneath a fact: the
// label padded to one column, then the value whole, as a field: it can be a
// signer's address or a path read from outside.
func updateLabelled(w io.Writer, s updateStyle, label, value string) {
	fmt.Fprintln(w, updateIndent+s.grey(fmt.Sprintf("%-10s%s", label, wholeField(summaryFrame(w, false), value))))
}

// updatePlain writes text at the margin, wrapped to the width: the closing
// line that says what to do (a refusal's remedy, the check's next step).
func updatePlain(w io.Writer, text string) {
	for _, l := range updateWrap(text, updateWidth-len(updateMargin)) {
		fmt.Fprintln(w, updateMargin+l)
	}
}

// updateWrap wraps text to limit columns, never breaking inside a code span,
// so a command the text names can still be copied from one line. The spans
// are paired by the tree's one rule, through mdrecord.CodeSpanRanges: a word
// that starts inside a span joins the word before it.
func updateWrap(text string, limit int) []string {
	spans := mdrecord.CodeSpanRanges(text)
	inSpan := func(i int) bool {
		for _, sp := range spans {
			if sp[0] < i && i < sp[1] {
				return true
			}
		}
		return false
	}
	var words []string
	start := -1
	for i, r := range text + " " {
		if !unicode.IsSpace(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start < 0 {
			continue
		}
		if f := text[start:i]; len(words) > 0 && inSpan(start) {
			words[len(words)-1] += " " + f
		} else {
			words = append(words, f)
		}
		start = -1
	}
	return textwidth.Greedy(words, limit)
}

// transientProgress is the download's progress line on a terminal: the core
// rewrites it in place and leaves it open, and clear erases it once the
// download is over, so a finished download leaves no line behind.
type transientProgress struct {
	f     *os.File
	wrote bool
}

func (p *transientProgress) Write(b []byte) (int, error) {
	p.wrote = true
	return p.f.Write(b)
}

// clear erases the progress line, if one was drawn. Safe on a nil receiver,
// which is the progress of a stream that is not a terminal.
func (p *transientProgress) clear() {
	if p == nil || !p.wrote {
		return
	}
	fmt.Fprint(p.f, "\r\x1b[2K")
	p.wrote = false
}

// writer is p as the io.Writer the core takes: nil, never a typed nil, when
// there is no terminal to draw on.
func (p *transientProgress) writer() io.Writer {
	if p == nil {
		return nil
	}
	return p
}
