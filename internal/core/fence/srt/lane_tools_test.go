//go:build fence && darwin

package srt_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/fence/srt"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// commandLineTools is where the system's C compiler lives, in a folder of the
// system list.
const commandLineTools = "/Library/Developer/CommandLineTools"

func outside(t *testing.T, name string, arg ...string) string {
	t.Helper()
	out, err := exec.Command(name, arg...).Output()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(out)
}

// ownRepository makes a repository at dir, outside any fence, under the shared
// hermetic git environment.
func ownRepository(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q", "--template=", dir)
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

// elsewhere reports that this computer keeps a tool where no launch of the
// test's reads it, which says nothing against the fence: the test leaves the
// tool out, and on the machine whose job is to run the lane that is a failure.
func elsewhere(t *testing.T, why string) {
	t.Helper()
	if os.Getenv("ABCD_FENCE_REQUIRE") != "" {
		t.Error(why)
		return
	}
	t.Log("not tried: " + why)
}

// readable reports whether the program at path leads into a folder of list.
func readable(path string, list []string) bool {
	real, err := filepath.EvalSymlinks(path)
	return err == nil && slices.ContainsFunc(list, func(dir string) bool { return strings.HasPrefix(real, dir+"/") })
}

// TestRealWallTheNamedSystemFilesAreEnough: a module with cgo is built, vetted and
// tested, also under the race detector, git commits, and Node and a login shell
// run in the machine's own time zone, while a file beside a named one and a
// listing of the folders that hold them are refused.
func TestRealWallTheNamedSystemFilesAreEnough(t *testing.T) {
	if _, err := os.Stat(commandLineTools + "/usr/bin/clang"); err != nil {
		why := "the system's C compiler is not where the list reads it: " + err.Error()
		elsewhere(t, why)
		t.Skip(why)
	}
	goroot := strings.TrimSpace(outside(t, "go", "env", "GOROOT"))
	goroot, err := filepath.EvalSymlinks(goroot)
	if err != nil {
		t.Fatal(err)
	}
	zone := outside(t, "/bin/date", "+%Z %z")
	prefix := "/opt/homebrew"
	if _, err := os.Stat(prefix); err != nil {
		prefix = "/usr/local"
	}

	y := newYard(t)
	mod := filepath.Join(y.work, "m")
	y.put("module example.com/m\n\ngo 1.21\n", mod, "go.mod")
	// The repository is there before the launch: no launch writes git's settings.
	ownRepository(t, mod)
	y.put("package m\n\n// int twice(int n) { return 2 * n; }\nimport \"C\"\n\n// Twice is n twice.\nfunc Twice(n int) int { return int(C.twice(C.int(n))) }\n", mod, "m.go")
	y.put("package m\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {\n\tif Twice(2) != 4 {\n\t\tt.Fail()\n\t}\n}\n", mod, "m_test.go")
	p := y.policy()
	p.Read = append(p.Read, goroot)
	env := []string{
		"PATH=" + goroot + "/bin:" + prefix + "/bin:/usr/bin:/bin:/usr/sbin:/sbin",
		"GOTOOLCHAIN=local", "GOFLAGS=-trimpath", "GOPROXY=off", "CGO_ENABLED=1",
		"GOCACHE=" + y.work + "/gocache", "GOPATH=" + y.work + "/gopath",
		"DEVELOPER_DIR=" + commandLineTools,
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com",
	}
	step := func(what, script string) string {
		t.Helper()
		q := p
		temp, err := fence.NewTempFolder(y.home, "")
		if err != nil {
			t.Fatal(err)
		}
		folder, err := fence.NewCheckFolder(y.home, "")
		if err != nil {
			t.Fatal(err)
		}
		q.Temp, q.Folder, q.Write = temp, folder, []string{y.work, temp}
		out, errb, err := y.sh(q, "cd m && "+script, env...)
		if err != nil {
			t.Errorf("%s: %v\n%s%s", what, err, out, errb)
		}
		return out
	}
	step("build, vet and test with cgo", "go build ./... && go vet ./... && go test -count=1 ./...")
	step("the race detector", "go test -race -count=1 ./...")
	step("git", "git add m.go && git commit -q -m one && git log --oneline")
	if got := step("the time zone of a login shell", "/bin/zsh -l -c '/bin/date \"+%Z %z\"'"); got != zone {
		t.Errorf("a login shell reads %q, and outside it is %q", got, zone)
	}
	if got := step("the time zone of another", "/bin/bash -l -c '/bin/date \"+%Z %z\"'"); got != zone {
		t.Errorf("bash reads %q, and outside it is %q", got, zone)
	}
	// The Node on the launch's PATH, which a version manager's is not.
	if node := prefix + "/bin/node"; readable(node, p.Read) {
		offset := outside(t, node, "-p", "new Date(0).getTimezoneOffset()")
		if got := step("Node", "node -p 'new Date(0).getTimezoneOffset()'"); got != offset {
			t.Errorf("Node reads %q, and outside it is %q", got, offset)
		}
	} else {
		elsewhere(t, "no Node at "+node+" that the launch's list reads")
	}

	// Beside what is named: a listing of each folder, and a file there.
	for _, dir := range []string{"/private/etc", "/private/var/db", prefix + "/etc", prefix + "/var"} {
		if got := step("a listing of "+dir, "ls "+dir+" >/dev/null 2>&1 && echo listed; true"); got != "" {
			t.Errorf("%s was listed", dir)
		}
	}
	if got := step("a file beside a named one", "cat /private/etc/passwd /private/etc/man.conf >/dev/null 2>&1 && echo read; true"); got != "" {
		t.Error("a file beside a named one was read")
	}
}

// TestRealWallAFenceGoesUpAtTheLongestPathASocketAllows: its folder for the runtime at
// exactly the bound.
func TestRealWallAFenceGoesUpAtTheLongestPathASocketAllows(t *testing.T) {
	const bound = 81
	y := newYard(t)
	tail := len(abcdhome.Path("/h", "fence", "t", "xxxxxxxx", "s")) - len("/h")
	long := filepath.Join(y.home, strings.Repeat("h", bound-tail-len(y.home)-1))
	if err := os.Mkdir(long, 0o700); err != nil {
		t.Fatal(err)
	}
	y.home, y.adapter = long, &srt.Adapter{Home: long}
	if _, err := runner.CheckFence(context.Background(), y.adapter, y.adapter.Home, nil, false); err != nil {
		t.Fatal(err)
	}
	p := y.policy()
	if socket := filepath.Dir(p.Temp) + "/s"; len(socket) != bound {
		t.Fatalf("made %d bytes, meant %d", len(socket), bound)
	}
	got := y.try(p, "own-proxy")
	ok(t, got, "own-proxy")
}
