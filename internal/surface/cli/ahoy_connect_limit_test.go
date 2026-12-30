package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/spf13/cobra"
)

// The spending limits (iss-2612181504252516, part one; itd-2612232132490271):
// connect asks the week's, keeps every figure only in the spending block of the
// person's machine config, and a re-run for a block already connected sets or
// changes it. Every figure here is made up.

// fakeLimitSeam answers the limit step with answers in turn, recording what
// each question offered as the current limit.
type fakeLimitSeam struct {
	asked   int
	current []*float64
	of      []string
}

func fakeLimit(t *testing.T, answers ...limitAnswer) *fakeLimitSeam {
	t.Helper()
	s := &fakeLimitSeam{}
	old := connectAskLimit
	t.Cleanup(func() { connectAskLimit = old })
	connectAskLimit = func(_ *cobra.Command, _ []string, q limitQuestion) (limitAnswer, error) {
		s.current = append(s.current, q.Current)
		s.of = append(s.of, q.Provider)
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

func TestConnectAsksTheWeeklyLimitAndKeepsItInTheSpendingBlock(t *testing.T) {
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
	block, limits := limitPlaces(t, "work-gemini")
	if limits["weekly_limit_usd"] != 2.5 || len(limits) != 1 {
		t.Fatalf("spending.work-gemini holds %v, want a weekly 2.5 alone:\n%s", limits, machineConfig(t))
	}
	if _, stands := block["weekly_limit_usd"]; stands {
		t.Fatalf("the provider block holds the limit, which an older abcd refuses:\n%s", machineConfig(t))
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

func TestConnectWithNoAnswerSetsNoLimitAndWritesNothingForIt(t *testing.T) {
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
		t.Errorf("a limit was written:\n%s", machineConfig(t))
	}
	if !strings.Contains(stdout, noLimitForReview) || strings.Contains(stdout, "default") {
		t.Errorf("the end screen does not say that no limit is set, or speaks of a default:\n%s", stdout)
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

// noLimit is what every screen says of an account with no weekly limit: what is
// set, and what a call is held to today.
const noLimit = "no weekly limit is set; calls are not held to a limit yet"

// What is said of a Vertex account with a key, which a build's connected review
// is sent to and so held on: beside each figure, where no week's figure is set,
// and in the JSON.
const (
	reviewHeldSaid   = "(holds a build's connected review, and no other call yet)"
	noLimitForReview = "no weekly limit is set, so a build's connected review is not sent; no other call is held to a limit yet"
	reviewHeldJSON   = "the day, week and month figures hold a build's connected review, and no other call yet; the figure for one run is read, and no call is held by it yet"
)

// TestAConnectedReviewIsSaidToBeHeldToItsFigures: a Vertex account's screens
// and JSON say that a build's connected review is held to its figures, since it
// is, and not that nothing enforces them.
func TestAConnectedReviewIsSaidToBeHeldToItsFigures(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeLimit(t)
	writeLimitMachineConfig(t, gemWith("", `{"weekly_limit_usd":5}`))
	stdout, stderr, err, _ := runConnect(t, "", "gem", "--daily-limit", "2")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	for _, want := range []string{"weekly limit $5.00 " + reviewHeldSaid, "daily limit $2.00 " + reviewHeldSaid} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the screen does not say %q:\n%s", want, stdout)
		}
	}
	jout, stderr, err, _ := runConnect(t, "", "gem", "--weekly-limit", "default", "--json")
	if err != nil || !strings.Contains(jout, reviewHeldJSON) {
		t.Fatalf("the JSON does not say what the figures hold: %v\n%s%s", err, jout, stderr)
	}
	stdout, stderr, err, _ = runConnect(t, "", "gem", "--daily-limit", "3")
	if err != nil || !strings.Contains(stdout, noLimitForReview) {
		t.Fatalf("the screen does not say the review is not sent with no weekly figure: %v\n%s%s", err, stdout, stderr)
	}
	// An account of the other kind is sent no connected review, so nothing
	// holds its figures.
	writeLimitMachineConfig(t, perToken(`{"weekly_limit_usd":5}`))
	stdout, stderr, err, _ = runConnect(t, "", "gem", "--daily-limit", "2")
	if err != nil || !strings.Contains(stdout, "weekly limit $5.00 (kept for now, not yet enforced)") || strings.Contains(stdout, "connected review") {
		t.Fatalf("the other kind: %v\n%s%s", err, stdout, stderr)
	}
}

// An account of the OpenAI-compatible kind with no limit has none, writes nothing,
// and says so, and its JSON has no member for a default.
func TestAPerTokenAccountWithNoLimitSaysSo(t *testing.T) {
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
	if s.asked != 1 {
		t.Fatalf("asked %d time(s), want one question", s.asked)
	}
	if strings.Contains(machineConfig(t), "weekly_limit_usd") || strings.Contains(stdout, "the default") || strings.Contains(stdout, "$1.00") ||
		!strings.Contains(stdout, noLimit) || claims.MatchString(stdout) {
		t.Fatalf("a per-token account shows or keeps a default, or says a call is refused:\n%s\n%s", stdout, machineConfig(t))
	}
	jout, _, err, _ := runConnect(t, "", "openrouter", "--weekly-limit", "default", "--json")
	var cleared struct {
		Limit *float64 `json:"weekly_limit_usd"`
	}
	if err != nil || json.Unmarshal([]byte(jout), &cleared) != nil || cleared.Limit != nil || strings.Contains(jout, `"default"`) || claims.MatchString(jout) {
		t.Fatalf("--weekly-limit default on a per-token account: %v %+v\n%s", err, cleared, jout)
	}
	// The re-run sets one.
	if _, _, err, _ = runConnect(t, "", "openrouter"); err != nil || !strings.Contains(machineConfig(t), `"weekly_limit_usd": 3`) {
		t.Fatalf("re-run: %v\n%s", err, machineConfig(t))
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
	}
	if err != nil || json.Unmarshal([]byte(stdout), &out) != nil || out.Provider != "work-gemini" || out.WeeklyLimit != 6 || strings.Contains(stdout, `"default"`) {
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

// limitPlaces is name's provider block and its entry of spending, as the machine
// config holds them.
func limitPlaces(t *testing.T, name string) (block, limits map[string]any) {
	t.Helper()
	var cfg struct {
		Oracle struct {
			API map[string]map[string]any `json:"api"`
		} `json:"oracle"`
		Spending map[string]map[string]any `json:"spending"`
	}
	if err := json.Unmarshal([]byte(machineConfig(t)), &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg.Oracle.API[name], cfg.Spending[name]
}

// machineRoots is the fake home the machine config is read from.
func machineRoots() layered.Roots { return layered.Roots{Home: os.Getenv("HOME")} }

// gemWith is a keyed Vertex block gem, with old as the weekly figure in the
// block and entry as its entry of spending, "" for none of either.
func gemWith(old, entry string) string {
	if old != "" {
		old = `,"weekly_limit_usd":` + old
	}
	if entry != "" {
		entry = `,"spending":{"gem":` + entry + `}`
	}
	return `{"oracle":{"api":{"gem":{"api":"vertex","base_url":"http://127.0.0.1:1/v1/projects/example-project/locations/global",` +
		`"key":"gem","models":["gemini-3-flash-preview"]` + old + `}}}` + entry + `}`
}

// holds is the most the ledger lets one call on gem set aside.
func holds(t *testing.T, usd float64) error {
	t.Helper()
	_, err := (&spendlimit.Ledger{Roots: machineRoots()}).Reserve("gem", usd)
	return err
}

// With a figure in each place, the one the question offers, the one the screen
// confirms and the one the ledger holds a call to are the lower of the two; and
// keeping it is no write, so both stand.
func TestTheLowerFigureIsOfferedShownAndHeldToAndAKeepWritesNothing(t *testing.T) {
	for _, tc := range []struct{ old, entry string }{{"5", `{"weekly_limit_usd":20}`}, {"20", `{"weekly_limit_usd":5}`}} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		writeLimitMachineConfig(t, gemWith(tc.old, tc.entry))
		before := machineConfig(t)
		s := fakeLimit(t, limitAnswer{Keep: true})
		stdout, stderr, err, _ := runConnect(t, "", "gem")
		if err != nil {
			t.Fatalf("%s in the block: %v\n%s", tc.old, err, stderr)
		}
		if s.asked != 1 || s.current[0] == nil || *s.current[0] != 5 {
			t.Errorf("%s in the block: the question offers %v, want 5", tc.old, s.current)
		}
		if !strings.Contains(stdout, "weekly limit $5.00") {
			t.Errorf("%s in the block: the screen does not confirm 5:\n%s", tc.old, stdout)
		}
		if machineConfig(t) != before {
			t.Errorf("%s in the block: a keep wrote the file:\n%s", tc.old, machineConfig(t))
		}
		if err := holds(t, 5.01); err == nil || !strings.Contains(err.Error(), "$5.00") {
			t.Errorf("%s in the block: a call past 5 was let through: %v", tc.old, err)
		}
		if err := holds(t, 5); err != nil {
			t.Errorf("%s in the block: a call of 5 was refused: %v", tc.old, err)
		}
	}
}

// Every way the command writes the week leaves none in the provider block: a
// raise, a removal and the figure in force given again, by the flag; and an
// answer to the question.
func TestEveryLimitTheCommandWritesTakesTheOldOneOut(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		ans  []limitAnswer
		want any
	}{
		{"a raise", []string{"--weekly-limit", "30"}, nil, 30.0},
		{"a removal", []string{"--weekly-limit", "default"}, nil, nil},
		{"5 given again", []string{"--weekly-limit", "5"}, nil, 5.0},
		{"5 typed again", nil, []limitAnswer{{USD: usd(5)}}, 5.0},
		{"the default picked", nil, []limitAnswer{{}}, nil},
	} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		fakeLimit(t, tc.ans...)
		writeLimitMachineConfig(t, gemWith("5", `{"weekly_limit_usd":20}`))
		if _, stderr, err, _ := runConnect(t, "", append([]string{"gem"}, tc.args...)...); err != nil {
			t.Fatalf("%s: %v\n%s", tc.name, err, stderr)
		}
		block, limits := limitPlaces(t, "gem")
		if _, stands := block["weekly_limit_usd"]; stands || limits["weekly_limit_usd"] != tc.want {
			t.Errorf("%s: the block holds %v and spending %v, want %v in spending alone", tc.name, block["weekly_limit_usd"], limits, tc.want)
		}
	}
}

// A figure that cannot be used, in either place and with 5 in the other, refuses
// the call and names its place; the screen names it too and offers no figure to
// keep.
func TestAFigureThatCannotBeUsedRefusesTheCallAndIsNamed(t *testing.T) {
	for _, tc := range []struct{ name, config, setting string }{
		{"in the block", gemWith(`"5"`, `{"weekly_limit_usd":5}`), "oracle.api.gem.weekly_limit_usd"},
		{"in spending", gemWith("5", `{"weekly_limit_usd":-5}`), "spending.gem.weekly_limit_usd"},
	} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		writeLimitMachineConfig(t, tc.config)
		if err := holds(t, 0.01); err == nil || !strings.Contains(err.Error(), tc.setting) {
			t.Errorf("%s: %v, want a refusal naming %s", tc.name, err, tc.setting)
		}
		s := fakeLimit(t, limitAnswer{USD: usd(5)})
		stdout, stderr, err, _ := runConnect(t, "", "gem", "--run-limit", "1", "--json")
		var out struct {
			Weekly   *float64 `json:"weekly_limit_usd"`
			Unusable map[string]struct {
				Setting string `json:"setting"`
			} `json:"unusable_limits"`
		}
		if err != nil || json.Unmarshal([]byte(stdout), &out) != nil || out.Weekly != nil || claims.MatchString(stdout) || out.Unusable["weekly_limit_usd"].Setting != tc.setting {
			t.Errorf("%s: %v, want the JSON to name %s and no figure\n%s", tc.name, err, tc.setting, stdout)
		}
		if stdout, stderr, err, _ = runConnect(t, "", "gem"); err != nil || s.asked != 1 || s.current[0] != nil || !strings.Contains(stderr, tc.setting) {
			t.Errorf("%s: %v, asked %d time(s) offering %v, want the figure named and none offered\n%s", tc.name, err, s.asked, s.current, stderr)
		}
		if !strings.Contains(stdout, "weekly limit $5.00") || holds(t, 5) != nil {
			t.Errorf("%s: a new answer did not put it right:\n%s", tc.name, stdout)
		}
	}
}

// The day's, the month's and a run's figures are set, shown and cleared by their
// own flags, more than one at a time, leaving the week's as it is.
func TestTheDayMonthAndRunLimitsAreSetByTheirFlags(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	s := fakeLimit(t)
	writeLimitMachineConfig(t, gemWith("", `{"weekly_limit_usd":5}`))
	stdout, stderr, err, _ := runConnect(t, "", "gem", "--daily-limit", "0.5", "--monthly-limit", "$8", "--run-limit", "1")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	for _, want := range []string{"weekly limit $5.00 " + reviewHeldSaid, "daily limit $0.50 " + reviewHeldSaid,
		"monthly limit $8.00 " + reviewHeldSaid, "limit for one run $1.00 (read, and no call is held by it yet)"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the screen does not say %q:\n%s", want, stdout)
		}
	}
	_, limits := limitPlaces(t, "gem")
	if want := map[string]any{"daily_limit_usd": 0.5, "weekly_limit_usd": 5.0, "monthly_limit_usd": 8.0, "run_limit_usd": 1.0}; !reflect.DeepEqual(limits, want) {
		t.Fatalf("spending.gem = %v, want %v", limits, want)
	}
	if err := holds(t, 0.51); err == nil || !strings.Contains(err.Error(), "daily limit") {
		t.Errorf("the ledger does not hold a call to the day's figure: %v", err)
	}
	if stdout, _, err, _ = runConnect(t, "", "gem", "--daily-limit", "default", "--run-limit", "default", "--json"); err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if json.Unmarshal([]byte(stdout), &out) != nil || out["monthly_limit_usd"] != 8.0 || out["weekly_limit_usd"] != 5.0 || out["daily_limit_usd"] != nil || out["run_limit_usd"] != nil {
		t.Fatalf("--json after clearing two: %s", stdout)
	}
	if _, limits = limitPlaces(t, "gem"); len(limits) != 2 || s.asked != 0 {
		t.Fatalf("spending.gem = %v after clearing two, and the question was put %d time(s)", limits, s.asked)
	}
	for _, f := range limitFlags {
		before := machineConfig(t)
		for _, bad := range []string{"0", "-1", "abc", "1e9", "NaN", ""} {
			if _, _, err, code := runConnect(t, "", "gem", "--"+f.name, bad); err == nil || code != 2 || !strings.Contains(err.Error(), "--"+f.name) {
				t.Errorf("--%s %q was not refused by name: %v", f.name, bad, err)
			}
		}
		if machineConfig(t) != before {
			t.Errorf("a refused --%s was written", f.name)
		}
	}
}

// A setup given figures writes them with the block; without the week's among
// them, it still asks the week's.
func TestASetupWritesTheLimitsItIsGivenAndStillAsksTheWeek(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t, limitAnswer{USD: usd(4)})
	stdout, stderr, err := connectGemini(t, "--daily-limit", "2", "--run-limit", "3")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	block, limits := limitPlaces(t, "work-gemini")
	if want := map[string]any{"daily_limit_usd": 2.0, "weekly_limit_usd": 4.0, "run_limit_usd": 3.0}; s.asked != 1 || !reflect.DeepEqual(limits, want) {
		t.Fatalf("asked %d time(s); spending.work-gemini = %v, want %v", s.asked, limits, want)
	}
	for member := range block {
		if strings.Contains(member, "limit") {
			t.Errorf("the provider block holds %s", member)
		}
	}
	for _, want := range []string{"weekly limit $4.00", "daily limit $2.00", "limit for one run $3.00"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the end screen does not say %q:\n%s", want, stdout)
		}
	}
}

// Limits kept under a name no provider has any more are given to one that has
// none, or taken out; neither starts a setup, asks, reads a key or calls.
func TestStrayLimitsAreMovedAndCleared(t *testing.T) {
	stray := strings.Replace(gemWith("", `{"weekly_limit_usd":5,"daily_limit_usd":1}`), `"spending":{"gem"`, `"spending":{"old-gem"`, 1)
	setup := func(t *testing.T) (*fakeLimitSeam, *terminalFake) {
		t.Helper()
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, vertexConnectKey, nil)
		writeLimitMachineConfig(t, stray)
		return fakeLimit(t), f
	}
	s, f := setup(t)
	stdout, stderr, err, _ := runConnect(t, "", "old-gem", "--limits-to", "gem")
	if err != nil {
		t.Fatalf("--limits-to: %v\n%s", err, stderr)
	}
	if _, limits := limitPlaces(t, "gem"); limits["weekly_limit_usd"] != 5.0 || limits["daily_limit_usd"] != 1.0 {
		t.Fatalf("spending.gem = %v:\n%s", limits, machineConfig(t))
	}
	if _, limits := limitPlaces(t, "old-gem"); limits != nil {
		t.Errorf("the old name still holds %v", limits)
	}
	for _, want := range []string{"old-gem", "gem's now", "weekly limit $5.00", "daily limit $1.00"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the screen does not say %q:\n%s", want, stdout)
		}
	}
	// Onto a provider that has some now: refused, naming both.
	before := machineConfig(t)
	writeLimitMachineConfig(t, strings.Replace(before, `"spending": {`, `"spending": {"older-gem":{"weekly_limit_usd":9},`, 1))
	before = machineConfig(t)
	if _, _, err, code := runConnect(t, "", "older-gem", "--limits-to", "gem"); err == nil || code != 2 || !strings.Contains(err.Error(), "older-gem") ||
		!strings.Contains(err.Error(), "gem has limits of its own") || machineConfig(t) != before {
		t.Errorf("a move onto a provider with limits: %v (code %d)\n%s", err, code, machineConfig(t))
	}
	jout, _, err, _ := runConnect(t, "", "older-gem", "--clear-limits", "--json")
	var out struct {
		Entry string   `json:"entry"`
		Moved string   `json:"moved_to"`
		Wrote []string `json:"wrote"`
	}
	if err != nil || json.Unmarshal([]byte(jout), &out) != nil || out.Entry != "older-gem" || out.Moved != "" || len(out.Wrote) != 1 {
		t.Errorf("--clear-limits --json: %v\n%s", err, jout)
	}
	if _, limits := limitPlaces(t, "older-gem"); limits != nil {
		t.Errorf("--clear-limits left %v", limits)
	}
	if s.asked != 0 || f.reads != 0 {
		t.Errorf("asked %d limit(s) and read %d key(s); want neither", s.asked, f.reads)
	}

	// Refused with another flag, with no name, with both at once and off a
	// terminal, writing nothing.
	setup(t)
	before = machineConfig(t)
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"old-gem", "--limits-to", "gem", "--weekly-limit", "3"}, "--weekly-limit"},
		{[]string{"old-gem", "--limits-to", "gem", "--clear-limits"}, "--limits-to"},
		{[]string{"old-gem", "--clear-limits", "--model", "m"}, "--model"},
		{[]string{"old-gem", "--limits-to", ""}, "--limits-to needs"},
		{[]string{"--clear-limits"}, "needs the name"},
	} {
		if _, _, err, code := runConnect(t, "", tc.args...); err == nil || code != 2 || !strings.Contains(err.Error(), tc.says) || machineConfig(t) != before {
			t.Errorf("%v: %v (code %d), want a refusal saying %q and nothing written", tc.args, err, code, tc.says)
		}
	}
}

// Every flag that sets, moves or takes out a limit is refused off a terminal, by
// its own name and with the code whose explanation names it, and writes nothing.
func TestEveryLimitFlagIsRefusedOffATerminal(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	atNoTerminal(t)
	writeLimitMachineConfig(t, strings.Replace(gemWith("", `{"weekly_limit_usd":5}`), `"spending":{"gem"`, `"spending":{"old-gem"`, 1))
	before := machineConfig(t)
	entry, ok := refusal.Lookup(refusal.AhoyUseOutsideATerminal)
	if !ok {
		t.Fatal("the refusal has no entry")
	}
	rows := [][]string{{"old-gem", "--limits-to", "gem"}, {"old-gem", "--clear-limits"}}
	for _, f := range limitFlags {
		rows = append(rows, []string{"gem", "--" + f.name, "2"})
	}
	for _, args := range rows {
		_, _, err, code := runConnect(t, "", args...)
		if err == nil || code != 2 || !strings.Contains(err.Error(), args[1]) || !strings.Contains(err.Error(), "run the command in your own terminal") {
			t.Errorf("%v off a terminal: %v (code %d)", args, err, code)
		}
		if !strings.Contains(entry.Explanation, args[1]) {
			t.Errorf("the refusal's explanation does not name %s:\n%s", args[1], entry.Explanation)
		}
	}
	if machineConfig(t) != before {
		t.Errorf("something was written:\n%s", machineConfig(t))
	}
}

// pricedGem is gem with one model of each kind in the rate table and one it has
// no price for, with entry as its limits and key as the credential it names.
func pricedGem(entry, key string) string {
	return strings.NewReplacer(`"key":"gem"`, `"key":"`+key+`"`, `"models":["gemini-3-flash-preview"]`,
		`"models":["gemini-3.8-flash","gemini-3.1-pro-preview","gemini-3-flash-preview"]`).Replace(gemWith("", entry))
}

// datedRates puts a made-up table behind the screens, so that no two dates in it
// are one day. gemini-3.8-flash was read on 3 December and the preview on
// 7 December, each the older of the two pages its entry rests on, and the newest
// page of all, which dates the table, belongs to a model pricedGem has not.
func datedRates(t *testing.T) {
	t.Helper()
	entry := func(model, kind, pricing, own string) string {
		return `{"model":"` + model + `","kind":"` + kind + `","prices":{"input":"1","cached_input":"1","output":"1"},` +
			`"input_window":1000000,"largest_output":60000,"by_location":{"several":false},"thinking":false,` +
			`"read":{"pricing":"` + pricing + `","` + model + `":"` + own + `"}}`
	}
	table, err := spendlimit.ParseRates([]byte(`{"schema_version":1,"pages":{"pricing":"https://cloud.google.com/p",` +
		`"gemini-3.8-flash":"https://docs.cloud.google.com/8","gemini-3.1-pro-preview":"https://docs.cloud.google.com/1",` +
		`"gemini-3.5-flash":"https://docs.cloud.google.com/5"},"entries":[` +
		entry("gemini-3.8-flash", "fixed", "2026-12-10", "2026-12-03") + "," +
		entry("gemini-3.1-pro-preview", "preview", "2026-12-07", "2026-12-10") + "," +
		entry("gemini-3.5-flash", "fixed", "2026-12-10", "2026-12-20") + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	old := screenRates
	t.Cleanup(func() { screenRates = old })
	screenRates = func() (*spendlimit.RateTable, error) { return table, nil }
}

// Wherever a Vertex account's figures are drawn or written out, each priced model
// carries the day its own price was read, and the table's date is nowhere.
func TestEveryScreenNamesEachModelsOwnReadDate(t *testing.T) {
	const fixed, preview, tables = "2026-12-03", "2026-12-07", "2026-12-20"
	lines := []string{"gemini-3.8-flash's price was read on " + fixed, "gemini-3.1-pro-preview's price was read on " + preview}
	says := func(t *testing.T, what, screen string, wants []string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(screen, want) {
				t.Errorf("%s does not say %q:\n%s", what, want, screen)
			}
		}
		if strings.Contains(screen, tables) {
			t.Errorf("%s names the table's date:\n%s", what, screen)
		}
	}
	dated := func(t *testing.T, what string, v *pricesView) {
		t.Helper()
		if v == nil || len(v.Models) != 3 || v.Models[0].Read != fixed || v.Models[1].Read != preview || v.Models[2].Read != "" {
			t.Errorf("%s: prices = %+v, want %s and %s on the priced models alone", what, v, fixed, preview)
		}
	}
	start := func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		fakeConnectSeams(t, nil)
		datedRates(t)
		writeLimitMachineConfig(t, pricedGem(`{"weekly_limit_usd":5}`, "gem"))
	}

	start(t)
	text, stderr, err, _ := runConnect(t, "", "gem", "--daily-limit", "2")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	says(t, "a figure set", text, lines)

	jout, stderr, err, _ := runConnect(t, "", "gem", "--daily-limit", "3", "--json")
	var out struct {
		Prices map[string]json.RawMessage `json:"prices"`
	}
	var view struct {
		Prices *pricesView `json:"prices"`
	}
	if err != nil || json.Unmarshal([]byte(jout), &out) != nil || json.Unmarshal([]byte(jout), &view) != nil {
		t.Fatalf("%v\n%s\n%s", err, jout, stderr)
	}
	says(t, "the JSON", jout, nil)
	dated(t, "the JSON", view.Prices)
	if _, ok := out.Prices["read"]; ok {
		t.Errorf("the JSON dates the prices as a whole:\n%s", jout)
	}

	var above string
	connectAskLimit = func(_ *cobra.Command, l []string, _ limitQuestion) (limitAnswer, error) {
		above = strings.Join(l, "\n")
		return limitAnswer{Keep: true}, nil
	}
	text, stderr, err, _ = runConnect(t, "", "gem")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	says(t, "the re-run's question", above, lines)
	says(t, "the re-run's end", text, lines)

	board, err := runCLIErr(t, "ahoy", "--providers", "--json")
	var b struct {
		Providers []struct {
			Prices *pricesView `json:"prices"`
		} `json:"providers"`
	}
	if err != nil || json.Unmarshal(board, &b) != nil || len(b.Providers) != 1 {
		t.Fatalf("%v\n%s", err, board)
	}
	says(t, "the board", string(board), nil)
	dated(t, "the board", b.Providers[0].Prices)

	start(t)
	v := newModelVertex(t, vertexConnectKey)
	connectAskLimit = func(_ *cobra.Command, l []string, _ limitQuestion) (limitAnswer, error) {
		above = strings.Join(l, "\n")
		return limitAnswer{USD: usd(4)}, nil
	}
	text, stderr, err, _ = runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3.8-flash", "--home", "abcd")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	says(t, "a setup's question", above, lines[:1])
	says(t, "a setup's end", text, lines[:1])
}

// Limits found under a new Vertex account's name are drawn with what every other
// screen of a limit says of the account: each model named, the day its price was
// read and the day it stops, and the variable the setup takes the key from. A
// setup that keeps the key itself names no variable.
func TestTheKeptLimitsConfirmScreenNamesTheModelsAndTheKeysVariable(t *testing.T) {
	const variable, value = "ABCD_TEST_PROVIDER_KEY", "invented-value-0123456789"
	for _, tc := range []struct {
		home  []string
		named bool
	}{{[]string{"--home", "external", "--env", variable}, true}, {[]string{"--home", "abcd"}, false}} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		fakeConnectSeams(t, nil)
		datedRates(t)
		t.Setenv(variable, value)
		const stood = `{"spending":{"work-gemini":{"weekly_limit_usd":20}}}`
		writeLimitMachineConfig(t, stood)
		c := fakeConfirm(t, false)
		v := newModelVertex(t, vertexConnectKey)
		args := append([]string{"work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3.8-flash"}, tc.home...)
		stdout, stderr, err, code := runConnect(t, "", args...)
		if err == nil || code != 2 || len(c.asked) != 1 || v.calls.Load() != 0 || machineConfig(t) != stood {
			t.Fatalf("%v: %v (code %d), asked %q\n%s", tc.home, err, code, c.asked, stderr)
		}
		for _, want := range []string{"weekly limit $20.00 " + reviewHeldSaid,
			"gemini-3.8-flash is a fixed version, priced through 2027-03-03", "gemini-3.8-flash's price was read on 2026-12-03"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("%v: the screen does not say %q:\n%s", tc.home, want, stderr)
			}
		}
		if got := strings.Contains(stderr, "the key is kept in the environment variable "+variable); got != tc.named {
			t.Errorf("%v: the variable named = %v, want %v:\n%s", tc.home, got, tc.named, stderr)
		}
		if strings.Contains(stdout+stderr, value) {
			t.Error("a screen shows the key")
		}
	}
}

// claims are the words of a call that a limit holds, and of an account that is
// refused or will be, which no screen says while nothing holds or refuses one.
var claims = regexp.MustCompile(`(?i)set aside|sets aside|charged|counted|reserved|spent|week_starts|refus|will be|nothing is (sent|started)|until (one|a limit|you set)`)

// Wherever a limit is set, shown or cleared, the text and the JSON say what a
// limit does today, when each model of the account had its price read, until when
// it is priced and whether it is a preview, and no more than that.
func TestEveryScreenOfALimitSaysWhatIsTrueToday(t *testing.T) {
	table, err := spendlimit.ShippedRates()
	if err != nil {
		t.Fatal(err)
	}
	dates := func(model string) (read, last string) {
		r, none := table.Entry(model)
		if none != "" {
			t.Fatal(none)
		}
		return r.Read.Format(time.DateOnly), r.LastDay().Format(time.DateOnly)
	}
	fixedRead, fixed := dates("gemini-3.8-flash")
	previewRead, preview := dates("gemini-3.1-pro-preview")
	const kept, notHeld = reviewHeldSaid, "(read, and no call is held by it yet)"
	for _, tc := range []struct {
		name, config string
		args         []string
		answer       limitAnswer
		says         []string
	}{
		{"the week set", pricedGem("", "gem"), []string{"gem", "--weekly-limit", "3"}, limitAnswer{}, []string{"weekly limit $3.00 " + kept, "limit for one run: none set " + notHeld}},
		{"the week cleared", pricedGem("", "gem"), []string{"gem", "--weekly-limit", "default"}, limitAnswer{}, []string{noLimitForReview}},
		{"the day set", pricedGem("", "gem"), []string{"gem", "--daily-limit", "2"}, limitAnswer{}, []string{"daily limit $2.00 " + kept, noLimitForReview}},
		{"the month set", pricedGem("", "gem"), []string{"gem", "--monthly-limit", "8"}, limitAnswer{}, []string{"monthly limit $8.00 " + kept}},
		{"the run's set", pricedGem("", "gem"), []string{"gem", "--run-limit", "1"}, limitAnswer{}, []string{"limit for one run $1.00 " + notHeld}},
		{"the re-run", pricedGem(`{"weekly_limit_usd":5}`, "gem"), []string{"gem"}, limitAnswer{Keep: true}, []string{"weekly limit $5.00 " + kept}},
		{"a move", strings.Replace(pricedGem(`{"weekly_limit_usd":5}`, "gem"), `"spending":{"gem"`, `"spending":{"old-gem"`, 1), []string{"old-gem", "--limits-to", "gem"}, limitAnswer{}, []string{"weekly limit $5.00 " + kept}},
	} {
		for _, asJSON := range []bool{false, true} {
			if asJSON && len(tc.args) == 1 {
				continue // the re-run asks, so it has no JSON
			}
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			atTerminal(t, vertexConnectKey, nil)
			fakeLimit(t, tc.answer)
			writeLimitMachineConfig(t, tc.config)
			args := tc.args
			if asJSON {
				args = append(append([]string{}, args...), "--json")
			}
			stdout, stderr, err, _ := runConnect(t, "", args...)
			if err != nil {
				t.Fatalf("%s: %v\n%s", tc.name, err, stderr)
			}
			if said := claims.FindString(stdout + stderr); said != "" {
				t.Errorf("%s: a screen says %q, and nothing holds a call yet:\n%s%s", tc.name, said, stdout, stderr)
			}
			if !asJSON {
				for _, want := range append(tc.says, notHeld,
					"gemini-3.8-flash's price was read on "+fixedRead,
					"gemini-3.1-pro-preview's price was read on "+previewRead,
					"gemini-3.8-flash is a fixed version, priced through "+fixed,
					"gemini-3.1-pro-preview is a preview, priced through "+preview, "gemini-3-flash-preview has no price in abcd's table") {
					if !strings.Contains(stdout, want) {
						t.Errorf("%s: the screen does not say %q:\n%s", tc.name, want, stdout)
					}
				}
				for _, line := range strings.Split(stdout, "\n") {
					if strings.Contains(line, "price") && len([]rune(line)) > 80 {
						t.Errorf("%s: a line of %d characters: %q", tc.name, len([]rune(line)), line)
					}
				}
				continue
			}
			var out struct {
				Provider string   `json:"provider"`
				Weekly   *float64 `json:"weekly_limit_usd"`
				Note     string   `json:"limits_note"`
				Variable *string  `json:"key_variable"`
				Prices   pricesView
			}
			if err := json.Unmarshal([]byte(stdout), &out); err != nil {
				t.Fatalf("%s: %v\n%s", tc.name, err, stdout)
			}
			// A week is given only where the person set one.
			week := slices.ContainsFunc(tc.says, func(s string) bool { return strings.HasPrefix(s, "weekly limit $") })
			if out.Provider != "gem" || (out.Weekly != nil) != week || out.Variable != nil ||
				!strings.Contains(out.Note, reviewHeldJSON) {
				t.Errorf("%s: --json does not say what a limit does today:\n%s", tc.name, stdout)
			}
			m := out.Prices.Models
			if len(m) != 3 || m[0] != (modelPrice{Model: "gemini-3.8-flash", Read: fixedRead, LastDay: fixed}) ||
				m[1] != (modelPrice{Model: "gemini-3.1-pro-preview", Preview: true, Read: previewRead, LastDay: preview}) || m[2].LastDay != "" || !strings.Contains(m[2].NoPrice, "standard output price") {
				t.Errorf("%s: --json's prices = %+v", tc.name, out.Prices)
			}
		}
	}
}

// perToken is gem as an account of the OpenAI-compatible kind,
// with entry as its limits.
func perToken(entry string) string {
	return strings.Replace(gemWith("", entry), `"api":"vertex",`, ``, 1)
}

// An account with no weekly limit is told that none is set and that
// its calls are not held to one yet, on every screen, in the question's own rows, in
// the JSON and in the flags' help; nowhere that it is refused, or will be.
func TestNoScreenSaysAnAccountWithNoLimitIsRefused(t *testing.T) {
	start := func(entry string) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, connectKey, nil)
		writeLimitMachineConfig(t, perToken(entry))
	}
	for _, args := range [][]string{{"--weekly-limit", "default"}, {"--daily-limit", "2"}, {"--run-limit", "1"}} {
		start("")
		text, stderr, err, _ := runConnect(t, "", append([]string{"gem"}, args...)...)
		if err != nil || !strings.Contains(text, noLimit) || claims.MatchString(text+stderr) {
			t.Errorf("%v: %v, want the screen to say %q and claim nothing\n%s%s", args, err, noLimit, text, stderr)
		}
		jout, stderr, err, _ := runConnect(t, "", append([]string{"gem", "--json"}, args...)...)
		if err != nil || !strings.Contains(jout, limitsNote) || claims.MatchString(jout+stderr) {
			t.Errorf("%v --json: %v\n%s%s", args, err, jout, stderr)
		}
	}

	start("")
	connectAskLimit = terminalAskLimit
	s := scriptSteps(t, limitNone)
	text, stderr, err, _ := runConnect(t, "", "gem")
	if err != nil || len(s.qs) != 1 || !strings.Contains(text, noLimit) {
		t.Fatalf("the re-run: %v, %d question(s)\n%s%s", err, len(s.qs), text, stderr)
	}
	q := s.qs[0]
	put := s.above[0] + "\n" + q.Ask + "\n" + q.Now + "\n" + q.Typed
	for _, o := range q.Options {
		put += "\n" + o.Label + ": " + o.Meaning
	}
	if said := claims.FindString(put + text + stderr); said != "" || !strings.Contains(put, "No weekly limit") || !strings.Contains(put, "calls are not held to a limit yet") {
		t.Errorf("the question says %q, or does not say that no limit is set and none holds a call:\n%s", said, put)
	}

	cmd, _, err := NewRootCommand().Find([]string{"ahoy", "connect"})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range limitFlags {
		// That the flag itself is refused off a terminal is true today.
		help := strings.ReplaceAll(cmd.Flags().Lookup(f.name).Usage, "so refused off a terminal", "")
		if said := claims.FindString(help); said != "" {
			t.Errorf("--%s's help says %q, and nothing is refused on a limit yet:\n%s", f.name, said, help)
		}
	}
}

// A member of an entry that abcd does not know, and an entry that is no object, are
// for the person to take out by hand: the refusal names it, offers no command that
// cannot clear it, asks nothing, writes nothing and marks nothing done.
func TestAnEntryNoCommandClearsIsRefusedNamingWhatToTakeOut(t *testing.T) {
	for _, tc := range []struct{ entry, names string }{{`{"week":5}`, "spending.gem.week"}, {`5`, "spending.gem"}} {
		for _, args := range [][]string{{"gem"}, {"gem", "--weekly-limit", "3"}, {"gem", "--weekly-limit", "default"}, {"gem", "--daily-limit", "2", "--json"}} {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			atTerminal(t, vertexConnectKey, nil)
			s := fakeLimit(t, limitAnswer{USD: usd(3)})
			writeLimitMachineConfig(t, gemWith("", tc.entry))
			before := machineConfig(t)
			stdout, stderr, err, code := runConnect(t, "", args...)
			if err == nil || code != 2 {
				t.Errorf("%s, %v: %v (code %d), want a refusal\n%s", tc.entry, args, err, code, stdout)
				continue
			}
			if want := "take " + tc.names + " out of " + limitHome() + " by hand"; !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "nothing was written") {
				t.Errorf("%s, %v: the refusal does not say %q and that nothing was written: %v", tc.entry, args, want, err)
			}
			if strings.Contains(err.Error(), "-limit ") || strings.Contains(err.Error(), "--clear-limits") {
				t.Errorf("%s, %v: the refusal offers a command that cannot clear it: %v", tc.entry, args, err)
			}
			if s.asked != 0 || stdout != "" || strings.Contains(stderr, "✓") || machineConfig(t) != before {
				t.Errorf("%s, %v: asked %d time(s), wrote or marked something done:\n%s%s\n%s", tc.entry, args, s.asked, stdout, stderr, machineConfig(t))
			}
		}
	}
}

// done is the mark of a run that did what it was asked, in either character set.
var done = regexp.MustCompile(`(?m)^\s*[✓+] `)

// Where the week's figure cannot be used, the question opens on the row that leaves
// it, never on a figure or on none, so a bare ENTER writes nothing and is not
// marked as done; no limit and a typed figure are the person's to choose.
func TestAWeekThatCannotBeUsedIsLeftUnlessThePersonChoosesAnother(t *testing.T) {
	for _, tc := range []struct{ name, config, setting string }{
		{"in the block", gemWith(`"5"`, `{"weekly_limit_usd":5}`), "oracle.api.gem.weekly_limit_usd"},
		{"in spending", gemWith("5", `{"weekly_limit_usd":-5}`), "spending.gem.weekly_limit_usd"},
	} {
		for _, pick := range []string{"ENTER", limitNone, "4"} {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			atTerminal(t, vertexConnectKey, nil)
			connectAskLimit = terminalAskLimit
			writeLimitMachineConfig(t, tc.config)
			before := machineConfig(t)
			var q question.Question
			old := connectPut
			t.Cleanup(func() { connectPut = old })
			connectPut = func(_ ask.Terminal, a question.Ask) ([]ask.Answer, error) {
				q = a.Questions[0]
				v := pick
				if v == "ENTER" {
					v = q.Default
				}
				return []ask.Answer{{ID: q.ID, Value: v}}, nil
			}
			stdout, stderr, err, _ := runConnect(t, "", "gem")
			if err != nil {
				t.Fatalf("%s, %s: %v\n%s", tc.name, pick, err, stderr)
			}
			if len(q.Options) != 2 || q.Default != q.Options[0].Value || q.Default == limitNone || strings.Contains(q.Options[0].Label+q.Options[0].Meaning, "$") || q.Options[1].Value != limitNone || q.Options[1].Label != "No weekly limit" {
				t.Errorf("%s: the question opens on %q of %+v, want a row that leaves the file as it is, then no limit", tc.name, q.Default, q.Options)
			}
			switch pick {
			case "ENTER":
				if machineConfig(t) != before || done.MatchString(stdout) || !strings.Contains(stdout, tc.setting) {
					t.Errorf("%s: a bare ENTER wrote the file, or was marked as done:\n%s\n%s", tc.name, stdout, machineConfig(t))
				}
			case limitNone:
				if strings.Contains(machineConfig(t), "weekly_limit_usd") || !strings.Contains(stdout, noLimitForReview) || !done.MatchString(stdout) {
					t.Errorf("%s: no limit was chosen, and:\n%s\n%s", tc.name, stdout, machineConfig(t))
				}
			default:
				if _, limits := limitPlaces(t, "gem"); limits["weekly_limit_usd"] != 4.0 || !strings.Contains(stdout, "weekly limit $4.00") || !done.MatchString(stdout) {
					t.Errorf("%s: 4 was typed, and spending.gem = %v:\n%s", tc.name, limits, stdout)
				}
			}
		}
	}
}

// The default given for the week is no figure, so it refuses no setup that takes no
// key; a figure still does.
func TestTheDefaultGivenForTheWeekRefusesNoKeylessSetup(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, "", nil)
	fakeConnectSeams(t, nil)
	s := fakeLimit(t)
	base, _, _ := fakeProvider(t, 200, completionReply("qwen/qwen3-8b"))
	stdout, stderr, err, _ := runConnect(t, "", "desk", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none", "--weekly-limit", "default")
	if err != nil || s.asked != 0 || strings.Contains(stdout+machineConfig(t), "limit") {
		t.Fatalf("%v, asked %d time(s); want the server set up with no limit\n%s%s\n%s", err, s.asked, stdout, stderr, machineConfig(t))
	}
	if block, _ := limitPlaces(t, "desk"); block == nil {
		t.Errorf("the server was not set up:\n%s", machineConfig(t))
	}
}

// Limits that stand under a new provider's name are not taken over unseen. Off a
// terminal the setup is refused before the key is read or a call made, naming the
// entry and the two flags a person uses; at one the figures are drawn, and hold only
// once the person says yes.
func TestLimitsFoundUnderANewNameAreShownAndConfirmed(t *testing.T) {
	const stood = `{"spending":{"example":{"weekly_limit_usd":20}}}`
	start := func(t *testing.T, config string) (args []string, calls func() int32) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		writeLimitMachineConfig(t, config)
		base, n, _ := fakeProvider(t, 200, completionReply("vendor/m"))
		return []string{"example", "--base-url", base, "--model", "vendor/m", "--home", "abcd"}, n.Load
	}
	flags := []string{"spending.example", "abcd ahoy connect example --limits-to <provider>", "abcd ahoy connect example --clear-limits", "nothing was written"}
	untouched := func(t *testing.T, what string, err error, code int, calls int32, says []string) {
		t.Helper()
		if err == nil || code != 2 || calls != 0 || machineConfig(t) != stood {
			t.Fatalf("%s: %v (code %d), %d call(s); want a refusal before any, and nothing written\n%s", what, err, code, calls, machineConfig(t))
		}
		for _, want := range says {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the refusal does not say %q: %v", what, want, err)
			}
		}
	}

	args, calls := start(t, stood)
	_, _, err, code := runConnect(t, connectKey, args...)
	untouched(t, "off a terminal", err, code, calls(), flags)

	args, calls = start(t, stood)
	f := atTerminal(t, connectKey, nil)
	c := fakeConfirm(t, false)
	_, stderr, err, code := runConnect(t, "", args...)
	untouched(t, "a no", err, code, calls(), flags)
	if f.reads != 0 || len(c.asked) != 1 || !strings.Contains(stderr, "weekly limit $20.00 (kept for now, not yet enforced)") {
		t.Errorf("%d key(s) read, asked %q; want the figure drawn and confirmed before the key\n%s", f.reads, c.asked, stderr)
	}

	for _, asJSON := range []bool{false, true} {
		args, _ = start(t, stood)
		atTerminal(t, connectKey, nil)
		fakeConnectSeams(t, nil)
		c = fakeConfirm(t, true)
		s := fakeLimit(t, limitAnswer{Keep: true})
		want := "weekly limit $20.00"
		if asJSON {
			args, want = append(args, "--json"), `"usd": 20`
		}
		stdout, stderr, err, _ := runConnect(t, "", args...)
		if err != nil || len(c.asked) != 1 || !strings.Contains(c.asked[0], "example") || !strings.Contains(stderr, "weekly limit $20.00") || !strings.Contains(stdout, want) {
			t.Errorf("a yes, JSON %v: %v, asked %q\n%s%s", asJSON, err, c.asked, stdout, stderr)
		}
		if _, limits := limitPlaces(t, "example"); limits["weekly_limit_usd"] != 20.0 {
			t.Errorf("a yes, JSON %v: spending.example = %v", asJSON, limits)
		}
		if !asJSON && (s.asked != 1 || s.current[0] == nil || *s.current[0] != 20) {
			t.Errorf("the week's question offers %v, want the 20 that stands", s.current)
		}
	}

	// A flag given beside the kept figures is said before the question, which is about
	// what will hold.
	for _, tc := range []struct{ flag, text, says string }{
		{"--weekly-limit", "3", "--weekly-limit then sets $3.00 in its place\n"},
		{"--weekly-limit", "default", "--weekly-limit default then takes that figure out\n"},
		{"--daily-limit", "2", "--daily-limit then sets $2.00\n"},
		{"--daily-limit", "default", ""},
	} {
		args, calls = start(t, stood)
		atTerminal(t, connectKey, nil)
		fakeConfirm(t, false)
		_, stderr, err, code = runConnect(t, "", append(args, tc.flag, tc.text)...)
		untouched(t, "a no beside "+tc.flag+" "+tc.text, err, code, calls(), flags)
		if !strings.Contains(stderr, "weekly limit $20.00") || !strings.Contains(stderr, tc.says) || (tc.says == "" && strings.Contains(stderr, tc.flag)) {
			t.Errorf("%s %s: the screen does not say %q:\n%s", tc.flag, tc.text, tc.says, stderr)
		}
	}

	// An entry abcd cannot read holds nothing to agree to.
	args, calls = start(t, `{"spending":{"example":{"week":20}}}`)
	atTerminal(t, connectKey, nil)
	fakeConfirm(t)
	if _, _, err, code = runConnect(t, "", args...); err == nil || code != 2 || calls() != 0 || !strings.Contains(err.Error(), "take spending.example.week out of "+limitHome()+" by hand") {
		t.Errorf("an entry that cannot be read: %v (code %d), %d call(s)", err, code, calls())
	}
}

// A figure is shown with the decimals it has, two at least.
func TestAFigureIsShownAsItIs(t *testing.T) {
	for v, want := range map[float64]string{0.009: "$0.009", 0.004: "$0.004", 0.125: "$0.125", 0.5: "$0.50", 1: "$1.00", 2.5: "$2.50", 100000: "$100000.00", 0.000001: "$0.000001"} {
		if got := usdSpelled(v); got != want {
			t.Errorf("usdSpelled(%v) = %s, want %s", v, got, want)
		}
	}
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	writeLimitMachineConfig(t, gemWith("", ""))
	if stdout, _, err, _ := runConnect(t, "", "gem", "--daily-limit", "0.004"); err != nil || !strings.Contains(stdout, "daily limit $0.004 ") {
		t.Errorf("%v, want the screen to say $0.004\n%s", err, stdout)
	}
}

// A setup's own end screen and JSON say the same, and so does the question above
// its answers.
func TestASetupAndItsQuestionSayWhatALimitDoesToday(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		fakeConnectSeams(t, nil)
		fakeLimit(t)
		var above string
		connectAskLimit = func(_ *cobra.Command, lines []string, _ limitQuestion) (limitAnswer, error) {
			above = strings.Join(lines, "\n")
			return limitAnswer{USD: usd(4)}, nil
		}
		extra := []string{}
		if asJSON {
			extra = append(extra, "--weekly-limit", "4", "--json")
		}
		stdout, stderr, err := connectGemini(t, extra...)
		if err != nil {
			t.Fatalf("connect: %v\n%s", err, stderr)
		}
		if said := claims.FindString(stdout + above); said != "" {
			t.Errorf("a screen says %q, and nothing holds a call yet:\n%s\n%s", said, above, stdout)
		}
		wants := []string{"weekly limit $4.00 " + reviewHeldSaid, "(read, and no call is held by it yet)", "gemini-3-flash-preview has no price"}
		if asJSON {
			wants = []string{`"limits_note"`, `"prices"`, `"setting": "spending.work-gemini.weekly_limit_usd"`, "connected review", "standard output price"}
		}
		for _, want := range wants {
			if !strings.Contains(stdout, want) {
				t.Errorf("the end does not say %q:\n%s", want, stdout)
			}
			if !asJSON && !strings.HasPrefix(want, "weekly limit") && !strings.Contains(above, want) {
				t.Errorf("the question does not say %q above it:\n%s", want, above)
			}
		}
	}
}

// Where the key is kept in an environment variable the screens name it, and its
// value nowhere.
func TestAKeysVariableIsNamedAndItsValueIsNot(t *testing.T) {
	const variable, value = "ABCD_TEST_PROVIDER_KEY", "invented-value-0123456789"
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	fakeLimit(t, limitAnswer{Keep: true})
	t.Setenv(variable, value)
	writeLimitMachineConfig(t, pricedGem("", "gem"))
	if _, err := credential.Set(os.Getenv("HOME"), "gem", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: variable}}); err != nil {
		t.Fatal(err)
	}
	text, _, err, _ := runConnect(t, "", "gem", "--daily-limit", "2")
	if err != nil || !strings.Contains(text, "the key is kept in the environment variable "+variable) {
		t.Fatalf("the screen does not name the variable: %v\n%s", err, text)
	}
	jout, _, err, _ := runConnect(t, "", "gem", "--daily-limit", "3", "--json")
	if err != nil || !strings.Contains(jout, `"key_variable": "`+variable+`"`) {
		t.Fatalf("the JSON does not name the variable: %v\n%s", err, jout)
	}
	var above string
	connectAskLimit = func(_ *cobra.Command, lines []string, _ limitQuestion) (limitAnswer, error) {
		above = strings.Join(lines, "\n")
		return limitAnswer{Keep: true}, nil
	}
	asked, stderr, err, _ := runConnect(t, "", "gem")
	if err != nil || !strings.Contains(above, variable) {
		t.Fatalf("the question does not name the variable: %v\n%s", err, above)
	}
	if strings.Contains(text+jout+above+asked+stderr, value) {
		t.Error("a screen shows the key")
	}
}

// The board carries, beside a block's figures, what the setup's own JSON does: until
// when each model is priced, and the variable the key is kept in, by name.
func TestTheProvidersBoardCarriesThePricesAndTheKeysVariable(t *testing.T) {
	const variable, value = "ABCD_TEST_PROVIDER_KEY", "invented-value-0123456789"
	for entry, figures := range map[string]bool{`{"daily_limit_usd":2}`: true, "": false} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		t.Setenv(variable, value)
		writeLimitMachineConfig(t, pricedGem(entry, "gem"))
		if _, err := credential.Set(os.Getenv("HOME"), "gem", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: variable}}); err != nil {
			t.Fatal(err)
		}
		stdout, err := runCLIErr(t, "ahoy", "--providers", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Providers []struct {
				Variable *string     `json:"key_variable"`
				Prices   *pricesView `json:"prices"`
			} `json:"providers"`
		}
		if err := json.Unmarshal(stdout, &b); err != nil || len(b.Providers) != 1 {
			t.Fatalf("%v\n%s", err, stdout)
		}
		got := b.Providers[0]
		if strings.Contains(string(stdout), value) {
			t.Error("the board shows the key")
		}
		if !figures {
			if got.Variable != nil || got.Prices != nil {
				t.Errorf("with no figure the board carries %+v", got)
			}
			continue
		}
		cfg, err := oracle.LoadAPI(machineRoots())
		if err != nil {
			t.Fatal(err)
		}
		p, _ := cfg.Provider("gem")
		want := pricesOf(p)
		if got.Variable == nil || *got.Variable != variable || !reflect.DeepEqual(got.Prices, want) || len(want.Models) != 3 || want.Models[0].Read == "" || !want.Models[1].Preview || want.Models[0].LastDay == "" {
			t.Errorf("the board carries %+v, want the variable %s and %+v", got, variable, want)
		}
	}
}

// The providers board shows a block's figures in its JSON, so it says there what
// they do; with none it says nothing.
func TestTheProvidersBoardSaysWhatALimitDoesToday(t *testing.T) {
	for entry, want := range map[string]string{`{"daily_limit_usd":2}`: reviewHeldJSON, `{"weekly_limit_usd":"2"}`: reviewHeldJSON, "": ""} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		writeLimitMachineConfig(t, gemWith("", entry))
		stdout, err := runCLIErr(t, "ahoy", "--providers", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Providers []struct {
				Note string `json:"limits_note"`
			} `json:"providers"`
		}
		if err := json.Unmarshal([]byte(stdout), &b); err != nil || len(b.Providers) != 1 || b.Providers[0].Note != want {
			t.Errorf("limits %s: the board says %+v (%v), want %q", entry, b.Providers, err, want)
		}
	}
}

// The board's text names a figure that cannot be used, as its JSON does.
func TestTheProvidersBoardNamesAFigureThatCannotBeUsed(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	writeLimitMachineConfig(t, gemWith(`"5"`, `{"daily_limit_usd":-2,"run_limit_usd":1}`))
	stdout, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{"oracle.api.gem.weekly_limit_usd", "spending.gem.daily_limit_usd"} {
		if strings.Count(string(stdout), setting) != 1 {
			t.Errorf("the board does not name %s once:\n%s", setting, stdout)
		}
	}
	if strings.Contains(string(stdout), "run_limit_usd") {
		t.Errorf("the board names a figure that can be used:\n%s", stdout)
	}
	if strings.Count(string(stdout), reviewHeldJSON) != 1 {
		t.Errorf("the board does not say once that the figures hold a connected review:\n%s", stdout)
	}
	// An entry that cannot be read leaves no figure usable, and is one fault.
	writeLimitMachineConfig(t, gemWith(`5`, `{"week":5}`))
	if stdout, err = runCLIErr(t, "ahoy", "--providers"); err != nil || strings.Count(string(stdout), "abcd knows no such figure") != 1 {
		t.Errorf("the board does not name the misspelt member once (%v):\n%s", err, stdout)
	}
}

// The variable a key is kept in is named from the index, so a value that cannot
// be used does not hide it.
func TestTheKeysVariableIsNamedWhateverItHolds(t *testing.T) {
	const variable = "ABCD_TEST_PROVIDER_KEY"
	hermeticEnv(t)
	home := os.Getenv("HOME")
	t.Setenv(variable, "invented-value-0123456789")
	if _, err := credential.Set(home, "gem", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: variable}}); err != nil {
		t.Fatal(err)
	}
	t.Setenv(variable, "two\nlines")
	if got := keyVariable(home, "gem"); got != variable {
		t.Errorf("keyVariable = %q, want %s", got, variable)
	}
	if got := keyVariable(home, "nobody"); got != "" {
		t.Errorf("keyVariable of a name kept nowhere = %q", got)
	}
}
