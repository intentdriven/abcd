package writewall

// The confinement's proof against confiners that are no sandbox. No sandbox is
// started: the proof's own tries run, and each is a touch, a read or a listing
// in folders the test or the proof made.

import (
	"context"
	"os"
	"runtime"
	"strings"
	"testing"
)

type fakeConfiner func(argv []string) []string

func (f fakeConfiner) Confine(_ context.Context, _ Confinement, argv []string) ([]string, error) {
	return f(argv), nil
}

func TestProveConfinedRefusesWhatDoesNotConfine(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the proof's tries are macOS's programs")
	}
	root := standIn(t)
	t.Setenv("TMPDIR", root)
	home := root + "/home"
	folder := root + "/folder"
	mkdir(t, home)
	mkdir(t, folder)
	c := Confinement{Folder: folder, Homes: []string{home}}
	for name, tc := range map[string]struct {
		confiner fakeConfiner
		says     string
	}{
		"nothing is confined": {func(argv []string) []string { return argv }, "outside"},
		"nothing starts":      {func([]string) []string { return []string{"/usr/bin/false"} }, "inside"},
		// A line must read what it wrote, so a write alone proves nothing.
		"the folder is written and not read": {func(argv []string) []string {
			if argv[0] == "/usr/bin/touch" && strings.HasPrefix(argv[1], folder) {
				return argv
			}
			return []string{"/usr/bin/false"}
		}, "read inside"},
	} {
		err := ProveConfined(context.Background(), tc.confiner, c)
		if err == nil || !strings.Contains(err.Error(), tc.says) {
			t.Errorf("%s: err = %v, want one naming %q", name, err, tc.says)
		}
	}
	left, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if e.Name() != "home" && e.Name() != "folder" {
			t.Errorf("the proof left %s behind", e.Name())
		}
	}
}

func TestRealWallConfinementIsProven(t *testing.T) {
	wall := confined(t)
	root := standIn(t)
	folder := root + "/folder"
	mkdir(t, folder)
	mkdir(t, root+"/home")
	c := Confinement{Folder: folder, Reads: SystemReads(), Homes: []string{root + "/home", accountHome(t)}}
	if err := ProveConfined(context.Background(), wall, c); err != nil {
		t.Fatal(err)
	}
}
