package lifeboat

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmbarkPassesOverFinderMetadata: a lifeboat a macOS file manager has shown
// still verifies, and its .DS_Store files reach neither the plan, the report nor
// the target (iss-2612231331463721).
func TestEmbarkPassesOverFinderMetadata(t *testing.T) {
	lb := packSource(t, packFixture(t))
	for _, rel := range []string{".DS_Store", "docs/.DS_Store", "docs/adrs/.DS_Store"} {
		putFile(t, lb, rel, "finder\n")
	}
	target := t.TempDir()

	plan, err := EmbarkProbe(lb, target)
	if err != nil {
		t.Fatalf("EmbarkProbe: %v", err)
	}
	for _, p := range plan.Planned {
		if path.Base(p.LifeboatPath) == ".DS_Store" {
			t.Errorf("planned to write %s", p.LifeboatPath)
		}
	}
	for _, i := range plan.Ignored {
		if path.Base(i.LifeboatPath) == ".DS_Store" {
			t.Errorf("reported %s", i.LifeboatPath)
		}
	}
	if _, err := EmbarkFrom(lb, target); err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	for p := range dirState(t, target) {
		if path.Base(p) == ".DS_Store" {
			t.Errorf("the target got %s", p)
		}
	}
}

// TestEmbarkStillRefusesEveryOtherUnsealedFile: the one name left out is that
// name, as a regular file. Anything else the manifest does not list is refused.
func TestEmbarkStillRefusesEveryOtherUnsealedFile(t *testing.T) {
	for _, rel := range []string{
		"notes.txt", ".hidden", "._coverage.md", "Thumbs.db",
		".DS_Store.bak", "docs/adrs/x.DS_Store", ".DS_Store/inside.md",
	} {
		t.Run(rel, func(t *testing.T) {
			lb := packSource(t, packFixture(t))
			putFile(t, lb, rel, "added\n")
			_, err := EmbarkProbe(lb, t.TempDir())
			if err == nil || !strings.Contains(err.Error(), "manifest verification failed") {
				t.Errorf("want the manifest refusal, got: %v", err)
			}
		})
	}
	t.Run("a link of that name", func(t *testing.T) {
		lb := packSource(t, packFixture(t))
		if err := os.Symlink(t.TempDir(), filepath.Join(lb, ".DS_Store")); err != nil {
			t.Skipf("cannot symlink: %v", err)
		}
		_, err := EmbarkProbe(lb, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "symlink") {
			t.Errorf("want the symlink refusal, got: %v", err)
		}
	})
}
