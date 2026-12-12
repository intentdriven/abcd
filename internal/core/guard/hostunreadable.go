package guard

import "strings"

// hostunreadable.go refuses a command shape the host's own command checker
// cannot read (iss-2612010917136757). The host reads a shell command as bash
// does before it runs it, and a shape bash does not have, zsh's parameter
// flags first, it cannot read: it stops and asks a person whether to run the
// command, even when every permission is waived. A PreToolUse hook's allow does
// not clear that question; only its deny prevents the call. An agent working
// alone, a sub-agent included, waits at the question, and a person who is
// there is asked about a command they cannot judge either. The guard runs
// before that check, for every session and every sub-agent, so it refuses the
// shape first, whatever the mode, naming it and the portable form, and the
// agent rewrites the command before any host has to ask.
//
// It is an entry-less verdict, because the registry's pattern language
// matches a command's words, not how one of them was written. The shapes are
// one list (hostUnreadableShapes), each with the command that shows it, so a
// newly reported shape is one entry there and one test. The tokenizer asks
// hostUnreadableIn of each parameter expansion it reads where a shell expands
// it: bare, in double quotes, nested in another expansion, and in the commands
// of a substitution or of a shell's `-c` string. It never asks of text no shell
// expands (single quotes, an escaped `$`, a quoted here-document's body, a
// comment), and the reading of a script file the line runs does not ask at
// all: the host never reads that file, and writing the logic to one is the way
// past.
//
// The list is short on purpose. An in-place `sed -i`, a here-document and
// `python -c` are not on it: there is no evidence yet that the host's checker
// asks about them, and `git commit -F - <<EOF` is an everyday command.
//
// The same list holds a shape refused on grounds of its own, under an id of
// its own: a brace command substitution, `${ …; }` or `${| …; }`, whose body
// bash 5.3, ksh93 and mksh run as commands, and which every other shell
// refuses as a bad substitution. `$(…)` runs the same commands in every
// shell, so the guard refuses the form wherever a shell expands it and names
// `$(…)` in its place. It is refused at the `${` itself, read as bash reads
// it past a backslash-newline, and none of its body is read for that.
//
// A second such shape is an ANSI-C string, `$'…'`, one of whose escapes
// decodes to NUL (`\0`, `\x00`, `\u0000`, `\U00000000`). bash ends
// the string at the NUL and goes on with the word after the closing quote;
// zsh keeps the NUL in the word, and a command it runs receives the word cut
// at the NUL: `/bin/echo /$'\0'tmp` prints `/tmp` in bash and `/` in zsh. No
// prefix tells it: the tokenizer reports it as it decodes the string
// (decodeAnsiCQuote), in a word, a redirection's target and a parameter's
// default, and the refusal names the word without the escape.
//
// A NUL that ends its word is refused as well. An external command does
// receive the same bytes from both shells there, since its argument ends at
// the NUL, but zsh keeps the NUL in its own copy of the word: a builtin sees
// it (`echo x$'\0'` prints the NUL in zsh), and a parameter assigned it holds
// it, so `v=$'\0'; echo "$v"x` hands on `x` in bash and an empty word in zsh.
// The guard reads a parameter's value from the line, so it would judge the
// bash word, and the two shells do not agree.
//
// A third is an ANSI-C string holding any escape off the list bash 5.3, bash
// 3.2 and zsh 5.9 all decode alike in every locale (ansiCEscapeAlike):
// `\a \b \e \E \f \n \r \t \v`, an escaped backslash, quote or `?`, and an
// octal or `\x` escape whose value is below 0x80. The guard accepts only what
// it can show the shells read alike, rather than listing what they read apart
// (dcn-2612111827590586, corrected by dcn-2612111956572203, widening
// dcn-2612100107381500 and dcn-2612100008022246): bash decodes `\cX` to a
// control byte where zsh keeps `cX`, zsh decodes an unknown escape such as
// `\-` to its character where bash keeps the backslash, zsh reads `\x` with no
// digit as a NUL, bash alone reads `\x{2d}`, bash 3.2 keeps every `\u` and
// `\U` as text, and a byte of 0x80 or more reads by the locale. It is told the
// same way, and refused under an id of its own rather than the NUL's: the two
// differ in the form to write instead (the character itself or printf's
// octal escape here, the word without the escape there), and one id would
// name a single rewrite for both. A `\c@` is refused under this id, since
// zsh never decodes it to a NUL; any other escape off the list whose value
// bash reads as a NUL (`\u0`) is refused as a NUL.

// hostUnreadableEntryID is the reserved id the refusal is reported under. No
// registry entry may claim it.
const hostUnreadableEntryID = "host-unreadable-shape"

const familyHostUnreadable = "host-unreadable shape"

// braceSubstitutionEntryID is the reserved id a brace command substitution is
// refused under. No registry entry may claim it.
const braceSubstitutionEntryID = "brace-command-substitution"

const familyBraceSubstitution = "brace command substitution"

// ansiCNulEntryID is the reserved id an ANSI-C string whose escape decodes a
// NUL is refused under. No registry entry may claim it.
const ansiCNulEntryID = "ansi-c-decoded-nul"

const familyAnsiCNul = "ANSI-C string decoding a NUL"

// ansiCControlEntryID is the reserved id an ANSI-C string holding an escape
// off the list both shells decode alike is refused under. No registry entry
// may claim it.
const ansiCControlEntryID = "ansi-c-control-escape"

const familyAnsiCControl = "ANSI-C string with an escape the shells decode apart"

// pidQuoteEntryID is the reserved id a quote straight after `$$` is refused
// under (pidQuoteAt). No registry entry may claim it.
const pidQuoteEntryID = "pid-before-quote"

const familyPidQuote = "quote straight after the shell's pid"

// ansiCKind is what decodeAnsiCQuote found in an ANSI-C string that bash and
// zsh read differently.
type ansiCKind int

const (
	ansiCPlain ansiCKind = iota
	ansiCNul
	ansiCControl
	// ansiCPidQuote is a `'` straight after `$$` (pidQuoteAt), which the
	// shells read as a plain string or as an ANSI-C one by shell and place.
	ansiCPidQuote
)

// hostUnreadableShape is one shape the guard refuses where a shell expands it.
type hostUnreadableShape struct {
	// prefix is how the shape opens at its `$`, as the line writes it. A
	// shape without braces counts only where a parameter follows its flags
	// (zshFlaggedParamEnd), so a lone `$=` is text.
	prefix string
	// next, when set, holds the bytes one of which must follow prefix for
	// the shape to count.
	next string
	// form is the shape's general spelling, and name says what it is.
	form, name string
	// posix is what to write instead on the line itself.
	posix string
	// example is a command holding the shape, which the tests run.
	example string
	// id, when set, is the reserved id of a shape refused on grounds of its
	// own, which why gives, in place of the host's checker's: the words that
	// follow name in the refusal. Such a shape is looked for in a script the
	// line runs as well (ownGroundsShapeSignals). family is its refusal's
	// family.
	id, why, family string
	// decoded, when set, marks the shape the tokenizer tells as it decodes
	// an ANSI-C string (ansiCShape), which has no prefix; hostUnreadableIn
	// passes it by.
	decoded ansiCKind
}

// label is the shape's form as a refusal quotes it.
func (s hostUnreadableShape) label() string { return "`" + s.form + "`" }

// entryID is the reserved id the shape is refused under.
func (s hostUnreadableShape) entryID() string {
	if s.id != "" {
		return s.id
	}
	return hostUnreadableEntryID
}

// hostUnreadableShapes are the shapes the guard refuses, the first that
// matches naming the refusal. A shape reported as making the host's checker
// ask is one more entry here, and one more test.
var hostUnreadableShapes = []hostUnreadableShape{
	{prefix: "${(", form: "${(flags)V}", name: "zsh's parameter flags in parentheses",
		posix:   "`\"${V[@]}\"` for an array's elements, or `\"${V[@]:1}\"` for all but the first",
		example: `args=("${(@)args[2,-1]}")`},
	{prefix: "${=", form: "${=V}", name: "zsh's word-splitting flag",
		posix:   "an unquoted `$V`, which bash splits into words",
		example: `args=(${=cmd})`},
	{prefix: "${^", form: "${^V}", name: "zsh's flag that joins each element to the text around it",
		posix:   "a `for` loop over the elements",
		example: `echo pre${^list}post`},
	{prefix: "${~", form: "${~V}", name: "zsh's flag that expands the value as a pattern",
		posix:   "an unquoted `$V`, which bash expands as a pattern",
		example: `ls ${~pattern}`},
	{prefix: "$=", form: "$=V", name: "zsh's word-splitting flag",
		posix:   "an unquoted `$V`, which bash splits into words",
		example: `set -- $=cmd`},
	{prefix: "$^", form: "$^V", name: "zsh's flag that joins each element to the text around it",
		posix:   "a `for` loop over the elements",
		example: `print -l pre$^list`},
	{prefix: "$~", form: "$~V", name: "zsh's flag that expands the value as a pattern",
		posix:   "an unquoted `$V`, which bash expands as a pattern",
		example: `ls $~pattern`},
	{prefix: "${", next: " \t\n|", form: "${ …; }", name: "brace command substitution (`${ …; }` or `${| …; }`)",
		posix:   "`$(…)`, which runs the same commands in every shell",
		example: `echo "${ date; }"`,
		id:      braceSubstitutionEntryID,
		family:  familyBraceSubstitution,
		why:     "runs its body as commands only in bash 5.3, ksh93 and mksh; every other shell refuses it as a bad substitution."},
	{decoded: ansiCNul, form: "$'…'", name: "`$'…'` string whose escape decodes to NUL (`\\0`, `\\x00`, `\\u0000`)",
		posix:   "the word without the escape, which bash and zsh read alike (`''` for an empty delimiter, as in `read -d ''`)",
		example: `/bin/echo /$'\0'tmp/scratch`,
		id:      ansiCNulEntryID,
		family:  familyAnsiCNul,
		why: "is read differently by bash, which ends the string at the NUL and goes on with the word after the closing quote, " +
			"and by zsh, which keeps the NUL in the word, so a command it runs receives the word cut at the NUL."},
	{decoded: ansiCControl, form: "$'…'", name: "`$'…'` string with an escape off the list bash and zsh decode alike (such as `\\cX`, `\\-` or `\\u…`)",
		posix: "the character itself where the escape stands for one (`-` for `\\-`, a non-ASCII character as itself), or `printf` with an octal escape " +
			"for a control byte (`printf '\\001'` for `\\cA`), which reads the same in both shells",
		example: `/bin/echo /$'\cA'tmp`,
		id:      ansiCControlEntryID,
		family:  familyAnsiCControl,
		why: "may be read differently by bash and zsh: the escapes both decode alike in every locale are `\\a \\b \\e \\E \\f \\n \\r \\t \\v`, " +
			"an escaped backslash, quote or `?`, and an octal or `\\x` escape below 0x80, " +
			"and any other (`\\cX`, an unknown one such as `\\-`, `\\x` with no digit, `\\u` and `\\U`, a byte of 0x80 or more) " +
			"is decoded by one shell and kept, cut at a NUL or read by the locale in another, so the shells hand on different words."},
	{decoded: ansiCPidQuote, form: "$$'…'", name: "quote straight after `$$`, the shell's pid,",
		posix:   "`\"$$\"'…'`, the pid in double quotes and then the string, which every shell reads alike",
		example: `/bin/echo $$'x'`,
		id:      pidQuoteEntryID,
		family:  familyPidQuote,
		why: "is read differently by the shells: bash 5.3 reads the pid and then a plain single-quoted string, " +
			"zsh 5.9 the pid and then an ANSI-C string, whose `\\'` does not end it, and bash 3.2 one or the other by where it stands, " +
			"so text one shell reads as quoted another runs as commands."},
}

// ansiCShape is one more than the index in hostUnreadableShapes of the
// shape an ANSI-C string of kind is, and 0 for a plain one.
func ansiCShape(kind ansiCKind) int {
	for k, sh := range hostUnreadableShapes {
		if kind != ansiCPlain && sh.decoded == kind {
			return k + 1
		}
	}
	return 0
}

// ansiCShapeIn is ansiCShape of the first ANSI-C string in text, a word or
// a parameter expansion's body as the line writes it, that bash and zsh read
// differently, and 0 when it holds none. The text of a single-quoted string
// is not looked at, nor a `$'` inside double quotes unless inDouble says a
// shell decodes it there (bash does in a parameter's default).
func ansiCShapeIn(text string, inDouble bool) int {
	if !strings.Contains(text, "'") {
		return 0
	}
	dq := false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\':
			i++
		case c == '"':
			dq = !dq
		case c == '$' && (!dq || inDouble) && pidQuoteAt(text, i):
			return ansiCShape(ansiCPidQuote)
		case c == '$' && (!dq || inDouble) && dollarThen(text, i, '\'') >= 0:
			_, _, next, kind, err := decodeAnsiCQuote(text, dollarThen(text, i, '\'')+1)
			if err != nil {
				return 0
			}
			if shape := ansiCShape(kind); shape > 0 {
				return shape
			}
			i = next - 1
		case c == '\'' && !dq:
			j := strings.IndexByte(text[i+1:], '\'')
			if j < 0 {
				return 0
			}
			i += j + 1
		}
	}
	return 0
}

// hostUnreadableShapesOfTheHost are the shapes refused because the host's
// checker cannot read them, the ones the teaching plane's rule names.
func hostUnreadableShapesOfTheHost() []hostUnreadableShape {
	var out []hostUnreadableShape
	for _, sh := range hostUnreadableShapes {
		if sh.id == "" {
			out = append(out, sh)
		}
	}
	return out
}

// hostUnreadableIn is one more than the index in hostUnreadableShapes of the
// first shape text holds, and 0 when it holds none. text is a parameter
// expansion as the line writes it, from its `$` (`$=V`, `${(@)a[2,-1]}`); a
// shape nested in it (`${x:-${=y}}`) counts, and a `$` a backslash escapes
// does not, nor the `$` after the one that spells the shell's pid (`$$=x`
// is the pid and the text `=x`). An unbraced flag counts only before a name
// (`$=cmd`, `$^@`): one before a digit (`"price: $=5"`) is read as text. A
// shape refused on grounds of its own is preferred to an earlier one of the
// host's (preferShape), since a script's reading looks for it alone. text is
// read as bash reads it, without the backslash-newlines it drops
// (lineJoined), so `$\⏎{ x; }` is the shape `${ x; }` is.
func hostUnreadableIn(text string) int {
	text = lineJoined(text)
	found := 0
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '\\', text[i] == '$' && i+1 < len(text) && text[i+1] == '$':
			i++
		case text[i] == '$':
			for k, sh := range hostUnreadableShapes {
				if sh.decoded != ansiCPlain || !strings.HasPrefix(text[i:], sh.prefix) {
					continue
				}
				if j := i + len(sh.prefix); sh.next != "" && (j >= len(text) || strings.IndexByte(sh.next, text[j]) < 0) {
					continue
				}
				if strings.HasPrefix(sh.prefix, "${") || unbracedFlagBeforeName(text, i+1) {
					if found = preferShape(found, k+1); ownGroundsShape(found) {
						return found
					}
					break
				}
			}
		}
	}
	return found
}

// lineJoined is text without the backslash-newline pairs bash drops before
// it reads a line: `$\⏎{` is `${`. A backslash another backslash escapes
// stays, with the byte after it (`\\⏎` keeps its newline).
func lineJoined(text string) string {
	if !strings.Contains(text, "\\\n") {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if text[i] == '\\' && i+1 < len(text) {
			i++
			if text[i] == '\n' {
				continue
			}
			b.WriteByte('\\')
		}
		b.WriteByte(text[i])
	}
	return b.String()
}

// dollarBraceAt is the index of the `{` of a `${` whose `$` is line[i],
// read past the backslash-newlines bash drops (`$\⏎{`), or -1 when line[i]
// opens no `${`.
func dollarBraceAt(line string, i int) int {
	return dollarThen(line, i, '{')
}

// dollarThen is the index of the byte b that follows the `$` at line[i] as
// bash reads it, past the backslash-newlines it drops (`$\⏎(` is `$(`), or
// -1 when line[i] is not a `$` or b does not follow it. A `$` that closes a
// `$$` opens nothing (pidSecond).
func dollarThen(line string, i int, b byte) int {
	if i >= len(line) || line[i] != '$' {
		return -1
	}
	k := pastJoins(line, i+1)
	if k < len(line) && line[k] == b && !pidSecond(line, i) {
		return k
	}
	return -1
}

// pidSecond reports whether the `$` at line[i] is the second of a `$$`, the
// shell's pid, which bash and zsh read before a `(`, `{`, `"`, `!` or `[`
// after it: `$${X}` is the pid and the text `{X}` in every shell, so such a
// `$` opens nothing there (dcn-2612111956572203). A `'` after it is not read
// alike: zsh, and bash 3.2 inside `$(…)` and `${…}`, read the pid and an
// ANSI-C string where bash 5.3 reads a plain one, so pidQuoteAt refuses it
// (dcn-2612112130439811). The `$`s before it, past the backslash-newlines bash
// drops, pair from the first one no backslash escapes: `\$$'…'` is a `$` and
// an ANSI-C string, `$$$'…'` the pid and one. It is asked only where the
// byte after the `$` already matched, so a run of `$`s is walked once for
// each byte that ends one.
func pidSecond(line string, i int) bool {
	n := 0
	for p := i - 1; ; p-- {
		for p >= 1 && line[p] == '\n' && line[p-1] == '\\' && !escapedAt(line, p-1) {
			p -= 2
		}
		if p < 0 || line[p] != '$' || escapedAt(line, p) {
			return n%2 == 1
		}
		n++
	}
}

// pidQuoteAt reports whether the `$` at line[i] closes a `$$` and a `'`
// follows it, past the backslash-newlines bash drops: a quote the shells
// read apart (pidSecond), refused under pidQuoteEntryID wherever an ANSI-C
// string would be read. `"$$"'…'` is the pid and a plain string in each.
func pidQuoteAt(line string, i int) bool {
	if i >= len(line) || line[i] != '$' {
		return false
	}
	k := pastJoins(line, i+1)
	return k < len(line) && line[k] == '\'' && pidSecond(line, i)
}

// dollarArithAt is the index of the first `(` of a `$((` whose `$` is
// line[i], read past the backslash-newlines between `$` and `(`, or -1.
func dollarArithAt(line string, i int) int {
	if k := dollarThen(line, i, '('); k >= 0 && k+1 < len(line) && line[k+1] == '(' {
		return k
	}
	return -1
}

// dollarBefore reports whether line[i] follows a `$`, directly or across
// the backslash-newlines bash drops (`$\⏎(`).
func dollarBefore(line string, i int) bool {
	p := i - 1
	for p >= 1 && line[p] == '\n' && line[p-1] == '\\' {
		p -= 2
	}
	return p >= 0 && line[p] == '$'
}

// pastJoins is i moved past the backslash-newline pairs bash drops that
// start there.
func pastJoins(line string, i int) int {
	for i+1 < len(line) && line[i] == '\\' && line[i+1] == '\n' {
		i += 2
	}
	return i
}

// dollarBraceText is the `${` whose `$` is line[i] and whose `{` is
// line[k], with the byte bash reads after the `{`, past its
// backslash-newlines: the text a brace command substitution's shape is
// told by, before its close is looked for.
func dollarBraceText(line string, i, k int) string {
	k++
	for k+1 < len(line) && line[k] == '\\' && line[k+1] == '\n' {
		k += 2
	}
	if k < len(line) {
		k++
	}
	return line[i:k]
}

// ownGroundsShape reports whether shape, one more than an index in
// hostUnreadableShapes, is refused on grounds of its own (a set id).
func ownGroundsShape(shape int) bool {
	return shape > 0 && hostUnreadableShapes[shape-1].id != ""
}

// preferShape is the shape a segment records of cur, the one it holds, and
// next, one more found: the first found, unless next is refused on grounds
// of its own and cur is not, since a script's reading looks for that one
// alone.
func preferShape(cur, next int) int {
	if cur == 0 || next > 0 && !ownGroundsShape(cur) && ownGroundsShape(next) {
		return next
	}
	return cur
}

// unbracedFlagBeforeName reports whether the zsh flags at text[i] stand
// before a parameter that is not a digit: `=cmd`, `^@`, but not `=5`.
func unbracedFlagBeforeName(text string, i int) bool {
	if zshFlaggedParamEnd(text, i) < 0 {
		return false
	}
	j := i
	for j < len(text) && strings.IndexByte(zshParamFlags, text[j]) >= 0 {
		j++
	}
	return j < len(text) && (text[j] < '0' || text[j] > '9')
}

// hostUnreadableInWord is hostUnreadableIn over one shell word as the line
// writes it, such as a redirection's target: the text of a single-quoted or
// `$'…'` string in it is literal and is not looked at, while a double-quoted
// part is.
func hostUnreadableInWord(word string) int {
	b := []byte(word)
	inDouble := false
	for i := 0; i < len(b); i++ {
		switch c := b[i]; {
		case c == '\\':
			i++
		case c == '"':
			inDouble = !inDouble
		case c == '\'' && !inDouble:
			if i > 0 && pidQuoteAt(word, i-1) {
				return ansiCShape(ansiCPidQuote)
			}
			ansi := i > 0 && b[i-1] == '$'
			j := i + 1
			for ; j < len(b) && b[j] != '\''; j++ {
				if ansi && b[j] == '\\' && j+1 < len(b) {
					b[j] = ' '
					j++
				}
				b[j] = ' '
			}
			i = j
		}
	}
	return hostUnreadableIn(string(b))
}

// hostUnreadableWhy is the refusal's reason after it names the shape.
const hostUnreadableWhy = "The host's own command checker reads a command as bash does, so it cannot tell what the shell " +
	"will do with this one, and it stops to ask a person before the command runs, even when every permission is waived: " +
	"an agent working alone waits at that question, and a person who is there is asked about a command they cannot judge."

// hostUnreadableWayPast is the rewrite every shape shares.
const hostUnreadableWayPast = "Write the logic to a script file with the file tool and run it with `bash <file>` or " +
	"`python3 -I <file>`, or use a POSIX expansion on the line itself"

// hostUnreadableSignal is the refusal of sh, the words the decision carries.
// A shape refused on grounds of its own says what it is, why, and what to
// write in its place, in words that read the same for a script the line
// runs (carriedOut).
func hostUnreadableSignal(sh hostUnreadableShape) payloadSignal {
	if sh.id != "" {
		return payloadSignal{
			id:        sh.id,
			verdict:   VerdictBlock,
			family:    sh.family,
			reason:    "A " + sh.name + " " + sh.why,
			successor: "In its place, write " + sh.posix + ".",
		}
	}
	return payloadSignal{
		id:        hostUnreadableEntryID,
		verdict:   VerdictBlock,
		family:    familyHostUnreadable,
		reason:    sh.label() + " is " + sh.name + ", which bash does not have. " + hostUnreadableWhy,
		successor: hostUnreadableWayPast + ": in place of " + sh.label() + ", " + sh.posix + ".",
	}
}

// hostUnreadableSignals is the refusal of the first shape the segments hold,
// none when they hold none.
func hostUnreadableSignals(segs []segment) []payloadSignal {
	for _, s := range segs {
		if s.hostShape > 0 {
			return []payloadSignal{hostUnreadableSignal(hostUnreadableShapes[s.hostShape-1])}
		}
	}
	return nil
}

// ownGroundsShapeSignals is the refusal of the first shape refused on grounds
// of its own that the segments hold, none when they hold none: what a
// script's reading looks for, since the host never reads the script and the
// shapes refused for its checker are not looked for there.
func ownGroundsShapeSignals(segs []segment) []payloadSignal {
	for _, s := range segs {
		if ownGroundsShape(s.hostShape) {
			return []payloadSignal{hostUnreadableSignal(hostUnreadableShapes[s.hostShape-1])}
		}
	}
	return nil
}

// HostUnreadableLesson is the rule the teaching plane carries for the
// refusal, in the shape every entry's lesson takes: the lead, the id, the
// shapes, the why and what to run instead, generated from the list and the
// refusal's own words. Under a disabled registry it opens with the guard-off
// lead, as every lesson does.
func (r Registry) HostUnreadableLesson() string {
	host := hostUnreadableShapesOfTheHost()
	shapes := make([]string, len(host))
	for i, sh := range host {
		shapes[i] = sh.label() + " (" + sh.name + ")"
	}
	what := "the shapes the host's own command checker cannot read, " + strings.Join(shapes, ", ") +
		", in a command, in a `bash -c` or `zsh -c` string, or in a substitution it runs"
	if r.Disabled {
		return guardOffLead + " (" + hostUnreadableEntryID + "): " + what + ", make the host stop to ask a person before " +
			"the command runs, even when every permission is waived. Instead: " + hostUnreadableWayPast + "."
	}
	return "Refused by the guard (" + hostUnreadableEntryID + "): " + what + ". " + hostUnreadableWhy +
		" Instead: " + hostUnreadableWayPast + ". Not refused, for want of evidence that the host asks about them: " +
		"an in-place `sed -i`, a here-document and `python -c`."
}
