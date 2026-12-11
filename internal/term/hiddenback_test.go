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
	if got, err := readHiddenLine(&chunks{[]string{"\x1b", "\r"}}, follows); err != nil || got != "\x1bsk-or-123" {
		t.Errorf("ESC with a paste after it: %q, %v; want every byte kept", got, err)
	}
	if got, err := readHiddenLine(&chunks{[]string{"\x1b[Ask-1\r"}}, none); err != nil || got != "\x1b[Ask-1" {
		t.Errorf("a paste that begins with an ESC sequence: %q, %v", got, err)
	}
	if got, err := readHiddenLine(&chunks{[]string{"abc\x7fd\r"}}, none); err != nil || got != "abd" {
		t.Errorf("Backspace: %q, %v", got, err)
	}
	if _, err := readHiddenLine(&chunks{[]string{"ab\x03"}}, none); !errors.Is(err, ErrInterrupted) {
		t.Errorf("Ctrl-C: %v", err)
	}
}
