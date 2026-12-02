package layered

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestMachineRootsNamesTheTreeInTildeForm: the note for a HOME declined
// because it lies inside a working tree names that tree relative to the
// account's own home, never by its full path.
func TestMachineRootsNamesTheTreeInTildeForm(t *testing.T) {
	acct := physical(t, t.TempDir())
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return acct, nil }))
	tree := filepath.Join(acct, "proj")
	rootsGitInit(t, tree)
	home := filepath.Join(tree, "planted")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	r, note := MachineRoots(home)
	if !r.HomeRefused {
		t.Fatalf("a HOME inside a working tree is declined: %+v", r)
	}
	if strings.Contains(note, acct) || !strings.Contains(note, "~/proj") {
		t.Fatalf("the note names the tree as ~/proj and not by its full path: %q", note)
	}
}
