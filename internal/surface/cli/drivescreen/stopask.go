package drivescreen

// stopask.go is the stop question (spc-2611251808081374 step 4, "The
// interrupt, and the one way a stop is applied"; dcn-2612080930210919; the 11
// Dec round of the live drive screen), drawn and nothing more: which key was
// pressed, when, and what it applies is the surface's, and the board says when
// it is open (Board.Ask). `q`, the stop chord or an interrupt opens it under
// the view, whose own key hints drop to faint while it waits:
//
//	Stop all lanes? Each lane stops at its next safe point; its worktree is kept.
//	ESC keep going   y stop all
//
// y stops the drive now; n, ESC or C-g closes the question; a, which the
// help lists, stops the drive after the lanes in hand. While a stop after the
// lanes in hand is set, the question offers k too, which withdraws it, and ESC
// goes back with the stop still set; otherwise k closes it as ESC does. A stop's key that came
// in a read of several keys, or too soon after the key before it, is not
// taken, and one line asks for it again; a read of several keys says they
// were ignored. The plain look reads no key, so it has no question. Every
// line is the drive's own words, and every one fits the row's room.

import "strconv"

// StopQuestion is the stop question's two rows: Over, the question with its
// note, and Keys, its own two keys. Both are nil in a plain frame.
type StopQuestion struct {
	Over, Keys Line
}

// StopQuestion is the stop question for m in f, fitted to the room.
func (f Frame) StopQuestion(m *Model) StopQuestion {
	if f.Plain() {
		return StopQuestion{}
	}
	f.hush = false
	note := "Each lane stops at its next safe point; its worktree is kept."
	keys := [][2]string{{"ESC", "keep going"}, {"y", "stop all"}}
	if m.State.StopAfter != nil {
		note = "A stop after the lanes in hand is set; this stops them now, their worktrees kept."
		keys = [][2]string{{"ESC", "back"}, {"y", "stop all"}, {"k", "keep going"}}
	}
	ls := f.promptLines("Stop all lanes?", note, keys...)
	return StopQuestion{Over: f.FitLine(ls[0], f.Room()), Keys: f.FitLine(ls[1], f.Room())}
}

// againWhat is what pressing each stop key again does, for the lines that
// ask for it: the closed list of keys those lines name.
var againWhat = map[string]string{
	"y":       "to stop all",
	"a":       "to stop after the lanes in hand",
	"n":       "to ask whether to stop",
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
