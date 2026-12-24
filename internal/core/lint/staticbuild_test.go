package lint_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The published programs promise to need no C library (adr-21), so they start on
// any Linux distribution. A native build turns cgo on by default and links the
// build machine's C library, and only a cross-compiled one has it off. So the
// build recipe turns it off for every target, and the release's guard refuses a
// program that was built with it on.

// TestMakeBuildTurnsCGOOff runs the real build recipe with a stand-in go that
// records the environment of each build, under an inherited CGO_ENABLED=1.
func TestMakeBuildTurnsCGOOff(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("no make on PATH")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	writeStandInGo(t, dir, "#!/bin/sh\n[ \"$1\" = build ] && echo \"$GOOS/$GOARCH CGO_ENABLED=$CGO_ENABLED\" >>\"$BUILD_CALLS\"\nexit 0\n")

	cmd := exec.Command("make", "--no-print-directory", "build", "BINDIR="+filepath.Join(dir, "bin"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"BUILD_CALLS="+calls, "CGO_ENABLED=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("make build: %v\n%s", err, out)
	}
	got, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	slices.Sort(lines)
	want := []string{
		"darwin/amd64 CGO_ENABLED=0",
		"darwin/arm64 CGO_ENABLED=0",
		"linux/amd64 CGO_ENABLED=0",
		"linux/arm64 CGO_ENABLED=0",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("make build ran:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

// TestVCSStampGuardRefusesCGO runs scripts/check-vcs-stamp.sh over a program
// whose build data a stand-in go prints.
func TestVCSStampGuardRefusesCGO(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash on PATH")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "..", "scripts", "check-vcs-stamp.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const stamped = "\tmod\tgithub.com/intentdriven/abcd\tv1.0.0\t\n\tbuild\tvcs.revision=0123456789abcdef\n\tbuild\tvcs.modified=false\n"
	for _, c := range []struct {
		name, buildData string
		accept          bool
	}{
		{"cgo off", stamped + "\tbuild\tCGO_ENABLED=0\n", true},
		{"cgo on", stamped + "\tbuild\tCGO_ENABLED=1\n", false},
		{"no cgo line", stamped, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "bin"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "bin", "abcd-linux-amd64"), []byte(c.buildData), 0o600); err != nil {
				t.Fatal(err)
			}
			// go version -m <program>: the stand-in prints the program's text.
			writeStandInGo(t, dir, "#!/bin/sh\ncat \"$3\"\n")
			cmd := exec.Command("bash", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "TAG=v1.0.0")
			out, err := cmd.CombinedOutput()
			if c.accept {
				if err != nil {
					t.Fatalf("the guard refused a program built with cgo off: %v\n%s", err, out)
				}
				return
			}
			if err == nil {
				t.Fatalf("the guard accepted the program:\n%s", out)
			}
			if !strings.Contains(string(out), "CGO_ENABLED=0") {
				t.Errorf("the refusal does not name CGO_ENABLED=0:\n%s", out)
			}
		})
	}
}

func writeStandInGo(t *testing.T, dir, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}
