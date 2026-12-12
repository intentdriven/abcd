package needs

import "syscall"

// ctimeOf is a file's status-change time, which any change to its metadata moves.
func ctimeOf(st *syscall.Stat_t) int64 { return st.Ctimespec.Nano() }
