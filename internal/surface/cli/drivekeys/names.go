// Package drivekeys holds the names of the keys the drive's views take and
// the reader that makes them from what a terminal sends (spc-2611251808081374,
// "Key names and reading them"). It is the shared piece: it imports the
// standard library alone, nothing of the drive, the loop or the interviews, so
// the interviews can adopt it later without a cycle. The byte decoding is
// ask's (ask.NewKeyStream), handed to NewReader as a Decoder.
package drivekeys

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is what a decoded key is.
type Kind uint8

// The kinds a Decoder reports. None is the zero value and names nothing.
const (
	None       Kind = iota
	Char            // a character: Key.Rune
	Ctrl            // a control letter: Key.Rune is 'a' to 'z'
	Enter           // RET
	Tab             // TAB
	Backspace       // DEL
	Escape          // ESC
	Up              // up
	Down            // down
	Left            // left
	Right           // right
	Home            // home
	End             // end
	PageUp          // pgup
	PageDown        // pgdn
	PasteStart      // a bracketed paste begins
	PasteEnd        // a bracketed paste ends
)

// Mod is the modifiers a key came with.
type Mod uint8

// The modifiers a Decoder reports.
const (
	ModShift Mod = 1 << iota
	ModMeta      // Alt or Option: the protocol said so, or Esc came with the key in one read
	ModCtrl
)

// Key is one key press as a Decoder found it in a terminal's bytes.
type Key struct {
	Kind Kind
	Rune rune
	Mod  Mod
}

// The names of the keys a caller compares against.
const (
	RET = "RET"
	TAB = "TAB"
	ESC = "ESC"
	DEL = "DEL"
	// StopChord is C-x then C-c, the reader's one chord.
	StopChord = "C-x C-c"
	// prefixC is the key that opens the chord.
	prefixC = "C-x"
)

// plainNames are the names of the kinds named with no modifier.
var plainNames = map[Kind]string{
	Enter: RET, Tab: TAB, Backspace: DEL, Escape: ESC,
	Up: "up", Down: "down", Left: "left", Right: "right",
	Home: "home", End: "end", PageUp: "pgup", PageDown: "pgdn",
}

// metaNames are the Meta keys the views take.
var metaNames = map[rune]string{'<': "M-<", '>': "M->", 'v': "M-v", 'w': "M-w"}

// Name is the name a view takes for k, or false when k is outside the
// vocabulary: C-a to C-z, M-<, M->, M-v, M-w, RET, TAB, ESC, DEL, up, down,
// left, right, home, end, pgup, pgdn, and a printable character as itself.
// Esc is ESC whatever modifier came with it, since it is the key that goes
// back; every other key with a modifier the list does not name has no name.
func Name(k Key) (string, bool) {
	switch k.Kind {
	case Char:
		if k.Mod == ModMeta {
			name, ok := metaNames[k.Rune]
			return name, ok
		}
		if k.Mod != 0 || !unicode.IsPrint(k.Rune) {
			return "", false
		}
		return string(k.Rune), true
	case Ctrl:
		if k.Mod != 0 || k.Rune < 'a' || k.Rune > 'z' {
			return "", false
		}
		return "C-" + string(k.Rune), true
	case Escape:
		return ESC, true
	}
	name, ok := plainNames[k.Kind]
	if !ok || k.Mod != 0 {
		return "", false
	}
	return name, true
}

// All is every name in the vocabulary but the printable characters, and the
// stop chord, in a fixed order: for a test that presses every key.
func All() []string {
	out := make([]string, 0, 44)
	for c := 'a'; c <= 'z'; c++ {
		out = append(out, "C-"+string(c))
	}
	out = append(out, "M-<", "M->", "M-v", "M-w", RET, TAB, ESC, DEL,
		"up", "down", "left", "right", "home", "end", "pgup", "pgdn", StopChord)
	return out
}

// Known reports whether name is in the vocabulary: one of All, or a single
// printable character.
func Known(name string) bool {
	if r, n := utf8.DecodeRuneInString(name); n == len(name) && n > 0 && r != utf8.RuneError {
		return unicode.IsPrint(r)
	}
	if c, ok := strings.CutPrefix(name, "C-"); ok && len(c) == 1 && c[0] >= 'a' && c[0] <= 'z' {
		return true
	}
	for _, n := range All() {
		if n == name {
			return true
		}
	}
	return false
}
