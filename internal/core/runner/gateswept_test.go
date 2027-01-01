package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gateLeft makes a gate directory under tmp as a killed abcd leaves one: its
// owner lock there and free.
func gateLeft(t *testing.T, tmp, name string) string {
	t.Helper()
	dir := filepath.Join(tmp, gateDirPrefix+name)
	if err := os.MkdirAll(filepath.Join(dir, gateAskDir), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := ownGateDir(dir, os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	return dir
}

// victim is a folder that looks like a dead gate directory and holds a file.
func victim(t *testing.T) (dir, file string) {
	t.Helper()
	dir = gateLeft(t, t.TempDir(), "victim")
	file = filepath.Join(dir, gateAskDir, "kept")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, file
}

// swap moves the folder at dir away and puts a link to other in its place.
func swap(t *testing.T, dir, other string) {
	t.Helper()
	if err := os.Rename(dir, filepath.Join(t.TempDir(), "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, dir); err != nil {
		t.Fatal(err)
	}
}

// The next abcd removes a gate directory whose owner lock is free, and leaves
// one that is held, one with no lock and a folder of another name.
func TestADeadServersGateDirectoryIsSwept(t *testing.T) {
	tmp := t.TempDir()
	dead := gateLeft(t, tmp, "dead")
	sealed := filepath.Join(dead, gateAskDir, "sealed")
	if err := os.Mkdir(sealed, 0); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(tmp, gateDirPrefix+"live")
	bare := filepath.Join(tmp, gateDirPrefix+"bare")
	other := filepath.Join(tmp, "abcd-other")
	for _, dir := range []string{live, bare, other} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	held, err := ownGateDir(live, os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	free, err := ownGateDir(other, os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	_ = free.Close()
	sweepGateDirs(tmp, nil)
	if _, err := os.Lstat(dead); !os.IsNotExist(err) {
		t.Errorf("the dead directory stayed: %v", err)
	}
	for _, dir := range []string{live, bare, other} {
		if _, err := os.Lstat(dir); err != nil {
			t.Errorf("%s was swept: %v", filepath.Base(dir), err)
		}
	}
}

// openFolders is how many descriptors this process holds.
func openFolders(t *testing.T) int {
	t.Helper()
	f, err := os.Open("/dev/fd")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		t.Fatal(err)
	}
	return len(names)
}

// A removal goes no deeper than its bound, and holds no descriptor for the
// levels above the one it is at.
func TestARemovalIsBounded(t *testing.T) {
	tmp := t.TempDir()
	dir := gateLeft(t, tmp, "deep")
	// One folder past the bound, ask/ being the first.
	deepest := filepath.Join(dir, gateAskDir, strings.Repeat("d/", gateRemoveDepth-1))
	if err := os.MkdirAll(deepest, 0o700); err != nil {
		t.Fatal(err)
	}
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	before, most, levels := openFolders(t), 0, 0
	gateVetted = func(*os.Root, string) {
		levels++
		most = max(most, openFolders(t))
	}
	sweepGateDirs(tmp, nil)
	if _, err := os.Lstat(deepest); err != nil {
		t.Errorf("the removal went past its bound: %v", err)
	}
	if levels != gateRemoveDepth-1 {
		t.Errorf("walked %d folders, want %d", levels, gateRemoveDepth-1)
	}
	if most-before > gateRemoveDepth/2 {
		t.Errorf("held %d more descriptors at the deepest", most-before)
	}
}

// A directory that could not be removed is not walked again.
func TestADirectoryThatStaysIsNotWalkedAgain(t *testing.T) {
	tmp := t.TempDir()
	dir := gateLeft(t, tmp, "deep")
	if err := os.MkdirAll(filepath.Join(dir, gateAskDir, strings.Repeat("d/", gateRemoveDepth-1)), 0o700); err != nil {
		t.Fatal(err)
	}
	sweepGateDirs(tmp, nil)
	if _, err := os.Lstat(filepath.Join(dir, gateLeftLock)); err != nil {
		t.Fatalf("not marked as left: %v", err)
	}
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	walked := 0
	gateVetted = func(*os.Root, string) { walked++ }
	sweepGateDirs(tmp, nil)
	if walked != 0 {
		t.Errorf("walked %d folders of it again", walked)
	}
}

// A link put where a gate directory was is not followed, at Close or by a
// sweep that had vetted the directory.
func TestARemovalStaysInTheFolderItVetted(t *testing.T) {
	// The link stays where the gate directory was, so the folder is the test's.
	t.Setenv("TMPDIR", t.TempDir())
	bin, _ := standInGate(t)
	s := served(t, bin)
	other, file := victim(t)
	swap(t, s.Dir(), other)
	if err := s.Close(); err == nil {
		t.Error("Close said nothing of a directory moved from its place")
	}
	if _, err := os.Stat(file); err != nil {
		t.Errorf("Close removed through the link: %v", err)
	}

	tmp := t.TempDir()
	dead := gateLeft(t, tmp, "dead")
	other, file = victim(t)
	vetted := gateSweepVetted
	t.Cleanup(func() { gateSweepVetted = vetted })
	gateSweepVetted = func(dir string) {
		if dir == dead {
			swap(t, dir, other)
		}
	}
	sweepGateDirs(tmp, nil)
	if _, err := os.Stat(file); err != nil {
		t.Errorf("the sweep removed through the link: %v", err)
	}
}

// A serving abcd's own directory is held while it serves, and serving one
// sweeps the temporary folder it is made in.
func TestAServedGateDirectoryIsHeld(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	bin, _ := standInGate(t)
	var swept []string
	gateSweepBeside = func(dir string, _ *gateLines) { swept = append(swept, dir) }
	s := served(t, bin)
	if len(swept) != 1 || swept[0] != os.TempDir() {
		t.Errorf("swept %q", swept)
	}
	sweepGateDirs(tmp, nil)
	if _, err := os.Lstat(filepath.Join(s.Dir(), gateOwnerLock)); err != nil {
		t.Fatalf("swept while served: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(s.Dir()); !os.IsNotExist(err) {
		t.Errorf("not removed at Close: %v", err)
	}
}

// A second name of the owner lock inside ask/ goes as any other file does: the
// lock is left to its turn where it stands in the gate's own folder and nowhere
// else.
func TestASecondNameOfTheOwnerLockDoesNotKeepADirectory(t *testing.T) {
	tmp := t.TempDir()
	dir := gateLeft(t, tmp, "linked")
	if err := os.Link(filepath.Join(dir, gateOwnerLock), filepath.Join(dir, gateAskDir, gateOwnerLock)); err != nil {
		t.Fatal(err)
	}
	said := &gateLines{}
	sweepGateDirs(tmp, said)
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("the directory stays: %v, %q", err, said.take(nil))
	}
}
