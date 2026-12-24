package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
)

// recordedSparseCopy makes a sparse file of size bytes as the PATH entry and
// records it in path-entry under the digest of its content, so only the size
// decides whether abcd counts it as its own.
func recordedSparseCopy(t *testing.T, size int64) string {
	t.Helper()
	home, _ := setupUserScope(t)
	target := filepath.Join(home, ".local", "bin", "abcd")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(target)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	// Hashed as a stream: the file is never held in memory here.
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		t.Fatal(err)
	}
	if err := writePathEntry(target, hex.EncodeToString(h.Sum(nil)), ""); err != nil {
		t.Fatal(err)
	}
	return target
}

// A release program over 64 MiB is still abcd's own (iss-2612231913489362):
// the read that proves ownership takes every size a release is allowed, and
// refuses a file past it even when its recorded digest matches.
func TestOwnedCopyReadTakesAReleaseSizedProgram(t *testing.T) {
	t.Run("65 MiB is abcd's own", func(t *testing.T) {
		if !IsOwnedPathCopy(recordedSparseCopy(t, 65<<20)) {
			t.Error("a recorded 65 MiB program does not count as abcd's own")
		}
	})
	t.Run("past the release limit is refused", func(t *testing.T) {
		if IsOwnedPathCopy(recordedSparseCopy(t, core.MaxReleaseBinaryBytes+1)) {
			t.Error("a recorded file past the release limit counts as abcd's own")
		}
	})
}
