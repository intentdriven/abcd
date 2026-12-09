package drivescreen

// board_yours.go is what is the person's, grouped (board.go), and the lines
// the drive writes where its output is no terminal: one per run that ended or
// issue handed back, with the title under it.
//
//	  abcd drain  yours > 50
//
//	  ! Decisions          44
//	     ├─ trust rule     31
//	     │  abcd drain --show decision
//	     └─ user visible   13
//	        abcd drain --show notes
//	  ◦ Your own session    5
//	     abcd drain --show gate-files
//	  ✗ Stuck               1
//	     abcd implement status run-…
//
//	  ⏎ open one  ⎋ back
//
// A hand-back is no row of the board: the yours count holds it, and this view
// lists the kinds with a count and the one grey command each.

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// YoursKind is the kind a run that is the person's was handed back as: the
// word in the parentheses its cause ends with (`handed back from the lane
// (stuck)`), `held` for an issue held back, or `other`.
func YoursKind(r *Run) string {
	if r.Outcome == OutcomeHeld {
		return "held"
	}
	c := r.Cause
	if i, j := strings.LastIndex(c, "("), strings.LastIndex(c, ")"); i >= 0 && j > i+1 {
		return strings.TrimSpace(c[i+1 : j])
	}
	return "other"
}

// yoursShow is the --show kind of `abcd drain` that lists a hand-back's kind,
// "" where none does.
var yoursShow = map[string]string{
	"trust-rule":     "decision",
	"design-finding": "decision",
	"decision":       "decision",
	"user-visible":   "notes",
	"note":           "notes",
}

// yoursGroup is a group of the yours view: its label, mark and role, and the
// kinds under it with their runs, newest last.
type yoursGroup struct {
	label string
	mark  Mark
	role  Style
	kinds []yoursKind
}

// yoursKind is one kind of hand-back and its runs.
type yoursKind struct {
	kind string
	runs []*Run
}

// count is how many runs g holds.
func (g yoursGroup) count() int {
	n := 0
	for _, k := range g.kinds {
		n += len(k.runs)
	}
	return n
}

// yoursGroups are m's runs that are the person's, grouped: what is stuck, what
// waits on the person's own session (the gate's files), and the decisions,
// each kind of decision under them. Groups with no run are left out.
func yoursGroups(m *Model) []yoursGroup {
	by := map[string][]*Run{}
	for _, r := range m.Yours() {
		k := YoursKind(r)
		by[k] = append(by[k], r)
	}
	kinds := make([]string, 0, len(by))
	for k := range by {
		kinds = append(kinds, k)
	}
	sort.Slice(kinds, func(i, j int) bool {
		if len(by[kinds[i]]) != len(by[kinds[j]]) {
			return len(by[kinds[i]]) > len(by[kinds[j]])
		}
		return kinds[i] < kinds[j]
	})
	decisions := yoursGroup{label: "Decisions", mark: MarkYours, role: roleYours}
	session := yoursGroup{label: "Your own session", mark: MarkNotStarted, role: roleGrey}
	stuck := yoursGroup{label: "Stuck", mark: MarkFailed, role: roleStopped}
	for _, k := range kinds {
		yk := yoursKind{kind: k, runs: by[k]}
		switch k {
		case "stuck":
			stuck.kinds = append(stuck.kinds, yk)
		case "gate-files":
			session.kinds = append(session.kinds, yk)
		default:
			decisions.kinds = append(decisions.kinds, yk)
		}
	}
	var out []yoursGroup
	for _, g := range []yoursGroup{decisions, session, stuck} {
		if len(g.kinds) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// yoursCommand is the one command that shows kind k's runs: the drain's own
// listing of that kind where it has one, else the command the newest run was
// handed back with.
func yoursCommand(k yoursKind) string {
	if show := yoursShow[k.kind]; show != "" {
		return "abcd drain --show " + show
	}
	for i := len(k.runs) - 1; i >= 0; i-- {
		if c := k.runs[i].Command; c != "" {
			return c
		}
	}
	return ""
}

// YoursOpen is the issue Enter opens on the selected group of the yours
// view: its newest run, "" for none.
func YoursOpen(m *Model, group int) string {
	gs := yoursGroups(m)
	if group < 0 || group >= len(gs) {
		return ""
	}
	var newest *Run
	for _, k := range gs[group].kinds {
		for _, r := range k.runs {
			if newest == nil || r.Ended.After(newest.Ended) {
				newest = r
			}
		}
	}
	if newest == nil {
		return ""
	}
	return newest.Issue
}

// YoursGroups is how many groups the yours view draws, the most its selection
// moves to.
func YoursGroups(m *Model) int { return len(yoursGroups(m)) }

// YoursLines is the yours view: every group with its count, each kind of a
// group of several under it in a tree, and the grey command of each, the
// selected group's label in reverse.
func (f Frame) YoursLines(m *Model, selected int) []Line {
	gs := yoursGroups(m)
	total := len(m.Yours())
	out := []Line{boardTitle([]Span{{"yours", roleGrey}, joiner(), {strconv.Itoa(total), roleBright}}), {}}
	if len(gs) == 0 {
		out = append(out, Line{{boardIndent, Style{}}, {"nothing is yours", roleGrey}})
	}
	labelW := 0
	for _, g := range gs {
		labelW = max(labelW, f.Columns(f.Glyph(g.mark))+1+f.Columns(g.label))
	}
	branch, last, stem := "├─ ", "└─ ", "│  "
	if f.ASCII() {
		branch, last, stem = "|- ", "`- ", "|  "
	}
	for gi, g := range gs {
		style := g.role
		if gi == selected {
			style = style.And(Reverse)
		}
		out = append(out, Line{{boardIndent, Style{}}, {f.Pad(f.Glyph(g.mark)+" "+g.label, labelW), style},
			{"  ", Style{}}, {strconv.Itoa(g.count()), roleBright}})
		if len(g.kinds) == 1 {
			if c := yoursCommand(g.kinds[0]); c != "" {
				out = append(out, Line{{boardIndent + "   ", Style{}}, {c, roleGrey}})
			}
			continue
		}
		kindW := 0
		for _, k := range g.kinds {
			kindW = max(kindW, f.Columns(f.Mask(strings.ReplaceAll(k.kind, "-", " "))))
		}
		for ki, k := range g.kinds {
			lead, under := branch, stem
			if ki == len(g.kinds)-1 {
				lead, under = last, "   "
			}
			out = append(out, Line{{boardIndent + "   ", Style{}}, {lead, roleGrey},
				{f.Pad(f.Mask(strings.ReplaceAll(k.kind, "-", " ")), kindW), Style{}}, {"  ", Style{}}, {strconv.Itoa(len(k.runs)), roleBright}})
			if c := yoursCommand(k); c != "" {
				out = append(out, Line{{boardIndent + "   ", Style{}}, {under + c, roleGrey}})
			}
		}
	}
	out = append(out, Line{}, f.keysLine([2]string{"⏎", "open one"}, [2]string{"⎋", "back"}))
	return f.fitAll(out)
}

// feedWordWidth is the width of the feed's outcome word: `stopped`.
const feedWordWidth = 7

// FeedLines are the two lines the drive writes for r where its output is no
// terminal, once r has ended or been handed back:
//
//	07:09 ✓ landed  iss-…3059 > #2030
//	      Out-of-scope list holds itd-85
//
// the time on this machine's clock, the mark and its word, the issue's short
// form, and what came of it; then the title on its own line, indented and
// grey, so the outcomes read down the left edge. f says the glyphs and
// whether a colour is painted (Paint); nothing is cut, and none for a run
// that did not end or was passed over at its judgement.
func (f Frame) FeedLines(r *Run) []Line {
	var mark Mark
	var word, result string
	var role Style
	switch r.Outcome {
	case OutcomeLanded, OutcomeMerged:
		mark, word, role = MarkDone, "landed", roleDone
		result = "landed"
		if r.PR > 0 {
			result = "#" + strconv.Itoa(r.PR)
		}
	case OutcomeHandedBack, OutcomeHeld:
		mark, word, role = MarkYours, "yours", roleYours
		result = strings.ReplaceAll(YoursKind(r), "-", " ")
		if result == "other" {
			result = "handed back"
		}
	case OutcomeSetAside:
		mark, word, role = MarkFailed, "stopped", roleStopped
		result = r.Cause
		if result == "" {
			result = "set aside"
		}
	default:
		return nil
	}
	ell := "…"
	if f.ASCII() {
		ell = "..."
	}
	id := r.Issue
	if d := idDigits(id); len(d) > shortDigits {
		id = strings.TrimSuffix(id, d) + ell + d[len(d)-shortDigits:]
	}
	at := r.Ended.Format("15:04")
	lead := f.Columns(at) + 1
	first := Line{{at, roleGrey}, {" ", Style{}}, {f.Pad(f.Glyph(mark)+" "+word, f.Columns(f.Glyph(mark))+1+feedWordWidth), role},
		{" ", Style{}}, {f.Mask(id), roleBright}, joiner(), {f.Mask(result), role}}
	second := Line{{strings.Repeat(" ", lead), Style{}}, {f.Mask(r.Name()), roleGrey}}
	return []Line{first, second}
}

// PausedLines is what the drive writes as it is suspended, before it stops:
//
//	abcd drain  paused
//
//	‖ The drive and run 8041 are paused.
//	  fg  resume
//	  C-c  stop the drive
//
// naming every run in hand, whose agents are paused with it.
func (f Frame) PausedLines(m *Model) []Line {
	var ids []string
	for _, r := range boardRunning(m) {
		ids = append(ids, f.ShortID(&m.IDs, r.Issue))
	}
	what := "The drive is paused."
	switch len(ids) {
	case 0:
	case 1:
		what = "The drive and run " + ids[0] + " are paused."
	default:
		what = "The drive and runs " + strings.Join(ids, ", ") + " are paused."
	}
	bar := "‖"
	if f.ASCII() {
		bar = "||"
	}
	return f.fitAll([]Line{{}, boardTitle([]Span{{"paused", roleGrey}}), {},
		{{boardIndent, Style{}}, {bar + " ", roleYours}, {what, roleBright}},
		{{boardIndent + "  ", Style{}}, {"fg", roleBright}, {"  resume", roleGrey}},
		{{boardIndent + "  ", Style{}}, {"C-c", roleBright}, {"  stop the drive", roleGrey}},
		{}})
}

// RunningAgainLine is the line the drive writes once it is resumed: `▸
// Running again > paused 9m`, paused how long the drive stood stopped.
func (f Frame) RunningAgainLine(paused time.Duration) Line {
	return f.FitLine(Line{{boardIndent, Style{}}, {f.Glyph(MarkRunning) + " Running again", roleRunning}, joiner(), {"paused " + boardAge(paused), roleGrey}}, max(f.Room(), 40))
}

// Feed is the plain feed (the 8 Dec ruling): where no region is drawn, one
// line for each run that ended or was handed back, its title under it
// (FeedLines), and a note's or a stop's sentence as a line of its own, unless
// it is quiet; everything else is the log's.
type Feed struct {
	Frame Frame
	Model *Model
}

// Apply applies e to the model and returns the feed's lines for it.
func (p Feed) Apply(e Event) []Line {
	ch := p.Model.Apply(e)
	var out []Line
	if ch.Outcome && ch.Run != nil {
		out = append(out, p.Frame.FeedLines(ch.Run)...)
	}
	if (e.Kind == KindNote || e.Kind == KindStopping) && !e.Quiet && e.Sentence != "" {
		out = append(out, Line{{Text: p.Frame.Mask(e.Sentence)}})
	}
	return out
}
