package surface

import (
	"strings"
	"testing"
)

// TestQueueExampleAndHintCarryTheActClass: on auto a step queued with no
// --act exits 2, so the published example and the next-step hint for
// `abcd mode queue` carry --act.
func TestQueueExampleAndHintCarryTheActClass(t *testing.T) {
	ex, ok := ExampleFor("abcd mode queue")
	if !ok || !strings.Contains(ex, "--act ") {
		t.Errorf("example = %q, want --act", ex)
	}
	n, ok := NextFor("abcd mode autonomous")
	if !ok {
		t.Fatal("no next steps for abcd mode autonomous")
	}
	found := false
	for _, s := range n.Steps {
		if strings.HasPrefix(s.Command, "abcd mode queue") {
			found = true
			if !strings.Contains(s.Command, "--act") {
				t.Errorf("hint = %q, want --act", s.Command)
			}
		}
	}
	if !found {
		t.Error("no abcd mode queue hint")
	}
}
