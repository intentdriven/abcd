package runner

// gatefence_test.go holds a fenced launch to the load gate it is served
// (spc-2610161751056096, steps 10 and 16).

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/gittest"
)

// shelled is req with a shell, as a role that runs the load gate has one.
func shelled(req Request) Request {
	req.Tools, req.Base = []string{"Read", "Bash"}, strings.Repeat("a", 40)
	return req
}

// A fenced launch with a shell is named a gate directory that lies where abcd
// keeps them, may write its ask/ and nothing else of it, may read its answers,
// and is refused the owner lock. The directory goes when the launch ends.
func TestAFencedShellLaunchIsServedItsGate(t *testing.T) {
	fencedHere(t)
	withGit := gitLater(t)
	inOwnRepository(t)
	f := newFake(t, "ok", Claude)
	withGit()
	req, home := workRequest(t, f, "implementer")
	stand := &standFence{}
	if _, err := fencedDispatch(t, stand, shelled(req)); err != nil || stand.wraps() != 1 {
		t.Fatalf("%d wraps: %v", stand.wraps(), err)
	}
	dir, ok := envValue(stand.env[0], GateDirEnv)
	if !ok {
		t.Fatal("the launch is named no gate directory")
	}
	if in := abcdhome.Path(home, "fence", "gate"); filepath.Dir(dir) != in {
		t.Errorf("the gate directory is %s, not one in %s", dir, in)
	}
	p := stand.policies[0]
	ask, answer, lock := filepath.Join(dir, gateAskDir), filepath.Join(dir, gateAnswerDir), filepath.Join(dir, gateOwnerLock)
	if !slices.Contains(p.Write, ask) || slices.Contains(p.Write, dir) || slices.Contains(p.Write, answer) {
		t.Errorf("the policy writes %q", p.Write)
	}
	if !slices.Contains(p.Read, answer) || slices.Contains(p.Read, dir) || slices.Contains(p.Read, lock) {
		t.Errorf("the policy reads %q", p.Read)
	}
	if !slices.Contains(p.ReadDeny, lock) || !slices.Contains(p.WriteDeny, lock) || !slices.Contains(p.WriteDeny, answer) {
		t.Errorf("the policy denies reads of %q and writes of %q", p.ReadDeny, p.WriteDeny)
	}
	orders := filepath.Join(dir, "order")
	if slices.Contains(p.Write, orders) || slices.Contains(p.Read, orders) ||
		!slices.Contains(p.ReadDeny, orders) || !slices.Contains(p.WriteDeny, orders) {
		t.Errorf("the orders' folder is not refused: %q %q", p.ReadDeny, p.WriteDeny)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the gate directory outlived the launch: %v", err)
	}
}

// A fenced launch with no shell is served no gate, and a gate directory named
// to abcd itself does not reach it.
func TestAFencedLaunchWithNoShellIsServedNoGate(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	t.Setenv(GateDirEnv, "/some/other/gate")
	stand := &standFence{}
	if _, err := fencedDispatch(t, stand, req); err != nil || stand.wraps() != 1 {
		t.Fatalf("%d wraps: %v", stand.wraps(), err)
	}
	if dir, ok := envValue(stand.env[0], GateDirEnv); ok {
		t.Errorf("the launch is named the gate directory %s", dir)
	}
}

// A drive starts a copy of abcd it holds, and that copy serves a gate as the
// file the process started from does.
func TestTheCopyADriveHoldsServesAGate(t *testing.T) {
	held, release, err := RunFromCopy(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	t.Chdir(t.TempDir())
	beside := gateSweepBeside
	t.Cleanup(func() { gateSweepBeside = beside })
	gateSweepBeside = func(string, *gateLines) {}
	s, err := newGateServerIn("", held, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
}

// A launch that would be served a gate is refused where a folder it may write
// holds the checkout abcd runs in.
func TestALaunchServedAGateMayNotWriteAboutAbcdsCheckout(t *testing.T) {
	fencedHere(t)
	git, err := exec.LookPath("git") // before newFake, which leaves PATH the fakes alone
	if err != nil {
		t.Fatal(err)
	}
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	// git is how abcd finds the checkout it runs in.
	t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+filepath.Dir(git))
	own := filepath.Join(req.Dir, "own")
	cmd := exec.Command(git, "init", "-q", "--template=", own)
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	t.Chdir(own)
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{})
	_, err = newHarness(t, cfg, true).d.Dispatch(context.Background(), shelled(req))
	wantFenced(t, err, "a write folder that holds abcd's checkout")
	if stand.asked != 0 || f.launched(Claude) {
		t.Errorf("%d wraps were asked for", stand.asked)
	}
}
