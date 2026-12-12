package term

import "errors"

// ErrInterrupted is Ctrl-C during a hidden read: the terminal is restored, a
// newline written, and nothing is returned. A front door exits 130 on it, as
// a shell reports an interrupted command.
var ErrInterrupted = errors.New("interrupted")

// maxHiddenRunes is the longest hidden line read: a key that reaches it may
// have been cut there, so it is refused rather than returned short.
const maxHiddenRunes = 4096
