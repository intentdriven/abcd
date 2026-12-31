package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// The next abcd removes a gate directory whose owner lock is free, and leaves
// one that is held, one with no lock and a folder of another name.
func TestADeadServersGateDirectoryIsSwept(t *testing.T) {
	tmp := t.TempDir()
	mk := func(name string) string {
		dir := filepath.Join(tmp, name)
		if err := os.MkdirAll(filepath.Join(dir, gateAskDir, "sealed"), 0o700); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	own := func(dir string) *os.File {
		f, err := ownGateDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	dead, live := mk(gateDirPrefix+"dead"), mk(gateDirPrefix+"live")
	bare, other := mk(gateDirPrefix+"bare"), mk("abcd-other")
	_ = own(dead).Close()
	_ = own(other).Close()
	held := own(live)
	defer held.Close()
	if err := os.Chmod(filepath.Join(dead, gateAskDir, "sealed"), 0); err != nil {
		t.Fatal(err)
	}
	sweepGateDirs(tmp)
	if _, err := os.Lstat(dead); !os.IsNotExist(err) {
		t.Errorf("the dead directory stayed: %v", err)
	}
	for _, dir := range []string{live, bare, other} {
		if _, err := os.Lstat(dir); err != nil {
			t.Errorf("%s was swept: %v", filepath.Base(dir), err)
		}
	}
}

// A serving abcd's own directory is held while it serves.
func TestAServedGateDirectoryIsHeld(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	bin, _ := standInGate(t)
	s := served(t, bin)
	sweepGateDirs(tmp)
	if _, err := os.Lstat(s.Dir()); err != nil {
		t.Fatalf("swept while served: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(s.Dir(), gateOwnerLock)); err != nil {
		t.Errorf("no owner lock: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(s.Dir()); !os.IsNotExist(err) {
		t.Errorf("not removed at Close: %v", err)
	}
}
