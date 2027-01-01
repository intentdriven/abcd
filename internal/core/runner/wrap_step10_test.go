package runner

// wrap_step10_test.go is the rest of spc-2610161751056096 step 10 at the
// launch point: what a failed or swapped launch comes to, what is judged
// before the wrap, and the login's verdicts behind it.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// fencedDispatch runs one fenced implementer in f's directory through stand.
func fencedDispatch(t *testing.T, stand *standFence, req Request) (Outcome, error) {
	t.Helper()
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{})
	return newHarness(t, cfg, true).d.Dispatch(context.Background(), req)
}

// TestAWrapperThatEndsWithoutAResultIsAFailedLaunch, whatever its exit, and
// the wrap's cleanup runs on every way a launch ends. Behind a fence that went
// up, what failed is the harness's launch; a wrapper that could not be started
// is the fence's failure.
func TestAWrapperThatEndsWithoutAResultIsAFailedLaunch(t *testing.T) {
	fencedHere(t)
	for name, c := range map[string]struct {
		as     []string
		reason Reason
	}{
		"a clean exit":          {[]string{"/usr/bin/true"}, ReasonUnparsable},
		"a failing exit":        {[]string{"/usr/bin/false"}, ReasonFailed},
		"a wrapper not on disk": {[]string{"/nonexistent/wrapper"}, ReasonFenced},
		// What a command prints says nothing of the fence.
		"the fence's words, printed by the command": {[]string{"/bin/sh", "-c", "echo 'abcd fence: not up' >&2; exit 1"}, ReasonFailed},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			req, _ := workRequest(t, f, "implementer")
			stand := &standFence{as: c.as}
			out, err := fencedDispatch(t, stand, req)
			if out.Answer != nil {
				t.Errorf("it was taken as a clean launch: %+v", out.Answer)
			}
			fl := out.Failure
			if fl == nil && !errors.As(err, &fl) {
				t.Fatalf("no failure: %v, %+v", err, out)
			}
			if fl.Reason != c.reason {
				t.Errorf("reason %s, want %s: %v", fl.Reason, c.reason, fl)
			}
			if c.reason == ReasonFenced && (out.Handoff || out.Fallback != nil) {
				t.Errorf("another route was taken: %+v", out)
			}
			if stand.wraps() != stand.cleaned || stand.cleaned == 0 {
				t.Errorf("%d wraps and %d cleanups", stand.wraps(), stand.cleaned)
			}
		})
	}
}

// TestTheHarnessIsAdmittedBeforeItIsWrapped: one that lies in the folder the
// role runs in is refused, and nothing is wrapped.
func TestTheHarnessIsAdmittedBeforeItIsWrapped(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	if err := os.Rename(filepath.Join(f.bin, Claude), filepath.Join(req.Dir, Claude)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", req.Dir)
	stand := &standFence{}
	out, _ := fencedDispatch(t, stand, req)
	if out.Answer != nil || stand.wraps() != 0 || f.launched(Claude) {
		t.Errorf("%d wraps, answer %+v", stand.wraps(), out.Answer)
	}
}

// TestALinkPutInPlaceOfAGrantedFolderRefusesTheNextLaunch: nothing is kept
// from the first launch's policy.
func TestALinkPutInPlaceOfAGrantedFolderRefusesTheNextLaunch(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	stand := &standFence{}
	if out, err := fencedDispatch(t, stand, req); err != nil || out.Answer == nil {
		t.Fatalf("the first launch: %+v %v", out, err)
	}
	elsewhere, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(elsewhere, "brief.md"), []byte("# brief\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(req.Dir, req.Dir+".was"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, req.Dir); err != nil {
		t.Fatal(err)
	}
	_, err = fencedDispatch(t, stand, req)
	wantFenced(t, err, "a link in place of the folder")
	if stand.wraps() != 1 {
		t.Errorf("%d wraps", stand.wraps())
	}
}

// TestAHomeVariableDoesNotMoveTheStoresDenied: they are the account's own,
// where a drive's HOME is a stage's.
func TestAHomeVariableDoesNotMoveTheStoresDenied(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, home := workRequest(t, f, "implementer")
	stage := t.TempDir()
	t.Setenv("HOME", stage)
	stand := &standFence{}
	if out, err := fencedDispatch(t, stand, req); err != nil || out.Answer == nil {
		t.Fatalf("the launch: %+v %v", out, err)
	}
	for _, store := range []string{".ssh", ".aws", ".codex"} {
		if !slices.Contains(stand.policies[0].ReadDeny, filepath.Join(home, store)) {
			t.Errorf("the account's %s is not refused: %q", store, stand.policies[0].ReadDeny)
		}
	}
}

// TestTheLimitProbeStartsThroughTheWrap.
func TestTheLimitProbeStartsThroughTheWrap(t *testing.T) {
	fencedHere(t)
	w := newReproveWorld(t, "")
	standHome(t, w.p.PersonHome)
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{})
	p := cfg.FenceProfile(w.p)
	_, _ = cfg.Walled(p).ProbeLimit(context.Background(), "implementer", "")
	if stand.wraps() != 1 || stand.cleaned != 1 {
		t.Fatalf("%d wraps and %d cleanups", stand.wraps(), stand.cleaned)
	}
	stand.refuse = errors.New("no")
	_, fl := cfg.Walled(p).ProbeLimit(context.Background(), "implementer", "")
	if fl == nil || fl.Reason != ReasonFenced {
		t.Errorf("a probe whose wrap fails: %v", fl)
	}
}

// TestALoginStatusGivesTheSameVerdictBehindTheFence: logged in, logged out and
// no answer.
func TestALoginStatusGivesTheSameVerdictBehindTheFence(t *testing.T) {
	fencedHere(t)
	for name, c := range map[string]struct {
		reply            string
		loggedIn, answer bool
	}{
		"logged in":  {`printf '{"loggedIn":true}'; exit 0`, true, true},
		"logged out": {`printf '{"loggedIn":false}'; exit 1`, false, true},
		"no answer":  {`exit 1`, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newReproveWorld(t, "")
			harnessScript(t, w.first, "first", "2.1.319", "case \"$*\" in *auth*status*) "+c.reply+";; esac\n")
			if _, err := WriteWallSettings(w.p, w.c.approver); err != nil {
				t.Fatal(err)
			}
			standHome(t, w.p.PersonHome)
			stand := &standFence{}
			err := CheckLogin(context.Background(), fencedOwn(t).WithFence(stand, fence.Evidence{}).FenceProfile(w.p))
			var none *NoVerdictError
			var we *WallError
			switch {
			case c.loggedIn && err != nil:
				t.Fatalf("logged in: %v", err)
			case !c.loggedIn && c.answer && (errors.As(err, &none) || !errors.As(err, &we) || we.Wall != WallLogin):
				t.Fatalf("logged out: %v", err)
			case !c.answer && !errors.As(err, &none):
				t.Fatalf("no answer: %v", err)
			}
			if stand.wraps() != 1 {
				t.Errorf("%d wraps", stand.wraps())
			}
		})
	}
}

// TestAHarnessProvedAgainBehindAWrapThatFailsIsFenced, never no answer.
func TestAHarnessProvedAgainBehindAWrapThatFailsIsFenced(t *testing.T) {
	fencedHere(t)
	w := newReproveWorld(t, "")
	standHome(t, w.p.PersonHome)
	w.update(t)
	stand := &standFence{refuse: errors.New("no")}
	_, err := ReproveHarness(context.Background(), fencedOwn(t).WithFence(stand, fence.Evidence{}).FenceProfile(w.p), w.c.approver)
	wantFenced(t, err, "a proof again whose wrap fails")
	if stand.asked == 0 {
		t.Error("no wrap was asked for, so the failure was not the wrap's")
	}
}

// TestTheProcessOnRecordIsTheWrapper, whose tree holds the harness.
func TestTheProcessOnRecordIsTheWrapper(t *testing.T) {
	dir := t.TempDir()
	at := filepath.Join(dir, "wrapper.pid")
	l := defaultLauncher()
	l.wrap = func(argv, env []string, _ *GateServer) (fence.Command, error) {
		wrapper := []string{"/bin/sh", "-c", `echo $$ > "$0"; "$@"; exit $?`, at}
		return fence.Command{Argv: append(wrapper, argv...), Env: env, Up: func() bool { return true }}, nil
	}
	var recorded []int
	ctx := context.WithValue(context.Background(), startedKey{}, func(pid int, _ time.Time) {
		if pid != 0 {
			recorded = append(recorded, pid)
		}
	})
	if _, err := l.run(ctx, Claude, "/usr/bin/true", nil, nil, dir, time.Minute); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorded) == 0 || strconv.Itoa(recorded[0]) != strings.TrimSpace(string(raw)) {
		t.Errorf("on record %v, the wrapper was %s", recorded, raw)
	}
}

// TestAWaiterUnderTheWrapperStillStopsTheClock.
func TestAWaiterUnderTheWrapperStillStopsTheClock(t *testing.T) {
	snap := machineload.Snapshot{HasProcs: true, Procs: []machineload.Proc{
		{PID: 10, PPID: 1, Name: "sandbox-exec"},
		{PID: 11, PPID: 10, Name: "bash"},
		{PID: 12, PPID: 11, Name: "claude"},
		{PID: 13, PPID: 12, Name: "abcd"},
	}}
	oldT, oldA := readTable, readArgs
	t.Cleanup(func() { readTable, readArgs = oldT, oldA })
	readTable = func() (machineload.Snapshot, error) { return snap, nil }
	readArgs = func([]int) (map[int][]string, error) {
		return map[int][]string{13: {"implement", "load", "--wait"}}, nil
	}
	if !queuedAtGate(10) {
		t.Error("a waiter under the wrapper was not seen")
	}
}
