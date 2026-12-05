package ask

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// streamCorpus holds every form the stream decoder reads: plain bytes, the
// legacy CSI and SS3 keys, the keyboard protocol's CSI u with modifiers and
// alternate keys, Meta pairs, bracketed paste, terminal answers, control
// strings, malformed and cut sequences and a long one.
var streamCorpus = "q\x01\x03\x08\x1a\t\r\n\x7fé\x1b[A\x1bOB\x1b[5~\x1b[1;5C" +
	"\x1b[99;5u\x1b[27u\x1b[44:60;4u\x1b[119;35u\x1b[57399u\x1bv\x1b<\x1b\r" +
	"\x1b[200~paste\x1b[201~\x1b[?62;1c\x1b]52;c;cQ==\x1b\\\x1bP1$r\x07" +
	"\x1b[1;\x03\x1b[12\x1b[D\x1b[5\x18x\xc2\x9b\xff" +
	"\x1b[" + strings.Repeat("9", 300) + "~z\x1b"

// streamAll decodes b in one read.
func streamAll(b []byte) []drivekeys.Key {
	s := NewKeyStream()
	return s.Decode(b)
}

// TestStreamKeysDecodesTheProtocolsForm: under the keyboard protocol a key is
// CSI <code>[:<shifted>] [; <modifiers>] u. Ctrl-C is Ctrl c, Esc is Escape
// whatever its modifiers, Alt is Meta, a shifted key takes its shifted
// character, and a protocol key with Super or Hyper, or one of the protocol's
// own functional keys, is dropped. The legacy CSI keys report their
// modifiers.
func TestStreamKeysDecodesTheProtocolsForm(t *testing.T) {
	cases := map[string][]drivekeys.Key{
		"\x1b[99;5u":    {{Kind: drivekeys.Ctrl, Rune: 'c'}},
		"\x1b[122;5u":   {{Kind: drivekeys.Ctrl, Rune: 'z'}},
		"\x1b[27u":      {{Kind: drivekeys.Escape}},
		"\x1b[27;7u":    {{Kind: drivekeys.Escape}},
		"\x1b[13u":      {{Kind: drivekeys.Enter}},
		"\x1b[9u":       {{Kind: drivekeys.Tab}},
		"\x1b[127u":     {{Kind: drivekeys.Backspace}},
		"\x1b[118;3u":   {{Kind: drivekeys.Char, Rune: 'v', Mod: drivekeys.ModMeta}},
		"\x1b[44;4u":    {{Kind: drivekeys.Char, Rune: '<', Mod: drivekeys.ModMeta}},
		"\x1b[44:60;4u": {{Kind: drivekeys.Char, Rune: '<', Mod: drivekeys.ModMeta}},
		"\x1b[97;2u":    {{Kind: drivekeys.Char, Rune: 'A'}},
		"\x1b[97;7u":    {{Kind: drivekeys.Ctrl, Rune: 'a', Mod: drivekeys.ModMeta}},
		"\x1b[97;9u":    nil,
		"\x1b[97;17u":   nil,
		"\x1b[99;5:1u":  {{Kind: drivekeys.Ctrl, Rune: 'c'}},
		"\x1b[106;1:2u": {{Kind: drivekeys.Char, Rune: 'j'}},
		"\x1b[99;5:3u":  nil, // a release is not a press
		"\x1b[99;5:4u":  nil,
		"\x1b[113;257u": nil, // a modifier bit the protocol does not have
		"\x1b[113;1u":   {{Kind: drivekeys.Char, Rune: 'q'}},
		// Shift-Tab is the same key in either form, and code 8 is the byte
		// 0x08's C-h.
		"\x1b[Z":      {{Kind: drivekeys.Tab, Mod: drivekeys.ModShift}},
		"\x1b[9;2u":   {{Kind: drivekeys.Tab, Mod: drivekeys.ModShift}},
		"\x1b[8u":     {{Kind: drivekeys.Ctrl, Rune: 'h'}},
		"\x08":        {{Kind: drivekeys.Ctrl, Rune: 'h'}},
		"\x1b[57399u": nil,
		"\x1b[1;5A":   {{Kind: drivekeys.Up, Mod: drivekeys.ModCtrl}},
		"\x1b[5;3~":   {{Kind: drivekeys.PageUp, Mod: drivekeys.ModMeta}},
		"\x1b[200~":   {{Kind: drivekeys.PasteStart}},
		"\x1b[201~":   {{Kind: drivekeys.PasteEnd}},
	}
	for in, want := range cases {
		if got := streamAll([]byte(in)); !reflect.DeepEqual(got, want) {
			t.Errorf("%q decoded %+v, want %+v", in, got, want)
		}
	}
}

// TestStreamKeysDecodeTheSameHoweverTheReadsFall: a terminal's bytes decode
// to the same keys whether they come in one read or are cut anywhere into
// two, so an escape sequence split across reads is never misread.
func TestStreamKeysDecodeTheSameHoweverTheReadsFall(t *testing.T) {
	b := []byte(streamCorpus)
	whole := streamAll(b)
	if len(whole) == 0 {
		t.Fatal("the corpus decoded to nothing")
	}
	for cut := 1; cut < len(b); cut++ {
		s := NewKeyStream()
		got := append(s.Decode(b[:cut]), s.Decode(b[cut:])...)
		if !reflect.DeepEqual(got, whole) {
			t.Fatalf("cut at %d (%q | %q): %+v, want %+v", cut, b[max(0, cut-8):cut], b[cut:min(len(b), cut+8)], got, whole)
		}
	}
	// Three reads: every pair of cut points.
	for i := 1; i < len(b); i++ {
		for j := i + 1; j < len(b); j++ {
			s := NewKeyStream()
			got := append(append(s.Decode(b[:i]), s.Decode(b[i:j])...), s.Decode(b[j:])...)
			if !reflect.DeepEqual(got, whole) {
				t.Fatalf("cut at %d and %d: %+v, want %+v", i, j, got, whole)
			}
		}
	}
}

// TestStreamKeysHoldsABoundedTail: whatever a terminal sends, the stream
// holds at most maxSequence bytes between reads; a longer sequence is dropped
// to its end rather than held.
func TestStreamKeysHoldsABoundedTail(t *testing.T) {
	s := NewKeyStream()
	s.Decode([]byte("\x1b["))
	for range 1000 {
		s.Decode([]byte("1234567890;"))
		if len(s.held) > maxSequence {
			t.Fatalf("held %d bytes, bound %d", len(s.held), maxSequence)
		}
	}
	if got := s.Decode([]byte("Ax")); !reflect.DeepEqual(got, []drivekeys.Key{{Kind: drivekeys.Char, Rune: 'x'}}) {
		t.Errorf("after the long sequence: %+v, want x alone", got)
	}
	if s.Waiting() {
		t.Error("the stream still waits after the long sequence ended")
	}
}

// TestStreamKeysExpireDecidesWhatWasHeld: once the caller's wait runs out, a
// lone Esc is Escape, Esc and the byte that opens a sequence are that byte
// with Meta, and anything longer held is an unfinished sequence and dropped;
// a control string being dropped ends.
func TestStreamKeysExpireDecidesWhatWasHeld(t *testing.T) {
	for held, want := range map[string][]drivekeys.Key{
		"\x1b":     {{Kind: drivekeys.Escape}},
		"\x1b[":    {{Kind: drivekeys.Char, Rune: '[', Mod: drivekeys.ModMeta}},
		"\x1bO":    {{Kind: drivekeys.Char, Rune: 'O', Mod: drivekeys.ModMeta}},
		"\x1b]":    {{Kind: drivekeys.Char, Rune: ']', Mod: drivekeys.ModMeta}},
		"\x1b[1;5": nil,
		"\xc3":     nil,
		"\x1b\xc3": nil,
		"\x1b]0;t": nil,
	} {
		s := NewKeyStream()
		if got := s.Decode([]byte(held)); len(got) != 0 || !s.Waiting() {
			t.Fatalf("%q decoded %+v waiting %v, want it held", held, got, s.Waiting())
		}
		if got := s.Expire(); !reflect.DeepEqual(got, want) {
			t.Errorf("%q expired to %+v, want %+v", held, got, want)
		}
		if s.Waiting() {
			t.Errorf("%q: still waiting after Expire", held)
		}
		if got := s.Decode([]byte("q")); !reflect.DeepEqual(got, []drivekeys.Key{{Kind: drivekeys.Char, Rune: 'q'}}) {
			t.Errorf("%q: q after Expire decoded %+v", held, got)
		}
	}
}

// TestStreamKeysBoundsAProtocolKey: a CSI u key has at most the fields and
// sub-fields the protocol defines (three fields; three sub-fields in the
// first, two in the second, one in the third), so the longest key the stream
// takes is 50 bytes, and a key padded past that, with fields nothing reads,
// is dropped and counted, which flags its read.
func TestStreamKeysBoundsAProtocolKey(t *testing.T) {
	longest := "\x1b[0000113:0000113:0000113;0000001:0000001;0000113u"
	if len(longest) != 50 {
		t.Fatalf("the longest form is %d bytes, want 50", len(longest))
	}
	if len(longest) >= drivekeys.MinRead {
		t.Errorf("drivekeys.MinRead is %d, not more than the longest key's %d bytes", drivekeys.MinRead, len(longest))
	}
	q := []drivekeys.Key{{Kind: drivekeys.Char, Rune: 'q'}}
	for _, in := range []string{longest, "\x1b[113;1;113u", "\x1b[113u"} {
		if got := streamAll([]byte(in)); !reflect.DeepEqual(got, q) {
			t.Errorf("%q decoded %+v, want q", in, got)
		}
	}
	// The longest legacy key is shorter still.
	legacy := "\x1b[0000005;0000001:0000001~"
	if got := streamAll([]byte(legacy)); !reflect.DeepEqual(got, []drivekeys.Key{{Kind: drivekeys.PageUp}}) || len(legacy) >= len(longest) {
		t.Errorf("%q (%d bytes) decoded %+v, want pgup under %d bytes", legacy, len(legacy), got, len(longest))
	}
	for _, in := range []string{
		"\x1b[113;1;0:0:0u",
		"\x1b[113;1;0;0u",
		"\x1b[113:113:113:113;1u",
		"\x1b[113;1:1:1u",
		"\x1b[113;1;113:113u",
		// The legacy keys' modifier field has the same two sub-fields.
		"\x1b[5;1:1:0:0~",
		"\x1b[1;1:1:0A",
		"\x1b[1;1:1:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0H",
	} {
		s := NewKeyStream()
		if got := s.Decode([]byte(in)); len(got) != 0 || s.Dropped() != uint64(len(in)) {
			t.Errorf("%q decoded %+v dropping %d, want nothing and every byte dropped", in, got, s.Dropped())
		}
	}
}

// TestStreamKeysCountsWhatItDrops: every byte that comes to no key is
// counted, so a reader can tell a read of one key from a read of one key and
// a sequence dropped beside it; a key, or bytes held for the next read, are
// not counted.
func TestStreamKeysCountsWhatItDrops(t *testing.T) {
	for in, want := range map[string]uint64{
		"q":                                      0,
		"\x1b[A":                                 0,
		"\x1b[99;5u":                             0,
		"\x1b":                                   0, // held, not dropped
		"\x1b[12":                                0,
		"\x1b[?1;2cq":                            7,
		"q\x1b]0;x\x07":                          6,
		"\x1b[1;\x03":                            4,
		"\x1b[5\x18q":                            4,
		"\x00\x1c\xff\xc2\x9b":                   5,
		"\x1bOP":                                 3,
		"\x1b[" + strings.Repeat("1", 200) + "~": 203,
	} {
		s := NewKeyStream()
		s.Decode([]byte(in))
		if got := s.Dropped(); got != want {
			t.Errorf("%q: dropped %d, want %d", in, got, want)
		}
	}
	// What Expire drops is counted; a lone Esc it decides is not.
	s := NewKeyStream()
	s.Decode([]byte("\x1b[1;5"))
	s.Expire()
	if got := s.Dropped(); got != 5 {
		t.Errorf("an expired unfinished sequence: dropped %d, want 5", got)
	}
	s = NewKeyStream()
	s.Decode([]byte("\x1b"))
	s.Expire()
	if got := s.Dropped(); got != 0 {
		t.Errorf("an expired lone Esc: dropped %d, want 0", got)
	}
}

// TestStreamKeysLeavesTheInterviewsDecoderAsItWas: DecodeKeys, the
// interviews' decoder, still drops a protocol key and still reads Esc before
// a letter as Escape and the letter, because the interviews never switch the
// protocol on.
func TestStreamKeysLeavesTheInterviewsDecoderAsItWas(t *testing.T) {
	keys, rest := DecodeKeys([]byte("\x1b[99;5u\x1bv"))
	want := []Key{{Kind: KeyEscape}, {Kind: KeyRune, Rune: 'v'}}
	if !reflect.DeepEqual(keys, want) || len(rest) != 0 {
		t.Errorf("DecodeKeys: %v rest %q, want %v", keys, rest, want)
	}
}

// TestStreamKeysSurvivesHostileBytes feeds random reads weighted toward the
// bytes sequences are made of and holds the invariants: no panic, the tail
// held stays in bound, every Char is a rune of 0x20 or above, every Ctrl a
// letter, and the keys are the same as in one read.
func TestStreamKeysSurvivesHostileBytes(t *testing.T) {
	alphabet := []byte("\x1b\x1b\x1b[[[O];:?<>$~u~uABCDHF0123456789\x07\x18\x1a\x03\\Pq \x7f\xc3\xa9\xff")
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 2000 {
		b := make([]byte, rng.IntN(200))
		for i := range b {
			b[i] = alphabet[rng.IntN(len(alphabet))]
		}
		s := NewKeyStream()
		var got []drivekeys.Key
		for rest := b; len(rest) > 0; {
			n := 1 + rng.IntN(min(len(rest), 16))
			got = append(got, s.Decode(rest[:n])...)
			rest = rest[n:]
			if len(s.held) > maxSequence {
				t.Fatalf("round %d: held %d bytes", round, len(s.held))
			}
		}
		if whole := streamAll(b); !reflect.DeepEqual(got, whole) {
			t.Fatalf("round %d %q: in reads %+v, whole %+v", round, b, got, whole)
		}
		got = append(got, s.Expire()...)
		for _, k := range got {
			if k.Kind == drivekeys.Char && k.Rune < 0x20 || k.Kind == drivekeys.Ctrl && (k.Rune < 'a' || k.Rune > 'z') {
				t.Fatalf("round %d %q: decoded %+v", round, b, k)
			}
		}
	}
}

// FuzzStreamKeys holds the same invariants on fuzzed input cut at a fuzzed
// point.
func FuzzStreamKeys(f *testing.F) {
	f.Add([]byte(streamCorpus), 7)
	f.Add([]byte("\x1b[200~\x1b[201~"), 3)
	f.Add([]byte("\x1b]0;\x1b\\q"), 4)
	f.Fuzz(func(t *testing.T, b []byte, cut int) {
		if len(b) == 0 {
			return
		}
		cut = (cut%len(b) + len(b)) % len(b)
		s := NewKeyStream()
		got := append(s.Decode(b[:cut]), s.Decode(b[cut:])...)
		if len(s.held) > maxSequence {
			t.Fatalf("held %d bytes", len(s.held))
		}
		if whole := streamAll(b); !reflect.DeepEqual(got, whole) {
			t.Fatalf("cut at %d: %+v, whole %+v", cut, got, whole)
		}
	})
}
