package sweep

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestOneSweepReadsEachDefaultBranchCommitOnce (iss-2612230106446889): the
// worktrees and the local branches of one sweep are judged against one reading
// of the default branch's patches.
func TestOneSweepReadsEachDefaultBranchCommitOnce(t *testing.T) {
	repo, _ := sweepRepo(t)
	unmergedAdd(t, repo, "open", "open.txt")
	branchWith(repo, "loose", "loose.txt")
	write(t, filepath.Join(repo.Root(), "m.txt"), "m\n")
	repo.Git("add", "m.txt")
	repo.Git("commit", "-q", "-m", "landed")
	landed := repo.Git("rev-parse", "HEAD")

	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "patches")
	script := "#!/bin/sh\nfor a in \"$@\"; do\n  if [ \"$a\" = \"patch-id\" ]; then tee -a '" + log + "' | '" + real +
		"' \"$@\"; exit $?; fi\ndone\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res, err := Run(t.Context(), repo.Root(), sweepOpts(), false)
	if err != nil {
		t.Fatalf("%v: %+v", err, res)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "commit "+landed); n != 1 {
		t.Fatalf("the patch of %s was read %d times in one sweep, want once: %+v", landed, n, res.Rows)
	}
}

// TestTheLastCheckReadsAsMuchAsTheListingDid (iss-2612230106446889): a branch
// the listing showed rebase-merged is not kept at the last check because its
// patches are longer than one bounded judgement reads.
func TestTheLastCheckReadsAsMuchAsTheListingDid(t *testing.T) {
	repo, origin := originRepo(t)
	repo.Git("switch", "-q", "-c", "big")
	// Two commits of some 17 MiB of patch each.
	for _, name := range []string{"one.txt", "two.txt"} {
		write(t, filepath.Join(repo.Root(), name), strings.Repeat(name+" a line of a long file\n", 600_000))
		repo.Git("add", name)
		repo.Git("commit", "-q", "-m", "add "+name)
	}
	repo.Git("push", "-q", "origin", "big")
	repo.Git("switch", "-q", "main")
	write(t, filepath.Join(repo.Root(), "m.txt"), "m\n")
	repo.Git("add", "m.txt")
	repo.Git("commit", "-q", "-m", "m")
	repo.Git("cherry-pick", "big~1", "big")
	publish(repo)

	res := sweepRemoteOK(t, repo, remoteOpts(&fakeForge{}), true)
	if r := remoteRowFor(t, res, "big"); r.Outcome != OutcomeDeleted || onOrigin(repo, origin, "big") != "" {
		t.Fatalf("a branch the run showed merged was not deleted: %+v", r)
	}
}
