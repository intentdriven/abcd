package lifeboat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// A re-pack replaces the whole destination, so what the later disembark verbs
// wrote into a lifeboat goes with it (iss-2611040555097951). These tests hold
// that such a re-pack is refused with nothing written unless the caller asks
// for the replacement, and that every other re-pack goes on as before.

// contentTree is every entry under root with its mode and, for a file, its
// bytes, so two snapshots are equal only when nothing at all was written.
func contentTree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		info, err := d.Info()
		if err != nil {
			return err
		}
		b.WriteString(filepath.ToSlash(rel) + "\x00" + info.Mode().String())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			b.WriteString("\x00" + string(data))
		}
		if info.Mode()&os.ModeSymlink != 0 {
			to, err := os.Readlink(p)
			if err != nil {
				return err
			}
			b.WriteString("\x00" + to)
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func lifeboatFiles(t *testing.T, dir string) []string {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	rels, err := walkLifeboatFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	return rels
}

// packedFindingID is one finding id the packed graveyard holds, for a lesson to
// cite.
func packedFindingID(t *testing.T, dest string) string {
	t.Helper()
	var a Abandoned
	data, err := os.ReadFile(filepath.Join(dest, "graveyard", "abandoned.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	if len(a.Findings) == 0 {
		t.Fatal("the packed fixture carries no abandoned finding to cite")
	}
	return a.Findings[0].ID
}

func ingestLesson(confidence Confidence) func(*testing.T, string) {
	return func(t *testing.T, dest string) {
		t.Helper()
		raw := payload(t, Lesson{ID: "les-one", Lesson: "Do not do that again.", Confidence: confidence,
			Evidence: []string{packedFindingID(t, dest)}})
		if _, err := IngestLessons(dest, raw, okScan); err != nil {
			t.Fatalf("IngestLessons: %v", err)
		}
	}
}

func delegatedPrinciples(t *testing.T, dest string) {
	t.Helper()
	raw := principlesPayload(t, "1.0.0", Principle{ID: "prn-one", Principle: "Decide once.",
		Confidence: ConfidenceHigh, Evidence: []string{"docs/adrs/0001-example.md"}})
	if _, err := SynthesizePrinciples(dest, raw, okScan); err != nil {
		t.Fatalf("SynthesizePrinciples: %v", err)
	}
}

func delegatedPressRelease(t *testing.T, dest string) {
	t.Helper()
	raw := pressReleasePayload(t, PressReleaseFile{SchemaVersion: PressReleaseSchemaVersion,
		Mode: ModeDelegated, PromptVersion: "1.0.0", Headline: "Demo", Body: "A demo.",
		Evidence: []string{spineRelPath}})
	if _, err := ComposePressRelease(dest, raw, okScan); err != nil {
		t.Fatalf("ComposePressRelease: %v", err)
	}
}

func delegatedReview(t *testing.T, dest string) {
	t.Helper()
	if _, err := ReviewLifeboat(dest, realSourceDir(t), reviewPayloadJSON("SHIP"), okScan); err != nil {
		t.Fatalf("ReviewLifeboat: %v", err)
	}
}

func plant(rel, content string) func(*testing.T, string) {
	return func(t *testing.T, dest string) {
		t.Helper()
		full := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, full, []byte(content))
	}
}

// printedAs is how the refusal's text shows one lost path: a file of a
// directory family is counted under its directory, any other is named.
func printedAs(rel string) string {
	for _, dir := range []string{"graveyard/low-confidence", "review", "audit"} {
		if rel == dir {
			return dir + " (cannot be listed)"
		}
		if strings.HasPrefix(rel, dir+"/") {
			return dir + "/ ("
		}
	}
	return rel
}

// assertRepackRefused re-packs repo over dest and holds the refusal: the typed
// error listing exactly want, its text naming or counting each, not one byte
// written beside, inside or for the destination, and no planned file ever scanned.
func assertRepackRefused(t *testing.T, repo, dest string, want []string) {
	t.Helper()
	home, parent := os.Getenv("HOME"), filepath.Dir(dest)
	beforeDest, beforeHome := contentTree(t, parent), contentTree(t, home)

	_, err := Pack(repo, dest, func([]PlannedFile) error {
		t.Error("the refused re-pack went on to plan and scan before refusing")
		return nil
	})

	var kept *DelegatedOutputError
	if !errors.As(err, &kept) {
		t.Fatalf("re-pack error = %v, want a *DelegatedOutputError", err)
	}
	got := slices.Clone(kept.Files)
	sort.Strings(got)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Errorf("refusal names %v, want %v", got, want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), printedAs(w)) {
			t.Errorf("refusal text does not show %q as %q: %v", w, printedAs(w), err)
		}
	}
	if contentTree(t, parent) != beforeDest {
		t.Error("a refused re-pack changed the destination or its parent")
	}
	if contentTree(t, home) != beforeHome {
		t.Error("a refused re-pack wrote under HOME")
	}
}

func TestRepackRefusesOverDelegatedOutput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(*testing.T, string)
	}{
		{"graveyard lessons", ingestLesson(ConfidenceHigh)},
		{"low-confidence lessons", ingestLesson(ConfidenceLow)},
		{"principles", delegatedPrinciples},
		{"press release", delegatedPressRelease},
		{"review", delegatedReview},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := packFixture(t)
			dest, _ := packInto(t, repo, okScan)
			packed := lifeboatFiles(t, dest)
			tc.write(t, dest)

			// Everything the writer added is what the re-pack would lose, so the
			// check knows every path the writer used.
			var added []string
			for _, rel := range lifeboatFiles(t, dest) {
				if !slices.Contains(packed, rel) {
					added = append(added, rel)
				}
			}
			if len(added) == 0 {
				t.Fatal("the writer added nothing")
			}
			assertRepackRefused(t, repo, dest, added)

			if _, err := PackReplacingDelegated(repo, dest, okScan); err != nil {
				t.Fatalf("PackReplacingDelegated: %v", err)
			}
			if got := lifeboatFiles(t, dest); !slices.Equal(got, packed) {
				t.Errorf("after the replacement the lifeboat holds %v, want %v", got, packed)
			}
			if err := verifyManifest(dest); err != nil {
				t.Errorf("the replaced lifeboat does not verify: %v", err)
			}
		})
	}
}

// What cannot be shown to be a deterministic run's output is kept: the older
// review home, a record of no known mode, a rendering with no record beside it,
// and a link standing where a directory of output would.
func TestRepackRefusesWhatItCannotCallDeterministic(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(*testing.T, string)
		want  []string
	}{
		{"legacy audit pair", plant("audit/oracle-aaaaaaaaaaaa.json", `{"mode":"delegated"}`),
			[]string{"audit/oracle-aaaaaaaaaaaa.json"}},
		{"malformed record", plant("press-release.json", "not json"), []string{"press-release.json"}},
		{"record with no mode", plant("principles.json", "{}"), []string{"principles.json"}},
		{"rendering alone", plant("press-release.md", "# Kept\n"), []string{"press-release.md"}},
		{"stray review file", plant("review/notes.txt", "mine"), []string{"review/notes.txt"}},
		{"linked review directory", func(t *testing.T, dest string) {
			if err := os.Symlink(t.TempDir(), filepath.Join(dest, "review")); err != nil {
				t.Skip("symlinks unavailable:", err)
			}
		}, []string{"review"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := packFixture(t)
			dest, _ := packInto(t, repo, okScan)
			tc.write(t, dest)
			assertRepackRefused(t, repo, dest, tc.want)
		})
	}
}

// A deterministic run's output is made again by running the verb again, so it
// does not hold a re-pack.
func TestRepackOverDeterministicOutputProceeds(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	packed := lifeboatFiles(t, dest)
	if _, err := SynthesizePrinciples(dest, nil, okScan); err != nil {
		t.Fatal(err)
	}
	if _, err := ComposePressRelease(dest, nil, okScan); err != nil {
		t.Fatal(err)
	}
	if _, err := ReviewLifeboat(dest, realSourceDir(t), nil, okScan); err != nil {
		t.Fatal(err)
	}
	// A file browser's droppings in an output directory are not output, an empty
	// output directory holds none, and the older review home is read the same way.
	plant("review/.DS_Store", "x")(t, dest)
	plant("audit/oracle-aaaaaaaaaaaa.json", `{"mode":"deterministic"}`)(t, dest)
	if err := os.MkdirAll(filepath.Join(dest, "graveyard", "low-confidence"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := Pack(repo, dest, okScan); err != nil {
		t.Fatalf("re-pack over deterministic output: %v", err)
	}
	if got := lifeboatFiles(t, dest); !slices.Equal(got, packed) {
		t.Errorf("after the re-pack the lifeboat holds %v, want %v", got, packed)
	}
}

// Asking for the replacement lifts this one refusal and no other: a directory
// abcd did not produce, or one whose provenance file does not parse, is still
// refused and untouched.
func TestPackReplacingDelegatedKeepsTheDestinationGate(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"foreign directory":    {"press-release.json": "mine"},
		"malformed provenance": {ProvenanceName: "not json", "press-release.json": "mine"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := packFixture(t)
			t.Setenv("HOME", t.TempDir())
			dest := t.TempDir()
			for rel, content := range files {
				writeFile(t, filepath.Join(dest, rel), []byte(content))
			}
			before := contentTree(t, dest)
			if _, err := PackReplacingDelegated(repo, dest, okScan); err == nil ||
				!strings.Contains(err.Error(), "did not produce") {
				t.Fatalf("error = %v, want the destination gate's refusal", err)
			}
			if contentTree(t, dest) != before {
				t.Error("a refused pack changed the directory")
			}
		})
	}
}

// No family can push another out of the text: the fixed files are named first
// and always, and each directory is one entry with its count.
func TestRepackRefusalTextShowsEveryFamily(t *testing.T) {
	var files []string
	for i := range 25 {
		files = append(files, fmt.Sprintf("graveyard/low-confidence/les-%02d.json", i))
	}
	files = append(files, "press-release.json", "press-release.md", "review/review-abc.json", "audit")
	const want = "pack: the destination lifeboat holds delegated output that a re-pack would discard, " +
		"so nothing was written: press-release.json, press-release.md, graveyard/low-confidence/ (25 files), " +
		"review/ (1 file), audit (cannot be listed)"
	if got := (&DelegatedOutputError{Files: files}).Error(); got != want {
		t.Errorf("refusal text\n got: %s\nwant: %s", got, want)
	}
}

// A delegated step can finish while a pack is planning and scanning. The pack
// looks again just before it replaces the lifeboat.
func TestRepackRefusesOutputWrittenDuringThePack(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	home, parent := os.Getenv("HOME"), filepath.Dir(dest)
	beforeHome := contentTree(t, home)
	var beforeDest string
	midPack := func([]PlannedFile) error {
		delegatedPressRelease(t, dest)
		beforeDest = contentTree(t, parent)
		return nil
	}

	_, err := Pack(repo, dest, midPack)

	var kept *DelegatedOutputError
	if !errors.As(err, &kept) {
		t.Fatalf("re-pack error = %v, want a *DelegatedOutputError", err)
	}
	if !strings.HasPrefix(err.Error(), "pack: the destination lifeboat") {
		t.Errorf("refusal text is wrapped: %v", err)
	}
	if want := []string{"press-release.json", "press-release.md"}; !slices.Equal(kept.Files, want) {
		t.Errorf("refusal lists %v, want %v", kept.Files, want)
	}
	// The snapshot covers the parent, so a staging directory left behind shows.
	if contentTree(t, parent) != beforeDest {
		t.Error("the refused re-pack changed the destination or left something beside it")
	}
	if contentTree(t, home) != beforeHome {
		t.Error("the refused re-pack wrote under HOME (the voyage log)")
	}

	if _, err := PackReplacingDelegated(repo, dest, midPack); err != nil {
		t.Fatalf("a confirmed re-pack is not held by output written during it: %v", err)
	}
}

// A lifeboat the gate accepted whose provenance no longer reads cannot be shown
// to hold nothing, with no delegated output in it and with or without the
// confirmation.
func TestRepackRefusesWhenTheProvenanceStopsReading(t *testing.T) {
	for name, repack := range map[string]func(string, string, SecretScan, ...ProbeOption) (PackResult, error){
		"unconfirmed": Pack,
		"confirmed":   PackReplacingDelegated,
	} {
		t.Run(name, func(t *testing.T) {
			repo := packFixture(t)
			dest, _ := packInto(t, repo, okScan)
			var before string
			_, err := repack(repo, dest, func([]PlannedFile) error {
				plant(ProvenanceName, "not json")(t, dest)
				before = contentTree(t, filepath.Dir(dest))
				return nil
			})
			assertUninspectable(t, err)
			if contentTree(t, filepath.Dir(dest)) != before {
				t.Error("the refused re-pack changed the destination or left something beside it")
			}
		})
	}
}

// assertUninspectable holds the refusal of a destination that cannot be shown to
// be a lifeboat, which no confirmation lifts.
func assertUninspectable(t *testing.T, err error) {
	t.Helper()
	var kept *DelegatedOutputError
	if err == nil || errors.As(err, &kept) || !strings.Contains(err.Error(), "carries no parseable") {
		t.Fatalf("pack error = %v, want the refusal of a directory with no parseable provenance", err)
	}
}

// The confirmation is for delegated output. A destination that was
// absent when the pack started and holds another's files at the swap is not
// replaced on it.
func TestPackReplacingDelegatedKeepsFilesThatArriveDuringThePack(t *testing.T) {
	repo := packFixture(t)
	t.Setenv("HOME", t.TempDir())
	parent := t.TempDir()
	dest := filepath.Join(parent, "lifeboat")
	home := contentTree(t, os.Getenv("HOME"))
	var before string

	_, err := PackReplacingDelegated(repo, dest, func([]PlannedFile) error {
		plant("unrelated.txt", "not abcd's")(t, dest)
		before = contentTree(t, parent)
		return nil
	})

	assertUninspectable(t, err)
	if contentTree(t, parent) != before {
		t.Error("the refused pack changed the arrived files or left something beside them")
	}
	if contentTree(t, os.Getenv("HOME")) != home {
		t.Error("the refused pack wrote under HOME (the voyage log)")
	}
}

// A confirmed re-pack has nothing to ask of the output it was told to replace,
// so it does not inspect it and cannot be held by an inspection that fails.
func TestPackReplacingDelegatedDoesNotInspectTheOutput(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	delegatedReview(t, dest)
	prior := listLifeboatDir
	t.Cleanup(func() { listLifeboatDir = prior })
	listLifeboatDir = func(*os.Root, int) ([]fs.DirEntry, bool, error) {
		t.Error("a confirmed re-pack listed an output directory")
		return nil, false, errors.New("input/output error")
	}
	if _, err := PackReplacingDelegated(repo, dest, okScan); err != nil {
		t.Fatalf("PackReplacingDelegated: %v", err)
	}
}

// The inspection reads no more than its bound: a record past it is listed
// without being read. A pair's record is read, and charged, once.
func TestDelegatedOutputInspectionIsBounded(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	if _, err := SynthesizePrinciples(dest, nil, okScan); err != nil {
		t.Fatal(err)
	}
	if _, err := ComposePressRelease(dest, nil, okScan); err != nil {
		t.Fatal(err)
	}
	reviewed, err := ReviewLifeboat(dest, realSourceDir(t), nil, okScan)
	if err != nil {
		t.Fatal(err)
	}
	var records int64
	for _, rel := range []string{"principles.json", "press-release.json", reviewed.ReviewPath} {
		fi, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		records += fi.Size()
	}

	got, err := delegatedOutputWithin(dest, records)
	if err != nil || len(got) != 0 {
		t.Errorf("within a bound of exactly the three records: listed %v, err %v; want none", got, err)
	}
	// The bound is on the total: one byte short of it, the last record read
	// (the review's) no longer fits.
	got, err = delegatedOutputWithin(dest, records-1)
	if err != nil || len(got) != 2 {
		t.Errorf("one byte short of the three records: listed %v, err %v; want the last pair", got, err)
	}
	got, err = delegatedOutputWithin(dest, 0)
	if err != nil || len(got) != 6 {
		t.Errorf("past the bound: listed %v, err %v; want all six files", got, err)
	}
}

// A full set of long decisions yields a deterministic record that is still within
// the bound.
func TestRepackOverALargeDeterministicRecordProceeds(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	long := strings.Repeat("x", maxSynthProseBytes)
	for i := range maxPrinciples {
		plant(fmt.Sprintf("docs/adrs/%04d-long.md", i+100),
			fmt.Sprintf("# %d. Long\n\n## Consequences\n\n- %s\n", i+100, long))(t, dest)
	}
	res, err := SynthesizePrinciples(dest, nil, okScan)
	if err != nil || res.Written != maxPrinciples {
		t.Fatalf("SynthesizePrinciples wrote %d, err %v", res.Written, err)
	}
	if _, err := Pack(repo, dest, okScan); err != nil {
		t.Fatalf("re-pack over a large deterministic record: %v", err)
	}
}

// A directory that opens but will not list is not an empty one.
func TestRepackListsADirectoryItCannotList(t *testing.T) {
	repo := packFixture(t)
	dest, _ := packInto(t, repo, okScan)
	delegatedReview(t, dest)
	prior := listLifeboatDir
	t.Cleanup(func() { listLifeboatDir = prior })
	listLifeboatDir = func(*os.Root, int) ([]fs.DirEntry, bool, error) {
		return nil, false, errors.New("input/output error")
	}
	assertRepackRefused(t, repo, dest, []string{"review"})
}

// The listing the check uses says when it failed, so that a failed read is never
// taken for an empty directory.
func TestReadDirListingReportsAFailedListing(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if entries, _, err := readDirListing(root, 10); err != nil || len(entries) != 0 {
		t.Errorf("an empty directory: entries %v, err %v; want none and no error", entries, err)
	}
	root.Close()
	if _, _, err := readDirListing(root, 10); err == nil {
		t.Error("a directory that cannot be opened listed without an error")
	}
}

// An existing empty directory holds nothing, so neither check refuses it.
func TestRepackCheckLetsAnEmptyDirectoryThrough(t *testing.T) {
	repo := packFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := Pack(repo, t.TempDir(), okScan); err != nil {
		t.Fatalf("pack into an empty directory: %v", err)
	}
}
