package guard

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// A file a `source` or `.` runs runs in the line's own shell, so it can
// change the shell's directory, or define what a later word of the line
// means (an alias, a function, a trap, a search path). The guard reads the
// file where the line fixes it, and judges it by an allow-list: the file
// cannot change the directory only where every command in it is one the
// list names (sourcedTextCanCd). Two rounds of a deny-list of dangerous
// words each missed a mechanism (an alias, a trap, a search path), so any
// word the list does not name leads anywhere.

// sourceCanCd reports whether the file the source at site of s (command k,
// standing in at) runs can change the shell's directory. It can where the
// operand is not fixed; where a relative or searched name is read from a
// place the line does not fix; where a command before it on the line can
// write the file (writesBefore) or set a name its search reads
// (searchNamesSetBefore); where the line defined an alias before it, which
// the file's words are read through; where a file the line sourced earlier
// set PATH;
// and where, under any directory the walk may stand in and in either
// shell's search order, the file the shell would run exists and cannot be
// read in full as a regular file, or its text can (sourcedTextCanCd). Only
// a file that is not there runs nothing.
func (w *lineWalk) sourceCanCd(s segment, site, k int, at dirPlace) bool {
	if w.rc == nil || w.sourcedPath || w.definesAlias || w.searchNamesSetBefore(k) {
		// An alias the line defines, before the source or in a body or a
		// pass that can run before it, is expanded in the file it runs, so
		// a listed command there can stand for a cd.
		return true
	}
	i := sourceIndex(s, site)
	word, ok := fixedToken(s, i)
	if !ok || isUnknown(word) {
		return true
	}
	abs := filepath.IsAbs(word) || strings.HasPrefix(word, "~")
	dirs := []string{""}
	if !abs {
		if !at.fixed || at.anywhere || at.full || len(at.dirs) == 0 {
			return true
		}
		dirs = at.dirs
	}
	// cands is every path the shell may open for the word: those a search
	// looked at and the file it found, with the file a link leads to.
	var cands []string
	for _, d := range dirs {
		if d != "" && !filepath.IsAbs(d) {
			return true
		}
		for _, shell := range []string{shellZsh, shellOther} {
			st := &shellState{vars: map[string]varVal{}, exported: map[string]bool{}, fds: map[int]fdFile{}, shell: shell}
			if d != "" {
				st.dir, st.dirOK = d, true
			}
			p, found, unfixed, blind, _, tried := sourceLookup(w.rc, st, s, site)
			if unfixed || blind {
				return true
			}
			// A path the search passed over because it is not a regular
			// file (a pipe, a device, a directory) may be what the shell
			// opens.
			for _, t := range tried {
				if w.presentNotRegular(t) {
					return true
				}
			}
			cands = append(cands, tried...)
			if !found {
				if strings.Contains(word, "/") || strings.HasPrefix(word, "~") {
					if _, resolved := st.resolveToken(w.rc, s, i); !resolved {
						return true
					}
				}
				continue
			}
			cands = append(cands, p)
			can, real := w.sourcedFileCanCd(p)
			if can {
				return true
			}
			if real != "" {
				cands = append(cands, real)
			}
		}
	}
	// A file the line can write before the source, there or not when the
	// guard looks, is not the file it read.
	return len(cands) == 0 || w.writesBefore(k, cands)
}

// lineDefinesAlias reports whether any command of the line runs alias.
func lineDefinesAlias(segs []segment) bool {
	for _, s := range segs {
		for _, a := range commandSites(s) {
			if strings.ToLower(path.Base(s.tokens[a.idx])) == "alias" {
				return true
			}
		}
	}
	return false
}

// presentNotRegular reports whether p is there and is not a regular file,
// or cannot be looked at: a path that is not there is the only one that
// runs nothing.
func (w *lineWalk) presentNotRegular(p string) bool {
	fi, err := w.rc.files.stat(p, false)
	if err != nil {
		return !errors.Is(err, fs.ErrNotExist)
	}
	return !fi.Mode().IsRegular()
}

// sourcedFileCanCd reads the file at p, which the search found, and reports
// whether running it can change the shell's directory, with the real path
// it read. A file under /dev or /proc, one that is not regular, one the
// budget does not reach or one that cannot be read whole can; a link that
// leads nowhere runs nothing.
func (w *lineWalk) sourcedFileCanCd(p string) (bool, string) {
	if underDevice(p) {
		return true, ""
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return !errors.Is(err, fs.ErrNotExist), ""
	}
	if underDevice(real) || w.presentNotRegular(real) {
		return true, ""
	}
	fr, ok := w.rc.take(real)
	if !ok || fr.tooBig || fr.err != nil {
		return true, ""
	}
	can, setsPath := sourcedTextCanCd(string(fr.data))
	if setsPath {
		w.sourcedPath = true
	}
	return can, real
}

// underDevice reports whether p names a file under /dev or /proc, which
// stand for a stream, not a file the guard can read ahead.
func underDevice(p string) bool {
	c := filepath.Clean(p)
	for _, d := range []string{"/dev", "/proc", "/private/dev"} {
		if c == d || strings.HasPrefix(c, d+"/") {
			return true
		}
	}
	return false
}

// sourcedNames is the names a sourced file may assign, export or unset,
// measured from the files a line sources in practice: python's venv
// activate script (VIRTUAL_ENV, VIRTUAL_ENV_PROMPT, PYTHONHOME, PS1 and the
// _OLD_VIRTUAL_ copies it keeps) and conda's activate.d hooks (the
// _CONDA_BACKUP copies, the CONDA_ names, and the names the hooks set:
// GSETTINGS_SCHEMA_DIR, XML_CATALOG_FILES). Any other name can be one the
// shell reads to move or to run (HOME, CDPATH, NULLCMD, histchars, a
// table of aliases or functions), so a file that sets it can cd: two
// deny-lists of such names each missed one. PATH and path are read apart
// (sourcedPathNames).
var sourcedNames = map[string]bool{
	"VIRTUAL_ENV": true, "VIRTUAL_ENV_PROMPT": true, "PYTHONHOME": true, "PS1": true,
	"GSETTINGS_SCHEMA_DIR": true, "XML_CATALOG_FILES": true,
}

// sourcedNameAllowed reports whether a sourced file may set n: one of
// sourcedNames, or a name of the _OLD_VIRTUAL_, CONDA_ or _CONDA_BACKUP
// families those scripts keep.
func sourcedNameAllowed(n string) bool {
	return sourcedNames[n] || strings.HasPrefix(n, "_OLD_VIRTUAL_") && len(n) > len("_OLD_VIRTUAL_") ||
		strings.HasPrefix(n, "CONDA_") && len(n) > len("CONDA_") ||
		strings.HasSuffix(n, "_CONDA_BACKUP") && len(n) > len("_CONDA_BACKUP")
}

// sourcedPathNames is the one widening of sourcedNames: a virtualenv's
// activate script sets PATH and every one does. A cd is a builtin, which
// PATH does not reach; what PATH changes is the file a later bare-name
// source on the line finds, so a file that sets it makes every later
// source on the line lead anywhere (lineWalk.sourcedPath).
var sourcedPathNames = map[string]bool{"PATH": true, "path": true}

// sourcedBuiltins is the commands a sourced file may run: the structure of
// a test (`[`, test), the builtins that print or return (echo, printf
// without -v, true, false, `:`, return with a number), and those that
// forget the command table (`hash -r`, rehash). The assignment builtins are
// read by sourcedAssignOK, and a function call by its body. `[[` is none of
// them: its operands are read as arithmetic, which can assign.
var sourcedBuiltins = map[string]bool{
	"[": true, "test": true, "echo": true, "printf": true, "true": true, "false": true,
	":": true, "return": true, "rehash": true,
}

// sourcedSubstitution is the programs a sourced file may run beyond
// sourcedBuiltins: the virtualenv activate script's `$(uname)` and
// `$(cygpath …)`, which print a name and write nothing. A program runs in
// a child process, which moves nothing in this shell.
var sourcedSubstitution = map[string]bool{"uname": true, "cygpath": true}

// sourcedReserved is the reserved words of a test, an if or a case that
// stand as a command's first word: they run nothing themselves. A loop's
// do, done, while, until, for and select are none of them.
var sourcedReserved = map[string]bool{"if": true, "then": true, "elif": true, "else": true, "fi": true,
	"case": true, "esac": true, "{": true, "}": true, "!": true}

// sourcedAssigners is the builtins a sourced file may run to set or unset a
// name, with the option letters each may take: none that makes a
// reference, a tie, a function, an autoload or an integer (whose values
// are read as arithmetic, which can assign).
var sourcedAssigners = map[string]string{
	"export": "nx", "unset": "fv", "typeset": "aAglrux", "declare": "aAglrux", "local": "aAlrux",
	"readonly": "aAglrux",
}

// shadowsListed reports whether a function named n stands in for a command
// that moves the shell or one a line or a sourced file is read through:
// cd, pushd, popd, chdir, builtin, command, and every command the
// sourced-file lists allow. A cd so defined moves nothing, so the line's
// later writes land where the shell already stood.
func shadowsListed(n string) bool {
	switch n {
	case "cd", "pushd", "popd", "chdir", "builtin", "command", "hash", "exec", "eval", "source", ".":
		return true
	}
	return sourcedBuiltins[n] || sourcedSubstitution[n] || sourcedAssigners[n] != ""
}

// shadowsBuiltin reports whether s defines a function shadowsListed names
// (by `NAME()`, the function keyword or zsh's functions array), or runs
// disable or enable, which take a builtin's name away from it.
func shadowsBuiltin(s segment) bool {
	for _, n := range s.definesFunction {
		if shadowsListed(n) {
			return true
		}
	}
	if s.arrayOf == "functions" {
		return true
	}
	for _, t := range s.tokens {
		if n, _, _, _, ok := splitAssignment(t); ok && (n == "functions" || n == "dis_builtins") {
			return true
		}
	}
	for _, a := range commandSites(s) {
		switch strings.ToLower(path.Base(s.tokens[a.idx])) {
		case "disable", "enable":
			return true
		}
	}
	return false
}

// lineShadowsFromStart reports whether a command in the line's own shell
// (in no substitution and no `( … )`) can take cd or a builtin the walk
// reads from it (shadowsBuiltin). Such a definition holds for a function's
// body or a loop's pass written before it as well as after, so the walk
// reads every cd on the line so from its start. On a line that defines a
// function, so does a command that can define one where the walk cannot
// read it: a source, an eval or zsh's emulate whose text can cd
// (evalTextCanCd), or a command word the line does not fix (isUnknown),
// since the function's body is walked where it is written and may run
// after it.
func lineShadowsFromStart(segs []segment) bool {
	defines := lineDefinesFunction(segs)
	alias := defines && lineDefinesAlias(segs)
	for _, s := range segs {
		if s.nest != 0 || len(s.shells) != 0 {
			continue
		}
		if shadowsBuiltin(s) {
			return true
		}
		if !defines {
			continue
		}
		for _, a := range arrivalsOf(s) {
			tok := s.tokens[a.idx]
			switch strings.ToLower(path.Base(tok)) {
			case "source", ".":
				// The file can define one; the shell state that places
				// each path is built before any file is read, so every
				// source on such a line counts.
				return true
			case "eval":
				if alias || evalTextCanCd(s, a.idx) {
					return true
				}
			case "emulate":
				if emulateRunsText(s, a.idx) && (alias || evalTextCanCd(s, a.idx)) {
					return true
				}
			}
			if !a.wrapper && isUnknown(tok) {
				return true
			}
		}
	}
	return false
}

// lineDefinesFunction reports whether any command of segs defines a
// function.
func lineDefinesFunction(segs []segment) bool {
	for _, s := range segs {
		if len(s.definesFunction) > 0 || s.definedByParens {
			return true
		}
	}
	return false
}

// lineSetsCdableVars reports whether the line can set zsh's CDABLE_VARS
// (`setopt cdablevars`, `set -o cd_able_vars`, its letter `-T`, the options
// array) or give an option word the line does not fix. Under it a relative
// cd operand that names no directory is read as a parameter's value, as
// `~name` is.
func lineSetsCdableVars(segs []segment) bool {
	fold := func(t string) bool {
		f := strings.ToLower(strings.ReplaceAll(t, "_", ""))
		return f == "cdablevars" || f == "nocdablevars"
	}
	for _, s := range segs {
		if s.arrayOf == "options" {
			return true
		}
		for _, t := range s.tokens {
			if n, _, _, _, ok := splitAssignment(t); ok && n == "options" {
				return true
			}
		}
		for _, a := range commandSites(s) {
			name := strings.ToLower(path.Base(s.tokens[a.idx]))
			if name != "setopt" && name != "unsetopt" && name != "set" {
				continue
			}
			words := s.tokens[a.idx+1:]
			for i, t := range words {
				switch {
				case isUnknown(t) || strings.ContainsRune(t, varMark):
					return true
				case len(t) > 1 && (t[0] == '-' || t[0] == '+') && t != "--":
					if strings.ContainsRune(t[1:], 'T') {
						return true
					}
					if (t[1:] == "o") && i+1 < len(words) && (fold(words[i+1]) || isUnknown(words[i+1]) ||
						strings.ContainsRune(words[i+1], varMark)) {
						return true
					}
				case name != "set" && fold(t):
					return true
				}
			}
		}
	}
	return false
}

// sourcedTextCanCd reports whether text, run by a source in the line's
// shell, can change the shell's directory or what a later word of the line
// means, and whether it sets PATH. It is an allow-list: it cannot only
// where every command in it is a structure of a test, an if or a case, one
// of sourcedBuiltins (or, inside a substitution, sourcedSubstitution), a
// plain assignment, an assignment builtin of names sourcedNameAllowed
// allows (sourcedAssignOK), or a call of a function sourcedFunctions names
// after an unconditional definition at the text's top level earlier in it;
// and every function it defines is one sourcedFunctions names, with a body
// that passes the same rule, since the line after the source can call it. A
// text of plain literal assignments alone (plainAssignmentsOnly) cannot. A
// text that spells a form the reader does not follow (sourcedTextShapes), a
// command of redirections alone (which runs NULLCMD or READNULLCMD), a
// redirection other than to /dev/null or between descriptors, a word the
// text does not fix at a command's place, any other command (alias, trap,
// read, autoload, setopt, emulate, print, let, a loop, a source among them)
// and any form the tokenizer marks unread can. An activate script
// virtualenv or uv writes, as the tool wrote it (stockActivate), cannot, and
// sets PATH.
func sourcedTextCanCd(text string) (can, setsPath bool) {
	if stockActivate(text) {
		// A stock virtualenv or uv activate script, as written: it
		// sets PATH and nothing the shell moves by (sourced_stock.go).
		return false, true
	}
	if sourcedTextShapes(text) {
		return true, false
	}
	segs, err := tokenize(text)
	if err != nil {
		return true, false
	}
	walkSegments(segs)
	if ok, setsPath := dotenvText(text); ok {
		// A `.env` file: every command a plain assignment whose value
		// reads at most a parameter by its bare name. One that sets PATH
		// says so, as a file of the activate scripts' names does.
		return false, setsPath
	}
	// defined is the functions defined so far at the text's top level,
	// outside any if, case, loop or body, which a later call may run;
	// depth is how deep the text stands in those.
	defined := map[string]bool{}
	depth := 0
	for _, s := range segs {
		for _, n := range s.definesFunction {
			if !sourcedFunctions[n] {
				return true, false
			}
		}
		c, p := sourcedSegmentCanCd(s, defined)
		setsPath = setsPath || p
		if c {
			return true, setsPath
		}
		if depth == 0 {
			for _, n := range s.definesFunction {
				defined[n] = true
			}
		}
		if len(s.tokens) > 0 {
			switch s.tokens[0] {
			case "if", "case", "for", "while", "until", "select", "repeat", "foreach", "{", "(":
				depth++
			case "fi", "esac", "done", "}", ")":
				depth--
			}
		}
		if depth < 0 {
			return true, setsPath
		}
	}
	return depth != 0, setsPath
}

// sourcedFunctions is the functions a sourced file may define, measured
// from the files a line sources in practice: python's venv activate script
// defines deactivate, and conda's activate.d hooks define none
// (virtualenv's, which define pydoc too, are read whole by stockActivate). A
// file that defines any other name can stand it for a command the line or
// the file runs (trap, read, alias, emulate, pwd, mktemp), so it can cd.
var sourcedFunctions = map[string]bool{"deactivate": true}

// dotenvText reports whether text is a `.env` file: every command a plain
// assignment (plainAssignmentsOnly) once each bare `$NAME` or `${NAME}` in
// it reads as a literal word. Reading a parameter's value moves nothing;
// sourcedTextShapes has already refused the expansions that assign or read
// arithmetic, and every other one (a substitution, `$((…))`, `$[…]`, an
// operator inside `${…}`, a special parameter) is left as it is written,
// which plainAssignmentsOnly refuses. The literal stands for the
// expansion as `-`, which no name holds, so an expansion in a name (`$N=1`,
// `export $N`) is no assignment. setsPath reports that the file sets a
// name sourcedPathNames holds.
func dotenvText(text string) (ok, setsPath bool) {
	segs, err := tokenize(bareNamesLiteral(text))
	if err != nil {
		return false, false
	}
	walkSegments(segs)
	return plainAssignmentsOnly(segs)
}

// bareNamesLiteral is text with each bare `$NAME` and `${NAME}` written as
// `-` (dotenvText); an escaped `\$` stays as it is, and so does an
// unbraced `$NAME` that zsh reads a subscript or a modifier after
// (modifiedParam: `$X[1]`, `$X:h`, `$X:F:expr:`), whose text can hold
// arithmetic.
func bareNamesLiteral(text string) string {
	nameStart := func(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
	nameByte := func(c byte) bool { return nameStart(c) || c >= '0' && c <= '9' }
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\' && i+1 < len(text):
			b.WriteByte(c)
			b.WriteByte(text[i+1])
			i++
			continue
		case c != '$' || i+1 >= len(text):
			b.WriteByte(c)
			continue
		}
		j := i + 1
		braced := text[j] == '{'
		if braced {
			j++
		}
		if j >= len(text) || !nameStart(text[j]) {
			b.WriteByte(c)
			continue
		}
		k := j
		for k < len(text) && nameByte(text[k]) {
			k++
		}
		if braced {
			if k >= len(text) || text[k] != '}' {
				b.WriteByte(c)
				continue
			}
			k++
		} else if modifiedParam(text, k) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('-')
		i = k - 1
	}
	return b.String()
}

// plainAssignmentsOnly reports whether every command of segs is a plain
// literal assignment, `NAME=literal` or an export of one or of a name,
// with no expansion, subscript or array in it, of names dotenvForbidden
// does not hold, or that sourcedPathNames does (setsPath): the shape of a
// `.env` file, which sets values a program reads and nothing the shell
// moves by.
func plainAssignmentsOnly(segs []segment) (ok, setsPath bool) {
	n := 0
	for _, s := range segs {
		if len(s.tokens) == 0 && len(s.redirects) == 0 && len(s.assignsInText) == 0 &&
			len(s.numbersInText) == 0 && s.arrayOf == "" && s.hostShape == 0 {
			continue
		}
		if len(s.redirects) > 0 || len(s.assignsInText) > 0 || len(s.numbersInText) > 0 || s.arrayOf != "" ||
			s.hostShape != 0 || s.nest != 0 || len(s.definesFunction) > 0 || s.definedByParens ||
			s.functionUnread || s.namesUnread || s.substitutionUnread || s.parenWord || len(s.tokens) == 0 {
			return false, false
		}
		words := s.tokens
		if words[0] == "export" {
			words = words[1:]
			if len(words) == 0 {
				return false, false
			}
		}
		for _, t := range words {
			if isUnknown(t) || strings.ContainsRune(t, varMark) {
				return false, false
			}
			name := t
			if !isName(t) || s.tokens[0] != "export" {
				n, _, appends, subscript, ok := splitAssignment(t)
				if !ok || appends || subscript {
					return false, false
				}
				name = n
			}
			switch {
			case sourcedPathNames[name]:
				setsPath = true
			case dotenvForbidden[name]:
				return false, false
			}
		}
		n++
	}
	return n > 0, setsPath
}

// sourcedTextShapes reports whether text spells a form whose effect the
// reader does not follow, anywhere in it (a comment or a quoted word
// included, so no reading of where the text is code is relied on): zsh's
// `$~` and `${~…}` (a value read as a pattern, whose qualifier can run
// code), a `${(…)…}` flag group (`(P)` assigns the name a value holds), an
// indirect `${!…}`, an expansion that assigns (`${n=…}`, `${n:=…}`,
// `${n::=…}`) or whose subscript holds `=`, and the arithmetic forms
// (`[[`, `((`, `$((`, `$[`), whose operands can assign a name.
func sourcedTextShapes(text string) bool {
	for _, f := range []string{"$~", "${~", "${(", "${!", "[[", "((", "$["} {
		if strings.Contains(text, f) {
			return true
		}
	}
	for i := strings.Index(text, "${"); i >= 0; {
		if expansionShapeUnread(text[i+2:]) {
			return true
		}
		n := strings.Index(text[i+2:], "${")
		if n < 0 {
			break
		}
		i += 2 + n
	}
	// A subscript after a closed expansion (`${${x}[…]}`) is read as
	// arithmetic too.
	for i := strings.Index(text, "}["); i >= 0; {
		if !digitSubscripts(text[i+1:]) {
			return true
		}
		n := strings.Index(text[i+2:], "}[")
		if n < 0 {
			break
		}
		i += 2 + n
	}
	// zsh's `$name[…]` subscripts a parameter without braces.
	for i := 0; i < len(text); i++ {
		if text[i] != '$' {
			continue
		}
		j := i + 1
		for j < len(text) && (text[j] == '_' || text[j] >= 'a' && text[j] <= 'z' || text[j] >= 'A' && text[j] <= 'Z' ||
			j > i+1 && text[j] >= '0' && text[j] <= '9') {
			j++
		}
		if j > i+1 && j < len(text) && text[j] == '[' && !digitSubscripts(text[j:]) {
			return true
		}
	}
	return false
}

// digitSubscripts reports whether t opens with one or more subscripts
// (`[…]`) each holding digits alone: any other is read as arithmetic,
// which can assign a name.
func digitSubscripts(t string) bool {
	for strings.HasPrefix(t, "[") {
		end := strings.IndexByte(t, ']')
		if end < 2 || !isAllDigits([]byte(t[1:end])) {
			return false
		}
		t = t[end+1:]
	}
	return true
}

// expansionShapeUnread reports, for the text after a `${`, whether the
// expansion names its parameter in a form other than a plain name, a
// number or one special character, holds `=` in a subscript, or assigns.
func expansionShapeUnread(t string) bool {
	j := 0
	if j < len(t) && t[j] == '#' && j+1 < len(t) && t[j+1] != '}' {
		j++
	}
	switch {
	case j < len(t) && (t[j] == '_' || t[j] >= 'a' && t[j] <= 'z' || t[j] >= 'A' && t[j] <= 'Z'):
		for j < len(t) && (t[j] == '_' || t[j] >= 'a' && t[j] <= 'z' || t[j] >= 'A' && t[j] <= 'Z' || t[j] >= '0' && t[j] <= '9') {
			j++
		}
	case j < len(t) && t[j] >= '0' && t[j] <= '9':
		for j < len(t) && t[j] >= '0' && t[j] <= '9' {
			j++
		}
	case j < len(t) && strings.IndexByte("@*#?$-", t[j]) >= 0:
		j++
	default:
		return true
	}
	for j < len(t) && t[j] == '[' {
		// A subscript other than digits is read as arithmetic.
		end := strings.IndexByte(t[j:], ']')
		if end < 2 || !isAllDigits([]byte(t[j+1:j+end])) {
			return true
		}
		j += end + 1
	}
	rest := t[j:]
	if strings.HasPrefix(rest, ":") {
		// `${n:-…}`, `${n:+…}` and `${n:?…}` read no arithmetic; an offset
		// (`${n:0}`, `${n: x}`) or a modifier does, or may.
		return len(rest) < 2 || strings.IndexByte("-+?", rest[1]) < 0
	}
	return strings.HasPrefix(rest, "=")
}

// sourcedSegmentCanCd is sourcedTextCanCd for one command of the text.
func sourcedSegmentCanCd(s segment, defined map[string]bool) (can, setsPath bool) {
	if s.functionUnread || s.functionQuoted || s.namesUnread || s.anonymousFunction || s.braceGroup ||
		s.braceOdd || s.heredocUnterminated || s.substitutionUnread || s.qualifierUnfixed ||
		len(s.qualifierCode) > 0 || s.parenWord || s.walkCapped || s.hostShape != 0 {
		return true, false
	}
	if len(s.tokens) == 0 && len(s.redirects) > 0 {
		// A command of redirections alone runs NULLCMD or READNULLCMD,
		// which the line's shell may hold as any command.
		return true, false
	}
	name := func(n string) bool {
		if sourcedPathNames[n] {
			setsPath = true
			return true
		}
		return sourcedNameAllowed(n)
	}
	for _, n := range append(append([]string{}, s.assignsInText...), s.numbersInText...) {
		if !name(n) {
			return true, setsPath
		}
	}
	if s.arrayOf != "" && !name(s.arrayOf) {
		return true, setsPath
	}
	for _, r := range s.redirects {
		if !sourcedRedirectOK(r) {
			return true, setsPath
		}
	}
	if s.casePattern {
		return false, setsPath
	}
	sites := commandSites(s)
	if len(sites) == 0 {
		// A command of assignments alone, a function's `{` or `}`, or a
		// reserved word with nothing after it.
		for _, t := range s.tokens {
			if !sourcedPlainWord(t, name) {
				return true, setsPath
			}
		}
		return false, setsPath
	}
	for _, a := range sites {
		for _, t := range s.tokens[:a.idx] {
			if !sourcedPlainWord(t, name) {
				return true, setsPath
			}
		}
		tok := s.tokens[a.idx]
		switch {
		case isUnknown(tok) || strings.ContainsRune(tok, varMark):
			return true, setsPath
		case s.definedByParens || len(s.definesFunction) > 0:
			// The definition's own name; its body is its own commands.
		case defined[tok]:
			// A call of a function the text defines, whose body is judged
			// where it stands.
		case tok == "return":
			// zsh reads return's operand as arithmetic, which can assign.
			if len(s.tokens) > a.idx+2 || len(s.tokens) == a.idx+2 && !isAllDigits([]byte(s.tokens[a.idx+1])) {
				return true, setsPath
			}
		case sourcedBuiltins[tok]:
			if tok == "printf" && (printfAssigns(s.tokens[a.idx+1:]) || printfReadsNumbers(s.tokens[a.idx+1:])) {
				return true, setsPath
			}
		case tok == "hash":
			if len(s.tokens) != a.idx+2 || s.tokens[a.idx+1] != "-r" {
				return true, setsPath
			}
		case sourcedSubstitution[tok]:
		case sourcedReserved[tok] && a.idx == 0:
		case sourcedAssigners[tok] != "":
			if !sourcedAssignOK(s.tokens[a.idx+1:], sourcedAssigners[tok], name, defined) {
				return true, setsPath
			}
		default:
			if sourcedAssignment(tok, name) {
				continue
			}
			return true, setsPath
		}
	}
	return false, setsPath
}

// sourcedAssignment reports whether t is an assignment of a name name
// allows, with no `=` in a subscript (`x[CDPATH=5]=1` assigns CDPATH too).
func sourcedAssignment(t string, name func(string) bool) bool {
	n, eq, _, subscript, ok := splitAssignment(t)
	if !ok || !name(n) {
		return false
	}
	return !subscript || digitSubscripts(t[len(n):eq])
}

// sourcedPlainWord reports whether t, a word before a command's place or in
// a command with none, is a reserved word or a structure of the text, or an
// assignment of a name name allows.
func sourcedPlainWord(t string, name func(string) bool) bool {
	switch t {
	case "if", "then", "elif", "else", "fi", "case", "esac", "in", "{", "}", "!", ";;", "(", ")", "()":
		return true
	}
	return sourcedAssignment(t, name)
}

// sourcedAssignOK reports whether the words after an assignment builtin set
// or unset only names name allows, with option letters among letters; an
// `unset -f` only functions the text defines.
func sourcedAssignOK(words []string, letters string, name func(string) bool, defined map[string]bool) bool {
	opts, fn := true, false
	for _, t := range words {
		if (isUnknown(t) || strings.ContainsRune(t, varMark)) && !assignedValueOnly(t) {
			return false
		}
		if opts && t == "--" {
			opts = false
			continue
		}
		if opts && len(t) > 1 && (t[0] == '-' || t[0] == '+') {
			for _, c := range t[1:] {
				if !strings.ContainsRune(letters, c) {
					return false
				}
				fn = fn || c == 'f'
			}
			continue
		}
		opts = false
		if fn {
			if !defined[t] {
				return false
			}
			continue
		}
		if isName(t) {
			if !name(t) {
				return false
			}
			continue
		}
		if !sourcedAssignment(t, name) {
			return false
		}
	}
	return true
}

// assignedValueOnly reports whether every mark in t stands after the `=` of
// an assignment with a literal name: a value the text does not fix, given
// to a name it does.
func assignedValueOnly(t string) bool {
	_, eq, _, _, ok := splitAssignment(t)
	return ok && !strings.ContainsRune(t[:eq], varMark) && !isUnknown(t[:eq])
}

// printfReadsNumbers reports whether printf's words can be read as
// arithmetic or set a name: an operand the text does not fix, or a format
// holding any conversion but `%s`, `%b`, `%q` and `%%` with plain flags,
// width and precision. A numeric conversion or a `*` width reads its
// operand as arithmetic in zsh (`%d`, `%ld` or `%*s` of `CDPATH=5`), `%n`
// in any length (`%ln`, `%hhn`) stores the count printed so far in the
// name its operand gives, and zsh reads a conversion letter an escape
// spells (`%\144`).
func printfReadsNumbers(words []string) bool {
	format := true
	for _, t := range words {
		if isUnknown(t) || strings.ContainsRune(t, varMark) {
			return true
		}
		if format && strings.HasPrefix(t, "-") && t != "-" {
			continue
		}
		if format {
			format = false
			for i := 0; i+1 < len(t); i++ {
				if t[i] != '%' {
					continue
				}
				if t[i+1] == '%' {
					i++
					continue
				}
				j := i + 1
				for j < len(t) && strings.IndexByte("-+ #0123456789.'", t[j]) >= 0 {
					j++
				}
				if j >= len(t) || strings.IndexByte("sbq", t[j]) < 0 {
					return true
				}
				i = j
			}
		}
	}
	return false
}

// printfAssigns reports whether printf's words set a variable (`-v NAME`).
func printfAssigns(words []string) bool {
	for _, t := range words {
		if isUnknown(t) || strings.HasPrefix(t, "-v") {
			return true
		}
		if t == "--" || !strings.HasPrefix(t, "-") {
			return false
		}
	}
	return false
}

// sourcedRedirectOK reports whether a redirection in a sourced file writes
// nothing the line can run: one to /dev/null, one between descriptors, or
// one that reads.
func sourcedRedirectOK(r redirect) bool {
	if !r.target.ok {
		return false
	}
	switch {
	case r.target.text == "/dev/null":
		return true
	case strings.HasSuffix(r.op, "&") && (r.target.text == "-" || isAllDigits([]byte(r.target.text))):
		return true
	case r.op == "<":
		return true
	}
	return false
}

// searchNamesSetBefore reports whether a command the line runs before the
// command at k can assign, export or unset a name a source's search reads
// (PATH, path, HOME, FPATH, fpath), or a name the line does not fix.
func (w *lineWalk) searchNamesSetBefore(k int) bool {
	return setsNames(w.segs, w.before(k), searchNames)
}

// searchNames is the names whose value decides which file a source runs.
var searchNames = map[string]bool{"PATH": true, "path": true, "HOME": true, "FPATH": true, "fpath": true}

// cdpathNames is the names whose value a cd searches.
var cdpathNames = map[string]bool{"CDPATH": true, "cdpath": true}

// nameSetters is the commands whose words can assign, export, unset or
// tie a name: the assignment builtins, those that read into a name, a loop
// over one, and the ones that run text (eval, emulate), whose text may
// assign.
var nameSetters = append([]string{"unset", "for", "select", "foreach", "eval", "emulate", "integer", "float"},
	operandAssigners...)

// setsNames reports whether a command of segs that pick takes can assign,
// export or unset one of names, however the line spells it (the tokens are
// read with their quotes and backslashes taken), or a name the line does
// not fix: an assignment word, a word after a command of nameSetters or
// one the line does not fix that holds one of the names, or a value the
// line does not fix, an array or an expansion that assigns.
func setsNames(segs []segment, pick func(int) bool, names map[string]bool) bool {
	return setsNamesBut(segs, pick, names, nil)
}

// setsNamesBut is setsNames with the command sites skip reports passed over.
func setsNamesBut(segs []segment, pick func(int) bool, names map[string]bool, skip func(segment, int) bool) bool {
	for j, s := range segs {
		// The names an expansion or arithmetic assigns are recorded on a
		// segment of their own after the line's last command, with no
		// position, so they count whichever command pick takes.
		for _, n := range append(append([]string{}, s.assignsInText...), s.numbersInText...) {
			if names[n] {
				return true
			}
		}
		if !pick(j) {
			continue
		}
		if names[s.arrayOf] {
			return true
		}
		for _, t := range s.tokens {
			if n, _, _, _, ok := splitAssignment(t); ok && names[n] {
				return true
			}
		}
		for _, a := range commandSites(s) {
			tok := s.tokens[a.idx]
			unfixed := isUnknown(tok) || strings.ContainsRune(tok, varMark)
			if !unfixed && !nameCouldBeAny(tok, nameSetters) || skip != nil && skip(s, a.idx) {
				continue
			}
			words := s.tokens[a.idx+1:]
			switch {
			case unfixed:
			case nameCouldBeAny(tok, []string{"for", "select", "foreach"}):
				// A loop assigns the one name after its keyword.
				words = words[:min(1, len(words))]
			case nameCouldBeAny(tok, []string{"printf", "print"}):
				// printf and print assign only the name after -v.
				words = afterValueOption(words)
			}
			for _, t := range words {
				if (isUnknown(t) || strings.ContainsRune(t, varMark)) && !assignedValueOnly(t) || holdsName(t, names) {
					return true
				}
			}
		}
	}
	return false
}

// afterValueOption is the words of a printf or print from the name its -v
// option gives on, or none where it gives none.
func afterValueOption(words []string) []string {
	for i, t := range words {
		if isUnknown(t) {
			return words[i:]
		}
		if strings.HasPrefix(t, "-") && strings.Contains(t, "v") {
			return words[i:]
		}
		if t == "--" || !strings.HasPrefix(t, "-") {
			return nil
		}
	}
	return nil
}

// holdsName reports whether t holds one of names as a whole word of name
// bytes.
func holdsName(t string, names map[string]bool) bool {
	start := -1
	for i := 0; i <= len(t); i++ {
		nameByte := i < len(t) && (t[i] == '_' || t[i] >= 'a' && t[i] <= 'z' || t[i] >= 'A' && t[i] <= 'Z' || t[i] >= '0' && t[i] <= '9')
		switch {
		case nameByte && start < 0:
			start = i
		case !nameByte && start >= 0:
			if names[t[start:i]] {
				return true
			}
			start = -1
		}
	}
	return false
}

// lineSetsCdpath reports whether the line can set CDPATH or cdpath, however
// it spells the name, or assign a name it does not fix. An eval of one
// command's output alone (evalsOneOutput), on a line that defines no alias,
// is not read as setting it: a CDPATH that output sets to map a relative cd
// into a lab's records is no line written by mistake (dcn-2612111628423022),
// and conda's, pyenv's, direnv's and brew's own set-up is written so.
func lineSetsCdpath(segs []segment) bool {
	alias := lineDefinesAlias(segs)
	return setsNamesBut(segs, func(int) bool { return true }, cdpathNames, func(s segment, site int) bool {
		return !alias && s.tokens[site] == "eval" && evalsOneOutput(s, site)
	})
}

// before is which commands of the line can run before the command at k:
// every one before it, and, where a loop or a function opens at or before
// it, which can run it again after a later one, every other one too.
func (w *lineWalk) before(k int) func(int) bool {
	repeats := false
	for _, s := range w.segs[:min(k+1, len(w.segs))] {
		switch loopWord(s.tokens) {
		case "for", "while", "until", "select", "repeat", "foreach":
			repeats = true
		}
		if len(s.definesFunction) > 0 || s.anonymousFunction || s.functionUnread {
			repeats = true
		}
	}
	return func(j int) bool { return j < k || repeats && j != k }
}

// writesBefore reports whether a command that can run before the command at
// k can write one of files, the file a source runs: a redirection whose
// target can name it, a command whose word the line does not fix, one of
// writesUnnamed (which write files their words do not name: print's -P, an
// archive's members, find's actions, xargs's input), or any other but
// readsOnly with a word that can name it (namesFile). A command that names
// none of them (`git pull`, `npm ci`) writes none of them. A shell whose
// string the command at k comes from, at any depth, is not read as one of
// writesUnnamed when it is that command's whole program (plainStringShell):
// such a shell runs the string once and runs no file before it, so what it
// writes before k is what the string's own commands write, each read here
// as one of the line's. Its redirections are still read, since they open
// their files before the string runs. Any other shell carrying the string
// (one xargs runs, one with an assignment or a startup file, or any on a
// line that can set startupNames before k) is counted as before.
func (w *lineWalk) writesBefore(k int, files []string) bool {
	names := map[string]bool{}
	for _, f := range files {
		for _, c := range strings.Split(filepath.Clean(f), "/") {
			if c != "" {
				names[c] = true
			}
		}
	}
	pick := w.before(k)
	carriers := map[int]bool{}
	// A line that can set a startup file's name before k hands it to the
	// shell that runs the string, which runs it first.
	if k >= 0 && k < len(w.segs) && !setsNames(w.segs, pick, startupNames) {
		for c := w.segs[k].carrier; c > 0 && c <= len(w.segs) && !carriers[c-1]; c = w.segs[c-1].carrier {
			carriers[c-1] = true
		}
	}
	for j, s := range w.segs {
		if !pick(j) {
			continue
		}
		for _, r := range s.redirects {
			if r.op == "<" || r.op == "<&" || strings.HasSuffix(r.op, "&") && r.target.ok && (r.target.text == "-" || isAllDigits([]byte(r.target.text))) {
				continue
			}
			if !r.target.ok {
				if r.target.base == "" || names[r.target.base] {
					return true
				}
				continue
			}
			if r.target.text != "/dev/null" && namesFile(r.target.text, r.target.tilde, names) {
				return true
			}
		}
		for _, a := range commandSites(s) {
			tok := s.tokens[a.idx]
			if isUnknown(tok) || strings.ContainsRune(tok, varMark) {
				return true
			}
			base := strings.ToLower(path.Base(tok))
			if carriers[j] && a.idx == 0 && plainStringShell(s) {
				continue
			}
			if writesUnnamed[base] {
				return true
			}
			if readsOnly[base] {
				continue
			}
			for i := a.idx + 1; i < len(s.tokens); i++ {
				t := s.tokens[i]
				if isUnknown(t) || strings.ContainsRune(t, varMark) || s.globAt(i) || namesFile(t, false, names) {
					return true
				}
			}
		}
	}
	return false
}

// namesFile reports whether the word t can name a file whose path holds one
// of names as a component: its last component, or that of the value after
// an option's `=` or a glued short option, is one of them, a `.`, a `..`, a
// `/` or a home folder.
func namesFile(t string, tilde bool, names map[string]bool) bool {
	cands := []string{t}
	if _, v, ok := strings.Cut(t, "="); ok {
		cands = append(cands, v)
	}
	if len(t) > 2 && t[0] == '-' && t[1] != '-' {
		cands = append(cands, t[2:])
	}
	for _, c := range cands {
		if tilde || strings.HasPrefix(c, "~") {
			return true
		}
		b := path.Base(c)
		if b == "." || b == ".." || b == "/" || names[b] {
			return true
		}
	}
	return false
}

// readsOnly is the commands writesBefore reads as writing no file whatever
// their words: the test, the change of directory, the assignment builtins
// and a few that only print or read.
var readsOnly = map[string]bool{
	"cd": true, "pushd": true, "popd": true, "export": true, "set": true, "setopt": true, "unsetopt": true,
	"true": true, "false": true, ":": true, "echo": true, "test": true, "[": true, "[[": true,
	"unset": true, "shift": true, "pwd": true, "ls": true, "local": true, "typeset": true, "declare": true,
	"readonly": true, "hash": true, "umask": true, "cat": true, "head": true, "tail": true, "grep": true,
	"wc": true, "stat": true, "which": true, "type": true, "whence": true,
	// The reserved words a loop, a test or a group opens or closes with:
	// the commands inside are read on their own.
	"if": true, "then": true, "elif": true, "else": true, "fi": true, "case": true, "esac": true,
	"for": true, "select": true, "foreach": true, "while": true, "until": true, "repeat": true,
	"do": true, "done": true, "{": true, "}": true, "!": true, "time": true,
}

// writesUnnamed is the commands that can write a file their words do not
// name: print (its -P runs a substitution written inside quotes), the
// programs that run text or a shell, the archive and patch readers, find,
// xargs and parallel, and a source (whose file can).
var writesUnnamed = map[string]bool{
	"print": true, "eval": true, "emulate": true, "source": true, ".": true, "sh": true, "bash": true,
	"zsh": true, "dash": true, "ksh": true, "tar": true, "bsdtar": true, "unzip": true, "cpio": true,
	"pax": true, "ar": true, "7z": true, "patch": true, "find": true, "xargs": true, "parallel": true,
}

// stringShells are the shells of writesUnnamed that run a string they are
// handed (`-c`).
var stringShells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true}

// startupNames are the variables that name a file a shell runs before the
// string it is handed: bash's BASH_ENV, sh's and ksh's ENV, and the folder
// zsh reads .zshenv from (ZDOTDIR, or HOME without it).
var startupNames = map[string]bool{"BASH_ENV": true, "ENV": true, "ZDOTDIR": true, "HOME": true}

// plainShellFlags are the option letters plainStringShell lets stand with
// `-c`: errexit, nounset, xtrace, verbose, noexec, and noglob (bash) or
// NO_RCS (zsh). None makes the shell read a startup file or its input.
const plainShellFlags = "euxvnf"

// plainStringShell reports whether s is one of stringShells running the
// string it is handed and nothing first: the segment's own and only
// program, with no assignment or wrapper before it, only plainShellFlags
// before the string (in one or more words, `-c` among them), and after the
// string at most one fixed word, the name it gives $0.
func plainStringShell(s segment) bool {
	sites := arrivalsOf(s)
	t := s.tokens
	if len(sites) != 1 || sites[0].idx != 0 || len(t) < 3 || !stringShells[strings.ToLower(path.Base(t[0]))] {
		return false
	}
	i, c := 1, false
	for ; i < len(t) && len(t[i]) > 1 && t[i][0] == '-'; i++ {
		for _, r := range t[i][1:] {
			switch {
			case r == 'c':
				c = true
			case !strings.ContainsRune(plainShellFlags, r):
				return false
			}
		}
	}
	if !c || i >= len(t) || len(t)-i > 2 {
		return false
	}
	for j := 1; j < len(t); j++ {
		if j != i && (isUnknown(t[j]) || strings.ContainsRune(t[j], varMark) || s.globAt(j)) {
			return false
		}
	}
	return true
}

// cdpathSearched reports whether a reading of the cd c enters a relative
// operand both shells search through CDPATH: one that is not absolute and
// opens with no `.`, `..` or `~` component.
func cdpathSearched(s segment, c cdReadings) bool {
	for _, e := range c.enters {
		if e.i < 0 || e.i >= len(s.tokens) {
			continue
		}
		t := s.tokens[e.i]
		lead, _, _ := strings.Cut(t, "/")
		if t == "" || filepath.IsAbs(t) || lead == "." || lead == ".." || strings.HasPrefix(t, "~") {
			continue
		}
		return true
	}
	return false
}
