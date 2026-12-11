//go:build !darwin && !linux

package term

import "os"

// DiscardInput drops nothing on a platform abcd does not build for; a
// question's own ENTER debounce still holds there (EnterGate).
func DiscardInput(*os.File) error { return nil }
