package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// Bare `abcd mode` counts the recorded prompts by outcome, and `abcd mode
// --list` lists them, newest first: whether each was refused or is waiting,
// what it wanted, since when and which session; --json carries them under
// `prompts`.
func TestBareModeListsTheRecordedPrompts(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	st := awayStore(t, root)
	now := time.Now()
	if err := st.RecordPrompt(root, autonomy.Prompt{Session: "s-first", Tool: "Bash", Summary: "git push origin main",
		Reason: autonomy.PromptReasonAway, Outcome: autonomy.PromptRefused}, now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPrompt(root, autonomy.Prompt{Session: "s-second", Summary: "Claude needs your permission to use Write",
		Reason: autonomy.PromptReasonUnattended, Outcome: autonomy.PromptWaiting}, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPrompt(root, autonomy.Prompt{Session: "s-stale", Summary: "long ago",
		Reason: autonomy.PromptReasonAway, Outcome: autonomy.PromptRefused}, now.Add(-2*promptsShownFor)); err != nil {
		t.Fatal(err)
	}
	bare, stderr, err := runSplit(t, "", "mode")
	if err != nil {
		t.Fatalf("mode: %v\n%s", err, stderr)
	}
	for _, want := range []string{"\n  abcd mode\n\n  managed\n", "\n  2 prompts met nobody\n", "Waited for an answer", "Refused, agent went on", "Run abcd mode --list"} {
		if !strings.Contains(bare, want) {
			t.Errorf("bare mode misses %q:\n%s", want, bare)
		}
	}
	if strings.Contains(bare, "s-first") || strings.Contains(bare, "s-stale") {
		t.Errorf("bare mode lists a prompt, or one past the window:\n%s", bare)
	}
	stdout, stderr, err := runSplit(t, "", "mode", "--list")
	if err != nil {
		t.Fatalf("mode --list: %v\n%s", err, stderr)
	}
	if !strings.HasPrefix(stdout, "\n  abcd mode list\n\n") {
		t.Fatalf("mode --list does not open with its frame: %q", stdout)
	}
	second, first := strings.Index(stdout, "s-second"), strings.Index(stdout, "s-first")
	if second < 0 || first < 0 || second > first {
		t.Fatalf("the prompts are not listed newest first:\n%s", stdout)
	}
	if strings.Contains(stdout, "s-stale") {
		t.Errorf("a prompt past the window is listed:\n%s", stdout)
	}
	for _, want := range []string{
		"Refused · git push origin …", "Waiting · Claude needs your permission",
		now.Add(-time.Hour).Local().Format("15:04"),
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the listing misses %q:\n%s", want, stdout)
		}
	}
	so, _, err := runSplit(t, "", "mode", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		State   string `json:"state"`
		Prompts []struct {
			At      time.Time `json:"at"`
			Session string    `json:"session"`
			Summary string    `json:"summary"`
			Outcome string    `json:"outcome"`
			Reason  string    `json:"reason"`
		} `json:"prompts"`
	}
	if err := json.Unmarshal([]byte(so), &out); err != nil {
		t.Fatalf("--json: %v\n%s", err, so)
	}
	if len(out.Prompts) != 2 || out.Prompts[0].Session != "s-second" || out.Prompts[0].Outcome != "waiting" ||
		out.Prompts[1].Reason != "away" {
		t.Errorf("--json prompts = %+v", out.Prompts)
	}
}

// A waiting prompt kept with no message is listed by its tool, or as an
// approval prompt when no tool was named, never with an empty quote.
func TestPromptLineWithNoMessageKept(t *testing.T) {
	at := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	for tool, want := range map[string]string{"Edit": "an approval prompt for Edit", "": "an approval prompt"} {
		m := modePromptsSummary(modeOutput{Prompts: []autonomy.Prompt{{At: at, Session: "s-one", Tool: tool,
			Reason: autonomy.PromptReasonAway, Outcome: autonomy.PromptWaiting}}})
		if len(m.Body) != 1 || m.Body[0].Text != want || strings.Contains(m.Body[0].Text, `""`) {
			t.Errorf("tool %q: body %+v, want %q and no empty quote", tool, m.Body, want)
		}
	}
}
