package fence

import "golang.org/x/sys/unix"

// noLinkAnywhere is AT_SYMLINK_NOFOLLOW_ANY of <sys/fcntl.h>, which x/sys does
// not name: no link in the path is followed, and a system that does not know the
// flag refuses the call.
const noLinkAnywhere = 0x800

// giveBack gives the owner of the folder name, in the folder dir holds open,
// every right over it again. A folder with no permission opens to nobody, so
// this acts on the name. The trailing slash takes nothing but a folder, so a
// file put in its place, which may be a second name of one outside, is refused.
func giveBack(dir int, name string) error {
	return unix.Fchmodat(dir, name+"/", 0o700, noLinkAnywhere)
}

// unmark takes off the marks a file's owner may set, the one that forbids any
// change among them, from the open file or folder.
func unmark(fd int) { _ = unix.Fchflags(fd, 0) }

// unmarkFile takes the marks off the file name in the folder dir holds open. A
// file with a second name keeps its mark, which is that other name's too.
func unmarkFile(dir int, name string) {
	fd, err := unix.Openat(dir, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFREG && st.Nlink == 1 {
		unmark(fd)
	}
}
