package dashboard

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/tailscale"
	coredash "github.com/intentdriven/abcd/internal/core/dashboard"
)

// The browser audit's fixture (spc-2610040741034208 D27): the board served
// on the loopback address through the dashboard's own handler, gate and
// headers, from a fixed model, so a real browser can drive it. It listens in
// this test file alone; no file the binary is built from opens it, and the
// listener boundary test's list of packages stays as it is.
//
// Run plainly, the test starts the fixture, reads every route a browser
// reads through it and stops. scripts/dashboard-audit.sh runs it held: with
// auditDirEnv naming an empty folder, the test writes the fixture's address
// to the file "addr" there, serves until the file "stop" appears there (or
// auditHoldLimit passes), and stops. Step 10 has no model yet: the fixture
// serves the empty frame, and each later step adds its panels' states.

// auditDirEnv names the folder a held run talks to the audit script through.
const auditDirEnv = "ABCD_DASHBOARD_AUDIT_DIR"

// auditHoldLimit bounds a held run, so a fixture whose script died stops by
// itself.
const auditHoldLimit = 30 * time.Minute

// auditViewer is the person every fixture connection is let in as.
var auditViewer = tailscale.Identity{Node: "nAudit", Device: "audit-browser", Login: "viewer@example.com", Person: "Audit Viewer"}

// startAuditFixture serves the board on 127.0.0.1 with a lookup that names
// auditViewer, answering to the name the browser uses, 127.0.0.1.
func startAuditFixture(t *testing.T) (base string, stop func()) {
	t.Helper()
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := raw.Addr().(*net.TCPAddr).Port
	sc := newSelfCheck([]byte("0123456789abcdef0123456789abcdef"), nil)
	lookup := func(context.Context, netip.Addr) (tailscale.Identity, error) { return auditViewer, nil }
	g := newGate(lookup, []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}, sc, "")
	// The board model is a real one, read from a checkout laid for it.
	board := newBoardServer(coredash.NewHolder(newBoardProject(t).sources()))
	srv := newHTTPServer(newHandler(handlerConfig{name: "127.0.0.1", port: port, self: sc, board: board}))
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(newGatedListener([]net.Listener{raw}, g))
	}()
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		board.stop()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		<-done
	}
	t.Cleanup(stop)
	return "http://" + raw.Addr().String(), stop
}

func TestServeAuditFixture(t *testing.T) {
	base, stop := startAuditFixture(t)
	defer stop()

	client := &http.Client{Timeout: 5 * time.Second}
	for _, c := range []struct {
		path string
		want []byte
	}{
		{"/", boardPage},
		{"/dashboard.js", boardScript},
		{"/dashboard.css", boardStyle},
	} {
		resp, err := client.Get(base + c.path)
		if err != nil {
			t.Fatalf("GET %s: %v", c.path, err)
		}
		got, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || string(got) != string(c.want) {
			t.Errorf("GET %s through the fixture answered %d with %d bytes, want 200 and the embedded %d", c.path, resp.StatusCode, len(got), len(c.want))
		}
		if v := resp.Header.Get("Cross-Origin-Resource-Policy"); v != "same-origin" {
			t.Errorf("GET %s through the fixture carries Cross-Origin-Resource-Policy %q", c.path, v)
		}
		if v := resp.Header.Get("Content-Security-Policy"); v != contentSecurityPolicy {
			t.Errorf("GET %s through the fixture carries the policy %q", c.path, v)
		}
	}
	// The board model is served too, as JSON.
	resp0, err := client.Get(base + "/board.json")
	if err != nil {
		t.Fatalf("GET /board.json: %v", err)
	}
	model, _ := io.ReadAll(resp0.Body)
	resp0.Body.Close()
	if resp0.StatusCode != http.StatusOK || !strings.Contains(string(model), `"status"`) {
		t.Errorf("GET /board.json through the fixture answered %d: %.200s", resp0.StatusCode, model)
	}
	// It is the dashboard's own handler: another name is refused before
	// anything is read.
	req, _ := http.NewRequest(http.MethodGet, base+"/", nil)
	req.Host = "evil.example"
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("the fixture answered another host %d, want 421", resp.StatusCode)
	}

	dir := os.Getenv(auditDirEnv)
	if dir == "" {
		return
	}
	// Held for the audit script.
	if err := os.WriteFile(filepath.Join(dir, "addr"), []byte(base+"/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(auditHoldLimit)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, "stop")); err == nil {
			return
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Log("the audit fixture stopped at its hold limit")
}
