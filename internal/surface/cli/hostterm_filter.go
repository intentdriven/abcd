package cli

// The filter between a fenced host and the person's window
// (spc-2612261243535264, "The terminal"). The window stands outside the fence,
// so what the host writes is read as hostile: a terminal acts on it.
//
// Only printable text and what hostterm_allowed.go names reaches the window. A
// sequence is held until it ends and then judged whole, so a split between two
// reads changes nothing and no unfinished or unjudged introducer is ever in the
// window. What passes is noted for what it changes (hostTermModes), and each
// change is owed its reset whatever the child says of it afterwards.
//
// The window is taken to read UTF-8, where a byte from 0x80 to 0x9f inside a
// character is part of that character and outside one is an 8-bit control; a
// locale naming another character set makes every such byte a control. No
// 8-bit control passes, and nothing that switches a terminal out of UTF-8. A
// locale that names no character set (C, POSIX, a bare language) is taken as
// UTF-8 too: the terminals in use read it, a host draws in it, and reading it
// as eight-bit would break the host's every box and symbol.

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// hostTermStringMax bounds a held string, an image being the longest a host
// draws; a longer one is dropped whole.
const hostTermStringMax = 4 << 20

// hostTermState is where the filter stands between two bytes.
type hostTermState uint8

const (
	htGround hostTermState = iota
	htUTF8                 // inside a UTF-8 character
	htC2                   // after 0xc2, which may begin an 8-bit control
	htEsc                  // after ESC and any intermediates
	htCSI                  // inside a control sequence
	htString               // inside a string sequence
)

// hostTermKind is which string is being held.
type hostTermKind uint8

const (
	htOSC     hostTermKind = iota
	htDCS                  // a device string not known to wrap anything
	htTmux                 // a tmux wrapping
	htScreen               // a GNU screen wrapping
	htDiscard              // a string that never passes
)

// hostTermFilter filters one child's output. It is not safe for use by two
// goroutines.
type hostTermFilter struct {
	eightBit bool
	modes    hostTermModes

	state  hostTermState
	need   int  // continuation bytes of the character still to come
	lo, hi byte // the range of the next one
	seq    []byte
	kind   hostTermKind
	body   []byte
	strEsc bool // the string's last byte was ESC
	bel    bool // BEL ends this discarded string
	over   bool // the sequence outgrew its bound
	out    []byte
}

func newHostTermFilter(eightBit bool) *hostTermFilter {
	return &hostTermFilter{eightBit: eightBit}
}

// hostTermEightBit reports whether the locale names a character set other
// than UTF-8, in which a byte from 0x80 to 0x9f may be a control to the
// terminal.
func hostTermEightBit(getenv func(string) string) bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToLower(getenv(k)); v != "" {
			if strings.Contains(v, "utf-8") || strings.Contains(v, "utf8") {
				return false
			}
			return strings.Contains(v, ".") || strings.Contains(v, "8859") || strings.Contains(v, "latin")
		}
	}
	return false
}

// filter returns what of p may reach the window.
func (f *hostTermFilter) filter(p []byte) []byte {
	f.out = make([]byte, 0, len(p))
	for _, b := range p {
		f.step(b)
	}
	out := f.out
	f.out = nil
	return out
}

// reset returns what puts back the modes the child changed.
func (f *hostTermFilter) reset() []byte { return f.modes.reset() }

func (f *hostTermFilter) emit(b ...byte) { f.out = append(f.out, b...) }

func (f *hostTermFilter) step(b byte) {
	switch f.state {
	case htGround:
		f.ground(b)
	case htUTF8:
		if b < f.lo || b > f.hi {
			f.state = htGround
			f.step(b)
			return
		}
		f.emit(b)
		f.lo, f.hi = 0x80, 0xbf
		if f.need--; f.need == 0 {
			f.state = htGround
		}
	case htC2:
		f.state = htGround
		switch {
		case b >= 0x80 && b <= 0x9f:
			f.c1(b)
		case b >= 0xa0 && b <= 0xbf:
			f.emit(0xc2, b)
		default:
			f.step(b)
		}
	case htEsc:
		f.escape(b)
	case htCSI:
		f.csi(b)
	case htString:
		f.str(b)
	}
}

func (f *hostTermFilter) ground(b byte) {
	character := func(need int, lo, hi byte) {
		f.emit(b)
		f.state, f.need, f.lo, f.hi = htUTF8, need, lo, hi
	}
	switch {
	case b == 0x1b:
		f.state, f.seq = htEsc, append(f.seq[:0], b)
	case b < 0x20:
		f.control(b)
	case b < 0x7f:
		f.emit(b)
	case b == 0x7f:
	case b <= 0x9f:
		f.c1(b)
	case f.eightBit:
		f.emit(b)
	case b == 0xc2:
		f.state = htC2
	case b >= 0xc3 && b <= 0xdf:
		character(1, 0x80, 0xbf)
	case b == 0xe0:
		character(2, 0xa0, 0xbf)
	case b == 0xed:
		character(2, 0x80, 0x9f)
	case b >= 0xe1 && b <= 0xef:
		character(2, 0x80, 0xbf)
	case b == 0xf0:
		character(3, 0x90, 0xbf)
	case b >= 0xf1 && b <= 0xf3:
		character(3, 0x80, 0xbf)
	case b == 0xf4:
		character(3, 0x80, 0x8f)
	default:
		f.emit(b)
	}
}

// control passes a control character the list names.
func (f *hostTermFilter) control(b byte) {
	if strings.IndexByte(hostTermControls, b) < 0 {
		return
	}
	if b == 0x0e {
		f.modes.shifted = true
	}
	f.emit(b)
}

// c1 takes an 8-bit control, none of which passes. One that opens a string
// opens one to be thrown away with what it holds.
func (f *hostTermFilter) c1(code byte) {
	switch code {
	case 0x90, 0x98, 0x9d, 0x9e, 0x9f:
		f.open(htDiscard)
		f.bel = code == 0x9d
	}
}

// escape holds ESC back until the byte that says what it begins: a lone one
// in the window would join onto whatever passed next.
func (f *hostTermFilter) escape(b byte) {
	plain := len(f.seq) == 1
	switch {
	case b == 0x1b:
		f.seq = f.seq[:1]
	case b == 0x18 || b == 0x1a:
		f.state = htGround
		f.control(b)
	case b < 0x20:
		f.control(b) // a terminal carries it out and stays in the escape
	case b == 0x7f:
	case b <= 0x2f:
		if len(f.seq) < 8 {
			f.seq = append(f.seq, b)
		} else {
			f.state = htGround
		}
	case b >= 0x80:
		f.state = htGround
		f.step(b)
	case plain && b == '[':
		f.state, f.seq, f.over = htCSI, f.seq[:0], false
	case plain && b == ']':
		f.open(htOSC)
	case plain && b == 'P':
		f.open(htDCS)
	case plain && strings.IndexByte("_^Xk", b) >= 0: // "k" names a screen window
		f.open(htDiscard)
	default:
		f.state = htGround
		if rest := string(append(f.seq[1:], b)); slices.Contains(hostTermEscapes, rest) {
			f.emit(0x1b)
			f.emit([]byte(rest)...)
			f.modes.escape(rest)
		}
	}
}

// csi holds a control sequence until its final byte says what it is.
func (f *hostTermFilter) csi(b byte) {
	switch {
	case b == 0x1b:
		f.state, f.seq = htEsc, append(f.seq[:0], b)
	case b == 0x18 || b == 0x1a:
		f.state = htGround
		f.control(b)
	case b < 0x20:
		f.control(b) // carried out before the sequence takes effect
	case b == 0x7f:
	case b >= 0x80:
		f.state = htGround
		f.step(b)
	case b <= 0x3f:
		if len(f.seq) < 256 {
			f.seq = append(f.seq, b)
		} else {
			f.over = true
		}
	default:
		f.state = htGround
		if key, params, ok := hostTermSequence(f.seq, b); ok && !f.over {
			f.modes.csi(key, params)
			f.emit(0x1b, '[')
			f.emit(f.seq...)
			f.emit(b)
		}
	}
}

// hostTermSequence reads a control sequence's name and parameters, and reports
// whether the list holds it.
func hostTermSequence(seq []byte, final byte) (key, params string, ok bool) {
	p := string(seq)
	marker := ""
	if p != "" && strings.IndexByte("?<=>", p[0]) >= 0 {
		marker, p = p[:1], p[1:]
	}
	i := len(p)
	for i > 0 && p[i-1] >= 0x20 && p[i-1] <= 0x2f {
		i--
	}
	key, params = marker+p[i:]+string(rune(final)), p[:i]
	if key == "?h" || key == "?l" || key == "?$p" {
		if !hostTermModeList.MatchString(params) || key == "?$p" && strings.Contains(params, ";") {
			return key, params, false
		}
		for _, field := range strings.Split(params, ";") {
			n, err := strconv.Atoi(field)
			if _, listed := hostTermPrivate[n]; err != nil || !listed {
				return key, params, false
			}
		}
		return key, params, true
	}
	pattern := hostTermSequences[key]
	return key, params, pattern != nil && pattern.MatchString(params)
}

// open begins holding a string.
func (f *hostTermFilter) open(k hostTermKind) {
	f.state, f.kind, f.body = htString, k, f.body[:0]
	f.strEsc, f.bel, f.over = false, false, false
}

func (f *hostTermFilter) add(b ...byte) {
	if len(f.body)+len(b) > hostTermStringMax {
		f.over = true
		return
	}
	f.body = append(f.body, b...)
}

func (f *hostTermFilter) str(b byte) {
	if b == 0x18 || b == 0x1a {
		f.state = htGround
		return
	}
	if f.strEsc {
		f.strEsc = false
		switch {
		case b == '\\':
			f.close("\x1b\\")
		case f.kind == htDCS && len(f.body) == 0, f.kind == htScreen:
			// A device string that begins with a sequence, or goes on to one,
			// is GNU screen's wrapping: it ends at ESC \ alone.
			f.kind = htScreen
			f.add(0x1b)
			f.str(b)
		case f.kind == htTmux && b == 0x1b:
			f.add(0x1b, 0x1b)
		default:
			// The ESC ends the string and begins a sequence of its own, which
			// is judged as one.
			f.state, f.seq = htEsc, append(f.seq[:0], 0x1b)
			f.step(b)
		}
		return
	}
	switch {
	case b == 0x1b:
		f.strEsc = true
	case b == 0x07 && (f.kind == htOSC || f.kind == htDiscard && f.bel):
		f.close("\x07")
	case b == 0x9c && f.kind == htDiscard && f.endsAt8Bit():
		f.state = htGround
	default:
		f.add(b)
		if f.kind == htDCS && string(f.body) == "tmux;" {
			f.kind = htTmux
		}
	}
}

// endsAt8Bit reports whether a 0x9c after the held body is the 8-bit string
// terminator rather than part of a character. Ending a discarded string early
// is safe: what follows is filtered like any other output.
func (f *hostTermFilter) endsAt8Bit() bool {
	n := len(f.body)
	return f.eightBit || n == 0 || f.body[n-1] < 0x80 || f.body[n-1] == 0xc2
}

// close judges a finished string and passes it on or drops it.
func (f *hostTermFilter) close(end string) {
	f.state = htGround
	body := f.body
	pass := false
	introducer := "\x1bP"
	switch {
	case f.over:
	case f.kind == htOSC:
		introducer = "\x1b]"
		var number, rest string
		if number, rest, pass = f.command(body); pass {
			f.modes.osc(number, rest, func(s string) string { return s })
		}
	case f.kind == htDCS:
		pass = hostTermDCS.Match(body) && !hostTermLongRepeat.Match(body)
	case f.kind == htScreen:
		pass = f.wrapping(body, func(s string) string { return "\x1bP" + s + "\x1b\\" })
	case f.kind == htTmux:
		inner, ok := hostTermUndouble(body[len("tmux;"):])
		pass = ok && f.wrapping(inner, func(s string) string {
			return "\x1bPtmux;" + strings.ReplaceAll(s, "\x1b", "\x1b\x1b") + "\x1b\\"
		})
	}
	switch {
	case pass:
		f.emit([]byte(introducer)...)
		f.emit(body...)
		f.emit([]byte(end)...)
	case f.kind == htOSC && bytes.HasPrefix(body, []byte("8;")):
		// A link that does not pass ends the one before it, so its text
		// stands under no link.
		f.emit([]byte(hostTermLinkEnd)...)
	}
}

// command judges an operating-system command's text. It must be whole
// characters with no control of either width (a notice's line feeds apart),
// since a terminal may end the string at one and read the rest as a new
// command.
func (f *hostTermFilter) command(body []byte) (number, rest string, ok bool) {
	if !utf8.Valid(body) {
		return "", "", false
	}
	number, rest, _ = strings.Cut(string(body), ";")
	for _, r := range string(body) {
		if r < 0x20 && !(r == '\n' && number == "9") || r >= 0x7f && r <= 0x9f {
			return "", "", false
		}
	}
	if f.eightBit && slices.ContainsFunc(body, func(b byte) bool { return b >= 0x80 && b <= 0x9f }) {
		return "", "", false
	}
	pattern := hostTermCommands[number]
	return number, rest, pattern != nil && pattern.MatchString(rest)
}

// wrapping reports whether a wrapping's content is nothing but whole commands
// that a wrapping may carry, and notes what they leave on, to be put back in a
// wrapping of the same kind.
func (f *hostTermFilter) wrapping(inner []byte, wrap func(string) string) bool {
	var found [][2]string
	for len(inner) > 0 {
		body, ok := bytes.CutPrefix(inner, []byte("\x1b]"))
		end := bytes.IndexAny(body, "\a\x1b")
		if !ok || end < 0 {
			return false
		}
		after := end + 1
		if body[end] == 0x1b {
			if !bytes.HasPrefix(body[end:], []byte("\x1b\\")) {
				return false
			}
			after++
		}
		number, rest, ok := f.command(body[:end])
		if !ok || !slices.Contains(hostTermWrapped, number) {
			return false
		}
		found, inner = append(found, [2]string{number, rest}), body[after:]
	}
	for _, c := range found {
		f.modes.osc(c[0], c[1], wrap)
	}
	return len(found) > 0
}

// hostTermUndouble reads a tmux wrapping's content, where every ESC is
// written twice.
func hostTermUndouble(p []byte) ([]byte, bool) {
	single := bytes.ReplaceAll(p, []byte("\x1b\x1b"), []byte("\x1b"))
	return single, bytes.Count(p, []byte{0x1b}) == 2*bytes.Count(single, []byte{0x1b})
}

// hostTermLinkEnd ends a hyperlink.
const hostTermLinkEnd = "\x1b]8;;\x07"

// hostTermScreens are the private modes of the alternate screen, the one that
// saves the cursor first. A terminal may know some of them and not others.
var hostTermScreens = []int{1049, 1047, 47}

// hostTermModes is what the child's output has changed, and what it has asked
// that the terminal answers. A change once made stays noted: what the child
// says of it later clears nothing. Only which screen is on and how many
// keyboard flags are pushed follow the child, to say how to undo them.
type hostTermModes struct {
	dec map[int]bool // private modes moved from how a terminal starts
	alt int          // the alternate-screen mode the child takes itself to be on, or 0
	// screens are the alternate-screen modes it has set, each true until it is
	// reset by its own number.
	screens   map[int]bool
	carried   bool    // a screen was entered with origin mode on, which leaving it may bring back
	kitty     [2]int  // keyboard flags pushed, on the main and alternate screen
	pushed    int     // keyboard flags pushed in all
	flags     [2]bool // keyboard flags pushed or set
	otherKeys bool
	keypad    bool
	region    bool
	insert    bool
	cursor    bool    // a cursor shape
	charsets  [2]bool // line drawing as the first or second character set
	shifted   bool
	colours   map[string]bool // the resets owed
	link      bool            // a hyperlink opened
	pointer   bool            // a pointer shape
	progress  string          // what ends the progress shown, or nothing
	asked     int             // primary device attributes requests
}

func (m *hostTermModes) screen() int {
	if m.alt != 0 {
		return 1
	}
	return 0
}

// unsure reports whether it is open which screen is on: the child takes itself
// to be on the main one, and has not reset a screen mode by its own number.
func (m *hostTermModes) unsure() bool {
	return m.alt == 0 && slices.ContainsFunc(hostTermScreens, func(n int) bool { return m.screens[n] })
}

// keyboards are the screens whose keyboard flags the child may be changing.
func (m *hostTermModes) keyboards() []int {
	if m.unsure() {
		return []int{0, 1}
	}
	return []int{m.screen()}
}

func (m *hostTermModes) csi(key, params string) {
	fields := strings.Split(params, ";")
	number := func(i int) int {
		if i >= len(fields) {
			return 0
		}
		n, _ := strconv.Atoi(fields[i])
		return n
	}
	switch key {
	case "?h", "?l":
		on := key == "?h"
		for i := range fields {
			switch n := number(i); n {
			case 47, 1047, 1049:
				if !on {
					m.alt = 0
					if _, set := m.screens[n]; set {
						m.screens[n] = false
					}
					continue
				}
				if m.screens == nil {
					m.screens = map[int]bool{}
				}
				m.carried = m.carried || m.dec[6]
				m.alt, m.screens[n] = n, true
			default:
				// A mode is moved where it is set to what its reset is not.
				if back := hostTermPrivate[n]; back == 'l' && on || back == 'h' && !on {
					if m.dec == nil {
						m.dec = map[int]bool{}
					}
					m.dec[n] = true
				}
			}
		}
	case ">u":
		for _, s := range m.keyboards() {
			m.kitty[s]++
			m.flags[s] = true
		}
		m.pushed++
	case "<u":
		popped := 1 // unless a count is named, which may be none
		if params != "" {
			popped = number(0)
		}
		s := m.screen()
		m.kitty[s] = max(0, m.kitty[s]-popped)
	case "=u":
		for _, s := range m.keyboards() {
			m.flags[s] = m.flags[s] || number(0) != 0
		}
	case ">m":
		m.otherKeys = m.otherKeys || number(1) != 0
	case "h": // insert mode, the one the list holds
		m.insert = true
	case "r":
		m.region = m.region || params != ""
	case " q":
		m.cursor = m.cursor || number(0) != 0
	case "c":
		m.asked++
	}
}

// dropped notes that output read from the child never reached the window: what
// the child said there that it undid may still be on, so it counts as unsaid.
func (m *hostTermModes) dropped() {
	for n := range m.screens {
		m.screens[n] = true
	}
	m.alt = 0
	m.kitty = [2]int{m.pushed, m.pushed}
	set := m.flags[0] || m.flags[1]
	m.flags = [2]bool{set, set}
}

func (m *hostTermModes) escape(rest string) {
	switch rest {
	case "=":
		m.keypad = true
	case "(0":
		m.charsets[0] = true
	case ")0":
		m.charsets[1] = true
	}
}

func (m *hostTermModes) osc(number, rest string, wrap func(string) string) {
	owe := func(reset string) {
		if m.colours == nil {
			m.colours = map[string]bool{}
		}
		m.colours[reset] = true
	}
	switch number {
	case "4":
		for i, spec := range strings.Split(rest, ";") {
			if i%2 == 1 && spec != "?" {
				owe("104")
			}
		}
	case "10", "11", "12":
		if rest != "?" {
			owe("1" + number)
		}
	case "8":
		_, to, _ := strings.Cut(rest, ";")
		m.link = m.link || to != ""
	case "22":
		m.pointer = m.pointer || rest != "" && rest != "default"
	case "9":
		if state, ok := strings.CutPrefix(rest, "4;"); ok && state != "0" && !strings.HasPrefix(state, "0;") {
			m.progress = wrap("\x1b]9;4;0;\x07")
		}
	}
}

// reset is what returns the window to the shell: the keyboard, mouse, paste and
// screen settings, each only where the child changed it, so nothing is moved or
// erased that the child did not touch.
func (m *hostTermModes) reset() []byte {
	var b bytes.Buffer
	b.WriteString("\x18\x1b[?2026l") // end a half sequence and a held frame
	keyboard := func(s int) {
		if m.kitty[s] > 0 {
			fmt.Fprintf(&b, "\x1b[<%du", m.kitty[s])
		}
		if m.flags[s] {
			b.WriteString("\x1b[=0u")
		}
	}
	// Each screen keeps its own keyboard flags. A screen mode is owed by the
	// number that set it, since a terminal may not know another.
	var owed []int
	for _, n := range hostTermScreens {
		if m.screens[n] {
			owed = append(owed, n)
		}
	}
	leave := func(numbers []int) {
		for _, n := range numbers {
			fmt.Fprintf(&b, "\x1b[?%dl", n)
		}
	}
	// Origin mode turned on for the screen being left is turned off on it, so
	// that leaving puts back the cursor of the screen under it.
	early := m.alt != 0 && m.dec[6] && !m.carried
	switch {
	case m.alt != 0:
		keyboard(1)
		if early {
			b.WriteString("\x1b[?6l")
		}
		leave(owed)
	case len(m.screens) > 0:
		// The screen to go back to is entered and left by one number: 1049
		// where the child used it, which puts the cursor back where it was,
		// and otherwise a number that does not move it.
		var by int
		for _, n := range hostTermScreens {
			if _, set := m.screens[n]; set {
				by = n
				break
			}
		}
		switch {
		case m.screens[1049] || m.kitty[1] > 0 || m.flags[1]:
			fmt.Fprintf(&b, "\x1b[?%dh", by)
			keyboard(1)
			fmt.Fprintf(&b, "\x1b[?%dl", by)
			leave(slices.DeleteFunc(owed, func(n int) bool { return n == by }))
		case len(owed) > 0:
			leave(owed)
		default:
			// Mode 47 changes the screen and nothing else, so on the main
			// screen its reset does nothing.
			leave([]int{47})
		}
	}
	keyboard(0)
	if m.otherKeys {
		b.WriteString("\x1b[>4m")
	}
	// Turning off origin mode moves the cursor home, so it is written only
	// where the child turned it on.
	for _, n := range slices.Sorted(maps.Keys(m.dec)) {
		if n != 6 || !early {
			fmt.Fprintf(&b, "\x1b[?%d%c", n, hostTermPrivate[n])
		}
	}
	for _, x := range []struct {
		left  bool
		write string
	}{
		{m.keypad, "\x1b>"},
		{m.insert, "\x1b[4l"},
		{m.region, "\x1b7\x1b[r\x1b8"},
		{m.cursor, "\x1b[0 q"},
		{m.charsets[0], "\x1b(B"},
		{m.charsets[1], "\x1b)B"},
		{m.shifted, "\x0f"},
		{m.link, hostTermLinkEnd},
		{m.pointer, "\x1b]22;default\x07"},
		{m.progress != "", m.progress},
	} {
		if x.left {
			b.WriteString(x.write)
		}
	}
	for _, reset := range slices.Sorted(maps.Keys(m.colours)) {
		fmt.Fprintf(&b, "\x1b]%s\x07", reset)
	}
	b.WriteString("\x1b[0m")
	return b.Bytes()
}
