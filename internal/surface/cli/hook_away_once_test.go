package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/history"
)

// hook_away_once_test.go — iss-2612230853209315: the prompt hook sends the
// away block whole once, and on the session's later prompts names it in one
// line, until something that could have taken it from the session's context,
// or changed it, sends it whole again.

// standingWords are the one line's load-bearing phrases: the mode still holds,
// never ask, queue what the block reserves and decide the rest, the block sent
// earlier stands, and the command that shows it again.
var standingWords = []string{
	"The away mode still holds, until ",
	"Never ask the person",
	"queue what the AWAY block reserves to them",
	"decide and record the rest with `abcd decide`",
	"The AWAY block sent earlier in this session stands unchanged",
	"`abcd mode --list` shows it",
}

// promptText is one prompt's additional context.
func promptText(t *testing.T, session, root, prompt string) string {
	t.Helper()
	so, stderr, err := runSplit(t, awayPromptPayload(session, root, prompt), "hook", "prompt-router")
	if err != nil {
		t.Fatalf("prompt-router: %v\n%s", err, stderr)
	}
	return decodePromptHook(t, so).Context
}

func wantWholeBlock(t *testing.T, where, text string) {
	t.Helper()
	assertAwayBlock(t, where, text)
	if strings.Contains(text, "stands unchanged") {
		t.Errorf("%s: the whole block and the standing line were both sent:\n%s", where, text)
	}
}

// wantStandingLine checks that text names the block in one line of at most 300
// characters and does not carry the block.
func wantStandingLine(t *testing.T, where, text string) {
	t.Helper()
	if strings.Contains(text, "## AWAY") {
		t.Errorf("%s: the whole away block was sent again (%d characters)", where, len(text))
		return
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, "stands unchanged") {
			continue
		}
		for _, want := range standingWords {
			if !strings.Contains(line, want) {
				t.Errorf("%s: the standing line misses %q: %q", where, want, line)
			}
		}
		if n := len(line); n > 300 {
			t.Errorf("%s: the standing line is %d characters, at most 300: %q", where, n, line)
		}
		return
	}
	t.Errorf("%s: no line says the block sent earlier stands:\n%s", where, text)
}

func TestPromptRouterAwayBlockOnceThenOneLine(t *testing.T) {
	for name, args := range map[string][]string{"to a time": {"--until", "09:00"}, "open-ended, pushes held": {"--hold-pushes"}} {
		t.Run(name, func(t *testing.T) {
			root := awayCheckout(t)
			setAway(t, args...)
			wantWholeBlock(t, "the first prompt", promptText(t, "o1", root, "hello"))
			so, _, err := runSplit(t, awayPromptPayload("o1", root, "and again"), "hook", "prompt-router")
			if err != nil {
				t.Fatal(err)
			}
			out := decodePromptHook(t, so)
			wantStandingLine(t, "the second prompt", out.Context)
			t.Logf("the second prompt reads: %q", out.Context)
			if !strings.Contains(out.Message, "`abcd mode back`") {
				t.Errorf("the person's line is gone from the second prompt: %q", out.Message)
			}
			// Another session has been sent nothing yet.
			wantWholeBlock(t, "another session's first prompt", promptText(t, "o2", root, "hello"))
		})
	}
}

// TestPromptRouterAwayBlockAgainWhenItChanges: another end, another window
// and the window after `abcd mode back` each send the block whole once.
func TestPromptRouterAwayBlockAgainWhenItChanges(t *testing.T) {
	root := awayCheckout(t)
	setAway(t, "--until", "09:00")
	wantWholeBlock(t, "the first prompt", promptText(t, "c1", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "c1", root, "two"))

	setAway(t, "--until", "10:00")
	wantWholeBlock(t, "another end", promptText(t, "c1", root, "three"))
	wantStandingLine(t, "after another end", promptText(t, "c1", root, "four"))

	// The same end set again is a new window: the record's start is to the
	// second.
	time.Sleep(1100 * time.Millisecond)
	setAway(t, "--until", "10:00")
	wantWholeBlock(t, "a new window with the same end", promptText(t, "c1", root, "five"))

	if _, _, err := runSplit(t, "", "mode", "back"); err != nil {
		t.Fatal(err)
	}
	if got := promptText(t, "c1", root, "six"); strings.Contains(got, "## AWAY") || strings.Contains(got, "stands unchanged") {
		t.Errorf("present, the prompt carries the away mode:\n%s", got)
	}
	setAway(t, "--until", "10:00")
	wantWholeBlock(t, "away again", promptText(t, "c1", root, "seven"))
}

func TestPromptRouterAwayBlockAgainWhenTheFacilitatorModeChanges(t *testing.T) {
	root := mergingCheckout(t, `{"facilitator": {"mode": "human"}}`)
	gitAt(t, root, "config", "--local", "user.name", "Alice")
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "f1", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "f1", root, "two"))
	if err := os.WriteFile(filepath.Join(root, ".abcd", "config.json"), []byte(showingMerging(t, `{"facilitator": {"mode": "auto"}}`)), 0o644); err != nil {
		t.Fatal(err)
	}
	mergingGit(t, root, "add", ".abcd/config.json")
	mergingGit(t, root, "commit", "-m", "auto")
	got := promptText(t, "f1", root, "three")
	wantWholeBlock(t, "the mode now auto", got)
	if !strings.Contains(got, "auto grants landing your own finished work") {
		t.Errorf("the block sent again is not auto's:\n%s", got)
	}
	got = promptText(t, "f1", root, "four")
	wantStandingLine(t, "after the mode changed", got)
	if !hasFacilitatorLine(got) {
		t.Errorf("the facilitator line left the later prompts:\n%s", got)
	}
}

// TestPromptRouterAwayBlockAgainAfterAReset: a compaction and a new start take
// the session's state, and the block goes whole again.
func TestPromptRouterAwayBlockAgainAfterAReset(t *testing.T) {
	root := awayCheckout(t)
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "r1", root, "one"))
	for _, event := range []string{"PreCompact", "SessionStart"} {
		wantStandingLine(t, "before "+event, promptText(t, "r1", root, "two"))
		payload, _ := json.Marshal(map[string]string{"session_id": "r1", "cwd": root, "hook_event_name": event})
		if _, _, err := runSplit(t, string(payload), "hook", "prompt-router-reset"); err != nil {
			t.Fatal(err)
		}
		wantWholeBlock(t, "after "+event, promptText(t, "r1", root, "three"))
	}
}

func TestPromptRouterAwayBlockAgainAtTheBackstop(t *testing.T) {
	root := awayCheckout(t)
	setAway(t)
	sent := 0
	for n := 1; n <= 16; n++ {
		got := promptText(t, "b1", root, "hello")
		if n <= 15 {
			sent += len(got)
		}
		if n == 1 || n == 15 {
			wantWholeBlock(t, "prompt "+itoa(n), got)
		} else {
			wantStandingLine(t, "prompt "+itoa(n), got)
		}
	}
	t.Logf("characters the prompt hook added over fifteen prompts: %d", sent)
}

func TestPromptRouterAwayBlockEveryPromptWithoutASessionID(t *testing.T) {
	root := awayCheckout(t)
	setAway(t)
	for _, prompt := range []string{"one", "two", "three"} {
		wantWholeBlock(t, "no session id, prompt "+prompt, promptText(t, "", root, prompt))
	}
}

// TestPromptRouterAwayBlockEveryPromptWithoutState: with a state folder that
// cannot be made, and with one that reads and cannot be written, the block
// goes whole every time.
func TestPromptRouterAwayBlockEveryPromptWithoutState(t *testing.T) {
	t.Run("no folder", func(t *testing.T) {
		root := awayCheckout(t)
		setAway(t)
		file := filepath.Join(t.TempDir(), "a-file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("ABCD_RULES_STATE_DIR", filepath.Join(file, "state"))
		for _, prompt := range []string{"one", "two"} {
			wantWholeBlock(t, "prompt "+prompt, promptText(t, "s1", root, prompt))
		}
	})
	t.Run("read only", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root writes a read-only folder")
		}
		root := awayCheckout(t)
		setAway(t)
		dir := t.TempDir()
		t.Setenv("ABCD_RULES_STATE_DIR", dir)
		wantWholeBlock(t, "the first prompt", promptText(t, "s2", root, "one"))
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		for _, prompt := range []string{"two", "three"} {
			wantWholeBlock(t, "prompt "+prompt, promptText(t, "s2", root, prompt))
		}
	})
}

// TestPromptRouterAwayLaterPromptSendsADomainWhole: the rules' budget follows
// what is sent, so beside the one line a domain the whole block would have cut
// to its first rule goes out whole.
func TestPromptRouterAwayLaterPromptSendsADomainWhole(t *testing.T) {
	root := awayCheckout(t)
	rule := func(n int) string { return "Zebra rule number " + itoa(n) + ": " + strings.Repeat("stripe ", 60) }
	var list []string
	for n := 1; n <= 8; n++ {
		list = append(list, rule(n))
	}
	body, err := json.Marshal(map[string]any{"schema_version": 1, "domains": map[string]any{
		"ZEBRA": map[string]any{"recall": []string{"zebracrossing"}, "rules": list},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".abcd", "rules.json"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "z1", root, "hello"))
	got := promptText(t, "z1", root, "about the zebracrossing")
	wantStandingLine(t, "the second prompt", got)
	for n := 1; n <= 8; n++ {
		if !strings.Contains(got, rule(n)[:30]) {
			t.Errorf("the domain was not sent whole: rule %d is missing (%d characters)", n, len(got))
			break
		}
	}
}

// TestModeListShowsTheAwayBlock: the command the standing line names prints
// the block while the record holds, and only then.
func TestModeListShowsTheAwayBlock(t *testing.T) {
	root := awayCheckout(t)
	setAway(t, "--until", "09:00")
	block := promptText(t, "l1", root, "hello")
	so, stderr, err := runSplit(t, "", "mode", "--list")
	if err != nil {
		t.Fatalf("mode --list: %v\n%s", err, stderr)
	}
	assertAwayBlock(t, "mode --list", so)
	var v struct {
		Away struct {
			Block string `json:"block"`
		} `json:"away"`
	}
	so, _, err = runSplit(t, "", "mode", "--list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(so), &v); err != nil {
		t.Fatalf("mode --list --json: %v\n%s", err, so)
	}
	if v.Away.Block == "" || !strings.Contains(block, v.Away.Block) {
		t.Errorf("away.block is not the block the hook sends:\n%q", v.Away.Block)
	}
	// The bare form stays short.
	for _, args := range [][]string{{"mode"}, {"mode", "--json"}} {
		so, _, err = runSplit(t, "", args...)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(so, "## AWAY") {
			t.Errorf("%v prints the away block:\n%s", args, so)
		}
	}
	if _, _, err := runSplit(t, "", "mode", "back"); err != nil {
		t.Fatal(err)
	}
	so, _, err = runSplit(t, "", "mode", "--list")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(so, "## AWAY") {
		t.Errorf("present, mode --list prints the away block:\n%s", so)
	}
}

// closedWriter refuses every write, as a host that has closed the hook's
// output does.
type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// TestPromptRouterAwayBlockStandsOnlyOnceWritten: a block the hook could not
// write is not recorded as sent, so the next prompt carries it whole.
func TestPromptRouterAwayBlockStandsOnlyOnceWritten(t *testing.T) {
	for name, flags := range map[string][]string{"plain": nil, "--json": {"--json"}} {
		t.Run(name, func(t *testing.T) {
			root := awayCheckout(t)
			setAway(t)
			var se bytes.Buffer
			cmd := NewRootCommand()
			cmd.SetOut(closedWriter{})
			cmd.SetErr(&se)
			cmd.SetIn(strings.NewReader(awayPromptPayload("w1", root, "one")))
			cmd.SetArgs(append([]string{"hook", "prompt-router"}, flags...))
			if err := cmd.Execute(); err != nil {
				t.Fatalf("prompt-router: %v\n%s", err, se.String())
			}
			wantWholeBlock(t, "after a block that was not written", promptText(t, "w1", root, "two"))
			wantStandingLine(t, "after one that was", promptText(t, "w1", root, "three"))
		})
	}
}

// TestPromptRouterAwayBlockStandsOnlyOnceTheHookIsThrough: a host that ends
// the hook while its transcript step runs discards what it wrote, so until the
// step is over the block is not recorded as sent.
func TestPromptRouterAwayBlockStandsOnlyOnceTheHookIsThrough(t *testing.T) {
	root, _ := budgetCheckout(t)
	setBound(t, &promptTranscriptBound, time.Minute)
	release := make(chan struct{})
	var held atomic.Bool
	swapDrain(t, func(ctx context.Context, _, _ string, _ history.DrainBudget) (history.DrainResult, error) {
		if held.CompareAndSwap(false, true) {
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
		return history.DrainResult{}, nil
	})
	so := &firstWrite{wrote: make(chan struct{})}
	var se bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		runPrompt(t, root, so, &se)
	}()
	<-so.wrote
	// Time for a mark saved right after the write to reach the state.
	time.Sleep(500 * time.Millisecond)
	wantWholeBlock(t, "while the first prompt's hook still runs", promptText(t, "sess-budget", root, "two"))
	close(release)
	<-done
	wantStandingLine(t, "once a hook is through", promptText(t, "sess-budget", root, "three"))
}

// TestPromptRouterAwayBlockRefusedAtTheBackstop: the block the backstop brings
// round carries the same signature as the one before it, so a refused write of
// it leaves no mark, and the next prompt carries it whole.
func TestPromptRouterAwayBlockRefusedAtTheBackstop(t *testing.T) {
	root := awayCheckout(t)
	setAway(t)
	for n := 1; n <= 14; n++ {
		promptText(t, "w15", root, "hello")
	}
	var se bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(closedWriter{})
	cmd.SetErr(&se)
	cmd.SetIn(strings.NewReader(awayPromptPayload("w15", root, "fifteen")))
	cmd.SetArgs([]string{"hook", "prompt-router"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("prompt-router: %v\n%s", err, se.String())
	}
	wantWholeBlock(t, "after the backstop's block was not written", promptText(t, "w15", root, "sixteen"))
}
