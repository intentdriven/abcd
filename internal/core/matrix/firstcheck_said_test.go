package matrix

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// A commit an export cannot copy is one the check never ran on, and it is said
// to be that.
func TestAFrozenCommitThatCannotBeExportedIsSaidNotToHaveRunTheCheck(t *testing.T) {
	first, _ := firstChecked(t, func(r *gittest.Repo) {
		if err := os.Symlink("/etc/hosts", filepath.Join(r.Root(), "abs")); err != nil {
			t.Fatal(err)
		}
	}, "false")
	if first.Passed || !first.Unexported {
		t.Errorf("a commit with an absolute link = %+v; want it said that the check could not run", first)
	}
}

// A check that printed something of which nothing is shown says so: here one
// line longer than is held, so no whole line of it is left to screen.
func TestAFirstCheckWithNothingLeftToShowSaysSo(t *testing.T) {
	first, _ := firstChecked(t, nil, "sh", "-c", "head -c 300000 /dev/zero | tr '\\0' x; exit 1")
	if first.Passed || first.Unexported || first.Output != "" || !first.Withheld {
		t.Errorf("a check whose output is one line of 300000 bytes = passed %v, %d bytes shown, withheld %v",
			first.Passed, len(first.Output), first.Withheld)
	}
}
