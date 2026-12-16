package ask

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
)

// MultiOption is one row of a list: the value returned, its label, and a grey
// note beside it.
type MultiOption struct {
	Value string
	Label string
	Note  string
	// Blocked is a row that cannot be chosen: it is drawn grey whole, its note
	// the reason, and the cursor passes it.
	Blocked bool
}

// MultiSelect asks title over opts on out, under the lines above (already
// painted and safe), ticks first holding the values ticked to start, and reads
// keys from in in raw mode: ↑↓ move, SPACE selects or unselects, ENTER is
// done, and ESC goes back: ErrBack, with the ticks on screen returned so the
// step asked again keeps them. It returns the values ticked, in the options'
// order, none ticked meaning nothing yet. Ctrl-C is ErrInterrupted.
// The question is erased when it is answered, so what follows draws where it
// stood. The terminal is restored, its cursor shown, on every return.
func MultiSelect(in *os.File, out io.Writer, above []string, title string, opts []MultiOption, ticked []string, mode term.ColorMode, ascii bool) ([]string, error) {
	t := Terminal{In: in, Out: out, Getenv: os.Getenv, Mode: mode, ASCII: ascii, Above: above}
	got, _, err := t.PutList(List{Title: title, Opts: opts, Chosen: ticked})
	return got, err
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
