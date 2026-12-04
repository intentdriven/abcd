package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPreflightReceiptIgnoresAClockTheTestInherits (iss-2612030911418988): make
// preflight exports its clock, ABCD_PREFLIGHT_CLOCK, and the records-only rule
// runs this package's named tests straight under it. A pre-push case built in
// that environment mints its fixture's receipt with no time lines, so the line
// counts the scope tests assert hold there as they do anywhere else; only a test
// that names its own clock (mintTimed) gets times.
func TestPreflightReceiptIgnoresAClockTheTestInherits(t *testing.T) {
	clock := filepath.Join(t.TempDir(), "preflight-clock", fmt.Sprintf("%d-4242", time.Now().Unix()-600))
	if err := os.MkdirAll(filepath.Dir(clock), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clock, []byte("wait load 300\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABCD_PREFLIGHT_CLOCK", clock)
	c := newPrePushCase(t)
	head := c.commit("feature.md", "a feature\n")
	c.preflight(c.dir)
	if got := c.receiptLines(head); len(got) != 6 || got[2] != "scope full" {
		t.Fatalf("a full preflight's receipt under an inherited clock is %q; want its six lines and no time", got)
	}
}
