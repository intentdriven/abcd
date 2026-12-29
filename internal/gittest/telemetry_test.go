package gittest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A test that runs the go command under the HOME Env hands it must not start
// Go's telemetry: with the default mode the go command spawns a detached child
// that keeps writing counters under the temp HOME after the test ends, and the
// test's TempDir cleanup then fails with "directory not empty" (a CI flake on
// both platforms in the commit-msg hook tests).
func TestEnvTurnsGoTelemetryOff(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	cmd := exec.Command("go", "env", "GOTELEMETRY")
	cmd.Env = Env(t)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go env GOTELEMETRY: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "off" {
		t.Fatalf("go telemetry mode under the test HOME is %q, want off", got)
	}
}

// After GoTelemetryOff, a go command in that home leaves no telemetry folder of
// counters or of reports there: nothing started that could write during the
// test's cleanup.
func TestGoTelemetryOffLeavesNoCounterOrUploadFolder(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	home := t.TempDir()
	env := []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"),
		"GOCACHE=" + filepath.Join(home, "build"), "GOPATH=" + filepath.Join(home, "gopath")}
	GoTelemetryOff(t, env)
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir, cmd.Env = os.TempDir(), append(env, "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go env GOROOT: %v\n%s", err, out)
	}
	for _, name := range []string{"local", "upload"} {
		dir := filepath.Join(goConfigDir(runtime.GOOS, env), "go", "telemetry", name)
		if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("go left its telemetry %s folder under the test HOME (%v)", name, err)
		}
	}
}

// fatalRecorder is a testing.TB that keeps what Fatalf was told and ends the
// goroutine, as a test's own does.
type fatalRecorder struct {
	testing.TB
	said string
}

func (r *fatalRecorder) Helper() {}

func (r *fatalRecorder) Fatalf(format string, args ...any) {
	r.said = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// A HOME outside the temporary directory is the person's, or nobody's:
// GoTelemetryOff refuses it before any go starts, whatever XDG_CONFIG_HOME
// says. The home here is one nobody can make, so nothing is written even where
// the refusal is taken out.
func TestGoTelemetryOffRefusesAHomeThatIsNotTheTests(t *testing.T) {
	r := &fatalRecorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		GoTelemetryOff(r, []string{"HOME=/a-test-must-set-its-own-HOME", "XDG_CONFIG_HOME=" + t.TempDir()})
	}()
	<-done
	if !strings.Contains(r.said, "is not in the temporary directory") {
		t.Fatalf("GoTelemetryOff was not refused for a HOME outside the temporary directory: %q", r.said)
	}
}

// Where go keeps its telemetry under an environment, and whether that is the
// test's to switch off, for the rules of both systems, on either machine. The
// folder outside the temporary directory is one nobody can make.
func TestWhereGoKeepsItsTelemetry(t *testing.T) {
	home := t.TempDir()
	const outside = "/a-test-must-set-its-own-HOME/config"
	support := filepath.Join(home, "Library", "Application Support")
	for _, c := range []struct {
		name, goos string
		env        []string
		dir        string
		ours       bool
	}{
		{"darwin", "darwin", []string{"HOME=" + home}, support, true},
		{"darwin reads no XDG_CONFIG_HOME", "darwin", []string{"HOME=" + home, "XDG_CONFIG_HOME=" + outside}, support, true},
		{"linux with no XDG_CONFIG_HOME", "linux", []string{"HOME=" + home}, filepath.Join(home, ".config"), true},
		{"linux with one inside the temporary home", "linux", []string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, "cfg")}, filepath.Join(home, "cfg"), true},
		{"linux with one outside it", "linux", []string{"HOME=" + home, "XDG_CONFIG_HOME=" + outside}, outside, false},
		{"linux with an empty one", "linux", []string{"HOME=" + home, "XDG_CONFIG_HOME="}, filepath.Join(home, ".config"), true},
		{"the last entry wins", "linux", []string{"HOME=" + home, "XDG_CONFIG_HOME=" + outside, "XDG_CONFIG_HOME="}, filepath.Join(home, ".config"), true},
	} {
		if got := goConfigDir(c.goos, c.env); got != c.dir {
			t.Errorf("%s: go's config folder is %q, want %q", c.name, got, c.dir)
		}
		ours, err := telemetryIsTheTests(c.goos, c.env)
		if err != nil || ours != c.ours {
			t.Errorf("%s: the test's to switch off: %v (%v), want %v", c.name, ours, err, c.ours)
		}
	}
	for _, goos := range []string{"darwin", "linux"} {
		if ours, err := telemetryIsTheTests(goos, []string{"HOME=/a-test-must-set-its-own-HOME", "XDG_CONFIG_HOME=" + home}); err == nil || ours {
			t.Errorf("%s: a HOME outside the temporary directory was not refused: %v (%v)", goos, ours, err)
		}
	}
}
