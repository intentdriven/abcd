package runner

import (
	"context"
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
// for none.
var cellRoutes = []struct{ name, runner, model, key string }{
	{"claude on its own vendor", Claude, "anthropic/claude-opus", "ANTHROPIC_API_KEY"},
	{"claude on a block that names no key", Claude, "open/m", ""},
	{"opencode on OpenRouter", OpenCode, "openrouter/vendor/model", "OPENROUTER_API_KEY"},
	{"opencode on claude's vendor", OpenCode, "anthropic/claude-opus", "ANTHROPIC_API_KEY"},
	{"opencode on a key kept in a variable", OpenCode, "pointed/m", "WORK_LLM_KEY"},
	{"opencode on a key that is not set", OpenCode, "unset/m", ""},
	{"opencode on a block that names no key", OpenCode, "open/m", ""},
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
					started = []string{"claude-debug", "opencode-run"}
					want = append(want, "OPENCODE_CONFIG", "OPENCODE_DISABLE_PROJECT_CONFIG", "OPENCODE_DISABLE_CLAUDE_CODE", "OPENCODE_DISABLE_EXTERNAL_SKILLS")
				}
				slices.Sort(want)
				for _, s := range started {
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

// TestACellsKeyIsItsOwnRoutes: the value a cell is handed is the one its own
// block names, under every variable a route can take, over whatever the
// parent holds under that name, once.
func TestACellsKeyIsItsOwnRoutes(t *testing.T) {
	c, keys := cellMachine(t)
	for _, tc := range []struct{ runner, model, want string }{
		{Claude, "anthropic/claude-opus", "ANTHROPIC_API_KEY=" + keys["anthropic-main"]},
		{OpenCode, "openrouter/vendor/model", "OPENROUTER_API_KEY=" + keys["openrouter"]},
		{OpenCode, "pointed/m", "WORK_LLM_KEY=" + keys["pointed"]},
		{OpenCode, "home-server/qwen", "HOME_SERVER_API_KEY=" + keys["home-server"]},
		{OpenCode, "unset/m", ""},
		{OpenCode, "local/qwen", ""},
		{Claude, "open/m", ""},
	} {
		key, err := c.cellKey(RunnerConfig{Name: tc.runner, Model: tc.model})
		if err != nil || key != tc.want {
			name, _, _ := strings.Cut(key, "=")
			t.Errorf("%s on %s: handed a key under %q, %v", tc.runner, tc.model, name, err)
			continue
		}
		name, _, _ := strings.Cut(tc.want, "=")
		want := []string{"PATH=/bin"}
		if key != "" {
			want = append(want, key)
		} else {
			name = "SOME_API_KEY"
		}
		got := cellEnv([]string{name + "=theirs", "PATH=/bin", name + "=theirs-again", "GH_TOKEN=x"}, key)
		if !slices.Equal(got, want) {
			t.Errorf("%s on %s: the cell holds %d entries, not the list and its key once", tc.runner, tc.model, len(got))
		}
	}
}

// TestAClaudeCellIsHandedAKeyOnlyForAnthropicsAddress: the claude harness in a
// cell calls Anthropic's own address, since the variable that points it
// elsewhere is not carried, so a block at another address, or a key that is
// not set, ends the dispatch with nothing started and nothing scored.
func TestAClaudeCellIsHandedAKeyOnlyForAnthropicsAddress(t *testing.T) {
	for _, tc := range []struct{ model, names string }{
		{"gateway/claude-opus", "gateway"},
		{"unset/m", "unset"},
	} {
		f := newFake(t, "names", Claude)
		c, keys := cellMachine(t)
		if err := routeCell(c, "implementer", Claude, tc.model); err != nil {
			t.Fatal(err)
		}
		h := newHarness(t, c, false)
		h.d.Cell = true
		out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
		if err == nil || out.Failure != nil || !strings.Contains(err.Error(), tc.names) {
			t.Fatalf("%s: want the run's error naming the block, got %v %+v", tc.model, err, out.Failure)
		}
		if strings.Contains(err.Error(), keys["gateway"]) {
			t.Fatal("the refusal carries the key")
		}
		if _, err := os.Stat(filepath.Join(f.log, "claude-print.names")); err == nil {
			t.Fatalf("%s: the harness was started", tc.model)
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
