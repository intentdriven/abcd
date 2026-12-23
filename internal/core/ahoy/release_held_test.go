package ahoy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/copies"
)

// iss-2612230109231012: the hold abcd update meets is kept for this account,
// guarded as the newest-release mark beside it is.

const heldBody = "release_tag=v0.19.1\ncatalogue_names=v0.19.0\nread_at=2026-12-23T09:30:00Z\n"

var heldRecord = copies.Held{Release: "v0.19.1", Names: "v0.19.0", ReadAt: time.Date(2026, 12, 23, 9, 30, 0, 0, time.UTC)}

// TestReleaseHeldRoundTrips: a hold is written mode 0600 in UTC and read back
// whole, a later one replaces it, removal leaves none, and removing none is no
// error.
func TestReleaseHeldRoundTrips(t *testing.T) {
	home, _ := setupUserScope(t)
	if err := RemoveReleaseHeld(); err != nil {
		t.Fatalf("removing no record: %v", err)
	}
	if _, ok := ReadReleaseHeld(); ok {
		t.Fatal("a fresh home reports a hold")
	}
	h := heldRecord
	h.ReadAt = h.ReadAt.In(time.FixedZone("east", 3600))
	if err := RecordReleaseHeld(h); err != nil {
		t.Fatal(err)
	}
	file := abcdhome.Path(home, "release-held")
	raw, err := os.ReadFile(file)
	if err != nil || string(raw) != heldBody {
		t.Fatalf("record = %q (%v), want %q", raw, err, heldBody)
	}
	if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the record must be mode 0600: %v (%v)", fi, err)
	}
	if got, ok := ReadReleaseHeld(); !ok || got != heldRecord {
		t.Errorf("read %+v (ok=%v), want %+v", got, ok, heldRecord)
	}
	// A catalogue that names no release leaves the name empty.
	next := copies.Held{Release: "v0.19.2", ReadAt: heldRecord.ReadAt}
	if err := RecordReleaseHeld(next); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadReleaseHeld(); !ok || got != next {
		t.Errorf("read %+v (ok=%v), want %+v", got, ok, next)
	}
	// A release that is no release tag records nothing.
	if err := RecordReleaseHeld(copies.Held{Release: "latest", ReadAt: heldRecord.ReadAt}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ReadReleaseHeld(); got != next {
		t.Errorf("a release that is no tag changed the record to %+v", got)
	}
	if err := RemoveReleaseHeld(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Errorf("the record is still there: %v", err)
	}
}

// TestReleaseHeldReadsOnlyItsOwnRecord: a record that is malformed, oversized,
// writable by others or behind a link reads as none.
func TestReleaseHeldReadsOnlyItsOwnRecord(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		mode os.FileMode
		link bool
	}{
		"no release":        {body: strings.Replace(heldBody, "release_tag=v0.19.1\n", "", 1), mode: 0o600},
		"a garbled release": {body: strings.Replace(heldBody, "=v0.19.1", "=newest", 1), mode: 0o600},
		"a garbled name":    {body: strings.Replace(heldBody, "=v0.19.0", "=v0.19.0 now", 1), mode: 0o600},
		"no time":           {body: strings.Replace(heldBody, "read_at=2026-12-23T09:30:00Z\n", "", 1), mode: 0o600},
		"a garbled time":    {body: strings.Replace(heldBody, "T09:30:00Z", "", 1), mode: 0o600},
		"empty":             {body: "", mode: 0o600},
		"oversized":         {body: heldBody + strings.Repeat("padding=x\n", maxPathEntryBytes/10+1), mode: 0o600},
		"group-writable":    {body: heldBody, mode: 0o620},
		"a symlink":         {body: heldBody, mode: 0o600, link: true},
	} {
		t.Run(name, func(t *testing.T) {
			home, _ := setupUserScope(t)
			file := abcdhome.Path(home, "release-held")
			if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
				t.Fatal(err)
			}
			at := file
			if tc.link {
				at = filepath.Join(home, "elsewhere")
				if err := os.Symlink(at, file); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(at, []byte(tc.body), tc.mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(at, tc.mode); err != nil {
				t.Fatal(err)
			}
			if got, ok := ReadReleaseHeld(); ok {
				t.Errorf("read %+v, want no record", got)
			}
		})
	}
}

// TestReleaseHeldStaysOutFromBehindALink: with ~/.abcd.noindex a symlink, a
// record behind it is not read, written or removed; the write says so.
func TestReleaseHeldStaysOutFromBehindALink(t *testing.T) {
	home, _ := setupUserScope(t)
	target := t.TempDir()
	if err := os.RemoveAll(abcdhome.Path(home)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, abcdhome.Path(home)); err != nil {
		t.Fatal(err)
	}
	behind := filepath.Join(target, "release-held")
	if err := os.WriteFile(behind, []byte(heldBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, ok := ReadReleaseHeld(); ok {
		t.Errorf("read %+v from behind the link", got)
	}
	if err := RecordReleaseHeld(copies.Held{Release: "v0.19.2", ReadAt: heldRecord.ReadAt}); err == nil {
		t.Error("a write behind the link was not refused")
	}
	if err := RemoveReleaseHeld(); err != nil {
		t.Errorf("removal behind the link: %v, want nothing to remove", err)
	}
	if raw, err := os.ReadFile(behind); err != nil || string(raw) != heldBody {
		t.Errorf("the file behind the link changed: %q (%v)", raw, err)
	}
}

// TestReleaseHeldRemovalReturnsARefusalThatLeavesTheRecord: run from a folder
// that holds home, the home scope is refused for that run alone, so a record
// there is one other runs still read and its removal returns the refusal. With
// no record there, or with no folder to hold one, there is nothing to say.
func TestReleaseHeldRemovalReturnsARefusalThatLeavesTheRecord(t *testing.T) {
	home, _ := setupUserScope(t)
	t.Chdir(filepath.Dir(home))
	if err := RemoveReleaseHeld(); err != nil {
		t.Errorf("with no record: %v", err)
	}
	file := abcdhome.Path(home, "release-held")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(heldBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RemoveReleaseHeld(); err == nil {
		t.Error("the record stays and nothing says so")
	}
	if raw, err := os.ReadFile(file); err != nil || string(raw) != heldBody {
		t.Errorf("the record changed: %q (%v)", raw, err)
	}
	// A file where the folder goes holds no record.
	if err := os.RemoveAll(filepath.Dir(file)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Dir(file), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{filepath.Dir(home), t.TempDir()} {
		t.Chdir(cwd)
		if err := RemoveReleaseHeld(); err != nil {
			t.Errorf("with a file for the folder, from %s: %v", cwd, err)
		}
	}
}

// TestReleaseHeldRemovalRefusedByAReadOnlyMount: a read-only mount refuses a
// removal before it looks the name up, so with no record there is nothing to
// say; with a record there the refusal is returned.
func TestReleaseHeldRemovalRefusedByAReadOnlyMount(t *testing.T) {
	home, _ := setupUserScope(t)
	file := abcdhome.Path(home, "release-held")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	orig := removeInRoot
	removeInRoot = func(_ *os.Root, name string) error {
		return &os.PathError{Op: "removeat", Path: name, Err: syscall.EROFS}
	}
	t.Cleanup(func() { removeInRoot = orig })
	if err := RemoveReleaseHeld(); err != nil {
		t.Errorf("with no record: %v", err)
	}
	if err := os.WriteFile(file, []byte(heldBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RemoveReleaseHeld(); !errors.Is(err, syscall.EROFS) {
		t.Errorf("with a record: %v, want the refusal", err)
	}
}
