package ask

import (
	"bytes"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// KeyKind is what one key press is to the answer loop.
type KeyKind int

// The keys the arrow-key list acts on.
const (
	KeyRune KeyKind = iota // a printable character: Key.Rune
	KeyUp
	KeyDown
	KeyPageUp
	KeyPageDown
	KeyHome
	KeyEnd
	KeyEnter
	KeyBackspace
	KeyEscape
	KeyLeft
	KeyRight
	KeyTab
	KeyInterrupt // Ctrl-C, the byte 0x03 under raw mode
	KeySuspend   // Ctrl-Z, the byte 0x1a under raw mode
)

// Key is one key press.
type Key struct {
	Kind KeyKind
	Rune rune
}

// csiKeys are the CSI and SS3 sequences the list acts on, in both cursor-key
// modes, with the Home and End spellings terminals send.
var csiKeys = map[string]KeyKind{
	"\x1b[A": KeyUp, "\x1bOA": KeyUp,
	"\x1b[B": KeyDown, "\x1bOB": KeyDown,
	"\x1b[C": KeyRight, "\x1bOC": KeyRight,
	"\x1b[D": KeyLeft, "\x1bOD": KeyLeft,
	"\x1b[H": KeyHome, "\x1bOH": KeyHome, "\x1b[1~": KeyHome, "\x1b[7~": KeyHome,
	"\x1b[F": KeyEnd, "\x1bOF": KeyEnd, "\x1b[4~": KeyEnd, "\x1b[8~": KeyEnd,
	"\x1b[5~": KeyPageUp,
	"\x1b[6~": KeyPageDown,
	"\x1b[Z":  KeyLeft, // Shift-Tab: the previous part
}

// DecodeKeys decodes what one read from a raw terminal holds. A sequence is
// taken whole or not at all: an unknown CSI or SS3 sequence is dropped, a lone
// ESC at the end of the read is Escape (a terminal sends a sequence in one
// write), and a character split across reads is returned in rest for the
// next. Other control bytes are dropped. It is the interviews' decoder: they
// never switch the keyboard protocol on, and KeyStream reads the forms they
// have no use for.
func DecodeKeys(b []byte) (keys []Key, rest []byte) {
	for len(b) > 0 {
		c := b[0]
		switch {
		case c == 0x1b:
			n := sequenceLen(b)
			if n == 1 {
				keys = append(keys, Key{Kind: KeyEscape})
			} else if k, ok := csiKeys[string(b[:n])]; ok {
				keys = append(keys, Key{Kind: k})
			}
			b = b[n:]
			continue
		case c < 0x20 || c == 0x7f:
			if k, ok := controlKey(c); ok {
				keys = append(keys, k)
			}
		case c < utf8.RuneSelf:
			keys = append(keys, Key{Kind: KeyRune, Rune: rune(c)})
		default:
			r, n, whole := decodeRune(b)
			if !whole {
				return keys, b
			}
			if r >= 0 {
				keys = append(keys, Key{Kind: KeyRune, Rune: r})
			}
			b = b[n:]
			continue
		}
		b = b[1:]
	}
	return keys, nil
}

// controlKey is the key a control byte is to the list: Enter as CR or LF,
// Backspace as DEL or BS, Tab, Ctrl-C and Ctrl-Z; false for the rest.
func controlKey(c byte) (Key, bool) {
	switch c {
	case '\r', '\n':
		return Key{Kind: KeyEnter}, true
	case 0x7f, 0x08:
		return Key{Kind: KeyBackspace}, true
	case '\t':
		return Key{Kind: KeyTab}, true
	case 0x03:
		return Key{Kind: KeyInterrupt}, true
	case 0x1a:
		return Key{Kind: KeySuspend}, true
	}
	return Key{}, false
}

// decodeRune decodes the multi-byte character b starts with: whole is false
// when b ends inside it, and r is -1 for an invalid encoding or a C1 control,
// which are dropped, n bytes of them.
func decodeRune(b []byte) (r rune, n int, whole bool) {
	if !utf8.FullRune(b) {
		return 0, 0, false
	}
	r, n = utf8.DecodeRune(b)
	if r == utf8.RuneError || r < 0xa0 {
		return -1, n, true
	}
	return r, n, true
}

// sequenceLen is the length of the escape sequence b starts with: 1 for a
// lone ESC (or ESC before anything that does not start a sequence), the whole
// CSI up to its final byte, or ESC O and one byte.
func sequenceLen(b []byte) int {
	if len(b) < 2 {
		return 1
	}
	switch b[1] {
	case '[':
		for i := 2; i < len(b); i++ {
			if b[i] >= 0x40 && b[i] <= 0x7e {
				return i + 1
			}
		}
		return len(b)
	case 'O':
		if len(b) >= 3 {
			return 3
		}
		return len(b)
	}
	return 1
}

// The bytes the stream decoder treats specially.
const (
	esc = 0x1b
	can = 0x18 // cancels a sequence in progress (ECMA-48)
	sub = 0x1a // cancels a sequence in progress (ECMA-48)
	bel = 0x07 // ends a control string
)

// maxSequence bounds the CSI or SS3 sequence a KeyStream holds whole. No key
// comes near it (the longest, a protocol key with an alternate, is under 30
// bytes); a longer sequence is not held but dropped to its final byte, so a
// terminal that never ends one cannot grow what is held.
const maxSequence = 128

// KeyStream decodes a terminal's input read by read, for a reader that waits
// on what is unfinished (the drive's, drivekeys.Reader, which it serves as a
// drivekeys.Decoder). It reads what DecodeKeys reads, through the same table
// of CSI and SS3 keys, and the forms the interviews have no use for:
//
//   - a key the keyboard protocol sends as CSI <code>[:<shifted>] [;
//     <modifiers>] u, and the modifiers on a legacy CSI key;
//   - Esc and a character sent together in one read as that character with
//     Meta, which is how Option or Alt as Meta arrives;
//   - every control letter, C-a to C-z, and the bracketed-paste markers.
//
// The terminal is not trusted. An unfinished sequence or character at the end
// of a read is held for the next, at most maxSequence bytes; a longer CSI is
// dropped to its final byte; a control string (OSC, DCS, APC, PM, SOS) is
// dropped to its terminator; a sequence cut by CAN, SUB, a control byte or a
// new Esc is dropped and what cut it read; an unknown sequence is dropped
// whole, never read as the keys of its bytes. Its keys are the same however
// the reads fall. It is not safe for concurrent use.
type KeyStream struct {
	held    []byte    // the unfinished tail of the last read
	skip    skipState // the rest of a sequence being dropped
	dropped uint64    // bytes that came to no key
}

// skipState is what a KeyStream is dropping across reads.
type skipState uint8

const (
	skipNone   skipState = iota
	skipCSI              // a CSI past maxSequence, to its final byte
	skipString           // a control string, to BEL or ST
)

// NewKeyStream is a stream decoder holding nothing.
func NewKeyStream() *KeyStream { return &KeyStream{} }

// Waiting reports whether the stream holds part of a sequence or a character,
// or is dropping a sequence: the caller waits, then calls Expire.
func (s *KeyStream) Waiting() bool { return len(s.held) > 0 || s.skip != skipNone }

// Dropped is how many bytes the stream has dropped since it was made: bytes
// that came to no key (a sequence dropped whole or cut, a control string, a
// control byte or a byte of no character, and what Expire drops). A reader
// compares it before and after a read to tell a read of one key from one
// key padded with what was dropped.
func (s *KeyStream) Dropped() uint64 { return s.dropped }

// Expire decides what is held once the caller's wait is over: a lone Esc is
// Escape; Esc and one byte that opens a sequence ([, O, ], P, _, ^, X) are that
// byte with Meta; anything else held is an unfinished sequence or character
// and is dropped; a sequence being dropped ends.
func (s *KeyStream) Expire() []drivekeys.Key {
	held, skip := s.held, s.skip
	s.held, s.skip = nil, skipNone
	switch {
	case skip != skipNone:
		s.dropped += uint64(len(held))
		return nil
	case len(held) == 1 && held[0] == esc:
		return []drivekeys.Key{{Kind: drivekeys.Escape}}
	case len(held) == 2 && held[0] == esc && held[1] >= 0x20 && held[1] < 0x7f:
		return []drivekeys.Key{{Kind: drivekeys.Char, Rune: rune(held[1]), Mod: drivekeys.ModMeta}}
	}
	s.dropped += uint64(len(held))
	return nil
}

// Decode returns the keys complete in what was held and b, and holds what is
// unfinished at its end.
func (s *KeyStream) Decode(b []byte) []drivekeys.Key {
	if len(s.held) > 0 {
		b = append(s.held, b...)
		s.held = nil
	}
	var keys []drivekeys.Key
	for i := 0; i < len(b); {
		var n int
		var k []drivekeys.Key
		switch s.skip {
		case skipCSI:
			n = s.dropCSI(b[i:])
		case skipString:
			n = s.dropString(b[i:])
		default:
			k, n = s.next(b[i:])
			keys = append(keys, k...)
		}
		if len(k) == 0 && n > 0 { // bytes taken that came to no key
			s.dropped += uint64(n)
		}
		if n < 0 { // unfinished: hold the rest
			s.held = append([]byte(nil), b[i:]...)
			break
		}
		i += n
	}
	return keys
}

// next decodes the key or sequence b starts with: the keys it came to and the
// bytes it took, or -1 when b ends before it does.
func (s *KeyStream) next(b []byte) ([]drivekeys.Key, int) {
	c := b[0]
	switch {
	case c == esc:
		return s.escape(b)
	case c == 0x08:
		return one(drivekeys.Key{Kind: drivekeys.Ctrl, Rune: 'h'}), 1
	case c < 0x20 || c == 0x7f:
		if k, ok := controlKey(c); ok {
			return one(streamKey(k)), 1
		}
		if c >= 0x01 && c <= 0x1a {
			return one(drivekeys.Key{Kind: drivekeys.Ctrl, Rune: rune('a' + c - 1)}), 1
		}
		return nil, 1
	case c < utf8.RuneSelf:
		return one(drivekeys.Key{Kind: drivekeys.Char, Rune: rune(c)}), 1
	}
	r, n, whole := decodeRune(b)
	if !whole {
		return nil, -1
	}
	if r < 0 {
		return nil, n
	}
	return one(drivekeys.Key{Kind: drivekeys.Char, Rune: r}), n
}

// escape decodes what an Esc at b[0] opens.
func (s *KeyStream) escape(b []byte) ([]drivekeys.Key, int) {
	if len(b) < 2 {
		return nil, -1
	}
	switch d := b[1]; {
	case d == '[':
		return s.csi(b)
	case d == 'O':
		if len(b) < 3 {
			return nil, -1
		}
		if f := b[2]; f >= 0x40 && f <= 0x7e {
			if k, ok := csiKeys[string(b[:3])]; ok {
				return one(streamKey(Key{Kind: k})), 3
			}
			return nil, 3
		}
		return one(drivekeys.Key{Kind: drivekeys.Char, Rune: 'O', Mod: drivekeys.ModMeta}), 2
	case d == ']' || d == 'P' || d == '_' || d == '^' || d == 'X':
		if len(b) < 3 {
			return nil, -1
		}
		s.skip = skipString
		return nil, 2
	case d >= 0x20 && d < 0x7f:
		return one(drivekeys.Key{Kind: drivekeys.Char, Rune: rune(d), Mod: drivekeys.ModMeta}), 2
	case d >= utf8.RuneSelf:
		r, n, whole := decodeRune(b[1:])
		if !whole {
			return nil, -1
		}
		if r >= 0 {
			return one(drivekeys.Key{Kind: drivekeys.Char, Rune: r, Mod: drivekeys.ModMeta}), 1 + n
		}
	}
	// Esc before Esc, a control byte or a byte that starts no character: Esc,
	// then whatever follows.
	return one(drivekeys.Key{Kind: drivekeys.Escape}), 1
}

// csi decodes the CSI sequence b starts with. Parameter and intermediate
// bytes run to a final byte; CAN or SUB cancels the sequence and is taken with
// it; any other byte cuts it, and is read next. Past maxSequence the sequence
// is dropped to its end by dropCSI.
func (s *KeyStream) csi(b []byte) ([]drivekeys.Key, int) {
	for j := 2; j < len(b); j++ {
		if j >= maxSequence {
			s.skip = skipCSI
			return nil, j
		}
		switch c := b[j]; {
		case c >= 0x40 && c <= 0x7e:
			k, ok := csiKey(b[:j+1])
			if !ok {
				return nil, j + 1
			}
			return one(k), j + 1
		case c >= 0x20 && c <= 0x3f:
		case c == can || c == sub:
			return nil, j + 1
		default:
			return nil, j
		}
	}
	if len(b) >= maxSequence {
		s.skip = skipCSI
		return nil, len(b)
	}
	return nil, -1
}

// dropCSI drops what is left of a CSI sequence past maxSequence, by the rules
// csi reads it with.
func (s *KeyStream) dropCSI(b []byte) int {
	for j, c := range b {
		switch {
		case c >= 0x20 && c <= 0x3f:
			continue
		case c >= 0x40 && c <= 0x7e, c == can, c == sub:
			s.skip = skipNone
			return j + 1
		default:
			s.skip = skipNone
			return j
		}
	}
	return len(b)
}

// dropString drops what is left of a control string: up to BEL or ST (Esc \),
// or up to CAN or SUB, taken with it, or up to a new Esc, read next. An Esc at
// the end of b is held, since the next read may make it ST.
func (s *KeyStream) dropString(b []byte) int {
	for j, c := range b {
		switch c {
		case bel, can, sub:
			s.skip = skipNone
			return j + 1
		case esc:
			if j+1 == len(b) {
				if j == 0 {
					return -1
				}
				return j
			}
			s.skip = skipNone
			if b[j+1] == '\\' {
				return j + 2
			}
			return j
		}
	}
	return len(b)
}

// csiKey is the key a whole CSI sequence names, or false for one the stream
// does not know: a terminal's answer, a private or malformed sequence, or a
// key outside what the stream reads.
func csiKey(seq []byte) (drivekeys.Key, bool) {
	switch string(seq) {
	case "\x1b[200~":
		return drivekeys.Key{Kind: drivekeys.PasteStart}, true
	case "\x1b[201~":
		return drivekeys.Key{Kind: drivekeys.PasteEnd}, true
	case "\x1b[Z": // Shift-Tab: the interviews read it as Left, the stream as itself
		return drivekeys.Key{Kind: drivekeys.Tab, Mod: drivekeys.ModShift}, true
	}
	if k, ok := csiKeys[string(seq)]; ok {
		return streamKey(Key{Kind: k}), true
	}
	final := seq[len(seq)-1]
	fields, ok := csiFields(seq[2 : len(seq)-1])
	if !ok || len(fields) == 0 {
		return drivekeys.Key{}, false
	}
	mod, ok := modifiers(fields)
	if !ok {
		return drivekeys.Key{}, false
	}
	switch final {
	case 'u':
		if !protocolShape(fields) {
			return drivekeys.Key{}, false
		}
		return protocolKey(fields, mod)
	case '~':
		if len(fields) != 2 || len(fields[0]) != 1 {
			return drivekeys.Key{}, false
		}
		kind, known := tildeKinds[fields[0][0]]
		return drivekeys.Key{Kind: kind, Mod: mod}, known
	case 'A', 'B', 'C', 'D', 'H', 'F':
		if len(fields) != 2 || len(fields[0]) != 1 || fields[0][0] != 1 {
			return drivekeys.Key{}, false
		}
		k := csiKeys["\x1b["+string(final)]
		return drivekeys.Key{Kind: streamKey(Key{Kind: k}).Kind, Mod: mod}, true
	}
	return drivekeys.Key{}, false
}

// tildeKinds are the CSI <n> ~ keys the stream reads with modifiers.
var tildeKinds = map[int]drivekeys.Kind{
	1: drivekeys.Home, 7: drivekeys.Home, 4: drivekeys.End, 8: drivekeys.End,
	5: drivekeys.PageUp, 6: drivekeys.PageDown,
}

// maxParam bounds a CSI parameter: seven digits hold every code point and
// every modifier; a longer one is malformed.
const maxParam = 7

// csiFields parses CSI parameters: fields split by ';', sub-fields by ':',
// each a decimal number of at most maxParam digits (an empty sub-field is 0).
// A private marker (<, =, >, ?) or an intermediate byte makes the sequence
// one the stream does not read.
func csiFields(p []byte) ([][]int, bool) {
	if len(p) == 0 {
		return nil, true
	}
	var fields [][]int
	for _, field := range bytes.Split(p, []byte{';'}) {
		var subs []int
		for _, sub := range bytes.Split(field, []byte{':'}) {
			if len(sub) > maxParam {
				return nil, false
			}
			n := 0
			for _, c := range sub {
				if c < '0' || c > '9' {
					return nil, false
				}
				n = n*10 + int(c-'0')
			}
			subs = append(subs, n)
		}
		fields = append(fields, subs)
	}
	return fields, true
}

// modifiers reads the modifier field, the second, as the protocol and xterm
// write it: one more than a bit set of Shift 1, Alt 2, Ctrl 4, Super 8,
// Hyper 16, Meta 32, Caps Lock 64 and Num Lock 128. The locks change no key;
// Alt and Meta are both Meta; a key with Super or Hyper, or a bit past those
// eight, is not one the drive reads. The field's second sub-field is the
// protocol's event type: a press (1) or a repeat (2) is read, a release (3)
// or anything else is not a press.
func modifiers(fields [][]int) (drivekeys.Mod, bool) {
	if len(fields) < 2 {
		return 0, true
	}
	if len(fields[1]) > 2 { // the modifiers and the event type, for every final
		return 0, false
	}
	m := fields[1][0]
	if m < 1 || m-1 > 255 {
		return 0, false
	}
	if len(fields[1]) > 1 && fields[1][1] != 1 && fields[1][1] != 2 {
		return 0, false
	}
	bits := (m - 1) &^ (64 | 128)
	if bits&(8|16) != 0 {
		return 0, false
	}
	var mod drivekeys.Mod
	if bits&1 != 0 {
		mod |= drivekeys.ModShift
	}
	if bits&(2|32) != 0 {
		mod |= drivekeys.ModMeta
	}
	if bits&4 != 0 {
		mod |= drivekeys.ModCtrl
	}
	return mod, true
}

// shifted is the character Shift makes of an unshifted one on a US layout,
// for a protocol key that does not report its shifted character itself.
var shifted = map[rune]rune{
	0x60: '~', // the grave accent, by number: termsafe's audit holds its literal to code-span pairing
	'1':  '!', '2': '@', '3': '#', '4': '$', '5': '%', '6': '^',
	'7': '&', '8': '*', '9': '(', '0': ')', '-': '_', '=': '+', '[': '{',
	']': '}', '\\': '|', ';': ':', '\'': '"', ',': '<', '.': '>', '/': '?',
}

// protocolShape reports whether a CSI u key's parameters keep to the
// protocol's shape: at most three fields, the key code with its shifted and
// base alternates (three sub-fields), the modifiers with the event type (two),
// and one code point of text. Nothing reads a field past those, so a key padded
// with them is dropped rather than taken: the longest key the stream takes is
// 50 bytes (a legacy key, its modifier field capped the same way by
// modifiers, is at most 26), and drivekeys.MinRead holds a read to more.
func protocolShape(fields [][]int) bool {
	limits := [...]int{3, 2, 1}
	if len(fields) > len(limits) {
		return false
	}
	for i, f := range fields {
		if len(f) > limits[i] {
			return false
		}
	}
	return true
}

// protocolKey is the key a CSI u sequence names: Esc whatever its modifiers,
// Enter, Tab, Backspace, a control letter, or a character with Meta or Shift
// taken into it. The protocol's own functional keys (code points U+E000 to
// U+F8FF), the C1 range and anything else are not keys the stream reads.
func protocolKey(fields [][]int, mod drivekeys.Mod) (drivekeys.Key, bool) {
	code := fields[0][0]
	switch code {
	case 27:
		return drivekeys.Key{Kind: drivekeys.Escape}, true
	case 13:
		return drivekeys.Key{Kind: drivekeys.Enter, Mod: mod}, true
	case 9:
		return drivekeys.Key{Kind: drivekeys.Tab, Mod: mod}, true
	case 127:
		return drivekeys.Key{Kind: drivekeys.Backspace, Mod: mod}, true
	case 8: // the byte 0x08, which the stream reads as C-h
		return drivekeys.Key{Kind: drivekeys.Ctrl, Rune: 'h', Mod: mod &^ drivekeys.ModCtrl}, true
	}
	if code < 0x20 || code >= 0x7f && code < 0xa0 || code >= 0xe000 && code <= 0xf8ff || !utf8.ValidRune(rune(code)) {
		return drivekeys.Key{}, false
	}
	r := rune(code)
	if mod&drivekeys.ModCtrl != 0 {
		if mod&drivekeys.ModShift != 0 || r < 'a' || r > 'z' {
			return drivekeys.Key{}, false
		}
		return drivekeys.Key{Kind: drivekeys.Ctrl, Rune: r, Mod: mod &^ drivekeys.ModCtrl}, true
	}
	if mod&drivekeys.ModShift != 0 {
		switch alt := fields[0]; {
		case len(alt) > 1 && alt[1] >= 0x20 && utf8.ValidRune(rune(alt[1])):
			r = rune(alt[1])
		case r >= 'a' && r <= 'z':
			r -= 'a' - 'A'
		default:
			if s, ok := shifted[r]; ok {
				r = s
			}
		}
		mod &^= drivekeys.ModShift
	}
	return drivekeys.Key{Kind: drivekeys.Char, Rune: r, Mod: mod}, true
}

// streamKind is the drivekeys kind of each kind DecodeKeys names.
var streamKind = map[KeyKind]drivekeys.Kind{
	KeyRune: drivekeys.Char, KeyUp: drivekeys.Up, KeyDown: drivekeys.Down,
	KeyPageUp: drivekeys.PageUp, KeyPageDown: drivekeys.PageDown,
	KeyHome: drivekeys.Home, KeyEnd: drivekeys.End, KeyEnter: drivekeys.Enter,
	KeyBackspace: drivekeys.Backspace, KeyEscape: drivekeys.Escape,
	KeyLeft: drivekeys.Left, KeyRight: drivekeys.Right, KeyTab: drivekeys.Tab,
}

// streamKey is k as the stream reports it: Ctrl-C and Ctrl-Z are the control
// letters they are.
func streamKey(k Key) drivekeys.Key {
	switch k.Kind {
	case KeyInterrupt:
		return drivekeys.Key{Kind: drivekeys.Ctrl, Rune: 'c'}
	case KeySuspend:
		return drivekeys.Key{Kind: drivekeys.Ctrl, Rune: 'z'}
	}
	return drivekeys.Key{Kind: streamKind[k.Kind], Rune: k.Rune}
}

func one(k drivekeys.Key) []drivekeys.Key { return []drivekeys.Key{k} }
