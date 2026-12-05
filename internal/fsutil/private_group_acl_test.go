//go:build unix

package fsutil

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

// TestPrivateGroupAdmissionRefusesAnAccessACL: a group write bit is admitted
// for a group its owner alone belongs to only when the path carries no access
// ACL. Where one is set, the group bits show the ACL's mask, not the owning
// group's own rights, so a named entry the mask lets write is hidden behind
// them; the path is refused as every group write bit is. It holds for the
// status-line check's form and for a home-scoped declaration's directory,
// and runs on every platform through the ACL seam.
func TestPrivateGroupAdmissionRefusesAnAccessACL(t *testing.T) {
	me := uint32(os.Getuid())
	restore := swapGroupMembersForTest(func(uint32) ([]uint32, bool) { return []uint32{me}, true })
	defer restore()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		acl  bool
		want error
	}{
		{"no access ACL", false, nil},
		{"an access ACL", true, ErrDeclarationWritable},
	} {
		t.Run(c.name, func(t *testing.T) {
			var probed []string
			restore := swapAccessACLForTest(func(p string) bool { probed = append(probed, p); return c.acl })
			defer restore()
			if got := CallersAloneOrPrivateGroup(dir, fi); !errors.Is(got, c.want) {
				t.Errorf("CallersAloneOrPrivateGroup(0775) = %v, want %v", got, c.want)
			}
			if got := CallersOrRootsAloneOrPrivateGroup(dir, fi); !errors.Is(got, c.want) {
				t.Errorf("CallersOrRootsAloneOrPrivateGroup(0775) = %v, want %v", got, c.want)
			}
			err := vetDeclarationDir(fi, dir, "~/d")
			if c.want == nil && err != nil {
				t.Errorf("vetDeclarationDir(0775) = %v, want nil", err)
			}
			if c.want != nil && !errors.Is(err, ErrHomeScopeExposed) {
				t.Errorf("vetDeclarationDir(0775) = %v, want %v", err, ErrHomeScopeExposed)
			}
			if len(probed) == 0 || probed[0] != dir {
				t.Errorf("the ACL was probed at %q, want %q", probed, dir)
			}
		})
	}
}

// TestAccessACLProbeNeedsALocalFilesystem: the private-group admission is
// made only on a filesystem listed in localACLFilesystems, where an absent
// system.posix_acl_access attribute (ENODATA), or a filesystem mounted
// without ACLs (ENOTSUP or EOPNOTSUPP), shows that no ACL applies. A network
// or FUSE filesystem, a type not listed, and a statfs that fails are refused
// whatever the attribute read answers, as are a read that succeeds or fails
// otherwise on a local one.
func TestAccessACLProbeNeedsALocalFilesystem(t *testing.T) {
	const (
		ext4  = 0xEF53
		tmpfs = 0x01021994
		nfs   = 0x6969
		fuse  = 0x65735546
		smb2  = 0xFE534D42
		v9p   = 0x01021997
	)
	me := uint32(os.Getuid())
	restore := swapGroupMembersForTest(func(uint32) ([]uint32, bool) { return []uint32{me}, true })
	defer restore()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		fsType  int64
		statErr error
		attrErr error
		admit   bool
	}{
		{"ext4 with no attribute", ext4, nil, syscall.ENODATA, true},
		{"ext4 mounted without ACLs (ENOTSUP)", ext4, nil, syscall.ENOTSUP, true},
		{"tmpfs mounted without ACLs (EOPNOTSUPP)", tmpfs, nil, syscall.EOPNOTSUPP, true},
		{"ext4 with the attribute", ext4, nil, nil, false},
		{"ext4 with an unreadable attribute", ext4, nil, syscall.EIO, false},
		{"ext4 with a refused read", ext4, nil, syscall.EACCES, false},
		{"nfs with no attribute", nfs, nil, syscall.ENODATA, false},
		{"fuse with no attribute", fuse, nil, syscall.ENODATA, false},
		{"smb with no ACL support", smb2, nil, syscall.ENOTSUP, false},
		{"9p with no attribute", v9p, nil, syscall.ENODATA, false},
		{"an unknown type", 0x12345678, nil, syscall.ENODATA, false},
		{"a failed statfs", ext4, syscall.EIO, syscall.ENODATA, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var read bool
			probe := func(p string) bool {
				return accessACLFromProbe(p,
					func(string) (int64, error) { return c.fsType, c.statErr },
					func(string) error { read = true; return c.attrErr })
			}
			if got := probe(dir); got == c.admit {
				t.Errorf("accessACLFromProbe = %v, want %v", got, !c.admit)
			}
			if _, local := localACLFilesystems[c.fsType]; read && (c.statErr != nil || !local) {
				t.Errorf("the attribute was read on a filesystem the admission is refused on")
			}
			restore := swapAccessACLForTest(probe)
			defer restore()
			got := CallersAloneOrPrivateGroup(dir, fi)
			if !c.admit && !errors.Is(got, ErrDeclarationWritable) {
				t.Errorf("CallersAloneOrPrivateGroup(0775) = %v, want %v", got, ErrDeclarationWritable)
			}
			if c.admit && got != nil {
				t.Errorf("CallersAloneOrPrivateGroup(0775) = %v, want it admitted", got)
			}
		})
	}
}
