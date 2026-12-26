package checklist_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// TestReadSaysWhetherAListWasNotRead: a list never written is not an unread one;
// a list that may exist and was not read says so.
func TestReadSaysWhetherAListWasNotRead(t *testing.T) {
	root := t.TempDir()
	if got := checklist.Read(root); got.Source != checklist.FromNothing || got.Unread {
		t.Errorf("no local tier: %+v", got)
	}
	tier := filepath.Join(root, filepath.FromSlash(checklist.TierRelPath))
	if err := os.MkdirAll(tier, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := checklist.Read(root); got.Source != checklist.FromNothing || got.Unread {
		t.Errorf("neither file: %+v", got)
	}
	file := filepath.Join(root, filepath.FromSlash(checklist.FileRelPath))
	if err := os.WriteFile(file, []byte(`{"unknown_key":1}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := checklist.Read(root); got.Source != checklist.FromNothing || !got.Unread {
		t.Errorf("a list that does not decode: %+v", got)
	}

	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, ".abcd"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, filepath.FromSlash(checklist.TierRelPath)), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := checklist.Read(other); got.Source != checklist.FromNothing || !got.Unread {
		t.Errorf("a tier that is not a directory: %+v", got)
	}
}
