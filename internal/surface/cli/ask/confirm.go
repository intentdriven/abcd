package ask

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
)

// This file is the one way abcd asks a yes or no away from the drawn list, and
// the rule for which keys of a read may answer any question. At a terminal a
// question is answered only by what is typed at it: input waiting when it
// appears is dropped, keys that arrive together answer no approval, and input
// that ends is a no. No caller asks for this and none can leave it out; a
// front door that read the terminal itself would (TestEveryTerminalReadIsListed
// in the cli package names each that does).

// discardInput is term.DiscardInput; tests make it fail.
var discardInput = term.DiscardInput

// discard drops what in's terminal holds unread, with an error in words a
// question that is then not asked ends on.
func discard(in *os.File) error {
	if err := discardInput(in); err != nil {
		return fmt.Errorf("the terminal's waiting input could not be cleared, so nothing typed is taken as an answer: %w", err)
	}
	return nil
}

// Yes reports whether a typed answer is a yes: y or yes, in any letter case.
func Yes(answer string) bool {
	a := strings.ToLower(strings.TrimSpace(answer))
	return a == "y" || a == "yes"
}

// Lines reads answers typed a line at a time. Off a terminal it reads the
// stream as it comes, one line an answer, so piped answers line up with the
// questions; one Lines serves every question of a run.
type Lines struct {
	r *bufio.Reader
	// tty is the terminal the answers are typed at, nil off one.
	tty *os.File
}

// NewLines is the line reader over in.
func NewLines(in io.Reader) *Lines {
	l := &Lines{r: bufio.NewReader(in)}
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		l.tty = f
	}
	return l
}

// Ask writes prompt on w and returns the line typed as its answer, trimmed,
// with io.EOF once the input has ended. At a terminal the answer is a line
// typed after the prompt and ended with ENTER, and where the waiting input
// cannot be cleared it says so on w and answers as the end of input does; off
// one, a last line with no newline is an answer too, returned beside the
// io.EOF.
func (l *Lines) Ask(w io.Writer, prompt string) (string, error) {
	if _, err := io.WriteString(w, prompt); err != nil {
		return "", err
	}
	if l.tty != nil {
		if err := discard(l.tty); err != nil {
			fmt.Fprintf(w, "\n%v\n", err)
			return "", io.EOF
		}
		_, _ = l.r.Discard(l.r.Buffered())
		term.LineReady()
	}
	line, err := l.r.ReadString('\n')
	if err != nil && l.tty != nil {
		return "", err
	}
	return strings.TrimSpace(line), err
}

// Confirm asks prompt and reports a yes; everything else, an empty line and
// the end of input included, is a no.
func (l *Lines) Confirm(w io.Writer, prompt string) bool {
	answer, _ := l.Ask(w, prompt)
	return Yes(answer)
}

// ConfirmKey writes prompt on w and reads one key from in in raw mode: y is a
// yes, Ctrl-C ErrInterrupted, and every other key, and the end of input, a no.
// Keys that came too early or together are no answer; the first time, a line
// says so and the prompt is written again.
func ConfirmKey(in *os.File, w io.Writer, prompt string) (bool, error) {
	if _, err := io.WriteString(w, prompt); err != nil {
		return false, err
	}
	s, err := term.StartRaw(in, term.Hooks{})
	if err != nil {
		return false, err
	}
	defer s.Guard()
	if err := discard(in); err != nil {
		return false, err
	}
	var gate term.EnterGate
	gate.Open()
	buf := make([]byte, 64)
	var pending []byte
	said := false
	for {
		n, rerr := in.Read(buf)
		var keys []Key
		keys, pending = DecodeKeys(append(pending, buf[:n]...))
		keys, dropped := answering(keys, gate.Admits(), oneKey)
		if len(keys) == 0 && rerr == nil {
			if dropped && !said {
				said = true
				_, _ = io.WriteString(w, "\r\n  "+droppedNote+"\r\n"+prompt)
			}
			continue
		}
		_ = s.Restore()
		_, _ = io.WriteString(w, "\r\n")
		if len(keys) == 0 {
			return false, nil
		}
		if keys[0].Kind == KeyInterrupt {
			return false, ErrInterrupted
		}
		return keys[0].Kind == KeyRune && (keys[0].Rune == 'y' || keys[0].Rune == 'Y'), nil
	}
}

// droppedNote is what a question says of keys answering dropped.
const droppedNote = "keys pressed too early or together were not used; press one key at a time"

// pace is which keys of one read a question takes.
type pace int

const (
	// oneKey is an approval, and any question that does not say it is
	// something else: a key counts only when it came alone.
	oneKey pace = iota
	// moves is a plain choice: as oneKey, but the keys that only move the
	// cursor count when they come together too, as a held arrow key's do.
	moves
	// typing is a long list or a typed answer, which is typed and pasted
	// into: every key counts, and only ENTER waits.
	typing
)

// paceOf is the pace q is read at.
func paceOf(q question.Question) pace {
	switch {
	case q.List != nil || q.Typed != "":
		return typing
	case q.Choice:
		return moves
	}
	return oneKey
}

// answering is the keys of one read that may act on the question on screen,
// and whether it dropped any. ready is whether the question has been up for
// term.EnterDebounce. Ctrl-C always acts, and so does ESC on its own: neither
// can agree to anything.
func answering(keys []Key, ready bool, p pace) (acts []Key, dropped bool) {
	for _, k := range keys {
		ok := false
		switch {
		case k.Kind == KeyInterrupt, k.Kind == KeyEscape && len(keys) == 1:
			ok = true
		case p == typing:
			ok = ready || k.Kind != KeyEnter
		case ready:
			ok = len(keys) == 1 || p == moves && k.moves()
		}
		if ok {
			acts = append(acts, k)
		}
	}
	return acts, len(acts) < len(keys)
}

// moves reports whether k only moves a list's cursor.
func (k Key) moves() bool {
	switch k.Kind {
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown, KeyHome, KeyEnd:
		return true
	}
	return false
}

// KeyGate holds an approval's rule for a front door that decodes the
// terminal's keys itself, as the drive's start does.
type KeyGate struct{ gate term.EnterGate }

// Open says the question has just appeared.
func (g *KeyGate) Open() { g.gate.Open() }

// Admits reports whether the keys of one read answer the question.
func (g *KeyGate) Admits(keys ...Key) bool {
	acts, _ := answering(keys, g.gate.Admits(), oneKey)
	return len(acts) == 1
}
