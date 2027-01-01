package update

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"testing"
)

// The staged program takes the replaced one's read and execute bits, whatever
// the umask of the person updating (iss-2612311759573260).
func TestApplyKeepsTheReplacedProgramsMode(t *testing.T) {
	for _, tc := range []struct {
		name      string
		old, want fs.FileMode
		umask     int
	}{
		{"open to everybody", 0o755, 0o755, 0o077},
		{"private", 0o700, 0o700, 0o077},
		{"private under an open umask", 0o700, 0o700, 0o022},
		{"group and world writable", 0o777, 0o755, 0o077},
		{"set-id bits", 0o755 | fs.ModeSetuid | fs.ModeSetgid, 0o755, 0o077},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := newTestOrigin(t)
			oldBin := []byte("old-binary-bytes")
			o.addRelease("v0.6.1", testAssetName, oldBin)
			o.addRelease("v0.6.2", testAssetName, []byte("new-binary-bytes"))
			target := writeTarget(t, oldBin)
			if err := os.Chmod(target, tc.old); err != nil {
				t.Fatal(err)
			}
			setUmask(t, tc.umask)

			rep, err := testUpdater(t, o).Apply(target, "v0.6.2", nil)
			if err != nil || rep.Action != ActionSwapped {
				t.Fatalf("Apply = %q, %+v, %v", rep.Action, rep.Refusal, err)
			}
			requireMode(t, target, tc.want)
		})
	}
}

func TestStageVerifiedWithNoProgramThereIsOpenToEverybody(t *testing.T) {
	target := t.TempDir() + "/abcd"
	setUmask(t, 0o077)
	staged, err := stageVerified(target, []byte("bytes"))
	if err != nil {
		t.Fatal(err)
	}
	requireMode(t, staged, 0o755)
}

func TestApplyThatCannotSetTheModeLeavesNoNewFile(t *testing.T) {
	o := newTestOrigin(t)
	oldBin := []byte("old-binary-bytes")
	o.addRelease("v0.6.1", testAssetName, oldBin)
	o.addRelease("v0.6.2", testAssetName, []byte("new-binary-bytes"))
	target := writeTarget(t, oldBin)

	orig := stagingChmod
	stagingChmod = func(*os.File, fs.FileMode) error { return errors.New("injected mode failure") }
	t.Cleanup(func() { stagingChmod = orig })

	rep, err := testUpdater(t, o).Apply(target, "v0.6.2", nil)
	if err == nil || rep.Action == ActionSwapped {
		t.Fatalf("a mode that cannot be set must fail the update: err=%v action=%q", err, rep.Action)
	}
	assertNoStagingFile(t, target, oldBin)
}

func setUmask(t *testing.T, mask int) {
	t.Helper()
	prev := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(prev) })
}

func requireMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid); got != want {
		t.Errorf("mode of %s = %v, want %v", path, got, want)
	}
}
