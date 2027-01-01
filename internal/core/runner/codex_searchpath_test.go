package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// Codex gets no folder of any working tree of the repository on its search
// path, the main checkout among them, whichever trees the request names: a
// review asked from a linked worktree names that worktree and the lane's, and
// no other (itd-2612090324132384).
func TestCodexSearchPathHoldsNoFolderOfAnyWorkingTree(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("a")
	dir := t.TempDir()
	lane, from, third := filepath.Join(dir, "lane"), filepath.Join(dir, "from"), filepath.Join(dir, "third")
	for _, tree := range []string{lane, from, third} {
		repo.Git("worktree", "add", "-q", "--detach", tree)
	}
	outside := t.TempDir()
	list := []string{}
	for _, d := range []string{repo.Root(), lane, from, third} {
		list = append(list, filepath.Join(d, "bin"))
	}
	list = append(list, outside, "/usr/bin", "/bin")
	want := "PATH=" + strings.Join([]string{outside, "/usr/bin", "/bin"}, string(os.PathListSeparator))

	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	rig.req.Dir, rig.req.Checkout = lane, from
	rig.codex.computer.environ = func() []string {
		return []string{"PATH=" + strings.Join(list, string(os.PathListSeparator))}
	}
	var env []string
	if err := rig.codex.ready(context.Background(), rig.req, func(r codexReady) error { env = r.env; return nil }); err != nil {
		t.Fatal(err)
	}
	if env[0] != want {
		t.Errorf("the review's %q, want %q", env[0], want)
	}
	if got := "\n" + recorded(rig.record, "env-version"); !strings.Contains(got, "\n"+want+"\n") {
		t.Errorf("the version's environment holds %q, want %q", got, want)
	}
}

// Where the repository's working trees cannot be told, no entry is kept.
func TestCodexSearchPathIsEmptyWhereTheTreesCannotBeTold(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("a")
	lane := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "--detach", lane)
	link := filepath.Join(lane, ".git")
	if err := os.Chmod(link, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(link, 0o600) })
	if _, err := os.ReadFile(link); err == nil {
		t.Skip("this account reads a file with no read bit")
	}
	if got := codexSearchPath("/usr/bin:/bin", []string{lane}); got != "" {
		t.Errorf("search path = %q, want none", got)
	}
}

// The probe log committed for the version the tests stand in is one the real
// set admits: an edit of the config.toml abcd writes, with no new probe, fails
// here.
func TestTheCommittedProbeLogIsAdmitted(t *testing.T) {
	if _, err := admittedCodex(codexProbeLogs, "0.180.0", DefaultCodexProfile); err != nil {
		t.Fatal(err)
	}
}
