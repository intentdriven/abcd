package ask

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// MultiOption is one row of a multi-select: the value returned, its label,
// and a grey note beside it.
type MultiOption struct {
	Value string
	Label string
	Note  string
}

// MultiSelect asks title over opts on out, under the lines above (already
// painted and safe), ticks first holding the values
// ticked to start, and reads keys from in in raw mode: ↑↓ move, SPACE
// selects or unselects, ENTER is done, and ESC goes back: ErrBack, with the
// ticks on screen returned so the step asked again keeps them. It returns
// the values ticked, in the options' order, none ticked meaning nothing yet.
// Ctrl-C is ErrInterrupted.
// The question is erased when it is answered, so what follows draws where it
// stood. The terminal is restored on every return.
func MultiSelect(in *os.File, out io.Writer, above []string, title string, opts []MultiOption, ticked []string, mode term.ColorMode, ascii bool) ([]string, error) {
	m := newMulti(opts, ticked)
	s, err := term.StartRaw(in, term.Hooks{})
	if err != nil {
		return nil, err
	}
	defer s.Guard()
	drawn := 0
	draw := func() error {
		lines := append(append([]string(nil), above...), m.lines(title, mode, ascii)...)
		var b strings.Builder
		if drawn > 0 {
			fmt.Fprintf(&b, "\x1b[%dA\r\x1b[J", drawn)
		}
		for _, l := range lines {
			b.WriteString(l + "\r\n")
		}
		drawn = len(lines)
		_, err := io.WriteString(out, b.String())
		return err
	}
	erase := func() {
		if drawn > 0 {
			fmt.Fprintf(out, "\x1b[%dA\r\x1b[J", drawn)
		}
	}
	if err := discard(in); err != nil {
		return nil, err
	}
	var gate term.EnterGate
	if err := draw(); err != nil {
		return nil, err
	}
	if err := discard(in); err != nil {
		return nil, err
	}
	gate.Open()
	buf := make([]byte, 64)
	var pending []byte
	for {
		n, rerr := in.Read(buf)
		pending = append(pending, buf[:n]...)
		var keys []Key
		keys, pending = DecodeKeys(pending)
		acts, dropped := answering(keys, gate.Admits(), moves)
		m.note = ""
		if dropped {
			m.note = droppedNote
		}
		for _, k := range acts {
			if out := m.apply(k); out != multiGoOn {
				erase()
				_ = s.Restore()
				return m.result(out)
			}
		}
		if err := draw(); err != nil {
			return nil, err
		}
		if rerr != nil {
			if rerr == io.EOF {
				rerr = errors.New("the terminal closed before the question was answered")
			}
			return nil, rerr
		}
	}
}

// multi is a multi-select's state, apart from the terminal.
type multi struct {
	opts   []MultiOption
	ticked []bool
	cursor int
	note   string // what is said of keys that were not used
}

func newMulti(opts []MultiOption, ticked []string) *multi {
	m := &multi{opts: opts, ticked: make([]bool, len(opts))}
	for i, o := range opts {
		for _, t := range ticked {
			if o.Value == t {
				m.ticked[i] = true
			}
		}
	}
	return m
}

// The outcomes of one key.
const (
	multiGoOn = iota
	multiDone
	multiBack
	multiInterrupted
)

// result is what MultiSelect returns for an outcome that ends it: the ticks
// and nil when done, the ticks on screen and ErrBack on ESC, and
// ErrInterrupted on Ctrl-C.
func (m *multi) result(outcome int) ([]string, error) {
	switch outcome {
	case multiInterrupted:
		return nil, ErrInterrupted
	case multiBack:
		return m.values(), ErrBack
	}
	return m.values(), nil
}

func (m *multi) apply(k Key) int {
	switch {
	case k.Kind == KeyInterrupt:
		return multiInterrupted
	case k.Kind == KeyEnter:
		return multiDone
	case k.Kind == KeyEscape:
		return multiBack
	case k.Kind == KeyUp:
		if m.cursor > 0 {
			m.cursor--
		}
	case k.Kind == KeyDown:
		if m.cursor < len(m.opts)-1 {
			m.cursor++
		}
	case k.Kind == KeyRune && k.Rune == ' ':
		if len(m.opts) > 0 {
			m.ticked[m.cursor] = !m.ticked[m.cursor]
		}
	}
	return multiGoOn
}

func (m *multi) values() []string {
	out := []string{}
	for i, o := range m.opts {
		if m.ticked[i] {
			out = append(out, o.Value)
		}
	}
	return out
}

// lines draws the question as the Connect lab does: the title in bold, one
// row per option (a tick mark, ● ticked and green or ○, the label padded to
// one column and the note grey), the cursor's row in reverse video behind
// a ›, and the key line.
func (m *multi) lines(title string, mode term.ColorMode, ascii bool) []string {
	pointer, on, off := "›", "●", "○"
	if ascii {
		pointer, on, off = ">", "[x]", "[ ]"
	}
	width := 0
	for _, o := range m.opts {
		width = max(width, textwidth.Columns(termsafe.Sanitize(o.Label)))
	}
	out := []string{"  " + mode.Paint(term.RoleTitle, termsafe.Sanitize(title))}
	for i, o := range m.opts {
		mark := off
		if m.ticked[i] {
			mark = mode.Paint(term.RolePositive, on)
		}
		label := termsafe.Sanitize(o.Label)
		label += strings.Repeat(" ", width-textwidth.Columns(label))
		note := mode.Paint(term.RoleHint, termsafe.Sanitize(o.Note))
		if i == m.cursor {
			out = append(out, "  "+reverse(mode, pointer+" "+mark+" "+label)+"   "+note)
			continue
		}
		out = append(out, "    "+mark+" "+label+"   "+note)
	}
	if m.note != "" {
		out = append(out, "  "+m.note)
	}
	out = append(out, "", KeyLine(mode, "ESC", "back", "↑↓", "choose", "SPACE", "select", "ENTER", "done"))
	return out
}

// reverse draws s in reverse video, the cursor's row; Mono leaves it plain.
func reverse(mode term.ColorMode, s string) string {
	if mode == term.Mono {
		return s
	}
	return "\x1b[7m" + s + "\x1b[0m"
}

// KeyLine draws a key line: each key in bold and what it does in grey, three
// spaces between, at the margin.
func KeyLine(mode term.ColorMode, pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, mode.Paint(term.RoleTitle, pairs[i])+" "+mode.Paint(term.RoleHint, pairs[i+1]))
	}
	return "  " + strings.Join(parts, "   ")
}

// WaitBackOrDone reads keys from in in raw mode until ESC (back, true) or
// ENTER (done, false); Ctrl-C is ErrInterrupted. Every other key is ignored.
func WaitBackOrDone(in *os.File) (back bool, err error) {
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
	for {
		n, rerr := in.Read(buf)
		pending = append(pending, buf[:n]...)
		var keys []Key
		keys, pending = DecodeKeys(pending)
		acts, _ := answering(keys, gate.Admits(), oneKey)
		for _, k := range acts {
			switch k.Kind {
			case KeyInterrupt:
				_ = s.Restore()
				return false, ErrInterrupted
			case KeyEscape:
				_ = s.Restore()
				return true, nil
			case KeyEnter:
				_ = s.Restore()
				return false, nil
			}
		}
		if rerr != nil {
			if rerr == io.EOF {
				rerr = errors.New("the terminal closed before the question was answered")
			}
			return false, rerr
		}
	}
}
