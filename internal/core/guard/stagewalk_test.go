package guard

import (
	"os"
	"testing"
)

// mkLink makes the directories under root a test names and a link at root+"/"+at to
// target. Paths here are joined as strings, never with filepath.Join, which cleans
// away the very `..` after a link these tests are about.
func mkLink(t *testing.T, root, at, target string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(root+"/"+d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(target, root+"/"+at); err != nil {
		t.Fatal(err)
	}
}

// TestAStageWriteIsJudgedWhereTheKernelWalksIt: a `..` after a link steps up from
// where the link leads, not from the name spelt before it, so a path the collapsed
// form places inside the tree is refused where the kernel's walk leaves it, lands on
// a protected name or a gate file, or names a different file; a write under a linked
// folder, which only differs as text, stays open (iss-2612090408201257).
func TestAStageWriteIsJudgedWhereTheKernelWalksIt(t *testing.T) {
	tree := t.TempDir()
	mkLink(t, tree, "a/b/c/l", tree, "a/b/c")
	mkLink(t, tree, "d/hooks", tree+"/.husky/hooks", "d", ".husky/hooks")
	mkLink(t, tree, "d/flows", tree+"/.github/workflows", ".github/workflows")
	mkLink(t, tree, "d/real", tree+"/real", "real")
	for _, rel := range []string{
		"/a/b/c/l/../../../../x", // the walk climbs above the tree
		"/d/hooks/../pre-push",   // lands in .husky
		"/d/flows/../ci.yml",     // lands in .github
		"/d/real/../x",           // both inside, but collapsed d/x and walked x are two files
		"/a/b/c/l/../../x/../y",  // the walk leaves, then names y outside
	} {
		if why := StageWriteRefusal([]string{tree}, nil, tree+rel); why == "" {
			t.Errorf("%s: a stage may write it, though the kernel walks it elsewhere", rel)
		}
	}
	for _, rel := range []string{
		"/d/real/x",         // a linked folder: the two forms name the same file
		"/d/./x",            // no link: the forms agree
		"/real/../d/x",      // no link before the `..`
		"/a/b/c/l/a/y",      // through the link back into the tree
		"/d/real/../real/x", // spelt apart, but both forms land on real/x
	} {
		if why := StageWriteRefusal([]string{tree}, nil, tree+rel); why != "" {
			t.Errorf("%s is refused: %s", rel, why)
		}
	}
}

// TestARemovalIsJudgedWhereTheKernelWalksIt: an operand whose `..` follows a link is
// judged where the kernel's walk takes it, as well as collapsed: by the link's own
// directory for a command that acts on the link, whole otherwise, and by the
// directory a glob lists.
func TestARemovalIsJudgedWhereTheKernelWalksIt(t *testing.T) {
	root := t.TempDir()
	dir := root + "/repo"
	mkLink(t, dir, "a/up", "/", "a")
	mkLink(t, dir, "a/sub", dir+"/sub", "sub")
	critical := func(p string) bool { return p == "/" || p == "/usr" }
	st := &shellState{dir: dir, dirOK: true}
	for _, c := range []struct {
		op               string
		globbed, ownLink bool
	}{
		{"a/up/../usr", false, true},
		{"a/up/../usr/", false, false},
		{dir + "/a/up/../usr", false, true},
		{"a/up/../u*", true, false},
	} {
		if crit, _ := criticalTarget(c.op, c.globbed, st, approveFacts{dir: dir}, critical, c.ownLink); !crit {
			t.Errorf("%s: not judged critical, though the kernel walks it to /usr", c.op)
		}
	}
	if crit, _ := criticalTarget("a/sub/../build", false, st, approveFacts{dir: dir}, critical, true); crit {
		t.Error("a/sub/../build, which the kernel walks inside the tree, was judged critical")
	}
	for _, c := range []string{`rm -rf a/up/../usr`, `rm -rf a/up/../usr/`, `rm -rf ` + dir + `/a/up/../usr`} {
		if a := approveShell(clean(), NewFiles(dir), c); a.Allow {
			t.Errorf("%q was approved, though the kernel walks it to /usr", c)
		}
	}
	if a := approveShell(clean(), NewFiles(dir), `rm -rf a/sub/../build`); !a.Allow {
		t.Errorf("a removal inside the tree was refused (%s): %s", a.EntryID, a.Reason)
	}
}
