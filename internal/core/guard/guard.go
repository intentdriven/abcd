package guard

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
	"sort"
	"strings"
)

// SchemaVersion is the guard config schema this build implements. It is
// independent of the rules loader's schema: the two features keep separate
// switches so a rules kill switch can never silently disable a safety guard.
const SchemaVersion = 1

// Tier values, mirroring the record-lint severity family: a blocker refuses the
// command, a warn lets it through with the warning attached.
const (
	TierBlocker = "blocker"
	TierWarn    = "warn"
)

// Verdict is the decision a front door acts on.
type Verdict string

const (
	// VerdictAllow means no entry matched: run the command.
	VerdictAllow Verdict = "allow"
	// VerdictWarn means a warn-tier entry matched: run the command with the
	// warning surfaced.
	VerdictWarn Verdict = "warn"
	// VerdictBlock means a blocker-tier entry matched: refuse, and reply with
	// the successor as the block message.
	VerdictBlock Verdict = "block"
)

// Pattern is a command-position match expressed over shell tokens, never raw
// text. All declared constraints must hold for the pattern to fire.
type Pattern struct {
	// Command is the executable that must stand in command position. It is
	// compared against the segment's argv[0] by basename, so /bin/rm matches rm.
	Command string `json:"command"`
	// Subcommand, when set, must be the first non-flag argument (git push,
	// git reset). ValueFlags lets a global option that consumes the next token
	// be skipped while looking for it.
	Subcommand string `json:"subcommand,omitempty"`
	// Subcommand2, when set, must be the SECOND non-flag argument — the
	// two-level grammar `gh repo delete`, which one Subcommand cannot express
	// (`gh repo list` and `gh repo delete` share their first level, and only one
	// of them is a hazard).
	Subcommand2 string `json:"subcommand2,omitempty"`
	// NotSubcommand2 stands the entry down where the SECOND non-flag argument is
	// one of these words: `abcd experiment` starts a run, whatever follows it, and
	// `abcd experiment report` only reads one. Only a word the line fixes, with
	// none it leaves open before it, stands the entry down (namesAnother).
	NotSubcommand2 []string `json:"not_subcommand2,omitempty"`
	// SubcommandNamed, when true, requires the line's own text to name
	// Subcommand and Subcommand2: a word that is nothing but substitutions
	// stands for neither. By default such a word is read as every subcommand,
	// the safe reading for a warning or an entry that also asks for a flag. A
	// blocker naming only a subcommand needs this, or it refuses `git "$@"` and
	// `git $(echo status)`, and any other git entry loses a line to it. A word
	// with text of its own (`filter-$(x)`) is still read as what it can become.
	// It is a pointer, as AfterCD is, so a per-repo override can lift it as well
	// as set it.
	SubcommandNamed *bool `json:"subcommand_named,omitempty"`
	// ValueFlags are flags of Command that consume the FOLLOWING token, so the
	// scan for Subcommand steps over the value rather than reading it as the
	// subcommand (`git -C /repo push`).
	ValueFlags []string `json:"value_flags,omitempty"`
	// Flags are argument constraints. Each element is one alternation group
	// written with "|" ("--force|-f"); every group must be satisfied by some
	// argument token. A long alternative also matches its --flag=value form; a
	// single-letter short alternative also matches inside a bundled cluster
	// (-rf satisfies -r and -f).
	Flags []string `json:"flags,omitempty"`
	// NotFlags stand the entry down: when a typed argument after the subcommand
	// is an alternative of any listed "a|b" group, the command is not the hazard
	// (`git prune -n` only looks). They are read as Flags are, an abbreviation
	// included. A line with a word a substitution helps to write among its
	// arguments, or with `--no-<flag>` among them, is not stood down (standsDown).
	NotFlags []string `json:"not_flags,omitempty"`
	// AbsentFlags hold the entry to lines that write none of the listed flags:
	// each element is an alternation group as Flags are, and a typed argument
	// the line fixes that is one of its alternatives (`-X`, `-XGET`,
	// `--method=PUT`) stands the entry down. `gh api` with a field sends a
	// POST only where no method is written. Unlike NotFlags, a word a
	// substitution writes elsewhere on the line does not keep the entry
	// standing, and a flag a substitution may write does not stand it down.
	AbsentFlags []string `json:"absent_flags,omitempty"`
	// FlagValues constrain what a flag is SET TO, not merely that it is present.
	// `gh api -X DELETE repos/owner/repo` deletes the repository and
	// `gh api -X GET repos/owner/repo` reads it, so an entry that could only ask
	// whether -X appears would have to choose between missing the first and
	// refusing the second. Every listed constraint must be satisfied.
	FlagValues []FlagValue `json:"flag_values,omitempty"`
	// ArgPaths constrain an operand that names a slash-separated resource path,
	// by its first segment AND its exact depth. Depth is the point: DELETE on
	// `repos/{owner}/{repo}` destroys the repository, while DELETE on a deeper
	// path under it (a branch ref, a release) is ordinary work that stays
	// allowed. Every listed constraint must be satisfied.
	ArgPaths []PathArg `json:"arg_paths,omitempty"`
	// ArgPrefixes constrain an OPERAND rather than a flag: every listed prefix
	// must be carried by some non-flag argument. It is what describes a hazard
	// spelled without any flag at all — `git push origin +main:main`, where the
	// leading `+` on the refspec is a force push by another name and Flags has
	// nothing to look at.
	ArgPrefixes []string `json:"arg_prefixes,omitempty"`
	// ArgPrefixesLiteral, when true, requires each arg_prefixes prefix to be
	// the operand's own text before its first substitution, as typed. By
	// default a substitution is read as printing nothing, so `"$(x)"+main:main`
	// carries `+`, which is the safe reading for a refusal. A warning about a
	// prefix that ordinary spellings place after a substitution
	// (`"$(git branch --show-current)":main` is a push, not a delete) sets it,
	// so the text a substitution prints is never read as the prefix's
	// absence. It is a pointer, as AfterCD is, so a per-repo override can
	// lift it as well as set it.
	ArgPrefixesLiteral *bool `json:"arg_prefixes_literal,omitempty"`
	// ArgValues constrain an OPERAND to one exact word: some non-flag argument
	// must be one of the listed words, compared by its known text. It is what
	// separates `rm -rf /` and `rm -rf ~`, which destroy the machine or the
	// home directory, from `rm -rf /tmp/build`, which a prefix could not tell
	// apart. The words are compared as written, before the shell expands them:
	// `$HOME` is the word `$HOME`, and `*` the word `*`. An operand is also
	// compared as a path with its redundant separators taken out: `//*` is
	// the word `/*`, and `$HOME/./` the word `$HOME/`. Where the list holds
	// `~`, an absolute path that names where the home stands, or a folder that
	// holds it, is also read as the `~` path it names (homepath.go).
	ArgValues []string `json:"arg_values,omitempty"`
	// homes is where the home stands, for a pattern whose ArgValues name it;
	// ReadingFrom sets it.
	homes []homeSpelling
	// ArgShapes constrain an OPERAND by a shape of the word as the line wrote
	// it, which neither a fixed prefix nor an exact word can say: every listed
	// shape must be carried by some non-flag argument. The shapes are a closed
	// set the matcher knows (argShapes), so a misspelt name is refused at load
	// rather than describing an operand nothing can be.
	//
	// ShapeUnguardedVariablePath is an operand that begins with a variable
	// whose value can be empty, directly followed by `/` (`"$VAR"/*`,
	// `${VAR}/x`, `"$VAR/x"`): empty or unset, it names a path from the
	// filesystem root. `"${VAR:?}"/x` is not it, nor is a default that cannot
	// be empty (`"${TMPDIR:-/tmp}"/x`), a variable later in the path
	// (`./build/$name`), or a bare `"$VAR"`, which empties to no path at all.
	// `$HOME` and `$PWD` are not counted: the login and the shell set them,
	// and the entries that name them own a delete of them.
	//
	// ShapeForgeRefPath is a forge API path to a git ref (`…/git/refs/…`), or a
	// word a substitution helps to
	// write that can still be one (forgeRefPathCouldBe).
	//
	// ShapeReleaseTag is a release tag, or a word that can still be one
	// (releaseTagCouldBe), standing as the first operand after the subcommand.
	//
	// ShapeForgeRunCancelPath is a forge API path that cancels a workflow run
	// (`…/actions/runs/<id>/cancel` or `…/force-cancel`), or a word a
	// substitution helps to write that can still be one, its last segment
	// fixed (forgeRunCancelPathCouldBe). ShapeForgeRunCancelOpenPath is one
	// whose last segment the line does not fix
	// (forgeRunCancelOpenPathCouldBe).
	ArgShapes []string `json:"arg_shapes,omitempty"`
	// MinOperands, when set, requires at least that many non-flag arguments
	// (value_flags stepped over). It is what separates a kill BY PATTERN —
	// `pkill make`, whose operand is the pattern — from `pkill -g 4242`, which
	// names a process group and carries no pattern at all.
	MinOperands int `json:"min_operands,omitempty"`
	// ArgsFrom, when set, additionally requires that the command's arguments
	// come, at least in part, from the output of a command matching one of
	// these patterns: a command substitution in a word after the command, or,
	// where `xargs` runs the command, the commands before it in the pipeline
	// that feeds xargs. It is what reads `kill $(pgrep -f make)` and `pgrep -f
	// make | xargs kill` as the kill by name they are, while `kill 4242` and
	// `kill $(cat pidfile)` stay a kill of the pid named. A pattern listed here
	// is a plain one: it may not itself carry args_from or after_cd.
	ArgsFrom []Pattern `json:"args_from,omitempty"`
	// AfterCD, when true, additionally requires that some EARLIER command in the
	// same chain is a `cd`, `pushd` or `popd` — the cd-chain structure (`cd
	// scratch && rm -rf *`) whose hazard is that a failed directory change
	// silently redirects the command. A nil
	// pointer means false; it is a pointer so a per-repo override can turn the
	// requirement off as well as on.
	AfterCD *bool `json:"after_cd,omitempty"`
	// Env, when set, additionally requires that the line sets one of these
	// environment variables for the command: as an assignment before it
	// (`NAME=value cmd`), as an operand of a wrapper that sets the
	// environment (`env NAME=value cmd`), or by an `export NAME` or `export
	// NAME=value` earlier in the line, or a `declare -x` or `typeset -x` of
	// it, which exports it as export does. It is what reads a
	// program that takes a setting from its environment as well as from its
	// flags: opencode reads its permission setting from OPENCODE_PERMISSION.
	// Names are compared exactly, as the environment does.
	Env []string `json:"env,omitempty"`
}

// FlagValue is one flag-with-value constraint: some argument must set one of
// Flag's "|"-separated alternatives to one of Values.
type FlagValue struct {
	// Flag is an alternation group written with "|" ("-X|--method"), matching
	// the spelling Pattern.Flags uses.
	Flag string `json:"flag"`
	// Values are the accepted settings. They are compared case-insensitively:
	// an HTTP method's case is not what makes it destructive, and a constraint a
	// change of case walks past is not a constraint.
	Values []string `json:"values"`
	// Shape, in place of Values, accepts a setting by a shape of the text the
	// line fixes. The shapes are a closed set the matcher knows (flagValueShapes).
	Shape string `json:"shape,omitempty"`
}

// PathArg is one operand constraint for a slash-separated resource path.
type PathArg struct {
	// Root is the first path segment the operand must have ("repos").
	Root string `json:"root"`
	// Segments is the EXACT number of segments the operand must hold, counting
	// Root: three for `repos/{owner}/{repo}`. Exact rather than a maximum,
	// because it is the deeper paths — not the shallower ones — that stay
	// allowed.
	Segments int `json:"segments"`
}

// Fixtures is an entry's proof corpus: command lines it must fire on, and
// command lines it must not. The admission gate in fixtures_test.go enforces
// both sides plus the 40% known-good floor.
type Fixtures struct {
	KnownBad  []string `json:"known_bad,omitempty"`
	KnownGood []string `json:"known_good,omitempty"`
}

// Entry is one hazard. The map key in Registry.Entries is its id; ID is filled
// from that key on load, so the key is always authoritative — a declared id is
// accepted (the documented entry shape spells one out) and then overwritten,
// never used to rename the entry.
type Entry struct {
	ID        string   `json:"id,omitempty"`
	Pattern   Pattern  `json:"pattern"`
	Tier      string   `json:"tier"`
	Successor string   `json:"successor"`
	Why       string   `json:"why"`
	Fixtures  Fixtures `json:"fixtures,omitempty"`
	// EverydayVerb, when true, marks the entry's command head as an everyday
	// English verb (`kill`) rather than a shell-only word (`pkill`, `rm`). It
	// changes nothing the guard refuses: it narrows the teaching plane's recall
	// (RecallTerms), which offers such a head only joined to an operand or flag
	// shape the pattern declares, so prose that merely uses the verb does not
	// recall the shell lessons (iss-2609300123431381). It is a pointer, as
	// Pattern.AfterCD is, so a per-repo override can lift the mark as well as
	// set it.
	EverydayVerb *bool `json:"everyday_verb,omitempty"`
}

// Registry is the merged, validated hazard model: the bundled defaults overlaid
// with the per-repo override.
type Registry struct {
	SchemaVersion int              `json:"schema_version"`
	Disabled      bool             `json:"disabled"`
	Entries       map[string]Entry `json:"entries"`

	// mains is the main checkouts a front door protects (maincheckout.go,
	// ProtectingMainCheckouts); nil judges no checkout.
	mains *MainCheckouts

	// marks is the reading of the case-pattern mark one check is made under
	// (casemark.go). A check sets it on its own copy of the registry; nil
	// judges by the tokenizer's marks.
	marks *markReading

	// worktrees counts the working trees of the repository this registry was
	// loaded for (stash.go, deletes.go); nil for a registry with no repository
	// behind it.
	worktrees func() int

	// files is the directory a command runs in and the files the guard has
	// read for it (script.go); nil for a registry that reads no file, which
	// is what Defaults returns until a front door names the directory.
	files *Files

	// forge is the forge-text opt-in of the repository this registry was
	// loaded for (forge.go); nil for a registry with no repository behind it.
	forge *forgeGate

	// merge is the facilitator mode a front door handed in (merge.go,
	// WithMergeMode); nil judges no merge command.
	merge *mergeGate
	// deletes proves a delete's targets safe (deletes.go); nil for a registry
	// no front door attached one to, which refuses every delete.
	deletes DeleteProver
}

// Decision is what core returns for one candidate command. It carries no
// formatting and no exit status — the front door decides how to render it, and
// the hook shim decides what to do with a broken guard.
type Decision struct {
	Verdict Verdict `json:"verdict"`
	// EntryID, Tier, Successor, and Why describe the winning entry; they are
	// empty on an allow.
	EntryID   string `json:"entry_id,omitempty"`
	Tier      string `json:"tier,omitempty"`
	Successor string `json:"successor,omitempty"`
	Why       string `json:"why,omitempty"`
	// Message is the ready-to-surface sentence: the why plus the successor, so
	// the refusal itself teaches the safe form.
	Message string `json:"message,omitempty"`
	// Matches lists every entry the command tripped (blocker ids first, then
	// warn, each in id order), so a warn plane can surface all of them. It
	// includes the reserved synthetic id when an execute-a-string payload raised
	// an entry-less verdict.
	Matches []string `json:"matches,omitempty"`
	// Family and Reason describe an entry-less (synthetic) verdict — an
	// execute-a-string wrapper, or a brace group the tokenizer cannot expand:
	// the family that raised it and the plain-language reason. They are empty on
	// an ordinary registry match. The raw payload is deliberately not carried —
	// nothing reads it yet.
	Family string `json:"family,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Diagnostics are notes about the check that change no verdict: a script
	// the command runs that does not exist, so there was nothing to read
	// (script.go). They ride on any verdict, an allow included.
	Diagnostics []string `json:"diagnostics,omitempty"`
	// AllowableOnce marks a block whose only cause is a delete the guard could
	// not prove safe (deletes.go): a person's one-shot allow of the exact line
	// lets it through the hook (allowonce.go). Any other blocker leaves it
	// false, and no allow can pass it.
	AllowableOnce bool `json:"allowable_once,omitempty"`
	// Unjudged marks a line whose changes to a main checkout git left
	// unjudged (MainUnjudged). It changes no verdict; the hook says it.
	Unjudged bool `json:"-"`
}

//go:embed defaults/guard.json
var defaultsJSON []byte

// defaultRegistry is parsed once at init; a malformed embedded asset is a build
// error surfaced as a panic (it can never happen at runtime).
var defaultRegistry = mustParseDefaults()

func mustParseDefaults() Registry {
	r, err := parse(defaultsJSON)
	if err != nil {
		panic("guard: bundled defaults are malformed: " + err.Error())
	}
	if err := Validate(r); err != nil {
		panic("guard: bundled defaults fail validation: " + err.Error())
	}
	return r
}

// Defaults returns a deep copy of the binary-bundled registry, safe for the
// caller to mutate.
func Defaults() Registry { return cloneRegistry(defaultRegistry) }

// parse decodes registry JSON and stamps each entry's ID from its map key.
// Unknown fields and trailing content are rejected: a misspelt key would
// otherwise be dropped in silence, and the blocker a repo believed it had
// declared would simply not exist (a safety config fails closed on
// unrecognised input).
func parse(data []byte) (Registry, error) {
	var r Registry
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Registry{}, fmt.Errorf("%w: %v", ErrMalformedConfig, err)
	}
	if jsonstrict.NoTrailing(dec) != nil {
		return Registry{}, fmt.Errorf("%w: trailing content after the JSON object", ErrMalformedConfig)
	}
	for id, e := range r.Entries {
		e.ID = id
		r.Entries[id] = e
	}
	return r, nil
}

// maxLessonFieldBytes caps an entry's why and its successor, each. A warned
// entry's lesson injects both into an agent's context word for word (teach.go), and
// a refusal prints both, so an unbounded field is an unbounded injection that would
// push other domains out of the rules loader's budget. The longest bundled why is
// under 330 bytes and the longest successor under 310, so 1,024 bytes leaves a
// repository more than three times the room abcd's own entries use while
// keeping one lesson to a few hundred tokens at most.
const maxLessonFieldBytes = 1024

// Validate checks the registry schema: the schema version, every entry id, and
// every entry's tier, pattern command, successor, and why. A per-repo override
// is validated AFTER merging, so an override can never produce an entry the
// bundled defaults would not have been allowed to ship.
func Validate(r Registry) error {
	if r.SchemaVersion != SchemaVersion {
		return fmt.Errorf("%w: schema_version must be %d, got %d", ErrSchemaVersion, SchemaVersion, r.SchemaVersion)
	}
	ids := make([]string, 0, len(r.Entries))
	for id := range r.Entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if !validEntryID(id) {
			return fmt.Errorf("%w: entry id %q must match [a-z0-9][a-z0-9-]*", ErrInvalidEntry, id)
		}
		// The guard speaks under reserved ids of its own for verdicts that have no
		// entry behind them. An entry claiming one would be indexed out of r.Entries
		// by a synthetic winner — a blank message — and would let a repo dress an
		// ordinary hazard up as the guard's own voice.
		if containsString(reservedEntryIDs, id) {
			return fmt.Errorf("%w: entry id %q is reserved for the guard's own entry-less verdicts", ErrInvalidEntry, id)
		}
		e := r.Entries[id]
		switch e.Tier {
		case TierBlocker, TierWarn:
		default:
			return fmt.Errorf("%w: entry %s has tier %q, want %q or %q", ErrUnknownTier, id, e.Tier, TierBlocker, TierWarn)
		}
		// A refusal with no successor leaves its replacement in prose only, and
		// one with no why cannot teach — both are load-time rejections, as in
		// the record-lint banned_tokens family (iss-51).
		if strings.TrimSpace(e.Successor) == "" {
			return fmt.Errorf("%w: entry %s has no successor", ErrInvalidEntry, id)
		}
		if strings.TrimSpace(e.Why) == "" {
			return fmt.Errorf("%w: entry %s has no why", ErrInvalidEntry, id)
		}
		// Both are taught word for word, so both are bounded: a file that
		// teaches past the bound is refused, never truncated in silence.
		if n := len(e.Why); n > maxLessonFieldBytes {
			return fmt.Errorf("%w: entry %s has a why of %d bytes, over the %d-byte bound", ErrInvalidEntry, id, n, maxLessonFieldBytes)
		}
		if n := len(e.Successor); n > maxLessonFieldBytes {
			return fmt.Errorf("%w: entry %s has a successor of %d bytes, over the %d-byte bound", ErrInvalidEntry, id, n, maxLessonFieldBytes)
		}
		if err := validatePattern(id, e.Pattern); err != nil {
			return err
		}
		// A source an entry reads its arguments from is a pattern in its own
		// right, held to the same checks, and a plain one: a source that named
		// its own sources, or a cd chain, would describe a reading the matcher
		// does not make.
		for i, src := range e.Pattern.ArgsFrom {
			where := fmt.Sprintf("%s args_from %d", id, i)
			if len(src.ArgsFrom) > 0 || src.AfterCD != nil || len(src.Env) > 0 {
				return fmt.Errorf("%w: entry %s may not carry args_from, after_cd or env of its own", ErrInvalidEntry, where)
			}
			if err := validatePattern(where, src); err != nil {
				return err
			}
		}
	}
	return nil
}

// validatePattern checks one pattern's own constraints: the ones that would
// otherwise describe a command nothing can be, and so an entry that looks armed
// and never fires. id names the entry, or the entry's source, in the refusal.
func validatePattern(id string, p Pattern) error {
	if strings.TrimSpace(p.Command) == "" {
		return fmt.Errorf("%w: entry %s has no pattern command", ErrInvalidEntry, id)
	}
	// The command is compared against a token's BASENAME, and a subcommand is
	// only ever a non-flag argument, so a path, a phrase, or a leading dash
	// describes a pattern nothing can satisfy. Reject it here rather than
	// ship an entry that looks armed and never fires.
	if strings.ContainsAny(p.Command, "/ \t") {
		return fmt.Errorf("%w: entry %s pattern command %q is a path or phrase and could never match a command name", ErrInvalidEntry, id, p.Command)
	}
	// An environment variable's name is a shell name; any other word is a
	// variable no line can set, and the entry would never fire.
	for i, name := range p.Env {
		if !isName(name) {
			return fmt.Errorf("%w: entry %s env name %d is %q, which is not a variable name a line can set", ErrInvalidEntry, id, i, name)
		}
	}
	if strings.HasPrefix(p.Subcommand, "-") {
		return fmt.Errorf("%w: entry %s subcommand %q starts with a dash and could never match a non-flag argument", ErrInvalidEntry, id, p.Subcommand)
	}
	if strings.HasPrefix(p.Subcommand2, "-") {
		return fmt.Errorf("%w: entry %s subcommand2 %q starts with a dash and could never match a non-flag argument", ErrInvalidEntry, id, p.Subcommand2)
	}
	// A word of not_subcommand2 is an operand, after a subcommand, where no
	// subcommand2 is asked for: any other describes a line nothing can be.
	for i, w := range p.NotSubcommand2 {
		if p.Subcommand == "" || p.Subcommand2 != "" || strings.TrimSpace(w) == "" || strings.HasPrefix(w, "-") {
			return fmt.Errorf("%w: entry %s not_subcommand2 %d is %q; it takes a word that is no flag, in an entry with a subcommand and no subcommand2", ErrInvalidEntry, id, i, w)
		}
	}
	// An empty flag group can never be satisfied, so it would silently
	// defang the entry rather than fail loudly — the one failure mode a
	// guard must not have.
	for i, group := range p.Flags {
		if !hasAlternative(group) {
			return fmt.Errorf("%w: entry %s flag group %d is empty and could never match", ErrInvalidEntry, id, i)
		}
	}
	// An empty argument prefix is carried by every operand, so the entry
	// would fire on anything that reached it: the over-blocking twin of the
	// empty flag group, and as invisible in the file.
	// A literal reading of no prefix constrains nothing: the field says the
	// entry reads a prefix it does not have.
	if p.SubcommandNamed != nil && *p.SubcommandNamed && p.Subcommand == "" {
		return fmt.Errorf("%w: entry %s sets subcommand_named without a subcommand", ErrInvalidEntry, id)
	}
	if p.ArgPrefixesLiteral != nil && *p.ArgPrefixesLiteral && len(p.ArgPrefixes) == 0 {
		return fmt.Errorf("%w: entry %s sets arg_prefixes_literal without any arg_prefixes", ErrInvalidEntry, id)
	}
	for i, prefix := range p.ArgPrefixes {
		if strings.TrimSpace(prefix) == "" {
			return fmt.Errorf("%w: entry %s argument prefix %d is empty and would match every argument", ErrInvalidEntry, id, i)
		}
		// A prefix constrains an OPERAND, and `operandIndexes` never
		// returns a token that starts with a dash — it reads those as
		// flags. A dashed
		// prefix therefore describes an argument nothing can be: the silent
		// defang again, one field along. A flag belongs in Flags.
		if strings.HasPrefix(prefix, "-") {
			return fmt.Errorf("%w: entry %s argument prefix %q starts with a dash and could never match a non-flag argument", ErrInvalidEntry, id, prefix)
		}
	}
	// An empty argument value matches an empty operand nobody meant, and a
	// dashed one describes an operand nothing can be: the two defangs the
	// prefix check above refuses, one field along.
	for i, value := range p.ArgValues {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%w: entry %s argument value %d is empty and could never name a target", ErrInvalidEntry, id, i)
		}
		if strings.HasPrefix(value, "-") {
			return fmt.Errorf("%w: entry %s argument value %q starts with a dash and could never match a non-flag argument", ErrInvalidEntry, id, value)
		}
	}
	// A shape the matcher does not know describes an operand nothing can be:
	// the silent defang again, one field along.
	for i, shape := range p.ArgShapes {
		if !argShapes[shape] {
			return fmt.Errorf("%w: entry %s argument shape %d is %q, which is not a shape the guard knows", ErrInvalidEntry, id, i, shape)
		}
	}
	// A flag-value constraint with no flag, or with no accepted value, can
	// never be satisfied — the silent defang again, one field along.
	for i, fv := range p.FlagValues {
		if !hasAlternative(fv.Flag) {
			return fmt.Errorf("%w: entry %s flag-value constraint %d names no flag and could never match", ErrInvalidEntry, id, i)
		}
		if fv.Shape != "" && !flagValueShapes[fv.Shape] {
			return fmt.Errorf("%w: entry %s flag-value constraint %d has shape %q, which is not a shape the guard knows", ErrInvalidEntry, id, i, fv.Shape)
		}
		if fv.Shape == "" && !hasAnyValue(fv.Values) {
			return fmt.Errorf("%w: entry %s flag-value constraint %d accepts no value and could never match", ErrInvalidEntry, id, i)
		}
	}
	for i, group := range p.AbsentFlags {
		if !hasAlternative(group) {
			return fmt.Errorf("%w: entry %s absent_flags group %d names no flag and could never stand the entry down", ErrInvalidEntry, id, i)
		}
		// An alternative that is not a flag would let a plain word stand the
		// entry down, the silent defang an empty flag group is.
		for _, alt := range strings.Split(group, "|") {
			if alt != "" && (!strings.HasPrefix(alt, "-") || alt == "-" || alt == "--") {
				return fmt.Errorf("%w: entry %s absent_flags group %d holds %q, which is not a flag, so a plain word would stand the entry down", ErrInvalidEntry, id, i, alt)
			}
		}
	}
	for i, group := range p.NotFlags {
		if !hasAlternative(group) {
			return fmt.Errorf("%w: entry %s not_flags group %d names no flag and could never stand the entry down", ErrInvalidEntry, id, i)
		}
	}
	// A negative operand count describes nothing a command line can hold.
	if p.MinOperands < 0 {
		return fmt.Errorf("%w: entry %s min_operands %d is negative", ErrInvalidEntry, id, p.MinOperands)
	}
	// A path constraint with no root would depth-limit every operand that
	// happened to look like a path, and one with no depth describes no path
	// at all.
	for i, pa := range p.ArgPaths {
		if strings.TrimSpace(pa.Root) == "" {
			return fmt.Errorf("%w: entry %s path constraint %d names no root segment", ErrInvalidEntry, id, i)
		}
		if pa.Segments < 1 {
			return fmt.Errorf("%w: entry %s path constraint %d wants %d segments; a path has at least one", ErrInvalidEntry, id, i, pa.Segments)
		}
		// The root is compared against the FIRST segment of an operand split
		// on "/", so a root that carries a slash is not a segment and could
		// never be one. Depth is what the Segments field is for.
		if strings.Contains(pa.Root, "/") {
			return fmt.Errorf("%w: entry %s path root %q holds a slash and could never match a single path segment; use segments for depth", ErrInvalidEntry, id, pa.Root)
		}
	}
	return nil
}

// hasAlternative reports whether a flag group holds at least one usable
// alternative, so neither "" nor "|" can pass as a constraint.
func hasAlternative(group string) bool {
	for _, alt := range strings.Split(group, "|") {
		if strings.TrimSpace(alt) != "" {
			return true
		}
	}
	return false
}

// hasAnyValue reports whether a flag-value constraint accepts at least one
// usable setting, so neither an empty list nor a list of blanks can pass.
func hasAnyValue(values []string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

func validEntryID(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' && i > 0:
		default:
			return false
		}
	}
	return true
}

// Check evaluates one candidate command line against the registry. A disabled
// registry allows everything (the escape is committed and reviewable, never an
// in-session override). A command line the tokenizer cannot split is an error,
// not an allow — core names the failure and the caller decides what it means.
func (r Registry) Check(command string) (Decision, error) {
	if r.Disabled {
		return Decision{Verdict: VerdictAllow}, nil
	}
	// A line past the cap is refused before it is read (review2-guard finding
	// 6): no everyday command comes near it, and the guard runs on the
	// PreToolUse path, where every byte it is handed is paid for in time.
	if len(command) > maxCommandBytes {
		return syntheticDecision(VerdictBlock, commandTooLongSignal(), []string{commandTooLongEntryID}), nil
	}
	return r.checkBoth(command)
}

// check is Check past the disabled switch and the length cap. The cost guards
// measure it directly (work_test.go), because the class of the work is a
// property of the reading, whatever the cap in front of it.
func (r Registry) check(command string) (Decision, error) {
	var rc *readCtx
	allowNamed, recorded := false, false
	if r.files != nil {
		rc = newReadCtx(r.files)
		// A line that names the allow store, abcd's lab store or a lab's
		// matrix records has its writes read, as the approver reads every
		// line's (allowonce.go, labmatrixstore.go).
		folded := fsutil.FoldPath(command, true)
		allowNamed = strings.Contains(folded, allowStoreLeaf)
		recorded = allowNamed || labMatrixRecorded(folded, rc)
		// A protected checkout is judged on every line's commands where they
		// run; the rules below still read the line only where they asked.
		rc.record = recorded || r.mains != nil
	}
	v, err := r.judge(command, rc, nil)
	if err != nil {
		return Decision{}, err
	}
	if rc != nil {
		rc.oneCommand = len(v.segs) == 1
	}
	if sig, ok := r.deleteSignal(v); ok {
		v.signals = append(v.signals, sig)
	}
	if sig, ok := r.treeDeleteSignal(v); ok {
		v.signals = append(v.signals, sig)
	}
	// The allow store, the stop and the settings file read the line as they
	// read it before the lab store's rule asked for it to be recorded: placed
	// only where the line names the allow store.
	var line, placed []placedSeg
	if rc != nil {
		placed = rc.line
		if !recorded {
			rc.line = nil
		}
		if !allowNamed {
			line, rc.line = rc.line, nil
		}
	}
	if sig, ok := r.allowStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	if sig, ok := r.stopStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	if sig, ok := r.facilitatorStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	if sig, ok := r.needsStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	if sig, ok := r.spendStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	if rc != nil && !allowNamed {
		rc.line = line
	}
	if sig, ok := r.labMatrixStoreSignal(command, rc, v); ok {
		v.signals = append(v.signals, sig)
	}
	// Read on the line's words alone, so it holds with no files to read. Ahead
	// of the main-checkout reading, so a line both refuse gives this reason.
	if sig, ok := r.codexProfileSignal(command, v); ok {
		v.signals = append(v.signals, sig)
	}
	unjudged := false
	if rc != nil && r.mains != nil {
		sig, refused, silent := r.mainCheckoutSignal(rc, placed, v)
		if refused {
			v.signals = append(v.signals, sig)
		}
		unjudged = silent
	}
	d := r.decide(v)
	d.Unjudged = unjudged
	d.AllowableOnce = d.Verdict == VerdictBlock && onlyDeleteBlocks(v)
	if rc != nil {
		d.Diagnostics = rc.notes
	}
	return d, nil
}

// verdicts is what one reading of a text found, before the merge into one
// decision: the entries matched at command position, split by tier and by
// whether the line names their program, the segment each entry first fired
// on, and the entry-less signals.
type verdicts struct {
	segs                                           []segment
	blockers, unnamedBlockers, warns, unnamedWarns []string
	hitSeg                                         map[string]int
	signals                                        []payloadSignal
	// reached is the blockers a script's reading holds only because a
	// download reaches the command.
	reached map[string]bool
}

// judge reads one text: the command line itself (run nil), or a script the
// line runs (script.go), which starts at run's depth and shell state and is
// judged without Tier 2. rc is the check's file reading, nil when the
// registry reads no file.
func (r Registry) judge(command string, rc *readCtx, run *scriptRun) (verdicts, error) {
	return r.judgeCalls(command, rc, run, true)
}

// judgeCalls is judge; readCalls false judges a reading of a call
// (functionCallReadings) without reading its line's calls again.
func (r Registry) judgeCalls(command string, rc *readCtx, run *scriptRun, readCalls bool) (verdicts, error) {
	// No argv word can hold a NUL, and bash drops one from its input; the byte
	// is the tokenizer's mark for a substitution's output (unknown.go), so the
	// line's own are removed before a word is read.
	command = strings.ReplaceAll(command, unknownText, "")
	segs, err := tokenize(command)
	if err != nil {
		return verdicts{}, err
	}
	r.marks.read(command, segs)
	depth := 0
	if run != nil {
		depth = run.depth
	}
	// Each segment's walk to command position is read by every pass below;
	// it is taken once per segment (walkSegments), here and again after each
	// pass that adds segments.
	walkSegments(segs)
	// A script's commands ask its own table which program a word can name.
	if run != nil {
		names := &nameTable{}
		names.collect(segs)
		bindNames(segs, names)
	}
	// Expand every execute-a-string payload ONCE, here, before the entry loop —
	// never inside a per-entry callee (that path went quadratic). Every entry then
	// sees the payload segments for free, and any payload the guard cannot read
	// raises a synthetic (entry-less) signal folded in by severity below.
	// The line's own commands, before the payloads are read, are what a
	// call of a function it defines is read from (functionCallReadings).
	own := append([]segment(nil), segs...)
	segs, signals := expandPayloads(segs, depth)
	walkSegments(segs)
	// A string a guessed reading did not follow is asked once what it spells.
	if run != nil {
		asked := map[string]bool{}
		for i := range signals {
			text := signals[i].deeper
			if !signals[i].guessed || text == "" {
				continue
			}
			hazard, ok := asked[text]
			if !ok {
				hazard = r.spellsHazard(text, rc, run)
				asked[text] = hazard
			}
			if hazard {
				signals[i].guessed = false
			}
		}
	}
	// A shape the host's own command checker cannot read is looked for in the
	// line, its substitutions and its payloads, before any script file the
	// line runs is read in: the host never reads that file, and writing the
	// logic to one is the way past the refusal (hostunreadable.go). A shape
	// refused on grounds of its own is looked for in the script as well.
	var hostUnreadable []payloadSignal
	if run == nil {
		hostUnreadable = hostUnreadableSignals(segs)
	} else {
		hostUnreadable = ownGroundsShapeSignals(segs)
	}
	// A locale whose character set is not UTF-8, set on the line or in a
	// script it runs, changes how a shell reads the bytes the guard read
	// (locale.go).
	hostUnreadable = append(hostUnreadable, localeSignals(segs)...)
	// A call of a function the line defines is read with the call's words
	// in its arguments' place where the function is of the one shape read
	// (functionCallReadings): the line, the call replaced by the command it
	// makes, is judged as a line of its own, and what it finds is the line's.
	// A script the line runs is read as it stands, and a payload's own
	// functions are held where their calls read their arguments: none is
	// called at a command position of the line's text.
	var calls []verdicts
	callsHeld := false
	if run == nil && readCalls {
		lines, hold := functionCallReadings(command, own)
		_, inPayload := functionCallReadings(command, segs)
		callsHeld = hold || inPayload
		for _, l := range lines {
			v, err := r.judgeCalls(l, rc, nil, false)
			if err != nil {
				callsHeld = true
				break
			}
			calls = append(calls, v)
		}
	}

	// A script the line points a shell at is read and judged now, while each
	// segment still stands where the payload expansion put it: the reading
	// follows each command to the one that carried it (adr-2610091150447054).
	if rc != nil {
		sigs, readings := r.readScripts(segs, rc, run)
		signals = append(signals, sigs...)
		// A command that takes a settings file is read once more with the
		// file's text in its place, where the command stands.
		if len(readings) > 0 {
			segs = append(segs, readings...)
			walkSegments(segs)
		}
	}

	// A script's command named through a variable is judged as each program the
	// script's table gives it.
	if run != nil {
		var named []segment
		for i := range segs {
			if v := segs[i].readings(); len(v) > 1 {
				segs[i].readOf = i + 1
				for _, r := range v[1:] {
					r.readOf = i + 1
					named = append(named, r)
				}
			}
		}
		if len(named) > 0 {
			segs = append(segs, named...)
			walkSegments(segs)
		}
	}

	// git rewrites its own subcommand from configuration carried IN the command
	// line, and the operand walk was built to step exactly those values over
	// (gh-299). The pre-pass reads them and appends the command git would
	// actually run, so the entries that already exist match it. It runs after the
	// payload expansion so a git command inside an `sh -c` payload is reached too
	// (GHSA-m2r8-fx7r-rq34).
	aliasSegs, aliasSignals := r.expandGitAliases(segs)
	segs = aliasSegs
	signals = append(signals, aliasSignals...)

	// A git command that moves core.hooksPath for itself skips the hooks as
	// --no-verify does, and is read as carrying the flag (iss-2609251640464212).
	// After the alias pre-pass, so an alias's expansion is read too.
	segs = expandHooksPathOverrides(segs, r.gitValueFlags())

	// The person's own acts under any program name (personacts.go), and the
	// merge rule (merge.go): the merge commands while facilitator.mode is
	// human, and an approving review on the forge in any mode. The acts come
	// first, so a line holding both names the act.
	fixed := newFixedReader(command, segs)
	signals = append(signals, personActSignals(fixed, segs)...)
	signals = append(signals, r.mergeSignals(segs)...)
	// The GitHub settings rule (ghsettings.go): what can loosen a setting,
	// while facilitator.mode is auto.
	signals = append(signals, r.githubSettingsSignals(segs)...)
	// A flag before a gh verb (ghorder.go), where the rules above do not
	// read it.
	signals = append(signals, ghFlagOrderSignals(segs)...)

	// A brace group the tokenizer did not expand (past the cap) is folded in the same way,
	// and AFTER the payload expansion so a group hidden inside an inspectable
	// payload counts too. One signal is enough however many segments carry a
	// group: the verdict is the whole command's, and repeating the same lesson
	// per segment would only pad Matches.
	for _, s := range segs {
		if s.braceGroup {
			signals = append(signals, braceExpansionBlockSignal())
			break
		}
	}
	// An unterminated here-document is the same shape: a tokenizer state that
	// is bash grammar, not a fault, which the hook would otherwise fail open on.
	for _, s := range segs {
		if s.heredocUnterminated {
			signals = append(signals, heredocBlockSignal())
			break
		}
	}
	// And a command substitution the tokenizer stopped reading: past the
	// double-quote depth, or one whose text did not split (iss-2609251640353405).
	for _, s := range segs {
		if s.substitutionUnread {
			signals = append(signals, substitutionBlockSignal())
			break
		}
	}
	// And a glob qualifier list that holds an expansion, whose code is the
	// expansion's text rather than the line's (segment.qualifierUnfixed); a
	// positional parameter's only where the text can set it.
	for _, s := range segs {
		if s.qualifierUnfixed || s.qualifierPositional && (s.carrier > 0 || positionalsSet(command, segs)) {
			signals = append(signals, qualifierUnfixedSignal())
			break
		}
	}
	// A shell reading its script from a pipe, a here-document or a here-string
	// runs text the guard read as data (iss-2609251640462464), and so does one
	// handed a process substitution or the stdin device as its script. After the
	// payload expansion, so a payload's own pipe into a shell is read too.
	// Every segment is asked: one that names its shell speaks over one that
	// only guesses it.
	streams, streamNamed, streamPassed := false, false, false
	for _, s := range segs {
		reads, guessed := readsScriptStream(s)
		streams = streams || reads
		streamNamed = streamNamed || reads && !guessed
		streamPassed = streamPassed || reads && passedIn(s)
	}
	if streams {
		sig := interpreterStreamSignal()
		// A download anywhere in a script can reach what one of its commands
		// passes into a stream, through a file or a function.
		sig.guessed = !streamNamed && !(run != nil && streamPassed && holdsDownload(segs))
		if sig.guessed && run != nil {
			sig.guessed = !r.streamSpellsHazard(segs, run.asked)
		}
		signals = append(signals, sig)
	}
	if run != nil {
		if name, ok, over := r.writtenSpellsHazard(segs, run.asked); ok {
			signals = append(signals, scriptWrittenSignal(name))
		} else if over {
			signals = append(signals, scriptBudgetSignal())
		}
	}
	// So does one that runs a script the same text downloaded to a file
	// (fileCarries).
	fetchedRun, fetchedNamed := false, false
	for _, s := range segs {
		if s.runsFetched {
			fetchedRun = true
			fetchedNamed = fetchedNamed || !s.fetchedByGuess || namesReader(s)
		}
	}
	if fetchedRun {
		sig := fetchedScriptSignal()
		sig.guessed = !fetchedNamed
		signals = append(signals, sig)
	}

	ids := make([]string, 0, len(r.Entries))
	for id := range r.Entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	// Every segment is final here, and the ones the alias and hooks-path
	// passes added are walked now. A walk that met more words of unknown name
	// than it follows is refused, like a substitution the tokenizer stopped
	// reading.
	walkSegments(segs)
	if namesTableText(command) {
		signals = append(signals, functionFormSignal())
	} else {
		unread, written := false, false
		for _, s := range segs {
			switch {
			case s.functionUnread || s.functionQuoted || s.namesUnread:
				unread, written = true, true
			case namesRedefined(s):
				unread = true
				written = written || !redefinesByGuess(s)
			}
		}
		if unread {
			sig := functionFormSignal()
			sig.guessed = !written
			signals = append(signals, sig)
		}
	}
	capped, cappedSpelled := false, false
	for _, s := range segs {
		if s.walkCapped {
			capped = true
			cappedSpelled = cappedSpelled || run != nil && r.cappedSpellsHazard(s)
		}
	}
	if capped {
		sig := unknownSitesBlockSignal()
		sig.guessed = !cappedSpelled
		signals = append(signals, sig)
	}
	// A call held unread comes after the line's other signals, so a refusal
	// that names what it found speaks for the line first.
	if callsHeld {
		signals = append(signals, functionArgumentsSignal())
	}
	// A shape the host cannot read is refused last of all, so every other
	// refusal of the line keeps its own words; it is in Matches all the same.
	signals = append(signals, hostUnreadable...)

	// Tier 1: the registry match at command position. matchedSeg records WHICH
	// segments fired, because Tier 2's gate is per segment — a line-wide gate would
	// let one warn-tier command disarm the fail-safe for everything after it
	// (adr-42 decision 4).
	//
	// An entry that fired only where the program name is wholly unknown
	// (matchSegmentNamed) is kept apart: it is in Matches, but the verdict
	// speaks for the substitution unless an entry fired on a name the line
	// spells.
	//
	// An act only the person takes is read once more with the words an xargs or
	// a find supplies (supplied.go).
	var blockers, warns, unnamedBlockers, unnamedWarns []string
	supplied := make([][]segment, len(segs))
	for i, s := range segs {
		supplied[i] = suppliedReadings(s)
	}
	// Whether a download reaches a command is asked once per command, not
	// once per entry.
	fed := map[int]bool{}
	downloadReaches := func(i int) bool {
		v, ok := fed[i]
		if !ok {
			v = fetchFed(segs[i])
			fed[i] = v
		}
		return v
	}
	hitSeg := map[string]int{}
	matchedSeg := make([]bool, len(segs))
	// The blockers a script itself spells, and those a download holds.
	spelledIDs, reached := map[string]bool{}, map[string]bool{}
	at := places(segs)
	for _, id := range ids {
		p := r.Entries[id].Pattern
		hit, named := false, false
		// exported records, per command, whether a command that runs before
		// it exports a variable the entry names (Pattern.Env): an export
		// holds for the rest of the shell, so it is carried along the line in
		// the order the commands run (exportsBefore). A script the line runs
		// starts with what the walk carried into it (scriptStart): a variable
		// its environment already holds is in every command's.
		var exported []bool
		// spelledExport records that a script spells the variable it
		// exports, or starts with it in its environment.
		spelledExport := false
		if len(p.Env) > 0 {
			st := exportState{names: p.Env}
			inherited := false
			if run != nil {
				st.allexport, st.keyword, st.shellopts = run.start.allexport, run.start.keyword, run.start.shellopts
				for _, n := range p.Env {
					inherited = inherited || containsString(run.start.env, n)
				}
			}
			exported, _, _ = exportsBefore(segs, st)
			spelledExport = inherited || run != nil && spellsNameAnywhere(segs, p.Env)
			for i := range exported {
				exported[i] = exported[i] || inherited
			}
		}
		for i, s := range segs {
			segHit, segNamed := matchSegmentEnv(p, s, exported != nil && exported[at[i]])
			if !segNamed && len(supplied[i]) > 0 && readsSupplied(id) {
				if h, n := suppliedMatch(p, supplied[i]); h {
					segHit, segNamed = true, n
				}
			}
			if !segHit || !segNamed && readsFixedProgram(id) && fixed.program(i) {
				continue
			}
			if p.AfterCD != nil && *p.AfterCD && !precededByCD(segs[:at[i]], s.chain) {
				continue
			}
			// The shared stash list's conditions the Pattern language
			// cannot say (stash.go).
			if !r.stashEntryStands(id, s) {
				continue
			}
			// In a script, a hit on a program nothing fixes is asked what
			// the script spells (scriptguess.go).
			if run != nil && !segNamed && r.Entries[id].Tier == TierBlocker {
				has := exported != nil && exported[at[i]]
				switch {
				case segNamed || runsUnreadArgs(s) || heldByScript(p, s, has && spelledExport):
					spelledIDs[id] = true
				case !downloadReaches(i):
					continue
				default:
					reached[id] = true
				}
			}
			if segNamed {
				spelledIDs[id] = true
			}
			matchedSeg[i] = true
			if !hit {
				hitSeg[id] = i
			}
			hit = true
			named = named || segNamed
		}
		if !hit {
			continue
		}
		switch {
		case r.Entries[id].Tier == TierBlocker && named:
			blockers = append(blockers, id)
		case r.Entries[id].Tier == TierBlocker:
			unnamedBlockers = append(unnamedBlockers, id)
		case named:
			warns = append(warns, id)
		default:
			unnamedWarns = append(unnamedWarns, id)
		}
	}

	// Tier 2: the position-agnostic fail-safe over the segments Tier 1 left
	// unmatched. Warns only, and folded into the same severity pools below. A
	// script is a reviewed artefact rather than a line being typed, and no
	// speculative hit propagates out of one (adr-2610091150447054 decision 5),
	// so a script's reading does not speculate.
	if run == nil {
		signals = append(signals, r.speculate(segs, matchedSeg, ids)...)
	}
	for id := range spelledIDs {
		delete(reached, id)
	}
	v := verdicts{segs: segs, blockers: blockers, unnamedBlockers: unnamedBlockers,
		warns: warns, unnamedWarns: unnamedWarns, hitSeg: hitSeg, signals: signals, reached: reached}
	for _, c := range calls {
		v.merge(c)
	}
	return v, nil
}

// merge folds what a reading of one of the line's calls found into v: its
// entries, each first hit at the reading's own segment, and its signals, each
// once.
func (v *verdicts) merge(c verdicts) {
	add := func(to *[]string, ids []string) {
		for _, id := range ids {
			if !containsString(*to, id) {
				*to = append(*to, id)
			}
		}
	}
	for id, i := range c.hitSeg {
		if _, ok := v.hitSeg[id]; !ok {
			v.hitSeg[id] = len(v.segs) + i
		}
	}
	v.segs = append(v.segs, c.segs...)
	add(&v.blockers, c.blockers)
	add(&v.unnamedBlockers, c.unnamedBlockers)
	add(&v.warns, c.warns)
	add(&v.unnamedWarns, c.unnamedWarns)
	for _, sig := range c.signals {
		seen := false
		for _, have := range v.signals {
			seen = seen || have.entryID() == sig.entryID() && have.reason == sig.reason
		}
		if !seen {
			v.signals = append(v.signals, sig)
		}
	}
}

// decide merges what a reading found into the one decision a front door
// renders.
func (r Registry) decide(v verdicts) Decision {
	blockers, unnamedBlockers, warns, unnamedWarns, signals := v.blockers, v.unnamedBlockers, v.warns, v.unnamedWarns, v.signals

	// The first synthetic block and warn (id order is not meaningful for the
	// entry-less verdicts, so the first encountered wins its pool).
	// A signal marked last wins only a pool no other signal reaches.
	var synBlock, synWarn *payloadSignal
	for _, last := range []bool{false, true} {
		for i := range signals {
			if signals[i].last != last {
				continue
			}
			switch {
			case signals[i].verdict == VerdictBlock && synBlock == nil:
				synBlock = &signals[i]
			case signals[i].verdict == VerdictWarn && synWarn == nil:
				synWarn = &signals[i]
			}
		}
	}

	// Merge by SEVERITY POOL, not a single "registry outranks synthetic" rule: a
	// synthetic block never hides behind a registry warn, and a registry blocker
	// still outranks a synthetic warn.
	blockPool := len(blockers) > 0 || len(unnamedBlockers) > 0 || synBlock != nil
	warnPool := len(warns) > 0 || len(unnamedWarns) > 0 || synWarn != nil
	if !blockPool && !warnPool {
		return Decision{Verdict: VerdictAllow}
	}
	// Every entry-less id that CONTRIBUTED is listed, not just the two that won
	// their pools. The merge keeps one signal per pool for the message, which is
	// right — the first is as good a lesson as the fifth — but Matches is the
	// record of what fired, and a Tier 2 hit that loses the slot to an unrelated
	// payload warn would vanish from it entirely. That is exactly what the warn
	// rate is measured from, so the blind spot would have hidden itself.
	matches := append(append([]string(nil), blockers...), unnamedBlockers...)
	matches = append(append(matches, warns...), unnamedWarns...)
	for i := range signals {
		if id := signals[i].entryID(); !containsString(matches, id) {
			matches = append(matches, id)
		}
		// A verdict carried out of a script names the entry it tripped there
		// as well as its own id.
		for _, id := range signals[i].also {
			if !containsString(matches, id) {
				matches = append(matches, id)
			}
		}
	}

	// Within the winning pool a concrete registry entry supplies the message and
	// successor (its lesson is more specific); a synthetic verdict supplies them
	// only when it is the sole member of the winning pool. A synthetic id must NOT
	// index r.Entries — that yields a zero Entry and a blank message — so the
	// winner construction branches on it.
	//
	// An entry that fired only on a program name nothing fixes supplies neither:
	// its lesson is about a program the line never named (killall's "stop it by
	// pid" for `$(which go) build`), so the verdict carries the substitution's
	// reason and the way past, spelling the program's name (review4-guard
	// finding 4). It ranks after an entry the line names and before the
	// entry-less signals, as the registry match it is.
	if blockPool {
		// A variable-built `-c` script that deletes speaks for an entry about
		// the variable path inside it: its rewrite includes that entry's, and
		// moving the script into a file is what lets each command be checked
		// (shellcdelete.go). Any other blocker keeps its own message.
		if len(unnamedBlockers) == 0 && r.leadsOver(blockers) {
			for i := range signals {
				if signals[i].id == shellCDeleteEntryID {
					return syntheticDecision(VerdictBlock, signals[i], matches)
				}
			}
		}
		// A GitHub settings change speaks for gh-api-repo-delete where it is the
		// one entry that fired: that entry reads a repository the line does not
		// fix as any path below it, and its lesson calls a deeper DELETE ordinary
		// work (ghsettings.go). It refuses what it refused, and stays in matches.
		if len(unnamedBlockers) == 0 && len(blockers) == 1 && blockers[0] == repoDeleteRouteEntryID {
			for i := range signals {
				if signals[i].id == githubSettingsEntryID && signals[i].verdict == VerdictBlock {
					return syntheticDecision(VerdictBlock, signals[i], matches)
				}
			}
		}
		switch {
		case len(blockers) > 0:
			return decisionFromEntry(VerdictBlock, r.Entries[blockers[0]], matches)
		case len(unnamedBlockers) > 0:
			return unknownProgramDecision(VerdictBlock, unnamedBlockers[0], matches)
		}
		return syntheticDecision(VerdictBlock, *synBlock, matches)
	}
	switch {
	case len(warns) > 0:
		return decisionFromEntry(VerdictWarn, r.Entries[warns[0]], matches)
	case len(unnamedWarns) > 0:
		return unknownProgramDecision(VerdictWarn, unnamedWarns[0], matches)
	}
	return syntheticDecision(VerdictWarn, *synWarn, matches)
}

// namesReader reports whether a command of s names a shell or `source`.
func namesReader(s segment) bool {
	for _, a := range commandSites(s) {
		if some, _ := s.namesOneOf(a.idx, readerNames); some {
			return true
		}
	}
	return false
}

// unknownProgramDecision is the verdict for a command whose program name a
// substitution prints, where the entry id fired only because that name can be
// any program. It speaks in the substitution family's voice under its own
// reserved id, names the entry the line can be, and lists that id beside the
// entries in matches.
func unknownProgramDecision(v Verdict, id string, matches []string) Decision {
	if !containsString(matches, unknownProgramEntryID) {
		matches = append(matches, unknownProgramEntryID)
	}
	return syntheticDecision(v, unknownProgramSignal(v, id), matches)
}

const (
	// maxCommandBytes is the longest command line Check reads. It is generous
	// next to any command an agent writes — a commit message or a pull-request
	// body passed through a here-document is a few kilobytes — and small next to
	// the front doors' 1 MiB stdin cap, which bounds what arrives, not what is
	// worth reading.
	maxCommandBytes = 64 << 10

	// commandTooLongEntryID is the reserved id a line past maxCommandBytes is
	// refused under. No registry entry may claim it.
	commandTooLongEntryID = "command-too-long"

	familyCommandLength = "command length"

	// unparsableEntryID is the reserved id a front door refuses a line under
	// when the tokenizer cannot split it (UnparsableDecision). No registry
	// entry may claim it.
	unparsableEntryID = "command-unparsable"

	familyUnparsable = "command line"
)

// UnparsableDecision is the verdict a front door that must answer — the
// pre-tool-use hook — gives a command line Check refused with
// ErrUnparsableCommand. It is a BLOCK, not a pass: where the tokenizer reads the
// line right, no shell runs it either (an unterminated quote in command text),
// so the block costs nothing; where it reads it wrong, bash runs a line the
// guard never read, and letting it through made every such misreading a bypass
// of every blocker (review4-guard finding 2: `$'\c'` read as swallowing its
// own closing quote). err is named in the reason, so the way past is plain.
func UnparsableDecision(err error) Decision {
	return syntheticDecision(VerdictBlock, unparsableSignal(err), []string{unparsableEntryID})
}

// unparsableSignal is the reason and remedy UnparsableDecision carries.
func unparsableSignal(err error) payloadSignal {
	what := "it"
	if err != nil {
		what = strings.TrimPrefix(err.Error(), ErrUnparsableCommand.Error()+": ")
	}
	return payloadSignal{
		id:      unparsableEntryID,
		verdict: VerdictBlock,
		family:  familyUnparsable,
		reason: "The guard cannot split this command line into words (" + what + "), so it has not checked what would run. " +
			"A shell refuses a line whose quote never closes, and one the guard misreads is one it cannot vouch for.",
		successor: "Close every quote the line opens, or put the text in a file and pass the file, " +
			"so the guard checks the command that actually runs.",
	}
}

// commandTooLongSignal is the fail-closed verdict for a line past
// maxCommandBytes. It is a BLOCK because the guard has not read the line.
func commandTooLongSignal() payloadSignal {
	return payloadSignal{
		id:      commandTooLongEntryID,
		verdict: VerdictBlock,
		family:  familyCommandLength,
		reason: fmt.Sprintf("This command line is longer than the %d bytes the guard reads, so it has not been checked.",
			maxCommandBytes),
		successor: "Split the command, or put the text in a script under 256 KiB and run it in a separate command, " +
			"so the guard checks the command that actually runs.",
	}
}

// decisionFromEntry builds the decision a concrete registry match produces.
func decisionFromEntry(v Verdict, e Entry, matches []string) Decision {
	return Decision{
		Verdict:   v,
		EntryID:   e.ID,
		Tier:      e.Tier,
		Successor: e.Successor,
		Why:       e.Why,
		Message:   message(v, e),
		Matches:   matches,
	}
}

// syntheticDecision builds the decision an entry-less execute-a-string verdict
// produces. It populates Why/Successor (the fields writeGuardDecision reads) as
// well as Family/Reason and the ready-to-surface Message, so the human report is
// never blank.
func syntheticDecision(v Verdict, sig payloadSignal, matches []string) Decision {
	tier := TierBlocker
	if v == VerdictWarn {
		tier = TierWarn
	}
	return Decision{
		Verdict:   v,
		EntryID:   sig.entryID(),
		Tier:      tier,
		Successor: sig.successor,
		Why:       sig.reason,
		Message:   syntheticMessage(v, sig),
		Matches:   matches,
		Family:    sig.family,
		Reason:    sig.reason,
	}
}

// syntheticMessage renders the sentence for an entry-less verdict, in the same
// shape as message() so a front door treats the two uniformly.
func syntheticMessage(v Verdict, sig payloadSignal) string {
	lead := "Blocked"
	if v == VerdictWarn {
		lead = "Warning"
	}
	return fmt.Sprintf("%s by the abcd guard (%s): %s Run instead: %s", lead, sig.entryID(), sig.reason, sig.successor)
}

// message renders the sentence a front door surfaces: what happened, why in
// plain language, and what to run instead. The refusal is the lesson, so the
// successor is always part of it.
func message(v Verdict, e Entry) string {
	lead := "Blocked"
	if v == VerdictWarn {
		lead = "Warning"
	}
	return fmt.Sprintf("%s by the abcd guard (%s): %s Run instead: %s", lead, e.ID, e.Why, e.Successor)
}

func cloneRegistry(r Registry) Registry {
	out := Registry{SchemaVersion: r.SchemaVersion, Disabled: r.Disabled, worktrees: r.worktrees, files: r.files, forge: r.forge, merge: r.merge, deletes: r.deletes, mains: r.mains}
	if r.Entries != nil {
		out.Entries = make(map[string]Entry, len(r.Entries))
		for id, e := range r.Entries {
			out.Entries[id] = cloneEntry(e)
		}
	}
	return out
}

func cloneEntry(e Entry) Entry {
	out := e
	out.Pattern = clonePattern(e.Pattern)
	out.Fixtures.KnownBad = append([]string(nil), e.Fixtures.KnownBad...)
	out.Fixtures.KnownGood = append([]string(nil), e.Fixtures.KnownGood...)
	if e.EverydayVerb != nil {
		v := *e.EverydayVerb
		out.EverydayVerb = &v
	}
	return out
}

// clonePattern deep-copies a pattern, its sources included, so a registry a
// caller mutates shares no slice with the one it was cloned from.
func clonePattern(p Pattern) Pattern {
	out := p
	out.ValueFlags = append([]string(nil), p.ValueFlags...)
	out.Flags = append([]string(nil), p.Flags...)
	out.NotFlags = append([]string(nil), p.NotFlags...)
	out.NotSubcommand2 = append([]string(nil), p.NotSubcommand2...)
	out.ArgPrefixes = append([]string(nil), p.ArgPrefixes...)
	out.ArgValues = append([]string(nil), p.ArgValues...)
	out.ArgShapes = append([]string(nil), p.ArgShapes...)
	out.ArgPaths = append([]PathArg(nil), p.ArgPaths...)
	out.FlagValues = cloneFlagValues(p.FlagValues)
	out.AbsentFlags = append([]string(nil), p.AbsentFlags...)
	out.ArgsFrom = clonePatterns(p.ArgsFrom)
	out.Env = append([]string(nil), p.Env...)
	if p.ArgPrefixesLiteral != nil {
		v := *p.ArgPrefixesLiteral
		out.ArgPrefixesLiteral = &v
	}
	if p.SubcommandNamed != nil {
		v := *p.SubcommandNamed
		out.SubcommandNamed = &v
	}
	if p.AfterCD != nil {
		v := *p.AfterCD
		out.AfterCD = &v
	}
	return out
}

// clonePatterns deep-copies a list of patterns, keeping nil as nil.
func clonePatterns(in []Pattern) []Pattern {
	if in == nil {
		return nil
	}
	out := make([]Pattern, len(in))
	for i, p := range in {
		out[i] = clonePattern(p)
	}
	return out
}

// cloneFlagValues deep-copies flag-value constraints: each one holds its own
// Values slice, so the copy goes a level further than the other pattern fields.
func cloneFlagValues(in []FlagValue) []FlagValue {
	if in == nil {
		return nil
	}
	out := make([]FlagValue, len(in))
	for i, fv := range in {
		out[i] = FlagValue{Flag: fv.Flag, Values: append([]string(nil), fv.Values...), Shape: fv.Shape}
	}
	return out
}
