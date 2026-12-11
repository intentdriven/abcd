package loop

import (
	"strings"
	"testing"
	"time"
)

// A long line of many parts after a host session's command, as a crafted log
// line could be, is judged in time in proportion to its length: the parts
// left out are gathered and joined once, never appended one by one to a
// growing string under the screen's lock.
func TestHostFreeJudgesAMebibyteLineFast(t *testing.T) {
	line := "`abcd implement step --run run-2612030000000001` claims it" + strings.Repeat(", a", (1<<20)/3)
	done := make(chan string, 1)
	go func() { done <- HostFree(line) }()
	select {
	case got := <-done:
		if got != hostReason {
			t.Fatalf("the long line reads %.80q, want %q", got, hostReason)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("a 1 MiB line of parts took more than 20 seconds to judge")
	}
}
