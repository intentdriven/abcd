package cli

import (
	"encoding/json"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// `abcd land review codex` (itd-2612090324132384) from the command line, on
// the stand-in codex: no test starts the real program.

// codexLandWorld is landWorld with runner.codex set, a signed-in profile and
// the stand-in first on PATH, the stand-in computer holding a passing log.
func codexLandWorld(t *testing.T) (dir, record string) {
	t.Helper()
	dir, origin := landWorld(t)
	home := os.Getenv("HOME")
	bin, record := codextest.Fake(t)
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	listed, err := json.Marshal(origin)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := os.ReadFile(filepath.Join("..", "..", "core", "runner", "codex_baseline.toml"))
	if err != nil {
		t.Fatal(err)
	}
	profile := abcdhome.Path(home, "codex", "profiles", "reviewer")
	for path, body := range map[string]string{
		abcdhome.Path(home, "config.json"): `{"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex","repositories":[` +
			string(listed) + `]}}}`,
		filepath.Join(profile, "config.toml"): string(baseline),
		filepath.Join(profile, "auth.json"):   "{}",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prev := codexReviewer
	t.Cleanup(func() { codexReviewer = prev })
	codexReviewer = func(c *runner.Config) *runner.CodexCLI {
		return runner.StandInCodexForTest(c, codextest.Version, filepath.Join(home, "nowhere"), []string{"PATH=" + os.Getenv("PATH")})
	}
	return dir, record
}

// codexShip is an answer that approves and speaks of the change.
func codexShip(head string) string {
	return "### Files read\nchange.txt: adds a single plain line\n\n" + shipAnswer("SHIP", head)
}

// An approval with no Files read section makes no return: exit 1, and the
// message says why and where the answer is kept.
func TestLandReviewCodexApprovalWithoutTheSection(t *testing.T) {
	dir, record := codexLandWorld(t)
	codextest.Answered(t, record, "change.txt adds a line.\n\n"+shipAnswer("SHIP", headOf(t, dir)))
	code, _, stderr := reserveRun(t, dir, "land", "review", "codex")
	if code != 1 || !strings.Contains(stderr, "no ### Files read section") || !strings.Contains(stderr, "is kept at") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	noReturns(t, dir)
}

// The command writes a codex return that land --record-review takes beside an
// agent's, and says what it was.
func TestLandReviewCodexWritesAReturnThatRecordReviewAccepts(t *testing.T) {
	dir, record := codexLandWorld(t)
	head := headOf(t, dir)
	codextest.Answered(t, record, codexShip(head))

	code, stdout, stderr := reserveRun(t, dir, "land", "review", "codex", "--role", "security")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"codex/gpt-5.1-codex reviewed " + head + ": SHIP", "the security review, by codex", "return-codex-" + head[:12]} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout %q lacks %q", stdout, want)
		}
	}
	returns, err := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "reviews", "*", "return-codex-*.md"))
	if err != nil || len(returns) != 1 {
		t.Fatalf("returns = %v, %v", returns, err)
	}
	agent := filepath.Join(t.TempDir(), "agent.md")
	if err := os.WriteFile(agent, []byte("Reviewed head: "+head+"\n\nRead.\n\n"+shipAnswer("SHIP", head)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = reserveRun(t, dir, "land", "--record-review", returns[0], "--record-review", agent)
	if code != 0 {
		t.Fatalf("record-review: exit %d, stderr %q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir))); err != nil {
		t.Fatal(err)
	}
}

// A declined review exits 1 and says declined; the flags that bound a
// provider's call are refused for codex, and --role for a provider.
func TestLandReviewCodexRefusals(t *testing.T) {
	dir, record := codexLandWorld(t)
	codextest.Answered(t, record, "I'm sorry, but I can't help with that.\n")
	code, _, stderr := reserveRun(t, dir, "land", "review", "codex", "--role", "security")
	if code != 1 || !strings.Contains(stderr, "reads as a declined review") {
		t.Errorf("declined: exit %d, stderr %q", code, stderr)
	}
	noReturns(t, dir)
	for name, c := range map[string]struct {
		args []string
		want string
	}{
		"a first-byte wait":     {[]string{"codex", "--first-byte-wait", "5m"}, "--first-byte-wait"},
		"a role, no such block": {[]string{"work-gemini", "--role", "security"}, "no provider block"},
		"an empty model":        {[]string{"codex", "--model", ""}, "--model is empty"},
		"an empty effort":       {[]string{"codex", "--effort="}, "--effort is empty"},
		"an unknown effort":     {[]string{"codex", "--effort", "enormous"}, "is not an effort"},
		"effort, a provider":    {[]string{"work-gemini", "--effort="}, "--effort"},
		"project, a provider":   {[]string{"work-gemini", "--project"}, "--project"},
	} {
		starts := len(codextest.Calls(record))
		code, _, stderr := reserveRun(t, dir, append([]string{"land", "review"}, c.args...)...)
		if code != 2 || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: exit %d, stderr %q", name, code, stderr)
		}
		if got := codextest.Calls(record); len(got) != starts {
			t.Errorf("%s: codex was started: %q", name, got[starts:])
		}
	}
}

// --project, --effort and --model reach the launch, and the command says what
// codex was given.
func TestLandReviewCodexSaysWhatCodexWasGiven(t *testing.T) {
	dir, record := codexLandWorld(t)
	head := headOf(t, dir)
	base := strings.TrimSpace(gitCmd(t, dir, "merge-base", "HEAD", "origin/main"))
	codextest.Answered(t, record, codexShip(head))
	code, stdout, stderr := reserveRun(t, dir, "land", "review", "codex", "--project", "--effort", "low", "--model", "openai/gpt-5.2")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"codex/gpt-5.2 reviewed " + head + ": SHIP",
		"sent the change and able to read the project with the change in it, over base " + base, "effort:   low"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout %q lacks %q", stdout, want)
		}
	}
	argv := codextest.Recorded(record, "argv")
	if !strings.Contains(argv, "-m\ngpt-5.2\n--effort\nlow\n-\n") {
		t.Errorf("argv = %q", argv)
	}
	code, stdout, stderr = reserveRun(t, dir, "--json", "land", "review", "codex", "--project", "--effort", "low")
	if code != 0 || !strings.Contains(stdout, `"project": "`+base+`"`) || !strings.Contains(stdout, `"effort": "low"`) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// On this computer as it is, with nothing set, the command names the unset key
// and starts nothing.
func TestLandReviewCodexNotTurnedOnNamesTheKey(t *testing.T) {
	dir, _ := landWorld(t)
	code, _, stderr := reserveRun(t, dir, "land", "review", "codex")
	if code != 2 || !strings.Contains(stderr, "runner.codex is not set") || !strings.Contains(stderr, "nothing was sent") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

// An interrupt or a termination ends codex, removes the launch folder and keeps
// nothing of the answer.
func TestLandReviewCodexStopsOnASignal(t *testing.T) {
	dir, record := codexLandWorld(t)
	codextest.Answered(t, record, codexShip(headOf(t, dir)))
	reached := filepath.Join(record, "reached")
	codextest.Put(t, record, codextest.During, "/usr/bin/touch '"+reached+"'\nexec /bin/sleep 8\n")
	// The test's own catch keeps the signal from ending the test binary where
	// the command takes none.
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGTERM)
	defer signal.Stop(caught)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			if _, err := os.Stat(reached); err == nil {
				if self, err := os.FindProcess(os.Getpid()); err == nil {
					_ = self.Signal(syscall.SIGTERM)
				}
				return
			}
			select {
			case <-done:
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	code, _, stderr := reserveRun(t, dir, "land", "review", "codex")
	if code != 1 || !strings.Contains(stderr, "was stopped") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	noReturns(t, dir)
	left, err := os.ReadDir(abcdhome.Path(os.Getenv("HOME"), "codex", "launches"))
	if err != nil || len(left) != 0 {
		t.Errorf("launch folders left: %v, %v", left, err)
	}
}

// The help says what the person must do before anything can be sent.
func TestLandReviewHelpNamesThePersonsPartForCodex(t *testing.T) {
	asJSON := false
	long := newLandReviewCommand(&asJSON).Long
	for _, want := range []string{"land review codex", "scripts/probe-codex.sh", "runner.codex", "declined", "not given the\nrepository",
		"### Files read", "one line for each path", "DECLINED <head>", "--project", "--effort", "--model",
		strings.Join(runner.CodexEfforts, ", ")} {
		if !strings.Contains(long, want) {
			t.Errorf("land review --help does not say %q", want)
		}
	}
}

// A Codex review asked for by hand says once that it starts without the fence
// where the machine switched it off, and is refused where the machine asks for
// one, with no return written.
func TestLandReviewCodexSaysWhereItStandsOnTheFence(t *testing.T) {
	for off, want := range map[string]int{"true": 0, "false": 2} {
		t.Run(off, func(t *testing.T) {
			dir, record := codexLandWorld(t)
			home := os.Getenv("HOME")
			t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
			p := abcdhome.Path(home, "config.json")
			body, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			set := strings.Replace(string(body), `"runner":{`, `"runner":{"sandbox":{"off":`+off+`},`, 1)
			if err := os.WriteFile(p, []byte(set), 0o600); err != nil {
				t.Fatal(err)
			}
			codextest.Answered(t, record, codexShip(headOf(t, dir)))
			code, stdout, stderr := reserveRun(t, dir, "land", "review", "codex")
			if code != want {
				t.Fatalf("exit %d, want %d:\n%s%s", code, want, stdout, stderr)
			}
			if off == "true" {
				if got := strings.Count(stdout+stderr, fenceNotFencedLine); got != 1 {
					t.Errorf("said %d times, want once:\n%s", got, stderr)
				}
				return
			}
			if !strings.Contains(stderr, "runner.sandbox.off is false") {
				t.Errorf("the refusal does not name the switch:\n%s", stderr)
			}
			noReturns(t, dir)
		})
	}
}
