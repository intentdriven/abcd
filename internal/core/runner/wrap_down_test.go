package runner

// wrap_down_test.go holds the launch point to a fence that does not go up
// (spc-2610161751056096 step 10): the launch is refused as not fenced, by the
// fence's own mark and never by what the command prints or how it exits.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestAFenceThatDoesNotGoUpIsFencedAndTakesNoOtherRoute: the role is handed to
// no host session, no receipt says anything fell back, and a walled stage, a
// login status, a wall proof and a limit probe each say the fence failed.
func TestAFenceThatDoesNotGoUpIsFencedAndTakesNoOtherRoute(t *testing.T) {
	fencedHere(t)
	said := []string{"/bin/sh", "-c", "echo 'abcd fence: the runtime does not take the settings abcd wrote' >&2; exit 1"}
	for name, as := range map[string][]string{"a role, a failing exit": said, "a role, a clean exit": {"/usr/bin/true"}} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			req, _ := workRequest(t, f, "implementer")
			cfg := fencedOwn(t).WithFence(&standFence{down: true, as: as}, fence.Evidence{})
			h := newHarness(t, cfg, true)
			out, err := h.d.Dispatch(context.Background(), req)
			wantDown(t, err, name)
			if out.Handoff || len(h.receipts) != 0 {
				t.Errorf("handed to the host %v, receipts %+v", out.Handoff, h.receipts)
			}
		})
	}
	t.Run("a role served a gate", func(t *testing.T) {
		withGit := gitLater(t)
		inOwnRepository(t)
		f := newFake(t, "ok", Claude)
		withGit()
		req, _ := workRequest(t, f, "implementer")
		stand := &standFence{down: true, as: said}
		h := newHarness(t, fencedOwn(t).WithFence(stand, fence.Evidence{}), true)
		_, err := h.d.Dispatch(context.Background(), shelled(req))
		wantDown(t, err, "a role served a gate")
		dir, ok := "", false
		if len(stand.env) == 1 {
			dir, ok = envValue(stand.env[0], GateDirEnv)
		}
		if !ok {
			t.Fatalf("the launch was named no gate folder: %d wraps", stand.wraps())
		}
		if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the gate folder outlived a fence that did not go up: %v", err)
		}
	})
	walled := func(t *testing.T) (*reproveWorld, *Config, string) {
		w := newReproveWorld(t, "")
		home := standHome(t, w.p.PersonHome)
		return w, fencedOwn(t).WithFence(&standFence{down: true, as: said}, fence.Evidence{}), home
	}
	t.Run("a walled stage", func(t *testing.T) {
		inOwnRepository(t)
		w, cfg, home := walled(t)
		// A dispatch's own adapter hands the approver this binary.
		if _, err := WriteWallSettings(w.p, selfBinary()); err != nil {
			t.Fatal(err)
		}
		dir, err := fence.NewWorkFolder(home, "")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte("# brief\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		req := shellRequest(w.f)
		req.Dir, req.Brief, req.Receipt = dir, filepath.Join(dir, "brief.md"), filepath.Join(dir, "receipt.json")
		h := newHarness(t, cfg.Walled(w.p), true)
		out, err := h.d.Dispatch(context.Background(), req)
		wantDown(t, err, "a walled stage")
		if out.Handoff || len(h.receipts) != 0 {
			t.Errorf("handed to the host %v, receipts %+v", out.Handoff, h.receipts)
		}
	})
	t.Run("a login status", func(t *testing.T) {
		w, cfg, _ := walled(t)
		wantDown(t, CheckLogin(context.Background(), cfg.FenceProfile(w.p)), "a login status")
	})
	t.Run("a wall proof", func(t *testing.T) {
		w, cfg, _ := walled(t)
		// A proof's approver is a real file, or no policy derives for it.
		self, err := os.Executable()
		if err == nil {
			self, err = filepath.EvalSymlinks(self)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := WriteWallSettings(w.p, self); err != nil {
			t.Fatal(err)
		}
		wantDown(t, ProveWall(context.Background(), cfg.FenceProfile(w.p), self), "a wall proof")
	})
	t.Run("a limit probe", func(t *testing.T) {
		w, cfg, _ := walled(t)
		_, fl := cfg.Walled(cfg.FenceProfile(w.p)).ProbeLimit(context.Background(), "implementer", "")
		if fl == nil {
			t.Fatal("a probe whose fence did not go up reported nothing")
		}
		wantDown(t, fl, "a limit probe")
	})
}

// wantDown is wantFenced for a fence that did not go up, and for no other
// reason of the fence's.
func wantDown(t *testing.T, err error, at string) {
	t.Helper()
	wantFenced(t, err, at)
	if err != nil && !strings.Contains(err.Error(), "the fence did not go up") {
		t.Errorf("%s: it was refused for another reason: %v", at, err)
	}
}
