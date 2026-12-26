package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/spf13/cobra"
)

// `ahoy connect` takes only an environment variable's name where the variable
// is named, and only a plain path from ~/ where the file is. Every value here
// is made up and carries madeUp, which the tests look for.

const madeUp = "zzmadeup"

var notVariableNames = []string{
	madeUp + "-with-dashes",
	madeUp + " with spaces",
	madeUp + "=pair",
	"9" + madeUp,
	madeUp + "_" + strings.Repeat("q", 130),
}

const (
	notAName = "the environment variable's name is not letters, digits and '_', with no leading digit and at most 128 characters"
	notAPath = "the file is not a plain path under the home directory, written from ~/"
)

// notFilePaths are values no pointer takes for its file.
var notFilePaths = []string{
	madeUp,
	"/etc/" + madeUp,
	"~/" + madeUp + " with spaces",
	"~/../" + madeUp,
	"~/" + madeUp + "/..",
	"",
}

func lacksMadeUp(t *testing.T, what string, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if strings.Contains(s, madeUp) {
			t.Errorf("%s repeats the value:\n%s", what, s)
		}
	}
}

// noFileHoldsMadeUp reads every file under the fake home and the working
// directory, abcd's configuration, indexes and logs among them.
func noFileHoldsMadeUp(t *testing.T, what string) {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{os.Getenv("HOME"), cwd} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return nil
			}
			if raw, rerr := os.ReadFile(p); rerr == nil && strings.Contains(string(raw), madeUp) {
				t.Errorf("%s: the value was written to %s", what, p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func refusedAsNoName(t *testing.T, what string, err error, code int) {
	t.Helper()
	refusedSaying(t, what, notAName, err, code)
}

// refusedSaying fails unless err is the setup's refusal saying why, with
// nothing written.
func refusedSaying(t *testing.T, what, why string, err error, code int) {
	t.Helper()
	var ee *exitError
	if code != 2 || !errors.As(err, &ee) || ee.ref != refusal.AhoyConnectRefused ||
		!strings.Contains(err.Error(), why) || !strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("%s: %v (code %d), want %q with nothing written", what, err, code, why)
		return
	}
	lacksMadeUp(t, what+": the refusal", err.Error())
}

// TestConnectRefusesAnEnvFlagThatIsNoVariableName: whatever else the call
// says, a --env that is no variable's name ends it before anything is asked,
// sent or written.
func TestConnectRefusesAnEnvFlagThatIsNoVariableName(t *testing.T) {
	refusedBeforeAnything(t, "--env", notAName, notVariableNames)
}

// TestConnectRefusesAFileFlagThatIsNoPath: the same of a --file that is no
// plain path from ~/, an empty one among them.
func TestConnectRefusesAFileFlagThatIsNoPath(t *testing.T) {
	refusedBeforeAnything(t, "--file", notAPath, notFilePaths, "--field", "auth.token")
}

// TestConnectTakesAPlainFilePath: a well-formed --file is followed as before.
func TestConnectTakesAPlainFilePath(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	writeToolFile(t, "tool.json", `{"auth":{"token":"`+vertexConnectKey+`"}}`)
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey)
	_, stderr, err, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3.8-flash", "--home", "external", "--file", "~/tool.json", "--field", "auth.token")
	if err != nil || code != 0 {
		t.Fatalf("connect: %v (code %d)\n%s", err, code, stderr)
	}
}

// writeToolFile writes a tool's configuration file under the fake home.
func writeToolFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// refusedBeforeAnything runs each of values as flag's, with more after it, in
// every kind of call `ahoy connect` takes, and holds each to the refusal
// saying why before anything is asked, sent or written.
func refusedBeforeAnything(t *testing.T, flag, why string, values []string, more ...string) {
	t.Helper()
	const provider = "work-gemini"
	vertexArgs := func(base string, more ...string) []string {
		return append([]string{provider, "--api", "vertex", "--base-url", base, "--model", "gemini-3.8-flash"}, more...)
	}
	for _, tc := range []struct {
		name string
		// configured has the provider set up before the call.
		configured bool
		terminal   bool
		config     string
		args       func(base string) []string
	}{
		{name: "off a terminal", args: func(b string) []string { return vertexArgs(b, "--home", "external") }},
		{name: "a terminal that asks where the key lives", terminal: true, args: func(b string) []string { return vertexArgs(b) }},
		{name: "a terminal with every step given", terminal: true, args: func(b string) []string { return vertexArgs(b, "--home", "external") }},
		{name: "a home that keeps the key", terminal: true, args: func(b string) []string { return vertexArgs(b, "--home", "abcd") }},
		{name: "limits kept under the name", terminal: true, config: `{"spending":{"work-gemini":{"weekly_limit_usd":20}}}`,
			args: func(b string) []string { return vertexArgs(b, "--home", "external") }},
		{name: "the guide", args: func(b string) []string { return []string{provider, "--guide", "--base-url", b} }},
		{name: "uses of a configured provider", configured: true, terminal: true,
			args: func(string) []string { return []string{provider, "--use", "none"} }},
		{name: "a limit of a configured provider", configured: true, terminal: true,
			args: func(string) []string { return []string{provider, "--weekly-limit", "3"} }},
		{name: "a configured provider's name alone", configured: true, terminal: true,
			args: func(string) []string { return []string{provider} }},
		{name: "moving kept limits", terminal: true, config: `{"spending":{"work-gemini":{"weekly_limit_usd":20}}}`,
			args: func(string) []string { return []string{provider, "--clear-limits"} }},
	} {
		for i, value := range values {
			// Named by place: a test's temporary directories carry its name.
			t.Run(fmt.Sprintf("%s/%d", tc.name, i), func(t *testing.T) {
				hermeticEnv(t)
				t.Chdir(t.TempDir())
				v := newModelVertex(t, vertexConnectKey)
				if tc.configured {
					fakeConnectSeams(t, nil)
					_, stderr, err, _ := runConnect(t, vertexConnectKey+"\n", vertexArgs(v.base(), "--home", "abcd")...)
					if err != nil {
						t.Fatalf("connect: %v\n%s", err, stderr)
					}
				}
				if tc.config != "" {
					writeLimitMachineConfig(t, tc.config)
				}
				picks, limits := 0, 0
				var steps *scriptedSteps
				var confirmed *confirms
				if tc.terminal {
					atTerminal(t, vertexConnectKey, func([]string) (string, error) { picks++; return "gemini-3.8-flash", nil })
					fakeConnectSeams(t, nil)
					connectAskLimit = askLimitCounting(&limits)
					steps = scriptSteps(t, "external")
					confirmed = fakeConfirm(t, false)
				}
				calls, config, written := v.calls.Load(), machineConfig(t), strings.Join(machineWrites(t), ",")

				args := append(append(tc.args(v.base()), flag, value), more...)
				stdout, stderr, err, code := runConnect(t, vertexConnectKey+"\n", args...)
				refusedSaying(t, tc.name, why, err, code)
				if stdout != "" || stderr != "" {
					t.Errorf("something was drawn before the refusal:\n%s%s", stdout, stderr)
				}
				if tc.terminal && (len(steps.asked) != 0 || len(confirmed.asked) != 0 || picks != 0 || limits != 0) {
					t.Errorf("asked %v, confirmed %v, picked %d, limit %d before the refusal", steps.asked, confirmed.asked, picks, limits)
				}
				if v.calls.Load() != calls || machineConfig(t) != config || strings.Join(machineWrites(t), ",") != written {
					t.Errorf("a refused call sent or wrote: %d call(s), %q", v.calls.Load()-calls, machineWrites(t))
				}
				noFileHoldsMadeUp(t, tc.name)

				var out, errOut strings.Builder
				if got := Run(append([]string{"ahoy", "connect", "--json"}, args...), &out, &errOut); got != 2 {
					t.Errorf("--json: exit %d, want 2", got)
				}
				envelope := out.String() + errOut.String()
				if !strings.Contains(envelope, string(refusal.AhoyConnectRefused)) || !strings.Contains(envelope, "nothing was written") {
					t.Errorf("--json does not carry the refusal:\n%s", envelope)
				}
				lacksMadeUp(t, "--json", envelope)
				noFileHoldsMadeUp(t, tc.name+" --json")
			})
		}
	}
}

// TestConnectRefusesAnEnvFlagWithAStepStillOpen: with the variable and the
// home that reads it given and a step before them still to ask, a --env that
// is no variable's name ends the call before that step.
func TestConnectRefusesAnEnvFlagWithAStepStillOpen(t *testing.T) {
	for _, value := range notVariableNames {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, vertexConnectKey, nil)
		// ESC at the first step asked ends a run that asks one.
		s := scriptSteps(t, "<back>")
		stdout, stderr, err, code := runConnect(t, "", "work-gemini", "--home", "external", "--env", value)
		lacksMadeUp(t, "the answers above the open step", s.above...)
		lacksMadeUp(t, "stdout and stderr", stdout, stderr)
		refusedAsNoName(t, "a step still open", err, code)
		if len(s.asked) != 0 {
			t.Errorf("asked %v before the refusal", s.asked)
		}
		noFileHoldsMadeUp(t, "a step still open")
	}
}

// TestConnectRefusesAnEmptyEnvFlag: nothing is no variable's name either.
func TestConnectRefusesAnEmptyEnvFlag(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	v := newModelVertex(t, vertexConnectKey)
	_, _, err, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3.8-flash", "--home", "external", "--env", "")
	refusedAsNoName(t, "--env \"\"", err, code)
}

func askLimitCounting(n *int) func(*cobra.Command, []string, limitQuestion) (limitAnswer, error) {
	return func(*cobra.Command, []string, limitQuestion) (limitAnswer, error) {
		*n++
		return limitAnswer{}, nil
	}
}

// TestConnectWizardTakesOnlyAVariableName: typed at the variable step, each
// value that is no variable's name is refused and the step asked again, going
// back a step included. A name that is one is taken as before.
func TestConnectWizardTakesOnlyAVariableName(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const variable = "ABCD_TEST_ENVNAME_KEY"
	t.Setenv(variable, vertexConnectKey)
	picks := 0
	f := atTerminal(t, vertexConnectKey, func([]string) (string, error) {
		picks++
		if picks == 1 {
			// ESC at the model goes back to the variable.
			return "", ask.ErrBack
		}
		return "gemini-3.8-flash", nil
	})
	fakeConnectSeams(t, nil)
	// ESC at the variable goes back to where the key lives.
	answers := []string{"external", notVariableNames[0], "<back>", "external"}
	answers = append(answers, notVariableNames...)
	answers = append(answers, variable)            // then the model, then ESC
	answers = append(answers, notVariableNames[0]) // the variable again
	answers = append(answers, variable)
	s := scriptSteps(t, answers...)
	v := newModelVertex(t, vertexConnectKey)
	stdout, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base())
	if err != nil {
		t.Errorf("connect: %v", err)
	}
	if len(s.answers) != 0 || picks != 2 {
		t.Errorf("%d answer(s) left and %d pick(s): asked %v", len(s.answers), picks, s.asked)
	}
	lacksMadeUp(t, "the tree above a step", s.above...)
	lacksMadeUp(t, "the tree above the model list", f.above...)
	lacksMadeUp(t, "stdout and stderr", stdout, stderr)
	refusals := 0
	for _, a := range s.above {
		if strings.Contains(a, "a variable name is letters, digits and _, no leading digit, at most 128") {
			refusals++
		}
	}
	// Every typed value but the one ESC answered is followed by the step
	// asked again with its refusal above it.
	if want := len(notVariableNames) + 2; refusals != want {
		t.Errorf("%d screen(s) say what a variable name is, want %d", refusals, want)
	}
	if !strings.Contains(stderr, variable) {
		t.Errorf("the end screen does not name the variable:\n%s", stderr)
	}
	noFileHoldsMadeUp(t, "the wizard")
}

// numberedSteps answers each step through the real numbered reader, the lines
// of one step on a pipe, keeping whatever it writes on the command's stderr.
func numberedSteps(t *testing.T, steps ...string) *int {
	t.Helper()
	n := 0
	put := connectPut
	t.Cleanup(func() { connectPut = put })
	connectPut = func(tm ask.Terminal, a question.Ask) ([]ask.Answer, error) {
		if n >= len(steps) {
			t.Fatalf("step %s asked with no line left", a.Questions[0].ID)
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = r.Close() })
		if _, err := w.WriteString(steps[n]); err != nil {
			t.Fatal(err)
		}
		_ = w.Close()
		n++
		tm.In = r
		tm.Getenv = func(k string) string {
			if k == "TERM" {
				return "dumb"
			}
			return ""
		}
		return put(tm, a)
	}
	return &n
}

// TestConnectNumberedListTakesOnlyAVariableName: the numbered list is asked
// again for each value the variable step refuses, digits among them, with no
// record line for it.
func TestConnectNumberedListTakesOnlyAVariableName(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const variable, digits = "ABCD_TEST_ENVNAME_KEY", "7777777777"
	t.Setenv(variable, vertexConnectKey)
	atTerminal(t, vertexConnectKey, func([]string) (string, error) { return "gemini-3.8-flash", nil })
	fakeConnectSeams(t, nil)
	// "3" is the environment variable among the three homes.
	lines := []string{"3\n", digits + "\n" + notVariableNames[0] + "\n"}
	for _, v := range notVariableNames[1:] {
		lines = append(lines, v+"\n")
	}
	lines = append(lines, variable+"\n")
	n := numberedSteps(t, lines...)
	v := newModelVertex(t, vertexConnectKey)
	stdout, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base())
	if err != nil {
		t.Errorf("connect: %v", err)
	}
	if *n != len(lines) {
		t.Errorf("%d step(s) asked, want %d", *n, len(lines))
	}
	lacksMadeUp(t, "the numbered list", stdout, stderr)
	if strings.Contains(stderr, digits) {
		t.Errorf("the numbered list says the digits back:\n%s", stderr)
	}
	for _, want := range []string{"there is no such number; the numbers run 1 to", "Setup: " + variable} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr)
		}
	}
	noFileHoldsMadeUp(t, "the numbered list")
}

// TestConnectDoesNotReadAStoredVariableThatIsNoName: a credential index
// edited by hand to name no variable is not read.
func TestConnectDoesNotReadAStoredVariableThatIsNoName(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const variable = "ABCD_TEST_ENVNAME_KEY"
	t.Setenv(variable, vertexConnectKey)
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey)
	_, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3.8-flash", "--home", "external", "--env", variable)
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	index := abcdhome.Path(os.Getenv("HOME"), "credential-homes.json")
	raw, err := json.Marshal(map[string]map[string]string{"work-gemini": {"home": "external", "env": notVariableNames[0]}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(index, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	shown := 0
	connectAskLimit = func(_ *cobra.Command, above []string, _ limitQuestion) (limitAnswer, error) {
		shown++
		lacksMadeUp(t, "the weekly limit's question", above...)
		return limitAnswer{}, nil
	}
	for _, args := range [][]string{
		{"ahoy", "--providers"},
		{"ahoy", "--providers", "--json"},
		{"ahoy", "connect", "work-gemini"},
		{"ahoy", "connect", "work-gemini", "--weekly-limit", "3"},
		{"ahoy", "connect", "work-gemini", "--weekly-limit", "4", "--json"},
	} {
		var out, errOut strings.Builder
		if got := Run(args, &out, &errOut); got != 0 {
			t.Errorf("%q: exit %d\n%s%s", args, got, out.String(), errOut.String())
		}
		lacksMadeUp(t, strings.Join(args, " "), out.String(), errOut.String())
	}
	if shown != 1 {
		t.Errorf("the weekly limit was asked %d time(s), want once", shown)
	}
}

// TestConnectGuideTakesOnlyAVariableName: the guide's variable question takes
// a typed name. A value that is none is asked again, and a resume object
// written to hold one is refused.
func TestConnectGuideTakesOnlyAVariableName(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	const variable = "ABCD_TEST_ENVNAME_API_KEY"
	t.Setenv(variable, "a-made-up-value")
	svc := newKeylessService(t, []string{"vendor/coder", "vendor/other"})
	answers := []string{"lookup", "vendor/coder", "key", "external"}
	answers = append(answers, notVariableNames...)
	answers = append(answers, variable)
	raw, turns, text, said := guideTurns(t, []string{"local", "--base-url", svc.base()}, answers...)
	if turns[len(turns)-1].Done == nil {
		t.Fatalf("no done turn: %+v", turns[len(turns)-1])
	}
	lacksMadeUp(t, "a turn", raw...)
	lacksMadeUp(t, "the text and stderr", text, said)
	if !strings.Contains(strings.Join(raw, "\n"), "not starting with a digit, at most 128") {
		t.Errorf("no turn states the whole rule of a name:\n%s", strings.Join(raw, "\n"))
	}

	asking := turns[4]
	for _, value := range notVariableNames {
		stdout, stderr, err, _ := runConnect(t, string(asking.Resume), "--guide", "--resume", "-", "--answer", value)
		if err != nil {
			t.Fatalf("a typed value asked again: %v", err)
		}
		lacksMadeUp(t, "the question asked again, as text", stdout, stderr)

		var state map[string]any
		if err := json.Unmarshal(asking.Resume, &state); err != nil {
			t.Fatal(err)
		}
		state["answers"] = append(state["answers"].([]any), map[string]any{"id": "env", "value": value})
		delete(state, "open")
		edited, err := json.Marshal(state)
		if err != nil {
			t.Fatal(err)
		}
		stdout, stderr, err, code := runConnect(t, string(edited), "--guide", "--resume", "-")
		if code != 2 || err == nil {
			t.Fatalf("a resume object holding no name: %v (code %d)", err, code)
		}
		lacksMadeUp(t, "the refusal of a resume object", stdout, stderr, err.Error())
	}
	noFileHoldsMadeUp(t, "the guide")
}
