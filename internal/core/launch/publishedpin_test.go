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
// to the new release once its archive is served and matches a render of the
// release's tagged tree.

// TestVerifyReleasePinAcceptsOnlyThePreviousReleasesPin: the committed catalog
// between a ship and the move names the previous release's archive of this
// repository, and the release gate must pass it. An older release, a later
// one, an address that is not this repository's release download, or an
// earlier pin when no release came before, still refuses.
func TestVerifyReleasePinAcceptsOnlyThePreviousReleasesPin(t *testing.T) {
	root := archiveFixture(t)
	a := renderArchiveIn(t, root, "1.2.3")
	pinAt := func(version string) string {
		t.Helper()
		url, err := ArchiveReleaseURL(root, version)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeArchivePin(root, ArchivePin{URL: url, SHA256: strings.Repeat("a", 64)}); err != nil {
			t.Fatal(err)
		}
		return url
	}

	prev := pinAt("1.2.2")
	if err := VerifyReleasePin(root, a, "1.2.2"); err != nil {
		t.Errorf("the previous release's pin must pass the gate, got %v", err)
	}
	if err := VerifyReleasePin(root, a, ""); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("an earlier pin with no previous release must refuse, got %v", err)
	}

	pinAt("1.2.1")
	if err := VerifyReleasePin(root, a, "1.2.2"); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("a pin naming a release older than the previous one must refuse, got %v", err)
	}

	pinAt("1.2.4")
	if err := VerifyReleasePin(root, a, "1.2.2"); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("a pin naming a later release must refuse, got %v", err)
	}

	foreign := strings.Replace(prev, "example/abcd", "someone/else", 1)
	if err := writeArchivePin(root, ArchivePin{URL: foreign, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyReleasePin(root, a, "1.2.2"); !errors.Is(err, ErrArchivePinMismatch) {
		t.Errorf("a pin outside this repository's releases must refuse, got %v", err)
	}
}

// renderedArchive is the render a caller hands PinRenderedArchive: the
// archive the tagged tree produces, here the digest of body.
func renderedArchive(version, body string) PluginArchive {
	return PluginArchive{Name: PluginArchiveName("abcd", version), Version: version, SHA256: sha256Hex(body)}
}

// TestPinRenderedArchiveMovesTheEntryOnlyOnceServed is the move itself: the
// entry is written only when the bytes the release serves match its
// checksums.txt and the render of the tagged tree, and an unpublished release
// writes nothing.
func TestPinRenderedArchiveMovesTheEntryOnlyOnceServed(t *testing.T) {
	root := archiveFixture(t)
	prev, _ := ArchiveReleaseURL(root, "1.2.2")
	if err := writeArchivePin(root, ArchivePin{URL: prev, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(root, marketplaceFile)
	before, err := os.ReadFile(catalog)
	if err != nil {
		t.Fatal(err)
	}
	const body = "the published archive"
	rendered := renderedArchive("1.2.3", body)

	// Not published: nothing served, nothing written.
	_, err = PinRenderedArchive(root, rendered, &fakeAssets{assets: map[string][]byte{}})
	if !errors.Is(err, ErrArchiveNotPublished) {
		t.Fatalf("an unpublished release must refuse with ErrArchiveNotPublished, got %v", err)
	}
	if after, _ := os.ReadFile(catalog); string(after) != string(before) {
		t.Error("a refused move rewrote the catalog")
	}

	// Served bytes that fail the release's own checksums: refused, nothing written.
	bad := &fakeAssets{assets: map[string][]byte{
		"checksums.txt":          []byte(strings.Repeat("0", 64) + "  abcd-plugin-v1.2.3.zip\n"),
		"abcd-plugin-v1.2.3.zip": []byte(body),
	}}
	if _, err := PinRenderedArchive(root, rendered, bad); err == nil {
		t.Fatal("an archive that fails checksums.txt must refuse")
	}
	if after, _ := os.ReadFile(catalog); string(after) != string(before) {
		t.Error("a refused move rewrote the catalog")
	}

	// Published: the entry names the render's digest.
	good := &fakeAssets{assets: map[string][]byte{
		"checksums.txt":          []byte(sha256Hex(body) + "  abcd-plugin-v1.2.3.zip\n"),
		"abcd-plugin-v1.2.3.zip": []byte(body),
	}}
	res, err := PinRenderedArchive(root, rendered, good)
	if err != nil {
		t.Fatalf("PinRenderedArchive: %v", err)
	}
	want, _ := ArchiveReleaseURL(root, "1.2.3")
	pin, ok, err := ReadArchivePin(root)
	if err != nil || !ok || pin.URL != want || pin.SHA256 != sha256Hex(body) {
		t.Errorf("pin = %+v (ok=%v err=%v), want %s at %s", pin, ok, err, sha256Hex(body), want)
	}
	if !res.Changed || res.Previous.URL != prev {
		t.Errorf("result = %+v, want a change from %s", res, prev)
	}

	// Again: already pinned, nothing changes.
	res, err = PinRenderedArchive(root, rendered, good)
	if err != nil || res.Changed {
		t.Errorf("a repeat move must be a no-op, got %+v, %v", res, err)
	}

	// Backwards: an older release never replaces a newer pin.
	if _, err := PinRenderedArchive(root, renderedArchive("1.2.2", body), good); err == nil || errors.Is(err, ErrArchiveNotPublished) {
		t.Errorf("moving the entry back to an older release must refuse, got %v", err)
	}
}

// TestPinRenderedArchiveRefusesServedBytesTheTreeDoesNotRender: a release
// whose archive and checksums.txt were both replaced agree with each other but
// not with a render of the tagged tree. The move refuses and writes nothing:
// the catalog's digest is bound to the reviewed source, never to the release
// page alone.
func TestPinRenderedArchiveRefusesServedBytesTheTreeDoesNotRender(t *testing.T) {
	root := archiveFixture(t)
	prev, _ := ArchiveReleaseURL(root, "1.2.2")
	if err := writeArchivePin(root, ArchivePin{URL: prev, SHA256: strings.Repeat("a", 64)}); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(root, marketplaceFile)
	before, err := os.ReadFile(catalog)
	if err != nil {
		t.Fatal(err)
	}
	const other = "bytes the tagged tree does not render"
	served := &fakeAssets{assets: map[string][]byte{
		"checksums.txt":          []byte(sha256Hex(other) + "  abcd-plugin-v1.2.3.zip\n"),
		"abcd-plugin-v1.2.3.zip": []byte(other),
	}}
	_, err = PinRenderedArchive(root, renderedArchive("1.2.3", "the rendered archive"), served)
	if err == nil {
		t.Fatal("served bytes that differ from the render must refuse")
	}
	if errors.Is(err, ErrArchiveNotPublished) {
		t.Errorf("the refusal is a mismatch, not an unpublished release: %v", err)
	}
	if after, _ := os.ReadFile(catalog); string(after) != string(before) {
		t.Errorf("a refused move rewrote the catalog:\n%s", after)
	}
}
