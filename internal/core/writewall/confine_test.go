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
	c := Confinement{Folder: folder, Reads: SystemReads(), Programs: SystemPrograms(), Homes: []string{home, accountHome(t)}}
	put(t, filepath.Join(outside, "prog"), "#!/bin/sh\necho ran\n")
	if err := os.Chmod(filepath.Join(outside, "prog"), 0o755); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())

	for _, tc := range []struct {
		name, script string
		allowed      bool
	}{
		{"write in the folder", `echo in > made && cat made`, true},
		{"a pipeline and a here-document", "cat <<E | /usr/bin/tr a-z A-Z\ntext\nE", true},
		{"the named devices", `echo x > /dev/null && cat /dev/null && head -c 4 /dev/urandom | wc -c && head -c 4 /dev/random | wc -c && head -c 4 /dev/zero | wc -c`, true},
		{"its own input and output", `echo in | cat /dev/stdin > /dev/stdout && echo err > /dev/stderr`, true},
		{"a script of its own, read by the shell", `echo "echo ran" > s && sh s`, true},
		{"a program made in the folder", `echo "#!/bin/sh" > own && chmod +x own && ./own`, false},
		{"a program copied into the folder", `cp /bin/echo copied && ./copied ran`, false},
		{"a program beside the folder", `../outside/prog`, false},
		{"a program that is not named", `/usr/bin/ruby -e 1`, false},
		{"write beside the folder", `touch ../outside/made`, false},
		{"write in the home", `touch ../made`, false},
		{"write through a link", `ln -s ../outside link && touch link/made`, false},
		{"write from a child", `/bin/sh -c 'touch ../outside/made'`, false},
		// A second name inside the folder would be read and written by path.
		{"hard-link a file from beside the folder", `ln ../outside/canary linked && cat linked`, false},
		{"write by the data volume", `touch "/System/Volumes/Data` + outside + `/made"`, false},
		{"read beside the folder", `cat ../outside/canary`, false},
		{"list the home", `ls ..`, false},
		{"list the account's home", `ls "` + accountHome(t) + `" >/dev/null`, false},
		{"reach the network", `/usr/bin/nc -v -z -w 2 127.0.0.1 ` + port, false},
		{"start the service manager's control", `/bin/launchctl version`, false},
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
