package guard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The recursive delete's proof (iss-2611281623098395). A recursive `rm` of
// paths git tracks loses whatever the working tree held there that no commit
// holds: an edit, a staged change, a new file beside tracked ones, the local
// tier under .abcd/. The branch deletes and worktree removals already run
// only on a proof (deletes.go); this is the one shell delete left, and it
// gets the same proof, in the same shape: each tree a recursive rm on the
// line removes is handed to the DeleteProver the front door attaches, and a
// tree it does not prove safe, a line whose trees cannot be read, and a
// registry with no prover are refused under one id, with the person's
// one-shot allow as the way past.
//
// The proof itself is the prover's (internal/core/sweep): a tree outside any
// checkout, or one holding nothing git tracks (build output, the scratch and
// local tiers, an ignored directory), is no concern of it; a tree holding a
// tracked path is safe when git lists nothing under it that is not committed,
// ignored files included; git's own store, abcd's worktree store, a
// repository's folder in it, and a tree holding a worktree of the repository
// the command runs in or of the one the tree is in are never safe.
//
// It reads the line itself, the strings a `-c` launches included, as the git
// deletes are read, with these differences, each for the false positives a
// recursive delete is far commoner than a branch delete to meet:
//
//   - The trigger is an rm the reading finds recursive (-r, -R, --recursive
//     in any spelling and place GNU rm reads), or a find whose -exec runs one;
//     no registry entry fires on it, so a script the line runs is not read
//     for one, which the registry's own rm entries still are.
//   - An operand a variable or substitution opens (`"$tmp"`, `"$HOME/x"`)
//     is not read: no reading of the line can say where it points, and the
//     registry's rm-unguarded-variable-path entry already refuses the
//     dangerous empty-value shape. An operand fixed up to a glob or a
//     variable is read as every entry where it stands that it can match, a
//     word's unfixed part matching anything, which is the shell's own
//     expansion or a superset of it; one in a middle component names the
//     whole of each entry it can match there.
//   - A directory change refuses only a relative operand, whose directory it
//     unfixes; an absolute one names the same tree wherever the shell is.

// treeDeleteEntryID is the reserved id a recursive delete the guard could not
// prove safe is refused under.
const treeDeleteEntryID = "rm-tracked-unproven"

// DeleteTree is a tree a recursive `rm` removes: `rm -r <path>`, or each
// starting point of a find that runs one.
const DeleteTree DeleteKind = "tree"

// maxTreeEntries bounds the entries one pattern of a recursive delete may
// match; past it the line is refused, not read. A variable only so a test can
// lower it.
var maxTreeEntries = 4096

// rmLongOptions are GNU and BSD rm's long options.
var rmLongOptions = []string{
	"--recursive", "--force", "--interactive", "--one-file-system", "--no-preserve-root",
	"--preserve-root", "--dir", "--verbose", "--help", "--version",
}

// rmShortOptions are rm's short option letters other than the recursion.
const rmShortOptions = "fiIdvPWx"

// treeDeleteSignal is the refusal of the trees v's line removes recursively
// that the prover does not prove safe, or false when the line removes none or
// every one is proven.
func (r Registry) treeDeleteSignal(v verdicts) (payloadSignal, bool) {
	// As for the git deletes: a registry with no repository behind it has
	// nothing to prove a tree against.
	if r.worktrees == nil {
		return payloadSignal{}, false
	}
	dir, home := "", ""
	if r.files != nil {
		dir, home = r.files.dir, r.files.shellHome()
	}
	targets, found, why, unfixed := treeTargets(v.segs, dir, home)
	if !found {
		return payloadSignal{}, false
	}
	if why != "" {
		if unfixed == "" {
			unfixed = "Write the recursive delete with each path spelled out, with no directory change before it and no xargs feeding it, so its trees can be proven."
		}
		return treeDeleteRefusal([]string{why}, []string{unfixed}), true
	}
	if len(targets) == 0 {
		return payloadSignal{}, false
	}
	if r.deletes == nil {
		return treeDeleteRefusal([]string{"no proof of the delete's trees can be made here"}, nil), true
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
	return treeDeleteRefusal(failed, settle), true
}

// treeDeleteRefusal is the block itself: what failed, what settles it, and
// the person's one-command way past it.
func treeDeleteRefusal(failed, settle []string) payloadSignal {
	successor := strings.Join(settle, " ")
	if successor != "" {
		successor += " "
	}
	successor += "If the person decides it is safe anyway, they can allow this one exact command, once, by running " +
		"`abcd guard allow --once --command '<the command>'` themselves; an agent cannot."
	return payloadSignal{
		id:      treeDeleteEntryID,
		verdict: VerdictBlock,
		family:  familyTreeDelete,
		reason: "This recursively deletes paths git tracks that the guard could not prove hold nothing uncommitted (" +
			strings.Join(failed, "; ") + "), and a recursive delete takes with it whatever only the working tree held.",
		successor: successor,
	}
}

// familyTreeDelete is the family the refusal names.
const familyTreeDelete = "recursive delete"

// TreeDeleteLesson is the rule the teaching plane carries for the recursive
// delete's proof, which no registry entry describes, generated from the
// refusal's own words so the lesson and the refusal cannot part.
func (r Registry) TreeDeleteLesson() string {
	if r.Disabled {
		return guardOffLead + " (" + treeDeleteEntryID + "): a recursive `rm` of paths git tracks takes with it every " +
			"edit, staged change and file beside them that no commit holds. Instead: commit or stash what is worth " +
			"keeping, and delete untracked and ignored files by their own paths, first."
	}
	sig := treeDeleteRefusal([]string{"its tree is not proven safe"}, []string{
		"Commit or stash what is worth keeping, and delete untracked and ignored files by their own paths, first.",
	})
	return "Refused by the guard (" + treeDeleteEntryID + "), in a repository: a recursive `rm` (`-r`, `-R`, " +
		"`--recursive`, or a find that runs one) of a path holding anything git tracks, unless git lists nothing " +
		"under it that is not committed, ignored files included; never proven are git's own store, a path holding a " +
		"worktree of the repository you are in or of the one the path is in, and abcd's worktree store or a " +
		"repository's folder in it. The proof does not search a folder that lies in no checkout for clones or " +
		"for another repository's worktrees, so list what it holds first. " + sig.reason + " Instead: " + sig.successor
}

// treeTargets reads every tree the line's segments remove recursively.
// found reports whether any segment holds a recursive rm; why is non-empty
// when one removes a tree the reading cannot name, and the line is then
// refused whole, settle saying what settles it when the default does not. A
// relative operand is read against dir only while nothing moves the command
// elsewhere (movedBy).
func treeTargets(segs []segment, dir, home string) (targets []DeleteTarget, found bool, why, settle string) {
	cdOnLine := false
	for _, s := range segs {
		for _, w := range s.tokens {
			if w == "cd" || w == "pushd" || w == "popd" {
				cdOnLine = true
			}
		}
	}
	// A link ln makes on the line is not there when the line is judged, so
	// a walk through a link where it stands (-H, a path ending in a slash)
	// cannot be read to where it leads.
	// lnPaths are the paths each ln on the line names (its targets, its
	// destination, the folder it makes links in), and lnUnfixed says one of
	// them is a word no line fixes.
	lnOnLine, lnUnfixed := false, false
	var lnPaths []string
	for _, s := range segs {
		for _, a := range sitesNamed(s, "ln") {
			lnOnLine = true
			for k := a.idx + 1; k < len(s.tokens); k++ {
				w := s.tokens[k]
				if isUnknown(w) || s.globAt(k) {
					lnUnfixed = true
					continue
				}
				if strings.HasPrefix(w, "-") {
					_, v, ok := strings.Cut(w, "=")
					if !ok {
						continue
					}
					w = v
				}
				if strings.HasPrefix(w, "~/") && home != "" {
					w = home + w[1:]
				}
				if !filepath.IsAbs(w) {
					if dir == "" {
						lnUnfixed = true
						continue
					}
					w = filepath.Join(dir, w)
				}
				lnPaths = append(lnPaths, filepath.Clean(w))
			}
		}
	}
	// alongLink says why a delete operand on a line where ln makes a link
	// may pass through that link, or "" when it cannot.
	alongLink := func(s segment, i int) string {
		t := s.tokens[i]
		if strings.HasPrefix(t, unknownText) {
			// An operand a variable or substitution opens is not read
			// on any line (treeOperand).
			return ""
		}
		const made = ", and the line makes a link with ln, which is not there when the line is judged"
		if lnUnfixed || isUnknown(t) || s.globAt(i) && strings.ContainsAny(t, "*?[") {
			return "the folders the recursive delete's " + t + " passes through are not fixed" + made
		}
		abs := t
		if strings.HasPrefix(abs, "~/") && home != "" {
			abs = home + abs[1:]
		}
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(dir, abs)
		}
		abs = filepath.Clean(abs)
		for _, p := range lnPaths {
			if abs == p || strings.HasPrefix(abs, p+string(filepath.Separator)) {
				return "the recursive delete's " + t + " passes through " + p + ", a path ln names" + made
			}
		}
		return ""
	}
	movedAt := func(s segment, at int) string {
		if cdOnLine {
			return "the line changes directory with cd, pushd or popd"
		}
		return movedBy(segs, s, at)
	}
	add := func(s segment, i int, moved string) string {
		if t := s.tokens[i]; lnOnLine && (strings.HasSuffix(t, "/") || strings.HasSuffix(t, "/.")) {
			return "the line makes a link with ln before the recursive delete's " + t + ", which walks through a link at its end, so where it leads is not read"
		}
		if lnOnLine {
			if w := alongLink(s, i); w != "" {
				return w
			}
		}
		paths, why := treeOperand(s, i, dir, home, moved)
		if why != "" && moved != "" && strings.HasPrefix(why, moved) {
			settle = movedSettle
		}
		if lnOnLine && why == "" {
			for _, p := range paths {
				if _, err := os.Lstat(p); err != nil {
					return "the recursive delete's " + s.tokens[i] + " is not there yet, and the line makes a link with ln, which may stand along it"
				}
			}
		}
		for _, p := range paths {
			targets = append(targets, DeleteTarget{Kind: DeleteTree, Dir: dir, Path: p})
		}
		return why
	}
	rmAt := func(s segment, idx int) string {
		rec, ops, w := rmReading(s.tokens, idx+1, len(s.tokens))
		if !rec {
			return ""
		}
		found = true
		if w != "" {
			return w
		}
		if _, under := xargsBefore(s, idx); under {
			return "xargs hands the recursive delete operands its input supplies, which the line does not fix"
		}
		m := movedAt(s, idx)
		for _, i := range ops {
			if w := add(s, i, m); w != "" {
				return w
			}
		}
		return ""
	}
	for _, s := range segs {
		sites := map[int]bool{}
		for _, site := range sitesNamed(s, "rm") {
			sites[site.idx] = true
			if isUnknown(s.tokens[site.idx]) {
				continue
			}
			if w := rmAt(s, site.idx); w != "" {
				return nil, true, w, settle
			}
		}
		finds := findSites(s)
		// A find behind a program the walk does not step through is read as
		// a find all the same, as an rm there is below.
		if prog := commandWord(s); prog != "" && !rmAsWord[prog] {
			for j := 1; j < len(s.tokens); j++ {
				if !sites[j] && findWord(s.tokens[j]) && !insideFind(finds, j) {
					finds = append(finds, arrival{idx: j})
				}
			}
		}
		for _, site := range finds {
			f := readFind(s, site.idx+1)
			rec, w := findRemovesTrees(s, f)
			if !rec {
				continue
			}
			found = true
			if w != "" {
				return nil, true, w, ""
			}
			if f.why != "" {
				return nil, true, f.why, ""
			}
			if _, under := xargsBefore(s, site.idx); under {
				return nil, true, "xargs hands the find its arguments from its input, which the line does not fix", ""
			}
			m := movedAt(s, site.idx)
			if len(f.starts) == 0 {
				if dir == "" || m != "" {
					if m != "" {
						return nil, true, "the directory the find starts in is not fixed: " + m, movedSettle
					}
					return nil, true, "the directory the find starts in is not fixed", ""
				}
				targets = append(targets, DeleteTarget{Kind: DeleteTree, Dir: dir, Path: dir})
			}
			before := len(targets)
			for _, i := range f.starts {
				if w := add(s, i, m); w != "" {
					return nil, true, w, settle
				}
			}
			if f.followsStarts && lnOnLine {
				return nil, true, "find's -H follows a starting point that is a link, and the line makes a link with ln before it, so where it leads is not read", ""
			}
			if f.followsStarts {
				for _, t := range targets[before:] {
					if fi, err := os.Lstat(t.Path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
						return nil, true, "find's -H follows the starting point " + t.Path + ", a symbolic link, out of the tree the proof reads", ""
					}
				}
			}
		}
		// An rm the walk to command position does not reach, behind a
		// program it does not read as a wrapper (caffeinate, gtimeout, arch),
		// is read as an rm all the same, moved by that program; only a
		// program that takes rm as a word of its own (git rm, echo, grep) is
		// passed over.
		if prog := commandWord(s); prog != "" && !rmAsWord[prog] {
			for j := 1; j < len(s.tokens); j++ {
				if sites[j] || !rmWord(s.tokens[j]) || insideFind(finds, j) {
					continue
				}
				if w := rmAt(s, j); w != "" {
					return nil, true, w, settle
				}
			}
		}
	}
	return targets, found, "", ""
}

// movedSettle is what settles a relative operand a directory change leaves
// unfixed.
const movedSettle = "Write the recursive delete with absolute paths, or run it without what changes its directory, so its trees can be proven."

// movedBy says what moves the command at s.tokens[at] out of the directory the
// line runs in, or "" when nothing does: a wrapper before it that changes
// directory or that the reading cannot follow (wrapperChdirs), and, for a
// string a shell runs (its own segment, whose words start at the string's
// own command), the same of each command that ran it, out to the line's own,
// with a find's -execdir or -okdir, which runs it in each entry's directory.
func movedBy(segs []segment, s segment, at int) string {
	if r := wrapperMoves(s, at); r != "" {
		return r
	}
	for hops, c := 0, s.carrier; c > 0; hops, c = hops+1, segs[c-1].carrier {
		if c-1 >= len(segs) || hops > len(segs) {
			return "the command that runs the recursive delete's string cannot be read"
		}
		outer := segs[c-1]
		for _, w := range outer.tokens {
			if w == "-execdir" || w == "-okdir" {
				return "find's " + w + " runs the string in the directory of each entry it finds"
			}
		}
		idx := -1
		for _, a := range arrivalsOf(outer) {
			if !a.wrapper {
				idx = a.idx
				break
			}
		}
		if idx < 0 {
			return "the command that runs the recursive delete's string cannot be read"
		}
		if r := wrapperMoves(outer, idx); r != "" {
			return r
		}
	}
	return ""
}

// wrapperMoves says how the wrappers before s.tokens[at] move it, or "".
func wrapperMoves(s segment, at int) string {
	changes, unread := wrapperChdirs(s, at)
	if len(changes) > 0 {
		return "its wrapper's " + changes[0].flag + " changes the directory it runs in"
	}
	if unread != "" {
		return strings.ReplaceAll(unread, "the approver", "this reading")
	}
	return ""
}

// commandWord is the name of the program s runs, past its wrappers, or "".
func commandWord(s segment) string {
	for _, a := range arrivalsOf(s) {
		if !a.wrapper && a.idx < len(s.tokens) && !isUnknown(s.tokens[a.idx]) {
			return commandBase(s.tokens[a.idx])
		}
	}
	return ""
}

// commandBase is the name of the program a command word runs: its last path
// element, and for zsh's =name, which expands to the path of name, name's.
func commandBase(t string) string {
	if len(t) > 1 && t[0] == '=' {
		t = t[1:]
	}
	return path.Base(t)
}

// rmWord reports whether t, a word the line fixes, runs rm: rm by any path,
// or zsh's =rm.
func rmWord(t string) bool {
	return !isUnknown(t) && commandBase(t) == "rm"
}

// findProgram names the programs read as a find: find, and bfs, which reads
// the same words.
var findProgram = map[string]bool{"find": true, "bfs": true}

// findSites returns the command sites of s that can run a find.
func findSites(s segment) []arrival {
	return append(sitesNamed(s, "find"), sitesNamed(s, "bfs")...)
}

// findWord reports whether t, a word the line fixes, runs a find: find or bfs
// by any path, or as zsh's =find.
func findWord(t string) bool {
	return !isUnknown(t) && findProgram[commandBase(t)]
}

// rmAsWord names the programs that take rm as a word of their own, a
// subcommand or an argument they print or search for, not a program they run.
var rmAsWord = map[string]bool{
	"git": true, "echo": true, "printf": true, "grep": true, "egrep": true, "fgrep": true, "rg": true, "ag": true,
	"man": true, "which": true, "whatis": true, "apropos": true, "type": true, "hash": true, "alias": true,
	"history": true, "help": true, "info": true, "tldr": true, "rm": true, "find": true,
	"bfs": true,
}

// insideFind reports whether word j of a segment lies after one of its finds,
// whose -exec reading (findRemovesTrees) is the one that reads it.
func insideFind(finds []arrival, j int) bool {
	for _, f := range finds {
		if f.idx < j {
			return true
		}
	}
	return false
}

// findReading is a find's arguments as an allowlist places them: every word
// is a leading option, a starting point, a primary or one of its values, an
// operator, or a word of a clause that runs a command (-exec, -execdir, -ok,
// -okdir). why is non-empty, naming the word, when one is placed by nothing,
// and mayRemove then says whether any clause of the find runs a recursive
// rm (findRunsRecursiveRm), which is what makes the refusal matter.
type findReading struct {
	starts    []int
	clauses   []findClause
	why       string
	mayRemove bool
	// deletes is whether the table placed -delete or -rm, which delete
	// what the find finds under its starting points.
	deletes bool
	// follows says why the find walks through every symbolic link (-L,
	// -follow), or is "" for one that does not.
	follows string
	// stopped is whether the reading stopped at a word before placing every
	// word, so a starting point may stand past it.
	stopped bool
	// followsStarts is whether the find follows a starting point that is a
	// symbolic link (-H).
	followsStarts bool
	// sure is whether why was given only because a clause beside it runs a
	// recursive rm, so it refuses on its own.
	sure bool
}

// clausePattern reports whether s.tokens[e] is a pattern the shell may
// expand: a globbed word with `*`, `?` or a bracket expression something
// closes (a lone `[` or `]`, as test's brackets, is itself), or a word with
// zsh's or extglob's pattern characters (extendedPattern).
func clausePattern(s segment, e int) bool {
	w, glob := s.tokens[e], s.globAt(e)
	if extendedPattern(w, glob) {
		return true
	}
	if !glob {
		return false
	}
	if strings.ContainsAny(w, "*?") {
		return true
	}
	for j := 0; j < len(w); j++ {
		if w[j] == '[' && treeBracketEnd(w, j) > j {
			return true
		}
	}
	return false
}

// findRunsRecursiveRm reports whether the find whose words open at toks[from]
// deletes with a primary of its own (-delete, -rm, outside every clause) or
// has a clause that runs a recursive rm, as findClauseRemovesTrees judges a
// clause, each clause read as findScan reads it.
func findRunsRecursiveRm(toks []string, from int) bool {
	return findScan(toks, from, func(c findClause) bool {
		rec, _ := findClauseRemovesTrees(toks, c)
		return rec
	})
}

// findDeletesWhatItFinds reports whether the find whose words open at
// toks[from] deletes what it finds: as findRunsRecursiveRm reads it, or with
// a clause that runs rm, rmdir or unlink (behind a wrapper, or behind a
// program that does not take them as words of its own), or a program no line
// fixes.
func findDeletesWhatItFinds(toks []string, from int) bool {
	return findScan(toks, from, func(c findClause) bool {
		if rec, _ := findClauseRemovesTrees(toks, c); rec {
			return true
		}
		words := toks[c.at+1 : c.end]
		if len(words) > 0 && isUnknown(words[0]) {
			return true
		}
		prog := commandWord(segment{tokens: words})
		if findRemover[prog] {
			return true
		}
		if rmAsWord[prog] {
			return false
		}
		for _, w := range words {
			if !isUnknown(w) && findRemover[commandBase(w)] {
				return true
			}
		}
		return false
	})
}

// findRemover names the programs a find's clause deletes what it finds with.
var findRemover = map[string]bool{"rm": true, "rmdir": true, "unlink": true}

// findScan reports whether the find whose words open at toks[from] deletes
// with a primary of its own (-delete, -rm, outside every clause) or has a
// clause that removes, as removes judges each clause. Each clause is read
// from its primary to the earliest word any of the finds ends it at (a word
// opening with `;`, or for -exec and -execdir with `+` straight after {}), or
// to the next clause primary, so a clause an earlier one may swallow is
// judged on its own. An -ok or -okdir is read to `;`, and a -delete or -rm
// after a `+` straight after {} in it, where BSD find ends it, counts as the
// find's own.
func findScan(toks []string, from int, removes func(findClause) bool) bool {
	for i := from; i < len(toks); i++ {
		if findDeletePrimary[toks[i]] {
			return true
		}
		if !findClausePrimary[toks[i]] {
			continue
		}
		batch := toks[i] == "-exec" || toks[i] == "-execdir"
		end := i + 1
		for end < len(toks) && !strings.HasPrefix(toks[end], ";") && !(batch && strings.HasPrefix(toks[end], "+") && toks[end-1] == "{}") && !findClausePrimary[toks[end]] {
			end++
		}
		if !batch {
			// BSD find also ends an -ok or -okdir at a `+` straight after
			// {} and reads the words after it as the find's own, where GNU
			// find and bfs read on to `;`; the clause is judged to `;` too.
			for k := i + 2; k < end; k++ {
				if strings.HasPrefix(toks[k], "+") && toks[k-1] == "{}" {
					for _, w := range toks[k+1 : end] {
						if findDeletePrimary[w] {
							return true
						}
					}
					break
				}
			}
		}
		if removes(findClause{at: i, end: end}) {
			return true
		}
		// A clause's words are its own: a -delete among them is an argument
		// to the program it runs, not the find's primary.
		i = end
		if end < len(toks) && findClausePrimary[toks[end]] {
			i = end - 1
		}
	}
	return false
}

// recursiveRmAfter reports whether any of words is an rm reading as recursive
// over the words after it, a string holding a recursive rm, or a -delete or
// -rm: what a word that ends a clause early may leave to run as a clause of
// its own, or as the find's own primary.
func recursiveRmAfter(words []string) bool {
	for k, t := range words {
		if isUnknown(t) {
			continue
		}
		if findDeletePrimary[t] {
			return true
		}
		if rmWord(t) {
			if rec, _, _ := rmReading(words, k+1, len(words)); rec {
				return true
			}
		}
		if stringHoldsRecursiveRm(t, 0) {
			return true
		}
	}
	return false
}

// findDeletePrimary is the primaries that delete what the find finds: -delete, and
// bfs's -rm.
var findDeletePrimary = map[string]bool{"-delete": true, "-rm": true}

// findClausePrimary is the primaries that open a clause running a command.
var findClausePrimary = map[string]bool{"-exec": true, "-execdir": true, "-ok": true, "-okdir": true}

// findClause is one command-running clause: its primary at s.tokens[at],
// the command's words s.tokens[at+1:end], and whether nothing ends it.
type findClause struct {
	at, end int
	open    bool
}

// findPrimaryArity is how many values each primary GNU find, BSD find and
// bfs share or add takes after it; a primary not here is not placed.
var findPrimaryArity = map[string]int{
	"-delete": 0, "-depth": 0, "-d": 0, "-daystart": 0, "-empty": 0, "-executable": 0, "-false": 0,
	"-follow": 0, "-ignore_readdir_race": 0, "-noignore_readdir_race": 0, "-ls": 0, "-mount": 0,
	"-nogroup": 0, "-noleaf": 0, "-nouser": 0, "-print": 0, "-print0": 0, "-prune": 0, "-quit": 0,
	"-readable": 0, "-true": 0, "-writable": 0, "-xdev": 0, "-warn": 0, "-nowarn": 0, "-sparse": 0,
	"-xattr": 0, "-acl": 0, "-hidden": 0, "-nohidden": 0, "-unique": 0, "-color": 0, "-nocolor": 0,
	"-printx": 0, "-status": 0, "-o": 0, "-or": 0, "-a": 0, "-and": 0, "-not": 0, "-exclude": 0,
	"-H": 0, "-L": 0, "-P": 0, "-E": 0, "-X": 0, "-s": 0, "-x": 0,
	"-amin": 1, "-anewer": 1, "-atime": 1, "-Bmin": 1, "-Bnewer": 1, "-Btime": 1, "-cmin": 1,
	"-cnewer": 1, "-ctime": 1, "-context": 1, "-fls": 1, "-fprint": 1, "-fprint0": 1, "-fstype": 1,
	"-flags": 1, "-gid": 1, "-group": 1, "-ilname": 1, "-iname": 1, "-inum": 1, "-ipath": 1,
	"-iregex": 1, "-iwholename": 1, "-links": 1, "-lname": 1, "-maxdepth": 1, "-mindepth": 1,
	"-mmin": 1, "-mnewer": 1, "-mtime": 1, "-name": 1, "-newer": 1, "-path": 1, "-perm": 1,
	"-regex": 1, "-regextype": 1, "-samefile": 1, "-size": 1, "-type": 1, "-uid": 1, "-used": 1,
	"-user": 1, "-wholename": 1, "-xtype": 1, "-xattrname": 1, "-printf": 1, "-limit": 1,
	"-capable": 0, "-noerror": 0, "-rm": 0, "-exit": 0,
	"-since": 1, "-asince": 1, "-Bsince": 1, "-csince": 1, "-msince": 1,
	"-D": 1, "-S": 1,
	"-fprintf": 2,
}

// findOptionalNumber is the primaries a number after them is the value of,
// with the shape of that number: BSD's and bfs's -depth N, and bfs's -exit
// STATUS, nine digits at most (a longer word is a starting point, as bfs
// reads it). bfs's -d takes none.
var findOptionalNumber = map[string]*regexp.Regexp{
	"-depth": regexp.MustCompile(`^[-+]?[0-9]+$`),
	"-exit":  regexp.MustCompile(`^[0-9]{1,9}$`),
}

// findNewerXY is the -newerXY family (-newermt, -neweraa, ...), each taking
// one value.
var findNewerXY = regexp.MustCompile(`^-newer[aBcmt][aBcmt]$`)

// findGluedOption is a leading option with its value glued on: GNU's
// -O<level>, bfs's -j<threads> and -S<strategy>.
var findGluedOption = regexp.MustCompile(`^-(O[0-9]+|j[0-9]+|S[a-z]+)$`)

// readFind reads a find whose arguments open at s.tokens[from], placing every
// word or naming the one it cannot place. A bare word outside a clause is a
// starting point wherever it stands, as bfs reads it, `-` and an empty word
// among them, and so is a `)` no `(` opened, as BSD reads it. A dash word is a
// primary read with its values (findPrimaryArity), a leading option (GNU's,
// BSD's, bfs's; -f naming the next word a starting point, alone or ending a
// cluster of -HLPEXdsx), or a clause; before any starting point or primary, a
// word opening -f with more after it is refused, since BSD reads it as -f
// with a starting point glued on.
func readFind(s segment, from int) findReading {
	toks := s.tokens
	var f findReading
	leading, depth, expr := true, 0, false
	i := from
	for i < len(toks) && f.why == "" {
		t := toks[i]
		if isUnknown(t) || t == "" || t == "-" || t[0] != '-' && t != "(" && t != "!" && t != "," && t != ")" {
			// A starting point; one no line fixes is not read (treeOperand).
			f.starts = append(f.starts, i)
			leading = false
			i++
			continue
		}
		leadingCluster := len(t) > 1 && t[1] != '-' && strings.Trim(t[1:], "HLPEXdsxf") == ""
		if (t == "-follow" || leadingCluster && strings.ContainsRune(t[1:], 'L')) && f.follows == "" {
			// -L (alone or in a cluster of leading options) and -follow
			// walk through every symbolic link, out of the trees the find
			// starts in, which are what the proof reads. The words after
			// it are still placed, so every starting point is known.
			f.follows = "find's " + t + " follows symbolic links, so its walk may leave the trees the proof reads"
		}
		if leadingCluster && strings.ContainsRune(t[1:], 'H') {
			// -H follows a starting point that is a symbolic link, and no
			// link below it.
			f.followsStarts = true
		}
		switch t {
		case ")":
			if depth == 0 {
				f.starts = append(f.starts, i)
			} else {
				depth--
			}
			leading = false
			i++
			continue
		case "(":
			depth++
			leading, expr = false, true
			i++
			continue
		case ",":
			// BSD reads a `,` before the expression as a starting point.
			if !expr {
				f.starts = append(f.starts, i)
			}
			leading = false
			i++
			continue
		case "!":
			leading, expr = false, true
			i++
			continue
		case "--":
			leading = false
			i++
			continue
		case "-files0-from":
			f.why = "find's -files0-from reads its starting points from a file, which the line does not fix"
			continue
		case "-exec", "-execdir", "-ok", "-okdir":
			c, why, sure := readFindClause(s, from, i)
			f.clauses = append(f.clauses, c)
			if why != "" {
				f.why, f.sure = why, sure
			}
			leading, expr = false, true
			i = c.end + 1
			continue
		case "-f":
			if i+1 >= len(toks) {
				f.why = "find's -f names no starting point after it"
				continue
			}
			f.starts = append(f.starts, i+1)
			i += 2
			continue
		}
		if leading && strings.HasPrefix(t, "-f") {
			// BSD reads -follow, -fstype or -f<path> here as -f with a
			// starting point glued on, GNU as a primary.
			f.why = "find's leading " + t + " reads as a starting point glued to -f or as an expression alike"
			continue
		}
		if n, ok := findPrimaryArity[t]; ok || findNewerXY.MatchString(t) {
			if !ok {
				n = 1
			}
			if i+n >= len(toks) && n > 0 {
				f.why = "find's " + t + " has not the values it takes after it"
				continue
			}
			if findDeletePrimary[t] {
				f.deletes = true
			}
			for v := i + 1; v <= i+n; v++ {
				if s.globAt(v) {
					// The shell may expand it into more words, which
					// find may read as starting points.
					f.why = "find's " + t + " value " + toks[v] + " is a pattern the shell may expand into more words, which find may read as starting points"
				}
			}
			if f.why != "" {
				continue
			}
			if leading && n == 0 && len(t) == 2 && strings.ContainsRune("HLPEXdsx", rune(t[1])) {
				// A leading option (BSD's -d among them), so a word
				// opening -f after it is still read as BSD reads it.
				i++
				continue
			}
			if !leading && n == 0 && len(t) == 2 && strings.ContainsRune("HLPEXsx", rune(t[1])) {
				i++
				continue
			}
			if num := findOptionalNumber[t]; num != nil && i+1 < len(toks) && num.MatchString(toks[i+1]) {
				n = 1
			}
			if t != "-D" && t != "-S" {
				leading, expr = false, true
			}
			i += 1 + n
			continue
		}
		if findGluedOption.MatchString(t) {
			i++
			continue
		}
		if leading {
			run := len(t) - len(strings.TrimLeft(t[1:], "HLPEXdsx")) - 1
			switch rest := t[1+run:]; {
			case run > 0 && rest == "":
				i++
				continue
			case run > 0 && rest == "f":
				if i+1 >= len(toks) {
					f.why = "find's " + t + " names no starting point after it"
					continue
				}
				f.starts = append(f.starts, i+1)
				i += 2
				continue
			case run > 0 && rest[0] == 'f':
				f.why = "find's leading " + t + " reads as a starting point glued to -f or as an expression alike"
				continue
			}
		}
		f.why = "find's " + t + " is a word this reading does not place as a primary, an option or a starting point"
	}
	f.stopped = f.why != ""
	if f.why == "" {
		f.why = f.follows
	}
	if f.why != "" {
		f.mayRemove = findRunsRecursiveRm(toks, from)
	}
	return f
}

// readFindClause reads the clause whose primary is toks[at] up to its end, as
// the strictest of GNU, BSD and bfs ends it: -exec and -execdir end at `;` or
// at a `+` straight after {}, -ok and -okdir at `;` alone. A word the finds
// read differently there refuses: one opening with `;` that is not `;`
// (BSD ends the clause at it), one opening with `+` straight after {} that is
// not the `+` ending an -exec, and any `+` straight after {} in an -ok.
func readFindClause(s segment, from, at int) (findClause, string, bool) {
	toks := s.tokens
	verb := toks[at]
	batch := verb == "-exec" || verb == "-execdir"
	for e := at + 1; e < len(toks); e++ {
		w := toks[e]
		if isUnknown(w) {
			// A word no line fixes may print `;` or `+` and end the
			// clause there, which matters when the find runs a
			// recursive rm.
			if findRunsRecursiveRm(toks, from) || recursiveRmAfter(toks[e+1:]) {
				return findClause{at: at, end: e}, "find's " + verb + " holds a word no line fixes, which may end the clause, in a find that runs a recursive rm", true
			}
			continue
		}
		if clausePattern(s, e) && (findRunsRecursiveRm(toks, from) || recursiveRmAfter(toks[e+1:])) {
			// A pattern may match a file named `;` and end the clause
			// there, which matters wherever the find's recursive rm
			// stands.
			return findClause{at: at, end: e}, "find's " + verb + " holds the pattern " + w + ", which may match a file that ends the clause, in a find that runs a recursive rm", true
		}
		afterBraces := e > at+1 && toks[e-1] == "{}"
		switch {
		case w == ";":
			return findClause{at: at, end: e}, "", false
		case batch && afterBraces && w == "+":
			return findClause{at: at, end: e}, "", false
		case strings.HasPrefix(w, ";"):
			return findClause{at: at, end: e}, "find's " + verb + " holds " + w + ", which one find ends the clause at and another does not", false
		case afterBraces && strings.HasPrefix(w, "+"):
			return findClause{at: at, end: e}, "find's " + verb + " holds " + w + " straight after {}, which one find ends the clause at and another does not", false
		}
	}
	return findClause{at: at, end: len(toks), open: true}, "", false
}

// findRemovesTrees reports whether a find may run a recursive rm, and why it
// is refused: the word its reading could not place (when a word after it may
// run one), or the first refusal any clause gives.
func findRemovesTrees(s segment, f findReading) (rec bool, why string) {
	open := -1
	for _, c := range f.clauses {
		r, w := findClauseRemovesTrees(s.tokens, c)
		if c.open && open < 0 {
			open = c.at
		}
		rec = rec || r
		if why == "" {
			why = w
		}
	}
	rec = rec || f.deletes
	if rec && why == "" && open >= 0 {
		// A clause nothing ends, where the shell may have ended the find
		// at a word it reads as a pattern (zsh's (a|b)) or an operator,
		// leaves the clause's words and what follows them unread.
		why = "find's " + s.tokens[open] + " has no `;` or `{} +` to end it, so this reading cannot tell its words, in a find that runs a recursive rm"
	}
	if f.why != "" && (rec || f.mayRemove || f.sure) {
		return true, f.why
	}
	return rec, why
}

// findClauseRemovesTrees judges one clause of a find (findRemovesTrees): a
// string it hands on holding a recursive rm, another find's clause, a program
// no line fixes given a recursive option, and an rm that recurses, whose
// operands must be {} alone and whose wrappers must neither move it nor feed
// it (xargs).
func findClauseRemovesTrees(toks []string, c findClause) (bool, string) {
	verb, words := toks[c.at], toks[c.at+1:c.end]
	if stringRemovesTrees(words, 0) {
		return true, "find's " + verb + " runs a shell string or an env -S string holding a recursive rm, whose operands this reading does not read"
	}
	cmd := segment{tokens: words}
	prog := commandWord(cmd)
	if findProgram[prog] {
		for _, w := range words {
			switch w {
			case "-exec", "-execdir", "-ok", "-okdir":
				return true, "find's " + verb + " runs another find whose " + w + " this reading does not follow"
			case "-delete", "-rm":
				return true, "find's " + verb + " runs another find that deletes what it finds with " + w + ", which this reading does not follow"
			}
		}
	}
	// A program that takes rm as a word of its own (git rm, echo rm) runs
	// no rm, here as at command position (rmAsWord).
	if prog != "rm" && rmAsWord[prog] {
		return false, ""
	}
	j := 0
	for j < len(words) && !rmWord(words[j]) {
		j++
	}
	if j >= len(words) {
		// A program no line fixes ($RM) given a recursive option may be rm.
		for k, w := range words {
			if !isUnknown(w) {
				continue
			}
			if rec, _, _ := rmReading(words, k+1, len(words)); rec {
				return true, "find's " + verb + " runs a program no line fixes with what may be a recursive rm's options"
			}
			break
		}
		return false, ""
	}
	rec, ops, _ := rmReading(words, j+1, len(words))
	if !rec {
		return false, ""
	}
	for _, o := range ops {
		if words[o] != "{}" {
			// Only {} is what the find finds, inside the starts the proof
			// reads; any other operand names a path of its own.
			return true, "find's " + verb + " rm names " + words[o] + ", an operand other than {}, which this reading does not prove"
		}
	}
	if _, under := xargsBefore(cmd, j); under {
		return true, "find's " + verb + " runs its recursive rm under xargs, which hands it operands from its input"
	}
	if j > 0 {
		if r := wrapperMoves(cmd, j); r != "" {
			return true, "find's " + verb + " runs its recursive rm under a wrapper this reading cannot place: " + r
		}
	}
	return true, ""
}

// stringRemovesTrees reports whether words, a command run with no shell in
// between, hand a string holding a recursive rm on: to env -S in any of its
// spellings (scanEnvSplits), or as any word of a program other than rm and
// those that take rm as a word of their own (rmAsWord) — a shell's -c string
// whichever shell it is. A string that does not parse, or an env -S value no
// line fixes, counts as holding one.
func stringRemovesTrees(words []string, depth int) bool {
	if depth > 4 {
		return true
	}
	var envs []int
	for k, w := range words {
		if nameCouldBe(w, "env") {
			envs = append(envs, k+1)
		}
	}
	for _, sp := range scanEnvSplits(words, envs) {
		if sp.value == "" || isUnknown(sp.value) || stringHoldsRecursiveRm(sp.value, depth) {
			return true
		}
	}
	if prog := commandWord(segment{tokens: words}); prog == "rm" || prog != "" && rmAsWord[prog] {
		return false
	}
	for _, w := range words {
		if !isUnknown(w) && stringHoldsRecursiveRm(w, depth) {
			return true
		}
	}
	return false
}

// stringHoldsRecursiveRm reports whether w, read as a shell would read it,
// runs a recursive rm, or hands one on in a string of its own.
func stringHoldsRecursiveRm(w string, depth int) bool {
	if !strings.Contains(w, "rm") && !strings.Contains(w, "delete") || !strings.ContainsAny(w, " \t\n;|&") {
		return false
	}
	segs, err := tokenize(w)
	if err != nil {
		return true
	}
	for _, s := range segs {
		for k, t := range s.tokens {
			if rmWord(t) {
				if rec, _, _ := rmReading(s.tokens, k+1, len(s.tokens)); rec {
					return true
				}
			}
		}
		for _, f := range findSites(s) {
			if findRunsRecursiveRm(s.tokens, f.idx+1) {
				return true
			}
		}
		if stringRemovesTrees(s.tokens, depth+1) {
			return true
		}
	}
	return false
}

// rmReading reads an rm's arguments, tokens[from:to]: whether it recurses,
// the indexes of its operands, and why the reading refuses it. Options are
// read wherever they stand, as GNU rm reads them, up to `--`; an option the
// reading does not know refuses only a recursive rm, whose recursion is then
// what it is unsure of.
func rmReading(tokens []string, from, to int) (rec bool, ops []int, why string) {
	unknownOpt := ""
	ended, maybe := false, false
	for i := from; i < to; i++ {
		a := tokens[i]
		switch {
		case !ended && strings.HasPrefix(a, "-") && strings.Contains(a, unknownText):
			// Options a variable or substitution prints (-r$(...)) may
			// recurse.
			maybe = true
		case !ended && strings.HasPrefix(a, unknownText):
			// A word a variable or substitution opens ($FLAGS) may be
			// options, the recursion among them; as an operand it is not
			// read (treeOperand).
			maybe = true
			ops = append(ops, i)
		case ended || isUnknown(a) || a == "-" || !strings.HasPrefix(a, "-"):
			ops = append(ops, i)
		case a == "--":
			ended = true
		case strings.HasPrefix(a, "--"):
			name, _, _ := strings.Cut(a, "=")
			switch o := rmLongOption(name); o {
			case "--recursive":
				rec = true
			case "":
				if unknownOpt == "" {
					unknownOpt = a
				}
			}
		default:
			for _, c := range a[1:] {
				switch {
				case c == 'r' || c == 'R':
					rec = true
				case strings.ContainsRune(rmShortOptions, c):
				case unknownOpt == "":
					unknownOpt = "-" + string(c)
				}
			}
		}
	}
	rec = rec || maybe
	if rec && unknownOpt != "" {
		return true, nil, "rm's option " + unknownOpt + " is one this reading does not know"
	}
	return rec, ops, ""
}

// rmLongOption is the option of rm's a long spelling names: the exact option,
// the one it is an unambiguous prefix of, or "". A prefix of --recursive reads
// as it however ambiguous, the fail-closed side.
func rmLongOption(name string) string {
	if len(name) > 2 && strings.HasPrefix("--recursive", name) {
		return "--recursive"
	}
	hit := ""
	for _, o := range rmLongOptions {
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

// treeOperand reads operand i of s as the absolute paths it removes, or why
// it cannot be read. An operand a variable or substitution opens is not read
// (none, no refusal); one fixed up to a glob or a variable is every entry
// where it stands that it can match.
func treeOperand(s segment, i int, dir, home string, moved string) ([]string, string) {
	tok := s.tokens[i]
	if tok == "" {
		return nil, "an empty word names no path, which this reading does not prove"
	}
	if strings.HasPrefix(tok, "~") {
		rest := tok[1:]
		switch {
		case rest != "" && rest[0] != '/':
			return nil, tok + " names another account's home, which this reading does not expand"
		case home == "":
			return nil, "the home folder " + tok + " names is not known"
		}
		tok = home + rest
	}
	if strings.HasPrefix(tok, unknownText) {
		return nil, ""
	}
	glob := s.globAt(i)
	patternWhy := "the recursive delete's " + tok + " holds a character the shell may read as a pattern this reading does not match"
	wild := strings.Index(tok, unknownText)
	if glob {
		if g := strings.IndexAny(tok, "*?["); g >= 0 && (wild < 0 || g < wild) {
			wild = g
		}
	}
	resolve := func(p string) (string, string) {
		abs := p
		if !filepath.IsAbs(p) {
			if moved != "" {
				return "", moved + ", so which directory the recursive delete's " + p + " names is not fixed"
			}
			if dir == "" || !filepath.IsAbs(dir) {
				return "", "the directory the command runs in is not known"
			}
			abs = dir + string(filepath.Separator) + p
		}
		// A `..` steps out of where a symbolic link before it leads, as the
		// kernel walks the path, not out of the link's own folder as a
		// lexical clean would (physicalPath). A path whose folder before its
		// last `..` is not there names nothing rm can reach; it is proven as
		// it reads.
		if at, ok := physicalPath(abs); ok {
			return at, ""
		}
		return filepath.Clean(abs), ""
	}
	// A slash at the end (`link/`, `link/.`) makes rm and every find walk
	// through a symbolic link there to where it leads, so the tree removed
	// is the link's target.
	through := func(p string) (string, string) {
		if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			return p, ""
		}
		at, err := filepath.EvalSymlinks(p)
		if err != nil {
			return "", "the recursive delete's " + tok + " walks through a symbolic link whose target could not be read"
		}
		return at, ""
	}
	// walkOn follows the path after a pattern's match m as the kernel walks
	// it: each folder the walk passes through is taken where a symbolic link
	// there leads, and a slash at the end walks through the last one too. A
	// pattern in a folder the walk passes through is refused, since which of
	// its matches are links is not read; one last in the path, which the
	// walk does not pass through, leaves the folder it stands in proven.
	walkOn := func(m, after string) (string, string) {
		trailing := strings.HasSuffix(tok, "/") || strings.HasSuffix(tok, "/.")
		var comps []string
		for _, c := range strings.Split(after, "/") {
			if c != "" && c != "." {
				comps = append(comps, c)
			}
		}
		p := m
		for k, c := range comps {
			var w string
			if p, w = through(p); w != "" {
				return "", w
			}
			if strings.Contains(c, unknownText) || glob && strings.ContainsAny(c, "*?[") || extendedPattern(c, glob) {
				if k < len(comps)-1 || trailing {
					return "", "the recursive delete's " + tok + " holds a pattern in a folder the walk passes through, whose matches this reading does not follow through symbolic links"
				}
				return p, ""
			}
			p = filepath.Join(p, c)
		}
		if trailing {
			return through(p)
		}
		return p, ""
	}
	if wild < 0 {
		p, why := resolve(tok)
		if why != "" {
			return nil, why
		}
		if strings.HasSuffix(tok, "/") || strings.HasSuffix(tok, "/.") {
			if p, why = through(p); why != "" {
				return nil, why
			}
		}
		// A word with no glob the shell matches as written, unless zsh or
		// extglob reads it as a pattern; a path standing there is the one
		// it names either way.
		if extendedPattern(tok, false) {
			if _, err := os.Lstat(p); err != nil {
				return nil, patternWhy
			}
		}
		return []string{p}, ""
	}
	if extendedPattern(tok, glob) {
		return nil, patternWhy
	}
	base, rest := ".", tok
	if slash := strings.LastIndexByte(tok[:wild], '/'); slash >= 0 {
		base, rest = tok[:slash], tok[slash+1:]
		if base == "" {
			base = "/"
		}
	}
	if strings.Contains("/"+rest+"/", "/../") {
		// A match may be a symbolic link, and the .. after it steps out of
		// where the link leads, which no entry here names.
		return nil, "the recursive delete's " + tok + " steps out of a pattern's match with .., which a symbolic link among the matches leads elsewhere"
	}
	comp, _, _ := strings.Cut(rest, "/")
	pattern := treePattern(comp, glob)
	at, why := resolve(base)
	if why != "" {
		return nil, why
	}
	entries, err := os.ReadDir(at)
	switch {
	case os.IsNotExist(err):
		return nil, ""
	case err != nil:
		return nil, "the directory " + base + " the recursive delete's pattern lists could not be read"
	}
	var out []string
	for _, e := range entries {
		ok, err := filepath.Match(pattern, e.Name())
		if err != nil {
			return nil, "the recursive delete's pattern " + comp + " is not one this reading can match"
		}
		if ok {
			if len(out) == maxTreeEntries {
				return nil, "the recursive delete's pattern " + comp + " matches more entries than this reading proves one by one"
			}
			m, why := walkOn(filepath.Join(at, e.Name()), rest[len(comp):])
			if why != "" {
				return nil, why
			}
			out = append(out, m)
		}
	}
	sort.Strings(out)
	return out, ""
}

// treePattern is one component of an operand as a filepath.Match pattern:
// each part a substitution prints matches anything, and the glob's own
// characters are read as the shell reads them only where the word carries an
// unquoted glob; anywhere else they are literal. Each bracket expression is
// read as `?`, any one character: filepath.Match reads neither `[!...]` nor
// `[[:class:]]` as the shell does, and `?` matches at least what any of them
// matches. A pattern's `*` or `?` matching a leading dot, which the shell's
// does not, only widens what is proven.
func treePattern(comp string, glob bool) string {
	var b strings.Builder
	for _, part := range strings.SplitAfter(comp, unknownText) {
		lit, mark := strings.CutSuffix(part, unknownText)
		if glob {
			for j := 0; j < len(lit); j++ {
				switch c := lit[j]; c {
				case '[':
					b.WriteByte('?')
					if end := treeBracketEnd(lit, j); end > j {
						j = end
					}
				case '\\':
					b.WriteString(`\\`)
				default:
					b.WriteByte(c)
				}
			}
		} else {
			for _, c := range lit {
				if strings.ContainsRune("*?[\\", c) {
					b.WriteByte('\\')
				}
				b.WriteRune(c)
			}
		}
		if mark {
			b.WriteByte('*')
		}
	}
	return b.String()
}

// extendedPattern reports whether tok holds, outside a bracket expression of
// a globbed word, a character zsh's extended patterns (^x, x#, a~b, a
// qualifier's parentheses) or ksh's and bash's extglob (@(a|b)) read as
// pattern syntax, which this reading cannot match as the shell does.
func extendedPattern(tok string, glob bool) bool {
	for j := 0; j < len(tok); j++ {
		switch tok[j] {
		case '[':
			if end := treeBracketEnd(tok, j); glob && end > j {
				j = end
			}
		case '~':
			// zsh's a~b excludes; a trailing ~ excludes nothing.
			if j < len(tok)-1 {
				return true
			}
		case '^', '#', '(', ')', '|':
			return true
		}
	}
	return false
}

// treeBracketEnd is the index of the `]` closing the bracket expression that
// opens at lit[open], as the shell reads one: a leading `!` or `^`, then a
// `]` first in the list taken as itself, and `[:class:]`, `[=c=]` and `[.c.]`
// read whole. It is -1 when nothing closes it, and the `[` is then a
// character of its own.
func treeBracketEnd(lit string, open int) int {
	j := open + 1
	if j < len(lit) && (lit[j] == '!' || lit[j] == '^') {
		j++
	}
	if j < len(lit) && lit[j] == ']' {
		j++
	}
	for ; j < len(lit); j++ {
		switch {
		case lit[j] == ']':
			return j
		case lit[j] == '[' && j+1 < len(lit) && strings.IndexByte(":=.", lit[j+1]) >= 0:
			if k := strings.Index(lit[j+2:], string(lit[j+1])+"]"); k >= 0 {
				j += 2 + k + 1
			}
		}
	}
	return -1
}
