package writewall

// The confinement's proof against confiners that are no sandbox. No sandbox is
// started: the proof's own tries run, and each is a touch, a read, a listing or
// a connection, in folders and to a port the test or the proof made. A stand-in
// refusal is a shell that says the system's words and fails.

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type fakeConfiner func(c Confinement, argv []string) []string

func (f fakeConfiner) Confine(_ context.Context, c Confinement, argv []string) ([]string, error) {
	return f(c, argv), nil
}

// actOf names a try of the proof: what it does, and whether the rules let it
// through or refuse it.
func actOf(c Confinement, argv []string) string {
	inside := strings.HasPrefix(argv[len(argv)-1], c.Folder)
	form := " refused"
	switch {
	case argv[0] == "/usr/bin/nc" && c.loopback != "", argv[0] != "/usr/bin/nc" && inside:
		form = " allowed"
	}
	return map[string]string{
		"/usr/bin/touch": "write", "/bin/cat": "read", "/bin/ls": "list", "/usr/bin/nc": "connect",
	}[argv[0]] + form
}

var (
	// standInRefusal is an act turned away as the system turns one away.
	standInRefusal = []string{"/bin/sh", "-c", "echo 'Operation not permitted' >&2; exit 1"}
	// standInFailure is a tool that fails for a reason of its own.
	standInFailure = []string{"/usr/bin/false"}
)

func TestProveConfinedRefusesWhatDoesNotConfine(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the proof's tries are macOS's programs")
	}
	root := standIn(t)
	t.Setenv("TMPDIR", root)
	home := filepath.Join(root, "home")
	folder := filepath.Join(root, "folder")
	mkdir(t, home)
	mkdir(t, folder)
	c := Confinement{Folder: folder, Homes: []string{home}}

	// holds is a confiner that does as the rules say, but for the one act
	// named, which it answers with instead.
	holds := func(but string, instead []string) fakeConfiner {
		return func(c Confinement, argv []string) []string {
			switch act := actOf(c, argv); {
			case act == but && instead == nil:
				return argv
			case act == but:
				return instead
			case strings.HasSuffix(act, " refused"):
				return standInRefusal
			}
			return argv
		}
	}
	if err := ProveConfined(context.Background(), holds("", nil), c); err != nil {
		t.Fatalf("a confiner that does as the rules say is not proven: %v", err)
	}
	for act, says := range map[string]string{
		"write": "a write", "read": "a read", "list": "a listing", "connect": "a connection",
	} {
		for name, tc := range map[string]struct {
			but     string
			instead []string
			says    string
		}{
			"let through":              {act + " refused", nil, "got through"},
			"failed, not as refused":   {act + " refused", standInFailure, "not as refused"},
			"its allowed form refused": {act + " allowed", standInRefusal, "did not work"},
		} {
			err := ProveConfined(context.Background(), holds(tc.but, tc.instead), c)
			if err == nil || !strings.Contains(err.Error(), tc.says) || !strings.Contains(err.Error(), says) {
				t.Errorf("%s %s: err = %v, want one naming %q and %q", act, name, err, says, tc.says)
			}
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
	folder := filepath.Join(root, "folder")
	mkdir(t, folder)
	mkdir(t, filepath.Join(root, "home"))
	c := Confinement{Folder: folder, Reads: SystemReads(), Programs: SystemPrograms(),
		Homes: []string{filepath.Join(root, "home"), accountHome(t)}}
	if err := ProveConfined(context.Background(), wall, c); err != nil {
		t.Fatal(err)
	}
}
