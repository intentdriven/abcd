package matrix

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
)

// bundled is copy key's entry among a sweep's, nil where it has none.
func bundled(got []BundledCopy, key TrialKey) *BundledCopy {
	for i := range got {
		if got[i].Key == key {
			return &got[i]
		}
	}
	return nil
}

// bundleHolds is every file the bundle at path holds, by name.
func bundleHolds(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string]string{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			b, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			out[h.Name] = string(b)
		}
	}
}

// A scored code copy's clone is bundled and deleted once nothing reads it
// again: where the run pins a reviewer cell, once its task's review is drawn.
// A copy not yet scored keeps its clone, and a sweep asked again finds
// nothing left to do.
func TestAScoredCodeCopysCloneIsBundledThenDeleted(t *testing.T) {
	r, home, m, rec := seedLab(t)
	store := cloneStore(home, rec.RootSHA)
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	clones := map[TrialKey]string{}
	for _, cell := range []string{"host-big", "or-cheap"} {
		for rep := 1; rep <= 3; rep++ {
			key := TrialKey{Task: "feature-a", Cell: cell, Repeat: rep}
			alias, err := readAlias(proc, rec.RunID, key)
			if err != nil {
				t.Fatal(err)
			}
			clones[key] = cloneDir(store, rec.RunID, alias)
		}
	}
	proc.Close()
	got, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 0 {
		t.Fatalf("a sweep before the review is drawn = %+v, %v; want every clone kept for the draw", got, err)
	}
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	got, err = BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("BundleScored = %v", err)
	}
	for key, clone := range clones {
		b := bundled(got, key)
		if key.Cell == "or-cheap" {
			if b != nil {
				t.Errorf("copy %s, not scored, was swept: %+v", key, b)
			}
			if fi, err := os.Lstat(clone); err != nil || !fi.IsDir() {
				t.Errorf("copy %s, not scored, lost its clone: %v", key, err)
			}
			continue
		}
		if b == nil || b.State != BundleBundled {
			t.Fatalf("copy %s's sweep = %+v; want its clone bundled", key, b)
		}
		if _, err := os.Lstat(clone); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("copy %s's clone is not deleted: %v", key, err)
		}
		if !strings.HasPrefix(b.Bundle, filepath.Join(store, rec.RunID, bundlesDir)+string(filepath.Separator)) {
			t.Errorf("copy %s's bundle %s is not in the run's own folder of the clone store", key, b.Bundle)
		}
		files := bundleHolds(t, b.Bundle)
		if files["README.md"] != "root\n" {
			t.Errorf("copy %s's bundle does not hold its tree: %v", key, files)
		}
		if key.Repeat == 1 && !strings.Contains(files["feature.go"], "fixed") {
			t.Errorf("copy %s's bundle does not hold its change: %v", key, files)
		}
		for name := range files {
			if strings.HasPrefix(name, ".git/") {
				t.Errorf("copy %s's bundle holds %s", key, name)
			}
		}
	}
	again, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 0 {
		t.Fatalf("a sweep asked again = %+v, %v; want nothing left to do", again, err)
	}
}

// A scored writing copy's clone is bundled once it is scored; a link at a
// scored copy's clone path is removed as the link it is, what it leads to
// untouched; and a run keyed on another repository's root commit than its lab
// is refused, nothing bundled or deleted.
func TestAWritingCopyIsBundledALinkRemovedAsALinkAndAForeignRunRefused(t *testing.T) {
	r, home, m, rec, _ := checkLab(t)
	l := &Launcher{RepoRoot: r.Root(), Home: home}
	if err := l.Start(Plan{}, rec); err != nil {
		t.Fatalf("Start = %v", err)
	}
	clone := map[TrialKey]string{}
	for _, h := range l.Handed {
		clone[h.Key] = h.Clone
	}
	one, two, out := TrialKey{"doc-page", "host-big", 1}, TrialKey{"doc-page", "host-big", 2}, TrialKey{"doc-page", "host-big", 3}
	for _, key := range []TrialKey{one, two} {
		back := CopyBack{Receipt: hostReceipt(t, nil), Answer: []byte("# The guide\n\nAccurate against the source.\n"),
			Transcript: []byte("edited guide in " + clone[key] + "\n")}
		if _, err := CollectCopy(r.Root(), home, m.ID, rec.RunID, key, back); err != nil {
			t.Fatalf("CollectCopy %s = %v", key, err)
		}
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(clone[two]); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, clone[two]); err != nil {
		t.Fatal(err)
	}
	// The run keyed on another root commit: refused, its clones kept.
	path := filepath.Join(runDir(home, m, rec.RunID), "run.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	named := `"root_sha": "` + rec.RootSHA + `"`
	other := strings.Replace(string(raw), named, `"root_sha": "`+strings.Repeat("9", len(rec.RootSHA))+`"`, 1)
	if other == string(raw) {
		t.Fatalf("the run's record names no root_sha to replace: %s", raw)
	}
	rewrite := func(data string) {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rewrite(other)
	if got, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID); err == nil || !strings.Contains(err.Error(), "root commit") || len(got) != 0 {
		t.Fatalf("a sweep of a run keyed on another root commit = %+v, %v; want it refused", got, err)
	}
	if fi, err := os.Lstat(clone[one]); err != nil || !fi.IsDir() {
		t.Fatalf("a refused sweep deleted a scored copy's clone: %v", err)
	}
	if _, err := os.Lstat(clone[two]); err != nil {
		t.Fatalf("a refused sweep removed the link: %v", err)
	}
	rewrite(string(raw))

	got, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("BundleScored = %v", err)
	}
	if b := bundled(got, one); b == nil || b.State != BundleBundled {
		t.Fatalf("the scored writing copy's sweep = %+v; want it bundled", b)
	}
	if _, err := os.Lstat(clone[one]); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the scored writing copy's clone is not deleted: %v", err)
	}
	if b := bundled(got, two); b == nil || b.State != BundleRemoved {
		t.Fatalf("the linked clone's sweep = %+v; want the link removed", b)
	}
	if _, err := os.Lstat(clone[two]); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the link at the clone path is not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep")); err != nil {
		t.Errorf("what the link led to was touched: %v", err)
	}
	if b := bundled(got, out); b != nil {
		t.Errorf("a copy not handed back was swept: %+v", b)
	}
	if fi, err := os.Lstat(clone[out]); err != nil || !fi.IsDir() {
		t.Errorf("a copy not handed back lost its clone: %v", err)
	}

}

// copyTree copies the folder src to dst, which must not exist, modes kept.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	if out, err := exec.Command("cp", "-Rp", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("cp: %v: %s", err, out)
	}
}

// A sweep deletes a clone only where it can prove the clone is what its
// bundle holds: a code clone no longer the tree its trial scored is kept
// unbundled, and where a sweep was cut short between its bundle and the
// deletion, the clone is kept while its bundle cannot be read, is not the
// one recorded, or holds another tree, and deleted once all three hold.
func TestASweepKeepsACloneItCannotProveIsBundled(t *testing.T) {
	r, home, m, rec := seedLab(t)
	store := cloneStore(home, rec.RootSHA)
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	changed, cut := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 2}, TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 1}
	clone := map[TrialKey]string{}
	for _, key := range []TrialKey{changed, cut} {
		alias, err := readAlias(proc, rec.RunID, key)
		if err != nil {
			t.Fatal(err)
		}
		clone[key] = cloneDir(store, rec.RunID, alias)
	}
	proc.Close()
	if tr, ok := trialOf(t, r, m, rec, changed); !ok || tr.TreeDigest == "" {
		t.Fatalf("copy %s's trial = %+v; want its tree's digest recorded", changed, tr)
	}
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	if err := os.WriteFile(filepath.Join(clone[changed], "stray.txt"), []byte("written after its score\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "clone")
	copyTree(t, clone[cut], backup)
	sweep := func() []BundledCopy {
		t.Helper()
		got, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
		if err != nil {
			t.Fatalf("BundleScored = %v", err)
		}
		return got
	}
	got := sweep()
	if b := bundled(got, changed); b == nil || b.State != BundleKept || !strings.Contains(b.Reason, "no longer the tree its trial scored") {
		t.Fatalf("copy %s, changed since its score = %+v; want its clone kept", changed, b)
	}
	if _, err := os.Stat(filepath.Join(clone[changed], "stray.txt")); err != nil {
		t.Fatalf("copy %s's changed clone is not kept: %v", changed, err)
	}
	if _, err := os.Lstat(bundleFile(store, rec.RunID, filepath.Base(clone[changed]))); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("copy %s's changed clone is bundled: %v", changed, err)
	}
	b := bundled(got, cut)
	if b == nil || b.State != BundleBundled {
		t.Fatalf("copy %s = %+v; want it bundled", cut, b)
	}
	bundle := b.Bundle
	good, err := os.ReadFile(bundle)
	if err != nil {
		t.Fatal(err)
	}
	// The sweep is cut short after its bundle: the clone is back.
	copyTree(t, backup, clone[cut])
	keptFor := func(what, why string) {
		t.Helper()
		b := bundled(sweep(), cut)
		if b == nil || b.State != BundleKept || !strings.Contains(b.Reason, why) {
			t.Fatalf("copy %s with %s = %+v; want its clone kept, saying %q", cut, what, b, why)
		}
		if fi, err := os.Lstat(clone[cut]); err != nil || !fi.IsDir() {
			t.Fatalf("copy %s's clone with %s is deleted: %v", cut, what, err)
		}
	}
	if err := os.Remove(bundle); err != nil {
		t.Fatal(err)
	}
	keptFor("its bundle gone", "cannot be read")
	if err := os.WriteFile(bundle, append(bytes.Clone(good), 0), 0o600); err != nil {
		t.Fatal(err)
	}
	keptFor("another bundle in its bundle's place", "not the one recorded")
	if err := os.WriteFile(bundle, good, 0o600); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(clone[cut], "extra.txt")
	if err := os.WriteFile(extra, []byte("not in the bundle\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	keptFor("a tree its bundle does not hold", "not the tree its bundle holds")
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if b := bundled(sweep(), cut); b == nil || b.State != BundleBundled {
		t.Fatalf("copy %s once its bundle stands = %+v; want its clone deleted", cut, b)
	}
	if _, err := os.Lstat(clone[cut]); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("copy %s's clone is not deleted once its bundle stands: %v", cut, err)
	}
}

// stopsOnceBundled is a context that ends once the first copy's bundle file
// is written: the stop comes while the second copy is next to be packed.
type stopsOnceBundled struct {
	context.Context
	cancel context.CancelFunc
	record string
}

func (c stopsOnceBundled) Err() error {
	if _, err := os.Stat(c.record); err == nil {
		c.cancel()
	}
	return c.Context.Err()
}

// A stop while the copies are packed is a stop: the copy packed before it stays
// packed, the one it ends and the ones after it stay whole with no pack file of
// theirs, nothing half written is left in the bundles folder, and the sweep
// answers with the stop and what it packed.
func TestAStopWhileTheCopiesArePackedLeavesTheRestWhole(t *testing.T) {
	r, home, m, rec := seedLab(t)
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	store := cloneStore(home, rec.RootSHA)
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	first := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 1}
	clones := map[TrialKey]string{}
	record := ""
	for rep := 1; rep <= 3; rep++ {
		key := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: rep}
		alias, err := readAlias(proc, rec.RunID, key)
		if err != nil {
			t.Fatal(err)
		}
		clones[key] = cloneDir(store, rec.RunID, alias)
		if key == first {
			record = bundleFile(store, rec.RunID, alias)
		}
	}
	proc.Close()
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := stopsOnceBundled{Context: base, cancel: cancel, record: record}
	done := make(chan struct{})
	var got []BundledCopy
	go func() {
		defer close(done)
		got, err = BundleScored(ctx, r.Root(), home, m.ID, rec.RunID)
	}()
	select {
	case <-done:
	case <-time.After(45 * time.Second):
		t.Fatal("the sweep does not end after a stop")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a stopped sweep's error = %v; want the stop", err)
	}
	if len(got) != 1 || got[0].Key != first || got[0].State != BundleBundled {
		t.Fatalf("a stopped sweep answers %+v; want only the first copy, bundled", got)
	}
	for key, clone := range clones {
		_, serr := os.Lstat(clone)
		if key == first {
			if !errors.Is(serr, fs.ErrNotExist) {
				t.Errorf("the packed copy %s keeps its clone: %v", key, serr)
			}
			continue
		}
		if serr != nil {
			t.Errorf("copy %s, not packed, lost its clone: %v", key, serr)
		}
	}
	files, derr := os.ReadDir(filepath.Join(store, rec.RunID, bundlesDir))
	if derr != nil {
		t.Fatal(derr)
	}
	if len(files) != 1 || !strings.HasSuffix(files[0].Name(), ".tar.gz") {
		t.Errorf("the bundles folder holds %v; want the first copy's pack alone", files)
	}
	bundleHolds(t, got[0].Bundle)
}

// stopsAfterOneLook is a context that reads as live once, to the sweep's look
// before a copy, and as stopped from then on, and says so on its channel to
// whatever is derived from it.
type stopsAfterOneLook struct {
	context.Context
	done  chan struct{}
	looks *int
}

func (c stopsAfterOneLook) Done() <-chan struct{} { return c.done }

func (c stopsAfterOneLook) Err() error {
	if *c.looks++; *c.looks == 1 {
		close(c.done)
		return nil
	}
	return context.Canceled
}

// A stop while a recorded bundle is checked against the clone that still stands
// (a sweep cut short between its bundle and the deletion) is a stop: the clone
// and the record stay, nothing is deleted, and the error is the stop.
func TestAStopWhileARecordedBundleIsCheckedKeepsTheCloneAndTheRecord(t *testing.T) {
	r, home, m, rec := seedLab(t)
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	store := cloneStore(home, rec.RootSHA)
	key := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 1}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	alias, err := readAlias(proc, rec.RunID, key)
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	clone := cloneDir(store, rec.RunID, alias)
	backup := filepath.Join(t.TempDir(), "clone")
	if err := os.CopyFS(backup, os.DirFS(clone)); err != nil {
		t.Fatal(err)
	}
	if _, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID); err != nil {
		t.Fatalf("BundleScored = %v", err)
	}
	// The sweep that was cut short: the bundle and its record are there, and
	// the clone was not yet deleted.
	if err := os.CopyFS(clone, os.DirFS(backup)); err != nil {
		t.Fatal(err)
	}
	looks := 0
	ctx := stopsAfterOneLook{Context: context.Background(), done: make(chan struct{}), looks: &looks}
	got, err := BundleScored(ctx, r.Root(), home, m.ID, rec.RunID)
	if !errors.Is(err, context.Canceled) || len(got) != 0 {
		t.Fatalf("a sweep stopped while it checks a recorded bundle = %+v, %v; want the stop and nothing swept", got, err)
	}
	if _, err := os.Lstat(filepath.Join(clone, "README.md")); err != nil {
		t.Errorf("the stop deleted the clone: %v", err)
	}
	if _, err := os.Lstat(bundleFile(store, rec.RunID, alias)); err != nil {
		t.Errorf("the stop lost the bundle: %v", err)
	}
	proc, err = lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if _, err := proc.ReadState(bundleRel(rec.RunID, key)); err != nil {
		t.Errorf("the stop lost the bundle's record: %v", err)
	}
}

// TestACopyWhoseReviewWasNotDrawnIsKeptAndNamed: an experiment's launch draws
// every review itself, so a scored copy of a task whose review is not drawn is
// kept and says why, where the page promises that a copy not packed is named;
// the copies of a task whose review is drawn are packed as before.
func TestACopyWhoseReviewWasNotDrawnIsKeptAndNamed(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, c.dispatch, func(_ context.Context, _ TrialKey, clone string) {
		write(t, clone, "made.md", "made\n")
	})
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(runDir(home, m, rec.RunID), "review", "feature-a", "asked.json")); err != nil {
		t.Fatal(err)
	}
	got, err := BundleScored(context.Background(), r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	kept, packed := 0, 0
	for _, b := range got {
		switch {
		case b.Key.Task == "feature-a" && b.State == BundleKept && strings.Contains(b.Reason, "not drawn"):
			kept++
		case b.Key.Task == "feature-b" && b.State == BundleBundled:
			packed++
		default:
			t.Errorf("a sweep left %+v", b)
		}
	}
	if kept != 2 || packed != 2 {
		t.Errorf("the sweep kept %d of feature-a's copies named and packed %d of feature-b's; want 2 and 2: %+v", kept, packed, got)
	}
}

// stopOnWrite is a writer that stops its context once it has taken a megabyte.
type stopOnWrite struct {
	stop    context.CancelFunc
	written int
}

func (w *stopOnWrite) Write(p []byte) (int, error) {
	w.written += len(p)
	if w.written >= bundleChunk {
		w.stop()
	}
	return len(p), nil
}

// A stop that comes while one big file is being bundled ends the bundle there,
// not when the file is done: a copy holding one large file waited out its whole
// compression after Ctrl-C, over a minute on a slow machine under the race detector.
func TestAStopWhileOneBigFileIsBundledEndsTheBundleBeforeTheFileIsDone(t *testing.T) {
	clone := t.TempDir()
	const size = 8 << 20
	if err := os.WriteFile(filepath.Join(clone, "big"), bytes.Repeat([]byte("abcdef0123456789\n"), size/17+1)[:size], 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	sink := &stopOnWrite{stop: stop}
	tw := tar.NewWriter(sink)
	_, _, err := exportInto(ctx, clone, "", tw, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("exportInto = %v, want the stop", err)
	}
	if sink.written >= size {
		t.Errorf("the bundle took %d bytes of the %d-byte file after the stop; want it ended within a chunk of it", sink.written, size)
	}
}
