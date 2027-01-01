//go:build darwin

package srt

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestTheScriptMarksOnlyAFenceThatWentUp runs abcd's script against a stand-in
// for the runtime's library. The mark is made once the command has been started
// behind the profile, whatever the command then does, and by nothing else: not
// where the runtime refuses the settings, the profile does not go up or the
// command cannot be started. The command holds neither descriptor the script
// speaks over.
func TestTheScriptMarksOnlyAFenceThatWentUp(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node here")
	}
	dir := t.TempDir()
	put := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	script := put("raise.mjs", string(raiseScript))
	settings := put("settings.json", `{"filesystem":{}}`)
	library := put("library.mjs", standInLibrary)
	refusing := put("refusing.mjs", strings.Replace(standInLibrary, "success: true", "success: false", 1))
	unreadable := put("unreadable.mjs", strings.Replace(standInLibrary, "(version 1)(allow default)", "(version 1)(no-such-rule)", 1))
	for name, c := range map[string]struct {
		library string
		command []string
		marked  bool
		exit    int
	}{
		"a command that ends well":     {library, []string{"/usr/bin/true"}, true, 0},
		"a command that fails":         {library, []string{"/usr/bin/false"}, true, 1},
		"a command not there":          {library, []string{"/nonexistent/program"}, false, 127},
		"settings the runtime refuses": {refusing, []string{"/usr/bin/true"}, false, 1},
		"a profile that cannot go up":  {unreadable, []string{"/usr/bin/true"}, false, -1},
		"the descriptors are closed": {library, []string{"/bin/sh", "-c",
			"if [ -e /dev/fd/3 ] || [ -e /dev/fd/4 ]; then exit 9; fi"}, true, 0},
	} {
		t.Run(name, func(t *testing.T) {
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			way := l.Addr().(*net.TCPAddr).Port
			l.Close()
			mark := filepath.Join(t.TempDir(), "up")
			added := rulesFor(fence.Policy{}, nil, "")
			added.ProxyPorts, added.Up = [2]int{way, way}, mark
			raw, err := json.Marshal(added)
			if err != nil {
				t.Fatal(err)
			}
			rulesAt := filepath.Join(t.TempDir(), "rules.json")
			if err := os.WriteFile(rulesAt, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			var errb bytes.Buffer
			cmd := exec.Command(node, append([]string{script, settings, rulesAt, c.library, "--"}, c.command...)...)
			cmd.Stderr, cmd.Env = &errb, []string{}
			_ = cmd.Run()
			// Where this test is itself inside a fence, no other goes up.
			if strings.Contains(errb.String(), "sandbox_apply") {
				t.Skip("a fence is already up here")
			}
			_, serr := os.Lstat(mark)
			if marked := serr == nil; marked != c.marked {
				t.Errorf("marked %v, want %v: %s", marked, c.marked, errb.String())
			}
			if c.exit >= 0 && cmd.ProcessState.ExitCode() != c.exit {
				t.Errorf("exit %d, want %d: %s", cmd.ProcessState.ExitCode(), c.exit, errb.String())
			}
		})
	}
}

// TestAWrapIsUpOnlyOnceItsMarkIsThere: the mark lies in the launch's own
// folder, which the launch may not write, and the wrap's cleanup takes it.
func TestAWrapIsUpOnlyOnceItsMarkIsThere(t *testing.T) {
	_, a, p := checked(t)
	cmd, err := a.Wrap(p, []string{"/usr/bin/true"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(cmd.Argv[3])
	if err != nil {
		t.Fatal(err)
	}
	var added rules
	if err := json.Unmarshal(raw, &added); err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(added.Up) != p.Folder {
		t.Fatalf("the mark is %q, not in the launch's folder %q", added.Up, p.Folder)
	}
	if cmd.Up == nil || cmd.Up() {
		t.Fatal("the fence is up before anything ran")
	}
	if err := os.WriteFile(added.Up, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !cmd.Up() {
		t.Error("the mark is not read")
	}
	if err := cmd.Cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(added.Up); !os.IsNotExist(err) {
		t.Errorf("the cleanup left the mark: %v", err)
	}
}
