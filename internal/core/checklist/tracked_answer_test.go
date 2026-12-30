package checklist_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
)

// tracked_answer_test.go — what abcd asks git about the checklist's files, and
// what it does with a long answer.

// indexMany puts entries in git's index under dir, their names over a
// mebibyte between them, touching no working file.
func indexMany(t *testing.T, repo *gittest.Repo, dir string) {
	t.Helper()
	plant(t, abs(repo.Root(), "content"), []byte("{}"))
	blob := strings.TrimSpace(repo.Git("hash-object", "-w", "content"))
	long := strings.Repeat(strings.Repeat("n", 200)+"/", 20)
	for batch := range 3 {
		args := []string{"update-index", "--add"}
		for i := range 100 {
			args = append(args, "--cacheinfo", fmt.Sprintf("100644,%s,%s/%s%03d-%03d", blob, dir, long, batch, i))
		}
		repo.Git(args...)
	}
}

// TestGitsAnswerIsReadToItsEnd: the list's own entry comes after a mebibyte
// of others in git's order, and is still found by a read, a write and a
// session start.
func TestGitsAnswerIsReadToItsEnd(t *testing.T) {
	repo, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	indexMany(t, repo, oldRel)
	repo.Git("add", "-f", liveRel)

	res := checklist.Read(root)
	if res.Source == checklist.FromFile && !res.Warn {
		t.Errorf("a read took the tracked list: %+v", res.Reason)
	}
	if !strings.Contains(res.Reason, "checklist.live.json is tracked by git") {
		t.Errorf("the read does not say the list is tracked: %s", res.Reason)
	}
	before := tierFiles(t, root)
	if err := addEntry(root, "added"); !errors.Is(err, checklist.ErrTracked) {
		t.Errorf("a write = %v, want ErrTracked", err)
	}
	var open *checklist.OpenError
	if _, err := checklist.Protect(context.Background(), root); err != nil && !errors.As(err, &open) {
		t.Errorf("a session start = %v", err)
	}
	if !maps.Equal(before, tierFiles(t, root)) {
		t.Error("a tracked checklist was changed")
	}
}

// TestManyTrackedFilesElsewhereStopNothing: a large index that holds none of
// the checklist's files is no reason to refuse it.
func TestManyTrackedFilesElsewhereStopNothing(t *testing.T) {
	repo, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	indexMany(t, repo, "elsewhere")
	indexMany(t, repo, ".abcd/development")
	if res := checklist.Read(root); res.Source != checklist.FromFile || res.Warn {
		t.Errorf("a read = %+v", res)
	}
	if err := addEntry(root, "added"); err != nil {
		t.Errorf("a write = %v", err)
	}
}
