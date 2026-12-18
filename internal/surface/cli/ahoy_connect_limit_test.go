package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
}

func fakeLimit(t *testing.T, answers ...limitAnswer) *fakeLimitSeam {
	t.Helper()
	s := &fakeLimitSeam{}
	old := connectAskLimit
	t.Cleanup(func() { connectAskLimit = old })
	connectAskLimit = func(_ *cobra.Command, _ []string, _ string, current *float64) (limitAnswer, error) {
		s.current = append(s.current, current)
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
	s := fakeLimit(t)
	m := newModelVertex(t, vertexConnectKey)
	// An OpenAI-compatible server on this machine, which takes no key, spends nothing.
	_ = m
	writeLimitMachineConfig(t, `{"oracle":{"api":{"local":{"base_url":"http://localhost:11434/v1","models":["m-1"]}}}}`)
	if _, _, err, code := runConnect(t, "", "local", "--weekly-limit", "2"); err == nil || code != 2 {
		t.Fatalf("a keyless block took a limit: %v", err)
	}
	if s.asked != 0 {
		t.Fatalf("asked %d time(s)", s.asked)
	}
}

func writeLimitMachineConfig(t *testing.T, body string) {
	t.Helper()
	p := filepath.Join(os.Getenv("HOME"), ".abcd.noindex", "config.json")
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
	if _, _, err, code := runConnect(t, "", "work-gemini", "--weekly-limit", "9"); err == nil || code != 2 || machineConfig(t) != before {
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
