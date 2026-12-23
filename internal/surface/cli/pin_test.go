package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/gittest"
)

// cutAndTagRelease ships v0.4.1 over a catalog pinned to v0.4.0, commits and
// tags the cut as auto-release would, and returns the bytes of the archive the
// tagged tree renders: what an honest release serves.
func cutAndTagRelease(t *testing.T) (*gittest.Repo, launch.ArchivePin, []byte) {
	t.Helper()
	r := shipArchiveRepo(t)
	prev := pinPreviousRelease(t, r)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload); exitCodeOf(err) != 0 {
		t.Fatalf("ship: %v\n%s", err, out)
	}
	r.Commit("the release cut")
	r.Git("tag", "v0.4.1")
	outDir := t.TempDir()
	if out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--tag", "v0.4.1", "--verify"); exitCodeOf(err) != 0 {
		t.Fatalf("launch archive: %v\n%s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(outDir, launch.PluginArchiveName("abcd", "0.4.1")))
	if err != nil {
		t.Fatal(err)
	}
	return r, prev, data
}

// serveRelease points launch pin's fetcher at assets held in memory, and
// records the origin it was built for.
func serveRelease(t *testing.T, assets map[string][]byte) *[]string {
	t.Helper()
	var origins []string
	orig := newReleaseAssetFetcher
	newReleaseAssetFetcher = func(origin string) (launch.ReleaseAssetFetcher, []string, error) {
		origins = append(origins, origin)
		return fakeReleaseAssets{assets: assets}, nil, nil
	}
	t.Cleanup(func() { newReleaseAssetFetcher = orig })
	return &origins
}

func digestOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// TestLaunchPinMovesTheEntryOnlyOncePublished is the wiring detector for
// `abcd launch pin` (iss-2612040956085416): before the release serves its
// archive the verb exits 1 and the catalog keeps the previous release's pin;
// once it serves the archive the tagged tree renders, the catalog names it and
// the surface snapshot moves with it.
func TestLaunchPinMovesTheEntryOnlyOncePublished(t *testing.T) {
	r, prev, rendered := cutAndTagRelease(t)
	catalog := filepath.Join(r.Root(), ".claude-plugin/marketplace.json")
	before := readFileString(t, catalog)

	assets := map[string][]byte{}
	origins := serveRelease(t, assets)

	out, err := shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("an unpublished release: exit = %d, want 1\n%s\n%v", code, out, err)
	}
	if got := readFileString(t, catalog); got != before {
		t.Error("the entry moved to an archive the release does not serve")
	}
	if len(*origins) == 0 || (*origins)[0] != fixtureRepository {
		t.Errorf("the fetcher must be pinned to the plugin's own repository, got %v", *origins)
	}

	archive := launch.PluginArchiveName("abcd", "0.4.1")
	assets["checksums.txt"] = []byte(digestOf(rendered) + "  " + archive + "\n")
	assets[archive] = rendered

	out, err = shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("a published release: exit = %d, want 0\n%s\n%v", code, out, err)
	}
	pin, ok, err := launch.ReadArchivePin(r.Root())
	want := fixtureRepository + "/releases/download/v0.4.1/" + archive
	if err != nil || !ok || pin.URL != want || pin.SHA256 != digestOf(rendered) {
		t.Errorf("pin = %+v (ok=%v err=%v), want %s %s", pin, ok, err, want, digestOf(rendered))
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

// TestLaunchPinRefusesATagHEADDoesNotReach: the release's tag is on a side
// branch and the release serves exactly the archive that tree renders, so only
// the tag's place tells it was never part of this history. The verb refuses
// (exit 2) before anything is fetched or written; so does a checkout whose HEAD
// git cannot read, and a shallow one, which cannot tell.
func TestLaunchPinRefusesATagHEADDoesNotReach(t *testing.T) {
	r, _, _ := cutAndTagRelease(t)
	r.Git("checkout", "-q", "-b", "side")
	r.Git("commit", "-q", "--allow-empty", "-m", "never merged")
	r.Git("tag", "-f", "v0.4.1")
	outDir := t.TempDir()
	if out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--tag", "v0.4.1", "--verify"); exitCodeOf(err) != 0 {
		t.Fatalf("launch archive: %v\n%s", err, out)
	}
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	served, err := os.ReadFile(filepath.Join(outDir, archive))
	if err != nil {
		t.Fatal(err)
	}
	r.Git("checkout", "-q", "-")
	origins := serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(served) + "  " + archive + "\n"),
		archive:         served,
	})

	refused := func(t *testing.T, root, want string) {
		t.Helper()
		catalog := filepath.Join(root, ".claude-plugin/marketplace.json")
		before := readFileString(t, catalog)
		snapshot := readFileString(t, filepath.Join(root, SurfaceSnapshotPath))
		t.Chdir(root)
		out, err := runCLIErr(t, "launch", "pin", "--tag", "v0.4.1")
		if code := exitCodeOf(err); code != 2 {
			t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q lacks %q", err, want)
		}
		if got := readFileString(t, catalog); got != before {
			t.Errorf("a refused move rewrote the catalog:\n%s", got)
		}
		if got := readFileString(t, filepath.Join(root, SurfaceSnapshotPath)); got != snapshot {
			t.Error("a refused move rewrote the surface snapshot")
		}
		if len(*origins) != 0 {
			t.Errorf("a refused move asked the release for its assets: %v", *origins)
		}
	}
	t.Run("a side branch", func(t *testing.T) {
		refused(t, r.Root(), "HEAD does not reach")
	})
	t.Run("a shallow checkout", func(t *testing.T) {
		shallow := filepath.Join(t.TempDir(), "shallow")
		r.Git("clone", "-q", "--depth", "1", "file://"+r.Root(), shallow)
		r.Git("-C", shallow, "fetch", "-q", "--depth", "1", "origin", "refs/tags/v0.4.1:refs/tags/v0.4.1")
		refused(t, shallow, "git fetch --unshallow")
	})
	t.Run("git cannot say", func(t *testing.T) {
		r.Git("checkout", "-q", "--orphan", "unborn")
		refused(t, r.Root(), "git could not say whether HEAD reaches")
	})
}

// TestLaunchPinPinsAReleaseBehindHEAD: the branch the release was cut from has
// moved on past the tag, and the release is still pinned.
func TestLaunchPinPinsAReleaseBehindHEAD(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	r.Git("commit", "-q", "--allow-empty", "-m", "work after the release")
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(rendered) + "  " + archive + "\n"),
		archive:         rendered,
	})
	out, err := shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("a release behind HEAD: exit = %d, want 0\n%s\n%v", code, out, err)
	}
}

// TestLaunchPinRefusesAServedArchiveTheTagDoesNotRender: the release serves an
// archive, and a checksums.txt that agrees with it, whose bytes are not what
// the tagged tree renders. The verb refuses (exit 2) and writes nothing.
func TestLaunchPinRefusesAServedArchiveTheTagDoesNotRender(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	catalog := filepath.Join(r.Root(), ".claude-plugin/marketplace.json")
	before := readFileString(t, catalog)
	snapshot := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath))

	other := append([]byte{}, rendered...)
	other = append(other, []byte("trailing bytes the tree never rendered")...)
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(other) + "  " + archive + "\n"),
		archive:         other,
	})

	out, err := shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("a served archive the tag does not render: exit = %d, want 2\n%s\n%v", code, out, err)
	}
	if got := readFileString(t, catalog); got != before {
		t.Errorf("the entry moved to bytes the tagged tree does not render:\n%s", got)
	}
	if got := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath)); got != snapshot {
		t.Error("a refused move rewrote the surface snapshot")
	}
}
