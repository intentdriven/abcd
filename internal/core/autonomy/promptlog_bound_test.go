package autonomy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// fillPastCap writes a record of old lines, old-0 first, just past
// MaxPermissionPromptsBytes, and returns its path.
func fillPastCap(t *testing.T, root string, at time.Time) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(PermissionPromptsRelPath))
	var buf bytes.Buffer
	for n := 0; buf.Len() <= MaxPermissionPromptsBytes; n++ {
		line, err := json.Marshal(PermissionPrompt{Schema: PermissionPromptsSchema, At: at, Session: fmt.Sprintf("old-%d", n),
			Decision: PermissionDecisionNone, Command: "echo " + strings.Repeat("x", 900)})
		if err != nil {
			t.Fatal(err)
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestPermissionPromptRecordStaysUnderItsCap: a line that takes the record
// past MaxPermissionPromptsBytes cuts it back to its newest lines, the new one
// last, every line whole, and the file still readable by this account alone.
// The cut runs whatever the redaction did, so a record whose redaction ran
// out of time is cut too, its new line the command's length description.
func TestPermissionPromptRecordStaysUnderItsCap(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	expired, cancel := context.WithCancel(context.Background())
	cancel()
	for _, c := range []struct {
		name    string
		ctx     context.Context
		command string
	}{
		{"redacted", context.Background(), "git status"},
		{"redaction out of time", expired, termsafe.DescribeRefused("git status")},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, _ := managedCopy(t)
			path := fillPastCap(t, root, at)
			err := RecordPermissionPrompt(c.ctx, root, PermissionPrompt{Session: "s-new", Decision: PermissionDecisionNone,
				Command: "git status"}, at.Add(time.Hour))
			if err != nil && c.ctx.Err() == nil {
				t.Fatal(err)
			}
			fi, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if fi.Size() > MaxPermissionPromptsBytes {
				t.Fatalf("the record is %d bytes, over its cap of %d", fi.Size(), MaxPermissionPromptsBytes)
			}
			if fi.Mode().Perm() != 0o600 {
				t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
			}
			got := readPermissionPrompts(t, root)
			if len(got) < 2 {
				t.Fatalf("kept %d lines; the newest old lines are kept beside the new one", len(got))
			}
			if last := got[len(got)-1]; last.Session != "s-new" || last.Command != c.command {
				t.Errorf("the last line is %+v, want the new prompt with the command %q", last, c.command)
			}
			if got[0].Session == "old-0" {
				t.Error("the oldest line was kept; the record is cut from its oldest end")
			}
			var first int
			if _, err := fmt.Sscanf(got[0].Session, "old-%d", &first); err != nil {
				t.Fatalf("the first kept line is %q, not an old one", got[0].Session)
			}
			for i, p := range got[:len(got)-1] {
				if want := fmt.Sprintf("old-%d", first+i); p.Session != want {
					t.Fatalf("line %d is %q, want %q: the kept lines are the newest, in order", i, p.Session, want)
				}
			}
		})
	}
}
