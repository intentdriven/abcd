package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// What a model-matrix cell's harness is started with (spc-2612160118357936
// step 3): the list a walled launch carries, the one key the cell's route
// names, and the adapter's own switches. Nothing else of the person's
// environment.

// carriedNames is the list, written out: a name added to it, or taken off,
// changes what a drive's agents and every cell hold, so it fails here.
var carriedNames = []string{
	"PATH", "HOME", "USER", "LOGNAME", "SHELL", "TMPDIR", "TERM", "TZ", "LANG",
	"LC_ALL", "LC_COLLATE", "LC_CTYPE", "LC_MESSAGES", "LC_MONETARY", "LC_NUMERIC", "LC_TIME",
	"NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE", "SSL_CERT_DIR",
	"GOROOT", "GOFLAGS", "GOPRIVATE", "GONOSUMDB", "GONOPROXY", "GOTOOLCHAIN", "GOMAXPROCS", "GOPROXY",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
}

// neverCarried are names no cell holds whatever its route: forge and cloud
// tokens, the harnesses' other sign-ins, a variable nobody has heard of, and
// names that nearly match the list or differ from it in case alone.
var neverCarried = []string{
	"GH_TOKEN", "GITHUB_TOKEN", "GITLAB_TOKEN", "AWS_SECRET_ACCESS_KEY", "SSH_AUTH_SOCK", "A_PERSONS_OWN",
	"ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDECODE", "ABCD_STAGE_HOME", "GOCACHE",
	"PATH_", "_PATH", "PATHS", "Path", "path", "Home", "home", "HOME2", "XHOME", "LC_ALL_", "LC_A_PERSONS_OWN", "LC_",
	"Http_Proxy", "HTTP_PROXY_", "ALL_PROXY", "all_proxy", "goproxy", "GOPROXY_", "GOFLAGS_KEY",
	"openrouter_api_key", "OPENROUTER_API_KEY_", "XOPENROUTER_API_KEY", "OPENROUTER_API_KEYS",
}

// cellProviders is a machine with one provider of each kind a cell's route
// can name, each on a key of its own, and a local server that needs none.
const cellProviders = `{"oracle":{"api":{` +
	`"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic-main","models":["claude-opus"]},` +
	`"gateway":{"base_url":"https://gateway.example.invalid/v1","key":"gateway","models":["claude-opus"]},` +
	`"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"]},` +
	`"pointed":{"base_url":"https://pointed.example.invalid/v1","key":"pointed","models":["m"]},` +
	`"unset":{"base_url":"https://unset.example.invalid/v1","key":"unset","models":["m"]},` +
	`"openai":{"base_url":"https://api.openai.com/v1","key":"openai","models":["m"]},` +
	`"open":{"base_url":"https://open.example.invalid/v1","models":["m"]},` +
	`"home-server":{"base_url":"http://127.0.0.1:11535/v1","key":"home-server","models":["qwen"]},` +
	`"local":{"base_url":"http://localhost:11434/v1","models":["qwen"]}}},` +
	`"runner":{"claude":{},"opencode":{}}}`

// cellMachine is cellProviders loaded for a home holding a key for each
// provider that names one but unset and openai, made at run time, and the keys by name.
func cellMachine(t *testing.T) (*Config, map[string]string) {
	t.Helper()
	r := roots(t, cellProviders, "")
	keys := map[string]string{}
	for i, name := range []string{"anthropic-main", "gateway", "openrouter", "home-server"} {
		keys[name] = testsecret.Synthetic(uint64(900+i), 40)
		if _, err := credential.Set(r.Home, name, credential.Choice{Home: credential.HomeABCD, Value: keys[name]}); err != nil {
			t.Fatal(err)
		}
	}
	keys["pointed"] = testsecret.Synthetic(950, 40)
	t.Setenv("WORK_LLM_KEY", keys["pointed"])
	if _, err := credential.Set(r.Home, "pointed", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: "WORK_LLM_KEY"}}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(r)
	if err != nil {
		t.Fatal(err)
	}
	return c, keys
}

// routeCell routes role as a run's declaration does: the route's own text,
// read by the parser that reads a declared cell's.
func routeCell(c *Config, role, runner, model string) error {
	text := role + "=runner:" + runner
	if model != "" {
		text += "@" + model
	}
	routes, err := oracle.ParseRunnerRoutes([]string{text}, []string{role})
	if err != nil {
		return err
	}
	return c.OverrideCell(routes)
}

// cellRoutes is a cell of each route and the one key's variable it holds, ""
// for none, in a shell that holds a value under every variable a key could
// arrive in (allKeyVars).
var cellRoutes = []struct{ name, runner, model, key string }{
	{"claude on its own vendor", Claude, "anthropic/claude-opus", "ANTHROPIC_API_KEY"},
	{"opencode on OpenRouter", OpenCode, "openrouter/vendor/model", "OPENROUTER_API_KEY"},
	{"opencode on claude's vendor", OpenCode, "anthropic/claude-opus", "ANTHROPIC_API_KEY"},
	{"opencode on a key kept in a variable", OpenCode, "pointed/m", "WORK_LLM_KEY"},
	{"opencode on a vendor's own key the store lacks", OpenCode, "openai/m", "OPENAI_API_KEY"},
	{"opencode on a local server with a key", OpenCode, "home-server/qwen", "HOME_SERVER_API_KEY"},
	{"opencode on a local server with none", OpenCode, "local/qwen", ""},
}

// allKeyVars are the variables any route of cellProviders could be handed its
// key in: the person's shell holds every one.
var allKeyVars = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_MAIN_API_KEY", "GATEWAY_API_KEY", "OPENROUTER_API_KEY", "POINTED_API_KEY",
	"UNSET_API_KEY", "OPEN_API_KEY", "HOME_SERVER_API_KEY", "LOCAL_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY"}

// TestACellOfEachRouteHoldsTheListAndItsOwnKey: a cell started through a
// stand-in harness that prints the names it was given holds exactly the list,
// its adapter's switches and its own route's key, as a builder and as a
// reviewer, in every process opencode is started for.
func TestACellOfEachRouteHoldsTheListAndItsOwnKey(t *testing.T) {
	for _, tc := range cellRoutes {
		for _, role := range []string{"implementer", "ruthless-reviewer"} {
			t.Run(tc.name+"/"+role, func(t *testing.T) {
				f := newFake(t, "names", Claude, OpenCode)
				for _, n := range carriedNames {
					switch n {
					case "PATH", "HOME", "TMPDIR":
					case "GOMAXPROCS":
						t.Setenv(n, "2")
					default:
						t.Setenv(n, "")
					}
				}
				t.Setenv("TMPDIR", t.TempDir())
				for _, n := range slices.Concat(neverCarried, allKeyVars) {
					t.Setenv(n, "a-value-never-passed")
				}
				c, _ := cellMachine(t)
				if err := routeCell(c, role, tc.runner, tc.model); err != nil {
					t.Fatal(err)
				}
				h := newHarness(t, c, false)
				h.d.Cell = true
				out, err := h.d.Dispatch(context.Background(), f.request(role))
				if err != nil || out.Failure != nil {
					t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
				}
				want := slices.Concat(carriedNames, []string{fakeModeEnv, fakeLogEnv})
				if tc.key != "" {
					want = append(want, tc.key)
				}
				started := []string{"claude-print"}
				if tc.runner == OpenCode {
					started = []string{"opencode-run", "opencode-debug-agent"}
					want = append(want, "OPENCODE_CONFIG", "OPENCODE_DISABLE_PROJECT_CONFIG", "OPENCODE_DISABLE_CLAUDE_CODE", "OPENCODE_DISABLE_EXTERNAL_SKILLS")
					if tc.key != "" {
						started = append(started, "opencode-debug-config")
					}
				}
				slices.Sort(want)
				for _, s := range started {
					want := want
					if strings.HasPrefix(s, "opencode-debug") {
						// What opencode is only asked is asked without the key.
						want = slices.DeleteFunc(slices.Clone(want), func(n string) bool { return n == tc.key })
					}
					raw, err := os.ReadFile(filepath.Join(f.log, s+".names"))
					if err != nil {
						t.Fatalf("the stand-in was not started for %s: %v", s, err)
					}
					if got := strings.Split(string(raw), "\n"); !slices.Equal(got, want) {
						t.Errorf("%s was given\n%q\nwant\n%q", s, got, want)
					}
				}
			})
		}
	}
}

// TestALaunchOutsideACellIsGivenNoKey: only a cell is handed its route's key.
func TestALaunchOutsideACellIsGivenNoKey(t *testing.T) {
	f := newFake(t, "names", OpenCode)
	t.Setenv("OPENROUTER_API_KEY", "") // put back when the test ends
	os.Unsetenv("OPENROUTER_API_KEY")
	c, _ := cellMachine(t)
	if err := routeCell(c, "implementer", OpenCode, "openrouter/vendor/model"); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, c, true)
	if out, err := h.d.Dispatch(context.Background(), f.request("implementer")); err != nil || out.Failure != nil {
		t.Fatalf("the lane did not run: %v %+v", err, out.Failure)
	}
	raw, err := os.ReadFile(filepath.Join(f.log, "opencode-run.names"))
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(strings.Split(string(raw), "\n"), "OPENROUTER_API_KEY") {
		t.Fatal("a launch outside a cell was handed its route's key")
	}
}

// dispatchCell runs role's cell through runner at model on c, and returns what
// came of it with the harness the dispatch was made on.
func dispatchCell(t *testing.T, f fakeEnv, c *Config, role, runner, model string) (*harness, Outcome, error) {
	t.Helper()
	if err := routeCell(c, role, runner, model); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, c, false)
	h.d.Cell = true
	out, err := h.d.Dispatch(context.Background(), f.request(role))
	return h, out, err
}

// ranWith is the key the stand-in's run held, as NAME=<sum of its value>, ""
// for none and "not started" where it never ran.
func ranWith(t *testing.T, f fakeEnv, runner string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.log, map[string]string{Claude: "claude-print.sums", OpenCode: "opencode-run.sums"}[runner]))
	if err != nil {
		return "not started"
	}
	return string(raw)
}

// TestACellsKeyIsItsOwnRoutes: the value a cell is handed is the one its own
// block names in the store, over whatever the person's shell holds under that
// name; where the store holds none it is the shell's own value of a vendor's
// variable at that vendor's address, and where neither does, or the block
// names no key, opencode is refused (TestAnOpencodeCellWithNoKeyAbcdHoldsIsRefused),
// but for a server on this machine.
func TestACellsKeyIsItsOwnRoutes(t *testing.T) {
	for _, tc := range []struct{ name, runner, model, env, want, from string }{
		{"claude's from the store", Claude, "anthropic/claude-opus", "theirs", "ANTHROPIC_API_KEY", "anthropic-main"},
		{"OpenRouter's from the store", OpenCode, "openrouter/vendor/model", "theirs", "OPENROUTER_API_KEY", "openrouter"},
		{"one kept in a variable", OpenCode, "pointed/m", "theirs", "WORK_LLM_KEY", "pointed"},
		{"a local server's from the store", OpenCode, "home-server/qwen", "theirs", "HOME_SERVER_API_KEY", "home-server"},
		{"a vendor's own the store lacks, from the shell", OpenCode, "openai/m", "theirs", "OPENAI_API_KEY", ""},
		{"one a local server does not need", OpenCode, "local/qwen", "theirs", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "names", Claude, OpenCode)
			shell := ""
			if tc.env != "" {
				shell = testsecret.Synthetic(970, 40)
			}
			for _, n := range allKeyVars {
				t.Setenv(n, shell)
			}
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", tc.runner, tc.model)
			if err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
			want := ""
			if tc.want != "" {
				value := shell
				if tc.from != "" {
					value = keys[tc.from]
				}
				want = tc.want + "=" + sumOf(value)
			}
			if got := ranWith(t, f, tc.runner); got != want {
				t.Errorf("the cell held %q, want %q", got, want)
			}
		})
	}
}

// cellRefused fails the test unless err is the run's error, saying each of
// says, with nothing started and nothing scored, and no value of keys in it.
func cellRefused(t *testing.T, f fakeEnv, runner string, out Outcome, err error, keys map[string]string, says ...string) {
	t.Helper()
	if err == nil || out.Failure != nil {
		t.Fatalf("want the run's error, got %v %+v", err, out.Failure)
	}
	for _, s := range says {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("the refusal does not say %q: %v", s, err)
		}
	}
	for name, v := range keys {
		if v != "" && strings.Contains(err.Error(), v) {
			t.Errorf("the refusal carries the value of %s", name)
		}
	}
	if got := ranWith(t, f, runner); got != "not started" {
		t.Error("the harness was started")
	}
}

// claudeCells is a machine whose claude cells' blocks sit at addresses that
// are, and are not, the one the claude harness calls.
const claudeCells = `{"oracle":{"api":{` +
	`"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic-main","models":["m"]},` +
	`"keyless":{"base_url":"https://api.anthropic.com/v1","models":["m"]},` +
	`"gateway":{"base_url":"https://gateway.example.invalid/v1","key":"gateway","models":["m"]},` +
	`"port":{"base_url":"https://api.anthropic.com:8443/v1","key":"gateway","models":["m"]},` +
	`"open":{"base_url":"https://open.example.invalid/v1","models":["m"]}}},` +
	`"runner":{"claude":{},"opencode":{}}}`

// TestAClaudeCellRunsOnlyWithAKeyForAnthropicsAddress: the claude harness in a
// cell calls Anthropic's own address, since no variable points it elsewhere,
// and signs in with a key alone. A block at another address, or no key in the
// store or the shell, ends the dispatch with nothing started and nothing
// scored, and the refusal names a way through that a judge can take too.
func TestAClaudeCellRunsOnlyWithAKeyForAnthropicsAddress(t *testing.T) {
	const at = "https://api.anthropic.com/v1"
	for _, tc := range []struct {
		name, model   string
		store, shell  bool
		settings      string
		checkout      bool   // the settings are the checkout's, not the person's
		managed       string // the settings are an organisation's, in this file
		sent          bool   // the settings are the ones claude keeps of an organisation's server
		refused, want string
	}{
		{name: "a key in the store", model: "anthropic/m", store: true, want: "store"},
		{name: "a key in the shell alone", model: "anthropic/m", shell: true, want: "shell"},
		{name: "a block that names no key, one in the shell", model: "keyless/m", shell: true, want: "shell"},
		{name: "no key anywhere", model: "anthropic/m", refused: "abcd ahoy credential anthropic-main"},
		{name: "a block that names no key, and none in the shell", model: "keyless/m", refused: "abcd ahoy credential keyless"},
		{name: "a gateway's key", model: "gateway/m", store: true, shell: true, refused: at},
		{name: "another port", model: "port/m", store: true, shell: true, refused: at},
		{name: "a gateway with no key, one in the shell", model: "open/m", shell: true, refused: at},
		{name: "settings that point claude elsewhere", model: "anthropic/m", store: true, refused: "ANTHROPIC_BASE_URL",
			settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "settings that point claude at its own address", model: "anthropic/m", store: true, want: "store",
			settings: `{"env":{"ANTHROPIC_BASE_URL":"https://api.anthropic.com/"}}`},
		{name: "a checkout's settings, which a cell is started without", model: "anthropic/m", store: true, want: "store",
			checkout: true, settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "settings with a key of their own", model: "anthropic/m", store: true, refused: "ANTHROPIC_API_KEY",
			settings: `{"env":{"ANTHROPIC_API_KEY":"a-value-never-said"}}`},
		{name: "settings that empty the key", model: "anthropic/m", shell: true, refused: "ANTHROPIC_API_KEY",
			settings: `{"env":{"ANTHROPIC_API_KEY":""}}`},
		{name: "settings with a token", model: "anthropic/m", store: true, refused: "ANTHROPIC_AUTH_TOKEN",
			settings: `{"env":{"ANTHROPIC_AUTH_TOKEN":"a-value-never-said"}}`},
		{name: "settings with a sign-in", model: "anthropic/m", store: true, refused: "CLAUDE_CODE_OAUTH_TOKEN",
			settings: `{"env":{"CLAUDE_CODE_OAUTH_TOKEN":"a-value-never-said"}}`},
		{name: "settings with headers", model: "anthropic/m", store: true, refused: "ANTHROPIC_CUSTOM_HEADERS",
			settings: `{"env":{"ANTHROPIC_CUSTOM_HEADERS":"x-api-key: a-value-never-said"}}`},
		{name: "settings with a key helper", model: "anthropic/m", store: true, refused: "apiKeyHelper",
			settings: `{"apiKeyHelper":"a-value-never-said"}`},
		{name: "settings that sign in with a cloud", model: "anthropic/m", store: true, refused: "CLAUDE_CODE_USE_BEDROCK",
			settings: `{"env":{"CLAUDE_CODE_USE_BEDROCK":1}}`},
		{name: "settings that turn a cloud off", model: "anthropic/m", store: true, want: "store",
			settings: `{"env":{"CLAUDE_CODE_USE_BEDROCK":"0","ANTHROPIC_AUTH_TOKEN":"","A_PERSONS_OWN":"x"},"apiKeyHelper":""}`},
		{name: "an organisation's address", model: "anthropic/m", store: true, refused: "ANTHROPIC_BASE_URL", managed: "managed-settings.json",
			settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "an organisation's key helper, in a part of its settings", model: "anthropic/m", store: true, refused: "apiKeyHelper",
			managed: "managed-settings.d/10-keys.json", settings: `{"apiKeyHelper":"a-value-never-said"}`},
		{name: "an organisation's settings with none of it", model: "anthropic/m", store: true, want: "store",
			managed: "managed-settings.json", settings: `{"permissions":{"deny":["WebFetch"]}}`},
		{name: "an organisation's settings that do not read", model: "anthropic/m", store: true, refused: "managed-settings.json",
			managed: "managed-settings.json", settings: `{"env":`},
		{name: "an organisation's program that works its settings out", model: "anthropic/m", store: true, refused: "policyHelper",
			managed: "managed-settings.json", settings: `{"policyHelper":{"path":"/a-value-never-said"}}`},
		{name: "that program in the person's own settings, which claude does not run", model: "anthropic/m", store: true, want: "store",
			settings: `{"policyHelper":{"path":"/a-value-never-said"}}`},
		{name: "settings an organisation's server sent", model: "anthropic/m", store: true, refused: "remote-settings.json", sent: true,
			settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "settings an organisation's server sent with none of it", model: "anthropic/m", store: true, want: "store", sent: true,
			settings: `{"permissions":{"deny":["WebFetch"]}}`},
		{name: "settings that do not read", model: "anthropic/m", store: true, refused: "settings.json", settings: `{"env":`},
	} {
		for _, role := range []string{"implementer", "ruthless-reviewer"} {
			t.Run(tc.name+"/"+role, func(t *testing.T) {
				f := newFake(t, "names", Claude)
				home := t.TempDir()
				t.Setenv("HOME", home)
				organisations := t.TempDir()
				t.Cleanup(ClaudeManagedSettingsForTest(organisations))
				if tc.managed != "" {
					at := filepath.Join(organisations, tc.managed)
					if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(at, []byte(tc.settings), 0o600); err != nil {
						t.Fatal(err)
					}
				} else if tc.settings != "" {
					dir := home
					if tc.checkout {
						dir = f.repo
					}
					if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o700); err != nil {
						t.Fatal(err)
					}
					name := "settings.json"
					if tc.sent {
						name = "remote-settings.json"
					}
					if err := os.WriteFile(filepath.Join(dir, ".claude", name), []byte(tc.settings), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				r := roots(t, claudeCells, "")
				keys := map[string]string{}
				t.Setenv("ANTHROPIC_API_KEY", "")
				if tc.shell {
					keys["shell"] = testsecret.Synthetic(980, 40)
					t.Setenv("ANTHROPIC_API_KEY", keys["shell"])
				}
				if tc.store {
					keys["store"] = testsecret.Synthetic(981, 40)
					for _, name := range []string{"anthropic-main", "gateway"} {
						if _, err := credential.Set(r.Home, name, credential.Choice{Home: credential.HomeABCD, Value: keys["store"]}); err != nil {
							t.Fatal(err)
						}
					}
				}
				c, err := Load(r)
				if err != nil {
					t.Fatal(err)
				}
				_, out, err := dispatchCell(t, f, c, role, Claude, tc.model)
				if tc.refused != "" {
					cellRefused(t, f, Claude, out, err, keys, tc.refused)
					if strings.Contains(err.Error(), "a-value-never-said") {
						t.Error("the refusal carries a setting's value")
					}
					if strings.Contains(err.Error(), "through opencode") {
						t.Errorf("a judge cannot take the way through: %v", err)
					}
					return
				}
				if err != nil || out.Failure != nil {
					t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
				}
				if got := ranWith(t, f, Claude); got != "ANTHROPIC_API_KEY="+sumOf(keys[tc.want]) {
					t.Errorf("the cell did not hold the %s's key: %q", tc.want, got)
				}
				if !slices.Contains(f.argv(t, Claude), userSettingsOnly) {
					t.Error("the cell was started with the checkout's settings, which can name another address")
				}
			})
		}
	}
}

// TestADeviceProfilesSettingsForClaudeRefuseACell: macOS keeps the settings a
// device-management profile gives claude in a property list, one for everybody
// on the machine and one for each person: both are read as the settings files
// are, and one that does not read refuses the cell.
func TestADeviceProfilesSettingsForClaudeRefuseACell(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS has managed preferences")
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	const open = `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict>`
	for _, tc := range []struct{ name, at, plist, refused string }{
		{"an address", "", open + `<key>env</key><dict><key>ANTHROPIC_BASE_URL</key><string>https://gateway.example.invalid</string></dict></dict></plist>`, "ANTHROPIC_BASE_URL"},
		{"a key helper, for one person", me.Username, open + `<key>apiKeyHelper</key><string>a-value-never-said</string></dict></plist>`, "apiKeyHelper"},
		{"a key helper, for another person", "somebody-else", open + `<key>apiKeyHelper</key><string>a-value-never-said</string></dict></plist>`, ""},
		{"none of it", "", open + `<key>permissions</key><dict><key>deny</key><array><string>WebFetch</string></array></dict></dict></plist>`, ""},
		{"one that does not read", "", `{"env":`, "com.anthropic.claudecode.plist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "names", Claude)
			organisations := t.TempDir()
			t.Cleanup(ClaudeManagedSettingsForTest(organisations))
			at := filepath.Join(organisations, "Managed Preferences", tc.at, "com.anthropic.claudecode.plist")
			if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(at, []byte(tc.plist), 0o600); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(tc.plist, "<") {
				// As a profile's is kept.
				if out, err := exec.Command("/usr/bin/plutil", "-convert", "binary1", at).CombinedOutput(); err != nil {
					t.Fatalf("plutil: %v %s", err, out)
				}
			}
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", Claude, "anthropic/claude-opus")
			if tc.refused != "" {
				keys["profile"] = "a-value-never-said"
				cellRefused(t, f, Claude, out, err, keys, tc.refused)
				return
			}
			if err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
		})
	}
}

// TestAPersonsDeviceProfileIsNamedWithoutTheirLogin: macOS keeps it in a folder
// named for the account's login, which none of the three refusals over it prints.
func TestAPersonsDeviceProfileIsNamedWithoutTheirLogin(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS has managed preferences")
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	const open = `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict>`
	for says, plist := range map[string]string{
		"cannot be read":    `{"env":`,
		"sets policyHelper": open + `<key>policyHelper</key><string>/x</string></dict></plist>`,
		"sets apiKeyHelper": open + `<key>apiKeyHelper</key><string>/x</string></dict></plist>`,
	} {
		organisations := t.TempDir()
		t.Cleanup(ClaudeManagedSettingsForTest(organisations))
		at := filepath.Join(organisations, "Managed Preferences", me.Username, "com.anthropic.claudecode.plist")
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(plist), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("HOME", t.TempDir())
		err := claudeOwnSignIn()
		if err == nil || !strings.Contains(err.Error(), says) || !strings.Contains(err.Error(), "Managed Preferences/<you>/com.anthropic.claudecode.plist") ||
			strings.Contains(err.Error(), "/"+me.Username+"/com.anthropic") {
			t.Errorf("the refusal that the profile %s = %v; want it named without the login", says, err)
		}
	}
}

// TestAProviderBlockOpencodeHoldsMoreOfIsRefused: what opencode holds for the
// key's provider is the block abcd wrote, member for member, the key's reading
// empty, since it is not there yet. One more, one fewer or one that differs
// ends the dispatch as the run's error, naming the member and never its value.
func TestAProviderBlockOpencodeHoldsMoreOfIsRefused(t *testing.T) {
	for mode, member := range map[string]string{
		"settings-key":           "options.apiKey",
		"settings-headers":       "options.headers",
		"settings-name":          "name",
		"settings-model":         "models.another",
		"settings-model-package": "models.vendor/model.provider",
		"settings-fewer":         "models.vendor/model",
		"settings-long":          "member",
	} {
		t.Run(mode, func(t *testing.T) {
			f := newFake(t, mode, OpenCode)
			t.Setenv("OPENROUTER_API_KEY", "")
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model")
			cellRefused(t, f, OpenCode, out, err, keys, "openrouter", member)
			if strings.Contains(err.Error(), "a-value-never-kept") || strings.ContainsAny(err.Error(), "\x1b\n") || len(err.Error()) > 1000 {
				t.Errorf("the refusal carries a value, or a name as it stands: %q", err)
			}
		})
	}
}

// TestAKeyABlockNamesAndTheStoreLacksIsNotTakenFromTheShell: nothing ties a
// shell's variable to the key a block names, though it is called after the
// block, so it is not handed over in its place: the refusal says how to store
// that key, its value or a pointer to the variable. A vendor's own key at its
// own address is handed over as it was.
func TestAKeyABlockNamesAndTheStoreLacksIsNotTakenFromTheShell(t *testing.T) {
	for _, tc := range []struct{ name, provider, base, variable, want string }{
		{"a gateway's", "corp", "https://gateway.example.invalid/v1", "CORP_API_KEY", "refused"},
		{"another vendor's, under its name", "groq", "https://gateway.example.invalid/v1", "GROQ_API_KEY", "refused"},
		{"a server's on this machine", "box", "http://127.0.0.1:11434/v1", "BOX_API_KEY", "refused"},
		{"a vendor's own at its own address", "openrouter", "https://openrouter.ai/api/v1", "OPENROUTER_API_KEY", "shell"},
		{"one pointed at the variable", "corp", "https://gateway.example.invalid/v1", "CORP_API_KEY", "pointed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "names", OpenCode)
			shell := testsecret.Synthetic(978, 40)
			t.Setenv(tc.variable, shell)
			r := roots(t, `{"oracle":{"api":{"`+tc.provider+`":{"base_url":"`+tc.base+`","key":"mine","models":["m"]}}},"runner":{"opencode":{}}}`, "")
			if tc.want == "pointed" {
				if _, err := credential.Set(r.Home, "mine", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: tc.variable}}); err != nil {
					t.Fatal(err)
				}
			}
			c, err := Load(r)
			if err != nil {
				t.Fatal(err)
			}
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, tc.provider+"/m")
			if tc.want == "refused" {
				cellRefused(t, f, OpenCode, out, err, map[string]string{"shell": shell}, "mine", tc.variable,
					"`abcd ahoy credential mine`", "`abcd ahoy credential mine --home external --env "+tc.variable+"`")
				return
			}
			if err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
			if got := ranWith(t, f, OpenCode); got != tc.variable+"="+sumOf(shell) {
				t.Errorf("the cell held %q", got)
			}
		})
	}
}

// TestAKeyGoesOnlyToItsBlocksAddress: opencode is told the block's address in
// the run's own file, and the package that calls it, and asked, without the key,
// which its settings come to. Another address or package ends the dispatch as
// the run's error; where no answer can be read at all, the copy is not
// started. Either way the run never starts and the ledger's entry holds no key.
func TestAKeyGoesOnlyToItsBlocksAddress(t *testing.T) {
	for _, mode := range []string{"address-elsewhere", "address-other-case", "address-unnamed", "address-package", "address-garbage", "address-fails"} {
		t.Run(mode, func(t *testing.T) {
			f := newFake(t, mode, OpenCode)
			t.Setenv("OPENROUTER_API_KEY", "")
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model")
			var said string
			// An answer that cannot be read at all is refused at the first thing
			// read from it, the person's default agent, so the copy is not
			// started.
			if mode == "address-garbage" || mode == "address-fails" {
				if err != nil || out.Failure == nil || out.Failure.NotRun() != NotRunUnstarted ||
					!strings.Contains(out.Failure.Detail, "default_agent") {
					t.Fatalf("want the cell not started, naming default_agent, got %v %+v", err, out.Failure)
				}
				if ranWith(t, f, OpenCode) != "not started" {
					t.Error("the harness was started")
				}
				said = out.Failure.Detail
				for name, v := range keys {
					if v != "" && strings.Contains(said, v) {
						t.Errorf("the refusal carries the value of %s", name)
					}
				}
			} else {
				cellRefused(t, f, OpenCode, out, err, keys, "openrouter", "address")
				said = err.Error()
			}
			if strings.Contains(said, "a-value-never-kept") {
				t.Error("the refusal carries what opencode printed")
			}
			if e := oneEntry(t, c); e.Key != "" || e.Route == RouteKey || e.Outcome != OutcomeFailed {
				t.Errorf("the entry says a key was handed over: %+v", e)
			}
		})
	}
}

// TestAKeyedCellsFileNamesTheBlocksAddressAndNoKey: the file a keyed opencode
// cell reads holds its block's address and the key's variable, never its
// value, a provider pin beside them, and a cell handed no key is written the
// file it always was.
func TestAKeyedCellsFileNamesTheBlocksAddressAndNoKey(t *testing.T) {
	pinned := strings.Replace(cellProviders, `"key":"openrouter","models":["vendor/model"]`,
		`"key":"openrouter","models":["vendor/model"],"pins":{"vendor/model":{"order":["provider-a"],"quantizations":["fp8"],"canonical_slug":"vendor/model-1"}}`, 1)
	if pinned == cellProviders {
		t.Fatal("no pin was written")
	}
	for _, tc := range []struct{ name, machine, model, want string }{
		{"keyed", cellProviders, "openrouter/vendor/model",
			`{"openrouter":{"npm":"@openrouter/ai-sdk-provider","options":{"baseURL":"https://openrouter.ai/api/v1","apiKey":"{env:OPENROUTER_API_KEY}"},"models":{"vendor/model":{}}}}`},
		{"keyed, through the package its name means nothing to", cellProviders, "pointed/m",
			`{"pointed":{"npm":"@ai-sdk/openai-compatible","options":{"baseURL":"https://pointed.example.invalid/v1","apiKey":"{env:WORK_LLM_KEY}"},"models":{"m":{}}}}`},
		{"keyed and pinned", pinned, "openrouter/vendor/model",
			`{"openrouter":{"npm":"@openrouter/ai-sdk-provider","options":{"baseURL":"https://openrouter.ai/api/v1","apiKey":"{env:OPENROUTER_API_KEY}"},` +
				`"models":{"vendor/model":{"options":{"provider":{"order":["provider-a"],"allow_fallbacks":false,"require_parameters":true,"data_collection":"deny","quantizations":["fp8"]}}}}}}`},
		{"no key", cellProviders, "local/qwen", ``},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "ok", OpenCode)
			r := roots(t, tc.machine, "")
			key := testsecret.Synthetic(982, 40)
			if _, err := credential.Set(r.Home, "openrouter", credential.Choice{Home: credential.HomeABCD, Value: key}); err != nil {
				t.Fatal(err)
			}
			t.Setenv("WORK_LLM_KEY", key)
			if _, err := credential.Set(r.Home, "pointed", credential.Choice{Home: credential.HomeExternal, Pointer: credential.Pointer{Env: "WORK_LLM_KEY"}}); err != nil {
				t.Fatal(err)
			}
			c, err := Load(r)
			if err != nil {
				t.Fatal(err)
			}
			if _, out, err := dispatchCell(t, f, c, "implementer", OpenCode, tc.model); err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
			raw, err := os.ReadFile(filepath.Join(f.log, "opencode.config.json"))
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Provider json.RawMessage `json:"provider"`
			}
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if string(got.Provider) != tc.want {
				t.Errorf("the file's provider is\n%s\nwant\n%s", got.Provider, tc.want)
			}
			if strings.Contains(string(raw), key) {
				t.Error("the file holds the key")
			}
		})
	}
}

// TestAKeyOpencodeWouldReadAsPartOfItsFileIsNotHandedOver: opencode puts the
// variable's value into its configuration's text as it stands, so a value that
// could close the string or open a substitution is refused.
func TestAKeyOpencodeWouldReadAsPartOfItsFileIsNotHandedOver(t *testing.T) {
	for _, part := range []string{`"`, `\`, "{", "}"} {
		f := newFake(t, "names", OpenCode)
		key := testsecret.Synthetic(983, 20) + part + testsecret.Synthetic(984, 20)
		c, _ := cellMachine(t)
		t.Setenv("WORK_LLM_KEY", key)
		_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "pointed/m")
		cellRefused(t, f, OpenCode, out, err, map[string]string{"pointed": key}, "pointed")
	}
}

// TestAVendorsOwnKeyInTheShellStaysWithItsVendor: a variable a vendor's own
// tools read holds that vendor's key, so the shell's value of it is handed to
// no other address, whatever a block is called.
func TestAVendorsOwnKeyInTheShellStaysWithItsVendor(t *testing.T) {
	for _, tc := range []struct{ provider, variable, host string }{
		{"anthropic", "ANTHROPIC_API_KEY", "api.anthropic.com"},
		{"openai", "OPENAI_API_KEY", "api.openai.com"},
		{"openrouter", "OPENROUTER_API_KEY", "openrouter.ai"},
	} {
		for _, host := range []string{tc.host, "gateway.example.invalid"} {
			f := newFake(t, "names", OpenCode)
			shell := testsecret.Synthetic(985, 40)
			t.Setenv(tc.variable, shell)
			c, err := Load(roots(t, `{"oracle":{"api":{"`+tc.provider+`":{"base_url":"https://`+host+`/v1","key":"mine","models":["m"]}}},"runner":{"opencode":{}}}`, ""))
			if err != nil {
				t.Fatal(err)
			}
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, tc.provider+"/m")
			if host != tc.host {
				cellRefused(t, f, OpenCode, out, err, map[string]string{"shell": shell}, tc.variable, "abcd ahoy credential mine")
				continue
			}
			if err != nil || out.Failure != nil {
				t.Fatalf("%s: the cell did not run: %v %+v", tc.provider, err, out.Failure)
			}
			if got := ranWith(t, f, OpenCode); got != tc.variable+"="+sumOf(shell) {
				t.Errorf("%s: the cell held %q", tc.provider, got)
			}
		}
	}
}

// TestAKeyIsTakenOutOfAllACellLeaves: a model that repeats the key it can read
// leaves it in nothing abcd keeps: not the transcript, the answer, the answer's
// file or a failure's text. The transcript still reads as its events.
func TestAKeyIsTakenOutOfAllACellLeaves(t *testing.T) {
	for _, tc := range []struct{ mode, runner, model, key string }{
		{"tell", Claude, "anthropic/claude-opus", "anthropic-main"},
		{"tell", OpenCode, "openrouter/vendor/model", "openrouter"},
		{"tell-refused", OpenCode, "openrouter/vendor/model", "openrouter"},
		{"tell-fail", OpenCode, "openrouter/vendor/model", "openrouter"},
	} {
		t.Run(tc.mode+"/"+tc.runner, func(t *testing.T) {
			f := newFake(t, tc.mode, Claude, OpenCode)
			c, keys := cellMachine(t)
			key := keys[tc.key]
			if err := routeCell(c, "implementer", tc.runner, tc.model); err != nil {
				t.Fatal(err)
			}
			h := newHarness(t, c, false)
			h.d.Cell = true
			answered := ""
			h.d.Validate = func(_ string, req Request, ans Answer) error {
				raw, err := os.ReadFile(req.Receipt)
				if err != nil {
					return err
				}
				answered = string(raw)
				if tc.mode == "tell-refused" {
					return fmt.Errorf("the receipt is not the contract's shape: %s, %s", raw, ans.Text)
				}
				return nil
			}
			req := f.request("implementer")
			out, err := h.d.Dispatch(context.Background(), req)
			if err != nil || (out.Failure == nil) != (tc.mode == "tell") {
				t.Fatalf("the cell came out %v %+v", err, out.Failure)
			}
			if len(h.store.got) != 1 || !strings.Contains(string(h.store.got[0].raw), "it is [key redacted]") {
				t.Fatalf("the transcript does not say the key was taken out: %d kept", len(h.store.got))
			}
			file, err := os.ReadFile(req.Receipt)
			if err != nil {
				t.Fatal(err)
			}
			kept := map[string]string{"transcript": string(h.store.got[0].raw), "answer's file": string(file), "answer as checked": answered,
				"outcome": fmt.Sprintf("%+v %+v", out.Answer, out.Failure)}
			if out.Failure != nil && out.Failure.Seen != nil {
				kept["what the failure showed"] = fmt.Sprintf("%+v", *out.Failure.Seen)
			}
			entry, err := json.Marshal(oneEntry(t, c))
			if err != nil {
				t.Fatal(err)
			}
			kept["ledger's entry"] = string(entry)
			for what, text := range kept {
				if strings.Contains(text, key) {
					t.Errorf("the %s holds the key", what)
				}
			}
			for _, line := range strings.Split(strings.TrimSpace(string(h.store.got[0].raw)), "\n") {
				if strings.HasPrefix(line, stderrMarker) {
					break
				}
				if !json.Valid([]byte(line)) {
					t.Error("a line of the transcript is no longer an event")
				}
			}
		})
	}
}

// TestAKeySpelledAnotherWayIsTheCellsFailure: a key written so that only a
// reader of JSON sees it cannot be taken out by its value, so what holds it is
// not kept and the cell fails.
func TestAKeySpelledAnotherWayIsTheCellsFailure(t *testing.T) {
	for _, mode := range []string{"tell-escaped", "tell-answer-escaped"} {
		f := newFake(t, mode, OpenCode)
		c, _ := cellMachine(t)
		h, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model")
		if err != nil || out.Failure == nil || out.Failure.Reason != ReasonInvalid {
			t.Fatalf("%s: want the cell's failure, got %v %+v", mode, err, out.Failure)
		}
		if mode == "tell-escaped" && len(h.store.got) != 0 {
			t.Errorf("the transcript was kept: %d", len(h.store.got))
		}
	}
}

// TestTheLedgerNamesTheKeyACellWasHanded: an entry names the store's key by
// its configured name and the shell's by its variable, so the two are never
// added up as one, and never a value.
func TestTheLedgerNamesTheKeyACellWasHanded(t *testing.T) {
	for _, tc := range []struct{ runner, model, key string }{
		{Claude, "anthropic/claude-opus", "anthropic-main"},
		{OpenCode, "openrouter/vendor/model", "openrouter"},
		{OpenCode, "pointed/m", "pointed"},
		{OpenCode, "openai/m", "openai_api_key"},
		{OpenCode, "local/qwen", ""},
	} {
		f := newFake(t, "ok", Claude, OpenCode)
		t.Setenv("OPENAI_API_KEY", testsecret.Synthetic(986, 40))
		c, _ := cellMachine(t)
		if _, out, err := dispatchCell(t, f, c, "implementer", tc.runner, tc.model); err != nil || out.Failure != nil {
			t.Fatalf("%s: the cell did not run: %v %+v", tc.model, err, out.Failure)
		}
		e := oneEntry(t, c)
		if want := map[bool]string{true: RouteKey, false: RouteUnknown}[tc.key != ""]; e.Key != tc.key || e.Route != want {
			t.Errorf("%s: the entry names the key %q on the route %s, want %q on %s", tc.model, e.Key, e.Route, tc.key, want)
		}
	}
}

// TestAKeyThatCannotBeReadSafelyEndsTheDispatch: a store the credential reader
// refuses is the run's error, never a cell run without its key or scored.
func TestAKeyThatCannotBeReadSafelyEndsTheDispatch(t *testing.T) {
	f := newFake(t, "names", OpenCode)
	r := roots(t, cellProviders, "")
	if err := os.WriteFile(abcdhome.Path(r.Home, credential.StoreFileName), []byte(`{"openrouter":"x"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(abcdhome.Path(r.Home, credential.StoreFileName), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := routeCell(c, "implementer", OpenCode, "openrouter/vendor/model"); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, c, false)
	h.d.Cell = true
	out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
	if err == nil || out.Failure != nil || !strings.Contains(err.Error(), "0600") {
		t.Fatalf("want the store's refusal as the run's error, got %v %+v", err, out.Failure)
	}
	if _, err := os.Stat(filepath.Join(f.log, "opencode-run.names")); err == nil {
		t.Fatal("the harness was started")
	}
}

// TestACellIsNotStartedAwayFromThePersonsSettings: a variable that moves the
// settings a harness reads the person's own denials from is not on the list,
// so a cell would run without them: it is not started, and the variable is
// named and never its value. One that names the usual place moves nothing.
func TestACellIsNotStartedAwayFromThePersonsSettings(t *testing.T) {
	for _, tc := range []struct{ runner, model, name, usual string }{
		{OpenCode, "local/qwen", "XDG_CONFIG_HOME", ".config"},
		{OpenCode, "local/qwen", "XDG_DATA_HOME", ".local/share"},
		{OpenCode, "local/qwen", "XDG_CACHE_HOME", ".cache"},
		{OpenCode, "local/qwen", "XDG_STATE_HOME", ".local/state"},
		{Claude, "anthropic/claude-opus", "CLAUDE_CONFIG_DIR", ".claude"},
	} {
		for _, at := range []string{"", "usual", "elsewhere"} {
			t.Run(tc.name+" "+at, func(t *testing.T) {
				f := newFake(t, "names", Claude, OpenCode)
				home := t.TempDir()
				t.Setenv("HOME", home)
				value := map[string]string{"usual": filepath.Join(home, tc.usual) + "/", "elsewhere": filepath.Join(home, "elsewhere")}[at]
				t.Setenv(tc.name, value)
				c, _ := cellMachine(t)
				if err := routeCell(c, "implementer", tc.runner, tc.model); err != nil {
					t.Fatal(err)
				}
				h := newHarness(t, c, false)
				h.d.Cell = true
				out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
				if at != "elsewhere" {
					if err != nil || out.Failure != nil {
						t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
					}
					return
				}
				if err == nil || out.Failure != nil || !strings.Contains(err.Error(), tc.name) || strings.Contains(err.Error(), value) {
					t.Fatalf("want the run's error naming %s and not its value, got %v %+v", tc.name, err, out.Failure)
				}
				if left, _ := filepath.Glob(filepath.Join(f.log, "*.names")); len(left) != 0 {
					t.Fatalf("the harness was started: %q", left)
				}
			})
		}
	}
}

// TestACellNeedsAHomeToReadSettingsFrom: with no home, or a relative one, no
// variable can name the usual place in it, so a cell is not started.
func TestACellNeedsAHomeToReadSettingsFrom(t *testing.T) {
	for _, home := range []string{"", "home"} {
		f := newFake(t, "names", OpenCode)
		c, _ := cellMachine(t)
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", ".config")
		_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "local/qwen")
		cellRefused(t, f, OpenCode, out, err, nil, "HOME")
	}
}

// TestWhatAWalledLaunchCarriesIsUnchanged pins stageEnv, which a drive's
// walled launch and every cell share, entry for entry: the list passes as it
// stands, a proxy address passes without its user and password, one that holds
// some and does not parse is left out, and a near name, another case or
// anything unknown does not pass. A name held twice passes twice, as it did.
func TestWhatAWalledLaunchCarriesIsUnchanged(t *testing.T) {
	parent := []string{
		"PATH=/bin", "GH_TOKEN=x", "HTTPS_PROXY=http://someone:word@proxy.example.invalid:8080/p", "https_proxy=http://proxy.example.invalid:8080",
		"HTTP_PROXY=http://someone:word@[bad", "http_proxy=someone:word@proxy.example.invalid:8080", "NO_PROXY=localhost,.example.invalid",
		"no_proxy=a@b", "ALL_PROXY=http://proxy.example.invalid", "Https_Proxy=http://proxy.example.invalid",
		"GOPROXY=https://someone:word@mod.example.invalid|direct", "PATH=/second", "Path=/x", "PATHS=/x", "NOEQUALS", "PATH", "LC_ALL=C", "LC_X=C", "=odd",
	}
	want := []string{
		"PATH=/bin", "HTTPS_PROXY=http://proxy.example.invalid:8080/p", "https_proxy=http://proxy.example.invalid:8080", "NO_PROXY=localhost,.example.invalid",
		"GOPROXY=https://mod.example.invalid|direct", "PATH=/second", "PATH", "LC_ALL=C",
	}
	if got := stageEnv(parent); !slices.Equal(got, want) {
		t.Errorf("a walled launch carries\n%q\nwant\n%q", got, want)
	}
	if got := cellEnv(parent, ""); !slices.Equal(got, want) {
		t.Errorf("a cell with no key carries\n%q\nwant\n%q", got, want)
	}
	var all, carried []string
	for _, n := range carriedNames {
		all = append(all, n+"=v")
	}
	for _, kv := range stageEnv(slices.Concat(all, namesSet(neverCarried), namesSet(allKeyVars))) {
		name, _, _ := strings.Cut(kv, "=")
		if name != fakeModeEnv && name != fakeLogEnv {
			carried = append(carried, name)
		}
	}
	if !slices.Equal(carried, carriedNames) {
		t.Errorf("the list is %q, want %q", carried, carriedNames)
	}
}

// namesSet is each of names set to a value.
func namesSet(names []string) []string {
	var out []string
	for _, n := range names {
		out = append(out, n+"=v")
	}
	return out
}

// TestAProviderOpencodeSignsInItselfIsHandedNoKey: opencode has code of its own
// for these names, which signs in or calls an address whatever the block says,
// so a block so named is refused with the way round it.
func TestAProviderOpencodeSignsInItselfIsHandedNoKey(t *testing.T) {
	for _, name := range []string{"gitlab", "google-vertex", "google-vertex-anthropic"} {
		f := newFake(t, "names", OpenCode)
		r := roots(t, `{"oracle":{"api":{"`+name+`":{"base_url":"https://gateway.example.invalid/v1","key":"mine","models":["m"]}}},"runner":{"opencode":{}}}`, "")
		key := testsecret.Synthetic(987, 40)
		if _, err := credential.Set(r.Home, "mine", credential.Choice{Home: credential.HomeABCD, Value: key}); err != nil {
			t.Fatal(err)
		}
		c, err := Load(r)
		if err != nil {
			t.Fatal(err)
		}
		_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, name+"/m")
		cellRefused(t, f, OpenCode, out, err, map[string]string{"mine": key}, name, "another name")
	}
}

// TestASignInKeptInOpencodeIsNotTakenForTheKey: a sign-in the person made in
// opencode for the block's provider is used in place of the key a cell is
// handed, so the cell is refused, naming no value; a key kept there is not
// used, and neither is another provider's sign-in.
func TestASignInKeptInOpencodeIsNotTakenForTheKey(t *testing.T) {
	for _, tc := range []struct{ name, auth, refused string }{
		{"a sign-in", `{"openrouter":{"type":"oauth","access":"a-value-never-said","refresh":"a-value-never-said"}}`, "opencode auth logout"},
		{"one that does not read", `{"openrouter":`, "auth.json"},
		{"a key", `{"openrouter":{"type":"api","key":"a-value-never-said"}}`, ""},
		{"another provider's", `{"openai":{"type":"oauth","access":"a-value-never-said"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "names", OpenCode)
			at := filepath.Join(os.Getenv("HOME"), ".local", "share", "opencode")
			if err := os.MkdirAll(at, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(at, "auth.json"), []byte(tc.auth), 0o600); err != nil {
				t.Fatal(err)
			}
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model")
			if tc.refused == "" {
				if err != nil || out.Failure != nil {
					t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
				}
				return
			}
			keys["sign-in"] = "a-value-never-said"
			cellRefused(t, f, OpenCode, out, err, keys, "openrouter", tc.refused)
		})
	}
}

// TestABlockThatNamesNoKeyTakesOnlyItsVendorsOwnFromTheShell: a block that
// names no key is handed the shell's value only under a vendor's own variable
// at that vendor's own address.
func TestABlockThatNamesNoKeyTakesOnlyItsVendorsOwnFromTheShell(t *testing.T) {
	for _, tc := range []struct{ provider, variable, host, want string }{
		{"openrouter", "OPENROUTER_API_KEY", "openrouter.ai", "handed"},
		{"openrouter", "OPENROUTER_API_KEY", "gateway.example.invalid", "refused"},
		{"groq", "GROQ_API_KEY", "gateway.example.invalid", "refused"},
	} {
		t.Run(tc.provider+" at "+tc.host, func(t *testing.T) {
			f := newFake(t, "names", OpenCode)
			shell := testsecret.Synthetic(988, 40)
			t.Setenv(tc.variable, shell)
			c, err := Load(roots(t, `{"oracle":{"api":{"`+tc.provider+`":{"base_url":"https://`+tc.host+`/v1","models":["m"]}}},"runner":{"opencode":{}}}`, ""))
			if err != nil {
				t.Fatal(err)
			}
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, tc.provider+"/m")
			if tc.want == "refused" {
				cellRefused(t, f, OpenCode, out, err, map[string]string{"shell": shell}, tc.variable)
				return
			}
			if err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
			want := ""
			if tc.want == "handed" {
				want = tc.variable + "=" + sumOf(shell)
			}
			if got := ranWith(t, f, OpenCode); got != want {
				t.Errorf("the cell held %q, want %q", got, want)
			}
		})
	}
}

// TestAKeyTooShortToTakeOutGoesToThisMachineAlone: a value under the length
// taken out of what a cell leaves is refused, but for a server on this machine,
// where it is the word a server that checks no key is given.
func TestAKeyTooShortToTakeOutGoesToThisMachineAlone(t *testing.T) {
	f := newFake(t, "names", OpenCode)
	c, _ := cellMachine(t)
	t.Setenv("WORK_LLM_KEY", "seven77")
	_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "pointed/m")
	cellRefused(t, f, OpenCode, out, err, map[string]string{"pointed": "seven77"}, "pointed", "8 characters")

	f = newFake(t, "names", OpenCode)
	r := roots(t, cellProviders, "")
	if _, err := credential.Set(r.Home, "home-server", credential.Choice{Home: credential.HomeABCD, Value: "ollama"}); err != nil {
		t.Fatal(err)
	}
	if c, err = Load(r); err != nil {
		t.Fatal(err)
	}
	if _, out, err = dispatchCell(t, f, c, "implementer", OpenCode, "home-server/qwen"); err != nil || out.Failure != nil {
		t.Fatalf("the local cell did not run: %v %+v", err, out.Failure)
	}
}

// TestAnErrorThatCarriedTheKeyKeepsWhatItIs: taking the key out of an error's
// text leaves the failure it wraps, and what errors.Is reads of it, readable,
// the key in neither.
func TestAnErrorThatCarriedTheKeyKeepsWhatItIs(t *testing.T) {
	k := &handedKey{value: testsecret.Synthetic(989, 40)}
	was := failAt(ErrKilled, OpenCode, ReasonFailed, "it said %s", k.value)
	err := k.cleanErr(fmt.Errorf("the launch, under %s: %w", k.value, was))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFailed || !errors.Is(err, ErrKilled) {
		t.Fatalf("the error lost the failure it wraps: %#v", err)
	}
	for _, text := range []string{err.Error(), fl.Error(), fl.Detail} {
		if strings.Contains(text, k.value) || !strings.Contains(text, keyRedacted) {
			t.Error("the key is not taken out of the error")
		}
	}
	if err := k.cleanErr(fmt.Errorf("it ended, under %s: %w", k.value, context.Canceled)); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), k.value) {
		t.Errorf("an error that wraps no failure lost what it is: %v", err)
	}
}

// TestAnOpencodeCellWithNoKeyAbcdHoldsIsRefused: a cell on opencode is started
// only with a key abcd hands it, since opencode may otherwise use a sign-in of
// its own, outside every wall abcd keeps (iss-2612170927133953). Each of the
// three places that once launched it keyless refuses, with the way to store a
// key, and nothing is started; a server on this machine needs none.
func TestAnOpencodeCellWithNoKeyAbcdHoldsIsRefused(t *testing.T) {
	for _, tc := range []struct{ name, model, shell, says string }{
		{"a model that names no provider block (opencode's own default)", "", "", "abcd ahoy credential"},
		{"a block whose key neither the store nor the shell holds", "unset/m", "", "abcd ahoy credential unset"},
		{"a block with no key name, its variable no vendor's", "open/m", "OPEN_API_KEY", "abcd ahoy credential open"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "names", OpenCode)
			for _, n := range allKeyVars {
				t.Setenv(n, "")
			}
			shell := ""
			if tc.shell != "" {
				shell = testsecret.Synthetic(971, 40)
				t.Setenv(tc.shell, shell)
			}
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, tc.model)
			keys["shell"] = shell
			cellRefused(t, f, OpenCode, out, err, keys, tc.says)
		})
	}
}

// TestALocalOpencodeBlockStartsWithNoKey: a block for a server on this machine
// needs no key, whether it names one the store lacks or none.
func TestALocalOpencodeBlockStartsWithNoKey(t *testing.T) {
	for _, model := range []string{"local/qwen", "home-server/qwen"} {
		t.Run(model, func(t *testing.T) {
			f := newFake(t, "names", OpenCode)
			for _, n := range allKeyVars {
				t.Setenv(n, "")
			}
			r := roots(t, cellProviders, "")
			c, err := Load(r)
			if err != nil {
				t.Fatal(err)
			}
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, model)
			if err != nil || out.Failure != nil {
				t.Fatalf("the local cell did not run: %v %+v", err, out.Failure)
			}
			if got := ranWith(t, f, OpenCode); got != "" {
				t.Errorf("the local cell held %q, want none", got)
			}
		})
	}
}
