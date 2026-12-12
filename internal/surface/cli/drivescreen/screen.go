package drivescreen

// screen.go holds the pieces every view of the drive's screen is built from
// (the 11 Dec round of the live drive screen): the title with its facts as a
// tree under it, a stage's row, and the key hints.
//
//	  abcd drain
//	  ├─ run 1048
//	  ├─ started 10:29
//	  ├─ 984 eligible
//	  └─ 26 lanes since 7 Dec
//
//	  ✓ worktree    12s
//	  ⠇ implement   4m         fix round 2
//	  ✗ validate    10:36      round 1
//	  · land        pull request, merge queue
//
//	  ESC back   l log   s stop this run   ? help   q stop all
//
// A stage's mark and name take its state's colour (done green, running blue,
// failed red, waiting amber, to come grey); times and context are dark grey.
// A key is drawn in the terminal's strongest text and what it does in dark
// grey; while a prompt waits every other key drops to faint.

import (
	"strconv"
	"strings"
	"time"
)

// treeBranch is the branch before a fact under a title: the last one closes
// the tree. The ASCII set draws it with a bar and a backquote.
func (f Frame) treeBranch(last bool) string {
	switch {
	case f.ASCII() && last:
		return "`- "
	case f.ASCII():
		return "|- "
	case last:
		return "└─ "
	}
	return "├─ "
}

// titleLine is a command's title line: the command in bold and, two spaces
// on, the abcd that runs in grey, so a screen says which build drew it
// (iss-2612111525367881). With no version it is the command alone.
func titleLine(command, version string) Line {
	l := Line{{boardIndent, Style{}}, {command, Bold}}
	if version != "" {
		l = append(l, Span{"  ", Style{}}, Span{version, Grey})
	}
	return l
}

// treeLines are title in bold and each fact on its own grey line under it.
func (f Frame) treeLines(title, version string, facts []string) []Line {
	out := []Line{titleLine(title, version)}
	for i, fact := range facts {
		out = append(out, Line{{boardIndent, Style{}}, {f.treeBranch(i == len(facts)-1) + fact, Grey}})
	}
	return out
}

// The stage row's columns: the mark and the name, and the value (a time, or
// what a stage to come does).
const (
	stageNameWidth  = 13
	stageValueWidth = 10
)

// stageRow is one stage as a row: its mark and name in style, its value and
// its note in grey. A value wider than its column pushes the note on.
func (f Frame) stageRow(mark string, style Style, name, value, note string) Line {
	l := Line{{boardIndent, Style{}}, {mark + " " + f.Pad(name, stageNameWidth), style}}
	if value == "" && note == "" {
		return l
	}
	l = append(l, Span{" ", Style{}}, Span{f.Pad(value, stageValueWidth), Grey})
	if note != "" {
		l = append(l, Span{" ", Style{}}, Span{note, Grey})
	}
	return l
}

// pendingDot is the mark of a stage still to come.
func (f Frame) pendingDot() string {
	if f.ASCII() {
		return "."
	}
	return "·"
}

// hint is one key hint: the key and what it does; faint marks a key that
// does nothing at the moment.
type hint struct {
	key, does string
	faint     bool
}

// hintGap is the blank between two key hints.
const hintGap = "   "

// keyName is a key as a hint writes it: the arrows as words in the ASCII set,
// and Enter and Escape always as words.
func (f Frame) keyName(k string) string {
	switch k {
	case "⏎", "RET":
		return "ENTER"
	case "⎋":
		return "ESC"
	case "↑↓":
		if f.ASCII() {
			return "up/down"
		}
	case "↑↓ j k":
		if f.ASCII() {
			return "up/down j k"
		}
	}
	return k
}

// hintLine is the hints as one line: each key strong and what it does grey,
// or the whole hint faint where it is faint or f is hushed by a prompt. A
// window too narrow for every hint sheds them from the one before the last,
// so the last (stop all, or back) is always shown whole, and so is an ESC
// that leads the line.
func (f Frame) hintLine(hs ...hint) Line {
	keep := 1
	if len(hs) > 0 && hs[0].key == "ESC" {
		keep = 2
	}
	for len(hs) > keep && !f.Plain() && f.Width(f.hintSpans(hs)) > f.Room() {
		hs = append(hs[:len(hs)-2:len(hs)-2], hs[len(hs)-1])
	}
	return f.hintSpans(hs)
}

// hintSpans are hs drawn, with no shedding.
func (f Frame) hintSpans(hs []hint) Line {
	l := Line{{boardIndent, Style{}}}
	for i, h := range hs {
		if i > 0 {
			l = append(l, Span{hintGap, Style{}})
		}
		key, does := KeyStyle, Grey
		if h.faint || f.hush {
			key, does = Faint, Faint
		}
		l = append(l, Span{f.keyName(h.key), key})
		if h.does != "" {
			l = append(l, Span{" ", does}, Span{h.does, does})
		}
	}
	return l
}

// keysLine is the hints for keys, each a key and what it does, none faint.
func (f Frame) keysLine(keys ...[2]string) Line {
	hs := make([]hint, 0, len(keys))
	for _, k := range keys {
		hs = append(hs, hint{key: k[0], does: k[1]})
	}
	return f.hintLine(hs...)
}

// promptLines are a prompt under a view: its question in bold amber with a
// grey note, and its own two keys, which alone stand out.
func (f Frame) promptLines(question, note string, keys ...[2]string) []Line {
	q := Line{{boardIndent, Style{}}, {question, Bold.And(Yellow)}}
	if note != "" {
		q = append(q, Span{" ", Style{}}, Span{note, Grey})
	}
	// A prompt never sheds a key: where its words do not fit, its keys stand
	// alone.
	hs := make([]hint, 0, len(keys))
	bare := make([]hint, 0, len(keys))
	for _, k := range keys {
		hs = append(hs, hint{key: k[0], does: k[1]})
		bare = append(bare, hint{key: k[0]})
	}
	l := f.hintSpans(hs)
	if !f.Plain() && f.Width(l) > f.Room() {
		l = f.hintSpans(bare)
	}
	return []Line{q, l}
}

// headFacts are the facts under the title of the drive's views: the run in
// view by its short id, when the drive started, the issues counted eligible,
// and the lanes the drain has opened and since when.
func (f Frame) headFacts(m *Model, h BoardHead, run string) []string {
	var facts []string
	if run != "" {
		facts = append(facts, "run "+f.ShortID(&m.IDs, run))
	}
	if !h.Start.IsZero() {
		facts = append(facts, "started "+f.Clock(h.Start))
	}
	if n := max(m.Counts().Eligible, m.Candidates); n > 0 {
		facts = append(facts, strconv.Itoa(n)+" eligible")
	}
	if !h.Since.IsZero() {
		n := h.Lanes + lanesOpened(m)
		word := " lanes since "
		if n == 1 {
			word = " lane since "
		}
		facts = append(facts, strconv.Itoa(n)+word+h.Since.Format("2 Jan"))
	}
	return facts
}

// lanesOpened is how many runs of m a lane opened for.
func lanesOpened(m *Model) int {
	n := 0
	for _, r := range m.Runs {
		if !r.Opened.IsZero() {
			n++
		}
	}
	return n
}

// headLines are the title `abcd drain` and its facts, for the run in view.
func (f Frame) headLines(m *Model, h BoardHead, run string) []Line {
	return f.treeLines("abcd drain", h.Version, f.headFacts(m, h, run))
}

// Step is one step of the drive's start-up as the surface ran it before the
// board was drawn: whether it ran, how long it took, and what it found.
type Step struct {
	Done bool
	Took time.Duration
	Note string
}

// foldedActivity is one line of the Last list: an activity, how many times it
// came in a row, and the time of the latest.
type foldedActivity struct {
	at    time.Time
	kind  string
	count int
}

// foldRecent is rs newest first, each run of one kind folded into one line
// at the time of its latest, at most n lines.
func foldRecent(rs []Activity, n int) []foldedActivity {
	var out []foldedActivity
	for i := len(rs) - 1; i >= 0; i-- {
		a := rs[i]
		if k := len(out) - 1; k >= 0 && out[k].kind == a.Kind {
			out[k].count++
			continue
		}
		if len(out) == n {
			break
		}
		out = append(out, foldedActivity{at: a.At, kind: a.Kind, count: 1})
	}
	return out
}

// lastLines are the Last list of r: each folded activity with its time grey
// and a repeat's count grey.
func (f Frame) lastLines(r *Run) []Line {
	folded := foldRecent(r.Recent, lastShown)
	if len(folded) == 0 {
		return nil
	}
	out := []Line{{{boardIndent, Style{}}, {"Last", Style{}}}}
	for _, a := range folded {
		l := Line{{boardIndent + "  ", Style{}}, {f.Clock(a.at), Grey}, {"  ", Style{}}, {a.kind, Style{}}}
		if a.count > 1 {
			l = append(l, Span{" ", Style{}}, Span{"(×" + strconv.Itoa(a.count) + ")", Grey})
		}
		out = append(out, l)
	}
	return out
}

// lastShown is how many lines the Last list shows.
const lastShown = 2

// resumeLines are the lead-in to the command that carries the drive on and
// the command on the line under it, so neither wraps in 80 columns.
func (f Frame) resumeLines(command string) []Line {
	if command == "" {
		return nil
	}
	return []Line{
		{{boardIndent, Style{}}, {"After a reboot, a logout or a crash:", Grey}},
		{{boardIndent, Style{}}, {command, Style{}}},
	}
}

// cutTo is s cut to the room after the indent, whole in plain output.
func (f Frame) cutTo(s string) string {
	if f.Plain() {
		return f.Mask(s)
	}
	return f.Cut(s, f.Room()-len(boardIndent))
}

// percent is part of whole in whole percent, 100 for an empty whole.
func percent(part, whole int) int {
	if whole <= 0 {
		return 100
	}
	return (part*100 + whole/2) / whole
}

// rule is s between two short rules, the pager's position line.
func (f Frame) rule(s string) string {
	bar := "──"
	if f.ASCII() {
		bar = "--"
	}
	return bar + " " + s + " " + bar
}

// joinFacts joins independent facts with the separator.
func (f Frame) joinFacts(facts ...string) string {
	var keep []string
	for _, s := range facts {
		if s != "" {
			keep = append(keep, s)
		}
	}
	return strings.Join(keep, f.Sep())
}
