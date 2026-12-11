package loop

import (
	"slices"
	"strings"
	"testing"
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
	want := []string{"waiting for the load gate, 5 ahead", "waiting for the load gate, 1 ahead", ""}
	if !slices.Equal(said, want) {
		t.Fatalf("said %q, want %q", said, want)
	}
}
