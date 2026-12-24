package abcdhome

// The stand-in home of a go test typed past the load gate, and the three
// answers no stand-in HOME moves (iss-2612232316506102).

import (
	"errors"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"sync/atomic"
	"testing"
)

// StandInHome is the home a test binary started with the account's own is
// given: a path nobody can make, the advice in the first part of it, since
// making a folder fails at the first part that is missing and the error names
// only that. It is one path in every run, so go test's stored results stay good.
const StandInHome = "/a-test-must-set-its-own-HOME"

// init gives a test binary whose HOME is the account's real home the stand-in,
// before any TestMain runs, with Go's folders pinned where the real home had
// them.
//
// It does not reach a test binary that links no abcdhome, so it is not the whole
// answer: the load gate, and the check's steps in ci.yml, give the go test they
// start the same stand-in from outside (another workflow's go test, as in
// macos-suite.yml, gets this init alone), and
// TestPackagesThatDoNotLinkAbcdhomeAskForNoHome holds that the packages left
// over ask for no home folder.
func init() {
	if testing.Testing() {
		standInForTheAccountsHome()
	}
}

// standInForTheAccountsHome replaces this process's HOME, where it is the
// account's own, by StandInHome. A HOME a test, a fixture or a walled stage
// chose is left alone.
func standInForTheAccountsHome() {
	if !isAccountHome(os.Getenv("HOME")) {
		return
	}
	// go test puts its own toolchain first on PATH. With no answer the folders
	// stay unpinned and HOME is replaced all the same: a go command a test
	// starts then fails, which is loud and writes nothing of the person's.
	var folders map[string]string
	if goBin, err := exec.LookPath("go"); err == nil {
		folders, _ = GoFolders(goBin, os.Environ())
	}
	for _, kv := range StandInEnv(os.Environ(), StandInHome, folders) {
		if name, value, _ := strings.Cut(kv, "="); os.Getenv(name) != value {
			_ = os.Setenv(name, value)
		}
	}
	for _, name := range leadBackNames {
		_ = os.Unsetenv(name)
	}
}

// isAccountHome reports whether dir is the home the account database names for
// this process, by file identity.
func isAccountHome(dir string) bool {
	u, err := user.Current()
	if err != nil || dir == "" || u.HomeDir == "" {
		return false
	}
	account, err := os.Stat(u.HomeDir)
	if err != nil {
		return false
	}
	named, err := os.Stat(dir)
	return err == nil && os.SameFile(account, named)
}

// realHomeAllowed switches the refusal off for a test that proves the real
// behaviour. It is atomic, since a read can run on a goroutine of its caller's.
var realHomeAllowed atomic.Bool

// errRealHome is what a test binary gets in place of the account's real home.
var errRealHome = errors.New("a test is not given the account's real home: name a fixture, or call abcdhome.AllowRealHomeForTest where the real one is what the test proves")

// RealHomeRefusal is the error to answer with in place of the account's real
// home under a test binary, and nil otherwise. MachineHome, runstop and gitutil
// ask it, since each answers from somewhere no stand-in HOME moves.
func RealHomeRefusal() error {
	if testing.Testing() && !realHomeAllowed.Load() {
		return errRealHome
	}
	return nil
}

// AllowRealHomeForTest switches RealHomeRefusal off until restore is called. A
// test that calls it reads the person's own home and must write nothing. Never
// safe to call from a parallel test.
func AllowRealHomeForTest() (restore func()) {
	prev := realHomeAllowed.Swap(true)
	return func() { realHomeAllowed.Store(prev) }
}
