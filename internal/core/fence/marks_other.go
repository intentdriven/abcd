//go:build !darwin

package fence

// clearMarks does nothing: here only root marks a file as one nobody may
// change.
func clearMarks(string) {}
