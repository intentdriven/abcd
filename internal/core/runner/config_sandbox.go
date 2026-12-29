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
// machine's: a repository's file never turns the fence off or widens it.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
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

func (c *Config) readSandbox(s *layered.Stack) error {
	key := runnerKey + "." + sandboxKey + "."
	off, err := layered.Get(s, key+offKey, false, nil)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	if off.Layer != layered.Bundled {
		c.sandbox.Off, c.sandbox.Origin = OffFalse, off.Origin
		if off.V {
			c.sandbox.Off = OffTrue
		}
	}
	backend, err := layered.Get(s, key+backendKey, SandboxSRT, func(name string) error {
		if !slices.Contains(sandboxBackends, name) {
			return fmt.Errorf("abcd knows the backends %s", strings.Join(sandboxBackends, ", "))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	c.sandbox.Backend = backend.V
	if backend.Layer != layered.Bundled {
		c.sandbox.Origin = backend.Origin
	}
	// Not layered.Get, whose refusal repeats the value: a host entry written
	// as an address can hold a password.
	found, err := s.Lookup(key + hostsKey)
	if err != nil {
		return fmt.Errorf("runner: %w", err)
	}
	if len(found) == 0 {
		return nil
	}
	f := found[0]
	where := fmt.Sprintf("%s (%s layer): %s", f.Origin, f.Layer, key+hostsKey)
	entries, err := layered.Decode[[]string](f.Raw)
	if err != nil {
		return fmt.Errorf("runner: %s: %w", where, err)
	}
	for i, e := range entries {
		host, ok := fence.AddedHost(e)
		if !ok {
			return fmt.Errorf("runner: %s: entry %d is not a host[:port], or is too broad to allow "+
				"(its value is not repeated here); name one host, or *. before a name of two parts or more", where, i+1)
		}
		c.sandbox.Hosts = append(c.sandbox.Hosts, host)
	}
	c.sandbox.Origin = f.Origin
	return nil
}
