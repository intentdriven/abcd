package guard

import (
	"fmt"
	"sort"
	"strings"
)

// teach.go is the registry's teaching-plane vocabulary (spc-16, "Two planes, one
// registry"; iss-151, ruling CK1). The rules loader builds its SHELL domain
// from these renderings, over the registry the guard enforces in the
// repository (the bundled entries and the repository's own), so what an agent
// is taught before shell-heavy work is what the guard would say at the moment
// of refusal, drawn from the one registry: an entry added or removed changes
// both planes with no second edit.

// maxTaughtValues caps how many operand words a description lists. An entry
// like rm-rf-root-or-home carries every spelling of the home directory, and a
// lesson that listed them all would bury the why; the first few name the
// hazard, and the count says the rest exist.
const maxTaughtValues = 6

// RepoMark is the provenance a lesson carries when its words are a
// repository's own rather than abcd's: an entry the repository's
// .abcd/guard.json added, or a bundled entry it reworded (ruling CK1). It
// follows the entry id, as a rules override's "(repo override)" follows the
// domain name, so whose words an agent is being taught is never invisible
// (GHSA-22f8-qf5r-gjgq).
const RepoMark = "(repo)"

// SteeringLine is the one rule sent ahead of shell work while the guard is on:
// what the guard does and where the rest can be read. It is worded as a fact,
// because a hook is read as data, and a refusal says the rest at the command.
const SteeringLine = "A guard judges each shell command before it runs. It refuses or warns, says why and names the safe form. `abcd rules SHELL` lists its rules."

// OffLine opens the shell rules where the guard is switched off. Every hazard is
// then steering, which is more than one turn can carry, so the line a shortened
// domain keeps says what an agent most needs: nothing will stop the command.
const OffLine = "The shell guard is off in this repository, so nothing refuses or warns about a hazardous command. `abcd rules SHELL` lists the hazards."

// SplitLessons renders r's lessons as LessonsOver does and divides them by what
// the guard does with the command: a warned command still runs, so its lesson
// is one an agent needs first, and a refused one is corrected at the refusal
// (itd-2611041636196213). A delete entry warns only once its target is proven
// safe and is refused otherwise, so it counts as refused, unless a repository
// worded it: the refusal shows the proof's words and not the entry's, so a
// repository's would otherwise show only once a delete is proven. Under a disabled registry every
// lesson is steering, since nothing refuses, and refused is empty.
func (r Registry) SplitLessons(bundled Registry) (warned, refused []string) {
	repo := overBundled(bundled)
	ids := make([]string, 0, len(r.Entries))
	for id := range r.Entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := r.Entries[id]
		e.ID = id
		own := repo(id, e)
		l := e.lesson(own, r.Disabled)
		if r.Disabled || (e.Tier == TierWarn && (!deleteEntryIDs[id] || own)) {
			warned = append(warned, l)
		} else {
			refused = append(refused, l)
		}
	}
	return warned, refused
}

// Lessons renders every entry's Lesson in entry-id order: the rules of the
// teaching plane, one per registry entry.
func (r Registry) Lessons() []string {
	return r.lessons(func(string, Entry) bool { return false })
}

// LessonsOver renders r's lessons as Lessons does, one per entry in id order,
// and marks with RepoMark every lesson bundled does not teach word for word:
// an entry bundled lacks, or one whose lesson a repository layer changed (its
// tier, pattern, why or successor). A change no lesson shows — a fixture —
// leaves the bundled lesson unmarked, because the words taught are still
// abcd's. The registry is the guard's registry in force for the repository, so
// the plane teaches exactly what the guard enforces there.
func (r Registry) LessonsOver(bundled Registry) []string {
	return r.lessons(overBundled(bundled))
}

// overBundled reports whether an entry's lesson is not bundled's word for word.
func overBundled(bundled Registry) func(id string, e Entry) bool {
	return func(id string, e Entry) bool {
		b, ok := bundled.Entries[id]
		if !ok {
			return true
		}
		b.ID = id
		return b.Lesson() != e.Lesson()
	}
}

// lessons renders every entry in id order, marking those repo reports true for.
func (r Registry) lessons(repo func(id string, e Entry) bool) []string {
	ids := make([]string, 0, len(r.Entries))
	for id := range r.Entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		e := r.Entries[id]
		e.ID = id
		out = append(out, e.lesson(repo(id, e), r.Disabled))
	}
	return out
}

// RecallTerms returns the command head of every entry, sorted and unique: the
// command followed by its subcommands, as it stands in command position
// (`git push`, `gh repo delete`, `rm`). They are the registry's own recall
// vocabulary for the teaching plane — narrow by construction, because the head
// carries the subcommand: `git push` recalls it and the bare word "push" does
// not.
//
// An entry marked EverydayVerb offers its head only joined to a shape its own
// pattern declares (recallShapes), never bare: `kill` is an ordinary English
// verb, and "kill the feature flag" is not shell work (iss-2609300123431381).
// The mark is the registry's, so the exclusion has one source; an unmarked
// entry with the same head still offers it bare.
func (r Registry) RecallTerms() []string {
	seen := map[string]bool{}
	var out []string
	add := func(term string) {
		if term == "" || seen[term] {
			return
		}
		seen[term] = true
		out = append(out, term)
	}
	for _, e := range r.Entries {
		if e.EverydayVerb != nil && *e.EverydayVerb {
			for _, term := range e.Pattern.recallShapes() {
				add(term)
			}
			continue
		}
		add(e.Pattern.head())
	}
	sort.Strings(out)
	return out
}

// recallShapes are the recall terms of a pattern whose head is an everyday
// verb: the head joined to each flag or operand shape the pattern declares, as
// it is written on a command line — every alternative of a flag group, every
// flag a flag-value constraint names, every operand prefix and operand word,
// and for an args_from source both readings the matcher makes, the command
// substitution (`kill $(pgrep`) and the xargs pipeline (`xargs kill`), plus
// the source's own head bare (`pgrep`, `pidof`). The source is the search the
// hazard turns on, not the everyday verb, so it recalls wherever a signal flag
// or a wrapping shell stands between the verb and it (`kill -9 $(pgrep make)`,
// `kill $(sh -c 'pgrep make')`).
//
// The rules loader matches a term with its punctuation collapsed to spaces, so
// a shape carrying no letter or digit (`+`, `/`) would match as the bare head;
// it is not offered. A pattern that declares no shape left (only an operand
// count) offers no term at all: the bare verb is exactly what the mark
// withholds.
func (p Pattern) recallShapes() []string {
	head := p.head()
	if head == "" {
		return nil
	}
	var out []string
	with := func(shape string) {
		if strings.IndexFunc(shape, isAlnum) >= 0 {
			out = append(out, head+" "+shape)
		}
	}
	for _, group := range p.Flags {
		for _, alt := range strings.Split(group, "|") {
			with(strings.TrimSpace(alt))
		}
	}
	for _, fv := range p.FlagValues {
		for _, alt := range strings.Split(fv.Flag, "|") {
			with(strings.TrimSpace(alt))
		}
	}
	for _, pre := range p.ArgPrefixes {
		with(strings.TrimSpace(pre))
	}
	for _, v := range p.ArgValues {
		with(strings.TrimSpace(v))
	}
	for _, src := range p.ArgsFrom {
		if h := src.head(); h != "" {
			out = append(out, head+" $("+h, h)
		}
	}
	if len(p.ArgsFrom) > 0 {
		out = append(out, "xargs "+head)
	}
	return out
}

func isAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// ScriptLesson is the rule the teaching plane carries for the script reading
// (adr-2610091150447054), which no registry entry describes: what the guard
// reads before it judges a command, what blocks, and what it does not see. It
// opens with the guard-off lead under a disabled registry, as every lesson does.
func (r Registry) ScriptLesson() string {
	lead := "Read by the guard (" + scriptHazardEntryID + ", " + scriptWrittenEntryID + ")"
	if r.Disabled {
		return guardOffLead + " (" + scriptHazardEntryID + ", " + scriptWrittenEntryID + "): a script a shell runs can " +
			"do anything the command beside it could, and one written earlier on the same line is the file that runs, " +
			"unread. Instead: write a script in one command, read it, and run it in the next."
	}
	return lead + ": a script a shell runs — `bash f`, `source f`, `bash < f`, a direct `./f.sh`, " +
		"and the startup files `BASH_ENV`, `ENV`, `--rcfile`/`--init-file` or an assigned `ZDOTDIR`/`HOME` select — " +
		"is read before the command and judged by the entries above, and a script written earlier on the same line " +
		"is refused outright, because the file read now is not the one that runs. Instead: write a script in one " +
		"command and run it in the next. Not read: other interpreters' files (`python3 f.py`, `make`, `npm run`), " +
		"programs, the account's own `~/.bashrc` and `~/.zshenv`, `eval \"$(cat f)\"`, or a file changed after the check."
}

// Lesson is the one-line rule an entry teaches: whether the guard refuses or
// warns, the entry id, the command it describes, the plain-language why, and
// the safe successor.
func (e Entry) Lesson() string { return e.lesson(false, false) }

// guardOffLead opens every lesson of a disabled registry. A committed
// "disabled": true refuses and warns about nothing, so "Refused by the guard"
// would be a false sentence; the hazard is still taught, because the teaching
// switch is rules.json's and independent of the guard's (spc-16).
const guardOffLead = "Hazard (guard off)"

// lesson is Lesson with the repository's provenance mark after the id when
// repo is set, and the guard-off lead when the registry is disabled.
func (e Entry) lesson(repo, disabled bool) string {
	lead := "Refused by the guard"
	switch {
	case disabled:
		lead = guardOffLead
	case e.Tier == TierWarn:
		lead = "Warned by the guard"
	}
	id := "(" + e.ID + ")"
	if repo {
		id += " " + RepoMark
	}
	return fmt.Sprintf("%s %s: %s. %s Instead: %s",
		lead, id, e.Pattern.Describe(), strings.TrimSpace(e.Why), strings.TrimSpace(e.Successor))
}

// head is the command with its subcommands, space-joined.
func (p Pattern) head() string {
	parts := []string{strings.TrimSpace(p.Command)}
	if p.Subcommand != "" {
		parts = append(parts, p.Subcommand)
		if p.Subcommand2 != "" {
			parts = append(parts, p.Subcommand2)
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// Describe renders the pattern as the command it matches, in plain words: the
// command head, then each declared constraint in the order the matcher applies
// them. Every constraint an entry declares appears, so a lesson never
// describes a narrower or broader command than the guard refuses.
func (p Pattern) Describe() string {
	var b strings.Builder
	b.WriteString("`" + p.head() + "`")

	var with []string
	for _, group := range p.Flags {
		with = append(with, orList(alternatives(group)))
	}
	for _, fv := range p.FlagValues {
		if text, ok := flagValueShapeTaught[fv.Shape]; ok {
			with = append(with, orList(alternatives(fv.Flag))+" set to "+text)
			continue
		}
		with = append(with, orList(alternatives(fv.Flag))+" set to "+orList(quoteAll(fv.Values)))
	}
	for _, pre := range p.ArgPrefixes {
		with = append(with, "an operand starting `"+pre+"`")
	}
	for _, shape := range p.ArgShapes {
		if shape == ShapeUnguardedVariablePath {
			with = append(with, "an operand that starts with a variable that can be empty followed by `/` (`\"$VAR\"/…`, `$VAR/…`, `\"${VAR}\"/…`, `${VAR}/…`)")
		}
		if shape == ShapeForgeRefPath {
			with = append(with, "a `…/git/refs/…` path")
		}
		if shape == ShapeForgeRunCancelPath {
			with = append(with, "a `…/actions/runs/<id>/cancel` path")
		}
		if shape == ShapeForgeRunCancelOpenPath {
			with = append(with, "a path whose end the line does not fix")
		}
		if shape == ShapeReleaseTag {
			with = append(with, "a release tag as its operand")
		}
	}
	switch {
	case p.MinOperands == 1:
		with = append(with, "an operand")
	case p.MinOperands > 1:
		with = append(with, fmt.Sprintf("at least %d operands", p.MinOperands))
	}
	if len(with) > 0 {
		b.WriteString(" with " + strings.Join(with, " and "))
	}

	if len(p.NotSubcommand2) > 0 {
		b.WriteString(", unless the next word is " + orList(quoteAll(p.NotSubcommand2)))
	}
	for _, group := range p.NotFlags {
		b.WriteString(", unless it carries " + orList(alternatives(group)))
	}
	for _, group := range p.AbsentFlags {
		b.WriteString(", where it writes no " + orList(alternatives(group)))
	}

	if len(p.ArgsFrom) > 0 {
		var sources []string
		seen := map[string]bool{}
		for _, src := range p.ArgsFrom {
			if h := src.head(); !seen[h] {
				seen[h] = true
				sources = append(sources, "`"+h+"`")
			}
		}
		b.WriteString(" given pids printed by " + orList(sources))
	}
	for _, ap := range p.ArgPaths {
		b.WriteString(", on a `" + ap.Root + strings.Repeat("/*", max(ap.Segments-1, 0)) + "` path")
	}
	if len(p.ArgValues) > 0 {
		shown := quoteAll(p.ArgValues)
		if len(shown) > maxTaughtValues {
			rest := len(shown) - maxTaughtValues
			shown = append(shown[:maxTaughtValues:maxTaughtValues], fmt.Sprintf("%d more spellings like them", rest))
		}
		b.WriteString(", on " + orList(shown))
	}
	if p.AfterCD != nil && *p.AfterCD {
		b.WriteString(", after a `cd`, `pushd` or `popd` earlier in the same chain")
	}
	if len(p.Env) > 0 {
		b.WriteString(", with " + orList(quoteAll(p.Env)) + " set in its environment by the line")
	}
	return b.String()
}

// alternatives splits a "|"-separated alternation group into quoted words,
// dropping empty alternatives (Validate refuses a group with none).
func alternatives(group string) []string {
	var out []string
	for _, alt := range strings.Split(group, "|") {
		if alt = strings.TrimSpace(alt); alt != "" {
			out = append(out, "`"+alt+"`")
		}
	}
	return out
}

func quoteAll(words []string) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = "`" + w + "`"
	}
	return out
}

// orList joins words as prose: "a", "a or b", "a, b or c".
func orList(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

// flagValueShapeTaught is how a lesson says each flag-value shape.
var flagValueShapeTaught = map[string]string{
	ShapeForcedRefMutation:       "a query that force-moves a ref",
	ShapeForcedRefMutationAnyKey: "a value that force-moves a ref",
	ShapeRefUpdateQuery:          "a query naming a ref update",
	ShapeForceField:              "a field setting force",
	ShapeRefForceField:           "a field setting force to anything but false",
	ShapeRESTBodyField:           "a body that is not a GraphQL query",
	ShapeSettingsUnchecked:       "settings that turn the permission checks off or grant permission rules",
}
