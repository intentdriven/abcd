package cli

//go:generate go run ../../../cmd/abcd-gen-surface

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// SurfaceSnapshotPath is the committed compatibility snapshot, relative to the
// repo root. The generator writes it, the drift test (surface_test.go) diffs the
// freshly-walked surface against it, and the release guardrail reads the
// baseline copy of it out of the last release tag — so all three agree on one
// location, declared once beside the type in internal/core/surface. It sits
// under the development record rather than under docs/ because it is a
// release-gate input, not something a reader of the documentation consumes.
const SurfaceSnapshotPath = surface.SnapshotPath

// SurfaceSnapshot builds the current compatibility surface: every command in the
// tree with its flags, plus the declared entries of the two plugin manifests
// under repoRoot.
//
// It walks the shared NewRootCommand() tree — the one canonical root command,
// the same one the CLI executes — rather than the Markdown reference walker.
// GenerateReference emits prose, returns early on hidden commands, and carries no
// structured requiredness or manifest data; reusing it would bake those blind
// spots into a compatibility gate. What is shared is the tree, which is the part
// that must not diverge.
//
// The tree is built fresh here and never executed. Cobra lazily attaches its
// default `help` and `completion` machinery during execution, so snapshotting an
// executed tree would record surface that a freshly-built one does not have, and
// the answer would depend on what else ran first in the process.
func SurfaceSnapshot(repoRoot string) (surface.Snapshot, error) {
	entries, err := surface.ManifestEntries(repoRoot)
	if err != nil {
		return surface.Snapshot{}, err
	}
	return surface.NewSnapshot(commandSurface(NewRootCommand()), entries), nil
}

// GenerateSurface renders the current surface as the committed artefact's bytes.
// Both the generator and the drift test call it, so the file that is written and
// the file that is checked are produced by one code path and can never disagree
// on formatting.
func GenerateSurface(repoRoot string) ([]byte, error) {
	snap, err := SurfaceSnapshot(repoRoot)
	if err != nil {
		return nil, err
	}
	return surface.Encode(snap)
}

// GuardSurface runs the release surface guardrail for the repository at
// repoRoot: it builds the CURRENT compatibility surface from the live command
// tree and the live manifests, and hands it to the core guardrail, which reads
// the baseline out of the last release tag and answers whether a narrowing was
// declared.
//
// This is the split the architecture requires. Building the current surface
// means walking cobra, which internal/core may not do; judging a break is domain
// logic, which must not depend on a transport. The front door therefore owns the
// walk and core owns the verdict, and the dependency points one way only.
//
// It is the entry point the ship flow calls. There is deliberately no `launch
// ship` verb yet — the write path is a later phase — so today this is reached
// from tests and from whatever front door composes the cut next; the guardrail
// itself is complete and does not change when that verb arrives.
func GuardSurface(repoRoot string) (changelog.SurfaceGuard, error) {
	current, err := SurfaceSnapshot(repoRoot)
	if err != nil {
		return changelog.SurfaceGuard{}, err
	}
	return changelog.GuardSurface(repoRoot, current)
}

// commandSurface flattens a command tree into snapshot entries, depth-first from
// cmd. It is the snapshot half of surfaceWalk.
//
// Hidden commands are recorded, not skipped: the operator-internal `hook` subtree
// is invoked by name from harness wiring, so removing it breaks installations
// even though the documentation never mentions it. Ordering is left to
// surface.NewSnapshot, which sorts by command path — relying on cobra's traversal
// order would make the artefact depend on registration order.
func commandSurface(cmd *cobra.Command) []surface.Command {
	commands, _ := surfaceWalk(cmd)
	return commands
}

// CommandFacts is every command's facts (spc-2610301431075964 step 1), in
// canonical order, from a fresh tree that is never executed, for the same
// reason SurfaceSnapshot builds one.
func CommandFacts() []surface.Facts {
	_, facts := surfaceWalk(NewRootCommand())
	return surface.CanonicalFacts(facts)
}

// surfaceWalk is the one walk of the command tree both the compatibility
// snapshot and the command facts are read from, so the two can never describe
// different trees: each command yields its snapshot entry and its facts in
// the same visit. The snapshot entry keeps its schema-4 shape; what the facts
// add (defaults, closed sets, the usage line, the example and the inputs) is
// no compatibility claim and stays out of it.
func surfaceWalk(cmd *cobra.Command) ([]surface.Command, []surface.Facts) {
	commands := []surface.Command{{
		Path:   cmd.CommandPath(),
		Hidden: cmd.Hidden,
		// The help placement (itd-146): recorded so a regroup is visible in
		// the committed tree even though it changes no invocation.
		Group:    helpGroup(cmd),
		Block:    helpBlock(cmd),
		Sentence: commandSentence(cmd),
		Flags:    commandFlags(cmd),
	}}
	facts := []surface.Facts{commandFactsOf(cmd)}
	for _, child := range cmd.Commands() {
		c, f := surfaceWalk(child)
		commands = append(commands, c...)
		facts = append(facts, f...)
	}
	return commands, facts
}

// commandFactsOf is one command's facts. The inputs come from the input
// registry (inputs.go), keyed by the command's path and the flag, and an
// interview's --answers file is named as an input of its own kind.
func commandFactsOf(cmd *cobra.Command) surface.Facts {
	path := cmd.CommandPath()
	f := surface.Facts{
		Path:     path,
		Hidden:   cmd.Hidden,
		Sentence: commandSentence(cmd),
		Example:  strings.TrimSpace(cmd.Example),
	}
	persistent := cmd.PersistentFlags()
	// LocalFlags merges the persistent flags the command inherits into its
	// flag set, as executing the command does, so it runs before the usage
	// line is read: whether that line ends in "[flags]" depends on the merge,
	// and read first it would differ from the line the help prints.
	local := cmd.LocalFlags()
	f.Usage = cmd.UseLine()
	local.VisitAll(func(fl *pflag.Flag) {
		kind := surface.FlagKind(fl.Value.Type())
		ff := surface.FlagFact{
			Name:       fl.Name,
			Shorthand:  fl.Shorthand,
			Type:       kind,
			Required:   flagRequired(fl),
			Allowed:    flagAllowed(fl),
			Each:       flagEach(fl),
			Persistent: persistent.Lookup(fl.Name) != nil,
			Hidden:     fl.Hidden,
		}
		if !surface.ZeroDefault(kind, fl.DefValue) {
			ff.Default = fl.DefValue
		}
		f.Flags = append(f.Flags, ff)
		if in, ok := inputFor(path, fl.Name); ok {
			f.Inputs = append(f.Inputs, in.Fact())
		} else if name, ok := folderInputs[[2]string{path, fl.Name}]; ok {
			f.Inputs = append(f.Inputs, surface.InputFact{Flag: fl.Name, Kind: surface.InputFolder, Name: name})
		} else if fl.Name == answersFlag {
			f.Inputs = append(f.Inputs, surface.InputFact{Flag: fl.Name, Kind: surface.InputAnswers, Name: "interview answers"})
		}
	})
	for _, child := range cmd.Commands() {
		if !child.Hidden {
			f.Subcommands = append(f.Subcommands, child.Name())
		}
	}
	// What usually follows the command's success (spc-2610301431108175
	// step 6): the table holds visible commands alone, and a test holds it
	// to them, so a hidden command carries none.
	if n, ok := surface.NextFor(path); ok && !cmd.Hidden {
		f.Next, f.NoNext, f.Streaming = n.Steps, n.None, n.Streaming
	}
	return f
}

// answersFlag is the flag an interview reads its answers file through.
const answersFlag = "answers"

// folderInputs are the inputs a command reads as a folder of files rather
// than one document, keyed by command path and flag, with what the facts
// call each. One registered here is named as a folder, never as the
// interview answers every other flag named answers is: `lab matrix review`
// reads the reviewers' answers as <dir>/<reviewer-cell>/<label>.json, and no
// interview asks for them.
var folderInputs = map[[2]string]string{
	{"abcd lab matrix review", answersFlag}: "folder of the reviewers' answers, a folder per reviewer cell holding one JSON file per label",
}

// commandSentence is the sentence the manifest declares for cmd
// (itd-2609212113220149), recorded so a reworded sentence is visible in the
// committed tree and gated by its drift test. A command the manifest declares
// none for, which is every hidden command, records nothing.
func commandSentence(cmd *cobra.Command) string {
	s, _ := surface.SentenceFor(cmd.CommandPath())
	return s
}

// commandFlags reads the flags a command declares itself — its own flags plus the
// persistent flags it defines, which is exactly what cobra's LocalFlags excludes
// inherited persistent flags from. A persistent flag is therefore recorded once,
// where it is declared, so removing `--json` from the root reads as one break
// rather than one per command in the tree.
func commandFlags(cmd *cobra.Command) []surface.Flag {
	var out []surface.Flag
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		out = append(out, surface.Flag{
			Name:      f.Name,
			Shorthand: f.Shorthand,
			Type:      f.Value.Type(),
			Required:  flagRequired(f),
			Hidden:    f.Hidden,
		})
	})
	return out
}

// flagRequired reports whether cobra considers the flag mandatory. Cobra records
// requiredness as an annotation set by MarkFlagRequired rather than as a field,
// and it reads that annotation as "present and its first value is true"; this
// mirrors that reading exactly, so the snapshot's answer is the one the runtime
// would give.
func flagRequired(f *pflag.Flag) bool {
	values, found := f.Annotations[cobra.BashCompOneRequiredFlag]
	return found && len(values) > 0 && values[0] == "true"
}
