package gitutil_test

import (
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestTheAccountHomeIsRefusedUnderATest: the account database's answer is one
// no stand-in HOME moves, so a test binary gets none (iss-2612232316506102),
// and reads no global setting of the person's.
func TestTheAccountHomeIsRefusedUnderATest(t *testing.T) {
	if got, err := gitutil.AccountHome(); err == nil || got != "" {
		t.Fatalf("AccountHome = %q, %v under a test; want an error and no home", got, err)
	}
}
