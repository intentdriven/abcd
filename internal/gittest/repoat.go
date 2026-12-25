package gittest

import (
	"os/exec"
	"testing"
)

// NewRepoAt is NewRepo at root, a directory the caller made and owns, for a
// fixture that keeps its repository at a path of its own choosing. Only a
// machine with no git skips the test: any other failure, a root nobody made
// among them, is the test's own fault and fails it.
func NewRepoAt(t *testing.T, root string) *Repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git unavailable: %v", err)
	}
	r := &Repo{t: t, root: root, env: Env(t)}
	init := exec.Command("git", "-C", r.root, "init", "--initial-branch=main")
	init.Env = r.env
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("git init at %s: %v (%s)", r.root, err, out)
	}
	disableMaintenance(t, r.env, r.root)
	return r
}
