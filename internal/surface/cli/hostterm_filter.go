package cli

// The filter between a fenced host and the person's window
// (spc-2612261243535264, "The terminal"). The window stands outside the fence,
// so what the host writes is read as hostile: a terminal acts on it.
//
// No sequence that sets the clipboard or asks what it holds reaches the
// window. Sequences that carry a string (OSC, DCS, APC, PM, SOS) are let
// through by name and nothing else is: an operating-system command whose
// number is one a terminal interface draws with, a status, capability or image
// request, and a tmux or GNU screen wrapping whose whole content passes this
// same filter. A string is held until it ends and then judged whole, so a
// split between two reads changes nothing and no unfinished introducer is ever
// in the window. Everything else (text and control sequences) passes as it
// comes, watched for the modes it turns on (hostTermModes).
//
// The window is taken to read UTF-8, where a byte from 0x80 to 0x9f inside a
// character is part of that character and outside one is an 8-bit control;
// a locale naming an 8-bit character set makes every such byte a control. The
// one sequence that switches a terminal out of UTF-8 is dropped.

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// hostTermStringMax bounds a held string, an image being the longest a
	// host draws; a longer one is dropped whole.
	hostTermStringMax = 4 << 20
	// hostTermDepthMax bounds wrappings inside wrappings.
	hostTermDepthMax = 3
)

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
	depth    int
	modes    *hostTermModes

	state  hostTermState
	need   int  // continuation bytes of the character still to come
	lo, hi byte // the range of the next one
	seq    []byte
	kind   hostTermKind
	body   []byte
	strEsc bool // the string's last byte was ESC
	bel    bool // BEL ends this discarded string
	over   bool // the sequence outgrew its bound
	// dropped records that something the child wrote was not passed on.
	dropped bool
	out     []byte
}

func newHostTermFilter(eightBit bool) *hostTermFilter {
	return &hostTermFilter{eightBit: eightBit, modes: &hostTermModes{}}
}

// hostTermEightBit reports whether the locale names an 8-bit character set,
// in which every byte from 0x80 to 0x9f is a control to the terminal.
func hostTermEightBit(getenv func(string) string) bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := strings.ToLower(getenv(k)); v != "" {
			return strings.Contains(v, "8859") || strings.Contains(v, "latin")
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

// reset returns what turns off the modes the child left on.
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
			f.c1(b, 0xc2, b)
		case b >= 0xa0 && b <= 0xbf:
			f.emit(0xc2, b)
		default:
			f.dropped = true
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
	case b < 0x80:
		if b == 0x0e || b == 0x0f {
			f.modes.shifted = b == 0x0e
		}
		f.emit(b)
	case b <= 0x9f:
		f.c1(b, b)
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

// c1 takes the 8-bit control code, written as the bytes given. One that opens
// a string opens one that never passes: no host writes these forms.
func (f *hostTermFilter) c1(code byte, as ...byte) {
	switch code {
	case 0x90, 0x98, 0x9d, 0x9e, 0x9f:
		f.open(htDiscard)
		f.bel = code == 0x9d
	case 0x9b:
		f.emit(as...)
		f.state, f.seq, f.over = htCSI, f.seq[:0], false
	default:
		f.emit(as...)
	}
}

// escape holds ESC back until the byte that says what it begins: a lone one
// in the window would join onto whatever passed next.
func (f *hostTermFilter) escape(b byte) {
	plain := len(f.seq) == 1
	switch {
	case b == 0x1b:
		f.dropped, f.seq = true, f.seq[:1]
	case b == 0x18 || b == 0x1a:
		f.dropped, f.state = true, htGround
		f.emit(b)
	case b < 0x20:
		f.emit(b) // a terminal carries it out and stays in the escape
	case b == 0x7f:
	case b <= 0x2f:
		if len(f.seq) < 8 {
			f.seq = append(f.seq, b)
		} else {
			f.dropped, f.state = true, htGround
		}
	case b >= 0x80:
		f.dropped, f.state = true, htGround
		f.step(b)
	case plain && b == '[':
		f.emit(0x1b, b)
		f.state, f.seq, f.over = htCSI, f.seq[:0], false
	case plain && b == ']':
		f.open(htOSC)
	case plain && b == 'P':
		f.open(htDCS)
	case plain && (b == '_' || b == '^' || b == 'X'):
		f.open(htDiscard)
	default:
		f.state = htGround
		inter := string(f.seq[1:])
		if inter == "%" && b == '@' { // leaves UTF-8
			f.dropped = true
			return
		}
		f.emit(f.seq...)
		f.emit(b)
		f.modes.escape(inter, b)
	}
}

func (f *hostTermFilter) csi(b byte) {
	switch {
	case b == 0x1b:
		f.state, f.seq = htEsc, append(f.seq[:0], b)
	case b >= 0x80:
		f.state = htGround
		f.step(b)
	default:
		f.emit(b)
		switch {
		case b == 0x18 || b == 0x1a:
			f.state = htGround
		case b < 0x20 || b == 0x7f:
		case b <= 0x3f:
			if len(f.seq) < 128 {
				f.seq = append(f.seq, b)
			} else {
				f.over = true
			}
		default:
			f.state = htGround
			if !f.over {
				f.modes.csi(string(f.seq), b)
			}
			if f.modes.dec[5522] {
				// A terminal in this mode hands a paste over as something to
				// be read from the clipboard, and that read never passes: the
				// mode is turned straight off, so a paste stays a paste.
				f.modes.dec[5522] = false
				f.emit([]byte("\x1b[?5522l")...)
			}
		}
	}
}

// open begins holding a string.
func (f *hostTermFilter) open(k hostTermKind) {
	f.state, f.kind, f.body = htString, k, f.body[:0]
	f.strEsc, f.bel, f.over = false, false, false
	if k == htDiscard {
		f.dropped = true
	}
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
		f.dropped, f.state = true, htGround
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
			f.dropped = true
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
		if pass = f.oscAllowed(body); pass {
			f.modes.osc(string(body))
		}
	case f.kind == htDCS:
		pass = hostTermDCS.Match(body)
	case f.kind == htScreen:
		pass = f.clean(body)
	case f.kind == htTmux:
		inner, ok := hostTermUndouble(body[len("tmux;"):])
		pass = ok && f.clean(inner)
	}
	if !pass {
		f.dropped = true
		return
	}
	f.emit([]byte(introducer)...)
	f.emit(body...)
	f.emit([]byte(end)...)
}

// oscAllowed reports whether an operating-system command is one the window may
// have. Its text must be whole characters with no control of either width,
// since a terminal may end the string at one and read the rest as a new
// command.
func (f *hostTermFilter) oscAllowed(body []byte) bool {
	if !utf8.Valid(body) {
		return false
	}
	for _, r := range string(body) {
		if r < 0x20 || r >= 0x7f && r <= 0x9f {
			return false
		}
	}
	if f.eightBit && slices.ContainsFunc(body, func(b byte) bool { return b >= 0x80 && b <= 0x9f }) {
		return false
	}
	number, rest, _ := strings.Cut(string(body), ";")
	switch number {
	case "0", "1", "2", // titles
		"4", "10", "11", "12", "13", "14", "15", "16", "17", "19", "22", // colours and pointer
		"104", "105", "110", "111", "112", "113", "114", "115", "116", "117", "119",
		"7", "8", "9", "99", "133", "633": // folder, link, notice, progress, shell marks
		return true
	case "777":
		return strings.HasPrefix(rest, "notify;")
	}
	return false
}

// hostTermDCS matches the device strings that wrap nothing and may pass: a
// status request, a capability request, an image and the older
// synchronised-update marks.
var hostTermDCS = regexp.MustCompile(`^(\$q[ -~]*|\+q[0-9A-Fa-f;]*|[0-9;]*q[ -~\r\n]*|=[12]s)$`)

// clean reports whether a wrapping's content passes this filter whole, with
// nothing dropped and nothing left unfinished.
func (f *hostTermFilter) clean(inner []byte) bool {
	if f.depth >= hostTermDepthMax {
		return false
	}
	sub := &hostTermFilter{eightBit: f.eightBit, depth: f.depth + 1, modes: f.modes}
	sub.filter(inner)
	return !sub.dropped && sub.state == htGround
}

// hostTermUndouble reads a tmux wrapping's content, where every ESC is
// written twice.
func hostTermUndouble(p []byte) ([]byte, bool) {
	single := bytes.ReplaceAll(p, []byte("\x1b\x1b"), []byte("\x1b"))
	return single, bytes.Count(p, []byte{0x1b}) == 2*bytes.Count(single, []byte{0x1b})
}

// hostTermModes is what the child's output has turned on and not off again.
type hostTermModes struct {
	dec       map[int]bool // a private mode's last setting
	alt       int          // the alternate-screen mode that is on, or 0
	kitty     [2]int       // keyboard flags pushed, on the main and alternate screen
	kittySet  [2]bool      // keyboard flags set without a push
	otherKeys bool
	keypad    bool
	region    bool
	insert    bool
	cursor    bool // a cursor shape
	charset   bool // a line-drawing character set
	shifted   bool
	colours   map[string]bool // the resets owed
	progress  bool
}

func (m *hostTermModes) screen() int {
	if m.alt != 0 {
		return 1
	}
	return 0
}

func (m *hostTermModes) mode(n int, on bool) {
	if m.dec == nil {
		m.dec = map[int]bool{}
	}
	m.dec[n] = on
}

func (m *hostTermModes) csi(params string, final byte) {
	var prefix byte
	if params != "" && strings.IndexByte("?<=>", params[0]) >= 0 {
		prefix, params = params[0], params[1:]
	}
	fields := strings.Split(params, ";")
	number := func(i int) int {
		if i >= len(fields) {
			return 0
		}
		n, _ := strconv.Atoi(fields[i])
		return n
	}
	s := m.screen()
	switch {
	case prefix == '?' && (final == 'h' || final == 'l'):
		for i := range fields {
			switch n := number(i); n {
			case 47, 1047, 1049:
				m.alt = 0
				if final == 'h' {
					m.alt = n
				}
			default:
				m.mode(n, final == 'h')
			}
		}
	case prefix == '>' && final == 'u':
		m.kitty[s]++
	case prefix == '<' && final == 'u':
		m.kitty[s] = max(0, m.kitty[s]-max(1, number(0)))
	case prefix == '=' && final == 'u':
		m.kittySet[s] = number(0) != 0
	case prefix == '>' && final == 'm' && number(0) == 4:
		m.otherKeys = number(1) != 0
	case prefix != 0:
	case final == 'h' || final == 'l':
		if number(0) == 4 {
			m.insert = final == 'h'
		}
	case final == 'r':
		m.region = params != ""
	case final == 'q' && strings.HasSuffix(params, " "):
		n, _ := strconv.Atoi(strings.TrimSuffix(params, " "))
		m.cursor = n != 0
	case final == 'p' && params == "!": // a soft reset
		m.insert, m.region, m.keypad = false, false, false
		m.mode(1, false)
		m.mode(6, false)
		m.mode(25, true)
	}
}

func (m *hostTermModes) escape(inter string, final byte) {
	switch {
	case inter == "" && (final == '=' || final == '>'):
		m.keypad = final == '='
	case inter == "" && final == 'c': // a full reset
		*m = hostTermModes{}
	case inter == "(":
		m.charset = final != 'B'
	}
}

func (m *hostTermModes) osc(body string) {
	number, rest, _ := strings.Cut(body, ";")
	owe := func(reset string) {
		if m.colours == nil {
			m.colours = map[string]bool{}
		}
		m.colours[reset] = true
	}
	switch number {
	case "4":
		if !strings.HasSuffix(rest, "?") {
			owe("104")
		}
	case "10", "11", "12":
		if rest != "?" {
			owe("1" + number)
		}
	case "104", "110", "111", "112":
		delete(m.colours, number)
	case "9":
		if state, ok := strings.CutPrefix(rest, "4;"); ok {
			m.progress = state != "0" && !strings.HasPrefix(state, "0;")
		}
	}
}

// hostTermAlwaysOff are the modes turned off whether or not the output was
// seen to turn them on: mouse reports, focus reports, bracketed paste and the
// other reports a terminal sends by itself, none of which a shell asks for
// without asking again, and turning off one that is off does nothing.
var hostTermAlwaysOff = []int{9, 1000, 1001, 1002, 1003, 1004, 1005, 1006, 1015, 1016, 2004, 2031, 2048, 5522, 9001}

// reset is what returns the window to the shell: the keyboard, mouse, paste
// and screen settings. What would move or erase something when it is already
// off (the alternate screen, the scrolling region, the keyboard flags) is
// written only where the child left it on.
func (m *hostTermModes) reset() []byte {
	var b bytes.Buffer
	b.WriteString("\x18\x1b[?2026l") // end a half sequence and a held frame
	keyboard := func(s int) {
		if m.kitty[s] > 0 {
			fmt.Fprintf(&b, "\x1b[<%du", m.kitty[s])
		}
		if m.kittySet[s] {
			b.WriteString("\x1b[=0u")
		}
	}
	if m.alt != 0 {
		keyboard(1) // each screen keeps its own flags
		fmt.Fprintf(&b, "\x1b[?%dl", m.alt)
	}
	keyboard(0)
	if m.otherKeys {
		b.WriteString("\x1b[>4m")
	}
	for _, n := range hostTermAlwaysOff {
		fmt.Fprintf(&b, "\x1b[?%dl", n)
	}
	for _, n := range slices.Sorted(maps.Keys(m.dec)) {
		switch {
		case n == 7: // line wrap, on as a shell finds it
			if !m.dec[n] {
				b.WriteString("\x1b[?7h")
			}
		case m.dec[n] && n != 25 && n != 2026 && !slices.Contains(hostTermAlwaysOff, n):
			fmt.Fprintf(&b, "\x1b[?%dl", n)
		}
	}
	b.WriteString("\x1b[?25h")
	for _, x := range []struct {
		left  bool
		write string
	}{
		{m.keypad, "\x1b>"},
		{m.insert, "\x1b[4l"},
		{m.region, "\x1b7\x1b[r\x1b8"},
		{m.cursor, "\x1b[0 q"},
		{m.charset, "\x1b(B"},
		{m.shifted, "\x0f"},
		{m.progress, "\x1b]9;4;0;\x07"},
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
