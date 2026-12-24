package loop

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// goraceFakeMode is the fake mode that prints the GORACE the fake agent was started with.
const goraceFakeMode = "gorace"

// TestAFakeAgentIsStartedWithNoExitSleep: a fake agent, reached by its name on
// PATH or through a cell's script, which is started with none of this process's
// variables, gets atexit_sleep_ms=0.
func TestAFakeAgentIsStartedWithNoExitSleep(t *testing.T) {
	for _, c := range []struct {
		name string
		env  driveEnv
		bare bool
	}{
		{"by its name on PATH", newDriveEnv(t, goraceFakeMode, "claude"), false},
		{"through a cell's script", newCellEnv(t, goraceFakeMode), true},
	} {
		cmd := exec.Command(filepath.Join(c.env.bin, "claude"))
		if c.bare {
			cmd.Env = []string{}
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !slices.Contains(strings.Fields(string(out)), "atexit_sleep_ms=0") {
			t.Errorf("%s: the fake's GORACE is %q, want atexit_sleep_ms=0 in it", c.name, out)
		}
	}
}
