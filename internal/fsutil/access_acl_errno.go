//go:build unix

package fsutil

import (
	"errors"
	"syscall"
)

// localACLFilesystems are the statfs f_type magic numbers of the local
// filesystems whose access ACL, where one is kept, is the system.posix_acl_access
// attribute the kernel reports: the only filesystems on which an absent
// attribute shows that no ACL applies. A network or FUSE filesystem (nfs,
// fuse, smb or cifs, 9p) and any type not listed here may apply an ACL its
// client does not report, so on them the private-group admission is refused.
var localACLFilesystems = map[int64]string{
	0xEF53:     "ext2/ext3/ext4",
	0x58465342: "xfs",
	0x9123683E: "btrfs",
	0x01021994: "tmpfs",
	0xF2F52010: "f2fs",
	0x2FC12FC1: "zfs",
	0xCA451A4E: "bcachefs",
	0x3153464A: "jfs",
	0x52654973: "reiserfs",
}

// accessACLFromProbe reports whether path may carry an access ACL, so that
// its group bits may show an ACL's mask rather than the group's own rights.
// It is false only when fsType names a filesystem in localACLFilesystems and
// readAttr answers ENODATA (no such attribute), ENOTSUP or EOPNOTSUPP (the
// filesystem, mounted without ACLs, keeps none). A failed fsType, a type not
// listed, a read that succeeds and any other error are true, so a check that
// admits on false fails closed.
func accessACLFromProbe(path string, fsType func(string) (int64, error), readAttr func(string) error) bool {
	t, err := fsType(path)
	if err != nil {
		return true
	}
	if _, local := localACLFilesystems[t]; !local {
		return true
	}
	err = readAttr(path)
	return !errors.Is(err, syscall.ENODATA) && !errors.Is(err, syscall.ENOTSUP) && !errors.Is(err, syscall.EOPNOTSUPP)
}
