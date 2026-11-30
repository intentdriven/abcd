package guard

import (
	"os"
	"path"
	"path/filepath"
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
// ignored files included; a tree holding a worktree or git's own store is
// never safe.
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
		"under it that is not committed, ignored files included; a path holding a worktree or git's own store is " +
		"never proven. " + sig.reason + " Instead: " + sig.successor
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
	movedAt := func(s segment, at int) string {
		if cdOnLine {
			return "the line changes directory with cd, pushd or popd"
		}
		return movedBy(segs, s, at)
	}
	add := func(s segment, i int, moved string) string {
		paths, why := treeOperand(s, i, dir, home, moved)
		if why != "" && moved != "" && strings.HasPrefix(why, moved) {
			settle = movedSettle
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
		finds := sitesNamed(s, "find")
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
			for _, i := range f.starts {
				if w := add(s, i, m); w != "" {
					return nil, true, w, settle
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
				if sites[j] || isUnknown(s.tokens[j]) || path.Base(s.tokens[j]) != "rm" || insideFind(finds, j) {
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
			return path.Base(s.tokens[a.idx])
		}
	}
	return ""
}

// rmAsWord names the programs that take rm as a word of their own, a
// subcommand or an argument they print or search for, not a program they run.
var rmAsWord = map[string]bool{
	"git": true, "echo": true, "printf": true, "grep": true, "egrep": true, "fgrep": true, "rg": true, "ag": true,
	"man": true, "which": true, "whatis": true, "apropos": true, "type": true, "hash": true, "alias": true,
	"history": true, "help": true, "info": true, "tldr": true, "rm": true, "find": true,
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

// findReading is a find's arguments as find itself parses them: its leading
// options, its starting points (indexes into the segment's words), and the
// clauses of its expression that run a command (-exec, -execdir, -ok,
// -okdir). why is non-empty when the reading cannot tell starting points
// from options, or the find reads its starting points from a file.
type findReading struct {
	starts  []int
	clauses []findClause
	why     string
}

// findClause is one command-running clause: its primary at s.tokens[at],
// the command's words s.tokens[at+1:end], and whether a `;` or a `+` straight
// after {} ends it (open is true when nothing does).
type findClause struct {
	at, end int
	open    bool
}

// readFind reads a find whose arguments open at s.tokens[from]. The leading
// options come first: GNU's -H, -L, -P, -O<n> and -D <opts>; BSD's -E, -X,
// -d, -s and -x, alone or together, where an f ending the word names the
// next word a starting point and an f with anything after it (a glued value)
// is refused; `--` ends them, and an empty word or one no line fixes is a
// starting point. The starting points run up to the first word with a dash or
// a `(`, `!` or `)`, and the expression after them is split into clauses.
func readFind(s segment, from int) findReading {
	toks := s.tokens
	var f findReading
	i := from
lead:
	for i < len(toks) {
		t := toks[i]
		switch {
		case isUnknown(t) || t == "" || t[0] != '-' || t == "-":
			break lead
		case t == "--":
			i++
			break lead
		case t == "-D":
			i += 2
			continue
		case strings.HasPrefix(t, "-O") && len(t) > 2:
			i++
			continue
		case t[1] == '-':
			break lead
		}
		run := len(t) - len(strings.TrimLeft(t[1:], "HLPEXdsx")) - 1
		rest := t[1+run:]
		switch {
		case rest == "":
			i++
		case rest == "f":
			if i+1 >= len(toks) {
				f.why = "find's " + t + " names no starting point after it"
				break lead
			}
			f.starts = append(f.starts, i+1)
			i += 2
		case rest[0] == 'f':
			// A value glued to f (-f<path>, -xf<path>), or a primary
			// opening with f (-follow, -fstype) where BSD reads -f.
			f.why = "find's leading " + t + " reads as a starting point glued to -f or as an expression alike"
			break lead
		case len(t) == 2:
			f.why = "find's option " + t + " is one this reading does not know"
			break lead
		default:
			// A primary (-name, -depth): the expression opens here.
			break lead
		}
	}
	if f.why == "" {
		for ; i < len(toks); i++ {
			t := toks[i]
			if !isUnknown(t) && (strings.HasPrefix(t, "-") || t == "(" || t == "!" || t == ")") {
				break
			}
			f.starts = append(f.starts, i)
		}
	} else {
		i = from
	}
	for ; i < len(toks); i++ {
		switch toks[i] {
		case "-files0-from":
			if f.why == "" {
				f.why = "find's -files0-from reads its starting points from a file, which the line does not fix"
			}
			continue
		case "-exec", "-execdir", "-ok", "-okdir":
		default:
			continue
		}
		c := findClause{at: i, end: i + 1}
		for ; c.end < len(toks); c.end++ {
			// find ends a clause at `;`, or at a `+` straight after {}.
			if toks[c.end] == ";" || toks[c.end] == "+" && c.end > i+1 && toks[c.end-1] == "{}" {
				break
			}
		}
		c.open = c.end >= len(toks)
		f.clauses = append(f.clauses, c)
		i = c.end
	}
	return f
}

// findRemovesTrees reports whether any of a find's clauses runs a recursive
// rm on what it finds: -exec, -execdir, -ok or -okdir naming rm, directly or
// under wrappers, with the recursion among rm's words. Every clause is read,
// and why is the first refusal any of them gives: a string (a shell's -c, env
// -S) holding a recursive rm, an rm operand other than {}, a wrapper that
// changes or may change directory, another find's -exec, or a clause nothing
// ends.
func findRemovesTrees(s segment, f findReading) (rec bool, why string) {
	for _, c := range f.clauses {
		r, w := findClauseRemovesTrees(s.tokens, c)
		if r && w == "" && c.open {
			w = "find's " + s.tokens[c.at] + " has no `;` or `{} +` to end it, so this reading cannot tell its rm's words"
		}
		rec = rec || r
		if why == "" {
			why = w
		}
	}
	return rec, why
}

// findClauseRemovesTrees judges one clause of a find (findRemovesTrees).
func findClauseRemovesTrees(toks []string, c findClause) (bool, string) {
	verb, words := toks[c.at], toks[c.at+1:c.end]
	if stringRemovesTrees(words, 0) {
		return true, "find's " + verb + " runs a shell string or an env -S string holding a recursive rm, whose operands this reading does not read"
	}
	cmd := segment{tokens: words}
	prog := commandWord(cmd)
	if prog == "find" {
		for _, w := range words {
			switch w {
			case "-exec", "-execdir", "-ok", "-okdir":
				return true, "find's " + verb + " runs another find whose " + w + " this reading does not follow"
			}
		}
	}
	// A program that takes rm as a word of its own (git rm, echo rm) runs
	// no rm, here as at command position (rmAsWord).
	if prog != "rm" && rmAsWord[prog] {
		return false, ""
	}
	j := 0
	for j < len(words) && (isUnknown(words[j]) || path.Base(words[j]) != "rm") {
		j++
	}
	if j >= len(words) {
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
	if j > 0 {
		if r := wrapperMoves(cmd, j); r != "" {
			return true, "find's " + verb + " runs its recursive rm under a wrapper this reading cannot place: " + r
		}
	}
	return true, ""
}

// stringRemovesTrees reports whether words, a command run with no shell in
// between, hand a string holding a recursive rm to a shell (-c, after the
// shell word, behind any wrapper) or to env -S (--split-string). The guard
// does not read such a string as its own command there. A string that does
// not parse, or an env -S value no line fixes, counts as holding one.
func stringRemovesTrees(words []string, depth int) bool {
	if depth > 4 {
		return true
	}
	for k, w := range words {
		if isUnknown(w) {
			continue
		}
		switch path.Base(w) {
		case "env":
			for m := k + 1; m < len(words); m++ {
				o := words[m]
				val, ok := "", true
				switch {
				case o == "-S" || o == "--split-string":
					if m+1 < len(words) {
						val = words[m+1]
					}
				case strings.HasPrefix(o, "--split-string="):
					val = strings.TrimPrefix(o, "--split-string=")
				case strings.HasPrefix(o, "-S"):
					val = o[2:]
				default:
					ok = false
				}
				if ok && (isUnknown(val) || stringHoldsRecursiveRm(val, depth)) {
					return true
				}
			}
		default:
			if !execShells[path.Base(w)] {
				continue
			}
			for _, v := range words[k+1:] {
				if !isUnknown(v) && stringHoldsRecursiveRm(v, depth) {
					return true
				}
			}
		}
	}
	return false
}

// stringHoldsRecursiveRm reports whether w, read as a shell would read it,
// runs a recursive rm, or hands one on in a string of its own.
func stringHoldsRecursiveRm(w string, depth int) bool {
	if !strings.Contains(w, "rm") {
		return false
	}
	segs, err := tokenize(w)
	if err != nil {
		return true
	}
	for _, s := range segs {
		for k, t := range s.tokens {
			if !isUnknown(t) && path.Base(t) == "rm" {
				if rec, _, _ := rmReading(s.tokens, k+1, len(s.tokens)); rec {
					return true
				}
			}
		}
		if stringRemovesTrees(s.tokens, depth+1) {
			return true
		}
	}
	return false
}

// execShells are the shells a find's -exec may hand a string with -c.
var execShells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "mksh": true, "ash": true, "fish": true, "busybox": true}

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
	if wild < 0 {
		p, why := resolve(tok)
		if why != "" {
			return nil, why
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
			out = append(out, filepath.Join(at, e.Name()))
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
