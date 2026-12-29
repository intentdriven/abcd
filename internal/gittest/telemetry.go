package gittest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// GoTelemetryOff switches Go's telemetry off for the go command env starts, by
// running `go telemetry off` under it. A test that runs the real go, not a
// stub, with a temporary folder as its HOME calls it first, with the
// environment that go gets: in a fresh home the go command starts a child
// process that may outlive it and writes under the user config folder, and the
// test then fails in cleanup with "directory not empty"
// (iss-2609092116378524). `go telemetry off` is the one go command that starts
// no such child, and no environment variable switches the telemetry off. Env
// does it for the home it makes or adopts, the first in a test only; a home
// given after that needs this call.
//
// The go is the one on the test's PATH, so call it before a stub goes there.
//
// The command writes a setting, so it runs only where that setting is the
// test's own. An env whose HOME is not in the temporary directory fails the
// test. With HOME there and the user config folder elsewhere, as
// XDG_CONFIG_HOME can put it on Linux (a hosted CI runner, for one, points it
// under the runner's own home, not the test's), no go command is started: Go
// keeps its telemetry files in the config folder, so none lands in the test's
// home to race the cleanup.
func GoTelemetryOff(t testing.TB, env []string) {
	t.Helper()
	ours, err := telemetryIsTheTests(runtime.GOOS, env)
	if err != nil {
		t.Fatalf("gittest: go telemetry off: %v", err)
	}
	if !ours {
		return
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("gittest: go telemetry off: %v", err)
	}
	cmd := exec.Command(goBin, "telemetry", "off")
	// No module's go.mod is read and no other toolchain fetched into the home.
	cmd.Dir = os.TempDir()
	cmd.Env = append(slices.Clone(env), "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gittest: go telemetry off: %v\n%s", err, out)
	}
}

// telemetryIsTheTests reports whether the go command env starts on goos keeps
// its telemetry in a folder of the test's own, one in the temporary directory.
// It is an error for env's HOME to lie anywhere else.
func telemetryIsTheTests(goos string, env []string) (bool, error) {
	if home := envValue(env, "HOME"); !inTestTemp(home) {
		return false, fmt.Errorf("the HOME the environment names, %q, is not in the temporary directory", home)
	}
	return inTestTemp(goConfigDir(goos, env)), nil
}

// goConfigDir is what os.UserConfigDir answers on goos under env, where the go
// command keeps its telemetry; "" where env names none. abcd has no Windows
// target, so only the two rules it builds for are read.
func goConfigDir(goos string, env []string) string {
	home := envValue(env, "HOME")
	if goos != "darwin" {
		if dir := envValue(env, "XDG_CONFIG_HOME"); dir != "" {
			return dir
		}
		if home == "" {
			return ""
		}
		return filepath.Join(home, ".config")
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, "Library", "Application Support")
}

// envValue is name's value in env, the last entry winning, as it does for the
// program env starts.
func envValue(env []string, name string) string {
	value := ""
	for _, kv := range env {
		if k, v, _ := strings.Cut(kv, "="); k == name {
			value = v
		}
	}
	return value
}

// inTestTemp reports whether dir lies below the OS temporary directory, or
// below GOTMPDIR, where t.TempDir makes its folders when that is set.
func inTestTemp(dir string) bool {
	for _, root := range []string{os.TempDir(), os.Getenv("GOTMPDIR")} {
		if root == "" {
			continue
		}
		resolved, _ := filepath.EvalSymlinks(root)
		for _, r := range []string{root, resolved} {
			if rel, err := filepath.Rel(r, dir); err == nil && rel != "." && filepath.IsLocal(rel) {
				return true
			}
		}
	}
	return false
}
