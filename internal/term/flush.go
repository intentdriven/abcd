package term

import "os"

// DiscardInput drops every byte f's terminal holds unread, as FlushInput
// does: keys typed ahead, during a wait or left from the last answer, never
// answer the question about to be drawn. Where FlushInput refuses, this one
// leaves alone: no file, a descriptor that is not a terminal, and a platform
// abcd does not build for (where IsTerminal answers false) all return nil,
// and a question's own ENTER debounce still holds there (EnterGate).
func DiscardInput(f *os.File) error {
	if f == nil || !IsTerminal(f) {
		return nil
	}
	return withFd(f, flushInput)
}
