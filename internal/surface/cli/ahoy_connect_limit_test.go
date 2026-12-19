package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/spf13/cobra"
)

// The weekly spending limit (iss-2612181504252516, part one): connect asks for
// it, keeps it only in the person's machine config beside the block, and a
// re-run for a block already connected sets or changes it. Every figure here
// is made up.

// fakeLimitSeam answers the limit step with answers in turn, recording what
// each question offered as the current limit.
type fakeLimitSeam struct {
	asked   int
	current []*float64
	vertex  []bool
}

func fakeLimit(t *testing.T, answers ...limitAnswer) *fakeLimitSeam {
	t.Helper()
	s := &fakeLimitSeam{}
	old := connectAskLimit
	t.Cleanup(func() { connectAskLimit = old })
	connectAskLimit = func(_ *cobra.Command, _ []string, _ string, current *float64, vertex bool) (limitAnswer, error) {
		s.current = append(s.current, current)
		s.vertex = append(s.vertex, vertex)
		a := limitAnswer{}
		if s.asked < len(answers) {
			a = answers[s.asked]
		}
		s.asked++
		return a, nil
	}
	return s
}

func usd(v float64) *float64 { return &v }

func connectGemini(t *testing.T, extra ...string) (stdout, stderr string, err error) {
	t.Helper()
	v := newModelVertex(t, vertexConnectKey)
	args := append([]string{"work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3-flash-preview", "--home", "abcd"}, extra...)
	stdout, stderr, err, _ = runConnect(t, "", args...)
	return
}

func TestConnectAsksTheWeeklyLimitAndKeepsItBesideTheBlock(t *testing.T) {
	hermeticEnv(t)
	repo := t.TempDir()
	t.Chdir(repo)
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t, limitAnswer{USD: usd(2.5)})
	stdout, stderr, err := connectGemini(t)
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if s.asked != 1 || s.current[0] != nil {
		t.Fatalf("the limit was asked %d time(s) with current %v, want once with none set", s.asked, s.current)
	}
	var cfg struct {
		Oracle struct {
			API map[string]map[string]any `json:"api"`
		} `json:"oracle"`
	}
	if err := json.Unmarshal([]byte(machineConfig(t)), &cfg); err != nil {
		t.Fatal(err)
	}
	if got := cfg.Oracle.API["work-gemini"]["weekly_limit_usd"]; got != 2.5 {
		t.Fatalf("the block holds weekly_limit_usd %v, want 2.5:\n%s", got, machineConfig(t))
	}
	if !strings.Contains(stdout, "weekly limit $2.50") {
		t.Errorf("the end screen does not say the limit:\n%s", stdout)
	}
	// Nothing about it reaches the repository.
	_ = filepath.WalkDir(repo, func(p string, d fs.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			if raw, _ := os.ReadFile(p); strings.Contains(string(raw), "weekly_limit") {
				t.Errorf("%s holds the limit", p)
			}
		}
		return nil
	})
}

func TestConnectWithNoAnswerKeepsTheDefaultAndWritesNothingForIt(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	fakeLimit(t, limitAnswer{})
	stdout, stderr, err := connectGemini(t)
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if strings.Contains(machineConfig(t), "weekly_limit_usd") {
		t.Errorf("a default was written:\n%s", machineConfig(t))
	}
	if !strings.Contains(stdout, "weekly limit $1.00, the default") {
		t.Errorf("the end screen does not say the default applies:\n%s", stdout)
	}
}

func TestConnectDoesNotAskAKeylessServer(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, "", nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t, limitAnswer{USD: usd(5)})
	base, _, _ := fakeProvider(t, 200, completionReply("qwen/qwen3-8b"))
	// A server on this machine that takes no key spends nothing: no question,
	// no limit written, none on the end screen.
	stdout, stderr, err, _ := runConnect(t, "", "local", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if s.asked != 0 || strings.Contains(machineConfig(t), "weekly_limit") || strings.Contains(stdout, "weekly limit") {
		t.Fatalf("a keyless server was asked %d time(s), or shows a limit:\n%s\n%s", s.asked, stdout, machineConfig(t))
	}
	// Naming a limit for one is refused, and its block takes none.
	if _, _, err, code := runConnect(t, "", "local", "--weekly-limit", "2"); err == nil || code != 2 {
		t.Fatalf("a keyless block took a limit: %v", err)
	}
	before := machineConfig(t)
	if _, _, err, code := runConnect(t, "", "desk", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none", "--weekly-limit", "2"); err == nil || code != 2 || machineConfig(t) != before {
		t.Fatalf("--weekly-limit with --home none: %v (code %d)", err, code)
	}
}

// Only a Vertex account has the shipped default (dcn-2612181503259527): a
// per-token route with no limit has none, writes nothing, and says it stays
// refused until one is set (adr-2611011231015519).
func TestAPerTokenAccountHasNoDefaultLimit(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, connectKey, nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t, limitAnswer{}, limitAnswer{USD: usd(3)})
	base, _, _ := fakeProvider(t, 200, completionReply("typesafe/jev-1.13"))
	stdout, stderr, err, _ := runConnect(t, "", "openrouter", "--base-url", base, "--model", "typesafe/jev-1.13", "--home", "abcd")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if s.asked != 1 || s.vertex[0] {
		t.Fatalf("asked %d time(s), vertex %v; want one question for a non-Vertex account", s.asked, s.vertex)
	}
	if strings.Contains(machineConfig(t), "weekly_limit_usd") || strings.Contains(stdout, "the default") || strings.Contains(stdout, "$1.00") ||
		!strings.Contains(stdout, "no weekly limit yet: a route is refused on this account until one is set (kept for now, not yet enforced)") {
		t.Fatalf("a per-token account shows or keeps a default:\n%s\n%s", stdout, machineConfig(t))
	}
	jout, _, err, _ := runConnect(t, "", "openrouter", "--weekly-limit", "default", "--json")
	var cleared struct {
		Limit   *float64 `json:"weekly_limit_usd"`
		Default bool     `json:"default"`
		Refused bool     `json:"refused_until_set"`
	}
	if err != nil || json.Unmarshal([]byte(jout), &cleared) != nil || cleared.Limit != nil || cleared.Default || !cleared.Refused {
		t.Fatalf("--weekly-limit default on a per-token account: %v %+v\n%s", err, cleared, jout)
	}
	// The re-run sets one, and the question was the non-Vertex one.
	if _, _, err, _ = runConnect(t, "", "openrouter"); err != nil || !strings.Contains(machineConfig(t), `"weekly_limit_usd": 3`) || s.vertex[1] {
		t.Fatalf("re-run: %v, vertex %v\n%s", err, s.vertex, machineConfig(t))
	}
}

func writeLimitMachineConfig(t *testing.T, body string) {
	t.Helper()
	p := abcdhome.Path(os.Getenv("HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConnectedBlockRerunOffersToSetOrChangeTheLimit(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	fakeLimit(t, limitAnswer{})
	v := newModelVertex(t, vertexConnectKey)
	if _, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3-flash-preview", "--home", "abcd"); err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	calls := v.calls.Load()

	// Re-run with the name alone: it asks, offering what is set now.
	s := fakeLimit(t, limitAnswer{USD: usd(3)}, limitAnswer{Keep: true}, limitAnswer{})
	stdout, stderr, err, _ := runConnect(t, "", "work-gemini")
	if err != nil {
		t.Fatalf("re-run: %v\n%s", err, stderr)
	}
	if s.asked != 1 || s.current[0] != nil {
		t.Fatalf("asked %d time(s), current %v", s.asked, s.current)
	}
	if !strings.Contains(machineConfig(t), `"weekly_limit_usd": 3`) || !strings.Contains(stdout, "weekly limit $3.00") {
		t.Errorf("the limit was not set to 3:\n%s\n%s", machineConfig(t), stdout)
	}
	// Again: the current figure is offered, keeping it changes nothing.
	if _, _, err, _ = runConnect(t, "", "work-gemini"); err != nil {
		t.Fatal(err)
	}
	if got := s.current[1]; got == nil || *got != 3 {
		t.Errorf("the second ask offered %v, want 3", got)
	}
	if !strings.Contains(machineConfig(t), `"weekly_limit_usd": 3`) {
		t.Errorf("keeping changed the limit:\n%s", machineConfig(t))
	}
	// An explicit default takes the member back out.
	if _, _, err, _ = runConnect(t, "", "work-gemini"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(machineConfig(t), "weekly_limit_usd") {
		t.Errorf("the default left the member in:\n%s", machineConfig(t))
	}
	if v.calls.Load() != calls {
		t.Errorf("changing the limit made %d call(s) to the service", v.calls.Load()-calls)
	}
}

func TestWeeklyLimitFlagSetsOnlyTheLimitAndNeedsATerminal(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t)
	v := newModelVertex(t, vertexConnectKey)
	if _, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3-flash-preview", "--home", "abcd"); err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	calls, baseline := v.calls.Load(), s.asked
	for _, tc := range []struct{ arg, want string }{{"2.5", `"weekly_limit_usd": 2.5`}, {"$4", `"weekly_limit_usd": 4`}} {
		if _, stderr, err, _ := runConnect(t, "", "work-gemini", "--weekly-limit", tc.arg); err != nil || !strings.Contains(machineConfig(t), tc.want) {
			t.Fatalf("--weekly-limit %s: %v\n%s\n%s", tc.arg, err, stderr, machineConfig(t))
		}
	}
	if _, _, err, _ := runConnect(t, "", "work-gemini", "--weekly-limit", "default"); err != nil || strings.Contains(machineConfig(t), "weekly_limit_usd") {
		t.Fatalf("--weekly-limit default: %v\n%s", err, machineConfig(t))
	}
	if s.asked != baseline || v.calls.Load() != calls {
		t.Errorf("the flag asked %d time(s) and made %d call(s)", s.asked, v.calls.Load()-calls)
	}
	for _, bad := range []string{"0", "-1", "abc", "1e9", "NaN", ""} {
		if _, _, err, code := runConnect(t, "", "work-gemini", "--weekly-limit", bad); err == nil || code != 2 {
			t.Errorf("--weekly-limit %q was not refused: %v", bad, err)
		}
	}
	stdout, _, err, _ := runConnect(t, "", "work-gemini", "--weekly-limit", "6", "--json")
	var out struct {
		Provider    string  `json:"provider"`
		WeeklyLimit float64 `json:"weekly_limit_usd"`
		IsDefault   bool    `json:"default"`
	}
	if err != nil || json.Unmarshal([]byte(stdout), &out) != nil || out.Provider != "work-gemini" || out.WeeklyLimit != 6 || out.IsDefault {
		t.Fatalf("--json: %v %+v\n%s", err, out, stdout)
	}

	// Off a terminal it is refused, and nothing is written.
	atNoTerminal(t)
	before := machineConfig(t)
	// With the kind and the model named, so no earlier refusal ends the run
	// first: the refusal is the flag's own.
	_, _, err, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--model", "gemini-3-flash-preview", "--weekly-limit", "9")
	if err == nil || code != 2 || machineConfig(t) != before || !strings.Contains(err.Error(), "--weekly-limit sets what a provider may spend") {
		t.Fatalf("off a terminal: %v (code %d)", err, code)
	}
}

func TestWeeklyLimitFlagOnANewBlockIsWrittenWithIt(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t)
	if _, stderr, err := connectGemini(t, "--weekly-limit", "7.5"); err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if s.asked != 0 || !strings.Contains(machineConfig(t), `"weekly_limit_usd": 7.5`) {
		t.Fatalf("asked %d time(s); config:\n%s", s.asked, machineConfig(t))
	}
}

// atNoTerminal makes every stream read as not a terminal.
func atNoTerminal(t *testing.T) {
	t.Helper()
	old := connectIsTerminal
	t.Cleanup(func() { connectIsTerminal = old })
	connectIsTerminal = func(any) bool { return false }
}
