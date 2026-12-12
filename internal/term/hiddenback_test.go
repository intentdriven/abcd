package term

import (
	"errors"
	"io"
	"testing"
)

// chunks is a reader that hands out one chunk a read, as a terminal in raw
// mode hands out what arrived together.
type chunks struct{ parts []string }

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.parts) == 0 {
		return 0, io.EOF
	}
	n := copy(p, c.parts[0])
	c.parts = c.parts[1:]
	return n, nil
}

// TestReadHiddenLineTakesALoneEscapeAsBack: ESC alone, with nothing after it
// within the escape wait, goes back and keeps nothing; an ESC that arrives
// with bytes after it stays in the line, so a paste loses no character;
// Backspace, Enter and Ctrl-C keep their meaning.
func TestReadHiddenLineTakesALoneEscapeAsBack(t *testing.T) {
	none := func() []byte { return nil }
	if _, err := readHiddenLine(&chunks{[]string{"sk-ab", "\x1b"}}, none); !errors.Is(err, ErrBack) {
		t.Errorf("a lone ESC: %v, want ErrBack", err)
	}
	follows := func() []byte { return []byte("sk-or-123") }
	if got, err := readHiddenLine(&chunks{[]string{"\x1b", "\r"}}, follows); err != nil || got != "sk-or-123" {
		t.Errorf("ESC with a paste after it: %q, %v; want the paste, the ESC dropped", got, err)
	}
	if got, err := readHiddenLine(&chunks{[]string{"abc\x7fd\r"}}, none); err != nil || got != "abd" {
		t.Errorf("Backspace: %q, %v", got, err)
	}
	if _, err := readHiddenLine(&chunks{[]string{"ab\x03"}}, none); !errors.Is(err, ErrInterrupted) {
		t.Errorf("Ctrl-C: %v", err)
	}
}

// TestReadHiddenLineDropsEscapeSequencesAndControls: no key holds an escape
// sequence or a control byte, so an arrow key, the markers bracketed-paste
// mode puts round a paste (split across reads, too), and stray controls are
// dropped rather than ending in a key the store refuses; Ctrl-U clears.
func TestReadHiddenLineDropsEscapeSequencesAndControls(t *testing.T) {
	none := func() []byte { return nil }
	for _, tc := range []struct {
		name  string
		parts []string
		want  string
	}{
		{"an arrow key", []string{"sk-\x1b[Dab\r"}, "sk-ab"},
		{"bracketed paste", []string{"\x1b[200~sk-pasted-1\x1b[201~\r"}, "sk-pasted-1"},
		{"a marker split across reads", []string{"\x1b[20", "0~sk-split\x1b", "[201~", "\r"}, "sk-split"},
		{"an SS3 key", []string{"sk\x1bOA-1\r"}, "sk-1"},
		{"a stray control", []string{"sk\x01\x07-2\t\r"}, "sk-2"},
		{"Ctrl-U clears the line", []string{"typo\x15sk-3\r"}, "sk-3"},
		{"Alt and a key", []string{"x\x1bsk-4\r"}, "xsk-4"},
	} {
		got, err := readHiddenLine(&chunks{append([]string(nil), tc.parts...)}, none)
		if err != nil || got != tc.want {
			t.Errorf("%s: %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}
