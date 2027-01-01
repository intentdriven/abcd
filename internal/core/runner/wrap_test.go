package runner

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// standFence stands in for the fence: it keeps each policy, command and
// environment it is given and hands the command back as it was, so the fake
// harness runs. refuse is why its wraps fail.
type standFence struct {
	mu       sync.Mutex
	refuse   error
	down     bool     // the fence does not go up
	as       []string // what the wrap starts in place of the command
	started  func()
	policies []fence.Policy
	argv     [][]string
	env      [][]string
	cleaned  int
	asked    int   // wraps asked for, the refused ones too
	stays    error // what the cleanup says of a folder it could not remove
}

func (s *standFence) Check(context.Context, fence.Admit, fence.Policy) (fence.Evidence, error) {
	return fence.Evidence{}, nil
}

func (s *standFence) Wrap(p fence.Policy, argv, env []string) (fence.Command, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked++
	if s.refuse != nil {
		return fence.Command{}, s.refuse
	}
	s.policies, s.argv, s.env = append(s.policies, p), append(s.argv, argv), append(s.env, env)
	if s.started != nil {
		s.started()
	}
	if s.as != nil {
		argv = s.as
	}
	down := s.down
	return fence.Command{Argv: argv, Env: env, Up: func() bool { return !down }, Cleanup: func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cleaned++
		return s.stays
	}}, nil
}

func (s *standFence) Refusals(_, _ []byte) []fence.Refusal { return nil }

func (s *standFence) wraps() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.policies)
}

// standHome stands home in for the account's own, resolved, and returns it.
func standHome(t *testing.T, home string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return real, nil }))
	t.Setenv("CODEX_HOME", "")
	return real
}

// fencedHere skips where abcd derives no policy.
func fencedHere(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("abcd derives a fence's policy for macOS alone")
	}
}

// fencedOwn is the configuration that asks for the fence, loaded leaving the
// account's home as the test stood it in: a launch's own folders lie below it.
func fencedOwn(t *testing.T) *Config {
	t.Helper()
	home, err := gitutil.AccountHome()
	if err != nil {
		t.Fatal(err)
	}
	cfg := loadOwn(t, askedClaude)
	accountIs(t, home)
	return cfg
}

// workRequest is f's request with its directory one abcd made for the launch,
// in a stood-in account home.
func workRequest(t *testing.T, f fakeEnv, role string) (Request, string) {
	t.Helper()
	home := standHome(t, t.TempDir())
	dir, err := fence.NewWorkFolder(home, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte("# brief\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	req := f.request(role)
	req.Dir, req.Brief, req.Receipt = dir, filepath.Join(dir, "brief.md"), filepath.Join(dir, "receipt.json")
	return req, home
}

// TestAFencedLaunchStartsThroughTheWrap: the harness is started through the
// wrap with its own argv unchanged, under a policy of its own directory and
// temporary folder, with the launch's temporary folder and git's settings over
// the parent's, and the wrap's cleanup is run.
func TestAFencedLaunchStartsThroughTheWrap(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	t.Setenv("TMPDIR", "/private/tmp")
	req, _ := workRequest(t, f, "implementer")
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{Version: "test"})
	out, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req)
	if err != nil || out.Answer == nil || !f.launched(Claude) {
		t.Fatalf("the role did not run: %+v %v", out, err)
	}
	if stand.wraps() != 1 || stand.cleaned != 1 {
		t.Fatalf("%d wraps and %d cleanups", stand.wraps(), stand.cleaned)
	}
	if got, want := stand.argv[0][1:], f.argv(t, Claude); !slices.Equal(got, want) {
		t.Errorf("the wrap was given %q, and the harness ran %q", got, want)
	}
	p := stand.policies[0]
	if !slices.Contains(p.Write, req.Dir) || !slices.Contains(p.Write, p.Temp) || p.RunsTests {
		t.Errorf("the policy writes %q", p.Write)
	}
	env := stand.env[0]
	for name, want := range map[string]string{"TMPDIR": p.Temp, "GOTMPDIR": p.Temp, "CLAUDE_CODE_TMPDIR": p.Temp,
		"SSL_CERT_FILE": systemCertificates, "CLAUDE_CONFIG_DIR": filepath.Join(p.Temp, "config")} {
		if got, _ := envValue(env, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for i, s := range fencedGitSettings {
		k, _ := envValue(env, "GIT_CONFIG_KEY_"+string(rune('0'+i)))
		v, _ := envValue(env, "GIT_CONFIG_VALUE_"+string(rune('0'+i)))
		if k != s[0] || v != s[1] {
			t.Errorf("git setting %d is %q=%q", i, k, v)
		}
	}
	if n, _ := envValue(env, "GIT_CONFIG_COUNT"); n != "3" {
		t.Errorf("GIT_CONFIG_COUNT = %q", n)
	}
}

// TestAWrapOrDerivationThatFailsStartsNothing: the failure is `fenced`, and
// the harness is not run.
func TestAWrapOrDerivationThatFailsStartsNothing(t *testing.T) {
	fencedHere(t)
	for name, change := range map[string]func(*standFence, *Request){
		"the wrap fails": func(s *standFence, _ *Request) { s.refuse = errors.New("no") },
		"a directory abcd did not make": func(_ *standFence, r *Request) {
			dir := filepath.Dir(r.Dir)
			r.Dir, r.Brief, r.Receipt = dir, filepath.Join(dir, "brief.md"), filepath.Join(dir, "receipt.json")
		},
		"a linked worktree": func(_ *standFence, r *Request) {
			if err := os.WriteFile(filepath.Join(r.Dir, ".git"), []byte("gitdir: /x\n"), 0o600); err != nil {
				panic(err)
			}
		},
		"a repository": func(_ *standFence, r *Request) {
			if err := os.Mkdir(filepath.Join(r.Dir, ".git"), 0o700); err != nil {
				panic(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			req, _ := workRequest(t, f, "implementer")
			stand := &standFence{}
			change(stand, &req)
			cfg := fencedOwn(t).WithFence(stand, fence.Evidence{})
			h := newHarness(t, cfg, true)
			out, err := h.d.Dispatch(context.Background(), req)
			wantFenced(t, err, name)
			if f.launched(Claude) || out.Handoff || out.Fallback != nil || len(h.receipts) != 0 {
				t.Errorf("an agent was started or the role was handed on: %+v %v", out, h.receipts)
			}
		})
	}
}

// TestOpenCodeAndCodexAreRefusedWhereverTheFenceIsAsked, even where the check
// passed, since abcd puts neither behind it yet.
func TestOpenCodeAndCodexAreRefusedWhereverTheFenceIsAsked(t *testing.T) {
	cfg := loadOwn(t, askedHostless).WithFence(&standFence{}, fence.Evidence{})
	f := newFake(t, "ok", OpenCode, Claude)
	out, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), f.request("implementer"))
	wantFenced(t, err, "opencode")
	if f.launched(OpenCode) || f.launched(Claude) || out.Handoff {
		t.Errorf("an agent was started or the role was handed to the host: %+v", out)
	}
	_, err = NewCodexReviewer(cfg).Review(context.Background(), CodexReview{})
	wantFenced(t, err, "codex review")
}

// TestNoModelMatrixCopyIsClaimedOnAFencedMachine, even where the check passed:
// its copy is a clone, which no launch abcd fences describes.
func TestNoModelMatrixCopyIsClaimedOnAFencedMachine(t *testing.T) {
	cfg := loadOwn(t, askedClaude).WithFence(&standFence{}, fence.Evidence{})
	err := cfg.CellReady(context.Background(), "implementer", t.TempDir(), "")
	wantFenced(t, err, "a cell")
	if err != nil && !strings.Contains(err.Error(), "model-matrix") {
		t.Errorf("it does not say what is refused: %v", err)
	}
}

// TestAFencedLoginStatusAndWallProofStartThroughTheWrap: each names the
// profile, a status that cannot be fenced is `fenced` and never no answer, and
// from the proof's start to the removal of its folder no git is run in it from
// outside.
func TestAFencedLoginStatusAndWallProofStartThroughTheWrap(t *testing.T) {
	fencedHere(t)
	w := newReproveWorld(t, "")
	standHome(t, w.p.PersonHome)
	stand := &standFence{}
	p := fencedOwn(t).WithFence(stand, fence.Evidence{}).FenceProfile(w.p)
	if err := CheckLogin(context.Background(), p); err != nil {
		t.Fatalf("the login status: %v", err)
	}
	if stand.wraps() != 1 || !slices.Contains(stand.policies[0].Write, p.Dir) {
		t.Fatalf("the login status was wrapped %d times", stand.wraps())
	}

	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWallSettings(p, self); err != nil {
		t.Fatal(err)
	}
	git, log := gitRecorder(t)
	var before int
	stand.started = func() { before = len(gitCalls(t, log)) }
	if err := ProveWall(context.Background(), p, self); err != nil {
		t.Fatalf("the wall proof: %v", err)
	}
	proof := stand.policies[len(stand.policies)-1]
	if stand.wraps() != 2 {
		t.Fatalf("%d wraps", stand.wraps())
	}
	// The harness reads the registry at its base from inside the launch, so
	// only what this process started counts as from outside.
	mine := strconv.Itoa(os.Getpid()) + " "
	if !slices.ContainsFunc(gitCalls(t, log), func(call string) bool { return strings.HasPrefix(call, mine) }) {
		t.Fatal("the recorder saw no git of this process's")
	}
	for _, call := range gitCalls(t, log)[before:] {
		for _, dir := range proof.Write {
			if strings.HasPrefix(call, mine) && strings.Contains(call, dir) {
				t.Errorf("%s was run in the proof's folder after its launch began: %s", git, call)
			}
		}
	}

	stand.refuse = errors.New("no")
	err = CheckLogin(context.Background(), p)
	wantFenced(t, err, "a status whose wrap fails")
	var none *NoVerdictError
	if errors.As(err, &none) {
		t.Errorf("it reads as no answer: %v", err)
	}
	wantFenced(t, ProveWall(context.Background(), p, self), "a proof whose wrap fails")
}

// gitRecorder puts a git first on PATH that writes where and how it was run
// and then runs the real one.
func gitRecorder(t *testing.T) (git, log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "calls")
	git = filepath.Join(dir, "git")
	script := "#!/bin/sh\nprintf '%s %s %s\\n' \"$PPID\" \"$PWD\" \"$*\" >> '" + log + "'\nexec /usr/bin/git \"$@\"\n"
	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return git, log
}

func gitCalls(t *testing.T, log string) []string {
	t.Helper()
	raw, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

// TestAFencedEnvironment: the person's proxy variables are dropped, git's
// settings follow those already counted, and where git is Apple's starter the
// Command Line Tools are named, or the launch refused naming them.
func TestAFencedEnvironment(t *testing.T) {
	bin := t.TempDir()
	starter := filepath.Join(bin, "git")
	if err := os.WriteFile(starter, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(starter)
	if err != nil {
		t.Fatal(err)
	}
	was := [3]string{fenceOS, appleGit, commandLineTools}
	t.Cleanup(func() { fenceOS, appleGit, commandLineTools = was[0], was[1], was[2] })
	fenceOS, appleGit, commandLineTools = "darwin", real, t.TempDir()
	in := []string{"PATH=" + bin, "HTTPS_PROXY=http://someone@proxy.invalid", "no_proxy=x", "TMPDIR=/private/tmp",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=a.b", "GIT_CONFIG_VALUE_0=c"}
	out, err := fencedEnv(in, "/t", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"TMPDIR": "/t", "DEVELOPER_DIR": commandLineTools, "GIT_CONFIG_COUNT": "4",
		"GIT_CONFIG_KEY_0": "a.b", "GIT_CONFIG_KEY_1": "gc.auto", "GIT_CONFIG_KEY_3": "commit.gpgsign"} {
		if got, _ := envValue(out, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"HTTPS_PROXY", "no_proxy", "CLAUDE_CONFIG_DIR"} {
		if got, ok := envValue(out, name); ok {
			t.Errorf("%s = %q is still set", name, got)
		}
	}
	commandLineTools = filepath.Join(bin, "absent")
	if _, err := fencedEnv(in, "/t", ""); err == nil || !strings.Contains(err.Error(), commandLineTools) {
		t.Errorf("with no Command Line Tools: %v", err)
	}
}

// TestTheWallProofAllowsWhatTheFenceSets: behind the fence the shell holds the
// names abcd and the runtime set, the way out's address with its token among
// them; with no fence the same names fail the proof.
func TestTheWallProofAllowsWhatTheFenceSets(t *testing.T) {
	for _, name := range fencedProofNames {
		line := []byte(wallEnvMarker + name + "\n")
		if got := outsideStageEnv(line, stageShellAllowed); got == "" {
			continue // the stage's own list carries it
		}
		if got := outsideStageEnv(line, func(n string) bool { return slices.Contains(fencedProofNames, n) || stageShellAllowed(n) }); got != "" {
			t.Errorf("%s is refused behind the fence", got)
		}
	}
	for _, name := range []string{"GIT_CONFIG_KEY_0", "DEVELOPER_DIR", "SANDBOX_RUNTIME", "GIT_SSH_COMMAND"} {
		if stageShellAllowed(name) {
			t.Errorf("%s is on the list of a shell with no fence", name)
		}
	}
	if slices.Contains(fencedProofNames, "SSH_AUTH_SOCK") || slices.Contains(fencedProofNames, "ANTHROPIC_API_KEY") {
		t.Error("a credential or a socket is on the fenced list")
	}
}

// TestTheStagesFilesTheFenceReadsAreTheRunnersOwn: derive names the stage's
// shell file and git configuration by these names.
func TestTheStagesFilesTheFenceReadsAreTheRunnersOwn(t *testing.T) {
	if stageEnvName != "stage-env.sh" || filepath.Base(stageGitFile(Profile{StageRoot: "/s"})) != "gitconfig" {
		t.Errorf("the stage's files are %s and %s, which the fence's read list does not name", stageEnvName, stageGitFile(Profile{}))
	}
}

// launchPointCalls is every call of the launch point in this package, and
// whether it starts behind the fence. A matrix run's copies start through the
// two adapters' Run, as a lane's roles do.
var launchPointCalls = map[string]string{
	"claude.go Run":                  "fenced",
	"wall.go CheckLogin":             "fenced",
	"wall.go ProveWall":              "fenced",
	"limit_probe.go probeLimit":      "fenced",
	"opencode.go Run":                "refused where the fence is asked",
	"codex_launch.go startCodex":     "refused where the fence is asked",
	"opencode_grant.go rules":        "as before: a question of opencode's own settings",
	"opencode_grant.go defaultAgent": "as before: a question of opencode's own settings",
	"cellkey.go keyAddress":          "as before: a question of opencode's own settings",
	"codex_checks.go checkCodexGit":  "as before: a question of git's settings",
	"codex_probe.go control":         "as before: a version and settings probe",
	"pin.go version":                 "as before: a version",
	"proc.go Exec":                   "as before: a program of abcd's own choosing",
	"session_start.go ProveSession":  "unfenced: the person's own session",
}

// TestEveryCallOfTheLaunchPointIsListed: a call the list does not name fails,
// so a new way to start a program says whether it is fenced.
func TestEveryCallOfTheLaunchPointIsListed(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range parsed.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 7 {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "run" {
					found[file+" "+fn.Name.Name] = true
				}
				return true
			})
		}
	}
	for at := range found {
		if _, ok := launchPointCalls[at]; !ok {
			t.Errorf("%s calls the launch point and is not listed as fenced or not", at)
		}
	}
	for at := range launchPointCalls {
		if !found[at] {
			t.Errorf("%s is listed and calls the launch point no longer", at)
		}
	}
}
