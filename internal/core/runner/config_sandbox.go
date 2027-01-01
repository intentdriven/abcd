package runner

// config_sandbox.go reads runner.sandbox, what the person's own machine says
// about the fence around a launched agent (spc-2610161751056096, step 6):
//
//   - runner.sandbox.off: true runs launches without a fence, false asks for
//     one, and unset is a third value of its own.
//   - runner.sandbox.backend names the program that makes the fence; unset is
//     srt, and a name abcd does not know is refused.
//   - runner.sandbox.hosts adds hosts, each host[:port] or *.<name of two parts
//     or more>[:port], to those a fenced launch may reach.
//
// The keys sit under runner, so Load refuses them in every layer but the
// machine's: a repository's file never turns the fence off or widens it. Their
// values are read only from the account's own home, by the name the account
// database gives, and only by a command run with that home: a command line that
// names another HOME supplies none of them, and one line says they were not read.
// The one thing that stands from either file is an ask for the fence, since it
// only tightens: runner.sandbox.off false, or a block abcd does not read there
// and cannot tell not to ask. No refusal repeats a value or an unknown key of the
// block, since either could hold a password. A refusal under another HOME names
// the files whole, since "~" then reads as a directory of that HOME.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const (
	sandboxKey = "sandbox"
	offKey     = "off"
	backendKey = "backend"
	hostsKey   = "hosts"
)

// SandboxSRT is the backend a machine that names none gets.
const SandboxSRT = "srt"

var (
	sandboxBackends = []string{SandboxSRT}
	sandboxKeys     = []string{offKey, backendKey, hostsKey}
)

// OffSwitch is what the machine says in runner.sandbox.off.
type OffSwitch int

const (
	// OffUnset: the machine says nothing.
	OffUnset OffSwitch = iota
	// OffTrue: run launches without a fence.
	OffTrue
	// OffFalse: the machine asks for the fence.
	OffFalse
)

// Sandbox is the machine's runner.sandbox.
type Sandbox struct {
	Off     OffSwitch
	Backend string
	// Hosts are the added hosts, in the file's order and lower case.
	Hosts []string
	// Origin names the file that holds any of the three keys, "" for none.
	Origin string
}

// Sandbox returns what this machine says about the fence around a launched
// agent.
func (c *Config) Sandbox() Sandbox {
	s := c.sandbox
	s.Hosts = slices.Clone(s.Hosts)
	return s
}

func (c *Config) readSandbox(s *layered.Stack, home string) error {
	c.sandbox.Backend = SandboxSRT
	if err := sandboxAtTop(s); err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	at := runnerKey + "." + sandboxKey
	given, err := s.Lookup(at)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	own, known, err := accountSandbox()
	if err != nil {
		return fmt.Errorf("runner: the account's own settings: %w", err)
	}
	if !gitutil.IsAccountHome(home) {
		c.holdToAsk(home, given, own, known)
		return nil
	}
	return c.takeSandbox(own)
}

// sandboxAtTop refuses a sandbox block beside runner instead of inside it, which
// would be passed over while the person takes it as read.
func sandboxAtTop(s *layered.Stack) error {
	top, err := s.Members(layered.Machine, "")
	if err != nil {
		return err
	}
	for _, name := range top {
		if head, _, _ := strings.Cut(name, "."); strings.EqualFold(head, sandboxKey) {
			return fmt.Errorf("%s: a %s block at the top level of the file is not read; move it inside %s, as %s.%s",
				layered.Config.MachineOrigin(), sandboxKey, runnerKey, runnerKey, sandboxKey)
		}
	}
	return nil
}

// accountSandbox is the runner.sandbox of the account's own machine file, read
// from the home the account database names, by that name. known is false where
// the database names none.
func accountSandbox() (found []layered.Found, known bool, err error) {
	home, err := gitutil.AccountHome()
	if err != nil || home == "" {
		return nil, false, nil
	}
	s, err := layered.Load(layered.Config, layered.Roots{Home: home})
	if err != nil {
		return nil, true, err
	}
	if err := sandboxAtTop(s); err != nil {
		return nil, true, err
	}
	if err := claimRunner(s); err != nil {
		return nil, true, err
	}
	found, err = s.Lookup(runnerKey + "." + sandboxKey)
	return found, true, err
}

// holdToAsk is a command run under another HOME, or by an account whose home
// cannot be told: it takes no value from either file, and keeps an ask for the
// fence from either.
func (c *Config) holdToAsk(home string, given, own []layered.Found, known bool) {
	asked := mayAsk(given) || mayAsk(own)
	if asked {
		c.sandbox.Off, c.sandbox.Origin = OffFalse, layered.Config.MachineOrigin()
	}
	if account, err := gitutil.AccountHome(); known && err == nil {
		c.files.own = abcdhome.Path(account, layered.Config.MachineRel)
		if mayAsk(own) {
			c.files.asks = c.files.own
		} else if home != "" {
			c.files.asks = abcdhome.Path(home, layered.Config.MachineRel)
		}
	}
	if known && len(given) == 0 && len(own) == 0 {
		return
	}
	why := "HOME is not the home the account database names for this account"
	then := "; run abcd with your own HOME to read it"
	if !known {
		why, then = "the account database names no home abcd can read for this account, and HOME is not taken for it", ""
	}
	line := fmt.Sprintf("runner: %s, so %s.%s in %s is not read here, on purpose%s",
		why, runnerKey, sandboxKey, layered.Config.MachineOrigin(), then)
	if asked {
		line += "; it asks for a fence, or cannot be told not to, and this run is held to that"
	}
	c.diagnose("", line)
}

// fenceFiles names the files a refusal for the fence speaks of, whole, where the
// command ran under a HOME that is not the account's own: the one that asks for
// the fence, and the account's. Both are "" otherwise.
type fenceFiles struct{ asks, own string }

// asked is what the machine says, with the file that says it.
func (f fenceFiles) asked() string {
	at := layered.Config.MachineOrigin()
	if f.asks != "" {
		at = f.asks
	}
	return runnerKey + "." + sandboxKey + "." + offKey + " is false in " + at
}

// off is how a refusal says to run without a fence.
func (f fenceFiles) off() string { return "to run without a fence " + f.switchOff() }

// switched names the file or files that hold the switch.
func (f fenceFiles) switched() string {
	switch {
	case f.own == "":
		return layered.Config.MachineOrigin()
	case f.asks != "" && f.asks != f.own:
		return f.own + " or " + f.asks
	}
	return f.own
}

// switchOff is what the person does to run without a fence.
func (f fenceFiles) switchOff() string {
	set := "set " + runnerKey + "." + sandboxKey + "." + offKey + " to true in "
	if f.own == "" {
		return set + layered.Config.MachineOrigin()
	}
	return set + f.own + " and run abcd with your own HOME"
}

// FenceAsked is what this machine says where it asks for the fence, and the file
// that says it, as a refusal words it.
func (c *Config) FenceAsked() string { return c.files.asked() }

// FenceSwitchOff is what the person does to run without a fence, as a refusal
// words it.
func (c *Config) FenceSwitchOff() string { return c.files.switchOff() }

// mayAsk reports whether a block that is not taken asks for the fence, or
// cannot be told not to.
func mayAsk(found []layered.Found) bool {
	if len(found) == 0 {
		return false
	}
	block, err := layered.Decode[map[string]json.RawMessage](found[0].Raw)
	if err != nil {
		return true
	}
	for k := range block {
		if !slices.Contains(sandboxKeys, k) {
			return true
		}
	}
	raw, ok := block[offKey]
	if !ok {
		return false
	}
	off, err := layered.Decode[bool](raw)
	return err != nil || !off
}

// takeSandbox reads the block of the account's own file into c.
func (c *Config) takeSandbox(found []layered.Found) error {
	if len(found) == 0 {
		return nil
	}
	f := found[0]
	refuse := func(key, takes string) error {
		return fmt.Errorf("runner: %s (%s layer): %s %s (what is there is not repeated here)", f.Origin, f.Layer, key, takes)
	}
	at := runnerKey + "." + sandboxKey
	block, err := layered.Decode[map[string]json.RawMessage](f.Raw)
	if err != nil {
		return refuse(at, "is not an object; it takes "+strings.Join(sandboxKeys, ", "))
	}
	for k := range block {
		if !slices.Contains(sandboxKeys, k) {
			return refuse(at, "holds a key abcd does not know; it takes "+strings.Join(sandboxKeys, ", ")+", spelt so")
		}
	}
	if len(block) > 0 {
		c.sandbox.Origin = f.Origin
	}
	if raw, ok := block[offKey]; ok {
		off, err := layered.Decode[bool](raw)
		if err != nil {
			return refuse(at+"."+offKey, "takes true or false")
		}
		c.sandbox.Off = OffFalse
		if off {
			c.sandbox.Off = OffTrue
		}
	}
	if raw, ok := block[backendKey]; ok {
		name, err := layered.Decode[string](raw)
		if err != nil || !slices.Contains(sandboxBackends, name) {
			return refuse(at+"."+backendKey, "takes a backend abcd knows: "+strings.Join(sandboxBackends, ", "))
		}
		c.sandbox.Backend = name
	}
	raw, ok := block[hostsKey]
	if !ok {
		return nil
	}
	entries, err := layered.Decode[[]string](raw)
	if err != nil {
		return refuse(at+"."+hostsKey, "takes a list of hosts")
	}
	for i, e := range entries {
		host, ok := fence.AddedHost(e)
		if !ok {
			return refuse(at+"."+hostsKey, fmt.Sprintf("entry %d is not a host[:port], or is too broad to allow; "+
				"name one host, or *. before a name of two parts or more", i+1))
		}
		c.sandbox.Hosts = append(c.sandbox.Hosts, host)
	}
	return nil
}
