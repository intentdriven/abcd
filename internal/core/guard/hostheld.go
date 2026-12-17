package guard

import (
	"path"
	"regexp"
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
//     a `)`, which shells do not all read alike;
//   - a command this reading cannot finish: strings or substitutions nested
//     more than maxHeldDepth (two) levels deep, text longer than heldMaxText
//     (64 KiB), which is not read at all, text that spends the reading's work
//     budget (heldBudget) before it is read, text shells do not all read
//     alike, or a reading that fails. Arithmetic, `((…))` or `$((…))`, is
//     read as an allowlist (dcn-2612160929506311), since zsh and bash read
//     it apart and each hazard list missed a character: wherever it stands,
//     an unquoted here-document's body included, an apostrophe or a
//     backslash in it, or a double-quoted span holding anything but word
//     characters, spaces, parameters and substitutions, is unreadable, and
//     so is a `((` that met a double quote and proves no arithmetic. A
//     subscript, which zsh reads as arithmetic, and the offset and length
//     of `${x:offset:length}`, which every shell does, are read by the same
//     allowlist, widened for keys: a quoted span of word characters, spaces
//     and inert punctuation reads on (heldKeySpan: `m['key']=v`,
//     `seen["$d/$f"]=1`), and a nested `${…}` there or in arithmetic, bare
//     or in a double-quoted span, holding a quote, a backtick, a `$(` or a
//     backslash before anything but a heldKeyByte is unreadable
//     (heldNestedRuns), since zsh reads its word by the arithmetic rules.
//     zsh's `e`, `%`, `P` and `#` flags, an evaluated `l`, `r` or `I`
//     argument holding more than heldKeyBytes and the `~` prefix are
//     unreadable (heldFlagsEnd, heldTildeParam), and so are a glob
//     qualifier's `e` in an unquoted word (heldQualifierRuns) and a bare `{`
//     in a `${…}` where zsh's close and bash's are apart by more than
//     closing braces unquoted (in double quotes every shell closes at the
//     first `}`, and so does the reading); a process substitution in an
//     unquoted `${…}` is read as a command, and refused in double quotes or
//     holding a `}`, a quote or a backtick; a line continuation inside a
//     `${…}` is unreadable. In a `${…}` the `[`
//     straight after the name and each `[` after a subscript's close (with
//     no plain name any `[`, and any colon opens an offset; zsh's flags are
//     passed over, heldFlagsEnd, and a backslash in a zsh modifier,
//     `${PWD:gs/\//_/}`, escapes nothing); the `[` straight after a bare
//     parameter, `$a[…]`, or a prefixed one, `$=a[…]`, or across a line
//     continuation (heldBareBracket), which zsh subscripts and bash reads as
//     a pattern's bracket, where in double quotes a `"` before a `]` is
//     unreadable too; the `[` an assignment word opens with, `a[…]=v`,
//     read through blanks, `;`, `&`, `|` and newlines as bash 5.3 reads it;
//     and the `[` an array assignment's element opens with, `a=([…]=v)`,
//     whose key bash evaluates again (bracketUnsure). bash 5.3's
//     `${ cmd; }` is read as the command it runs. Where the reading cannot
//     be sure, it refuses rather than copy more of zsh's grammar
//     (dcn-2612170501579827): a `#` that would open a comment inside a
//     conditional, straight after a `(`, inside a glob group or a paren
//     after a command's words, or in a `$(…)` anywhere but its top level
//     after an unescaped blank, newline or `;`; a line continuation
//     straight before a `(` or an unquoted `${`; and an unquoted `=(` in a
//     `${…}` anywhere but the start of its word. An apostrophe in a `${…}` within double
//     quotes or arithmetic is a character to zsh and may be a quote to
//     bash; so is a `\"` between backticks in a `${…}` within double
//     quotes, or in a double-quoted string inside one, which zsh unescapes
//     and bash does not, and in a double-quoted span in arithmetic, a
//     subscript or an offset, which bash 5 unescapes and zsh does not; a
//     `}` in the middle of a command inside a
//     brace group closes the group in zsh and is a word in bash.
//     Square-bracket arithmetic, `$[…]`, which the reading does not read;
//     the process id before a paren, `$$(`, which a shell finding a word's
//     end reads as a substitution, and in double quotes before a bracket,
//     `"$$[`, which bash matches alike (heldPidBracket); and a line
//     continuation straight after a `$`, a `(` or a `$(`, which can split
//     an opener (heldContinues), are
//     refused where a reader meets them live, unquoted, in double quotes, in
//     arithmetic or in an unquoted body, at every depth (an eval's text and
//     a shell's `-c` string included), never in single quotes or behind a
//     backslash. Text between backticks is read one level down with the
//     backslash taken off before a `$`, a backtick or a backslash, and
//     before a `"` when the backticks open directly in a double-quoted
//     string (heldUnescapeBackticks). The reading does not choose between
//     the shells. It refuses the
//     forms named here and is no proof against every crafted line: the
//     guard is a mistake filter, not a boundary (dcn-2612161022324869). A
//     reading the hook stops waiting on at its deadline is refused too, with
//     a sentence of its own (HostHeldOverrun).
//
// The shapes are checked, and the first found is named, in the order of this
// list (heldShapeOrder). A shape found inside a substitution or a shell's
// string counts as found in the command that holds it.
//
// The reading knows a here-document inside a substitution, whose body it
// passes over up to its delimiter (`--body "$(cat <<'EOF' … EOF)"`); a
// here-string, `<<<`, which opens none; and arithmetic, `(( … ))` or
// `$(( … ))`, whose `<<` is a shift and whose substitutions run. Only a quoted
// delimiter makes a here-document's body data: an unquoted one's body
// expands, and a substitution in it is read for the shapes too.
//
// Check never reads these: the hook acts on HostHeld only for a session it
// finds unattended, so an attended session keeps the verdict it had. A shape found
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
	heldPidBrace    = "pid-brace"
	heldDocParen    = "doc-paren"
	heldUnreadable  = "unreadable"
)

// heldShapeOrder is the order the shapes are checked and named in: the order
// of the list at the top of this file.
var heldShapeOrder = []string{heldShellString, heldIFS, heldDelete, heldBody, heldPidBrace, heldDocParen, heldUnreadable}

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
	heldUnreadable: {heldUnreadable,
		"text the guard could not read to the end: strings or substitutions nested more than two levels deep, " +
			"text longer than 64 KiB, text that spends the reading's work budget, " +
			"text shells do not all read alike (inside `((…))` or `$((…))`, whether arithmetic or a subshell opened with " +
			"two parentheses, an unquoted here-document's body included: an apostrophe, a backslash, or a double-quoted " +
			"span holding anything but word characters, spaces, parameters and substitutions, read the same way in a " +
			"subscript (of a `${…}`, chained or after a nested expansion, `@`, `*` or flags; of a bare parameter, `$a[…]` or `$=a[…]`, " +
			"where in double quotes a double quote; of an assignment, `a[…]=v`, or an array's key, `a=([…]=v)`) and in a " +
			"`${x:offset:length}`, but for a quoted key of word characters, spaces and inert punctuation, and with a nested " +
			"`${…}` there holding a quote, a backslash, a backtick or a `$(`; an apostrophe inside a " +
			"`${…}` within double quotes or arithmetic; an escaped double quote between backticks in a `${…}` within double quotes, " +
			"in a double-quoted string inside one, or in a double-quoted span in arithmetic, a subscript or an offset; " +
			"square-bracket arithmetic, `$[…]`, " +
			"the process id before a paren, `$$(`, or in double quotes before a bracket, `\"$$[`, or a line continuation straight after a `$`, a `(` or a `$(`, where " +
			"the shell reads them; or a `}` in the middle of a command inside a brace group), " +
			"or a reading that failed; " +
			"the host cannot read such text with certainty either",
		"run the steps as separate plain commands, each one flat, or write them to a script file with the editor tool " +
			"and run it with `bash <file>`"},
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
// It reads only the text: no registry, no file, no process. Three bounds
// hold the reading together. Text past heldMaxText (64 KiB) is not read at
// all and is the unreadable shape. Within it, the work that can repeat over
// the same text draws on heldBudget: each byte the scans and the
// substitution, arithmetic and here-document readers visit, each word the
// walks of heldCommandName, heldStringUnread, heldShellUnread and heldDeletes
// step (charged its length), each command (charged the length of its
// words), each command a group's redirection marks, and each text carried up
// from a nested reading. The passes that read a command's words once more
// (heldSetsIFS, heldWordsUnfixed, heldWritesFile, heldInterpreter and
// heldBodyFound's printers) are not charged step by step: each reads each
// command's words once, no more than that command's charge, so together they
// add work linear in the text. A
// charge a loop does not test at once is tested at its next step, so the
// reading overshoots the budget by at most one charge. The reader's own
// nesting stops at heldMaxNest. A spent budget or the nesting limit ends the
// reading as unreadable. Last, the hook waits on the reading only until its
// own deadline (HostHeldOverrun past it), and an attended call keeps the
// registry's verdict alone.
func HostHeld(command string) (Decision, bool) {
	sh, ok := hostHeldShapeOf(command)
	if !ok {
		return Decision{}, false
	}
	return heldDecision(sh), true
}

// HostHeldUnreadable is the block for a command whose reading did not finish:
// the hook's, when the reading failed.
func HostHeldUnreadable() Decision {
	return heldDecision(hostHeldShapes[heldUnreadable])
}

// HostHeldOverrun is the block for a command whose reading the hook stopped
// waiting on at its deadline. It says so in a sentence of its own: the text
// may be plain, and a machine under load can be all that delayed it.
func HostHeldOverrun() Decision {
	return heldBlock("The guard could not finish reading the command in time. "+hostHeldWhy,
		"Send it again, or split it into plain commands. "+hostHeldTail)
}

// heldDecision is the block that names sh and its plain form.
func heldDecision(sh hostHeldShape) Decision {
	return heldBlock("This command holds "+sh.name+". "+hostHeldWhy,
		strings.ToUpper(sh.plain[:1])+sh.plain[1:]+". "+hostHeldTail)
}

// heldBlock is the host-held block with reason and successor.
func heldBlock(reason, successor string) Decision {
	sig := payloadSignal{
		id:        hostHeldEntryID,
		verdict:   VerdictBlock,
		family:    familyHostHeld,
		reason:    reason,
		successor: successor,
	}
	return syntheticDecision(VerdictBlock, sig, []string{hostHeldEntryID})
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

// hostHeldShapeOf is the first shape command holds, in heldShapeOrder. Text
// past heldMaxText is the unreadable shape, and none of it is read.
func hostHeldShapeOf(command string) (hostHeldShape, bool) {
	if len(command) > heldMaxText {
		return hostHeldShapes[heldUnreadable], true
	}
	r := &heldRead{left: heldBudget(len(command))}
	found := heldShapesIn(r, command, 0)
	for _, id := range heldShapeOrder {
		if found[id] {
			return hostHeldShapes[id], true
		}
	}
	return hostHeldShape{}, false
}

// heldMaxText is the most command text the held reading reads: 64 KiB, far
// past any real command. Longer text is the unreadable shape, unread.
const heldMaxText = 64 << 10

// maxHeldDepth bounds how many strings deep heldShapesIn reads: a `bash -c`
// string, a substitution's text. Text that nests deeper is the unreadable
// shape, never read as clean.
const maxHeldDepth = 2

// heldBudget is the work one HostHeld call may spend reading command, in
// steps: each byte visited, each word stepped (charged its length), each
// command (charged its words' length), each command a group's redirection
// marks and each substitution text carried up from a nested one; HostHeld
// names the passes that are not charged and why they need not be.
// It is generous for any real command, which the reading visits a few times
// over, and a bound on one built to make the reading slow. Text that spends
// it is the unreadable shape.
func heldBudget(n int) int {
	return 1<<16 + 64*n
}

// heldMaxNest bounds how deep the substitution and arithmetic readers nest
// inside one text; past it the reading stops, as one that spent its budget.
const heldMaxNest = 128

// heldRead is one HostHeld call's reading: the work budget every scan in it
// draws on.
type heldRead struct{ left int }

// spend draws n from the budget, and reports whether any was left.
func (r *heldRead) spend(n int) bool {
	r.left -= n
	return r.left >= 0
}

func (r *heldRead) over() bool { return r.left < 0 }

// stop ends the reading as one that spent its budget.
func (r *heldRead) stop() { r.left = -1 }

// heldWordCost is what one step over w costs: a step that reads the word
// (compares it, takes its base name, looks for an assignment in it) reads it
// whole, so it is charged the word's length, plus one for the step.
func heldWordCost(w heldWord) int { return len(w.raw) + len(w.value) + 1 }

// heldWordsCost is what one pass over words costs, each word charged as
// heldWordCost charges it.
func heldWordsCost(words []heldWord) int {
	n := 0
	for _, w := range words {
		n += heldWordCost(w)
	}
	return n
}

// heldAnyShape reports whether found holds any shape.
func heldAnyShape(found map[string]bool) bool {
	for _, ok := range found {
		if ok {
			return true
		}
	}
	return false
}

// heldShapesIn is the set of shapes text holds, each key true for a shape
// found. depth is how many strings deep text sits.
func heldShapesIn(r *heldRead, text string, depth int) map[string]bool {
	sc := heldScan(r, text)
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
		// One charge for the command covers the passes below that read its
		// words once each, unbudgeted: lineSubst above, heldSetsIFS and
		// heldWordsUnfixed.
		if !r.spend(heldWordsCost(c.words)) {
			break
		}
		name := heldCommandName(r, c.words)
		if heldStringUnread(r, c.words, name, depth) {
			found[heldShellString] = true
		}
		if heldSetsIFS(c.words, name) {
			found[heldIFS] = true
		}
		if heldDeletes(r, c.words, name) && (lineSubst[c.line] || heldWordsUnfixed(c.words[name+1:])) {
			found[heldDelete] = true
		}
	}
	if heldBodyFound(r, sc.cmds) {
		found[heldBody] = true
	}
	// Every shape inside a substitution is the command's: a shell string or
	// a body there is held as surely as a delete.
	for _, inner := range sc.substs {
		if r.over() {
			break
		}
		if depth >= maxHeldDepth {
			found[heldUnreadable] = true
			break
		}
		for id, ok := range heldShapesIn(r, inner, depth+1) {
			found[id] = found[id] || ok
		}
	}
	// A reading that did not finish found what it found by chance: it is the
	// unreadable shape alone, never a shell string or a delete it happened on.
	if r.over() {
		return map[string]bool{heldUnreadable: true}
	}
	return found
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
// reading for the shapes alone, and never fails: an unterminated quote or
// substitution runs to the end of the text. Each substitution and each `((`
// is read once, by its offset (heldText), and a substitution inside another
// is passed over whole, so the reading is linear in the text but for
// parentheses nested inside one another, each of which a `((` may walk
// again. Nothing here bounds that alone: the text is at most heldMaxText
// (HostHeld reads no more), each byte a scan visits draws on r's budget and a
// scan that spends it stops (HostHeld says which other steps draw on it), the
// readers nest at most heldMaxNest deep, and the hook waits on the whole
// reading only until its own deadline.
func heldScan(r *heldRead, text string) heldScanResult {
	t := newHeldText(r, text)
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
	var groups []heldOpen
	var closed []heldGroup
	// opens and closes count the `{` or `}` words the current command opens
	// with: while either equals its word count, every word so far is that
	// brace.
	opens, closes := 0, 0
	// cond is whether a `[[` the reading saw open as a keyword has not yet
	// met its `]]`: no shell globs file names inside one, so a parenthesis
	// there, a regular expression's group (`[[ $b =~ ^(feature|release)/ ]]`),
	// is no glob qualifier, except one opening with `#`, which zsh globs
	// under extendedglob (`(#q…)`), and a `#` that would open a comment in
	// one is refused. condNext is a `[[` read where a command opens
	// and not yet followed by anything: a word or a `(` after it opens the
	// conditional, while a command that ends straight after it, `[[)` or
	// `[[ |`, makes it a case pattern, which opens nothing (`case x in x)
	// ;; [[) ;; esac; echo /dev/null(e:…:)` runs the qualifier in zsh).
	// funcClose is the `)` of `name()` opening a command, a function
	// definition in bash and zsh, so a `(` straight after it opens the
	// function's body, `f()(…)`, not qualifiers.
	cond, condNext, funcClose := false, false, -1
	// globClosed is a command the reading started at the close of a glob
	// group or an array's parenthesis: zsh reads a `[[` there as a word
	// (`echo /de(v|x) [[ x`), which runs only under nobadpattern, so it opens
	// no conditional and no function. contEnd is the index just past the
	// last line continuation, which every shell drops without ending the
	// word.
	globClosed, argClosed, contEnd := false, false, -1
	// assignPos is whether a `name=(` here would stand in assignment
	// position, where alone it opens an array: every word of the command so
	// far is a keyword that may stand before a command (heldCondOpens's,
	// before anything else), an assignment, or a declarator (heldDeclarators)
	// and its options. declared records the declarator, and keywords whether
	// only keywords stand before the word. Anywhere else zsh reads
	// `name=(` and `name+=(` as a glob group, whose qualifiers run
	// (dcn-2612170501579827). wordGroups counts the open groups that are an
	// array's, a glob group or a list after a command's words: inside one a
	// separator starts no command. globCloseAt is the `)` that last closed a
	// glob group or such a list, after which a `#` continues the word.
	// wordsBefore is whether the command already has words that a group's
	// close took out of cur.words (`echo a(.)`, `a=(x)`): a `(` after a blank
	// there stands after a command's words (`echo a(.) (a|x #y)`), which zsh
	// reads as one pattern word, never a subshell. Only a command's real
	// start clears it.
	assignPos, declared, keywords, wordGroups, globCloseAt, wordsBefore := true, false, true, 0, -1, false
	startCmd := func() {
		if wordGroups == 0 {
			assignPos, declared, keywords, wordsBefore = true, false, true, false
		}
	}

	endWord := func() {
		if !inWord {
			return
		}
		w.raw, w.value = raw.String(), val.String()
		if condNext {
			cond, condNext = true, false
		}
		// A `[[` is a keyword only where a command opens, after nothing but
		// keywords that may stand before one, and never inside a
		// parenthesis glob text opened (`/x([[)`), which zsh reads as a
		// pattern, nor inside an array's parentheses (`a=([[ …)`), whose
		// elements zsh globs, nor after the close of either (globClosed).
		switch {
		case !cond && w.raw == "[[" && argClosed:
			r.unsure(true)
		case !cond && w.raw == "[[" && !globClosed && !heldInGlobOrArray(r, groups) && heldCondOpens(cur.words):
			condNext = true
		case cond && w.raw == "]]":
			cond = false
		}
		// A brace opens or closes a group at the start of a command, and
		// straight after braces of its own kind: `{ {` opens two groups and
		// `} }` closes two, the second carrying both redirections. A `}`
		// closes a brace group only, never a subshell or an array's
		// parenthesis (`a=( } )`). Anywhere else in a command, while a brace
		// group is open, zsh reads a `}` as closing it and bash as a word, so
		// the reading does not choose.
		braceOpen := len(groups) > 0 && !groups[len(groups)-1].paren
		// A `{` inside an array assignment's parentheses is an element, not a
		// group, so the `[` after it still opens a key (`a=( { [k]=v )`).
		inArray := len(groups) > 0 && groups[len(groups)-1].keys
		switch {
		case w.raw == "{" && opens == len(cur.words) && !inArray:
			groups = append(groups, heldOpen{cmd: len(res.cmds)})
			opens++
		case w.raw == "}" && closes == len(cur.words) && braceOpen:
			closed = append(closed, heldGroup{start: groups[len(groups)-1].cmd, closer: len(res.cmds)})
			groups = groups[:len(groups)-1]
			closes++
		case w.raw == "}" && closes != len(cur.words) && braceOpen:
			r.unsure(true)
		}
		if n := len(cur.words); n > 0 && (cur.words[n-1].op == "<<" || cur.words[n-1].op == "<<-") {
			docs = append(docs, pending{cmd: len(res.cmds), delim: w.value, strip: cur.words[n-1].op == "<<-",
				quoted: strings.ContainsAny(w.raw, "'\"\\")})
		}
		cur.words = append(cur.words, w)
		if assignPos {
			_, assigns := heldAssignment(w)
			switch {
			case keywords && heldCondOpens([]heldWord{w}) && w.raw != "time":
			case assigns:
				keywords = false
			case !declared && heldDeclarators[w.raw]:
				declared, keywords = true, false
			case declared && (strings.HasPrefix(w.raw, "-") || strings.HasPrefix(w.raw, "+")):
			default:
				assignPos = false
			}
		}
		w = heldWord{}
		raw.Reset()
		val.Reset()
		inWord = false
	}
	endCmd := func(newPipe bool) {
		endWord()
		condNext, globClosed, argClosed = false, false, false
		if len(cur.words) > 0 {
			cur.line, cur.pipe = line, pipe
			res.cmds = append(res.cmds, cur)
		}
		cur = heldCmd{}
		opens, closes = 0, 0
		if newPipe {
			pipe++
		}
	}
	// bodySubsts records the substitutions in a here-document body whose
	// delimiter is unquoted, which the shell expands and runs: only a quoted
	// delimiter makes a body data.
	bodySubsts := func(body string) {
		bt := newHeldText(r, body)
		for k := 0; k < len(body) && r.spend(1); k++ {
			switch {
			case body[k] == '\\':
				k++
			case body[k] == '$' && heldDollarUnread(body, k):
				r.stop()
			case body[k] == '$' && k+1 < len(body) && body[k+1] == '$':
				k++
			case body[k] == '`' || body[k] == '$' && k+1 < len(body) && body[k+1] == '(':
				// The body is double-quote context, but only a `$(…)`, a
				// `$((…))` or a backtick in it is handed to a reader, and
				// neither of the first two reads that context; arithmetic
				// is double-quote context of its own (readArith). A `${…}`
				// in the body is walked byte by byte with the rest of it,
				// so nothing in it is passed over.
				s := bt.substIn(k, heldInContext)
				r.unsure(s.unsure)
				res.docParen = res.docParen || s.docParen
				r.spend(len(s.substs))
				res.substs = append(res.substs, s.substs...)
				k = s.end - 1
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
				r.spend(len(l) + 1)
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
	// the index of its last byte. q is the quoting it stands in.
	substitution := func(i int, q heldQuoting) int {
		s := t.substIn(i, q)
		r.unsure(s.unsure)
		res.docParen = res.docParen || s.docParen
		raw.WriteString(text[i:s.end])
		val.WriteString(text[i:s.end])
		w.dollar = w.dollar || text[i] == '$'
		// A substitution runs its text; an arithmetic or `${…}` expansion
		// runs the substitutions inside it.
		if len(s.substs) > 0 {
			w.subst = true
			r.spend(len(s.substs))
			res.substs = append(res.substs, s.substs...)
		}
		inWord = true
		return s.end - 1
	}

	for i := 0; i < len(text) && r.spend(1); i++ {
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
				case text[j] == '$' && (heldDollarUnread(text, j) || heldPidBracket(text, j)):
					r.stop()
				case strings.HasPrefix(text[j:], "$$"):
					// The shell's process id. Before a `{` the host held a
					// read-only grep for fourteen minutes on 14 Dec 2026;
					// before a `(` heldDollarUnread stops the reading, and
					// before a `[` heldPidBracket does.
					if j+2 < len(text) && text[j+2] == '{' {
						res.pidBrace = true
					}
					w.dollar = true
					raw.WriteString("$$")
					val.WriteString("$$")
					j++
				case text[j] == '`' || text[j] == '$' && j+1 < len(text) && (text[j+1] == '(' || text[j+1] == '{'):
					j = substitution(j, heldInString)
				case text[j] == '$' && j+1 < len(text) && (heldParamStart(text[j+1]) || heldBareBracket(text, j+1) >= 0):
					// A `[` straight after the name is a subscript to zsh.
					if b := heldBareBracket(text, j+1); b >= 0 {
						r.unsure(t.bracketUnsure(b, heldBracketQuoted))
					}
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
				contEnd = i + 1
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
		case c == '$' && heldDollarUnread(text, i):
			r.stop()
		case c == '$' && i+1 < len(text) && text[i+1] == '$':
			// The shell's process id, read whole, so the `$` after it opens
			// nothing (before a paren heldDollarUnread stopped the reading).
			w.dollar = true
			raw.WriteString("$$")
			val.WriteString("$$")
			inWord = true
			i++
			if i+1 < len(text) && text[i+1] == '[' {
				r.unsure(t.bracketUnsure(i+1, heldBracketBare))
			}
		case c == '`' || c == '$' && i+1 < len(text) && (text[i+1] == '(' || text[i+1] == '{'):
			i = substitution(i, heldBare)
		case c == '$' && heldTildeParam(text, i+1):
			// zsh globs the value, and a qualifier in it runs.
			r.unsure(true)
		case c == '$' && i+1 < len(text) && (heldParamStart(text[i+1]) || heldBareBracket(text, i+1) >= 0):
			// A `[` straight after the name is a subscript to zsh.
			if b := heldBareBracket(text, i+1); b >= 0 {
				r.unsure(t.bracketUnsure(b, heldBracketBare))
			}
			w.dollar = true
			raw.WriteByte('$')
			val.WriteByte('$')
			inWord = true
		case c == '<' && heldNumericRange(text, i):
			// zsh's numeric range glob, `<0-2>` or `<->`, inside a word or
			// opening one, which the reading would take for two
			// redirections and a process substitution after them
			// (`/dev/fd/<0-2>(e:…:)`), the qualifiers unchecked
			// (dcn-2612170501579827).
			r.unsure(true)
		case (c == '<' || c == '>') && i+1 < len(text) && text[i+1] == '(':
			i = substitution(i, heldBare)
		case c == '#' && !inWord:
			// Inside a conditional, while any group glob text opened or one
			// opened after a command's words is open, inside any group
			// nested in an array's parentheses, straight after any `(`, and
			// straight after the `)` that closed a glob group or a list, zsh
			// may read the mark as a pattern's or the word's
			// (`[[ x == (#i)abc ]]`, `/dev/nul(#|l)`, `echo (#i)x`,
			// `/dev/nul(l|(x #b))`, `a=( (M| #b))`, `/dev/nul(l)#`, which
			// run the rest of their line under nonomatch, extendedglob or
			// when a file matches), where a comment would take the closing
			// brackets or parenthesis with it: the reading cannot be sure
			// which it is (dcn-2612170501579827). At an array's own top
			// level, between its elements, a comment reads on.
			r.unsure(cond || condNext || heldCommentInWord(r, groups) || i > 0 && (text[i-1] == '(' || i-1 == globCloseAt) || heldGluedByContinuation(text, i))
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case c == ' ' || c == '\t':
			endWord()
		case c == '\n':
			endCmd(true)
			startCmd()
			if len(docs) > 0 {
				i = readDocs(i)
			}
			line++
		case c == '(' && i+1 < len(text) && text[i+1] == '(' && t.arith(i).arith:
			// An arithmetic command, `(( … ))`, is one word: a `<<` in it
			// is a shift and opens no here-document, and a substitution in
			// it runs. One that does not close with `))` is a subshell in a
			// subshell, read by the case below.
			endWord()
			a := t.arith(i)
			r.unsure(a.unsure)
			end := a.end
			res.docParen = res.docParen || a.docParen
			raw.WriteString(text[i:end])
			val.WriteString(text[i:end])
			w.dollar = strings.Contains(text[i:end], "$")
			if len(a.substs) > 0 {
				w.subst = true
				r.spend(len(a.substs))
				res.substs = append(res.substs, a.substs...)
			}
			inWord = true
			endWord()
			i = end - 1
		case c == '(':
			// A `((` that is no arithmetic but met an apostrophe leaves the
			// reading unsure, as readSubst's does.
			if i+1 < len(text) && text[i+1] == '(' {
				r.unsure(t.arith(i).unsure)
			}
			// A continuation straight after it may split a `((`
			// (heldContinues).
			r.unsure(heldContinues(text, i+1))
			// A continuation straight before it glues it to what stands
			// before the continuation (`/de(v)\` newline `(…)`), which the
			// byte before it no longer shows (dcn-2612170501579827).
			r.unsure(i == contEnd)
			// `name=(` opens an array only in assignment position
			// (assignPos); anywhere else it is a glob group, whose key-shaped
			// elements bash may still read as an array's (`declare x a=(…)`),
			// so keys records the shape either way.
			keys := inWord && heldArrayOpen(raw.String())
			// A word straight after a redirection operator is its target,
			// which zsh never reads as an array (`<a=(e:…:) :` runs the
			// qualifier when a file `a=` exists), whatever stands before it.
			target := len(cur.words) > 0 && cur.words[len(cur.words)-1].op != ""
			array := keys && assignPos && !target
			// `name()` and `name ()` opening a command, one name and nothing
			// else, define a function in bash and zsh: the parentheses open
			// its body's command, not qualifiers nor a pattern, whether a
			// blank stands before them or not (`cleanup () { [[ -d $t ]];
			// }`). After an earlier group's close in the same command
			// (wordsBefore) the name is a word of that command.
			funcParen := i+1 < len(text) && text[i+1] == ')' && !globClosed && !wordsBefore &&
				(inWord && heldName(raw.String()) && len(cur.words) == opens ||
					!inWord && len(cur.words) == opens+1 && heldFuncName(cur.words[opens].raw))
			// Inside a word, and straight after a `)` (`/de(v)(…)`,
			// `/dev/(null|sda)(…)`), zsh reads it as glob qualifiers, whose
			// `e` and `+` run code (heldQualifierRuns), except inside a
			// `[[ … ]]` and after a function definition's `()`. zsh globs a
			// group opening with `#q` inside a conditional under
			// extendedglob (`[[ -n x(#qe:…:) ]]`), so that one is checked
			// there too.
			if condNext {
				// `[[ ( … ) ]]` and `[[ x(…) ]]` open the conditional too.
				cond, condNext = true, false
			}
			glob := !funcParen && (inWord && !array || !inWord && i > 0 && text[i-1] == ')' && i-1 != funcClose)
			r.unsure(glob && (!cond || strings.HasPrefix(text[i+1:], "#")) && heldQualifierRuns(r, text, i))
			// A `(` after a command's words, not after keywords alone, is a
			// pattern to zsh (`echo (a|b)`) and a syntax error to bash, and
			// so is one after a group that closed in the same command
			// (wordsBefore), whose words cur.words no longer holds.
			arg := !funcParen && !inWord && !glob && (len(cur.words) > 0 && !heldCondOpens(cur.words) || wordsBefore)
			if funcParen {
				funcClose = i + 1
			}
			endCmd(true)
			groups = append(groups, heldOpen{cmd: len(res.cmds), paren: true, array: array, glob: glob, arg: arg,
				keys: keys, assign: assignPos, declared: declared})
			// Inside an array, a glob group or a list, every word is an
			// element or a pattern's; a subshell opens a command.
			if array || glob || arg {
				wordGroups++
				assignPos = false
			} else {
				startCmd()
			}
		case c == ')':
			endCmd(true)
			// A `)` closes a subshell only: one that would close a brace
			// group closes an array's or a case pattern's parenthesis.
			if n := len(groups); n > 0 && groups[n-1].paren {
				g := groups[n-1]
				closed = append(closed, heldGroup{start: g.cmd, closer: len(res.cmds), paren: true})
				// After a glob group or an array the command goes on: zsh
				// reads a `[[` there as a word. After a list it may be a
				// short for's body (`for x (a b) [[ … ]]`) or go on as a word
				// (`echo (a|b) [[ x`), and the reading refuses the `[[`
				// (argClosed). A `#` straight after a glob group or a list is
				// the word's (globCloseAt).
				globClosed, argClosed = g.glob || g.array, g.arg
				if g.glob || g.arg {
					globCloseAt = i
				}
				groups = groups[:n-1]
				if g.glob || g.array || g.arg {
					wordGroups--
				}
				// An array's close leaves the command in assignment position
				// where it was (`a=(x) b=(y)`); a function's `()` opens a
				// command, its body, though a `#` straight after it may still
				// be read as the word's (globCloseAt); any other close leaves
				// a word behind. Either way the command now has words
				// (wordsBefore).
				switch {
				case g.array:
					assignPos, declared, keywords, wordsBefore = g.assign, g.declared, false, true
				case i == funcClose:
					startCmd()
					globCloseAt = i
				default:
					assignPos, wordsBefore = false, true
				}
			} else {
				// A case pattern's close opens a command.
				startCmd()
			}
		case c == ';':
			endCmd(true)
			startCmd()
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
			startCmd()
		case c == '|':
			if i+1 < len(text) && text[i+1] == '|' {
				i++
				endCmd(true)
				startCmd()
				continue
			}
			if i+1 < len(text) && text[i+1] == '&' {
				i++
			}
			endCmd(false)
			startCmd()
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
			// A word that opens with a name and a `[` may be an
			// assignment to a subscript, which is arithmetic.
			if c == '[' && inWord && heldName(raw.String()) {
				r.unsure(t.bracketUnsure(i, heldBracketAssign))
			}
			// An element of an array assignment that opens with a `[` is a
			// key, `a=([k]=v)`, which bash evaluates once more for an
			// indexed array, so a substitution a quote hid runs; it is read
			// as an assignment's subscript is.
			if c == '[' && !inWord && len(groups) > 0 && groups[len(groups)-1].keys {
				r.unsure(t.bracketUnsure(i, heldBracketAssign))
			}
			raw.WriteByte(c)
			val.WriteByte(c)
			inWord = true
		}
	}
	endCmd(true)
	// A redirection on a group writes what every command in it prints: `}`
	// opens the command that carries it, and after a `)` the next command
	// carries it when it starts with the redirection. Nested groups can mark a
	// command once per group around it, so each mark draws on the budget.
	for _, g := range closed {
		if g.closer >= len(res.cmds) {
			continue
		}
		c := res.cmds[g.closer]
		if !r.spend(len(c.words)) {
			break
		}
		if g.paren && (len(c.words) == 0 || c.words[0].op == "") || !heldWritesFile(c.words, -1) {
			continue
		}
		if !r.spend(g.closer - g.start) {
			break
		}
		for k := g.start; k < g.closer; k++ {
			res.cmds[k].groupWrites = true
		}
	}
	return res
}

// heldOpen is a brace group or subshell still open: the index of its first
// command, whether a parenthesis opened it, whether that parenthesis opens
// an array assignment's elements (`a=(`), whether it stands in glob text
// (`/de(v)`, `)(`), where zsh reads a pattern or qualifiers, and whether it
// stands after a command's words (`echo (a|b)`), where zsh reads a pattern.
type heldOpen struct {
	cmd                     int
	paren, array, glob, arg bool
	// keys records a `name=(` opening, an array's or a glob group's, whose
	// elements may carry keys to bash (`[k]=v`); assign and declared are the
	// assignment position the command stood in before it, which an array's
	// close restores.
	keys, assign, declared bool
}

// heldCondOpens reports whether a `[[` after words would open a conditional
// expression: where a command opens, after nothing but keywords that may
// stand before one (`if [[`, `while ! [[`, `{ [[`).
func heldCondOpens(words []heldWord) bool {
	// `function f {` opens a body as `{` does (`function f { [[ … ]]; }`).
	if len(words) >= 3 && words[0].raw == "function" && words[2].raw == "{" {
		words = words[2:]
	}
	for _, w := range words {
		switch w.raw {
		case "{", "!", "if", "then", "elif", "else", "do", "while", "until", "time":
		default:
			return false
		}
	}
	return true
}

// heldInGlobOrArray reports whether any group still open is a parenthesis
// glob text opened, an array's or a list after a command's words (the short
// for's and foreach's), inside which zsh reads a `[[` as a pattern or an
// element, never a keyword. The walk draws on r's budget, and one that
// spends it reports true.
func heldInGlobOrArray(r *heldRead, groups []heldOpen) bool {
	if !r.spend(len(groups)) {
		return true
	}
	for _, g := range groups {
		if g.glob || g.array || g.arg {
			return true
		}
	}
	return false
}

// heldCommentInWord reports whether a `#` after a blank may be a pattern's
// rather than a comment's: while any group still open is a glob group or a
// list after a command's words, or is nested inside an array's parentheses,
// where zsh reads the whole nested group, blanks included, as one pattern.
// At an array's own top level the mark opens a comment. The walk draws on
// r's budget, and one that spends it reports true.
func heldCommentInWord(r *heldRead, groups []heldOpen) bool {
	if !r.spend(len(groups)) {
		return true
	}
	inArray := false
	for _, g := range groups {
		if g.glob || g.arg || inArray {
			return true
		}
		inArray = g.array
	}
	return false
}

// heldDeclarators are the commands whose assignment arguments open arrays
// as a bare assignment does (`typeset -a a=(x y)`, `local a=(x)`).
var heldDeclarators = map[string]bool{
	"typeset": true, "declare": true, "local": true, "export": true, "readonly": true, "integer": true, "float": true,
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

// heldText is one text being read, with each substitution and each `((` in it
// kept by offset once read, so none is read twice however the readers reach
// it: before this, the substitution and arithmetic readers called each other
// afresh and the work doubled at each level of nesting.
type heldText struct {
	r      *heldRead
	text   string
	substs map[heldSubstAt]heldSubstRead
	ariths map[int]heldArithRead
	// nest is how deep the readers are inside one another now.
	nest int
}

// heldSubstAt is where a substitution opens and the quoting it stands in.
type heldSubstAt struct {
	i int
	q heldQuoting
}

// heldQuoting is the quoting a substitution stands in. Every value but
// heldBare is double-quote context, which changes how a `${…}` reads an
// apostrophe; they differ in what the shells do with `\"` between backticks
// (heldUnescapeBackticks).
type heldQuoting uint8

const (
	// heldBare: unquoted, or directly inside a `$(…)`, which opens quoting
	// afresh. Both shells leave `\"` between backticks.
	heldBare heldQuoting = iota
	// heldInString: directly in a double-quoted string. Both shells take the
	// backslash off `\"` between backticks.
	heldInString
	// heldInBrace: inside a `${…}` in double-quote context. zsh takes the
	// backslash off `\"` between backticks and bash does not.
	heldInBrace
	// heldInContext: other double-quote context, arithmetic or an unquoted
	// here-document's body. Both shells leave `\"` between backticks.
	heldInContext
	// heldInArithString: in a double-quoted span in arithmetic, a subscript
	// or an offset, a string to bash and characters to zsh. bash 5 takes the
	// backslash off `\"` between backticks and zsh does not (bash 3.2 keeps
	// it in `$((…))`); either way the shells part somewhere.
	heldInArithString
)

// heldSplitsEscapedQuote reports whether the shells read `\"` between
// backticks apart in the quoting q, so the reading refuses one there.
func heldSplitsEscapedQuote(q heldQuoting) bool {
	return q == heldInBrace || q == heldInArithString
}

func newHeldText(r *heldRead, text string) *heldText {
	return &heldText{r: r, text: text, substs: map[heldSubstAt]heldSubstRead{}, ariths: map[int]heldArithRead{}}
}

// heldSubstRead is a substitution or expansion read: the index just past it;
// the texts it runs (its own for a `$(…)`, a backtick or a process
// substitution, those inside it for an arithmetic or a `${…}` expansion);
// whether a here-document delimiter line in it goes on to a `)`; and unsure,
// whether it holds an apostrophe in arithmetic, or in a `${…}` in double-quote
// context, which zsh reads as a character and bash may read as a quote. The
// reader that started the reading stops it there as unreadable
// (heldRead.unsure), rather than choose a shell's reading.
type heldSubstRead struct {
	end      int
	substs   []string
	docParen bool
	unsure   bool
}

// heldArithRead is a `((` read: the index just past the close of its first
// `(`, the texts of the substitutions in it, whether it is arithmetic, and
// docParen and unsure as for heldSubstRead.
type heldArithRead struct {
	end      int
	substs   []string
	arith    bool
	docParen bool
	unsure   bool
}

// unsure stops the reading as unreadable when u: the text holds an
// apostrophe whose reading depends on the shell.
func (r *heldRead) unsure(u bool) {
	if u {
		r.stop()
	}
}

// substIn is the substitution or expansion that opens at text[i], in the
// quoting q, read once. Past heldMaxNest readers deep it stops the reading
// and runs to the end.
func (t *heldText) substIn(i int, q heldQuoting) heldSubstRead {
	at := heldSubstAt{i, q}
	if s, ok := t.substs[at]; ok {
		return s
	}
	if t.nest >= heldMaxNest {
		t.r.stop()
		return heldSubstRead{end: len(t.text)}
	}
	t.nest++
	s := t.readSubst(i, q)
	t.nest--
	t.substs[at] = s
	return s
}

// arith is the `((` at text[k], read once, and bounded as substIn is. Its
// reading does not depend on double quotes around it: arithmetic is read in
// double-quote context wherever it stands (readArith).
func (t *heldText) arith(k int) heldArithRead {
	if a, ok := t.ariths[k]; ok {
		return a
	}
	if t.nest >= heldMaxNest {
		t.r.stop()
		return heldArithRead{end: len(t.text)}
	}
	t.nest++
	a := t.readArith(k)
	t.nest--
	t.ariths[k] = a
	return a
}

// readSubst reads the substitution or expansion that opens at text[i] (`$(`,
// `$((`, `${`, a backtick, `<(`, `>(`). One that never closes runs to the
// end of the text. A substitution inside a `$(…)` is passed over whole, read
// once by subst; an arithmetic expansion ends where readArith ends it. dq is
// whether it stands in double-quote context (inside double quotes or inside
// arithmetic): there zsh reads a
// `${…}`'s apostrophe as a character (`"${X:-it's}"`) and bash may read it
// as a quote, so one there makes the reading unsure, and it goes on as zsh's;
// a `$(…)` opens quoting afresh. The context reaches every `${…}` inside a
// `${…}`; arithmetic is double-quote context of its own (readArith). q is
// the quoting it stands in (heldQuoting); dq is any but heldBare.
func (t *heldText) readSubst(i int, q heldQuoting) heldSubstRead {
	text, r := t.text, t.r
	dq := q != heldBare
	if text[i] == '`' {
		j := i + 1
		for ; j < len(text) && text[j] != '`' && r.spend(1); j++ {
			if text[j] == '\\' {
				j++
			}
		}
		end := min(j+1, len(text))
		inner := text[min(i+1, end):min(j, len(text))]
		if heldSplitsEscapedQuote(q) && strings.Contains(inner, `\"`) {
			// One shell takes the backslash off and the other does not.
			return heldSubstRead{end: end, unsure: true}
		}
		return heldSubstRead{end: end, substs: []string{heldUnescapeBackticks(r, inner, q == heldInString)}}
	}
	open, close := text[i+1], byte(')')
	if open == '{' {
		close = '}'
	}
	runs := open == '('
	if open == '{' && i+2 < len(text) && strings.IndexByte(" \t\n|", text[i+2]) >= 0 {
		// bash 5.3's command substitution in braces, `${ cmd; }` or
		// `${| cmd; }`, runs its text as `$(…)` does; zsh and older bash
		// refuse the line. It is read as a command.
		runs = true
	}
	// literalApostrophe: a `${…}` inside double quotes, and any `${…}` in it.
	literalApostrophe := dq && !runs
	var s heldSubstRead
	if runs && i+2 < len(text) && text[i+2] == '(' {
		// `$((` is arithmetic when it closes with `))`; otherwise it is a
		// substitution whose command opens with a subshell, read again below.
		// An apostrophe the arithmetic reading met leaves it unsure either
		// way: which one it is may turn on that apostrophe.
		a := t.arith(i + 1)
		if a.arith {
			return heldSubstRead{end: a.end, substs: a.substs, docParen: a.docParen, unsure: a.unsure}
		}
		s.unsure = a.unsure
	}
	keep := func(n heldSubstRead) {
		s.docParen = s.docParen || n.docParen
		s.unsure = s.unsure || n.unsure
		if !runs {
			r.spend(len(n.substs))
			s.substs = append(s.substs, n.substs...)
		}
	}
	if runs && heldContinues(text, i+2) {
		// A continuation straight after `$(` may split a `$((` the test
		// above did not see (heldContinues).
		r.stop()
	}
	depth := 0
	// braces counts the bare `{` inside a brace expansion not yet closed, and
	// shellClose is the `}` where bash closes it, the first one met while a
	// bare `{` was open, or -1 when none was.
	braces, shellClose := 0, -1
	// subscript counts the `[` of a `${…}`'s subscript not yet closed: what
	// stands in one is arithmetic to zsh. A subscript opens at the `[`
	// straight after the parameter's name (heldSubscriptAt), at a `[`
	// straight after a subscript's close (zsh reads a chain, `${a[1][2]}`),
	// and at the `[` straight after a bare parameter inside (`${u:-$a[1]}`,
	// bracket), which zsh subscripts too; a `[` anywhere else in a `${…}`
	// (`${x:-[a]}`, `${v//[ab]/}`) is a character or a pattern's bracket,
	// and counts only inside an open subscript. With no plain name, or after
	// flags whose end the reading cannot place, every `[` counts
	// (everyBracket), and so does every `[` after a subscript has closed
	// (chained), which bash 3.2 reads as another subscript after a string
	// (`${a[1]"$b"[…]}`). next is where a subscript or an offset's colon may
	// stand: just past the name or a subscript. Nothing before from, zsh's
	// flags, is either (heldSubscriptAt).
	subscript := 0
	next, everyBracket, from, chained := -1, false, i+2, false
	if !runs {
		var evaluates bool
		next, everyBracket, from, evaluates = heldSubscriptAt(text, i+2)
		// zsh parses the text of some flags again, where an apostrophe
		// quotes nothing (heldFlagsEnd).
		s.unsure = s.unsure || evaluates
	}
	// wordAt is where the word of `${x-…}`, `${x:-…}` and their `+`, `=` and
	// `?` kin starts, straight after the operator that follows the name or
	// its subscript (`${a[2]:-…}`), or -1 when no such operator follows
	// them. zsh reads `=(…)` there as a process substitution (`${b:-=(…)}`,
	// `${x:==(…)}`), and a `(` there as a pattern or as qualifiers on an
	// empty pattern, which match no file, so nothing they hold runs, where
	// the `${` opens a word of its own (wordOpens); glued to text before it
	// (`/dev/null${x:-(e:…:)}`) the qualifiers apply to that text and run.
	// Where no plain name opens the expansion (`${@:-=(…)}`, everyBracket),
	// the word's start is not placed, and a `=(` anywhere in it is refused.
	wordAfter := func(p int) int {
		if runs || p < 0 {
			return -1
		}
		if p < len(text) && text[p] == ':' {
			p++
		}
		if p < len(text) && strings.IndexByte("-+=?", text[p]) >= 0 {
			return p + 1
		}
		return -1
	}
	wordAt := wordAfter(next)
	// A separator a backslash escapes, a line continuation's newline among
	// them, glues the `${` to the text before it (`./a\;${x:-(…)}`), and a
	// continuation straight before an unquoted `${` is refused outright
	// (dcn-2612170501579827).
	wordOpens := i == 0 || strings.IndexByte(" \t\n;&|", text[i-1]) >= 0 && !heldEscaped(text, i-1)
	if !runs && !dq && i > 0 && text[i-1] == '\n' && heldEscaped(text, i-1) {
		s.unsure = true
	}
	// afterSubst is the byte just past the last substitution passed over
	// whole inside a `$(…)`: a `#` there continues the word, as in
	// `$(date)#x`, and opens no comment.
	afterSubst := -1
	bracket := -1
	// offset records the offset and length of `${x:offset:length}`, which
	// every shell reads as arithmetic: a colon where a subscript may stand
	// (anywhere, with everyBracket) opens it unless `-`, `=`, `?` or `+`
	// follows, which make the word after it a word to both shells. The
	// offset is read as a subscript is. modifier records an offset that
	// opens with a letter or `#`, which zsh reads as a modifier or a filter
	// (`${PWD:gs/\//_/}`, `${arr:#*\.go}`) and bash as an offset: a
	// backslash before a heldKeyByte there escapes nothing either shell
	// runs, so it reads on.
	offset, modifier := false, false
	j := i + 1
	// docs are the here-documents opened on the current line of a `$(…)`,
	// whose bodies are data up to their delimiters: an apostrophe or a `)`
	// in one is text, never shell.
	var docs []heldDocDelim
	for ; j < len(text); j++ {
		if !r.spend(1) {
			j = len(text)
			break
		}
		c := text[j]
		arithmetic := subscript > 0 || offset
		switch {
		case c == '\\':
			// zsh reads a backslash in arithmetic as a character (readArith).
			// In a modifier, one before a heldKeyByte escapes nothing that
			// either shell runs.
			plain := modifier && subscript == 0 && j+1 < len(text) && heldKeyByte(text[j+1])
			s.unsure = s.unsure || arithmetic && !plain
			// A line continuation in a `${…}`, which every shell drops, can
			// stand between `${` and its flags, inside them, or between the
			// name and a subscript or an offset, where it moves what the
			// reading looks for off the byte it looks at
			// (`${s\` newline `:' … '}`).
			s.unsure = s.unsure || !runs && heldContinues(text, j)
			j++
		case c == '$' && heldDollarUnread(text, j):
			r.stop()
		case c == '$' && j+1 < len(text) && text[j+1] == '$':
			// The process id, then whatever follows it as text; a `[`
			// straight after it is a subscript to zsh.
			j++
			if !runs && j+1 < len(text) && text[j+1] == '[' {
				bracket = j + 1
			}
		case !runs && c == '$' && heldTildeParam(text, j+1):
			// zsh globs the value, and a qualifier in it runs
			// (heldTildeParam); refused in double quotes too.
			s.unsure = true
		case runs && c == '#' && j != afterSubst && (j == i+2 || strings.IndexByte(" \t\n;&|()<>", text[j-1]) >= 0):
			// A `#` that starts a word inside a command substitution opens a
			// comment to the end of the line in every shell, where a `)`
			// closes nothing (`$(echo a # )` newline `… )`). The reading is
			// sure of one only at the substitution's top level, after an
			// unescaped blank, newline or `;`; after an escaped separator, a
			// parenthesis or any other operator a shell may read the mark
			// as a word's or a pattern's (`$(echo a\;#b)`,
			// `$(echo /dev/nul(#|l))`), and the reading refuses
			// (dcn-2612170501579827).
			sure := depth == 1 && (j == i+2 || strings.IndexByte(" \t\n;", text[j-1]) >= 0 && !heldEscaped(text, j-1))
			s.unsure = s.unsure || !sure
			k := strings.IndexByte(text[j:], '\n')
			if k < 0 {
				r.spend(len(text) - j)
				j = len(text)
				break
			}
			r.spend(k)
			j += k - 1
		case !runs && !literalApostrophe && c == '(' && j >= from && j > i+2 && subscript == 0 && !offset && !(j == wordAt && wordOpens) && heldQualifierRuns(r, text, j):
			// An unquoted word's glob qualifiers (heldQualifierRuns):
			// zsh globs a default's text (`${x:-*(e:'…':)}`).
			s.unsure = true
		case !runs && c == '$' && j+1 < len(text) && (heldParamStart(text[j+1]) || heldBareBracket(text, j+1) >= 0):
			// A bare parameter: a `[` straight after its name, or its
			// prefixed name, is a subscript to zsh (heldBareBracket).
			if b := heldBareBracket(text, j+1); b >= 0 {
				bracket = b
				j = b - 1
			} else {
				j = heldParamEnd(text, j+1) - 1
			}
		case c == '\n':
			if len(docs) > 0 {
				next, paren := heldSkipDocs(text, j, docs)
				r.spend(next - j)
				j = next
				s.docParen = s.docParen || paren
				docs = nil
			}
		case j > i+1 && (c == '`' || c == '$' && j+1 < len(text) && (text[j+1] == '(' || text[j+1] == '{')):
			// A substitution or expansion inside, passed over whole. A
			// `${…}` runs the substitutions in it (`${X:-$(cmd)}`); a
			// `$(…)`'s whole text is read again, so its own are not kept.
			inner := heldBare
			if literalApostrophe {
				inner = heldInBrace
			}
			n := t.substIn(j, inner)
			keep(n)
			if arithmetic && c == '$' && text[j+1] == '{' {
				// zsh reads a nested expansion's word in a subscript or an
				// offset by the arithmetic rules (heldNestedRuns).
				r.spend(n.end - j)
				s.unsure = s.unsure || heldNestedRuns(text[j:n.end])
			}
			afterSubst = n.end
			j = n.end - 1
			continue
		case !runs && !literalApostrophe && c == '<' && heldNumericRange(text, j):
			// zsh's numeric range glob in an unquoted expansion's word, which
			// zsh globs (heldNumericRange).
			s.unsure = true
		case !runs && (c == '<' || c == '>' || c == '=' && j == wordAt && !literalApostrophe) && j+1 < len(text) && text[j+1] == '(':
			// A process substitution in a `${…}`'s word or subscript, which
			// bash runs (`${b:-<(…)}`). bash 5.3 nests it and bash 3.2 and
			// zsh close the expansion at the first `}` in it, and in double
			// quotes run nothing, so the reading refuses it there, and
			// unquoted where its text holds a `}`, a quote or a backtick,
			// at which the shells part. zsh's `=(…)` at the start of the
			// word (wordAt) is one too (`${b:-=(…)}`, `${x:==(…)}`), read
			// the same way; in double quotes it runs nothing, bash never
			// runs it, and anywhere else unquoted the case below refuses it.
			if literalApostrophe {
				s.unsure = true
				break
			}
			n := t.substIn(j, heldBare)
			keep(n)
			r.spend(n.end - j)
			s.unsure = s.unsure || strings.ContainsAny(text[j:n.end], "}'\"`")
			j = n.end - 1
			continue
		case !runs && !literalApostrophe && c == '=' && j+1 < len(text) && text[j+1] == '(':
			// zsh runs `=(…)` in more places in an unquoted expansion than
			// the start of its word: after `::=` (`${b::==(…)}`), in a
			// replacement (`${b/a/=(…)}`), and wherever no plain name places
			// the word's start (`${@:-=(…)}`). Anywhere but wordAt the reading
			// refuses it, the assigning operator's own `=` before a paren
			// included (`${x:=(…)}`) (dcn-2612170501579827).
			s.unsure = true
		case runs && j > i+1 && c == '(' && j+1 < len(text) && text[j+1] == '(':
			// An arithmetic command inside: its `<<` is a shift, which
			// opens no here-document. An apostrophe met leaves the reading
			// unsure whether or not the `((` proves arithmetic, as above.
			a := t.arith(j)
			s.unsure = s.unsure || a.unsure
			if a.arith {
				s.docParen = s.docParen || a.docParen
				j = a.end - 1
				continue
			}
			depth++
		case c == '<' && strings.HasPrefix(text[j:], "<<<"):
			// A here-string opens no here-document.
			j += 2
		case c == '<' && runs && strings.HasPrefix(text[j:], "<<"):
			d, next := heldDocDelimAt(text, j)
			docs = append(docs, d)
			j = next - 1
		case c == '\'' && literalApostrophe:
			// zsh's reading, a character; bash may read a quote.
			s.unsure = true
		case c == '\'' && arithmetic:
			// A subscript in a `${…}` is arithmetic to zsh, and an offset
			// to every shell: an apostrophe there is a character to one
			// shell and a quote to another, so only a span of heldKeyBytes,
			// which both read alike (`${m['key']}`), reads on.
			k := strings.IndexByte(text[j+1:], '\'')
			if k < 0 || !heldKeySpan(text[j+1:j+1+k]) {
				s.unsure = true
				break
			}
			r.spend(k)
			j += k + 1
		case !runs && c == '[' && j >= from && (j == next || j == bracket || everyBracket || chained || subscript > 0):
			subscript++
		case !runs && c == ']' && subscript > 0:
			subscript--
			if subscript == 0 {
				next, chained = j+1, true
				wordAt = wordAfter(next)
			}
		case !runs && c == ':' && !offset && subscript == 0 && depth == 1 && j >= from && (j == next || everyBracket):
			offset = j+1 >= len(text) || strings.IndexByte("-=?+", text[j+1]) < 0
			modifier = offset && j+1 < len(text) && (text[j+1] == '#' || text[j+1] >= 'a' && text[j+1] <= 'z' || text[j+1] >= 'A' && text[j+1] <= 'Z')
		case c == '"' && arithmetic:
			// A string in arithmetic is held to the arithmetic rules
			// (readArith): bash takes the backslash off `\"` between
			// backticks in it and zsh does not, and only a span of
			// heldKeyBytes, parameters and substitutions reads on.
			end, bare := t.dquote(j, heldInArithString, true, keep)
			s.unsure = s.unsure || bare
			j = end
		case c == '\'':
			// A quoted string inside `$(…)` or `${…}` may hold a `)` or a
			// `}` that closes nothing.
			if k := strings.IndexByte(text[j+1:], '\''); k >= 0 {
				r.spend(k)
				j += k + 1
			} else {
				j = len(text)
			}
		case c == '"':
			// A string here is a string to both shells: only arithmetic
			// reads a double quote as a character. In a `${…}` in
			// double-quote context, zsh takes the backslash off `\"`
			// between backticks in it and bash does not.
			sq := heldInString
			if literalApostrophe {
				sq = heldInBrace
			}
			j, _ = t.dquote(j, sq, false, keep)
		case c == open && open == '{' && j > i+1 && !runs && (q == heldInString || q == heldInBrace):
			// In double quotes all three shells read a bare `{` as a
			// character and close at the first `}` (`"${x:-{a} b}"`).
		case c == open:
			depth++
			if open == '{' && j > i+1 {
				braces++
			}
		case c == close:
			depth--
			if braces > 0 {
				braces--
				if shellClose < 0 {
					shellClose = j
				}
			}
		}
		if depth == 0 {
			break
		}
	}
	s.end = min(j+1, len(text))
	if shellClose >= 0 && strings.Trim(text[shellClose+1:s.end], "}") != "" {
		// A bare `{` in a `${…}` (`${x:-{}`) is nesting to zsh outside double
		// quotes and to this reading, and a character to bash and to zsh in
		// double quotes, which close the expansion at the first `}`. Where the
		// two closes are apart by more than closing braces, the text between
		// them is a word to one shell and commands to another, so the reading
		// does not choose.
		s.unsure = true
	}
	if runs {
		s.substs = []string{text[min(i+2, s.end):min(j, len(text))]}
	}
	return s
}

// dquote reads the double-quoted string that opens at text[j], passing over
// each substitution in it whole and handing it to each, and is the index of
// its closing quote, or the end of the text when none comes. bare reports
// whether the string, outside its substitutions and parameters (`$x`, `$#`,
// `$1`), holds anything but word characters and spaces, or never closes:
// the allowlist a span directly in arithmetic is held to
// (dcn-2612160929506311), where a reader that took the quote as a character,
// as zsh does, may read the rest as shell. A live `$[` or `$` before a line
// continuation in the string stops the reading (heldDollarUnread). q is the
// quoting each substitution in the string is read in: the shells read `\"`
// between backticks alike only in a plain string (heldInString). key widens
// the allowlist to every heldKeyByte and `&`, for a span in a subscript or an
// offset, where a key such as `"a.b"`, `"$d/$f"` or a URL's query is
// everyday text. In a string in arithmetic, a subscript or an offset
// (heldInArithString), a nested `${…}` is held to heldNestedRuns.
func (t *heldText) dquote(j int, q heldQuoting, key bool, each func(heldSubstRead)) (end int, bare bool) {
	text := t.text
	for k := j + 1; k < len(text); k++ {
		if !t.r.spend(1) {
			return len(text), true
		}
		switch c := text[k]; {
		case c == '\\':
			bare = true
			k++
		case c == '"':
			return k, bare
		case c == '$' && (heldDollarUnread(text, k) || heldPidBracket(text, k)):
			t.r.stop()
			return len(text), true
		case c == '`' || c == '$' && k+1 < len(text) && (text[k+1] == '(' || text[k+1] == '{'):
			n := t.substIn(k, q)
			each(n)
			if q == heldInArithString && c == '$' && text[k+1] == '{' {
				// A string in arithmetic, a subscript or an offset is
				// characters to zsh, so a nested expansion's word in it is
				// read by the arithmetic rules around it (heldNestedRuns).
				t.r.spend(n.end - k)
				bare = bare || heldNestedRuns(text[k:n.end])
			}
			k = n.end - 1
		case c == '$' && k+1 < len(text) && (heldParamStart(text[k+1]) || heldBareBracket(text, k+1) >= 0):
			// A `[` straight after the name is a subscript to zsh.
			if b := heldBareBracket(text, k+1); b >= 0 && t.bracketUnsure(b, heldBracketQuoted) {
				t.r.stop()
				return len(text), true
			}
			k++
		case heldWordByte(c) || c == ' ' || key && (heldKeyByte(c) || c == '&'):
			// An ampersand in a key's string (`m=(["a?b=1&c"]=v)`) is a
			// character to bash and zsh alike, and in arithmetic an
			// operator, which runs nothing.
		default:
			bare = true
		}
	}
	return len(text), true
}

// readArith reads the parentheses that open at text[k], the first of a `((`.
// They are arithmetic only when the second `(` closes on the byte before the
// first's close (`(( … ))`); anything else, `((rm x); true)`, is a subshell
// inside a subshell. A substitution in them, double-quoted or not, is passed
// over whole and recorded, since arithmetic runs it. Shells read arithmetic
// as if it stood in double quotes, whether or not it does: an apostrophe in
// it is no quote, and a substitution between two apostrophes runs. So an
// apostrophe in them, or in a `${…}` in them, which is read in double-quote
// context, is read as a character and makes the reading unsure: no valid
// arithmetic holds one, and whether a `((` holding one is arithmetic or a
// subshell may turn on it. The reading of them is an allowlist
// (dcn-2612160929506311), since each hazard list missed a character the two
// shells read apart. A double quote in them is a character to zsh and opens
// a string to bash: the string is read for its substitutions, and reads on
// only when, outside them and its parameters, it holds word characters and
// spaces alone (dquote), as a quoted operand does (`(( "$n" > 0 ))`); any
// other string makes the reading unsure, and so does a `((` that met a double
// quote and proves no arithmetic, since zsh may have counted what bash
// quoted. A backslash in them makes the reading unsure too: zsh counts an
// escaped `(` and reads a subshell. A live `$[` or `$` before a line
// continuation stops the reading (heldDollarUnread).
func (t *heldText) readArith(k int) (a heldArithRead) {
	text, r := t.text, t.r
	metQuote := false
	defer func() {
		if metQuote && !a.arith {
			a.unsure = true
		}
	}()
	record := func(n heldSubstRead) {
		// Each text carried up from a nested reading is paid for, so nesting
		// cannot copy lists upward for free.
		r.spend(len(n.substs))
		a.substs = append(a.substs, n.substs...)
		a.docParen = a.docParen || n.docParen
		a.unsure = a.unsure || n.unsure
	}
	var stack []int
	second := -1
	for j := k; j < len(text) && r.spend(1); j++ {
		switch c := text[j]; {
		case c == '\\':
			a.unsure = true
			j++
		case c == '\'':
			a.unsure = true
		case c == '"':
			// zsh reads the quote as a character, bash as opening a string:
			// the string is read for the substitutions it holds, and reads
			// on only when it holds what the allowlist admits.
			metQuote = true
			end, bare := t.dquote(j, heldInArithString, false, record)
			a.unsure = a.unsure || bare
			j = end
		case c == '$' && heldDollarUnread(text, j):
			r.stop()
		case c == '$' && j+1 < len(text) && text[j+1] == '$':
			// The process id, read whole as every other reader reads it.
			j++
		case c == '`' || c == '$' && j+1 < len(text) && (text[j+1] == '(' || text[j+1] == '{'):
			n := t.substIn(j, heldInContext)
			record(n)
			if c == '$' && text[j+1] == '{' {
				// zsh reads a nested expansion's word by the arithmetic
				// rules around it (heldNestedRuns).
				r.spend(n.end - j)
				a.unsure = a.unsure || heldNestedQuotes(text[j:n.end])
			}
			j = n.end - 1
		case c == '(':
			stack = append(stack, j)
		case c == ')':
			if len(stack) == 0 {
				a.end = j + 1
				return a
			}
			opened := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if opened == k+1 {
				second = j
			}
			if len(stack) == 0 {
				a.end, a.arith = j+1, second == j-1
				return a
			}
		}
	}
	a.end = len(text)
	return a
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

// heldDollarUnread reports whether the `$` at text[i], which the caller meets
// live (unquoted, in double quotes, in arithmetic or in an unquoted
// here-document body, never behind a backslash or in single quotes), opens
// what the reading does not read: square-bracket arithmetic, `$[…]`, which
// both shells still run but deprecate, or a line continuation, which both
// shells drop before reading what follows the `$` (an opener behind one is
// hidden from a reader that does not drop it). The reading is then stopped
// as unreadable.
func heldDollarUnread(text string, i int) bool {
	if i+1 >= len(text) {
		return false
	}
	return text[i+1] == '[' || heldContinues(text, i+1) || heldPidParen(text, i)
}

// heldUnescapeBackticks is the text between two backticks as the shell reads
// it one level down: a backslash before a `$`, a backtick or a backslash is
// taken off, so an escaped `$` there is live (`echo \$D` inside backticks
// expands D), and, when the backticks open directly in a double-quoted
// string (inString), a backslash before a `"` too, as both shells take it
// off there (`"`echo \"it's\"`"` runs echo "it's"). Each byte draws on r's
// budget.
func heldUnescapeBackticks(r *heldRead, s string, inString bool) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	escaped := "$`\\"
	if inString {
		escaped = "$`\\\""
	}
	var b strings.Builder
	for k := 0; k < len(s) && r.spend(1); k++ {
		if s[k] == '\\' && k+1 < len(s) && strings.IndexByte(escaped, s[k+1]) >= 0 {
			k++
		}
		b.WriteByte(s[k])
	}
	return b.String()
}

// heldSubscriptAt is the index just past the parameter's plain name in the
// `${…}` whose text starts at text[k], just past its `${`, or -1 when none
// is read: where a subscript's `[` or an offset's colon may stand, past the
// prefixes `#`, `!`, `=`, `^`, `~` and `+`, so a subscript zsh reads is
// counted wherever bash would refuse the line. every reports that no plain name was
// read: zsh reads a subscript after a nested `${…}` and after `@` and `*`,
// wherever their text ends, so the reading does not find that end and every
// `[` in the expansion counts. zsh's flags, `${(…)…}`, are passed over
// (heldFlagsEnd), so a colon or a backslash in a flag's delimited argument
// is no offset (`${(ps:\t:)x}`); from is where the name's reading starts,
// past them, and nothing before it is a subscript or an offset. Flags whose
// end the reading cannot place leave every `[` and colon counting, from the
// flags on. evaluates reports flags zsh runs text from (heldFlagsEnd), and
// the `~` prefix, under which zsh globs the expansion and a glob qualifier's
// `e` in its word runs (`${~:-'*(e:…:)'}`).
func heldSubscriptAt(text string, k int) (at int, every bool, from int, evaluates bool) {
	from = k
	if k < len(text) && text[k] == '(' {
		e, ev := heldFlagsEnd(text, k)
		if e < 0 {
			return -1, true, k, ev
		}
		k, from, evaluates = e, e, ev
	}
	for k < len(text) && strings.IndexByte("#!=^~+", text[k]) >= 0 {
		evaluates = evaluates || text[k] == '~'
		k++
	}
	name := k
	for k < len(text) && heldWordByte(text[k]) {
		k++
	}
	if k == name {
		return -1, true, from, evaluates
	}
	return k, false, from, evaluates
}

// heldParamEnd is the index just past the name of the bare parameter whose
// name starts at text[k], just past its `$`: a name, a positional
// parameter's digits (zsh reads them all), or one special character. A `[`
// there is a subscript to zsh and a pattern's bracket to bash.
func heldParamEnd(text string, k int) int {
	switch {
	case k >= len(text):
		return k
	case heldWordByte(text[k]):
		digits := text[k] >= '0' && text[k] <= '9'
		for k < len(text) && heldWordByte(text[k]) && (!digits || text[k] >= '0' && text[k] <= '9') {
			k++
		}
		return k
	case strings.IndexByte("@*#?$!-", text[k]) >= 0:
		return k + 1
	}
	return k
}

// heldName reports whether s is a plain variable name.
func heldName(s string) bool {
	if s == "" || s[0] >= '0' && s[0] <= '9' {
		return false
	}
	for k := 0; k < len(s); k++ {
		if !heldWordByte(s[k]) {
			return false
		}
	}
	return true
}

// heldBracketMode is where a `[` straight after a name stands, which zsh
// reads as a subscript and bash as a pattern's bracket or, in an
// assignment, as a subscript too.
type heldBracketMode uint8

const (
	// heldBracketBare: after an unquoted bare parameter, `$a[…]`. zsh ends
	// the subscript, in error, at a blank.
	heldBracketBare heldBracketMode = iota
	// heldBracketQuoted: after a bare parameter in double quotes, `"$a[…]"`,
	// where zsh reads a double quote as opening a string in the subscript
	// and bash as closing the one around it.
	heldBracketQuoted
	// heldBracketAssign: after the name an assignment word opens with,
	// `a[…]=v`, which both shells read as a subscript, bash across blanks.
	heldBracketAssign
)

// bracketUnsure reports whether the subscript whose `[` stands at text[k]
// holds what the shells read apart, read as arithmetic is (readArith): a
// single-quoted span holding more than heldKeyBytes (a quote to bash outside
// double quotes, a character to zsh, and in an assignment's subscript a
// character to both, so a substitution between two runs), a backslash, a
// double-quoted span holding more than heldKeyBytes, parameters and
// substitutions, or `\"` between backticks in one, and a nested `${…}`
// holding a quote, a backslash, a backtick or a `$(` (heldNestedRuns); in
// double quotes, any double quote with a `]` after it, while an escaped one
// is a character to both. In an assignment, or an array assignment's key, it
// counts only when the subscript closes on `=` or `+=`, read across blanks,
// semicolons, pipes, ampersands and newlines, as bash 5.3 reads it; a
// bracket that never closes there is a pattern's. It reads ahead only: the
// reader that met the bracket reads on from it as it would have.
func (t *heldText) bracketUnsure(k int, mode heldBracketMode) bool {
	text, r := t.text, t.r
	if t.nest >= heldMaxNest {
		r.stop()
		return true
	}
	t.nest++
	defer func() { t.nest-- }()
	bad := false
	each := func(n heldSubstRead) { bad = bad || n.unsure }
	done := func() bool { return bad && mode != heldBracketAssign }
	depth := 0
	for j := k; j < len(text); j++ {
		if !r.spend(1) {
			return true
		}
		switch c := text[j]; {
		case c == '[':
			depth++
		case c == ']':
			depth--
			if depth > 0 {
				break
			}
			if mode == heldBracketAssign {
				return bad && (strings.HasPrefix(text[j+1:], "=") || strings.HasPrefix(text[j+1:], "+="))
			}
			return bad
		case c == '\\' && mode == heldBracketQuoted && j+1 < len(text) && text[j+1] == '"':
			// An escaped double quote is a character in the string to both
			// shells (`"$json[\"k\"]"`).
			j++
		case c == '\\':
			bad = true
			j++
		case c == '\'' && mode == heldBracketQuoted:
			// A character to both shells in double quotes.
		case c == '\'':
			// A quote to bash outside double quotes and a character to zsh:
			// only a span of heldKeyBytes reads alike (`m['key']=v`).
			e := strings.IndexByte(text[j+1:], '\'')
			if e < 0 {
				bad = true
				return done()
			}
			bad = bad || !heldKeySpan(text[j+1:j+1+e])
			r.spend(e)
			j += e + 1
		case c == '"' && mode == heldBracketQuoted:
			// zsh opens a string in the subscript and bash closes the one
			// around it; with no `]` after it, zsh reads no subscript
			// (`echo "$dir["`).
			return strings.IndexByte(text[j:], ']') >= 0
		case c == '"':
			end, bare := t.dquote(j, heldInArithString, true, each)
			bad = bad || bare
			j = end
		case c == '$' && heldDollarUnread(text, j):
			return true
		case c == '`' || c == '$' && j+1 < len(text) && (text[j+1] == '(' || text[j+1] == '{'):
			q := heldBare
			if mode == heldBracketQuoted {
				q = heldInArithString
			}
			n := t.substIn(j, q)
			each(n)
			if c == '$' && text[j+1] == '{' {
				// A nested expansion's word is read by the subscript's
				// arithmetic rules (heldNestedRuns).
				r.spend(n.end - j)
				bad = bad || heldNestedRuns(text[j:n.end])
			}
			j = n.end - 1
		case mode == heldBracketBare && (c == ' ' || c == '\t' || strings.IndexByte("\n;&|<>", c) >= 0):
			return bad
		}
		if done() {
			return true
		}
	}
	return done()
}

// heldEscaped reports whether an odd run of backslashes stands straight
// before text[k], which escapes it (a line continuation's newline among
// them).
func heldEscaped(text string, k int) bool {
	n := 0
	for k-1-n >= 0 && text[k-1-n] == '\\' {
		n++
	}
	return n%2 == 1
}

// heldContinues reports whether a line continuation, a backslash then a
// newline, starts at text[k]. Both shells drop one before reading on, so one
// straight after a live `$` or `(` can split an opener (`$(`, `$((`, `((`)
// that a reader testing the next byte would not see. The reading does not
// join continuations itself: a join needs a pass of its own that knows
// single quotes, quoted-delimiter bodies and comments (a continuation at a
// comment's end does not carry the comment on), and a second lexer that must
// agree with the readers is a place to disagree. It refuses one straight
// after a live `$`, `(` or `$(` instead.
func heldContinues(text string, k int) bool {
	return k+1 < len(text) && text[k] == '\\' && text[k+1] == '\n'
}

// heldNumericRange reports whether the `<` at text[k] opens zsh's numeric
// range glob: optional digits, a `-`, optional digits and a `>` (`<0-2>`,
// `<->`), read across quotes, backslashes and line continuations, which the
// shells drop, so `<"0"-2>` counts too. A redirection's `<` (`<file`, `<&-`,
// `<<-EOF`, `<>`) holds no such run.
func heldNumericRange(text string, k int) bool {
	dash := false
	for j := k + 1; j < len(text); j++ {
		switch c := text[j]; {
		case c == '-':
			dash = true
		case c >= '0' && c <= '9' || strings.IndexByte("'\"\\\n", c) >= 0:
		default:
			return c == '>' && dash
		}
	}
	return false
}

// heldGluedByContinuation reports whether line continuations stand straight
// before text[k] and something other than a blank or a newline stands before
// them: the shells drop the continuations and glue text[k] to that byte
// (`/dev/nul(l)\` newline `#`), which the byte before text[k] no longer
// shows, and so does an escaped blank before them. A continuation after a
// blank (`echo \` newline `#b`) glues nothing.
func heldGluedByContinuation(text string, k int) bool {
	p := k
	for p >= 2 && text[p-1] == '\n' && text[p-2] == '\\' && heldEscaped(text, p-1) {
		p -= 2
	}
	return p < k && p > 0 && (strings.IndexByte(" \t\n", text[p-1]) < 0 || heldEscaped(text, p-1))
}

// heldPidParen reports whether the process id, `$$`, starts at text[i] and
// an open paren follows it: a shell finding where a word or a string ends
// reads the second `$` and the paren as a substitution, while a reader that
// takes the process id whole reads a paren. Like the pid before a brace, no
// everyday command writes it.
func heldPidParen(text string, i int) bool {
	return i+2 < len(text) && text[i] == '$' && text[i+1] == '$' && text[i+2] == '('
}

// heldPidBracket reports whether the process id, `$$`, starts at text[i] and
// a `[` follows it. Inside double quotes bash, finding where the string ends,
// matches the second `$` and the bracket as it matches a paren after it
// (heldPidParen), so a quote inside the brackets ends nothing for bash and
// ends the string for a reader that takes the process id whole. Only the
// readers of a double-quoted string test it.
func heldPidBracket(text string, i int) bool {
	return strings.HasPrefix(text[i:], "$$[")
}

// heldWordByte reports whether c is a word character: a letter, a digit or
// an underscore.
func heldWordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// heldKeyByte reports whether c may stand in a quoted span of a subscript, an
// offset or an array key that the reading reads on: a word character, a space
// or punctuation no shell runs or ends a subscript, a string or an expansion
// on (`m['key']`, `urls["https://x"]`, `${m["a.b"]}`). A quote, a backslash,
// a backtick, a `$`, a bracket, a brace or a parenthesis is none of these.
func heldKeyByte(c byte) bool {
	return heldWordByte(c) || strings.IndexByte(" -.,:/+=@%^~!?*#", c) >= 0
}

// heldKeySpan reports whether every byte of s is a heldKeyByte: a quoted span
// zsh reads as characters and bash as a string that both shells read alike,
// since nothing in it runs, expands or closes what holds it.
func heldKeySpan(s string) bool {
	for k := 0; k < len(s); k++ {
		if !heldKeyByte(s[k]) {
			return false
		}
	}
	return true
}

// heldNestedRuns reports whether s, a `${…}` nested in a subscript, an offset
// or arithmetic, holds a quote, a backslash, a backtick or a `$(`. zsh reads
// such a word by the arithmetic rules around it, where an apostrophe quotes
// nothing (`${a[${b:-' $(…) '}]}` runs the substitution) and a backslash
// escapes nothing (`${a[${b:-x[\$(…)]}]}` runs it too), and bash 5 does in
// most of those places, so the reading does not choose and refuses it. A
// backslash before a heldKeyByte (`${m[${k//\//_}]}`, `${m[${f%\.go}]}`) is
// the exception: the byte it escapes opens, closes and runs nothing to a
// shell that reads the backslash as an escape and to one that reads it as a
// character, so both read the same inert bytes.
func heldNestedRuns(s string) bool {
	return strings.Contains(s, "$(") || heldNestedQuotes(s)
}

// heldNestedQuotes is heldNestedRuns less its `$(`, for a `${…}` nested
// directly in arithmetic, `$(( ${start:-$(date +%s)} ))`: a substitution
// there opens quoting afresh in every shell and is read and judged as the
// command it runs, while a quote, a backtick or a backslash before anything
// but a heldKeyByte is still refused.
func heldNestedQuotes(s string) bool {
	if strings.ContainsAny(s, "'\"`") {
		return true
	}
	for k := 0; k < len(s); k++ {
		if s[k] != '\\' {
			continue
		}
		if k+1 >= len(s) || !heldKeyByte(s[k+1]) {
			return true
		}
		k++
	}
	return false
}

// heldBareBracket is the index of the `[` straight after the bare parameter
// whose text starts at text[k], just past its `$`, or -1 when none stands
// there. zsh subscripts the parameter there, and also after its prefixes
// `=`, `#`, `+`, `~` and `^` before a name or a special parameter (`$=a[…]`,
// `$#a[…]`, `$=@[…]`), and across a line continuation anywhere from the
// prefixes to the bracket, inside the name included, which it drops; bash
// reads a pattern's bracket.
func heldBareBracket(text string, k int) int {
	skip := func(p int) int {
		for heldContinues(text, p) {
			p += 2
		}
		return p
	}
	p := k
	for q := skip(p); q < len(text) && strings.IndexByte("=#+~^", text[q]) >= 0; q = skip(p) {
		p = q + 1
	}
	var e int
	switch q := skip(p); {
	case p > k && q < len(text) && heldWordByte(text[q]):
		e = heldNameEnd(text, q)
	case p > k && q < len(text) && heldParamStart(text[q]):
		e = heldParamEnd(text, q)
	case k < len(text) && heldParamStart(text[k]):
		e = heldNameEnd(text, k)
	default:
		return -1
	}
	e = skip(e)
	if e < len(text) && text[e] == '[' {
		return e
	}
	return -1
}

// heldTildeParam reports whether the bare parameter whose text starts at
// text[k], just past its `$`, carries zsh's `~` prefix (`$~x`), under which
// zsh globs its value unquoted, so a glob qualifier's `e` in the value runs
// (`x='*(e:…:)'; echo $~x`), a value an apostrophe hid from the reading.
func heldTildeParam(text string, k int) bool {
	tilde, p := false, k
	for p < len(text) {
		if heldContinues(text, p) {
			p += 2
			continue
		}
		if strings.IndexByte("=#+~^", text[p]) < 0 {
			break
		}
		tilde = tilde || text[p] == '~'
		p++
	}
	return tilde && p < len(text) && heldParamStart(text[p])
}

// heldQualifierRuns reports whether the `(` at text[k], inside an unquoted
// word or straight after a `)`, may open glob qualifiers that run code
// before its first `)`: zsh reads a parenthesis after glob text as glob
// qualifiers, where `e` runs the string after it as code, apostrophes and
// all (`*(e:'…':)`, `*(.e:'…':)`, `*(#qe:'…':)`), its delimiter any
// character, and `+` runs the command or function named after it
// (`/dev/null(+cmd)`, `(o+cmd)`). A word's parenthesis holding neither, and
// no `$`, backtick, quote, backslash or `{`, through which an expansion, a
// brace range or a dropped quote may supply either (`*(.om[1,3])`, `*(Lk+10)`), reads on, and
// so do two that zsh never reads
// as qualifiers: one no `)` closes anywhere after it (`${x//(/}`), and one
// holding an unquoted `|` and no quote, backslash, backtick, `$`, `(`, `#`
// or brace, which zsh reads as a pattern's alternatives (`*.@(jpeg|png)`,
// probed on 17 Dec), unlike `(#q…)`, which stays qualifiers whatever it
// holds. Each byte looked at draws on r's budget.
func heldQualifierRuns(r *heldRead, text string, k int) bool {
	span := text[k+1:]
	e := strings.IndexByte(span, ')')
	if e >= 0 {
		span = span[:e]
	}
	if !r.spend(len(span)) {
		return true
	}
	if e < 0 {
		return false
	}
	// A brace in the span may take the `|` away in one of the words brace
	// expansion makes (`{a(e:id:,|}x)` makes `a(e:id:x)`), so a span holding
	// one is no pattern's alternatives.
	if strings.IndexByte(span, '|') >= 0 && !strings.ContainsAny(span, "'\"`$\\(#{}") {
		return false
	}
	// zsh expands the span before it reads the qualifiers, so a parameter,
	// a substitution or a dollar-quoted string may supply the `e` or a
	// command's name (`($y:…:)`, `($'\145':…:)`, `(+$x)`), a brace range or
	// list may make either (`({f..d}:a-x:)`, `({-..*}N)`, which makes
	// `(+N)`), and zsh drops quotes, backslashes and line continuations, so
	// a quoted or escaped name after `+` runs (`(+"id")`, `(+\id)`): a span
	// holding any of them is unreadable (dcn-2612170501579827).
	if strings.ContainsAny(span, "$`'\"\\{") {
		return true
	}
	if strings.IndexByte(span, 'e') >= 0 {
		return true
	}
	// zsh takes what follows `+` as a command's name. Only a span made
	// wholly of flags, sorts, subscripts and size, link-count or time ranges
	// (heldRangeSpan), where each `+` follows `L`, `l`, `a`, `m` or `c` and
	// an optional unit and precedes digits (`*(Lk+10)`), reads on.
	if strings.IndexByte(span, '+') >= 0 {
		return !heldRangeSpan.MatchString(span)
	}
	return false
}

// heldRangeSpan is a glob qualifier span holding no qualifier that takes a
// delimited argument or a name: flags that take none, a sort with its key
// (`om`, `OL`), a subscript (`[1,3]`), and the size, link-count and time
// ranges (`Lk+10`, `l+1`, `mh-2`), whose `+` is a range's sign, not a
// command's.
var heldRangeSpan = regexp.MustCompile(`^(?:[-^./@=p*%rwxAIERWXsStUGNDnMTF]|[Llamc][kKmMpPgGtTwhsd]?[-+]?[0-9]+|[oO][nNLlamcd]|\[[-+0-9,]+\])*$`)

// heldNameEnd is heldParamEnd read across line continuations inside a name or
// a positional parameter's digits (`$a\` newline `b`), which the shells drop.
func heldNameEnd(text string, k int) int {
	if k >= len(text) || !heldWordByte(text[k]) {
		return heldParamEnd(text, k)
	}
	digits := text[k] >= '0' && text[k] <= '9'
	in := func(c byte) bool { return heldWordByte(c) && (!digits || c >= '0' && c <= '9') }
	e := k
	for {
		for e < len(text) && in(text[e]) {
			e++
		}
		if !heldContinues(text, e) || e+2 >= len(text) || !in(text[e+2]) {
			return e
		}
		e += 2
	}
}

// heldArrayOpen reports whether raw, the word before a `(`, opens an array
// assignment, `a=(` or `a+=(`, whose elements may carry keys, `[k]=v`.
func heldArrayOpen(raw string) bool {
	name, ok := strings.CutSuffix(raw, "=")
	if !ok {
		return false
	}
	name = strings.TrimSuffix(name, "+")
	return heldName(name)
}

// heldFlagsEnd is the index just past zsh's flags, the parenthesis that opens
// at text[k] straight after a `${`, or -1 when the reading cannot place their
// end: a flag it does not know, or an argument holding a quote, a backtick, a
// `$`, a brace or a newline. The flags `j`, `s`, `l`, `r`, `Z`, `_`, `g` and
// `I` take arguments between delimiters (`l` and `r` up to three), and a
// delimiter may be any character, a `)` or a colon among them
// (`${(j:):)a}`, `${(ps:\t:)x}`), so the argument is passed over whole.
// evaluates reports flags under which zsh runs code it finds in a value or in
// their own text, where an apostrophe quotes nothing: `e`, which expands the
// word again (`${(e):-'$(…)'}`); `%`, whose prompt expansion runs a
// substitution under the promptsubst option (`${(%%):-'$(…)'}`), refused
// single or doubled since an option set anywhere before it changes it; `P`,
// which reads the value as a name and evaluates a subscript in it
// (`${(P)${:-'a[$(…)]'}}`); `#`, which evaluates the value as arithmetic,
// subscripts included (`${(#):-'a[$(…)]'}`); and the first argument of `l`,
// `r` and `I`, an arithmetic expression (`${(l.' $(…) '.)x}`), unless it
// holds heldKeyBytes alone (`${(l:8:)n}`). The other flags were probed on
// 17 Dec and run nothing: quoting and unquoting (`q`, `Q`), splitting (`z`,
// `Z`, `s`, `f`, `0`), escapes (`g`, and `p` in an argument), `~` on a
// delimited argument, and the case, sorting and listing flags. It is
// reported wherever the end is placed or not: an argument the reading
// cannot place (`${(j.$.e)…}`) or a byte it does not know is passed over and
// the flags after it are still read, and a quote, a backslash (a line
// continuation inside the flags among them), a backtick or a `$` outside an
// argument, an argument that never closes, or flags that never close report
// evaluates, since what follows them cannot be read.
func heldFlagsEnd(text string, k int) (end int, evaluates bool) {
	unplaced := false
	done := func(j int) (int, bool) {
		if unplaced {
			return -1, evaluates
		}
		return j + 1, evaluates
	}
	for j := k + 1; j < len(text); j++ {
		c := text[j]
		switch {
		case c == ')':
			return done(j)
		case strings.IndexByte("e%P#", c) >= 0:
			evaluates = true
		case strings.IndexByte("jslrZ_gI", c) >= 0:
			if j+1 >= len(text) {
				return -1, true
			}
			open := text[j+1]
			shut := open
			if o := strings.IndexByte("([{<", open); o >= 0 {
				shut = ")]}>"[o]
			}
			args := 1
			if c == 'l' || c == 'r' {
				args = 3
			}
			p := j + 1
			for a := 0; a < args && p < len(text) && text[p] == open; a++ {
				e := strings.IndexByte(text[p+1:], shut)
				if a == 0 && (c == 'l' || c == 'r' || c == 'I') && (e < 0 || !heldKeySpan(text[p+1:p+1+e])) {
					evaluates = true
				}
				if e < 0 {
					return -1, true
				}
				unplaced = unplaced || strings.ContainsAny(text[p+1:p+1+e], "'\"`${}\n")
				p += e + 2
			}
			j = p - 1
		case heldWordByte(c) || strings.IndexByte("@#%*~^=+-.!?", c) >= 0:
		default:
			unplaced = true
			evaluates = evaluates || strings.IndexByte("'\"\\`$", c) >= 0
		}
	}
	return -1, true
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

// heldFuncName reports whether s may name a function in `s ()`: a plain name
// that is no reserved word, before which the parentheses would be a pattern
// or a syntax error rather than a definition's.
func heldFuncName(s string) bool {
	switch s {
	case "case", "for", "foreach", "select", "function", "coproc", "repeat", "in":
		return false
	}
	return heldName(s) && !heldReserved[s]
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
// Each word it steps draws its length on r, and a spent budget finds no name.
func heldCommandName(r *heldRead, words []heldWord) int {
	i := 0
	for i < len(words) {
		if !r.spend(heldWordCost(words[i])) {
			return -1
		}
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
			if !r.spend(heldWordCost(words[i])) {
				return -1
			}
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
func heldStringUnread(r *heldRead, words []heldWord, name, depth int) bool {
	if name < 0 {
		return false
	}
	if heldShellUnread(r, words, name, depth) {
		return true
	}
	switch path.Base(words[name].value) {
	case "find":
		for i := name + 1; i+1 < len(words) && r.spend(heldWordCost(words[i])); i++ {
			switch words[i].value {
			case "-exec", "-execdir", "-ok", "-okdir":
				// The command find runs, past the same wrappers a command's
				// name is read past (`-exec env sh -c …`).
				if n := heldCommandName(r, words[i+1:]); n >= 0 && heldShellUnread(r, words, i+1+n, depth) {
					return true
				}
			}
		}
	case "eval":
		if depth >= maxHeldDepth {
			// A string deeper than the guard reads is not read as clean.
			return true
		}
		var parts []string
		for _, w := range words[name+1:] {
			if w.op != "" {
				break
			}
			parts = append(parts, w.value)
		}
		return heldAnyShape(heldShapesIn(r, strings.Join(parts, " "), depth+1))
	}
	return false
}

// heldShellUnread reports whether the command at name is a shell handed a
// `-c` string the host cannot read whole. A redirection between the shell
// and its options is stepped over with its target. A string deeper than
// maxHeldDepth is not read as clean.
func heldShellUnread(r *heldRead, words []heldWord, name, depth int) bool {
	if name < 0 || !heldShellName(words[name]) {
		return false
	}
	for i := name + 1; i < len(words) && r.spend(heldWordCost(words[i])); i++ {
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
			return depth >= maxHeldDepth || heldAnyShape(heldShapesIn(r, p.value, depth+1))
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
// heldDeleteNames, or a find with -delete or an -exec of one. Each word it
// steps draws its length on r.
func heldDeletes(r *heldRead, words []heldWord, name int) bool {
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
	for i := name + 1; i < len(words) && r.spend(heldWordCost(words[i])); i++ {
		switch words[i].value {
		case "-delete":
			return true
		case "-exec", "-execdir", "-ok", "-okdir":
			if n := heldCommandName(r, words[i+1:]); n >= 0 && heldDeleteNames[path.Base(words[i+1+n].value)] {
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
func heldBodyFound(r *heldRead, cmds []heldCmd) bool {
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
			name := heldCommandName(r, c.words)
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
			name := heldCommandName(r, c.words)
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
