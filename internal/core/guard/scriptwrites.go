package guard

import (
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// The files a command writes (adr-2610091150447054 decision 6). A script run
// after an earlier segment on the same line writes it, or a directory above
// it, is not the file the guard reads at check time, so the run blocks; a
// write the guard cannot place warns. The writers are an enumeration in the
// sense of adr-42 decision 5 — incomplete by design, extended over time, and
// named in commands/guard.md — beside every redirection, which is read
// whatever the command.

// writesOf is every file s writes in state st: its redirections that open a
// file for writing, and the targets of a listed writer.
func writesOf(rc *readCtx, s segment, st *shellState) []writeTarget {
	return writesIn(rc, s, st, func(int) []*shellState { return []*shellState{st} })
}

// writesAsRun is writesOf with each writer's targets placed where it opens
// them (openedStates).
func writesAsRun(rc *readCtx, s segment, st *shellState) []writeTarget {
	return writesIn(rc, s, st, func(site int) []*shellState { return openedStates(rc, s, st, site) })
}

// writesIn is the redirections' targets in shell, and the targets of each
// listed writer in the states open gives for its site.
func writesIn(rc *readCtx, s segment, shell *shellState, open func(site int) []*shellState) []writeTarget {
	out := redirectWrites(rc, s, shell)
	for _, a := range commandSites(s) {
		for _, st := range open(a.idx) {
			out = append(out, siteTargets(rc, s, st, a)...)
		}
	}
	return out
}

// redirectWrites is every file s's redirections open for writing.
func redirectWrites(rc *readCtx, s segment, st *shellState) []writeTarget {
	var out []writeTarget
	for _, r := range s.redirects {
		switch r.op {
		case "<", "<>":
			continue // read, or opened read-write without a byte changed
		case "<&":
			// A duplicate of an input descriptor, or a redirection error
			// where the word names no descriptor: no file is written.
			continue
		case ">&":
			if t := r.target.text; r.target.ok && (t == "-" || isAllDigits([]byte(t))) {
				continue // a descriptor, not a file
			}
		}
		if !r.target.ok {
			t := unplacedWriteIn(r.target.base, r.target.dirLoose)
			t.word = r.target.raw
			out = append(out, t)
			continue
		}
		out = append(out, writeAt(rc, st, r.target.text, r.target.tilde))
	}
	return out
}

// unplacedWrite is a write the guard does not place: base is its path's last
// component where the line fixes it, else "", a write that can land on any
// name.
func unplacedWrite(base string) writeTarget {
	return writeTarget{base: base, wrote: true}
}

// unplacedWriteIn is unplacedWrite with dirLoose: the component before base
// is not fixed either.
func unplacedWriteIn(base string, dirLoose bool) writeTarget {
	return writeTarget{base: base, dirLoose: dirLoose, wrote: true}
}

// writeAt is a write to word, resolved as the shell opens it. Where the line
// leaves the working directory unknown, a relative word is not placed, and
// is marked as written there (rel), with the name it writes there and the
// directory's identity (cwdName).
func writeAt(rc *readCtx, st *shellState, word string, tilde bool) writeTarget {
	p, ok := st.resolve(rc, word, tilde)
	w := writeTarget{path: p, ok: ok, wrote: true}
	if !ok {
		w.word = word
	}
	if !ok && !tilde && st.relativeUnknown(word) {
		w.rel, w.base = true, filepath.Base(word)
		w.name, w.gen = cwdName(word), st.dirGen
	}
	return w
}

// writerTargets is what the listed writers among s's commands write.
func writerTargets(rc *readCtx, s segment, st *shellState) []writeTarget {
	var out []writeTarget
	for _, a := range commandSites(s) {
		out = append(out, siteTargets(rc, s, st, a)...)
	}
	return out
}

// siteTargets is what the command at a writes, when it is a listed writer.
func siteTargets(rc *readCtx, s segment, st *shellState, a arrival) []writeTarget {
	var out []writeTarget
	tok := s.tokens[a.idx]
	if isUnknown(tok) {
		return nil
	}
	w := writerArgs{rc: rc, s: s, st: st, from: a.idx + 1}
	name := writerName(tok)
	switch name {
	case "tee":
		out = append(out, w.operands(nil, nil)...)
	case "cp", "mv", "install":
		w.s = xargsView(s, a.idx)
		out = append(out, w.copyTarget(name)...)
	case "ln", "link":
		w.s = xargsView(s, a.idx)
		out = append(out, w.lnTarget()...)
	case "cpio":
		out = append(out, w.cpioTargets()...)
	case "pax":
		out = append(out, w.paxTargets()...)
	case "7z", "7za", "7zr", "7zz":
		out = append(out, w.sevenZipTargets()...)
	case "dd":
		for i := w.from; i < len(s.tokens); i++ {
			if strings.HasPrefix(s.tokens[i], "of=") {
				out = append(out, w.valueAt(i, len("of=")))
			}
		}
	case "curl":
		out = append(out, w.curlTargets()...)
	case "wget":
		out = append(out, w.flagValues([]string{"-O", "--output-document"})...)
	case "sed", "gsed":
		w.viewXargs(s, a.idx)
		out = append(out, w.sedTargets()...)
	case "perl":
		w.viewXargs(s, a.idx)
		out = append(out, w.inPlaceScriptTargets("eE", "I", "MmxdDF", perlOptionBytes, true)...)
	case "ruby":
		w.viewXargs(s, a.idx)
		out = append(out, w.inPlaceScriptTargets("e", "ICEr", "FxWT", rubyOptionBytes, false)...)
	case "awk", "gawk":
		w.viewXargs(s, a.idx)
		out = append(out, w.awkInPlaceTargets()...)
	case "sponge":
		out = append(out, w.operands(nil, nil)...)
	case "yq":
		w.viewXargs(s, a.idx)
		out = append(out, w.yqInPlaceTargets()...)
	case "patch":
		out = append(out, w.patchTargets()...)
	case "git":
		out = append(out, w.gitTargets()...)
	case "tar", "bsdtar":
		out = append(out, w.tarTargets()...)
	case "unzip":
		out = append(out, w.unzipTargets()...)
	case "rsync":
		out = append(out, w.rsyncTarget()...)
	case "find":
		out = append(out, findRuns(rc, s, st, a.idx+1)...)
	case "go":
		out = append(out, w.goBuildTarget()...)
	case "sort":
		out = append(out, w.flagValues([]string{"-o", "--output"})...)
	case "ditto":
		idx := w.operandIdx([]string{"--arch", "--bom", "--zlibCompressionLevel"})
		for _, d := range w.lastOf(idx, 2) {
			t := asTreeIn(d)
			t.homeNames = w.fileNames(idx[:len(idx)-1])
			out = append(out, t)
		}
	case "split":
		out = append(out, w.splitTarget()...)
	case "uniq":
		out = append(out, w.secondOf(w.operandIdx([]string{"-f", "-s", "-w", "--skip-fields", "--skip-chars", "--check-chars"}))...)
	}
	return out
}

// gnuPrefixed are the programs Homebrew and other ports install under a g
// prefix beside the system's own: gcp is cp, gmv is mv, gtar is tar.
var gnuPrefixed = []string{"cp", "mv", "ln", "tar", "install", "rm", "rmdir", "touch", "mkdir", "chmod", "chown",
	"chgrp", "truncate", "shred", "dd", "tee", "sort", "split", "uniq", "unlink", "link", "cpio"}

// writerName is the lowercased name of the program at tok, as the write model
// lists it: a version number dropped (perl5.38), the g of a GNU port dropped
// (gcp).
func writerName(tok string) string {
	name := versionedName(strings.ToLower(commandBase(tok)))
	if rest, ok := strings.CutPrefix(name, "g"); ok && containsString(gnuPrefixed, rest) {
		return rest
	}
	return name
}

// rsyncTarget is the destination rsync writes into: the last of two or more
// operands, unless it names another host, which no local check judges.
func (w writerArgs) rsyncTarget() []writeTarget {
	idx := w.operandIdx(rsyncValueFlags)
	if len(idx) < 2 {
		return nil
	}
	last := idx[len(idx)-1]
	if tok, ok := fixedToken(w.s, last); ok && remoteSpec(tok) {
		return nil
	}
	t := asTreeIn(w.at(last))
	t.homeNames = w.rsyncNames(idx[:len(idx)-1])
	return []writeTarget{t}
}

// asTreeIn is d as the directory a tree of names no line fixes lands in: an
// archive unpacked there, or a directory's contents copied into it.
func asTreeIn(d writeTarget) writeTarget {
	d.tree, d.in = true, true
	return d
}

// lastOf is the last operand of idx when there are at least min of them: the
// destination of a copy.
func (w writerArgs) lastOf(idx []int, min int) []writeTarget {
	if len(idx) < min {
		return nil
	}
	return []writeTarget{w.at(idx[len(idx)-1])}
}

// secondOf is the second operand of idx, the output file of a filter that
// takes `input output` (uniq), where there is one; `-` is standard output.
func (w writerArgs) secondOf(idx []int) []writeTarget {
	if len(idx) < 2 || w.s.tokens[idx[1]] == "-" {
		return nil
	}
	return []writeTarget{w.at(idx[1])}
}

// splitTarget is the prefix split writes its pieces under: its second
// operand, else `x` in the directory it runs in. A piece is the prefix with
// a suffix after it, so the prefix is judged as the path written.
func (w writerArgs) splitTarget() []writeTarget {
	idx := w.operandIdx([]string{"-a", "-b", "-C", "-l", "-n", "-p", "-t", "--suffix-length", "--bytes",
		"--line-bytes", "--lines", "--number", "--separator", "--additional-suffix"})
	if len(idx) >= 2 {
		return []writeTarget{w.at(idx[1])}
	}
	return []writeTarget{writeAt(w.rc, w.st, "x", false)}
}

// goBuildTarget is the file or directory `go build -o` writes, in Go's own
// flag spellings: -o or --o, with the value as the next word or after `=`.
func (w writerArgs) goBuildTarget() []writeTarget {
	toks := w.s.tokens
	i := w.from
	for i+1 < len(toks) && toks[i] == "-C" {
		i += 2 // go -C dir: another directory, which the reading places the same way
	}
	if i >= len(toks) || toks[i] != "build" {
		return nil
	}
	var out []writeTarget
	for j := i + 1; j < len(toks); j++ {
		t := toks[j]
		switch {
		case t == "--":
			return out
		case t == "-o" || t == "--o":
			if j+1 < len(toks) {
				out = append(out, w.at(j+1))
			}
			j++
		case strings.HasPrefix(t, "-o="):
			out = append(out, w.valueAt(j, len("-o=")))
		case strings.HasPrefix(t, "--o="):
			out = append(out, w.valueAt(j, len("--o=")))
		}
	}
	return out
}

// findRuns is what the commands a find runs write: each -exec, -execdir,
// -ok or -okdir command, up to its `;` (or a `+` after `{}`), read as a
// command of its own with every `{}` a name the line does not fix, since find
// puts each file it finds there. A command -execdir or -okdir runs runs in
// the found file's directory, which the line does not fix.
func findRuns(rc *readCtx, s segment, st *shellState, from int) []writeTarget {
	var out []writeTarget
	for _, run := range findActions(s, from, false) {
		in := st
		if run.elsewhere {
			in = st.unresolved()
		}
		out = append(out, writerTargets(rc, run.seg, in)...)
	}
	return out
}

// findAction is one command a find runs: its words, with each found path a word no line
// fixes, and whether it runs somewhere the reading does not place.
type findAction struct {
	seg       segment
	elsewhere bool
}

// findActions is what a find whose arguments start at from runs. Between two
// terminators it reads at most maxUnknownSites words no line fixes as an action,
// so its cost is linear in the words. several reads a `{}` as the words it can
// stand for (placeholderWords): every path found, before a `+`, and in a word
// holding a blank, text a shell splits.
func findActions(s segment, from int, several bool) []findAction {
	var out []findAction
	unknown := 0
	for i := from; i < len(s.tokens); i++ {
		action := s.tokens[i]
		if action == ";" {
			unknown = 0
		}
		// An unknown word may be -exec (unknown.go), so what follows it is
		// read as the command find runs, and may be none, so the words after
		// it are read for an action of their own too.
		open := isUnknown(action)
		if action != "-exec" && action != "-execdir" && action != "-ok" && action != "-okdir" && !open {
			continue
		}
		if open {
			if unknown++; unknown > maxUnknownSites {
				continue
			}
		}
		end := i + 1
		for end < len(s.tokens) && s.tokens[end] != ";" && (s.tokens[end] != "+" || s.tokens[end-1] != "{}") {
			end++
		}
		if end > i+1 {
			plus := several && end < len(s.tokens) && s.tokens[end] == "+"
			toks := make([]string, 0, end-i-1)
			globbed := s.globSlice(i+1, end)
			for _, t := range s.tokens[i+1 : end] {
				if !several {
					toks = append(toks, strings.ReplaceAll(t, "{}", unknownText))
					continue
				}
				toks = append(toks, placeholderWords(t, "{}", plus)...)
			}
			if len(toks) != end-i-1 {
				globbed = nil
			}
			out = append(out, findAction{
				seg:       segment{tokens: toks, chain: s.chain, globbed: globbed, read: s.read},
				elsewhere: action == "-execdir" || action == "-okdir" || open,
			})
		}
		if !open {
			i = end
			unknown = 0
		}
	}
	return out
}

// writerArgs reads one writer's arguments, from index from of s.
type writerArgs struct {
	rc   *readCtx
	s    segment
	st   *shellState
	from int
	// fed marks the words an xargs before the command supplies (viewXargs):
	// names it reads from its input, never the command's own options.
	fed []bool
}

// viewXargs sets the words the command at site receives when an xargs runs
// it (xargsView), and marks those xargs supplies.
func (w *writerArgs) viewXargs(s segment, site int) {
	w.s = xargsView(s, site)
	w.fed = make([]bool, len(w.s.tokens))
	for i, t := range w.s.tokens {
		w.fed[i] = i >= len(s.tokens) || t != s.tokens[i]
	}
}

// isFed reports whether word i is one an xargs supplies.
func (w writerArgs) isFed(i int) bool { return i < len(w.fed) && w.fed[i] }

func (w writerArgs) at(i int) writeTarget {
	tok, ok := fixedToken(w.s, i)
	if !ok {
		if i < 0 || i >= len(w.s.tokens) {
			return unplacedWrite("")
		}
		t := unplacedWrite("")
		if !w.s.globAt(i) {
			t = unplacedWriteIn(tokenBase(w.s.tokens[i]), tokenDirLoose(w.s.tokens[i]))
		}
		t.word, t.spelled, t.tmpl = w.s.tokens[i], w.s.spelled[i], valueTemplate(w.s, i)
		return t
	}
	return writeAt(w.rc, w.st, tok, strings.HasPrefix(tok, "~"))
}

// valueAt is the path that token i carries after its first skip bytes.
func (w writerArgs) valueAt(i, skip int) writeTarget {
	tok := w.s.tokens[i]
	if isUnknown(tok) || w.s.globAt(i) || strings.ContainsRune(tok, varMark) {
		t := unplacedWrite("")
		t.word = tok[min(skip, len(tok)):]
		return t
	}
	v := tok[skip:]
	return writeAt(w.rc, w.st, v, strings.HasPrefix(v, "~"))
}

// tokenBase is the last path component of a token the line does not fix,
// where that component is literal: the tokenizer has already removed the
// quotes, and marks a substitution's output or a variable's value in place.
func tokenBase(tok string) string {
	i := strings.LastIndexByte(tok, '/')
	if i < 0 {
		return ""
	}
	rest := tok[i+1:]
	if rest == "" || rest == "." || rest == ".." || isUnknown(rest) || strings.ContainsRune(rest, varMark) {
		return ""
	}
	return rest
}

// tokenDirLoose reports whether the component before tok's last one holds
// a value the line does not fix, or is empty, "." or "..": the token's form
// of literalDirLoose. A token with no slash, or whose slash is its first
// byte, is not.
func tokenDirLoose(tok string) bool {
	i := strings.LastIndexByte(tok, '/')
	if i <= 0 {
		return false
	}
	dir := tok[:i]
	dir = dir[strings.LastIndexByte(dir, '/')+1:]
	return dir == "" || dir == "." || dir == ".." || isUnknown(dir) || strings.ContainsRune(dir, varMark)
}

// operands is the operand indexes after w.from, stepping options; an option
// in valueFlags steps its value too. A `--` ends the options.
func (w writerArgs) operandIdx(valueFlags []string) []int {
	var idx []int
	opts := true
	for i := w.from; i < len(w.s.tokens); i++ {
		t := w.s.tokens[i]
		switch {
		case opts && t == "--":
			opts = false
		case opts && strings.HasPrefix(t, "-") && t != "-":
			if containsString(valueFlags, t) {
				i++
			}
		default:
			idx = append(idx, i)
		}
	}
	return idx
}

func (w writerArgs) operands(valueFlags []string, skip func(int) bool) []writeTarget {
	var out []writeTarget
	for _, i := range w.operandIdx(valueFlags) {
		if skip != nil && skip(i) {
			continue
		}
		out = append(out, w.at(i))
	}
	return out
}

// flagValues is the value of each named option: `-o f`, `-of`, `--output f`,
// `--output=f`. A value of `-` is standard output.
func (w writerArgs) flagValues(flags []string) []writeTarget {
	var out []writeTarget
	toks := w.s.tokens
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		if t == "--" {
			break
		}
		for _, f := range flags {
			switch {
			case t == f && i+1 < len(toks):
				if toks[i+1] != "-" {
					out = append(out, w.at(i+1))
				}
				i++
			case strings.HasPrefix(f, "--") && strings.HasPrefix(t, f+"="):
				out = append(out, w.valueAt(i, len(f)+1))
			case !strings.HasPrefix(f, "--") && strings.HasPrefix(t, f) && len(t) > len(f) && t[len(f):] != "-":
				out = append(out, w.valueAt(i, len(f)))
			}
		}
	}
	return out
}

// dirTarget is the directory a writer writes into: the named option's value,
// else the directory it runs in.
func (w writerArgs) dirTarget(flags []string) writeTarget {
	if vs := w.flagValues(flags); len(vs) > 0 {
		return vs[len(vs)-1]
	}
	ok := w.st.dirOK && w.st.dir != ""
	return writeTarget{path: w.st.dir, ok: ok, rel: !ok, wrote: true}
}

// copyTarget is what cp, mv or install writes: its destination, and the tree
// each source places (sourceLandings). install -d makes every operand a
// directory.
func (w writerArgs) copyTarget(name string) []writeTarget {
	var out []writeTarget
	for _, r := range readOptsEach(w.s, w.from, copySpec(name)) {
		if v, ok := r.last('M', ""); ok && v.ok && name == "install" {
			out = append(out, w.valueOf(v)) // macOS install's metalog
		}
		if name == "install" && r.has('d', "directory") {
			for _, i := range r.operands {
				out = append(out, w.at(i))
			}
			continue
		}
		out = append(out, w.sourceLandings(r, 1)...)
	}
	return out
}

// lnTarget is the link ln makes: the -t value, else the last of two or more
// operands, and with a single operand a link of the target's own name in the
// directory ln runs in (`ln -s /path/s.sh` writes ./s.sh). Each is read as
// sourceLandings reads a copy, since a link to a directory places its tree.
func (w writerArgs) lnTarget() []writeTarget {
	var out []writeTarget
	for _, r := range readOptsEach(w.s, w.from, lnOpts) {
		if _, ok := r.last('t', "target-directory"); len(r.operands) == 1 && !ok {
			i := r.operands[0]
			tok := w.s.tokens[i]
			if isUnknown(tok) || w.s.globAt(i) || strings.ContainsRune(tok, varMark) {
				out = append(out, unplacedWrite(""))
				continue
			}
			t := writeAt(w.rc, w.st, path.Base(tok), false)
			t.tree = t.ok
			out = append(out, t)
			continue
		}
		out = append(out, w.sourceLandings(r, 2)...)
	}
	return out
}

// copyPlan is where a move, copy or link of operands lands: its destination,
// whether each source lands in it under its own name (into), the sources, and
// whether the destination may also take the source's tree as itself (asWell).
// A source lands in the destination when it is a directory: named by -t, one
// of several sources, a directory standing there now (followed through a
// link, as the commands follow it), or spelled with a trailing slash, which on
// a destination that does not exist yet makes it the source's tree instead;
// unless -T says the destination is never one. Otherwise the source takes the
// destination's name. ok is false where there is no destination.
type copyPlan struct {
	dest         writeTarget
	srcs         []int
	into, asWell bool
	ok           bool
}

func (w writerArgs) planCopy(r optRead, operands []int, min int) copyPlan {
	var p copyPlan
	if v, ok := r.last('t', "target-directory"); ok {
		p.dest, p.into, p.srcs = w.valueOf(v), true, operands
	} else {
		if len(operands) < min {
			return p
		}
		last := operands[len(operands)-1]
		p.dest, p.srcs = w.at(last), operands[:len(operands)-1]
		dir := p.dest.ok && isDir(p.dest.path)
		slash := strings.HasSuffix(w.s.tokens[last], "/")
		p.into = len(p.srcs) > 1 || slash || dir
		p.asWell = slash && !dir && len(p.srcs) <= 1
	}
	if r.has('T', "no-target-directory") {
		p.into = false
	}
	p.ok = true
	return p
}

// sourceLandings is what a command that moves, copies or links its sources
// to a destination writes (cp, mv, install, ln), the -t value or else the
// last of at least min operands, under each reading of its operands
// (optRead.readings): the destination, and the tree each source places there
// (copyPlan). A source whose last name is a glob lands under any name it
// matches; one ending in a slash, `.` or a name no line fixes, under any name
// at all, since the copy may be of a directory's contents. An option word no
// line fixes may be -t with its destination glued on, so the destination is
// not placed; an operand no line fixes may be -t, naming the word after it as
// the destination, which is read as a tree of any names landing there.
func (w writerArgs) sourceLandings(r optRead, min int) []writeTarget {
	var out []writeTarget
	for _, operands := range r.readings() {
		p := w.planCopy(r, operands, min)
		if !p.ok {
			continue
		}
		if !p.dest.ok {
			out = append(out, p.dest)
			continue
		}
		dest := p.dest
		if !p.into || p.asWell {
			dest.tree = true
		}
		out = append(out, dest)
		if r.unsure {
			out = append(out, unplacedWrite(""))
		}
		if p.into {
			for _, i := range p.srcs {
				out = append(out, w.landingIn(p.dest, i))
			}
		}
	}
	for _, i := range r.operands {
		if tok := w.s.tokens[i]; (isUnknown(tok) || strings.ContainsRune(tok, varMark)) && i+1 < len(w.s.tokens) {
			if next := w.at(i + 1); next.ok {
				t := asTreeIn(next)
				t.homeNames = []homeName{} // the sources' names are matched on their own landings, above
				out = append(out, t)
			}
		}
	}
	return out
}

// landingIn is the tree source i places in the directory d.
func (w writerArgs) landingIn(d writeTarget, i int) writeTarget {
	tok := w.s.tokens[i]
	land := writeTarget{path: d.path, ok: true, wrote: true, tree: true, in: true}
	if isUnknown(tok) || strings.ContainsRune(tok, varMark) || strings.HasSuffix(tok, "/") {
		land.homeNames = w.landingNames([]int{i})
		return land
	}
	base := path.Base(tok)
	if base == "." || base == ".." || base == "/" {
		return land
	}
	if w.s.globAt(i) {
		land.top = base
		return land
	}
	land.path, land.in = filepath.Join(d.path, base), false
	return land
}

// landingNames is the names the sources at idx can land under in a directory,
// a `*` where a value goes in one, or nil where the line says a source is a
// directory's contents (`.`, `..` or a trailing slash, save mv's, which moves
// the folder itself), which can be any name.
func (w writerArgs) landingNames(idx []int) []homeName {
	names := []homeName{}
	for _, i := range idx {
		tok := w.s.tokens[i]
		if writerName(w.s.tokens[w.from-1]) == "mv" {
			// mv moves the folder itself, slash or no slash.
			tok = strings.TrimRight(tok, "/")
		}
		if strings.HasSuffix(tok, "/") {
			return nil
		}
		name := tok[strings.LastIndexByte(tok, '/')+1:]
		if name == "." || name == ".." {
			return nil
		}
		glob := w.s.globAt(i) && strings.ContainsAny(name, "*?[") && !isUnknown(name) && !strings.ContainsRune(name, varMark)
		names = append(names, homeName{pattern: strings.NewReplacer(unknownText, "*", varText, "*").Replace(name), glob: glob})
	}
	return names
}

// rsyncNames is landingNames for rsync's sources; nil also where rsync keeps
// more of a source's path than its last name (-R, --files-from).
func (w writerArgs) rsyncNames(idx []int) []homeName {
	for _, t := range w.s.tokens[w.from:] {
		if t == "--relative" || strings.HasPrefix(t, "--files-from") || isShortCluster(t) && strings.ContainsRune(t[1:], 'R') {
			return nil
		}
	}
	names := w.landingNames(idx)
	for k := range names {
		if !remoteSpec(w.s.tokens[idx[k]]) {
			continue
		}
		// Another host's file lands under the name after its last / or :,
		// and a path naming none may be a directory's contents.
		if bareModule(w.s.tokens[idx[k]]) {
			return nil
		}
		n := names[k].pattern
		switch n = n[strings.LastIndexByte(n, ':')+1:]; n {
		case "", ".", "..", "~":
			return nil
		}
		names[k].pattern = n
	}
	return names
}

// fileNames is landingNames for a plain copy of regular files by a ditto that
// is the line's one command; nil otherwise, for any name.
func (w writerArgs) fileNames(idx []int) []homeName {
	if w.rc == nil || !w.rc.oneCommand || w.from != 1 {
		return nil
	}
	for i := w.from; i < len(w.s.tokens); i++ {
		if t, ok := fixedToken(w.s, i); !ok || strings.HasPrefix(t, "-") && strings.ContainsRune(t, 'x') {
			return nil
		}
	}
	for _, i := range idx {
		tok, ok := fixedToken(w.s, i)
		if !ok || w.s.globAt(i) {
			return nil
		}
		p, ok := w.st.resolve(w.rc, tok, strings.HasPrefix(tok, "~"))
		if !ok && !w.st.dirOK && w.rc.files.dir != "" && !strings.HasPrefix(tok, "~") {
			p, ok = filepath.Join(w.rc.files.dir, tok), true
		}
		if !ok {
			return nil
		}
		if fi, err := w.rc.files.stat(p, false); err != nil || !fi.Mode().IsRegular() {
			return nil
		}
	}
	return w.landingNames(idx)
}

// bareModule reports whether an rsync daemon source (host::module or
// rsync://host/module) names no path below its module.
func bareModule(tok string) bool {
	if _, rest, ok := strings.Cut(tok, "://"); ok {
		_, below, _ := strings.Cut(rest, "/")
		return !strings.Contains(below, "/")
	}
	rest := tok[strings.LastIndexByte(tok, ']')+1:]
	i := strings.IndexByte(rest, ':')
	return i >= 0 && strings.HasPrefix(rest[i:], "::") && !strings.Contains(rest[i+2:], "/")
}

// isDir reports whether p is a directory now, through any link.
func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// patchTargets is what patch writes: nothing on a dry run (--dry-run, or
// Apple patch's -C and --check); the -o file where one is named; else the
// file its first operand names, which it patches alone; else every file the
// patch names, a tree of names no line fixes in the directory it works in;
// and the reject file (-r) and the backups a prefix (-B, -Y) or a suffix
// holding a slash (-z) names. patch changes to the -d directory before it
// opens any file, so a relative name is read inside it. Its options are read
// as getopt reads them (patchOpts).
func (w writerArgs) patchTargets() []writeTarget {
	r := readOpts(w.s, w.from, patchOpts)
	if r.has('C', "dry-run") || r.has(0, "check") {
		return nil
	}
	dir, under := w.dirTarget(nil), false
	if v, ok := r.last('d', "directory"); ok {
		dir, under = w.valueOf(v), true
	}
	at := func(word string, ok bool) writeTarget {
		tilde := strings.HasPrefix(word, "~")
		switch {
		case !ok:
			return unplacedWrite("")
		case !under || filepath.IsAbs(word) || tilde:
			return writeAt(w.rc, w.st, word, tilde)
		case !dir.ok:
			return unplacedWrite("")
		}
		return writeTarget{path: filepath.Join(dir.path, word), ok: true, wrote: true}
	}
	var out []writeTarget
	if v, ok := r.last('r', "reject-file"); ok {
		out = append(out, at(w.wordOf(v)))
	}
	if v, ok := r.last('B', "prefix"); ok {
		word, fixed := w.wordOf(v)
		t := at(word, fixed)
		if t.ok {
			// each backup is the prefix and the patched file's name
			top := filepath.Base(word) + "*"
			if strings.HasSuffix(word, "/") {
				top = ""
			} else {
				t.path = filepath.Dir(t.path)
			}
			t.tree, t.in, t.top = true, true, top
		}
		out = append(out, t)
	}
	if _, ok := r.last('Y', "basename-prefix"); ok {
		out = append(out, asTreeIn(dir))
	}
	if v, ok := r.last('z', "suffix"); ok {
		if word, fixed := w.wordOf(v); !fixed || strings.Contains(word, "/") {
			out = append(out, asTreeIn(dir))
		}
	}
	switch v, ok := r.last('o', "output"); {
	case ok:
		out = append(out, at(w.wordOf(v)))
	case len(r.operands) > 0:
		out = append(out, at(w.wordOf(optVal{idx: r.operands[0], ok: true})))
	default:
		out = append(out, asTreeIn(dir))
	}
	return out
}

// wordOf is the text of the value v carries, and whether the line fixes it.
func (w writerArgs) wordOf(v optVal) (string, bool) {
	if !v.ok || v.idx >= len(w.s.tokens) {
		return "", false
	}
	tok := w.s.tokens[v.idx]
	if isUnknown(tok) || w.s.globAt(v.idx) || strings.ContainsRune(tok, varMark) {
		return "", false
	}
	return tok[v.skip:], true
}

// curlTargets is curl's -o value, and with -O the last path segment of each
// URL it fetches, in the directory it runs in.
func (w writerArgs) curlTargets() []writeTarget {
	out := w.flagValues([]string{"-o", "--output"})
	toks := w.s.tokens
	remote := false
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		if t == "--remote-name" || t == "--remote-name-all" ||
			(isShortCluster(t) && strings.ContainsRune(t[1:], 'O')) {
			remote = true
		}
	}
	if !remote {
		return out
	}
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		if !strings.Contains(t, "://") {
			continue
		}
		if isUnknown(t) || strings.ContainsRune(t, varMark) {
			out = append(out, unplacedWrite(""))
			continue
		}
		u, err := url.Parse(t)
		if err != nil || path.Base(u.Path) == "/" || path.Base(u.Path) == "." {
			out = append(out, unplacedWrite(""))
			continue
		}
		out = append(out, writeAt(w.rc, w.st, path.Base(u.Path), false))
	}
	return out
}

// inPlaceScriptTargets is the files perl or ruby edits in place: where an
// option carries -i (alone, with a backup suffix glued on, -i.bak, or late
// in a cluster, -pi, -pi.bak), every operand after the script, or every
// operand where an option of scripts (-e) carries the script. -i takes the
// rest of its cluster as the suffix (`-pie` is -p and -i with suffix e); an
// option of scripts or of values takes the rest of its cluster, or the next
// word when it stands last, and an option of glued takes the rest of its
// cluster alone (`-Mstrict`), and an option of number reads the bytes
// number gives it (`-0777`, `-l0`, `-CSD`, and `-0x1ff` where hexZero is
// set) and the cluster goes on after them (`-0777pi` is -0777, -p and -i);
// the first word that is no option ends the options. A word the line does
// not fix among the options can be -i.
func (w writerArgs) inPlaceScriptTargets(scripts, values, glued string, number map[byte]string, hexZero bool) []writeTarget {
	toks := w.s.tokens
	inPlace, scripted, opts := false, false, true
	var idx []int
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		switch {
		case opts && t == "--":
			opts = false
		case opts && (isUnknown(t) || strings.ContainsRune(t, varMark)):
			// A word the line does not fix can be -i, but for a name an
			// xargs supplies, which is an operand.
			inPlace = inPlace || !w.isFed(i)
			idx = append(idx, i)
			opts = false
		case opts && len(t) > 1 && t[0] == '-' && t[1] != '-':
			for k := 1; k < len(t); k++ {
				c := t[k]
				if c == 'i' {
					inPlace = true
					break
				}
				if strings.IndexByte(scripts, c) >= 0 || strings.IndexByte(values, c) >= 0 {
					scripted = scripted || strings.IndexByte(scripts, c) >= 0
					if k == len(t)-1 {
						i++
					}
					break
				}
				if strings.IndexByte(glued, c) >= 0 {
					break
				}
				if set, ok := number[c]; ok {
					if c == '0' && hexZero && k+1 < len(t) && (t[k+1] == 'x' || t[k+1] == 'X') {
						set, k = hexDigits, k+1
					}
					for k+1 < len(t) && strings.IndexByte(set, t[k+1]) >= 0 {
						k++
					}
				}
			}
		case opts && strings.HasPrefix(t, "--"):
		default:
			idx = append(idx, i)
			opts = false
		}
	}
	if !inPlace {
		return nil
	}
	if !scripted && len(idx) > 0 {
		idx = idx[1:]
	}
	var out []writeTarget
	for _, i := range idx {
		out = append(out, w.at(i))
	}
	return out
}

// awkInPlaceTargets is the files gawk edits in place where its inplace
// extension is loaded (`-i inplace`, `-iinplace`, `--include=inplace`, or a
// library the line does not fix): every operand after the program, or
// every operand where -f, -e or --source carries the program, but an
// assignment (`n=1`).
func (w writerArgs) awkInPlaceTargets() []writeTarget {
	toks := w.s.tokens
	inPlace, scripted, opts := false, false, true
	lib := func(v string) bool {
		return isUnknown(v) || strings.ContainsRune(v, varMark) || strings.TrimSuffix(path.Base(v), ".awk") == "inplace"
	}
	var idx []int
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		switch {
		case opts && t == "--":
			opts = false
		case opts && (t == "-i" || t == "--include" || t == "-l" || t == "--load"):
			if i+1 < len(toks) && lib(toks[i+1]) {
				inPlace = true
			}
			i++
		case opts && strings.HasPrefix(t, "--") && strings.Contains(t, "=") && gawkLibOption(t[:strings.IndexByte(t, '=')]):
			inPlace = inPlace || lib(t[strings.IndexByte(t, '=')+1:])
		case opts && strings.HasPrefix(t, "--") && gawkLibOption(t):
			if i+1 < len(toks) && lib(toks[i+1]) {
				inPlace = true
			}
			i++
		case opts && len(t) > 2 && (strings.HasPrefix(t, "-i") || strings.HasPrefix(t, "-l")):
			inPlace = inPlace || lib(t[2:])
		case opts && (t == "-f" || t == "--file" || t == "-e" || t == "--source"):
			scripted = true
			i++
		case opts && (strings.HasPrefix(t, "-f") || strings.HasPrefix(t, "--file=") || strings.HasPrefix(t, "-e") || strings.HasPrefix(t, "--source=")):
			scripted = true
		case opts && (t == "-v" || t == "-F" || t == "--assign" || t == "--field-separator"):
			i++
		case opts && strings.HasPrefix(t, "-") && t != "-":
		default:
			opts = false
			idx = append(idx, i)
		}
	}
	if !inPlace {
		return nil
	}
	if !scripted && len(idx) > 0 {
		idx = idx[1:]
	}
	var out []writeTarget
	for _, i := range idx {
		if t := toks[i]; !isUnknown(t) && !strings.ContainsRune(t, varMark) && awkAssignment(t) {
			continue
		}
		out = append(out, w.at(i))
	}
	return out
}

// perlOptionBytes and rubyOptionBytes are, for each option that takes a
// number or a list glued on and lets its cluster go on after it, the bytes
// that number reads: perl's -0 (octal, or x and hex digits), -l (octal) and
// -C (digits, or the letters of its layer list), and ruby's -0 (octal).
var (
	perlOptionBytes = map[byte]string{'0': "01234567", 'l': "01234567", 'C': "0123456789IOEioeSDALa"}
	rubyOptionBytes = map[byte]string{'0': "01234567"}
)

// hexDigits is the bytes perl's -0x reads after the x.
const hexDigits = "0123456789abcdefABCDEF"

// versionedName is a command's base name with the version an installed
// interpreter carries taken off (`perl5.30`, `ruby3.2` read as perl and
// ruby), and any other name as given.
func versionedName(name string) string {
	for _, base := range []string{"perl", "ruby"} {
		rest, ok := strings.CutPrefix(name, base)
		if ok && rest != "" && strings.Trim(rest, "0123456789.") == "" {
			return base
		}
	}
	return name
}

// gawkLibOption reports whether a gawk long option's name is --include or
// --load, or an abbreviation of one gawk accepts: `--i` is --include's
// alone, and --load needs `--lo`, as `--l` is --lint's too.
func gawkLibOption(name string) bool {
	return len(name) >= len("--i") && strings.HasPrefix("--include", name) ||
		len(name) >= len("--lo") && strings.HasPrefix("--load", name)
}

// yqInPlaceTargets is the files yq writes back where -i, --inplace or
// --in-place (the Python yq's spelling) is given (alone or in a cluster,
// `-iP`): every operand after the expression, or every operand where
// --expression or --from-file carries it. A word the line does not fix is
// read as an operand.
func (w writerArgs) yqInPlaceTargets() []writeTarget {
	toks := w.s.tokens
	inPlace, scripted, opts := false, false, true
	values := []string{"-o", "--output-format", "-p", "--input-format", "-I", "--indent", "--expression", "--from-file", "--front-matter", "-s", "--split-exp", "--lua-prefix", "--lua-suffix", "--properties-separator", "--xml-attribute-prefix", "--xml-content-name"}
	var idx []int
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		name := t
		if eq := strings.IndexByte(t, '='); eq >= 0 && strings.HasPrefix(t, "-") {
			name = t[:eq]
		}
		switch {
		case opts && t == "--":
			opts = false
		case opts && (isUnknown(t) || strings.ContainsRune(t, varMark)):
			// A word the line does not fix is read as an operand: the
			// expression yq is most often given in a value.
			idx = append(idx, i)
		case opts && (name == "--inplace" || name == "--in-place" || name == "-i"):
			inPlace = true
		case opts && (name == "--expression" || name == "--from-file"):
			scripted = true
			if name == t {
				i++
			}
		case opts && slices.Contains(values, name):
			if name == t {
				i++
			}
		case opts && len(t) > 1 && t[0] == '-' && t[1] != '-':
			for k := 1; k < len(t); k++ {
				if t[k] == 'i' {
					inPlace = true
				}
				if strings.IndexByte("opIs", t[k]) >= 0 {
					if k == len(t)-1 {
						i++
					}
					break
				}
			}
		case opts && strings.HasPrefix(t, "--"):
		default:
			idx = append(idx, i)
		}
	}
	if !inPlace {
		return nil
	}
	if !scripted && len(idx) > 0 {
		idx = idx[1:]
	}
	var out []writeTarget
	for _, i := range idx {
		out = append(out, w.at(i))
	}
	return out
}

// awkAssignment reports whether an awk operand is an assignment (`n=1`),
// which awk sets rather than reads as a file.
func awkAssignment(t string) bool {
	eq := strings.IndexByte(t, '=')
	if eq <= 0 || !isNameStart(t[0]) {
		return false
	}
	for i := 1; i < eq; i++ {
		if !isNameByte(t[i]) {
			return false
		}
	}
	return true
}

// sedTargets is the files `sed -i` edits in place: every operand after the
// script, or every operand when -e or -f carries the script.
func (w writerArgs) sedTargets() []writeTarget {
	toks := w.s.tokens
	inPlace, scripted := false, false
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t == "--":
			i = len(toks)
		case strings.HasPrefix(t, "-i") || strings.HasPrefix(t, "-I") || strings.HasPrefix(t, "--in-place") ||
			(isShortCluster(t) && (strings.ContainsAny(t[1:], "iI"))):
			// -i with its backup suffix glued on (-i.bak) edits in place too.
			inPlace = true
		case t == "-e" || t == "-f" || strings.HasPrefix(t, "--expression") || strings.HasPrefix(t, "--file"):
			scripted = true
		}
	}
	if !inPlace {
		return nil
	}
	idx := w.operandIdx([]string{"-e", "-f", "--expression", "--file", "-l"})
	if len(idx) > 0 && toks[idx[0]] == "" && idx[0] > w.from && (toks[idx[0]-1] == "-i" || toks[idx[0]-1] == "-I") {
		// BSD sed's `-i ''`: the empty word is the backup suffix, no file.
		// GNU sed reads it as the script instead, an empty one, which
		// leaves every file it names as it was.
		idx = idx[1:]
	}
	if !scripted && len(idx) > 0 {
		idx = idx[1:]
	}
	var out []writeTarget
	for _, i := range idx {
		out = append(out, w.at(i))
	}
	return out
}
