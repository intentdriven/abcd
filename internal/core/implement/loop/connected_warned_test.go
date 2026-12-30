package loop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestAnEarlierLedgersWarningIsSaidOnABusyLock: what the ledger could not
// count is said by a step that ends on an error too.
func TestAnEarlierLedgersWarningIsSaidOnABusyLock(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	// The ledger of an earlier key, written as one holds its entries: a charged
	// call on this block, then a line no abcd can read. The stand-in is not at
	// Google's address, so this run's own entries go to the block's file.
	spend := filepath.Join(abcdhome.Path(c.home), "spend")
	if err := os.MkdirAll(spend, 0o700); err != nil {
		t.Fatal(err)
	}
	at := c.o.now().UTC().Format(time.RFC3339)
	earlier := `{"at":"` + at + `","micro_usd":1,"settled":"` + at + `","block":"work-gemini","key_sha256":"` +
		strings.Repeat("ab", 32) + `"}` + "\nnot an entry\n"
	if err := os.WriteFile(filepath.Join(spend, "key-"+strings.Repeat("0", 64)+".jsonl"), []byte(earlier), 0o600); err != nil {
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
