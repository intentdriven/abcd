package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// The status line's prompts element at the verb (iss-2611300053442453): the
// approval prompts the hooks recorded for the checkout, waiting or refused
// within the window bare `abcd mode` lists, counted on the row, through the
// away store's own reader; nothing while there are none, nothing with the
// switch off, and nothing, with no error, over a record the store refuses.

// recordPrompts records n prompts with outcome in root's away store, at now
// less ago.
func recordPrompts(t *testing.T, root, outcome string, n int, ago time.Duration) {
	t.Helper()
	st := awayStore(t, root)
	for i := 0; i < n; i++ {
		if err := st.RecordPrompt(root, autonomy.Prompt{Session: "s-row", Tool: "Bash", Summary: "git push origin main",
			Reason: autonomy.PromptReasonAway, Outcome: outcome}, time.Now().Add(-ago)); err != nil {
			t.Fatal(err)
		}
	}
}

func statuslineRow(t *testing.T, root string) (string, string) {
	t.Helper()
	stdout, stderr, err := runSplit(t, payloadFor(root), "statusline")
	if err != nil {
		t.Fatalf("statusline: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "abcd-managed") {
		t.Fatalf("stdout = %q, want abcd's row", stdout)
	}
	return stdout, stderr
}

func TestStatuslineShowsNoPromptsAtZero(t *testing.T) {
	widenBudgets(t)
	root := awayCheckout(t)
	stdout, stderr := statuslineRow(t, root)
	if strings.Contains(stdout, "prompt") {
		t.Errorf("stdout = %q carries a prompts element with none recorded", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want nothing", stderr)
	}
}

func TestStatuslineCountsTheWaitingPrompts(t *testing.T) {
	widenBudgets(t)
	root := awayCheckout(t)
	recordPrompts(t, root, autonomy.PromptWaiting, 2, time.Hour)
	// One past the window bare `abcd mode` lists is not counted.
	recordPrompts(t, root, autonomy.PromptWaiting, 1, 2*promptsShownFor)
	stdout, stderr := statuslineRow(t, root)
	if !strings.Contains(stdout, " 2 prompts waited ") {
		t.Errorf("stdout = %q, want the two waiting prompts counted", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want nothing", stderr)
	}
}

func TestStatuslineCountsTheRefusedPrompts(t *testing.T) {
	widenBudgets(t)
	root := awayCheckout(t)
	recordPrompts(t, root, autonomy.PromptRefused, 1, time.Minute)
	stdout, _ := statuslineRow(t, root)
	if !strings.Contains(stdout, " 1 prompt refused ") {
		t.Errorf("stdout = %q, want the refused prompt counted", stdout)
	}

	recordPrompts(t, root, autonomy.PromptWaiting, 1, time.Minute)
	stdout, _ = statuslineRow(t, root)
	if !strings.Contains(stdout, " 1 prompt waited, 1 refused ") {
		t.Errorf("stdout = %q, want both counted", stdout)
	}
}

func TestStatuslinePromptsSwitchedOffSayNothing(t *testing.T) {
	widenBudgets(t)
	root := awayCheckout(t)
	recordPrompts(t, root, autonomy.PromptWaiting, 2, time.Hour)
	writeUserSettings(t, `{"schema_version":1,"elements":{"prompts":false}}`)
	stdout, stderr := statuslineRow(t, root)
	if strings.Contains(stdout, "prompt") {
		t.Errorf("stdout = %q carries the prompts element switched off", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want nothing", stderr)
	}
}

// TestStatuslineOverAnUnreadablePromptRecordShowsNothing: a record that does
// not parse, one another account can write and one over the store's cap each
// show nothing, exit 0, and the rest of the row renders; the refusal is said
// once on stderr, with no home path in it.
func TestStatuslineOverAnUnreadablePromptRecordShowsNothing(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, path string){
		"malformed": func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"writable by others": func(t *testing.T, path string) {
			if err := os.Chmod(path, 0o666); err != nil {
				t.Fatal(err)
			}
		},
		"oversize": func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte(strings.Repeat(" ", autonomy.MaxFileBytes+1)), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			widenBudgets(t)
			root := awayCheckout(t)
			recordPrompts(t, root, autonomy.PromptWaiting, 2, time.Hour)
			spoil(t, filepath.Join(awayStore(t, root).Dir(), autonomy.PromptsFile))
			stdout, stderr := statuslineRow(t, root)
			if strings.Contains(stdout, "prompt") {
				t.Errorf("stdout = %q counts prompts from a record the store refuses", stdout)
			}
			if strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, autonomy.PromptsFile) {
				t.Errorf("stderr = %q, want one note naming the refused record", stderr)
			}
			if home := os.Getenv("HOME"); strings.Contains(stderr, home) {
				t.Errorf("stderr = %q carries the home path", stderr)
			}
		})
	}
}
