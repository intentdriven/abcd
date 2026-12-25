package loop

// aside_keep_test.go holds the tests of what a save aside must not lose: work
// written or committed while it runs, the partial receipt's included
// (iss-2612231540338673), and a change to a tracked file the snapshot's staging
// leaves out, and, in a sparse checkout, one only the lane's index holds
// (iss-2612231540314723).

import (
	"bytes"
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

// atTheSecondLook runs act once, between a save aside's writes and its second
// look, and reports afterwards whether it ran.
func atTheSecondLook(t *testing.T, act func()) *bool {
	t.Helper()
	ran := false
	old := beforeSecondLook
	t.Cleanup(func() { beforeSecondLook = old })
	beforeSecondLook = func() {
		beforeSecondLook = old
		ran = true
		act()
	}
	return &ran
}

// writeIn writes body at rel under dir, making the directories on the way.
func writeIn(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// holds fails the test unless the file at rel under dir reads body.
func holds(t *testing.T, dir, rel, body string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil || string(got) != body {
		t.Fatalf("%s is left as it was: want %q, got %q (%v)", rel, body, got, err)
	}
}

// headOf is the commit the lane's worktree is on.
func headOf(repo *gittest.Repo, l Lane) string {
	return strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
}

// earlierCopy fails the test unless text names the lane's aside as an earlier
// copy of what the worktree holds.
func earlierCopy(t *testing.T, text, runID string) {
	t.Helper()
	at := RunRelDir + "/" + runID + "/lane-1/" + AsideDirName + "/"
	if !strings.Contains(text, at) || !strings.Contains(text, "earlier copy") {
		t.Fatalf("the aside under %s is named as an earlier copy:\n%s", at, text)
	}
}

// patchOf is the patch a restart saved.
func patchOf(t *testing.T, repo *gittest.Repo, a RestartAside) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo.Root(), filepath.FromSlash(a.Path), AsidePatchName))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestASaveAsideLooksAgainBeforeItResets: what changes in a lane's worktree
// between the save and the reset refuses the restart with the worktree, the
// branch and the partial receipt as they are, and the same restart run again
// saves all of it.
func TestASaveAsideLooksAgainBeforeItResets(t *testing.T) {
	cases := []struct {
		name string
		// late acts in the worktree once the aside is written.
		late func(t *testing.T, repo *gittest.Repo, l Lane)
		// kept fails unless what late did still stands.
		kept func(t *testing.T, repo *gittest.Repo, l Lane, head string)
		// settle undoes what keeps a second restart from running, if anything.
		settle func(t *testing.T, repo *gittest.Repo, l Lane)
		says   string
		// saved is what the second restart's patch must hold.
		saved string
		// other marks a case where the second look finds other uncommitted work.
		other bool
	}{
		{
			name: "a file written",
			late: func(t *testing.T, _ *gittest.Repo, l Lane) { writeIn(t, l.Worktree, "late.txt", "written late\n") },
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				holds(t, l.Worktree, "late.txt", "written late\n")
			},
			says:  "not what was saved",
			saved: "written late",
			other: true,
		},
		{
			name: "a file changed",
			late: func(t *testing.T, _ *gittest.Repo, l Lane) {
				writeIn(t, l.Worktree, "one.txt", "one\nchanged late\n")
			},
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				holds(t, l.Worktree, "one.txt", "one\nchanged late\n")
			},
			says:  "not what was saved",
			saved: "changed late",
			other: true,
		},
		{
			// The working tree is what it was, so only the branch tells.
			name: "a commit made",
			late: func(_ *testing.T, repo *gittest.Repo, l Lane) {
				repo.Git("-C", l.Worktree, "commit", "-q", "-m", "committed late", "--", "staged.txt")
			},
			kept: func(t *testing.T, repo *gittest.Repo, l Lane, head string) {
				if got := repo.Git("-C", l.Worktree, "log", "--format=%s", head+".."+l.Branch); strings.TrimSpace(got) != "committed late" {
					t.Fatalf("the commit made late stays on the lane's branch: %q", got)
				}
			},
			says:  "last commit is now",
			saved: "unstaged edit",
		},
		{
			name: "another branch checked out",
			late: func(_ *testing.T, repo *gittest.Repo, l Lane) {
				repo.Git("-C", l.Worktree, "checkout", "-q", "-b", "elsewhere")
			},
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				holds(t, l.Worktree, "staged.txt", "staged\n")
			},
			settle: func(_ *testing.T, repo *gittest.Repo, l Lane) {
				repo.Git("-C", l.Worktree, "checkout", "-q", l.Branch)
			},
			says:  "no longer on its branch",
			saved: "unstaged edit",
		},
		{
			// A second read that cannot be made is a refusal, never a pass.
			name: "the worktree cannot be read again",
			late: func(t *testing.T, _ *gittest.Repo, l Lane) {
				if os.Geteuid() == 0 {
					t.Skip("root reads any file")
				}
				if err := os.Chmod(filepath.Join(l.Worktree, "new", "untracked.txt"), 0); err != nil {
					t.Fatal(err)
				}
			},
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				if err := os.Chmod(filepath.Join(l.Worktree, "new", "untracked.txt"), 0o600); err != nil {
					t.Fatalf("the unreadable file is still there: %v", err)
				}
				holds(t, l.Worktree, "new/untracked.txt", "untracked\n")
			},
			says:  "could not be read",
			saved: "unstaged edit",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir, head := deadLane(t)
			before, err := ReadState(repo.Root(), runID)
			if err != nil {
				t.Fatal(err)
			}
			ran := atTheSecondLook(t, func() { c.late(t, repo, l) })

			_, err = restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if !*ran {
				t.Fatalf("the save never reached its reset: %v", err)
			}
			if err == nil {
				t.Fatal("the restart passed over a worktree that changed after its save")
			}
			r := mustRefusal(t, err)
			if r.Stage != stageRestart || !strings.Contains(r.Reason, c.says) {
				t.Fatalf("the refusal says what differs (%q): %v", c.says, err)
			}
			if strings.Contains(r.Remedy, "a clean filter that answers differently each time") != c.other {
				t.Errorf("the remedy names such a filter only over other uncommitted work (%v): %q", c.other, r.Remedy)
			}
			earlierCopy(t, r.Reason, runID)
			if !strings.Contains(r.Remedy, "still writes") || !strings.Contains(r.Remedy, "--restart lane-1") {
				t.Fatalf("the remedy: %q", r.Remedy)
			}
			c.kept(t, repo, l, head)
			holds(t, l.Worktree, "staged.txt", "staged\n")
			holds(t, dir, ReceiptFileName, `{"schema_version": 1, "run_id": "`)
			after, err := ReadState(repo.Root(), runID)
			if err != nil {
				t.Fatal(err)
			}
			if len(after.Record) != len(before.Record) || !after.Lanes[0].Awaits[0].Since.Equal(before.Lanes[0].Awaits[0].Since) {
				t.Fatalf("a refused restart writes nothing to the run: %+v", after.Lanes[0].Awaits)
			}

			if c.settle != nil {
				c.settle(t, repo, l)
			}
			now := headOf(repo, l)
			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("the same restart run again: %v", err)
			}
			if res.Aside.Head != now || headOf(repo, l) != now {
				t.Fatalf("it restarts from the lane's last commit %s: %+v", now, res.Aside)
			}
			if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, c.saved) || !strings.Contains(patch, "untracked") {
				t.Fatalf("the second save holds everything:\n%s", patch)
			}
			if status := repo.Git("-C", l.Worktree, "status", "--porcelain", "--untracked-files=all"); strings.TrimSpace(status) != "" {
				t.Fatalf("the worktree is clean at its last commit:\n%s", status)
			}
		})
	}
}

// TestATakeOverLooksAgainBeforeItResets: a take-over's restart meets the same
// refusal, says the lane was not restarted and names no step, and the restart
// its refusal names then saves everything.
func TestATakeOverLooksAgainBeforeItResets(t *testing.T) {
	repo, runID, l, dir, _ := deadLane(t)
	home, _ := stopWorld(t, false)
	driverGone(t, repo.Root(), runID, home)
	ran := atTheSecondLook(t, func() { writeIn(t, l.Worktree, "late.txt", "written late\n") })

	res, err := TakeRun(repo.Root(), runID, Options{stopHome: home})
	if !*ran || err == nil {
		t.Fatalf("the take-over is refused over a worktree that changed after its save: %v %+v", err, res)
	}
	r := mustRefusal(t, err)
	if r.Stage != StageResume || !strings.Contains(r.Reason, "lane-1 was not restarted") || !strings.Contains(r.Reason, "not what was saved") {
		t.Fatalf("the take-over says what it did not do: %v", err)
	}
	earlierCopy(t, r.Reason, runID)
	if res.Next != "" || len(res.Restarted) != 0 {
		t.Fatalf("it names no move and no restart: %+v", res)
	}
	holds(t, l.Worktree, "late.txt", "written late\n")
	editsIntact(t, repo, l)
	holds(t, dir, ReceiptFileName, `{"schema_version": 1, "run_id": "`)

	again, err := restartLane(repo.Root(), runID, "lane-1", "", Options{stopHome: home})
	if err != nil {
		t.Fatalf("the restart the refusal names: %v", err)
	}
	if !slices.Contains(again.Aside.Files, "late.txt") {
		t.Fatalf("it saves the late file too: %v", again.Aside.Files)
	}
}

// TestAStopLooksAgainBeforeItResets: a stop's save meets the same refusal,
// holds the lane and does not halt the run, and its next check saves
// everything.
func TestAStopLooksAgainBeforeItResets(t *testing.T) {
	repo, runID, l, dir, _ := deadLane(t)
	o, _, _ := stopped(t)
	later := time.Now().Add(3 * time.Hour)
	o.Now = func() time.Time { return later }
	ran := atTheSecondLook(t, func() { writeIn(t, l.Worktree, "late.txt", "written late\n") })

	wantStopRefusal(t, checkOnce(repo.Root(), runID, o))
	if !*ran {
		t.Fatal("the stop's save never reached its reset")
	}
	c := controlOf(t, repo.Root(), runID)
	if c.Stop == nil || c.Stop.HaltedAt != nil || c.Stop.Left[0].Settled || c.Stop.Left[0].Aside != "" {
		t.Fatalf("the lane is held and the run not halted: %+v", c.Stop)
	}
	note := c.Stop.Left[0].Note
	if !strings.Contains(note, "stay where they are") || !strings.Contains(note, "not what was saved") {
		t.Fatalf("the stop's account: %q", note)
	}
	earlierCopy(t, note, runID)
	holds(t, l.Worktree, "late.txt", "written late\n")
	editsIntact(t, repo, l)
	holds(t, dir, ReceiptFileName, `{"schema_version": 1, "run_id": "`)

	wantStopRefusal(t, checkOnce(repo.Root(), runID, o))
	c = controlOf(t, repo.Root(), runID)
	if c.Stop.HaltedAt == nil || c.Stop.Left[0].Aside == "" {
		t.Fatalf("the next check saves the lane and halts: %+v", c.Stop)
	}
	if patch := patchOf(t, repo, RestartAside{Path: c.Stop.Left[0].Aside}); !strings.Contains(patch, "written late") {
		t.Fatalf("the second save holds the late file:\n%s", patch)
	}
}

// TestARateLimitLooksAgainBeforeItResets: a rate limit's checkpoint keeps the
// await and the worktree, and says why.
func TestARateLimitLooksAgainBeforeItResets(t *testing.T) {
	f := newParFixture(t, "1. One\n", Options{})
	f.stepUntil(t, "the implementer is out", func(st State) bool { return len(st.Lanes) == 1 && st.Lanes[0].awaitsRole(RoleImplementer) })
	l := f.lane(t, "lane-1")
	a := f.await(t, "lane-1", RoleImplementer)
	writeIn(t, l.Worktree, "wip.txt", "at work\n")
	if err := os.WriteFile(f.abs(a.Receipt), []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	ran := atTheSecondLook(t, func() { writeIn(t, l.Worktree, "late.txt", "written late\n") })

	res, err := rateLimitWindow(f.repo.Root(), f.runID, "lane-1", a,
		&runner.Failure{Runner: runner.Claude, Reason: runner.ReasonRateLimited, Detail: "rejected"}, f.opts())
	if err != nil {
		t.Fatal(err)
	}
	if !*ran || res.RateLimit == nil || len(res.RateLimit.Checkpoints) != 1 {
		t.Fatalf("the checkpoint: %+v", res.RateLimit)
	}
	cp := res.RateLimit.Checkpoints[0]
	if cp.Aside != "" || !strings.Contains(cp.Kept, "not what was saved") {
		t.Fatalf("the checkpoint keeps the lane and says why: %+v", cp)
	}
	earlierCopy(t, cp.Kept, f.runID)
	holds(t, l.Worktree, "wip.txt", "at work\n")
	holds(t, l.Worktree, "late.txt", "written late\n")
	if got, err := os.ReadFile(f.abs(a.Receipt)); err != nil || string(got) != "half" {
		t.Fatalf("the partial receipt is still at its path: %q %v", got, err)
	}
	if kept := f.await(t, "lane-1", RoleImplementer); kept.Kept == "" {
		t.Fatalf("the await is kept for a restart: %+v", kept)
	}
}

// TestASaveAsideReadsThePartialReceiptAgain: a partial receipt that changes,
// goes, appears or cannot be read between the save and its removal refuses the
// restart with everything left as it is, and the same restart run again saves
// what stands there.
func TestASaveAsideReadsThePartialReceiptAgain(t *testing.T) {
	const first = `{"schema_version": 1, "run_id": "`
	cases := []struct {
		name string
		// none removes the dead agent's receipt before the restart.
		none bool
		// late acts on the receipt once the aside is written.
		late func(t *testing.T, path string)
		// kept fails unless what late did still stands.
		kept func(t *testing.T, path string)
		says string
		// saved is the receipt the second restart saves, "" for none.
		saved string
	}{
		{
			name: "changed during the save",
			late: func(t *testing.T, path string) { writeIn(t, filepath.Dir(path), ReceiptFileName, "finished late") },
			kept: func(t *testing.T, path string) { holds(t, filepath.Dir(path), ReceiptFileName, "finished late") },
			says: "not what was saved", saved: "finished late",
		},
		{
			// Left at the path it would be taken for the fresh agent's.
			name: "appears during the save",
			none: true,
			late: func(t *testing.T, path string) { writeIn(t, filepath.Dir(path), ReceiptFileName, "written late") },
			kept: func(t *testing.T, path string) { holds(t, filepath.Dir(path), ReceiptFileName, "written late") },
			says: "where none did", saved: "written late",
		},
		{
			name: "gone during the save",
			late: func(t *testing.T, path string) {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			},
			kept: func(t *testing.T, path string) {
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("nothing is put at the path: %v", err)
				}
			},
			says: "gone from there",
		},
		{
			name: "cannot be read again",
			late: func(t *testing.T, path string) {
				if os.Geteuid() == 0 {
					t.Skip("root reads any file")
				}
				if err := os.Chmod(path, 0); err != nil {
					t.Fatal(err)
				}
			},
			kept: func(t *testing.T, path string) {
				if err := os.Chmod(path, 0o600); err != nil {
					t.Fatalf("the unreadable receipt is still at its path: %v", err)
				}
				holds(t, filepath.Dir(path), ReceiptFileName, first)
			},
			says: "cannot be read", saved: first,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir, head := deadLane(t)
			path := filepath.Join(dir, ReceiptFileName)
			if c.none {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			ran := atTheSecondLook(t, func() { c.late(t, path) })

			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if !*ran {
				t.Fatalf("the save never reached its second look: %v", err)
			}
			if err == nil {
				t.Fatal("the restart passed over a receipt that changed after its save")
			}
			r := mustRefusal(t, err)
			if r.Stage != stageRestart || !strings.Contains(r.Reason, c.says) {
				t.Fatalf("the refusal says what differs (%q): %v", c.says, err)
			}
			earlierCopy(t, r.Reason, runID)
			c.kept(t, path)
			editsIntact(t, repo, l)
			if got := headOf(repo, l); got != head {
				t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
			}

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("the same restart run again: %v", err)
			}
			if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("no receipt waits at the fresh agent's path (%v)", err)
			}
			if c.saved == "" {
				if res.Aside.Receipt != "" {
					t.Fatalf("there was no receipt to save: %+v", res.Aside)
				}
				return
			}
			holds(t, filepath.Join(repo.Root(), filepath.FromSlash(res.Aside.Path)), ReceiptFileName, c.saved)
		})
	}
}

// TestAKeptValidatorsReturnIsReadAgain: a validator's partial return, saved
// with no reset, is looked at again before it is removed.
func TestAKeptValidatorsReturnIsReadAgain(t *testing.T) {
	f, limited, _, until := keptValidator(t)
	f.now = until
	path := f.abs(limited.Receipt)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# Review\n\nhalf"), 0o600); err != nil {
		t.Fatal(err)
	}
	ran := atTheSecondLook(t, func() {
		if err := os.WriteFile(path, []byte("# Review\n\nwhole"), 0o600); err != nil {
			t.Fatal(err)
		}
	})

	_, err := restartLane(f.repo.Root(), f.runID, "lane-1", "", f.opts())
	if !*ran {
		t.Fatalf("the save never reached its second look: %v", err)
	}
	if err == nil {
		t.Fatal("the restart passed over a return that changed after its save")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "not what was saved") {
		t.Fatalf("the refusal says what differs: %v", err)
	}
	earlierCopy(t, r.Reason, f.runID)
	if got, err := os.ReadFile(path); err != nil || string(got) != "# Review\n\nwhole" {
		t.Fatalf("the return is left at its path: %q %v", got, err)
	}
	if kept := f.await(t, "lane-1", RoleRuthless); kept.Kept == "" || !kept.Since.Equal(limited.Since) {
		t.Fatalf("a refused restart re-tells nothing: %+v", kept)
	}

	res, err := restartLane(f.repo.Root(), f.runID, "lane-1", "", f.opts())
	if err != nil {
		t.Fatalf("the same restart run again: %v", err)
	}
	holds(t, filepath.Join(f.repo.Root(), filepath.FromSlash(res.Aside.Path)), filepath.Base(limited.Receipt), "# Review\n\nwhole")
}

// sparseLane is a lane whose implementer committed a file in inside/ and one in
// outside/, the latter in two versions, in a worktree then narrowed to inside/
// (and the root's files), so outside/ is absent from the disk.
func sparseLane(t *testing.T) (*gittest.Repo, string, Lane, string) {
	t.Helper()
	repo, runID, l, dir := awaitingLane(t)
	laneCommitAt(t, repo, l, "inside/a.txt", "a\n")
	laneCommitAt(t, repo, l, "outside/b.txt", "b\nearlier\n")
	laneCommitAt(t, repo, l, "outside/b.txt", "b\n")
	repo.Git("-C", l.Worktree, "sparse-checkout", "set", "inside")
	// Narrowing sets a repository setting the run's first check did not see.
	if _, err := AcceptConfigChange(repo.Root(), runID, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(l.Worktree, "outside", "b.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("outside/ is off the disk in the sparse checkout (%v)", err)
	}
	return repo, runID, l, dir
}

// TestASparseLanesEditOutsideTheSetIsNotDropped: a change to a tracked file
// outside a sparse checkout's set, which git leaves out of what it stages,
// refuses the restart with nothing changed and the file named; widening the
// set, as the remedy says, lets the restart save it.
func TestASparseLanesEditOutsideTheSetIsNotDropped(t *testing.T) {
	repo, runID, l, dir := sparseLane(t)
	head := headOf(repo, l)
	writeIn(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
	writeIn(t, l.Worktree, "outside/b.txt", "b\nedited outside\n")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, dropping the edit outside the sparse set")
	}
	r := mustRefusal(t, err)
	if r.Stage != stageRestart || !strings.Contains(r.Reason, `"outside/b.txt"`) || strings.Contains(r.Reason, "inside/a.txt") {
		t.Fatalf("the refusal names the file the save cannot hold, and no other: %v", err)
	}
	if !strings.Contains(r.Remedy, "by hand") || !strings.Contains(r.Remedy, "sparse checkout") {
		t.Fatalf("the remedy: %q", r.Remedy)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
	holds(t, l.Worktree, "outside/b.txt", "b\nedited outside\n")
	if got := headOf(repo, l); got != head {
		t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
	}

	repo.Git("-C", l.Worktree, "sparse-checkout", "add", "outside")
	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatalf("with the set widened: %v", err)
	}
	if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, "edited inside") || !strings.Contains(patch, "edited outside") {
		t.Fatalf("both edits are saved:\n%s", patch)
	}
}

// TestASparseLanesEditsInsideTheSetAreSaved is a guard: with the files outside
// the set absent, and one there again unchanged, the edits inside are saved as
// before.
func TestASparseLanesEditsInsideTheSetAreSaved(t *testing.T) {
	for _, present := range []bool{false, true} {
		name := "outside absent"
		if present {
			name = "outside there unchanged"
		}
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := sparseLane(t)
			writeIn(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
			if present {
				writeIn(t, l.Worktree, "outside/b.txt", "b\n")
			}
			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(res.Aside.Files, []string{"inside/a.txt"}) {
				t.Fatalf("the edit inside is all that is saved: %v", res.Aside.Files)
			}
		})
	}
}

// TestAnIndexOrFilterDifferenceIsNoUnheldChange is a guard: a file taken out of
// the worktree's own index and a file a clean filter changes are read from the
// working tree as the staging reads it, so neither refuses a restart.
func TestAnIndexOrFilterDifferenceIsNoUnheldChange(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	personGlobalConfig(t)
	laneCommitAt(t, repo, l, ".gitattributes", "*.bin filter=fake\n")
	laneCommitAt(t, repo, l, "asset.bin", "REAL\n")
	laneCommitAt(t, repo, l, "cached.txt", "cached\n")
	writeIn(t, l.Worktree, "asset.bin", "REAL\nand more\n")
	repo.Git("-C", l.Worktree, "rm", "-q", "--cached", "--", "cached.txt")

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Aside.Files, []string{"asset.bin"}) {
		t.Fatalf("the filtered file's edit is all that is saved: %v", res.Aside.Files)
	}
}

// unheldIn stages the worktree at dir into a scratch index read from HEAD, as
// a snapshot does, and lists what the comparison finds left out.
func unheldIn(t *testing.T, dir string) []string {
	t.Helper()
	index := filepath.Join(t.TempDir(), "index")
	if _, err := pickGitIndex(dir, index, "read-tree", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := addAllGitIndex(dir, index); err != nil {
		t.Fatal(err)
	}
	paths, err := unstagedTracked(dir, index)
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// TestTheUnheldComparisonListsOnlyWhatTheStagingLeftOut: nothing in an ordinary
// checkout; nothing in a sparse one where only files inside the set changed,
// with the others absent or there unchanged, whatever the person's
// diff.autoRefreshIndex says; and the changed file outside the set.
func TestTheUnheldComparisonListsOnlyWhatTheStagingLeftOut(t *testing.T) {
	repo := gittest.NewRepo(t)
	personGlobalConfig(t)
	repo.Write(".gitattributes", "*.bin filter=fake\n")
	repo.Write("inside/a.txt", "a\n")
	repo.Write("inside/reverted.txt", "r\n")
	repo.Write("outside/b.txt", "b\n")
	repo.Write("outside/asset.bin", "PTR\n")
	repo.Write("cached.txt", "cached\n")
	repo.Commit("the tree")
	dir := repo.Root()
	none := func(when string) {
		t.Helper()
		if got := unheldIn(t, dir); len(got) != 0 {
			t.Fatalf("%s: nothing is left out of the staging, yet %q is listed", when, got)
		}
	}

	none("a clean ordinary checkout")
	writeIn(t, dir, "inside/a.txt", "a\nedited\n")
	writeIn(t, dir, "outside/asset.bin", "REAL\nedited\n")
	writeIn(t, dir, "new.txt", "new\n")
	writeIn(t, dir, "inside/reverted.txt", "staged then put back\n")
	repo.Git("add", "--", "inside/reverted.txt")
	writeIn(t, dir, "inside/reverted.txt", "r\n")
	repo.Git("rm", "-q", "--cached", "--", "cached.txt")
	if err := os.Remove(filepath.Join(dir, "outside", "b.txt")); err != nil {
		t.Fatal(err)
	}
	none("an ordinary checkout with work of every kind")

	repo.Git("reset", "-q", "--hard")
	repo.Git("clean", "-q", "-f", "-d")
	repo.Git("sparse-checkout", "set", "inside")
	writeIn(t, dir, "inside/a.txt", "a\nedited\n")
	none("a sparse checkout with the other files absent")

	writeIn(t, dir, "outside/b.txt", "b\n")
	writeIn(t, dir, "outside/asset.bin", "REAL\n")
	none("files outside the set there unchanged, one as its filter smudges it")
	cfg := filepath.Join(testHome(t), ".gitconfig")
	body, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, append(body, []byte("[diff]\n\tautoRefreshIndex = false\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	none("the same with diff.autoRefreshIndex false")

	writeIn(t, dir, "outside/b.txt", "b\nedited outside\n")
	if got := unheldIn(t, dir); !slices.Equal(got, []string{"outside/b.txt"}) {
		t.Fatalf("the changed file outside the set is listed, alone: %q", got)
	}
}

// TestUnheldChangesAreNamedBounded: the refusal's names are quoted and bounded
// in number and length.
func TestUnheldChangesAreNamedBounded(t *testing.T) {
	long := strings.Repeat("x", maxNamedShown+50)
	e := &unheldChanges{paths: []string{long, "a\nb", "c", "d", "e", "f", "g"}}
	said := e.Error()
	if !strings.Contains(said, "7 tracked file(s)") || !strings.Contains(said, "and 2 more") ||
		strings.Contains(said, "\n") || strings.Contains(said, strings.Repeat("x", maxNamedShown+1)) || strings.Contains(said, `"f"`) {
		t.Fatalf("the names are quoted and bounded: %s", said)
	}
}

// TestAChangeWhileItIsReadIsNotLaidOnASparseSet: in an ordinary checkout a
// file that changes between the staging and the comparison is named as changed
// while it was read, never as one a sparse checkout leaves out. The change is
// made as a real one can be: the person's clean filter on a later path writes
// one.txt during the staging, once.
func TestAChangeWhileItIsReadIsNotLaidOnASparseSet(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell filter")
	}
	repo, runID, l, dir, _ := deadLane(t)
	laneCommitAt(t, repo, l, ".gitattributes", "*.late filter=late\n")
	laneCommitAt(t, repo, l, "z.late", "z\n")
	once := filepath.Join(t.TempDir(), "once")
	writeIn(t, filepath.Dir(once), "once", "")
	cfg := filepath.Join(testHome(t), ".gitconfig")
	body := "[filter \"late\"]\n\tclean = \"if test -n \\\"$GIT_INDEX_FILE\\\" && test -f " + once +
		"; then rm " + once + "; echo written >> one.txt; fi; cat\"\n"
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if _, gone := os.Lstat(once); !errors.Is(gone, os.ErrNotExist) {
		t.Fatalf("the filter wrote during the staging (%v): %v", gone, err)
	}
	if err == nil {
		t.Fatal("the restart passed over a file that changed while it was read")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"one.txt"`) || !strings.Contains(r.Reason, "changed while they were read") || strings.Contains(err.Error(), "sparse") {
		t.Fatalf("the refusal names the cause: %v", err)
	}
	if !strings.Contains(r.Remedy, "still writes") {
		t.Fatalf("the remedy: %q", r.Remedy)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "one.txt", "one\nunstaged edit\nwritten\n")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with nothing writing, the same restart: %v", err)
	}
}

// stageOutsideAndTakeItOff leaves a change to outside/b.txt staged in a sparse
// lane's own index, with nothing of it on the disk.
func stageOutsideAndTakeItOff(t *testing.T, repo *gittest.Repo, l Lane) {
	t.Helper()
	writeIn(t, l.Worktree, "outside/b.txt", "b\nstaged outside\n")
	repo.Git("-C", l.Worktree, "add", "--sparse", "--", "outside/b.txt")
	repo.Git("-C", l.Worktree, "sparse-checkout", "reapply")
	if _, err := os.Lstat(filepath.Join(l.Worktree, "outside", "b.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("outside/b.txt is off the disk again (%v)", err)
	}
}

// TestASparseLanesStagedWorkOnNoDiskIsNotDropped: in a sparse lane a change
// only the lane's index holds refuses the restart with nothing changed and the
// file named, at the first read and at the second, and no remedy says to widen
// the set. For these, whose entries widening does take in, the restart over a
// widened set saves the change.
func TestASparseLanesStagedWorkOnNoDiskIsNotDropped(t *testing.T) {
	removeOutside := func(_ *testing.T, repo *gittest.Repo, l Lane) {
		repo.Git("-C", l.Worktree, "rm", "-q", "--sparse", "--", "outside/b.txt")
	}
	cases := []struct {
		name   string
		act    func(t *testing.T, repo *gittest.Repo, l Lane)
		during bool
		staged string
		saved  string
	}{
		{"added, then taken off the disk", stageOutsideAndTakeItOff, false, "M\toutside/b.txt", "staged outside"},
		{"removed", removeOutside, false, "D\toutside/b.txt", "deleted file mode"},
		{"staged during the save", stageOutsideAndTakeItOff, true, "M\toutside/b.txt", "staged outside"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir := sparseLane(t)
			head := headOf(repo, l)
			writeIn(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
			if c.during {
				atTheSecondLook(t, func() { c.act(t, repo, l) })
			} else {
				c.act(t, repo, l)
			}

			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err == nil {
				t.Fatal("the restart passed, dropping the change only the index holds")
			}
			r := mustRefusal(t, err)
			if !strings.Contains(r.Reason, "own index holds") || !strings.Contains(r.Reason, `"outside/b.txt"`) || strings.Contains(r.Reason, "inside/a.txt") {
				t.Fatalf("the refusal names the file only the index holds, and no other: %v", err)
			}
			if c.during {
				earlierCopy(t, r.Reason, runID)
			} else {
				noAside(t, dir)
				theTwoSteps(t, r.Remedy, l)
			}
			if strings.Contains(r.Remedy, "widen") {
				t.Fatalf("the remedy does not say to widen: %q", r.Remedy)
			}
			holds(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
			if got := repo.Git("-C", l.Worktree, "diff", "--cached", "--name-status"); got != c.staged {
				t.Fatalf("the index is left as it was: %q", got)
			}
			if got := headOf(repo, l); got != head {
				t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
			}

			repo.Git("-C", l.Worktree, "sparse-checkout", "add", "outside")
			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("with the set widened: %v", err)
			}
			if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, c.saved) || !strings.Contains(patch, "edited inside") {
				t.Fatalf("both changes are saved:\n%s", patch)
			}
		})
	}
}

// TestAStagedFileGoneFromTheDiskIsStillHarmless is a guard: in an ordinary
// checkout a file added and deleted again is nothing to keep, and in a sparse
// one a staged change whose file was then deleted inside the set is saved as
// that deletion.
func TestAStagedFileGoneFromTheDiskIsStillHarmless(t *testing.T) {
	t.Run("ordinary checkout", func(t *testing.T) {
		repo, runID, l, _, _ := deadLane(t)
		writeIn(t, l.Worktree, "brief.txt", "added\n")
		repo.Git("-C", l.Worktree, "add", "--", "brief.txt")
		if err := os.Remove(filepath.Join(l.Worktree, "brief.txt")); err != nil {
			t.Fatal(err)
		}
		res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(res.Aside.Files, "brief.txt") {
			t.Fatalf("there is nothing of it to save: %v", res.Aside.Files)
		}
	})
	t.Run("sparse, deleted inside the set", func(t *testing.T) {
		repo, runID, l, _ := sparseLane(t)
		writeIn(t, l.Worktree, "inside/a.txt", "a\nstaged\n")
		repo.Git("-C", l.Worktree, "add", "--", "inside/a.txt")
		if err := os.Remove(filepath.Join(l.Worktree, "inside", "a.txt")); err != nil {
			t.Fatal(err)
		}
		res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Aside.Files, []string{"inside/a.txt"}) {
			t.Fatalf("the deletion is saved: %v", res.Aside.Files)
		}
	})
}

// TestAnEarlierAwaitsAsideIsNamed: with two awaits kept, a second look refused
// at the second names the first's aside, which holds the return that has left
// its path, beside the second's own earlier copy, and the restart run again
// goes through.
func TestAnEarlierAwaitsAsideIsNamed(t *testing.T) {
	f, _, _, until := keptValidator(t)
	f.now = until
	f.rewrite(t, func(st *State) {
		for k := range st.Lanes[0].Awaits {
			st.Lanes[0].Awaits[k].Kept = "its partial return could not be saved aside"
		}
	})
	awaits := f.lane(t, "lane-1").Awaits
	if len(awaits) != 2 {
		t.Fatalf("the round has its two reviewers out: %+v", awaits)
	}
	first, second := awaits[0], awaits[1]
	half := func(a Await) string { return "the " + a.Role + "'s half" }
	for _, a := range awaits {
		if err := os.Remove(f.abs(a.Receipt)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f.abs(a.Receipt), []byte(half(a)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	old := beforeSecondLook
	t.Cleanup(func() { beforeSecondLook = old })
	beforeSecondLook = func() {
		if calls++; calls == 2 {
			if err := os.WriteFile(f.abs(second.Receipt), []byte("written late"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	_, err := restartLane(f.repo.Root(), f.runID, "lane-1", "", f.opts())
	if calls != 2 || err == nil {
		t.Fatalf("the restart is refused at the second await: %d %v", calls, err)
	}
	r := mustRefusal(t, err)
	asides := f.abs(RunRelDir + "/" + f.runID + "/lane-1/" + AsideDirName)
	// The line a refusal prints ends in what it wrote.
	wrote := r.Wrote
	entries, rerr := os.ReadDir(asides)
	if rerr != nil || len(entries) != 2 {
		t.Fatalf("both saves left their aside: %v %v", entries, rerr)
	}
	// asideHolding is the run-relative path of the aside holding a's half.
	asideHolding := func(a Await) string {
		for _, e := range entries {
			got, err := os.ReadFile(filepath.Join(asides, e.Name(), filepath.Base(a.Receipt)))
			if err == nil && string(got) == half(a) {
				return RunRelDir + "/" + f.runID + "/lane-1/" + AsideDirName + "/" + e.Name()
			}
		}
		return ""
	}
	held, own := asideHolding(first), asideHolding(second)
	if held == "" || !strings.Contains(r.Reason, held) || !strings.Contains(r.Reason, first.Role+"'s partial return") {
		t.Fatalf("the refusal names the first's aside (%s): %v", held, err)
	}
	if own == "" || !strings.Contains(r.Reason, own+" is an earlier copy") {
		t.Fatalf("the second's own aside is named (%s): %v", own, err)
	}
	if wrote != "wrote the aside at "+held+"; wrote the aside at "+own {
		t.Fatalf("the refusal says it wrote both asides: %q", wrote)
	}
	if _, err := os.Lstat(f.abs(first.Receipt)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the first's return has left its path (%v)", err)
	}

	beforeSecondLook = old
	if _, err := restartLane(f.repo.Root(), f.runID, "lane-1", "", f.opts()); err != nil {
		t.Fatalf("the restart run again: %v", err)
	}
	for _, a := range f.lane(t, "lane-1").Awaits {
		if a.Kept != "" || !a.Since.Equal(until) {
			t.Fatalf("both awaits are re-told: %+v", a)
		}
	}
}

// TestAfterEarlierAsidesNamesThemAndDropsNothingChanged: a refusal that comes
// after earlier saves names their asides and says it wrote them, before what it
// wrote itself, and its remedy no longer says that nothing was changed. With no
// earlier save it is returned as it is, and an error that is no refusal keeps
// its cause.
func TestAfterEarlierAsidesNamesThemAndDropsNothingChanged(t *testing.T) {
	refused := refuse(stageRestart, "", "lane-1", "the reason", "the remedy; nothing was changed")
	two := []earlierAside{{dir: "one", said: "one aside"}, {dir: "two", said: "another"}}
	r := mustRefusal(t, afterEarlierAsides(refused, two))
	if r.Reason != "the reason; one aside; another" || r.Remedy != "the remedy" || r.Wrote != "wrote the aside at one; wrote the aside at two" {
		t.Fatalf("the refusal: %q, %q, %q", r.Reason, r.Remedy, r.Wrote)
	}
	refused.Wrote = wroteAside("own")
	if r := mustRefusal(t, afterEarlierAsides(refused, two[:1])); r.Wrote != "wrote the aside at one; wrote the aside at own" {
		t.Fatalf("what it wrote itself stays: %q", r.Wrote)
	}
	if got := afterEarlierAsides(refused, nil); got != error(refused) {
		t.Fatalf("with no earlier save it is as it was: %v", got)
	}
	plain := errors.New("the disk is full")
	if got := afterEarlierAsides(plain, two[:1]); !errors.Is(got, plain) || !strings.Contains(got.Error(), "one aside") {
		t.Fatalf("an error keeps its cause and names the aside: %v", got)
	}
}

// TestARefusalAfterAnAsideSaysItWroteIt: a refused second look and a reset git
// cannot make both come after the aside is written, and each says so.
func TestARefusalAfterAnAsideSaysItWroteIt(t *testing.T) {
	cases := []struct {
		name string
		late func(t *testing.T, repo *gittest.Repo, l Lane)
		says string
	}{
		{"the second look", func(t *testing.T, _ *gittest.Repo, l Lane) {
			writeIn(t, l.Worktree, "late.txt", "written late\n")
		}, "not what was saved"},
		{"the failed reset", func(t *testing.T, repo *gittest.Repo, l Lane) {
			// A lock on the lane's index stops the reset and nothing before it.
			lock := repo.Git("-C", l.Worktree, "rev-parse", "--path-format=absolute", "--git-path", "index.lock")
			writeIn(t, filepath.Dir(lock), filepath.Base(lock), "")
		}, "git could not reset"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir, _ := deadLane(t)
			ran := atTheSecondLook(t, func() { c.late(t, repo, l) })

			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if !*ran || err == nil {
				t.Fatalf("the restart is refused after its save: %v", err)
			}
			r := mustRefusal(t, err)
			if !strings.Contains(r.Reason, c.says) {
				t.Fatalf("the refusal (%q): %v", c.says, err)
			}
			full, _ := asideOf(t, dir)
			at := RunRelDir + "/" + runID + "/lane-1/" + AsideDirName + "/" + filepath.Base(full)
			if r.Wrote != "wrote the aside at "+at {
				t.Fatalf("the refusal says it wrote the aside at %s: %q", at, r.Wrote)
			}
		})
	}
}

// foldsCase reports whether the disk holding dir takes two names that differ
// only in case for one file.
func foldsCase(t *testing.T, dir string) bool {
	t.Helper()
	writeIn(t, dir, "case-probe", "")
	defer os.Remove(filepath.Join(dir, "case-probe"))
	_, err := os.Lstat(filepath.Join(dir, "CASE-PROBE"))
	return err == nil
}

// commitTwoNames commits, on the lane's branch, two tracked files whose names
// differ only in case, through the index alone, so that any disk can hold them.
// The first reads "upper\n" and the second "lower\n"; neither is written out.
func commitTwoNames(t *testing.T, repo *gittest.Repo, l Lane, upper, lower string) {
	t.Helper()
	for rel, body := range map[string]string{upper: "upper\n", lower: "lower\n"} {
		from := filepath.Join(t.TempDir(), "blob")
		writeIn(t, filepath.Dir(from), "blob", body)
		blob := repo.Git("-C", l.Worktree, "hash-object", "-w", "--no-filters", from)
		repo.Git("-C", l.Worktree, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+rel)
	}
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: two names")
}

// TestTwoTrackedNamesForOneFileAreNotReadAsAChange: on a disk that ignores case
// two tracked names that differ only in case are one file. The restart passes,
// and an edit of that file is in the patch.
func TestTwoTrackedNamesForOneFileAreNotReadAsAChange(t *testing.T) {
	for _, edited := range []bool{false, true} {
		name := "untouched"
		if edited {
			name = "edited"
		}
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := awaitingLane(t)
			if !foldsCase(t, l.Worktree) {
				t.Skip("this disk keeps the two names apart")
			}
			commitTwoNames(t, repo, l, "Pair.txt", "pair.txt")
			body := "lower\n"
			if edited {
				body += "agent edit\n"
			}
			writeIn(t, l.Worktree, "pair.txt", body)

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("the two names are one file: %v", err)
			}
			if !edited {
				if len(res.Aside.Files) != 0 {
					t.Fatalf("nothing was uncommitted: %v", res.Aside.Files)
				}
				return
			}
			if patch := patchOf(t, repo, res.Aside); len(res.Aside.Files) != 1 || !strings.Contains(patch, "+agent edit") {
				t.Fatalf("the edit is saved: %v\n%s", res.Aside.Files, patch)
			}
		})
	}
}

// TestTwoFilesWhoseNamesDifferOnlyInCaseAreEachHeld: on a disk that keeps case
// apart they are two files, and an edit of one that git leaves out of what it
// stages, outside a sparse set, still refuses the restart.
func TestTwoFilesWhoseNamesDifferOnlyInCaseAreEachHeld(t *testing.T) {
	repo, runID, l, dir := sparseLane(t)
	if foldsCase(t, l.Worktree) {
		t.Skip("this disk takes the two names for one file")
	}
	commitTwoNames(t, repo, l, "outside/Two.txt", "outside/two.txt")
	writeIn(t, l.Worktree, "outside/Two.txt", "upper\n")
	writeIn(t, l.Worktree, "outside/two.txt", "lower\nagent edit\n")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, dropping the edit of the second file")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "does not hold the change") || !strings.Contains(r.Reason, `"outside/two.txt"`) {
		t.Fatalf("the refusal names the edited file: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "outside/two.txt", "lower\nagent edit\n")
}

// TestATwinReadThroughALinkIsNoTwin: with one of two directories that differ
// only in case replaced by a link to the other, git reads the file under the
// link as deleted, so it holds nothing for the edited one: the restart is
// refused and the edit stays.
func TestATwinReadThroughALinkIsNoTwin(t *testing.T) {
	repo, runID, l, dir := sparseLane(t)
	if foldsCase(t, l.Worktree) {
		t.Skip("this disk takes the two names for one directory")
	}
	laneCommitAt(t, repo, l, ".gitignore", "/outside/Dir\n")
	commitTwoNames(t, repo, l, "outside/Dir/f.txt", "outside/dir/f.txt")
	writeIn(t, l.Worktree, "outside/dir/f.txt", "lower\nagent edit\n")
	if err := os.Symlink("dir", filepath.Join(l.Worktree, "outside", "Dir")); err != nil {
		t.Fatal(err)
	}

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, dropping the edit outside the set")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "does not hold the change") || !strings.Contains(r.Reason, `"outside/dir/f.txt"`) {
		t.Fatalf("the refusal names the edited file: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "outside/dir/f.txt", "lower\nagent edit\n")
}

// TestAFilesTimeAloneDoesNotFailTheSecondLook: a file nobody wrote between the
// two looks, whose time moved from long past to long ahead, does not refuse the
// restart.
func TestAFilesTimeAloneDoesNotFailTheSecondLook(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	personGlobalConfig(t)
	laneCommitAt(t, repo, l, ".gitattributes", "*.bin filter=fake\n")
	laneCommitAt(t, repo, l, "asset.bin", "REAL\n")
	writeIn(t, l.Worktree, "asset.bin", "REAL\nand more\n")
	timed := func(year int) {
		when := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		if err := os.Chtimes(filepath.Join(l.Worktree, "asset.bin"), when, when); err != nil {
			t.Fatal(err)
		}
	}
	timed(2000)
	ran := atTheSecondLook(t, func() { timed(2100) })

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil || !*ran {
		t.Fatalf("nothing was written between the two looks: %v", err)
	}
	if !slices.Equal(res.Aside.Files, []string{"asset.bin"}) {
		t.Fatalf("the filtered file's edit is saved: %v", res.Aside.Files)
	}
}

// changingFilterLane is a lane holding kept.rnd, committed as it reads on the
// disk, under a clean filter in the person's global git config that answers
// differently at every run. write writes the file and sets its time long past,
// so that no look takes it for one just written.
func changingFilterLane(t *testing.T) (repo *gittest.Repo, runID string, l Lane, write func(body string)) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell filter")
	}
	repo, runID, l, _ = awaitingLane(t)
	laneCommitAt(t, repo, l, ".gitattributes", "*.rnd filter=rnd\n")
	laneCommitAt(t, repo, l, "kept.rnd", "kept\n")
	cfg := filepath.Join(testHome(t), ".gitconfig")
	writeIn(t, filepath.Dir(cfg), filepath.Base(cfg), "[filter \"rnd\"]\n\tclean = \"cat; head -c 8 /dev/urandom | od -An -tx1\"\n")
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	write = func(body string) {
		t.Helper()
		writeIn(t, l.Worktree, "kept.rnd", body)
		past := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
		if err := os.Chtimes(filepath.Join(l.Worktree, "kept.rnd"), past, past); err != nil {
			t.Fatal(err)
		}
	}
	return repo, runID, l, write
}

// TestAnUntouchedFileUnderAChangingFilterRestarts: such a filter stages a file
// nobody wrote under another blob id at each look. The file has not changed, so
// the restart passes.
func TestAnUntouchedFileUnderAChangingFilterRestarts(t *testing.T) {
	repo, runID, _, write := changingFilterLane(t)
	write("kept\n")
	ran := atTheSecondLook(t, func() {})

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil || !*ran {
		t.Fatalf("nobody wrote the file: %v", err)
	}
}

// TestAChangedFileUnderAChangingFilterIsRefused: a changed file under such a
// filter is staged under another blob id at each look, so the restart is
// refused with the file as it was, the known limit.
func TestAChangedFileUnderAChangingFilterIsRefused(t *testing.T) {
	repo, runID, l, write := changingFilterLane(t)
	write("changed\n")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, though the second look reads other content")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "not what was saved") || !strings.Contains(r.Remedy, "a clean filter that answers differently each time") {
		t.Fatalf("the refusal names the cause: %v", err)
	}
	holds(t, l.Worktree, "kept.rnd", "changed\n")
}

// TestAStagedPathTheDiskCannotAnswerForIsNamed: a staged name too long for the
// disk has nothing standing at it and is refused as one only the index holds,
// with its remedy. Any other failure to read what stands at a staged path
// refuses with the path quoted and not repeated in full.
func TestAStagedPathTheDiskCannotAnswerForIsNamed(t *testing.T) {
	stage := func(t *testing.T, repo *gittest.Repo, l Lane, rel string) {
		t.Helper()
		blob := repo.Git("-C", l.Worktree, "rev-parse", "HEAD:outside/b.txt")
		repo.Git("-C", l.Worktree, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+rel)
	}
	t.Run("a name too long", func(t *testing.T) {
		repo, runID, l, dir := sparseLane(t)
		// Its directory is on the disk, so the name itself is what cannot be
		// read, and git does not list it as deleted.
		stage(t, repo, l, "inside/"+strings.Repeat("x", 300))

		_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err == nil {
			t.Fatal("the restart passed, dropping what only the index holds")
		}
		r := mustRefusal(t, err)
		if !strings.Contains(r.Reason, "own index holds") || !strings.Contains(r.Reason, "inside/xxx") {
			t.Fatalf("the refusal names the path: %v", err)
		}
		noAside(t, dir)
		theTwoSteps(t, r.Remedy, l)
		repo.Git("-C", l.Worktree, "reset", "-q")
		if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
			t.Fatalf("with everything unstaged: %v", err)
		}
	})
	t.Run("a directory that cannot be searched", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root searches any directory")
		}
		repo, runID, l, dir := sparseLane(t)
		stage(t, repo, l, "outside/locked/f")
		locked := filepath.Join(l.Worktree, "outside", "locked")
		if err := os.MkdirAll(locked, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })

		_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err == nil {
			t.Fatal("the restart passed over a path it could not read")
		}
		r := mustRefusal(t, err)
		if !strings.Contains(r.Reason, `reading what stands at "outside/locked/f": permission denied`) || strings.Contains(r.Reason, locked) {
			t.Fatalf("the path is quoted and not repeated in full: %v", err)
		}
		noAside(t, dir)
	})
}

// theTwoSteps are the commands an index-only refusal's remedy names, the
// write-out and the unstaging of everything staged; it fails the test where the
// remedy names them not, does not name the lane's worktree to run them in, does
// not say it takes all of the staged changes, or says to widen the sparse set.
func theTwoSteps(t *testing.T, remedy string, l Lane) (write, unstage string) {
	t.Helper()
	parts := strings.Split(remedy, "`")
	if len(parts) < 5 || strings.Contains(remedy, "widen") {
		t.Fatalf("the remedy names two steps and no widening: %q", remedy)
	}
	write, unstage = parts[1], parts[3]
	if write != "git diff-index --cached -p --binary --no-ext-diff HEAD > <file>" || unstage != "git reset" {
		t.Fatalf("the two steps: %q, %q", write, unstage)
	}
	if !strings.Contains(remedy, "all of the lane's staged changes") {
		t.Fatalf("the remedy says the steps take everything staged: %q", remedy)
	}
	if where := "in the lane's worktree " + fsutil.RedactHome(l.Worktree) + ", "; !strings.Contains(remedy, where) {
		t.Fatalf("the remedy names where to run them (%q): %q", where, remedy)
	}
	return write, unstage
}

// TestASparseLanesStagedEditWithNoSparseMarkIsNotDropped: an edit staged
// outside the set by a git that leaves its entry unmarked reads as deleted on
// the disk, and is held by the index alone: the restart is refused with the
// path named. Carrying the remedy out, under a person's settings for how a
// diff is shown, keeps the edit, and the change staged inside the set with it,
// in one file and lets the restart run to its end.
func TestASparseLanesStagedEditWithNoSparseMarkIsNotDropped(t *testing.T) {
	cases := []struct {
		name  string
		stage func(t *testing.T, repo *gittest.Repo, l Lane)
		// line is what the written patch holds of the edit.
		line string
	}{
		{"applied to the index", func(t *testing.T, repo *gittest.Repo, l Lane) {
			patch := filepath.Join(t.TempDir(), "outside.patch")
			writeIn(t, filepath.Dir(patch), filepath.Base(patch),
				"diff --git a/outside/b.txt b/outside/b.txt\n--- a/outside/b.txt\n+++ b/outside/b.txt\n@@ -1 +1,2 @@\n b\n+applied\n")
			repo.Git("-C", l.Worktree, "apply", "--cached", patch)
		}, "+applied"},
		{"restored into the index", func(_ *testing.T, repo *gittest.Repo, l Lane) {
			repo.Git("-C", l.Worktree, "restore", "--staged", "--source=HEAD~1", "--", "outside")
		}, "+earlier"},
		{"added, then deleted", func(t *testing.T, repo *gittest.Repo, l Lane) {
			writeIn(t, l.Worktree, "outside/b.txt", "b\nstaged outside\n")
			repo.Git("-C", l.Worktree, "add", "--sparse", "--", "outside/b.txt")
			if err := os.Remove(filepath.Join(l.Worktree, "outside", "b.txt")); err != nil {
				t.Fatal(err)
			}
		}, "+staged outside"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir := sparseLane(t)
			head := headOf(repo, l)
			writeIn(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")
			writeIn(t, l.Worktree, "inside/m.txt", "staged inside\n")
			repo.Git("-C", l.Worktree, "add", "--", "inside/m.txt")
			c.stage(t, repo, l)
			if _, err := os.Lstat(filepath.Join(l.Worktree, "outside", "b.txt")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the edit is on no disk (%v)", err)
			}
			if mark := repo.Git("-C", l.Worktree, "ls-files", "-t", "--", "outside/b.txt"); mark != "H outside/b.txt" {
				t.Fatalf("the entry carries no sparse mark: %q", mark)
			}

			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err == nil {
				t.Fatal("the restart passed, dropping the edit only the index holds")
			}
			r := mustRefusal(t, err)
			if !strings.Contains(r.Reason, "own index holds") || !strings.Contains(r.Reason, `"outside/b.txt"`) {
				t.Fatalf("the refusal names the path: %v", err)
			}
			noAside(t, dir)
			if got := repo.Git("-C", l.Worktree, "diff", "--cached", "--name-status"); got != "A\tinside/m.txt\nM\toutside/b.txt" {
				t.Fatalf("the index is left as it was: %q", got)
			}
			if got := headOf(repo, l); got != head {
				t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
			}

			write, unstage := theTwoSteps(t, r.Remedy, l)
			attributes := filepath.Join(t.TempDir(), "attributes")
			writeIn(t, filepath.Dir(attributes), "attributes", "*.txt diff=up\n")
			// run is a command of the remedy, as a person with such settings runs
			// it.
			run := func(command string) string {
				args := []string{"-c", "color.diff=always", "-c", "diff.external=echo external-tool",
					"-c", "core.attributesFile=" + attributes, "-c", "diff.up.textconv=tr a-z A-Z <",
					"-c", "diff.noprefix=true", "-c", "diff.submodule=log", "-C", l.Worktree}
				return repo.Git(append(args, strings.Fields(strings.TrimPrefix(command, "git "))...)...)
			}
			saved := filepath.Join(t.TempDir(), "saved.patch")
			toFile, _ := strings.CutSuffix(write, " > <file>")
			writeIn(t, filepath.Dir(saved), "saved.patch", run(toFile)+"\n")
			run(unstage)
			if left := repo.Git("-C", l.Worktree, "diff", "--cached", "--name-only"); left != "" {
				t.Fatalf("the index equals the last commit: %q", left)
			}
			patch, err := os.ReadFile(saved)
			if err != nil || !strings.Contains(string(patch), c.line) || !strings.Contains(string(patch), "+staged inside") {
				t.Fatalf("the written patch holds the edit (%q) and the change staged beside it: %v\n%s", c.line, err, patch)
			}
			repo.Git("-C", l.Worktree, "apply", "--check", "--cached", saved)

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("with the edit unstaged: %v", err)
			}
			if !slices.Equal(res.Aside.Files, []string{"inside/a.txt", "inside/m.txt"}) {
				t.Fatalf("the work inside the set is saved: %v", res.Aside.Files)
			}
		})
	}
}

// TestASparseLanesStagedFileMovedOrDeletedIsNoIndexOnlyChange: in a sparse lane
// a new file staged and then deleted, or renamed, is ordinary work: the restart
// passes, and the new name is in the patch.
func TestASparseLanesStagedFileMovedOrDeletedIsNoIndexOnlyChange(t *testing.T) {
	for _, renamed := range []bool{false, true} {
		name := "staged, then deleted"
		if renamed {
			name = "staged, then renamed"
		}
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := sparseLane(t)
			writeIn(t, l.Worktree, "inside/n.txt", "new\n")
			repo.Git("-C", l.Worktree, "add", "--", "inside/n.txt")
			n := filepath.Join(l.Worktree, "inside", "n.txt")
			want := []string{"inside/a.txt"}
			if renamed {
				if err := os.Rename(n, filepath.Join(l.Worktree, "inside", "m.txt")); err != nil {
					t.Fatal(err)
				}
				want = append(want, "inside/m.txt")
			} else if err := os.Remove(n); err != nil {
				t.Fatal(err)
			}
			writeIn(t, l.Worktree, "inside/a.txt", "a\nedited inside\n")

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatalf("nothing would be lost: %v", err)
			}
			if !slices.Equal(res.Aside.Files, want) {
				t.Fatalf("the patch names what stands on the disk: %v, want %v", res.Aside.Files, want)
			}
			if patch := patchOf(t, repo, res.Aside); renamed && !strings.Contains(patch, "+new") {
				t.Fatalf("the new name is in the patch:\n%s", patch)
			}
		})
	}
}

// TestAReplacedBlobDoesNotTakeAFileOutOfThePatch: with a replace ref that reads
// the last commit's blob of a file as the one now on the disk, git finds no
// difference between the two, and the patch holds the change all the same.
func TestAReplacedBlobDoesNotTakeAFileOutOfThePatch(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommitAt(t, repo, l, "a.txt", "one\n")
	writeIn(t, l.Worktree, "a.txt", "two\n")
	writeIn(t, l.Worktree, "b.txt", "new\n")
	repo.Git("replace",
		repo.Git("-C", l.Worktree, "rev-parse", "HEAD:a.txt"),
		repo.Git("-C", l.Worktree, "hash-object", "-w", "a.txt"))

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatalf("the patch made without replace refs applies: %v", err)
	}
	if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, "-one\n+two\n") {
		t.Fatalf("the change to a.txt is in the patch:\n%s", patch)
	}
}

// TestALargeSparseSetStillNamesTheEditOutsideIt: a sparse checkout's absent
// files all read as deleted in the comparison, and with more of their names
// than pickGitIndex reads, the refusal still names the edit the save cannot
// hold and gives its remedy.
func TestALargeSparseSetStillNamesTheEditOutsideIt(t *testing.T) {
	repo, runID, l, dir := sparseLane(t)
	blob := repo.Git("-C", l.Worktree, "rev-parse", "HEAD:outside/b.txt")
	// 4500 names of 240 characters, over 1 MiB, as index entries alone.
	var entries strings.Builder
	for i := range 4500 {
		fmt.Fprintf(&entries, "100644 %s\toutside/%04d%s\n", blob, i, strings.Repeat("n", 236))
	}
	feed := exec.Command("git", "-C", l.Worktree, "update-index", "--index-info")
	feed.Env, feed.Stdin = repo.Env(), strings.NewReader(entries.String())
	if out, err := feed.CombinedOutput(); err != nil {
		t.Fatalf("adding the entries: %v\n%s", err, out)
	}
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "many names outside the set")
	repo.Git("-C", l.Worktree, "sparse-checkout", "reapply")
	writeIn(t, l.Worktree, "outside/b.txt", "b\nedited outside\n")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, dropping the edit outside the sparse set")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"outside/b.txt"`) || !strings.Contains(r.Remedy, "sparse checkout") {
		t.Fatalf("the refusal names the file and its remedy: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "outside/b.txt", "b\nedited outside\n")
}

// TestARestartLeavesASubmodulesOwnFiles: no snapshot holds what is uncommitted
// inside a submodule, so the restart's reset leaves it there, with
// submodule.recurse on in the repository's config too.
func TestARestartLeavesASubmodulesOwnFiles(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	sub := filepath.Join(l.Worktree, "sub")
	repo.Git("init", "-q", sub)
	writeIn(t, sub, "s.txt", "s\n")
	repo.Git("-C", sub, "add", "s.txt")
	repo.Git("-C", sub, "commit", "-q", "-m", "sub seed")
	writeIn(t, l.Worktree, ".gitmodules", "[submodule \"sub\"]\n\tpath = sub\n\turl = ./sub\n")
	repo.Git("-C", l.Worktree, "add", ".gitmodules", "sub")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "with a submodule")
	repo.Git("config", "submodule.sub.url", sub)
	repo.Git("config", "submodule.sub.active", "true")
	repo.Git("config", "submodule.recurse", "true")
	// The settings are ones the run's first check did not see.
	if _, err := AcceptConfigChange(repo.Root(), runID, Options{}); err != nil {
		t.Fatal(err)
	}
	writeIn(t, sub, "s.txt", "s\nunsaved work\n")
	writeIn(t, l.Worktree, "a.txt", "new\n")

	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	holds(t, sub, "s.txt", "s\nunsaved work\n")
}

// repoAt makes a git repository of its own at dir, holding one committed file,
// i.txt.
func repoAt(t *testing.T, repo *gittest.Repo, dir string) {
	t.Helper()
	repo.Git("init", "-q", dir)
	writeIn(t, dir, "i.txt", "i\n")
	repo.Git("-C", dir, "add", "i.txt")
	repo.Git("-C", dir, "commit", "-q", "-m", "inner")
}

// clearedFor takes away what stands at rel in the lane's worktree.
func clearedFor(t *testing.T, l Lane, rel string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(l.Worktree, rel)); err != nil {
		t.Fatal(err)
	}
}

// folderRefused restarts a lane in which what stands at rel, in the reset's
// way, holds what no patch does, and fails the test unless the restart is refused, naming each of
// named, with nothing saved or moved. It then follows the remedy: with the
// thing at rel moved out of the worktree the restart passes, what the last
// commit has there is back, and the thing is where it was moved to.
func folderRefused(t *testing.T, repo *gittest.Repo, runID string, l Lane, dir, rel string, named ...string) {
	t.Helper()
	head := headOf(repo, l)
	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, removing what only the folder held")
	}
	r := mustRefusal(t, err)
	for _, name := range named {
		if !strings.Contains(r.Reason, `"`+name+`"`) {
			t.Fatalf("the refusal names %s: %v", name, err)
		}
	}
	if r.Stage != stageRestart || !strings.HasPrefix(r.Remedy, "move it out of the lane's worktree ") ||
		!strings.Contains(r.Remedy, ", then run `abcd implement step --restart lane-1` again") {
		t.Fatalf("the refusal and its remedy: %v", err)
	}
	noAside(t, dir)
	if got := headOf(repo, l); got != head {
		t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(filepath.Join(l.Worktree, rel), moved); err != nil {
		t.Fatalf("what stood in the way is where it was: %v", err)
	}
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with it moved out: %v", err)
	}
	if changed := repo.Git("-C", l.Worktree, "diff", "--name-only", "HEAD"); changed != "" {
		t.Fatalf("what the last commit has at %s is back: %q", rel, changed)
	}
	if _, err := os.Lstat(moved); err != nil {
		t.Fatalf("it is where it was moved to: %v", err)
	}
}

// TestARepositoryInAFolderWhereAFileWasIsNotDropped: the staging records a git
// repository by its commit alone, and the reset removes a folder standing
// where a file or link was, so a restart over one is refused, one a
// .gitmodules in the worktree says to ignore included.
func TestARepositoryInAFolderWhereAFileWasIsNotDropped(t *testing.T) {
	for name, c := range map[string]struct {
		link, ignored bool
		inner         string
	}{
		"below where a file was":              {inner: "tool/inner"},
		"where a file was":                    {inner: "tool"},
		"below where a link was":              {link: true, inner: "tool/inner"},
		"below where a file was, set ignored": {ignored: true, inner: "tool/inner"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			if c.link {
				if err := os.Symlink("elsewhere", filepath.Join(l.Worktree, "tool")); err != nil {
					t.Skipf("no symbolic links: %v", err)
				}
				repo.Git("-C", l.Worktree, "add", "tool")
				repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: a link")
			} else {
				laneCommitAt(t, repo, l, "tool", "tool\n")
			}
			clearedFor(t, l, "tool")
			repoAt(t, repo, filepath.Join(l.Worktree, filepath.FromSlash(c.inner)))
			if c.ignored {
				writeIn(t, l.Worktree, ".gitmodules", "[submodule \"inner\"]\n\tpath = "+c.inner+"\n\turl = ./inner\n\tignore = all\n")
			}
			folderRefused(t, repo, runID, l, dir, "tool", c.inner)
		})
	}
}

// TestIgnoredFilesInAFolderWhereAFileWasAreNotDropped: no patch holds a file
// git ignores, and the reset removes a folder standing where a file was, so a
// restart over one is refused, under the repository's ignore files and the
// person's own, and where the disk takes the folder for a name in another
// case.
func TestIgnoredFilesInAFolderWhereAFileWasAreNotDropped(t *testing.T) {
	t.Run("beside new files", func(t *testing.T) {
		repo, runID, l, dir := awaitingLane(t)
		laneCommitAt(t, repo, l, ".gitignore", "*.log\n")
		laneCommitAt(t, repo, l, "tool", "tool\n")
		clearedFor(t, l, "tool")
		writeIn(t, l.Worktree, "tool/new.txt", "new\n")
		writeIn(t, l.Worktree, "tool/sub/run.log", "log\n")
		writeIn(t, l.Worktree, "tool/run.log", "log\n")
		folderRefused(t, repo, runID, l, dir, "tool", "tool/run.log", "tool/sub/run.log")
	})
	t.Run("alone, under the person's ignore file", func(t *testing.T) {
		repo, runID, l, dir := awaitingLane(t)
		personGlobalConfig(t)
		laneCommitAt(t, repo, l, "tool", "tool\n")
		clearedFor(t, l, "tool")
		writeIn(t, l.Worktree, "tool/run.scratch", "scratch\n")
		folderRefused(t, repo, runID, l, dir, "tool", "tool/run.scratch")
	})
	t.Run("in another case", func(t *testing.T) {
		repo, runID, l, dir := awaitingLane(t)
		if !foldsCase(t, l.Worktree) {
			t.Skip("the disk keeps names of different case apart")
		}
		laneCommitAt(t, repo, l, ".gitignore", "*.log\n")
		laneCommitAt(t, repo, l, "Tool", "tool\n")
		clearedFor(t, l, "Tool")
		writeIn(t, l.Worktree, "tool/run.log", "log\n")
		writeIn(t, l.Worktree, "tool/new.txt", "new\n")
		repoAt(t, repo, filepath.Join(l.Worktree, "tool", "inner"))
		folderRefused(t, repo, runID, l, dir, "tool", "tool/inner", "tool/run.log")
	})
}

// submoduleAt commits, on the lane's branch, a submodule at rel.
func submoduleAt(t *testing.T, repo *gittest.Repo, l Lane, rel string) {
	t.Helper()
	repoAt(t, repo, filepath.Join(l.Worktree, filepath.FromSlash(rel)))
	repo.Git("-C", l.Worktree, "-c", "advice.addEmbeddedRepo=false", "add", "--", rel)
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: submodule "+rel)
}

// TestAnIgnoredFileWhereAFolderWasIsNotDropped: no patch holds a file or link
// git ignores, and the reset writes a folder of the last commit over one, so a
// restart over it is refused, where the folder held files or a submodule, and
// where the disk takes the file for the folder's name in another case.
func TestAnIgnoredFileWhereAFolderWasIsNotDropped(t *testing.T) {
	for name, c := range map[string]struct {
		tracked   string
		submodule bool
		link      bool
	}{
		"a file":            {tracked: "dir/a.txt"},
		"a link":            {tracked: "dir/a.txt", link: true},
		"above a submodule": {tracked: "dir/sm", submodule: true},
		"in another case":   {tracked: "Dir/sub/a.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			top, _, _ := strings.Cut(c.tracked, "/")
			if top != "dir" && !foldsCase(t, l.Worktree) {
				t.Skip("the disk keeps names of different case apart")
			}
			if c.submodule {
				submoduleAt(t, repo, l, c.tracked)
			} else {
				laneCommitAt(t, repo, l, c.tracked, "a\n")
			}
			laneCommitAt(t, repo, l, ".gitignore", "/dir\n")
			clearedFor(t, l, top)
			if c.link {
				if err := os.Symlink("elsewhere", filepath.Join(l.Worktree, "dir")); err != nil {
					t.Skipf("no symbolic links: %v", err)
				}
			} else {
				writeIn(t, l.Worktree, "dir", "only here\n")
			}
			folderRefused(t, repo, runID, l, dir, "dir", "dir")
		})
	}
}

// TestAnIgnoredOuterFolderDoesNotHideWhatIsInTheWay: a file tracked in a folder
// that .gitignore names, with nothing else tracked there, turned into a folder
// with work in it, and a folder there turned into a file, are each refused by
// the name of what no patch holds.
func TestAnIgnoredOuterFolderDoesNotHideWhatIsInTheWay(t *testing.T) {
	for name, c := range map[string]struct{ tracked, rel, written string }{
		"a folder where a file was": {"x/tool", "x/tool", "x/tool/work.txt"},
		"a file where a folder was": {"x/dir/a.txt", "x/dir", "x/dir"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			laneCommitAt(t, repo, l, c.tracked, "one\n")
			laneCommitAt(t, repo, l, ".gitignore", "x/\n")
			clearedFor(t, l, c.rel)
			writeIn(t, l.Worktree, c.written, "work\n")
			folderRefused(t, repo, runID, l, dir, c.rel, c.written)
		})
	}
}

// TestAnIgnoredListTooLongToReadStillNamesWhereToLook: where git ignores more
// names in the way than the listing reads, the restart is refused naming what
// was asked about.
func TestAnIgnoredListTooLongToReadStillNamesWhereToLook(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommitAt(t, repo, l, ".gitignore", "*.log\n")
	laneCommitAt(t, repo, l, "tool", "tool\n")
	clearedFor(t, l, "tool")
	// 4500 names of 240 characters, over 1 MiB.
	for i := range 4500 {
		writeIn(t, l.Worktree, fmt.Sprintf("tool/%04d%s.log", i, strings.Repeat("n", 232)), "")
	}

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, removing what only the folder held")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `listing what git ignores at "tool"`) || !strings.Contains(r.Reason, "more than") {
		t.Fatalf("the refusal names where to look: %v", err)
	}
	if !strings.HasPrefix(r.Remedy, "move those paths out of the lane's worktree ") {
		t.Fatalf("the remedy says to move them out: %v", err)
	}
	noAside(t, dir)
	if err := os.Rename(filepath.Join(l.Worktree, "tool"), filepath.Join(t.TempDir(), "tool")); err != nil {
		t.Fatal(err)
	}
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with them moved out: %v", err)
	}
	holds(t, l.Worktree, "tool", "tool\n")
}

// TestAnIgnoredFileWrittenBeforeTheResetIsNotDropped: the second look refuses
// an ignored file that appears, after the save, in a folder the reset removes.
func TestAnIgnoredFileWrittenBeforeTheResetIsNotDropped(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommitAt(t, repo, l, ".gitignore", "*.log\n")
	laneCommitAt(t, repo, l, "tool", "tool\n")
	clearedFor(t, l, "tool")
	writeIn(t, l.Worktree, "tool/new.txt", "new\n")
	ran := atTheSecondLook(t, func() { writeIn(t, l.Worktree, "tool/run.log", "log\n") })

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil || !*ran {
		t.Fatalf("the restart passed, removing the file: %v", err)
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"tool/run.log"`) {
		t.Fatalf("the refusal names the file: %v", err)
	}
	earlierCopy(t, r.Reason, runID)
	holds(t, l.Worktree, "tool/run.log", "log\n")
}

// TestAReplacementTheAsideHoldsStillRestarts is a guard: a new repository where
// nothing was tracked, which stays on the disk, and, all held in the patch, a
// tracked folder turned into a repository, into a new file and into a link, a
// tracked file turned into a folder of new files, with an ignored file outside
// it, a submodule turned into an ignored file, and a tracked file turned into
// an empty folder git ignores, restart.
func TestAReplacementTheAsideHoldsStillRestarts(t *testing.T) {
	restarted := func(t *testing.T, repo *gittest.Repo, runID string) RestartAside {
		t.Helper()
		res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err != nil {
			t.Fatalf("nothing would be lost: %v", err)
		}
		return res.Aside
	}
	t.Run("a new repository", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		repoAt(t, repo, filepath.Join(l.Worktree, "fresh"))
		restarted(t, repo, runID)
		holds(t, l.Worktree, "fresh/i.txt", "i\n")
	})
	t.Run("a folder turned into a repository", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		laneCommitAt(t, repo, l, "pkg/f", "f\n")
		writeIn(t, l.Worktree, "pkg/f", "edited\n")
		repo.Git("init", "-q", filepath.Join(l.Worktree, "pkg"))
		if patch := patchOf(t, repo, restarted(t, repo, runID)); !strings.Contains(patch, "+edited") {
			t.Fatalf("the folder's file is in the patch:\n%s", patch)
		}
	})
	t.Run("a file turned into a folder", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		laneCommitAt(t, repo, l, ".gitignore", "*.log\n")
		laneCommitAt(t, repo, l, "tool", "tool\n")
		writeIn(t, l.Worktree, "other.log", "log\n")
		clearedFor(t, l, "tool")
		writeIn(t, l.Worktree, "tool/one", "first\n")
		writeIn(t, l.Worktree, "tool/sub/two", "second\n")
		patch := patchOf(t, repo, restarted(t, repo, runID))
		if !strings.Contains(patch, "+first") || !strings.Contains(patch, "+second") {
			t.Fatalf("the folder's files are in the patch:\n%s", patch)
		}
		holds(t, l.Worktree, "tool", "tool\n")
		holds(t, l.Worktree, "other.log", "log\n")
	})
	for name, c := range map[string]struct {
		link bool
		want string
	}{"a folder turned into a file": {want: "+new"}, "a folder turned into a link": {link: true, want: "+elsewhere"}} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := awaitingLane(t)
			laneCommitAt(t, repo, l, "dir/a.txt", "a\n")
			clearedFor(t, l, "dir")
			if c.link {
				if err := os.Symlink("elsewhere", filepath.Join(l.Worktree, "dir")); err != nil {
					t.Skipf("no symbolic links: %v", err)
				}
			} else {
				writeIn(t, l.Worktree, "dir", "new\n")
			}
			if patch := patchOf(t, repo, restarted(t, repo, runID)); !strings.Contains(patch, c.want) {
				t.Fatalf("what stands in the folder's place is in the patch:\n%s", patch)
			}
			holds(t, l.Worktree, "dir/a.txt", "a\n")
		})
	}
	t.Run("a submodule turned into an ignored file", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		submoduleAt(t, repo, l, "dir/sm")
		laneCommitAt(t, repo, l, ".gitignore", "/dir/sm\n")
		clearedFor(t, l, "dir/sm")
		writeIn(t, l.Worktree, "dir/sm", "only here\n")
		if patch := patchOf(t, repo, restarted(t, repo, runID)); !strings.Contains(patch, "+only here") {
			t.Fatalf("the file at the submodule's path is in the patch:\n%s", patch)
		}
	})
	t.Run("a file turned into an ignored, empty folder", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		laneCommitAt(t, repo, l, "tool", "tool\n")
		laneCommitAt(t, repo, l, ".gitignore", "tool/\n")
		clearedFor(t, l, "tool")
		if err := os.MkdirAll(filepath.Join(l.Worktree, "tool", "deeper"), 0o700); err != nil {
			t.Fatal(err)
		}
		restarted(t, repo, runID)
		holds(t, l.Worktree, "tool", "tool\n")
	})
}

// TestAReplacedCommitDoesNotStandForTheLanesOwn: with a replace ref that reads
// the lane's last commit as the one before it, the aside still names what
// differs from the last commit itself.
func TestAReplacedCommitDoesNotStandForTheLanesOwn(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommitAt(t, repo, l, "a.txt", "one\n")
	laneCommitAt(t, repo, l, "a.txt", "other\n")
	repo.Git("-C", l.Worktree, "replace", "HEAD", "HEAD~1")
	writeIn(t, l.Worktree, "b.txt", "new\n")

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Aside.Files, []string{"b.txt"}) {
		t.Fatalf("the uncommitted work is b.txt alone: %v", res.Aside.Files)
	}
}

// ignoringLogs commits, on the lane's branch, a .gitignore that ignores *.log
// beside the local tier.
func ignoringLogs(t *testing.T, repo *gittest.Repo, l Lane) {
	t.Helper()
	laneCommitAt(t, repo, l, ".gitignore", ".abcd/.work.local/\n*.log\n")
}

// TestAFileStagedThoughGitIgnoresItIsSaved: a file git ignores that the agent
// staged by hand is in the lane's index, so the reset deletes it; the patch
// holds what the disk has of it, and nothing else below an ignored folder. The
// lane's own index is not written by the save.
func TestAFileStagedThoughGitIgnoresItIsSaved(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	ignoringLogs(t, repo, l)
	writeIn(t, l.Worktree, "f.log", "forced\n")
	writeIn(t, l.Worktree, "d.log/inner/h.txt", "inner\n")
	writeIn(t, l.Worktree, "d.log/inner/i.txt", "left\n")
	repo.Git("-C", l.Worktree, "add", "-f", "--", "f.log", "d.log/inner/h.txt")
	writeIn(t, l.Worktree, "f.log", "forced, then edited\n")
	before := repo.Git("-C", l.Worktree, "ls-files", "--stage")
	var during string
	ran := atTheSecondLook(t, func() { during = repo.Git("-C", l.Worktree, "ls-files", "--stage") })

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil || !*ran {
		t.Fatalf("the restart: %v", err)
	}
	if during != before {
		t.Fatalf("the save wrote the lane's own index:\n%s\nwas\n%s", during, before)
	}
	if want := []string{"d.log/inner/h.txt", "f.log"}; !slices.Equal(res.Aside.Files, want) {
		t.Fatalf("the aside holds %q, want %q", res.Aside.Files, want)
	}
	patch := patchOf(t, repo, res.Aside)
	if !strings.Contains(patch, "+forced, then edited\n") || !strings.Contains(patch, "+inner\n") || strings.Contains(patch, "+left\n") {
		t.Fatalf("the patch holds the two staged files as the disk has them, and no other:\n%s", patch)
	}
	holds(t, l.Worktree, "d.log/inner/i.txt", "left\n")
}

// TestAStagedIgnoredFileIsReadAsThePersonsSettingsReadIt: the file is one the
// person's global ignore names, and what is staged of it is the blob their git
// would store.
func TestAStagedIgnoredFileIsReadAsThePersonsSettingsReadIt(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	personGlobalConfig(t)
	laneCommitAt(t, repo, l, ".gitattributes", "*.scratch filter=fake\n")
	writeIn(t, l.Worktree, "x.scratch", "REAL\n")
	repo.Git("-C", l.Worktree, "add", "-f", "--", "x.scratch")
	stored := filepath.Join(t.TempDir(), "stored")
	writeIn(t, filepath.Dir(stored), "stored", "PTR\n")
	want := repo.Git("hash-object", "--no-filters", stored)

	_, _, staged, err := snapshot(l.Worktree, repo.Git("-C", l.Worktree, "rev-parse", "HEAD"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(staged, want) || !strings.Contains(staged, "x.scratch") {
		t.Fatalf("the staged entries %q do not hold x.scratch as the blob %s", staged, want)
	}
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	notThere(t, l.Worktree, "x.scratch")
}

// TestAStagedIgnoredFileInTheResetsWayIsSaved: a folder stands where the last
// commit has a file, and what git ignores in it was staged by hand, so the
// patch holds it and nothing stands in the reset's way.
func TestAStagedIgnoredFileInTheResetsWayIsSaved(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	ignoringLogs(t, repo, l)
	laneCommitAt(t, repo, l, "tool", "tool\n")
	clearedFor(t, l, "tool")
	writeIn(t, l.Worktree, "tool/run.log", "a log\n")
	repo.Git("-C", l.Worktree, "add", "-f", "--", "tool/run.log")

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, "+a log\n") {
		t.Fatalf("the patch holds the staged file:\n%s", patch)
	}
	holds(t, l.Worktree, "tool", "tool\n")
}

// TestAStagedIgnoredEntryWithNothingToReadPassesTheRestart: a file staged by
// hand and then deleted, one replaced by a folder, and one whose folder is now
// a link have no file to stage at that name.
func TestAStagedIgnoredEntryWithNothingToReadPassesTheRestart(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	ignoringLogs(t, repo, l)
	writeIn(t, l.Worktree, "gone.log", "gone\n")
	writeIn(t, l.Worktree, "turned.log", "turned\n")
	writeIn(t, l.Worktree, "pkg/in.log", "in\n")
	repo.Git("-C", l.Worktree, "add", "-f", "--", "gone.log", "turned.log", "pkg/in.log")
	clearedFor(t, l, "gone.log")
	clearedFor(t, l, "turned.log")
	writeIn(t, l.Worktree, "turned.log/kept.log", "kept\n")
	clearedFor(t, l, "pkg")
	writeIn(t, l.Worktree, "else.log/in.log", "elsewhere\n")
	if err := os.Symlink("else.log", filepath.Join(l.Worktree, "pkg")); err != nil {
		t.Skip("no links here:", err)
	}

	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	holds(t, l.Worktree, "else.log/in.log", "elsewhere\n")
}

// TestFilesStagedInAFolderThatBecameARepositoryAreNamed: the staging holds the
// folder as one entry, so the staged file is in no patch and the reset would
// delete it. The restart is refused naming it, and passes once the repository
// is moved out of the worktree.
func TestFilesStagedInAFolderThatBecameARepositoryAreNamed(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	writeIn(t, l.Worktree, "pkg/f.txt", "staged\n")
	repo.Git("-C", l.Worktree, "add", "--", "pkg/f.txt")
	repoAt(t, repo, filepath.Join(l.Worktree, "pkg"))

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, deleting the staged file")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"pkg/f.txt"`) || !strings.Contains(r.Reason, "a git repository of its own now") ||
		!strings.HasPrefix(r.Remedy, "move that folder out of the lane's worktree ") {
		t.Fatalf("the refusal names the staged file and the way on: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "pkg/f.txt", "staged\n")

	out := filepath.Join(t.TempDir(), "pkg")
	if err := os.Rename(filepath.Join(l.Worktree, "pkg"), out); err != nil {
		t.Fatal(err)
	}
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with the repository moved out: %v", err)
	}
	holds(t, out, "f.txt", "staged\n")
}

// TestFilesStagedInASubmoduleMadeAFolderAreNamed: the lane's last commit has a
// submodule, which the staging holds as one entry though an ordinary folder
// stands there now. The restart is refused naming the files staged in it, and
// passes once the folder is moved out of the worktree.
func TestFilesStagedInASubmoduleMadeAFolderAreNamed(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	submoduleAt(t, repo, l, "sub")
	clearedFor(t, l, "sub/.git")
	writeIn(t, l.Worktree, "sub/new.txt", "staged\n")
	repo.Git("-C", l.Worktree, "rm", "-r", "-q", "--cached", "--", "sub")
	repo.Git("-C", l.Worktree, "add", "--", "sub/i.txt", "sub/new.txt")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, deleting the staged files")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"sub/new.txt"`) || !strings.Contains(r.Reason, "a submodule of the last commit") ||
		!strings.HasPrefix(r.Remedy, "move that folder out of the lane's worktree ") {
		t.Fatalf("the refusal names the staged files and the way on: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "sub/new.txt", "staged\n")

	out := filepath.Join(t.TempDir(), "sub")
	if err := os.Rename(filepath.Join(l.Worktree, "sub"), out); err != nil {
		t.Fatal(err)
	}
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with the folder moved out: %v", err)
	}
	holds(t, out, "new.txt", "staged\n")
}

// stageOutside puts into the lane's index the name "/etc/x", which is no path
// inside its worktree, with a file standing at etc/x there. git writes no such
// name itself, so an entry that sorts in the same place is renamed in the index
// file and the file summed again.
func stageOutside(t *testing.T, repo *gittest.Repo, l Lane) {
	t.Helper()
	writeIn(t, l.Worktree, "etc/x", "x\n")
	blob := strings.TrimSpace(repo.Git("-C", l.Worktree, "hash-object", "-w", "--", "etc/x"))
	repo.Git("-C", l.Worktree, "update-index", "--add", "--cacheinfo", "100644,"+blob+",0etc/x")
	index := strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "--path-format=absolute", "--git-path", "index"))
	data, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < sha1.Size || bytes.Count(data, []byte("0etc/x")) != 1 {
		t.Fatalf("the index at %s does not hold the entry to rename once", index)
	}
	body := bytes.Replace(data[:len(data)-sha1.Size], []byte("0etc/x"), []byte("/etc/x"), 1)
	sum := sha1.Sum(body)
	if err := os.WriteFile(index, append(body, sum[:]...), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestANameOutsideTheWorktreeIsRefusedByName: the lane's index holds a name
// that is no path inside its worktree. The restart is refused naming it,
// without delay, with nothing changed, and passes once the index is reset.
func TestANameOutsideTheWorktreeIsRefusedByName(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	stageOutside(t, repo, l)
	listed := repo.Git("-C", l.Worktree, "ls-files", "-z")
	if !strings.Contains(listed, "/etc/x\x00") {
		t.Fatalf("git does not list the name: %q", listed)
	}

	answer := make(chan error, 1)
	go func() {
		_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		answer <- err
	}()
	var err error
	select {
	case err = <-answer:
	case <-time.After(2 * time.Minute):
		t.Fatal("the restart gave no answer within two minutes")
	}
	if err == nil {
		t.Fatal("the restart passed over the name")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"/etc/x"`) || !strings.Contains(r.Reason, "no path inside its worktree") ||
		!strings.HasPrefix(r.Remedy, "run `git reset` in the lane's worktree ") {
		t.Fatalf("the refusal names it and the way on: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "etc/x", "x\n")
	if now := repo.Git("-C", l.Worktree, "ls-files", "-z"); now != listed {
		t.Fatalf("the lane's index is left as it was: %q, was %q", now, listed)
	}

	repo.Git("-C", l.Worktree, "reset", "-q")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with the index reset: %v", err)
	}
}

// TestTheFoldersAboveANameAreReadWithoutDelay: the folders above a name are
// read against what the staging holds, and every name is answered, one that
// starts at the root or leaves the worktree included.
func TestTheFoldersAboveANameAreReadWithoutDelay(t *testing.T) {
	held := map[string]bool{"a": true}
	for p, want := range map[string]bool{
		"a/b": true, "a/b/c": true, "a": false, "b/c": false, "/etc/x": false, "../x": false,
	} {
		answer := make(chan bool, 1)
		go func() { answer <- belowEntry(held, p) }()
		select {
		case got := <-answer:
			if got != want {
				t.Errorf("belowEntry(%q) = %v, want %v", p, got, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%q was not answered within ten seconds", p)
		}
	}
}

// TestACaseOnlyRenameIsNotStagedTwice: on a disk that ignores case, a file the
// agent renamed in case alone is one file, which the staging holds under the
// old name, so the lane index's new name adds no second one.
func TestACaseOnlyRenameIsNotStagedTwice(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	if !foldsCase(t, l.Worktree) {
		t.Skip("the disk keeps case apart")
	}
	laneCommitAt(t, repo, l, "name.txt", "one\n")
	repo.Git("-C", l.Worktree, "mv", "name.txt", "Name.txt")
	writeIn(t, l.Worktree, "Name.txt", "one\ntwo\n")

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"name.txt"}; !slices.Equal(res.Aside.Files, want) {
		t.Fatalf("the aside holds %q, want %q", res.Aside.Files, want)
	}
}

// TestAListingThatFailedIsNotTakenForOneTooLong: git failing in words that
// sound like the bound is that failure, which keeps the general remedy.
func TestAListingThatFailedIsNotTakenForOneTooLong(t *testing.T) {
	_, _, l, _ := awaitingLane(t)
	writeIn(t, l.Worktree, "tool/x", "")
	// git names the index it cannot read, so its words are the bound's.
	index := filepath.Join(t.TempDir(), "wrote more than 1048576 bytes")
	if err := os.Mkdir(index, 0o700); err != nil {
		t.Fatal(err)
	}

	_, err := inTheWay(l.Worktree, index, ":100644 000000 a b D\x00tool\x00")
	var unlisted *inTheWayUnlisted
	if err == nil || !strings.Contains(err.Error(), "wrote more than") || errors.As(err, &unlisted) {
		t.Fatalf("git's own failure: %v", err)
	}
}

// appendRules adds rules to the lane's .gitignore and does not commit them.
func appendRules(t *testing.T, l Lane, rules string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(l.Worktree, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	writeIn(t, l.Worktree, ".gitignore", string(data)+rules)
}

// notThere fails the test unless nothing stands at rel under dir.
func notThere(t *testing.T, dir, rel string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s is still there (%v)", rel, err)
	}
}

// TestARestartLeavesOnDiskWhatAnIgnoreRuleCovers: a file that a rule of the
// gone agent's, or of the last commit, ignores stays on the disk: one under an
// uncommitted rule is in no patch, and one an uncommitted change stopped
// ignoring is in the patch and ignored again after the reset.
func TestARestartLeavesOnDiskWhatAnIgnoreRuleCovers(t *testing.T) {
	cases := []struct {
		name  string
		agent func(t *testing.T, l Lane)
		stays []string
		saved bool
	}{
		{"a rule not committed", func(t *testing.T, l Lane) {
			appendRules(t, l, "out/\n")
			writeIn(t, l.Worktree, "out/notes.txt", "kept\n")
		}, []string{"out/notes.txt"}, false},
		{"a new folder with its own rule", func(t *testing.T, l Lane) {
			writeIn(t, l.Worktree, "new/.gitignore", "*.tmp\n")
			writeIn(t, l.Worktree, "new/x.tmp", "kept\n")
		}, []string{"new/x.tmp"}, false},
		{"a rule taken out", func(t *testing.T, l Lane) {
			writeIn(t, l.Worktree, "run.log", "kept\n")
			writeIn(t, l.Worktree, ".gitignore", ".abcd/.work.local/\n")
		}, []string{"run.log"}, true},
		{"the ignore file deleted", func(t *testing.T, l Lane) {
			writeIn(t, l.Worktree, ".abcd/.work.local/NEXT.md", "kept\n")
			writeIn(t, l.Worktree, "run.log", "kept\n")
			clearedFor(t, l, ".gitignore")
		}, []string{".abcd/.work.local/NEXT.md", "run.log"}, true},
		{"a negation added", func(t *testing.T, l Lane) {
			writeIn(t, l.Worktree, "keep.log", "kept\n")
			appendRules(t, l, "!keep.log\n")
		}, []string{"keep.log"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, _ := awaitingLane(t)
			ignoringLogs(t, repo, l)
			c.agent(t, l)

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err != nil {
				t.Fatal(err)
			}
			for _, rel := range c.stays {
				holds(t, l.Worktree, rel, "kept\n")
				if got := slices.Contains(res.Aside.Files, rel); got != c.saved {
					t.Fatalf("%s in the aside's files %q: %v, want %v", rel, res.Aside.Files, got, c.saved)
				}
			}
			holds(t, l.Worktree, ".gitignore", ".abcd/.work.local/\n*.log\n")
		})
	}
}

// TestASparseRestartLeavesOnDiskWhatAnUncommittedRuleIgnores is the same in a
// sparse checkout.
func TestASparseRestartLeavesOnDiskWhatAnUncommittedRuleIgnores(t *testing.T) {
	repo, runID, l, _ := sparseLane(t)
	appendRules(t, l, "out/\n")
	writeIn(t, l.Worktree, "inside/out/notes.txt", "kept\n")

	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	holds(t, l.Worktree, "inside/out/notes.txt", "kept\n")
}

// TestARestartClearsOrdinaryWorkAsBefore: what is saved is gone from the
// worktree, with the folders that held only new files, and the worktree is as
// the last commit has it. A folder of the last commit stays.
func TestARestartClearsOrdinaryWorkAsBefore(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommitAt(t, repo, l, "kept/a.txt", "a\n")
	laneCommitAt(t, repo, l, "moved.txt", "moved\n")
	laneCommitAt(t, repo, l, "removed.txt", "removed\n")
	writeIn(t, l.Worktree, "staged.txt", "staged\n")
	repo.Git("-C", l.Worktree, "add", "--", "staged.txt")
	writeIn(t, l.Worktree, "staged.txt", "staged, then edited\n")
	writeIn(t, l.Worktree, "kept/b.txt", "b\n")
	writeIn(t, l.Worktree, "d1/d2/new.txt", "new\n")
	writeIn(t, l.Worktree, "only/to add.txt", "intent\n")
	repo.Git("-C", l.Worktree, "add", "-N", "--", "only/to add.txt")
	writeIn(t, l.Worktree, "odd/:(top)*[a] é.txt", "odd\n")
	repo.Git("-C", l.Worktree, "mv", "moved.txt", "moved-to.txt")
	repo.Git("-C", l.Worktree, "rm", "-q", "--", "removed.txt")

	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	if status := repo.Git("-C", l.Worktree, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Fatalf("the worktree is as the last commit has it:\n%s", status)
	}
	for _, rel := range []string{"d1", "only", "odd", "kept/b.txt", "moved-to.txt", "staged.txt"} {
		notThere(t, l.Worktree, rel)
	}
	holds(t, l.Worktree, "kept/a.txt", "a\n")
}

// TestARestartRemovesMoreNewFilesThanOneCommandLineNames: the new files' names
// together pass the system's limit on a command line's length.
func TestARestartRemovesMoreNewFilesThanOneCommandLineNames(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	deep := strings.Repeat("d", 200) + "/" + strings.Repeat("e", 200) + "/" + strings.Repeat("f", 200)
	const files = 1600
	// 1600 names of over 700 characters, over 1 MiB.
	for i := range files {
		writeIn(t, l.Worktree, fmt.Sprintf("%s/%04d%s", deep, i, strings.Repeat("n", 100)), "x\n")
	}

	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Aside.Files) != files {
		t.Fatalf("the aside holds %d files, want %d", len(res.Aside.Files), files)
	}
	notThere(t, l.Worktree, strings.Repeat("d", 200))
}

// TestANewFileWrittenDuringTheResetStays: what is written after the second
// look and is in no patch is not removed by the clean. A post-index-change
// hook writes it, as the reset runs that hook.
func TestANewFileWrittenDuringTheResetStays(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX hook script")
	}
	repo, runID, l, _ := awaitingLane(t)
	writeIn(t, l.Worktree, "new/early.txt", "early\n")
	hook := filepath.Join(repo.Root(), ".git", "hooks", "post-index-change")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nmkdir -p new && echo late > new/late.txt\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The person accepts the hook installed mid-run (configwatch.go).
	if _, err := AcceptConfigChange(repo.Root(), runID, Options{}); err != nil {
		t.Fatal(err)
	}
	clearedFor(t, l, "new/late.txt")

	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatal(err)
	}
	holds(t, l.Worktree, "new/late.txt", "late\n")
	notThere(t, l.Worktree, "new/early.txt")
}

// TestARestartThatCannotRemoveANewFileNamesTheCopy: the clean fails part way.
// The refusal names the aside that holds all of the work, and the same restart
// run again, once the cause is gone, saves what is still there.
func TestARestartThatCannotRemoveANewFileNamesTheCopy(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a folder this account cannot remove a file from")
	}
	repo, runID, l, dir := awaitingLane(t)
	laneCommitAt(t, repo, l, "one.txt", "one\n")
	writeIn(t, l.Worktree, "one.txt", "one, edited\n")
	writeIn(t, l.Worktree, "a.txt", "a\n")
	writeIn(t, l.Worktree, "locked/new.txt", "new\n")
	locked := filepath.Join(l.Worktree, "locked")
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed with a new file it could not remove")
	}
	r := mustRefusal(t, err)
	full, _ := asideOf(t, dir)
	at := RunRelDir + "/" + runID + "/lane-1/" + AsideDirName + "/" + filepath.Base(full)
	if !strings.Contains(r.Reason, "saved aside at "+at+" and the lane's worktree is reset, but not every new file it holds was removed") ||
		!strings.Contains(r.Remedy, "the aside at "+at+" holds all of the work") || r.Wrote != "wrote the aside at "+at {
		t.Fatalf("the refusal: %v (wrote %q)", err, r.Wrote)
	}
	holds(t, l.Worktree, "one.txt", "one\n")
	notThere(t, l.Worktree, "a.txt")
	first := patchOf(t, repo, RestartAside{Path: at})

	if err := os.Chmod(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err != nil {
		t.Fatalf("with the folder writable again: %v", err)
	}
	if want := []string{"locked/new.txt"}; !slices.Equal(res.Aside.Files, want) {
		t.Fatalf("the second aside holds %q, want %q", res.Aside.Files, want)
	}
	notThere(t, l.Worktree, "locked")
	for _, want := range []string{"+one, edited\n", "+a\n", "+new\n"} {
		if !strings.Contains(first, want) {
			t.Fatalf("the first aside holds %q:\n%s", want, first)
		}
	}
}

// TestAPatchTooLargeToSaveSaysHowToGoOn: the refusal says to move the large
// work out or to ignore it and unstage it, and either lets the restart through;
// a rule alone does not while the lane's index holds it. Ignored by a rule not
// committed, it stays on the disk.
func TestAPatchTooLargeToSaveSaysHowToGoOn(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	line := strings.Repeat("a", 63) + "\n"
	large := strings.Repeat(line, maxAsidePatchBytes/len(line)+1)
	writeIn(t, l.Worktree, "deps/blob.txt", large)

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed with a patch over the limit")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "makes a patch of more than 64 MiB") ||
		!strings.HasPrefix(r.Remedy, "move what is large out of the lane's worktree ") || !strings.Contains(r.Remedy, "add an ignore rule") {
		t.Fatalf("the refusal and its remedy: %v", err)
	}
	noAside(t, dir)

	repo.Git("-C", l.Worktree, "add", "--", "deps")
	appendRules(t, l, "deps/\n")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err == nil {
		t.Fatal("the restart passed with the large file staged")
	} else if r := mustRefusal(t, err); !strings.Contains(r.Remedy, "unstage it if it was staged (`git reset -- <path>`)") {
		t.Fatalf("the remedy for a staged file: %v", err)
	}
	noAside(t, dir)
	repo.Git("-C", l.Worktree, "reset", "-q", "--", "deps")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with a rule for it, unstaged: %v", err)
	}
	info, err := os.Stat(filepath.Join(l.Worktree, "deps", "blob.txt"))
	if err != nil || info.Size() != int64(len(large)) {
		t.Fatalf("the ignored work stays: %v %v", info, err)
	}
}

// TestRemovingEmptiedFoldersTakesNothingElse: a file or a link at a folder's
// name, and a folder reached through a link, are left, as is the worktree.
func TestRemovingEmptiedFoldersTakesNothingElse(t *testing.T) {
	base := t.TempDir()
	wt := filepath.Join(base, "wt")
	writeIn(t, wt, "file", "a file\n")
	writeIn(t, base, "outside/empty/keep", "")
	clearedFor(t, Lane{Worktree: base}, "outside/empty/keep")
	if err := os.Symlink(filepath.Join(base, "outside"), filepath.Join(wt, "link")); err != nil {
		t.Skip("no links here:", err)
	}

	removeEmptied(wt, "file/new")
	removeEmptied(wt, "link/empty/new")
	removeEmptied(wt, "link/new")
	holds(t, wt, "file", "a file\n")
	for _, p := range []string{filepath.Join(base, "outside", "empty"), filepath.Join(wt, "link")} {
		if _, err := os.Lstat(p); err != nil {
			t.Fatalf("%s is left: %v", p, err)
		}
	}
	if err := os.MkdirAll(filepath.Join(wt, "a", "b"), 0o700); err != nil {
		t.Fatal(err)
	}
	removeEmptied(wt, "a/b/c/new")
	notThere(t, wt, "a")
	clearedFor(t, Lane{Worktree: wt}, "file")
	clearedFor(t, Lane{Worktree: wt}, "link")
	removeEmptied(wt, "new")
	if _, err := os.Lstat(wt); err != nil {
		t.Fatalf("the worktree stays: %v", err)
	}
}

// TestAStagedFileWhereTheLastCommitHasAFolderIsNamed: in a sparse checkout the
// last commit's folder outside the set is off the disk, and a file the agent
// wrote and staged under its name can be staged beside no entry below it. The
// restart is refused naming it, and passes once it is moved out and unstaged.
func TestAStagedFileWhereTheLastCommitHasAFolderIsNamed(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommitAt(t, repo, l, "outside/run.log/b.txt", "b\n")
	ignoringLogs(t, repo, l)
	laneCommitAt(t, repo, l, "inside/a.txt", "a\n")
	repo.Git("-C", l.Worktree, "sparse-checkout", "set", "inside")
	// Narrowing sets a repository setting the run's first check did not see.
	if _, err := AcceptConfigChange(repo.Root(), runID, Options{}); err != nil {
		t.Fatal(err)
	}
	writeIn(t, l.Worktree, "outside/run.log", "staged\n")
	repo.Git("-C", l.Worktree, "add", "-f", "--sparse", "--", "outside/run.log")

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
	if err == nil {
		t.Fatal("the restart passed, deleting the staged file")
	}
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, `"outside/run.log"`) || !strings.Contains(r.Reason, "where its last commit has a folder") ||
		!strings.HasPrefix(r.Remedy, "move it out of the lane's worktree ") || !strings.Contains(r.Remedy, "git reset -- <path>") {
		t.Fatalf("the refusal names the staged file and the way on: %v", err)
	}
	noAside(t, dir)
	holds(t, l.Worktree, "outside/run.log", "staged\n")

	out := filepath.Join(t.TempDir(), "run.log")
	if err := os.Rename(filepath.Join(l.Worktree, "outside", "run.log"), out); err != nil {
		t.Fatal(err)
	}
	repo.Git("-C", l.Worktree, "reset", "-q", "--", "outside/run.log")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with the file moved out and unstaged: %v", err)
	}
}
