package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	`"open":{"base_url":"https://open.example.invalid/v1","models":["m"]},` +
	`"home-server":{"base_url":"http://127.0.0.1:11535/v1","key":"home-server","models":["qwen"]},` +
	`"local":{"base_url":"http://localhost:11434/v1","models":["qwen"]}}},` +
	`"runner":{"claude":{},"opencode":{}}}`

// cellMachine is cellProviders loaded for a home holding a key for each
// provider that names one but unset, made at run time, and the keys by name.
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
	{"opencode on a key that is not set", OpenCode, "unset/m", "UNSET_API_KEY"},
	{"opencode on a block that names no key", OpenCode, "open/m", "OPEN_API_KEY"},
	{"opencode on a local server with a key", OpenCode, "home-server/qwen", "HOME_SERVER_API_KEY"},
	{"opencode on a local server with none", OpenCode, "local/qwen", ""},
	{"opencode on its own default model", OpenCode, "", ""},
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
// name; where the store holds none it is the shell's own value of that one
// variable, and where neither does opencode is started with none.
func TestACellsKeyIsItsOwnRoutes(t *testing.T) {
	for _, tc := range []struct{ name, runner, model, env, want, from string }{
		{"claude's from the store", Claude, "anthropic/claude-opus", "theirs", "ANTHROPIC_API_KEY", "anthropic-main"},
		{"OpenRouter's from the store", OpenCode, "openrouter/vendor/model", "theirs", "OPENROUTER_API_KEY", "openrouter"},
		{"one kept in a variable", OpenCode, "pointed/m", "theirs", "WORK_LLM_KEY", "pointed"},
		{"a local server's from the store", OpenCode, "home-server/qwen", "theirs", "HOME_SERVER_API_KEY", "home-server"},
		{"one the store lacks, from the shell", OpenCode, "unset/m", "theirs", "UNSET_API_KEY", ""},
		{"one no block names, from the shell", OpenCode, "open/m", "theirs", "OPEN_API_KEY", ""},
		{"one neither holds", OpenCode, "unset/m", "", "", ""},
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
		in            string // "" for the person's home, else a file of the checkout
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
		{name: "a checkout's settings that point claude elsewhere", model: "anthropic/m", store: true, refused: "ANTHROPIC_BASE_URL",
			in: "settings.json", settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "a checkout's local settings that point claude elsewhere", model: "anthropic/m", store: true, refused: "ANTHROPIC_BASE_URL",
			in: "settings.local.json", settings: `{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`},
		{name: "settings that do not read", model: "anthropic/m", store: true, refused: "settings.json", settings: `{"env":`},
	} {
		for _, role := range []string{"implementer", "ruthless-reviewer"} {
			t.Run(tc.name+"/"+role, func(t *testing.T) {
				f := newFake(t, "names", Claude)
				home := t.TempDir()
				t.Setenv("HOME", home)
				if tc.settings != "" {
					dir, file := home, "settings.json"
					if tc.in != "" {
						dir, file = f.request(role).Dir, tc.in
					}
					if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, ".claude", file), []byte(tc.settings), 0o600); err != nil {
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
			})
		}
	}
}

// TestACheckoutsSettingsAreItsBuildersAlone: asked before a copy is claimed, a
// checkout whose own claude settings point claude elsewhere refuses a builder,
// which runs in a clone of it, and not a judge, which runs in a folder of
// abcd's.
func TestACheckoutsSettingsAreItsBuildersAlone(t *testing.T) {
	f := newFake(t, "names", Claude)
	t.Setenv("ANTHROPIC_API_KEY", testsecret.Synthetic(982, 40))
	if err := os.MkdirAll(filepath.Join(f.repo, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.repo, ".claude", "settings.json"),
		[]byte(`{"env":{"ANTHROPIC_BASE_URL":"https://gateway.example.invalid"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for role, refused := range map[string]bool{"implementer": true, "ruthless-reviewer": false} {
		c, err := Load(roots(t, claudeCells, ""))
		if err != nil {
			t.Fatal(err)
		}
		if err := routeCell(c, role, Claude, "anthropic/m"); err != nil {
			t.Fatal(err)
		}
		if err := c.CellReady(context.Background(), role, f.repo); (err != nil) != refused {
			t.Errorf("%s: refused %v, want %v: %v", role, err != nil, refused, err)
		}
	}
}

// TestAKeyGoesOnlyToItsBlocksAddress: opencode is told the block's address in
// the run's own file and asked, without the key, which it would use. Another
// address, or no answer it can be read from, ends the dispatch as the run's
// error with the run never started and no key in the ledger's entry.
func TestAKeyGoesOnlyToItsBlocksAddress(t *testing.T) {
	for _, mode := range []string{"address-elsewhere", "address-other-case", "address-unnamed", "address-garbage", "address-fails"} {
		t.Run(mode, func(t *testing.T) {
			f := newFake(t, mode, OpenCode)
			t.Setenv("OPENROUTER_API_KEY", "")
			c, keys := cellMachine(t)
			_, out, err := dispatchCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model")
			cellRefused(t, f, OpenCode, out, err, keys, "openrouter", "address")
			if strings.Contains(err.Error(), "a-value-never-kept") {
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
			`{"openrouter":{"options":{"baseURL":"https://openrouter.ai/api/v1","apiKey":"{env:OPENROUTER_API_KEY}"},"models":{"vendor/model":{}}}}`},
		{"keyed and pinned", pinned, "openrouter/vendor/model",
			`{"openrouter":{"options":{"baseURL":"https://openrouter.ai/api/v1","apiKey":"{env:OPENROUTER_API_KEY}"},` +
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
		{OpenCode, "unset/m", "unset_api_key"},
		{OpenCode, "local/qwen", ""},
	} {
		f := newFake(t, "ok", Claude, OpenCode)
		t.Setenv("UNSET_API_KEY", testsecret.Synthetic(986, 40))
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
