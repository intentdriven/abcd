// Package board is the status board's one renderer (spc-2610031844142274): two
// views, the product thinker's and the facilitator's, each in two forms, text
// for a Terminal or a pipe and a markdown list a host session pastes unchanged.
//
// It takes the board's data and returns lines. It never writes to a stream and
// never reads the environment: the front door reads the window, the colour rung
// and the locale and hands them in a Frame, so every view and form is a golden
// test. It holds its own colour rungs rather than importing internal/term,
// which carries raw-mode terminal code the transport-agnostic core does not
// depend on (spc-2610030944505997, open question 2).
package board

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// View is whose view of the board is drawn.
type View int

const (
	// Product is the product thinker's view, the default: what is being
	// built, the next three things, and how many more wait.
	Product View = iota
	// Facilitator is the facilitator's view: every row of the full board, with
	// each planned row's spec and a lane's in-flight mark.
	Facilitator
)

// Form is how the lines are drawn.
type Form int

const (
	// Text is for a Terminal or a pipe: fitted or wrapped to the window.
	Text Form = iota
	// Markdown is a list for a host session to paste unchanged: no escape
	// byte, no fitted title, every line the label, a blank or a list item.
	Markdown
)

// Rung is how much colour the Terminal shows, the front door's reading of the
// colour ladder (term.ResolveColorMode) in the core's own terms.
type Rung int

const (
	// Mono paints nothing: a pipe, NO_COLOR, --no-color, a dumb terminal.
	Mono Rung = iota
	// Ansi16 paints the sixteen colours.
	Ansi16
	// Ansi256 paints the 256-colour set.
	Ansi256
	// TrueColor paints 24-bit colour, the only rung the view label is painted at.
	TrueColor
)

// Frame is what the front door read about where the board is drawn.
type Frame struct {
	View  View
	Form  Form
	Width int  // the window's columns; ignored by Markdown
	Rung  Rung // Mono in a pipe, under NO_COLOR and --no-color
	ASCII bool // no UTF-8 locale: the plain-text symbols and ellipsis
}

// Row is one of the facilitator's labelled rows, already worded by the front
// door (the presence, peers, inbox, oracle and reviews readers live there):
// a label and its value, and the lines nested one level under it.
type Row struct {
	Label string
	Text  string
	Items []string
}

// Input is everything the views draw from.
type Input struct {
	Dir    string
	Status *statusblock.Block
	Rows   []Row
	// Version is the installed version, the same core.VersionInfo
	// `abcd --version` reports; it is drawn as the board's last line in both
	// views and both forms (spc-2610100613109045, decision 4), and the line is
	// left out only when no version is handed in.
	Version core.VersionInfo
	// Merges is facilitator.mode as the merge gate resolves it
	// (spc-2610161609350616): the default branch's committed configuration
	// beside the machine layer. It is drawn as the facilitator: line just above
	// the version line in both views and both forms; nil draws no line.
	Merges *Merges
	// Drive is the drive's state as the front door read it from the stored value
	// (spc-2611141617199772 step 5), nil where there is none to show.
	Drive *Drive
	// InUse is the copy of abcd answering, drawn near the top in both views
	// and both forms (dcn-2612041812481804): under the facilitator's heading,
	// under the product view's label; nil draws nothing.
	InUse *InUse
}

// Drive is a drive's state as the board draws it. The product thinker's view
// draws its word and its until alone, as its first building line, in place of
// "nothing right now" where nothing else is building, since that view carries
// no record id and no command (spc-2610031844142274; dcn-2611280725169564). The
// facilitator's view draws the whole line as its drive: row, the line the
// drive's own terminal and `abcd implement status` print.
type Drive struct {
	// State is the word: working, waiting, stalled or stopped.
	State string
	// Until is the wait's named end as the front door words it ("14:00"), ""
	// where the wait names none.
	Until string
	// Line is the whole line (loop.DriveLine).
	Line string
}

// Merges is facilitator.mode and the layer and origin that set it, or, when the
// mode could not be read, the refusal. It is drawn under its own label,
// `facilitator:` (iss-2610262034286775), naming the mode, whose setting it is
// and what becomes of a ready pull request, and never as a bare `mode`, which
// is abcd mode's word for whose answer the loop waits on.
type Merges struct {
	Mode    string // human or auto
	Layer   string // bundled, machine, repo, …
	Origin  string // the file that set it, or "bundled"
	Refused string // the read's refusal; Mode is unset when this is
	// HomeRefused says a refused home decided the mode, so Origin is the
	// reason, not a file.
	HomeRefused bool
}

// productMeasure caps how wide a title runs in the product thinker's view: the
// window, up to 100 columns (open question 4).
const productMeasure = 100

// label is the first line of a view: whose view it is.
func label(v View) string {
	if v == Facilitator {
		return "view for the facilitator"
	}
	return "view for the product thinker"
}

// Render draws the board in the frame's view and form.
func Render(in Input, f Frame) []string {
	name := label(f.View)
	head := name
	if f.Form == Text && f.Rung == TrueColor {
		state := statusline.StateProductThinker
		if f.View == Facilitator {
			state = statusline.StateFacilitator
		}
		head = statusline.PaintRole(state, name)
	}
	out := []string{head}
	if f.Form == Markdown {
		out = append(out, "")
	}
	// The copy in use stands near the top: in the facilitator's view under
	// the checkout's heading, as a row is laid, so the label, the heading and
	// the version line stay the only rows at column 0; in the product view
	// under the label.
	if f.View == Facilitator {
		out = append(out, facilitator(in, f, inUseLines(in.InUse, f, "  "))...)
	} else {
		out = append(out, inUseLines(in.InUse, f, "")...)
		out = append(out, product(in, f)...)
	}
	if f.View != Facilitator {
		if t := mergesText(in.Merges, f.View); t != "" {
			l := facilitatorLabel + t
			switch f.Form {
			case Markdown:
				out = append(out, "- "+l)
			case Text:
				// Laid as a facilitator row is, with a hanging indent, so
				// fitWindow's hard break never cuts it mid-word.
				out = append(out, wrap(l, f.Width)...)
			default:
				out = append(out, l)
			}
		}
	}
	if l := versionLine(in.Version, f); l != "" {
		out = append(out, l)
	}
	if f.Form == Text {
		out = fitWindow(out, f.Width)
	}
	return out
}

// facilitatorLabel opens the line, with its own space: it is a column longer
// than the other rows' labels.
const facilitatorLabel = "facilitator: "

// mergesText is the facilitator: line without its label: the mode, whose
// setting it is in the ruling's words (the project enforces auto, prevents it,
// or leaves it to each contributor, dcn-2611252132144530) and where it was
// set, and what the merge gate does with a ready pull request in it
// (landing's mergeGate): under human it merges once
// the technical facilitator approves, under auto autonomously once a review
// pair passes. The facilitator view says it of the head. A refused read says
// the mode was not read and carries the refusal; a refused home names itself,
// not a file. The text is masked: an origin or a refusal can carry what a
// configuration file wrote.
func mergesText(m *Merges, v View) string {
	if m == nil {
		return ""
	}
	if m.Refused != "" {
		return termsafe.Sanitize("not read (" + m.Refused + ")")
	}
	whose := "the project prevents auto, set in " + m.Origin
	switch {
	case m.Layer == "repo" && m.Mode == "auto":
		whose = "the project enforces it, set in " + m.Origin
	case m.Layer == "repo":
	case m.Layer == "home":
		whose = "left to each contributor: HOME is not your account's own, so no setting of yours is read here"
	case m.HomeRefused:
		whose = "left to each contributor: abcd could not read your own settings file safely"
	case m.Layer == "machine":
		whose = "left to each contributor: this computer's, set in " + m.Origin
	default:
		whose = "left to each contributor: not set, the bundled default"
	}
	outcome := "merges once the technical facilitator approves"
	if m.Mode == "auto" {
		outcome = "merges autonomously, once a review pair passes"
	}
	if v == Facilitator {
		outcome += " the head"
	}
	return termsafe.Sanitize(m.Mode + " (" + whose + "): " + outcome)
}

// versionLine is the board's last line, the installed version as `abcd
// --version` names it (abcd v0.13.4): masked, since it is stamped at build
// time, and a list item in markdown, so the page's fence rule holds for it as
// for every other line. The first line stays the view label alone.
func versionLine(v core.VersionInfo, f Frame) string {
	if v.Version == "" {
		return ""
	}
	l := termsafe.Sanitize(strings.TrimSpace(v.Name + " " + v.Version))
	if f.Form == Markdown {
		return "- " + l
	}
	return l
}

// escape matches one SGR colour sequence, the only escape the board draws.
var escape = regexp.MustCompile("\x1b\\[[0-9;]*m")

// fitWindow keeps every text line within width columns: a line already inside
// is left as drawn, and one wider (a label or a count line in a window too
// narrow for it) is drawn without its colour and broken by display width, so
// the window bounds the board whatever its size (A7).
func fitWindow(lines []string, width int) []string {
	if width < 1 {
		return lines
	}
	var out []string
	for _, l := range lines {
		plain := escape.ReplaceAllString(l, "")
		if textwidth.Columns(plain) <= width {
			out = append(out, l)
			continue
		}
		out = append(out, textwidth.Break(plain, width)...)
	}
	return out
}

// symbols are the three state marks and the ellipsis, in UTF-8 or plain text.
type symbols struct{ building, next, count, ellipsis string }

func symbolsFor(f Frame) symbols {
	if f.ASCII && f.Form == Text {
		return symbols{"*", "o", "-", "..."}
	}
	return symbols{"●", "○", "•", "…"}
}

// sgr wraps text in one of the sixteen foreground colours, at any rung above
// Mono, and in nothing in the markdown form.
func sgr(f Frame, code int, text string) string {
	if f.Form != Text || f.Rung == Mono {
		return text
	}
	return fmt.Sprintf("\x1b[%dm%s\x1b[39m", code, text)
}

// title is a row's title as drawn: masked, then fitted to the room left on a
// text line, whole in markdown.
func title(f Frame, s string, room int, sym symbols) string {
	s = termsafe.Sanitize(s)
	if f.Form == Markdown {
		return s
	}
	return textwidth.Fit(s, room, sym.ellipsis)
}

// product is the product thinker's view below its label: one line per intent
// being built, the head and the next READY intents up to three, and a count.
func product(in Input, f Frame) []string {
	sym := symbolsFor(f)
	measure := min(f.Width, productMeasure)
	item := func(s string) string {
		if f.Form == Markdown {
			return "- " + s
		}
		return s
	}
	line := func(mark, word string, code int, t string) string {
		prefix := mark + " " + word + ": "
		return item(sgr(f, code, mark+" "+word+":") + " " + title(f, t, measure-textwidth.Columns(prefix), sym))
	}

	var building, next []string
	ready, parked := 0, 0
	if b := in.Status; b != nil {
		seen := map[string]bool{}
		for _, r := range b.Now {
			switch {
			case r.Lane != nil && !seen[r.ID]:
				seen[r.ID] = true
				building = append(building, r.Title)
			case r.NextUp:
				next = append(next, r.Title)
				ready++
			}
		}
		for _, r := range b.Next {
			next = append(next, r.Title)
			ready++
		}
		parked = len(b.Later)
	}

	var out []string
	if in.Drive != nil {
		out = append(out, driveLine(in.Drive, f, sym))
	} else if len(building) == 0 {
		out = append(out, item(sgr(f, 32, sym.building+" building:")+" nothing right now"))
	}
	for _, t := range building {
		out = append(out, line(sym.building, "building", 32, t))
	}
	shown := min(len(next), 3)
	if shown == 0 {
		out = append(out, item(sgr(f, 36, sym.next+" next:")+" nothing is ready"))
	}
	for _, t := range next[:shown] {
		out = append(out, line(sym.next, "next", 36, t))
	}
	more := "no more ready"
	if n := ready - shown; n > 0 {
		more = fmt.Sprintf("%d more ready", n)
	}
	waiting := "nothing parked"
	if parked > 0 {
		waiting = fmt.Sprintf("%d parked", parked)
	}
	return append(out, item(sym.count+" "+more+", "+waiting))
}

// entry is one line of the facilitator's view at its nesting depth.
type entry struct {
	depth int
	text  string
}

// labelWidth is the column a labelled row's value starts at, the full board's
// own alignment ("work tiers: " is the longest label it pads; the facilitator:
// line, a column longer, carries its own space).
const labelWidth = 12

// driveLine is the product thinker's building line for the drive's state: the
// word, and the until where the wait names one, masked, and nothing else of the
// line, so no record id or command reaches this view.
func driveLine(d *Drive, f Frame, sym symbols) string {
	text := "drive " + termsafe.Sanitize(d.State)
	if d.Until != "" {
		text += " until " + termsafe.Sanitize(d.Until)
	}
	label := sym.building + " building:"
	if f.Form == Markdown {
		return "- " + label + " " + text
	}
	return sgr(f, 32, label) + " " + text
}

// facilitator is the full board below its label, in its own order: the
// directory, each labelled row with its nested lines, then the status block,
// each Now and Next row carrying its spec and a lane's in-flight mark.
func facilitator(in Input, f Frame, afterHeading []string) []string {
	es := []entry{{0, "abcd — " + termsafe.Sanitize(in.Dir)}}
	// Every row is masked here, whoever worded it, so a row can never add a
	// line or touch the page's fence.
	for _, r := range in.Rows {
		text := termsafe.Sanitize(r.Text)
		if r.Label != "" {
			text = fmt.Sprintf("%-*s%s", labelWidth, termsafe.Sanitize(r.Label)+":", text)
		}
		es = append(es, entry{1, text})
		for _, it := range r.Items {
			es = append(es, entry{2, termsafe.Sanitize(it)})
		}
	}
	if in.Drive != nil {
		es = append(es, entry{1, fmt.Sprintf("%-*s%s", labelWidth, "drive:", termsafe.Sanitize(in.Drive.Line))})
	}
	if b := in.Status; b != nil {
		es = append(es, entry{1, fmt.Sprintf("%-*sNow %d · Next %d · Later %d", labelWidth, "status:", len(b.Now), len(b.Next), len(b.Later))})
		for _, list := range []struct {
			name string
			rows []statusblock.Row
		}{{"Now", b.Now}, {"Next", b.Next}} {
			es = append(es, entry{2, list.name + ":"})
			if len(list.rows) == 0 {
				es = append(es, entry{3, "(none)"})
			}
			for _, r := range list.rows {
				es = append(es, entry{3, statusRow(r)})
			}
		}
		noun := "intents"
		if len(b.Later) == 1 {
			noun = "intent"
		}
		es = append(es, entry{2, fmt.Sprintf("Later: %d %s", len(b.Later), noun)})
	}
	if t := mergesText(in.Merges, f.View); t != "" {
		es = append(es, entry{1, facilitatorLabel + t})
	}

	var out []string
	for i, e := range es {
		indent := strings.Repeat("  ", e.depth)
		if f.Form == Markdown {
			out = append(out, indent+"- "+e.text)
		} else {
			out = append(out, wrap(indent+e.text, f.Width)...)
		}
		// The lines laid under the heading (the copy in use) follow it whole,
		// however many lines the heading wrapped to.
		if i == 0 {
			out = append(out, afterHeading...)
		}
	}
	return out
}

// wrap lays one text line at width columns with a hanging indent four columns
// past its own, breaking at spaces and, where one word is wider than its line,
// inside the word by display width, so no line runs past the window.
func wrap(s string, width int) []string {
	if width < 1 {
		return []string{s}
	}
	hang := len(s) - len(strings.TrimLeft(s, " ")) + 4
	rest := max(width-hang, 1)
	var out []string
	for i, l := range textwidth.Hang(s, width, rest) {
		limit, pad := width, ""
		if i > 0 {
			limit, pad = rest, strings.Repeat(" ", hang)
		}
		for _, piece := range textwidth.Break(l, limit) {
			out = append(out, pad+piece)
			limit, pad = rest, strings.Repeat(" ", hang)
		}
	}
	return out
}

// statusRow is one Now or Next row of the full board: its id, its spec, its
// title, and in brackets what places it there.
func statusRow(r statusblock.Row) string {
	s := termsafe.Sanitize(r.ID)
	if r.SpecID != "" {
		s += "  " + termsafe.Sanitize(r.SpecID)
	}
	s += "  " + termsafe.Sanitize(r.Title)
	if tag := rowTag(r); tag != "" {
		s += "  [" + tag + "]"
	}
	return s
}

// rowTag is what places a row where it is, in words: its lane state or
// "next up", "in flight" for a lane whose branch exists and whose spec is
// open, then the release the intent targets, then the reservation another
// copy holds on it.
func rowTag(r statusblock.Row) string {
	var parts []string
	switch {
	case r.Lane != nil:
		l := r.Lane
		tag := termsafe.Sanitize(l.Stage)
		if l.Lane != "" {
			tag = termsafe.Sanitize(l.Lane) + ": " + tag
		}
		if l.Awaiting != "" {
			tag += ", awaiting the " + termsafe.Sanitize(l.Awaiting)
		}
		if l.Waiting != "" {
			tag += ", " + termsafe.Sanitize(l.Waiting)
		}
		parts = append(parts, tag+" ("+termsafe.Sanitize(l.Run)+")")
		if l.InFlight {
			parts = append(parts, "in flight")
		}
	case r.NextUp:
		parts = append(parts, "next up")
	}
	if r.Target != "" {
		parts = append(parts, "target "+termsafe.Sanitize(r.Target))
	}
	if r.Reserved != "" {
		parts = append(parts, termsafe.Sanitize(r.Reserved))
	}
	return strings.Join(parts, "; ")
}
