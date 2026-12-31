package guard

import (
	"path/filepath"
	"strings"
)

// The delete proof (iss-2610241239492159). A branch delete, local or on a
// remote, and a worktree removal lose work when their target holds any that
// is not kept elsewhere, and whether it does is a fact about the repository,
// not about the command's words. So the registry's delete entries only warn,
// and this file turns each delete the line makes into a block unless a
// DeleteProver, which the front door attaches, proves its target safe.
//
// It reads the delete entries as the trigger: only a line one of them fired
// on is read for targets, so a git command they do not name is never slowed
// by a proof. Every doubt blocks — a target the line does not fix, an option
// this reader does not know, a directory change before the delete, a delete
// inside a script the line runs, no prover attached, and a prover that cannot
// answer — because a delete that is wrongly refused costs a person one
// command, and one wrongly allowed costs the work.
//
// The trust model is the guard's: a careless agent, not a hostile one. The
// guard is a mistake filter, and this proof is what makes the mistake of
// deleting unfinished work one it catches.

// deleteEntryID is the reserved id a delete the guard could not prove safe is
// refused under.
const deleteEntryID = "git-delete-unproven"

// familyDelete is the family the refusal names.
const familyDelete = "git delete"

// deleteEntryIDs are the registry entries whose match marks a line as a
// delete: the bundled warns for a remote branch delete, a forced local branch
// delete and a worktree removal.
var deleteEntryIDs = map[string]bool{
	"git-push-delete":         true,
	"git-push-delete-refspec": true,
	"git-branch-force-delete": true,
	"git-branch-delete-force": true,
	"git-worktree-remove":     true,
}

// DeleteKind is what a DeleteTarget deletes.
type DeleteKind string

const (
	// DeleteRemoteBranch is a branch deleted on a remote: `git push <remote>
	// --delete <branch>` or `git push <remote> :<branch>`.
	DeleteRemoteBranch DeleteKind = "remote-branch"
	// DeleteLocalBranch is a local branch force-deleted: `git branch -D
	// <branch>` or `git branch -d -f <branch>`.
	DeleteLocalBranch DeleteKind = "local-branch"
	// DeleteWorktree is a worktree removed: `git worktree remove [--force]
	// <path>`.
	DeleteWorktree DeleteKind = "worktree"
)

// DeleteTarget is one thing a line deletes, as the line fixes it.
type DeleteTarget struct {
	Kind DeleteKind
	// Dir is the absolute directory git runs in: the command's working
	// directory, or the one `git -C` names.
	Dir string
	// Remote is the remote a remote branch is deleted on.
	Remote string
	// Branch is the branch deleted, without refs/heads/.
	Branch string
	// Ref is, for a remote branch, the push's destination as the line spells
	// it, when that is not Branch itself (refs/heads/<Branch>); "" when it
	// is Branch. git matches a push's destination against the remote's refs
	// by the rev-parse rules (<ref>, refs/<ref>, refs/tags/<ref>,
	// refs/heads/<ref>, refs/remotes/<ref>, refs/remotes/<ref>/HEAD), so the
	// ref a push deletes is the remote's to say: heads/x deletes
	// refs/heads/x, and a name only a tag on the remote holds deletes that
	// tag. A prover reads which ref of the remote's the destination names.
	Ref string
	// Path is the absolute path of the worktree removed.
	Path string
}

// String names the target for a refusal.
func (t DeleteTarget) String() string {
	switch t.Kind {
	case DeleteRemoteBranch:
		return "the branch " + t.Branch + " on " + t.Remote
	case DeleteLocalBranch:
		return "the local branch " + t.Branch
	case DeleteTree:
		return "the path " + t.Path
	default:
		return "the worktree " + t.Path
	}
}

// DeleteProof is a prover's answer for one target: safe, or the check that
// failed and what would settle it.
type DeleteProof struct {
	Safe bool
	// Failed is the check that did not pass, or could not answer.
	Failed string
	// Settle is what a person or agent can do to make the target safe.
	Settle string
}

// DeleteProver proves a delete's target safe: merged into the default branch,
// with no open pull request, in no worktree and held by no live reservation
// for a branch; clean, used by no live process and on a merged branch for a
// worktree. It is attached by the front door (ProvingDeletes), because it
// runs git and the forge client, which the core does not choose.
type DeleteProver interface {
	ProveDelete(t DeleteTarget) DeleteProof
}

// ProvingDeletes returns the registry with p proving its deletes. A registry
// loaded for a repository with no prover refuses every delete its entries
// name.
func (r Registry) ProvingDeletes(p DeleteProver) Registry {
	r.deletes = p
	return r
}

// deleteSignal is the refusal of the deletes v's line makes that the prover
// does not prove safe, or false when the line makes none or every one is
// proven.
func (r Registry) deleteSignal(v verdicts) (payloadSignal, bool) {
	// A registry with no repository behind it (the bundled defaults on their
	// own) has no delete to prove, as for the shared stash (stash.go): its
	// entries speak with their own tier. Every front door loads one for a
	// repository, and there a delete no prover proves is refused.
	if r.worktrees == nil {
		return payloadSignal{}, false
	}
	line, script := matchedDelete(v)
	if !line && !script {
		// No delete entry fired, so the line is read only for a push that
		// prunes or mirrors: refused on that push's own reading, which
		// needs no directory, no repository and no prover, and passed when
		// the push turns both off or is a dry run.
		why, named := pushRemovals(v.segs)
		if why != "" {
			return deleteRefusal([]string{why}, []string{
				"Write the delete with every target spelled out, one git command, no directory change before it and no variable in it, so its targets can be proven.",
			}), true
		}
		if !named {
			return payloadSignal{}, false
		}
	}
	if script {
		return deleteRefusal([]string{"a script the line runs deletes a branch or a worktree, and a delete inside a script cannot be proven"}, []string{
			"Run the delete as its own command, so its targets can be proven.",
		}), true
	}
	dir := ""
	if r.files != nil {
		dir = r.files.dir
	}
	targets, read, why := deleteTargets(v.segs, dir)
	for id, seg := range v.hitSeg {
		if why == "" && deleteEntryIDs[id] && !read[seg] {
			why = "the delete's targets could not be read from the line"
		}
	}
	if why != "" {
		return deleteRefusal([]string{why}, []string{
			"Write the delete with every target spelled out, one git command, no directory change before it and no variable in it, so its targets can be proven.",
		}), true
	}
	if r.deletes == nil {
		return deleteRefusal([]string{"no proof of the delete's targets can be made here"}, nil), true
	}
	var failed, settle []string
	for _, t := range targets {
		p := r.deletes.ProveDelete(t)
		if p.Safe {
			continue
		}
		failed = append(failed, t.String()+": "+p.Failed)
		if p.Settle != "" && !containsString(settle, p.Settle) {
			settle = append(settle, p.Settle)
		}
	}
	if len(failed) == 0 {
		return payloadSignal{}, false
	}
	return deleteRefusal(failed, settle), true
}

// onlyDeleteBlocks reports whether the delete refusals, a branch or worktree
// delete's and a recursive rm's (rmdeletes.go), are the line's only block: no
// registry blocker fired, and no other signal blocks.
func onlyDeleteBlocks(v verdicts) bool {
	if len(v.blockers) > 0 || len(v.unnamedBlockers) > 0 {
		return false
	}
	found := false
	for _, s := range v.signals {
		if s.verdict != VerdictBlock {
			continue
		}
		if s.id != deleteEntryID && s.id != treeDeleteEntryID {
			return false
		}
		found = true
	}
	return found
}

// matchedDelete reports whether a delete entry fired on the line itself, and
// whether one fired on a script the line runs.
func matchedDelete(v verdicts) (line, script bool) {
	for _, ids := range [][]string{v.blockers, v.unnamedBlockers, v.warns, v.unnamedWarns} {
		for _, id := range ids {
			if deleteEntryIDs[id] {
				line = true
			}
		}
	}
	for _, s := range v.signals {
		for _, id := range s.also {
			if deleteEntryIDs[id] {
				script = true
			}
		}
	}
	return line, script
}

// deleteRefusal is the block itself: what failed, what settles it, and the
// person's one-command way past it.
func deleteRefusal(failed, settle []string) payloadSignal {
	successor := strings.Join(settle, " ")
	if successor != "" {
		successor += " "
	}
	successor += "A spent branch or worktree is settled by `abcd sweep`, which lists what is provably finished, " +
		"and `abcd sweep --apply` after it, which clears it once the person asks for the cleanup. "
	successor += "If the person decides it is safe anyway, they can allow this one exact command, once, by running " +
		"`abcd guard allow --once --command '<the command>'` themselves; an agent cannot."
	return payloadSignal{
		id:      deleteEntryID,
		verdict: VerdictBlock,
		family:  familyDelete,
		reason: "This deletes work the guard could not prove is kept elsewhere (" + strings.Join(failed, "; ") +
			"), and a deleted branch or worktree takes with it whatever only it held.",
		successor: successor,
	}
}

// DeleteLesson is the rule the teaching plane carries for the delete proof,
// which no registry entry describes: the delete entries teach a warn, and in a
// repository the guard refuses each one it cannot prove safe. It is generated
// from the refusal's own words, so the lesson and the refusal cannot part, and
// opens with the guard-off lead under a disabled registry, as every lesson does.
func (r Registry) DeleteLesson() string {
	lead := "Refused by the guard"
	if r.Disabled {
		return guardOffLead + " (" + deleteEntryID + "): `git push --delete`, a `:<branch>` refspec (its source " +
			"empty or all zeros), `git branch -D` (or `-d --force`) and `git worktree remove` take with them whatever only that branch or worktree held. " +
			"Instead: Merge the branch, close its pull request, fetch, or clean and release the worktree first."
	}
	sig := deleteRefusal([]string{"its target is not proven safe"}, []string{
		"Merge the branch, close its pull request, fetch, or clean and release the worktree first.",
	})
	return lead + " (" + deleteEntryID + "), in a repository: `git push --delete`, a `:<branch>` refspec " +
		"(its source empty or all zeros), `git branch -D` (or `-d --force`) and `git worktree remove`, unless the target is proven merged into " +
		"origin's default branch, with no open pull request, in no worktree and held by no reservation, and a " +
		"worktree clean. " + sig.reason + " Instead: " + sig.successor
}

// deleteTargets reads every delete the line's segments make. read holds the
// index of each segment that is a deleting git command read whole, even one
// that deletes nothing the proof judges (`git branch -D -r`); why is non-empty when a
// segment may delete something the reading cannot name, and the line is then
// refused whole.
func deleteTargets(segs []segment, dir string) (targets []DeleteTarget, read map[int]bool, why string) {
	if dir == "" || !filepath.IsAbs(dir) {
		return nil, nil, "the directory the command runs in is not known"
	}
	// Any directory change and any GIT_ word on the line refuses it, wherever
	// it stands (`command cd`, `X=1 cd`, an `export GIT_DIR=…` segments
	// earlier): the proof runs in the repository the line starts in, and
	// reading only the plain spellings would let git delete in another.
	for _, s := range segs {
		for _, w := range s.tokens {
			switch {
			case w == "cd" || w == "pushd" || w == "popd":
				return nil, nil, "the line changes directory, so which repository it deletes in is not fixed"
			case strings.Contains(w, "GIT_"):
				return nil, nil, "git's repository may be set from the environment (" + w + ")"
			}
		}
	}
	read = map[int]bool{}
	for si, s := range segs {
		for _, site := range sitesNamed(s, "git") {
			ts, ok, w := deletesIn(s.tokens[site.idx+1:], dir)
			if w != "" {
				return nil, nil, w
			}
			if _, under := xargsBefore(s, site.idx); under && (ok || len(ts) > 0) {
				return nil, nil, "xargs hands the delete operands its input supplies, which the line does not fix"
			}
			if ok {
				read[si] = true
			}
			targets = append(targets, ts...)
		}
	}
	return targets, read, ""
}

// deletesIn reads one git command's arguments for the deletes it makes, and
// whether it was a deleting subcommand read whole.
func deletesIn(args []string, dir string) ([]DeleteTarget, bool, string) {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		switch a := args[i]; {
		case a == "-C":
			if i+1 >= len(args) || isUnknown(args[i+1]) {
				return nil, false, "git -C names a directory the line does not fix"
			}
			d := args[i+1]
			if !filepath.IsAbs(d) {
				d = filepath.Join(dir, d)
			}
			dir = filepath.Clean(d)
			i += 2
		case a == "-c":
			i += 2
		case a == "--no-pager", a == "-P", a == "--no-optional-locks", a == "--no-replace-objects",
			a == "--literal-pathspecs", a == "--no-advice":
			i++
		default:
			if mayDelete(args[i:]) {
				return nil, false, "git's option " + a + " is one this reading does not know"
			}
			return nil, false, ""
		}
	}
	if i >= len(args) {
		return nil, false, ""
	}
	sub, rest := args[i], args[i+1:]
	if isUnknown(sub) {
		if mayDelete(args[i:]) {
			return nil, false, "git's subcommand is not fixed by the line"
		}
		return nil, false, ""
	}
	switch sub {
	case "push":
		ts, why := pushDeletes(rest, dir)
		return ts, why == "", why
	case "branch":
		ts, why := branchDeletes(rest, dir)
		return ts, why == "", why
	case "worktree":
		ts, why := worktreeRemoves(rest, dir)
		return ts, why == "", why
	}
	return nil, false, ""
}

// pushRemovals reads the pushes of segs that may carry --prune or --mirror,
// which delete each branch of the remote's this copy lacks though no delete
// entry fires on them: a git command whose subcommand is push, read past git's
// own options, with a word that spells either option or, unfixed, may print
// one (mayRemove). why is the reading's refusal of the first such push
// (pushDeletes): every one that prunes or mirrors, and every one holding a
// word the line does not fix. named reports whether such a push also names a
// target, which the delete entries' reading then proves.
func pushRemovals(segs []segment) (why string, named bool) {
	for _, s := range segs {
		for _, site := range sitesNamed(s, "git") {
			args := s.tokens[site.idx+1:]
			for _, k := range gitSubcommandAt(args) {
				if !mayBePush(args[k]) || !mayRemove(args[k+1:]) {
					continue
				}
				ts, w := pushDeletes(args[k+1:], "/")
				if w != "" && why == "" {
					why = w
				}
				named = named || len(ts) > 0
			}
		}
	}
	return why, named
}

// mayBePush reports whether a word at a place git's subcommand may stand can
// be push: the word itself, or one the line does not fix whose fixed text may
// print it (`"$(x)"push`, `pu"$(x)"sh`). A word that is all substitution is
// the residual every entry's reading shares, and is not read as push here.
func mayBePush(w string) bool {
	return w == "push" || isUnknown(w) && knownText(w) != "" && unknownCouldBe(w, "push")
}

// gitSubcommandAt is where git's subcommand may stand in args, the words after
// git: past its own options, each of gitValueOptions with the word after it.
// A word before the subcommand that the line does not fix may be any option
// with any number of values, or the subcommand itself, so from it on every
// word is a place.
func gitSubcommandAt(args []string) []int {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case isUnknown(a):
			at := make([]int, 0, len(args)-i)
			for k := i; k < len(args); k++ {
				at = append(at, k)
			}
			return at
		case gitValueOptions[a] || a == "--attr-source" || a == "--shallow-file":
			i++
		case strings.HasPrefix(a, "-"):
		default:
			return []int{i}
		}
	}
	return nil
}

// mayRemove reports whether a word of a push's arguments spells --prune or
// --mirror, or is one the line does not fix that may print either: glued to a
// substitution (`"$(x)"--prune`), cut by one (`--pru"$(x)"ne`) or ending in
// one (`--pr$(x)`). A `--` does not end the reading here: it may be an
// option's value (`--repo --`), and pushDeletes reads which it is.
func mayRemove(args []string) bool {
	for _, a := range args {
		if o := pushRemovalOption(knownText(a)); o == "--prune" || o == "--mirror" {
			return true
		}
		if isUnknown(a) && (flagCouldBe(a, "--prune") || flagCouldBe(a, "--mirror")) {
			return true
		}
	}
	return false
}

// pushRemovalOption is --prune, --mirror or the negation of either that a
// spells, or "". An ambiguous prefix of --prune or --mirror (`--pr`) reads as
// it, the fail-closed side, as `--d` reads as --delete. A word the line does
// not fix is read by mayRemove.
func pushRemovalOption(a string) string {
	if !strings.HasPrefix(a, "--") {
		return ""
	}
	name, _, _ := strings.Cut(a, "=")
	switch o := longOption("push", a); o {
	case "--prune", "--mirror", "--no-prune", "--no-mirror":
		return o
	case "":
		for _, o := range []string{"--prune", "--mirror"} {
			if len(name) > 2 && strings.HasPrefix(o, name) {
				return o
			}
		}
	}
	return ""
}

// mayDelete reports whether args could still reach one of the deleting
// subcommands, for an option or subcommand the reading cannot place.
func mayDelete(args []string) bool {
	for _, a := range args {
		if isUnknown(a) || a == "push" || a == "branch" || a == "worktree" {
			return true
		}
	}
	return false
}

// longOption is the option of git <sub> a long spelling names: the exact
// option, or the one it is an unambiguous prefix of, or "" for none.
func longOption(sub, arg string) string {
	name, _, _ := strings.Cut(arg, "=")
	var hit string
	for _, o := range gitLongOptions[sub] {
		if o == name {
			return o
		}
		if strings.HasPrefix(o, name) {
			if hit != "" {
				return ""
			}
			hit = o
		}
	}
	return hit
}

// pushValueOptions are git push's long options that take the next word as
// their value when written without `=`.
var pushValueOptions = map[string]bool{"--repo": true, "--receive-pack": true, "--exec": true, "--push-option": true}

// asEmptySource is a push's refspec as git reads it: a source that is an
// object id of zeros only, in either of git's lengths (40 and 64), names no
// object, so git reads the refspec as one with no source, a delete of the
// destination. Such a word is returned written that way, its leading `+` kept,
// and any other word as it is; one with no destination is left alone, since
// git refuses it. The entries' operand prefixes (operandAcceptance) and the
// delete proof (pushDeletes) both read a refspec through it, so the two agree.
func asEmptySource(word string) string {
	refspec := strings.TrimPrefix(word, "+")
	rest := strings.TrimLeft(refspec, "0")
	if n := len(refspec) - len(rest); n != 40 && n != 64 {
		return word
	}
	if len(rest) < 2 || rest[0] != ':' {
		return word
	}
	return word[:len(word)-len(refspec)] + rest
}

// pushDeletes reads `git push`'s arguments: the remote, then the refspecs, each
// deleted under --delete and each written `:<branch>` deleted without it
// (asEmptySource). A push with --prune or --mirror also deletes each branch of
// the remote's that this copy lacks, which only the remote can list, so it is
// refused rather than read as deleting only what it names.
func pushDeletes(args []string, dir string) ([]DeleteTarget, string) {
	del, dry, prune, mirror := false, false, false, false
	var ops []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if isUnknown(a) {
			return nil, "a word of the push is not fixed by the line"
		}
		switch {
		case a == "--":
			ops = append(ops, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "--"):
			name, _, hasValue := strings.Cut(a, "=")
			o := longOption("push", a)
			if o == "" {
				// An ambiguous prefix of --delete reads as it (`--d`), and one
				// of --prune or --mirror as that (`--pr`), the fail-closed
				// side; any other unknown spelling is refused.
				if len(name) > 2 && strings.HasPrefix("--delete", name) {
					del = true
					continue
				}
				switch pushRemovalOption(a) {
				case "--prune":
					prune = true
					continue
				case "--mirror":
					mirror = true
					continue
				}
				return nil, "git push's option " + a + " is one this reading does not know"
			}
			switch {
			case o == "--delete":
				del = true
			case o == "--no-delete":
				del = false
			case o == "--dry-run":
				dry = true
			case o == "--no-dry-run":
				dry = false
			case o == "--prune":
				prune = true
			case o == "--no-prune":
				prune = false
			case o == "--mirror":
				mirror = true
			case o == "--no-mirror":
				mirror = false
			case pushValueOptions[o] && !hasValue:
				i++
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			for j := 1; j < len(a); j++ {
				switch a[j] {
				case 'd':
					del = true
				case 'o':
					if j == len(a)-1 {
						i++
					}
					j = len(a)
				case 'n':
					dry = true
				case 'v', 'q', 'f', 'u', '4', '6':
				default:
					return nil, "git push's option -" + string(a[j]) + " is one this reading does not know"
				}
			}
		default:
			ops = append(ops, a)
		}
	}
	if dry {
		// A dry run deletes nothing.
		return nil, ""
	}
	switch {
	case mirror:
		return nil, "the push mirrors (--mirror), so it deletes every branch of the remote's that this copy lacks, and the line names none of them"
	case prune:
		return nil, "the push prunes (--prune), so it deletes every branch of the remote's its refspecs match that this copy lacks, and the line names none of them"
	}
	if len(ops) == 0 {
		if del {
			return nil, "the push names no remote to delete on"
		}
		return nil, ""
	}
	remote, refspecs := ops[0], ops[1:]
	var out []DeleteTarget
	named := false
	for _, rs := range refspecs {
		name := rs
		if !del {
			src, dst, ok := strings.Cut(strings.TrimPrefix(asEmptySource(rs), "+"), ":")
			if !ok || src != "" || dst == "" {
				// A bare `:` pushes the matching branches and deletes none.
				continue
			}
			name = dst
		}
		named = true
		if isOtherRef(name) {
			// A tag or another namespace's ref is no branch: outside this
			// proof, and left to the entry's warn.
			continue
		}
		b, why := branchOperand(strings.TrimPrefix(name, "refs/heads/"))
		if why != "" {
			return nil, why
		}
		ref := ""
		if name != b {
			ref = name
		}
		out = append(out, DeleteTarget{Kind: DeleteRemoteBranch, Dir: dir, Remote: remote, Branch: b, Ref: ref})
	}
	if del && !named {
		return nil, "the push deletes but names no branch"
	}
	return out, ""
}

// isOtherRef reports whether a pushed ref is spelled in full outside
// refs/heads/: a tag, a note, a remote-tracking ref.
func isOtherRef(ref string) bool {
	return !isUnknown(ref) && strings.HasPrefix(ref, "refs/") && !strings.HasPrefix(ref, "refs/heads/")
}

// branchOperand is a deleted branch's name, as git names it under
// refs/heads/, or why it is not one this proof can judge. A push's full
// refs/heads/ spelling is taken off by its caller; `git branch` takes its
// operand as the name itself, so refs/heads/x there is the branch named
// refs/heads/x, and a name that starts refs/ is refused rather than read.
func branchOperand(b string) (string, string) {
	switch {
	case isUnknown(b):
		return "", "a deleted branch is not fixed by the line"
	case b == "":
		return "", "a delete names an empty ref"
	case strings.HasPrefix(b, "refs/"):
		return "", b + " starts refs/, so the name is not one this proof reads as a branch's"
	case strings.ContainsAny(b, "*?[\\{}") || strings.HasPrefix(b, "-"):
		// {} is the placeholder find -exec and xargs -I put an operand in.
		return "", b + " is not a branch name the line fixes"
	case b == "@" || strings.Contains(b, "@{"):
		// git reads @{-N} as the branch checked out N switches ago, and @ as
		// HEAD: the name is git's to resolve, not the line's.
		return "", b + " names a branch git resolves from its history, not one the line fixes"
	}
	return b, ""
}

// branchDeletes reads `git branch`'s arguments for a forced delete: -D, or
// -d with -f. A delete of remote-tracking refs (-r) removes only this copy's
// record of another repository's branch, so it is no target.
func branchDeletes(args []string, dir string) ([]DeleteTarget, string) {
	del, force, remotes := false, false, false
	var ops []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if isUnknown(a) {
			return nil, "a word of the branch command is not fixed by the line"
		}
		switch {
		case a == "--":
			ops = append(ops, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "--"):
			switch longOption("branch", a) {
			case "--delete":
				del = true
			case "--force":
				force = true
			case "--remotes":
				remotes = true
			case "--quiet", "--verbose":
			default:
				return nil, "git branch's option " + a + " is one this reading does not know"
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			for j := 1; j < len(a); j++ {
				switch a[j] {
				case 'd':
					del = true
				case 'D':
					del, force = true, true
				case 'f':
					force = true
				case 'r':
					remotes = true
				case 'q', 'v':
				default:
					return nil, "git branch's option -" + string(a[j]) + " is one this reading does not know"
				}
			}
		default:
			ops = append(ops, a)
		}
	}
	if !del || !force || remotes {
		return nil, ""
	}
	var out []DeleteTarget
	for _, op := range ops {
		b, why := branchOperand(op)
		if why != "" {
			return nil, why
		}
		out = append(out, DeleteTarget{Kind: DeleteLocalBranch, Dir: dir, Branch: b})
	}
	if len(out) == 0 {
		return nil, "the branch delete names no branch"
	}
	return out, ""
}

// worktreeRemoves reads `git worktree remove [--force] <path>`.
func worktreeRemoves(args []string, dir string) ([]DeleteTarget, string) {
	if len(args) == 0 || args[0] != "remove" {
		if len(args) > 0 && isUnknown(args[0]) {
			return nil, "git worktree's subcommand is not fixed by the line"
		}
		return nil, ""
	}
	var ops []string
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case isUnknown(a):
			return nil, "the worktree removed is not fixed by the line"
		case a == "--":
			ops = append(ops, args[i+1:]...)
			i = len(args)
		case a == "-f" || a == "-ff" || (len(a) > 2 && strings.HasPrefix("--force", a)):
		case strings.HasPrefix(a, "-"):
			return nil, "git worktree remove's option " + a + " is one this reading does not know"
		default:
			ops = append(ops, a)
		}
	}
	if len(ops) != 1 {
		return nil, "git worktree remove names no single worktree"
	}
	p := ops[0]
	if strings.ContainsAny(p, "*?[") {
		return nil, "the worktree removed is a pattern, not a path the line fixes"
	}
	if strings.HasPrefix(p, "~") {
		return nil, "the worktree removed starts with ~, which the reading does not expand"
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	return []DeleteTarget{{Kind: DeleteWorktree, Dir: dir, Path: filepath.Clean(p)}}, ""
}
