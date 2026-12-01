package autonomy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// The record of every approval prompt for a shell command the PermissionRequest
// hook sees (iss-2612010917136757): one JSON line each, in the checkout's local
// tier, so the command shapes that still reach a person can be counted and the
// guard taught to refuse them first.

// readPermissionPrompts reads every line of the record in the checkout at root.
func readPermissionPrompts(t *testing.T, root string) []PermissionPrompt {
	t.Helper()
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []PermissionPrompt
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		dec := json.NewDecoder(strings.NewReader(sc.Text()))
		dec.DisallowUnknownFields()
		var p PermissionPrompt
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("line %q does not decode: %v", sc.Text(), err)
		}
		out = append(out, p)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestPermissionPromptRecordAppendsOneLineEach: each prompt is one line,
// appended, with its time in UTC, the session, the agent type, the decision
// and the command; the file is created readable by this account alone.
func TestPermissionPromptRecordAppendsOneLineEach(t *testing.T) {
	root, _ := managedCopy(t)
	at := time.Date(2026, 12, 1, 9, 13, 7, 500, time.FixedZone("x", 3600))
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Session: "s-1", AgentType: "general-purpose",
		Decision: PermissionDecisionNone, Command: "args=(${=cmd})\necho done"}, at); err != nil {
		t.Fatal(err)
	}
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Session: "s-2", Decision: PermissionDecisionDeny,
		Reason: PromptReasonAway, Command: "git status"}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	got := readPermissionPrompts(t, root)
	if len(got) != 2 {
		t.Fatalf("%d lines, want 2: %+v", len(got), got)
	}
	first := got[0]
	if first.Schema != PermissionPromptsSchema || !first.At.Equal(at.UTC().Truncate(time.Second)) || first.At.Location() != time.UTC ||
		first.Session != "s-1" || first.AgentType != "general-purpose" || first.Decision != PermissionDecisionNone ||
		first.Reason != "" || first.Command != "args=(${=cmd})\necho done" || first.Truncated {
		t.Errorf("first line = %+v", first)
	}
	if second := got[1]; second.Decision != PermissionDecisionDeny || second.Reason != PromptReasonAway || second.AgentType != "" ||
		second.Command != "git status" {
		t.Errorf("second line = %+v", second)
	}
	fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if mode := fi.Mode().Perm(); mode != 0o600 {
		t.Errorf("the record is %v, want 0600", mode)
	}
}

// TestPermissionPromptRecordRedactsTheCommand: a token in the command is
// sealed by the repository's redactor before any byte is written.
func TestPermissionPromptRecordRedactsTheCommand(t *testing.T) {
	root, _ := managedCopy(t)
	ghToken := "ghp_" + strings.Repeat("A1", 18)
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Decision: PermissionDecisionNone,
		Command: "git clone https://" + ghToken + "@github.com/o/r.git"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), ghToken) || strings.Contains(string(raw), "A1A1A1") {
		t.Fatalf("the record keeps the token: %s", raw)
	}
	if c := readPermissionPrompts(t, root)[0].Command; !strings.HasPrefix(c, "git clone ") {
		t.Errorf("command = %q, want the command with the token sealed", c)
	}
}

// TestPermissionPromptRecordTruncatesTheCommand: a command past 2,000
// characters keeps its first 2,000, never a split character, and says so.
func TestPermissionPromptRecordTruncatesTheCommand(t *testing.T) {
	root, _ := managedCopy(t)
	long := "echo " + strings.Repeat("é", 3000)
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Decision: PermissionDecisionNone, Command: long}, time.Now()); err != nil {
		t.Fatal(err)
	}
	p := readPermissionPrompts(t, root)[0]
	if n := utf8.RuneCountInString(p.Command); n != MaxPermissionPromptCommand || !p.Truncated ||
		!strings.HasPrefix(long, p.Command) || !utf8.ValidString(p.Command) {
		t.Errorf("command of %d characters, truncated %v; want the first %d whole characters, marked", n, p.Truncated, MaxPermissionPromptCommand)
	}
	short := strings.Repeat("x", MaxPermissionPromptCommand)
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Decision: PermissionDecisionNone, Command: short}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if p := readPermissionPrompts(t, root)[1]; p.Command != short || p.Truncated {
		t.Errorf("a command of exactly %d characters was cut: %d characters, truncated %v", MaxPermissionPromptCommand, len(p.Command), p.Truncated)
	}
}

// TestPermissionPromptRecordNeedsAPlainLocalTier: a checkout with no local
// tier, or one whose tier is a link, gets no record and no tier; a record
// that is not a plain file is never written through.
func TestPermissionPromptRecordNeedsAPlainLocalTier(t *testing.T) {
	p := PermissionPrompt{Decision: PermissionDecisionNone, Command: "ls"}
	bare := t.TempDir()
	if err := RecordPermissionPrompt(context.Background(), bare, p, time.Now()); !errors.Is(err, ErrNoLocalTier) {
		t.Errorf("no tier = %v, want ErrNoLocalTier", err)
	}
	if _, err := os.Lstat(filepath.Join(bare, ".abcd")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused record created .abcd/: %v", err)
	}

	linked := t.TempDir()
	elsewhere := t.TempDir()
	if err := os.MkdirAll(filepath.Join(linked, ".abcd"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(linked, ".abcd", ".work.local")); err != nil {
		t.Fatal(err)
	}
	if err := RecordPermissionPrompt(context.Background(), linked, p, time.Now()); !errors.Is(err, ErrNoLocalTier) {
		t.Errorf("a linked tier = %v, want ErrNoLocalTier", err)
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Errorf("a record was written through the linked tier: %v", entries)
	}

	root, _ := managedCopy(t)
	target := filepath.Join(t.TempDir(), "other.jsonl")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, filepath.FromSlash(PermissionPromptsRelPath))); err != nil {
		t.Fatal(err)
	}
	if err := RecordPermissionPrompt(context.Background(), root, p, time.Now()); err == nil {
		t.Error("a record that is a link was written through")
	}
	if raw, _ := os.ReadFile(target); len(raw) != 0 {
		t.Errorf("the link's target was written: %q", raw)
	}
}

// TestPermissionPromptRecordRefusesAnUnknownDecision: the decision and the
// reason are closed words, and a session id or agent type that is not plain
// text is not copied into the file.
func TestPermissionPromptRecordRefusesAnUnknownDecision(t *testing.T) {
	root, _ := managedCopy(t)
	for _, p := range []PermissionPrompt{
		{Decision: "allow", Command: "ls"},
		{Decision: "", Command: "ls"},
		{Decision: PermissionDecisionDeny, Reason: "bored", Command: "ls"},
	} {
		if err := RecordPermissionPrompt(context.Background(), root, p, time.Now()); !errors.Is(err, ErrPromptField) {
			t.Errorf("RecordPermissionPrompt(%+v) = %v, want ErrPromptField", p, err)
		}
	}
	if err := RecordPermissionPrompt(context.Background(), root, PermissionPrompt{Session: "../../etc", AgentType: "a\x1b[31mb\nc",
		Decision: PermissionDecisionNone, Command: "ls"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	p := readPermissionPrompts(t, root)[0]
	if p.Session != "" || strings.ContainsAny(p.AgentType, "\x1b\n") {
		t.Errorf("session %q, agent type %q: want no session and a sanitised agent type", p.Session, p.AgentType)
	}
}
