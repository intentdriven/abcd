package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
)

// fenced_lane_test.go — what the front door says of a lane a fenced launch
// holds (itd-2610161621364075, criterion 2): the board, the worktree listing
// and the prune, the sweep, the peers listing and the checklist.

// heldLaneCheckout is a managed checkout whose store holds two merged, clean
// lanes, done and held, the second held by a fenced launch. No command line of
// git's may name the returned folder while the launch holds it.
func heldLaneCheckout(t *testing.T) (root, held string) {
	t.Helper()
	root = managedCheckout(t)
	statusRecord(t, root)
	gitCmd(t, root, "add", "-A")
	gitCommit(t, root, "commit", "-q", "-m", "base record")
	runCLI(t, "ahoy", "worktree", "add", "done")
	runCLI(t, "ahoy", "worktree", "add", "held")
	held = filepath.Join(abcdhome.Path(os.Getenv("HOME"), "worktrees", gittest.RootCommit(t, root)), "held")
	gittest.HoldLane(t, held)
	return root, held
}

// TestEachListingSaysALaneIsInAFencedLaunch: none of them starts git in it,
// and none prints where the launch keeps its git directory.
func TestEachListingSaysALaneIsInAFencedLaunch(t *testing.T) {
	_, held := heldLaneCheckout(t)
	setBoardWidth(t, wideBoard)
	starts := gittest.RecordGit(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--view", "facilitator", "--format", "text"},
			"  worktrees:  2 in the store, 1 can be cleared (`abcd ahoy worktree prune`), 1 in a fenced launch\n"},
		{[]string{"--view", "facilitator"}, "in a fenced launch"},
		{[]string{"ahoy", "worktree", "list", "--json"}, "in a fenced launch"},
		{[]string{"ahoy", "worktree", "prune", "--dry-run", "--json"}, "in a fenced launch"},
		{[]string{"peers", "--list"}, "not read: it is in a fenced launch"},
	} {
		// The prune exits 1 where nothing is merged: what it says is judged.
		raw, _ := runCLIErr(t, c.args...)
		out := string(raw)
		if !strings.Contains(out, c.want) {
			t.Errorf("abcd %s does not say %q:\n%s", strings.Join(c.args, " "), c.want, out)
		}
		if strings.Contains(out, "/fence/") {
			t.Errorf("abcd %s names the launch's folder:\n%s", strings.Join(c.args, " "), out)
		}
	}
	var board struct {
		Worktrees struct{ Held, Reclaimable, Fenced int }
	}
	if err := json.Unmarshal(runCLI(t, "--json"), &board); err != nil {
		t.Fatal(err)
	}
	if w := board.Worktrees; w.Held != 2 || w.Reclaimable != 1 || w.Fenced != 1 {
		t.Errorf("the board's worktrees member = %+v, want 2 held, 1 reclaimable, 1 fenced", w)
	}
	for _, s := range gittest.StartsIn(starts(), held) {
		t.Errorf("git ran in the held lane: %s", s)
	}
}

// TestTheBoardAndTheChecklistSaySoInsideAHeldLane: run from inside the lane by
// anyone but the launch, the board says why its peers line is missing and the
// checklist refuses at exit 2; neither starts git there.
func TestTheBoardAndTheChecklistSaySoInsideAHeldLane(t *testing.T) {
	_, held := heldLaneCheckout(t)
	if err := os.MkdirAll(filepath.Join(held, filepath.FromSlash(checklist.TierRelPath)), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(held)
	starts := gittest.RecordGit(t)
	var out, said bytes.Buffer
	if code := Run([]string{"--json"}, &out, &said); code != 0 || !strings.Contains(said.String(), "the peers line is omitted") || !strings.Contains(said.String(), "fenced launch") {
		t.Errorf("the board in a held lane: exit %d, says:\n%s", code, said.String())
	}
	for _, args := range [][]string{{}, {"add", "an item"}} {
		if _, stderr, code := runChecklist(t, args...); code != 2 || !strings.Contains(stderr, "fenced launch") {
			t.Errorf("abcd checklist %v in a held lane: exit %d, %s", args, code, stderr)
		}
	}
	if s := starts(); len(s) != 0 {
		t.Errorf("git started: %q", s)
	}
}
