package worktree

// unseen.go keeps a worktree that holds work no status lists, so that `git
// status` reads clean and the removal takes it. It checks for two kinds: a
// file git is told not to look at (skip-worktree or assume-unchanged,
// iss-2612230851448905), and a submodule, whose uncommitted files abcd's status
// does not read and whose repository, for a linked worktree, stands in that
// worktree's git directory.
// git refuses to remove a worktree with a submodule unless it is forced, and a
// forced removal deletes both. The store's prune, the sweep and the shell
// guard's delete proof ask this one check.

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// listIndex reads a worktree's index; a test stands in for a git that fails or
// is cut short.
var listIndex = gitutil.ListIndex

// UnseenHold is why a worktree is kept for work no status lists: the check it
// failed, what settles it, and the failed check in a few words, for a report
// that cuts its rows short.
type UnseenHold struct {
	Failed, Settle, Short string
	// Unread marks a hold made because the worktree could not be read, with
	// nothing found in it.
	Unread bool
	// Err is the read that failed, nil for a hold on something found. A
	// caller asks it whether a fenced launch stopped the read.
	Err error
}

// Reason is what a kept row says: the failed check, and what settles it where
// there is anything to say.
func (h UnseenHold) Reason() string {
	if h.Settle == "" {
		return h.Failed
	}
	return h.Failed + ". " + h.Settle
}

// HoldsUnseen judges the worktree at dir, immediately before it would go: held
// when a tracked file there is flagged, when a submodule's working tree stands
// there, when its git directory keeps a submodule's repository, or when any of
// these could not be read. It makes one git call, so it is asked about a
// worktree about to be removed and never about one merely listed.
//
// A launch can take the worktree while the reads run, and what they found is
// then of its git directory, or of files its agent is writing. So the lane is
// looked at again once they end, and a worktree a launch holds by then is held
// as fenced, whatever was read.
func HoldsUnseen(ctx context.Context, dir string) (UnseenHold, bool) {
	hold, held := readUnseen(ctx, dir)
	if _, err := gitutil.HeldLane(dir); err != nil {
		return unread(err), true
	}
	return hold, held
}

// readUnseen is the reads HoldsUnseen makes, and what they found.
func readUnseen(ctx context.Context, dir string) (UnseenHold, bool) {
	entries, err := listIndex(ctx, dir, gitutil.MaxIndexListing)
	if err != nil {
		return unread(err), true
	}
	// Flags first: the way past a submodule ends in a forced removal, which
	// would take a flagged edit nobody had named.
	if flagged := gitutil.Unlooked(dir, entries); len(flagged) > 0 {
		return flaggedHold(entries, flagged), true
	}
	// Both signs of a submodule go into one hold: its way past ends in a
	// forced removal, which takes every submodule at once, so a hold naming
	// only the first sign found would leave the others unsaid.
	subs := gitutil.Submodules(dir, entries)
	modules, err := gitutil.SubmoduleRepositories(dir)
	if err != nil {
		return unread(err), true
	}
	if len(subs) > 0 || modules != "" {
		return submoduleHold(subs, modules), true
	}
	return UnseenHold{}, false
}

// copyThenForce is the way past a submodule hold. It asks for copies of whole
// folders and gives no git command over a kept repository: a listing of its
// branches misses a commit that a reflog, an older stash entry or a nested
// submodule's repository holds, its config may name a working tree that is
// gone, and git there may run programs that config names.
const copyThenForce = "Copy the worktree's folder, and the `modules` folder where one is named here, whole, " +
	"to a place outside the worktree and its git directory. Copy rather than list branches: a commit can be held " +
	"by a reflog or an older stash entry alone, or in a nested submodule's repository. " +
	"abcd leaves such a worktree to a person: once those copies are made, they run `git worktree remove --force` " +
	"from their own terminal."

// submoduleHold is the hold of a worktree with the submodule working trees
// subs, and with the folder modules of submodule repositories in its git
// directory, "" for none. At least one of the two is there.
func submoduleHold(subs []string, modules string) UnseenHold {
	var found []string
	short := "a submodule's repository in its git directory"
	if len(subs) > 0 {
		found = append(found, fmt.Sprintf("it holds %d submodule working tree(s): %s", len(subs), quotedPaths(subs)))
		short = "a submodule's working tree at " + strconv.Quote(subs[0])
		if len(subs) > 1 {
			short = fmt.Sprintf("%d submodule working trees, first %s", len(subs), strconv.Quote(subs[0]))
		}
	}
	if modules != "" {
		found = append(found, "its git directory keeps the repository of a submodule once checked out in it, under "+
			strconv.Quote(fsutil.RedactHome(modules)))
	}
	return UnseenHold{
		Failed: strings.Join(found, ", and ") + "; no status here lists all that is there, and a forced removal deletes it",
		Settle: copyThenForce,
		Short:  short,
	}
}

// unread is the hold of a worktree that could not be read for unseen work.
// Where no git was started because a fenced launch holds the worktree, or may,
// it says what a listing says of one, and names no git to run there.
func unread(err error) UnseenHold {
	if why := notAsked(err, ""); why != "" {
		return UnseenHold{Failed: why, Short: why, Unread: true, Err: err}
	}
	return UnseenHold{
		Failed: "whether it holds work no status lists (a flagged file or a submodule) could not be checked (" +
			firstLine(fsutil.RedactHome(err.Error())) + ")",
		Settle: "It is kept until both can be read: `git ls-files --stage -v` in the worktree, and the git directory " +
			"its `.git` file names.",
		Short:  "its flagged files and submodules could not be checked",
		Unread: true,
		Err:    err,
	}
}

// flaggedHold is the hold of a worktree whose flagged files are flagged,
// among the entries listed there.
func flaggedHold(entries []gitutil.IndexEntry, flagged []string) UnseenHold {
	settle := "In that worktree, `git ls-files -v` marks each S (skip-worktree) or with a lower-case letter (assume-unchanged). " +
		ClearFlags + ". Then, from every file `git status` shows, copy what is worth keeping to a place outside " +
		"the worktree. Once all those copies are made, put each file back with " + RestoreFile + ": without that " +
		"option git reads a name such as `[a].ts` as a pattern and restores `a.ts` too. Do not commit one only to " +
		"get past this: it may be flagged so that it is never committed, and a new commit leaves the branch unmerged."
	named := map[string]bool{}
	for _, name := range flagged {
		named[name] = true
	}
	for _, e := range entries {
		if named[e.Name] && e.AssumedUnchanged() {
			settle += " Where `git config core.ignoreStat` answers true, git sets assume-unchanged on the files it " +
				"writes, so every new worktree is kept. Whether to turn it off is for the repository's owner to " +
				"decide, because one value in the repository's own config governs all its checkouts at once: an " +
				"agent puts the question to them and changes nothing. With it off, those flags clear together with " +
				"`git ls-files -z | git update-index -z --no-assume-unchanged --stdin`."
			break
		}
	}
	return UnseenHold{
		Failed: FlaggedFailed(flagged),
		Settle: settle,
		Short:  fmt.Sprintf("%d file(s) git is told not to look at, first %s", len(flagged), strconv.Quote(flagged[0])),
	}
}

// ClearFlags says how a flag is cleared. One `git update-index` call clears
// only one of the two on a file that carries both, so they are two commands.
const ClearFlags = "Clear each flag with its own command (`git update-index --no-skip-worktree -- '<file>'`, " +
	"`git update-index --no-assume-unchanged -- '<file>'`)"

// RestoreFile is the command that puts one file back. git reads what follows
// restore's -- as a pattern unless it is told otherwise, so a file's own name
// can match other files and restore them over an edit not yet copied.
const RestoreFile = "`git --literal-pathspecs restore -- '<file>'`"

// FlaggedFailed is the check a tree holding flagged files fails: how many, and
// the first of them.
func FlaggedFailed(flagged []string) string {
	return fmt.Sprintf("it holds %d tracked path(s) git is told not to look at (skip-worktree or assume-unchanged), "+
		"so no status lists an edit to them and a removal would lose it: %s", len(flagged), quotedPaths(flagged))
}

// quotedPaths is the first of paths, each quoted so that a line break or a
// hidden character in a name reads as its escape, and the count of the rest.
func quotedPaths(paths []string) string {
	shown := make([]string, 0, dossierPaths)
	for _, p := range paths[:min(len(paths), dossierPaths)] {
		shown = append(shown, strconv.Quote(p))
	}
	named := strings.Join(shown, ", ")
	if more := len(paths) - len(shown); more > 0 {
		named += fmt.Sprintf(" and %d more", more)
	}
	return named
}
