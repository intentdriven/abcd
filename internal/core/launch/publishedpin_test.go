package launch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The marketplace entry moves only after the archive is published
// (iss-2612040956085416): the ship leaves the catalog pinned to the previous
// release, the release gate accepts that pin, and `launch pin` moves the entry
// to the new release once its archive is served.

// TestVerifyArchivePinAcceptsThePreviousReleasesPin: the committed catalog
// between a ship and the move names an earlier release's archive of this
// repository, and the release gate must pass it. A pin for a later release, or
// an address that is not this repository's release download, still refuses.
func TestVerifyArchivePinAcceptsThePreviousReleasesPin(t *testing.T) {
	root := archiveFixture(t)
	a := renderArchiveIn(t, root, "1.2.3")
	prev, err := ArchiveReleaseURL(root, "1.2.2")
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteArchivePin(root, ArchivePin{URL: prev, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyArchivePin(root, a); err != nil {
		t.Errorf("the previous release's pin must pass the gate, got %v", err)
	}

	later, _ := ArchiveReleaseURL(root, "1.2.4")
	if err := WriteArchivePin(root, ArchivePin{URL: later, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyArchivePin(root, a); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("a pin naming a later release must refuse, got %v", err)
	}

	foreign := strings.Replace(prev, "example/abcd", "someone/else", 1)
	if err := WriteArchivePin(root, ArchivePin{URL: foreign, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyArchivePin(root, a); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("a pin outside this repository's releases must refuse, got %v", err)
	}
}

// TestPinPublishedArchiveMovesTheEntryOnlyOnceServed is the move itself: the
// entry is written from the bytes the release serves, verified against its
// checksums.txt, and an unpublished release writes nothing.
func TestPinPublishedArchiveMovesTheEntryOnlyOnceServed(t *testing.T) {
	root := archiveFixture(t)
	prev, _ := ArchiveReleaseURL(root, "1.2.2")
	if err := WriteArchivePin(root, ArchivePin{URL: prev, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(root, marketplaceFile)
	before, err := os.ReadFile(catalog)
	if err != nil {
		t.Fatal(err)
	}

	// Not published: nothing served, nothing written.
	_, err = PinPublishedArchive(root, "1.2.3", &fakeAssets{assets: map[string][]byte{}})
	if !errors.Is(err, ErrArchiveNotPublished) {
		t.Fatalf("an unpublished release must refuse with ErrArchiveNotPublished, got %v", err)
	}
	if after, _ := os.ReadFile(catalog); string(after) != string(before) {
		t.Error("a refused move rewrote the catalog")
	}

	// Served bytes that fail the release's own checksums: refused, nothing written.
	zipBytes := []byte("the published archive")
	bad := &fakeAssets{assets: map[string][]byte{
		"checksums.txt":          []byte(strings.Repeat("0", 64) + "  abcd-plugin-v1.2.3.zip\n"),
		"abcd-plugin-v1.2.3.zip": zipBytes,
	}}
	if _, err := PinPublishedArchive(root, "1.2.3", bad); err == nil {
		t.Fatal("an archive that fails checksums.txt must refuse")
	}
	if after, _ := os.ReadFile(catalog); string(after) != string(before) {
		t.Error("a refused move rewrote the catalog")
	}

	// Published: the entry names the served bytes.
	good := &fakeAssets{assets: map[string][]byte{
		"checksums.txt":          []byte(sha256Hex(string(zipBytes)) + "  abcd-plugin-v1.2.3.zip\n"),
		"abcd-plugin-v1.2.3.zip": zipBytes,
	}}
	res, err := PinPublishedArchive(root, "1.2.3", good)
	if err != nil {
		t.Fatalf("PinPublishedArchive: %v", err)
	}
	want, _ := ArchiveReleaseURL(root, "1.2.3")
	pin, ok, err := ReadArchivePin(root)
	if err != nil || !ok || pin.URL != want || pin.SHA256 != sha256Hex(string(zipBytes)) {
		t.Errorf("pin = %+v (ok=%v err=%v), want %s at %s", pin, ok, err, sha256Hex(string(zipBytes)), want)
	}
	if !res.Changed || res.Previous.URL != prev {
		t.Errorf("result = %+v, want a change from %s", res, prev)
	}

	// Again: already pinned, nothing changes.
	res, err = PinPublishedArchive(root, "1.2.3", good)
	if err != nil || res.Changed {
		t.Errorf("a repeat move must be a no-op, got %+v, %v", res, err)
	}

	// Backwards: an older release never replaces a newer pin.
	if _, err := PinPublishedArchive(root, "1.2.2", good); err == nil || errors.Is(err, ErrArchiveNotPublished) {
		t.Errorf("moving the entry back to an older release must refuse, got %v", err)
	}
}
