//go:build darwin

package procgroup

import (
	"syscall"
)

// awaitExit is a kqueue's NOTE_EXIT on the pid, which fires at the exit and
// leaves the zombie to its Wait; waitid and wait4's WNOWAIT do not hold on this
// system (a stop answers waitid, and wait4 reaps).
func awaitExit(pid int) error {
	kq, err := syscall.Kqueue()
	if err != nil {
		return err
	}
	defer syscall.Close(kq)
	ev := syscall.Kevent_t{Ident: uint64(pid), Filter: syscall.EVFILT_PROC, Flags: syscall.EV_ADD | syscall.EV_ONESHOT, Fflags: syscall.NOTE_EXIT}
	out := make([]syscall.Kevent_t, 1)
	for {
		n, err := syscall.Kevent(kq, []syscall.Kevent_t{ev}, out, nil)
		switch {
		case err == syscall.EINTR:
		case err == syscall.ESRCH:
			return nil // already exited: the registration finds a zombie nothing watches
		case err != nil:
			return err
		case n > 0 && out[0].Flags&syscall.EV_ERROR != 0:
			// A registration that failed comes back as an event.
			switch e := syscall.Errno(out[0].Data); e {
			case 0: // registered; wait on
			case syscall.ESRCH:
				return nil
			default:
				return e
			}
		case n > 0:
			return nil
		}
	}
}
