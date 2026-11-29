package loop

// terminal_ff_start_test.go holds the fast-forward a drive makes of its own
// checkout as it starts (spc-2611251808377435, step 4): one ask of origin
// serves the fast-forward and the proof of the checkout's hooks, a checkout
// behind a tip with other hooks is brought up to it and starts, and where the
// fast-forward is declined the start says so once, or, where the hooks then
// differ, refuses naming what blocked it. Watched failing: on the branch
// before the wiring, a checkout behind a tip with other hooks was refused, a
// checkout with no hooks in its tree asked origin nothing and stayed behind,
// and no refusal named what blocked the fast-forward.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

// countAsks wraps the ask of origin, counting it, and runs after once, just
// after origin's first answer.
func countAsks(t *testing.T, after func()) *int {
	t.Helper()
	was := remoteHeadTip
	t.Cleanup(func() { remoteHeadTip = was })
	n := 0
	remoteHeadTip = func(ctx context.Context, git func(context.Context, string, ...string) (string, error), root, remote string) (string, string, error) {
		n++
		branch, tip, err := was(ctx, git, root, remote)
		if n == 1 && after != nil {
			after()
		}
		return branch, tip, err
	}
	return &n
}

// startSaying runs a drive's start in repo, its context already ended, and
// returns the terminal, the start's error and every line it said.
func startSaying(t *testing.T, repo *gittest.Repo) (*terminal, error, *[]string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	said := &[]string{}
	tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: func(s string) { *said = append(*said, s) }})
	_, err := tm.run(ctx)
	return tm, err, said
}

// originOf is the bare origin repo's checkout pushes to.
func originOf(repo *gittest.Repo) string { return repo.Git("remote", "get-url", "origin") }

// peerChangesHook has a second clone of bare land a third reviewed pre-commit
// on origin's main, which repo has not fetched.
func peerChangesHook(t *testing.T, repo *gittest.Repo, bare string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", bare, other)
	peer := gittest.OpenRepo(t, other)
	writeHook(t, peer, "pre-commit", "#!/bin/sh\n# a third reviewed pre-commit\nexit 0\n")
	peer.Commit("a third hook change")
	peer.Git("push", "-q", "origin", "main")
}

// behindWithNotes is behindCheckout with notes/a.md tracked and changed by
// the reviewed commit beside the hook: a path a person may have dirty. It
// returns the repository, the commit it stands on and origin's tip.
func behindWithNotes(t *testing.T) (*gittest.Repo, string, string) {
	t.Helper()
	repo, _, _ := hookedOrigin(t)
	repo.Write("notes/a.md", "one\n")
	repo.Commit("notes")
	repo.Git("push", "-q", "origin", "main")
	first := repo.Git("rev-parse", "main")
	writeHook(t, repo, "pre-commit", hookV2)
	repo.Write("notes/a.md", "two\n")
	repo.Commit("a reviewed hook change, with notes")
	merged := repo.Git("rev-parse", "main")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	repo.Git("reset", "-q", "--hard", first)
	return repo, first, merged
}

// hooksOff is hookedOrigin with no hooks directory in the tree for git to
// run: the start has no hooks to prove.
func hooksOff(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	repo, bare, _ := hookedOrigin(t)
	repo.Git("config", "--unset", "core.hooksPath")
	return repo, bare
}

// outsideTier is a checkout's snapshot without the local tier, where the
// drive's start writes its own state.
func outsideTier(s map[string]string) map[string]string {
	for k := range s {
		if strings.HasPrefix(k, "file .abcd/.work.local") {
			delete(s, k)
		}
	}
	return s
}

// headIs fails the test unless repo's HEAD and its main are at want.
func headIs(t *testing.T, repo *gittest.Repo, want, why string) {
	t.Helper()
	if head, main := repo.Git("rev-parse", "HEAD"), repo.Git("rev-parse", "refs/heads/main"); head != want || main != want {
		t.Fatalf("%s: HEAD %s, main %s, want %s", why, head, main, want)
	}
}

// TestOriginIsAskedOnceAtAStart: one ask of origin serves the fast-forward
// and the proof of the hooks, so a tip origin moves to after its answer, with
// other hooks again, does not refuse a start that has just caught up; and a
// checkout with no hooks in its tree is asked too, and brought up to the tip.
func TestOriginIsAskedOnceAtAStart(t *testing.T) {
	t.Run("hooks proved against the tip the fast-forward took", func(t *testing.T) {
		repo, merged := behindCheckout(t)
		bare := originOf(repo)
		asked := countAsks(t, func() { peerChangesHook(t, repo, bare) })
		tm, err, _ := startSaying(t, repo)
		if err != nil || tm.o.Options.remote == nil {
			t.Fatalf("the drive starts on the tip it was answered: %v", err)
		}
		if *asked != 1 {
			t.Fatalf("origin is asked once at a start, not %d times", *asked)
		}
		headIs(t, repo, merged, "the checkout is at the tip origin answered")
	})
	t.Run("no hooks in the tree", func(t *testing.T) {
		repo, bare := hooksOff(t)
		moved := peerPushes(t, repo, bare)
		asked := countAsks(t, nil)
		tm, err, said := startSaying(t, repo)
		if err != nil || tm.o.Options.remote == nil {
			t.Fatalf("the drive starts: %v", err)
		}
		if *asked != 1 {
			t.Fatalf("origin is asked once at a start, not %d times", *asked)
		}
		headIs(t, repo, moved, "the checkout is fast-forwarded to origin's tip")
		if !strings.Contains(strings.Join(*said, "\n"), "fast-forwarded this checkout to "+moved[:12]+" (1 commit)") {
			t.Fatalf("the start says the fast-forward on one line: %q", *said)
		}
	})
}

// TestAStartBehindATipWithOtherHooksFastForwardsAndStarts: the checkout the
// start used to refuse, behind a tip whose hooks differ, is fast-forwarded,
// says so on one line, and starts with the tip's hooks; with the fast-forward
// declined it still refuses, its remedy naming what blocked it before `git
// pull --ff-only`, and nothing in the checkout changes.
func TestAStartBehindATipWithOtherHooksFastForwardsAndStarts(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		repo, merged := behindCheckout(t)
		tm, err, said := startSaying(t, repo)
		if err != nil || tm.o.Options.remote == nil {
			t.Fatalf("the drive fast-forwards and starts: %v", err)
		}
		headIs(t, repo, merged, "the checkout is at origin's tip")
		if err := heldBeforeGit(repo.Root(), tm.o.Options.remote); err != nil {
			t.Fatalf("the hold the drive took is the one read after the fast-forward: %v", err)
		}
		if got := ffRead(t, filepath.Join(repo.Root(), ".githooks", "pre-commit")); got != hookV2 {
			t.Fatalf("the tip's hook stands in the checkout: %q", got)
		}
		lines := strings.Join(*said, "\n")
		if strings.Count(lines, "fast-forwarded this checkout to "+merged[:12]+" (1 commit)") != 1 {
			t.Fatalf("the start says the fast-forward once: %q", *said)
		}
	})
	t.Run("a dirty path the tip changes", func(t *testing.T) {
		repo, first, _ := behindWithNotes(t)
		repo.Write("notes/a.md", "mine\n")
		before := outsideTier(ffSnapshot(t, repo, false))
		tm, err, said := startSaying(t, repo)
		r := startRefused(t, tm, err, "the checkout is behind origin's tip")
		at, pull := strings.Index(r.Remedy, "notes/a.md"), strings.Index(r.Remedy, "git pull --ff-only")
		if at < 0 || pull < 0 || at > pull || !strings.Contains(r.Remedy, "uncommitted changes") {
			t.Fatalf("the remedy names the dirty path before `git pull --ff-only`: %+v", r)
		}
		headIs(t, repo, first, "nothing moved")
		ffSame(t, before, outsideTier(ffSnapshot(t, repo, false)))
		if !strings.Contains(strings.Join(*said, "\n"), "was not fast-forwarded") {
			t.Fatalf("the declined fast-forward is said: %q", *said)
		}
	})
	t.Run("a lane in progress on disk", func(t *testing.T) {
		repo, _ := behindCheckout(t)
		first := repo.Git("rev-parse", "HEAD")
		start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
		if err != nil {
			t.Fatal(err)
		}
		tm, err, said := startSaying(t, repo)
		r := startRefused(t, tm, err, "the checkout is behind origin's tip")
		at, pull := strings.Index(r.Remedy, "a lane of run "+start.RunID+" is in progress"), strings.Index(r.Remedy, "git pull --ff-only")
		if at < 0 || pull < 0 || at > pull {
			t.Fatalf("the remedy names the lane before `git pull --ff-only`: %+v", r)
		}
		headIs(t, repo, first, "no fast-forward is made under a lane in progress")
		if n := strings.Count(strings.Join(*said, "\n"), "a lane of run "+start.RunID+" is in progress"); n != 1 {
			t.Fatalf("the start says once that a lane holds the fast-forward back, naming the run: %q", *said)
		}
	})
}

// TestAStartsFastForwardHoldsWhatTheDriveRead: a held setting changed between
// the start's reading and the merge refuses the start with nothing moved, and
// a tracking ref moved by hand is not what the start fast-forwards to.
func TestAStartsFastForwardHoldsWhatTheDriveRead(t *testing.T) {
	t.Run("a setting changed before the merge", func(t *testing.T) {
		repo, bare := hooksOff(t)
		peerPushes(t, repo, bare)
		repo.Git("fetch", "-q", "origin")
		first := repo.Git("rev-parse", "HEAD")
		countAsks(t, func() { repo.Git("config", "filter.x.clean", "cat") })
		tm, err, _ := startSaying(t, repo)
		if r := mustRefusal(t, err); !strings.Contains(r.Reason, "before it fast-forwarded the checkout") {
			t.Fatalf("the comparison before the merge refuses the start: %+v", r)
		}
		if tm.o.Options.remote != nil {
			t.Fatal("nothing is held")
		}
		headIs(t, repo, first, "nothing moved")
	})
	t.Run("a tracking ref moved by hand", func(t *testing.T) {
		repo, _ := hooksOff(t)
		first := repo.Git("rev-parse", "HEAD")
		repo.Write("planted.txt", "x\n")
		repo.Commit("planted")
		planted := repo.Git("rev-parse", "HEAD")
		repo.Git("update-ref", "refs/remotes/origin/main", planted)
		repo.Git("reset", "-q", "--hard", first)
		tm, err, said := startSaying(t, repo)
		if err != nil || tm.o.Options.remote == nil {
			t.Fatalf("the drive starts: %v", err)
		}
		headIs(t, repo, first, "the checkout stays at the tip origin reports")
		if strings.Contains(strings.Join(*said, "\n"), "fast-forward") {
			t.Fatalf("a checkout level with origin's answer says nothing: %q", *said)
		}
	})
}

// TestADeclinedFastForwardAtTheStartIsSaidOnce: where the checkout's hooks
// match the tip, a declined fast-forward does not stop the start, and is said
// once, naming what is in the way, and not again while its reason stands.
func TestADeclinedFastForwardAtTheStartIsSaidOnce(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	peerPushes(t, repo, bare)
	first := repo.Git("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(repo.Root(), "notes.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var said []string
	tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: func(s string) { said = append(said, s) }})
	for range 2 {
		if _, err := tm.startHold(); err != nil {
			t.Fatalf("a declined fast-forward does not stop the start: %v", err)
		}
	}
	headIs(t, repo, first, "nothing moved")
	lines := strings.Join(said, "\n")
	if strings.Count(lines, "commit behind origin/main and was not fast-forwarded") != 1 || !strings.Contains(lines, "notes.txt") {
		t.Fatalf("the declined fast-forward is said once, naming the path: %q", said)
	}
}

// peerLands has a second clone of bare land files on origin's main, which
// repo has not fetched, and returns origin's new tip.
func peerLands(t *testing.T, repo *gittest.Repo, bare string, files map[string]string) string {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", bare, other)
	peer := gittest.OpenRepo(t, other)
	for p, c := range files {
		peer.Write(p, c)
	}
	peer.Commit("landed elsewhere")
	peer.Git("push", "-q", "origin", "main")
	return peer.Git("rev-parse", "main")
}

// startsUnmoved fails the test unless the drive started with HEAD at first
// and said, once, that the checkout was not fast-forwarded, naming want.
func startsUnmoved(t *testing.T, repo *gittest.Repo, first, want string) {
	t.Helper()
	tm, err, said := startSaying(t, repo)
	if err != nil || tm.o.Options.remote == nil {
		t.Fatalf("the drive starts: %v", err)
	}
	headIs(t, repo, first, "nothing moved")
	lines := strings.Join(*said, "\n")
	if strings.Count(lines, "this checkout was not fast-forwarded: ") != 1 || !strings.Contains(lines, want) {
		t.Fatalf("the start says once why it did not fast-forward, naming %q: %q", want, *said)
	}
}

// TestAStartWithNoHooksInItsTreeGoesOnWithoutATip (dcn-2611282233438233):
// where the checkout has no hooks in its tree, an ask of origin that fails, a
// tip still not held once fetched, and a fetch that fails each leave the
// checkout as it stands, say why once, and start.
func TestAStartWithNoHooksInItsTreeGoesOnWithoutATip(t *testing.T) {
	t.Run("an ask that fails", func(t *testing.T) {
		repo, _ := hooksOff(t)
		first := repo.Git("rev-parse", "HEAD")
		was := remoteHeadTip
		t.Cleanup(func() { remoteHeadTip = was })
		remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
			return "", "", errors.New("fatal: unable to access 'https://origin.invalid/x.git/': Could not resolve host: origin.invalid")
		}
		startsUnmoved(t, repo, first, "origin could not be asked for its default branch's tip")
	})
	t.Run("a tip not held once fetched", func(t *testing.T) {
		repo, _ := hooksOff(t)
		first := repo.Git("rev-parse", "HEAD")
		was := remoteHeadTip
		t.Cleanup(func() { remoteHeadTip = was })
		remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
			return "main", strings.Repeat("1", 40), nil
		}
		startsUnmoved(t, repo, first, "does not hold even once it fetched")
	})
	t.Run("a fetch that fails", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads a directory whatever its mode")
		}
		repo, bare := hooksOff(t)
		peerPushes(t, repo, bare)
		first := repo.Git("rev-parse", "HEAD")
		countAsks(t, func() { chmod(t, bare, 0) })
		t.Cleanup(func() { _ = os.Chmod(bare, 0o755) })
		startsUnmoved(t, repo, first, "git could not fetch origin's main")
	})
}

// TestAStartGoesOnPastAJudgementItCannotRead (dcn-2611282233436175): runs'
// state that cannot be read, and a read of the checkout the judge cannot
// take, each leave the checkout as it stands, say so once, and start; a merge
// that stopped part-way refuses the start, naming what it wrote.
func TestAStartGoesOnPastAJudgementItCannotRead(t *testing.T) {
	t.Run("runs' state that cannot be read", func(t *testing.T) {
		repo, bare := hooksOff(t)
		peerPushes(t, repo, bare)
		first := repo.Git("rev-parse", "HEAD")
		id := "run-" + strings.Repeat("7", 16)
		if err := fsutil.EnsureRealDirAll(repo.Root(), runRel(id), dirPerm); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(id))), []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
		startsUnmoved(t, repo, first, "the runs in this checkout could not be read")
	})
	t.Run("a read of the checkout the judge cannot take", func(t *testing.T) {
		repo, bare := hooksOff(t)
		peerPushes(t, repo, bare)
		first := repo.Git("rev-parse", "HEAD")
		repo.Git("config", "filter.a=b.clean", "cat")
		startsUnmoved(t, repo, first, "what stands in it could not be read")
	})
	t.Run("a merge that stopped part-way", func(t *testing.T) {
		repo, bare := hooksOff(t)
		repo.Write(".gitattributes", "*.bin filter=boom\n")
		repo.Commit("attributes")
		repo.Git("push", "-q", "origin", "main")
		repo.Git("config", "filter.boom.smudge", "false")
		repo.Git("config", "filter.boom.required", "true")
		peerLands(t, repo, bare, map[string]string{"a.txt": "a\n", "z.bin": "z\n"})
		tm, err, _ := startSaying(t, repo)
		r := startRefused(t, tm, err, "did not finish")
		if !strings.Contains(r.Reason, "a.txt") || !strings.Contains(r.Remedy, "git status") {
			t.Fatalf("the refusal names what the merge wrote and sends the person to look: %+v", r)
		}
	})
}

// TestARefusalAfterTheStartMovedTheCheckoutSaysSo: a start that fast-forwarded
// and is then refused does not say nothing was made.
func TestARefusalAfterTheStartMovedTheCheckoutSaysSo(t *testing.T) {
	repo, merged := behindCheckout(t)
	writeMode(t, filepath.Join(repo.Root(), ".githooks", "notes.txt"), "x\n", 0o644)
	tm, err, _ := startSaying(t, repo)
	r := startRefused(t, tm, err, "files git does not track")
	headIs(t, repo, merged, "the start fast-forwarded first")
	if !strings.Contains(r.Remedy, "the start had fast-forwarded the checkout to "+merged[:12]+"; nothing else was made") {
		t.Fatalf("the remedy says the checkout moved: %+v", r)
	}
}

// TestAStartWhoseHoldCannotBeReadAgainAfterItMovedSaysSo: a start whose
// fast-forward brought in more hooks than the drive can hold, so the hold
// cannot be read again after the move, is refused saying the checkout was
// fast-forwarded, not that nothing was made.
func TestAStartWhoseHoldCannotBeReadAgainAfterItMovedSaysSo(t *testing.T) {
	repo, merged := behindCheckoutWith(t, func(up *gittest.Repo) {
		for i := range maxHookEntries + 1 {
			up.Write(fmt.Sprintf(".githooks/many/h%04d", i), "x\n")
		}
	})
	tm, err, _ := startSaying(t, repo)
	r := startRefused(t, tm, err, "hooks directory holds more than")
	headIs(t, repo, merged, "the start fast-forwarded first")
	if strings.Contains(r.Remedy, "nothing was made") || !strings.Contains(r.Remedy, "the start had fast-forwarded the checkout to "+merged[:12]+"; nothing else was made") {
		t.Fatalf("the remedy says the checkout moved: %+v", r)
	}
}

// TestAStartErrorAfterTheMoveIsWordedAsMoved: an error that is not yet a
// refusal, met after the start's fast-forward moved the checkout, is worded
// as a refusal that says the checkout was fast-forwarded; with no move it is
// left for the start's refusal to word as before.
func TestAStartErrorAfterTheMoveIsWordedAsMoved(t *testing.T) {
	root := t.TempDir()
	tip := strings.Repeat("c", 40)
	for _, err := range []error{
		errors.New("a read failed"),
		&readFailure{what: "reading a setting", why: "no answer"},
		errHooksPastCap,
	} {
		r, ok := AsRefusal(movedRefusal(root, tip, err))
		if !ok || strings.Contains(r.Remedy, "nothing was made") || !strings.Contains(r.Remedy, "the start had fast-forwarded the checkout to "+tip[:12]+"; nothing else was made") {
			t.Fatalf("an error after the move says the checkout moved: %v -> %+v", err, r)
		}
	}
	plain := errors.New("a read failed")
	if got := movedRefusal(root, "", plain); got != plain {
		t.Fatalf("with no move the error is left as it is: %v", got)
	}
}

// behindCheckoutWith is behindCheckout with change made in the reviewed commit
// on origin's main beside the hook change: the checkout is reset behind it.
func behindCheckoutWith(t *testing.T, change func(*gittest.Repo)) (*gittest.Repo, string) {
	t.Helper()
	repo, _, first := hookedOrigin(t)
	writeHook(t, repo, "pre-commit", hookV2)
	change(repo)
	repo.Commit("a reviewed change")
	merged := repo.Git("rev-parse", "main")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	repo.Git("reset", "-q", "--hard", first)
	return repo, merged
}
