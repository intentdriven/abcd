package checklist_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// endingScan is a scanner augmenter whose run ends the caller's context.
type endingScan func()

func (endingScan) Available() error { return nil }

func (s endingScan) Scan(string, string) []scanner.Finding {
	s()
	return nil
}

// TestAReadTheTimeRanOutOnIsAnUnreadList: the time given ends after git has
// answered and while the files are being read, so a list is there and was not
// read.
func TestAReadTheTimeRanOutOnIsAnUnreadList(t *testing.T) {
	root := unmoved(t, sample())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return endingScan(cancel) }))
	got := checklist.ReadContext(ctx, root)
	if got.Source != checklist.FromNothing || !strings.Contains(got.Reason, "ran out before it was read") {
		t.Fatalf("a read cut off = %s %q", got.Source, got.Reason)
	}
	if !got.Unread {
		t.Errorf("a read cut off is not marked unread: %+v", got)
	}
}

// TestReadMarksACheckoutOrGitThatGaveNothing: where the checkout cannot be
// opened, or git cannot say whether the files are tracked, the list is unread.
func TestReadMarksACheckoutOrGitThatGaveNothing(t *testing.T) {
	// A .git folder holding nothing: repository-shaped, and git answers no
	// question about it.
	broken := t.TempDir()
	for _, dir := range []string{".git", checklist.TierRelPath} {
		if err := os.MkdirAll(filepath.Join(broken, filepath.FromSlash(dir)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct{ root, why string }{
		"the checkout not opened": {filepath.Join(t.TempDir(), "gone"), "could not be opened"},
		"git not answering":       {broken, "git could not say"},
	} {
		got := checklist.Read(c.root)
		if got.Source != checklist.FromNothing || !got.Unread || !strings.Contains(got.Reason, c.why) {
			t.Errorf("%s: %+v; want unread, saying %q", name, got, c.why)
		}
	}
}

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
