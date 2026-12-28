package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TempOutside moves the folders the test is yet to make out of home, where
// TMPDIR or GOTMPDIR lies below it. The tests that start a real sandbox call it
// before their first temporary folder: they have it refuse the person's home
// whole, so a stand-in made below that home would be refused whatever the test
// listed. It fails the test where elsewhere names no folder outside home.
func TempOutside(t *testing.T, home string, elsewhere func() (string, error)) {
	t.Helper()
	// As the system names it, in either letter case, as the usual macOS volume
	// holds names.
	spelt := func(path string) string {
		if end, err := filepath.EvalSymlinks(path); err == nil {
			path = end
		}
		return strings.ToLower(filepath.Clean(path)) + string(filepath.Separator)
	}
	top := spelt(home)
	below := func(dir string) bool { return dir != "" && strings.HasPrefix(spelt(dir), top) }
	if !below(os.TempDir()) && !below(os.Getenv("GOTMPDIR")) {
		return
	}
	dir, err := elsewhere()
	if err != nil || !filepath.IsAbs(dir) || below(dir) {
		t.Fatalf("the temporary folder lies below your home, and no folder outside it was found (%q, %v), so nothing is run", dir, err)
	}
	t.Setenv("TMPDIR", dir)
	t.Setenv("GOTMPDIR", dir)
}

// SystemTemp is the account's temporary folder as macOS names it, whatever
// TMPDIR says.
func SystemTemp() (string, error) {
	out, err := exec.Command("/usr/bin/getconf", "DARWIN_USER_TEMP_DIR").Output()
	return strings.TrimSpace(string(out)), err
}
