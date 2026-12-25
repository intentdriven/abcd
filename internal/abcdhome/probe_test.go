package abcdhome

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestStandInProbe is the small test program the stand-in home's tests start,
// here and from the command package: it says what a go test finds, or does in
// its home what a careless test would. It skips unless ABCD_TEST_PROBE asks.
func TestStandInProbe(t *testing.T) {
	switch os.Getenv("ABCD_TEST_PROBE") {
	case "print":
		machine, err := MachineHome()
		fmt.Printf("PROBE HOME=%s\n", os.Getenv("HOME"))
		fmt.Printf("PROBE MachineHome=%s err=%v\n", machine, err != nil)
		for _, name := range []string{"GOCACHE", "GOMODCACHE", "GOPATH", "GOENV", "XDG_CACHE_HOME",
			"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
			"XDG_BIN_HOME", "GIT_CONFIG_GLOBAL", "CLAUDE_CONFIG_DIR", "GH_CONFIG_DIR",
			"ABCD_PERSON_HOME", "ABCD_STAGE_HOME", "ABCD_LOAD_CHECK_HOME", "ABCD_TEST_HOME"} {
			if v, ok := os.LookupEnv(name); ok {
				fmt.Printf("PROBE %s=%s\n", name, v)
			} else {
				fmt.Printf("PROBE %s unset\n", name)
			}
		}
		// git's own answer; with none set anywhere it exits 1 and prints nothing.
		out, _ := exec.Command("git", "config", "--get", "user.useConfigOnly").Output()
		fmt.Printf("PROBE useConfigOnly=%s\n", strings.TrimSpace(string(out)))
	case "write":
		// The accident: a file and a folder in whatever HOME holds.
		home := os.Getenv("HOME")
		if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n"), 0o600); err != nil {
			t.Errorf("write: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(home, ".config", "probe"), 0o700); err != nil {
			t.Errorf("mkdir: %v", err)
		}
	case "make":
		// Makes the folder ABCD_TEST_PROBE_MAKE names, inside a parent the
		// caller closed, as a test running as root could make the stand-in.
		made := os.Getenv("ABCD_TEST_PROBE_MAKE")
		if err := os.Chmod(filepath.Dir(made), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(made, 0o700); err != nil {
			t.Fatal(err)
		}
	default:
		t.Skip("the probe runs only for a test that asks: ABCD_TEST_PROBE")
	}
}
