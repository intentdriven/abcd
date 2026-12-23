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

// assertPinRefused runs launch pin of v0.4.1 in the checkout at root and holds
// it to a refusal (exit 2) that says each of want, with the catalog and the
// surface snapshot as they were and the release asked for nothing.
func assertPinRefused(t *testing.T, root string, origins *[]string, want ...string) {
	t.Helper()
	catalog := filepath.Join(root, ".claude-plugin/marketplace.json")
	before := readFileString(t, catalog)
	snapshot := readFileString(t, filepath.Join(root, SurfaceSnapshotPath))
	t.Chdir(root)
	out, err := runCLIErr(t, "launch", "pin", "--tag", "v0.4.1")
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal %q lacks %q", err, w)
		}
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

// TestLaunchPinRefusesATagOffHEADsFirstParentLine: the release's tag is on a
// commit of a side branch and the release serves exactly the archive that tree
// renders, so only the tag's place tells it was never this branch's own. The
// verb refuses (exit 2) before anything is fetched or written, the branch still
// apart or merged by a merge commit: its inner commit is then reached from HEAD
// and was never a tree of its own here. So does a checkout whose HEAD git cannot
// read, and a shallow one, which cannot tell.
func TestLaunchPinRefusesATagOffHEADsFirstParentLine(t *testing.T) {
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

	offLine := []string{"not on HEAD's first-parent line", "must not be pinned"}
	t.Run("a side branch", func(t *testing.T) {
		assertPinRefused(t, r.Root(), origins, offLine...)
	})
	t.Run("a merged branch's inner commit", func(t *testing.T) {
		r.Git("checkout", "-q", "side")
		r.Git("commit", "-q", "--allow-empty", "-m", "the branch's last commit")
		r.Git("checkout", "-q", "-")
		r.Git("merge", "-q", "--no-ff", "-m", "merge side", "side")
		r.Git("merge-base", "--is-ancestor", "refs/tags/v0.4.1", "HEAD") // the case is drawn
		assertPinRefused(t, r.Root(), origins, offLine...)
	})
	t.Run("a shallow checkout", func(t *testing.T) {
		shallow := filepath.Join(t.TempDir(), "shallow")
		r.Git("clone", "-q", "--depth", "1", "file://"+r.Root(), shallow)
		r.Git("-C", shallow, "fetch", "-q", "--depth", "1", "origin", "refs/tags/v0.4.1:refs/tags/v0.4.1")
		assertPinRefused(t, shallow, origins, "git fetch --unshallow")
	})
	t.Run("git cannot say", func(t *testing.T) {
		r.Git("checkout", "-q", "--orphan", "unborn")
		assertPinRefused(t, r.Root(), origins, "git could not say whether")
	})
}

// TestLaunchPinRefusesATagStoredUnderANestedName: git looks a missing
// refs/tags/v0.4.1 up again below refs/tags, so a tag whose own name is that
// ref would answer for the release's tag, here on the very commit the release
// was cut at.
func TestLaunchPinRefusesATagStoredUnderANestedName(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	r.Git("tag", "refs/tags/v0.4.1", "HEAD")
	r.Git("tag", "-d", "v0.4.1")
	r.Git("rev-parse", "--verify", "refs/tags/v0.4.1^{commit}") // the case is drawn
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	origins := serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(rendered) + "  " + archive + "\n"),
		archive:         rendered,
	})
	assertPinRefused(t, r.Root(), origins, "holds no tag v0.4.1")
}

// TestLaunchPinTakesTheTagsCommitFromTheListing: an annotated tag, and a tag of
// one, name a commit as a lightweight tag does and are pinned; a tag of a tree
// or a blob names none and is refused.
func TestLaunchPinTakesTheTagsCommitFromTheListing(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	origins := serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(rendered) + "  " + archive + "\n"),
		archive:         rendered,
	})
	r.Git("tag", "-a", "-m", "inner", "inner", "HEAD")
	for _, c := range []struct {
		name string
		tag  []string
		pins bool
	}{
		{"a tag of a tree", []string{"v0.4.1", "HEAD^{tree}"}, false},
		{"an annotated tag of a blob", []string{"-a", "-m", "blob", "v0.4.1", "HEAD:CHANGELOG.md"}, false},
		{"lightweight", []string{"v0.4.1", "HEAD"}, true},
		{"annotated", []string{"-a", "-m", "release", "v0.4.1", "HEAD"}, true},
		{"a tag of an annotated tag", []string{"-a", "-m", "outer", "v0.4.1", "inner"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r.Git(append([]string{"tag", "-f"}, c.tag...)...)
			*origins = nil
			if !c.pins {
				assertPinRefused(t, r.Root(), origins, "holds no tag v0.4.1")
				return
			}
			out, err := shipIn(t, r, "launch", "pin")
			if code := exitCodeOf(err); code != 0 || !strings.Contains(string(out), "now names v0.4.1") {
				t.Fatalf("exit = %d, want 0 and the entry moved\n%s\n%v", code, out, err)
			}
			r.Git("checkout", "-q", "--", ".")
		})
	}
}

// TestLaunchPinReadsTheListedTagWhereCaseIsIgnored: where the file system
// ignores case, a packed v0.4.1 beside a loose V0.4.1 is listed by its own
// name, while a lookup by that name opens the other tag's file. The listed one
// is the release, so it is the one pinned.
func TestLaunchPinReadsTheListedTagWhereCaseIsIgnored(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	r.Git("pack-refs", "--all")
	r.Git("checkout", "-q", "-b", "side")
	r.Git("commit", "-q", "--allow-empty", "-m", "never merged")
	r.Git("tag", "V0.4.1")
	r.Git("checkout", "-q", "-")
	if r.Git("rev-parse", "refs/tags/v0.4.1") != r.Git("rev-parse", "side") {
		t.Skip("this file system tells case apart, so no lookup of v0.4.1 can open V0.4.1's file")
	}
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(rendered) + "  " + archive + "\n"),
		archive:         rendered,
	})
	out, err := shipIn(t, r, "launch", "pin")
	if code := exitCodeOf(err); code != 0 || !strings.Contains(string(out), "now names v0.4.1") {
		t.Fatalf("exit = %d, want 0 and the entry moved\n%s\n%v", code, out, err)
	}
}

// TestLaunchPinPinsAReleaseBehindHEAD: the branch the release was cut from has
// moved on past the tag, by a merged branch among others, and the release is
// still pinned there and on a branch cut from it.
func TestLaunchPinPinsAReleaseBehindHEAD(t *testing.T) {
	r, _, rendered := cutAndTagRelease(t)
	r.Git("checkout", "-q", "-b", "work")
	r.Git("commit", "-q", "--allow-empty", "-m", "work after the release")
	r.Git("checkout", "-q", "-")
	r.Git("merge", "-q", "--no-ff", "-m", "merge work", "work")
	archive := launch.PluginArchiveName("abcd", "0.4.1")
	serveRelease(t, map[string][]byte{
		"checksums.txt": []byte(digestOf(rendered) + "  " + archive + "\n"),
		archive:         rendered,
	})
	pins := func(t *testing.T) {
		t.Helper()
		out, err := shipIn(t, r, "launch", "pin")
		if code := exitCodeOf(err); code != 0 || !strings.Contains(string(out), "now names v0.4.1") {
			t.Fatalf("exit = %d, want 0 and the entry moved\n%s\n%v", code, out, err)
		}
		r.Git("checkout", "-q", "--", ".")
	}
	t.Run("on the branch it was cut from", pins)
	t.Run("on a pin branch cut from it", func(t *testing.T) {
		r.Git("checkout", "-q", "-b", "pin")
		r.Git("commit", "-q", "--allow-empty", "-m", "the pin branch's own")
		pins(t)
	})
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
