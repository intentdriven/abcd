//go:build darwin

package srt

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// scripted is abcd's script started on command with a stand-in in place of both
// the runtime's library and the program that puts the profile up, so what the
// script itself does is tried where no fence can be, with the mark at mark.
func scripted(t *testing.T, mark string, command ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node here")
	}
	dir := t.TempDir()
	put := func(name, body string, perm os.FileMode) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), perm); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// It is handed the profile and then the command that runs inside.
	wrapper := put("wrapper", "#!/bin/sh\nshift 2\nexec \"$@\"\n", 0o700)
	const own = "const WRAPPER = '/usr/bin/sandbox-exec';"
	if !strings.Contains(string(raiseScript), own) {
		t.Fatal("the script names its wrapper another way")
	}
	script := put("raise.mjs", strings.Replace(string(raiseScript), own, "const WRAPPER = '"+wrapper+"';", 1), 0o600)
	library := put("library.mjs", strings.ReplaceAll(standInLibrary, "/usr/bin/sandbox-exec", wrapper), 0o600)
	settings := put("settings.json", `{"filesystem":{}}`, 0o600)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	way := l.Addr().(*net.TCPAddr).Port
	l.Close()
	added := rulesFor(fence.Policy{}, nil, "")
	added.ProxyPorts, added.Up = [2]int{way, way}, mark
	raw, err := json.Marshal(added)
	if err != nil {
		t.Fatal(err)
	}
	rulesAt := put("rules.json", string(raw), 0o600)
	errb := &bytes.Buffer{}
	cmd := exec.CommandContext(context.Background(), node, append([]string{script, settings, rulesAt, library, "--"}, command...)...)
	cmd.Stderr, cmd.Env = errb, []string{}
	procgroup.Bound(cmd, 2*time.Second)
	return cmd, errb
}

// ended starts cmd and gives what closes once it has exited. Whatever is left of
// it is ended when the test is.
func ended(t *testing.T, cmd *exec.Cmd) <-chan struct{} {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		procgroup.KillLeft(cmd)
		<-done
	})
	return done
}

// TestTheMarkIsThereWhileTheCommandStillRuns: a launch ended at its time limit
// is told from one whose fence never went up by the mark, so the mark is made as
// the command starts and not when it ends.
func TestTheMarkIsThereWhileTheCommandStillRuns(t *testing.T) {
	mark := filepath.Join(t.TempDir(), "up")
	cmd, errb := scripted(t, mark, "/bin/sh", "-c", "exec /bin/sleep 120")
	done := ended(t, cmd)
	for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if _, err := os.Lstat(mark); err == nil {
			select {
			case <-done:
				t.Fatalf("the command had ended: %s", errb.String())
			default:
				return
			}
		}
		select {
		case <-done:
			t.Fatalf("the script ended with no mark: %s", errb.String())
		default:
		}
	}
	t.Fatal("no mark while the command runs")
}

// TestAMarkThatCannotBeWrittenEndsTheLaunch: the command is ended at once, and
// the script says that is why.
func TestAMarkThatCannotBeWrittenEndsTheLaunch(t *testing.T) {
	cmd, errb := scripted(t, filepath.Join(t.TempDir(), "not-there", "up"), "/bin/sh", "-c", "exec /bin/sleep 120")
	done := ended(t, cmd)
	select {
	case <-done:
	case <-time.After(time.Minute):
		t.Fatal("the command runs on with no mark")
	}
	if !strings.Contains(errb.String(), fence.MarkUnwritten) {
		t.Errorf("it says %q", errb.String())
	}
}
