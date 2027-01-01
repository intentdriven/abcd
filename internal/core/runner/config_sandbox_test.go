package runner

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// accountIs has the account database name home for the length of the test.
func accountIs(t *testing.T, home string) {
	t.Helper()
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
}

// ownRoots are roots whose home is the account's own, where the fence's
// settings are read.
func ownRoots(t *testing.T, machine, repo string) layered.Roots {
	t.Helper()
	r := roots(t, machine, repo)
	accountIs(t, r.Home)
	return r
}

func loadOwn(t *testing.T, machine string) *Config {
	t.Helper()
	c, err := Load(ownRoots(t, machine, ""))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return c
}

// An unset switch is its own third value, the backend defaults to srt, and a
// machine that says nothing is told nothing.
func TestSandboxUnset(t *testing.T) {
	for _, machine := range []string{"", `{"runner":{"claude":{}}}`, `{"runner":{"sandbox":{}}}`} {
		c := loadOwn(t, machine)
		s := c.Sandbox()
		if s.Off != OffUnset || s.Backend != SandboxSRT || len(s.Hosts) != 0 || s.Origin != "" {
			t.Errorf("%q: sandbox = %+v", machine, s)
		}
		if len(c.Diagnostics) != 0 {
			t.Errorf("%q: diagnostics = %q", machine, c.Diagnostics)
		}
	}
}

func TestSandboxFromTheMachine(t *testing.T) {
	for body, want := range map[string]OffSwitch{`{"off":true}`: OffTrue, `{"off":false}`: OffFalse, `{"backend":"srt"}`: OffUnset} {
		c := loadOwn(t, `{"runner":{"sandbox":`+body+`}}`)
		s := c.Sandbox()
		if s.Off != want || s.Backend != SandboxSRT || s.Origin != abcdhome.Display("config.json") {
			t.Errorf("%s: sandbox = %+v, want off %d", body, s, want)
		}
		if len(c.Diagnostics) != 0 {
			t.Errorf("%s: diagnostics = %q", body, c.Diagnostics)
		}
	}
	c := loadOwn(t, `{"runner":{"sandbox":{"hosts":["Proxy.Example.com","registry.example.com:8443",`+
		`"localhost:11434","*.corp.example.com","[::1]:80"]}}}`)
	want := []string{"proxy.example.com", "registry.example.com:8443", "localhost:11434", "*.corp.example.com", "[::1]:80"}
	got := c.Sandbox()
	if !slices.Equal(got.Hosts, want) {
		t.Fatalf("hosts = %q, want %q", got.Hosts, want)
	}
	got.Hosts[0] = "changed.example.com"
	if c.Sandbox().Hosts[0] != want[0] {
		t.Error("a caller's write reached the configuration's own list")
	}
}

func TestSandboxRefusals(t *testing.T) {
	for body, names := range map[string][]string{
		`{"backend":"nono"}`:                     {"runner.sandbox.backend", SandboxSRT},
		`{"backend":""}`:                         {"runner.sandbox.backend", SandboxSRT},
		`{"off":null}`:                           {"runner.sandbox.off"},
		`{"off":"true"}`:                         {"runner.sandbox.off"},
		`null`:                                   {"runner.sandbox", offKey},
		`{"of":true}`:                            {"runner.sandbox", "does not know"},
		`{"Off":true}`:                           {"runner.sandbox", "does not know"},
		`{"hosts":null}`:                         {"runner.sandbox.hosts"},
		`{"hosts":"example.com"}`:                {"runner.sandbox.hosts"},
		`{"hosts":["a.example.com",""]}`:         {"runner.sandbox.hosts", "entry 2"},
		`{"hosts":["*"]}`:                        {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["com"]}`:                      {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["*.com"]}`:                    {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["a.*.example.com"]}`:          {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["a.example.com/x"]}`:          {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["a.example.com:0"]}`:          {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["https://a.example.com"]}`:    {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["me:hunter2@a.example.com"]}`: {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["0x7f.0x1"]}`:                 {"runner.sandbox.hosts", "entry 1"},
		`{"hosts":["\u212aube.example.com"]}`:    {"runner.sandbox.hosts", "entry 1"},
		// A value or a key that could hold a password, outside the hosts list.
		`{"backend":"https://me:hunter2@a.example.com"}`: {"runner.sandbox.backend"},
		`{"off":"hunter2"}`:                    {"runner.sandbox.off"},
		`{"hosts":"me:hunter2@a.example.com"}`: {"runner.sandbox.hosts"},
		`["https://me:hunter2@a.example.com"]`: {"runner.sandbox", "not an object"},
		`"me:hunter2@a.example.com"`:           {"runner.sandbox", "not an object"},
		`{"me:hunter2@a.example.com":true}`:    {"runner.sandbox", "does not know"},
	} {
		_, err := Load(ownRoots(t, `{"runner":{"sandbox":`+body+`}}`, ""))
		if err == nil {
			t.Errorf("%s: loaded", body)
			continue
		}
		for _, n := range names {
			if !strings.Contains(err.Error(), n) {
				t.Errorf("%s: %v does not name %q", body, err, n)
			}
		}
		if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: the refusal repeats a password: %v", body, err)
		}
	}
}

// A repository never turns the fence off, names its backend or widens its host
// list: the load is refused, naming the machine's file.
func TestSandboxIsTheMachinesAlone(t *testing.T) {
	for _, body := range []string{`{"off":true}`, `{"backend":"srt"}`, `{"hosts":["a.example.com"]}`} {
		for _, machine := range []string{"", `{"runner":{"sandbox":{"off":false}}}`} {
			_, err := Load(roots(t, machine, `{"runner":{"sandbox":`+body+`}}`))
			if err == nil {
				t.Errorf("%s: loaded from the repository", body)
				continue
			}
			for _, n := range []string{"repo layer", "this machine's alone", abcdhome.Display("config.json")} {
				if !strings.Contains(err.Error(), n) {
					t.Errorf("%s: %v does not say %q", body, err, n)
				}
			}
		}
	}
}

// A HOME a command line chose supplies none of the fence's settings, and one
// line says so.
func TestSandboxIsReadOnlyUnderTheAccountsHome(t *testing.T) {
	accountIs(t, t.TempDir())
	c := mustLoad(t, `{"runner":{"sandbox":{"off":true,"backend":"srt","hosts":["a.example.com"]}}}`, "")
	if s := c.Sandbox(); s.Off != OffUnset || s.Backend != SandboxSRT || len(s.Hosts) != 0 || s.Origin != "" {
		t.Errorf("sandbox = %+v", s)
	}
	if len(c.Diagnostics) != 1 || !strings.Contains(c.Diagnostics[0], "runner.sandbox") || !strings.Contains(c.Diagnostics[0], "HOME") {
		t.Errorf("diagnostics = %q", c.Diagnostics)
	}
	if c := mustLoad(t, `{"runner":{"claude":{}}}`, ""); len(c.Diagnostics) != 0 {
		t.Errorf("with no block: diagnostics = %q", c.Diagnostics)
	}
}

// A block beside runner instead of inside it is refused by name, not passed
// over.
func TestSandboxAtTheTopLevelIsRefused(t *testing.T) {
	for _, machine := range []string{`{"sandbox":{"off":false}}`, `{"Sandbox":{}}`, `{"sandbox.off":false}`,
		`{"runner":{"sandbox":{"off":false}},"sandbox":{"off":true}}`} {
		_, err := Load(ownRoots(t, machine, ""))
		if err == nil {
			t.Errorf("%s: loaded", machine)
			continue
		}
		accountIs(t, roots(t, machine, "").Home)
		if _, other := Load(roots(t, "", "")); other == nil {
			t.Errorf("%s: loaded under another HOME", machine)
		}
		for _, n := range []string{"top level", "runner.sandbox", abcdhome.Display("config.json")} {
			if !strings.Contains(err.Error(), n) {
				t.Errorf("%s: %v does not say %q", machine, err, n)
			}
		}
	}
}

// An ask for the fence stands whatever HOME a command names: the account's own
// file is read by the name the database gives, and an ask in the file under
// HOME is kept where the account cannot be told.
func TestSandboxAskForAFenceStandsUnderAnyHome(t *testing.T) {
	account := roots(t, `{"runner":{"sandbox":{"off":false,"hosts":["a.example.com"]}}}`, "")
	for name, other := range map[string]string{
		"no file":      "",
		"says off":     `{"runner":{"sandbox":{"off":true}}}`,
		"says nothing": `{"runner":{"claude":{}}}`,
	} {
		accountIs(t, account.Home)
		c := mustLoad(t, other, "")
		if s := c.Sandbox(); s.Off != OffFalse || len(s.Hosts) != 0 {
			t.Errorf("another HOME, %s: sandbox = %+v, want the account's ask and none of its hosts", name, s)
		}
		if len(c.Diagnostics) != 1 {
			t.Errorf("another HOME, %s: diagnostics = %q, want one line", name, c.Diagnostics)
		}
	}
	// The account's file asks for nothing and holds values all the same: they are
	// not taken, and that is said.
	for _, body := range []string{`{"off":true}`, `{"hosts":["a.example.com"]}`} {
		accountIs(t, roots(t, `{"runner":{"sandbox":`+body+`}}`, "").Home)
		c := mustLoad(t, "", "")
		if s := c.Sandbox(); s.Off != OffUnset || len(s.Hosts) != 0 || len(c.Diagnostics) != 1 {
			t.Errorf("another HOME, account %s: sandbox = %+v, diagnostics = %q, want nothing taken and one line", body, s, c.Diagnostics)
		}
	}
	// The account cannot be told: the ask under HOME is kept, never a switch off.
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return "", errors.New("no such account") }))
	for body, want := range map[string]OffSwitch{
		`{"off":false}`: OffFalse, `{"off":"false"}`: OffFalse, `[]`: OffFalse,
		`{"off":true,"hosts":["a.example.com"]}`: OffUnset, `{"backend":"srt"}`: OffUnset,
	} {
		c := mustLoad(t, `{"runner":{"sandbox":`+body+`}}`, "")
		if s := c.Sandbox(); s.Off != want || len(s.Hosts) != 0 {
			t.Errorf("unknown account, %s: sandbox = %+v, want off %d", body, s, want)
		}
		if len(c.Diagnostics) != 1 {
			t.Errorf("unknown account, %s: diagnostics = %q, want one line", body, c.Diagnostics)
		}
	}
	// With no block under HOME there is nothing to say.
	for _, body := range []string{"", `{"runner":{"claude":{}}}`} {
		c := mustLoad(t, body, "")
		if s := c.Sandbox(); s.Off != OffUnset || len(c.Diagnostics) != 0 {
			t.Errorf("unknown account, no block (%q): sandbox = %+v, diagnostics = %q, want unset and no line", body, s, c.Diagnostics)
		}
	}
	accountIs(t, roots(t, `{"runner":{"Sandbox":{"off":false}}}`, "").Home)
	if _, err := Load(roots(t, "", "")); err == nil {
		t.Error("another HOME: an account's block spelt otherwise loaded")
	}
}
