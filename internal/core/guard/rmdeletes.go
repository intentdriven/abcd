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

// maxTreeEntries bounds the entries of one directory a glob is matched
// against; past it the line is refused, not read.
const maxTreeEntries = 4096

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
	targets, found, why := treeTargets(v.segs, dir, home)
	if !found {
		return payloadSignal{}, false
	}
	if why != "" {
		return treeDeleteRefusal([]string{why}, []string{
			"Write the recursive delete with each path spelled out, with no directory change before it and no xargs feeding it, so its trees can be proven.",
		}), true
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
// refused whole. A relative operand is read against dir only while nothing
// moves the command elsewhere: a cd, pushd or popd anywhere on the line, or a
// wrapper before the rm or find that changes directory (env -C, sudo -D,
// unshare -w) or that the reading cannot follow (wrapperChdirs).
func treeTargets(segs []segment, dir, home string) (targets []DeleteTarget, found bool, why string) {
	moved := false
	for _, s := range segs {
		for _, w := range s.tokens {
			if w == "cd" || w == "pushd" || w == "popd" {
				moved = true
			}
		}
	}
	movedAt := func(s segment, at int) bool {
		changes, unread := wrapperChdirs(s, at)
		return moved || len(changes) > 0 || unread != ""
	}
	add := func(s segment, i int, moved bool) string {
		paths, why := treeOperand(s, i, dir, home, moved)
		for _, p := range paths {
			targets = append(targets, DeleteTarget{Kind: DeleteTree, Dir: dir, Path: p})
		}
		return why
	}
	for _, s := range segs {
		for _, site := range sitesNamed(s, "rm") {
			if isUnknown(s.tokens[site.idx]) {
				continue
			}
			rec, ops, w := rmReading(s.tokens, site.idx+1, len(s.tokens))
			if !rec {
				continue
			}
			found = true
			if w != "" {
				return nil, true, w
			}
			if _, under := xargsBefore(s, site.idx); under {
				return nil, true, "xargs hands the recursive delete operands its input supplies, which the line does not fix"
			}
			m := movedAt(s, site.idx)
			for _, i := range ops {
				if w := add(s, i, m); w != "" {
					return nil, true, w
				}
			}
		}
		for _, site := range sitesNamed(s, "find") {
			if !findRemovesTrees(s, site.idx+1) {
				continue
			}
			found = true
			m := movedAt(s, site.idx)
			starts := findStarts(s, site.idx+1)
			if len(starts) == 0 {
				if dir == "" || m {
					return nil, true, "the directory the find starts in is not fixed"
				}
				targets = append(targets, DeleteTarget{Kind: DeleteTree, Dir: dir, Path: dir})
			}
			for _, i := range starts {
				if w := add(s, i, m); w != "" {
					return nil, true, w
				}
			}
		}
	}
	return targets, found, ""
}

// findRemovesTrees reports whether a find, its arguments from s.tokens[from],
// runs a recursive rm on what it finds: -exec, -execdir, -ok or -okdir
// naming rm, with the recursion among rm's words before the `;` or `+`.
func findRemovesTrees(s segment, from int) bool {
	for i := from; i < len(s.tokens); i++ {
		switch s.tokens[i] {
		case "-exec", "-execdir", "-ok", "-okdir":
		default:
			continue
		}
		if i+1 >= len(s.tokens) || isUnknown(s.tokens[i+1]) || path.Base(s.tokens[i+1]) != "rm" {
			continue
		}
		end := i + 2
		for end < len(s.tokens) && s.tokens[end] != ";" && s.tokens[end] != "+" {
			end++
		}
		if rec, _, _ := rmReading(s.tokens, i+2, end); rec {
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
	ended := false
	for i := from; i < to; i++ {
		a := tokens[i]
		switch {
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
func treeOperand(s segment, i int, dir, home string, moved bool) ([]string, string) {
	tok := s.tokens[i]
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
	if extendedPattern(tok, glob) {
		return nil, "the recursive delete's " + tok + " holds a character the shell may read as a pattern this reading does not match"
	}
	wild := strings.Index(tok, unknownText)
	if glob {
		if g := strings.IndexAny(tok, "*?["); g >= 0 && (wild < 0 || g < wild) {
			wild = g
		}
	}
	resolve := func(p string) (string, string) {
		abs := p
		if !filepath.IsAbs(p) {
			if moved {
				return "", "the line changes directory, so which directory the recursive delete's " + p + " names is not fixed"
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
		return []string{p}, ""
	}
	base, rest := ".", tok
	if slash := strings.LastIndexByte(tok[:wild], '/'); slash >= 0 {
		base, rest = tok[:slash], tok[slash+1:]
		if base == "" {
			base = "/"
		}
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
	case len(entries) > maxTreeEntries:
		return nil, "the directory " + base + " the recursive delete's pattern lists holds too many entries to prove each"
	}
	var out []string
	for _, e := range entries {
		ok, err := filepath.Match(pattern, e.Name())
		if err != nil {
			return nil, "the recursive delete's pattern " + comp + " is not one this reading can match"
		}
		if ok {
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
		case '^', '#', '~', '(', ')', '|':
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
