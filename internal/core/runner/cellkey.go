package runner

// cellkey.go is the one key a model-matrix cell is handed (cellenv.go), and
// the address it may go to: its route's provider block's base URL, and no
// other (dcn-2612161057230220).
//
// The key is the credential the block names, resolved by that name as for
// abcd's own calls. Where the store holds none, it is the value the person's
// shell holds of the one variable that key would arrive in, and nothing else
// of the shell's. Either way it is handed over in one variable, and the launch
// ledger is told its name and never its value.
//
// The claude harness calls Anthropic's own address, so there the block must
// sit at it. opencode is told the block's address in the run's own file, as it
// is for a server on this machine, and is then asked, before it holds the key,
// which address that leaves it with: a file it reads after abcd's, or a
// provider it knows by the same name, could have it send the key elsewhere.
// Its answer is its whole configuration, the person's own keys included, of
// which abcd reads that one address and keeps nothing.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// claudeKeyVar is the variable the claude harness reads its key from,
// claudeHost the host it calls where nothing names another, and claudeBase the
// base URL a block for it has.
const (
	claudeKeyVar = "ANTHROPIC_API_KEY"
	claudeHost   = "api.anthropic.com"
	claudeBase   = "https://" + claudeHost + "/v1"
)

// vendorHosts are the variables the vendors a route can name have their own
// tools read, each with that vendor's host: what a shell holds there is that
// vendor's key, whatever provider a block calls by its name.
var vendorHosts = map[string]string{
	claudeKeyVar:         claudeHost,
	"OPENAI_API_KEY":     "api.openai.com",
	"OPENROUTER_API_KEY": "openrouter.ai",
}

// shellKey is what the ledger calls a key from the person's shell whose
// variable's own name it would not take.
const shellKey = "from-the-shell"

// handedKey is the one key a cell's launch is handed.
type handedKey struct {
	// name is what the ledger calls it: its name in the store, or the
	// variable's, in lower case, for the shell's own value, so the two are
	// never added up as one.
	name string
	// env is the variable it is handed over in.
	env, value string
	// provider is the block it belongs to, and base that block's base URL.
	provider, base string
	// handed says a launch was started with it.
	handed bool
}

// carry is cellEnv with the key, for the one launch that is handed it.
func (k *handedKey) carry(env []string) []string {
	k.handed = true
	return cellEnv(env, k.env+"="+k.value)
}

// cellKey is the key a cell on rc is handed, nil for none. No error carries
// the value.
//
// The variable is the one the harness reads: the claude harness has one; for
// opencode it is the variable the person pointed the credential at, where they
// keep it in one, and otherwise the provider's name with _API_KEY, as opencode
// names most providers' own.
//
// opencode is started with none where neither the store nor the shell holds
// one, since it may hold a sign-in of its own in the person's home, and a
// server on this machine whose block names none needs none. The claude harness
// in print mode has no other sign-in, so there it is refused.
func (c *Config) cellKey(rc RunnerConfig, project ...string) (*handedKey, error) {
	claude := rc.Name == Claude
	provider, _, _ := strings.Cut(rc.Model, "/")
	p, ok := c.providerOf(provider)
	if !ok {
		if !claude {
			return nil, nil
		}
		p = oracle.Provider{Name: claudeVendor, BaseURL: claudeBase}
	}
	refuse := func(format string, args ...any) (*handedKey, error) {
		return nil, fmt.Errorf("runner: the cell's %s is not started on provider %s: %w", rc.Name, p.Name, fmt.Errorf(format, args...))
	}
	store := p.Key
	if store == "" {
		store = p.Name
	}
	storeOne := fmt.Sprintf("store the block's own with `%s`", credential.Walkthrough(store))
	if p.Key == "" {
		storeOne += " and name it as the block's key"
	}
	k := &handedKey{env: envName(p.Name) + "_API_KEY", provider: p.Name, base: p.BaseURL}
	if claude {
		k.env = claudeKeyVar
		if !atHost(p.BaseURL, claudeHost) {
			return refuse("in a cell the claude harness sends its key to %s alone, and this block's base_url is another address; "+
				"name in the route a block whose base_url is %s, its key stored with `%s`", claudeHost, claudeBase, credential.Walkthrough("<name>"))
		}
		if err := claudeElsewhere(project); err != nil {
			return refuse("%w", err)
		}
	}
	if p.Key != "" {
		value, at, err := credential.ResolveIn(c.home, p.Key)
		if at != "" && !claude {
			k.env = at
		}
		switch {
		case err == nil:
			k.name, k.value = p.Key, value
		case !errors.Is(err, credential.ErrNotSet):
			return refuse("its key was not handed over: %w", err)
		}
	} else if !claude && c.api.IsLocal(p.Name) {
		return nil, nil
	}
	if k.value == "" {
		value := os.Getenv(k.env)
		if value == "" {
			if claude {
				return refuse("a claude cell signs in with a key alone, and there is none in the credential store or in %s; %s", k.env, storeOne)
			}
			return nil, nil
		}
		if host := vendorHosts[k.env]; host != "" && !atHost(p.BaseURL, host) {
			return refuse("the store holds no key for it, and your shell's %s is a key for %s, which is not handed to another address; %s", k.env, host, storeOne)
		}
		if err := credential.CheckValue(value); err != nil {
			return refuse("your shell's %s is not handed over: %w", k.env, err)
		}
		k.name, k.value = strings.ToLower(k.env), value
		if !keyNameOK(k.name) {
			k.name = shellKey
		}
	}
	if !keyNameOK(k.name) {
		return refuse("the name of its key reads as a key itself, which the launch ledger does not write; give the credential another name")
	}
	if !claude {
		// opencode puts the value into its file's text as it stands, and reads
		// a brace in the address as a substitution.
		if strings.ContainsAny(k.value, `"\{}`) {
			return refuse("its key holds one of \" \\ { }, which opencode would read as part of its configuration")
		}
		if strings.ContainsAny(p.BaseURL, "{}") {
			return refuse("its base URL carries a brace, which opencode would read as a substitution")
		}
	}
	return k, nil
}

// envName is a provider's name as a variable's name spells it.
func envName(provider string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		}
		return '_'
	}, provider)
}

// atHost reports whether base is an https address of host on its usual port.
func atHost(base, host string) bool {
	u, err := url.Parse(base)
	return err == nil && u.Scheme == "https" && u.User == nil && strings.EqualFold(u.Hostname(), host) && (u.Port() == "" || u.Port() == "443")
}

// maxClaudeSettingsBytes bounds the person's own claude settings.
const maxClaudeSettingsBytes = 4 << 20

// claudeElsewhere refuses while a claude settings file a cell reads, the
// person's own or one of project, names another address for it: the harness
// takes the variables they list over the ones it is started with. An
// organisation's managed settings are not read here.
func claudeElsewhere(project []string) error {
	if err := claudeSettingsAt(filepath.Join(os.Getenv("HOME"), ".claude", "settings.json"), "~/.claude/settings.json"); err != nil {
		return err
	}
	for _, path := range project {
		if err := claudeSettingsAt(path, "the repository's .claude/"+filepath.Base(path)); err != nil {
			return err
		}
	}
	return nil
}

// claudeSettingsAt is claudeElsewhere for the one file at path, called shown.
func claudeSettingsAt(path, shown string) error {
	const name = "ANTHROPIC_BASE_URL"
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	raw, err := fsutil.ReadGuarded(path, maxClaudeSettingsBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var settings struct {
		Env map[string]any `json:"env"`
	}
	if err != nil || json.Unmarshal(raw, &settings) != nil {
		return fmt.Errorf("%s cannot be read, so whether it sends claude's key to another address is not known", shown)
	}
	if at, ok := settings.Env[name]; ok && at != "" {
		if s, isText := at.(string); !isText || !atHost(s, claudeHost) {
			return fmt.Errorf("%s sets %s to another address than %s, and the key would go there; take it out for the run", shown, name, claudeHost)
		}
	}
	return nil
}

// block is the sealed configuration's provider block for model under the key:
// the block's own address, the key by its variable's name and never its value,
// and the model's entry, with pin's routing where the machine pins it. Without
// the name a provider opencode does not know would be sent no key, and one
// whose key the person keeps in opencode itself would be sent that one.
func (k *handedKey) block(model string, pin *oracle.Pin) map[string]any {
	_, name, _ := strings.Cut(model, "/")
	type options struct {
		BaseURL string `json:"baseURL"`
		APIKey  string `json:"apiKey"`
	}
	type block struct {
		Options options                   `json:"options"`
		Models  map[string]map[string]any `json:"models"`
	}
	entry := map[string]any{}
	if pin != nil {
		entry["options"] = map[string]any{"provider": pin.Routing()}
	}
	return map[string]any{k.provider: block{Options: options{BaseURL: k.base, APIKey: "{env:" + k.env + "}"}, Models: map[string]map[string]any{name: entry}}}
}

// keyAddress asks bin, under seal and without the key, which address it would
// use for the key's provider, and refuses unless it is the block's. Its error
// is the run's, never the cell's failure, and quotes nothing opencode printed.
func (o *OpenCodeCLI) keyAddress(ctx context.Context, bin string, seal []string, dir string) error {
	if o.key == nil {
		return nil
	}
	res, err := o.launch.run(ctx, OpenCode, bin, []string{"debug", "config", "--pure"}, seal, dir, rulesTimeout)
	if ctx.Err() != nil && err != nil {
		return err
	}
	at := ""
	if err == nil {
		// Each member by its exact name: encoding/json would take one that
		// differs in case alone.
		raw := json.RawMessage(res.stdout)
		for _, member := range []string{"provider", o.key.provider, "options", "baseURL"} {
			var in map[string]json.RawMessage
			if json.Unmarshal(raw, &in) != nil {
				raw = nil
				break
			}
			raw = in[member]
		}
		_ = json.Unmarshal(raw, &at)
	}
	switch at {
	case o.key.base:
		return nil
	case "":
		return fmt.Errorf("runner: opencode did not say which address it would send provider %s's key to (`opencode debug config`), "+
			"so the key is not handed over and the cell is not started", o.key.provider)
	}
	return fmt.Errorf("runner: opencode would send provider %s's key to another address than its block's base_url, so the key is not handed over "+
		"and the cell is not started: a configuration opencode reads after abcd's names that address (~/.opencode/opencode.json or an organisation's); "+
		"take it out there, or name a block at that address in the route", o.key.provider)
}

// CellReady asks what role's cell would be refused for as the run's error when
// it is dispatched from checkout, so a caller can ask it before it gives up
// anything to the launch: the variables that move the person's settings, the
// route's key and the address it would go to. It starts no run; opencode is
// asked its address in a folder of its own. A harness that is not there is the
// dispatch's to say, and the dispatch asks all this again.
func (c *Config) CellReady(ctx context.Context, role, checkout string) error {
	rc, _, ok := c.runnerFor(c.RouteFor(role).Runner, role)
	if !ok {
		return nil
	}
	var project []string
	if role == roleImplementer {
		// A builder runs in a clone of checkout, which has its settings but not
		// its local ones; any other cell runs in a folder of abcd's.
		project = []string{filepath.Join(checkout, ".claude", "settings.json")}
	}
	adapter, key, err := c.cellAdapter(rc, project...)
	if err != nil {
		return err
	}
	o, ok := adapter.(*OpenCodeCLI)
	if !ok || key == nil {
		return nil
	}
	cfg, err := o.sealedConfig()
	if err != nil {
		return err
	}
	sealed, err := o.seal(Request{Checkout: checkout}, cfg)
	if err != nil {
		return err
	}
	defer os.RemoveAll(sealed.dir)
	bin, err := o.launch.admit(OpenCode, "opencode", checkout)
	if err != nil {
		return nil
	}
	return o.keyAddress(ctx, bin, sealed.env(), sealed.dir)
}
