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
// machine's: a repository's file never turns the fence off or widens it. They
// are read only under the home the account database names, as facilitator.mode
// is, so a command line that names another HOME supplies none of them. No
// refusal repeats a value or an unknown key of the block, since either could
// hold a password.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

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

var sandboxBackends = []string{SandboxSRT}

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
	// A block beside runner instead of inside it would be passed over, and the
	// person would take it as read.
	top, err := s.Members(layered.Machine, "")
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	for _, name := range top {
		if head, _, _ := strings.Cut(name, "."); strings.EqualFold(head, sandboxKey) {
			return fmt.Errorf("runner: %s: a %s block at the top level of the file is not read; move it inside %s, as %s.%s",
				layered.Config.MachineOrigin(), sandboxKey, runnerKey, runnerKey, sandboxKey)
		}
	}
	found, err := s.Lookup(runnerKey + "." + sandboxKey)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	if len(found) == 0 {
		return nil
	}
	f := found[0]
	if !gitutil.IsAccountHome(home) {
		c.diagnose("", fmt.Sprintf("runner: HOME is not the home the account database names for this account, so %s.%s in %s "+
			"is not read here, on purpose; run abcd with your own HOME to read it", runnerKey, sandboxKey, f.Origin))
		return nil
	}
	refuse := func(key, takes string) error {
		return fmt.Errorf("runner: %s (%s layer): %s %s (what is there is not repeated here)", f.Origin, f.Layer, key, takes)
	}
	at := runnerKey + "." + sandboxKey
	keys := []string{offKey, backendKey, hostsKey}
	block, err := layered.Decode[map[string]json.RawMessage](f.Raw)
	if err != nil {
		return refuse(at, "is not an object; it takes "+strings.Join(keys, ", "))
	}
	for k := range block {
		if !slices.Contains(keys, k) {
			return refuse(at, "holds a key abcd does not know; it takes "+strings.Join(keys, ", ")+", spelt so")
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
