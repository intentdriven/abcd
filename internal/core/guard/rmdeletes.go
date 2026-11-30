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
			rec, w := findRemovesTrees(s, site.idx+1)
			if !rec {
				continue
			}
			found = true
			if w != "" {
				return nil, true, w, ""
			}
			if _, under := xargsBefore(s, site.idx); under {
				return nil, true, "xargs hands the find its arguments from its input, which the line does not fix", ""
			}
			for _, t := range s.tokens[site.idx+1:] {
				if t == "-files0-from" {
					return nil, true, "find's -files0-from reads its starting points from a file, which the line does not fix", ""
				}
			}
			m := movedAt(s, site.idx)
			starts, w := treeFindStarts(s, site.idx+1)
			if w != "" {
				return nil, true, w, ""
			}
			if len(starts) == 0 {
				if dir == "" || m != "" {
					if m != "" {
						return nil, true, "the directory the find starts in is not fixed: " + m, movedSettle
					}
					return nil, true, "the directory the find starts in is not fixed", ""
				}
				targets = append(targets, DeleteTarget{Kind: DeleteTree, Dir: dir, Path: dir})
			}
			for _, i := range starts {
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

// findRemovesTrees reports whether a find, its arguments from s.tokens[from],
// runs a recursive rm on what it finds: -exec, -execdir, -ok or -okdir
// naming rm, directly or under wrappers, with the recursion among rm's words
// before the `;` or `+`. why is non-empty when a wrapper it runs rm under
// changes directory or cannot be followed, which leaves what {} names
// unfixed.
func findRemovesTrees(s segment, from int) (bool, string) {
	for i := from; i < len(s.tokens); i++ {
		switch s.tokens[i] {
		case "-exec", "-execdir", "-ok", "-okdir":
		default:
			continue
		}
		end := i + 1
		for end < len(s.tokens) && s.tokens[end] != ";" && s.tokens[end] != "+" {
			end++
		}
		if shellStringRemovesTrees(s.tokens[i+1 : end]) {
			return true, "find's " + s.tokens[i] + " runs a shell string holding a recursive rm, whose operands this reading does not read"
		}
		// A program that takes rm as a word of its own (git rm, echo rm)
		// runs no rm, here as at command position (rmAsWord).
		if prog := commandWord(segment{tokens: s.tokens[i+1 : end]}); prog != "rm" && rmAsWord[prog] {
			continue
		}
		j := i + 1
		for j < end && (isUnknown(s.tokens[j]) || path.Base(s.tokens[j]) != "rm") {
			j++
		}
		if j >= end {
			continue
		}
		rec, ops, _ := rmReading(s.tokens, j+1, end)
		if !rec {
			continue
		}
		for _, o := range ops {
			if s.tokens[o] != "{}" {
				// Only {} is what the find finds, inside the starts the
				// proof reads; any other operand names a path of its own.
				return true, "find's " + s.tokens[i] + " rm names " + s.tokens[o] + ", an operand other than {}, which this reading does not prove"
			}
		}
		if j > i+1 {
			if r := wrapperMoves(segment{tokens: s.tokens[i+1 : end]}, j-i-1); r != "" {
				return true, "find's " + s.tokens[i] + " runs its recursive rm under a wrapper this reading cannot place: " + r
			}
		}
		return true, ""
	}
	return false, ""
}

// shellStringRemovesTrees reports whether words, a command a find's -exec
// runs, run a shell, directly or behind any wrapper (env, sudo, or one the
// reading does not know), given a string that holds a recursive rm: the
// guard does not read such a string as its own command there.
func shellStringRemovesTrees(words []string) bool {
	shell := -1
	for k, w := range words {
		if !isUnknown(w) && execShells[path.Base(w)] {
			shell = k
			break
		}
	}
	if shell < 0 {
		return false
	}
	for _, w := range words[shell+1:] {
		if isUnknown(w) || !strings.Contains(w, "rm") {
			continue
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
		}
	}
	return false
}

// execShells are the shells a find's -exec may hand a string with -c.
var execShells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "mksh": true, "ash": true, "fish": true, "busybox": true}

// treeFindStarts is the starting points of a find whose arguments open at
// s.tokens[from]: its leading options read first, GNU's (-H, -L, -P, -O<n>,
// -D <opts>) and BSD's (-E, -X, -d, -s, -x, alone or together, and -f naming
// a starting point), then each word up to the expression. A leading option
// the reading does not know refuses the find, since what follows it may be
// its value or a starting point.
func treeFindStarts(s segment, from int) ([]int, string) {
	toks := s.tokens
	var starts []int
	i := from
lead:
	for i < len(toks) {
		t := toks[i]
		switch {
		case isUnknown(t) || t == "":
			// An empty word is a starting point; treeOperand refuses it.
			break lead
		case t == "--":
			i++
			break lead
		case t == "-D":
			i += 2
		case strings.HasPrefix(t, "-O") && len(t) > 2:
			i++
		case len(t) >= 2 && t[0] == '-' && strings.Trim(t[1:], "HLPEXdsx") == "":
			i++
		case len(t) >= 2 && t[0] == '-' && strings.HasSuffix(t, "f") && strings.Trim(t[1:len(t)-1], "HLPEXdsx") == "":
			// BSD's -f, alone or ending a cluster (-xf), names the next
			// word a starting point.
			if i+1 < len(toks) {
				starts = append(starts, i+1)
			}
			i += 2
		case strings.HasPrefix(t, "-f"):
			// A glued -f<value>, or an f inside a cluster, reads as BSD's
			// starting point or as a GNU primary (-follow, -fstype) alike.
			return nil, "find's leading " + t + " reads as a starting point glued to -f or as an expression alike"
		case len(t) == 2 && t[0] == '-' && t[1] != '-':
			return nil, "find's option " + t + " is one this reading does not know"
		case len(t) > 2 && t[0] == '-' && t[1] != '-' && strings.Trim(t[1:], "HLPEXdsxf") == "":
			return nil, "find's leading " + t + " reads as a starting point glued to -f or as an expression alike"
		default:
			break lead
		}
	}
	for ; i < len(toks); i++ {
		t := toks[i]
		if !isUnknown(t) && (strings.HasPrefix(t, "-") || t == "(" || t == "!" || t == ")") {
			break
		}
		starts = append(starts, i)
	}
	return starts, ""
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
