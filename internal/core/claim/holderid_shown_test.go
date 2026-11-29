package claim

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestAHomeInsideAWorkingTreeNamesTheTreeInTildeForm: the refusal for a HOME
// inside a working tree that is not the account's own names that tree
// relative to the account's own home, never by its full path.
func TestAHomeInsideAWorkingTreeNamesTheTreeInTildeForm(t *testing.T) {
	acct, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return acct, nil }))
	tree := filepath.Join(acct, "proj")
	if err := os.MkdirAll(filepath.Join(tree, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(tree, "home")
	keepHolderID(t, home, "h_"+strings.Repeat("c", 32))

	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", home)
	_, err = p.reserve("iss-5", "a.go")
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("an act under a HOME inside a working tree = %v; want it refused", err)
	}
	if msg := err.Error(); strings.Contains(msg, acct) || !strings.Contains(msg, "~/proj") {
		t.Fatalf("the refusal names the tree as ~/proj and not by its full path: %q", msg)
	}
}
