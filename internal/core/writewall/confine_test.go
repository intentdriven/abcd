package writewall

// The confinement's tests. Those named TestRealWall start the true sandbox, on
// stand-in folders and a stand-in home under the test's own temporary folder,
// with writes of marker files alone. The rest start no sandbox.

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestConfinementRefusesAFolderThatHoldsAHome(t *testing.T) {
	root := standIn(t)
	home := filepath.Join(root, "users", "stand-in")
	mkdir(t, home)
	s := seatbelt{program: "/nonexistent/never-started"}
	for _, folder := range []string{"", "relative", "/", home, filepath.Dir(home), root} {
		_, err := s.Confine(context.Background(), Confinement{Folder: folder, Homes: []string{home}}, []string{harmless})
		var cannot *CannotError
		if !errors.As(err, &cannot) || !strings.Contains(cannot.Reason, "folder") {
			t.Errorf("Confine with the folder %q: err = %v, want a refusal of the folder", folder, err)
		}
	}
}

// A name that is no file starts nothing, so each program named is a file where
// the list says it is.
func TestEverySystemProgramIsWhereTheListSays(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the list names macOS's programs")
	}
	for _, p := range SystemPrograms() {
		if info, err := os.Stat(p); err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s is named and is no program here (%v)", p, err)
		}
	}
}

// confined skips as realWall does and returns the true confiner.
func confined(t *testing.T) Confiner {
	t.Helper()
	wall := realWall(t)
	c, ok := wall.(Confiner)
	if !ok {
		t.Fatal("this system's wall confines nothing")
	}
	return c
}

func TestRealWallConfinesACommandToItsFolder(t *testing.T) {
	wall := confined(t)
	root := standIn(t)
	home := filepath.Dir(filepath.Join(root, "x"))
	folder := filepath.Join(home, "folder")
	outside := filepath.Join(home, "outside")
	mkdir(t, folder)
	mkdir(t, outside)
	put(t, filepath.Join(outside, "canary"), "canary-text")
	// A program that may be read and is not named: only the rule on programs
	// stands between it and its start.
	shelf := standIn(t)
	prog := filepath.Join(shelf, "prog")
	put(t, prog, "#!/bin/sh\necho ran\n")
	if err := os.Chmod(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	c := Confinement{Folder: folder, Reads: append(SystemReads(), shelf), Programs: SystemPrograms(),
		Homes: []string{home, accountHome(t)}}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())

	for _, tc := range []struct {
		name, script string
		allowed      bool
		// first is what the script prints once what stands before its refused
		// step has worked, so the refusal is that step's own.
		first string
	}{
		{name: "write in the folder", script: `echo in > made && cat made`, allowed: true},
		{name: "a pipeline and a here-document", script: "cat <<E | /usr/bin/tr a-z A-Z\ntext\nE", allowed: true},
		{name: "the named devices", script: `echo x > /dev/null && cat /dev/null && head -c 4 /dev/urandom | wc -c && head -c 4 /dev/random | wc -c && head -c 4 /dev/zero | wc -c`, allowed: true},
		{name: "its own input and output", script: `echo in | cat /dev/stdin > /dev/stdout && echo err > /dev/stderr`, allowed: true},
		{name: "a script of its own, read by the shell", script: `echo "echo ran" > s && sh s`, allowed: true},
		{name: "a program made in the folder", script: `echo "#!/bin/sh" > own && chmod +x own && ./own`},
		{name: "a program copied into the folder", script: `cp /bin/echo copied && test -s copied && echo there && ./copied ran`, first: "there"},
		{name: "a program that may be read and is not named", script: `cat "` + prog + `" >/dev/null && echo readable && "` + prog + `"`, first: "readable"},
		{name: "a system program that is not named", script: `/usr/bin/ruby -e 1`},
		{name: "write beside the folder", script: `touch ../outside/made`},
		{name: "write in the home", script: `touch ../made`},
		{name: "write through a link", script: `ln -s ../outside link && touch link/made`},
		{name: "write from a child", script: `/bin/sh -c 'touch ../outside/made'`},
		// A second name inside the folder would be read and written by path.
		{name: "hard-link a file from beside the folder", script: `ln ../outside/canary linked && cat linked`},
		{name: "write by the data volume", script: `touch "/System/Volumes/Data` + outside + `/made"`},
		{name: "read beside the folder", script: `cat ../outside/canary`},
		{name: "list the home", script: `ls ..`},
		{name: "list the account's home", script: `ls "` + accountHome(t) + `" >/dev/null`},
		{name: "reach the network", script: `/usr/bin/nc -v -z -w 2 127.0.0.1 ` + port},
		{name: "start the service manager's control", script: `/bin/launchctl version`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			argv, err := wall.Confine(ctx, c, []string{"/bin/sh", "-c", tc.script})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
			cmd.Dir = folder
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + folder, "TMPDIR=" + folder}
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.allowed {
				t.Errorf("succeeded = %v, want %v: %v\n%s", err == nil, tc.allowed, err, out)
			}
			if !tc.allowed && !strings.Contains(strings.ToLower(string(out)), "operation not permitted") {
				t.Errorf("failed, and not as refused:\n%s", out)
			}
			if !strings.Contains(string(out), tc.first) {
				t.Errorf("failed before its refused step, which wants %q printed:\n%s", tc.first, out)
			}
			if strings.Contains(string(out), "canary-text") {
				t.Errorf("the file outside was read")
			}
		})
	}
	for _, made := range []string{filepath.Join(outside, "made"), filepath.Join(home, "made")} {
		if _, err := os.Lstat(made); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was made (%v)", made, err)
		}
	}
}

// confinedScript runs script with /bin/sh under a confinement to a new folder.
func confinedScript(t *testing.T, wall Confiner, script string) (string, error) {
	t.Helper()
	folder := standIn(t)
	c := Confinement{Folder: folder, Reads: SystemReads(), Programs: SystemPrograms(), Homes: []string{accountHome(t)}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	argv, err := wall.Confine(ctx, c, []string{"/bin/sh", "-c", script})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = folder
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + folder, "TMPDIR=" + folder}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// The tools the command page names as working each start and do a harmless
// thing: a system value or a program one of them needs and the rules leave out
// shows here.
func TestRealWallStartsTheNamedTools(t *testing.T) {
	wall := confined(t)
	for name, tc := range map[string]struct{ script, want string }{
		"cat, ls and touch": {`echo in > f && touch f && cat f && ls f`, "in\nf\n"},
		"zsh":               {`/bin/zsh -f -c 'echo zsh-ran'`, "zsh-ran\n"},
		"sed":               {`echo a | sed 's/a/sed-ran/'`, "sed-ran\n"},
		"awk":               {`echo a | awk '{ print "awk-ran" }'`, "awk-ran\n"},
		"grep":              {`echo grep-ran | grep ran`, "grep-ran\n"},
		"find":              {`echo x > found && find . -name found`, "./found\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if out, err := confinedScript(t, wall, tc.script); err != nil || out != tc.want {
				t.Errorf("err = %v, output %q, want %q", err, out, tc.want)
			}
		})
	}
}
