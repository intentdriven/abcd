package drivekeys_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

const ms = time.Millisecond

// TestKeysALoneEscIsEscAfterTheWait: a lone Esc byte is held, since it may
// open an arrow key's sequence, and is the ESC key once the wait runs out on
// the fixture clock, not a moment sooner. Under the keyboard protocol Esc
// arrives as its own sequence and is ESC at once, with nothing to wait on.
func TestKeysALoneEscIsEscAfterTheWait(t *testing.T) {
	r := newReader()
	if got := r.Feed([]byte("\x1b"), t0); len(got.Keys) != 0 {
		t.Fatalf("a lone Esc byte came to %q at once, want it held", got.Keys)
	}
	at, ok := r.Deadline()
	if !ok || !at.Equal(t0.Add(50*ms)) {
		t.Fatalf("deadline %v %v, want %v", at, ok, t0.Add(50*ms))
	}
	if got := r.Expire(t0.Add(49 * ms)); len(got.Keys) != 0 {
		t.Fatalf("at 49ms the Esc came to %q, want it still held", got.Keys)
	}
	if got := r.Expire(t0.Add(50 * ms)); !slices.Equal(got.Keys, []string{"ESC"}) || got.Several {
		t.Fatalf("at 50ms: %+v, want ESC alone", got)
	}
	if _, ok := r.Deadline(); ok {
		t.Error("the reader still waits after the Esc was decided")
	}
	if got := r.Expire(t0.Add(time.Second)); len(got.Keys) != 0 {
		t.Errorf("a second Expire came to %q", got.Keys)
	}

	r = newReader()
	if got := r.Feed([]byte("\x1b[27u"), t0); !slices.Equal(got.Keys, []string{"ESC"}) {
		t.Fatalf("the protocol's Esc came to %q, want ESC at once", got.Keys)
	}
	if _, ok := r.Deadline(); ok {
		t.Error("the reader waits after the protocol's Esc")
	}
}

// TestKeysEscAndAKeyTogetherAreMeta: Esc and a key in one read are the key
// with Meta, which is how Option or Alt as Meta arrives; the pair split by a
// read boundary inside the wait is the same key. Once the wait has run out,
// Esc was Esc and the next key is itself.
func TestKeysEscAndAKeyTogetherAreMeta(t *testing.T) {
	if got := keysOf("\x1bv"); !slices.Equal(got, []string{"M-v"}) {
		t.Errorf("Esc v in one read came to %q, want M-v", got)
	}
	r := newReader()
	r.Feed([]byte("\x1b"), t0)
	if got := r.Feed([]byte("w"), t0.Add(10*ms)); !slices.Equal(got.Keys, []string{"M-w"}) {
		t.Errorf("Esc then w inside the wait came to %q, want M-w", got.Keys)
	}
	r = newReader()
	r.Feed([]byte("\x1b"), t0)
	if got := r.Expire(t0.Add(50 * ms)); !slices.Equal(got.Keys, []string{"ESC"}) {
		t.Fatalf("the wait ran out on %q, want ESC", got.Keys)
	}
	if got := r.Feed([]byte("q"), t0.Add(60*ms)); !slices.Equal(got.Keys, []string{"q"}) {
		t.Errorf("q after the wait came to %q, want q", got.Keys)
	}
	// Esc before a control key, or a second Esc, is Esc then that key.
	if got := keysOf("\x1b\r"); !slices.Equal(got, []string{"ESC", "RET"}) {
		t.Errorf("Esc RET came to %q", got)
	}
	if got := keysOf("\x1b\x1b"); !slices.Equal(got, []string{"ESC", "ESC"}) {
		t.Errorf("Esc Esc came to %q", got)
	}
}

// TestKeysASequenceSplitAcrossReadsIsOneKey: an arrow key, a page key, a
// protocol key and a character, each split at every byte across reads, come
// to the one key, and nothing is named before the last part arrives.
func TestKeysASequenceSplitAcrossReadsIsOneKey(t *testing.T) {
	for seq, want := range map[string]string{
		"\x1b[A":              "up",
		"\x1bOB":              "down",
		"\x1b[6~":             "pgdn",
		"\x1b[99;5u":          "C-c",
		"\x1b[44;4u":          "M-<",
		"é":                   "é",
		"\x1b[200~x\x1b[201~": "",
	} {
		for cut := 1; cut < len(seq); cut++ {
			r := newReader()
			first := r.Feed([]byte(seq[:cut]), t0)
			second := r.Feed([]byte(seq[cut:]), t0.Add(5*ms))
			got := append(first.Keys, second.Keys...)
			if want == "" {
				if len(got) != 0 || len(second.Pastes) != 1 || second.Pastes[0].Text != "x" {
					t.Errorf("%q cut at %d: keys %q pastes %+v, want the one paste", seq, cut, got, second.Pastes)
				}
				continue
			}
			if len(first.Keys) != 0 || !slices.Equal(got, []string{want}) {
				t.Errorf("%q cut at %d came to %q then %q, want %q once", seq, cut, first.Keys, second.Keys, want)
			}
		}
	}
	// Three reads.
	r := newReader()
	var got []string
	for i, part := range []string{"\x1b", "[", "D"} {
		got = append(got, r.Feed([]byte(part), t0.Add(time.Duration(i)*ms)).Keys...)
	}
	if !slices.Equal(got, []string{"left"}) {
		t.Errorf("Esc, [, D in three reads came to %q, want left", got)
	}
}

// TestKeysTheStopChord: C-x then C-c is the stop chord, in either form of C-c;
// C-x then anything else is nothing, and the key after it is itself. While C-x
// waits, Prefix says so for the key bar.
func TestKeysTheStopChord(t *testing.T) {
	for _, cc := range []string{"\x03", "\x1b[99;5u"} {
		r := newReader()
		if got := r.Feed([]byte("\x18"), t0); len(got.Keys) != 0 || r.Prefix() != "C-x-" {
			t.Fatalf("C-x came to %q with prefix %q, want nothing and C-x-", got.Keys, r.Prefix())
		}
		if got := r.Feed([]byte(cc), t0.Add(ms)); !slices.Equal(got.Keys, []string{drivekeys.StopChord}) || r.Prefix() != "" {
			t.Errorf("C-x then %q came to %q prefix %q, want %q", cc, got.Keys, r.Prefix(), drivekeys.StopChord)
		}
	}
	for _, other := range []string{"q", "\x18", "\x1b[A", "\x07", "\x1b[1;5A"} {
		r := newReader()
		r.Feed([]byte("\x18"), t0)
		if got := r.Feed([]byte(other), t0.Add(ms)); len(got.Keys) != 0 || r.Prefix() != "" {
			t.Errorf("C-x then %q came to %q prefix %q, want nothing", other, got.Keys, r.Prefix())
		}
		if got := r.Feed([]byte("q"), t0.Add(2*ms)); !slices.Equal(got.Keys, []string{"q"}) {
			t.Errorf("after C-x %q, q came to %q", other, got.Keys)
		}
	}
	// C-x then Esc, once the wait has run out, is nothing too.
	r := newReader()
	r.Feed([]byte("\x18\x1b"), t0)
	if got := r.Expire(t0.Add(50 * ms)); len(got.Keys) != 0 || r.Prefix() != "" {
		t.Errorf("C-x then a lone Esc came to %q prefix %q", got.Keys, r.Prefix())
	}
	if got := keysOf("\x03"); !slices.Equal(got, []string{"C-c"}) {
		t.Errorf("C-c alone came to %q", got)
	}
}

// TestKeysAMarkedPasteIsDroppedWhole: a bracketed paste names no key, however
// it is cut across reads, and is reported once as a paste carrying its
// printable characters for a prompt; every read with part of it is flagged.
// One past MaxPaste is cut and says so, and a paste whose end marker never
// comes ends once the input has been quiet for PasteQuiet.
func TestKeysAMarkedPasteIsDroppedWhole(t *testing.T) {
	r := newReader()
	got := r.Feed([]byte("\x1b[200~q a\r\x1b[A\x18\x03\x1b[201~"), t0)
	if len(got.Keys) != 0 || !got.Several || len(got.Pastes) != 1 || got.Pastes[0].Text != "q a" {
		t.Fatalf("one-read paste: %+v, want no key and the paste %q", got, "q a")
	}
	if r.Prefix() != "" {
		t.Errorf("a pasted C-x left the prefix %q", r.Prefix())
	}

	r = newReader()
	var keys []string
	var pastes []drivekeys.Paste
	for i, part := range []string{"\x1b[20", "0~qq", "aa\x1b[2", "01", "~"} {
		read := r.Feed([]byte(part), t0.Add(time.Duration(i)*ms))
		keys = append(keys, read.Keys...)
		pastes = append(pastes, read.Pastes...)
		if i > 0 && !read.Several {
			t.Errorf("read %d of the paste, %q, is not flagged", i, part)
		}
	}
	if len(keys) != 0 || len(pastes) != 1 || pastes[0].Text != "qqaa" {
		t.Errorf("a paste in five reads: keys %q pastes %+v", keys, pastes)
	}
	if got := r.Feed([]byte("q"), t0.Add(10*ms)); !slices.Equal(got.Keys, []string{"q"}) || got.Several {
		t.Errorf("after the paste, q came to %+v", got)
	}

	r = newReader()
	big := strings.Repeat("x", drivekeys.MaxPaste+10)
	got = r.Feed([]byte("\x1b[200~"+big+"\x1b[201~"), t0)
	if len(got.Pastes) != 1 || !got.Pastes[0].Cut || len([]rune(got.Pastes[0].Text)) != drivekeys.MaxPaste {
		t.Errorf("a paste past the bound: cut %v, %d characters", len(got.Pastes) == 1 && got.Pastes[0].Cut, len(got.Pastes[0].Text))
	}

	r = newReader()
	if got := r.Feed([]byte("\x1b[200~qn"), t0); len(got.Keys) != 0 || len(got.Pastes) != 0 {
		t.Fatalf("an open paste: %+v", got)
	}
	at, ok := r.Deadline()
	if !ok || !at.Equal(t0.Add(drivekeys.PasteQuiet)) {
		t.Fatalf("an open paste's deadline %v %v, want %v", at, ok, t0.Add(drivekeys.PasteQuiet))
	}
	if got := r.Expire(t0.Add(drivekeys.PasteQuiet - ms)); len(got.Pastes) != 0 {
		t.Fatalf("the paste ended before it was quiet: %+v", got)
	}
	got = r.Expire(t0.Add(drivekeys.PasteQuiet))
	if len(got.Keys) != 0 || len(got.Pastes) != 1 || !got.Pastes[0].Unended || got.Pastes[0].Text != "qn" {
		t.Fatalf("a paste with no end, once quiet: %+v", got)
	}
	if got := r.Feed([]byte("q"), t0.Add(2*time.Second)); !slices.Equal(got.Keys, []string{"q"}) {
		t.Errorf("after an unended paste, q came to %q", got.Keys)
	}
}

// TestKeysAReadOfSeveralKeysIsFlagged: a caller refuses to act on a stop for
// a read that holds more than one key, so a typed run of keys or a pasted
// chord never stops the drive; one key alone is not flagged.
func TestKeysAReadOfSeveralKeysIsFlagged(t *testing.T) {
	for b, several := range map[string]bool{
		"q":            false,
		"\x1b[A":       false,
		"\x1b[99;5u":   false,
		"qa":           true,
		"\x1b[A\x1b[A": true,
		"\x18\x03":     true,
		"n\x1b[1;5A":   true, // a key outside the vocabulary still counts
		"\x1b[?62;1c":  false,
	} {
		r := newReader()
		if got := r.Feed([]byte(b), t0); got.Several != several {
			t.Errorf("%q: Several %v, want %v (keys %q)", b, got.Several, several, got.Keys)
		}
	}
}

// TestKeysAnUnknownSequenceIsDroppedWhole: a sequence the reader does not
// know, a terminal's answer, a control string or a key outside the
// vocabulary names nothing, and none of its bytes is read as a key: the key
// after it in the same read is itself.
func TestKeysAnUnknownSequenceIsDroppedWhole(t *testing.T) {
	for _, seq := range []string{
		"\x1b[99;9X",
		"\x1b[?62;1;4c",
		"\x1b[?1u",
		"\x1b[>1u",
		"\x1b[12;40R",
		"\x1b[I", "\x1b[O",
		"\x1b[48;24;80;600;800t",
		"\x1b[?2026;2$y",
		"\x1b]11;rgb:0000/0000/0000\x07",
		"\x1b]52;c;cXE=\x1b\\",
		"\x1bP1$r0m\x1b\\",
		"\x1b_Gi=1;OK\x1b\\",
		"\x1b^private\x1b\\",
		"\x1bXsos\x07",
		"\x1b[3~", "\x1b[15~", "\x1bOP",
		"\x1b[57399u", "\x1b[97;9u", "\x1b[1;5A", "\x1b[99999999999u",
		"\x1b[u", "\x1b[;5u", "\x1b[0;5u", "\x1b[1114112u", "\x1b[55296u",
		"\xc2\x9b", "\xff", "\x00", "\x1c",
	} {
		if got := keysOf(seq + "x"); !slices.Equal(got, []string{"x"}) {
			t.Errorf("%q then x came to %q, want x alone", seq, got)
		}
	}
}

// TestKeysWhatTheReaderHoldsIsBounded: a sequence longer than any key is
// dropped to its end, in one read or in many, and nothing of it is read as a
// key; a control string with no end is dropped until the input is quiet; a
// sequence cut short by a control byte or a new sequence is dropped and what
// cut it is read.
func TestKeysWhatTheReaderHoldsIsBounded(t *testing.T) {
	long := "\x1b[" + strings.Repeat("1;", 5000) + "5~"
	if got := keysOf(long + "x"); !slices.Equal(got, []string{"x"}) {
		t.Errorf("a long sequence in one read came to %q, want x alone", got)
	}
	r := newReader()
	var keys []string
	for i := 0; i < len(long); i += 7 {
		keys = append(keys, r.Feed([]byte(long[i:min(i+7, len(long))]), t0).Keys...)
	}
	keys = append(keys, r.Feed([]byte("y"), t0).Keys...)
	if !slices.Equal(keys, []string{"y"}) {
		t.Errorf("a long sequence in many reads came to %q, want y alone", keys)
	}

	r = newReader()
	if got := r.Feed([]byte("\x1b]0;"+strings.Repeat("q", 100000)), t0); len(got.Keys) != 0 {
		t.Fatalf("an endless control string came to %d keys", len(got.Keys))
	}
	if got := r.Feed([]byte(strings.Repeat("a", 1000)), t0.Add(10*ms)); len(got.Keys) != 0 {
		t.Fatalf("more of it came to %d keys", len(got.Keys))
	}
	at, ok := r.Deadline()
	if !ok {
		t.Fatal("the reader does not wait on an unended control string")
	}
	if got := r.Expire(at); len(got.Keys) != 0 {
		t.Errorf("the quiet came to %q", got.Keys)
	}
	if got := r.Feed([]byte("q"), at.Add(ms)); !slices.Equal(got.Keys, []string{"q"}) {
		t.Errorf("after the quiet, q came to %q", got.Keys)
	}

	for seq, want := range map[string][]string{
		"\x1b[12\x1b[A":  {"up"},
		"\x1b[1;\x03":    {"C-c"},
		"\x1b[1;\x18q":   {"q"}, // CAN cancels the sequence and is not C-x
		"\x1b]0;t\x1b[B": {"down"},
		"\x1b[5\x1aq":    {"q"}, // SUB too, and is not C-z
	} {
		if got := keysOf(seq); !slices.Equal(got, want) {
			t.Errorf("%q came to %q, want %q", seq, got, want)
		}
	}
}
