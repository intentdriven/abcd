package fence

import "syscall"

// clearMarks takes off the marks a file's owner may set, the one that forbids
// any change among them. path is no link.
func clearMarks(path string) { _ = syscall.Chflags(path, 0) }
