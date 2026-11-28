//go:build !linux

package loop

import "syscall"

// cpuWho is whose CPU time timeRead reads: where getrusage has no per-thread
// count, the whole process's, which still leaves out the time it waits while
// other processes run.
const cpuWho = syscall.RUSAGE_SELF
