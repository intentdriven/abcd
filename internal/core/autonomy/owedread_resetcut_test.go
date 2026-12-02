package autonomy

import (
	"strings"
	"testing"
)

// TestABranchResetOntoAnotherIsNoBaseOfIt: a branch made elsewhere and then
// reset onto another own branch's tip was cut from that branch. Once both make
// commits of their own, the other is not read as stacked on it, although the
// commit they share was a tip of both.
func TestABranchResetOntoAnotherIsNoBaseOfIt(t *testing.T) {
	f := newFx(t)
	f.git("branch", "feat/base")
	f.commitOn("feat/base", "base work", "")
	f.push("feat/base")
	f.own("feat/base")
	f.git("branch", "feat/cut")
	f.git("update-ref", "-m", "reset: moving to feat/base", "refs/heads/feat/cut", f.head("feat/base"))
	f.push("feat/cut")
	f.own("feat/cut")
	f.commitOn("feat/cut", "cut work", "")
	f.commitOn("feat/base", "base moves on", "")
	owed := f.read(true)
	if has(owed, OwedStacked, "feat/base") {
		t.Fatalf("feat/cut was reset onto feat/base, not the reverse: %s", describe(owed))
	}
	if it, ok := find(owed, OwedStacked, "feat/cut"); !ok || !strings.Contains(it.Reason, "feat/base") {
		t.Fatalf("feat/cut is still stacked on feat/base: %s", describe(owed))
	}
}
