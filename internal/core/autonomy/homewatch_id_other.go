//go:build !unix

package autonomy

import "io/fs"

// dirID gives no identity where the platform has no device and inode number:
// a directory is then watched by its name alone.
func dirID(fs.FileInfo) (dev, ino uint64, ok bool) { return 0, 0, false }
