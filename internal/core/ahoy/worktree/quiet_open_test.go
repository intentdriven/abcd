package worktree_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
)

// forgeListing is a stand-in forge: all is what it returns for every state, open
// what it returns for --state=open, and an empty string makes that call fail.
func forgeListing(all, open string) worktree.GH {
	return func(_ string, args ...string) (string, error) {
		answer := all
		for _, a := range args {
			if a == "--state=open" {
				answer = open
			}
		}
		if answer == "" {
			return "", errors.New("the forge did not answer")
		}
		return answer, nil
	}
}

// listedPRs is a listing of n pull requests in state, from branches of no
// worktree.
func listedPRs(n int, state string) string {
	prs := make([]string, n)
	for i := range prs {
		prs[i] = fmt.Sprintf(`{"headRefName":"other-%d","headRefOid":"","baseRefName":"main","isCrossRepository":false,"state":%q}`, i, state)
	}
	return "[" + strings.Join(prs, ",") + "]"
}

// TestAnOpenPullRequestPastTheNewestKeepsItsWorktree (iss-2612230020203792): the
// open pull requests have a call to themselves, and when that call's answer
// cannot be trusted as complete, prune treats no worktree as quiet.
func TestAnOpenPullRequestPastTheNewestKeepsItsWorktree(t *testing.T) {
	open := `[{"headRefName":"idle","headRefOid":"","baseRefName":"main","isCrossRepository":false,"state":"OPEN"}]`
	for _, c := range []struct {
		name, open, why string
	}{
		{"older than the newest 500 of any state", open, "a pull request for its branch is open"},
		{"the open listing comes back full", listedPRs(1000, "OPEN"), "could not be read"},
		{"the open listing fails", "", "could not be read"},
		{"the open listing does not parse", "{", "could not be read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo, _ := pruneFixture(t)
			idle := addToLane(t, repo, "idle")
			commitIn(t, repo, idle, "i.txt", "i\n")
			got := quietPrune(t, repo, worktree.PruneOptions{Yes: []string{"idle"}, Forge: forgeListing(listedPRs(500, "MERGED"), c.open)})
			if r := pruneRow(t, got, "idle"); r.Outcome != worktree.OutcomeKept || !strings.Contains(r.Reason, c.why) {
				t.Fatalf("want it kept, saying %q: %+v", c.why, r)
			}
			if c.why == "could not be read" && !strings.Contains(got.ForgeNote, "open pull requests") {
				t.Fatalf("the run says open pull requests were not read: %q", got.ForgeNote)
			}
		})
	}
	t.Run("no forge", func(t *testing.T) {
		repo, _ := pruneFixture(t)
		idle := addToLane(t, repo, "idle")
		commitIn(t, repo, idle, "i.txt", "i\n")
		got := quietPrune(t, repo, worktree.PruneOptions{Forge: unreachable})
		if r := pruneRow(t, got, "idle"); r.Outcome != worktree.OutcomeQuiet {
			t.Fatalf("with no forge the window alone decides: %+v", r)
		}
		if !strings.Contains(got.ForgeNote, "open pull requests were not read") {
			t.Fatalf("the note says so: %q", got.ForgeNote)
		}
	})
}

// TestAFailedFirstListingStillAsksForTheOpenOnes: the call for the open ones is
// made, and believed, even when the call for every state fails. Output that
// cannot be parsed, or that fills the limit, leaves nothing quiet. If both calls
// fail outright, age alone settles quietness, as with no forge.
func TestAFailedFirstListingStillAsksForTheOpenOnes(t *testing.T) {
	open := `[{"headRefName":"idle","headRefOid":"","baseRefName":"main","isCrossRepository":false,"state":"OPEN"}]`
	// A row says why it is not quiet only when the worktree is named.
	run := func(t *testing.T, all, open string, named ...string) worktree.Pruned {
		t.Helper()
		repo, _ := pruneFixture(t)
		for _, name := range []string{"idle", "still"} {
			commitIn(t, repo, addToLane(t, repo, name), name+".txt", name+"\n")
		}
		return quietPrune(t, repo, worktree.PruneOptions{Yes: named, Forge: forgeListing(all, open)})
	}
	for name, all := range map[string]string{"it fails": "", "it does not parse": "{"} {
		t.Run("the open ones answer and the first "+name, func(t *testing.T) {
			got := run(t, all, open, "idle")
			if r := pruneRow(t, got, "idle"); r.Outcome != worktree.OutcomeKept || !strings.Contains(r.Reason, "a pull request for its branch is open") {
				t.Errorf("want it kept for its open pull request: %+v", r)
			}
			if r := pruneRow(t, got, "still"); r.Outcome != worktree.OutcomeQuiet {
				t.Errorf("a branch the open listing does not name may be quiet: %+v", r)
			}
			if !strings.Contains(got.ForgeNote, "every state") || !strings.Contains(got.ForgeNote, "merged is judged from git alone") ||
				strings.Contains(got.ForgeNote, "open pull requests") {
				t.Errorf("the note says which listing failed, and only that: %q", got.ForgeNote)
			}
		})
	}
	for _, c := range []struct{ name, all, open string }{
		{"the first does not parse and the open one fails", "{", ""},
		{"the first fails and the open one does not parse", "", "{"},
		{"the first fails and the open one comes back full", "", listedPRs(1000, "OPEN")},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := run(t, c.all, c.open, "idle", "still")
			for _, name := range []string{"idle", "still"} {
				if r := pruneRow(t, got, name); r.Outcome != worktree.OutcomeKept || !strings.Contains(r.Reason, "could not be read") {
					t.Errorf("want %s kept, its pull requests unread: %+v", name, r)
				}
			}
			if !strings.Contains(got.ForgeNote, "merged is judged from git alone") || !strings.Contains(got.ForgeNote, "no worktree is judged quiet") {
				t.Errorf("the note says both: %q", got.ForgeNote)
			}
		})
	}
	t.Run("neither answers", func(t *testing.T) {
		got := run(t, "", "")
		if r := pruneRow(t, got, "idle"); r.Outcome != worktree.OutcomeQuiet {
			t.Errorf("with no forge the window alone decides: %+v", r)
		}
		if !strings.Contains(got.ForgeNote, "no forge answered") || !strings.Contains(got.ForgeNote, "open pull requests were not read") {
			t.Errorf("the note says so: %q", got.ForgeNote)
		}
	})
}
