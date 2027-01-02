package loop

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testreuse"
)

// A preflight queued at the load gate says so as the queue moves, from the
// gate's own lines, and once the gate lets it through; every byte still
// reaches the log, a line split across writes included.
func TestThePreflightSaysItWaitsAtTheLoadGate(t *testing.T) {
	var log strings.Builder
	var said []string
	g := &gateWatch{w: &log, say: func(note string) { said = append(said, note) }}
	lines := []string{
		"waiting for capacity: load 58.4 is not below 32 (2 x 16 online cores); the narrow runs' limit of 3 is taken: 5 narrow runs are running or queued ahead (pids 1, 2, 3, 4, 5)\n",
		"waiting for capacity: the narrow runs' limit of 3 is taken: 5 narrow runs are running or queued ahead (pids 1, 2, 3, 4, 5)\n",
		"waiting for capacity: the narrow runs' limit of 1 is taken: a narrow run is running or queued ahead (pid 5)\n",
		"go: downloading nothing\n",
		"load gate open after 15m2s: load 29.0 is below 32\n",
	}
	in := strings.Join(lines, "")
	for _, chunk := range []string{in[:40], in[40:300], in[300:]} {
		if _, err := g.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	if log.String() != in {
		t.Fatalf("the log lost bytes:\n%s", log.String())
	}
	want := []string{"waiting for the load gate, 5 ahead", "waiting for the load gate, 1 ahead", PreflightGateOpen}
	if !slices.Equal(said, want) {
		t.Fatalf("said %q, want %q", said, want)
	}
}

// A whole run's preflight waits at the first gate behind other preflights,
// which the gate counts as `N make preflights are running`, and behind other
// waiters; the note counts them. The gate's let-through has a cause of its
// own, never an empty one.
func TestThePreflightCountsThePreflightsAheadAtTheFirstGate(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"waiting for capacity: load 40.0 is not below 32 (2 x 16 online cores); 2 make preflights are running (pids 11, 12)", "waiting for the load gate, 2 ahead"},
		{"waiting for capacity: another make preflight is running (pid 11)", "waiting for the load gate, 1 ahead"},
		{"waiting for capacity: 3 waiters are ahead in the queue or running their commands (pids 1, 2, 3)", "waiting for the load gate, 3 ahead"},
		{"load gate open after 4m: load 20.0 is below 32", PreflightGateOpen},
	} {
		if got, ok := gateNote(c.line); !ok || got != c.want {
			t.Errorf("%q reads %q (%v), want %q", c.line, got, ok, c.want)
		}
	}
	if PreflightGateOpen == "" {
		t.Error("the gate's let-through has an empty cause")
	}
}

// A line longer than gateLineBound is no line of the gate's to its end: what
// follows the overflow in a later write is never read as a fresh line, and
// the next whole line is.
func TestALineLongerThanTheBoundIsSkippedToItsEnd(t *testing.T) {
	var log strings.Builder
	var said []string
	g := &gateWatch{w: &log, say: func(note string) { said = append(said, note) }}
	writes := []string{
		strings.Repeat("x", gateLineBound+10),
		"waiting for capacity: 5 narrow runs are running or queued ahead (pids 1, 2, 3, 4, 5)\n",
		"waiting for capacity: 2 make preflights are running (pids 1, 2)\n",
	}
	for _, w := range writes {
		if _, err := g.Write([]byte(w)); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"waiting for the load gate, 2 ahead"}; !slices.Equal(said, want) {
		t.Fatalf("said %q, want %q", said, want)
	}
	if log.String() != strings.Join(writes, "") {
		t.Fatal("the log lost bytes")
	}
}

// A drive's bound on a preflight leaves out the waits the preflight says it is
// in, at a load gate or for the check directory, each from the line that begins
// it to the line that ends it. A line counts only from its first column, so a
// test's own log and a quoted audit run start and end nothing.
func TestThePreflightsWaitsForItsTurnAreReadFromItsLines(t *testing.T) {
	var log strings.Builder
	var said []string
	w := WatchPreflightTurns(&log, func() { said = append(said, "opened") },
		func(waiting bool) { said = append(said, fmt.Sprint("waiting=", waiting)) })
	lines := []string{
		"load gate open after 2m0s: load 3.0 is below 32\n",
		"    gate_test.go:1: waiting for capacity: a test's log\n",
		"precheck-audits:   narrow gate open after 20s: a quoted audit run\n",
		"load gate: the machine looks free; checking everything again in 20s\n",
		"waiting for capacity: a go test -race run is live (pid 7)\n",
		"race gate open at once: one preflight runs at a time\n",
		testreuse.WaitingLine + " of this repository on this account to finish: pid 7\n",
		testreuse.NoLongerWaitingLine + "\n",
	}
	in := strings.Join(lines, "")
	for _, chunk := range []string{in[:30], in[30:200], in[200:]} {
		if _, err := io.WriteString(w, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if log.String() != in {
		t.Fatalf("the log lost bytes:\n%s", log.String())
	}
	want := []string{"opened", "waiting=false", "waiting=true", "opened", "waiting=false", "waiting=true", "waiting=false"}
	if !slices.Equal(said, want) {
		t.Fatalf("said %q, want %q", said, want)
	}
}
