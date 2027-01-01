package runner

// config.go reads the route per role and the runners this machine enabled,
// through the layered configuration resolver (the 2026-09-25 ruling that
// placed roles.<role>.runner in layered.Config):
//
//   - roles.<role>.runner names host (the default when unset) or a runner.
//     Only the machine layer may hand a role to a runner (rulings RN2 and
//     OC2 of 2026-10-02); the repository may name host alone, and a
//     repository route to a runner is a diagnostic and is skipped, so the
//     next layer's route, or the host, applies. The higher layer wins per
//     role among the routes that stand. A role no agent answers to is a
//     diagnostic and is skipped, as the oracle's routes are. An invocation's
//     --route (Override) chooses only among what the machine layer assigned:
//     the runner its roles.<role>.runner names for that role, at that
//     runner's model or another its provider lists.
//   - roles.<role>.timeout bounds one run of that role on a runner, a Go
//     duration from MinTimeout to MaxTimeout (DefaultImplementerTimeout for
//     the implementer and DefaultTimeout for every other role when unset; the
//     drain judge's is the drain's own and is skipped with a diagnostic).
//     Only the machine layer sets it: how long a run may spend the person's
//     key is theirs to say, so a repository's value is a diagnostic and is
//     skipped.
//   - runner.<name> enables a shipped runner (claude, opencode) on this
//     machine, with an optional model route, <provider>/<model>, admitted
//     against that provider's allowlist when the configuration is read
//     (adr-2609221009491186; its Decision 2 superseded by adr-2609300107513982,
//     so abcd bundles no vendor denylist and the allowlist alone decides, and
//     an oracle.denylist entry the configuration writes still refuses a model
//     it matches), so a route off the list is refused before any runner can
//     be launched. A route to a provider whose api kind is not openai is
//     refused the same way, since a runner agent carries its own harness
//     configuration (dcn-2612081252049465). The claude runner's route of the harness's own vendor,
//     where the machine configures no block for that vendor, is kept when
//     read and admitted at each launch instead (admitRunnerModel,
//     iss-2612081002083867). A model a request asks for (a review set's class) is
//     admitted the same way, with one exception (admitModelFor,
//     iss-2611080057001367): on a drive's walled launch of the claude harness,
//     a model of the harness's own vendor is admitted by name where it is a
//     route the machine's class map resolved during the drive (at its start
//     and as each run starts) and the machine configures no block for that
//     vendor; the denylist still refuses it, and everything else keeps the
//     provider allowlist.
//   - runner.fallback_host names the enabled runner that runs a role when abcd
//     runs with no host session (the intent's Decision 2).
//   - runner.local_servers names, by the <provider>/<model> route a local
//     matrix cell runs on, the command that serves that model on this machine
//     (spc-2610161949559050 step 12): an absolute program and its arguments,
//     which abcd starts as the one local inference server a launch serves the
//     cell from. The route's provider is a block whose base URL is on this
//     machine and lists the model; the command is checked when it is read. It
//     is a command abcd executes, so only the machine layer names it, as it
//     names everything else in this namespace.
//
// The runner namespace is the machine's alone: which harness abcd starts, and
// on whose credential it runs, is the person's own machine's to say, as a
// provider block is (the product thinker's ruling AA(b) of 2026-09-29, which
// keeps a repository from spending the person's paid key). A repository that
// declares it is refused, naming the machine's file. Handing a role to a
// runner spends the same key, so that too is the person's alone: a
// repository's route to a runner is skipped (RN2: the claude runner stays
// bare on an API key, and a person whose account is a subscription runs the
// role in their own session). A role the person routes to a runner the
// machine did not enable runs nowhere new: the dispatch records it as an
// absent runner and falls back.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The configuration keys, as every refusal names them.
const (
	rolesKey    = "roles"
	runnerKey   = "runner"
	fallbackKey = "fallback_host"
	// ledgerKey is the launch ledger's namespace in the configuration.
	ledgerKey         = "ledger"
	retentionDaysKey  = "retention_days"
	retentionCountKey = "retention_count"
	modelKey          = "model"
	timeoutKey        = "timeout"
	localServersKey   = "local_servers"
	localCommandKey   = "command"
)

// roleImplementer is the loop's implementer and roleDrainJudge the drain's
// judge (spc-2610161044461448 step 14), the two roles outside the agent roster
// (the loop's RoleImplementer and RoleDrainJudge; spelled here so the loop can
// import this package).
const (
	roleImplementer = "implementer"
	roleDrainJudge  = "drain-judge"
)

// Route is where a role runs and the layer that said so.
type Route struct {
	Runner string
	Layer  layered.Layer
	Origin string
}

// Override is the --route text verbatim when the person's flag routed the
// role for this invocation (Config.Override), "" otherwise.
func (r Route) Override() string {
	if r.Layer == layered.Flag {
		return r.Origin
	}
	return ""
}

// RunnerConfig is one runner this machine enabled.
type RunnerConfig struct {
	Name string
	// Model is the <provider>/<model> route, "" for the harness's own
	// default: admitted when read, or, for the claude runner's own vendor
	// with no block configured, kept when read and admitted at each launch
	// (admitRunnerModel); a reader must not take it as launchable as it
	// stands.
	Model string
	// Pin is the machine's pin for that model on that provider
	// (oracle.Pin), nil when it sets none; the opencode runner holds a run
	// to it.
	Pin *oracle.Pin
	// Local says the model's provider is a block on this machine, and
	// LocalPin is the machine's local pin for the model, nil when it sets
	// none (oracle.LocalPin): opencode is held to it after a probe.
	Local    bool
	LocalPin *oracle.LocalPin
	Origin   string
	// codex is what runner.codex holds beyond its model, nil for another
	// runner.
	codex *codexSettings
}

// Config is the runner configuration one invocation read.
type Config struct {
	roles map[string]Route
	// timeouts is each role's roles.<role>.timeout from the machine layer.
	timeouts map[string]time.Duration
	runners  map[string]RunnerConfig
	// flagModels is the model route each role's --route asks its runner for,
	// keyed by role (Override); a role absent here runs its runner's machine
	// model.
	flagModels map[string]string
	// assigned is the runner the machine layer's roles.<role>.runner hands
	// each role to, keyed by role; a role it keeps on the host, or leaves
	// unset, is absent. A --route may route a role only to the runner named
	// here (Override).
	assigned map[string]string
	fallback string
	// localServers is the machine's runner.local_servers, by model route.
	localServers map[string]LocalServer
	// sandbox is the machine's runner.sandbox (Sandbox).
	sandbox Sandbox
	// files is how a refusal for the fence names the files under another HOME.
	files fenceFiles
	// evidence is the fence's check that passed for this run, nil for none
	// (WithFence).
	evidence *fence.Evidence
	// fence is the mechanism that passed it, which wraps the run's launches.
	fence fence.Fence
	// say, where set, takes a line a launch has for the person (Telling).
	say func(string)
	api *oracle.APIConfig
	// ledger is the launch ledger under the home this configuration was read
	// from: every launch dispatched on this configuration is written there.
	ledger *Ledger
	// home is the home this configuration was read from, whose credential
	// store a cell's key is resolved in (cellKey).
	home string
	// Diagnostics are the non-fatal reports the read produced, one line each,
	// for a front door to print on stderr.
	Diagnostics []string
	// diagRoles is the role each of Diagnostics reports on, index for index,
	// so Override can drop the lines about a route it replaces.
	diagRoles []string
	// profile is the walled login every claude launch runs on (Walled), nil
	// for the bare launch.
	profile *Profile
	// walledOver are the routes Walled replaced, the person's own (PersonRoute);
	// nil on a configuration no drive walled.
	walledOver map[string]Route
	// judgeOpenCode says the machine routes the drain's judge to opencode, a
	// route the read skips (readRoles).
	judgeOpenCode bool
	// classRoutes are the routes the machine's class map resolved during this
	// process (WithClassRoutes, AddClassRoutes), the only ones a walled launch
	// takes by name; nil for none.
	classRoutes *routeSet
}

// claimRunner refuses a key of the runner namespace spelt otherwise than abcd
// reads it.
func claimRunner(s *layered.Stack) error {
	return s.Claim(runnerKey, append([]string{fallbackKey, localServersKey, sandboxKey}, runnerNames...)...)
}

// Load reads and validates the runner configuration. A fault is an error
// naming the file and the key; none falls through to a default.
func Load(r layered.Roots) (*Config, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if err := claimRoles(s); err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if err := s.Claim(ledgerKey, retentionDaysKey, retentionCountKey); err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if err := claimRunner(s); err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	for _, n := range runnerNames {
		if err := s.Claim(runnerKey+"."+n, runnerKinds[n].keys...); err != nil {
			return nil, fmt.Errorf("runner: %w", err)
		}
	}
	found, err := s.Lookup(runnerKey)
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	for _, f := range found {
		if f.Layer != layered.Machine {
			return nil, fmt.Errorf("runner: %s (%s layer): %s is set here, but which harness abcd starts, and on whose "+
				"credential, is this machine's alone to say; set it in %s and remove it from %s",
				f.Origin, f.Layer, runnerKey, layered.Config.MachineOrigin(), f.Origin)
		}
	}
	api, err := oracle.LoadAPI(r)
	if err != nil {
		return nil, fmt.Errorf("runner: the model routes are admitted against the provider configuration: %w", err)
	}
	c := &Config{roles: map[string]Route{}, timeouts: map[string]time.Duration{}, runners: map[string]RunnerConfig{}, api: api,
		assigned: map[string]string{}, ledger: newLedger(r.Home), home: r.Home}
	if err := c.readRunners(s); err != nil {
		return nil, err
	}
	if err := c.readFallback(s); err != nil {
		return nil, err
	}
	if err := c.readLocalServers(s); err != nil {
		return nil, err
	}
	if err := c.readSandbox(s, r.Home); err != nil {
		return nil, err
	}
	if err := c.readRoles(s); err != nil {
		return nil, err
	}
	if err := c.readLedger(s); err != nil {
		return nil, err
	}
	return c, nil
}

// readLedger reads the launch ledger's retention (decision 14): a machine figure
// overrides the shipped one, and a days figure below the floor is read as the
// floor and named as such. The count needs no floor of its own, since the pruner
// never goes inside the floor's days whatever it says.
//
// The store holds every repository's launches, and a repository's file is
// whatever its last committer wrote, so a repository's figure may lengthen what
// this launch keeps and may not shorten it: one below is named and ignored. It
// binds this launch's prune and no other's; only the machine's binds them all.
func (c *Config) readLedger(s *layered.Stack) error {
	r := defaultRetention()
	read := func(key string, ceiling int, at *int, floor func(layered.Found, int) int) error {
		found, err := s.Lookup(ledgerKey + "." + key)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		// Lowest precedence first: the machine's figure is what a repository's
		// is held against.
		for _, f := range slices.Backward(found) {
			n, err := layered.Decode[int](f.Raw)
			if err != nil {
				return fmt.Errorf("runner: %s (%s.%s): %w", f.Origin, ledgerKey, key, err)
			}
			if n < 1 || n > ceiling {
				return fmt.Errorf("runner: %s (%s.%s) is %d; it is a whole number from 1 to %d", f.Origin, ledgerKey, key, n, ceiling)
			}
			n = floor(f, n)
			if f.Layer == layered.Repo && n < *at {
				c.diagnose("", fmt.Sprintf("runner: %s (%s.%s) is %d, below the %d this machine keeps; the launch ledger holds "+
					"every repository's launches, so a repository's figure may only be longer and this one is ignored",
					f.Origin, ledgerKey, key, n, *at))
				continue
			}
			*at = n
		}
		return nil
	}
	if err := read(retentionDaysKey, maxRetentionDays, &r.Days, func(f layered.Found, n int) int {
		if n >= RetentionFloorDays {
			return n
		}
		c.diagnose("", fmt.Sprintf("runner: %s (%s.%s) is %d, below the longest period a key's budget counts, "+
			"so it is read as the floor of %d days", f.Origin, ledgerKey, retentionDaysKey, n, RetentionFloorDays))
		return RetentionFloorDays
	}); err != nil {
		return err
	}
	if err := read(retentionCountKey, maxRetentionCount, &r.Count, func(_ layered.Found, n int) int { return n }); err != nil {
		return err
	}
	c.ledger.retention = r
	return nil
}

// Ledger is the launch ledger this configuration's launches are written to.
func (c *Config) Ledger() *Ledger { return c.ledger }

func (c *Config) readRunners(s *layered.Stack) error {
	for _, n := range runnerNames {
		found, err := s.Lookup(runnerKey + "." + n)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		if len(found) == 0 {
			continue
		}
		rc := RunnerConfig{Name: n, Origin: found[0].Origin}
		key := runnerKey + "." + n + "." + modelKey
		mf, err := s.Lookup(key)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		if len(mf) > 0 {
			where := fmt.Sprintf("%s (%s layer): %s", mf[0].Origin, mf[0].Layer, key)
			text, err := layered.Decode[string](mf[0].Raw)
			if err != nil {
				return fmt.Errorf("runner: %s: %w", where, err)
			}
			if err := c.admitRunnerModel(n, text); err != nil {
				return fmt.Errorf("runner: %s is %q, %w", where, layered.BoundKey(text), err)
			}
			rc = c.modelled(rc, text)
		}
		if read := runnerKinds[n].read; read != nil {
			if err := read(c, s, &rc); err != nil {
				return err
			}
		}
		c.runners[n] = rc
	}
	return nil
}

// modelled is rc asking for model, an admitted <provider>/<model> route, with
// the pins this machine sets for that model: its provider pin (PinFor),
// whether its provider is a block on this machine, and its local pin
// (LocalPinFor). The machine's runner.<name>.model and a --route's model are
// both read through it (iss-2610161801358637), so a runner is held to the
// pins of the model it asks for, whichever layer named it, and never carries
// another model's.
func (c *Config) modelled(rc RunnerConfig, model string) RunnerConfig {
	rc.Model, rc.Pin, rc.Local, rc.LocalPin = model, nil, false, nil
	provider, id, _ := strings.Cut(model, "/")
	if pin, ok := c.api.PinFor(provider, id); ok {
		rc.Pin = &pin
	}
	rc.Local = c.api.IsLocal(provider)
	if pin, ok := c.api.LocalPinFor(provider, id); ok {
		rc.LocalPin = &pin
	}
	return rc
}

// providerConfigured reports whether the machine configures provider.
func (c *Config) providerConfigured(provider string) bool {
	_, ok := c.providerOf(provider)
	return ok
}

// providerOf returns the machine's block for provider, if it configures one.
func (c *Config) providerOf(provider string) (oracle.Provider, bool) {
	if c.api == nil {
		return oracle.Provider{}, false
	}
	return c.api.Provider(provider)
}

// admitModel is the allowlist check a model route passes when it is read
// (runner.<name>.model but the one admitRunnerModel keeps, a --route's model): the provider is configured on this
// machine, lists the model, and no oracle.denylist entry matches it. A model a
// request asks of a known runner is admitted by admitModelFor instead.
func (c *Config) admitModel(route string) error {
	provider, model, ok := strings.Cut(route, "/")
	if !ok || provider == "" || model == "" {
		return fmt.Errorf("which is not <provider>/<model>")
	}
	if err := c.api.Admit(provider, model); err != nil {
		return fmt.Errorf("which is refused before any runner is launched: %w", err)
	}
	// A runner agent carries its own harness configuration, which knows only
	// the OpenAI-compatible protocol's bearer key: it cannot honour another
	// kind's key header or its pinned address (dcn-2612081252049465).
	if p, ok := c.api.Provider(provider); ok && p.Kind() != oracle.KindOpenAI {
		return fmt.Errorf("which is refused before any runner is launched: provider %s is of api kind %s, and a runner agent "+
			"carries its own harness configuration, which cannot honour this block's key header and pinned address (adr-2612081302311943)",
			provider, p.Kind())
	}
	return nil
}

// admitRunnerModel is the admission runner.<name>.model passes when it is
// read, as the runner's kind has it: admitModel, except for a route of the
// harness's own vendor where this machine configures no block for that
// vendor, as on a machine that runs on a subscription alone
// (iss-2612081002083867). The claude runner's such route is kept once its
// shape and the oracle.denylist pass (admitOwnVendor), and is admitted at each
// launch by admitModelFor: by name on a drive's walled launch of the claude
// harness, as a class map's route is (byName), since the runner namespace is
// the machine's alone as the class map is, and against the provider allowlist
// everywhere else, so a launch outside a drive is refused before anything
// starts, as the read refused it before. It is the one place the
// implementer's model can be set, since the implementer launches at no class.
// Codex's is its own vendor's (admitCodexModel).
func (c *Config) admitRunnerModel(name, route string) error {
	k, ok := runnerKinds[name]
	if !ok {
		return c.admitModel(route)
	}
	return k.admit(c, k.vendor, route)
}

// noClassMapNames is what a refusal adds for a route of the harness's own
// vendor that a walled launch would take by name but no class map read during
// this process names, as a run in progress may hold after the map changed. A
// run keeps the models it stored when it started, so the way on is a map that
// names the model and a new start of the drive, which reads the map again.
const noClassMapNames = "; no class map read during this drive names %s, so the drive does not take it by name: map a class to it " +
	"in models.classes in %s and start the drive again"

// admitModelFor is the admission a request's model passes for target, the
// runner that will run it (Host for the host session), when the dispatch
// begins and again at the launch. It is admitModel, with one exception
// (iss-2611080057001367, byName): a drive's walled launch of the claude
// harness takes a route of the harness's own vendor (claudeVendor) by its
// model name alone (askedModel) when the route is one the machine's class map
// resolved during this process (WithClassRoutes, AddClassRoutes) or the
// machine's runner.claude.model names (iss-2612081002083867), and the
// machine configures no block for that vendor, provided it is <provider>/<model> in plain characters and no
// oracle.denylist entry matches it as written. Everything else keeps
// admitModel whole: an unwalled launch, a route outside the class map and
// the runner's own, another vendor's route, opencode, the host, and a vendor the machine
// configures.
func (c *Config) admitModelFor(target, route string) error {
	// Codex runs its own configured model, admitted as it was read.
	if target == Codex {
		return c.admitRunnerModel(Codex, route)
	}
	_, model, ok := strings.Cut(route, "/")
	provider, _, _ := strings.Cut(route, "/")
	if !ok || model == "" || !c.byName(target, route) {
		err := c.admitModel(route)
		if err != nil && ok && model != "" && c.ownVendorUnblocked(target, provider) {
			err = fmt.Errorf("%w"+noClassMapNames, err, layered.BoundKey(route), layered.Config.MachineOrigin())
		}
		return err
	}
	if !modelRe.MatchString(route) {
		return fmt.Errorf("which is not a <provider>/<model> route of at most 128 plain characters")
	}
	if err := c.api.Refuses(provider, model); err != nil {
		return fmt.Errorf("which is refused before any runner is launched: %w", err)
	}
	return nil
}

// byName reports whether route asked of target is admitted by its model name
// with no provider block: only on a drive's walled launch (Walled) of the
// claude harness, only for a route of the harness's own vendor that the
// machine's class map resolved during this process (WithClassRoutes,
// AddClassRoutes) or that the machine's runner.claude.model names
// (admitRunnerModel, iss-2612081002083867), and only where this machine
// configures no block for that vendor, whose list would otherwise decide.
func (c *Config) byName(target, route string) bool {
	provider, _, _ := strings.Cut(route, "/")
	return c.ownVendorUnblocked(target, provider) && (c.classRoutes.has(route) || c.runners[target].Model == route)
}

// ownVendorUnblocked reports whether target is a walled launch of the claude
// harness that holds a class map, asked for a route of its own vendor that this
// machine configures no block for: the launch byName admits from, when the
// class map names the route.
func (c *Config) ownVendorUnblocked(target, provider string) bool {
	return target == Claude && c.profile != nil && c.classRoutes != nil && provider == claudeVendor &&
		!c.providerConfigured(provider)
}

// routeSet is the class map routes a walled configuration takes by name. The
// drive's lanes share one configuration and add to it as each run starts, so
// it is guarded; it only grows.
type routeSet struct {
	mu     sync.RWMutex
	routes map[string]bool
}

func (s *routeSet) has(route string) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.routes[route]
}

func (s *routeSet) add(routes []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range routes {
		s.routes[r] = true
	}
}

// deniedFor reports whether the admission of route for target was refused by
// an oracle.denylist entry, judged as admitModelFor judges it.
func (c *Config) deniedFor(target, route string) bool {
	provider, model, _ := strings.Cut(route, "/")
	switch {
	case c.api == nil:
		return false
	case c.byName(target, route):
		return c.api.Refuses(provider, model) != nil
	case !c.providerConfigured(provider):
		return false
	}
	_, denied := oracle.Denied(c.api.Denylist(), model)
	return denied
}

// admitRequest is everything a request's model is held to before target
// launches it, given the role's route: the admission (admitModelFor) and the
// two rules of holdRequestModel. Dispatch and CanLaunch both answer through
// it, so a drive's start and its dispatch cannot disagree.
func (c *Config) admitRequest(route Route, target string, req Request) error {
	// A request's model is a class's, and Codex runs runner.codex.model
	// whatever the class (CodexCLI), so there is nothing of it to admit.
	if target == Codex {
		return nil
	}
	if err := c.admitModelFor(target, req.Model); err != nil {
		return fmt.Errorf("runner: the model %q asked for %s, %w", req.Model, req.Role, err)
	}
	return c.holdRequestModel(route, target, req)
}

// target is the runner a role on route runs on: the route's runner, or, for a
// role on the host with no host session, the configured fallback host ("" for
// none).
func (c *Config) target(route Route, hostSession bool) string {
	if route.Runner == Host && !hostSession {
		return c.fallback
	}
	return route.Runner
}

// CanLaunch reports whether role can be launched at model on this machine, as
// Dispatch would admit it (admitRequest), with or without a host session: nil
// when it can, else a refusal naming the role, the model and what would let
// it run, by why it was refused: for a model a denylist entry refuses, that
// entry or models.classes, since a provider block does not lift it; for a
// provider not configured or a model off its list, oracle.api.<provider>; for
// a provider whose api kind is not openai, models.classes set to a model an
// openai provider lists, since no runner and not the host can take it; and
// outside a drive's walled launch, where every role runs on the claude
// harness whatever its route, a runner route too. It names configuration keys
// and the machine's file as abcd displays it, never a secret or an absolute
// path. A drive asks it of its walled configuration, for every reviewer in its
// review set, before it opens a lane.
func (c *Config) CanLaunch(role, model string, hostSession bool) error {
	route := c.RouteFor(role)
	target := c.target(route, hostSession)
	switch {
	case target == "":
		return fmt.Errorf("runner: the %s's model %s cannot be launched: the role is on the host, there is no host session "+
			"and no %s.%s is configured; set it in %s, or route %s.%s.%s to a runner", role, layered.BoundKey(model),
			runnerKey, fallbackKey, layered.Config.MachineOrigin(), rolesKey, role, runnerKey)
	case target != Host:
		if _, ok := c.runners[target]; !ok {
			return fmt.Errorf("runner: the %s's model %s cannot be launched: the role runs on %s, which is not enabled on "+
				"this machine; set %s.%s in %s", role, layered.BoundKey(model), target, runnerKey, target, layered.Config.MachineOrigin())
		}
	}
	err := c.admitRequest(route, target, Request{Role: role, Model: model})
	if err == nil {
		return nil
	}
	text := "runner: on " + target + ", " + strings.TrimPrefix(err.Error(), "runner: ")
	provider, id, _ := strings.Cut(model, "/")
	switch {
	case c.deniedFor(target, model):
		return fmt.Errorf("%s; remove the oracle.denylist entry that matches it, or set models.classes to a model it does not "+
			"match, in %s; a provider block does not lift a denylist entry", text, layered.Config.MachineOrigin())
	case c.admitModelFor(target, model) == nil:
		// The request's own rules refused it (holdRequestModel), in words that
		// say what to do.
		return errors.New(text)
	}
	if p, ok := c.providerOf(provider); ok && p.Kind() != oracle.KindOpenAI {
		// The block already lists the model, and admitModel refuses its kind
		// on every target, the host included: only a model of another kind's
		// provider lets the role run.
		return fmt.Errorf("%s; set models.classes to a model a provider of api kind %s lists, in %s, since a runner agent "+
			"carries its own harness configuration and no edit to a block of api kind %s lifts this", text, oracle.KindOpenAI,
			layered.Config.MachineOrigin(), p.Kind())
	}
	remedy := fmt.Sprintf("set oracle.api.%s listing %s in %s", layered.BoundKey(provider), layered.BoundKey(id), layered.Config.MachineOrigin())
	if c.profile == nil {
		remedy += fmt.Sprintf(", or route %s.%s.%s to a runner that can launch it", rolesKey, role, runnerKey)
	}
	return fmt.Errorf("%s; %s", text, remedy)
}

func (c *Config) readFallback(s *layered.Stack) error {
	key := runnerKey + "." + fallbackKey
	v, err := layered.Get(s, key, "", func(name string) error {
		if name == Codex {
			return fmt.Errorf("the fallback host runs every role, and %s", codexRoleRefusal())
		}
		if _, ok := c.runners[name]; !ok {
			return fmt.Errorf("the fallback host is a runner this machine enables under %s.<name> (%s)",
				runnerKey, strings.Join(runnerNames, ", "))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	c.fallback = v.V
	return nil
}

func (c *Config) readRoles(s *layered.Stack) error {
	names := map[string]bool{}
	for _, l := range []layered.Layer{layered.Flag, layered.Repo, layered.Machine} {
		ns, err := s.Members(l, rolesKey)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		for _, n := range ns {
			names[n] = true
		}
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	known := map[string]bool{roleImplementer: true, roleDrainJudge: true}
	for _, a := range oracle.Roster() {
		known[a] = true
	}
	for _, role := range sorted {
		if err := roleName(role); err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		if err := c.readTimeout(s, role, known[role]); err != nil {
			return err
		}
		key := rolesKey + "." + role + "." + runnerKey
		found, err := s.Lookup(key)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		if len(found) == 0 {
			continue
		}
		if !known[role] {
			where := fmt.Sprintf("%s (%s layer): %s", found[0].Origin, found[0].Layer, key)
			c.diagnose(role, fmt.Sprintf("runner: %s names %q, which is neither an agent in the roster "+
				"nor the implementer or the drain judge; the route is skipped and the remaining routes apply", where, role))
			continue
		}
		// The machine layer's own assignment is kept apart from the route
		// that stands, which a repository's route to the host can displace:
		// it is what a --route may choose among (Override).
		for _, f := range found {
			if f.Layer != layered.Machine {
				continue
			}
			if name, err := layered.Decode[string](f.Raw); err == nil && isRunnerName(name) && codexTakes(name, role) {
				if c.assigned == nil {
					c.assigned = map[string]string{}
				}
				c.assigned[role] = name
			}
		}
		// found lists the layers that set the key, highest first (flag, repo,
		// machine): the first route that stands is the role's.
		for i, f := range found {
			where := fmt.Sprintf("%s (%s layer): %s", f.Origin, f.Layer, key)
			name, err := layered.Decode[string](f.Raw)
			if err != nil {
				return fmt.Errorf("runner: %s: %w", where, err)
			}
			if name != Host && !isRunnerName(name) {
				return fmt.Errorf("runner: %s is %q; a role runs on %s or one of the runners %s",
					where, layered.BoundKey(name), Host, strings.Join(runnerNames, ", "))
			}
			if name != Host && !personal(f.Layer) {
				c.diagnose(role, fmt.Sprintf("runner: %s is %q, which is skipped: only the person's own "+
					"route may hand a role to a runner, which spends their key, so the role runs as if the repository "+
					"had not routed it; to run it through %s, set %s in %s", where, name, name, key, layered.Config.MachineOrigin()))
				continue
			}
			if !codexTakes(name, role) {
				c.diagnose(role, fmt.Sprintf("runner: %s is %q, which is skipped: %s; the role runs as if it had not been "+
					"routed; take the route out of %s", where, name, codexRoleRefusal(), layered.Config.MachineOrigin()))
				continue
			}
			if role == roleDrainJudge && name == OpenCode {
				c.judgeOpenCode = true
				// The drain's judge reads a record a stranger may have
				// written, and is held to the tools it is granted; opencode
				// runs under its own configuration's permissions instead.
				c.diagnose(role, fmt.Sprintf("runner: %s is %q, which is skipped: opencode runs under "+
					"the permissions its own configuration sets rather than the tools a role is granted, so it cannot be held "+
					"to the drain judge's Read and Write, and the judge runs as if it had not been routed; to route it to a "+
					"runner, name %s", where, name, Claude))
				continue
			}
			if name == Host && !personal(f.Layer) {
				if d, ok := displacedRunnerRoute(found[i+1:]); ok {
					c.diagnose(role, fmt.Sprintf("runner: %s is %q, which keeps the role on the host "+
						"over the person's own route %s (%s layer): %s, which names %q; the repository's route stands, "+
						"because it spends nothing of theirs, so the runner is not launched for this role",
						where, name, d.Origin, d.Layer, key, d.Runner))
				}
			}
			c.roles[role] = Route{Runner: name, Layer: f.Layer, Origin: f.Origin}
			break
		}
	}
	return nil
}

// readTimeout reads roles.<role>.timeout. A value outside the machine layer is
// a diagnostic and is skipped, as is one for a role no agent answers to; a
// machine value that is not a duration within MinTimeout and MaxTimeout is
// refused, naming the key and the bounds.
func (c *Config) readTimeout(s *layered.Stack, role string, known bool) error {
	key := rolesKey + "." + role + "." + timeoutKey
	found, err := s.Lookup(key)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	for _, f := range found {
		where := fmt.Sprintf("%s (%s layer): %s", f.Origin, f.Layer, key)
		if f.Layer != layered.Machine {
			c.diagnose(role, fmt.Sprintf("runner: %s is skipped: how long a run may spend the person's key is "+
				"theirs to say, so only %s sets it", where, layered.Config.MachineOrigin()))
			continue
		}
		if !known {
			c.diagnose(role, fmt.Sprintf("runner: %s names %q, which is neither an agent in the roster "+
				"nor the implementer or the drain judge; the timeout is skipped", where, role))
			continue
		}
		if role == roleDrainJudge {
			// The drain bounds its judge itself, well inside the lease of the
			// reservation it took to ask it, so a longer bound would outlive
			// the reservation the judgement stands on.
			c.diagnose(role, fmt.Sprintf("runner: %s is skipped: the drain bounds its judge itself, inside "+
				"the lease of the reservation it took to ask it", where))
			continue
		}
		v, err := layered.Decode[string](f.Raw)
		if err != nil {
			return fmt.Errorf("runner: %s: %w", where, err)
		}
		d, err := time.ParseDuration(v)
		if err != nil || d < MinTimeout || d > MaxTimeout {
			return fmt.Errorf("runner: %s is %q; it is a duration such as \"3h\" from %s to %s",
				where, layered.BoundKey(v), MinTimeout, MaxTimeout)
		}
		c.timeouts[role] = d
	}
	return nil
}

// TimeoutFor is how long one run of role may take on a runner: the machine's
// roles.<role>.timeout, else DefaultImplementerTimeout for the implementer and
// DefaultTimeout for every other role.
func (c *Config) TimeoutFor(role string) time.Duration {
	if c != nil {
		if d, ok := c.timeouts[role]; ok {
			return d
		}
	}
	if role == roleImplementer {
		return DefaultImplementerTimeout
	}
	return DefaultTimeout
}

// displacedRunnerRoute returns the first personal route in lower, the layers
// beneath a repository route to the host, that names a runner: the person's
// own choice the repository's route displaces. A lower route that does not
// decode, or names the host, displaces nothing worth saying.
func displacedRunnerRoute(lower []layered.Found) (Route, bool) {
	for _, f := range lower {
		if !personal(f.Layer) {
			continue
		}
		name, err := layered.Decode[string](f.Raw)
		if err != nil || !isRunnerName(name) {
			return Route{}, false
		}
		return Route{Runner: name, Layer: f.Layer, Origin: f.Origin}, true
	}
	return Route{}, false
}

// personal reports whether a route set in layer l is the person's own, the
// only kind that may hand a role to a runner (rulings RN2 and OC2 of
// 2026-10-02): the machine's file under their home. The repository's file is
// committed content anyone with a pull request can write, so a route there may
// keep a role on the host and never hand it to a runner. A command line is not
// the person's alone either, since an agent in their session can type one, so
// the flag layer only chooses among what the machine file assigned
// (Override).
func personal(l layered.Layer) bool { return l == layered.Machine }

// TakesRole reports whether name is a value roles.<role>.runner takes: the
// host, or a runner abcd ships.
func TakesRole(name string) bool { return name == Host || isRunnerName(name) }

// CheckRoleKeys refuses the keys under roles that Load refuses: roles spelt in
// another case or joined to a role as one dotted name, a key no role takes, and
// a role's name that is not a plain lower-case one.
func CheckRoleKeys(s *layered.Stack) error {
	if err := claimRoles(s); err != nil {
		return err
	}
	for _, l := range []layered.Layer{layered.Flag, layered.Repo, layered.Machine} {
		roles, err := s.Members(l, rolesKey)
		if err != nil {
			return err
		}
		for _, role := range roles {
			if err := roleName(role); err != nil {
				return err
			}
		}
	}
	return nil
}

func claimRoles(s *layered.Stack) error { return s.Claim(rolesKey+".*", runnerKey, timeoutKey) }

func roleName(role string) error {
	if !roleRe.MatchString(role) {
		return fmt.Errorf("%s.%s: the role is not a plain lower-case name", rolesKey, layered.BoundKey(role))
	}
	return nil
}

func isRunnerName(n string) bool {
	for _, r := range runnerNames {
		if n == r {
			return true
		}
	}
	return false
}

// Override places an invocation's --route runner routes
// (oracle.ParseRunnerRoutes) in the flag layer, for this invocation alone
// (iss-2610161801358637): each hands its role to the runner it names, asking
// for the model it names in place of the runner's machine model, which stays
// every other role's. A command line can be typed by an agent in the person's
// session as well as by the person, so a --route chooses only among what the
// machine file assigned: the runner must be the one its roles.<role>.runner
// hands that role to, enabled on this machine, and the model one the runner's
// provider lists: the allowlist check a machine model route passes
// (adr-2609221009491186). A refusal routes nothing and names the fix
// (dcn-2612100830190800).
func (c *Config) Override(routes []oracle.FlagRoute) error {
	return c.override(routes, true)
}

// OverrideCell places a lab matrix cell's route as Override does, holding it
// to the runners this machine enables and the models their providers list,
// but not to the runner the machine file assigns the role: a matrix runs its
// cells on several runners and models at once, under a run the person
// recorded with `abcd lab matrix --approve` before anything starts
// (matrix.StartRun), an act the shell guard refuses to an agent
// (abcd-lab-matrix-approve).
func (c *Config) OverrideCell(routes []oracle.FlagRoute) error {
	return c.override(routes, false)
}

// override is Override, and with assignedOnly false OverrideCell.
func (c *Config) override(routes []oracle.FlagRoute, assignedOnly bool) error {
	known := map[string]bool{roleImplementer: true}
	for _, a := range oracle.Roster() {
		known[a] = true
	}
	// A refusal names the route by its position among the --route values, and
	// any part of it the machine does not know by its length, never by its text:
	// the build loop's step carries it into its --json refusal document, which
	// the error boundary's pass does not read. A part named in full is one the
	// machine knows: a roster agent, a runner this build ships, a provider it
	// configures or a model a provider lists.
	for i, fr := range routes {
		shown := oracle.RoutePosition(i)
		switch {
		case fr.Runner == "":
			return fmt.Errorf("runner: --route %s names no runner; want %s", shown, oracle.RunnerRouteSyntax)
		case !known[fr.Agent]:
			return fmt.Errorf("runner: --route %s names an agent (%s) that is neither an agent in the roster nor the implementer",
				shown, termsafe.DescribeRefused(fr.Agent))
		case !isRunnerName(fr.Runner):
			return fmt.Errorf("runner: --route %s names a runner (%s) this build does not ship; a role runs on one of the runners %s",
				shown, termsafe.DescribeRefused(fr.Runner), strings.Join(runnerNames, ", "))
		}
		if _, ok := c.runners[fr.Runner]; !ok {
			return fmt.Errorf("runner: --route %s names %s, which is not enabled on this machine; enable it under %s.%s in %s, "+
				"or name a runner it enables (%s)", shown, fr.Runner, runnerKey, fr.Runner, layered.Config.MachineOrigin(), c.enabled())
		}
		if assignedOnly && c.assigned[fr.Agent] != fr.Runner {
			return fmt.Errorf("runner: --route %s hands the %s to %s, and %s %s; a --route chooses a runner and its model only "+
				"among the runners that file assigns to the role, so nothing was routed: to run the %s on %s, set %s.%s.%s to %q in %s",
				shown, fr.Agent, fr.Runner, layered.Config.MachineOrigin(), c.assignment(fr.Agent),
				fr.Agent, fr.Runner, rolesKey, fr.Agent, runnerKey, fr.Runner, layered.Config.MachineOrigin())
		}
		if !codexTakes(fr.Runner, fr.Agent) {
			return fmt.Errorf("runner: --route %s hands the %s to codex, and %s; nothing was routed", shown, fr.Agent, codexRoleRefusal())
		}
		if fr.Model != "" && fr.Runner == Codex {
			return fmt.Errorf("runner: --route %s names a model for codex, which runs the model %s.%s.%s names; set it there, or "+
				"give --route no model", shown, runnerKey, Codex, modelKey)
		}
		if fr.Model != "" {
			if provider, _, _ := strings.Cut(fr.Model, "/"); !c.providerConfigured(provider) {
				return fmt.Errorf("runner: --route %s asks %s for a model whose provider (%s) is not configured on this machine; "+
					"name a provider configured in %s", shown, fr.Runner, termsafe.DescribeRefused(provider), layered.Config.MachineOrigin())
			}
			if err := c.admitModel(fr.Model); err != nil {
				return fmt.Errorf("runner: --route %s asks %s for a model (%s), %w; name a model its provider lists, or add it to that "+
					"provider's models in %s", shown, fr.Runner, termsafe.DescribeRefused(fr.Model), err, layered.Config.MachineOrigin())
			}
		}
		// Only opencode holds a pin. A route the person names to another
		// runner for a model the machine pins could only end in that
		// runner's refusal and the role handed to the host, so it is
		// refused here, before anything is written, as every other route
		// the configuration shows cannot run is; a machine route keeps its
		// fallback, since nobody asked for it on this step.
		if fr.Runner != OpenCode {
			m := fr.Model
			if m == "" {
				m = c.runners[fr.Runner].Model
			}
			if r := c.modelled(c.runners[fr.Runner], m); m != "" && (r.Pin != nil || r.LocalPin != nil) {
				return fmt.Errorf("runner: --route %s asks %s for %s, which the machine pins, and %s can hold neither a "+
					"provider pin nor a local pin; route the role through opencode (runner.opencode.model), or remove the pin",
					shown, fr.Runner, layered.BoundKey(m), fr.Runner)
			}
		}
	}
	// A report about a route the flag replaces would contradict what then
	// runs, so it is dropped; every other role's stands.
	replaced := map[string]bool{}
	for _, fr := range routes {
		replaced[fr.Agent] = true
	}
	var diags, roles []string
	for i, d := range c.Diagnostics {
		if i < len(c.diagRoles) && replaced[c.diagRoles[i]] {
			continue
		}
		diags = append(diags, d)
		if i < len(c.diagRoles) {
			roles = append(roles, c.diagRoles[i])
		}
	}
	c.Diagnostics, c.diagRoles = diags, roles
	for _, fr := range routes {
		c.roles[fr.Agent] = Route{Runner: fr.Runner, Layer: layered.Flag, Origin: fr.Text}
		if fr.Model != "" {
			if c.flagModels == nil {
				c.flagModels = map[string]string{}
			}
			c.flagModels[fr.Agent] = fr.Model
		}
	}
	return nil
}

// assignment says what the machine file assigns role, for a refusal.
func (c *Config) assignment(role string) string {
	if r := c.assigned[role]; r != "" {
		return "assigns it to " + r
	}
	return "assigns it to no runner"
}

// diagnose records a non-fatal report about role's configured route.
func (c *Config) diagnose(role, line string) {
	c.Diagnostics = append(c.Diagnostics, line)
	c.diagRoles = append(c.diagRoles, role)
}

// FlagRoutes are the roles the person's --route routed for this invocation
// (Override), each with the --route text verbatim; nil when none did.
func (c *Config) FlagRoutes() map[string]string {
	var out map[string]string
	for role, r := range c.roles {
		if t := r.Override(); t != "" {
			if out == nil {
				out = map[string]string{}
			}
			out[role] = t
		}
	}
	return out
}

// enabled names the runners this machine enabled, for a refusal.
func (c *Config) enabled() string {
	var on []string
	for _, n := range runnerNames {
		if _, ok := c.runners[n]; ok {
			on = append(on, n)
		}
	}
	if len(on) == 0 {
		return "it enables none"
	}
	return strings.Join(on, ", ")
}

// runnerFor is the runner this machine enabled under name as it runs role:
// with the model role's --route asks for when that route named this runner,
// else the machine's, and in either case held to the pins this machine sets
// for the model it asks for (modelled), so the adapter probes a local pin and
// the claude runner refuses a pinned model exactly as for the machine's
// route. where names the setting the model came from, for a refusal.
func (c *Config) runnerFor(name, role string) (rc RunnerConfig, where string, ok bool) {
	rc, ok = c.runners[name]
	where = runnerKey + "." + name + "." + modelKey
	if r := c.roles[role]; ok && r.Override() != "" && r.Runner == name {
		if m := c.flagModels[role]; m != "" {
			rc, where = c.modelled(rc, m), "--route "+r.Origin
		}
	}
	return rc, where, ok
}

// holdRequestModel holds a request's model to the two rules of
// dcn-2610292236161673, before anything is launched: a --route for the role
// naming another model is refused naming both, since a role runs at one model
// and either one run is a run nobody asked for (the same model runs, and the
// pin check below vets that one model); and a model the machine pins, asked
// of a runner that cannot hold a pin (every runner but opencode), is refused
// with the words a --route to a pinned model on claude is refused with. The
// dispatch ends there with no fallback, to the host or to any other runner.
// target is the runner the request would launch on, Host for none.
func (c *Config) holdRequestModel(route Route, target string, req Request) error {
	if fm := c.flagModels[req.Role]; fm != "" && route.Override() != "" && fm != req.Model {
		return fmt.Errorf("runner: the %s is asked for %s, and the step's --route for it asks %s for %s; a role runs at one model, "+
			"so nothing is launched and nothing falls back: step again without that --route, or with one naming %s",
			req.Role, layered.BoundKey(req.Model), route.Runner, layered.BoundKey(fm), layered.BoundKey(req.Model))
	}
	if target == Host || target == OpenCode {
		return nil
	}
	if r := c.modelled(c.runners[target], req.Model); r.Pin != nil || r.LocalPin != nil {
		return fmt.Errorf("runner: the %s asks %s for %s, which the machine pins, and %s can hold neither a "+
			"provider pin nor a local pin, so nothing is launched and nothing falls back; route the role through opencode (runner.opencode.model), or remove the pin",
			req.Role, target, layered.BoundKey(req.Model), target)
	}
	return nil
}

// RouteFor returns where role runs: its configured route, or the host from
// the bundled default.
func (c *Config) RouteFor(role string) Route {
	if r, ok := c.roles[role]; ok {
		return r
	}
	return Route{Runner: Host, Layer: layered.Bundled, Origin: "bundled"}
}

// Runner returns the runner this machine enabled under name.
func (c *Config) Runner(name string) (RunnerConfig, bool) {
	rc, ok := c.runners[name]
	return rc, ok
}

// LocalServer is the command that serves one local model on this machine, as
// the machine's runner.local_servers names it.
type LocalServer struct {
	// Model is the <provider>/<model> route the server serves.
	Model string
	// Command is the absolute program and its arguments.
	Command []string
	// BaseURL is the provider block's base URL, on this machine: where the
	// server answers once it has started.
	BaseURL string
	Origin  string
}

// The bounds on a local server's command as the machine names it.
const (
	maxLocalServers   = 64
	maxLocalCommand   = 128
	maxLocalArgLength = 4096
)

// readLocalServers reads runner.local_servers: each member a model route on a
// block on this machine that lists it, holding the command that serves it.
// Only the machine layer can hold it here (Load refuses the namespace in any
// other); a fault is refused, naming the key, since a server the person named
// is never dropped silently.
func (c *Config) readLocalServers(s *layered.Stack) error {
	key := runnerKey + "." + localServersKey
	found, err := s.Lookup(key)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	if len(found) == 0 {
		return nil
	}
	f := found[0]
	where := fmt.Sprintf("%s (%s layer): %s", f.Origin, f.Layer, key)
	byModel, err := layered.Decode[map[string]json.RawMessage](f.Raw)
	if err != nil {
		return fmt.Errorf("runner: %s: %w", where, err)
	}
	if len(byModel) > maxLocalServers {
		return fmt.Errorf("runner: %s names %d servers; at most %d", where, len(byModel), maxLocalServers)
	}
	c.localServers = make(map[string]LocalServer, len(byModel))
	for model, raw := range byModel {
		at := fmt.Sprintf("%s.%q", where, layered.BoundKey(termsafe.SanitizeLine(model)))
		if err := c.admitModel(model); err != nil {
			return fmt.Errorf("runner: %s names a model route, %w", at, err)
		}
		provider, _, _ := strings.Cut(model, "/")
		p, ok := c.api.Provider(provider)
		if !ok || !c.api.IsLocal(provider) {
			return fmt.Errorf("runner: %s names a model on %s, whose base URL is not on this machine; "+
				"a local server serves a model on a block whose base_url is localhost or a loopback address", at, provider)
		}
		entry, err := layered.Decode[struct {
			Command []string `json:"command"`
		}](raw)
		if err != nil {
			return fmt.Errorf("runner: %s: %w", at, err)
		}
		if err := checkLocalCommand(entry.Command); err != nil {
			return fmt.Errorf("runner: %s.%s %w", at, localCommandKey, err)
		}
		c.localServers[model] = LocalServer{Model: model, Command: slices.Clone(entry.Command), BaseURL: p.BaseURL, Origin: f.Origin}
	}
	return nil
}

// checkLocalCommand holds a local server's command to an absolute, clean
// program path and at most maxLocalCommand words of printable text, so the
// program abcd starts is the one named and no word carries what a terminal or
// an argument list would read otherwise.
func checkLocalCommand(argv []string) error {
	if len(argv) == 0 {
		return errors.New("names no program; it is a list, the program's absolute path first and then its arguments")
	}
	if len(argv) > maxLocalCommand {
		return fmt.Errorf("names %d words; at most %d", len(argv), maxLocalCommand)
	}
	for i, a := range argv {
		if a == "" || len(a) > maxLocalArgLength || !utf8.ValidString(a) || strings.ContainsFunc(a, unicode.IsControl) {
			return fmt.Errorf("word %d is empty, longer than %d bytes, or holds a control character", i+1, maxLocalArgLength)
		}
	}
	if !filepath.IsAbs(argv[0]) || filepath.Clean(argv[0]) != argv[0] {
		return fmt.Errorf("names its program as %q; the program is named by its absolute, clean path, never looked up on a PATH",
			layered.BoundKey(termsafe.SanitizeLine(argv[0])))
	}
	return nil
}

// LocalServer returns the command this machine names to serve model, a
// <provider>/<model> route, and false where it names none.
func (c *Config) LocalServer(model string) (LocalServer, bool) {
	ls, ok := c.localServers[model]
	if !ok {
		return LocalServer{}, false
	}
	ls.Command = slices.Clone(ls.Command)
	return ls, true
}

// FallbackHost is the runner that runs a role when there is no host session,
// "" when none is configured.
func (c *Config) FallbackHost() string { return c.fallback }

// Quota asks the runner the machine enabled under name for its remaining
// quota. The host, and a name the machine has not enabled, report none.
func (c *Config) Quota(ctx context.Context, name string) (Quota, bool, error) {
	rc, ok := c.runners[name]
	if !ok {
		return Quota{}, false, nil
	}
	return quotaOf(ctx, c.adapter(rc))
}

// adapter builds the enabled runner's adapter (runnerKinds).
func (c *Config) adapter(rc RunnerConfig) Runner { return c.build(rc) }

// OnWalledLogin reports whether every launch runs on a walled login (Walled).
func (c *Config) OnWalledLogin() bool { return c.profile != nil }

// JudgeOnOpenCode reports whether the machine routes the drain's judge to
// opencode.
func (c *Config) JudgeOnOpenCode() bool { return c.judgeOpenCode }

// PinnedToHost lists those of roles a configured layer keeps on the host.
func (c *Config) PinnedToHost(roles []string) []string {
	var pinned []string
	for _, role := range roles {
		if r, ok := c.roles[role]; ok && r.Runner == Host {
			pinned = append(pinned, role)
		}
	}
	return pinned
}

// walledRoute is where the person's yes puts a drive's roles (Walled): for
// this drive alone, never a --route.
var walledRoute = Route{Runner: Claude, Layer: layered.Machine, Origin: "the drive's yes, on its separate login"}

// Walled is c for one drive: every role runs on the claude runner, on p, which
// is the route the person's yes named (itd-2610222215485265 decision 5). c is
// left as it was read.
func (c *Config) Walled(p Profile) *Config {
	w := *c
	p = c.FenceProfile(p)
	w.profile = &p
	if w.walledOver == nil {
		w.walledOver = c.roles
	}
	w.roles = map[string]Route{roleImplementer: walledRoute, roleDrainJudge: walledRoute}
	for _, a := range oracle.Roster() {
		w.roles[a] = walledRoute
	}
	return &w
}

// PersonRoute is the route the configured layers give role: RouteFor, and on a
// drive's walled configuration the route that stood before the wall (Walled).
func (c *Config) PersonRoute(role string) Route {
	if r, ok := c.walledOver[role]; ok {
		return r
	}
	if c.walledOver != nil {
		return Route{Runner: Host, Layer: layered.Bundled, Origin: "bundled"}
	}
	return c.RouteFor(role)
}

// Unrouted is c with every role routed to name left to the host, for a caller
// that asks that runner its own way and dispatches none of its roles; c is left
// as it was.
func (c *Config) Unrouted(name string) *Config {
	w := *c
	w.roles = maps.Clone(c.roles)
	maps.DeleteFunc(w.roles, func(_ string, r Route) bool { return r.Runner == name })
	return &w
}

// WithClassRoutes is c holding routes, the routes the machine's class map
// resolves (the loop's ClassRoutes), as the routes a walled launch of the
// claude harness may take by name (byName); c is left as it was. A
// configuration that holds none takes nothing by name. A drive's start sets
// it where it walls the configuration.
func (c *Config) WithClassRoutes(routes []string) *Config {
	w := *c
	w.classRoutes = &routeSet{routes: map[string]bool{}}
	w.classRoutes.add(routes)
	return &w
}

// AddClassRoutes adds routes, those of a class map read during this process
// (the machine's models.classes over the bundled map, as a run's start reads
// it), to the routes c takes by name, so a run started after the map changed
// launches its reviewers. It is safe from concurrent lanes, and a
// configuration WithClassRoutes never set takes nothing by name still.
func (c *Config) AddClassRoutes(routes []string) {
	if c.classRoutes != nil {
		c.classRoutes.add(routes)
	}
}
