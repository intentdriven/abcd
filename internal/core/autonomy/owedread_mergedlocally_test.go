package autonomy

import (
	"strings"
	"testing"
	"time"
)

// owedread_mergedlocally_test.go: a pull request the forge reports as
// conflicting (DIRTY) whose local branch head already descends from the pull
// request's head and holds the default branch's tip as last fetched is owed
// the push of that head, as any unpushed head is, and not a conflict to
// resolve (iss-2612201349482069).

// dirtyFx is a pushed branch name with an open DIRTY pull request at its
// pushed head, and a default branch that has moved on since, as last fetched.
func dirtyFx(f *fx, name string) {
	f.git("branch", name)
	f.commitOn(name, "work", "")
	f.push(name)
	f.own(name)
	p := pr(1, name, "main", "alice")
	p.MergeStateStatus = "DIRTY"
	p.HeadRefOid = f.head(name)
	f.forge.prs = []fakePR{p}
	f.commitOn("main", "base moves", "")
	f.git("push", "-q", "origin", "main")
}

// mergeBaseInto records a merge of main into name, locally only.
func (f *fx) mergeBaseInto(name string) {
	f.t.Helper()
	tree := f.git("rev-parse", name+"^{tree}")
	c := f.git("commit-tree", tree, "-p", name, "-p", "main", "-m", "merge main")
	f.git("update-ref", "refs/heads/"+name, c)
}

func conflictItem(o Owed, name string) (OwedItem, bool) {
	it, ok := find(o, OwedBehind, name)
	return it, ok && strings.Contains(it.Reason, "conflicts with its base")
}

func TestDirtyMergedLocallyOwesThePush(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	f.mergeBaseInto("feat/m")
	owed := f.read(true)
	if _, ok := conflictItem(owed, "feat/m"); ok {
		t.Fatalf("a conflict already merged locally is not owed again: %s", describe(owed))
	}
	it, ok := find(owed, OwedUnpushed, "feat/m")
	if !ok || it.Reason != "branch feat/m has commits not pushed" || it.Head != f.head("feat/m") {
		t.Fatalf("the push of the merged head is owed as an unpushed head: %+v (%s)", it, describe(owed))
	}
}

func TestDirtyAtThePullRequestHeadStaysAConflict(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	owed := f.read(true)
	if _, ok := conflictItem(owed, "feat/m"); !ok {
		t.Fatalf("a head equal to the pull request's head still owes the conflict: %s", describe(owed))
	}
}

func TestDirtyAheadWithoutTheBaseTipStaysAConflict(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	f.commitOn("feat/m", "more work", "")
	owed := f.read(true)
	if _, ok := conflictItem(owed, "feat/m"); !ok {
		t.Fatalf("a head ahead of the pull request's but missing the base tip still owes the conflict: %s", describe(owed))
	}
}

func TestDirtyMergedLocallyIsExcusedWhileTheGateIsFull(t *testing.T) {
	f := gateFx(t)
	dirtyFx(f, "feat/m")
	f.mergeBaseInto("feat/m")
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 1, nil)
	it, ok := find(owed, OwedUnpushed, "feat/m")
	if !ok {
		t.Fatalf("the merged head's push is not owed: %s", describe(owed))
	}
	if it.Live == nil || !strings.Contains(it.Live.What, "the load gate") {
		t.Fatalf("a full gate does not excuse the push as it does any unpushed head: %+v (%s)", it.Live, describe(owed))
	}
	if _, ok := conflictItem(owed, "feat/m"); ok {
		t.Fatalf("no conflict is owed: %s", describe(owed))
	}
}

func TestDirtyAlreadyPushedStaysAConflict(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	f.mergeBaseInto("feat/m")
	f.push("feat/m")
	owed := f.read(true)
	if _, ok := conflictItem(owed, "feat/m"); !ok {
		t.Fatalf("a merged head already on the remote, with the forge still reporting the conflict, owes the conflict: %s", describe(owed))
	}
}

func TestDirtyRewrittenBranchStaysAConflict(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	tree := f.git("rev-parse", "feat/m^{tree}")
	c := f.git("commit-tree", tree, "-p", "main", "-m", "rewritten on main")
	f.git("update-ref", "refs/heads/feat/m", c)
	owed := f.read(true)
	if _, ok := conflictItem(owed, "feat/m"); !ok {
		t.Fatalf("a head that does not descend from the pull request's head still owes the conflict: %s", describe(owed))
	}
}

func TestDirtyMergedLocallyIsHandedBackNamingTheConflict(t *testing.T) {
	f := newFx(t)
	dirtyFx(f, "feat/m")
	f.mergeBaseInto("feat/m")
	f.receipt(f.head("feat/m"))
	o := f.opts()
	o.Record = f.awayRecord(true, "push feat/m")
	owed := f.readWith(o)
	if len(owed.HandedBack) != 1 || owed.HandedBack[0].Branch != "feat/m" || owed.HandedBack[0].Kind != OwedUnpushed {
		t.Fatalf("the merged head's push is handed back: %s, handed %+v", describe(owed), owed.HandedBack)
	}
	line := owed.HandedBack[0].Reason
	for _, want := range []string{"pull request #1", "conflicting", "last moved", "at " + f.head("main")[:12]} {
		if !strings.Contains(line, want) {
			t.Errorf("the hand-back line %q lacks %q", line, want)
		}
	}
}
