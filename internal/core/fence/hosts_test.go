package fence

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestTheHostList: the endpoint, with a go.mod the module hosts, and what the
// person added (dcn-2610222041427241).
func TestTheHostList(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Hosts = []string{"mirror.example.com:8443", "*.pkg.example.com"}
	l.Go.Proxy = "file:///x/cache/download,https://user:secret@proxy.example.com/a|https://proxy.golang.org,direct"
	l.Go.SumDB = "sum.golang.org"
	l.Go.Private = "git.example.com/team,*.corp.example.com"
	l.Go.NoProxy = "git.example.com/team/*, direct.example.com"
	same(t, "the hosts without a go.mod", y.derive(l).Hosts, []string{"api.anthropic.com", "mirror.example.com:8443", "*.pkg.example.com"})

	y.file("module x\n", y.tree, "go.mod")
	p := y.derive(l)
	same(t, "the hosts with a go.mod", p.Hosts, []string{"api.anthropic.com", "mirror.example.com:8443", "*.pkg.example.com", "proxy.example.com",
		"proxy.golang.org", "sum.golang.org", "git.example.com", "*.corp.example.com", "direct.example.com"})
	if len(p.LeftOut) != 0 {
		t.Errorf("left out: %q", p.LeftOut)
	}

	// Only a lane builds, so only a lane reaches the module hosts.
	y.file("module x\n", y.main, "go.mod")
	for _, l := range []Launch{y.interview(), y.alone(Judge), y.alone(WallProof), y.alone(LimitProbe), y.login()} {
		same(t, string(l.Kind)+"'s hosts", y.derive(l).Hosts, []string{"api.anthropic.com"})
		l.Go = y.lane().Go
		y.refuse(l)
	}
}

// TestAPatternTooBroadIsNamed: the launch goes on without it, since a module
// from there fails by its own name.
func TestAPatternTooBroadIsNamed(t *testing.T) {
	y := newYard(t)
	y.file("module x\n", y.tree, "go.mod")
	for _, pattern := range []string{"*", "*.com", "com", "git*.example.com", "*.*.example.com", "g?t.example.com", "[a-z].example.com", "*./x", "exa mple.com", "a..example.com"} {
		for _, set := range []func(*Launch){func(l *Launch) { l.Go.Private = pattern + "/x" }, func(l *Launch) { l.Go.NoProxy = "ok.example.com," + pattern }} {
			l := y.lane()
			set(&l)
			p := y.derive(l)
			if len(p.LeftOut) != 1 || !strings.Contains(p.LeftOut[0], strings.TrimSuffix(pattern, "/x")) {
				t.Errorf("%q is not named: %q", pattern, p.LeftOut)
			}
			for _, h := range p.Hosts {
				if h != "api.anthropic.com" && h != "ok.example.com" {
					t.Errorf("%q gave the host %q", pattern, h)
				}
			}
		}
	}
}

// TestAnAddressThatCannotBeReadRefuses, and a value that may hold a password is
// not repeated.
func TestAnAddressThatCannotBeReadRefuses(t *testing.T) {
	y := newYard(t)
	y.file("module x\n", y.tree, "go.mod")
	bad := []string{"*", "*.example.com", "com", "ftp://a.example.com", "https://", "https://u:hunter2@/x", "a.example.com/path", "a.example.com:", "a.example.com:0",
		"a.example.com:99999", "a.example.com:x", "a b.example.com", "a.example.com\n", "-a.example.com", "::1", "https://exaмple.com", "1.2.3", "a.example.com."}
	for _, b := range bad {
		l := y.lane()
		l.Endpoint = b
		y.refuse(l, "endpoint")
		if strings.Contains(b, "://") || strings.Contains(b, "*") {
			l = y.lane()
			l.Go.Proxy = b
			y.refuse(l, "GOPROXY")
		}
	}
	for _, b := range []string{"*", "*.com", "com", "https://a.example.com", "a.example.com/x", "", "*.*.example.com", "*.1.2.3.4",
		// Letters outside ASCII that lower case reads as ASCII ones, and a
		// last part a resolver may read as part of an address.
		"\u212aube.example.com", "\u0130nner.example.com", "0x7f.0x1", "127.0.0.0X1"} {
		l := y.lane()
		l.Hosts = []string{b}
		y.refuse(l)
	}
	// An added host is named by its place where it could hold a password, and as
	// it is written where it could not.
	for _, b := range []string{"https://u:hunter2@proxy.example.com", "u:hunter2@proxy.example.com", "https://hunter2.example.com"} {
		l := y.lane()
		l.Hosts = []string{"ok.example.com", b}
		y.refuse(l, "added host", "number 2")
		if _, err := deriveOn(mac, l); err != nil && strings.Contains(err.Error(), "hunter2") {
			t.Errorf("the refusal reads %v", err)
		}
		l = y.lane()
		l.Go.Private = "ok.example.com," + b
		if p := y.derive(l); len(p.LeftOut) != 1 || strings.Contains(p.LeftOut[0], "hunter2") || !strings.Contains(p.LeftOut[0], "number 2") {
			t.Errorf("GOPRIVATE: left out %q", p.LeftOut)
		}
	}
	l := y.lane()
	l.Hosts = []string{"*.com"}
	y.refuse(l, `"*.com"`)
	l = y.lane()
	l.Go.Proxy = "https://u:hunter2@bad host/"
	if _, err := deriveOn(mac, l); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("the refusal reads %v", err)
	}
	for in, want := range map[string]string{
		"http://127.0.0.1:11434/v1": "127.0.0.1:11434", "http://localhost:8080": "localhost:8080", "http://[::1]:9": "[::1]:9",
		"https://API.Example.com": "api.example.com", "api.example.com:443": "api.example.com:443", "https://u:p@a.example.com/x?y#z": "a.example.com",
	} {
		l := y.lane()
		l.Endpoint = in
		if got := y.derive(l).Hosts; !slices.Equal(got, []string{want}) {
			t.Errorf("%q gave %q, not %q", in, got, want)
		}
	}
}

// TestTheChecksumHost in each form GOSUMDB takes.
func TestTheChecksumHost(t *testing.T) {
	y := newYard(t)
	y.file("module x\n", y.tree, "go.mod")
	for in, want := range map[string][]string{
		"":                               nil,
		"off":                            nil,
		"sum.golang.org":                 {"sum.golang.org"},
		"sum.golang.org+033de0ae+Ac4z":   {"sum.golang.org"},
		"sum.example.com+033de0ae+Ac4z":  {"sum.example.com"},
		"sum.golang.org https://s.x.com": {"s.x.com"},
	} {
		l := y.lane()
		l.Go.SumDB = in
		same(t, "GOSUMDB="+in, y.derive(l).Hosts, append([]string{"api.anthropic.com"}, want...))
	}
	l := y.lane()
	l.Go.SumDB = "*"
	y.refuse(l, "GOSUMDB")
	l = y.lane()
	y.link(filepath.Join(y.tree, "nowhere"), y.tree, "go.sum")
	l.Go.SumDB = "off"
	y.derive(l)
}
