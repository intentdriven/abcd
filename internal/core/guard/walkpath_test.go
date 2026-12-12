package guard

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// realTemp is a fresh temporary directory spelt with every link resolved, so a walk
// from it follows only the links a test makes (on macOS the temporary directory sits
// under /var, itself a link, which would count as a hop).
func realTemp(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// TestKernelWalkFollowsARelativeLinkFromItsOwnDirectory: a relative target is read
// from the directory the link stands in, and a `..` after it steps up from where the
// target leads.
func TestKernelWalkFollowsARelativeLinkFromItsOwnDirectory(t *testing.T) {
	root := realTemp(t)
	mkLink(t, root, "a/rel", "../b", "a", "b/c")
	for in, want := range map[string]string{
		root + "/a/rel/x":       root + "/b/x",
		root + "/a/rel/c/../y":  root + "/b/y",
		root + "/a/rel/../y":    root + "/y",
		root + "/a/rel/../a/z/": root + "/a/z",
	} {
		got, ok := kernelWalk(in)
		if !ok || got != want {
			t.Errorf("kernelWalk(%s) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

// TestKernelWalkStopsPastTheKernelsLinkLimit: a chain of walkMaxHops links is
// followed to its end, and one link more is refused, as the kernel refuses it.
func TestKernelWalkStopsPastTheKernelsLinkLimit(t *testing.T) {
	chain := func(n int) string {
		root := realTemp(t)
		if err := os.Mkdir(root+"/end", 0o700); err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= n; i++ {
			target := "l" + strconv.Itoa(i+1)
			if i == n {
				target = "end"
			}
			mkLink(t, root, "l"+strconv.Itoa(i), target)
		}
		return root
	}
	root := chain(walkMaxHops)
	if got, ok := kernelWalk(root + "/l1/x"); !ok || got != root+"/end/x" {
		t.Errorf("a chain of %d links walked to %q, %v; want %q", walkMaxHops, got, ok, root+"/end/x")
	}
	root = chain(walkMaxHops + 1)
	if got, ok := kernelWalk(root + "/l1/x"); ok {
		t.Errorf("a chain of %d links walked to %q; want it refused", walkMaxHops+1, got)
	}
	if got, ok := kernelWalkOwn(root + "/l1/x"); ok {
		t.Errorf("kernelWalkOwn through %d links walked to %q; want it refused", walkMaxHops+1, got)
	}
}

// TestKernelWalkRefusesALinkLoop: links that lead to each other, or a link to itself,
// end in the hop limit, never in an endless walk.
func TestKernelWalkRefusesALinkLoop(t *testing.T) {
	root := realTemp(t)
	mkLink(t, root, "a", "b")
	mkLink(t, root, "b", root+"/a")
	mkLink(t, root, "self", "self")
	for _, p := range []string{root + "/a/x", root + "/b", root + "/self/x", root + "/self"} {
		if got, ok := kernelWalk(p); ok {
			t.Errorf("kernelWalk(%s) = %q; want a loop refused", p, got)
		}
	}
	if got, ok := kernelWalkOwn(root + "/self"); !ok || got != root+"/self" {
		t.Errorf("kernelWalkOwn(%s) = %q, %v; a command on the link itself does not follow it", root+"/self", got, ok)
	}
}

// TestKernelWalkStaysAtTheRootOnDotDot: a `..` at the root stays at the root, as the
// kernel's does.
func TestKernelWalkStaysAtTheRootOnDotDot(t *testing.T) {
	root := realTemp(t)
	sep := string(filepath.Separator)
	for in, want := range map[string]string{
		sep + "..":                       sep,
		sep + ".." + sep + ".." + sep:    sep,
		sep + "../.." + root + "/x":      root + "/x",
		root + strings.Repeat("/..", 64): sep,
	} {
		if got, ok := kernelWalk(in); !ok || got != want {
			t.Errorf("kernelWalk(%s) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

// TestKernelWalkOwnLeavesTheLastLinkUnfollowed: a command that acts on the link its
// operand names walks every component but the last, and walks the whole of an operand
// ending in a slash, "." or "..", which names a directory.
func TestKernelWalkOwnLeavesTheLastLinkUnfollowed(t *testing.T) {
	root := realTemp(t)
	mkLink(t, root, "a/l", root+"/b", "a", "b")
	mkLink(t, root, "m", root+"/a")
	for in, want := range map[string]string{
		root + "/a/l":      root + "/a/l",
		root + "/m/l":      root + "/a/l",
		root + "/a/l/":     root + "/b",
		root + "/a/l/.":    root + "/b",
		root + "/a/l/..":   root,
		root + "/m/l/../x": root + "/x",
		root + "/m/new":    root + "/a/new",
	} {
		if got, ok := kernelWalkOwn(in); !ok || got != want {
			t.Errorf("kernelWalkOwn(%s) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if got, ok := kernelWalk(root + "/m/l"); !ok || got != root+"/b" {
		t.Errorf("kernelWalk(%s) = %q, %v; want %q", root+"/m/l", got, ok, root+"/b")
	}
}

// TestSameFileNamedForAFileNotYetMade: two spellings of a file that does not exist
// yet name one file only when the name matches (folded where the filesystem folds)
// in one existing directory; a missing directory or one spelling that exists names
// two.
func TestSameFileNamedForAFileNotYetMade(t *testing.T) {
	root := realTemp(t)
	mkLink(t, root, "ld", root+"/d", "d", "e")
	if err := os.WriteFile(root+"/d/made", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		a, b       string
		fold, same bool
	}{
		{root + "/d/new", root + "/ld/new", false, true},
		{root + "/d/new", root + "/ld/NEW", true, true},
		{root + "/d/new", root + "/ld/NEW", false, false},
		{root + "/d/new", root + "/ld/other", false, false},
		{root + "/d/new", root + "/e/new", false, false},
		{root + "/gone/new", root + "/gone2/new", false, false},
		{root + "/d/made", root + "/e/made", false, false},
		{root + "/d/made", root + "/ld/made", false, true},
	} {
		if got := sameFileNamed(c.a, c.b, c.fold); got != c.same {
			t.Errorf("sameFileNamed(%s, %s, fold %v) = %v; want %v", c.a, c.b, c.fold, got, c.same)
		}
	}
}

// TestAPathHoldingANulIsRefused: a host that cut a path short at a NUL byte would
// write a different file from the one the guard judged whole, so a stage write whose
// path holds one is refused, and a removal operand holding one is judged as any path.
func TestAPathHoldingANulIsRefused(t *testing.T) {
	tree := t.TempDir()
	if err := os.MkdirAll(tree+"/.git", 0o700); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"/.git/config\x00/../../ok.txt", "/ok\x00.txt"} {
		if why := StageWriteRefusal([]string{tree}, nil, tree+rel); why == "" {
			t.Errorf("%q: a stage may write a path holding a NUL byte", rel)
		}
	}
	critical := func(p string) bool { return p == "/" || p == "/usr" }
	for _, op := range []string{"/usr\x00/../tmp", "a/usr\x00/../tmp"} {
		st := &shellState{dir: tree, dirOK: true}
		if crit, _ := criticalTarget(op, false, st, approveFacts{dir: tree}, critical, true); !crit {
			t.Errorf("%q: a removal operand holding a NUL byte was not judged critical", op)
		}
	}
}

// TestAGlobRemovalWithADotDotAfterItsWildcardIsNotApproved pins what keeps
// `rm -rf a/*/../usr` refused: criticalTarget judges only the directory before the
// first wildcard, so the refusal of every glob removal whose pattern holds a /
// (approveShellAt) is what stops it.
func TestAGlobRemovalWithADotDotAfterItsWildcardIsNotApproved(t *testing.T) {
	dir := t.TempDir() + "/repo"
	mkLink(t, dir, "a/up", "/", "a")
	for _, c := range []string{`rm -rf a/*/../usr`, `rm -rf a/*/..`, `rm -f a/u*/../x`} {
		if a := approveShell(clean(), NewFiles(dir), c); a.Allow {
			t.Errorf("%q was approved, though its wildcard can stand for a link out of the tree", c)
		}
	}
}
