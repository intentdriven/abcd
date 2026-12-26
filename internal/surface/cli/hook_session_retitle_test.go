package cli

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// hook_session_retitle_test.go — a title abcd set follows the version of the
// abcd running (iss-2612250929519312), through the real prompt hook.

// pinSuffix makes the title's version suffix read as suffix.
func pinSuffix(t *testing.T, suffix string) {
	t.Helper()
	prev := sessionTitleSuffix
	sessionTitleSuffix = func(context.Context, string) string { return suffix }
	t.Cleanup(func() { sessionTitleSuffix = prev })
}

// setTitle is the title the prompt hook's output sets, "" when it sets none.
func setTitle(t *testing.T, stdout string) string {
	t.Helper()
	if !strings.Contains(stdout, `"sessionTitle"`) {
		return ""
	}
	return decodeTitled(t, stdout).HookSpecificOutput.SessionTitle
}

// registerBytes is the machine register as it stands.
func registerBytes(t *testing.T, f *nameFixture) string {
	t.Helper()
	b, err := os.ReadFile(abcdhome.Path(f.home, "sessions", "names.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// unnamedPrompt is what the prompt hook prints when naming does not run.
func unnamedPrompt(t *testing.T, payload string) string {
	t.Helper()
	prev := sessionNameMachine
	sessionNameMachine = func() (sessionname.Machine, bool) { return sessionname.Machine{}, false }
	defer func() { sessionNameMachine = prev }()
	out, _ := runHook(t, payload, "hook", "prompt-router")
	return out
}

// TestAResumedSessionsTitleTakesTheVersionNowRunning is the case the issue
// records: a session titled under an older release is restarted onto the
// newest, its next prompt sets the title again with the same name, and the
// prompt after that sets none.
func TestAResumedSessionsTitleTakesTheVersionNowRunning(t *testing.T) {
	f := realTitleFixture(t)
	old := copiesFixture(t, f.cwd, "0.19.0", "0.19.2")
	setHookPluginRoot(t, old)
	runRelease(t, old, "v0.19.0")
	title := firstTitle(t, f, "s1")
	if title != "Alice (v0.19.0, outdated)" {
		t.Fatalf("the first prompt set %q, want Alice (v0.19.0, outdated)", title)
	}

	root := copiesFixture(t, f.cwd, "0.19.2", "0.19.2")
	setHookPluginRoot(t, root)
	runRelease(t, root, "v0.19.2")
	start, _, _ := runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "resume", "session_title": title}), "hook", "session-start")
	if strings.Contains(start, "sessionTitle") {
		t.Fatalf("session start set a title: %q", start)
	}
	before := registerBytes(t, f)
	out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", title), "hook", "prompt-router")
	got := decodeTitled(t, out).HookSpecificOutput
	if got.SessionTitle != "Alice (v0.19.2)" || strings.Contains(got.AdditionalContext, "abcd session name:") {
		t.Fatalf("the prompt set %q with context %q, want Alice (v0.19.2) and no notice", got.SessionTitle, got.AdditionalContext)
	}
	if after := registerBytes(t, f); after != before {
		t.Fatalf("setting the title again wrote the register:\n%s\nwas:\n%s", after, before)
	}

	payload := promptJSON(t, "s1", f.cwd, "paint a landscape", got.SessionTitle)
	want := unnamedPrompt(t, payload)
	if again, _ := runHook(t, payload, "hook", "prompt-router"); again != want {
		t.Fatalf("a current title changed stdout: %q, want %q", again, want)
	}
}

// TestATitleIsSetAgainOnlyWhenItIsAbcdsAndItsVersionDiffers: only the
// register's name followed by another version is set again.
func TestATitleIsSetAgainOnlyWhenItIsAbcdsAndItsVersionDiffers(t *testing.T) {
	f := newNameFixture(t)
	pinSuffix(t, " (v0.19.2)")
	if got := firstTitle(t, f, "s1"); got != "Alice (v0.19.2)" {
		t.Fatalf("the first prompt set %q", got)
	}
	before := registerBytes(t, f)
	for _, c := range []struct{ name, title, agent, want string }{
		{"an older release", "Alice (v0.19.0, outdated)", "", "Alice (v0.19.2)"},
		{"a build from source", "Alice (dev 4360bef39482)", "", "Alice (v0.19.2)"},
		{"the version running", "Alice (v0.19.2)", "", ""},
		{"no version", "Alice", "", ""},
		{"a name of the person's", "Zed", "", ""},
		{"a name of the person's with a version", "Zed (v0.19.0)", "", ""},
		{"another spacing", "Alice  (v0.19.0)", "", ""},
		{"a sub-agent's prompt", "Alice (v0.19.0)", "ag-1", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := map[string]string{"session_id": "s1", "cwd": f.cwd, "prompt": "paint a landscape",
				"hook_event_name": "UserPromptSubmit", "session_title": c.title}
			if c.agent != "" {
				m["agent_id"] = c.agent
			}
			payload, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			out, stderr := runHook(t, string(payload), "hook", "prompt-router")
			if got := setTitle(t, out); got != c.want || strings.Contains(out, "abcd session name:") {
				t.Fatalf("on host title %q the prompt set %q, want %q: %q\n%s", c.title, got, c.want, out, stderr)
			}
		})
	}
	if after := registerBytes(t, f); after != before {
		t.Fatalf("the register was written:\n%s\nwas:\n%s", after, before)
	}
}

// TestTheTitleStaysWhenTheCheckNamesNoVersion: a read that is cut short, names
// no version or does not return leaves the title, and the hook does not wait
// past its limit.
func TestTheTitleStaysWhenTheCheckNamesNoVersion(t *testing.T) {
	release := make(chan struct{})
	for _, c := range []struct {
		name   string
		budget time.Duration
		read   func(context.Context) string
	}{
		{"no version", time.Minute, func(context.Context) string { return "" }},
		{"a read cut short", 20 * time.Millisecond, func(ctx context.Context) string {
			<-ctx.Done()
			return " (v0.1.0)"
		}},
		{"a read that never comes back", 20 * time.Millisecond, func(context.Context) string {
			<-release
			return " (v0.1.0)"
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newNameFixture(t)
			pinSuffix(t, " (v0.19.2)")
			firstTitle(t, f, "s1")
			prev, budget := sessionTitleSuffix, sessionRetitleBudget
			asked := make(chan struct{}, 1)
			sessionTitleSuffix = func(ctx context.Context, _ string) string {
				asked <- struct{}{}
				return c.read(ctx)
			}
			sessionRetitleBudget = c.budget
			// A hook that waits for the read is let go in the end, and fails
			// below on the title it then sets.
			var held *time.Timer
			if c.name == "a read that never comes back" {
				held = time.AfterFunc(30*time.Second, func() { close(release) })
			}
			t.Cleanup(func() {
				sessionTitleSuffix, sessionRetitleBudget = prev, budget
				if held != nil && held.Stop() {
					close(release)
				}
			})
			out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice (v0.19.0)"), "hook", "prompt-router")
			if got := setTitle(t, out); got != "" {
				t.Fatalf("the prompt set %q, want the title left", got)
			}
			select {
			case <-asked:
			case <-time.After(10 * time.Second):
				t.Fatal("the version was never checked")
			}
		})
	}
}

// TestNoTitleIsSetAgainWhenTheHoldFailed: a prompt that could not write the
// register changes nothing, the version in the title included.
func TestNoTitleIsSetAgainWhenTheHoldFailed(t *testing.T) {
	f := newNameFixture(t)
	pinSuffix(t, " (v0.19.2)")
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	dir := abcdhome.Path(f.home, "sessions")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	out, stderr := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice (v0.19.0)"), "hook", "prompt-router")
	if got := setTitle(t, out); got != "" || !strings.Contains(stderr, "abcd session name:") {
		t.Fatalf("the prompt set %q with stderr %q, want the title left and the failure named", got, stderr)
	}
}
