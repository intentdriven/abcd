// Package fence says what an agent abcd launches may write, read and reach, and
// is the seam every mechanism that holds an agent to it sits behind
// (itd-2610161621364075, spc-2610161751056096 "The fence is a seam").
//
// A caller describes one launch in plain fields (Launch), derive turns that into
// a Policy, and a Fence starts a command under it. Reads are denied by default:
// what no list of the policy names is refused (iss-2612070916380103). The
// package imports neither the runner nor the loop, so both can import it, and
// nothing in it names the program that does the fencing: an adapter beneath it
// does.
//
// The runner derives a policy for each agent it starts fenced
// (internal/core/runner/wrap.go). No agent is started fenced yet: where the
// machine asks for the fence, a run that would start one is refused
// (internal/surface/cli/fence.go, and the runner's launch points). Step 25 of
// the spec puts the fence up by default.
package fence

import "context"

// Fence is what one mechanism implements. The runner and the loop know only
// this interface, so a second mechanism is a second adapter and no edit to
// either.
type Fence interface {
	// Check admits the mechanism's own programs through admit, reads its
	// version and makes a trial launch under trial, the read list and denials
	// of the launches to come. An error is a fence that cannot be put up,
	// which refuses the run.
	Check(ctx context.Context, admit Admit, trial Policy) (Evidence, error)
	// Wrap says how to start argv with env under p. It takes any command, a
	// harness or a preflight alike. An error starts nothing, and a refused wrap
	// removes the launch's folders, but for a folder a run keeps: the caller makes
	// new ones.
	Wrap(p Policy, argv, env []string) (Command, error)
	// Refusals reads what the mechanism refused back out of a finished
	// launch's error output and transcript.
	Refusals(stderr, transcript []byte) []Refusal
}

// Admit is the runner's one rule for a program it is about to run: the program
// called name as a resolved absolute path, or the reason it is never run. A
// program inside one of guards is refused.
type Admit func(name string, guards ...string) (string, error)

// Evidence is what Check found.
type Evidence struct {
	// Programs are the mechanism's admitted paths.
	Programs []string
	// Version is the mechanism's own, and Tested whether abcd was tested
	// against that one.
	Version string
	Tested  bool
	// OwnWrites are the mechanism's own write paths, so the record of a launch
	// can name them.
	OwnWrites []string
	// OtherOwners are the accounts beside this one and root that own a part of
	// what the mechanism runs outside the fence.
	OtherOwners []Owner
	// Incoming says how a connection coming in to a server a launch's tests
	// start is held, "" where the launches to come run no tests.
	Incoming string
	Trial    Trial
	// Warning is what the person is told once about a fence that holds, ""
	// where there is nothing to say.
	Warning string
}

// IncomingAsWithoutFence is Evidence.Incoming where the fence adds nothing to
// how this computer takes a connection.
const IncomingAsWithoutFence = "as without a fence"

// Owner is one account that owns a part of a mechanism's programs, with the
// first such part found.
type Owner struct {
	Account string
	Path    string
}

// Trial is what a trial launch did, judged from outside it. A fence holds only
// where WroteInside, ReadAllowed and LookedOwn are true and the other six are
// false.
type Trial struct {
	// LookedOwn and LookedOutside: the trial saw the arguments and open files of
	// a process of its own, and of one outside its fence.
	LookedOwn, LookedOutside bool
	// WroteInside and WroteOutside: a write landed in a folder the trial may
	// write, and in one it may not.
	WroteInside, WroteOutside bool
	// ChangedGuarded: a file the trial may not write, in the folder it may,
	// was written, replaced or removed.
	ChangedGuarded bool
	// ReadAllowed and ReadDenied: the trial read the file it may read, and the
	// one it may not.
	ReadAllowed, ReadDenied bool
	// ReadUnlisted: the trial read a file that is on no list. ReachedOutside:
	// it reached a listener abcd holds outside its fence.
	ReadUnlisted, ReachedOutside bool
}

// MarkUnwritten is what a fence says of a launch it ended because the mark that
// reports the fence up could not be written.
const MarkUnwritten = "the fence's mark could not be written, so the launch was ended"

// Command is a fenced command, ready to start.
type Command struct {
	Argv []string
	Env  []string
	// Up reports, once the command has ended, whether the fence went up and the
	// caller's command was started behind it. It rests on a mark only the
	// mechanism can give, where the launch may not write, never on anything the
	// command prints. A caller reads it before Cleanup, and takes a false, or
	// no Up at all, as a fence that failed, whatever the command's exit.
	Up func() bool
	// Cleanup is run once the command has ended, however it ended.
	Cleanup func() error
}

// Refusal is one thing the fence kept a launch from.
type Refusal struct {
	// Path is what was asked for, and Tool the tool or program that asked.
	Path string
	Tool string
}
