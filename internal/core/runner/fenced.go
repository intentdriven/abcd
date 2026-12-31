package runner

// fenced.go is what a launch is told about the fence around it
// (spc-2610161751056096, step 8). A configuration, and the profile its login
// status and wall proofs run on, carry one of three words: that the launch is
// unfenced, that it is to be fenced with the evidence of a check that passed, or
// that it is to be fenced with none. An agent, a login status and a wall proof
// start on the first two only, so a front door that left the check out starts
// nothing on a machine that asked for the fence, and a profile nobody said a
// word about starts no login status and no wall proof at all. A claude launch
// told to be fenced starts through the fence that passed the check (wrap.go);
// the opencode and codex runners are refused wherever the fence is asked for.

import (
	"slices"
	"sync"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Fenced reports whether a launch on this machine is to be fenced: the switch
// says false. Unset is not yet an ask (steps 25 and 33 of the plan).
func (s Sandbox) Fenced() bool { return s.Off == OffFalse }

// fenceWord is what was said about the fence. The zero value says nothing.
type fenceWord struct {
	said, asked bool
	// evidence is the check that passed, nil for none, and by the fence that
	// passed it.
	evidence *fence.Evidence
	by       fence.Fence
	// hosts are the ones the person added for this machine.
	hosts []string
	// say, where set, takes a line a launch has for the person running it.
	say func(string)
	// files is how a refusal names the files under another HOME.
	files fenceFiles
}

// left tells the person of each launch's folder that could not be removed, one
// line for each error joined, cleaned whole, and does nothing where err is nil.
func (w fenceWord) left(err error) {
	if err == nil || w.say == nil {
		return
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, one := range joined.Unwrap() {
			w.left(one)
		}
		return
	}
	w.say("a fenced launch's folder was left behind: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())))
}

// eachOnce is say handed each line once, nil where say is.
func eachOnce(say func(string)) func(string) {
	if say == nil {
		return nil
	}
	var mu sync.Mutex
	said := map[string]bool{}
	return func(line string) {
		mu.Lock()
		defer mu.Unlock()
		if !said[line] {
			said[line] = true
			say(line)
		}
	}
}

// Telling is c whose launches hand say each line they have for the person, each
// line once.
func (c *Config) Telling(say func(string)) *Config {
	w := *c
	w.say = eachOnce(say)
	return &w
}

// Left tells the person of a launch's folder that was not removed, and does
// nothing where err is nil.
func (c *Config) Left(err error) { c.word().left(err) }

// refuse is why nothing starts for runner on this word, nil where it may.
func (w fenceWord) refuse(runner string) *Failure {
	var why string
	switch {
	case !w.said:
		why = "abcd was not told whether this launch is to be fenced"
	case w.asked && (runner == Codex || runner == OpenCode):
		why = w.files.asked() + ", and abcd does not yet start an agent of the " + runner + " runner inside the fence"
	case w.asked && (w.evidence == nil || w.by == nil):
		why = w.files.asked() + " and no check of the fence passed for this run"
	default:
		return nil
	}
	return failAt(ErrNotStarted, runner, ReasonFenced, "%s, so nothing was started; to run without a fence %s", why, w.files.switchOff())
}

// fenceOff is how a refusal says to run without a fence.
func fenceOff() string {
	return "to run without a fence set runner.sandbox.off to true in " + layered.Config.MachineOrigin()
}

// FenceMoved is why a run of the runner name stops where the switch no longer
// says what it said when the run began.
func FenceMoved(name string) *Failure {
	return failAt(ErrNotStarted, name, ReasonFenced, "runner.sandbox.off in %s changed while this run was under way, "+
		"and a run holds to what it said at the start, so nothing was started; run it again to take the setting as it is now",
		layered.Config.MachineOrigin())
}

// word is what this configuration says to a launch.
func (c *Config) word() fenceWord {
	return fenceWord{said: true, asked: c.sandbox.Fenced(), evidence: c.evidence, by: c.fence, hosts: c.sandbox.Hosts, say: c.say, files: c.files}
}

// Fenced reports whether this configuration's launches are to be fenced.
func (c *Config) Fenced() bool { return c.sandbox.Fenced() }

// FenceProfile is p carrying this configuration's word on the fence.
func (c *Config) FenceProfile(p Profile) Profile {
	p.fencing = c.word()
	return p
}

// Unfenced is p for a launch that is not one of the run's own behind a fence:
// the session a person starts and works in themselves.
func (p Profile) Unfenced() Profile {
	p.fencing = fenceWord{said: true}
	return p
}

// WithFence is c carrying the fence by that passed its check, and the check's
// evidence, on its launches and on its profile.
func (c *Config) WithFence(by fence.Fence, ev fence.Evidence) *Config {
	w := *c
	w.fence, w.evidence = by, &ev
	if c.profile != nil {
		p := w.FenceProfile(*c.profile)
		w.profile = &p
	}
	return &w
}

// Refused is why this configuration starts no agent of the runner name for the
// fence's sake, nil where it may. A caller that would otherwise hand a role to
// another asks first: a launch refused for the fence goes to no other route and
// to no session.
func (c *Config) Refused(name string) *Failure { return c.word().refuse(name) }

// Launches reports whether any of roles is routed to a runner this machine
// enables, so that a run of them starts one.
func (c *Config) Launches(roles ...string) bool {
	return slices.ContainsFunc(roles, func(role string) bool {
		_, on := c.Runner(c.RouteFor(role).Runner)
		return on
	})
}
