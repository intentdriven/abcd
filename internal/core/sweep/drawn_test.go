package sweep

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The automatic sweep removes a worktree only where its own dry run of that
// removal still holds just before it (iss-2611281623098395). Its ignored files
// outside the local tier keep a worktree already, so what a removal takes is
// the local tier, and the row names it.

// tieredAdd is a merged worktree holding one file in its local tier.
func tieredAdd(t *testing.T) (string, AutoOptions, string) {
	t.Helper()
	repo, _ := sweepRepo(t)
	wt := mergedAdd(t, repo, "wt")
	tier := filepath.Join(wt, ".abcd", ".work.local")
	if err := os.MkdirAll(tier, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(tier, "notes.txt"), "notes\n")
	return repo.Root(), autoOpts(t, repo, sweepOpts()), wt
}

func TestTheAutomaticSweepNamesWhatARemovalsDryRunListed(t *testing.T) {
	root, o, wt := tieredAdd(t)
	a := Automatic(context.Background(), root, o)
	r := rowFor(t, a.Result, "wt")
	if r.Outcome != OutcomeRemoved || exists(wt) {
		t.Fatalf("the spent worktree is removed: %+v, standing %v", r, exists(wt))
	}
	if !strings.Contains(r.Reason, "its dry run listed 1 path(s)") || !strings.Contains(r.Reason, ".abcd/.work.local/") {
		t.Fatalf("the row names what went with the worktree: %q", r.Reason)
	}
}

func TestTheAutomaticSweepKeepsAWorktreeChangedAfterItsDryRun(t *testing.T) {
	root, o, wt := tieredAdd(t)
	arrived := filepath.Join(wt, ".abcd", ".work.local", "arrived.txt")
	listings := 0
	o.Options.Probe.Processes = func(context.Context) ([]Process, error) {
		// The judgement's probe reads first; the removal's own reads after
		// the dry run is drawn.
		if listings++; listings == 2 {
			write(t, arrived, "written after the dry run\n")
		}
		return nil, nil
	}
	a := Automatic(context.Background(), root, o)
	r := rowFor(t, a.Result, "wt")
	if r.Outcome != OutcomeKept || !exists(arrived) || a.Fault != "" {
		t.Fatalf("the worktree changed after its dry run stands: %+v, fault %q", r, a.Fault)
	}
	if !strings.Contains(r.Reason, "dry run") || !hasKind(r, KindDryRun) {
		t.Fatalf("the row says its dry run no longer holds: %+v", r)
	}
	for _, said := range []string{a.Text(), a.Summary()} {
		if !strings.Contains(said, "1 kept because its dry run no longer held") {
			t.Fatalf("the report says what was left and why: %q", said)
		}
	}
}

// TestTheAutomaticSweepKeepsAWorktreeWhoseRowCannotBeRead: a folder that
// stops being readable after the dry run leaves the row unable to say what the
// removal would take, so the worktree stands.
func TestTheAutomaticSweepKeepsAWorktreeWhoseRowCannotBeRead(t *testing.T) {
	root, o, wt := tieredAdd(t)
	locked := filepath.Join(wt, ".abcd", ".work.local", "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	listings := 0
	o.Options.Probe.Processes = func(context.Context) ([]Process, error) {
		// The removal's own probe reads after the notes are collected and the
		// dry run is drawn.
		if listings++; listings == 2 {
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
		}
		return nil, nil
	}
	a := Automatic(context.Background(), root, o)
	r := rowFor(t, a.Result, "wt")
	if r.Outcome != OutcomeKept || !exists(wt) || a.Fault != "" {
		t.Fatalf("the worktree whose row cannot be read stands: %+v, fault %q", r, a.Fault)
	}
	if !strings.Contains(r.Reason, "could not be drawn again") || !hasKind(r, KindDryRun) {
		t.Fatalf("the row says its dry run could not be read: %+v", r)
	}
}

func hasKind(r Row, kind EvidenceKind) bool {
	for _, e := range r.Evidence {
		if e.Kind == kind {
			return true
		}
	}
	return false
}
