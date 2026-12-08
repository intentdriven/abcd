package fsutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestAccessACLProbeReadsTheACL: on a local filesystem the probe reports an
// access ACL set with setfacl and none on a path that carries none. It skips
// where setfacl is missing, the test's folder lies on a filesystem the
// admission is not made on, or the filesystem keeps no ACL.
func TestAccessACLProbeReadsTheACL(t *testing.T) {
	setfacl, err := exec.LookPath("setfacl")
	if err != nil {
		t.Skip("setfacl unavailable")
	}
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o775); err != nil {
		t.Fatal(err)
	}
	if fsType, err := statfsType(dir); err != nil {
		t.Fatal(err)
	} else if _, local := localACLFilesystems[fsType]; !local {
		t.Skipf("the test's folder lies on filesystem type %#x, where the admission is not made", fsType)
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
