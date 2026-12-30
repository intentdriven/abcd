package cli

// What a fenced host's output may have the person's window do
// (spc-2612261243535264, "The terminal"). This file is the whole list:
// printable text passes, and of everything else only what is named here. A
// terminal acts on what it reads, and some of it makes the terminal type an
// answer, so the list holds what a full-screen program draws and asks with.
// Nothing on it sets or reads the clipboard, has a title or the screen's
// contents typed back, prints, or moves or resizes the window.

import "regexp"

// What a control sequence's parameters may be.
const (
	htNone = ``
	htZero = `0?`
	htOne  = `[0-9]*`
	htTwo  = `[0-9]*(;[0-9]*)?`
)

// hostTermPatterns compiles each pattern to match the whole of what it is
// shown, line feeds included.
func hostTermPatterns(of map[string]string) map[string]*regexp.Regexp {
	out := make(map[string]*regexp.Regexp, len(of))
	for name, p := range of {
		out[name] = regexp.MustCompile(`(?s)^(?:` + p + `)$`)
	}
	return out
}

// hostTermControls are the control characters that pass: the bell, those that
// move the cursor, the two shifts between character sets and the two that
// cancel a sequence. ENQ is not one: it has the terminal type a reply.
const hostTermControls = "\a\b\t\n\v\f\r\x0e\x0f\x18\x1a"

// hostTermEscapes are what may follow ESC apart from a control sequence or a
// string: save and restore the cursor; index, next line, reverse index and a
// tab stop; the keypad's two modes; ASCII and line drawing as the first and
// second character set.
var hostTermEscapes = []string{"7", "8", "D", "E", "M", "H", "=", ">", "(B", "(0", ")B", ")0"}

// hostTermSequences are the control sequences that pass, named by their marker,
// intermediate and final bytes, with what their parameters may be. Private
// modes are set and reset by hostTermPrivate.
var hostTermSequences = hostTermPatterns(map[string]string{
	// The cursor and tab stops: where the program draws next.
	"A": htOne, "B": htOne, "C": htOne, "D": htOne, "E": htOne, "F": htOne,
	"G": htOne, "H": htTwo, "I": htOne, "Z": htOne, "a": htOne, "d": htOne,
	"e": htOne, "f": htTwo, "g": htOne, "`": htOne, "s": htNone, "u": htNone,
	// Erasing, inserting, deleting, repeating and scrolling, and the region
	// that scrolls: how it redraws. "T" with five parameters starts a kind of
	// mouse tracking, so it takes one.
	"J": htOne, "K": htOne, "L": htOne, "M": htOne, "P": htOne, "@": htOne,
	"X": htOne, "S": htOne, "T": htOne, "b": htOne, "r": htTwo,
	// Colour and style, the cursor's shape, and insert mode.
	"m": `[0-9;:]*`, " q": htOne, "h": `4`, "l": `4`,
	// Keys: the kitty protocol's push, pop, set and query, and xterm's
	// setting for the other keys.
	">u": htOne, "<u": htOne, "=u": htTwo, "?u": htNone, ">m": `4(;[0-9]*)?`, "?m": `4`,
	// Questions answered in numbers and the terminal's own names: status and
	// cursor position, the colour scheme, what the terminal is, how a mode is
	// set, and the size of the window and of a cell.
	"n": `5|6`, "?n": `6|996`, "c": htZero, ">c": htZero, ">q": htZero,
	"$p": `[0-9]{1,5}`, "?$p": `[0-9]{1,5}`, "t": `1[468]`,
})

// hostTermPrivate are the private modes that may be set and reset, each with
// what the end of the session writes to put it back: 'l' turns off one left on,
// 'h' turns on one left off, and 0 leaves it, since terminals differ in how
// they start and the difference is one of looks.
var hostTermPrivate = map[int]byte{
	// Cursor keys, reverse video, origin, line wrap and the cursor's showing.
	1: 'l', 5: 'l', 6: 'l', 7: 'h', 25: 'h',
	// The alternate screen, and saving the cursor on its way there.
	47: 'l', 1047: 'l', 1049: 'l', 1048: 0,
	// Mouse reports and their forms, focus, bracketed paste, and the reports
	// of a changed colour scheme or size.
	9: 'l', 1000: 'l', 1002: 'l', 1003: 'l', 1005: 'l', 1006: 'l', 1015: 'l',
	1016: 'l', 1004: 'l', 2004: 'l', 2031: 'l', 2048: 'l',
	// A held frame.
	2026: 'l',
	// Cursor blink, the wheel as arrows, and the width of joined characters.
	12: 0, 1007: 0, 2027: 0,
}

// hostTermCommands are the operating-system commands that pass, by number, with
// what may follow the number's semicolon.
var hostTermCommands = hostTermPatterns(map[string]string{
	// Titles.
	"0": `.*`, "1": `.*`, "2": `.*`,
	// Colours of the palette, the text, the ground and the cursor: set, ask
	// and put back.
	"4": `[0-9]+;[^;]*(;[0-9]+;[^;]*)*`, "10": `[^;]*`, "11": `[^;]*`, "12": `[^;]*`,
	"104": `([0-9]+(;[0-9]+)*)?`, "110": htNone, "111": htNone, "112": htNone,
	// The mouse pointer's shape, by name.
	"22": `[a-z_-]*`,
	// The folder worked in, a hyperlink and the marks round a prompt.
	"7": `.*`, "8": `[^;]*;.*`, "133": `[A-D](;.*)?`,
	// A notice, or progress. Some terminals read a leading number under 9 as a
	// command of its own, so of those only progress passes.
	"9": `4;[0-4](;[0-9]{0,3})?|[^0-9].*|[0-9]+[^0-9;].*`,
	// A kitty notice that asks for nothing back: a report of its being clicked
	// or closed would be typed into whatever is then reading.
	"99": `(` + htNotice + `(:` + htNotice + `)*)?;.*`,
	// The other notice.
	"777": `notify;.*`,
})

// htNotice is one setting of a kitty notice.
const htNotice = `([defginostuw]=[^:;]*|p=(title|body|icon|buttons|close)|a=(-?focus|-report)(,(-?focus|-report))*)`

// hostTermDCS matches the device strings that wrap nothing and pass: a request
// for the style, cursor shape or scrolling region in force, a capability
// request in hex, an image, and the older marks round a held frame.
var hostTermDCS = regexp.MustCompile(`^(\$q(m| q|r)|\+q[0-9A-Fa-f;]*|[0-9;]*q[ -~\r\n]*|=[12]s)$`)

// hostTermWrapped are the commands a tmux or GNU screen wrapping may carry to
// the terminal outside: titles and notices. A question there would be answered
// out of step with the others, and a mode set there would outlast the reset,
// so a wrapping holding anything else is dropped whole.
var hostTermWrapped = []string{"0", "1", "2", "9", "99", "777"}
