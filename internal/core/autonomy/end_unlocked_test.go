package autonomy

import (
	"strings"
	"testing"
	"time"
)

// TestABackWithNoLockKeepsEveryPass: a back that could not have the lock
// closes, and a writer that held the lock writes its older copy over the
// close with a fourth step queued; the back's next pass closes that copy.
// The result prints the fourth step and hands it back, once, beside the
// three the first pass handed back (iss-2612222328489228).
func TestABackWithNoLockKeepsEveryPass(t *testing.T) {
	root, o := queueThree(t)
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	var handed []QueuedStep
	rewrote := make(chan bool, 1)
	first := true
	hand := func(steps []QueuedStep) {
		handed = append(handed, steps...)
		if !first {
			return
		}
		first = false
		// The lock holder's copy is the record as it stood before this
		// pass's write, with a step it queued meanwhile.
		stale, err := st.Read()
		if err != nil || stale == nil || stale.Closed != nil {
			t.Errorf("the record before the first pass's write: %+v, %v", stale, err)
			rewrote <- false
			return
		}
		if err := stale.AddStep("fourth step", root, o.now()); err != nil {
			t.Error(err)
			rewrote <- false
			return
		}
		go func() {
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
				if r, err := st.Read(); err == nil && r != nil && r.Closed != nil {
					rewrote <- st.writeRecord(stale) == nil
					return
				}
			}
			rewrote <- false
		}()
	}
	res := BackResult{State: "none"}
	if _, err := st.endUnlocked(&res, alice, Caller{}, o.now(), hand); err != nil {
		t.Fatal(err)
	}
	if !<-rewrote {
		t.Fatal("the lock holder's copy was not written over the close")
	}
	if storedRecord(t, root, o).Closed == nil {
		t.Skip("the lock holder's copy was written after the back's last re-read, so no second pass ran")
	}
	if len(res.Queued) != 4 || res.Queued[3].Step != "fourth step" {
		t.Fatalf("the back handed back %+v, want the three steps and the fourth", res.Queued)
	}
	if len(handed) != 4 {
		t.Fatalf("hand was given %d steps, want each of the four once", len(handed))
	}
	if !strings.Contains(strings.Join(res.Lines, "\n"), "fourth step") {
		t.Fatalf("the back's lines %q do not print the fourth step", res.Lines)
	}
}
