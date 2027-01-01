package fence

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/localtier"
)

const modulePath = "github.com/intentdriven/abcd/"

// TestThePackageImportsNeitherTheRunnerNorTheLoop, directly or through another
// package, so both can import it.
func TestThePackageImportsNeitherTheRunnerNorTheLoop(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	seen := map[string]bool{}
	var walk func(pkg string)
	walk = func(pkg string) {
		if seen[pkg] {
			return
		}
		seen[pkg] = true
		names, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pkg), "*.go"))
		if err != nil || len(names) == 0 {
			t.Fatalf("%s: %v, %d files", pkg, err, len(names))
		}
		for _, n := range names {
			if strings.HasSuffix(n, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), n, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, im := range f.Imports {
				p, _ := strconv.Unquote(im.Path.Value)
				if rest, ok := strings.CutPrefix(p, modulePath); ok {
					walk(rest)
				}
			}
		}
	}
	walk("internal/core/fence")
	walk("internal/core/fence/fencetest")
	for _, not := range []string{"internal/core/runner", "internal/core/implement/loop"} {
		if seen[not] {
			t.Errorf("the package reaches %s", not)
		}
	}
	if !seen["internal/fsutil"] {
		t.Error("the walk followed no import")
	}
}

// TestNothingHereNamesAMechanism: no file of the package, and no field of a
// Policy, names a program that fences. The adapter is a package of its own,
// which is where that name belongs.
func TestNothingHereNamesAMechanism(t *testing.T) {
	const adapter = "srt"
	mechanism := regexp.MustCompile(`(?i)\b(srt|sandbox-runtime|sandbox-exec|seatbelt|bubblewrap|bwrap|landlock|landrun|nono|seccomp|nsjail|firejail)\b`)
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && p == adapter {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		src, err := os.ReadFile(p)
		if m := mechanism.Find(src); m != nil {
			t.Errorf("%s names %s", p, m)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for i, pt := 0, reflect.TypeFor[Policy](); i < pt.NumField(); i++ {
		fields = append(fields, pt.Field(i).Name)
	}
	if want := []string{"Write", "WriteDeny", "Read", "ReadDeny", "RunsTests", "ListenDeny", "OwnProcessesOnly", "Hosts", "LeftOut", "Folder", "Temp"}; !slices.Equal(fields, want) {
		t.Errorf("a Policy holds %q, not %q: every field is a thing each mechanism must keep", fields, want)
	}
}

// TestTheNamesHereAreTheirOwnersNames: the package spells a few names another
// package owns, since importing the owner would close a circle. Each is held to
// its owner's spelling.
func TestTheNamesHereAreTheirOwnersNames(t *testing.T) {
	for _, c := range []struct{ what, here, theirs string }{
		{"the private list", privateList, banlist.PrivateRelPath},
		{"the local tier", localTier, localtier.RelDir},
		{"the machine's rules", abcdhome.Rel(homeReads[0]), rules.UserRelPath},
		{"the trusted roots", abcdhome.Rel(homeReads[1]), rules.TrustedRootsRelPath},
	} {
		if c.here != c.theirs {
			t.Errorf("%s is %q here and %q where it is kept", c.what, c.here, c.theirs)
		}
	}
	// The runner's own are unexported, and it and the worktree store are to
	// import this package.
	src := ""
	for _, n := range []string{"runner/wall.go", "runner/profile.go", "ahoy/worktree/worktree.go"} {
		b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(n)))
		if err != nil {
			t.Fatal(err)
		}
		src += string(b)
	}
	find := func(re string) string {
		t.Helper()
		m := regexp.MustCompile(re).FindStringSubmatch(src)
		if m == nil {
			t.Fatalf("the runner holds nothing that reads %s", re)
		}
		return m[1]
	}
	if got := find(`stageHomesLeaf\s*= "([^"]+)"`); got != stageHomes {
		t.Errorf("the stage homes lie in %q, not %q", got, stageHomes)
	}
	if got := find(`var StoreRel = abcdhome\.Rel\("([^"]+)"\)`); got != worktrees {
		t.Errorf("the worktrees lie in %q, not %q", got, worktrees)
	}
	if got := find(`profilesLeaf\s*= "([^"]+)"`); got != profiles {
		t.Errorf("the profiles lie in %q, not %q", got, profiles)
	}
	held := []string{find(`wallSettingsName\s*= "([^"]+)"`)}
	for _, q := range strings.Split(find(`var wallLoaded = \[\]string\{([^}]+)\}`), ",") {
		name, err := strconv.Unquote(strings.TrimSpace(q))
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, name)
	}
	if !slices.Equal(held, profileHeld) {
		t.Errorf("a launch loads %q from its profile, and %q are refused for writes", held, profileHeld)
	}
}

// TestTheWallProofsDirectoryIsTheRunnersOwn: the repository the tests derive a
// wall proof in is made as the runner makes it.
func TestTheWallProofsDirectoryIsTheRunnersOwn(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "runner", "wall.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`base, err := wallProofRepository(dir)`,
		`gitutil.Run(dir, "init", "-q", "--template=", "--object-format=sha1")`,
		`claudeDir := filepath.Join(dir, ".claude")`,
	} {
		if !strings.Contains(string(src), line) {
			t.Errorf("the runner no longer holds %q, so yard.proof lays out another directory", line)
		}
	}
}

// TestTheEvidenceHoldsWhatTheMechanismWrites: what a mechanism lets every launch
// write beside the policy has a field, so the record of a launch can name it.
func TestTheEvidenceHoldsWhatTheMechanismWrites(t *testing.T) {
	if f, ok := reflect.TypeFor[Evidence]().FieldByName("OwnWrites"); !ok || f.Type != reflect.TypeFor[[]string]() {
		t.Error("Evidence has no list of the mechanism's own write paths")
	}
}
