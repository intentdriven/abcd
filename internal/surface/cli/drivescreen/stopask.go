package drivescreen

// stopask.go is the stop question (spc-2611251808081374 step 4, "The
// interrupt, and the one way a stop is applied"), drawn and nothing more:
// which key was pressed, when, and what it applies is the surface's. `q`,
// the stop chord or an interrupt opens the question; its key row takes the
// key bar's row, and the row over it spells out what each answer means for
// the issue in hand:
//
//	stop? a: 1234 runs to its end, then the drive stops · n: stop now, 1234 saved on its branch · k: keep going
//	a after this issue   n stop now   k keep going
//
// A stop's key that came in a read of several keys, or too soon after the
// key before it, is not taken, and one line asks for it again; a read of
// several keys says they were ignored. The plain look has no rows to take
// over, so it prints the question and guards a stop by a second press, and
// says what plain cannot do. Every line is the drive's own words but the
// issue's id, which is masked; every one fits the row's room, or, in the
// plain look, is a whole line with no escape byte.

import (
	"strconv"
	"strings"
)

// StopQuestion is the stop question's two rows: Over, the row over the key
// bar, and Keys, the question's key row in the key bar's place. Both are nil
// in a plain frame, which prints PlainStopQuestion instead.
type StopQuestion struct {
	Over, Keys Line
}

// stopTarget is what a stop after the lane stops after, for m in f: the lane
// in hand's issue by its short id (whole in plain output), masked, and
// whether there is one.
func (f Frame) stopTarget(m *Model) (string, bool) {
	if r := m.Current(); r != nil && r.Issue != "" {
		return f.ShortID(&m.IDs, r.Issue), true
	}
	return "", false
}

// answer is one answer of the row over the key bar: its key and what it
// means.
type answer struct{ key, means string }

// stopAnswers are the row over the key bar's answers for m, from the
// longest wording to the shortest.
func (f Frame) stopAnswers(m *Model) [][]answer {
	id, inHand := f.stopTarget(m)
	switch {
	case m.State.StopAfter != nil && inHand:
		return [][]answer{
			{{"a", "the stop after " + id + " stays set"}, {"n", "stop now, " + id + " saved on its branch"}, {"k", "close, the stop stays set"}},
			{{"a", "after " + id + ", stays set"}, {"n", "now, " + id + " on its branch"}, {"k", "close"}},
			{{"a", "after " + id}, {"n", "now"}, {"k", "close"}},
		}
	case m.State.StopAfter != nil:
		return [][]answer{
			{{"a", "the stop before the next issue stays set"}, {"n", "stop now"}, {"k", "close, the stop stays set"}},
			{{"a", "stays set"}, {"n", "now"}, {"k", "close"}},
		}
	case inHand:
		return [][]answer{
			{{"a", id + " runs to its end, then the drive stops"}, {"n", "stop now, " + id + " saved on its branch"}, {"k", "keep going"}},
			{{"a", "after " + id + " ends"}, {"n", "now, " + id + " on its branch"}, {"k", "keep going"}},
			{{"a", "after " + id}, {"n", "now"}, {"k", "keep going"}},
		}
	}
	return [][]answer{
		{{"a", "stop before the next issue"}, {"n", "stop now"}, {"k", "keep going"}},
		{{"a", "before the next issue"}, {"n", "now"}, {"k", "keep going"}},
		{{"a", "before the next"}, {"n", "now"}, {"k", "keep going"}},
	}
}

// answerLine is as as one line: an optional lead, then each answer's key in
// bold with what it means, the separator between them.
func (f Frame) answerLine(lead string, as []answer) Line {
	var l Line
	if lead != "" {
		l = append(l, Span{lead, Bold})
	}
	for i, a := range as {
		if i > 0 {
			l = append(l, Span{f.Sep(), Style{}})
		}
		l = append(l, Span{a.key, Bold}, Span{": " + a.means, Style{}})
	}
	return l
}

// StopQuestion is the stop question for m in f: the row over the key bar,
// at its longest wording that fits the room (led by `stop? ` where there is
// room for it), else its shortest cut to the room; and the key row,
// `a after this issue`, `n stop now`, `k keep going` (`k close` while a stop
// after the lane is already set, since the question's k only closes it),
// shortened and then cut to the three keys alone, filling the room in
// reverse video as the key bar does.
func (f Frame) StopQuestion(m *Model) StopQuestion {
	if f.Plain() {
		return StopQuestion{}
	}
	room := f.Room()
	tiers := f.stopAnswers(m)
	var over Line
	for _, lead := range []string{"stop? ", ""} {
		for _, as := range tiers {
			if l := f.answerLine(lead, as); f.Width(l) <= room {
				over = l
				break
			}
		}
		if over != nil {
			break
		}
	}
	if over == nil {
		over = f.FitLine(f.answerLine("", tiers[len(tiers)-1]), room)
	}

	keep := "keep going"
	if m.State.StopAfter != nil {
		keep = "close"
	}
	rows := [][]Key{
		{{"a", "after this issue"}, {"n", "stop now"}, {"k", keep}},
		{{"a", "after"}, {"n", "now"}, {"k", keep}},
	}
	keys := keyCells([]Key{{"a", ""}, {"n", ""}, {"k", ""}})
	for _, r := range rows {
		if l := keyCells(r); f.Width(l) <= room {
			keys = l
			break
		}
	}
	return StopQuestion{Over: over, Keys: f.PadLine(keys, room, Reverse)}
}

// againWhat is what pressing each stop key again does, for the lines that
// ask for it: the closed list of keys those lines name.
var againWhat = map[string]string{
	"a":       "to stop after this issue",
	"n":       "to stop now",
	"k":       "to keep going",
	"q":       "to ask whether to stop",
	"C-x C-c": "to ask whether to stop",
}

// againKey is key as the lines asking for it name it: itself where it is in
// the closed list, else "the key", so no key name the drive did not compose
// is echoed.
func againKey(key string) (string, string) {
	if what, ok := againWhat[key]; ok {
		return key, what
	}
	return "the key", ""
}

// oneLine is the first of texts that fits f's room, as one line in style,
// else the last cut to the room; in a plain frame the first, whole.
func (f Frame) oneLine(style Style, texts ...string) Line {
	if f.Plain() {
		return Line{{texts[0], Style{}}}
	}
	for _, s := range texts {
		if f.Columns(s) <= f.Room() {
			return Line{{s, style}}
		}
	}
	return f.FitLine(Line{{texts[len(texts)-1], style}}, f.Room())
}

// KeyAgain is the one line asking for key again, where a stop's key was not
// taken: it came in a read of several keys, in a read flagged as unclean, or
// sooner than 100 milliseconds after the key before it where bracketed paste
// was not confirmed. key is one of a, n, k, q and the stop chord; any other
// is named "the key".
func (f Frame) KeyAgain(key string) Line {
	name, _ := againKey(key)
	return f.oneLine(Yellow,
		"press "+name+" again: it came too close to other keys to be taken",
		"press "+name+" again: it came with other keys",
		"press "+name+" again",
		name+" again",
	)
}

// KeysIgnored is the one line saying a read of n keys was ignored.
func (f Frame) KeysIgnored(n int) Line {
	count := strconv.Itoa(n) + " keys"
	return f.oneLine(Yellow,
		count+" came together and were ignored",
		count+" ignored",
		"keys ignored",
		"ignored",
	)
}

// PlainStopQuestion is the stop question as the plain look prints it: q,
// one interrupt or the stop chord asks in this line, and an answer that sets
// or makes a stop counts at its second press. The issue in hand is named by
// its whole id, masked.
func (f Frame) PlainStopQuestion(m *Model) string {
	f = plainFrame(f)
	id, inHand := f.stopTarget(m)
	var b strings.Builder
	b.WriteString("stop? ")
	switch {
	case m.State.StopAfter != nil && inHand:
		b.WriteString("the stop after " + id + " stays set; press n twice to stop now, " + id + " saved on its branch; a or k closes this")
	case m.State.StopAfter != nil:
		b.WriteString("the stop before the next issue stays set; press n twice to stop now; a or k closes this")
	case inHand:
		b.WriteString("press a twice: " + id + " runs to its end, then the drive stops; n twice: stop now, " + id + " saved on its branch; k: keep going")
	default:
		b.WriteString("press a twice to stop before the next issue; n twice to stop now; k: keep going")
	}
	return f.Mask(b.String())
}

// PlainPressAgain is the line the plain look prints after the first press of
// a key that sets, makes or withdraws a stop: press it again, no other key
// between, within five seconds. key is a, n or k; any other is named "the
// key".
func (f Frame) PlainPressAgain(key string) string {
	name, what := againKey(key)
	if key == "q" || key == "C-x C-c" || what == "" {
		return "press " + name + " again"
	}
	return "press " + name + " again " + what
}

// PlainKeysIgnored is the line the plain look prints for a read of n
// different keys, which is refused and clears a pending press.
func (f Frame) PlainKeysIgnored(n int) string {
	return strconv.Itoa(n) + " keys came together and were ignored"
}

// PlainNoFullScreen is the line the plain look prints for the full screen's
// key.
func (f Frame) PlainNoFullScreen() string { return "plain has no full screen" }

// PlainLookAsked is the line the look key prints where the drive was started
// with --accessible plain: the look stays plain.
func (f Frame) PlainLookAsked() string {
	return "plain was asked for with --accessible plain, so the look stays plain"
}

// PlainLook is the line printed where the look key changes the look to l
// and no status bar is drawn to name it: the plain look.
func (f Frame) PlainLook(l Look) string { return "look: " + l.String() }
