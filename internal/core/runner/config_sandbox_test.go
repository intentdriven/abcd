package runner

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// An unset switch is its own third value, the backend defaults to srt, and a
// machine that says nothing is told nothing.
func TestSandboxUnset(t *testing.T) {
	for _, machine := range []string{"", `{"runner":{"claude":{}}}`, `{"runner":{"sandbox":{}}}`} {
		c := mustLoad(t, machine, "")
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
		c := mustLoad(t, `{"runner":{"sandbox":`+body+`}}`, "")
		s := c.Sandbox()
		if s.Off != want || s.Backend != SandboxSRT || s.Origin != abcdhome.Display("config.json") {
			t.Errorf("%s: sandbox = %+v, want off %d", body, s, want)
		}
		if len(c.Diagnostics) != 0 {
			t.Errorf("%s: diagnostics = %q", body, c.Diagnostics)
		}
	}
	c := mustLoad(t, `{"runner":{"sandbox":{"hosts":["Proxy.Example.com","registry.example.com:8443",`+
		`"localhost:11434","*.corp.example.com","[::1]:80"]}}}`, "")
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
		`{"backend":"nono"}`:                     {"runner.sandbox.backend", "nono", SandboxSRT},
		`{"backend":""}`:                         {"runner.sandbox.backend", SandboxSRT},
		`{"off":null}`:                           {"runner.sandbox.off"},
		`{"off":"true"}`:                         {"runner.sandbox.off"},
		`{"of":true}`:                            {"runner.sandbox.of"},
		`{"Off":true}`:                           {"runner.sandbox.Off"},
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
	} {
		_, err := Load(roots(t, `{"runner":{"sandbox":`+body+`}}`, ""))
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
