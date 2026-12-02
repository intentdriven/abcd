package gitutil

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// ExecPins is the one list of `git -c` overrides that keep a repository's own
// config from making a git command abcd composes start a program the command
// would not otherwise run. A repository's .git/config is fully trusted by git
// and no environment variable switches it off, so each knob is forced on the
// command line, where it outranks every config file:
//
//   - core.hooksPath=/dev/null: no hook fires.
//   - core.fsmonitor=false: no fsmonitor daemon is spawned to refresh the index.
//   - log.showSignature=false: `log` and `show` do not verify a signed commit's
//     signature, which starts gpg.program (iss-2610090821531394).
//   - commit.gpgsign=false: a commit or merge commit abcd composes is not
//     signed, which would start gpg.program, gpg.ssh.program or
//     gpg.ssh.defaultKeyCommand (iss-2610090821520843).
//   - merge.verifySignatures=false: a merge does not verify the merged tip's
//     signature, which starts gpg.program or gpg.ssh.program
//     (iss-2610090821520843).
//   - diff.submodule=short: a patch diff shows a moved submodule as its
//     pointer change alone, never by starting a second git diff inside the
//     submodule, which reads the submodule's own config and is passed none of
//     the parent's --no-ext-diff/--no-textconv, so its diff.external or
//     textconv would run and write into the text a check parses
//     (iss-2610091935325886).
//
// Every isolated command (Run and its siblings) carries them, and a caller that
// must build its own git command (one that keeps global config, say) prepends
// them rather than copying the list. The pins come before -C and the
// subcommand: after the subcommand, `-c` is that subcommand's option. A commit
// abcd makes in a working tree it made for the work leaves core.hooksPath,
// commit.gpgsign and merge.verifySignatures to the repository
// (WorkingTreeCommitCommand): those are how the repository commits and merges.
//
// They do not blank content filters or diff and merge drivers, because those
// are keyed on a name the repository chooses; FilterOverrides covers filters
// for a read that must not run one, MergeDriverOverrides makes every merge
// driver git's built-in merge for a read-only merge (the conflict probe's
// merge-tree), and a diff passes --no-ext-diff and --no-textconv. A merge abcd
// makes in a lane runs the repository's merge drivers, as the person's own
// merge does.
func ExecPins() []string {
	return []string{
		"-c", "core.hooksPath=/dev/null",
		"-c", "core.fsmonitor=false",
		"-c", "log.showSignature=false",
		"-c", "commit.gpgsign=false",
		"-c", "merge.verifySignatures=false",
		"-c", "diff.submodule=short",
	}
}

// FilterOverrides returns the `git -c` overrides that blank every content
// filter the repository at root configures — `filter.<name>.clean`, `.smudge`
// and `.process` for each name — so a command that re-hashes the working tree
// (a `diff` against HEAD over a copied checkout whose index stat no longer
// matches) compares bytes instead of running the repository's program
// (iss-2610090821548169). The overrides go before the subcommand.
//
// Config is read the way the isolated command reads it (repository config and
// its includes; global and system neutralised). No filter configured is an
// empty list, not an error. A filter git still insists on (`required = true`)
// with its commands blanked makes the command fail, which a caller reports as
// unreadable rather than clean. A name `-c` cannot carry intact (one holding
// `=` or a line break) is refused: blanking a different key would leave the
// filter live.
func FilterOverrides(root string) ([]string, error) {
	names, err := configNames(root, "filter")
	if err != nil {
		return nil, err
	}
	return filterOverrides(names), nil
}

// filterOverrides blanks the clean, smudge and process commands of each
// filter names lists.
func filterOverrides(names []string) []string {
	var out []string
	for _, name := range names {
		for _, v := range []string{"clean", "smudge", "process"} {
			out = append(out, "-c", "filter."+name+"."+v+"=")
		}
	}
	return out
}

// git 2.44 taught merge-file --diff-algorithm and gave a merge driver its
// conflict labels as %S, %X and %Y (RelNotes 2.44.0). An older git rejects the
// option, so a driver passing it fails every merge it is asked for, and leaves
// the placeholders unexpanded (iss-2610111549593667).
const (
	mergeDriverFloorMajor = 2
	mergeDriverFloorMinor = 44
)

// BuiltinMergeDriver returns the merge.<name>.driver command line that makes
// a driver git's built-in text merge: `git merge-file` over the three
// versions, with the conflict-marker size git passes a driver, exiting
// non-zero on a conflict, as a driver must.
//
// From git 2.44 it also passes the conflict labels and the histogram diff
// git's merge itself uses, so the result, clean or conflicted, is byte for
// byte the built-in driver's. Below 2.44 merge-file can take neither (it reads
// no diff algorithm from config, and a driver is not given the labels), so the
// driver runs merge-file's default diff with fixed labels: the repository's
// driver still never starts, but a conflict's markers read ours, base and
// theirs, and where the two diffs align a changed region differently the
// result can differ from git's own merge of the same commits, in where a
// conflict's hunks fall or in whether a region conflicts at all. A version the
// probe cannot read gets that form, which every git accepts.
func BuiltinMergeDriver() string {
	if ok, _ := gitVersion.atLeast(mergeDriverFloorMajor, mergeDriverFloorMinor); ok {
		return "git merge-file --marker-size=%L --diff-algorithm=histogram -L %X -L %S -L %Y %A %O %B"
	}
	return "git merge-file --marker-size=%L -L ours -L base -L theirs %A %O %B"
}

// BuiltinMergeDriverContext is BuiltinMergeDriver with git's version read
// bound to ctx, for a hook on a deadline: a version not read before ctx ends
// gets the form every git accepts, as one the probe cannot read does.
func BuiltinMergeDriverContext(ctx context.Context) string {
	if ok, _, _ := gitVersion.atLeastContext(ctx, mergeDriverFloorMajor, mergeDriverFloorMinor); ok {
		return "git merge-file --marker-size=%L --diff-algorithm=histogram -L %X -L %S -L %Y %A %O %B"
	}
	return "git merge-file --marker-size=%L -L ours -L base -L theirs %A %O %B"
}

// MergeDriverOverrides returns the `git -c` overrides that make every merge
// driver the repository at root configures git's built-in text merge —
// `merge.<name>.driver` set to BuiltinMergeDriver for each name — and pin
// merge.default to the built-in text driver, so a read-only merge abcd
// computes (the conflict probe's merge-tree, a prediction of the forge's
// merge) never starts a program the repository names, whichever driver an
// attribute or merge.default selects (iss-2610090821510097). They also pin
// merge.renormalize off: with it on, a three-way content merge runs each side
// through the content filters the attributes select (git-config(1),
// merge.renormalize), and merge-tree reads it. The forge's own merge reads no
// setting of a person's checkout, so the prediction is the forge's either
// way, and no merge a person makes takes the pin. A merge made in a
// lane's worktree does not take them: it runs the repository's own drivers
// (WorkingTreeCommitCommand, iss-2610111729399920). A driver cannot be blanked as
// a filter is: git fails to start an empty driver command and reports every
// path both sides changed as a conflict. The overrides go before the
// subcommand.
//
// Config is read as FilterOverrides reads it, and a name `-c` cannot carry
// intact is refused the same way.
func MergeDriverOverrides(root string) ([]string, error) {
	return MergeDriverOverridesContext(context.Background(), root)
}

// MergeDriverOverridesContext is MergeDriverOverrides with its config read
// bound to ctx, for a hook on a deadline: git is killed when ctx ends, and the
// read answers ctx's own error.
func MergeDriverOverridesContext(ctx context.Context, root string) ([]string, error) {
	names, err := configNamesContext(ctx, root, "merge")
	if err != nil {
		return nil, err
	}
	out := []string{"-c", "merge.default=text", "-c", "merge.renormalize=false"}
	driver := BuiltinMergeDriverContext(ctx)
	for _, name := range names {
		out = append(out, "-c", "merge."+name+".driver="+driver)
	}
	return out, nil
}

// configNames lists, once each and in config order, the subsection names of
// section that the repository at root configures (`<section>.<name>.<var>`),
// reading config the way the isolated command reads it: repository config and
// its includes, global and system neutralised. A key with no subsection
// (`merge.ff`) names nothing. A name `-c` cannot carry intact (one holding `=`
// or a line break) is refused: overriding a different key would leave the
// configured program live.
func configNames(root, section string) ([]string, error) {
	return configNamesContext(context.Background(), root, section)
}

// configNamesContext is configNames with its read bound to ctx.
func configNamesContext(ctx context.Context, root, section string) ([]string, error) {
	buf, err := getRegexpContext(ctx, root, section, `^`+section+`\.`, "--name-only")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, key := range strings.Split(string(buf), "\x00") {
		if key == "" {
			continue
		}
		// <section>.<name>.<variable>: the name is everything between the
		// first and the last dot, and may itself hold dots.
		first, last := strings.IndexByte(key, '.'), strings.LastIndexByte(key, '.')
		if last <= first {
			continue // <section>.<variable>: no name
		}
		name := key[first+1 : last]
		if seen[name] {
			continue
		}
		if strings.ContainsAny(name, "=\n\r") {
			return nil, fmt.Errorf("the repository configures a %s whose name %q cannot be passed to git -c, so it cannot be switched off", section, name)
		}
		seen[name] = true
		out = append(out, name)
	}
	return out, nil
}

// ErrConfigCap is a config read whose key list exceeded its cap: git read the
// configuration, but not all of it reached abcd.
var ErrConfigCap = errors.New("the key list exceeded its cap")

// getRegexp is the one reader behind configNames and RepoConfig: `git config
// --null --get-regexp pattern` through the isolated command, so the
// repository's config and its includes are read and global and system config
// are not, with any extra flags before --get-regexp. No key matching is an
// empty answer, not an error; what names the read in an error.
func getRegexp(root, what, pattern string, extra ...string) ([]byte, error) {
	return getRegexpContext(context.Background(), root, what, pattern, extra...)
}

// getRegexpContext is getRegexp bound to ctx: a ctx that can end kills git
// when it does (isolatedGitContext), reads git's output to EOF before Wait
// (procgroup.RunToEOF), and answers ctx's own error once it has ended. Under
// context.Background it runs exactly as getRegexp always has.
func getRegexpContext(ctx context.Context, root, what, pattern string, extra ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("reading the repository's %s config: %w", what, err)
	}
	args := append(append([]string{"config", "--null"}, extra...), "--get-regexp", pattern)
	cmd := isolatedGitContext(ctx, root, args...)
	e := &capWriter{remaining: 4096}
	w := &capWriter{remaining: 1 << 20}
	var err error
	if ctx.Done() == nil {
		cmd.Stdout, cmd.Stderr = w, e
		err = cmd.Run()
	} else {
		err = procgroup.RunToEOF(ctx, cmd, w, e)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("reading the repository's %s config: %w", what, ctxErr)
	}
	if err != nil {
		if ExitCode(err) == 1 && len(w.buf) == 0 {
			return nil, nil // no key matches at all
		}
		return nil, fmt.Errorf("reading the repository's %s config: %w (stderr: %q)", what, err, strings.TrimSpace(string(e.buf)))
	}
	if w.overflowed {
		return nil, fmt.Errorf("reading the repository's %s config: %w", what, ErrConfigCap)
	}
	return w.buf, nil
}

// ConfigEntry is one configuration entry a repository sets: the scope git
// read it from ("local" for the repository's config and the files it
// includes, "worktree" for the working tree's own), its canonical key (section
// and variable lower-cased, a subsection as written) and its value. A key
// written with no value (a bare boolean) has an empty value and NoValue set.
type ConfigEntry struct {
	Scope   string
	Key     string
	Value   string
	NoValue bool
}

// RepoConfig lists, in the order git reads them, the entries the repository at
// root sets whose canonical key matches pattern (an extended regular
// expression, as `git config --get-regexp` takes one). Config is read as
// configNames reads it: the repository's config and its includes, global and
// system neutralised. The `-c` pins every isolated command carries are abcd's
// own, not the repository's, and are left out, as is anything else git reads
// from outside the repository's own files. Nothing matching is an empty list.
//
// A value is the repository's to keep: a credential helper's may carry a
// secret, so a caller that stores or prints anything about an entry keeps to
// its key.
func RepoConfig(root, pattern string) ([]ConfigEntry, error) {
	buf, err := getRegexp(root, "watched", pattern, "--show-scope")
	if err != nil {
		return nil, err
	}
	// --show-scope with --null: "<scope>\0<key>[\n<value>]\0" per entry.
	fields := strings.Split(string(buf), "\x00")
	var out []ConfigEntry
	for i := 0; i+1 < len(fields); i += 2 {
		scope, kv := fields[i], fields[i+1]
		if scope != "local" && scope != "worktree" {
			continue
		}
		key, value, hasValue := strings.Cut(kv, "\n")
		out = append(out, ConfigEntry{Scope: scope, Key: key, Value: value, NoValue: !hasValue})
	}
	return out, nil
}
