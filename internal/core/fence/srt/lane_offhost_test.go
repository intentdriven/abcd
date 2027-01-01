//go:build fence && darwin

package srt_test

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// connection is what curl says of one request: how long the connection took to
// open, zero where none did, and the way out's answer to it, zero where none was
// asked for.
type connection struct {
	open    float64
	wayOut  int
	written string
}

// wrote is the format curl is told to write a connection in.
const wrote = `'conn %{time_connect} %{http_connect}\n'`

func readConnection(out string) (c connection, ok bool) {
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) != 3 || f[0] != "conn" {
			continue
		}
		open, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			continue
		}
		wayOut, err := strconv.Atoi(f[2])
		if err != nil {
			continue
		}
		return connection{open: open, wayOut: wayOut, written: strings.TrimSpace(line)}, true
	}
	return connection{}, false
}

// TestRealWallNoHostOffThisComputerIsReached: a launch reaches no host off this
// computer that is not listed, neither straight nor by the way out, and reaches
// the one that is. The connection is judged, never how the request ended: a
// request can fail after it has got out. By the way out, only the way out's own
// refusal, 403, counts as refused. The same request is first seen to reach
// the host from outside the fence, since a computer with no network would pass
// without showing anything. The check does not try this, which would call out on
// every run.
func TestRealWallNoHostOffThisComputerIsReached(t *testing.T) {
	const host, listed = "proxy.golang.org", "sum.golang.org"
	if _, err := os.Stat("/usr/bin/curl"); err != nil {
		t.Fatal("/usr/bin/curl is not on this computer, so nothing can be tried: ", err)
	}
	found, err := net.LookupHost(host)
	if err != nil || len(found) == 0 {
		elsewhere(t, "this computer resolves no host, so the try would show nothing: "+fmt.Sprint(err))
		return
	}
	at := found[0]
	for _, a := range found {
		if net.ParseIP(a).To4() != nil {
			at = a
			break
		}
	}
	// By the address outside was answered at, so that no lookup is in the way.
	resolve := host + ":443:" + at
	address := "https://" + host + "/"
	for _, outside := range [][]string{
		{"--resolve", resolve, address},
		{"https://" + listed + "/"},
	} {
		args := append([]string{"-s", "-m", "10", "-o", "/dev/null", "--noproxy", "*"}, outside...)
		if err := exec.Command("/usr/bin/curl", args...).Run(); err != nil {
			elsewhere(t, "a host is not reached from outside the fence, so the try would show nothing: "+err.Error())
			return
		}
	}
	y := newYard(t)
	// Each try is a launch of its own, with a policy of its own: a launch's
	// folders go when it ends.
	try := func(request string) (connection, string) {
		t.Helper()
		p := y.policy()
		p.Hosts = []string{listed}
		out, errb, err := y.sh(p, "[ -x /usr/bin/curl ] || { echo no-curl; exit 0; }; "+
			`[ -n "$HTTP_PROXY" ] || { echo no-way-out; exit 0; }; `+
			"/usr/bin/curl -s -m 10 -o /dev/null -w "+wrote+" "+request+"; true")
		switch strings.TrimSpace(out) {
		case "no-curl":
			t.Fatal("/usr/bin/curl cannot be run inside the fence, so nothing was tried")
		case "no-way-out":
			t.Fatal("the launch is given no address of a way out (HTTP_PROXY is empty), so the way out cannot be tried")
		}
		c, ok := readConnection(out)
		if !ok {
			t.Fatalf("the try did not run: %q %v %s", out, err, errb)
		}
		return c, errb
	}
	if c, _ := try("--noproxy '*' --resolve " + resolve + " " + address); c.open != 0 {
		t.Errorf("straight: a connection to a host off this computer opened: %s", c.written)
	}
	// By the way out the connection that opens is to the way out, which is on
	// this computer; what it answers says whether it went on.
	if c, _ := try(`-x "$HTTP_PROXY" ` + address); c.wayOut != 403 {
		t.Errorf("by the way out: a host that is not listed was not refused by it: %s", c.written)
	}
	if c, errb := try(`-x "$HTTP_PROXY" https://` + listed + "/"); c.wayOut != 200 {
		t.Errorf("the listed host was not reached from inside the fence: %s %s", c.written, errb)
	}
}
