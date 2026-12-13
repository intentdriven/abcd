package copies

import (
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// HostCommand is the host's command-line program.
const HostCommand = "claude"

// HostHelp is what the installed host's own help shows about its plugin
// update command, as ParseHelp reads it.
type HostHelp struct {
	// Found: the host answered with the help of a plugin update command.
	Found bool
	// Scoped: that command takes a scope.
	Scoped bool
}

// HelpArgs is the argument vector that asks the host for that help.
var HelpArgs = []string{"plugin", "update", "--help"}

var (
	helpUsage = regexp.MustCompile(`(?m)^Usage: \S*claude plugin update\b`)
	helpScope = regexp.MustCompile(`(?m)^\s*(-s, )?--scope <scope>.*\buser\b`)
)

// ParseHelp reads the host's `plugin update --help`.
func ParseHelp(text string) HostHelp {
	h := HostHelp{Found: helpUsage.MatchString(text)}
	h.Scoped = h.Found && helpScope.MatchString(text)
	return h
}

// Step is one host command that brings a plugin copy level.
type Step struct {
	Scope    string `json:"scope"`
	PluginID string `json:"plugin_id"`
	From     string `json:"from,omitempty"`
	To       string `json:"to"`
	// Dir is the folder the command runs in: the project's, for a project or
	// local scope copy; "" for user and managed scope.
	Dir string `json:"-"`
	// Folder is Dir as --json carries it, the home shown as ~.
	Folder string `json:"dir,omitempty"`
	// Argv is the host command, nil when the host's help showed no update
	// command that takes a scope, and the step is said in Words alone.
	Argv []string `json:"argv,omitempty"`
	// Refresh is the host command that refreshes the host's copy of the
	// step's marketplace, run before Argv; set with Argv for a copy from
	// abcd's own marketplace. Without it the host's update reads a stale
	// copy of the catalogue and calls the stale release the latest
	// (iss-2612131308578377).
	Refresh []string `json:"refresh,omitempty"`
	Words   string   `json:"words"`
}

// RefreshCommand renders the step's marketplace refresh for a person, "" when
// it has none.
func (s Step) RefreshCommand() string {
	if len(s.Refresh) == 0 || len(s.Argv) == 0 {
		return ""
	}
	return strings.Join(s.Refresh, " ")
}

// Command renders the step's command for a person, "" when it has none.
func (s Step) Command() string {
	if len(s.Argv) == 0 {
		return ""
	}
	return strings.Join(s.Argv, " ")
}

// Level plans one host command for each plugin copy the host recorded whose
// release is older than target. An empty target levels to the newest
// installed. A copy at or past the target (the host's update moves a copy
// forward, never back), a root that differs only from itself, a copy whose
// version was not read, and every copy that is not a plugin the host recorded
// get no step.
func Level(inv Inventory, target string, help HostHelp) []Step {
	if target == "" {
		target = inv.Newest
		if target == "" {
			target = inv.Version
		}
	}
	if target = Normalize(target); target == "" {
		return nil
	}
	var steps []Step
	for _, c := range inv.Copies {
		if !c.Kind.Plugin() || c.Version == "" || !older(c.Version, target) {
			continue
		}
		steps = append(steps, stepFor(c, target, help))
	}
	return steps
}

func stepFor(c Copy, target string, help HostHelp) Step {
	s := Step{Scope: c.Scope, PluginID: c.PluginID, From: c.Version, To: target, Dir: c.project}
	if c.project != "" {
		s.Folder = gitutil.ShownTree(c.project)
	}
	if help.Scoped && c.PluginID == MarketplaceID {
		s.Argv = []string{HostCommand, "plugin", "update", c.PluginID, "--scope", c.Scope}
		_, marketplace, _ := strings.Cut(c.PluginID, "@")
		s.Refresh = []string{HostCommand, "plugin", "marketplace", "update", marketplace}
	}
	s.Words = "update the abcd plugin at " + c.Scope + " scope with the host's plugin manager, then start a new session to load it"
	if c.PluginID != MarketplaceID {
		s.Words = "this copy came from another marketplace than abcd's; " + s.Words
	}
	if s.Dir != "" {
		s.Words = "in the project folder, " + s.Words
	}
	return s
}

// copyStep is the step that mends one copy, as the list prints it: the host's
// command for a plugin copy that differs, after its marketplace refresh for a
// copy from abcd's marketplace (words where its help shows none),
// `abcd update` for the binary on the command path, and "" for every other
// copy, a build from source and a root differing only from itself among them.
func copyStep(c Copy, help HostHelp) string {
	if !c.Differs {
		return ""
	}
	switch {
	case c.Kind.Plugin():
		s := stepFor(c, "", help)
		if cmd := s.Command(); cmd != "" {
			// The host's copy of abcd's marketplace is refreshed first, as
			// abcd update runs it (iss-2612131308578377).
			if r := s.RefreshCommand(); r != "" {
				return r + ", then " + cmd
			}
			return cmd
		}
		return s.Words
	case c.Kind == KindPathBinary:
		return LevelCommand
	}
	return ""
}

// WithSteps sets each copy's Step from the host's help.
func WithSteps(inv Inventory, help HostHelp) Inventory {
	out := inv
	out.Copies = append([]Copy(nil), inv.Copies...)
	for i := range out.Copies {
		out.Copies[i].Step = copyStep(out.Copies[i], help)
	}
	return out
}

// NeedsHelp reports whether a plugin copy differs, so that its step needs
// the host's help.
func NeedsHelp(inv Inventory) bool {
	for _, c := range inv.Copies {
		if c.Kind.Plugin() && c.Differs {
			return true
		}
	}
	return false
}

// Leveled is one scope as a second read of the host's record shows it after
// the steps ran.
type Leveled struct {
	Scope   string `json:"scope"`
	Version string `json:"version,omitempty"`
	// Level: it now stands at the step's target.
	Level bool `json:"level"`
	// Unread says why it could not be read again.
	Unread string `json:"unread,omitempty"`
}

// verify reads each step's scope in after, a fresh inventory.
func verify(steps []Step, after Inventory) []Leveled {
	var out []Leveled
	for _, s := range steps {
		l := Leveled{Scope: s.Scope, Unread: "the host's record no longer names a copy at this scope"}
		for _, c := range after.Copies {
			if c.Kind.Plugin() && c.Scope == s.Scope && c.PluginID == s.PluginID {
				l.Version, l.Unread = c.Version, c.Unread
				l.Level = c.Version != "" && c.Version == s.To
				break
			}
		}
		out = append(out, l)
	}
	return out
}

// Ran is one step's outcome.
type Ran struct {
	Step
	// Ran: its command was run; Err is what the run returned.
	Ran bool   `json:"ran"`
	Err string `json:"error,omitempty"`
}

// Applied is a leveling's outcome: each step, then each scope as a second
// read of the host's record shows it, and that read's verdict.
type Applied struct {
	Ran     []Ran     `json:"ran"`
	Leveled []Leveled `json:"leveled"`
	After   Inventory `json:"after"`
}

// Apply runs each step that has a command through run, in order, and then
// reads the copies again through read. A step said in words is not run. run
// is the front door's: it attaches the person's terminal, so the host can ask
// what it asks, and passes the host no yes of its own. A failed run does not
// stop the next. A step's marketplace refresh runs first, once for each
// marketplace, as a step of its own with the step's scope and no folder; a
// step whose refresh failed is not run, and says why.
func Apply(steps []Step, run func(Step) error, read func() Inventory) Applied {
	var out Applied
	refreshed := map[string]error{}
	for _, s := range steps {
		r := Ran{Step: s}
		if len(s.Argv) > 0 {
			if cmd := s.RefreshCommand(); cmd != "" {
				err, done := refreshed[cmd]
				if !done {
					err = run(Step{Scope: s.Scope, PluginID: s.PluginID, To: s.To, Argv: s.Refresh, Words: "refresh the host's copy of the marketplace"})
					refreshed[cmd] = err
				}
				if err != nil {
					r.Err = "the host could not refresh its copy of abcd's marketplace, so the plugin update was not run: " + err.Error()
					out.Ran = append(out.Ran, r)
					continue
				}
			}
			r.Ran = true
			if err := run(s); err != nil {
				r.Err = err.Error()
			}
		}
		out.Ran = append(out.Ran, r)
	}
	out.After = read()
	out.Leveled = verify(steps, out.After)
	return out
}

// Gap is a plugin copy abcd's install does not keep: one copy per computer,
// at user scope (dcn-2612041814302005). Its removal is printed, never run.
type Gap struct {
	What string `json:"what"`
	// Command removes the copy, run in Dir; its data folder, which the
	// user-scope copy shares, is kept.
	Command string `json:"command"`
	Dir     string `json:"dir,omitempty"`
}

// Gaps names this project's project or local scope copies, but for one its
// project's committed settings declare (dcn-2612071544547822): the host
// recreates that copy, and its removal would edit a tracked file.
func Gaps(inv Inventory) []Gap {
	var gaps []Gap
	for _, c := range inv.Copies {
		if (c.Kind != KindPluginProject && c.Kind != KindPluginLocal) || c.Declared {
			continue
		}
		gaps = append(gaps, Gap{
			What:    "a second abcd plugin copy at " + c.Scope + " scope; abcd keeps one, at user scope",
			Command: HostCommand + " plugin uninstall " + c.PluginID + " --scope " + c.Scope + " --keep-data",
			Dir:     fsutil.DisplayPath(c.project),
		})
	}
	return gaps
}
