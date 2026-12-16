package loop

// terminal_held_change_test.go holds what a drive does when a hooks file it
// holds changes under it (iss-2612131638030281): a change to what origin's
// tip holds there, which a person's own pull of the default branch makes, is
// taken in, the hold and every run's recorded configuration with it, so the
// drive goes on and no lane stops at its configuration check, the main
// checkout's hooks a linked worktree runs included; any other change keeps
// the drive waiting, no git step taken, until it is put back or the drive
// ends; and a restart brings each run it holds up to the tip it proves.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// peerHookLands has a second clone of bare land body as .githooks/pre-commit,
// executable, and returns origin's new tip, which repo has not fetched.
func peerHookLands(t *testing.T, repo *gittest.Repo, bare, body string) string {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", bare, other)
	peer := gittest.OpenRepo(t, other)
	writeMode(t, filepath.Join(other, ".githooks", "pre-commit"), body, 0o755)
	peer.Commit("a reviewed hook change")
	peer.Git("push", "-q", "origin", "main")
	return peer.Git("rev-parse", "main")
}

// handPull is the person's own `git pull --ff-only` of origin's main in
// repo, with no hook of the repository run by it.
func handPull(repo *gittest.Repo) {
	repo.Git("fetch", "-q", "origin")
	repo.Git("-c", "core.hooksPath=/dev/null", "merge", "-q", "--ff-only", "origin/main")
}

// heldTerminal is boundaryTerminal with a sleep that runs onSleep, where
// set, in place of the wait.
func heldTerminal(t *testing.T, repo *gittest.Repo, onSleep func()) (*terminal, *[]string) {
	t.Helper()
	said := &[]string{}
	// The clock moves by what is slept alone. The drive reads whole seconds, so
	// on the machine's clock a second that turns as a wait starts has the wait
	// slept in two stretches, and a test that counts them sees two.
	clock := time.Now()
	tm := newTerminal(repo.Root(), TerminalOptions{Options: Options{Now: func() time.Time { return clock }}, Stages: DefaultStages(), Say: sayInto(said),
		Sleep: func(_ context.Context, d time.Duration) {
			clock = clock.Add(d)
			if onSleep != nil {
				onSleep()
			}
		}})
	id, err := tm.startHold()
	if err != nil {
		t.Fatal(err)
	}
	tm.setHold(id)
	unset, err := gitutil.SetBeforeHookedGitAt(tm.holdCheck)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unset)
	return tm, said
}

// trippedTwice records runID's configuration fingerprint and checks it once.
func trippedTwice(t *testing.T, repo *gittest.Repo, runID string) {
	t.Helper()
	for i := range 2 {
		if err := configTripwire(repo.Root(), runID); err != nil {
			t.Fatalf("the tripwire before the change, call %d: %v", i, err)
		}
	}
}

// TestAHandPullOfReviewedHooksIsTakenIn: the person's own pull brings an
// in-tree hook up to what origin's tip holds while a drive holds it; the
// pass's comparison takes it in, so the drive's next hooked git runs and a
// run in progress is not stopped at its configuration check, and other bytes
// at the hook are still refused, by the drive and by the run.
func TestAHandPullOfReviewedHooksIsTakenIn(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, "iss-2612130000000001", Lane{ID: "lane-1", Stage: StageImplement})
	trippedTwice(t, repo, runID)
	tm, said := heldTerminal(t, repo, func() { t.Fatal("the drive waited on a reviewed hook change") })
	peerHookLands(t, repo, bare, hookV2)
	handPull(repo)
	if mustRefusal(t, heldBeforeGit(repo.Root(), tm.o.Options.remote)) == nil {
		t.Fatal("premise: the pull changed what the drive holds")
	}
	ended, err := tm.holdAtPass(context.Background())
	if err != nil || ended != "" {
		t.Fatalf("the pass takes the reviewed change in: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
	}
	if err := heldBeforeGit(repo.Root(), tm.o.Options.remote); err != nil {
		t.Fatalf("the drive holds the reviewed hook: %v", err)
	}
	if _, err := gitutil.LocalGit(repo.Root(), "hook", "run", "pre-commit"); err != nil {
		t.Fatalf("the drive's next hooked git runs: %v", err)
	}
	if err := configTripwire(repo.Root(), runID); err != nil {
		t.Fatalf("the run in progress is brought up to the reviewed hook: %v", err)
	}
	writeMode(t, filepath.Join(repo.Root(), ".githooks", "pre-commit"), "#!/bin/sh\necho planted\n", 0o755)
	if r := mustRefusal(t, heldBeforeGit(repo.Root(), tm.o.Options.remote)); !strings.Contains(r.Reason, "pre-commit") {
		t.Fatalf("other bytes at the hook are still refused by the drive: %+v", r)
	}
	if r := mustRefusal(t, configTripwire(repo.Root(), runID)); !strings.Contains(r.Reason, "pre-commit") {
		t.Fatalf("other bytes at the hook are still refused by the run: %+v", r)
	}
}

// TestAHeldHookInTheMainCheckoutIsProvedThere: a drive in a linked worktree
// whose core.hooksPath names the main checkout's hooks by absolute path (the
// 13 Dec drive) takes in the person's pull of the main checkout to origin's
// tip, proving the hook at its path in the main checkout's tree.
func TestAHeldHookInTheMainCheckoutIsProvedThere(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	repo.Git("config", "core.hooksPath", filepath.Join(repo.Root(), ".githooks"))
	wt := filepath.Join(t.TempDir(), "drive")
	repo.Git("worktree", "add", "-q", "-b", "drive", wt)
	lane := gittest.OpenRepo(t, wt)
	tm, said := heldTerminal(t, lane, func() { t.Fatal("the drive waited on a reviewed hook change in the main checkout") })
	peerHookLands(t, repo, bare, hookV2)
	handPull(repo)
	if mustRefusal(t, heldBeforeGit(wt, tm.o.Options.remote)) == nil {
		t.Fatal("premise: the pull of the main checkout changed what the drive holds")
	}
	ended, err := tm.holdAtPass(context.Background())
	if err != nil || ended != "" {
		t.Fatalf("the pass takes the main checkout's reviewed hook in: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
	}
	if err := heldBeforeGit(wt, tm.o.Options.remote); err != nil {
		t.Fatalf("the drive holds the reviewed hook: %v", err)
	}
}

// TestAHookChangedToOtherBytesKeepsTheDriveWaiting: a hook changed to bytes
// origin's tip does not hold neither ends the drive nor is taken in: the pass
// waits, saying what changed and the ways on, and goes on once the hook is
// put back; a drive asked to end while it waits ends on that, with no
// refusal. The same holds for a setting changed beside a reviewed hook.
func TestAHookChangedToOtherBytesKeepsTheDriveWaiting(t *testing.T) {
	hook := func(repo *gittest.Repo) string { return filepath.Join(repo.Root(), ".githooks", "pre-commit") }
	t.Run("put back", func(t *testing.T) {
		repo, _, _ := hookedOrigin(t)
		sleeps := 0
		tm, said := heldTerminal(t, repo, func() {
			sleeps++
			writeMode(t, hook(repo), hookV1, 0o755)
		})
		writeMode(t, hook(repo), "#!/bin/sh\necho planted\n", 0o755)
		ended, err := tm.holdAtPass(context.Background())
		if err != nil || ended != "" || sleeps != 1 {
			t.Fatalf("the drive waits once and goes on once the hook is put back: %q %v %d\n%s", ended, err, sleeps, strings.Join(*said, "\n"))
		}
		lines := strings.Join(*said, "\n")
		for _, want := range []string{"what the drive holds changed since it started", "pre-commit", "put it back as it stood", "the drive waits and looks again"} {
			if !strings.Contains(lines, want) {
				t.Fatalf("the wait says %q:\n%s", want, lines)
			}
		}
		if strings.Contains(lines, "core.sshCommand") {
			t.Fatalf("the wait does not list every setting the drive holds:\n%s", lines)
		}
	})
	t.Run("ended while it waits", func(t *testing.T) {
		repo, _, _ := hookedOrigin(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		tm, said := heldTerminal(t, repo, cancel)
		writeMode(t, hook(repo), "#!/bin/sh\necho planted\n", 0o755)
		ended, err := tm.holdAtPass(ctx)
		if err != nil || ended != TerminalKilled {
			t.Fatalf("the drive ends on its own end, not on the change: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
		}
		if mustRefusal(t, heldBeforeGit(repo.Root(), tm.o.Options.remote)) == nil {
			t.Fatal("the planted hook was not taken in")
		}
	})
	t.Run("a setting beside a reviewed hook", func(t *testing.T) {
		repo, bare, _ := hookedOrigin(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		tm, said := heldTerminal(t, repo, cancel)
		peerHookLands(t, repo, bare, hookV2)
		handPull(repo)
		repo.Git("config", "filter.x.clean", "cat")
		ended, err := tm.holdAtPass(ctx)
		lines := strings.Join(*said, "\n")
		if err != nil || ended != TerminalKilled || !strings.Contains(lines, "filter.x.clean") {
			t.Fatalf("the drive waits, naming the setting: %q %v\n%s", ended, err, lines)
		}
	})
}

// TestARestartBringsEachHeldRunUpToTheTip: a run in progress recorded its
// configuration before the person's pull brought a hook up to origin's tip;
// a drive started after the pull brings it up, so its next step is not
// stopped at its configuration check (lane 2 of the 13 Dec drive).
func TestARestartBringsEachHeldRunUpToTheTip(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, "iss-2612130000000002", Lane{ID: "lane-1", Stage: StageValidate})
	trippedTwice(t, repo, runID)
	peerHookLands(t, repo, bare, hookV2)
	handPull(repo)
	if mustRefusal(t, configTripwire(repo.Root(), runID)) == nil {
		t.Fatal("premise: the run's next step is refused over the pulled hook")
	}
	heldTerminal(t, repo, nil)
	if err := configTripwire(repo.Root(), runID); err != nil {
		t.Fatalf("the restarted drive brought the run up to the tip: %v", err)
	}
}

// TestADriveGoesOnOverAHandPullOfReviewedHooks: while the first lane runs,
// a reviewed hook change lands on origin and the person pulls it into the
// drive's checkout by hand; the drive takes it in and runs every lane,
// where it used to end at its next comparison. Watched failing first: the
// drive ended refused, naming .githooks/pre-commit.
func TestADriveGoesOnOverAHandPullOfReviewedHooks(t *testing.T) {
	w, o := newFFWorld(t)
	w.hooked(hookV1)
	w.once(StageBrief, func() {
		w.peerHook(hookV2)
		handPull(w.repo)
	})
	w.run(o)
	if lanes := w.lanesSeen(); len(lanes) != 3 {
		t.Fatalf("every lane ran: %v\n%s", lanes, w.said())
	}
}

// waitedOn runs tm's pass comparison under a context its first wait ends,
// and returns what the drive said, failing the test unless the drive waited
// and ended on that end, with what it holds unchanged.
func waitedOn(t *testing.T, repo *gittest.Repo, setup func(), want ...string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tm, said := heldTerminal(t, repo, cancel)
	setup()
	ended, err := tm.holdAtPass(ctx)
	lines := strings.Join(*said, "\n")
	if err != nil || ended != TerminalKilled {
		t.Fatalf("the drive waits on the change until its own end: %q %v\n%s", ended, err, lines)
	}
	for _, w := range want {
		if !strings.Contains(lines, w) {
			t.Fatalf("the wait says %q:\n%s", w, lines)
		}
	}
	if mustRefusal(t, heldBeforeGit(repo.Root(), tm.o.Options.remote)) == nil {
		t.Fatal("the change was taken in")
	}
}

// TestAReviewedHookCopiedInBeforeAFetchIsFetchedAndTakenIn: the hook stands
// as origin's new tip holds it while the repository has not fetched that
// tip; the drive fetches it, with the hooks off, and takes the hook in,
// where it used to wait for the person to fetch.
func TestAReviewedHookCopiedInBeforeAFetchIsFetchedAndTakenIn(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	tm, said := heldTerminal(t, repo, func() { t.Fatal("the drive waited on a reviewed hook change it could fetch") })
	tip := peerHookLands(t, repo, bare, hookV2)
	writeMode(t, filepath.Join(repo.Root(), ".githooks", "pre-commit"), hookV2, 0o755)
	if tipHeld(repo.Root(), tip) {
		t.Fatal("premise: the repository does not hold origin's tip")
	}
	ended, err := tm.holdAtPass(context.Background())
	if err != nil || ended != "" {
		t.Fatalf("the drive fetches the tip and takes the hook in: %q %v\n%s", ended, err, strings.Join(*said, "\n"))
	}
	if !tipHeld(repo.Root(), tip) {
		t.Fatal("the drive fetched origin's tip")
	}
}

// TestAHookOriginsTipHoldsOnAnotherHistoryIsNotTakenIn: origin's default
// branch was moved to a history that does not carry the drive's checkout
// forward, holding the hook as it now stands; the drive waits rather than
// prove the hook against it.
func TestAHookOriginsTipHoldsOnAnotherHistoryIsNotTakenIn(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	waitedOn(t, repo, func() {
		other := filepath.Join(t.TempDir(), "other")
		repo.Git("clone", "-q", bare, other)
		peer := gittest.OpenRepo(t, other)
		peer.Git("checkout", "-q", "--orphan", "elsewhere")
		writeMode(t, filepath.Join(other, ".githooks", "pre-commit"), hookV2, 0o755)
		peer.Commit("another history")
		peer.Git("push", "-q", "-f", "origin", "elsewhere:main")
		writeMode(t, filepath.Join(repo.Root(), ".githooks", "pre-commit"), hookV2, 0o755)
	}, "does not descend from the commit the drive's checkout stands on")
}

// TestAHookRemovedFromTheMainCheckoutIsNotTakenIn: a hook of the person's
// own in the main checkout's hooks, which origin's tip does not hold, is
// removed while a drive in a linked worktree holds it; the drive waits
// rather than run its git without it.
func TestAHookRemovedFromTheMainCheckoutIsNotTakenIn(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	repo.Git("config", "core.hooksPath", filepath.Join(repo.Root(), ".githooks"))
	own := filepath.Join(repo.Root(), ".githooks", "pre-push")
	writeMode(t, own, "#!/bin/sh\n# the person's own scanner\nexit 0\n", 0o755)
	wt := filepath.Join(t.TempDir(), "drive")
	repo.Git("worktree", "add", "-q", "-b", "drive", wt)
	waitedOn(t, gittest.OpenRepo(t, wt), func() {
		if err := os.Remove(own); err != nil {
			t.Fatal(err)
		}
	}, "pre-push (removed)")
}

// TestAFileTheRangeChangedIsTakenOnceItStandsAsTheTipHoldsIt: a held file a
// boundary's fast-forward changed is written over before the new reading,
// so the drive waits; once the tip's bytes are put back there, the drive
// takes the move's reading and runs every lane, where the old hold left it
// waiting to its end.
func TestAFileTheRangeChangedIsTakenOnceItStandsAsTheTipHoldsIt(t *testing.T) {
	w, o := newFFWorld(t)
	w.repo.Write("held.attributes", "*.txt text\n")
	w.repo.Commit("attributes")
	w.repo.Git("config", "core.attributesFile", "held.attributes")
	w.repo.Git("push", "-q", "origin", "main")
	w.repo.Git("fetch", "-q", "origin")
	w.once(StageBrief, func() { w.land(map[string]string{"held.attributes": "*.md text\n"}) })
	w.onSay = func(s string) {
		if strings.HasPrefix(s, "fast-forwarded this checkout") {
			w.repo.Write("held.attributes", "* text eol=crlf\n")
		}
	}
	sleep := o.Sleep
	o.Sleep = func(ctx context.Context, d time.Duration) {
		w.repo.Write("held.attributes", "*.md text\n")
		sleep(ctx, d)
	}
	w.run(o)
	if lanes := w.lanesSeen(); len(lanes) != 3 {
		t.Fatalf("every lane ran once the file stood as the tip holds it: %v\n%s", lanes, w.said())
	}
}

// TestAGitDirectorysHooksLinkedIntoTheTreeAreNotTakenIn: with no
// core.hooksPath the drive's git runs the git directory's hooks; an agent
// copies what stands there into the tree's .githooks, whose files origin's
// tip holds, and makes the git directory's hooks a link to it. Every new
// entry then holds bytes the tip holds at .githooks, but its path is the git
// directory's, which no tip holds, so the drive waits rather than run the
// tree's files as its hooks.
func TestAGitDirectorysHooksLinkedIntoTheTreeAreNotTakenIn(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	repo.Git("config", "--unset", "core.hooksPath")
	gitHooks := filepath.Join(repo.Root(), ".git", "hooks")
	if err := os.MkdirAll(gitHooks, 0o755); err != nil {
		t.Fatal(err)
	}
	waitedOn(t, repo, func() {
		tree := filepath.Join(repo.Root(), ".githooks")
		entries, err := os.ReadDir(gitHooks)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			b, err := os.ReadFile(filepath.Join(gitHooks, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			info, _ := e.Info()
			writeMode(t, filepath.Join(tree, e.Name()), string(b), info.Mode().Perm())
		}
		if err := os.RemoveAll(gitHooks); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(tree, gitHooks); err != nil {
			t.Fatal(err)
		}
	}, "pre-commit")
}
