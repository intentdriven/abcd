package landing

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// conflictOnMain moves origin's main past the fixture's branch with a commit
// that changes feature.txt the other way, so the branch no longer merges.
func conflictOnMain(f *fixture) {
	f.t.Helper()
	f.repo.Git("checkout", "-q", "main")
	f.repo.Write("feature.txt", "main's own change\n")
	f.repo.Commit("main changes the same file")
	f.repo.Git("push", "-q", "origin", "main")
	f.repo.Git("reset", "-q", "--hard", "HEAD~1")
	f.repo.Git("checkout", "-q", "feat/x")
}

// TestLandRefusesABranchThatNoLongerMerges: a branch that conflicts with the
// default branch as just fetched is refused before the gate and the push,
// naming the conflicting path (iss-2612060710383977).
func TestLandRefusesABranchThatNoLongerMerges(t *testing.T) {
	f := newFixture(t, "")
	conflictOnMain(f)
	_, err := f.land(f.options())
	wantRefusal(t, err, "feature.txt")
	wantRefusal(t, err, "no longer merges cleanly")
	if len(f.gates) != 0 || len(f.pushes()) != 0 {
		t.Fatalf("gated %v and pushed %v; want neither", f.gates, f.pushes())
	}
}

// TestPreflightMergeCheckNamesTheConflicts: the preflight's check fetches the
// default branch and names what conflicts; a clean branch has none.
func TestPreflightMergeCheckNamesTheConflicts(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("remote", "set-head", "origin", "main")
	if v := CheckPreflightMerge(gitutil.Net, f.repo.Root()); v.Warning != "" || len(v.Conflicts) != 0 || v.Default != "main" {
		t.Fatalf("a clean branch: %+v", v)
	}
	conflictOnMain(f)
	v := CheckPreflightMerge(gitutil.Net, f.repo.Root())
	if v.Warning != "" || len(v.Conflicts) != 1 || v.Conflicts[0] != "feature.txt" {
		t.Fatalf("a conflicting branch: %+v", v)
	}
}

// TestPreflightMergeCheckOnlyWarnsOffline: a fetch that fails is a warning,
// never a refusal, so an offline preflight goes on.
func TestPreflightMergeCheckOnlyWarnsOffline(t *testing.T) {
	f := newFixture(t, "")
	f.repo.Git("remote", "set-head", "origin", "main")
	conflictOnMain(f)
	offline := func(string, ...string) (string, error) { return "", errors.New("could not resolve host") }
	v := CheckPreflightMerge(offline, f.repo.Root())
	if len(v.Conflicts) != 0 || !strings.Contains(v.Warning, "did not run") {
		t.Fatalf("offline: %+v", v)
	}
}
