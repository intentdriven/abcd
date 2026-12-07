package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/sweep"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// `abcd sweep` is the front door of internal/core/sweep (spc-2610230730269295,
// step 5): bare, the dry run's rows; --apply, the same rows with what was done;
// --json, the rows as the core answers them; and the core's exit codes.

// sweepFixture is worktreeFixture with a local tier, an origin holding main, a merged lane
// worktree "done" and a merged local branch "loc" with no worktree: one item a
// sweep removes and one it deletes. The probe sees no process and reads its
// clock a long way ahead, so the fixture's fresh writes are not recent.
func sweepFixture(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	repo := worktreeFixture(t)
	// The local tier, where the reservations' fetch is stamped: a checkout
	// with none can never show a worktree unreserved.
	if err := os.MkdirAll(filepath.Join(repo.Root(), ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "-q", "origin", "main")
	done := mergedLaneWorktree(t, repo, "done")
	repo.Git("switch", "-q", "-c", "loc")
	repo.Git("commit", "-q", "--allow-empty", "-m", "work on loc")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--ff-only", "loc")
	repo.Git("push", "-q", "origin", "main")
	ahead := time.Now().Add(1000 * time.Hour)
	prev := sweepOptions
	sweepOptions = func(o *sweep.Options) {
		o.Probe.Processes = func(context.Context) ([]sweep.Process, error) { return nil, nil }
		o.Probe.Now = func() time.Time { return ahead }
	}
	t.Cleanup(func() { sweepOptions = prev })
	return repo, done
}

// runSweepCLI runs `abcd sweep` with args and returns what it printed and the
// exit code it asked for.
func runSweepCLI(t *testing.T, asJSON bool, args ...string) (string, int) {
	t.Helper()
	// --apply stands on the bare sweep (iss-2611281623098395): run it first,
	// as a person does, so the test reaches the --apply it tests. A test of
	// the gate runs the front door without this harness
	// (previewgate_apply_test.go).
	if dry := previewOf(append([]string{"sweep"}, args...)); dry != nil {
		pre := newSweepCommand(&asJSON)
		pre.SetOut(io.Discard)
		pre.SetErr(io.Discard)
		pre.SetArgs(dry[1:])
		_ = pre.Execute()
	}
	cmd := newSweepCommand(&asJSON)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	code := 0
	if err != nil {
		code = 1
		var coded interface{ ExitCode() int }
		if errors.As(err, &coded) {
			code = coded.ExitCode()
		}
		out.WriteString(err.Error())
	}
	return out.String(), code
}

// hasShowRow reports whether a --show listing has a row naming name with the
// short field word.
func hasShowRow(text, name, word string) bool {
	for _, l := range strings.Split(text, "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == name && strings.Join(f[1:], " ") == word {
			return true
		}
	}
	return false
}

// headlineCount is the count a summary's headline labelled label draws, ""
// when no headline carries it; the mark before the label is either glyph.
func headlineCount(text, label string) string {
	for _, l := range strings.Split(text, "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[1] == label {
			return f[2]
		}
	}
	return ""
}

func sweepRow(t *testing.T, res sweep.Result, kind sweep.RowKind, name string) sweep.Row {
	t.Helper()
	for _, r := range res.Rows {
		if r.Kind == kind && r.Name == name {
			return r
		}
	}
	t.Fatalf("no %s row named %q in %+v", kind, name, res.Rows)
	return sweep.Row{}
}

// TestSweepVerbRowsJSONAndExitCodes: the bare verb lists what --apply would do
// and changes nothing, exiting 0 because apply would act; --json carries the
// same rows; --apply removes the worktree and deletes the branch, naming
// each, and exits 0, keeping the worktree's branch its bare sweep did not
// show; a second deletes that branch; a third finds nothing and exits 1.
func TestSweepVerbRowsJSONAndExitCodes(t *testing.T) {
	repo, done := sweepFixture(t)

	text, code := runSweepCLI(t, false)
	if code != sweep.ExitActed {
		t.Fatalf("a dry run with work for --apply: exit %d, want 0:\n%s", code, text)
	}
	for _, want := range []string{"\n  abcd sweep dry run\n", "Worktrees to remove", "Branches to delete", "\n  Run abcd sweep --apply\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the dry run does not say %q:\n%s", want, text)
		}
	}
	shown, code := runSweepCLI(t, false, "--show", "clear")
	if code != sweep.ExitActed || !hasShowRow(shown, "done", "remove") || !hasShowRow(shown, "loc", "delete") {
		t.Errorf("--show clear does not list the worktree and the branch: exit %d\n%s", code, shown)
	}
	if _, err := os.Stat(done); err != nil {
		t.Fatalf("the dry run removed the worktree: %v", err)
	}
	if _, err := gitutil.Run(repo.Root(), "rev-parse", "--verify", "refs/heads/loc"); err != nil {
		t.Fatalf("the dry run deleted the branch: %v", err)
	}

	js, code := runSweepCLI(t, true)
	var dry sweep.Result
	if err := json.Unmarshal([]byte(js), &dry); err != nil || code != sweep.ExitActed || dry.Applied {
		t.Fatalf("--json dry run: exit %d, %v:\n%s", code, err, js)
	}
	if r := sweepRow(t, dry, sweep.RowWorktree, "done"); r.Action != sweep.ActionRemove {
		t.Fatalf("the worktree's row in --json: %+v", r)
	}
	if r := sweepRow(t, dry, sweep.RowBranch, "loc"); r.Action != sweep.ActionDelete {
		t.Fatalf("the branch's row in --json: %+v", r)
	}

	js, code = runSweepCLI(t, true, "--apply")
	var applied sweep.Result
	if err := json.Unmarshal([]byte(js), &applied); err != nil || code != sweep.ExitActed || !applied.Applied {
		t.Fatalf("--apply: exit %d, %v:\n%s", code, err, js)
	}
	if r := sweepRow(t, applied, sweep.RowWorktree, "done"); r.Outcome != sweep.OutcomeRemoved {
		t.Fatalf("the worktree was not removed: %+v", r)
	}
	if r := sweepRow(t, applied, sweep.RowBranch, "loc"); r.Outcome != sweep.OutcomeDeleted {
		t.Fatalf("the branch was not deleted: %+v", r)
	}
	if _, err := os.Stat(done); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the worktree stands after --apply: %v", err)
	}

	// The worktree's branch was held by the worktree when the bare sweep
	// ran, so the --apply that stood on it keeps the branch, though removing
	// the worktree freed it: it acts only on what its dry run showed. The
	// next bare sweep shows it, and the --apply after that deletes it.
	if r := sweepRow(t, applied, sweep.RowBranch, "done"); r.Outcome != sweep.OutcomeKept || !strings.Contains(r.Reason, "not in the dry run") {
		t.Fatalf("the branch the bare sweep did not show was acted on: %+v", r)
	}
	if text, code = runSweepCLI(t, false, "--apply"); code != sweep.ExitActed || !strings.Contains(text, "Branches deleted") {
		t.Fatalf("a second --apply after its own bare sweep: exit %d, want 0 deleting done:\n%s", code, text)
	}

	// The title is fitted to the table's width (the summary renderer's rule),
	// so a table this narrow cuts the mode; the headline says what was done.
	text, code = runSweepCLI(t, false, "--apply")
	if code != sweep.ExitNothing || !strings.Contains(text, "\n  abcd sweep") || headlineCount(text, "Cleared") != "0" {
		t.Fatalf("a third --apply with nothing spent: exit %d, want 1:\n%s", code, text)
	}
}

// TestSweepVerbRefusesOutsideACheckout: no checkout, no sweep, exit 2.
func TestSweepVerbRefusesOutsideACheckout(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	out, code := runSweepCLI(t, false)
	if code != sweep.ExitRefused || !strings.Contains(out, "not inside a git checkout") {
		t.Fatalf("outside a checkout: exit %d, want 2:\n%s", code, out)
	}
}

// TestSweepVerbRefusesAFailedFetch: an origin that cannot be fetched refuses
// the run before anything is judged, exit 2, the merged branch left standing.
func TestSweepVerbRefusesAFailedFetch(t *testing.T) {
	repo, _ := sweepFixture(t)
	repo.Git("remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	out, code := runSweepCLI(t, false, "--apply")
	if code != sweep.ExitRefused || !strings.Contains(out, "fetching origin") {
		t.Fatalf("a failed fetch: exit %d, want 2:\n%s", code, out)
	}
	if _, err := gitutil.Run(repo.Root(), "rev-parse", "--verify", "refs/heads/loc"); err != nil {
		t.Fatalf("a refused run deleted the branch: %v", err)
	}
}
