package reviews

import (
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// docsFixture is a repository whose main branch holds the brief, a command
// page and the public docs.
func docsFixture(t *testing.T) *gittest.Repo {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write(".abcd/development/brief/04-surfaces/01-x.md", "x\n")
	r.Write("commands/x.md", "x\n")
	r.Write("docs/guide.md", "guide\n")
	r.Write("internal/x.go", "package x\n")
	r.Commit("c0")
	return r
}

func commitReceipts(r *gittest.Repo, sha string, gates ...string) {
	for _, g := range gates {
		r.Write(Dir+"/"+sha+"/"+g+".json", "{}\n")
	}
	r.Commit("receipts for " + sha[:7])
}

func mergeBranch(r *gittest.Repo, branch, rel string) {
	r.Git("checkout", "-q", "-b", branch)
	r.Write(rel, "changed on "+branch+"\n")
	r.Commit(branch)
	r.Git("checkout", "-q", "main")
	r.Git("merge", "-q", "--no-ff", "-m", "merge "+branch, branch)
}

func docsOwed(t *testing.T, r *gittest.Repo) DocsReview {
	t.Helper()
	d, err := DocsReviewOwed(r.Root(), "")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestTheMergeThatLandsTheReviewedCommitOwesNothing: a review reads a commit
// on a release branch that changed the docs before it, its receipts are
// committed on top, and the branch lands by merge. The docs on main are then
// the docs the review read, so nothing is owed, though the landing merge
// differs from its first parent on the docs paths.
func TestTheMergeThatLandsTheReviewedCommitOwesNothing(t *testing.T) {
	r := docsFixture(t)
	r.Git("checkout", "-q", "-b", "release")
	r.Write("docs/guide.md", "guide, fixed for the release\n")
	r.Commit("fix the guide")
	r.Write("CHANGELOG.md", "roll\n")
	r.Commit("roll")
	reviewed := r.Git("rev-parse", "HEAD")
	commitReceipts(r, reviewed, DocsGates...)
	// Main moves on meanwhile, touching no docs, so the landing merge's
	// first parent is not one the reviewed commit holds.
	r.Git("checkout", "-q", "main")
	mergeBranch(r, "code", "internal/x.go")
	r.Git("merge", "-q", "--no-ff", "-m", "merge release", "release")
	if d := docsOwed(t, r); !d.Armed || d.Owed {
		t.Fatalf("after the release lands by merge: %+v, want armed and not owed", d)
	}
}

// TestCarryingOneGateLeavesTheOtherOwed: after a merge that touched only the
// public docs, the carry the board names moves the cross-check's receipt,
// whose reads did not change, to the tip and leaves the docs-currency
// receipt where it was. The docs-currency review is still owed against the
// commit it read, never disarmed and never sent to an older pin.
func TestCarryingOneGateLeavesTheOtherOwed(t *testing.T) {
	r := docsFixture(t)
	old := r.Git("rev-parse", "HEAD")
	commitReceipts(r, old, DocsGates...)
	mergeBranch(r, "older", "commands/x.md")
	pin := r.Git("rev-parse", "HEAD")
	commitReceipts(r, pin, DocsGates...)
	mergeBranch(r, "guide", "docs/guide.md")
	tip := r.Git("rev-parse", "HEAD")
	// The carry: the cross-check's receipt moves from the pin to the tip.
	r.Remove(Dir + "/" + pin + "/" + DocsGates[1] + ".json")
	r.Write(Dir+"/"+tip+"/"+DocsGates[1]+".json", "{}\n")
	r.Commit("carry the cross-check")
	d := docsOwed(t, r)
	if !d.Armed || !d.Owed {
		t.Fatalf("after the carry: %+v, want still armed and owed", d)
	}
	assertGates(t, d, map[string]gateWant{
		DocsGates[0]: {pin, true},
		DocsGates[1]: {tip, false},
	})
}

// TestAnUncommittedReceiptSilencesNothing: the receipts are read from the
// tree the branch commits, so files left in the working tree under the tip's
// receipt directory do not stand for a review.
func TestAnUncommittedReceiptSilencesNothing(t *testing.T) {
	r := docsFixture(t)
	pin := r.Git("rev-parse", "HEAD")
	commitReceipts(r, pin, DocsGates...)
	mergeBranch(r, "guide", "docs/guide.md")
	tip := r.Git("rev-parse", "HEAD")
	for _, g := range DocsGates {
		r.Write(Dir+"/"+tip+"/"+g+".json", "{}\n")
	}
	if d := docsOwed(t, r); !d.Owed {
		t.Fatalf("with uncommitted receipts at the tip: %+v, want still owed", d)
	}
}

type gateWant struct {
	pin  string
	owed bool
}

// assertGates holds each docs gate named in want to its pin and whether it is
// owed, and every other gate to having none.
func assertGates(t *testing.T, d DocsReview, want map[string]gateWant) {
	t.Helper()
	if len(d.Gates) != len(want) {
		t.Fatalf("gates %+v, want %d of them", d.Gates, len(want))
	}
	for _, g := range d.Gates {
		w, ok := want[g.Gate]
		if !ok || g.Reviewed != w.pin || g.Owed != w.owed {
			t.Fatalf("%s: reviewed %s owed %v, want %+v", g.Gate, g.Reviewed, g.Owed, w)
		}
	}
}

// TestAGateWithNoReceiptIsOwedOnceTheOtherArms: once one docs gate's
// committed receipt arms the check, a gate with no receipt the branch
// reaches is owed against no commit, so deleting one gate's receipts cannot
// drop that gate from the report.
func TestAGateWithNoReceiptIsOwedOnceTheOtherArms(t *testing.T) {
	r := docsFixture(t)
	pin := r.Git("rev-parse", "HEAD")
	commitReceipts(r, pin, DocsGates[0])
	d := docsOwed(t, r)
	if !d.Armed || !d.Owed {
		t.Fatalf("with one gate's receipt: %+v, want armed and owed", d)
	}
	assertGates(t, d, map[string]gateWant{DocsGates[0]: {pin, false}, DocsGates[1]: {"", true}})
	owed := d.OwedPins()
	if len(owed) != 1 || owed[0].Reviewed != "" || owed[0].Command != "" || owed[0].Gates[0] != DocsGates[1] {
		t.Fatalf("owed pins %+v, want the receipt-less gate against no commit and no carry", owed)
	}
}
