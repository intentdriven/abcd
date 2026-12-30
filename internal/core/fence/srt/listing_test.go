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

// standInLibrary is the runtime's library as far as abcd's script calls it: a
// way out that listens where it is told, and a command in the runtime's shape.
const standInLibrary = `import { createServer } from 'node:net';
let way;
export const SandboxRuntimeConfigSchema = { safeParse: (data) => ({ success: true, data }) };
export const getDefaultWritePaths = () => [];
export const SandboxManager = {
  initialize: () => new Promise((up) => { way = createServer().listen(0, '127.0.0.1', up); }),
  getProxyPort: () => way.address().port,
  getSocksProxyPort: () => way.address().port,
  wrapWithSandbox: async (command) => "env /usr/bin/sandbox-exec -p '(version 1)(allow default)' /bin/bash -c '" + command.replaceAll("'", "'\"'\"'") + "'",
  reset: async () => way.close(),
};
`

// TestTheScriptReadsTheListingByItsRows runs abcd's script against this
// computer's own listing with rows added to it: a program's row is passed over,
// and a socket's row that cannot be read ends the launch.
func TestTheScriptReadsTheListingByItsRows(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node here")
	}
	dir := t.TempDir()
	put := func(name string, body []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	script, library := put("raise.mjs", raiseScript), put("library.mjs", []byte(standInLibrary))
	settings := put("settings.json", []byte(`{"filesystem":{}}`))
	free := func(network, address string) int {
		l, err := net.Listen(network, address)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return l.Addr().(*net.TCPAddr).Port
	}
	// run is what a launch that runs tests says, with rows added to the listing
	// and its way out on the one number way.
	run := func(t *testing.T, way int, rows ...string) (string, error) {
		listing := "/usr/bin/nettop -L 1 -x -n"
		for _, row := range rows {
			listing += "; echo 'x," + row + ",'"
		}
		added := rulesFor(fence.Policy{RunsTests: true}, []string{"/bin/sh", "-c", listing}, "")
		added.ProxyPorts = [2]int{way, way}
		raw, err := json.Marshal(added)
		if err != nil {
			t.Fatal(err)
		}
		var errb bytes.Buffer
		cmd := exec.Command(node, script, settings, put("rules.json", raw), library, "--", "/usr/bin/true")
		cmd.Stderr, cmd.Env = &errb, []string{}
		err = cmd.Run()
		return errb.String(), err
	}
	// read reports a launch that got as far as the fence: it ran, or this test
	// is inside a fence already, where another does not go up.
	read := func(said string, err error) bool {
		return !strings.Contains(said, "abcd fence:") && (err == nil || strings.Contains(said, "sandbox_apply"))
	}

	t.Run("a program's row", func(t *testing.T) {
		if said, err := run(t, free("tcp4", "127.0.0.1:0"), "tcp-server.123", "tcpdump.45", "udp.test.7"); !read(said, err) {
			t.Errorf("%v: %s", err, said)
		}
	})
	for name, c := range map[string]struct{ row, said string }{
		"a socket's row cut short":       {"tcp4 127.0.0.1", "a row abcd does not know"},
		"a socket's row of two families": {"tcp46 *.80<->*.*", "a row abcd does not know"},
		"a port given by its name":       {"tcp4 127.0.0.1:http<->*:*", "a port abcd does not know"},
		"a port given by its name, udp":  {"udp6 *.domain<->*.*", "a port abcd does not know"},
	} {
		t.Run(name, func(t *testing.T) {
			if said, err := run(t, free("tcp4", "127.0.0.1:0"), c.row); err == nil || !strings.Contains(said, "ports could not be read") || !strings.Contains(said, c.said) {
				t.Errorf("%v: %s", err, said)
			}
		})
	}
}
