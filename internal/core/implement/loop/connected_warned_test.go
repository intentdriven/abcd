package loop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// TestAnEarlierLedgersWarningIsSaidOnABusyLock: what the ledger could not
// count is said by a step that ends on an error too.
func TestAnEarlierLedgersWarningIsSaidOnABusyLock(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	held, err := c.spendLedger().ReserveCall(spendlimit.Call{Block: "work-gemini",
		Key: machineload.NewSecret("an-earlier-key"), CeilingMicro: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Settled at a cost, so the entry stays and the ledger counts for the block.
	if err := held.Settle(1e-6, true); err != nil {
		t.Fatal(err)
	}
	names, err := filepath.Glob(filepath.Join(abcdhome.Path(c.home), "spend", "key-*.jsonl"))
	if err != nil || len(names) != 1 {
		t.Fatalf("premise: one ledger of the earlier key: %v %v", names, err)
	}
	f, err := os.OpenFile(names[0], os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("not an entry\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		t.Fatal(err)
	}
	shortLockTimeout(t)
	lockPatience(t, 0)
	release := func() {}
	old := connectedAfterSetAside
	t.Cleanup(func() {
		connectedAfterSetAside = old
		release()
	})
	connectedAfterSetAside = func() { release = holdRunLock(t, c.repo.Root()) }
	_, err = connectedPass(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
	rf, ok := AsRefusal(err)
	if !ok || !rf.Contention {
		t.Fatalf("premise: the step ends on the busy lock: %v", err)
	}
	wantSays(t, "the refusal", rf.Wrote, "the ledger of an earlier key of provider work-gemini")
}
