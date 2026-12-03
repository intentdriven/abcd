package loop

// remoteid_kept_test.go holds iss-2612031247307145: a comparison of what a
// drive holds asks git only for what can have changed since the last one,
// and an answer it kept goes with the settings it follows from.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// maxComparisonStarts is the most git processes a comparison of what a drive
// holds starts once an earlier one has kept its answers: one listing of the
// settings in each environment the drive's git runs in (gitenvs.go names
// three), and one read of the common git directory and the sparse-checkout
// patterns file (layoutBy). A comparison runs before every hooked or
// networked git of a step, so a read added to it multiplies through every
// step of every drive; raise this only with the read that needs it named.
const maxComparisonStarts = 4

// startsLogged is the git command lines the stand-in recorded in log, one a
// start.
func startsLogged(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.FieldsFunc(string(b), func(r rune) bool { return r == '\n' })
}

// TestARepeatedComparisonAsksGitOnlyWhatCanChange: once a drive has read
// what it holds and compared it once, a comparison starts at most
// maxComparisonStarts gits: each environment's listing of its settings, read
// once although the hold, the attributes files, the hooks directory, the
// worktree-settings switch and the include's path all key on it, and the one
// read of the common git directory and the patterns file. The attributes
// files (git var), the hooks directory (rev-parse --git-path hooks), the
// switch, the include's path and the person's core.sshCommand are not asked
// again. A stand-in git first on PATH records every git started, the
// repository with an include in its own settings so its path is read too.
// Watched failing at the base: the comparison started 22 gits.
func TestARepeatedComparisonAsksGitOnlyWhatCanChange(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	writeMode(t, filepath.Join(repo.Root(), ".git", "inc.cfg"), "[core]\n\teditor = /bin/true\n", 0o644)
	repo.Git("config", "include.path", "inc.cfg")
	log := filepath.Join(t.TempDir(), "starts")
	standInGit(t, `*) printf '%s\n' "$*" >> '`+log+`' ;;`)
	id, err := readRemoteIdentity(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := heldBeforeGit(repo.Root(), id); err != nil {
		t.Fatalf("nothing changed: %v", err)
	}
	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := heldBeforeGit(repo.Root(), id); err != nil {
		t.Fatalf("nothing changed: %v", err)
	}
	starts := startsLogged(t, log)
	listings, layout := 0, 0
	for _, s := range starts {
		switch {
		case strings.HasSuffix(s, "config --null --list --show-scope --show-origin"):
			listings++
		case strings.HasSuffix(s, "rev-parse --path-format=absolute --git-common-dir --git-path info/sparse-checkout"):
			layout++
		}
	}
	if len(starts) > maxComparisonStarts || listings != len(driveEnvs()) || layout != 1 {
		t.Fatalf("a repeated comparison starts one listing in each of the %d environments and one layout read, at most %d gits; it started %d (%d listings, %d layout reads):\n%s",
			len(driveEnvs()), maxComparisonStarts, len(starts), listings, layout, strings.Join(starts, "\n"))
	}
}

// TestAKeptAnswerGoesWithTheSettingsItFollowsFrom: answers a reading kept are
// not reused once the settings they follow from change. A hooks directory
// moved mid-run stops the next comparison, naming the setting; a drive that
// reads what it holds again then holds the new directory, not the kept one,
// so a hook changed there stops its next comparison; and so does a change to
// the attributes file a newly set core.attributesFile names. Watched failing
// with the listing left out of what an answer is kept under: the hold read
// again after the move still held the old hooks directory.
func TestAKeptAnswerGoesWithTheSettingsItFollowsFrom(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	id, err := readRemoteIdentity(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := heldBeforeGit(repo.Root(), id); err != nil {
		t.Fatalf("nothing changed: %v", err)
	}

	other := filepath.Join(t.TempDir(), "other-hooks")
	mkdirs(t, other)
	writeMode(t, filepath.Join(other, "pre-commit"), "#!/bin/sh\nexit 0\n", 0o755)
	repo.Git("config", "core.hooksPath", other)
	configRefused(t, heldBeforeGit(repo.Root(), id), "core.hookspath")

	moved, err := readRemoteIdentity(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if !samePath(repo.Root(), moved.hooksDir, other) {
		t.Fatalf("the hold read again holds the hooks directory now set, %s: it holds %s", other, moved.hooksDir)
	}
	if err := heldBeforeGit(repo.Root(), moved); err != nil {
		t.Fatalf("nothing changed since the hold was read again: %v", err)
	}
	writeMode(t, filepath.Join(other, "pre-commit"), "#!/bin/sh\necho planted\n", 0o755)
	configRefused(t, heldBeforeGit(repo.Root(), moved), "pre-commit (changed)")
	writeMode(t, filepath.Join(other, "pre-commit"), "#!/bin/sh\nexit 0\n", 0o755)

	attrs := filepath.Join(t.TempDir(), "attrs")
	writeMode(t, attrs, "*.txt text\n", 0o644)
	repo.Git("config", "core.attributesFile", attrs)
	attributed, err := readRemoteIdentity(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := heldBeforeGit(repo.Root(), attributed); err != nil {
		t.Fatalf("nothing changed since the hold was read again: %v", err)
	}
	writeMode(t, attrs, "* filter=planted\n", 0o644)
	configRefused(t, heldBeforeGit(repo.Root(), attributed), "attrs (changed)")
}

// TestAnAnswerAskedUnderOtherVariablesIsNotKept: an ask gives git the
// process's variables as it runs, not the ones the reading took as it
// started, so an answer asked once an environment's variables changed is not
// kept under the variables the reading took: a later reading given those
// asks git afresh. The same reading's answer, asked with the variables
// unchanged, is kept, and the next reading reuses it. A stand-in git first
// on PATH records every start. Watched failing with the variables check left
// out: the later reading reused the answer asked under the changed ones.
func TestAnAnswerAskedUnderOtherVariablesIsNotKept(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	t.Setenv("ABCD_KEPT_PROBE", "as the reading started")
	log := filepath.Join(t.TempDir(), "starts")
	standInGit(t, `*) printf '%s\n' "$*" >> '`+log+`' ;;`)
	asks := func() int {
		n := 0
		for _, s := range startsLogged(t, log) {
			if strings.HasSuffix(s, "var GIT_ATTR_GLOBAL") {
				n++
			}
		}
		return n
	}
	read := func(change func()) {
		t.Helper()
		b := boundsNow(driveEnvs()...).keeping()
		if change != nil {
			change()
		}
		if _, err := personEnv.derivedBy(b, repo.Root(), nil, "the probe", 4096, "var", "GIT_ATTR_GLOBAL"); err != nil {
			t.Fatal(err)
		}
		b.keepConfirmed()
	}

	read(func() { t.Setenv("ABCD_KEPT_PROBE", "changed once the reading had started") })
	t.Setenv("ABCD_KEPT_PROBE", "as the reading started")
	before := asks()
	read(nil)
	if asks() != before+1 {
		t.Fatalf("a reading asks git afresh for an answer last asked under other variables than its own: %d asks, then %d", before, asks())
	}
	read(nil)
	if asks() != before+1 {
		t.Fatalf("an answer asked with the variables unchanged is kept and reused: %d asks, then %d", before+1, asks())
	}
}
