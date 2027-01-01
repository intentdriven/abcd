package runner

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// runnerKind is what abcd holds about one harness it can start as a runner.
// Every name in runnerNames has one (a test holds that), and a name with none
// starts nothing (iss-2612241133342921).
type runnerKind struct {
	// vendor is the provider whose models the harness runs on its own sign-in,
	// where the machine configures no block for that provider; "" for none.
	vendor string
	// keys are the keys runner.<name> takes.
	keys []string
	// read takes what runner.<name> holds beyond its model from the machine's
	// file; nil where it holds nothing more.
	read func(c *Config, s *layered.Stack, rc *RunnerConfig) error
	// admit is the admission runner.<name>.model passes when it is read, given
	// the harness's own vendor.
	admit func(c *Config, vendor, route string) error
	// build is the adapter of the enabled runner.
	build func(c *Config, rc RunnerConfig) Runner
}

var runnerKinds = map[string]runnerKind{
	Claude:   {vendor: claudeVendor, keys: []string{modelKey}, admit: admitOwnVendor, build: buildClaude},
	OpenCode: {keys: []string{modelKey}, admit: admitConfigured, build: buildOpenCode},
	Codex: {vendor: codexVendor, keys: []string{modelKey, codexProfileKey, codexRepositoriesKey},
		read: readCodex, admit: admitCodexModel, build: buildCodex},
}

// errNotPlainRoute is what a route that is not a plain <provider>/<model> is
// told.
var errNotPlainRoute = errors.New("which is not a <provider>/<model> route of at most 128 plain characters")

// refuses is the denylist's answer for a model no provider block lists.
func (c *Config) refuses(provider, model string) error {
	if err := c.api.Refuses(provider, model); err != nil {
		return fmt.Errorf("which is refused before any runner is launched: %w", err)
	}
	return nil
}

// buildClaude is the claude runner's adapter.
func buildClaude(c *Config, rc RunnerConfig) Runner {
	cl := newClaude(rc.Model)
	cl.local, cl.pinned = rc.Local, rc.Pin != nil || rc.LocalPin != nil
	cl.profile, cl.fencing = c.profile, c.word()
	return cl
}

// buildOpenCode is the opencode runner's adapter.
func buildOpenCode(c *Config, rc RunnerConfig) Runner {
	o := newOpenCode(rc.Model)
	o.pin, o.local, o.localPin, o.source = rc.Pin, rc.Local, rc.LocalPin, thinkingSource(c.api, rc.Model)
	if rc.LocalPin != nil {
		provider, model, _ := strings.Cut(rc.Model, "/")
		if p, ok := c.api.Provider(provider); ok {
			o.localBase = p.BaseURL
		}
		// Every role a runner runs is a tool-using one, so the probe holds
		// the server to tool calls and a context it can say it serves.
		o.probe = func(ctx context.Context) (*oracle.LocalServed, error) {
			_, served, err := c.api.ProbeLocal(ctx, nil, provider, model, true)
			return served, err
		}
	}
	return o
}

// admitConfigured holds a route to the allowlist of the provider the machine
// configures (admitModel): a harness with no vendor of its own.
func admitConfigured(c *Config, _, route string) error { return c.admitModel(route) }

// admitOwnVendor is admitConfigured, except for a route of the harness's own
// vendor where this machine configures no block for that vendor, as on a
// machine that runs on a subscription alone (iss-2612081002083867): the route
// is kept once its shape and oracle.denylist pass.
func admitOwnVendor(c *Config, vendor, route string) error {
	provider, model, ok := strings.Cut(route, "/")
	if !ok || model == "" || provider != vendor || c.providerConfigured(provider) {
		return c.admitModel(route)
	}
	if !modelRe.MatchString(route) {
		return errNotPlainRoute
	}
	return c.refuses(provider, model)
}

// build is the adapter of the enabled runner rc, one that starts nothing for a
// name abcd builds none for.
func (c *Config) build(rc RunnerConfig) Runner {
	if k, ok := runnerKinds[rc.Name]; ok {
		return k.build(c, rc)
	}
	return unbuilt{rc.Name}
}

// unbuilt is the runner for a name abcd builds no adapter for: it starts
// nothing and says so.
type unbuilt struct{ name string }

func (u unbuilt) Name() string { return u.name }

func (u unbuilt) Run(context.Context, Request) (Answer, []byte, error) {
	f := fail(u.name, ReasonAbsent, "abcd builds no adapter for a runner of this name, so nothing is started")
	f.Unstarted = true
	return Answer{}, nil, f
}
