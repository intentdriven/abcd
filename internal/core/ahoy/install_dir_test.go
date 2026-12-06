//go:build unix

package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// withUmask sets the process umask until the test ends.
func withUmask(t *testing.T, mask int) {
	t.Helper()
	old := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(old) })
}

// assertPerm fails the test unless each dir has mode want.
func assertPerm(t *testing.T, want os.FileMode, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		fi, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != want {
			t.Errorf("%s is %04o, want %04o", d, uint32(got), uint32(want))
		}
	}
}

// TestInstallDirsAreWritableByTheirOwnerAloneWhateverTheUmask: the folders
// ahoy makes for the PATH entry, the dev shim's and the downloaded release's,
// are 0755 under a user-private-group umask of 002, since they are made at
// 0755 and a umask only clears bits, so the hooks never refuse what they hold
// for a group write bit; a stricter umask's narrower mode is kept.
func TestInstallDirsAreWritableByTheirOwnerAloneWhateverTheUmask(t *testing.T) {
	t.Run("the dev shim's folders under umask 002", func(t *testing.T) {
		_, pluginRoot := setupHermetic(t)
		base := t.TempDir()
		target := filepath.Join(base, "a", "bin", "abcd")
		withUmask(t, 0o002)
		a := &applyCtx{cwd: t.TempDir(), det: DetectionResult{pluginRoot: pluginRoot}}
		a.installDevShim(target, binTargetAbsent)
		if _, err := os.Stat(target); err != nil {
			t.Fatalf("no dev shim was written: %v; notes %q", err, a.notes)
		}
		assertPerm(t, 0o755, filepath.Join(base, "a"), filepath.Join(base, "a", "bin"))
	})
	t.Run("the dev shim's folders under umask 077", func(t *testing.T) {
		_, pluginRoot := setupHermetic(t)
		base := t.TempDir()
		target := filepath.Join(base, "a", "bin", "abcd")
		withUmask(t, 0o077)
		a := &applyCtx{cwd: t.TempDir(), det: DetectionResult{pluginRoot: pluginRoot}}
		a.installDevShim(target, binTargetAbsent)
		assertPerm(t, 0o700, filepath.Join(base, "a"), filepath.Join(base, "a", "bin"))
	})
	t.Run("the downloaded release's folders under umask 002", func(t *testing.T) {
		release := []byte("#!/bin/sh\necho abcd v9.9.9\n")
		sum := sha256.Sum256(release)
		defer swapDownloadTag(func(string) string { return "v9.9.9" })()
		setupUserScope(t, gitOnlyDir(t))
		base := t.TempDir()
		t.Setenv("ABCD_BIN_TARGET", filepath.Join(base, "made", "bin", binName))
		t.Setenv("ABCD_PLUGIN_ROOT", "")
		harnessFixture(t, harnessSettingsWith(""))
		opts := planOpts()
		opts.DownloadAbcd = func(string) (DownloadedRelease, error) {
			return DownloadedRelease{Bytes: release, SHA256: hex.EncodeToString(sum[:])}, nil
		}
		p := &planPrompter{choice: PlanProceed, confirm: isDownloadQuestion}
		repo := gitRepo(t)
		withUmask(t, 0o002)
		res, err := Install(repo, opts, p)
		if err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(base, "made", "bin")
		if _, err := os.Stat(filepath.Join(bin, binName)); err != nil {
			t.Fatalf("the download wrote no binary at %s: %v; notes %q", bin, err, res.Notes)
		}
		assertPerm(t, 0o755, filepath.Join(base, "made"), bin)
	})
}
