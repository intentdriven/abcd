package ahoy

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestAWorkingEntryThatCannotBeWrittenAgainIsSaid: setup removes a PATH entry
// to put another in its place and the write fails. Where the entry removed was
// one that ran, the report says it is gone and what to do; a dead link removed
// the same way is reported as a dead one.
func TestAWorkingEntryThatCannotBeWrittenAgainIsSaid(t *testing.T) {
	was := putEntryFile
	t.Cleanup(func() { putEntryFile = was })
	putEntryFile = func(string, []byte, fs.FileMode) error { return errors.New("no space left on device") }

	_, pluginRoot := setupHermetic(t)
	for _, tc := range []struct {
		name, dest string
		runs       bool
	}{
		{"a link that runs", pluginBinaryPath(pluginRoot), true},
		{"a dead link", filepath.Join(t.TempDir(), "gone", "abcd"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "abcd")
			if err := os.Symlink(tc.dest, target); err != nil {
				t.Fatal(err)
			}
			a := &applyCtx{cwd: t.TempDir(), det: DetectionResult{pluginRoot: pluginRoot}}
			a.installDevShim(target, binTargetOwnedSymlink)
			said := slices.ContainsFunc(a.needs, func(s ReportStep) bool {
				return strings.Contains(s.Why, displayPath(target)) && strings.Contains(s.Step, "abcd ahoy install")
			})
			if said != tc.runs {
				t.Errorf("the report asks for the entry to be put back: %v, want %v (%+v)", said, tc.runs, a.needs)
			}
			if dead := slices.Contains(a.writeKinds, writeEntryRemoved); dead == tc.runs {
				t.Errorf("reported as a dead link removed: %v, want %v", dead, !tc.runs)
			}
		})
	}
}
