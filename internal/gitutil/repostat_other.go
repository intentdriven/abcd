//go:build !darwin && !linux

package gitutil

import "os"

// statOf answers nothing off darwin and linux, abcd's targets, so no answer
// that depends on a file's status is kept there.
func statOf(os.FileInfo) (fileStat, bool) { return fileStat{}, false }

// searchable answers false off darwin and linux, so no key is taken there.
func searchable(string) bool { return false }
