package runner

// cellenv.go is what a model-matrix cell's harness is started with
// (spc-2612160118357936 step 3). The model under test works with a shell, so
// what its harness holds in its environment it can read and send: it holds
// the list a drive's walled launch carries (stageEnv), the one key the cell's
// own route names, and the adapter's switches, and nothing else of the
// person's.
//
// The key is the credential the route's provider block names, resolved by
// that name as for abcd's own calls and handed over in one variable. A block
// that names none, as a server on this machine may, is handed none. What a
// harness signs in with from a file in the person's home is not this file's:
// a cell still reads that home.

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/core/credential"
)

// claudeKeyVar is the variable the claude harness reads its key from, and
// claudeHost the host it calls where no variable names another: a cell
// carries none that does.
const (
	claudeKeyVar = "ANTHROPIC_API_KEY"
	claudeHost   = "api.anthropic.com"
)

// cellEnv is what a cell's launch carries of env, the parent's environment:
// what a walled launch carries, and key, its route's own KEY=value, over
// whatever env holds under that name; "" for none. Whatever else a cell's
// launch needs set is set over what this returns.
func cellEnv(env []string, key string) []string {
	if key == "" {
		return stageEnv(env)
	}
	return sealedEnv(stageEnv(env), []string{key})
}

// cellAdapter is the enabled runner's adapter for one launch in a cell, every
// process it starts held to cellEnv. Its error is the run's and never the
// cell's failure: nothing was started, and it says nothing of the model.
func (c *Config) cellAdapter(rc RunnerConfig) (Runner, error) {
	if err := cellSettings(rc.Name); err != nil {
		return nil, err
	}
	key, err := c.cellKey(rc)
	if err != nil {
		return nil, err
	}
	carry := func(env []string) []string { return cellEnv(env, key) }
	switch a := c.adapter(rc).(type) {
	case *OpenCodeCLI:
		a.launch.carry = carry
		return a, nil
	case *ClaudeCLI:
		a.launch.carry = carry
		return a, nil
	default:
		return nil, fmt.Errorf("runner: the environment of a cell on %s cannot be held to what it needs, so it is not started", rc.Name)
	}
}

// cellKey is the KEY=value a cell on rc is handed, "" where its route's
// provider block names no key. No error carries the value.
//
// The variable is the one the harness reads: the claude harness has one; for
// opencode it is the variable the person pointed the credential at, where
// they keep it in one, and otherwise the provider's name with _API_KEY, as
// opencode names most providers' own.
//
// A credential that is not set leaves opencode with none, since it may hold a
// sign-in of its own in the person's home. The claude harness in print mode
// has no other, so there it is refused.
func (c *Config) cellKey(rc RunnerConfig) (string, error) {
	provider, _, _ := strings.Cut(rc.Model, "/")
	p, ok := c.providerOf(provider)
	if !ok || p.Key == "" {
		return "", nil
	}
	refuse := func(err error) error {
		return fmt.Errorf("runner: the key provider %s names was not handed to the cell's %s, so it is not started: %w", p.Name, rc.Name, err)
	}
	name := envName(p.Name) + "_API_KEY"
	if rc.Name == Claude {
		// Handed over for another address, the key would go to Anthropic.
		if u, err := url.Parse(p.BaseURL); err != nil || !strings.EqualFold(u.Hostname(), claudeHost) {
			return "", refuse(fmt.Errorf("in a cell the claude harness calls %s alone, and this provider's base URL is another; "+
				"route the cell through opencode", claudeHost))
		}
		name = claudeKeyVar
	} else {
		at, err := credential.EnvPointer(c.home, p.Key)
		if err != nil {
			return "", refuse(err)
		}
		if at != "" {
			name = at
		}
	}
	value, err := credential.Store(c.home).Resolve(p.Key)
	switch {
	case errors.Is(err, credential.ErrNotSet) && rc.Name != Claude:
		return "", nil
	case err != nil:
		return "", refuse(err)
	}
	return name + "=" + value, nil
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

// settingsMoves are the variables that move the folder a harness reads the
// person's own settings or sign-in from, each with that folder's usual place
// in the home.
var settingsMoves = map[string][]struct{ name, usual string }{
	Claude:   {{"CLAUDE_CONFIG_DIR", ".claude"}},
	OpenCode: {{"XDG_CONFIG_HOME", ".config"}, {"XDG_DATA_HOME", ".local/share"}},
}

// cellSettings refuses a cell on harness while a variable moves the person's
// settings for it: the variable is not on the list a cell carries, so the
// harness would start without the permissions they denied it, unsaid.
func cellSettings(harness string) error {
	for _, m := range settingsMoves[harness] {
		v := os.Getenv(m.name)
		if v == "" || filepath.Clean(v) == filepath.Join(os.Getenv("HOME"), filepath.FromSlash(m.usual)) {
			continue
		}
		return fmt.Errorf("runner: %s is set, and a cell's %s is started without it, so it would not read the settings and sign-in you keep there; "+
			"the cell is not started: unset %s for the run and keep them under ~/%s", m.name, harness, m.name, m.usual)
	}
	return nil
}
