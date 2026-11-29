package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// promptStore is a managed checkout's away store under a HOME the test owns,
// with the checkout's root and that home.
func promptStore(t *testing.T) (Store, string, string) {
	t.Helper()
	root, home := managedCopy(t)
	_, st, err := Resolve(root, Options{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	return st, root, home
}

func mustRecord(t *testing.T, st Store, root string, p Prompt, at time.Time) {
	t.Helper()
	if err := st.RecordPrompt(root, p, at); err != nil {
		t.Fatal(err)
	}
}

func mustPrompts(t *testing.T, st Store) []Prompt {
	t.Helper()
	got, err := st.Prompts()
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// A refused prompt and a waiting one are kept in the away store's folder,
// owner-only, and read back newest first with every field the listing names.
func TestRecordPromptKeepsEachPromptNewestFirst(t *testing.T) {
	st, root, _ := promptStore(t)
	t0 := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-one", Tool: "Bash", Summary: "git status",
		Reason: PromptReasonAway, Outcome: PromptRefused}, t0)
	mustRecord(t, st, root, Prompt{Session: "s-two", Summary: "Claude needs your permission to use Bash",
		Reason: PromptReasonUnattended, Outcome: PromptWaiting}, t0.Add(time.Hour))
	got := mustPrompts(t, st)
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
	st, root, home := promptStore(t)
	cmd := "cat " + filepath.Join(home, "notes.txt") + " \x1b[31m https://user:sekrit@example.com/x " +
		strings.Repeat("a", 400) + "\nSECOND-LINE-BODY"
	mustRecord(t, st, root, Prompt{Session: "bad id/../x", Tool: "Bash", Summary: cmd,
		Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
	got := mustPrompts(t, st)
	if len(got) != 1 {
		t.Fatalf("prompts = %+v", got)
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

// A credential on the command's first line is scrubbed before it is stored:
// an Authorization header's value, a token assigned ahead of the command,
// and a password flag's value. The rest of the line stays readable, and the
// file holds none of the values.
func TestRecordPromptScrubsCredentials(t *testing.T) {
	bearer := "opaque" + strings.Repeat("Z9x", 14)
	ghToken := "ghp_" + strings.Repeat("A1", 18)
	password := "hunter2" + "-correct-horse"
	for _, tc := range []struct {
		name, cmd, secret, keep string
	}{
		{"authorization header", `curl -sS -H "Authorization: Bearer ` + bearer + `" https://api.example.com/v1/me`, bearer, "api.example.com/v1/me"},
		{"token assignment", "GITHUB_TOKEN=" + ghToken + " gh api user", ghToken, "gh api user"},
		{"password flag", "mysql --password=" + password + " -u root shop", password, "-u root shop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, root, _ := promptStore(t)
			mustRecord(t, st, root, Prompt{Session: "s-cred", Tool: "Bash", Summary: tc.cmd,
				Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
			got := mustPrompts(t, st)
			if len(got) != 1 {
				t.Fatalf("prompts = %+v", got)
			}
			if strings.Contains(got[0].Summary, tc.secret) {
				t.Errorf("the summary keeps the credential: %q", got[0].Summary)
			}
			if !strings.Contains(got[0].Summary, tc.keep) {
				t.Errorf("the summary lost the rest of the line (%q): %q", tc.keep, got[0].Summary)
			}
			raw, err := st.ReadFile(PromptsFile)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), tc.secret) {
				t.Errorf("the file keeps the credential:\n%s", raw)
			}
		})
	}
}

// Scrubbing builds the repository's redactor once per prompt: it stays well
// inside the hook's 10-second budget, and the mean is logged.
func TestPromptSummaryStaysInsideTheHookBudget(t *testing.T) {
	_, root, home := promptStore(t)
	const n = 10
	start := time.Now()
	for range n {
		promptSummary(root, "GITHUB_TOKEN=x curl -H 'Authorization: Bearer y' https://example.com", home)
	}
	mean := time.Since(start) / n
	t.Logf("promptSummary: mean %s over %d calls", mean, n)
	if mean > 2*time.Second {
		t.Errorf("promptSummary takes %s a call, past a fifth of the hook's 10-second timeout", mean)
	}
}

// A cut lands on a rune boundary: multi-byte text past the cap is cut whole
// runes short, never mid-rune.
func TestRecordPromptCutsOnARuneBoundary(t *testing.T) {
	st, root, _ := promptStore(t)
	// One byte first, so a plain byte cut at the even cap splits a rune.
	text := "x" + strings.Repeat("é", 200)
	mustRecord(t, st, root, Prompt{Summary: text, Reason: PromptReasonAway, Outcome: PromptRefused}, time.Now())
	s := mustPrompts(t, st)[0].Summary
	body := strings.TrimSuffix(s, "…")
	if !utf8.ValidString(s) || body == s || len(body) > MaxPromptSummary || !strings.HasPrefix(text, body) {
		t.Errorf("summary %q (%d bytes) is not a whole-rune prefix within %d bytes marked as cut", s, len(s), MaxPromptSummary)
	}
}

// The file keeps the newest MaxPrompts entries.
func TestRecordPromptKeepsTheNewestMaxPrompts(t *testing.T) {
	st, root, _ := promptStore(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	for i := range MaxPrompts + 5 {
		mustRecord(t, st, root, Prompt{Session: "s-new", Summary: "step", Reason: PromptReasonAway, Outcome: PromptRefused},
			now.Add(time.Duration(i)*time.Minute))
	}
	got := mustPrompts(t, st)
	if len(got) != MaxPrompts {
		t.Fatalf("kept %d, want %d", len(got), MaxPrompts)
	}
	if want := now.Add(time.Duration(MaxPrompts+4) * time.Minute); !got[0].At.Equal(want) {
		t.Errorf("newest at %v, want %v", got[0].At, want)
	}
}

// An entry older than PromptKeep is let go at the next write, with far fewer
// than MaxPrompts entries, so the count cap plays no part.
func TestRecordPromptLetsGoOfEntriesPastPromptKeep(t *testing.T) {
	st, root, _ := promptStore(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-old", Summary: "old", Reason: PromptReasonAway, Outcome: PromptRefused},
		now.Add(-PromptKeep-time.Hour))
	mustRecord(t, st, root, Prompt{Session: "s-new", Summary: "new", Reason: PromptReasonAway, Outcome: PromptRefused}, now)
	got := mustPrompts(t, st)
	if len(got) != 1 || got[0].Session != "s-new" {
		t.Errorf("kept %+v, want only the new entry", got)
	}
}

// A waiting prompt from a session whose refusal was recorded within
// PromptEchoWindow is the host's notice of the prompt abcd already refused:
// it is not recorded. Another session's, or one past the window, is.
func TestRecordPromptSkipsTheWaitingEchoOfARefusal(t *testing.T) {
	st, root, _ := promptStore(t)
	t0 := time.Date(2026, 11, 29, 3, 17, 0, 0, time.UTC)
	mustRecord(t, st, root, Prompt{Session: "s-one", Tool: "Bash", Summary: "rm -rf build",
		Reason: PromptReasonAway, Outcome: PromptRefused}, t0)
	waiting := func(session string) Prompt {
		return Prompt{Session: session, Summary: "Claude needs your permission to use Bash",
			Reason: PromptReasonAway, Outcome: PromptWaiting}
	}
	count := func(session, outcome string) int {
		n := 0
		for _, p := range mustPrompts(t, st) {
			if p.Session == session && p.Outcome == outcome {
				n++
			}
		}
		return n
	}
	mustRecord(t, st, root, waiting("s-one"), t0.Add(PromptEchoWindow-time.Second))
	if n := count("s-one", PromptWaiting); n != 0 {
		t.Fatalf("the echo within the window was recorded (%d waiting)", n)
	}
	mustRecord(t, st, root, waiting("s-two"), t0.Add(time.Second))
	if n := count("s-two", PromptWaiting); n != 1 {
		t.Fatalf("another session's waiting prompt: %d recorded, want 1", n)
	}
	mustRecord(t, st, root, waiting("s-one"), t0.Add(PromptEchoWindow+time.Second))
	if n := count("s-one", PromptWaiting); n != 1 {
		t.Fatalf("a waiting prompt past the window: %d recorded, want 1", n)
	}
}

// An outcome or reason outside the closed words is refused, with nothing
// written; an absent file reads as no prompts.
func TestRecordPromptRefusesAnUnknownOutcome(t *testing.T) {
	st, root, _ := promptStore(t)
	if got := mustPrompts(t, st); len(got) != 0 {
		t.Fatalf("absent file: %+v", got)
	}
	for _, p := range []Prompt{
		{Summary: "x", Reason: PromptReasonAway, Outcome: "granted"},
		{Summary: "x", Reason: "bored", Outcome: PromptRefused},
	} {
		if err := st.RecordPrompt(root, p, time.Now()); err == nil {
			t.Errorf("RecordPrompt(%+v) wrote", p)
		}
	}
	if _, err := os.Lstat(filepath.Join(st.Dir(), PromptsFile)); !os.IsNotExist(err) {
		t.Errorf("a refused prompt left the file: %v", err)
	}
}
