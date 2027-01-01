package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// codex_folder_stop_test.go holds a Review to two things
// (itd-2612090324132384): a stop starts no codex, and a folder of a project
// holds two folders or refuses them, as it does two files.

// A stop that lands while the launch is recorded starts nothing, and the record
// says nothing was sent.
func TestACodexStopAsTheLaunchIsRecordedStartsNothing(t *testing.T) {
	for name, withProject := range map[string]bool{"with the project": true, "the request alone": false} {
		t.Run(name, func(t *testing.T) {
			rig := newCodexRig(t, codexMachine)
			rv := rig.projectReview(t)
			if !withProject {
				rv.Project = ""
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			// The ledger asks the time first as it begins the launch's entry.
			ledger := rig.codex.config.Ledger()
			now := ledger.now
			ledger.now = func() time.Time { cancel(); return now() }
			reply, err := rig.codex.Review(ctx, rv)
			if err == nil || !strings.Contains(err.Error(), "stopped before codex was started") {
				t.Errorf("a stop as the launch is recorded: %v", err)
			}
			rig.noReviewAndNoFolder(t, reply)
			entries := readAll(t, rig.home, LedgerQuery{All: true}).Entries
			if len(entries) != 1 || entries[0].Codex == nil {
				t.Fatalf("the launch's entry: %+v", entries)
			}
			if got := entries[0].Codex; got.Project != "" || got.Sent != "nothing: codex was not started" {
				t.Errorf("the entry names project %q and sent %q", got.Project, got.Sent)
			}
		})
	}
}

// The caller's check of the commit ends at the launch's deadline, and its
// refusal is returned as it was given.
func TestACodexPublishedCheckEndsAtTheLaunchsDeadline(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	// Over by the time the launch's checks have run.
	rv.Timeout = time.Nanosecond
	var ended error
	refused := errors.New("the check's own words")
	rv.Published = func(ctx context.Context) error {
		ended = ctx.Err()
		return refused
	}
	reply, err := rig.codex.Review(context.Background(), rv)
	if !errors.Is(ended, context.DeadlineExceeded) || !errors.Is(err, refused) {
		t.Errorf("the check saw %v, and the review returned %v", ended, err)
	}
	rig.noReviewAndNoFolder(t, reply)
}

// foldsCase reports whether the volume the test's folders are on takes two
// names that differ by case alone for one.
func foldsCase(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	put(t, filepath.Join(dir, "probe"), "x")
	_, err := os.Lstat(filepath.Join(dir, "PROBE"))
	return err == nil
}

// Two folders whose names differ by case alone are refused where the volume
// would make them one, and laid as two where it keeps them apart.
func TestACodexProjectKeepsTwoFoldersApartOrRefuses(t *testing.T) {
	repo := t.TempDir()
	projectGit(t, repo, "init", "-q")
	put(t, filepath.Join(repo, "one"), "one\n")
	blob := projectGit(t, repo, "hash-object", "-w", "one")
	holding := func(name string) string { return treeOf(t, repo, [3]string{"100644", name, blob}) }
	commit := func(tree string) string { return projectGit(t, repo, "commit-tree", "-m", "one", tree) }
	empty := commit(treeOf(t, repo))
	folds := foldsCase(t)
	for name, c := range map[string]struct {
		commit string
		over   ProjectOverlay
		laid   []string
	}{
		"in the commit": {commit: commit(treeOf(t, repo,
			[3]string{"40000", "Dir", holding("a")}, [3]string{"40000", "dir", holding("b")})),
			laid: []string{"Dir/a", "dir/b"}},
		"in the overlay": {commit: empty, over: ProjectOverlay{Files: []ProjectFile{{Path: "in/Dir/a", Content: "a\n"},
			{Path: "in/dir/b", Content: "b\n"}}}, laid: []string{"in/Dir/a", "in/dir/b"}},
		"one in each": {commit: commit(treeOf(t, repo, [3]string{"40000", "Dir", holding("a")})),
			over: ProjectOverlay{Files: []ProjectFile{{Path: "dir/b", Content: "b\n"}}}, laid: []string{"Dir/a", "dir/b"}},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := PlanProject(context.Background(), repo, c.commit, c.over)
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(t.TempDir(), "project")
			err = p.Lay(context.Background(), dir)
			if folds {
				if err == nil || !strings.Contains(err.Error(), "so the project is not given") {
					t.Errorf("laid %v, and refused with %v", laidFolder(t, dir), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := laidFolder(t, dir)
			for _, path := range c.laid {
				if _, ok := got[path]; !ok || len(got) != len(c.laid) {
					t.Errorf("the folder holds %q, want %q", got, c.laid)
				}
			}
		})
	}
}
