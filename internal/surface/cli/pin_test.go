package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch"
)

// TestLaunchPinMovesTheEntryOnlyOncePublished is the wiring detector for
// `abcd launch pin` (iss-2612040956085416): before the release serves its
// archive the verb exits 1 and the catalog keeps the previous release's pin;
// once it does, the catalog names the served archive and the surface snapshot
// moves with it.
func TestLaunchPinMovesTheEntryOnlyOncePublished(t *testing.T) {
	r := shipArchiveRepo(t)
	prev := pinPreviousRelease(t, r)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload); exitCodeOf(err) != 0 {
		t.Fatalf("ship: %v\n%s", err, out)
	}
	r.Commit("the release cut")
	catalog := filepath.Join(r.Root(), ".claude-plugin/marketplace.json")
	before := readFileString(t, catalog)

	assets := map[string][]byte{}
	var origins []string
	orig := newReleaseAssetFetcher
	newReleaseAssetFetcher = func(origin string) (launch.ReleaseAssetFetcher, []string, error) {
		origins = append(origins, origin)
		return fakeReleaseAssets{assets: assets}, nil, nil
	}
	t.Cleanup(func() { newReleaseAssetFetcher = orig })

	out, err := shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("an unpublished release: exit = %d, want 1\n%s\n%v", code, out, err)
	}
	if got := readFileString(t, catalog); got != before {
		t.Error("the entry moved to an archive the release does not serve")
	}
	if len(origins) == 0 || origins[0] != fixtureRepository {
		t.Errorf("the fetcher must be pinned to the plugin's own repository, got %v", origins)
	}

	zipBytes := []byte("the published v0.4.1 archive")
	sum := sha256.Sum256(zipBytes)
	digest := hex.EncodeToString(sum[:])
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	assets["checksums.txt"] = []byte(digest + "  " + archive + "\n")
	assets[archive] = zipBytes

	out, err = shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("a published release: exit = %d, want 0\n%s\n%v", code, out, err)
	}
	pin, ok, err := launch.ReadArchivePin(r.Root())
	want := fixtureRepository + "/releases/download/v0.4.1/" + archive
	if err != nil || !ok || pin.URL != want || pin.SHA256 != digest {
		t.Errorf("pin = %+v (ok=%v err=%v), want %s %s", pin, ok, err, want, digest)
	}
	if !strings.Contains(string(out), prev.URL) {
		t.Errorf("the move must name the entry it replaced:\n%s", out)
	}
	live, err := GenerateSurface(r.Root())
	if err != nil {
		t.Fatal(err)
	}
	if committed := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath)); committed != string(live) {
		t.Error("the entry moved but the surface snapshot was left stale")
	}

	out, err = shipIn(t, r, "launch", "pin", "--tag", "v0.4.1")
	if code := exitCodeOf(err); code != 0 || !strings.Contains(string(out), "nothing changed") {
		t.Errorf("a repeat move: exit = %d, want 0 and nothing changed\n%s", code, out)
	}
}
