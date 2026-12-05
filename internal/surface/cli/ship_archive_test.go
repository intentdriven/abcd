package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The pinned plugin archive (the 2026-09-23 ruling E1, adr-2609231048308186):
// the ship renders the release's plugin zip from its own tree and commits its
// address and digest into the catalog; the release workflow renders the zip
// again from the tagged commit through `abcd launch archive` and refuses to
// publish unless the digest matches the committed pin.

const fixtureRepository = "https://github.com/example/abcd"

// shipArchiveRepo is a repository whose ship publishes a pinned archive:
// shipRenderableRepo, whose plugin manifest names the repository the release
// download address derives from, plus the version-location contract's positive
// declaration that its release publishes the archive.
func shipArchiveRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := shipRenderableRepo(t)
	r.Write(".abcd/config/version-location.json",
		`{"manifest_path": ".claude-plugin/plugin.json", "json_pointer": "/version", "publishes_plugin_archive": true}`+"\n")
	r.Commit("declare the published plugin archive")
	return r
}

// refreshSurface regenerates the committed surface snapshot after a fixture
// edits a manifest, so the ship's guardrail compares like with like.
func refreshSurface(t *testing.T, r *gittest.Repo) {
	t.Helper()
	data, err := GenerateSurface(r.Root())
	if err != nil {
		t.Fatalf("GenerateSurface: %v", err)
	}
	r.Write(SurfaceSnapshotPath, string(data))
	r.Commit("refresh the surface snapshot")
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// pinPreviousRelease pins the catalog to the previous release's archive, the
// state a repository is in between two releases, and commits it. The pin is
// part of the previous release's tree, as it is in a repository whose earlier
// releases already published archives, so the v0.4.0 tag moves onto it; the
// intent the cut ships is taken out across the move and put back after it, so
// it still entered the ledger since the tag.
func pinPreviousRelease(t *testing.T, r *gittest.Repo) launch.ArchivePin {
	t.Helper()
	return pinReleaseBeforeTheCut(t, r, "0.4.0")
}

// pinReleaseBeforeTheCut is pinPreviousRelease with the pinned release named:
// a version other than 0.4.0 leaves the catalog on a release the CHANGELOG
// does not date immediately before the cut.
func pinReleaseBeforeTheCut(t *testing.T, r *gittest.Repo, version string) launch.ArchivePin {
	t.Helper()
	url, err := launch.ArchiveReleaseURL(r.Root(), version)
	if err != nil {
		t.Fatal(err)
	}
	pin := launch.ArchivePin{URL: url, SHA256: strings.Repeat("b", 64)}
	if err := launch.WriteArchivePinForTest(r.Root(), pin); err != nil {
		t.Fatal(err)
	}
	const intent = ".abcd/development/intents/shipped/itd-73-derived-versioning.md"
	body := readFileString(t, filepath.Join(r.Root(), intent))
	r.Remove(intent)
	r.Commit("the previous release's pin")
	refreshSurface(t, r)
	r.Git("tag", "-f", "v0.4.0")
	r.Write(intent, body)
	r.Commit("ship an intent")
	return pin
}

// TestLaunchShipLeavesTheCatalogOnThePreviousRelease is the wiring detector for
// the ship half (iss-2612040956085416): a ship that lands the dated heading
// renders the release archive and reports its address and digest, but leaves
// the catalog naming the previous release's archive, which exists, until the
// release publishes the new one — and the release gate's re-render of the cut
// passes on that previous pin.
func TestLaunchShipLeavesTheCatalogOnThePreviousRelease(t *testing.T) {
	r := shipArchiveRepo(t)
	prev := pinPreviousRelease(t, r)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	pluginBefore := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/plugin.json"))
	catalogBefore := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json"))
	snapshotBefore := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath))

	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s\n%v", code, out, err)
	}
	if !strings.Contains(string(out), "archive:") || !strings.Contains(string(out), "abcd-plugin-v0.4.1.zip") {
		t.Errorf("the ship must report the archive the release will publish:\n%s", out)
	}
	if !strings.Contains(string(out), "abcd launch pin --tag v0.4.1") {
		t.Errorf("the ship must name the move that follows the publish:\n%s", out)
	}
	if got := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json")); got != catalogBefore {
		t.Errorf("the ship moved the catalog before the archive is published:\n%s", got)
	}
	if pin, ok, _ := launch.ReadArchivePin(r.Root()); !ok || pin.URL != prev.URL {
		t.Errorf("the catalog must still name %s, got %+v", prev.URL, pin)
	}
	if got := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath)); got != snapshotBefore {
		t.Error("the surface snapshot was rewritten for a catalog that did not change")
	}
	if got := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/plugin.json")); got != pluginBefore {
		t.Error("adr-19: the ship mutated the working tree's plugin.json")
	}

	// The release gate's re-render of the cut passes on the previous pin.
	r.Commit("the release cut")
	outDir := t.TempDir()
	out, err = shipIn(t, r, "launch", "archive", "--out", outDir, "--tag", "v0.4.1", "--verify", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("launch archive --verify exit = %d, want 0\n%s\n%v", code, out, err)
	}
	var rep struct {
		Pin struct {
			Checked bool `json:"checked"`
			OK      bool `json:"ok"`
		} `json:"pin"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("parse --json: %v\n%s", err, out)
	}
	if !rep.Pin.Checked || !rep.Pin.OK {
		t.Errorf("the release gate must pass the previous release's pin, got %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(outDir, "abcd-plugin-v0.4.1.zip")); err != nil {
		t.Errorf("the verified archive must be written to --out: %v", err)
	}
}

// TestLaunchShipArchiveRefusalsWriteNothing is the atomicity detector for the
// archive half: every reason it can refuse without a version is found BEFORE
// the dated heading is written, so a refused ship leaves the release record and
// the catalog exactly as they were.
func TestLaunchShipArchiveRefusalsWriteNothing(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, r *gittest.Repo)
		want  string
	}{
		{
			name: "the plugin manifest names no repository",
			setup: func(t *testing.T, r *gittest.Repo) {
				r.Write(".claude-plugin/plugin.json", `{"name":"abcd","description":"fixture"}`+"\n")
				r.Commit("drop the repository")
				refreshSurface(t, r)
			},
			want: "repository",
		},
		{
			name: "a payload file carries an uncommitted change",
			setup: func(t *testing.T, r *gittest.Repo) {
				r.Write(".claude-plugin/extra.json", "{}\n")
			},
			want: "uncommitted",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := shipArchiveRepo(t)
			tc.setup(t, r)
			payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
			changelog := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md"))
			market := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json"))

			out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
			if code := exitCodeOf(err); code != 2 {
				t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("the refusal should name %q, got %v", tc.want, err)
			}
			if got := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md")); got != changelog {
				t.Error("a refused archive wrote the release record anyway")
			}
			if got := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json")); got != market {
				t.Error("a refused archive rewrote the catalog anyway")
			}
		})
	}
}

// TestLaunchArchiveVerifyRefusesADrift is the release gate's refusal: once the
// payload changes after the ship pinned it, the re-render no longer reproduces
// the committed digest, and the gate exits 1 naming both digests — and leaves
// no archive behind for a later upload step to pick up.
func TestLaunchArchiveVerifyRefusesADrift(t *testing.T) {
	r := shipArchiveRepo(t)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--json")
	if exitCodeOf(err) != 0 {
		t.Fatalf("ship: %v\n%s", err, out)
	}
	// The catalog moved to this release by hand, ahead of the publish: the gate
	// then holds it to the digest the cut's tree renders.
	var shipped struct {
		Archive struct {
			URL    string `json:"url"`
			SHA256 string `json:"sha256"`
		} `json:"archive"`
	}
	if err := json.Unmarshal(out, &shipped); err != nil {
		t.Fatalf("parse ship --json: %v\n%s", err, out)
	}
	pin := launch.ArchivePin{URL: shipped.Archive.URL, SHA256: shipped.Archive.SHA256}
	if err := launch.WriteArchivePinForTest(r.Root(), pin); err != nil {
		t.Fatal(err)
	}
	r.Write(".claude-plugin/extra.json", `{"late": true}`+"\n")
	r.Commit("the release cut, plus a payload change the pin never saw")

	outDir := t.TempDir()
	out, err = shipIn(t, r, "launch", "archive", "--out", outDir, "--verify")
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("exit = %d, want 1\n%s\n%v", code, out, err)
	}
	if !strings.Contains(string(out), pin.SHA256) || !strings.Contains(string(out), "MISMATCH") {
		t.Errorf("the refusal must name the committed digest:\n%s", out)
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Errorf("a refused archive must not be left in --out, found %v", entries)
	}
}

// TestLaunchArchiveVerifyRefusesAPinOlderThanThePreviousRelease: the gate
// passes a carried-over pin only for the release the CHANGELOG dates
// immediately before the cut. A catalog left on an older release, by a hand
// edit or a missed move, is refused (exit 1) and no archive is left behind.
func TestLaunchArchiveVerifyRefusesAPinOlderThanThePreviousRelease(t *testing.T) {
	r := shipArchiveRepo(t)
	pinReleaseBeforeTheCut(t, r, "0.3.9")
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload); exitCodeOf(err) != 0 {
		t.Fatalf("ship: %v\n%s", err, out)
	}
	r.Commit("the release cut")

	outDir := t.TempDir()
	out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--tag", "v0.4.1", "--verify")
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("a pin older than the previous release: exit = %d, want 1\n%s\n%v", code, out, err)
	}
	if !strings.Contains(string(out), "MISMATCH") || !strings.Contains(string(out), "v0.4.0") {
		t.Errorf("the refusal must name the previous release it expected:\n%s", out)
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Errorf("a refused archive must not be left in --out, found %v", entries)
	}
}

// TestLaunchShipRollsTheCutBackWhenTheRenderRefusesAfterTheIngest drives the
// rollback through the verb: the archive render refuses after the ingest has
// written the dated heading and the release page, and the verb must hand the
// ingest's own undo plan to the rollback, so CHANGELOG.md and RELEASE.md, and
// the whole tree, return to their pre-ship bytes.
func TestLaunchShipRollsTheCutBackWhenTheRenderRefusesAfterTheIngest(t *testing.T) {
	r := shipArchiveRepo(t)
	r.Write("RELEASE.md", "# Release 0.4.0 (2026-07-01)\n\nThe base. (itd-1)\n")
	r.Commit("the previous release page")
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	changelogBefore := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md"))
	releaseBefore := readFileString(t, filepath.Join(r.Root(), "RELEASE.md"))
	before := cliTreeDigest(t, r.Root())

	orig := shipArchiveRender
	shipArchiveRender = func(string, string, string, release.Cut, time.Time) (shipArchive, launch.PayloadRenderResult, error) {
		return shipArchive{}, launch.PayloadRenderResult{}, errors.New("the render refused after the ingest")
	}
	t.Cleanup(func() { shipArchiveRender = orig })

	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2 (the post-ingest refusal)\n%s\n%v", code, out, err)
	}
	if msg := err.Error(); strings.Contains(msg, "THE ROLLBACK FAILED") ||
		!strings.Contains(msg, "the release record and page were rolled back") {
		t.Errorf("the rollback must report success, got:\n%s", msg)
	}
	if got := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md")); got != changelogBefore {
		t.Error("the refused cut left its dated heading in CHANGELOG.md")
	}
	if got := readFileString(t, filepath.Join(r.Root(), "RELEASE.md")); got != releaseBefore {
		t.Error("the refused cut left its release page in RELEASE.md")
	}
	if after := cliTreeDigest(t, r.Root()); after != before {
		t.Error("the refused cut left the tree different from before it")
	}
}

// TestLaunchArchiveVerifyJudgesNoArmedMerge: --verify reproduces a committed
// pin and cuts nothing, so it does not judge the merges armed on the forge;
// the release workflow runs it on the pushed commit, where no listing of the
// merges is authorised, and a refusal there would leave the release untagged.
// Without --verify the render is a cut's own and still refuses when the
// merges cannot be listed.
func TestLaunchArchiveVerifyJudgesNoArmedMerge(t *testing.T) {
	r := shipArchiveRepo(t)
	pinPreviousRelease(t, r)
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	if out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload); exitCodeOf(err) != 0 {
		t.Fatalf("ship: %v\n%s", err, out)
	}
	r.Commit("the release cut")
	prev := launch.ReadArmedMerges
	launch.ReadArmedMerges = func(string) (launch.ArmedMerges, error) {
		return launch.ArmedMerges{}, errors.New("gh: no token in this environment")
	}
	t.Cleanup(func() { launch.ReadArmedMerges = prev })

	out, err := shipIn(t, r, "launch", "archive", "--out", t.TempDir(), "--verify")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("--verify exit = %d, want 0\n%s\n%v", code, out, err)
	}
	out, err = shipIn(t, r, "launch", "archive", "--out", t.TempDir())
	if code := exitCodeOf(err); code != 2 || err == nil || !strings.Contains(err.Error(), "merge-hold") {
		t.Fatalf("without --verify: exit = %d, err = %v; want 2 naming merge-hold\n%s", code, err, out)
	}
}

// TestLaunchArchiveRefusesAnotherReleasesTag pins the tag binding: the archive
// is rendered for the newest dated CHANGELOG version, and a caller that says it
// is releasing a different tag is refused before anything is rendered.
func TestLaunchArchiveRefusesAnotherReleasesTag(t *testing.T) {
	r := shipArchiveRepo(t)
	outDir := t.TempDir()
	out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--tag", "v9.9.9")
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
	}
	if err == nil || !strings.Contains(err.Error(), "v0.4.0") {
		t.Errorf("the refusal must name the version the CHANGELOG dates, got %v", err)
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Errorf("nothing may be written on a refused tag, found %v", entries)
	}
}

// TestLaunchArchiveWithoutVerifyWritesTheArchive keeps the render usable on its
// own — to inspect the zip a release would publish — and says plainly that the
// pin was not checked.
func TestLaunchArchiveWithoutVerifyWritesTheArchive(t *testing.T) {
	r := shipArchiveRepo(t)
	outDir := t.TempDir()
	out, err := shipIn(t, r, "launch", "archive", "--out", outDir)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s\n%v", code, out, err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "abcd-plugin-v0.4.0.zip")); err != nil {
		t.Errorf("the archive must be written: %v", err)
	}
	if !strings.Contains(string(out), "not checked") {
		t.Errorf("an unverified render must say the pin was not checked:\n%s", out)
	}
}

// TestLaunchArchiveWithoutVerifyRefusesADirtyTree is iss-2609251827294854 at
// the archive verb: the render states its dirty-tree policy, and without
// --verify nothing else judges the tree, so an uncommitted change refuses and
// nothing is left in --out.
func TestLaunchArchiveWithoutVerifyRefusesADirtyTree(t *testing.T) {
	r := shipArchiveRepo(t)
	r.Write("notes.txt", "scratch\n")
	outDir := t.TempDir()
	out, err := shipIn(t, r, "launch", "archive", "--out", outDir)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
	}
	if err == nil || !strings.Contains(err.Error(), "uncommitted") || !strings.Contains(err.Error(), "notes.txt") {
		t.Errorf("the refusal must name the uncommitted file, got %v", err)
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Errorf("a refused render must leave nothing in --out, found %v", entries)
	}
}

// TestLaunchArchiveHelpStatesTheDirtyTreeRefusal holds the verb's own help to
// the refusal above: without --verify a dirty tree exits 2, so the Long text
// and the --verify flag say so, and the generated CLI reference carries both.
func TestLaunchArchiveHelpStatesTheDirtyTreeRefusal(t *testing.T) {
	cmd := newLaunchArchiveCommand(new(bool))
	long := strings.Join(strings.Fields(cmd.Long), " ")
	for _, want := range []string{"Without --verify", "uncommitted", "exit 2"} {
		if !strings.Contains(long, want) {
			t.Errorf("launch archive's Long text does not say %q:\n%s", want, cmd.Long)
		}
	}
	usage := cmd.Flags().Lookup("verify").Usage
	if !strings.Contains(usage, "without it") || !strings.Contains(usage, "uncommitted") {
		t.Errorf("--verify's help does not state the dirty-tree refusal without it: %q", usage)
	}
	if ref := GenerateReference(); !strings.Contains(ref, usage) {
		t.Errorf("the generated CLI reference does not carry --verify's help %q", usage)
	}
}

// TestLaunchShipPinsOnlyOnTheDeclaration is the other side of the pin: a
// repository with the version-location contract but no declaration that its
// release publishes the archive — the managed repository whose scaffolded
// workflows upload none — keeps its catalog exactly as it was, and the ship
// says so in both renderings. A pin there would name an asset nothing uploads.
func TestLaunchShipPinsOnlyOnTheDeclaration(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		t.Run(map[bool]string{false: "human", true: "json"}[asJSON], func(t *testing.T) {
			r := shipRenderableRepo(t)
			payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
			market := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json"))
			snapshot := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath))

			args := []string{"launch", "ship", "--changelog-json", payload}
			if asJSON {
				args = append(args, "--json")
			}
			out, err := shipIn(t, r, args...)
			if code := exitCodeOf(err); code != 0 {
				t.Fatalf("exit = %d, want 0\n%s\n%v", code, out, err)
			}
			if got := readFileString(t, filepath.Join(r.Root(), ".claude-plugin/marketplace.json")); got != market {
				t.Errorf("an undeclared archive was pinned into the catalog:\n%s", got)
			}
			if got := readFileString(t, filepath.Join(r.Root(), SurfaceSnapshotPath)); got != snapshot {
				t.Error("the surface snapshot was rewritten for a catalog that did not change")
			}
			if !asJSON {
				if !strings.Contains(string(out), "not pinned") || !strings.Contains(string(out), "publishes_plugin_archive") {
					t.Errorf("the ship must say the catalog was left untouched, and why:\n%s", out)
				}
				return
			}
			var rep map[string]any
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatalf("parse --json: %v\n%s", err, out)
			}
			if _, ok := rep["archive"]; ok {
				t.Errorf("--json reports an archive that was not pinned: %v", rep["archive"])
			}
			note, _ := rep["archive_unpinned"].(string)
			if !strings.Contains(note, "publishes_plugin_archive") {
				t.Errorf("--json must say why the catalog was left untouched, got archive_unpinned=%q", note)
			}
		})
	}
}

// TestLaunchShipRefusesAnUnreadableDeclaration keeps the declaration honest: a
// publishes_plugin_archive that is not a boolean is neither answer, so the ship
// refuses before the release record is written rather than guessing.
func TestLaunchShipRefusesAnUnreadableDeclaration(t *testing.T) {
	r := shipRenderableRepo(t)
	r.Write(".abcd/config/version-location.json",
		`{"manifest_path": ".claude-plugin/plugin.json", "json_pointer": "/version", "publishes_plugin_archive": "yes"}`+"\n")
	r.Commit("an unreadable declaration")
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")
	changelog := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md"))

	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload)
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
	}
	if err == nil || !strings.Contains(err.Error(), "publishes_plugin_archive") {
		t.Errorf("the refusal must name the declaration, got %v", err)
	}
	if got := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md")); got != changelog {
		t.Error("a refused declaration wrote the release record anyway")
	}
}

// TestLaunchArchiveRepositoryBindsTheAddress is the release workflow's
// repository gate: the archive address derives from plugin.json's repository,
// which a rename, a transfer or a fork leaves naming another repository —
// --verify passes on it and every install 404s. --repository refuses (exit 1,
// the archive removed) unless the address sits under that repository's
// download path for the release's tag.
func TestLaunchArchiveRepositoryBindsTheAddress(t *testing.T) {
	t.Run("this repository", func(t *testing.T) {
		r := shipArchiveRepo(t)
		outDir := t.TempDir()
		out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--repository", "Example/ABCD", "--json")
		if code := exitCodeOf(err); code != 0 {
			t.Fatalf("exit = %d, want 0\n%s\n%v", code, out, err)
		}
		var rep struct {
			Repository struct {
				Checked bool `json:"checked"`
				OK      bool `json:"ok"`
			} `json:"repository"`
		}
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatalf("parse --json: %v\n%s", err, out)
		}
		if !rep.Repository.Checked || !rep.Repository.OK {
			t.Errorf("the repository check must be reported as passed, got %+v", rep.Repository)
		}
		if _, err := os.Stat(filepath.Join(outDir, "abcd-plugin-v0.4.0.zip")); err != nil {
			t.Errorf("the archive must be written: %v", err)
		}
	})
	t.Run("another repository", func(t *testing.T) {
		r := shipArchiveRepo(t)
		outDir := t.TempDir()
		out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--repository", "example/fork")
		if code := exitCodeOf(err); code != 1 {
			t.Fatalf("exit = %d, want 1\n%s\n%v", code, out, err)
		}
		if !strings.Contains(string(out), "example/fork") || !strings.Contains(string(out), "MISMATCH") {
			t.Errorf("the refusal must name the repository it was bound to:\n%s", out)
		}
		if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
			t.Errorf("a refused archive must not be left in --out, found %v", entries)
		}
	})
	t.Run("not owner/name", func(t *testing.T) {
		r := shipArchiveRepo(t)
		outDir := t.TempDir()
		out, err := shipIn(t, r, "launch", "archive", "--out", outDir, "--repository", "https://github.com/example/abcd")
		if code := exitCodeOf(err); code != 2 {
			t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
		}
		if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
			t.Errorf("nothing may be written on a malformed operand, found %v", entries)
		}
	})
}

// TestRollbackCutAfterTheArchivePinRestoresEverything: a cut refused once the
// archive pin has landed — the last write a ship makes — is undone whole. The
// CHANGELOG heading, the release page, the archived outgoing page, the catalog's
// pin and the surface snapshot all return to their pre-ship bytes. The core's
// undo plan carries the first three and the ship holds the other two itself, so
// a rollback that applies only one of them leaves a half-cut release behind.
func TestRollbackCutAfterTheArchivePinRestoresEverything(t *testing.T) {
	r := shipArchiveRepo(t)
	r.Write("RELEASE.md", "# Release 0.4.0 (2026-07-01)\n\nThe base. (itd-1)\n")
	r.Commit("the previous release page")

	watched := []string{
		"CHANGELOG.md",
		"RELEASE.md",
		".abcd/development/releases/0.4.0.md",
		".claude-plugin/marketplace.json",
		SurfaceSnapshotPath,
	}
	read := func(rel string) (string, bool) {
		data, err := os.ReadFile(filepath.Join(r.Root(), filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			return "", false
		}
		if err != nil {
			t.Fatal(err)
		}
		return string(data), true
	}
	type state struct {
		data    string
		present bool
	}
	pre := map[string]state{}
	for _, rel := range watched {
		data, ok := read(rel)
		pre[rel] = state{data, ok}
	}
	before := cliTreeDigest(t, r.Root())

	// What the ship holds before its ingest, exactly as runShipIngest does.
	var saved []savedFile
	for _, rel := range []string{".claude-plugin/marketplace.json", SurfaceSnapshotPath} {
		f, err := saveFile(r.Root(), rel)
		if err != nil {
			t.Fatal(err)
		}
		saved = append(saved, f)
	}

	raw, err := os.ReadFile(composedPayload(t, t.TempDir(), "v0.4.1", "itd-73"))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 7, 21, 9, 30, 0, 0, time.UTC)
	ingested, err := ingestCut(r.Root(), raw, at)
	if err != nil || !ingested.Written {
		t.Fatalf("ingest: written=%v err=%v", ingested.Written, err)
	}
	scratch := t.TempDir()
	zipDir := filepath.Join(scratch, "archive")
	if err := os.Mkdir(zipDir, 0o700); err != nil {
		t.Fatal(err)
	}
	a, _, err := renderReleaseArchive(r.Root(), filepath.Join(scratch, "payload"), zipDir, ingested.Cut, at)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	// The ship no longer moves the catalog (iss-2612040956085416), but it
	// still holds the catalog and the snapshot, so a write to either after the
	// ingest is undone with the rest: make one here.
	if err := launch.WriteArchivePinForTest(r.Root(), launch.ArchivePin{URL: a.URL, SHA256: a.SHA256}); err != nil {
		t.Fatal(err)
	}
	if err := refreshSurfaceSnapshot(r.Root()); err != nil {
		t.Fatal(err)
	}
	for _, rel := range watched {
		data, ok := read(rel)
		if (state{data, ok}) == pre[rel] {
			t.Fatalf("the cut left %s untouched, so this detector would prove nothing about restoring it", rel)
		}
	}

	if got := rollbackCut(r.Root(), "", ingested.Undo, saved...); !strings.Contains(got, "the release record and page were rolled back") {
		t.Fatalf("rollback report = %q", got)
	}
	for _, rel := range watched {
		data, ok := read(rel)
		if (state{data, ok}) != pre[rel] {
			t.Errorf("the rollback did not restore %s (present=%v, want present=%v)", rel, ok, pre[rel].present)
		}
	}
	if after := cliTreeDigest(t, r.Root()); after != before {
		t.Error("the rollback left the tree different from before the cut")
	}
}

// TestSavedFileRestoreCases pins every branch of the restore: an unchanged file
// is left alone, a changed or deleted one gets its saved bytes back, and one the
// cut created is removed again.
func TestSavedFileRestoreCases(t *testing.T) {
	cases := []struct {
		name   string
		before *string // nil: absent before the cut
		cut    func(path string) error
		want   *string // nil: absent after the restore
	}{
		{"unchanged", restoreText("a"), func(string) error { return nil }, restoreText("a")},
		{"rewritten", restoreText("a"), func(p string) error { return os.WriteFile(p, []byte("b"), 0o644) }, restoreText("a")},
		{"deleted", restoreText("a"), os.Remove, restoreText("a")},
		{"created", nil, func(p string) error { return os.WriteFile(p, []byte("b"), 0o644) }, nil},
		{"still absent", nil, func(string) error { return nil }, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "f.json")
			if c.before != nil {
				if err := os.WriteFile(path, []byte(*c.before), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			f, err := saveFile(root, "f.json")
			if err != nil {
				t.Fatal(err)
			}
			if err := c.cut(path); err != nil {
				t.Fatal(err)
			}
			if err := f.restore(root); err != nil {
				t.Fatalf("restore: %v", err)
			}
			data, err := os.ReadFile(path)
			switch {
			case c.want == nil && !os.IsNotExist(err):
				t.Errorf("want the file absent, got err=%v data=%q", err, data)
			case c.want != nil && (err != nil || string(data) != *c.want):
				t.Errorf("want %q, got %q (err=%v)", *c.want, data, err)
			}
		})
	}
}

func restoreText(s string) *string { return &s }

// TestTheShipSavesRestoresAndRefreshesOnlyInsideTheRepository: with the
// catalog's directory and .abcd each a symlink to a directory outside the
// repository, the ship's save, its rollback and its snapshot refresh each
// refuse, and the files outside are left as they were.
func TestTheShipSavesRestoresAndRefreshesOnlyInsideTheRepository(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	for _, rel := range []string{"repo", "outside/plugin", "outside/abcd/development/release"} {
		if err := os.MkdirAll(filepath.Join(parent, filepath.FromSlash(rel)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	catalog := filepath.Join(outside, "plugin", "marketplace.json")
	snapshot := filepath.Join(outside, "abcd", "development", "release", "surface.json")
	for _, p := range []string{catalog, snapshot} {
		if err := os.WriteFile(p, []byte("outside\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{".claude-plugin": "../outside/plugin", ".abcd": "../outside/abcd"} {
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	const rel = ".claude-plugin/marketplace.json"

	if f, err := saveFile(root, rel); err == nil {
		t.Fatalf("the save read the catalog behind a linked directory: %+v", f)
	}
	if err := (savedFile{rel: rel, data: []byte("restored\n"), present: true}).restore(root); err == nil {
		t.Fatal("the rollback rewrote the catalog behind a linked directory")
	}
	if err := (savedFile{rel: rel}).restore(root); err == nil {
		t.Fatal("the rollback removed the catalog behind a linked directory")
	}
	if err := refreshSurfaceSnapshot(root); err == nil {
		t.Fatal("the snapshot behind a linked .abcd was refreshed")
	}
	for _, p := range []string{catalog, snapshot} {
		if got, err := os.ReadFile(p); err != nil || string(got) != "outside\n" {
			t.Fatalf("%s outside the repository is %q, %v", filepath.Base(p), got, err)
		}
	}
}
