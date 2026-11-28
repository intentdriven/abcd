package matrix

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	got, err := BundleScored(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 0 {
		t.Fatalf("a sweep before the review is drawn = %+v, %v; want every clone kept for the draw", got, err)
	}
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	got, err = BundleScored(r.Root(), home, m.ID, rec.RunID)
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
	again, err := BundleScored(r.Root(), home, m.ID, rec.RunID)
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
	if got, err := BundleScored(r.Root(), home, m.ID, rec.RunID); err == nil || !strings.Contains(err.Error(), "root commit") || len(got) != 0 {
		t.Fatalf("a sweep of a run keyed on another root commit = %+v, %v; want it refused", got, err)
	}
	if fi, err := os.Lstat(clone[one]); err != nil || !fi.IsDir() {
		t.Fatalf("a refused sweep deleted a scored copy's clone: %v", err)
	}
	if _, err := os.Lstat(clone[two]); err != nil {
		t.Fatalf("a refused sweep removed the link: %v", err)
	}
	rewrite(string(raw))

	got, err := BundleScored(r.Root(), home, m.ID, rec.RunID)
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
