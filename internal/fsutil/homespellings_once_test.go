package fsutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// spellingsChildEnv makes TestHomeSpellingsResolvesACleanHomeOnce the child
	// that spells that home under go test's log.
	spellingsChildEnv = "ABCD_SPELLINGS_CHILD_HOME"
	spellingsBegins   = "ABCD_SPELLINGS_BEGINS"
	spellingsEnds     = "ABCD_SPELLINGS_ENDS"
)

// A home written as it cleans is one string, so it is resolved once
// (iss-2611070737220024); a home the cleaning changes is two, and each is
// resolved. Resolving a path looks its last part up once, on every platform,
// whatever links stand above it, so those lookups count the resolutions.
func TestHomeSpellingsResolvesACleanHomeOnce(t *testing.T) {
	if home := os.Getenv(spellingsChildEnv); home != "" {
		os.Getenv(spellingsBegins)
		HomeSpellings(home)
		os.Getenv(spellingsEnds)
		return
	}
	const leaf = "home-looked-up"
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, leaf), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, home string
		want       int
	}{
		{"as it cleans", base + "/" + leaf, 1},
		{"doubled slash", base + "//" + leaf, 2},
		{"trailing slash", base + "/" + leaf + "/", 2},
	} {
		logfile := filepath.Join(t.TempDir(), "testlog.txt")
		cmd := exec.Command(os.Args[0], "-test.run=^TestHomeSpellingsResolvesACleanHomeOnce$", "-test.timeout=2m0s", "-test.testlogfile="+logfile)
		cmd.Env = append(os.Environ(), spellingsChildEnv+"="+tc.home)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: the child: %v\n%s", tc.name, err, out)
		}
		data, err := os.ReadFile(logfile)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		from, to := slices.Index(lines, "getenv "+spellingsBegins), slices.Index(lines, "getenv "+spellingsEnds)
		if from < 0 || to < from {
			t.Fatalf("%s: the child's test log does not mark the call:\n%s", tc.name, data)
		}
		got := 0
		for _, l := range lines[from+1 : to] {
			if strings.HasPrefix(l, "stat ") && strings.HasSuffix(l, "/"+leaf) {
				got++
			}
		}
		if got != tc.want {
			t.Errorf("%s: the home was resolved %d times, want %d:\n%s", tc.name, got, tc.want, strings.Join(lines[from+1:to], "\n"))
		}
	}
}

// The spellings of a home behind a link, written as it cleans: as written, then
// resolved, each once.
func TestHomeSpellingsOfACleanHomeBehindALink(t *testing.T) {
	restore := dataVolumeFirmlink
	t.Cleanup(func() { dataVolumeFirmlink = restore })
	dataVolumeFirmlink = false
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "real", "home"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "real"), filepath.Join(base, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(base, "real", "home"))
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(base, "link", "home")
	if got, want := HomeSpellings(home), []string{home, resolved}; !slices.Equal(got, want) {
		t.Errorf("HomeSpellings(%q) = %q, want %q", home, got, want)
	}
}
