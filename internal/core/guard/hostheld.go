package guard

import (
	"path"
	"strings"
)

// hostheld.go refuses, in a session nobody attends, a command whose text the
// host cannot read with certainty (iss-2612011407194598). The host stops to
// ask a person whenever it cannot be sure it reads a command the way the shell
// will, since it then cannot rule out a dangerous removal, and permission
// bypass does not waive that question. A person at the terminal answers it in
// seconds; in a sub-agent, or while the person is away, nobody does, and five
// such questions held unattended runs for three to ten hours each between
// 26 Nov and 14 Dec 2026. abcd's guard had warned on one of them and allowed
// another, so nothing told the agent to rewrite the command.
//
// The shapes are read from the command's text, as the host reads it, and not
// from what the shell would do: a `$(` in single-quoted prose runs nothing, yet
// it is what the host could not read. The shapes, each the one a held command
// showed:
//
//   - a `sh -c` or `bash -c` string the host cannot read whole: one holding a
//     substitution, a `${…}` expansion, a here-document or here-string, a value
//     the outer shell expands into it, or any shape below, whether the shell
//     is named by the command, by `$SHELL`, after a wrapper (env, nice,
//     timeout, xargs) or after find's `-exec`; and an `eval` of a string
//     holding a shape. ssh's remote command and git's `rebase -x` are not
//     read;
//   - an assignment to IFS, which changes how every later word splits (one in
//     front of `read`, `mapfile` or `readarray` splits only what they read and
//     is left alone);
//   - a delete (`rm`, `rmdir`, `unlink`, `shred`, `find -delete` or
//     `find -exec rm`) of a path built from a variable or a substitution, or on
//     a line that holds a substitution;
//   - a here-document, or a printf or echo, whose text holds `$(`, `$${` or a
//     backtick and that writes a file or feeds an interpreter (python3 -, a
//     shell, make -f -), and a here-document holding a backslash that feeds an
//     interpreter, the python3 one held on 3 Dec. A redirection on a brace
//     group or subshell counts for every command inside it;
//   - a double-quoted word holding `$$` followed by `{`, the read-only
//     `git grep -F` held on 14 Dec;
//   - a here-document inside a substitution whose delimiter line goes on to
//     a `)`, which shells do not all read alike.
//
// The reading knows a here-document inside a substitution, whose body it
// passes over up to its delimiter (`--body "$(cat <<'EOF' … EOF)"`); a
// here-string, `<<<`, which opens none; and arithmetic, `(( … ))` or
// `$(( … ))`, whose `<<` is a shift and whose substitutions run. Only a quoted
// delimiter makes a here-document's body data: an unquoted one's body
// expands, and a substitution in it is read for the shapes too.
//
// Check never reads these: the hook asks HostHeld only for a session it finds
// unattended, so an attended session keeps the verdict it had. A shape found
// is a block whose reason names the plain form: write the file with the editor
// tool, run the steps as separate plain commands, keep `$(` out of quoted
// prose.

// hostHeldEntryID is the reserved id the refusal is reported under. No
// registry entry may claim it.
const hostHeldEntryID = "host-held-shape"

const familyHostHeld = "command the host holds for a person"

// The shapes HostHeld refuses, by key.
const (
	heldShellString = "shell-string"
	heldIFS         = "ifs-set"
	heldDelete      = "delete-unfixed"
	heldBody        = "expanding-body"
	heldDocParen    = "doc-paren"
	heldPidBrace    = "pid-brace"
)

// hostHeldShape is one shape: its key, what it is, and the plain form to run
// in its place.
type hostHeldShape struct {
	id, name, plain string
}

var hostHeldShapes = map[string]hostHeldShape{
	heldShellString: {heldShellString,
		"a `sh -c` or `bash -c` string the host cannot read whole (it holds a substitution, a `${…}` expansion, a here-document, " +
			"a value the outer shell puts into it, or another of these shapes), or an `eval` of a string holding one of these shapes",
		"run the string's steps as separate plain commands, one per call, or write them to a script file with the editor tool " +
			"and run it with `bash <file>`"},
	heldIFS: {heldIFS,
		"an assignment to IFS, which changes how the shell splits every word after it",
		"leave IFS as it is and run the steps as separate plain commands, or write them to a script file with the editor tool " +
			"and run it with `bash <file>`"},
	heldDelete: {heldDelete,
		"a delete (`rm`, `rmdir`, `unlink`, `shred` or `find -delete`) of a path built from a variable or a substitution, " +
			"or on a line that holds a substitution",
		"run the delete as its own plain command naming each path in full, with no variable and no `$(…)` on its line, " +
			"and run the steps around it as separate plain commands"},
	heldBody: {heldBody,
		"a here-document, printf or echo whose text holds `$(`, `$${` or a backtick (or, fed to an interpreter, a backslash) " +
			"and that writes a file or feeds an interpreter",
		"write the file with the editor tool, then run the steps as separate plain commands"},
	heldDocParen: {heldDocParen,
		"a here-document inside a substitution whose delimiter line goes on to a `)`, which shells do not all read the same way",
		"end the here-document with its delimiter alone on its line and put the `)` on the next line, " +
			"or run the steps as separate plain commands"},
	heldPidBrace: {heldPidBrace,
		"a double-quoted word holding `$$` followed by `{`, which the host cannot be sure the shell reads as the process id and a brace",
		"put the text in single quotes, where the shell expands nothing, or search for it with the editor's search tool, " +
			"and run the steps as separate plain commands"},
}

// hostHeldWhy is the reason every shape shares, after the shape is named.
const hostHeldWhy = "This session is unattended (a sub-agent's call, or the person is away), and the host stops to ask a person " +
	"whenever it cannot be sure it reads a command the way the shell will, since it cannot then rule out a dangerous removal; " +
	"permission bypass does not waive that question, so the command would wait for hours on a question nobody answers."

// hostHeldTail is the plain form every shape shares, after its own.
const hostHeldTail = "Write any file with the editor tool, never through a here-document or printf in a shell command, " +
	"and keep `$(`, `$${` and backticks out of quoted prose, commit messages and here-document bodies."

// HostHeld is the block an unattended session's command gets when its text
// holds a shape the host holds for a person, and false when it holds none.
// It reads only the text: no registry, no file, no process.
func HostHeld(command string) (Decision, bool) {
	sh, ok := hostHeldShapeOf(command)
	if !ok {
		return Decision{}, false
	}
	sig := payloadSignal{
		id:        hostHeldEntryID,
		verdict:   VerdictBlock,
		family:    familyHostHeld,
		reason:    "This command holds " + sh.name + ". " + hostHeldWhy,
		successor: strings.ToUpper(sh.plain[:1]) + sh.plain[1:] + ". " + hostHeldTail,
	}
	return syntheticDecision(VerdictBlock, sig, []string{hostHeldEntryID}), true
}

// WithHostHeld is dec, the verdict a command got, held to the bar of a session
// nobody attends once HostHeld found held for it: a block of the registry's
// keeps its own reason and adds the held shape's after it, and any other
// verdict becomes the held block, keeping dec's diagnostics and matches. The
// result is never passed by a person's one-shot allow: nobody is there.
func WithHostHeld(dec, held Decision) Decision {
	out := held
	if dec.Verdict == VerdictBlock {
		out = dec
		out.Message = dec.Message + "\n" + held.Message
	}
	out.Matches = append([]string{hostHeldEntryID}, dec.Matches...)
	out.Diagnostics = dec.Diagnostics
	out.AllowableOnce = false
	return out
}

// hostHeldShapeOf is the first shape command holds, in the order the shapes
// are listed above.
func hostHeldShapeOf(command string) (hostHeldShape, bool) {
	id := heldShapeIn(command, 0)
	if id == "" {
		return hostHeldShape{}, false
	}
	return hostHeldShapes[id], true
}

// maxHeldDepth bounds how many strings deep heldShapeIn reads: a `bash -c`
// string, a substitution's text.
const maxHeldDepth = 2

// heldShapeIn is the key of the first shape text holds, "" for none. depth is
// how many strings deep text sits.
func heldShapeIn(text string, depth int) string {
	sc := heldScan(text)
	order := []string{heldDocParen, heldShellString, heldIFS, heldDelete, heldBody, heldPidBrace}
	found := map[string]bool{heldDocParen: sc.docParen, heldPidBrace: sc.pidBrace}
	lineSubst := map[int]bool{}
	for _, c := range sc.cmds {
		for _, w := range c.words {
			if w.subst {
				lineSubst[c.line] = true
			}
		}
	}
	for _, c := range sc.cmds {
		name := heldCommandName(c.words)
		if heldStringUnread(c.words, name, depth) {
			found[heldShellString] = true
		}
		if heldSetsIFS(c.words, name) {
			found[heldIFS] = true
		}
		if heldDeletes(c.words, name) && (lineSubst[c.line] || heldWordsUnfixed(c.words[name+1:])) {
			found[heldDelete] = true
		}
	}
	if heldBodyFound(sc.cmds) {
		found[heldBody] = true
	}
	if depth < maxHeldDepth {
		for _, inner := range sc.substs {
			if id := heldShapeIn(inner, depth+1); id == heldIFS || id == heldDelete || id == heldDocParen || id == heldPidBrace {
				found[id] = true
			}
		}
	}
	for _, id := range order {
		if found[id] {
			return id
		}
	}
	return ""
}

// heldWord is one shell word as heldScan reads it.
type heldWord struct {
	// raw is the word as the line writes it, quotes included; value is the
	// word with its quotes taken off, a substitution's text kept as written.
	raw, value string
	// op is the redirection operator the word is, when it is one.
	op string
	// dollar records a `$` the shell expands (outside single quotes), subst a
	// `$(…)`, `<(…)` or backtick it runs.
	dollar, subst bool
}

// heldCmd is one simple command: its words, the here-document bodies it
// reads, the line its first word stands on, and the pipeline it belongs to.
type heldCmd struct {
	words []heldWord
	docs  []string
	line  int
	pipe  int
	// groupWrites records a command inside a brace group or subshell whose
	// redirection writes a file.
	groupWrites bool
}

// heldScanResult is heldScan's reading: the commands, and the text of every
// substitution in them.
type heldScanResult struct {
	cmds   []heldCmd
	substs []string
	// docParen records a here-document delimiter line inside a substitution
	// that goes on to a `)`; pidBrace a double-quoted `$$` followed by `{`.
	docParen, pidBrace bool
}

// heldScan splits text into commands and words, as the host reads a command's
// text: quotes, substitutions, redirections and here-documents. It is a
// reading for the shapes alone, linear in the text, and never fails: an
// unterminated quote or substitution runs to the end of the text.
func heldScan(text string) heldScanResult {
	var res heldScanResult
	var cur heldCmd
	var w heldWord
	var raw, val strings.Builder
	inWord := false
	line, pipe := 0, 0
	type pending struct {
		cmd           int
		delim         string
		strip, quoted bool
	}
	var docs []pending
	// groups holds the index of the first command of each brace group or
	// subshell still open; closed, each one closed, with the command after
	// it, which carries the group's redirections.
	var groups []int
	var closed []heldGroup

	endWord := func() {
		if !inWord {
			return
		}
		w.raw, w.value = raw.String(), val.String()
		switch {
		case w.raw == "{" && len(cur.words) == 0:
			groups = append(groups, len(res.cmds))
		case w.raw == "}" && len(cur.words) == 0 && len(groups) > 0:
			closed = append(closed, heldGroup{start: groups[len(groups)-1], closer: len(res.cmds)})
			groups = groups[:len(groups)-1]
		}
		if n := len(cur.words); n > 0 && (cur.words[n-1].op == "<<" || cur.words[n-1].op == "<<-") {
			docs = append(docs, pending{cmd: len(res.cmds), delim: w.value, strip: cur.words[n-1].op == "<<-",
				quoted: strings.ContainsAny(w.raw, "'\"\\")})
		}
		cur.words = append(cur.words, w)
		w = heldWord{}
		raw.Reset()
		val.Reset()
		inWord = false
	}
	endCmd := func(newPipe bool) {
		endWord()
		if len(cur.words) > 0 {
			cur.line, cur.pipe = line, pipe
			res.cmds = append(res.cmds, cur)
		}
		cur = heldCmd{}
		if newPipe {
			pipe++
		}
	}
	// bodySubsts records the substitutions in a here-document body whose
	// delimiter is unquoted, which the shell expands and runs: only a quoted
	// delimiter makes a body data.
	bodySubsts := func(body string) {
		for k := 0; k < len(body); k++ {
			switch {
			case body[k] == '\\':
				k++
			case body[k] == '`' || body[k] == '$' && k+1 < len(body) && body[k+1] == '(':
				e, inner, runs, paren := heldSubstEnd(body, k)
				res.docParen = res.docParen || paren
				if runs {
					res.substs = append(res.substs, inner)
				} else if body[k] == '$' {
					_, substs, _, _ := heldArithEnd(body, k+1)
					res.substs = append(res.substs, substs...)
				}
				k = e - 1
			}
		}
	}
	// readDocs reads the bodies of the here-documents opened on the line
	// that ends at text[i], and is the index of the last byte they took.
	readDocs := func(i int) int {
		pos := i + 1
		for _, d := range docs {
			var body strings.Builder
			for pos < len(text) {
				nl := strings.IndexByte(text[pos:], '\n')
				end := len(text)
				if nl >= 0 {
					end = pos + nl
				}
				l := text[pos:end]
				pos = end + 1
				check := l
				if d.strip {
					check = strings.TrimLeft(l, "\t")
				}
				if check == d.delim {
					break
				}
				body.WriteString(l)
				body.WriteByte('\n')
			}
			if d.cmd < len(res.cmds) {
				res.cmds[d.cmd].docs = append(res.cmds[d.cmd].docs, body.String())
			}
			if !d.quoted {
				bodySubsts(body.String())
			}
		}
		docs = nil
		return pos - 1
	}
	// substitution appends the substitution or expansion that opens at
	// text[i] (`$(`, `$((`, `${`, a backtick, `<(`, `>(`) to the word, and is
	// the index of its last byte.
	substitution := func(i int) int {
		end, inner, runs, paren := heldSubstEnd(text, i)
		res.docParen = res.docParen || paren
		raw.WriteString(text[i:end])
		val.WriteString(text[i:end])
		w.dollar = w.dollar || text[i] == '$'
		if runs {
			w.subst = true
			res.substs = append(res.substs, inner)
		} else if text[i] == '$' && strings.HasPrefix(text[i+1:], "((") {
			// An arithmetic expansion runs the substitutions inside it.
			_, substs, _, _ := heldArithEnd(text, i+1)
			if len(substs) > 0 {
				w.subst = true
				res.substs = append(res.substs, substs...)
			}
		}
		inWord = true
		return end - 1
	}

	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\'':
			j := strings.IndexByte(text[i+1:], '\'')
			end := len(text)
			if j >= 0 {
				end = i + 1 + j + 1
			}
			raw.WriteString(text[i:end])
			val.WriteString(strings.TrimSuffix(text[i+1:end], "'"))
			inWord = true
			i = end - 1
		case c == '"':
			raw.WriteByte('"')
			inWord = true
			j := i + 1
			for ; j < len(text) && text[j] != '"'; j++ {
				switch {
				case text[j] == '\\' && j+1 < len(text):
					raw.WriteString(text[j : j+2])
					val.WriteByte(text[j+1])
					j++
				case strings.HasPrefix(text[j:], "$$"):
					// The shell's process id. Before a `{` the host held a
					// read-only grep for fourteen minutes on 14 Dec 2026.
					if j+2 < len(text) && text[j+2] == '{' {
						res.pidBrace = true
					}
					w.dollar = true
					raw.WriteString("$$")
					val.WriteString("$$")
					j++
				case text[j] == '`' || text[j] == '$' && j+1 < len(text) && (text[j+1] == '(' || text[j+1] == '{'):
					j = substitution(j)
				case text[j] == '$' && j+1 < len(text) && heldParamStart(text[j+1]):
					w.dollar = true
					raw.WriteByte('$')
					val.WriteByte('$')
				default:
					raw.WriteByte(text[j])
					val.WriteByte(text[j])
				}
			}
			if j < len(text) {
				raw.WriteByte('"')
			}
			i = j
		case c == '\\':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
				continue
			}
			if i+1 < len(text) {
				raw.WriteString(text[i : i+2])
				val.WriteByte(text[i+1])
				i++
			} else {
				raw.WriteByte('\\')
			}
			inWord = true
		case c == '$' && i+1 < len(text) && text[i+1] == '\'':
			// An ANSI-C string: literal text, its escapes kept as written.
			j := i + 2
			for ; j < len(text) && text[j] != '\''; j++ {
				if text[j] == '\\' {
					j++
				}
			}
			end := min(j+1, len(text))
			raw.WriteString(text[i:end])
			val.WriteString(text[i+2 : min(j, len(text))])
			inWord = true
			i = end - 1
		case c == '`' || c == '$' && i+1 < len(text) && (text[i+1] == '(' || text[i+1] == '{'):
			i = substitution(i)
		case c == '$' && i+1 < len(text) && heldParamStart(text[i+1]):
			w.dollar = true
			raw.WriteByte('$')
			val.WriteByte('$')
			inWord = true
		case (c == '<' || c == '>') && i+1 < len(text) && text[i+1] == '(':
			i = substitution(i)
		case c == '#' && !inWord:
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case c == ' ' || c == '\t':
			endWord()
		case c == '\n':
			endCmd(true)
			if len(docs) > 0 {
				i = readDocs(i)
			}
			line++
		case c == '(' && i+1 < len(text) && text[i+1] == '(' && heldArithAt(text, i):
			// An arithmetic command, `(( … ))`, is one word: a `<<` in it
			// is a shift and opens no here-document, and a substitution in
			// it runs. One that does not close with `))` is a subshell in a
			// subshell, read by the case below.
			endWord()
			end, substs, _, paren := heldArithEnd(text, i)
			res.docParen = res.docParen || paren
			raw.WriteString(text[i:end])
			val.WriteString(text[i:end])
			w.dollar = strings.Contains(text[i:end], "$")
			if len(substs) > 0 {
				w.subst = true
				res.substs = append(res.substs, substs...)
			}
			inWord = true
			endWord()
			i = end - 1
		case c == '(':
			endCmd(true)
			groups = append(groups, len(res.cmds))
		case c == ')':
			endCmd(true)
			if n := len(groups); n > 0 {
				closed = append(closed, heldGroup{start: groups[n-1], closer: len(res.cmds), paren: true})
				groups = groups[:n-1]
			}
		case c == ';':
			endCmd(true)
		case c == '&':
			if i+1 < len(text) && text[i+1] == '>' {
				endWord()
				op := "&>"
				i++
				if i+1 < len(text) && text[i+1] == '>' {
					op = "&>>"
					i++
				}
				cur.words = append(cur.words, heldWord{raw: op, value: op, op: op})
				continue
			}
			if i+1 < len(text) && text[i+1] == '&' {
				i++
			}
			endCmd(true)
		case c == '|':
			if i+1 < len(text) && text[i+1] == '|' {
				i++
				endCmd(true)
				continue
			}
			if i+1 < len(text) && text[i+1] == '&' {
				i++
			}
			endCmd(false)
		case c == '<' || c == '>':
			if inWord && heldAllDigits(raw.String()) {
				raw.Reset()
				val.Reset()
				inWord = false
				w = heldWord{}
			}
			endWord()
			op := heldOperator(text, i)
			cur.words = append(cur.words, heldWord{raw: op, value: op, op: op})
			i += len(op) - 1
		default:
			raw.WriteByte(c)
			val.WriteByte(c)
			inWord = true
		}
	}
	endCmd(true)
	// A redirection on a group writes what every command in it prints: `}`
	// opens the command that carries it, and after a `)` the next command
	// carries it when it starts with the redirection.
	for _, g := range closed {
		if g.closer >= len(res.cmds) {
			continue
		}
		c := res.cmds[g.closer]
		if g.paren && (len(c.words) == 0 || c.words[0].op == "") || !heldWritesFile(c.words, -1) {
			continue
		}
		for k := g.start; k < g.closer; k++ {
			res.cmds[k].groupWrites = true
		}
	}
	return res
}

// heldGroup is a brace group or subshell: the index of its first command,
// and of the command that carries its redirections.
type heldGroup struct {
	start, closer int
	paren         bool
}

// heldOperator is the redirection operator that opens at text[i], a `<` or
// a `>`.
func heldOperator(text string, i int) string {
	for _, op := range []string{"<<<", "<<-", "<<", "<&", "<>", ">>", ">|", ">&", "<", ">"} {
		if strings.HasPrefix(text[i:], op) {
			return op
		}
	}
	return text[i : i+1]
}

// heldSubstEnd reads the substitution or expansion that opens at text[i]: the
// index just past it, the text inside it, and whether it runs commands (a
// `$(…)`, a backtick or a process substitution, not `$((…))` or `${…}`). One
// that never closes runs to the end of the text.
func heldSubstEnd(text string, i int) (end int, inner string, runs, docParen bool) {
	if text[i] == '`' {
		j := i + 1
		for ; j < len(text) && text[j] != '`'; j++ {
			if text[j] == '\\' {
				j++
			}
		}
		end = min(j+1, len(text))
		return end, text[min(i+1, end):min(j, len(text))], true, false
	}
	open, close := text[i+1], byte(')')
	if open == '{' {
		close = '}'
	}
	runs = open == '('
	if runs && i+2 < len(text) && text[i+2] == '(' {
		// `$((` is arithmetic when it closes with `))`; otherwise it is a
		// substitution whose command opens with a subshell.
		_, _, arith, _ := heldArithEnd(text, i+1)
		runs = !arith
	}
	depth := 0
	j := i + 1
	// docs are the here-documents opened on the current line of a `$(…)`,
	// whose bodies are data up to their delimiters: an apostrophe or a `)`
	// in one is text, never shell.
	var docs []heldDocDelim
	for ; j < len(text); j++ {
		switch text[j] {
		case '\\':
			j++
		case '\n':
			if len(docs) > 0 {
				var paren bool
				j, paren = heldSkipDocs(text, j, docs)
				docParen = docParen || paren
				docs = nil
			}
		case '$', '(':
			// An arithmetic expansion or command inside a `$(…)`: its `<<`
			// is a shift, which opens no here-document.
			if k := j + 1; runs && text[j] == '$' && k+1 < len(text) && text[k] == '(' && text[k+1] == '(' {
				if e, _, arith, paren := heldArithEnd(text, k); arith {
					docParen = docParen || paren
					j = e - 1
					continue
				}
			}
			if runs && j > i+1 && text[j] == '(' && j+1 < len(text) && text[j+1] == '(' {
				if e, _, arith, paren := heldArithEnd(text, j); arith {
					docParen = docParen || paren
					j = e - 1
					continue
				}
			}
			if text[j] == open {
				depth++
			}
		case '<':
			switch {
			case strings.HasPrefix(text[j:], "<<<"):
				// A here-string opens no here-document.
				j += 2
			case runs && strings.HasPrefix(text[j:], "<<"):
				d, next := heldDocDelimAt(text, j)
				docs = append(docs, d)
				j = next - 1
			}
		case '\'', '"':
			// A quoted string inside `$(…)` may hold a `)` that closes
			// nothing.
			if open == '(' {
				if k := strings.IndexByte(text[j+1:], text[j]); k >= 0 {
					j += k + 1
				} else {
					j = len(text)
				}
			}
		case open:
			depth++
		case close:
			depth--
		}
		if depth == 0 {
			break
		}
	}
	end = min(j+1, len(text))
	return end, text[min(i+2, end):min(j, len(text))], runs, docParen
}

// heldArithEnd reads the parentheses that open at text[k], the first of a
// `((`: the index just past their close, the text of every substitution in
// them, and whether they are arithmetic, which they are only when the second
// `(` closes on the byte before the first's close (`(( … ))`). Anything else,
// `((rm x); true)`, is a subshell inside a subshell. docParen reports a
// here-document delimiter line that goes on to a `)` in a substitution read.
func heldArithEnd(text string, k int) (end int, substs []string, arith, docParen bool) {
	var stack []int
	second := -1
	for j := k; j < len(text); j++ {
		switch c := text[j]; {
		case c == '\\':
			j++
		case c == '\'' || c == '"':
			q := strings.IndexByte(text[j+1:], c)
			if q < 0 {
				return len(text), substs, false, docParen
			}
			j += q + 1
		case c == '`' || c == '$' && j+1 < len(text) && text[j+1] == '(' && !(j+2 < len(text) && text[j+2] == '('):
			e, inner, _, paren := heldSubstEnd(text, j)
			substs = append(substs, inner)
			docParen = docParen || paren
			j = e - 1
		case c == '(':
			stack = append(stack, j)
		case c == ')':
			if len(stack) == 0 {
				return j + 1, substs, false, docParen
			}
			opened := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if opened == k+1 {
				second = j
			}
			if len(stack) == 0 {
				return j + 1, substs, second == j-1, docParen
			}
		}
	}
	return len(text), substs, false, docParen
}

// heldArithAt reports whether the `((` at text[k] is arithmetic.
func heldArithAt(text string, k int) bool {
	_, _, arith, _ := heldArithEnd(text, k)
	return arith
}

// heldDocDelim is a here-document opened inside a substitution: its
// delimiter, and whether `<<-` strips the body's leading tabs.
type heldDocDelim struct {
	delim string
	strip bool
}

// heldDocDelimAt reads the here-document operator at text[j] (`<<` or
// `<<-`) and the delimiter word after it, its quotes taken off, and is the
// index just past that word.
func heldDocDelimAt(text string, j int) (heldDocDelim, int) {
	k := j + 2
	var d heldDocDelim
	if k < len(text) && text[k] == '-' {
		d.strip = true
		k++
	}
	for k < len(text) && (text[k] == ' ' || text[k] == '\t') {
		k++
	}
	var b strings.Builder
	for k < len(text) && strings.IndexByte(" \t\n;&|()<>", text[k]) < 0 {
		switch c := text[k]; c {
		case '\'', '"':
			q := strings.IndexByte(text[k+1:], c)
			if q < 0 {
				b.WriteString(text[k+1:])
				return heldDocDelim{delim: b.String(), strip: d.strip}, len(text)
			}
			b.WriteString(text[k+1 : k+1+q])
			k += q + 2
		case '\\':
			if k+1 < len(text) {
				b.WriteByte(text[k+1])
			}
			k += 2
		default:
			b.WriteByte(c)
			k++
		}
	}
	d.delim = b.String()
	return d, min(k, len(text))
}

// heldSkipDocs passes over the bodies of docs, which start after the newline
// at text[nl], and is the index of the last byte they took: the newline after
// the last delimiter line, or the byte before a `)` on a delimiter line that
// goes on to one (`EOF)`). Shells differ on whether that line ends the body
// and the substitution, so it is reported, and the command refused, rather
// than guessed at. A body whose delimiter never comes runs to the end of the
// text.
func heldSkipDocs(text string, nl int, docs []heldDocDelim) (int, bool) {
	pos := nl + 1
	for _, d := range docs {
		for pos < len(text) {
			start := pos
			end := len(text)
			if k := strings.IndexByte(text[pos:], '\n'); k >= 0 {
				end = pos + k
			}
			l := text[start:end]
			pos = end + 1
			check := l
			if d.strip {
				check = strings.TrimLeft(l, "\t")
			}
			if check == d.delim {
				break
			}
			if rest, ok := strings.CutPrefix(check, d.delim); ok && d.delim != "" && strings.HasPrefix(strings.TrimLeft(rest, " \t"), ")") {
				return start + strings.IndexByte(l, ')') - 1, true
			}
		}
	}
	return min(pos, len(text)) - 1, false
}

// heldParamStart reports whether c, after a `$`, opens a parameter the shell
// expands: a name, a digit or a special parameter.
func heldParamStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
		strings.IndexByte("@*#?$!-", c) >= 0
}

func heldAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// heldReserved are the words that open or close a compound command, which
// stand before the command's name.
var heldReserved = map[string]bool{
	"!": true, "{": true, "}": true, "if": true, "then": true, "else": true, "elif": true, "fi": true,
	"do": true, "done": true, "while": true, "until": true, "time": true, "esac": true,
}

// heldWrappers run the command after their own options; the value names the
// options that take the next word.
var heldWrappers = map[string][]string{
	"env": {"-u", "-C", "-S"}, "sudo": {"-u", "-g", "-C", "-D", "-h", "-p", "-r", "-t", "-U"},
	"nohup": nil, "nice": {"-n"}, "command": nil, "exec": {"-a"}, "builtin": nil,
	"timeout": {"-s", "-k", "--signal", "--kill-after"}, "xargs": {"-I", "-n", "-P", "-L", "-d", "-s", "-E", "-a"},
	"stdbuf": nil, "caffeinate": nil,
}

// heldAssignment reports whether w assigns a variable, and its name.
func heldAssignment(w heldWord) (string, bool) {
	eq := strings.IndexByte(w.raw, '=')
	if eq <= 0 || w.op != "" {
		return "", false
	}
	name := strings.TrimSuffix(w.raw[:eq], "+")
	for k := 0; k < len(name); k++ {
		c := name[k]
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || k > 0 && c >= '0' && c <= '9') {
			return "", false
		}
	}
	return name, name != ""
}

// heldCommandName is the index in words of the command's name, past its
// keywords, assignments, leading redirections and wrappers, and -1 when the
// command runs nothing by name (an assignment alone, a for or case head).
func heldCommandName(words []heldWord) int {
	i := 0
	for i < len(words) {
		w := words[i]
		switch {
		case w.op != "":
			i += 2
			continue
		case heldReserved[w.value]:
			i++
			continue
		case w.value == "for" || w.value == "select" || w.value == "case":
			return -1
		}
		if _, ok := heldAssignment(w); ok {
			i++
			continue
		}
		takes, wrapper := heldWrappers[path.Base(w.value)]
		if !wrapper {
			return i
		}
		i++
		for i < len(words) {
			v := words[i].value
			if _, ok := heldAssignment(words[i]); ok && path.Base(w.value) == "env" {
				i++
				continue
			}
			if !strings.HasPrefix(v, "-") || v == "-" {
				break
			}
			i++
			if v == "--" {
				break
			}
			for _, t := range takes {
				if v == t {
					i++
				}
			}
		}
		if path.Base(w.value) == "timeout" && i < len(words) {
			i++ // the duration
		}
	}
	return -1
}

// heldShellNames are the shells whose `-c` string the host must read.
var heldShellNames = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "mksh": true}

// heldShellName reports whether w names a shell: one of heldShellNames, by
// path or bare, or the login shell's variable, `$SHELL`.
func heldShellName(w heldWord) bool {
	return heldShellNames[path.Base(w.value)] || w.value == "$SHELL" || w.value == "${SHELL}"
}

// heldStringUnread reports whether the command at name hands a shell a
// string the host cannot read whole: a shell named there with a `-c`
// string; a shell started by find's `-exec`, `-execdir`, `-ok` or `-okdir`;
// or eval of a string holding a shape. A shell under env, nice, timeout,
// xargs and the other wrappers heldCommandName steps is named there already,
// and after `-exec` it is read past them the same way.
// ssh's remote command and git's `rebase -x` are not read.
func heldStringUnread(words []heldWord, name, depth int) bool {
	if name < 0 {
		return false
	}
	if heldShellUnread(words, name, depth) {
		return true
	}
	switch path.Base(words[name].value) {
	case "find":
		for i := name + 1; i+1 < len(words); i++ {
			switch words[i].value {
			case "-exec", "-execdir", "-ok", "-okdir":
				// The command find runs, past the same wrappers a command's
				// name is read past (`-exec env sh -c …`).
				if n := heldCommandName(words[i+1:]); n >= 0 && heldShellUnread(words, i+1+n, depth) {
					return true
				}
			}
		}
	case "eval":
		if depth >= maxHeldDepth {
			return false
		}
		var parts []string
		for _, w := range words[name+1:] {
			if w.op != "" {
				break
			}
			parts = append(parts, w.value)
		}
		return heldShapeIn(strings.Join(parts, " "), depth+1) != ""
	}
	return false
}

// heldShellUnread reports whether the command at name is a shell handed a
// `-c` string the host cannot read whole. A redirection between the shell
// and its options is stepped over with its target.
func heldShellUnread(words []heldWord, name, depth int) bool {
	if name < 0 || !heldShellName(words[name]) {
		return false
	}
	for i := name + 1; i < len(words); i++ {
		v := words[i].value
		switch {
		case words[i].op != "":
			i++
		case v == "-o" || v == "+o" || v == "-O" || v == "+O":
			i++
		case strings.HasPrefix(v, "--"):
		case len(v) > 1 && v[0] == '-' && heldLetters(v[1:]) && strings.Contains(v, "c"):
			if i+1 >= len(words) || words[i+1].op != "" {
				return true
			}
			p := words[i+1]
			if p.dollar || strings.Contains(p.raw, "$(") || strings.Contains(p.raw, "`") ||
				strings.Contains(p.raw, "${") || strings.Contains(p.raw, "<<") {
				return true
			}
			return depth < maxHeldDepth && heldShapeIn(p.value, depth+1) != ""
		case len(v) > 1 && (v[0] == '-' || v[0] == '+'):
		default:
			return false
		}
	}
	return false
}

func heldLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
			return false
		}
	}
	return s != ""
}

// heldIFSReaders split only what they read under an IFS in front of them.
var heldIFSReaders = map[string]bool{"read": true, "mapfile": true, "readarray": true}

// heldDeclarers name the variables they set in their words.
var heldDeclarers = map[string]bool{"export": true, "local": true, "declare": true, "typeset": true, "readonly": true}

// heldSetsIFS reports whether the command assigns IFS: alone, in front of a
// command other than a reader, or through a declaring builtin.
func heldSetsIFS(words []heldWord, name int) bool {
	reader := name >= 0 && heldIFSReaders[words[name].value]
	limit := len(words)
	if name >= 0 {
		limit = name
	}
	for i := 0; i < limit; i++ {
		if n, ok := heldAssignment(words[i]); ok && n == "IFS" && !reader {
			return true
		}
	}
	if name >= 0 && heldDeclarers[words[name].value] {
		for _, w := range words[name+1:] {
			if n, ok := heldAssignment(w); ok && n == "IFS" {
				return true
			}
		}
	}
	return false
}

// heldDeleteNames are the programs that delete the paths they are given.
var heldDeleteNames = map[string]bool{"rm": true, "rmdir": true, "unlink": true, "shred": true}

// heldDeletes reports whether the command at name deletes: one of
// heldDeleteNames, or a find with -delete or an -exec of one.
func heldDeletes(words []heldWord, name int) bool {
	if name < 0 {
		return false
	}
	base := path.Base(words[name].value)
	if heldDeleteNames[base] {
		return true
	}
	if base != "find" {
		return false
	}
	for i := name + 1; i < len(words); i++ {
		switch words[i].value {
		case "-delete":
			return true
		case "-exec", "-execdir", "-ok", "-okdir":
			if n := heldCommandName(words[i+1:]); n >= 0 && heldDeleteNames[path.Base(words[i+1+n].value)] {
				return true
			}
		}
	}
	return false
}

// heldWordsUnfixed reports whether any of words is built from a variable or a
// substitution.
func heldWordsUnfixed(words []heldWord) bool {
	for _, w := range words {
		if w.dollar || w.subst {
			return true
		}
	}
	return false
}

// heldInterpreter reports whether the command at name runs a program it
// reads: a scripting language or a shell, and make only with `-f -`.
func heldInterpreter(words []heldWord, name int) bool {
	if name < 0 {
		return false
	}
	base := path.Base(words[name].value)
	switch {
	case strings.HasPrefix(base, "python"), strings.HasPrefix(base, "pypy"), heldShellNames[base]:
		return true
	case base == "node", base == "nodejs", base == "deno", base == "bun", base == "perl", base == "ruby",
		base == "php", base == "lua", base == "Rscript", base == "osascript", base == "swift":
		return true
	case base == "make" || base == "gmake":
		for i := name + 1; i+1 < len(words); i++ {
			if (words[i].value == "-f" || words[i].value == "--file") && (words[i+1].value == "-" || words[i+1].value == "/dev/stdin") {
				return true
			}
		}
		for _, w := range words[name+1:] {
			if w.value == "-f-" || w.value == "--file=-" {
				return true
			}
		}
	}
	return false
}

// heldWritesFile reports whether the command writes a file: an output
// redirection to anything but a stream or a descriptor, or tee, dd of= or
// sponge naming one.
func heldWritesFile(words []heldWord, name int) bool {
	for i, w := range words {
		switch w.op {
		case ">", ">>", ">|", "&>", "&>>", ">&":
			if i+1 >= len(words) {
				continue
			}
			t := words[i+1].value
			if t == "/dev/null" || t == "/dev/stdout" || t == "/dev/stderr" || t == "-" || heldAllDigits(t) {
				continue
			}
			return true
		}
	}
	if name < 0 {
		return false
	}
	switch path.Base(words[name].value) {
	case "tee", "sponge":
		for _, w := range words[name+1:] {
			if w.op == "" && !strings.HasPrefix(w.value, "-") {
				return true
			}
		}
	case "dd":
		for _, w := range words[name+1:] {
			if strings.HasPrefix(w.value, "of=") {
				return true
			}
		}
	}
	return false
}

// heldExpanding reports whether text holds what the host cannot read in a
// body: `$(`, `$${` or a backtick.
func heldExpanding(text string) bool {
	return strings.Contains(text, "$(") || strings.Contains(text, "$${") || strings.Contains(text, "`")
}

// heldPrinters write their words to their output.
var heldPrinters = map[string]bool{"printf": true, "echo": true, "print": true}

// heldBodyFound reports whether a pipeline that writes a file or feeds an
// interpreter carries a here-document or a printed text the host cannot
// read: one holding `$(`, `$${` or a backtick, or a here-document holding a
// backslash fed to an interpreter.
func heldBodyFound(cmds []heldCmd) bool {
	byPipe := map[int][]heldCmd{}
	var pipes []int
	for _, c := range cmds {
		if _, ok := byPipe[c.pipe]; !ok {
			pipes = append(pipes, c.pipe)
		}
		byPipe[c.pipe] = append(byPipe[c.pipe], c)
	}
	for _, p := range pipes {
		members := byPipe[p]
		writes, interp := false, false
		for _, c := range members {
			name := heldCommandName(c.words)
			writes = writes || c.groupWrites || heldWritesFile(c.words, name)
			interp = interp || heldInterpreter(c.words, name)
		}
		if !writes && !interp {
			continue
		}
		for _, c := range members {
			for _, d := range c.docs {
				if heldExpanding(d) || interp && strings.Contains(d, `\`) {
					return true
				}
			}
			name := heldCommandName(c.words)
			if name < 0 || !heldPrinters[path.Base(c.words[name].value)] {
				continue
			}
			for i := name + 1; i < len(c.words); i++ {
				if c.words[i].op != "" {
					i++
					continue
				}
				if heldExpanding(c.words[i].raw) {
					return true
				}
			}
		}
	}
	return false
}
