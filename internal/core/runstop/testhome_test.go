package runstop

import "testing"

// TestTheAccountHomeIsRefusedUnderATest: the account database's answer is one
// no stand-in HOME moves, so a test binary gets none (iss-2612232316506102).
// Without it a test that names no fixture would write a stop in the person's
// home.
func TestTheAccountHomeIsRefusedUnderATest(t *testing.T) {
	if got, err := databaseHome(); err == nil || got != "" {
		t.Fatalf("databaseHome = %q, %v under a test; want an error and no home", got, err)
	}
}
