package loop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// A sum a step could not give back (spc-2612281014127771 steps 4 and 5).

// TestASumThatStaysBookedIsSaidOnABusyLock: a step that ends on the busy run
// lock and could not give its sum back says that as well.
func TestASumThatStaysBookedIsSaidOnABusyLock(t *testing.T) {
	for name, tc := range map[string]struct {
		keyless bool
		// at is the hook the lock is taken and the ledger closed at.
		at *func()
	}{
		"as the place is marked, a block with no key": {true, &connectedAfterSetAside},
		"as a request that did not leave is put back": {false, &connectedAfterLeaving},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			if tc.keyless {
				t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindOpenAI))
				machineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{"api":{"local":{"base_url":"`+c.in.srv.URL+
					`/v1","models":["gemini-2.5-flash"]}}},"spending":{"local":`+connectedSpending+`}}`)
				c.o.Connected.Provider = "local"
			}
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			shortLockTimeout(t)
			lockPatience(t, 0)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			spend := filepath.Join(abcdhome.Path(c.home), "spend")
			release := func() {}
			old := *tc.at
			t.Cleanup(func() {
				*tc.at = old
				release()
				_ = os.Chmod(spend, 0o700)
			})
			*tc.at = func() {
				release = holdRunLock(t, c.repo.Root())
				if err := os.Chmod(spend, 0o500); err != nil {
					t.Error(err)
				}
				if !tc.keyless {
					cancel()
				}
			}
			_, err = connectedPass(ctx, c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
			rf, ok := AsRefusal(err)
			if !ok || !rf.Contention {
				t.Fatalf("premise: the step ends on the busy lock: %v", err)
			}
			wantSays(t, "the refusal", rf.Wrote, "the whole $",
				"set aside is charged once this step has ended, since it could not be given back")
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}
