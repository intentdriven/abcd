package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// hook_facilitator_test.go — iss-2611211700231699: while the technical
// facilitator is on auto, every prompt carries one line saying what the
// setting means, beside the away block, read as the status line reads the
// setting (the default branch's committed .abcd/config.json and the machine
// layer, never the working tree's copy).

// facilitatorWords are the line's load-bearing phrases.
var facilitatorWords = []string{
	"technical facilitator is on auto",
	"decided and recorded with `abcd decide`",
	"reserves to the person",
}

func hasFacilitatorLine(text string) bool {
	return strings.Contains(text, facilitatorWords[0])
}

// TestPromptRouterFacilitatorAutoLineEveryPrompt: under auto, the line rides
// every prompt of a session, the second as well as the first, with no away
// record, and the --json envelope carries it in text too.
func TestPromptRouterFacilitatorAutoLineEveryPrompt(t *testing.T) {
	root := mergingCheckout(t, `{"facilitator": {"mode": "auto"}}`)
	ownHookBudgets(t, 10*time.Second)
	for _, prompt := range []string{"hello", "and again"} {
		so, stderr, err := runSplit(t, awayPromptPayload("f1", root, prompt), "hook", "prompt-router")
		if err != nil {
			t.Fatalf("prompt-router: %v\n%s", err, stderr)
		}
		out := decodePromptHook(t, so)
		for _, want := range facilitatorWords {
			if !strings.Contains(out.Context, want) {
				t.Errorf("prompt %q: the facilitator line misses %q:\n%s", prompt, want, out.Context)
			}
		}
		if strings.Contains(out.Context, "## AWAY") {
			t.Errorf("prompt %q: no away record holds, yet the away block was sent:\n%s", prompt, out.Context)
		}
	}
	so, _, _ := runSplit(t, awayPromptPayload("f1", root, "third"), "hook", "prompt-router", "--json")
	var v routerView
	if err := json.Unmarshal([]byte(so), &v); err != nil {
		t.Fatalf("--json: %v\n%s", err, so)
	}
	if !hasFacilitatorLine(v.Text) {
		t.Errorf("--json text misses the facilitator line:\n%s", v.Text)
	}
}

// TestPromptRouterFacilitatorLineBesideAway: with the away record holding as
// well, both are sent.
func TestPromptRouterFacilitatorLineBesideAway(t *testing.T) {
	root := mergingCheckout(t, `{"facilitator": {"mode": "auto"}}`)
	gitAt(t, root, "config", "--local", "user.name", "Alice")
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	so, _, err := runSplit(t, awayPromptPayload("f2", root, "hello"), "hook", "prompt-router")
	if err != nil {
		t.Fatal(err)
	}
	out := decodePromptHook(t, so)
	assertAwayBlock(t, "away and auto", out.Context)
	if !hasFacilitatorLine(out.Context) {
		t.Errorf("away and auto: the facilitator line is missing:\n%s", out.Context)
	}
}

// TestAwayBlockLandingFollowsTheFacilitatorMode (iss-2612080902589719,
// dcn-2612080902430433, dcn-2612080932075101): the away block sent with the
// technical facilitator on auto lacks the person-only landing line and carries
// the line saying auto grants landing; sent with the mode human, it keeps the
// landing line, which leaves the arming to the person, and no grant.
func TestAwayBlockLandingFollowsTheFacilitatorMode(t *testing.T) {
	const landingLine = "arming or merging a pull request, which waits for the person"
	const grantLine = "auto grants landing your own finished work"
	for _, c := range []struct {
		mode        string
		want, avoid string
	}{
		{"auto", grantLine, landingLine},
		{"human", landingLine, grantLine},
	} {
		t.Run(c.mode, func(t *testing.T) {
			root := mergingCheckout(t, `{"facilitator": {"mode": "`+c.mode+`"}}`)
			gitAt(t, root, "config", "--local", "user.name", "Alice")
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			for _, hook := range []struct{ name, payload string }{
				{"prompt-router", awayPromptPayload("fl-"+c.mode, root, "hello")},
				{"session-start", awayStartPayload("fs-"+c.mode, root, "startup")},
			} {
				so, stderr, err := runSplit(t, hook.payload, "hook", hook.name)
				if err != nil {
					t.Fatalf("%s: %v\n%s", hook.name, err, stderr)
				}
				text := decodePromptHook(t, so).Context
				assertAwayBlock(t, hook.name+" under "+c.mode, text)
				if !strings.Contains(text, c.want) {
					t.Errorf("%s under %s: the away block misses %q:\n%s", hook.name, c.mode, c.want, text)
				}
				if strings.Contains(text, c.avoid) {
					t.Errorf("%s under %s: the away block carries %q:\n%s", hook.name, c.mode, c.avoid, text)
				}
			}
		})
	}
}

// TestPromptRouterNoFacilitatorLineUnlessAuto: human, no configuration, and
// an auto written only in the working tree send no line: the setting is read
// the way the status line reads it, from the last-fetched default branch and
// the machine layer, so a branch cannot switch the line on.
func TestPromptRouterNoFacilitatorLineUnlessAuto(t *testing.T) {
	for name, c := range map[string]struct{ committed, worktree string }{
		"human":                {committed: `{"facilitator": {"mode": "human"}}`},
		"no config":            {},
		"auto in the worktree": {committed: `{"facilitator": {"mode": "human"}}`, worktree: `{"facilitator": {"mode": "auto"}}`},
	} {
		t.Run(name, func(t *testing.T) {
			root := mergingCheckout(t, c.committed)
			ownHookBudgets(t, 10*time.Second)
			if c.worktree != "" {
				if err := os.WriteFile(filepath.Join(root, ".abcd", "config.json"), []byte(c.worktree), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			so, _, err := runSplit(t, awayPromptPayload("f3", root, "hello"), "hook", "prompt-router")
			if err != nil {
				t.Fatal(err)
			}
			if out := decodePromptHook(t, so); hasFacilitatorLine(out.Context) {
				t.Errorf("the facilitator line was sent:\n%s", out.Context)
			}
		})
	}
}

// TestPromptRouterFacilitatorLineSaysWhoseItIs (itd-2611252049031692
// criterion 20): the line is sent under the resolved auto and not under the
// resolved human, and says whose setting it is. The project's committed value
// stands above the computer's file, so a project's auto over the computer's
// human sends it, and a project's human over the computer's auto does not.
func TestPromptRouterFacilitatorLineSaysWhoseItIs(t *testing.T) {
	const auto, human = `{"facilitator": {"mode": "auto"}}`, `{"facilitator": {"mode": "human"}}`
	for _, c := range []struct {
		name, committed, machine, whose string
	}{
		{"the project's auto over the computer's human", auto, human, "(facilitator.mode: the project enforces auto over this computer's human)"},
		{"the project's auto", auto, "", "(facilitator.mode: the project enforces auto)"},
		{"the computer's auto where the project leaves it to each", "", auto, "(facilitator.mode: left to each contributor, and this computer's file sets auto)"},
		{"the project's human over the computer's auto", human, auto, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := mergingCheckout(t, c.committed)
			if c.machine != "" {
				writeMachineConfig(t, c.machine)
			}
			ownHookBudgets(t, 10*time.Second)
			so, stderr, err := runSplit(t, awayPromptPayload("f4", root, "hello"), "hook", "prompt-router")
			if err != nil {
				t.Fatalf("prompt-router: %v\n%s", err, stderr)
			}
			out := decodePromptHook(t, so)
			if c.whose == "" {
				if hasFacilitatorLine(out.Context) {
					t.Errorf("the facilitator line was sent under the project's human:\n%s", out.Context)
				}
				return
			}
			if !hasFacilitatorLine(out.Context) || !strings.Contains(out.Context, "on auto "+c.whose) {
				t.Errorf("the facilitator line misses whose it is, %q:\n%s", c.whose, out.Context)
			}
		})
	}
}

// TestGuardHookRefusesAFileToolWritingTheFacilitatorSetting: a file tool
// writing the person's global settings file is denied, through a symlinked
// parent and a "~/" path as well; the project's own .abcd/config.json is not,
// nor the per-project file nothing reads (itd-2611252049031692).
func TestGuardHookRefusesAFileToolWritingTheFacilitatorSetting(t *testing.T) {
	root := checklistCheckout(t)
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("the checkout fixture sets no home directory: %v", err)
	}
	homeDir := filepath.Join(t.TempDir(), abcdhome.Rel())
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(homeDir, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(homeDir, filepath.Join(home, "abcd-link")); err != nil {
		t.Fatal(err)
	}
	for _, tool := range fileWriteTools {
		for _, p := range []string{
			filepath.Join(homeDir, "config.json"),
			filepath.Join(homeDir, "Config.JSON"),
			filepath.Join(link, "config.json"),
			"~/abcd-link/config.json",
		} {
			t.Run(tool+" "+p, func(t *testing.T) {
				stdout, stderr, code := runGuard(fileToolPayload(t, tool, root, p), "guard", "hook")
				reason := mustDeny(t, stdout, stderr, code)
				for _, want := range []string{tool, "facilitator.mode", "by hand"} {
					if !strings.Contains(reason, want) {
						t.Errorf("the deny must say %q; reason = %q", want, reason)
					}
				}
				if strings.Contains(reason, "run `abcd facilitator") {
					t.Errorf("the deny sends the person to a command that does not exist; reason = %q", reason)
				}
			})
		}
	}
	for _, p := range []string{filepath.Join(root, ".abcd", "config.json"), filepath.Join(homeDir, "facilitator.json")} {
		if stdout, stderr, code := runGuard(fileToolPayload(t, "Write", root, p), "guard", "hook"); code != 0 || strings.Contains(stdout, "facilitator") {
			t.Errorf("a write of %s is not the facilitator's setting: exit %d, %q, %q", p, code, stdout, stderr)
		}
	}
}
