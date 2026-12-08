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

// Question is the start's question. `?` is answered with the full plan and
// the question again; y or yes starts, and anything else is a no.
const Question = "Start? [y/N, ? shows the full plan]"

// startWidth is the columns the start's six lines are written to fit with
// the longest values a drive gives them (a cap of three digits, runs of five,
// an end under --until): the profile's name and the reviewers' names, the
// only free text, are cut to it, so the start is the same at 50, 80 and 120
// columns.
const startWidth = 49

// planHeading is the full plan's first line: the start's heading as it read
// before the start was six lines.
const planHeading = "abcd drain --drive works through this repository's issues with no further input:"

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
	// Rows are the full plan's labelled lines.
	Rows []Row
}

// Row is one labelled line of the full plan.
type Row struct {
	Label, Text string
}

// StartLines is the start: a heading, five labelled lines and the question,
// seven in all. At a terminal each is written to fit 49 columns, its free
// text cut to that; in plain output, and in a window narrower than 50, they
// are whole, and the terminal wraps them, since what they say (the estimate,
// the end, "a lane") is what the yes covers.
func StartLines(p Plan, f Frame) []string {
	// The end reads on the room's clock wherever the drive writes to a
	// terminal, a window too narrow to cut the lines to included, as the
	// header after the yes does.
	local := f.Cols >= MinWidth && f.Look != LookPlain
	f = whole(f)
	lanes := "no cap, about " + runsWords(p.Runs) + " a lane"
	if p.Cap > 0 {
		lanes = fmt.Sprintf("up to %d, about %s", p.Cap, runsWords(p.Runs))
	}
	lines := []string{
		"abcd drain --drive: works through the issues",
		startLine(f, "lanes", lanes),
		startLine(f, "ends", endWords(local, p.End, p.EndSource)),
		startLine(f, "runs on", p.Runner+", login "+p.Profile),
		startLine(f, "review", reviewersWords(p.Reviewers)),
		startLine(f, "first", "one short live check of the login"),
		Question,
	}
	for i, l := range lines {
		lines[i] = f.Fit(l)
	}
	return lines
}

// What an interrupt does, said in one line after the yes
// (spc-2611251808081374 step 3; dcn-2612022238189428). The wording turns on
// whether the drive reads keys, never on the look, but for the plain look's
// second press; each is under 50 columns.
const (
	// InterruptKeys is the line where keys are read.
	InterruptKeys = "q asks before it stops; Ctrl-C twice stops now"
	// InterruptKeysPlain is the line where keys are read in the plain look,
	// where an answer that stops the drive is pressed twice.
	InterruptKeysPlain = "q asks, answer twice; Ctrl-C twice stops now"
	// InterruptNoKeys is the line where no key is read: a pipe, an input that
	// is not the output's terminal, TERM dumb or unset, or headless.
	InterruptNoKeys = "Ctrl-C: stop after this lane; twice: stop now"
)

// InterruptLine is the line after the yes that says what an interrupt does:
// keys says whether the drive reads keys, plain whether it draws in the plain
// look.
func InterruptLine(keys, plain bool) string {
	switch {
	case !keys:
		return InterruptNoKeys
	case plain:
		return InterruptKeysPlain
	}
	return InterruptKeys
}

// StopPlanLabel and StopPlanText are the full plan's `stop` line, both cases
// in one: the plan every start writes to the log, so a log says what an
// interrupt did whichever way the drive was started.
const (
	StopPlanLabel = "stop"
	StopPlanText  = "where keys are read, q or Ctrl-C asks first whether to stop after the lane in hand or now " +
		"(in the plain look the answer is pressed twice), and Ctrl-C twice within two seconds stops now; " +
		"where none is read, Ctrl-C stops after the lane in hand, a second stops now and a third kills; " +
		"a termination or a hang-up stops now, and a further signal kills"
)

// whole is f for the start's lines and the log's: a window narrower than 50
// columns, which the start was not written to fit, is drawn for as plain
// output is, so nothing in those lines is cut. The look and the locale stay.
func whole(f Frame) Frame {
	if f.Cols <= startWidth {
		f.Cols, f.Rows = 0, 0
	}
	return f
}

// endWords is the start's `ends` line after its label: at a terminal (local)
// the local date and time with no zone, read against the clock in the room;
// in plain output the instant in UTC with its zone, as the log writes it.
func endWords(local bool, end time.Time, source string) string {
	at := end.UTC().Format(time.RFC3339)
	if local {
		at = end.Format("2006-01-02 15:04")
	}
	return "at " + at + " (" + source + ")"
}

// startLine is one labelled line of the start, its text cut so the line
// fits startWidth at a terminal.
func startLine(f Frame, label, text string) string {
	head := fmt.Sprintf("  %-9s", label)
	if f.Plain() {
		return head + f.Mask(text)
	}
	return head + f.Cut(text, startWidth-f.Columns(head))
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
		lines := []string{planHeading}
		for _, r := range p.Rows {
			label := f.Mask(r.Label) + ":"
			lines = append(lines, "  "+label+strings.Repeat(" ", max(1, planLabelWidth-f.Columns(label)))+f.Mask(r.Text))
		}
		return lines
	}
	lines := f.Fold(planHeading, f.Room())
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
func HeaderLine(f Frame, issues int, started time.Time) string {
	if f.Plain() {
		f = plainFrame(f)
	}
	parts := []string{"abcd drain --drive"}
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
