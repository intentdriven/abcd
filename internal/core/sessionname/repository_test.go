package sessionname

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestLabelMakesAFolderNameSafeAndShort: other sessions read the title, so of a
// folder's name only letters, digits, dot, underscore and hyphen are carried,
// and no more than labelMax of them.
func TestLabelMakesAFolderNameSafeAndShort(t *testing.T) {
	for in, want := range map[string]string{
		"abcd":                             "abcd",
		"My Notes (old)":                   "My-Notes--old",
		"site.example_2":                   "site.example_2",
		".dotfiles":                        "dotfiles",
		"a-very-long-repository-name-here": "a-very-long-repository-n",
		"abcdefghijklmnopqrstuvw--x":       "abcdefghijklmnopqrstuvw",
		"line\nbreak":                      "line-break",
		"esc\x1b[31m":                      "esc--31m",
		"rtl\u202eeman":                    "rtl-eman",
		"--":                               "",
		"/":                                "",
		"":                                 "",
	} {
		got := Label(in)
		if got != want {
			t.Errorf("Label(%q) = %q, want %q", in, got, want)
		}
		if got == "" {
			continue
		}
		// What Label writes is what a title is read back by.
		if repository, name, ok := Split(Titled(got, "Alice", " (dev)")); !ok || repository != got || name != "Alice" {
			t.Errorf("the title of %q reads back as %q, %q, %v", in, repository, name, ok)
		}
	}
}

func TestRepositoryNamesTheMainCheckoutsFolder(t *testing.T) {
	made := gittest.NewRepo(t)
	root := filepath.Join(t.TempDir(), "alpha")
	if err := os.Rename(made.Root(), root); err != nil {
		t.Fatal(err)
	}
	repo := gittest.OpenRepo(t, root)
	repo.Commit("seed")
	lane := filepath.Join(t.TempDir(), "lane-seven")
	repo.Git("worktree", "add", "-q", lane)
	bare := filepath.Join(t.TempDir(), "beta.git")
	gittest.CloneBare(t, root, bare)
	ofBare := filepath.Join(t.TempDir(), "lane-eight")
	gittest.OpenRepo(t, bare).Git("worktree", "add", "-q", "--detach", ofBare)

	for name, c := range map[string]struct{ dir, want string }{
		"the main checkout":            {root, "alpha"},
		"its git folder":               {filepath.Join(root, ".git"), ""},
		"a linked worktree":            {lane, "alpha"},
		"a bare repository's worktree": {ofBare, ""},
		"a bare repository":            {bare, ""},
		"outside any repository":       {t.TempDir(), ""},
		"a folder that is not there":   {filepath.Join(root, "gone"), ""},
		"no folder":                    {"", ""},
	} {
		if got := Repository(context.Background(), c.dir); got != c.want {
			t.Errorf("%s: Repository = %q, want %q", name, got, c.want)
		}
	}
}
