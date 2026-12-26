package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// A checklist never written stays that when the reason goes on to speak of
// kept files (iss-2612241040232726).
func TestChecklistNeverWrittenWithANoteOfKeptFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(checklist.TierRelPath)), 0o755); err != nil {
		t.Fatal(err)
	}
	record := `{"schema":"abcd/checklist-untold/v1","files":[],"older":true}`
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(checklist.UntoldRelPath)), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	res := checklist.Read(root)
	if res.Source != checklist.FromNothing || !res.Warn {
		t.Fatalf("Read = %+v, want nothing to show and a note", res)
	}
	got := strings.Join(summary.Render(checklistSummary(res, checklistLabNow), summary.Frame{Width: 52, Mode: term.Mono}), "\n")
	if strings.Contains(got, "No checklist to show") {
		t.Errorf("the summary calls it unread:\n%s", got)
	}
	if err := checklistNotFound("show", res); strings.Contains(err.Error(), "could not be read") {
		t.Errorf("a look-up calls it unread: %v", err)
	}
}
