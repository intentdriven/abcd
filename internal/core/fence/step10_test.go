package fence

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAOneDirectoryLaunchWorksOnlyWhereAbcdMakesOne: a judge, a wall proof and
// a limit probe write the directory abcd makes below its fence folder, and no
// other.
func TestAOneDirectoryLaunchWorksOnlyWhereAbcdMakesOne(t *testing.T) {
	y := newYard(t)
	for _, at := range []string{y.dir(y.home, "elsewhere"), y.dir(filepath.Dir(y.home), "one"), y.dir(y.abcd, "fence/d/aaaaaaaa")} {
		l := y.alone(Judge)
		l.Dir, l.BriefDir, l.ReceiptDir = at, at, at
		y.refuse(l, "is not one abcd makes for this launch")
	}
	dir, err := NewWorkFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(dir)
	if err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("the work folder's mode is %v (%v)", fi.Mode(), err)
	}
	l := y.alone(Judge)
	l.Dir, l.BriefDir, l.ReceiptDir = dir, dir, dir
	if p := y.derive(l); !writes(p, dir) || writes(p, filepath.Dir(dir)) {
		t.Errorf("a judge in its work folder writes %q", p.Write)
	}
}

// TestNoLaunchWritesTheSharedTemporaryFolder: a tree that lies in the folder
// every program writes in is granted to no launch.
func TestNoLaunchWritesTheSharedTemporaryFolder(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Dir = y.dir(filepath.Dir(y.home), "outside")
	y.file("gitdir: "+filepath.Join(y.gitDir, "worktrees/run-1-lane-1")+"\n", l.Dir, ".git")
	y.refuse(l, "which every program of the machine writes in")
}

// TestAWalledLaunchReadsItsStagesShellFiles and writes neither.
func TestAWalledLaunchReadsItsStagesShellFiles(t *testing.T) {
	y := newYard(t)
	l := y.alone(Judge)
	l.Profile, l.StageHome = y.profile, y.stage
	p := y.derive(l)
	for _, n := range []string{"stage-env.sh", "gitconfig"} {
		at := filepath.Join(filepath.Dir(y.stage), n)
		if !reads(p, at) || writes(p, at) {
			t.Errorf("%s: read %v, written %v", n, reads(p, at), writes(p, at))
		}
	}
}
