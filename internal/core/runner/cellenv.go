package runner

// cellenv.go is what a model-matrix cell's harness is started with
// (spc-2612160118357936 step 3). The model under test works with a shell, so
// what its harness holds in its environment it can read and send: it holds
// the list a drive's walled launch carries (stageEnv), the one key the cell's
// own route names, and the adapter's switches, and nothing else of the
// person's.
//
// Which key that is, and the address it may go to, is cellkey.go's, and taking
// it out of what the launch leaves behind cellredact.go's. What a harness signs
// in with from a file in the person's home is neither's: a cell still reads
// that home.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// cellEnv is what a cell's launch carries of env, the parent's environment:
// what a walled launch carries, and key, its route's own NAME=value, over
// whatever env holds under that name; "" for none. Whatever else a cell's
// launch needs set is set over what this returns.
func cellEnv(env []string, key string) []string {
	if key == "" {
		return stageEnv(env)
	}
	return sealedEnv(stageEnv(env), []string{key})
}

// cellAdapter is the enabled runner's adapter for one launch in a cell, every
// process it starts held to cellEnv, and the one key its run is handed, nil for
// none (cellkey.go): what the harness is only asked before its run is asked
// without the key. project are the claude settings files of the folder the cell
// runs in, which are not the person's. Its error is the run's and never the cell's failure: nothing
// was started, and it says nothing of the model.
func (c *Config) cellAdapter(rc RunnerConfig, project ...string) (Runner, *handedKey, error) {
	if err := cellSettings(rc); err != nil {
		return nil, nil, err
	}
	key, err := c.cellKey(rc, project...)
	if err != nil {
		return nil, nil, err
	}
	asked := func(env []string) []string { return cellEnv(env, "") }
	switch a := c.adapter(rc).(type) {
	case *OpenCodeCLI:
		a.launch.carry, a.key = asked, key
		return a, key, nil
	case *ClaudeCLI:
		a.launch.carry = asked
		if key != nil {
			a.launch.carry = key.carry
		}
		return a, key, nil
	default:
		return nil, nil, fmt.Errorf("runner: the environment of a cell on %s cannot be held to what it needs, so it is not started", rc.Name)
	}
}

// settingsMoves are the variables that move a folder a harness reads from the
// person's home: their settings, their sign-in, what it remembers and what it
// downloaded, each with that folder's usual place there.
var settingsMoves = map[string][]struct{ name, usual string }{
	Claude: {{"CLAUDE_CONFIG_DIR", ".claude"}},
	OpenCode: {{"XDG_CONFIG_HOME", ".config"}, {"XDG_DATA_HOME", ".local/share"},
		{"XDG_STATE_HOME", ".local/state"}, {"XDG_CACHE_HOME", ".cache"}},
}

// cellSettings refuses a cell on rc while a variable moves the person's
// settings for its harness: the variable is not on the list a cell carries, so
// the harness would start without the permissions they denied it, unsaid. One
// that names opencode a configuration is refused as every opencode launch
// refuses it, here as the run's error.
func cellSettings(rc RunnerConfig) error {
	home := os.Getenv("HOME")
	if !filepath.IsAbs(home) {
		return fmt.Errorf("runner: HOME names no folder by its whole path, so where a cell's %s would read your settings from is not known, "+
			"and the cell is not started", rc.Name)
	}
	for _, m := range settingsMoves[rc.Name] {
		v := os.Getenv(m.name)
		if v == "" || filepath.Clean(v) == filepath.Join(home, filepath.FromSlash(m.usual)) {
			continue
		}
		return fmt.Errorf("runner: %s is set, and a cell's %s is started without it, so it would not read what you keep there; "+
			"the cell is not started: unset %s for the run and keep it under ~/%s", m.name, rc.Name, m.name, m.usual)
	}
	if rc.Name == OpenCode {
		if err := personsOpenCodeConfig(rc.Pin != nil || rc.LocalPin != nil); err != nil {
			return errors.New(err.Error())
		}
	}
	return nil
}
