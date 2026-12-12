package loop

import (
	"runtime"
	"strings"
	"testing"
)

// A long line of many parts after a host session's command, as a crafted log
// line could be, is judged with work in proportion to its length: the parts
// left out are gathered and joined once, never appended one by one to a
// growing string under the screen's lock. The work is counted as the bytes
// allocated, not the time taken, so a loaded machine or the race detector
// cannot fail it: appended one by one, a 64 KiB line of ", a" parts allocates
// some 700 MiB; gathered, a few MiB.
func TestHostFreeJudgesALongLineInLinearWork(t *testing.T) {
	line := "`abcd implement step --run run-2612030000000001` claims it" + strings.Repeat(", a", (64<<10)/3)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := HostFree(line)
	runtime.ReadMemStats(&after)
	if got != hostReason {
		t.Fatalf("the long line reads %.80q, want %q", got, hostReason)
	}
	if spent, most := after.TotalAlloc-before.TotalAlloc, uint64(256<<20); spent > most {
		t.Fatalf("judging a %d-byte line allocated %d bytes, more than %d: the work grows faster than the line", len(line), spent, most)
	}
}
