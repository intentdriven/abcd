package gitutil_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestShownTreeNamesATreeUnderTheAccountHomeInTildeForm: a working tree under
// the home the account database names is shown relative to it, whatever HOME
// the process was given, and a tree outside it is shown as it is.
func TestShownTreeNamesATreeUnderTheAccountHomeInTildeForm(t *testing.T) {
	acct := t.TempDir()
	accountHomeIs(t, acct, nil)
	t.Setenv("HOME", filepath.Join(acct, "proj", "planted"))
	tree := filepath.Join(acct, "proj")
	if got := gitutil.ShownTree(tree); got != "~/proj" {
		t.Fatalf("ShownTree(%q) = %q, want ~/proj", tree, got)
	}
	outside := filepath.Join(t.TempDir(), "elsewhere")
	if got := gitutil.ShownTree(outside); got != outside {
		t.Fatalf("ShownTree(%q) = %q, want it unchanged", outside, got)
	}
}

// TestShownTreeIgnoresTheDeclinedHOME: with the account home known, a HOME set
// to a tree outside it does not make that tree read as "~", since "~" in the
// note means the account's home.
func TestShownTreeIgnoresTheDeclinedHOME(t *testing.T) {
	accountHomeIs(t, t.TempDir(), nil)
	tree := filepath.Join(t.TempDir(), "checkout")
	t.Setenv("HOME", tree)
	if got := gitutil.ShownTree(tree); got != tree {
		t.Fatalf("ShownTree(%q) = %q, want it shown as it is", tree, got)
	}
}

// TestShownTreeWithNoAccountHomeStillHidesHOME: when the account database
// names no home, the tree is still shown with HOME's own spellings redacted.
func TestShownTreeWithNoAccountHomeStillHidesHOME(t *testing.T) {
	accountHomeIs(t, "", errors.New("unknown userid"))
	home := t.TempDir()
	t.Setenv("HOME", home)
	tree := filepath.Join(home, "proj")
	if got := gitutil.ShownTree(tree); strings.Contains(got, home) {
		t.Fatalf("ShownTree(%q) = %q names the home", tree, got)
	}
}
