package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runner/codextest"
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
		return runner.StandInCodex(c, codextest.Version, filepath.Join(home, "nowhere"), []string{"PATH=" + os.Getenv("PATH")})
	}
	return dir, record
}

// The command writes a codex return that land --record-review takes beside an
// agent's, and says what it was.
func TestLandReviewCodexWritesAReturnThatRecordReviewAccepts(t *testing.T) {
	dir, record := codexLandWorld(t)
	head := headOf(t, dir)
	codextest.Answered(t, record, shipAnswer("SHIP", head))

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
	if code != 1 || !strings.Contains(stderr, "codex declined to make this review") {
		t.Errorf("declined: exit %d, stderr %q", code, stderr)
	}
	noReturns(t, dir)
	for name, c := range map[string]struct {
		args []string
		want string
	}{
		"a first-byte wait":     {[]string{"codex", "--first-byte-wait", "5m"}, "--first-byte-wait"},
		"a model":               {[]string{"codex", "--model", "x"}, "runner.codex.model"},
		"a role for a provider": {[]string{"work-gemini", "--role", "security"}, "--role"},
	} {
		code, _, stderr := reserveRun(t, dir, append([]string{"land", "review"}, c.args...)...)
		if code != 2 || !strings.Contains(stderr, c.want) {
			t.Errorf("%s: exit %d, stderr %q", name, code, stderr)
		}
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

// The help says what the person must do before anything can be sent.
func TestLandReviewHelpNamesThePersonsPartForCodex(t *testing.T) {
	asJSON := false
	long := newLandReviewCommand(&asJSON).Long
	for _, want := range []string{"land review codex", "scripts/probe-codex.sh", "runner.codex", "declined", "not given the\nrepository"} {
		if !strings.Contains(long, want) {
			t.Errorf("land review --help does not say %q", want)
		}
	}
}
