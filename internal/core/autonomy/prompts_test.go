package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

func promptStore(t *testing.T) (Store, string) {
	t.Helper()
	root, home := managedCopy(t)
	_, st, err := Resolve(root, Options{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	return st, home
}

// A refused prompt and a waiting one are kept in the away store's folder,
// owner-only, and read back newest first with every field the listing names.
func TestRecordPromptKeepsEachPromptNewestFirst(t *testing.T) {
	st, _ := promptStore(t)
	t0 := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	if err := st.RecordPrompt(Prompt{Session: "s-one", Tool: "Bash", Summary: "git status",
		Reason: PromptReasonAway, Outcome: PromptRefused}, t0); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPrompt(Prompt{Session: "s-two", Summary: "Claude needs your permission to use Bash",
		Reason: PromptReasonUnattended, Outcome: PromptWaiting}, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := st.Prompts()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d prompts, want 2: %+v", len(got), got)
	}
	if got[0].Session != "s-two" || got[0].Outcome != PromptWaiting || got[0].Reason != PromptReasonUnattended ||
		!got[0].At.Equal(t0.Add(time.Hour)) || got[0].Tool != "" {
		t.Errorf("newest = %+v", got[0])
	}
	if got[1].Session != "s-one" || got[1].Tool != "Bash" || got[1].Summary != "git status" ||
		got[1].Outcome != PromptRefused || got[1].Reason != PromptReasonAway || !got[1].At.Equal(t0) {
		t.Errorf("oldest = %+v", got[1])
	}
	fi, err := os.Lstat(filepath.Join(st.Dir(), PromptsFile))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != abcdhome.FileMode {
		t.Errorf("%s mode = %v, want %v", PromptsFile, fi.Mode().Perm(), abcdhome.FileMode)
	}
}

// The summary is never the whole command: only its first line, the home
// redacted, control bytes masked, credentials in a URL taken out, and capped,
// marked as cut. A session id abcd would not key a file on is dropped.
func TestRecordPromptKeepsOnlyASanitisedSummary(t *testing.T) {
	st, home := promptStore(t)
	cmd := "cat " + filepath.Join(home, "notes.txt") + " \x1b[31m https://user:sekrit@example.com/x " +
		strings.Repeat("a", 400) + "\nSECOND-LINE-BODY"
	if err := st.RecordPrompt(Prompt{Session: "bad id/../x", Tool: "Bash", Summary: cmd,
		Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := st.Prompts()
	if err != nil || len(got) != 1 {
		t.Fatalf("prompts = %+v, %v", got, err)
	}
	s := got[0].Summary
	for _, bad := range []string{home, "\x1b", "sekrit", "SECOND-LINE-BODY"} {
		if strings.Contains(s, bad) {
			t.Errorf("summary keeps %q: %q", bad, s)
		}
	}
	if !strings.Contains(s, "~/notes.txt") {
		t.Errorf("summary lost the redacted path: %q", s)
	}
	if len(s) > MaxPromptSummary+len("…") || !strings.HasSuffix(s, "…") {
		t.Errorf("summary is %d bytes, want at most %d and marked as cut: %q", len(s), MaxPromptSummary, s)
	}
	if got[0].Session != "" {
		t.Errorf("an invalid session id was kept: %q", got[0].Session)
	}
	raw, err := st.ReadFile(PromptsFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SECOND-LINE-BODY") || strings.Contains(string(raw), "sekrit") {
		t.Errorf("the file keeps more than the summary:\n%s", raw)
	}
}

// The file keeps the newest MaxPrompts entries and lets go of any older than
// PromptKeep.
func TestRecordPromptKeepsTheNewestWithinItsBounds(t *testing.T) {
	st, _ := promptStore(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	if err := st.RecordPrompt(Prompt{Session: "s-old", Summary: "old", Reason: PromptReasonAway, Outcome: PromptRefused},
		now.Add(-PromptKeep-time.Hour)); err != nil {
		t.Fatal(err)
	}
	for i := range MaxPrompts + 5 {
		at := now.Add(time.Duration(i) * time.Minute)
		if err := st.RecordPrompt(Prompt{Session: "s-new", Summary: "step", Reason: PromptReasonAway, Outcome: PromptRefused}, at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.Prompts()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != MaxPrompts {
		t.Fatalf("kept %d, want %d", len(got), MaxPrompts)
	}
	if want := now.Add(time.Duration(MaxPrompts+4) * time.Minute); !got[0].At.Equal(want) {
		t.Errorf("newest at %v, want %v", got[0].At, want)
	}
	for _, p := range got {
		if p.Session == "s-old" {
			t.Errorf("an entry past PromptKeep was kept: %+v", p)
		}
	}
}

// An outcome or reason outside the closed words is refused, with nothing
// written; an absent file reads as no prompts.
func TestRecordPromptRefusesAnUnknownOutcome(t *testing.T) {
	st, _ := promptStore(t)
	if got, err := st.Prompts(); err != nil || len(got) != 0 {
		t.Fatalf("absent file: %+v, %v", got, err)
	}
	for _, p := range []Prompt{
		{Summary: "x", Reason: PromptReasonAway, Outcome: "granted"},
		{Summary: "x", Reason: "bored", Outcome: PromptRefused},
	} {
		if err := st.RecordPrompt(p, time.Now()); err == nil {
			t.Errorf("RecordPrompt(%+v) wrote", p)
		}
	}
	if _, err := os.Lstat(filepath.Join(st.Dir(), PromptsFile)); !os.IsNotExist(err) {
		t.Errorf("a refused prompt left the file: %v", err)
	}
}
