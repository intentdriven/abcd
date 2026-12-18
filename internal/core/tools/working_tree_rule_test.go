//go:build unix

package tools

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// checkoutWithSubdir lays out a working tree at r.repo (a .git directory at
// its root), a subdirectory of it, and a program named tool in the tree's own
// bin folder, and returns the subdirectory and the program's path.
func checkoutWithSubdir(t *testing.T, r *rig, tool string) (sub, prog string) {
	t.Helper()
	sub = filepath.Join(r.repo, "pkg", "deep")
	bin := filepath.Join(r.repo, "bin")
	for _, d := range []string{filepath.Join(r.repo, ".git"), sub, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	prog = filepath.Join(bin, tool)
	if err := os.WriteFile(prog, []byte("#!/bin/sh\necho 8.30.1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return sub, prog
}

// TestAProgramAtTheCheckoutRootIsRefusedFromASubdirectory pins that the
// installer holds a program to the whole working tree its guard lies in, not
// to the guard directory alone: from a subdirectory, a program PATH finds in
// the checkout's own bin folder is refused and never run, as it is from the
// checkout's root. A tree that is the account's own home holds nothing.
func TestAProgramAtTheCheckoutRootIsRefusedFromASubdirectory(t *testing.T) {
	r := newRig(t)
	sub, prog := checkoutWithSubdir(t, r, "gitleaks")
	r.env["PATH"] = filepath.Dir(prog) + string(os.PathListSeparator) + r.env["PATH"]
	accountHomeIs(t, r.home)

	in := r.installer()
	in.Guard = sub
	if _, err := in.admit("gitleaks"); err == nil || !strings.Contains(err.Error(), "inside the repository") {
		t.Fatalf("admit from a subdirectory = %v, want the in-checkout refusal", err)
	}
	if !WithinTree(prog, prog, sub) {
		t.Error("WithinTree does not hold a program at the checkout's root to a guard in its subdirectory")
	}
	plan := in.Plan("gitleaks")
	if plan.Action == UseExisting || plan.Existing != nil {
		t.Errorf("the plan counts the program inside the checkout: %+v", plan)
	}
	for _, c := range r.fx.calls {
		if c[0] == prog {
			t.Fatalf("the program inside the checkout was run: %q", c)
		}
	}

	accountHomeIs(t, r.repo)
	if _, err := in.admit("gitleaks"); err != nil {
		t.Errorf("a program in the account home's own tree is refused from a subdirectory of it: %v", err)
	}
}

// TestAProgramIsNotAdmittedFromAHeldLane: the trees around a lane a fenced
// launch holds are named in a folder its agent writes, so they are not read,
// and a program in the main checkout or in another lane is refused for that
// rather than judged against the lane alone. Once the launch has ended it is
// refused as the repository's content, and one outside every tree is admitted.
func TestAProgramIsNotAdmittedFromAHeldLane(t *testing.T) {
	r := newRig(t)
	t.Setenv("HOME", r.home)
	accountHomeIs(t, r.home)
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("one")
	lane, other := filepath.Join(t.TempDir(), "lane"), filepath.Join(t.TempDir(), "other")
	repo.Git("worktree", "add", "-q", "-b", "lane", lane)
	repo.Git("worktree", "add", "-q", "-b", "other", other)
	in := r.installer()
	in.Guard = lane
	outside := t.TempDir()
	for _, dir := range []string{repo.Root(), other, outside} {
		if err := os.WriteFile(filepath.Join(dir, "gitleaks"), []byte("#!/bin/sh\necho 8.30.1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	admit := func(dir string) error {
		r.env["PATH"] = dir
		_, err := in.admit("gitleaks")
		return err
	}
	_, restore := gittest.HoldLane(t, lane)
	for _, dir := range []string{repo.Root(), other, outside} {
		prog := filepath.Join(dir, "gitleaks")
		if err := admit(dir); err == nil || !strings.Contains(err.Error(), "fenced launch") {
			t.Errorf("held: admit = %v, want the refusal that says a fenced launch holds the lane", err)
		}
		if !WithinTree(prog, prog, lane) {
			t.Error("held: WithinTree counts the program as outside every tree")
		}
	}
	if _, err := GuardForms(lane); !errors.Is(err, gitutil.ErrLaneHeld) {
		t.Errorf("held: GuardForms = %v, want the held lane's own error", err)
	}
	restore()
	for _, dir := range []string{repo.Root(), other} {
		if err := admit(dir); err == nil || !strings.Contains(err.Error(), "inside the repository") {
			t.Errorf("after the launch: admit = %v, want the in-checkout refusal", err)
		}
	}
	if err := admit(outside); err != nil {
		t.Errorf("after the launch: a program outside every tree is refused: %v", err)
	}
}
