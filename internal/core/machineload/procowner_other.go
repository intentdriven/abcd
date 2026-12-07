//go:build !darwin && !linux

package machineload

import "io/fs"

// ownerUID reports no owner: abcd reads a process table on macOS and Linux
// only (read_other.go), and the Linux reader, which alone asks for one, takes
// an owner it is not told as a reason to fail the table.
func ownerUID(fs.FileInfo) (uint32, bool) { return 0, false }
