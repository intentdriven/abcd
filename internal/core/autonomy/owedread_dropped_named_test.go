package autonomy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// owedread_dropped_named_test.go — the second round of iss-2612162309243963:
// a branch the checklist dropped is named on every stop, with its commits not
// pushed, whether or not anything else is owed; the drop holds only while the
// branch's tip is the one it had when it was dropped; and the shared HEAD
// reflog is set aside only in the main checkout.

// writeDroppedAt writes this copy's checklist with one dropped item naming
// each branch of heads as `branch:<name>`, recording the tip each had at the
// drop as heads maps it (none recorded for a branch mapped to ""). It writes
// the file's JSON itself, as a session's own copy of the list reads.
func (f *fx) writeDroppedAt(heads map[string]string) {
	f.t.Helper()
	var refs []string
	recorded := map[string]string{}
	for name, sha := range heads {
		refs = append(refs, "branch:"+name)
		if sha != "" {
			recorded[name] = sha
		}
	}
	sort.Strings(refs)
	item := map[string]any{"id": "superseded-stack", "title": "the stack a re-cut superseded", "state": "dropped", "owner_refs": refs}
	if len(recorded) > 0 {
		item["dropped_heads"] = recorded
	}
	data, err := json.Marshal(map[string]any{
		"schema": checklist.Schema, "updated_at": f.now.UTC().Format(time.RFC3339), "updated_by": sessMe,
		"items": []any{item},
	})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.root, filepath.FromSlash(checklist.FileRelPath)), append(data, '\n'), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// readAway is ReadOwed while away, as this session, alone live in this copy.
func (f *fx) readAway() (Owed, *Record) {
	f.t.Helper()
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads, occupancy.Session{ID: sessMe, Checkout: f.root})
	return f.readWith(o), o.Record
}

// TestADroppedBranchAloneIsNamedOnEveryStop is the detector of the review's
// major finding: when the branch the checklist dropped was the session's only
// owed work, every stop still names it once, with its commits not pushed: the
// away block with nothing owed (row 7) in its reason, the stop a wake allows
// (row 6) and the present stop in the person's line, and the stop the cap
// lets go in the person's line and the recorded stop.
func TestADroppedBranchAloneIsNamedOnEveryStop(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/superseded")
	f.recordCreated("feat/superseded", sessMe)
	f.commitOn("feat/superseded", "more work on the superseded stack", "")
	f.writeDroppedAt(map[string]string{"feat/superseded": f.head("feat/superseded")})

	owed, rec := f.readAway()
	if len(owed.Items) != 0 {
		t.Fatalf("the dropped branch was the only owed work, yet items are owed: %s", describe(owed))
	}
	const named = "feat/superseded (2 commits not on any remote)"
	once := func(where, text string) {
		t.Helper()
		if n := strings.Count(text, "feat/superseded"); n != 1 || !strings.Contains(text, named) {
			t.Errorf("%s names the dropped branch %d times, want once as %q:\n%s", where, n, named, text)
		}
	}

	v := Judge(rec, owed, StopInput{SessionID: sessMe}, SessionState{}, f.now)
	if !v.Block || v.Row != 7 {
		t.Fatalf("nothing owed and no wake: want row 7's block, got row %d block %v", v.Row, v.Block)
	}
	once("row 7's reason", v.Reason)
	if !strings.Contains(v.Reason, "dropped by your checklist") {
		t.Errorf("row 7's reason does not say the checklist dropped it:\n%s", v.Reason)
	}

	wake := StopInput{SessionID: sessMe, SessionCrons: []SessionCron{{ID: "a", Schedule: "*/10 * * * *", Recurring: true, Prompt: "a regular look"}}}
	v = Judge(rec, owed, wake, SessionState{}, f.now)
	if v.Block || v.Row != 6 {
		t.Fatalf("nothing owed and a wake: want row 6's allow, got row %d block %v", v.Row, v.Block)
	}
	once("row 6's line", v.SystemMessage)

	v = Judge(nil, owed, StopInput{SessionID: sessMe}, SessionState{}, f.now)
	if v.Block {
		t.Fatal("a present stop is blocked")
	}
	once("the present stop's line", v.SystemMessage)

	v = Judge(rec, owed, StopInput{SessionID: sessMe, StopHookActive: true}, SessionState{State: StateWorking, Blocks: DefaultBlockCap}, f.now)
	if v.Block || v.Stop == nil {
		t.Fatalf("the block past the cap is let go and recorded: block %v stop %+v", v.Block, v.Stop)
	}
	once("the cap's line", v.SystemMessage)
	once("the recorded stop", v.Stop.Detail)
}

// TestADroppedBranchCommittedToSinceIsOwedAgain: a drop holds only while the
// branch's tip is the one recorded when the item was dropped, so a commit
// made on it since is owed. The boundary: a dropped item that recorded no tip
// retires nothing.
func TestADroppedBranchCommittedToSinceIsOwedAgain(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/superseded")
	f.recordCreated("feat/superseded", sessMe)
	f.writeDroppedAt(map[string]string{"feat/superseded": f.head("feat/superseded")})
	if owed, _ := f.readAway(); has(owed, OwedUnpushed, "feat/superseded") {
		t.Fatalf("a dropped branch at the tip it was dropped at is owed: %s", describe(owed))
	}

	f.commitOn("feat/superseded", "work after the drop", "")
	if owed, _ := f.readAway(); !has(owed, OwedUnpushed, "feat/superseded") {
		t.Errorf("a dropped branch committed to since its drop is not owed: %s", describe(owed))
	}

	f.writeDroppedAt(map[string]string{"feat/superseded": ""})
	if owed, _ := f.readAway(); !has(owed, OwedUnpushed, "feat/superseded") {
		t.Errorf("a dropped item that recorded no tip retired its branch: %s", describe(owed))
	}
}

// TestADroppedBranchCountsCommitsNotOnItsUpstream: a dropped branch with an
// upstream is named with its commits not on that upstream; one fully pushed
// is not named at all.
func TestADroppedBranchCountsCommitsNotOnItsUpstream(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/pushed")
	f.recordCreated("feat/pushed", sessMe)
	f.push("feat/pushed")
	f.worktreeWith("feat/ahead")
	f.recordCreated("feat/ahead", sessMe)
	f.push("feat/ahead")
	f.commitOn("feat/ahead", "one more", "")
	f.writeDroppedAt(map[string]string{"feat/pushed": f.head("feat/pushed"), "feat/ahead": f.head("feat/ahead")})

	owed, rec := f.readAway()
	v := Judge(rec, owed, StopInput{SessionID: sessMe}, SessionState{}, f.now)
	if !strings.Contains(v.Reason, "feat/ahead (1 commit not on its upstream)") {
		t.Errorf("the dropped branch ahead of its upstream is not named with its count:\n%s", v.Reason)
	}
	if strings.Contains(v.Reason, "feat/pushed") {
		t.Errorf("a dropped branch fully pushed is named:\n%s", v.Reason)
	}
}

// TestASharedLinkedWorktreeStillReadsItsReflog holds the main-checkout half of
// sharedMain: in a linked worktree two live sessions started in, the HEAD
// reflog is that worktree's own, not the main checkout's, and a branch it
// alone names stays owed.
func TestASharedLinkedWorktreeStillReadsItsReflog(t *testing.T) {
	f := newFx(t)
	wt := f.worktreeWith("feat/wt-home")
	f.git("branch", "feat/pr-9")
	f.commitOn("feat/pr-9", "work on an existing branch", "")
	f.git("-C", wt, "checkout", "-q", "feat/pr-9")
	f.git("-C", wt, "checkout", "-q", "feat/wt-home")

	reads := 0
	o := f.opts()
	o.Root = wt
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads,
		occupancy.Session{ID: sessMe, Checkout: wt},
		occupancy.Session{ID: sessPeer, Checkout: wt})
	if owed := f.readWith(o); !has(owed, OwedUnpushed, "feat/pr-9") {
		t.Errorf("in a linked worktree two sessions share, a branch its own HEAD reflog names is not owed: %s", describe(owed))
	}
}
