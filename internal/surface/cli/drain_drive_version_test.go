package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/vintage"
)

// The drive's headers name the abcd that runs from the binary's own build
// information (iss-2612111525367881): a release by its tag, a dogfood build
// by its store's commit, a checkout's build by its kind, a stamped build by
// its commit, and anything else as dev.
func TestTheDrivesBuildLabelNamesWhatRuns(t *testing.T) {
	none := func() (string, string, bool) { return "", "", false }
	unknown := func() vintage.Current { return vintage.Current{} }
	if got := buildLabel("v0.18.3", "", "/bin/abcd", none, unknown); got != "v0.18.3" {
		t.Errorf("a release reads %q", got)
	}
	home := t.TempDir()
	root, commit := strings.Repeat("9", 40), "3296db901d"+strings.Repeat("0", 30)
	store := abcdhome.Path(home, "dogfood", root)
	if err := os.MkdirAll(filepath.Join(store, commit), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{abcdhome.Path(home), abcdhome.Path(home, "dogfood"), store} {
		if err := os.Chmod(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(store, commit, dogfood.BinaryName)
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := buildLabel("dev", home, bin, none, unknown); got != "@3296db9 dogfood" {
		t.Errorf("a dogfood build no tip names reads %q", got)
	}
	elsewhere := func() (string, string, bool) { return "abcd", "/nowhere/abcd", true }
	if got := buildLabel("dev", home, "/nowhere/abcd", elsewhere, unknown); got != "checkout" {
		t.Errorf("a checkout's build whose tree cannot be read reads %q", got)
	}
	stamped := func() vintage.Current { return vintage.Current{Revision: commit, Known: true} }
	if got := buildLabel("dev", home, "/nowhere/abcd", none, stamped); got != "@3296db9" {
		t.Errorf("a stamped build reads %q", got)
	}
	if got := buildLabel("dev", home, "/nowhere/abcd", none, unknown); got != "dev" {
		t.Errorf("an unstamped build reads %q", got)
	}
}
