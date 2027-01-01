package runner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestClaudeLaunchPassesTheBareFlag is criterion 6: the claude CLI runner
// launches in print mode with --bare, so the target repository's hooks and
// configured servers do not run, and grants the role's contract's tools
// without a prompt.
func TestClaudeLaunchPassesTheBareFlag(t *testing.T) {
	f := newFake(t, "ok", Claude)
	ans, transcript, err := unfencedClaude("").Run(context.Background(), f.request("ruthless-reviewer"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	argv := f.argv(t, Claude)
	for _, want := range []string{"--print", "--bare", "--output-format", "stream-json", "--no-session-persistence",
		"--permission-mode", "dontAsk", "--allowedTools=Read,Grep"} {
		if !slices.Contains(argv, want) {
			t.Errorf("claude argv %q lacks %q", argv, want)
		}
	}
	if argv[len(argv)-2] != "--" {
		t.Errorf("the prompt is not behind the end-of-options marker: %q", argv)
	}
	if ans.SessionID != "fake-session-1" || ans.Model != "fake-model" || ans.Text != "done" {
		t.Errorf("answer = %+v", ans)
	}
	if !strings.Contains(string(transcript), `"type":"result"`) {
		t.Errorf("transcript does not carry the event stream: %q", transcript)
	}
}

// TestClaudeModelRouteReachesTheLaunch: a configured model route is passed as
// the model the harness asks for, as one argument.
func TestClaudeModelRouteReachesTheLaunch(t *testing.T) {
	f := newFake(t, "ok", Claude)
	if _, _, err := unfencedClaude("local/qwen3-coder").Run(context.Background(), f.request("scribe")); err != nil {
		t.Fatalf("run: %v", err)
	}
	if argv := f.argv(t, Claude); !slices.Contains(argv, "--model=qwen3-coder") {
		t.Errorf("claude argv %q lacks the model", argv)
	}
}

// TestOpenCodeLaunch: the opencode runner uses run mode with raw JSON events,
// no external plugins, the repository as its directory, and the brief attached.
func TestOpenCodeLaunch(t *testing.T) {
	f := newFake(t, "ok", OpenCode)
	req := f.request("ruthless-reviewer")
	ans, _, err := newOpenCode("openrouter/qwen/qwen3-coder").Run(context.Background(), req)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	argv := f.argv(t, OpenCode)
	if argv[0] != "run" {
		t.Errorf("opencode argv %q does not start with run", argv)
	}
	for _, want := range []string{"--format=json", "--pure", "--dir=" + req.Dir, "--file=" + req.Brief,
		"--model=openrouter/qwen/qwen3-coder"} {
		if !slices.Contains(argv, want) {
			t.Errorf("opencode argv %q lacks %q", argv, want)
		}
	}
	if argv[len(argv)-2] != "--" {
		t.Errorf("the prompt is not behind the end-of-options marker: %q", argv)
	}
	// Run mode names no model, so the served model is empty and the one the
	// runner passed is the asked side's (iss-2610161709506207).
	if ans.SessionID != "ses_fake1" || ans.Text != "done" || ans.Model != "" || ans.ModelAsked != "openrouter/qwen/qwen3-coder" {
		t.Errorf("answer = %+v", ans)
	}
}

// TestSameBriefAndContractEveryRoute is criterion 1's input half: every
// runner is handed the one prompt prompt renders, naming the role, the brief
// and the receipt path the host sub-agent is handed.
func TestSameBriefAndContractEveryRoute(t *testing.T) {
	f := newFake(t, "ok", Claude, OpenCode)
	req := f.request("security-reviewer")
	if _, _, err := unfencedClaude("").Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if _, _, err := newOpenCode("").Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	want := prompt(req)
	for _, h := range []string{Claude, OpenCode} {
		argv := f.argv(t, h)
		if got := argv[len(argv)-1]; got != want {
			t.Errorf("%s prompt = %q, want %q", h, got, want)
		}
	}
	for _, part := range []string{"security-reviewer", "Brief: " + req.Brief, "Receipt: " + req.Receipt} {
		if !strings.Contains(want, part) {
			t.Errorf("prompt %q lacks %q", want, part)
		}
	}
}

// TestFailureKinds: each way a harness can fail is a Failure naming its kind.
func TestFailureKinds(t *testing.T) {
	for _, tc := range []struct {
		mode    string
		harness string
		want    Reason
	}{
		{"exit1", Claude, ReasonFailed},
		{"garbage", Claude, ReasonUnparsable},
		{"refuse", Claude, ReasonRefused},
		{"exit1", OpenCode, ReasonFailed},
		{"garbage", OpenCode, ReasonUnparsable},
		{"refuse", OpenCode, ReasonRefused},
	} {
		t.Run(tc.harness+"-"+tc.mode, func(t *testing.T) {
			f := newFake(t, tc.mode, tc.harness)
			var r Runner = unfencedClaude("")
			if tc.harness == OpenCode {
				r = newOpenCode("")
			}
			_, _, err := r.Run(context.Background(), f.request("scribe"))
			var fl *Failure
			if !errors.As(err, &fl) || fl.Reason != tc.want {
				t.Fatalf("err = %v, want a %s failure", err, tc.want)
			}
		})
	}
}

// TestAModelPastItsShapeIsARefusalOfTheRoute: the model a harness's init
// event reports is bounded and shaped as a session id is. One past the bound,
// or one carrying control bytes, fails the route (a fallback, recorded),
// never an answer that carries it on into the run's state; a real id with a
// bracketed suffix is an answer.
func TestAModelPastItsShapeIsARefusalOfTheRoute(t *testing.T) {
	for _, mode := range []string{"hugemodel", "ctrlmodel"} {
		t.Run(mode, func(t *testing.T) {
			f := newFake(t, mode, Claude)
			ans, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
			var fl *Failure
			if !errors.As(err, &fl) || fl.Reason != ReasonUnparsable {
				t.Fatalf("err = %v, want an unparsable failure", err)
			}
			if ans.Model != "" || strings.Contains(fl.Detail, "\x1b") || len(fl.Detail) > 200 {
				t.Fatalf("the model travelled on: answer %d bytes, detail %q", len(ans.Model), fl.Detail)
			}
		})
	}
	f := newFake(t, "suffixmodel", Claude)
	ans, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
	if err != nil || ans.Model != "claude-opus-4-6[1m]" {
		t.Fatalf("a real model id is an answer: %+v %v", ans, err)
	}
}

// TestAHarnessOthersCanWriteIsRefused: a harness binary, or the directory it
// is reached through, that group or other can write is refused before launch
// and named as such: anyone who can write it chooses what runs.
func TestAHarnessOthersCanWriteIsRefused(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		f := newFake(t, "ok", Claude)
		if err := os.Chmod(f.bin, 0o777); err != nil {
			t.Fatal(err)
		}
		assertWritableRefused(t, f)
	})
	t.Run("binary", func(t *testing.T) {
		f := newFake(t, "ok")
		self, _ := os.Executable()
		raw, err := os.ReadFile(self)
		if err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(f.bin, Claude)
		if err := os.WriteFile(bin, raw, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(bin, 0o772); err != nil {
			t.Fatal(err)
		}
		assertWritableRefused(t, f)
	})
}

// TestAHarnessOnlyTheAdministratorGroupCanWriteIsAdmitted: a directory PATH
// reaches a harness through that is group-writable, never other-writable, and
// whose group is darwin's admin group (gid 80: the Homebrew /opt/homebrew/bin
// shape) is admitted on darwin, since members of that group can sudo by
// default. gid 0 is refused on every OS (being in Linux's root group or
// darwin's wheel does not by itself let a member act as root), gid 80 is
// refused off darwin, and any other-writable directory is refused whatever
// its group.
func TestAHarnessOnlyTheAdministratorGroupCanWriteIsAdmitted(t *testing.T) {
	var admin []uint32
	nonAdmin := []uint32{0, 20, 1000}
	if runtime.GOOS == "darwin" {
		admin = append(admin, 80)
	} else {
		nonAdmin = append(nonAdmin, 80)
	}
	withGroup := func(t *testing.T, gid uint32) {
		t.Helper()
		prev := fileGroup
		fileGroup = func(os.FileInfo) (uint32, bool) { return gid, true }
		t.Cleanup(func() { fileGroup = prev })
	}
	for _, gid := range admin {
		t.Run("0775 gid "+strconv.Itoa(int(gid))+" admits", func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			if err := os.Chmod(f.bin, 0o775); err != nil {
				t.Fatal(err)
			}
			withGroup(t, gid)
			if _, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe")); err != nil {
				t.Fatalf("run: %v, want a harness only the administrator group can write admitted", err)
			}
			if !f.launched(Claude) {
				t.Fatal("the harness was not launched")
			}
		})
	}
	for _, gid := range []uint32{0, 80} {
		t.Run("0777 gid "+strconv.Itoa(int(gid))+" refuses", func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			if err := os.Chmod(f.bin, 0o777); err != nil {
				t.Fatal(err)
			}
			withGroup(t, gid)
			assertWritableRefused(t, f)
		})
	}
	for _, gid := range nonAdmin {
		t.Run("0775 gid "+strconv.Itoa(int(gid))+" refuses", func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			if err := os.Chmod(f.bin, 0o775); err != nil {
				t.Fatal(err)
			}
			withGroup(t, gid)
			assertWritableRefused(t, f)
		})
	}
	t.Run("0775 unknown group refuses", func(t *testing.T) {
		f := newFake(t, "ok", Claude)
		if err := os.Chmod(f.bin, 0o775); err != nil {
			t.Fatal(err)
		}
		prev := fileGroup
		fileGroup = func(os.FileInfo) (uint32, bool) { return 0, false }
		t.Cleanup(func() { fileGroup = prev })
		assertWritableRefused(t, f)
	})
}

func assertWritableRefused(t *testing.T, f fakeEnv) {
	t.Helper()
	_, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent || !strings.Contains(fl.Detail, "group or other can write") {
		t.Fatalf("err = %v, want the writable harness refused as absent, naming why", err)
	}
	if f.launched(Claude) {
		t.Fatal("a harness others can write was launched")
	}
}

// TestAbsentBinaryIsAbsent: a harness that is not on PATH is absent, and
// nothing runs.
func TestAbsentBinaryIsAbsent(t *testing.T) {
	f := newFake(t, "ok")
	_, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent {
		t.Fatalf("err = %v, want absent", err)
	}
}

// TestBinaryInsideTheRepositoryIsRefused: a PATH entry that resolves inside
// the repository the role runs in is repository content, never run.
func TestBinaryInsideTheRepositoryIsRefused(t *testing.T) {
	f := newFake(t, "ok")
	self, _ := os.Executable()
	planted := filepath.Join(f.repo, "tools")
	if err := os.Mkdir(planted, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(planted, Claude), raw, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", planted)
	_, _, err = unfencedClaude("").Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent {
		t.Fatalf("err = %v, want the planted binary refused as absent", err)
	}
	if f.launched(Claude) {
		t.Fatal("the binary inside the repository was launched")
	}
}

// TestBinaryReachedThroughADirectoryLinkIntoTheRepositoryIsRefused: a PATH
// entry outside the repository that is a link to a directory inside it
// reaches the repository's own entries, so a link the repository holds there
// is repository content and never run, though it points at a harness outside.
func TestBinaryReachedThroughADirectoryLinkIntoTheRepositoryIsRefused(t *testing.T) {
	f := newFake(t, "ok")
	self, _ := os.Executable()
	planted := filepath.Join(f.repo, "tools")
	if err := os.Mkdir(planted, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, filepath.Join(planted, Claude)); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(planted, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", alias)
	_, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent {
		t.Fatalf("err = %v, want the link reached through a directory link refused as absent", err)
	}
	if f.launched(Claude) {
		t.Fatal("the link inside the repository was launched")
	}
}

// TestLaunchEnvironmentIsScrubbed: an inherited repository-selection or config
// injection variable never reaches the harness, and the launch runs in the
// repository directory with no stdin.
func TestLaunchEnvironmentIsScrubbed(t *testing.T) {
	f := newFake(t, "ok", Claude)
	t.Setenv("GIT_DIR", "/elsewhere/.git")
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.hooksPath'='/elsewhere'")
	if _, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe")); err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(f.log, Claude+".env"))
	for _, bad := range []string{"GIT_DIR=", "GIT_CONFIG_PARAMETERS="} {
		if strings.Contains(string(env), "\n"+bad) || strings.HasPrefix(string(env), bad) {
			t.Errorf("the harness inherited %s", bad)
		}
	}
	cwd, _ := os.ReadFile(filepath.Join(f.log, Claude+".cwd"))
	want, _ := filepath.EvalSymlinks(f.repo)
	if got, _ := filepath.EvalSymlinks(string(cwd)); got != want {
		t.Errorf("harness ran in %q, want %q", got, want)
	}
}

// TestNoCredentialInArgumentOrError: the harness's own credential stays in its
// environment; abcd never puts it on the command line, and a harness that
// echoes it while failing does not carry it into the error abcd returns.
func TestNoCredentialInArgumentOrError(t *testing.T) {
	f := newFake(t, "exit1", Claude)
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	cred := "abcd-fake-credential-" + hex.EncodeToString(b)
	t.Setenv(fakeCredEnv, cred)
	_, _, err := unfencedClaude("").Run(context.Background(), f.request("scribe"))
	if err == nil {
		t.Fatal("a failing harness returned no error")
	}
	if strings.Contains(err.Error(), cred) {
		t.Errorf("the error carries the credential: %v", err)
	}
	for _, a := range f.argv(t, Claude) {
		if strings.Contains(a, cred) {
			t.Errorf("an argument carries the credential: %q", a)
		}
	}
	env, _ := os.ReadFile(filepath.Join(f.log, Claude+".env"))
	if !strings.Contains(string(env), fakeCredEnv+"="+cred) {
		t.Error("the harness did not receive its own credential from the environment")
	}
}

// TestTimeoutKillsTheProcessGroup: a harness past its time is killed with
// every process in the group the runner started, and reported as failed.
func TestTimeoutKillsTheProcessGroup(t *testing.T) {
	f := newFake(t, "hang", Claude)
	var err error
	launchUntilSpoken(t, f.log, "child.pid", 2*time.Second, func(bound time.Duration) error {
		req := f.request("scribe")
		req.Timeout = bound
		_, _, err = unfencedClaude("").Run(context.Background(), req)
		return err
	})
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFailed || !strings.Contains(fl.Detail, "time") {
		t.Fatalf("err = %v, want a failure for running out of time", err)
	}
	raw, rerr := os.ReadFile(filepath.Join(f.log, "child.pid"))
	if rerr != nil {
		t.Fatalf("the fake never started its child: %v", rerr)
	}
	pid, _ := strconv.Atoi(string(raw))
	deadline := time.Now().Add(10 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL) // our own fake's child, by its pid
			t.Fatalf("the harness's child %d outlived the kill", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestOutputIsBounded: a harness writing past the bound is cut off and
// reported, never read into memory whole.
func TestOutputIsBounded(t *testing.T) {
	f := newFake(t, "flood", Claude)
	c := unfencedClaude("")
	c.launch.maxStdout = 64 << 10
	_, transcript, err := c.Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || !strings.Contains(fl.Detail, "bound") {
		t.Fatalf("err = %v, want a failure naming the output bound", err)
	}
	if len(transcript) > 64<<10+4096 {
		t.Errorf("transcript is %d bytes, past the bound", len(transcript))
	}
}

// TestRequestIsCheckedBeforeLaunch: a relative path, a tool list that would
// split the flag, or a role that is not a plain name refuses before anything
// runs.
func TestRequestIsCheckedBeforeLaunch(t *testing.T) {
	f := newFake(t, "ok", Claude)
	for name, mut := range map[string]func(*Request){
		"relative brief": func(r *Request) { r.Brief = "brief.md" },
		"relative dir":   func(r *Request) { r.Dir = "repo" },
		"comma tool":     func(r *Request) { r.Tools = []string{"Read,Bash"} },
		"role":           func(r *Request) { r.Role = "../x" },
		"no session":     func(r *Request) { r.SessionID = "" },
	} {
		req := f.request("scribe")
		mut(&req)
		if _, _, err := unfencedClaude("").Run(context.Background(), req); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if f.launched(Claude) {
		t.Error("a refused request launched the harness")
	}
}

// TestBinaryInsideTheCheckoutIsRefused: a lane's worktree lives outside the
// checkout the run belongs to, so a program planted in that checkout and put
// on PATH is refused too, though it is not inside the directory the role
// runs in.
func TestBinaryInsideTheCheckoutIsRefused(t *testing.T) {
	f := newFake(t, "ok")
	self, _ := os.Executable()
	checkout := t.TempDir()
	planted := filepath.Join(checkout, "tools")
	if err := os.Mkdir(planted, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, filepath.Join(planted, OpenCode)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", planted)
	req := f.request("scribe")
	req.Checkout = checkout
	_, _, err := newOpenCode("").Run(context.Background(), req)
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent {
		t.Fatalf("err = %v, want the binary planted in the checkout refused as absent", err)
	}
	if f.launched(OpenCode) {
		t.Fatal("the binary inside the checkout was launched")
	}
}

// TestClaudeLaunchScopesItsToolsByPath: a contract may grant a tool on a path
// alone, in the harness's permission-rule form for an absolute path, and
// refuse a tool on a path outright; the grants travel in the allow flag and
// the refusals in the deny flag, each as one argument, however long the path.
func TestClaudeLaunchScopesItsToolsByPath(t *testing.T) {
	f := newFake(t, "ok", Claude)
	req := f.request("drain-judge")
	long := "//" + strings.Repeat("deep/", 40) + "judge"
	req.Tools = []string{"Read(" + long + "/**)", "Edit(" + long + "/answer.json)"}
	req.Denied = []string{"Read(//Users/a b/checkout/**)", "Edit(//Users/a b/checkout/**)"}
	if _, _, err := unfencedClaude("").Run(context.Background(), req); err != nil {
		t.Fatalf("run: %v", err)
	}
	argv := f.argv(t, Claude)
	for _, want := range []string{
		"--allowedTools=Read(" + long + "/**),Edit(" + long + "/answer.json)",
		"--disallowedTools=Read(//Users/a b/checkout/**),Edit(//Users/a b/checkout/**)",
	} {
		if !slices.Contains(argv, want) {
			t.Errorf("claude argv %q lacks %q", argv, want)
		}
	}
}

// TestADeniedToolIsCheckedAsAGrantIs: a refusal that would split the deny
// flag refuses the request before anything runs.
func TestADeniedToolIsCheckedAsAGrantIs(t *testing.T) {
	f := newFake(t, "ok", Claude)
	req := f.request("drain-judge")
	req.Denied = []string{"Read(//a),Edit(//b)"}
	if _, _, err := unfencedClaude("").Run(context.Background(), req); err == nil {
		t.Fatal("a deny list that splits the flag was accepted")
	}
	if f.launched(Claude) {
		t.Error("a refused request launched the harness")
	}
}
