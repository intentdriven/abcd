//go:build unix

package fsutil

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// TestAccessACLPresentReadsTheProbesError: the attribute read's error decides
// whether a path carries an access ACL. No such attribute, or a filesystem
// that keeps none, reads as none, so its group bits are the group's own;
// success, or any other error, reads as one, so the admission is refused.
func TestAccessACLPresentReadsTheProbesError(t *testing.T) {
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
		err  error
		want bool
	}{
		{"no such attribute", syscall.ENODATA, false},
		{"a filesystem that keeps no ACL (ENOTSUP)", syscall.ENOTSUP, false},
		{"a filesystem that keeps no ACL (EOPNOTSUPP)", syscall.EOPNOTSUPP, false},
		{"an attribute present", nil, true},
		{"an unreadable attribute", syscall.EIO, true},
		{"a refused read", syscall.EACCES, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := accessACLPresent(c.err); got != c.want {
				t.Errorf("accessACLPresent(%v) = %v, want %v", c.err, got, c.want)
			}
			restore := swapAccessACLForTest(func(string) bool { return accessACLPresent(c.err) })
			defer restore()
			got := CallersAloneOrPrivateGroup(dir, fi)
			if c.want && !errors.Is(got, ErrDeclarationWritable) {
				t.Errorf("with the probe answering %v, CallersAloneOrPrivateGroup(0775) = %v, want %v", c.err, got, ErrDeclarationWritable)
			}
			if !c.want && got != nil {
				t.Errorf("with the probe answering %v, CallersAloneOrPrivateGroup(0775) = %v, want it admitted", c.err, got)
			}
		})
	}
}

// TestAccessACLProbeReadsTheACL: on Linux the probe reports an access ACL set
// with setfacl and none on a path that carries none. It skips where setfacl
// is missing or the filesystem keeps no ACL.
func TestAccessACLProbeReadsTheACL(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("POSIX access ACLs are read on Linux only")
	}
	setfacl, err := exec.LookPath("setfacl")
	if err != nil {
		t.Skip("setfacl unavailable")
	}
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	if hasAccessACL(dir) {
		t.Fatalf("a directory with no ACL read as carrying one")
	}
	if out, err := exec.Command(setfacl, "-m", "u:65534:rwx", dir).CombinedOutput(); err != nil {
		t.Skipf("the filesystem keeps no ACL here: %v %s", err, out)
	}
	if !hasAccessACL(dir) {
		t.Fatalf("a directory with a named ACL entry read as carrying none")
	}
}
