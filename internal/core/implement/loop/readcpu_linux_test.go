//go:build linux

package loop

import "syscall"

// cpuWho is whose CPU time timeRead reads: on Linux the reading thread's
// alone, so another goroutine's work, the collector's among it, is not
// charged to the read.
const cpuWho = syscall.RUSAGE_THREAD
