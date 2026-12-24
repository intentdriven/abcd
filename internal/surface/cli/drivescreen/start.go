package drivescreen

// start.go is the drive's start (spc-2611251805244246, "The start, the header
// and the log"; itd-2611141610192096 criteria 1 and 5b): six short lines and
// the question, the full plan that `?` shows and every start writes to the
// log, or to the terminal where no log opens, the header after the yes, and
// the lines that say where the log is.

import (
	"fmt"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

// Question is the start's question where its keys cannot be read one at a
// time: one line, and the answer typed after it, since an ESC cannot be read
// there. y or yes starts, and anything else is a no; `?` is still answered
// with the full plan and the question again. Where keys can be read the
// question is LaunchKeys.
const Question = "Start? y start, ? plan, anything else cancels"

// planHeading is the full plan's first line: the start's heading as it read
// before the start was six lines, with the abcd that runs after the command
// where it is known (iss-2612111525367881).
func (f Frame) planHeading(version string) string {
	const does = "works through this repository's issues with no further input:"
	if version == "" {
		return "abcd drain --drive " + does
	}
	return "abcd drain --drive  " + f.Mask(version) + f.Sep() + does
}

// planLabelWidth is the columns of the full plan's label column, the colon
// and at least one space after it included: the longest label the drive
// writes is eight letters. At a terminal a longer label is cut to it; in
// plain output it is whole and one space follows it.
const planLabelWidth = 10

// Plan is what a drive's start says, as values: the surface fills it from
// what its start already holds, and StartLines and PlanLines alone hold the
// start's words. A change to what the start says (an end time, an interrupt's
// meaning) is a change to one of the two.
type Plan struct {
	// Cap is the drive's lane cap, 0 for none.
	Cap int
	// Runs is the estimate of agent runs: the cap's lanes', or one lane's
	// where the drive has no cap.
	Runs int
	// End is when the drive ends, carrying the machine's location, and
	// EndSource where that end came from in one word (default, repository,
	// --until).
	End       time.Time
	EndSource string
	// Runner is what every role runs on, and Profile the separate login's
	// name.
	Runner, Profile string
	// Reviewers are the review roles a lane's review runs, by name.
	Reviewers []string
	// Version is the abcd that runs, as BoardHead.Version says it.
	Version string
	// Rows are the full plan's labelled lines.
	Rows []Row
}

// Row is one labelled line of the full plan.
type Row struct {
	Label, Text string
}

// The plan's columns: its labels and its values.
const (
	planTreeLabelWidth = 7
	planTreeValueWidth = 18
)

// StartLines is the plan as a tree under the command (the 11 Dec round of the
// live drive screen): `abcd drain --drive` in bold, then one row each for the
// lanes, the end, what it runs on, the review and the usage credits that may
// be billed (dcn-2612241110225004), each a grey label, its value, and why in
// grey. At a terminal each row is cut to the window; in plain output, and in a
// window narrower than 50, they are whole, and the terminal wraps them, since
// what they say is what the yes covers.
func StartLines(p Plan, f Frame) []Line {
	// The end reads on the room's clock wherever the drive writes to a
	// terminal, a window too narrow to cut the lines to included, as the
	// header after the yes does.
	local := f.Cols >= MinWidth && f.Look != LookPlain
	f = whole(f)
	lanes, why := "no cap", "about "+runsWords(p.Runs)+" a lane"
	if p.Cap > 0 {
		lanes, why = fmt.Sprintf("up to %d", p.Cap), "about "+runsWords(p.Runs)
	}
	end := p.End.UTC().Format(time.RFC3339)
	if local {
		end = p.End.Format("Mon 2 Jan 15:04")
	}
	reviewers := "none"
	switch n := len(p.Reviewers); {
	case n == 1:
		reviewers = "1 reviewer"
	case n > 1:
		reviewers = fmt.Sprintf("%d reviewers", n)
	}
	rows := [][3]string{
		{"Lanes", lanes, why},
		{"Ends", end, p.EndSource},
		{"Runs on", p.Runner, "login " + p.Profile},
		{"Review", reviewers, reviewersWords(p.Reviewers)},
		{"Credits", "may be billed", "past plan limit"},
	}
	out := []Line{titleLine("abcd drain --drive", f.Mask(p.Version))}
	for i, r := range rows {
		l := Line{{"  ", Style{}}, {f.treeBranch(i == len(rows)-1), Grey}, {f.Pad(r[0], planTreeLabelWidth), Grey},
			{"  " + f.Pad(f.Mask(r[1]), planTreeValueWidth) + " ", Style{}}, {f.Mask(r[2]), Grey}}
		if !f.Plain() {
			l = f.FitLine(l, f.Room())
		}
		out = append(out, l)
	}
	return out
}

// LaunchKeys is the start's question where its keys are read one at a time:
// one line of keys under the plan, ESC first, as on every key line that has
// it. ESC or n cancels, y starts, ? shows the
// full plan, and any other key does nothing; n is left off the line.
func LaunchKeys(f Frame) Line {
	return f.hintLine(hint{key: "ESC", does: "cancel"}, hint{key: "y", does: "start"}, hint{key: "?", does: "plan"})
}

// Print is l as f writes it outside the region: painted where f has a
// window, and as its masked text alone where it is plain output.
func (f Frame) Print(l Line) string {
	if f.Plain() {
		f.Look = LookPlain
	}
	return f.Paint(l)
}

// What an interrupt does, said in one line after the yes
// (spc-2611251808081374 step 3; dcn-2612022238189428; dcn-2612080930210919).
// The wording turns on whether the drive reads keys, which it does only where
// it draws the board: the plain look writes lines and reads no key. Each is
// under 50 columns.
const (
	// InterruptKeys is the line where keys are read: q or the first Ctrl-C
	// opens the stop question, and a second Ctrl-C within two seconds stops
	// the drive now.
	InterruptKeys = "q or Ctrl-C asks first; Ctrl-C twice stops now"
	// InterruptNoKeys is the line where no key is read: a pipe, an input that
	// is not the output's terminal, TERM dumb or unset, the plain look, or
	// headless.
	InterruptNoKeys = "Ctrl-C: stop after this lane; twice: stop now"
)

// InterruptLine is the line after the yes that says what an interrupt does:
// keys says whether the drive reads keys.
func InterruptLine(keys bool) string {
	if keys {
		return InterruptKeys
	}
	return InterruptNoKeys
}

// StopPlanLabel and StopPlanText are the full plan's `stop` line, both cases
// in one: the plan every start writes to the log, so a log says what an
// interrupt did whichever way the drive was started.
const (
	StopPlanLabel = "stop"
	StopPlanText  = "where the board is drawn, q or Ctrl-C asks first whether to stop after the lane in hand, stop now or keep going, " +
		"and Ctrl-C twice within two seconds stops now; " +
		"where no key is read (the plain look, a pipe or another terminal), Ctrl-C stops after the lane in hand, " +
		"a second stops now and a third kills; " +
		"a termination or a hang-up stops now, and a further signal kills"
)

// startWidth is the narrowest window the start is drawn to fit; a narrower
// one is drawn for as plain output is.
const startWidth = 49

// whole is f for the start's lines and the log's: a window narrower than 50
// columns, which the start was not written to fit, is drawn for as plain
// output is, so nothing in those lines is cut. The look and the locale stay.
func whole(f Frame) Frame {
	if f.Cols <= startWidth {
		f.Cols, f.Rows = 0, 0
	}
	return f
}

// runsWords is a count of agent runs in words.
func runsWords(n int) string {
	if n == 1 {
		return "1 agent run"
	}
	return fmt.Sprintf("%d agent runs", n)
}

// reviewersWords names the review roles and no class or model: "ruthless and
// security reviewers". The models and efforts are in the full plan.
func reviewersWords(roles []string) string {
	if len(roles) == 0 {
		return "none"
	}
	names := make([]string, 0, len(roles))
	for _, r := range roles {
		n, ok := strings.CutSuffix(r, "-reviewer")
		if !ok {
			return joinAnd(roles)
		}
		names = append(names, n)
	}
	if len(names) == 1 {
		return names[0] + " reviewer"
	}
	return joinAnd(names) + " reviewers"
}

// joinAnd joins words as a list in a sentence: "a", "a and b", "a, b and c".
func joinAnd(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// PlanLines is the full plan: its heading, then each row's label in a column
// and its text. At a terminal the text is wrapped at word breaks to the
// window, and a word wider than the room is broken across lines, so no line
// runs past the window and no word is lost; in plain output, the form the log
// keeps, each row is one line and nothing is cut.
func PlanLines(p Plan, f Frame) []string {
	if f.Plain() {
		lines := []string{f.planHeading(p.Version)}
		for _, r := range p.Rows {
			label := f.Mask(r.Label) + ":"
			lines = append(lines, "  "+label+strings.Repeat(" ", max(1, planLabelWidth-f.Columns(label)))+f.Mask(r.Text))
		}
		return lines
	}
	lines := f.Fold(f.planHeading(p.Version), f.Room())
	for _, r := range p.Rows {
		label := "  " + f.Pad(f.Cut(r.Label+":", planLabelWidth-1), planLabelWidth)
		indent := strings.Repeat(" ", f.Columns(label))
		for i, l := range f.Fold(r.Text, f.Room()-f.Columns(label)) {
			if i == 0 {
				lines = append(lines, label+l)
			} else {
				lines = append(lines, indent+l)
			}
		}
	}
	return lines
}

// Fold is Wrap with every line held to width: a word Wrap leaves whole
// because it is wider than the width is broken into pieces that fit, by the
// same measure the cut uses, so a text that must be read whole (the full
// plan, a notice) is never cut and never runs past the window. A width below
// one leaves s on one line, as Wrap does.
func (f Frame) Fold(s string, width int) []string {
	var out []string
	for _, l := range f.Wrap(s, width) {
		for width > 0 && f.Columns(l) > width {
			head, _ := f.take(l, width)
			if head == "" {
				// A rune wider than the width still goes, alone on its line.
				_, n := utf8.DecodeRuneInString(l)
				head = l[:n]
			}
			out = append(out, head)
			l = l[len(head):]
		}
		out = append(out, l)
	}
	return out
}

// HeaderLine is the drive's header after the yes: what runs, the issues the
// drain counted eligible, labelled as such, and when it started. issues below zero, a count the
// start could not read, leaves the count out. At a terminal the clock is the
// hour and minute here, and the line is cut to the window; in plain output it
// is the instant in UTC with its zone.
func HeaderLine(f Frame, version string, issues int, started time.Time) string {
	if f.Plain() {
		f = plainFrame(f)
	}
	parts := []string{"abcd drain --drive"}
	if version != "" {
		// The abcd that runs, as text where the line is plain
		// (iss-2612111525367881).
		parts[0] += "  " + f.Mask(version)
	}
	// The count is of the eligible issues, never the ledger's open ones, and says
	// so in a word that leaves the clock room at 50 columns (iss-2612071554256792).
	switch {
	case issues == 1:
		parts = append(parts, "1 eligible")
	case issues >= 0:
		parts = append(parts, fmt.Sprintf("%d eligible", issues))
	}
	parts = append(parts, "started "+f.Clock(started))
	return f.Fit(strings.Join(parts, f.Sep()))
}

// LogLines say where the drive's log is, once, after the yes. rel is the
// log's path in the checkout, with forward slashes. Where the whole path fits
// the window it is one line; where it does not (a window of 50 columns) it is
// two, the folder and then the file under it. In plain output, and in a
// window narrower than 50, it is one whole line.
func LogLines(f Frame, rel string) []string {
	f = whole(f)
	const lead = "log "
	if f.Plain() {
		return []string{lead + f.Mask(rel)}
	}
	one := lead + f.Mask(rel)
	dir, file := path.Split(rel)
	if f.Columns(one) <= f.Room() || dir == "" {
		return []string{f.Fit(one)}
	}
	return []string{f.Fit(lead + dir), f.Fit(strings.Repeat(" ", len(lead)) + file)}
}
