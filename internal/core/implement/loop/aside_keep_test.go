package loop

// aside_keep_test.go holds the tests of what a save aside must not lose: work
// written or committed while it runs, the partial receipt's included
// (iss-2612231540338673), a change to a tracked file the snapshot's staging
// leaves out, and, in a sparse checkout, one only the lane's index holds
// (iss-2612231540314723).

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/runner"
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

// asidesIn are the asides standing under the lane's directory.
func asidesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, AsideDirName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// leftNoAside fails the test unless a refused second look removed the aside it
// wrote, names none, and says that nothing was changed.
func leftNoAside(t *testing.T, dir, text string) {
	t.Helper()
	if strings.Contains(text, "/"+AsideDirName+"/") || strings.Contains(text, "earlier copy") || !strings.Contains(text, "nothing was changed") {
		t.Fatalf("no aside is named, and nothing is said to have changed:\n%s", text)
	}
	if left := asidesIn(t, dir); len(left) != 0 {
		t.Fatalf("the refused save leaves no aside behind: %q", left)
	}
}

// keptFirst fails the test unless the refused save left its one aside, named it
// as an earlier copy, and that one holds what was first read of deadLane.
func keptFirst(t *testing.T, dir, text, runID string) {
	t.Helper()
	earlierCopy(t, text, runID)
	if strings.Contains(text, "nothing was changed") {
		t.Fatalf("an aside was left, so nothing is not said to have changed:\n%s", text)
	}
	left := asidesIn(t, dir)
	if len(left) != 1 {
		t.Fatalf("the aside holding the first version stays: %q", left)
	}
	at := filepath.Join(dir, AsideDirName, left[0])
	patch, err := os.ReadFile(filepath.Join(at, AsidePatchName))
	if err != nil || !strings.Contains(string(patch), "+unstaged edit") || !strings.Contains(string(patch), "+untracked") || strings.Contains(string(patch), "late") {
		t.Fatalf("its patch is what was first read: %v\n%s", err, patch)
	}
	if _, err := os.Lstat(filepath.Join(at, AsideFileName)); err != nil {
		t.Fatal(err)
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
// branch and the partial receipt as they are. The aside is removed where every
// file it saved still stands, and kept, holding what was first read, where one
// was changed, deleted or cannot be read; the same restart run again saves all
// that stands there.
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
		// stays marks a case where a saved file no longer stands as it was read,
		// so the aside is kept; deleted, one where untracked.txt is then gone.
		stays, deleted bool
	}{
		{
			name: "a file written",
			late: func(t *testing.T, _ *gittest.Repo, l Lane) { writeIn(t, l.Worktree, "late.txt", "written late\n") },
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				holds(t, l.Worktree, "late.txt", "written late\n")
			},
			says:  "not what was saved",
			saved: "written late",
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
			stays: true,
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
			name: "a saved file deleted",
			late: func(t *testing.T, _ *gittest.Repo, l Lane) {
				if err := os.Remove(filepath.Join(l.Worktree, "new", "untracked.txt")); err != nil {
					t.Fatal(err)
				}
			},
			kept: func(t *testing.T, _ *gittest.Repo, l Lane, _ string) {
				if _, err := os.Lstat(filepath.Join(l.Worktree, "new", "untracked.txt")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("nothing is put back in the worktree: %v", err)
				}
			},
			says:    "not what was saved",
			saved:   "unstaged edit",
			stays:   true,
			deleted: true,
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
			stays: true,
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
			if c.stays {
				keptFirst(t, dir, r.Reason, runID)
			} else {
				leftNoAside(t, dir, err.Error())
			}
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
			if patch := patchOf(t, repo, res.Aside); !strings.Contains(patch, c.saved) || (!c.deleted && !strings.Contains(patch, "untracked")) {
				t.Fatalf("the second save holds everything:\n%s", patch)
			}
			want := 1
			if c.stays {
				want = 2
			}
			if left := asidesIn(t, dir); len(left) != want {
				t.Fatalf("%d aside(s) stand after the restart: %q", want, left)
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
	leftNoAside(t, dir, r.Reason)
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
	leftNoAside(t, dir, note)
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
	leftNoAside(t, f.abs(RunRelDir+"/"+f.runID+"/lane-1"), cp.Kept)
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
		// stays marks a case where the saved receipt no longer stands as it was
		// read, so the aside is kept.
		stays bool
	}{
		{
			name: "changed during the save",
			late: func(t *testing.T, path string) { writeIn(t, filepath.Dir(path), ReceiptFileName, "finished late") },
			kept: func(t *testing.T, path string) { holds(t, filepath.Dir(path), ReceiptFileName, "finished late") },
			says: "not what was saved", saved: "finished late",
			stays: true,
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
			says:  "gone from there",
			stays: true,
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
			stays: true,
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
			if c.stays {
				keptFirst(t, dir, r.Reason, runID)
			} else {
				leftNoAside(t, dir, err.Error())
			}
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
	lane := f.abs(RunRelDir + "/" + f.runID + "/lane-1")
	earlierCopy(t, r.Reason, f.runID)
	if left := asidesIn(t, lane); len(left) != 1 {
		t.Fatalf("the aside holding the first return stays: %q", left)
	}
	holds(t, filepath.Join(lane, AsideDirName, asidesIn(t, lane)[0]), filepath.Base(limited.Receipt), "# Review\n\nhalf")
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
// outside/, in a worktree then narrowed to inside/ (and the root's files), so
// outside/ is absent from the disk.
func sparseLane(t *testing.T) (*gittest.Repo, string, Lane, string) {
	t.Helper()
	repo, runID, l, dir := awaitingLane(t)
	laneCommitAt(t, repo, l, "inside/a.txt", "a\n")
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
			if staged := repo.Git("-C", l.Worktree, "diff", "--cached", "--name-only"); staged != "" {
				t.Fatalf("the lane's index equals its last commit: %q", staged)
			}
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
	cfg := os.Getenv("GIT_CONFIG_GLOBAL")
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

// TestARefusedSecondLookNamesAnAsideItCannotRemove is a guard: an aside that
// cannot be removed whole is left as it is and named as an earlier copy.
func TestARefusedSecondLookNamesAnAsideItCannotRemove(t *testing.T) {
	cases := []struct {
		name string
		hold func(t *testing.T, aside string)
	}{
		{"its directory cannot be written", func(t *testing.T, aside string) {
			if os.Geteuid() == 0 {
				t.Skip("root writes any directory")
			}
			if err := os.Chmod(aside, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(aside, 0o700) })
		}},
		{"it holds a file the save did not write", func(t *testing.T, aside string) {
			writeIn(t, aside, "another.txt", "not the save's\n")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, runID, l, dir, _ := deadLane(t)
			var aside string
			ran := atTheSecondLook(t, func() {
				aside = filepath.Join(dir, AsideDirName, asidesIn(t, dir)[0])
				c.hold(t, aside)
				writeIn(t, l.Worktree, "late.txt", "written late\n")
			})
			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if !*ran || err == nil {
				t.Fatalf("the restart is refused: %v", err)
			}
			r := mustRefusal(t, err)
			earlierCopy(t, r.Reason, runID)
			if strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("an aside was left, so the refusal does not say nothing was changed: %v", err)
			}
			for _, name := range []string{AsideFileName, AsidePatchName, ReceiptFileName} {
				if _, err := os.Lstat(filepath.Join(aside, name)); err != nil {
					t.Fatalf("the aside is left whole: %v", err)
				}
			}
		})
	}
}

// TestAnEarlierAwaitsAsideIsNamed: with two awaits kept, a second look refused
// at the second names the first's aside, which holds the return that has left
// its path, and the restart run again goes through. The second's own aside stays
// where its return changed, and is removed where one only appeared.
func TestAnEarlierAwaitsAsideIsNamed(t *testing.T) {
	for _, appears := range []bool{false, true} {
		name := "the second's return changes"
		if appears {
			name = "a return appears for the second"
		}
		t.Run(name, func(t *testing.T) {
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
				if appears && a.Role == second.Role {
					continue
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
			lane := f.abs(RunRelDir + "/" + f.runID + "/lane-1")
			// asideHolding is the run-relative path of the aside holding a's half.
			asideHolding := func(a Await) string {
				for _, n := range asidesIn(t, lane) {
					got, err := os.ReadFile(filepath.Join(lane, AsideDirName, n, filepath.Base(a.Receipt)))
					if err == nil && string(got) == half(a) {
						return RunRelDir + "/" + f.runID + "/lane-1/" + AsideDirName + "/" + n
					}
				}
				return ""
			}
			held := asideHolding(first)
			if held == "" || !strings.Contains(r.Reason, held) || !strings.Contains(r.Reason, first.Role+"'s partial return") {
				t.Fatalf("the refusal names the first's aside (%s): %v", held, err)
			}
			if strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("the first await's save stands, so the refusal does not say nothing was changed: %v", err)
			}
			want := 1
			if !appears {
				want = 2
				if own := asideHolding(second); own == "" || !strings.Contains(r.Reason, own+" is an earlier copy") {
					t.Fatalf("the second's own aside stays and is named (%s): %v", own, err)
				}
			}
			if left := asidesIn(t, lane); len(left) != want {
				t.Fatalf("%d aside(s) stand, want %d: %q", len(left), want, left)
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
		})
	}
}

// personNonceFilter writes the person's global git config with a filter whose
// clean appends random bytes, so that, as an encrypting filter does, it gives
// another answer each time for a file nobody wrote.
func personNonceFilter(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell filter")
	}
	cfg := filepath.Join(os.Getenv("HOME"), ".gitconfig")
	body := "[filter \"nonce\"]\n\tclean = \"cat; od -An -N16 -tx1 /dev/urandom\"\n\tsmudge = \"sed '$d'\"\n"
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
}

// TestACleanFilterThatDiffersEachTimeHoldsNoLane: a second patch that differs
// only because a filter answers anew passes on the files nobody touched, and a
// filtered file written during the save is still refused.
func TestACleanFilterThatDiffersEachTimeHoldsNoLane(t *testing.T) {
	for _, written := range []bool{false, true} {
		name := "untouched"
		if written {
			name = "written during the save"
		}
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			laneCommitAt(t, repo, l, ".gitattributes", "*.sec filter=nonce\n")
			// Committed as such a filter leaves it: the disk then holds other
			// bytes, so each read's patch carries the file, under another
			// object name.
			laneCommitAt(t, repo, l, "k.sec", "secret\nsealed\n")
			laneCommitAt(t, repo, l, "plain.txt", "plain\n")
			personNonceFilter(t)
			// Older than any scratch index, so that git trusts its stat.
			aged := func(body string, age time.Duration) {
				writeIn(t, l.Worktree, "k.sec", body)
				at := time.Now().Add(-age)
				if err := os.Chtimes(filepath.Join(l.Worktree, "k.sec"), at, at); err != nil {
					t.Fatal(err)
				}
			}
			aged("secret\n", 2*time.Hour)
			writeIn(t, l.Worktree, "plain.txt", "plain\nedited\n")
			ran := atTheSecondLook(t, func() {
				if written {
					aged("secret, written during the save\n", time.Hour)
				}
			})

			res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if !*ran {
				t.Fatalf("the save never reached its second look: %v", err)
			}
			if written {
				if err == nil {
					t.Fatal("the restart passed over a filtered file written during the save")
				}
				r := mustRefusal(t, err)
				if !strings.Contains(r.Reason, "not what was saved") {
					t.Fatalf("the refusal says what differs: %v", err)
				}
				earlierCopy(t, r.Reason, runID)
				left := asidesIn(t, dir)
				if len(left) != 1 {
					t.Fatalf("the aside holding the first version stays: %q", left)
				}
				patch, err := os.ReadFile(filepath.Join(dir, AsideDirName, left[0], AsidePatchName))
				if err != nil || !strings.Contains(string(patch), "+edited") || strings.Contains(string(patch), "written during the save") {
					t.Fatalf("its patch is what was first read: %v\n%s", err, patch)
				}
				holds(t, l.Worktree, "k.sec", "secret, written during the save\n")
				return
			}
			if err != nil {
				t.Fatalf("nobody touched the filtered file: %v", err)
			}
			patch := patchOf(t, repo, res.Aside)
			if !strings.Contains(patch, "diff --git a/k.sec b/k.sec") {
				t.Fatalf("the filtered file is in the patch, so the two reads differed:\n%s", patch)
			}
			if !strings.Contains(patch, "+edited") {
				t.Fatalf("the ordinary edit is in the aside:\n%s", patch)
			}
		})
	}
}

// TestOnlyUntouchedFilesExplainAnotherPatch: a file with the same record, or
// absent both times, is untouched; one changed, a directory (a submodule's
// path) and one with no record are not.
func TestOnlyUntouchedFilesExplainAnotherPatch(t *testing.T) {
	dir := t.TempDir()
	writeIn(t, dir, "a", "a\n")
	writeIn(t, dir, "sub/b", "b\n")
	if err := os.Symlink("a", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	read := func(files ...string) map[string]fileRecord {
		t.Helper()
		records, err := recordFiles(dir, files)
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	if err := os.Symlink("sub", filepath.Join(dir, "subl")); err != nil {
		t.Fatal(err)
	}
	if r := read("subl/b", "sub/b", "a/under"); !r["subl/b"].absent || r["sub/b"].absent || !r["a/under"].absent {
		t.Fatalf("nothing stands under a link or a file: %+v", r)
	}
	files := []string{"a", "gone", "link"}
	first := read(files...)
	if !untouched(files, first, read(files...)) {
		t.Fatal("a file, a link and an absent path read twice are untouched")
	}
	if untouched([]string{"sub"}, read("sub"), read("sub")) {
		t.Fatal("a directory never counts as untouched")
	}
	if untouched(files, first, read("a", "link")) {
		t.Fatal("a path with no record is not untouched")
	}
	writeIn(t, dir, "a", "a, longer\n")
	if untouched(files, first, read(files...)) {
		t.Fatal("a file written since is not untouched")
	}
}

// atTheStaging runs act once, between a snapshot's staging and its reads of the
// working tree.
func atTheStaging(t *testing.T, act func()) {
	t.Helper()
	old := afterStaging
	t.Cleanup(func() { afterStaging = old })
	afterStaging = func() {
		afterStaging = old
		act()
	}
}

// TestAChangeWhileItIsReadIsNotLaidOnASparseSet: in an ordinary checkout a
// file that changes between the staging and the comparison is named as changed
// while it was read, never as one a sparse checkout leaves out.
func TestAChangeWhileItIsReadIsNotLaidOnASparseSet(t *testing.T) {
	repo, runID, l, dir, _ := deadLane(t)
	atTheStaging(t, func() { writeIn(t, l.Worktree, "one.txt", "one\nwritten while it was read\n") })

	_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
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
	holds(t, l.Worktree, "one.txt", "one\nwritten while it was read\n")
	if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
		t.Fatalf("with nothing writing, the same restart: %v", err)
	}
}

// TestAPathGoneOrBackWhileItIsReadRefuses: a saved file deleted after the
// staging, and a deleted one written again, refuse the restart before anything
// is saved; a reset would otherwise take away what is there now.
func TestAPathGoneOrBackWhileItIsReadRefuses(t *testing.T) {
	for _, back := range []bool{false, true} {
		name := "a saved file deleted"
		if back {
			name = "a deleted file written again"
		}
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir, head := deadLane(t)
			one := filepath.Join(l.Worktree, "one.txt")
			remove := func() {
				if err := os.Remove(one); err != nil {
					t.Fatal(err)
				}
			}
			act := remove
			if back {
				remove()
				act = func() { writeIn(t, l.Worktree, "one.txt", "one\nwritten again\n") }
			}
			atTheStaging(t, act)

			_, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
			if err == nil {
				t.Fatal("the restart passed over a path that moved while it was read")
			}
			r := mustRefusal(t, err)
			if !strings.Contains(r.Reason, `"one.txt"`) || !strings.Contains(r.Reason, "changed while they were read") {
				t.Fatalf("the refusal names the path: %v", err)
			}
			noAside(t, dir)
			if got := headOf(repo, l); got != head {
				t.Fatalf("the lane is at its last commit: %s, want %s", got, head)
			}
			if back {
				holds(t, l.Worktree, "one.txt", "one\nwritten again\n")
			} else if _, err := os.Lstat(one); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("nothing is put back: %v", err)
			}
			if _, err := restartLane(repo.Root(), runID, "lane-1", "", Options{}); err != nil {
				t.Fatalf("with nothing writing, the same restart: %v", err)
			}
		})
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
// file named, at the first read and at the second; widening the set, as the
// remedy says, lets the restart save it.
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
				leftNoAside(t, dir, err.Error())
			} else {
				noAside(t, dir)
				if !strings.Contains(r.Remedy, "sparse checkout") || !strings.Contains(r.Remedy, "unstage") {
					t.Fatalf("the remedy: %q", r.Remedy)
				}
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
	t.Run("a directory replaced by a link, a file by a directory", func(t *testing.T) {
		repo, runID, l, _ := awaitingLane(t)
		laneCommitAt(t, repo, l, "d/x", "x\n")
		laneCommitAt(t, repo, l, "f", "f\n")
		if err := os.Rename(filepath.Join(l.Worktree, "d"), filepath.Join(l.Worktree, "e")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("e", filepath.Join(l.Worktree, "d")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(l.Worktree, "f")); err != nil {
			t.Fatal(err)
		}
		writeIn(t, l.Worktree, "f/y", "y\n")
		res, err := restartLane(repo.Root(), runID, "lane-1", "", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Aside.Files, []string{"d", "d/x", "e/x", "f", "f/y"}) {
			t.Fatalf("both swaps are saved: %v", res.Aside.Files)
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
