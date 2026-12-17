package ask

// PutLines shows lines under Above and waits: ESC is ErrBack and Ctrl-C
// ErrInterrupted, and every other key does nothing. The lines are the caller's,
// already painted and safe to write, each at most the window wide; a key line,
// ESC back, stands under them. It erases them once it ends.
func (t Terminal) PutLines(lines []string) error {
	out, err := t.run(&linesState{lines: lines})
	switch {
	case err != nil:
		return err
	case out == Interrupted:
		return ErrInterrupted
	}
	return ErrBack
}

// linesState is lines on screen, apart from the terminal.
type linesState struct{ lines []string }

func (s *linesState) takes() pace { return oneKey }

func (s *linesState) dropped(keys, acts []Key) {}

// Apply takes one key.
func (s *linesState) Apply(k Key) Outcome {
	switch k.Kind {
	case KeyInterrupt:
		return Interrupted
	case KeySuspend:
		return Suspended
	case KeyEscape:
		return Back
	}
	return Pending
}

func (s *linesState) leaves(Outcome, Frame) ([]string, bool) { return nil, false }

// draw is the lines, a blank line and the key line.
func (s *linesState) draw(f Frame, _, _ int) []string {
	return append(append(append([]string{}, s.lines...), ""), keyLines(f.Mode, max(f.Width-1, 1), "ESC", "back")...)
}
