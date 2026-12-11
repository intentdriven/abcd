package term

import (
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

// ErrBack is ESC pressed alone at a hidden read that goes back a step
// (ReadHiddenBack): nothing typed is kept.
var ErrBack = errors.New("went back a step")

// ReadHiddenBack reads one line from in with echo off, a key pasted at the
// terminal (spc-2610031241482088, "The key on hidden input"), and ESC goes
// back. A lone ESC, with no byte following it within the escape wait (a
// tenth of a second), returns ErrBack. Escape sequences that arrive with
// other bytes (an arrow key, the markers a terminal in bracketed-paste mode
// puts round a paste) and control keys are dropped, since no key holds
// them, so neither ends in a key the store refuses. Ctrl-C is
// ErrInterrupted, Ctrl-D on an empty line or Enter on nothing is "",
// Backspace removes the last character and Ctrl-U clears the line. Nothing
// typed is ever written to out, only the line ending Enter or ESC leaves.
// The terminal is restored on every way out: a return, an error, a panic
// (the deferred Guard), and SIGINT, SIGTERM or SIGHUP sent from outside (the
// session's own handler).
func ReadHiddenBack(in *os.File, out io.Writer) (string, error) {
	if !IsTerminal(in) {
		return "", errors.New("hidden input needs a terminal, and this is not one")
	}
	s, err := StartRaw(in, Hooks{})
	if err != nil {
		return "", err
	}
	defer s.Guard()
	more := func() []byte {
		var got []byte
		_ = withFd(in, func(fd int) error {
			a, err := getAttrs(fd)
			if err != nil {
				return err
			}
			if err := setAttrs(fd, waitAttrs(a)); err != nil {
				return err
			}
			defer func() { _ = setAttrs(fd, a) }()
			buf := make([]byte, 256)
			n, _ := in.Read(buf)
			got = append(got, buf[:n]...)
			return nil
		})
		return got
	}
	line, err := readHiddenLine(in, more)
	switch {
	case errors.Is(err, ErrInterrupted):
		_ = s.Restore()
		_, _ = io.WriteString(out, "\n")
		return "", ErrInterrupted
	case errors.Is(err, ErrBack):
		_, _ = io.WriteString(out, "\r\n")
		return "", ErrBack
	case err != nil:
		return "", err
	}
	_, _ = io.WriteString(out, "\r\n")
	return line, nil
}

// readHiddenLine is ReadHiddenBack's reading, over r in raw mode. more reads
// what follows a lone ESC within the escape wait, nothing when nothing does.
func readHiddenLine(r io.Reader, more func() []byte) (string, error) {
	var line []byte
	// esc is where an escape sequence stands across reads: 0 outside one,
	// 1 after ESC, 2 inside a CSI (ESC [) until its final byte, 3 after
	// SS3 (ESC O) until the one byte it takes.
	esc := 0
	buf := make([]byte, 256)
	for {
		n, err := r.Read(buf)
		if n == 0 {
			if err == nil {
				continue
			}
			if errors.Is(err, io.EOF) {
				return "", nil
			}
			return "", fmt.Errorf("the hidden input could not be read: %w", err)
		}
		chunk := buf[:n]
		if n == 1 && chunk[0] == 0x1b && esc == 0 {
			extra := more()
			if len(extra) == 0 {
				return "", ErrBack
			}
			chunk = append([]byte{0x1b}, extra...)
		}
		for _, b := range chunk {
			switch esc {
			case 1:
				switch b {
				case '[':
					esc = 2
				case 'O':
					esc = 3
				default:
					// ESC and another key (Alt and the key): the ESC is
					// dropped, the key kept.
					esc = 0
					if b >= 0x20 && b != 0x7f {
						line = append(line, b)
					}
				}
				continue
			case 2:
				if b >= 0x40 && b <= 0x7e {
					esc = 0
				}
				continue
			case 3:
				esc = 0
				continue
			}
			switch b {
			case '\r', '\n':
				return string(line), nil
			case 0x03:
				return "", ErrInterrupted
			case 0x04:
				if len(line) == 0 {
					return "", nil
				}
			case 0x1b:
				esc = 1
			case 0x15:
				line = line[:0]
			case 0x7f, 0x08:
				if len(line) > 0 {
					_, size := utf8.DecodeLastRune(line)
					line = line[:len(line)-size]
				}
			default:
				if b >= 0x20 {
					line = append(line, b)
				}
			}
			if utf8.RuneCount(line) >= maxHiddenRunes {
				return "", fmt.Errorf("the pasted line reached %d characters, the most hidden input takes, so it is refused", maxHiddenRunes)
			}
		}
	}
}
