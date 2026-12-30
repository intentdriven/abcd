package guard

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// segment is one command in command position: the tokens of a single simple
// command, plus the index of the logical line (chain) it belongs to. Segments in
// the same chain are separated by `&&`, `;`, `||`, `|`, `&`, or a subshell
// parenthesis; a newline starts a new chain. The chain is what lets an entry
// require the cd-chain structure (`cd scratch && rm -rf *`) without matching an
// unrelated `rm` on the next line.
//
// A token that carries the output of a command substitution holds unknownMark
// where that output goes (unknown.go): the word is unknown, and every reader
// asks unknown.go what it can be.
type segment struct {
	tokens []string
	chain  int
	// braceGroup records that this command carried an UNQUOTED brace group the
	// tokenizer did not expand: one whose expansion passed the cap
	// (braceexpand.go), or one the look-ahead ran out of budget on. bash
	// rewrites such a group into words the guard never computed, so it cannot
	// say what the argv will be; the flag is how it says so, and Check turns it
	// into a fail-closed block. A group within the cap is expanded instead.
	braceGroup bool
	// functionQuoted records a `function` keyword at command position whose
	// NAME, or the `{` after it, the line quotes or escapes (functionQuoted),
	// and functionUnread one the walk met in any form but the ordinary one
	// (skipFunction). Check holds either (functionFormSignal).
	functionQuoted bool
	functionUnread bool
	// namesUnread records a `()` definition of more than one name
	// (`f x() { …; }`), which zsh reads as a definition of each: Check holds
	// it (functionFormSignal), as it does a line that redefines a name where
	// the guard does not see it (namesRedefined).
	namesUnread bool
	// afterGroup records a command whose words follow a group's `)` with no
	// separator between (`length(l) - length(t)`, a `[[ … =~ (…)- ]]`
	// pattern): no shell runs its first word as a program, so a `-` there
	// is not zsh's modifier (namesRedefined).
	afterGroup bool
	// definesFunction holds the names of the functions a command defines, by
	// `NAME()` or the `function` keyword, and argumentsUnread records a
	// command that reads a function's arguments in a form whose value is not
	// the call's word as it is (`${1#x}`, `$=1`, zsh's `$argv`). Check reads
	// each call of a defined function with its words in the arguments' place
	// (functionCallReadings).
	definesFunction []string
	argumentsUnread bool
	// hostShape is one more than the index in hostUnreadableShapes of the
	// first shape the host's own command checker cannot read that a
	// parameter expansion in the command's text holds, 0 for none
	// (hostunreadable.go). A shape the tokenizer read where no command was
	// emitted rides on the next one, or on a segment of its own at the end.
	hostShape int
	// bareIFS and bareIFSAssign count the times the command's words spell
	// IFS, and assign it, as the text they were read from spells it
	// (plainIFSCounts): unwordedIFS and unwordedIFSAssign net the text's
	// count against them.
	bareIFS, bareIFSAssign int
	// nest is how many commands a substitution suspends around this one, 0
	// at its text's own level; braceOdd records a `{` or `}` word that
	// neither opens a group where a command starts nor closes one as the
	// command's first word; anonymousFunction records zsh's anonymous
	// function, `() { …; } words`, opening at this command. functionBody
	// places a function's body by them.
	nest              int
	braceOdd          bool
	anonymousFunction bool
	// begin is the offset in the text tokenized of the command's first word;
	// end, below, is where the command ends. Only a command of the text's
	// own, at nest 0, reads them as offsets into that text (spliceCall).
	begin int
	// heredocUnterminated records that this command opened a here-document
	// whose delimiter line never came, so the tokenizer read the rest of the
	// input as body without knowing whether it WAS body. bash runs such a line
	// (it recovers silently), so it cannot be an error — the hook maps an error
	// to fail-open — and it cannot be an allow either, because a `<<` the
	// classifier misread has swallowed every later command. Check turns the
	// flag into a fail-closed block, the braceGroup precedent.
	heredocUnterminated bool
	// substitutionUnread records a command substitution the tokenizer did not
	// read: one nested inside double quotes past maxQuotedSubstitutionDepth,
	// one whose own text does not tokenize, one whose body holds a case
	// command (whose pattern `)` the span cannot be told from the close by),
	// or one the closing scans ran out of budget on. bash runs its command all
	// the same, so Check turns the flag into a fail-closed block, the
	// braceGroup precedent. It rides on an empty segment of its own, the way an
	// unterminated here-document with no command to hang on does.
	substitutionUnread bool
	// stdinStream records that the command's standard input is a stream of
	// text: a pipe from the command before it, a here-document, or a
	// here-string, or a pipe into a group it sits in. A shell reading its
	// script from that stream runs text the guard read as data
	// (iss-2609251640462464).
	stdinStream bool
	// globbed is parallel to tokens and records, per token, that it carried an
	// UNQUOTED, unescaped `*`, `?` or `[` — a word bash expands against the
	// working directory before the command runs, so the bytes here are a
	// PATTERN and the argv may be any word it matches. nil when no token is
	// globbed, which is nearly every segment. Like braceGroup it is a record of
	// what the tokenizer could not resolve, per token instead of per segment,
	// because a glob's expansion IS decidable at the positions an entry
	// constrains (match.go) where a brace group's is not.
	globbed []bool
	// valueGlob records, per token index of a reading with the line's values
	// in place (carriedSegments), that a value placed in the word is a
	// pattern the shell matches: one an unquoted pattern in a for list gave
	// (the names it matched), or one standing unquoted where it is used
	// (`d=*; touch $d/x`). Only the lab store's rule reads it, as the same
	// pattern written in the word (lineWalk.uses).
	valueGlob map[int]bool
	// literal records, per token index, the fixed output of a word that is
	// wholly one command substitution whose output is known — `$(cat <<'EOF'
	// … EOF)` (literalHeredocOutput) — and whether the word was double-quoted.
	// The token itself stays unknown; the readers ALSO read the word as this
	// output (payloadRefsOf, fixedOutputSegment), so no verdict the unknown
	// reading reaches is lost.
	literal map[int]wordLiteral
	// fromFixedOutput records a segment fixedOutputSegment built: another
	// reading of the segment carrying the output, not another command. A
	// reading carriedReadings built, with the values the text assigned in its
	// words, is another reading in the same way and carries it too.
	fromFixedOutput bool
	// valuesPlaced records a reading carriedReadings built. Tier 2 does not
	// speculate on it: the command's own reading was speculated on, and a
	// value in place only spells out more text for a guess to fire on.
	valuesPlaced bool
	// heredocs is the lines of the here-documents the command opens, their
	// delimiters included.
	heredocs string
	// names is the table of the script the command stands in, nil on the
	// typed line; unsplit is spelled for the words ifsSplit marks, as written.
	names   *nameTable
	unsplit map[int][]string
	// readOf is one more than the index a command had when readings were made
	// of it; the command, its readings and their rewrites carry it (places).
	readOf int
	// before is the names fetches had written when a script's command
	// started.
	before *fetchedSet
	// unreadArgs records a positional reading whose words a `set` took from
	// an unquoted word the line does not fix, and tokens[placedFrom:placedTo]
	// are the first words it placed.
	unreadArgs           bool
	placedFrom, placedTo int
	// programSupplied records a reading xargsSupplied built whose program is
	// xargs's -J string, so the program and the words after it are all input
	// xargs reads: any of them can be a verb.
	programSupplied bool
	// speculative records a window Tier 2 reads from a later word of a command
	// (speculate.go): a guess, which holds none of the per-word records.
	speculative bool
	// casePattern records a command a `)` with no `(` open ended, with the
	// ones a `|` joined to it: a case pattern and its alternatives, whose
	// words are matched against and never run.
	casePattern bool
	read        *markReading // casemark.go
	// ifsAssignInText records, on the segment namesIFSInText rides on, that the
	// text assigns IFS where no word reads it (unwordedIFSAssign).
	ifsAssignInText bool
	// definedByParens records a command that is a function's name, which a
	// `()` after it defines.
	definedByParens bool
	// variable records, per token index, that every unknown part of the word
	// is a parameter expansion's value, a variable set before the line ran,
	// and none a substitution's output (iss-2609251824244354), with the word
	// spelled with varMark where each value goes (`--\x01`), or "" for a word
	// brace expansion made. nil when no word is. Three readings take it: a
	// variable's value is not read as a stream path or as a program whose
	// entry names nothing but itself and its operands (variableCarried in
	// unknown.go), and a string handed to a shell carries the value's mark
	// for the re-read to take as a variable's (payloadView).
	variable map[int]string
	// transformed records, per token index, a word filed under variable one of
	// whose sites is written with a trim, a replacement, a substring or a case
	// change (varSite.transform): it prints another text than the value, so no
	// reading takes it for the value of the names it spells.
	transformed map[int]bool
	// spelled records, per token index, a word holding a parameter
	// expansion's mark as the line WROTE it, as the set of texts it can
	// print (spellWritten): each variable's mark replaced by each text its
	// expansion can print (`$HOME`, `${PWD}`; `${DIR}` and `$HOME` for
	// `${DIR:-$HOME}`; a simple name the next byte would extend is braced),
	// every substitution's mark dropped, and a mark whose text is not known —
	// a varMark carried into a payload's text — kept as unknownMark. Only an
	// entry's arg_values read it (writtenMatches): every other reading takes
	// the token, where the variable is the unknown word's mark
	// (iss-2609290321312087). nil when no word holds a variable.
	spelled map[int][]string
	// namesIFSInText records that the text a tokenize call read holds the
	// name IFS or assigns through a target that holds an expansion
	// (targetsAnExpansion), wherever it stands: an arithmetic body or a subscript leaves no word to read it
	// in. It rides on an empty segment of its own, as substitutionUnread
	// does, and namesIFS reads it.
	namesIFSInText bool
	// assignsInText is the names a `${NAME:=w}` or `${NAME=w}` anywhere in
	// the text a tokenize call read can assign (expansionAssigns), riding on
	// an empty segment of its own as namesIFSInText does; namesAssigned
	// reads it.
	assignsInText []string
	// numbersInText is the names an arithmetic expression or a redirection
	// naming its descriptor anywhere in the text a tokenize call read can
	// assign a number to (numberAssigns), riding on the same segment as
	// assignsInText. Only the export walk reads it (exportWalk).
	numbersInText []string
	// ifsSplit records, per token index, a spelled word whose fields rest on
	// the default IFS (ifsSplits in unknown.go), which a line that names IFS
	// reads as past its bound (capIFSSplits). nil when no word is.
	ifsSplit map[int]bool
	// fieldSplit records, per token index, a word in which an unquoted
	// parameter expansion or command substitution stands, whose value the
	// shell splits into fields, so the word can stand for several words.
	// nil when no word does. envSetBefore reads it.
	fieldSplit map[int]bool
	// canSplit records, per token index, a word that can stand for several
	// words or none: an unquoted expansion or substitution, or a quoted one
	// that yields one word per element or field (`"$@"`, `"${a[@]}"`, a
	// subscript, zsh's `"${=V}"` or a `(…)` flag). A quoted expansion of one
	// value (`"${x:-.}"`, `"${x%/*}"`, `"$x:h"`) is in fieldSplit but not
	// here. oneKnownOperand reads it. nil when no word can.
	canSplit map[int]bool
	// nameSplit records, per token index in canSplit, a word that can split
	// or vanish only through unquoted plain names (`$REPO`, `${HOME}/src`,
	// `$PWD:h`, `${REPO:-.}`; varSite.name) and unquoted command substitutions (`$(git rev-parse
	// --show-toplevel)`, a backtick): no flag, modifier, subscript, operator,
	// arithmetic or `$!`, and no quoted expansion that yields several words.
	// oneKnownOperand reads it. nil when no word is.
	nameSplit map[int]bool
	// varLead records, per token index, a word that opens with a variable
	// whose value can be empty directly followed by `/` (opensUnguardedPath
	// in varpath.go), which empty names a path from the filesystem root. Only
	// an entry's arg_shapes read it (ShapeUnguardedVariablePath). nil when no
	// word does.
	varLead map[int]bool
	// parenWord records that an unquoted ( stands in one of the command's
	// words after its name: glued to a word (x(.), build/l(:A)) or opening
	// one (rm -rf (a)(:A)). bash refuses such a line; zsh reads the ( as glob
	// qualifiers or modifiers, which can change the path the word names. The
	// tokenizer splits the word there, so the segment holds the record.
	parenWord bool
	// qualifierCode holds the shell code zsh glob qualifiers in such a `(`
	// run: an `e` qualifier's string (`*(e:'…':)`, `*(e{…})`) and a `+name`
	// qualifier's function or command (zshQualifierCode). The payload reading
	// reads each as the string an eval runs.
	qualifierCode []string
	// qualifierUnfixed records a `(` glued to a word whose qualifier list
	// holds an expansion (`*($q)`, `*(e:"$q":)`): zsh reads the list as
	// qualifiers once the word is expanded, so the code they run is not
	// text on the line. Check turns it into a fail-closed block.
	// qualifierPositional records one whose expansions are all positional
	// or special parameters (`*($1)`, `x($0)`), which Check refuses only
	// where the text can set them (positionalsSet).
	qualifierUnfixed, qualifierPositional bool
	// leadFrom records, per token index, a spelled word holding a value a
	// guard keeps from being empty or a site whose empty text leaves a `/`
	// first (emptyOpensPath in varpath.go), as the word and its sites, from which only a payload re-read's varLead spells
	// it again (leadSpelling in varpath.go, spellPayload). nil when no word
	// does.
	leadFrom map[int]leadSource
	// arrivals caches commandArrivals(tokens) once Check has its final
	// segments (walked records that it is set), so the walk to command position
	// is paid once per segment rather than once per entry. A segment built
	// anywhere else leaves it unset and is walked when read.
	arrivals []arrival
	walked   bool
	// walkCapped records that the walk stopped at maxUnknownSites, which
	// Check refuses.
	walkCapped bool
	// feeds records, per token index, where the output a word holds comes
	// from: the commands each command substitution in it ran, nested ones
	// included. nil when no word holds one. It is what lets an entry read a
	// command's arguments by the command that printed them (Pattern.ArgsFrom):
	// `kill $(pgrep -f make)` is a kill by name.
	feeds map[int][]feed
	// piped records the commands before this one in its pipeline, whose output
	// is its standard input, with the commands their own substitutions ran;
	// the zero feed when it reads no pipe. `pgrep -f make | xargs kill` hands
	// kill what pgrep printed.
	piped feed
	// stdinIn and argsIn are what reaches a command of a command string from
	// the command that runs the string (expandPayloads): the standard input a
	// shell passes on to the commands of its string (`pgrep make | sh -c
	// 'xargs kill'`), and, where xargs runs the shell, the input xargs hands
	// it, which reaches the string's commands through `{}` or `"$@"` (`pgrep
	// make | xargs sh -c 'kill "$@"' _`). A Tier 2 window that starts after an
	// xargs carries that xargs's input in argsIn the same way. stdinIn also
	// holds what was piped into a group the command sits in (tokenizeAt's
	// groupIn): `pgrep make | { sleep 1; xargs kill; }`. nil when nothing
	// reaches the command from outside its own line.
	stdinIn []feed
	argsIn  []feed
	// carries records commands whose output reaches this command by a way
	// no word's substitution and no pipe names: a value the text assigned
	// from their output that its words hold, or a file the text wrote with
	// their output that it reads (carried.go). A run that names this command
	// reads them as its own (segmentHits), so `echo "$p" | xargs kill` after
	// `p=$(pgrep make)` hands kill what pgrep printed, and so does `xargs
	// kill < p` after `pgrep make > p`. nil when nothing does.
	carries []feed
	// processSearch records a grep, or a matching awk, that filters a ps
	// listing: a search by name, which an entry that names pgrep as a
	// source reads as one (fileCarries, segmentHits).
	processSearch bool
	// runsFetched records a shell, `source` or direct run of a file an
	// earlier command of the same text wrote from a network fetch: the
	// stream a pipe from the fetch would be, behind a file name
	// (fileCarries, iss-2610120916248850).
	runsFetched bool
	// fetchedByGuess records that every reading in which the command runs a
	// fetched file is at a program nothing fixes, handed the file elsewhere
	// than as its first operand (scriptguess.go).
	fetchedByGuess bool
	// fetched is the names fetches wrote by the end of this command, its
	// own call's earlier commands and what its carrier was handed included,
	// and fetchedIn what the command whose string this is was handed: a
	// string a shell runs after a fetch runs the fetched file as the line
	// around it would (fileCarries). nil where no fetch came before.
	fetched, fetchedIn *fetchedSet
	// home and at name the segment in the tokenize call that emitted it,
	// list.segs[at]; home is nil for a segment built anywhere else. They are
	// what a command's own string is filed under (segList.payloads).
	home *segList
	at   int
	// redirects records the command's redirections in the order written,
	// each with its target as the shell reads the word (redirectWord). The
	// matchers never read them: the operator and the target are dropped from
	// tokens, as before. The script reading (script.go) reads them for the
	// file a shell's standard input comes from and for the files a command
	// writes. A command of redirections alone (`> f`) is a segment with no
	// tokens.
	redirects []redirect
	// afterAnd records that `&&` joined this command to the one before it in
	// its chain, so it runs only when that one succeeded (script.go follows a
	// `cd` only that far).
	afterAnd bool
	// background records that a lone `&` ended this command, or, where the
	// command it ends was already read (a subshell's close), the one read
	// last before it: the shell runs it beside the commands after it rather
	// than before them.
	background bool
	// end is the byte offset, in the text the outermost tokenize call read,
	// where the command ended; the script reading names a script's line by it.
	end int
	// carrier is 1 + the index, in the segments Check reads, of the command
	// whose string this command came from (expandPayloads), and 0 for a
	// command of the text itself. depth is how many execute-a-string layers
	// deep it sits, counted from the text the reading began at.
	carrier int
	depth   int
	// apart records a command of a substitution read as a text of its own
	// (tokenizeAt's follow): its begin counts in that text, and end is where
	// the scan that found the substitution started in the text around it.
	// carriedText is the string a command of a string another command runs
	// was read from (expandPayloads), "" for any other command; its begin
	// counts in that string.
	apart       bool
	carriedText string
	// elsewhere records a command of a string that a wrapper runs from another
	// folder; the main-checkout rule does not place it (markElsewhere).
	elsewhere bool
	// sourced holds the commands of each file this command sources, as the
	// script reading judged them (readTarget), one list per file, so an
	// export a file makes holds for the commands after this one
	// (exportStep). nil where the command sources nothing the guard read.
	sourced [][]segment
	// arrayOf names the variable whose array assignment (`fpath=(a b)`) this
	// command's words are elements of, and arrayAppend records `+=`; "" for
	// any other command. The words are still read as a command, as before;
	// the script reading (script.go) also takes them as the variable's value
	// (iss-2610111600022820).
	arrayOf     string
	arrayAppend bool
	// brokenGroup records a command flushed after a pattern group glued to a
	// word closed that a `;`, an `&`, a newline or a redirection had ended (parenFrame.
	// broken): zsh ran the commands in it in the shell around it, so the
	// walk leaves the place from here on unfixed.
	brokenGroup bool
	// gluedWhole is, on a command one of whose words a pattern group stands
	// glued to (`st(a)te`, `/tmp/p/(x|y)`, `a*(N)`) or opens after its name
	// (`cp (x|y) d`), the command as zsh reads it: that word kept whole, the
	// group's text in it behind unknownMark, so the line does not fix it, and
	// the words after the group still the command's own. The split reading
	// above, where the group's text is commands of its own and the words after
	// it another command, is what every other rule reads; the lab store's
	// rule reads this one in place of the part before the group (walkLine).
	// nil on every other command.
	gluedWhole *segment
	// shells names each shell of its own the command runs in, outermost
	// first: the offset of each `( … )` group's or substitution's opening
	// in the text tokenized, and, for a substitution read apart, a mark of
	// that substitution followed by the shells within its own text. Two
	// commands share a shell where one's list opens the other's, so a change
	// of directory one makes holds for the other only then (walkLine).
	shells []int
}

// redirect is one redirection of a command: the descriptor it names (-1 for
// the operator's default), the operator as written (`<`, `>`, `>>`, `>|`,
// `<>`, `<&`, `>&`, `&>`, `&>>`), and its target word.
type redirect struct {
	fd     int
	op     string
	target pathWord
}

// pathWord is a word read as a path the shell will open: its text after quote
// removal, whether a leading unquoted `~` asks for tilde expansion, and ok,
// which is false where the word holds an expansion, a substitution or a glob
// whose value the line does not fix.
type pathWord struct {
	text  string
	tilde bool
	ok    bool
	// base is, for a word the line does not fix, its last path component
	// where that is literal text (`"$T/n.sh"` is n.sh), else "".
	base string
	// dirLoose marks, beside a base, that the component before it is not
	// literal either (literalDirLoose): `"$T/n.sh"`, not `"$T/d/n.sh"`.
	dirLoose bool
	// raw is, for a word the line does not fix, the word as the line spells
	// it, quotes and all.
	raw string
}

// redirectWord reads a redirection's raw target the way the shell reads it:
// quotes removed, backslashes taken, a leading unquoted `~` marked for tilde
// expansion. A `$`, a backtick or an unquoted glob character leaves a word
// the line does not fix, and ok is false.
func redirectWord(raw string) pathWord {
	var b strings.Builder
	w := pathWord{ok: true}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '\\' && i+1 < len(raw):
			i++
			b.WriteByte(raw[i])
		case c == '\'':
			j := strings.IndexByte(raw[i+1:], '\'')
			if j < 0 {
				return pathWord{}
			}
			b.WriteString(raw[i+1 : i+1+j])
			i += 1 + j
		case c == '"':
			j := i + 1
			for ; j < len(raw) && raw[j] != '"'; j++ {
				switch raw[j] {
				case '$', '`':
					return pathWord{}
				case '\\':
					if j+1 < len(raw) && strings.IndexByte("$`\"\\", raw[j+1]) >= 0 {
						j++
					}
				}
				b.WriteByte(raw[j])
			}
			if j >= len(raw) {
				return pathWord{}
			}
			i = j
		case c == '$' || c == '`' || c == '*' || c == '?' || c == '[':
			return pathWord{}
		case c == '~' && i == 0:
			w.tilde = true
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	w.text = b.String()
	return w
}

// literalBase is the last path component of a raw word whose earlier part
// the line does not fix, where that component is literal text after quote
// removal: `"$T/n.sh"`, `$T/'n.sh'` and `"$T"/n.sh` are n.sh. A component
// holding an expansion, a glob, a backslash or anything else the shell
// reads specially, or a word with no slash, gives "".
func literalBase(raw string) string {
	i := strings.LastIndexByte(raw, '/')
	if i < 0 {
		return ""
	}
	rest := raw[i+1:]
	if strings.ContainsAny(rest, "$`\\*?[]{}()<>|&;~ \t\n") {
		return ""
	}
	rest = strings.NewReplacer(`"`, "", "'", "").Replace(rest)
	if rest == "" || rest == "." || rest == ".." {
		return ""
	}
	return rest
}

// literalDirLoose reports whether the component before raw's last one is
// not literal text as literalBase reads one: an expansion, a glob or
// anything else the shell reads specially, or "." or "..", so the directory
// the last component lands in is wherever the line's unknown part says.
// `"$T/n.sh"` and `"$T"/n.sh` are; `"$T/d/n.sh"` is not, nor is a word
// with no slash.
func literalDirLoose(raw string) bool {
	i := strings.LastIndexByte(raw, '/')
	if i <= 0 {
		return false
	}
	dir := raw[:i]
	dir = dir[strings.LastIndexByte(dir, '/')+1:]
	if strings.ContainsAny(dir, "$`\\*?[]{}()<>|&;~ \t\n") {
		return true
	}
	dir = strings.NewReplacer(`"`, "", "'", "").Replace(dir)
	return dir == "" || dir == "." || dir == ".."
}

// feed is a run of segments one tokenize call emitted, list.segs[lo:hi]: the
// commands whose output a word holds (segment.feeds) or a command reads on its
// standard input (segment.piped). It names the run rather than copying it, so
// recording one costs the same whatever it holds, and the question an entry
// asks of it — does any of these commands match — is answered from a count the
// list keeps per question (feed.hits), so asking it of nested runs costs no more
// than asking it once of the whole list.
type feed struct {
	list   *segList
	lo, hi int
}

// segList is one tokenize call's output, shared by every feed that call
// recorded. segs is set when the call returns; hits caches, per list of source
// patterns an entry names, how many of the first i segments match one of them.
//
// payloads holds, per index, the segments of the command strings that
// segment runs (expandPayloads), so a run that holds `sh -c 'pgrep make'`
// holds the pgrep too: `kill $(sh -c 'pgrep make')` is a kill by name.
type segList struct {
	segs []segment
	hits map[*Pattern][]int
	// named is hits counted over the searches the text spells (namedHits).
	named map[*Pattern][]int
	// printed counts the downloads that print what they fetch, without and
	// with one an unnamed program makes (printsFetch), listing the commands
	// that name a process listing, and reading holds which commands read
	// which fetched name.
	printed [2][]int
	listing []int
	reading *listReads
	// fetching is fetchPrograms.
	fetching map[string][][]string
	payloads map[int][]segment
	// defs caches what segs define (defines).
	defs *definitions
}

// addPayload files the segments of a command string segment at runs.
func (l *segList) addPayload(at int, psegs []segment) {
	if l.payloads == nil {
		l.payloads = map[int][]segment{}
	}
	l.payloads[at] = append(l.payloads[at], psegs...)
}

// wordLiteral is the fixed text of a word whose every fixed-output command
// substitution is replaced by what it prints (segment.literal, joinedLiteral).
// split records that one of them stood unquoted, so bash splits its output
// into words, and expands each as a pattern, before the command runs: words
// is then what the word becomes. Otherwise text is the one word, verbatim.
type wordLiteral struct {
	text  string
	split bool
	words []string
}

// litPiece is one fixed-output substitution in the word being built: the
// offset of the unknownMark it left in the word, what it prints, and whether
// it stood unquoted.
type litPiece struct {
	at    int
	text  string
	split bool
}

// joinedLiteral is the word cur, whose marks at the pieces' offsets stand for
// fixed outputs, as bash builds it (review7-guard finding 3): each output
// joined to the text written beside it, and an unquoted one split on blanks
// and newlines, the default IFS, so its first and last words join the text on
// either side and a blank at its edge ends the word there. Text written in
// the word, quoted or not, is never split, and a mark no piece names stays in
// the word, unknown.
func joinedLiteral(cur []byte, pieces []litPiece) wordLiteral {
	split := false
	for _, p := range pieces {
		split = split || p.split
	}
	var b []byte
	n := 0
	if !split {
		for _, p := range pieces {
			b = append(append(b, cur[n:p.at]...), p.text...)
			n = p.at + 1
		}
		b = append(b, cur[n:]...)
		tally(len(b))
		return wordLiteral{text: string(b)}
	}
	var words []string
	open := false
	for _, p := range pieces {
		if p.at > n {
			b, open = append(b, cur[n:p.at]...), true
		}
		n = p.at + 1
		tally(len(p.text))
		if !p.split {
			b, open = append(b, p.text...), true
			continue
		}
		for k := 0; k < len(p.text); k++ {
			switch c := p.text[k]; c {
			case ' ', '\t', '\n':
				if open {
					words = append(words, string(b))
					b, open = b[:0], false
				}
			default:
				b, open = append(b, c), true
			}
		}
	}
	if n < len(cur) {
		b, open = append(b, cur[n:]...), true
	}
	if open {
		words = append(words, string(b))
	}
	return wordLiteral{split: true, words: words}
}

// globAt reports whether token i carried an unquoted glob metacharacter.
func (s segment) globAt(i int) bool {
	return i >= 0 && i < len(s.globbed) && s.globbed[i]
}

// What a pattern group in segment.gluedWhole stands glued to: the command's
// last word, its last redirection's target, or neither (a group that opens a
// word of its own).
const (
	gluedToNone = iota
	gluedToWord
	gluedToRedirect
)

// wholeView is s.gluedWhole, made from s on first use: s's words and
// redirections, with no per-word record but the glob one, which the reading of
// the whole command keeps in step with its words.
func (s *segment) wholeView() *segment {
	if s.gluedWhole == nil {
		w := *s
		w.tokens = append([]string(nil), s.tokens...)
		w.globbed = nil
		if s.globbed != nil {
			w.globbed = append(make([]bool, 0, len(s.tokens)), s.globbed...)
		}
		w.redirects = append([]redirect(nil), s.redirects...)
		w.literal, w.variable, w.transformed, w.spelled = nil, nil, nil, nil
		w.ifsSplit, w.fieldSplit, w.varLead, w.leadFrom, w.feeds = nil, nil, nil, nil, nil
		w.arrivals, w.walked, w.walkCapped = nil, false, false
		w.gluedWhole = nil
		s.gluedWhole = &w
	}
	return s.gluedWhole
}

// glue extends the whole command's word a group stands glued to (to) with
// text, which the line does not fix: its last word, or its last redirection's
// target; with to gluedToNone, text is a word of its own.
func (s *segment) glue(to int, text string) {
	switch {
	case to == gluedToRedirect && len(s.redirects) > 0:
		t := &s.redirects[len(s.redirects)-1].target
		if t.ok {
			t.raw = t.text
		}
		t.ok, t.raw = false, t.raw+text
	case to == gluedToWord && len(s.tokens) > 0:
		s.tokens[len(s.tokens)-1] += text
	default:
		s.tokens = append(s.tokens, text)
		if s.globbed != nil {
			s.globbed = append(s.globbed, false)
		}
	}
}

// globSlice returns the globbed record for tokens[lo:hi], or nil when nothing in
// the range is globbed — the shape a sub-segment built from a token window
// (Tier 2) carries forward.
func (s segment) globSlice(lo, hi int) []bool {
	if s.globbed == nil {
		return nil
	}
	if hi > len(s.globbed) {
		hi = len(s.globbed)
	}
	if lo >= hi {
		return nil
	}
	for _, g := range s.globbed[lo:hi] {
		if g {
			return s.globbed[lo:hi]
		}
	}
	return nil
}

// feedsSlice returns the feeds of tokens[lo:hi], indexed from lo, or nil when
// none of those words holds one — the record a sub-segment built from a token
// window (Tier 2) carries forward. It reads the window's words, not the whole
// record, so a window costs what its words do.
func (s segment) feedsSlice(lo, hi int) map[int][]feed {
	if len(s.feeds) == 0 {
		return nil
	}
	var out map[int][]feed
	for i := lo; i < hi; i++ {
		if fs, ok := s.feeds[i]; ok {
			if out == nil {
				out = map[int][]feed{}
			}
			out[i-lo] = fs
		}
	}
	return out
}

// tokenize splits a candidate command line into command-position segments,
// honouring shell quoting: single quotes are literal, double quotes take the
// POSIX backslash escapes, and a backslash outside quotes escapes the next
// character. Operators and comments are recognised OUTSIDE quotes only, which is
// exactly what keeps a hazard named inside a quoted argument from ever reaching
// command position.
//
// The tokenizer stops at the token boundary: a command string carried as a DATA
// argument — `sh -c '<payload>'`, `eval '<payload>'`, `bash -lc "<payload>"`,
// `env -S<value>` — stays one opaque token here. Descending into that payload is
// the execute-a-string family's job, done ONCE in Check via expandPayloads
// (payload.go), never in this splitter — so a hazard hidden there is matched
// (iss-200), while an uninspectable payload takes the family's posture.
func tokenize(line string) ([]segment, error) {
	budget := closeScanBudget(len(line))
	return tokenizeAt(line, 0, &budget)
}

// maxQuotedSubstitutionDepth bounds how deeply substitutions nested inside
// double quotes are followed. Each level re-tokenizes its own text, so the
// bound keeps the cost linear in the line. A substitution nested deeper is not
// read, and its command runs all the same, so reaching one raises the
// fail-closed substitutionUnread flag (iss-2609251640353405).
const maxQuotedSubstitutionDepth = 8

const (
	// closeScanPerByte and closeScanFloor size the budget the closing scans
	// (closingParen, closingDoubleQuote, closingBacktick) share across one
	// tokenize call. A scan that finds its close reads its own span, and a
	// byte is read once per double-quoted level around it — at most
	// maxQuotedSubstitutionDepth times, with room to spare here. A scan that
	// finds NO close reads to the end of the line, and each unterminated `$(`
	// inside double quotes started one: quadratic time on a line built of them
	// (review2-guard finding 6). The shared budget makes the total linear, and
	// running it down refuses the substitution as unread.
	closeScanPerByte = 8
	closeScanFloor   = 1 << 12
)

// closeScanBudget is the closing-scan budget for a line of n bytes.
func closeScanBudget(n int) int { return closeScanPerByte*n + closeScanFloor }

// charge spends n units of the closing-scan budget and counts them as work,
// reporting false once the budget cannot cover them.
func charge(budget *int, n int) bool {
	tally(n)
	if *budget < n {
		*budget = 0
		return false
	}
	*budget -= n
	return true
}

// The closing scans answer with an index, or with one of these.
const (
	// closeNone is a span with no close before the input ends: a syntax error
	// bash refuses to run, left as the literal text it is.
	closeNone = -1
	// closeUnread is a span the scan cannot read — a case command in its body,
	// or a spent budget — and is refused, fail-closed, as substitution-unread.
	closeUnread = -2
)

// tokenizeAt is tokenize at a double-quoted substitution depth, spending the
// closing-scan budget of the tokenize call it belongs to.
func tokenizeAt(line string, depth int, budget *int) ([]segment, error) {
	tally(len(line))
	var (
		segs []segment
		toks []string
		cur  []byte
		// apartN counts the substitutions read apart, each its own shell
		// (segment.shells).
		apartN int
		// shellPool holds every shells list handed to a segment, never
		// changed once handed, and lastShells the last one: a list that
		// is a prefix of it, or extends it at the pool's end, shares its
		// array, so a deep nest costs no copy of its depth per command.
		shellPool, lastShells []int
		// shellStack is the positions of the shells open (the frames in
		// parens but arithmetic ones), shellLow the fewest it has held since
		// lastShells was made from it, and savedOpen how many frames in
		// parens suspended an enclosing command: kept as frames open and
		// close (pushParen, popParen), so no command reads every frame open.
		shellStack          []int
		shellLow, savedOpen int
		// hasCur records that a word is being built, which an empty quoted
		// pair (`''`) makes true with no byte in cur.
		hasCur  bool
		chain   int
		pending []heredoc
		// braceGroup rides with the segment being built: an unquoted brace group
		// anywhere in it makes the whole command unexpandable, so the flag is
		// raised once and lands on the segment flushSegment emits.
		braceGroup bool
		// defNext records that the `(` ending the command being built
		// closes empty, as a function definition's does, and argsUnread
		// that the text read a function's arguments in a form no call's
		// word stands for (segment.definesFunction, segment.argumentsUnread).
		defNext, argsUnread bool
		// hostShape rides with the next segment emitted
		// (segment.hostShape); noteHostShape sets it.
		hostShape int
		// bareIFS and bareIFSAssign ride with the segment emitted
		// (segment.bareIFS); flushToken adds each word's.
		bareIFS, bareIFSAssign int
		// braceOdd rides with the segment (segment.braceOdd), anonNext
		// carries an empty `()` that ended no command to the command after
		// it (segment.anonymousFunction), and closingSub records the flush
		// of a substitution's last command, one level in (segment.nest).
		braceOdd, anonNext, closingSub bool
		// closedGroup records a plain group's `)` since the last flush, and
		// rides with the next command as segment.afterGroup.
		closedGroup bool
		// segBegin is where the command being built began (segment.begin),
		// and wordBegin where the word being built did (plainIFSCounts).
		segBegin, wordBegin int
		// curGlob rides with the WORD being built and globs with the segment:
		// an unquoted `*`, `?` or `[` marks the word as a pattern bash expands.
		// Only the default branch sets it — bytes that arrive through a quote,
		// a backslash or an ANSI-C decode are literal to bash too.
		curGlob bool
		globs   []bool
		// lits rides with the segment and records, per token index, the text
		// of a word holding a substitution whose output is fixed
		// (literalHeredocOutput), read as bash joins it (joinedLiteral);
		// curPieces holds those outputs for the word being built.
		lits      map[int]wordLiteral
		curPieces []litPiece
		// vars rides with the segment (segment.variable); curVar and curSub
		// record, for the word being built, that a parameter expansion and a
		// substitution left their mark in it (addCur).
		vars           map[int]string
		curVar, curSub bool
		// curSplit records, for the word being built, that an expansion
		// that can yield several words left its mark in it: an unquoted
		// command substitution, or a quoted parameter expansion other than
		// a plain name or positional; fieldSplits rides with the segment
		// (segment.fieldSplit).
		curSplit    bool
		fieldSplits map[int]bool
		// curMany is curSplit less a quoted expansion of one value;
		// manySplits rides with the segment (segment.canSplit).
		curMany    bool
		manySplits map[int]bool
		// nameSplits rides with the segment (segment.nameSplit); curOther
		// marks curMany set by anything but an unquoted command
		// substitution.
		nameSplits map[int]bool
		curOther   bool
		// spells rides with the segment (segment.spelled); curVarAt records,
		// for the word being built, where in cur each variable's mark stands
		// and the expansion's text, "" where it is not known.
		spells   map[int][]string
		curVarAt []varSite
		// splits rides with the segment (segment.ifsSplit).
		splits map[int]bool
		// leads rides with the segment (segment.varLead), and leadFrom with
		// it as segment.leadFrom.
		leads    map[int]bool
		leadFrom map[int]leadSource
		// transforms rides with the segment (segment.transformed).
		transforms map[int]bool
		// keywords records, per token index of the command being built, a
		// for, case, in or [[ the line leaves wholly unquoted, which
		// bashParens and testsWords read, and a `function`, the word after
		// it or a `{`, which functionQuoted reads.
		keywords map[int]bool
		// parenNext rides with the segment the next flushSegment ends
		// (segment.parenWord), and qualNext with it (segment.qualifierCode).
		parenNext bool
		qualNext  []string
		// qualUnfixedNext and qualPositionalNext ride with it as
		// segment.qualifierUnfixed and segment.qualifierPositional.
		qualUnfixedNext, qualPositionalNext bool
		// gluedHead is, from the `)` that closes a pattern group glued to a
		// word until the next command is ended, the index in segs of the
		// command the group's word belongs to, -1 otherwise: the next command
		// ended is the rest of that one (segment.gluedWhole). gluedJoin
		// records that the word goes on past the `)`, and gluedTo what the
		// group stands glued to in the whole command. flushedAt is the index
		// of the command the last flushSegment ended, -1 where it ended none,
		// and flushedInto the head it read that command as the rest of.
		gluedHead, gluedTo, flushedAt, flushedInto int
		gluedJoin                                  bool
		// inTest records that a `[[ … ]]` test opened in a command an `&&`,
		// an `||` or a group's paren ended before its `]]`, so the words read
		// next are still the test's (testsWords).
		inTest bool
		// curQuoted records that the word being built took a quote or an
		// escape, an empty quote pair included, which leaves no byte in cur.
		curQuoted bool
		// curMask is parallel to cur and records, per byte, whether it reached
		// the tokenizer unquoted (wordStruct) and whether it began its word
		// (wordRawStart) — what the brace expander needs to read a word the way
		// bash does, since a quoted `{`, `,` or `}` is text, not structure.
		curMask []byte
		// curBrace records that the word being built holds a `{` the look-ahead
		// took for a brace group, so flushToken hands it to the expander.
		curBrace bool
		// braceLim bounds what brace expansion may produce and scan across this
		// whole call; past it a word stays unexpanded and its segment is refused.
		braceLim = newBraceLimits()
		// braceBudget is the look-ahead braceExpansionAt may spend across this
		// whole call. See braceScanBudget: without a shared cap the per-`{`
		// forward scan is quadratic in the length of one word.
		braceBudget = braceScanBudget
		// lastList records that the previous operator was a list operator
		// (`&&`, `||`, `|`), whose newline is a line continuation rather than a
		// new command — `cd scratch &&\nrm -rf *` is one chain, not two.
		lastList bool
		// parens is the stack of grouping constructs still open at this point,
		// innermost last. It answers two questions — whether a `<<` reached
		// here is an arithmetic shift or a here-document redirection, and
		// whether a `)` read here can close a substitution — and both are
		// answered by what ENCLOSES the byte, never by the bytes after it. See
		// inArithmetic and inSubstitution.
		parens []parenFrame
		// chainSeq is the highest chain number handed out so far. A newline
		// takes the next one rather than incrementing chain, because a
		// substitution restores its enclosing command's chain when it closes:
		// counting up from the restored value would hand a later line a number
		// an inner line already holds, and precededByCD would read the two as
		// one chain.
		chainSeq int
		// procSubNext records that the redirection branch just read the `<`/`>`
		// of a process substitution, so the `(` that follows opens one.
		procSubNext bool
		// curStdin rides with the segment being built: its standard input is a
		// here-document or a here-string. pipeNext records that the next
		// command emitted reads a pipe. Both land on segment.stdinStream.
		curStdin bool
		pipeNext bool
		// docOwners is parallel to pending and records, per here-document, the
		// index in segs of the command that opened it, or -1 while that
		// command is still being built; curDocs holds the documents the
		// command being built opened. The substitutions an unquoted body runs
		// print the command's standard input (segment.stdinIn), as a
		// here-string's do.
		docOwners []int
		curDocs   []int
		// docFloor is where, in pending, the documents the innermost open
		// substitution opened begin: the ones before it wait for the line
		// after that substitution closes (openSubstitution).
		docFloor int
		// feeds rides with the segment and records, per token index, the
		// commands whose output the word holds (segment.feeds); curFeeds holds
		// them for the word being built. pipeFrom is where, in segs, the
		// pipeline the command being built belongs to began: the commands from
		// there on are what a pipe hands it (segment.piped).
		feeds    map[int][]feed
		curFeeds []feed
		pipeFrom int
		// patAlts holds the commands of the line so far that a `|` ended
		// outside every paren: a case pattern's alternatives if a `)` with
		// no `(` open ends the next (segment.casePattern).
		patAlts []int
		// braceFrom holds, per `{ … }` group still open, the pipeFrom its
		// opening word stood in. A group's output is everything its commands
		// print, so the pipeline a `}` closes resumes where the group began:
		// `{ pgrep make; } | xargs kill` hands kill what pgrep printed, though
		// the separator inside the group began a pipeline of its own. A `( … )`
		// group keeps the same record on its frame (parenFrame.pipeFrom).
		braceFrom []groupOpen
		// groupIn is what was piped into the groups open here, as one run, or
		// nil when no pipe reaches one. A pipe into a group is the standard
		// input of every command in it, so each command emitted inside reads
		// it (segment.stdinIn, segment.stdinStream), not only the ones before
		// the group's first separator: `pgrep make | { sleep 1; xargs kill; }`
		// hands kill what pgrep printed. A group's close restores the value
		// its opening word saved (groupOpen.in, parenFrame.groupIn).
		groupIn []feed
		// list is this call's output as the feeds it records name it.
		list = &segList{}
		// curRedirs rides with the segment (segment.redirects); andNext
		// records that the last list operator read was `&&`, and lands on
		// the next segment emitted (segment.afterAnd); pos is where the loop
		// stands, which a segment emitted records as its end.
		curRedirs []redirect
		andNext   bool
		pos       int
	)
	gluedHead, flushedAt, flushedInto = -1, -1, -1
	caseSeen := 0
	// brokenNext records a pattern group glued to a word that did not
	// balance (parenFrame.broken), for the next command flushed
	// (segment.brokenGroup).
	brokenNext := false
	// noteBroken marks the pattern group glued to a word open here, if any,
	// as one a `;`, an `&`, a newline or a redirection ended.
	noteBroken := func() {
		if n := len(parens); n > 0 && parens[n-1].glued > 0 && parens[n-1].kind == parenGroup {
			parens[n-1].broken = true
		}
	}
	defer func() { list.segs = segs }()
	// stdinHere is what a group or a substitution opening here reads on its
	// standard input from outside the command line's own words: what was
	// piped into the groups open here, widened by the pipe into the command
	// being built, when one reaches it.
	shellsNow := func() []int {
		// The first shellLow of the shells open are still those lastShells
		// was made from, the rest opened since.
		n := len(shellStack)
		if n == 0 {
			return nil
		}
		common := min(shellLow, len(lastShells), n)
		if common == n {
			return lastShells[:n:n]
		}
		start, from := len(shellPool), 0
		if common == len(lastShells) && common > 0 && &shellPool[len(shellPool)-1] == &lastShells[common-1] {
			start, from = len(shellPool)-common, common
		}
		shellPool = append(shellPool, shellStack[from:]...)
		lastShells = shellPool[start:len(shellPool):len(shellPool)]
		shellLow = n
		return lastShells
	}
	// shellFrameKind reports whether a frame of kind is a shell of its own.
	shellFrameKind := func(kind parenKind) bool {
		return kind != parenArithmetic && kind != parenArithExp
	}
	// pushParen opens f, and popParen closes the innermost frame open.
	pushParen := func(f parenFrame) {
		parens = append(parens, f)
		if shellFrameKind(f.kind) {
			shellStack = append(shellStack, f.pos)
		}
		if f.saved != nil {
			savedOpen++
		}
	}
	popParen := func() parenFrame {
		top := parens[len(parens)-1]
		parens = parens[:len(parens)-1]
		if shellFrameKind(top.kind) {
			shellStack = shellStack[:len(shellStack)-1]
			shellLow = min(shellLow, len(shellStack))
		}
		if top.saved != nil {
			savedOpen--
		}
		return top
	}
	stdinHere := func() []feed {
		if pipeNext && len(segs) > pipeFrom {
			in := feed{list: list, lo: pipeFrom, hi: len(segs)}
			if len(groupIn) > 0 {
				in.lo = min(in.lo, groupIn[0].lo)
			}
			return []feed{in}
		}
		return groupIn
	}
	// openGroup is read where a `{ … }` or `( … )` group opens, and returns
	// the groupIn its close restores. A pipe into the group widens groupIn to
	// cover what it hands on as well as what the groups around it were handed:
	// a command in the group reads its group's input whether or not a pipe
	// inside hands it another, because the command before that pipe may pass
	// the group's input on (`pgrep make | { cat | xargs kill; }`), and which
	// commands do is not modelled. The runs of the open groups are one run of
	// this call's list: an inner group's pipeline either began where the outer
	// one's did or began inside it, so one run covers them all, and each
	// command reads one run however deep the groups nest.
	openGroup := func() (saved []feed) {
		saved = groupIn
		groupIn = stdinHere()
		return saved
	}
	// noteHostShape records the first shape the guard refuses that text holds
	// where a shell expands it, text being a parameter expansion as the line
	// writes it from its `$`, an arithmetic expression, or the body of a
	// here-document whose delimiter is unquoted (hostunreadable.go). A shape
	// refused on grounds of its own replaces one of the host's recorded
	// before it (preferShape).
	noteHostShape := func(text string) {
		if !ownGroundsShape(hostShape) {
			hostShape = preferShape(hostShape, hostUnreadableIn(text))
		}
	}
	// noteAnsiCShape records shape, an ANSI-C string bash and zsh read
	// differently (ansiCShape), when it is one.
	noteAnsiCShape := func(shape int) {
		if shape > 0 && !ownGroundsShape(hostShape) {
			hostShape = preferShape(hostShape, shape)
		}
	}
	// noteTargetShape records the first shape the guard refuses in the
	// redirection target line[from:to], read as the shell reads the word,
	// outside its single quotes (redirectTarget follows the substitutions in
	// it). An unquoted target ends at a `(`, a blank or a `|`, so the byte it
	// ends at is read with it when that is a `(`, or when the target ends in
	// `${`, past its backslash-newlines: `> ${(f)x}`, `> ${ x; }` and
	// `> $\⏎{ x; }` end their targets at `${`.
	noteTargetShape := func(from, to int) {
		if to < len(line) && (line[to] == '(' || strings.HasSuffix(lineJoined(line[from:to]), "${")) {
			to++
		}
		if !ownGroundsShape(hostShape) {
			hostShape = preferShape(hostShape, hostUnreadableInWord(line[from:to]))
		}
		noteAnsiCShape(ansiCShapeIn(line[from:to], false))
	}
	// addRedirect records one redirection of the command being built, its
	// target read as the shell reads the word. An empty target is the `<` of
	// `< <(…)`, whose process substitution the loop reads next as an operand.
	addRedirect := func(fd int, op, raw string) {
		raw = strings.TrimLeft(raw, " \t")
		if raw == "" {
			return
		}
		w := redirectWord(raw)
		if !w.ok {
			w.base, w.dirLoose, w.raw = literalBase(raw), literalDirLoose(raw), raw
		}
		curRedirs = append(curRedirs, redirect{fd: fd, op: op, target: w})
	}
	// feedFrom records, for the word being built, that it holds the output of
	// the commands emitted since start: a substitution's own command and every
	// command nested inside it.
	feedFrom := func(start int) {
		if len(segs) > start {
			curFeeds = append(curFeeds, feed{list: list, lo: start, hi: len(segs)})
		}
	}
	// inArithmetic reports whether the innermost construct that can change how a
	// `<<` reads is an arithmetic one. A plain `(` is skipped rather than
	// answered on: inside `(( … ))` it is sub-expression grouping, and at the
	// top level it is a subshell, whose own enclosing context is what decides —
	// either way the frame below it has the answer. A `$(` or a backtick stops
	// the walk, because it starts a FRESH command string, where a here-document
	// is possible again.
	inArithmetic := func() bool {
		for n := len(parens) - 1; n >= 0; n-- {
			switch parens[n].kind {
			case parenArithmetic, parenArithExp:
				return true
			case parenCommandSub, parenBacktick:
				return false
			}
		}
		return false
	}
	// inSubstitution reports whether any construct open here is a command or
	// process substitution, whose close a stray `)` would take early.
	inSubstitution := func() bool {
		for _, p := range parens {
			if p.saved != nil {
				return true
			}
		}
		return false
	}
	// unread raises the fail-closed flag for a substitution the tokenizer
	// could not read, on an empty segment of its own. Once per call is enough:
	// the verdict is the whole command's.
	unreadRaised := false
	unread := func() {
		if !unreadRaised {
			unreadRaised = true
			segs = append(segs, segment{chain: chain, substitutionUnread: true})
		}
	}
	// fail is how the tokenizer refuses a line. Once a substitution has been
	// refused as unread, the quoting after it was read without its span, and a
	// quote that seems to run to the end may be one the span held: bash may
	// well run the line. An error there is mapped to fail-OPEN by the hook, so
	// the refusal stands in its place — the segments read so far, and the flag.
	fail := func(err error) ([]segment, error) {
		if unreadRaised {
			return segs, nil
		}
		return nil, err
	}
	// addCur appends bytes to the word being built with one mask value for all
	// of them: wordStruct for bytes read unquoted, zero for quoted, escaped or
	// decoded ones. Every byte a word takes passes here but a varMark an
	// ANSI-C escape decoded (addText), so here is where a mark in the text
	// read is recorded, whatever quote it stands in: a varMark is a
	// variable's value (unknown.go) and becomes unknownMark in the word, and
	// an unknownMark is a substitution's output.
	addCur := func(b []byte, mask byte) {
		for _, c := range b {
			switch c {
			case varMark:
				c = unknownMark
				curVar = true
				curVarAt = append(curVarAt, varSite{at: len(cur)})
			case unknownMark:
				curSub = true
			}
			cur = append(cur, c)
			curMask = append(curMask, mask)
		}
		hasCur = true
		if mask&wordStruct == 0 {
			curQuoted = true
		}
	}
	// addText appends one decoded byte as text: an ANSI-C escape that
	// decodes to varMark hands bash that byte, and no mark (decodeAnsiCQuote).
	addText := func(c byte) {
		cur = append(cur, c)
		curMask = append(curMask, 0)
		hasCur = true
		curQuoted = true
	}
	// recordFeeds files the word being built's feeds under the index it is
	// about to take.
	recordFeeds := func() {
		if len(curFeeds) == 0 {
			return
		}
		if feeds == nil {
			feeds = map[int][]feed{}
		}
		feeds[len(toks)] = curFeeds
	}
	// recordVar files the word being built under segment.variable when every
	// mark in it is a parameter expansion's, spelled with each mark written
	// as varMark, which a payload re-read takes for a variable's value
	// whatever quote the string puts round it (unknown.go). A substitution's
	// mark in the word, from anywhere, sets curSub, so none is spelled as a
	// variable's. A brace expansion's words are not spelled, and are filed as
	// a variable's only for the two readings that need no spelling.
	recordVar := func(spell bool) {
		if !curVar || curSub {
			return
		}
		text := ""
		if spell {
			text = strings.ReplaceAll(string(cur), unknownText, varText)
		}
		if vars == nil {
			vars = map[int]string{}
		}
		vars[len(toks)] = text
		for _, site := range curVarAt {
			if site.transform {
				if transforms == nil {
					transforms = map[int]bool{}
				}
				transforms[len(toks)] = true
				break
			}
		}
	}
	// addVar leaves the mark of a parameter expansion where its value goes,
	// and records the texts it can print as the line wrote them
	// (segment.spelled).
	addVar := func(texts ...string) {
		addCur([]byte{varMark}, 0)
		curVarAt[len(curVarAt)-1].texts = texts
	}
	// addParam leaves the mark of a parameter written without braces, whose
	// text is text (`$HOME`, `$1`), with the texts it can print
	// (paramTexts).
	addParam := func(text string) {
		if name := strings.TrimPrefix(text, "$"); argumentName(name) && !plainArgument(name) {
			argsUnread = true
		}
		addVar(paramTexts(text)...)
	}
	// addBang keeps a `$!` in the word as the text it is, which every
	// reading takes as the job's number (`kill $!`), and records a site on
	// it for the written spelling alone: the number, or nothing where no job
	// ran in the background, which leaves the text beside it, so `$!/` is
	// also `/` to arg_values (iss-2609300057467536). An unquoted one (mask
	// set) marks its word as one that can yield several words, or none
	// (curSplit); a quoted one is one word.
	addBang := func(mask byte) {
		curVarAt = append(curVarAt, varSite{at: len(cur), texts: paramTexts("$!"), width: 2})
		addCur([]byte("$!"), mask)
		if mask != 0 {
			curSplit, curMany, curOther = true, true, true
		}
	}
	// markIFSSplit files the word being built under segment.ifsSplit when its
	// sites rest on the default IFS.
	markIFSSplit := func(sites []varSite) {
		if !ifsSplits(sites) {
			return
		}
		if splits == nil {
			splits = map[int]bool{}
		}
		splits[len(toks)] = true
	}
	// markFieldSplit files the word being built, or each word a brace
	// expansion made of it, under segment.fieldSplit when an unquoted
	// parameter expansion or command substitution stands in it. n is how
	// many words it became.
	markFieldSplit := func(n int) {
		split, many := curSplit, curMany
		for _, site := range curVarAt {
			split = split || site.split
			many = many || site.split
		}
		if many {
			if manySplits == nil {
				manySplits = map[int]bool{}
			}
			for k := range n {
				manySplits[len(toks)+k] = true
			}
			names := !curOther
			for _, site := range curVarAt {
				names = names && (!site.split || site.name)
			}
			if names {
				if nameSplits == nil {
					nameSplits = map[int]bool{}
				}
				for k := range n {
					nameSplits[len(toks)+k] = true
				}
			}
		}
		if !split {
			return
		}
		if fieldSplits == nil {
			fieldSplits = map[int]bool{}
		}
		for k := range n {
			fieldSplits[len(toks)+k] = true
		}
	}
	// markVarLead files the word being built under segment.varLead when it
	// opens with a variable that can be empty, directly followed by `/`
	// (opensUnguardedPath in varpath.go).
	markVarLead := func(word []byte, sites []varSite) {
		if !opensUnguardedPath(word, sites) {
			return
		}
		if leads == nil {
			leads = map[int]bool{}
		}
		leads[len(toks)] = true
	}
	// recordSpelling files the word being built under segment.spelled when a
	// variable's mark is in it: word is the token it becomes, and whole
	// reports that the token is cur as built, so each mark's place is known.
	// A word whose marks cannot be placed — one brace expansion made, or one
	// unknownFromOpenExpansion rewrote — is filed as unknownText, which no
	// value names.
	recordSpelling := func(word string, whole bool) {
		if len(curVarAt) == 0 {
			return
		}
		if spells == nil {
			spells = map[int][]string{}
		}
		switch {
		case whole:
			spells[len(toks)] = spellWritten(cur, curVarAt, nil)
			markIFSSplit(curVarAt)
			markVarLead(cur, curVarAt)
			if spellsGuards(curVarAt) || emptyOpensPath(cur, curVarAt) {
				if leadFrom == nil {
					leadFrom = map[int]leadSource{}
				}
				leadFrom[len(toks)] = leadSource{word: bytes.Clone(cur), sites: append([]varSite(nil), curVarAt...)}
			}
		case isUnknown(word):
			spells[len(toks)] = []string{unknownText}
		}
	}
	// recordBraceSpelling is recordSpelling for one word a brace group made:
	// its variables are the sites its marks came from (bword.s), and a bare
	// name the group's unquoted text runs on from is read as bash reads it
	// after the expansion (`$HO{ME,}` is `$HOME`).
	recordBraceSpelling := func(word string, w bword) {
		if len(curVarAt) == 0 {
			return
		}
		var sites []varSite
		for p, k := range w.s {
			if k > 0 {
				site := curVarAt[k-1]
				site.at = p
				sites = append(sites, site)
			}
		}
		if word != string(w.b) || len(sites) == 0 {
			recordSpelling(word, false)
			return
		}
		if spells == nil {
			spells = map[int][]string{}
		}
		spells[len(toks)] = spellWritten(w.b, sites, w.m)
		markIFSSplit(sites)
		markVarLead(w.b, sites)
	}
	flushToken := func() {
		if !hasCur {
			return
		}
		// A case command inside a substitution: its pattern's `)` is read as the
		// substitution's close, and the rest of the case command as the
		// enclosing command's words, so the span is wrong from here on
		// (review2-guard finding 3). bash runs it, so it is refused, not guessed.
		if string(cur) == "case" && inSubstitution() && allReserved(toks) {
			unread()
		}
		// A word holding a brace group is expanded into the words bash would
		// produce, each checked as an argument in its own right
		// (iss-2608282026038930). An assignment in assignment position is the one
		// word bash does not brace-expand (`x={a,b} cmd` sets x to `{a,b}`). A
		// word past the expansion cap stays as written and refuses its segment.
		if curBrace && !(isAssignment(string(cur)) && allAssignments(toks)) {
			in := bword{b: cur, m: curMask}
			if len(curVarAt) > 0 {
				in.s = make([]int32, len(cur))
				for k, site := range curVarAt {
					in.s[site.at] = int32(k + 1)
				}
			}
			if words, ok := expandBraces(in, &braceLim); ok {
				markFieldSplit(len(words))
				for _, w := range words {
					recordFeeds()
					recordVar(false)
					word := unknownFromOpenExpansion(string(w.b))
					recordBraceSpelling(word, w)
					toks = append(toks, word)
					globs = append(globs, w.globbed())
				}
				cur, curMask, hasCur, curGlob, curBrace, curQuoted = nil, nil, false, false, false, false
				curPieces, curFeeds, curVar, curSub, curSplit, curMany, curVarAt = nil, nil, false, false, false, false, nil
				curOther = false
				return
			}
			braceGroup = true
		}
		// A word holding a fixed output is also read as bash joins it, but not
		// an assignment in assignment position, whose value bash does not
		// split, nor an output inside a `${…}`, which may not print it.
		tok := unknownFromOpenExpansion(string(cur))
		if len(curPieces) > 0 && tok == string(cur) && !(isAssignment(tok) && allAssignments(toks)) {
			if lits == nil {
				lits = map[int]wordLiteral{}
			}
			lits[len(toks)] = joinedLiteral(cur, curPieces)
		}
		curPieces = nil
		recordFeeds()
		recordVar(true)
		recordSpelling(tok, tok == string(cur))
		markFieldSplit(1)
		curFeeds, curVar, curSub, curSplit, curMany, curVarAt = nil, false, false, false, false, nil
		curOther = false
		bare := !curQuoted && tok == string(cur) && allStruct(curMask)
		if wordBegin <= pos && pos <= len(line) {
			names, assigns := plainIFSCounts(tok, line[wordBegin:pos])
			bareIFS, bareIFSAssign = bareIFS+names, bareIFSAssign+assigns
		}
		// The `function` keyword, the word after it and a `{` are recorded
		// too, for functionQuoted.
		if bare && (parenKeywords[tok] || tok == "[[" || tok == "function" || tok == "{" || len(toks) > 0 && toks[len(toks)-1] == "function") {
			if keywords == nil {
				keywords = map[int]bool{}
			}
			keywords[len(toks)] = true
		}
		// A `{` or `}` word anywhere else than where it opens a group, or
		// closes one as the command's first word, is odd (segment.braceOdd).
		if tok == "{" || tok == "}" {
			head := len(toks) == 2 && toks[0] == "function"
			braceOdd = braceOdd || !bare || !allReserved(toks) && !head || tok == "}" && len(toks) > 0
		}
		// A `{` or `}` the line leaves wholly unquoted, in command position,
		// opens or closes a group; a quoted one (`}""`, `}''`) is a command's
		// name, and the group's input still reaches the commands after it.
		if bare && allReserved(toks) {
			switch tok {
			case "{":
				braceFrom = append(braceFrom, groupOpen{pipeFrom: pipeFrom, in: openGroup()})
			case "}":
				if n := len(braceFrom); n > 0 {
					pipeFrom, groupIn, braceFrom = braceFrom[n-1].pipeFrom, braceFrom[n-1].in, braceFrom[:n-1]
				}
			}
		}
		toks = append(toks, tok)
		globs = append(globs, curGlob)
		cur, curMask, hasCur, curGlob, curBrace, curQuoted = nil, nil, false, false, false, false
	}
	flushSegment := func() {
		flushToken()
		flushedAt, flushedInto = -1, -1
		defer func() {
			// A command ended after a pattern group's `)` and before any
			// operator is the rest of the command the group's word is in.
			if gluedHead >= 0 && flushedAt >= 0 {
				t := segs[flushedAt]
				w := segs[gluedHead].wholeView()
				toks, globs := t.tokens, t.globbed
				if gluedJoin && len(toks) > 0 && gluedTo != gluedToNone {
					w.glue(gluedTo, toks[0])
					toks = toks[1:]
					if len(globs) > 0 {
						globs = globs[1:]
					}
				}
				for k, tok := range toks {
					w.glue(gluedToNone, tok)
					if k < len(globs) && globs[k] {
						if w.globbed == nil {
							w.globbed = make([]bool, len(w.tokens))
						}
						w.globbed[len(w.tokens)-1] = true
					}
				}
				w.redirects = append(w.redirects, t.redirects...)
				flushedInto = gluedHead
			}
			gluedHead = -1
		}()
		defParen := defNext
		defNext = false
		afterGroup := closedGroup
		closedGroup = false
		defer func() { argsUnread, braceOdd = false, false }()
		nest := savedOpen
		if closingSub {
			nest++
		}
		if defParen && len(toks) == 0 && !hasCur {
			anonNext = true
		}
		if len(toks) > 0 {
			quotedFn, definedFn, stop := functionQuoted(toks, keywords)
			namesUnread := false
			if defParen {
				// zsh defines every word before `()` (`f x() { …; }`): each
				// is counted, and the line is held (segment.namesUnread).
				names := append(toks[min(stop, len(toks)):len(toks):len(toks)], toks[len(toks)-1])
				for _, name := range names {
					if !strings.Contains(name, "=") && !containsString(definedFn, name) {
						definedFn = append(definedFn, name)
					}
				}
				namesUnread = len(definedFn) > 1
			}
			anonymous := anonNext
			anonNext = false
			inTest = (inTest || testsWords(toks, keywords)) && !containsString(toks, "]]")
			for _, k := range curDocs {
				docOwners[k] = len(segs)
			}
			var piped feed
			if pipeNext && len(segs) > pipeFrom {
				piped = feed{list: list, lo: pipeFrom, hi: len(segs)}
			}
			segs = append(segs, segment{
				tokens: toks, chain: chain, braceGroup: braceGroup, globbed: globsOrNil(globs), functionQuoted: quotedFn, definesFunction: definedFn, argumentsUnread: argsUnread, namesUnread: namesUnread, afterGroup: afterGroup,
				nest: nest, braceOdd: braceOdd, anonymousFunction: anonymous, begin: segBegin,
				stdinStream: curStdin || pipeNext || len(groupIn) > 0, literal: lits, feeds: feeds, piped: piped,
				stdinIn: groupIn, home: list, at: len(segs), variable: vars, transformed: transforms, spelled: spells,
				ifsSplit: splits, unsplit: splitWords(spells, splits), fieldSplit: fieldSplits, canSplit: manySplits, nameSplit: nameSplits, varLead: leads, leadFrom: leadFrom, parenWord: parenNext, qualifierCode: qualNext, qualifierUnfixed: qualUnfixedNext, qualifierPositional: qualPositionalNext, redirects: curRedirs, afterAnd: andNext, end: pos,
				shells: shellsNow(),
			})
			flushedAt = len(segs) - 1
			if n := len(parens); n > 0 && parens[n-1].array != "" {
				segs[len(segs)-1].arrayOf = parens[n-1].array
				segs[len(segs)-1].arrayAppend = parens[n-1].arrayAppend
			}
			segs[len(segs)-1].hostShape, hostShape = hostShape, 0
			segs[len(segs)-1].brokenGroup, brokenNext = brokenNext, false
			segs[len(segs)-1].bareIFS, segs[len(segs)-1].bareIFSAssign = bareIFS, bareIFSAssign
			bareIFS, bareIFSAssign = 0, 0
			curRedirs, andNext = nil, false
			toks = nil
			globs = nil
			lits = nil
			vars = nil
			transforms = nil
			spells = nil
			splits = nil
			fieldSplits = nil
			manySplits = nil
			nameSplits = nil
			leads = nil
			leadFrom = nil
			keywords = nil
			feeds = nil
			braceGroup = false
			pipeNext = false
		} else if len(curRedirs) > 0 {
			// A command of redirections alone still opens its files: `> f`
			// truncates f. It is kept, with no words, for the files it writes.
			segs = append(segs, segment{chain: chain, home: list, at: len(segs), nest: nest, shells: shellsNow(),
				redirects: curRedirs, parenWord: parenNext, qualifierCode: qualNext, qualifierUnfixed: qualUnfixedNext, qualifierPositional: qualPositionalNext, afterAnd: andNext, end: pos,
				hostShape: hostShape})
			flushedAt = len(segs) - 1
			hostShape = 0
			curRedirs, andNext = nil, false
		}
		curStdin, curDocs, parenNext, qualNext = false, nil, false, nil
		qualUnfixedNext, qualPositionalNext = false, false
	}
	// follow reads the text of a command substitution the scan found whole —
	// inside double quotes, or inside an arithmetic expansion — as commands of
	// their own, emitted now because they run first, in this command's chain.
	// Past the depth budget, or when the text does not tokenize, it raises the
	// fail-closed flag instead (iss-2609251640353405). A substitution runs
	// with its command's standard input — what was piped into the groups
	// around it and into the command itself — so each of its commands reads
	// that too (iss-2609270036253187), as openSubstitution hands it to one
	// read in place.
	//
	// verbatim says text is the text this call reads as written; a text
	// its reader changed first (backtickText) spells no IFS the line's text
	// spells, so its words count none (plainIFSCounts).
	follow := func(text string, verbatim bool) {
		if depth >= maxQuotedSubstitutionDepth {
			unread()
			return
		}
		in := stdinHere()
		isegs, err := tokenizeAt(text, depth+1, budget)
		if err != nil {
			isegs = []segment{{substitutionUnread: true}}
		}
		apartN++
		outer := append(append([]int(nil), shellsNow()...), -apartN)
		for _, is := range isegs {
			is.chain = chain
			is.end = pos
			if len(is.shells) == 0 {
				is.shells = outer[:len(outer):len(outer)]
			} else {
				is.shells = append(append([]int(nil), outer...), is.shells...)
			}
			is.apart = true
			if !verbatim {
				is.bareIFS, is.bareIFSAssign = 0, 0
			}
			if len(in) > 0 {
				is.stdinIn = append(append([]feed(nil), is.stdinIn...), in...)
				is.stdinStream = true
			}
			segs = append(segs, is)
		}
	}
	// arithmetic reads the body of an arithmetic expansion. The expression is
	// not commands — `( 1+2 ) * 3` is grouping and multiplication, never a
	// subshell and a glob (review2-guard finding 5) — but a command
	// substitution inside it runs, so each one is followed.
	arithmetic := func(body string) {
		tally(len(body))
		noteHostShape(body)
		argsUnread = argsUnread || spellsArgument(body)
		for j := 0; j < len(body); {
			switch {
			case body[j] == '\\':
				j += 2
			case body[j] == '`':
				k := closingBacktick(body, j+1, budget)
				if k < 0 {
					unread()
					return
				}
				text, changed := backtickText(body[j+1:k], false)
				follow(text, !changed)
				j = k + 1
			case dollarThen(body, j, '(') >= 0:
				open := dollarThen(body, j, '(')
				if open+1 < len(body) && body[open+1] == '(' {
					end := arithmeticClose(body, open, budget)
					if end == closeUnread {
						unread()
						return
					}
					if end >= 0 {
						j = open + 2 // a nested expansion: its body is read in this same pass
						continue
					}
				}
				k := closingParen(body, open+1, budget)
				if k < 0 {
					unread()
					return
				}
				follow(body[open+1:k], true)
				j = k + 1
			default:
				j++
			}
		}
	}
	// expandedBody reads the body of a here-document whose delimiter is
	// unquoted. bash expands it as it expands a double-quoted string — a
	// backslash escapes `$`, a backtick, a backslash and a newline, and a quote
	// is text — so every command substitution in it runs, the ones inside an
	// arithmetic expansion too (review4-guard finding 1). Each is followed as
	// commands of their own, as the double-quote branch follows its own; the
	// body text is data and leaves no word. One whose end cannot be found is
	// an expansion error bash refuses, and the scan stops there, as the
	// double-quote branch's does.
	expandedBody := func(body string) {
		tally(len(body))
		noteHostShape(body)
		for j := 0; j < len(body); {
			switch {
			case body[j] == '\\':
				j += 2
				continue
			case dollarArithAt(body, j) >= 0:
				open := dollarArithAt(body, j)
				end := arithmeticClose(body, open, budget)
				if end == closeUnread {
					unread()
					return
				}
				if end >= 0 {
					arithmetic(body[open+2 : end-1])
					j = end + 1
					continue
				}
			}
			paren := dollarThen(body, j, '(')
			if body[j] != '`' && paren < 0 {
				j++
				continue
			}
			open, inner := paren+1, closeNone
			if body[j] == '`' {
				open = j + 1
				inner = closingBacktick(body, open, budget)
			} else {
				inner = closingParen(body, open, budget)
			}
			if inner < 0 {
				if inner == closeUnread {
					unread()
				}
				return
			}
			text, changed := body[open:inner], false
			if body[j] == '`' {
				text, changed = backtickText(text, false)
			}
			follow(text, !changed)
			j = inner + 1
		}
	}
	// openSubstitution suspends the command being built when a command or
	// process substitution opens inside it. The substitution's own command is
	// read as a fresh segment, and closeSubstitution resumes the enclosing one
	// where it stopped — so the argv written AFTER a substitution stays in the
	// enclosing command (`rm $(true) -rf *` is `rm -rf *`, iss-148) instead of
	// becoming a command called `-rf`.
	openSubstitution := func(kind parenKind, pos int, procSub bool) {
		saved := &enclosing{
			toks: toks, globs: globs, lits: lits, vars: vars, transforms: transforms, curVar: curVar, curSub: curSub, curSplit: curSplit, curMany: curMany, curOther: curOther,
			spells: spells, curVarAt: curVarAt, splits: splits, fieldSplits: fieldSplits, manySplits: manySplits, nameSplits: nameSplits, leads: leads, leadFrom: leadFrom, keywords: keywords,
			cur: cur, curMask: curMask, hasCur: hasCur, curGlob: curGlob, curQuoted: curQuoted,
			curBrace: curBrace, braceGroup: braceGroup, chain: chain, procSub: procSub,
			curStdin: curStdin, pipeNext: pipeNext, curDocs: curDocs, pieces: curPieces,
			feeds: feeds, curFeeds: curFeeds, pipeFrom: pipeFrom, segStart: len(segs), braceFrom: braceFrom,
			groupIn: groupIn, docFloor: docFloor, redirs: curRedirs, andNext: andNext, inTest: inTest,
			gluedHead: gluedHead, gluedTo: gluedTo, gluedJoin: gluedJoin,
		}
		inTest = false
		gluedHead = -1
		toks, globs, lits, cur, curMask, hasCur, curGlob, curBrace, braceGroup = nil, nil, nil, nil, nil, false, false, false, false
		curQuoted = false
		curRedirs, andNext = nil, false
		curPieces, vars, curVar, curSub, curSplit, curMany = nil, nil, false, false, false, false
		curOther = false
		transforms = nil
		spells, curVarAt, splits, fieldSplits, manySplits, leads, leadFrom, keywords = nil, nil, nil, nil, nil, nil, nil, nil
		nameSplits = nil
		// A substitution is a command string of its own: its pipelines begin
		// inside it. Its standard input is its command's: what was piped into
		// the groups around it, and the pipe into the command it sits in
		// (iss-2609270036253187), which openGroup widens groupIn by, as a
		// group's opening word does. The enclosing record keeps the groupIn
		// its close restores.
		openGroup()
		curStdin, pipeNext, curDocs = false, false, nil
		feeds, curFeeds, pipeFrom, braceFrom = nil, nil, len(segs), nil
		// The documents pending here are suspended with the command: bash
		// reads no body at a newline inside the substitution, whose lines run
		// as its commands, and the bodies begin on the line after it closes
		// (iss-2609290521415701). A newline inside reads only the documents
		// the substitution opened itself: those from docFloor on.
		docFloor = len(pending)
		pushParen(parenFrame{kind: kind, pos: pos, saved: saved})
	}
	// prePassedBacktick reads a backtick opening at line[i] whose text bash's
	// backslash pre-pass changes (backtickText): the text after the pass is
	// what bash parses, so it is followed as the substitution's command, and
	// the enclosing command resumes with the unknown output in its word, as
	// it does after a backtick read in place. ok is false where the pass
	// changes nothing, and the text is then read in place as written, or
	// where the backtick has no close.
	var closeSubstitution func(e *enclosing)
	prePassedBacktick := func(i int) (next int, ok bool) {
		k := closingBacktick(line, i+1, budget)
		if k < 0 {
			if k == closeUnread {
				unread()
			}
			return 0, false
		}
		text, changed := backtickText(line[i+1:k], false)
		if !changed {
			return 0, false
		}
		openSubstitution(parenBacktick, i, false)
		follow(text, false)
		top := popParen()
		closeSubstitution(top.saved)
		return k + 1, true
	}
	// resumeDocs restores the documents a substitution suspended when it
	// closes. One the substitution opened and never read is pending in one
	// shell and dropped in another: bash 5 reads its body on the lines after
	// the close, while bash 3.2 and /bin/sh RUN those lines (`x=$(cat <<E)`,
	// then a line, then `E`). The guard cannot tell which shell runs the
	// line, so the document stays pending after the enclosing ones, as bash 5
	// reads it, and the line takes the fail-closed verdict of a document
	// whose delimiter never came: the lines it covers are commands the guard
	// has not read. It stays where it stands in pending, so carrying it
	// copies nothing.
	resumeDocs := func(e *enclosing) {
		if len(pending) > docFloor {
			markHeredocUnterminated(&segs, chain)
		}
		docFloor = e.docFloor
	}
	// closeArithmetic resumes the command an arithmetic expansion suspended,
	// with the number it prints in the word it sat in. What the loop gathered
	// while it stepped the expression is dropped: none of it is a word. The
	// bare `(( … ))` command prints nothing and leaves no word.
	closeArithmetic := func(f parenFrame) {
		e := f.saved
		// An argument the expression reads is a value bash evaluates as an
		// expression of its own: no word stands for it.
		lo, hi := f.pos, f.end
		if hi > len(line) {
			hi = len(line)
		}
		readsArg := lo >= 0 && lo < hi && spellsArgument(line[lo:hi])
		toks, globs, lits, cur, curMask, hasCur, curGlob, curBrace, braceGroup, chain =
			e.toks, e.globs, e.lits, e.cur, e.curMask, e.hasCur, e.curGlob, e.curBrace, e.braceGroup, e.chain
		curStdin, pipeNext, curDocs, curPieces = e.curStdin, e.pipeNext, e.curDocs, e.pieces
		feeds, curFeeds, pipeFrom, braceFrom, groupIn = e.feeds, e.curFeeds, e.pipeFrom, e.braceFrom, e.groupIn
		vars, curVar, curSub, curSplit, curMany = e.vars, e.curVar, e.curSub, e.curSplit, e.curMany
		curOther = e.curOther
		transforms = e.transforms
		spells, curVarAt, splits, fieldSplits, manySplits, leads, leadFrom, keywords = e.spells, e.curVarAt, e.splits, e.fieldSplits, e.manySplits, e.leads, e.leadFrom, e.keywords
		nameSplits = e.nameSplits
		curQuoted = e.curQuoted
		curRedirs, andNext = e.redirs, e.andNext
		inTest = e.inTest
		resumeDocs(e)
		argsUnread = argsUnread || readsArg
		if !f.bare {
			addCur([]byte(arithmeticOperand), 0)
			curSplit, curMany, curOther = true, true, true
			// The number it prints is computed from what the substitutions
			// inside it printed.
			feedFrom(e.segStart)
		}
		lastList = false
	}
	// closeSubstitution resumes a suspended enclosing command. What a command
	// substitution prints is unknowable here, so it leaves unknownMark in the
	// word it sat in (unknown.go): standing alone it is a word of its own, one
	// that may also vanish; glued to text it makes that word unknown. A process
	// substitution always contributes exactly one word, the /dev/fd path the
	// shell hands the command, so the operands after it keep their positions.
	closeSubstitution = func(e *enclosing) {
		closingSub = true
		flushSegment()
		closingSub = false
		gluedHead, gluedTo, gluedJoin = e.gluedHead, e.gluedTo, e.gluedJoin
		resumeDocs(e)
		toks, globs, lits, cur, curMask, hasCur, curGlob, curBrace, braceGroup, chain =
			e.toks, e.globs, e.lits, e.cur, e.curMask, e.hasCur, e.curGlob, e.curBrace, e.braceGroup, e.chain
		curStdin, pipeNext, curDocs, curPieces = e.curStdin, e.pipeNext, e.curDocs, e.pieces
		feeds, curFeeds, pipeFrom, braceFrom, groupIn = e.feeds, e.curFeeds, e.pipeFrom, e.braceFrom, e.groupIn
		vars, curVar, curSub, curSplit, curMany = e.vars, e.curVar, e.curSub, e.curSplit, e.curMany
		curOther = e.curOther
		transforms = e.transforms
		spells, curVarAt, splits, fieldSplits, manySplits, leads, leadFrom, keywords = e.spells, e.curVarAt, e.splits, e.fieldSplits, e.manySplits, e.leads, e.leadFrom, e.keywords
		nameSplits = e.nameSplits
		curQuoted = e.curQuoted
		curRedirs, andNext = e.redirs, e.andNext
		inTest = e.inTest
		feedFrom(e.segStart)
		if e.procSub {
			addCur([]byte(procSubOperand), 0)
		} else {
			addCur([]byte{unknownMark}, 0)
			curSub, curSplit, curMany = true, true, true
		}
		lastList = false
	}
	// parameterExpansion reads a `${…}` whose text between the braces is body.
	// What it prints — the variable's value, a default, a pattern's leftover —
	// is not in the command line, so it leaves unknownMark in its word, as a
	// substitution does (iss-2609251824244354), and the known text after its
	// `}` stays fixed. The substitutions its text holds run, in a default or an
	// alternative or a pattern, so they are followed as a double-quoted
	// string's are (expandedBody), and the word holds their output.
	//
	// One whose text ran no substitution prints a variable's value, or a word
	// the line spells, and the word is filed as a variable's
	// (segment.variable); one that ran a substitution may print its output.
	// split reports that the `${…}` stands unquoted, where bash splits what
	// it prints (spellParameter).
	//
	// A quoted one other than a plain `${NAME}`, a positional `${1}` or a
	// length `${#NAME}` marks its word as one an unquoted substitution stands
	// in (curSplit): an operator, a
	// flag, a modifier, a subscript or a nested expansion can make it yield
	// several words (`"${a[@]}"`, `"${1+"$@"}"`, zsh's `"${=V}"` and
	// `"${^@}"`), and the guard does not work out which do.
	//
	// Each one is asked for a shape the host's own command checker cannot
	// read (noteHostShape), and for an ANSI-C string in it that bash and zsh
	// read differently (noteAnsiCShape): bash decodes one in a default, quoted
	// or not.
	parameterExpansion := func(body string, split bool) {
		noteHostShape("${" + body + "}")
		noteAnsiCShape(ansiCShapeIn(body, true))
		start := len(segs)
		expandedBody(body)
		feedFrom(start)
		argsUnread = argsUnread || argumentName(body) && !argumentBody(body)
		addVar(spellParameter(body, split)...)
		site := &curVarAt[len(curVarAt)-1]
		site.split = split
		site.name = split && oneWordParam(body)
		site.guarded = guardedValues(body)
		site.transform = transformsValue(body)
		if len(segs) > start {
			curSub = true
		}
		if !split && !isName(body) && !allDigits(body) && !isLength(body) {
			curSplit = true
			// Quoted, only an element or field expansion yields several
			// words: an `@`, a leading flag (`(…)`, `=`, `^`, `~`) or one
			// nested in the body.
			if quotedParamCanSplit(body) {
				curMany, curOther = true, true
			}
		}
	}
	// redirectTarget reads the redirection target word that starts at at,
	// after optional blanks, and returns the position just past it. The
	// target names a file or a descriptor, never a command, so it adds no word
	// to the command; but the shell expands it as it expands any word, so each
	// command substitution in it runs, and is followed as commands of their
	// own, as the double-quote branch follows its own: a `$(…)` or a backtick
	// inside double quotes, the substitutions in a `${…}` there
	// (expandedBody), an arithmetic expansion there, read as one, and a
	// backtick outside them. A single-quoted span and a `$'…'` one are text.
	// Quotes and backslashes are honoured, and a substitution is read to its
	// own close, so a blank, a quote or an operator inside it does not end the
	// word. An unquoted `$(` ends the word at its `(`, which the loop then
	// reads as a substitution of its own. A substitution whose close cannot be
	// found is left as text, and no later one in that string is looked for,
	// which keeps the read linear; one past the budget is the fail-closed
	// unread.
	redirectTarget := func(at int) int {
		for at < len(line) && (line[at] == ' ' || line[at] == '\t') {
			at++
		}
		// sub follows the command substitution opening at line[j], a `$(`
		// (`$\⏎(` too) or a backtick, and returns the position just past its
		// close, or -1 when the scan finds none.
		sub := func(j int, quoted bool) int {
			open, inner := dollarThen(line, j, '(')+1, closeNone
			if line[j] == '`' {
				open = j + 1
				inner = closingBacktick(line, open, budget)
			} else {
				inner = closingParen(line, open, budget)
			}
			if inner < 0 {
				if inner == closeUnread {
					unread()
				}
				return -1
			}
			text, changed := line[open:inner], false
			if line[j] == '`' {
				text, changed = backtickText(text, quoted)
			}
			follow(text, !changed)
			return inner + 1
		}
		subs, braces := true, true
		for at < len(line) {
			c := line[at]
			switch {
			case c == '\\':
				if at+1 >= len(line) {
					return at + 1
				}
				at += 2
			case pidQuoteAt(line, at):
				// A `'` straight after `$$` ends where the shell running it
				// says (pidQuoteAt): the target is not read past it.
				unread()
				return len(line)
			case dollarThen(line, at, '\'') >= 0:
				j := dollarThen(line, at, '\'') + 1
				for j < len(line) && line[j] != '\'' {
					if line[j] == '\\' {
						j++
					}
					j++
				}
				if j >= len(line) {
					return len(line)
				}
				at = j + 1
			case c == '\'':
				j := at + 1
				for j < len(line) && line[j] != '\'' {
					j++
				}
				if j >= len(line) {
					return j
				}
				at = j + 1
			case c == '`':
				if subs {
					if next := sub(at, false); next >= 0 {
						at = next
						continue
					}
					subs = false
				}
				at++
			case c == '"':
				j := at + 1
				for j < len(line) && line[j] != '"' {
					switch {
					case line[j] == '\\' && j+1 < len(line):
						j += 2
						continue
					case subs && dollarArithAt(line, j) >= 0:
						open := dollarArithAt(line, j)
						end := arithmeticClose(line, open, budget)
						if end == closeUnread {
							unread()
							subs, braces = false, false
							break
						}
						if end >= 0 {
							arithmetic(line[open+2 : end-1])
							j = end + 1
							continue
						}
					case dollarBraceAt(line, j) >= 0:
						// The shape is told at the `${` itself, before its
						// close is looked for (dollarBraceText).
						k := dollarBraceAt(line, j)
						noteHostShape(dollarBraceText(line, j, k))
						if !subs || !braces {
							break
						}
						end := closingDolBrace(line, k+1, budget)
						if end == closeUnread {
							unread()
							subs, braces = false, false
							break
						}
						if end >= 0 {
							expandedBody(line[k+1 : end])
							j = end + 1
							continue
						}
						// No shell parses this string: its `${` is text, and
						// no later one is looked for.
						braces = false
					}
					if subs && (line[j] == '`' || dollarThen(line, j, '(') >= 0) {
						if next := sub(j, true); next >= 0 {
							j = next
							continue
						}
						subs = false
					}
					j++
				}
				if j >= len(line) {
					return j
				}
				at = j + 1
			case c == ' ' || c == '\t' || c == '\n' || c == '&' || c == '|' ||
				c == ';' || c == '(' || c == ')' || c == '<' || c == '>':
				return at
			default:
				at++
			}
		}
		return at
	}

	for i := 0; i < len(line); {
		c := line[i]
		pos = i
		if len(toks) == 0 && !hasCur {
			segBegin = i
		}
		if !hasCur {
			wordBegin = i
		}
		// Inside an arithmetic expansion only a command substitution is read:
		// every other byte is expression, stepped over up to the final `)`,
		// which resumes the enclosing command with the number in its word.
		if n := len(parens); n > 0 && parens[n-1].kind == parenArithExp {
			top := parens[n-1]
			switch {
			case i >= top.end:
				popParen()
				closeArithmetic(top)
				if top.glued > 0 && top.end < len(line) {
					// A `((…))` glued to a word is a pattern group to zsh,
					// read as gluedWhole reads any other.
					h := top.glued - 1
					segs[h].wholeView().glue(top.gluedTo, string(unknownMark)+line[top.pos:top.end+1])
					gluedHead, gluedTo = h, top.gluedTo
					gluedJoin = top.end+1 < len(line) && !isWordBreak(line[top.end+1])
				}
				if i == top.end {
					i++
				}
				continue
			case c == '\\':
				i += 2
				continue
			case c == '`':
				if next, ok := prePassedBacktick(i); ok {
					i = next
					continue
				}
				openSubstitution(parenBacktick, i, false)
				i++
				continue
			case dollarThen(line, i, '(') >= 0 && dollarArithAt(line, i) < 0:
				// `$\⏎(` is `$(` as bash reads it.
				open := dollarThen(line, i, '(')
				openSubstitution(parenCommandSub, open, false)
				i = open + 1
				continue
			case c != '"' && c != '\'':
				i++
				continue
			}
		}
		switch {
		case c == '\\':
			if i+1 >= len(line) {
				// A backslash as the LAST byte is bash grammar, not a parse
				// fault: bash 3.2 (the macOS /bin/bash and /bin/sh) and zsh drop
				// it and run the line. bash 5.3 and dash keep it as a literal
				// word instead, under which a hazard flag spelled `--force\`
				// would not run — so "drop" is the reading under which the hazard
				// executes, and the fail-safe one. Returning an error here was
				// worse than either: the pre-tool-use hook maps a tokenizer
				// error to fail-OPEN, so one appended byte walked any command
				// past every blocker (GHSA-5wx3-2c86-fjpx).
				i++
				continue
			}
			if line[i+1] == '\n' {
				// Line continuation: the newline is removed, the chain continues.
				i += 2
				continue
			}
			addCur([]byte{line[i+1]}, 0)
			lastList = false
			i += 2
		case c == '\'':
			j := i + 1
			for j < len(line) && line[j] != '\'' {
				j++
			}
			if j >= len(line) {
				return fail(fmt.Errorf("%w: unterminated single quote", ErrUnparsableCommand))
			}
			addCur([]byte(line[i+1:j]), 0)
			lastList = false
			i = j + 1
		case c == '"':
			j := i + 1
			closed := false
			// A substitution inside double quotes runs as an unquoted one does,
			// and double quotes are its idiomatic spelling, so its command is
			// read as a segment of its own, emitted now because it runs first,
			// in this command's chain (iss-2609251144159533). What bash puts in
			// the word is the substitution's OUTPUT, joined onto the text beside
			// it, so the word holds unknownMark there (unknown.go): under the
			// vanish reading a flag glued to an empty substitution is the flag
			// (iss-2609251640353993), and a dash glued to one is a flag of
			// unknown name. An execute-a-string payload carrying the mark is
			// one the guard cannot read, which the payload reading sees there.
			// One whose end cannot be found stays literal text, and the scan
			// stops looking for more in this string, which keeps it linear;
			// that one is a syntax error bash refuses.
			//
			// An arithmetic expansion is read as one: its output is a number,
			// and only a command substitution inside it runs a command.
			//
			// A parameter expansion prints a value that is not in the command
			// line, as a substitution does, and leaves the unknown word's mark
			// where it goes (iss-2609251824244354). A `${` ends at its own `}`
			// (closingDolBrace), and inside it a `"` opens a nested string
			// instead of closing this one (review5-guard finding 2); the
			// substitutions its text runs are followed (parameterExpansion),
			// and no close is looked for inside it.
			followSubs, braces := true, true
			for j < len(line) {
				if k := dollarBraceAt(line, j); k >= 0 {
					// The shape is told at the `${` itself, before its close
					// is looked for and whatever that finds (dollarBraceText).
					noteHostShape(dollarBraceText(line, j, k))
					if braces {
						switch end := closingDolBrace(line, k+1, budget); {
						case end >= 0:
							parameterExpansion(line[k+1:end], false)
							j = end + 1
							continue
						case end == closeUnread:
							unread()
							followSubs, braces = false, false
						default:
							// No shell parses this string, so its `${` is
							// left as the text it was, and no later one's
							// close is looked for: each would scan to the
							// end of the line again.
							braces = false
						}
					}
					addCur([]byte("${"), 0)
					j = k + 1
					continue
				}
				// A `$` is read with the byte after it as bash reads it, past
				// any backslash-newline (`"$\⏎(…)"` is `"$(…)"`).
				if k := dollarThen(line, j, '!'); k >= 0 {
					addBang(0)
					j = k + 1
					continue
				}
				if k := simpleParamEnd(line, pastJoins(line, j+1)); line[j] == '$' && k >= 0 {
					addParam(paramText(line[j:k]))
					curVarAt[len(curVarAt)-1].transform = modifiedParam(line, k)
					argsUnread = argsUnread || argumentName(paramText(line[j+1:k])) && k < len(line) && line[k] == '['
					// Only a plain `"$NAME"` or `"$1"` is one word: `"$@"`
					// yields one per element, and zsh reads a subscript or a
					// modifier after the name (`"$a[@]"`, `"$v:h"`).
					if !plainParam(line, j, k) {
						curSplit = true
						// A subscript or `$@` can yield several words; a
						// modifier (`"$v:h"`) yields one.
						if strings.Contains(line[j:k], "@") || k < len(line) && line[k] == '[' {
							curMany, curOther = true, true
						}
					}
					j = k
					continue
				}
				if k := zshFlaggedParamEnd(line, pastJoins(line, j+1)); line[j] == '$' && k >= 0 {
					// zsh's `"$=V"`, `"$^@"` and `"$~@"` split or expand
					// what they print.
					noteHostShape(line[j:k])
					argsUnread = argsUnread || argumentName(paramText(line[j+1:k]))
					addParam("$" + strings.TrimLeft(paramText(line[j+1:k]), zshParamFlags))
					curVarAt[len(curVarAt)-1].transform = modifiedParam(line, k)
					curSplit, curMany, curOther = true, true, true
					j = k
					continue
				}
				if open := dollarArithAt(line, j); followSubs && open >= 0 {
					end := arithmeticClose(line, open, budget)
					if end == closeUnread {
						unread()
						followSubs = false
						continue
					}
					if end >= 0 {
						start := len(segs)
						arithmetic(line[open+2 : end-1])
						feedFrom(start)
						// Quoted, the number it prints is one word.
						addCur([]byte(arithmeticOperand), 0)
						j = end + 1
						continue
					}
				}
				if paren := dollarThen(line, j, '('); followSubs && (line[j] == '`' || paren >= 0) {
					open, inner := paren+1, closeNone
					if line[j] == '`' {
						open = j + 1
						inner = closingBacktick(line, open, budget)
					} else {
						inner = closingParen(line, open, budget)
					}
					if inner < 0 {
						if inner == closeUnread {
							unread()
						}
						followSubs = false
						continue
					}
					text, changed := line[open:inner], false
					if line[j] == '`' {
						text, changed = backtickText(text, true)
					}
					start := len(segs)
					follow(text, !changed)
					feedFrom(start)
					// Quoted, what it prints is one word, however many
					// lines or spaces it holds.
					addCur([]byte{unknownMark}, 0)
					curSub = true
					// A `$(cat <<'EOF' … EOF)` prints its document verbatim,
					// and so does its backtick spelling; flushToken reads the
					// word with that text in the output's place.
					if text, ok := substitutionOutput(line[open:inner], line[j] == '`'); ok {
						curPieces = append(curPieces, litPiece{at: len(cur) - 1, text: text})
					}
					j = inner + 1
					continue
				}
				if line[j] == '\\' && j+1 < len(line) {
					switch line[j+1] {
					case '"', '\\', '$', '`':
						addCur([]byte{line[j+1]}, 0)
					case '\n':
						// Line continuation inside double quotes: both dropped.
					default:
						// Backslash is literal before any other character.
						addCur([]byte{'\\', line[j+1]}, 0)
					}
					j += 2
					continue
				}
				if line[j] == '"' {
					closed = true
					break
				}
				addCur([]byte{line[j]}, 0)
				j++
			}
			if !closed {
				return fail(fmt.Errorf("%w: unterminated double quote", ErrUnparsableCommand))
			}
			hasCur, curQuoted = true, true
			lastList = false
			i = j + 1
		case c == ' ' || c == '\t' || c == '\r':
			flushToken()
			i++
		case c == '\n':
			noteBroken()
			flushSegment()
			patAlts = nil
			i++
			// A pending heredoc body starts on the NEXT LINE, and is DATA, not
			// commands: writing a document that names a hazard must never read
			// as running one. It starts there even when the redirection line
			// ends in a list operator and the command list continues after the
			// document — bash collects the bodies at the end of the PHYSICAL
			// line that carried the `<<`, so `cat <<EOF &&` / body / `EOF` /
			// `echo ok` runs `echo ok` with the body as data. Waiting for the
			// list to complete read the body as command text instead: an
			// apostrophe in a document became ErrUnparsableCommand, which the
			// hook maps to fail-OPEN, and a delimiter line reached early
			// swallowed the real commands that followed it as body.
			if len(pending) > docFloor {
				next, bodies, ok := skipHeredocBodies(line, i, pending[docFloor:], true)
				// A body whose delimiter is unquoted is expanded before the
				// command reads it, and every command substitution in it runs
				// (review4-guard finding 1). Its text stays data; what runs is
				// read as commands of this command's chain, and what they print
				// is the opening command's standard input, as a here-string's
				// output is (iss-2609270036253187). The owner's output is what
				// a pipe after it hands on, and the body is read here, after
				// the whole pipeline, so each command the owner's output
				// reaches is handed the body as well (handOnDocs).
				emitted := len(segs)
				var docs []docRun
				for k, body := range bodies {
					start := len(segs)
					expandedBody(body)
					if o := docOwners[docFloor+k]; o >= 0 && len(segs) > start {
						run := feed{list: list, lo: start, hi: len(segs)}
						segs[o].stdinIn = append(append([]feed(nil), segs[o].stdinIn...), run)
						docs = append(docs, docRun{owner: o, run: run})
					}
				}
				handOnDocs(segs[:emitted], list, docs)
				for _, o := range docOwners[docFloor:] {
					if o >= 0 && o < emitted {
						segs[o].heredocs = line[i:next]
					}
				}
				if !ok {
					// The delimiter line never came. bash RUNS this (it recovers
					// silently, taking input-to-EOF as the body), so an error is
					// the wrong route for the same reason as the brace group: the
					// hook maps it to fail-open, and `<hazard> <<EOF` plus a
					// newline walked past every blocker (GHSA-5wx3-2c86-fjpx).
					// Succeeding quietly is wrong too — a `<<` the classifier
					// misread has just swallowed every later line as body, and
					// the classifier has been wrong twice (iss-184). The command
					// that opened the document carries the flag; Check turns it
					// into a fail-closed block on both front doors.
					markHeredocUnterminated(&segs, chain)
				}
				i = next
				pending, docOwners = pending[:docFloor], docOwners[:docFloor]
			}
			// lastList is NOT cleared here: a blank or comment-only line after a
			// list operator does not end the list, and every token-producing
			// branch clears the flag as soon as real content arrives.
			if !lastList {
				andNext = false
				chainSeq++
				chain = chainSeq
				pipeNext = false
				pipeFrom = len(segs)
			}
		case c == '#' && !hasCur:
			// A comment starts only at a word boundary (POSIX): `url/#frag` is
			// part of the token, a bare `#` runs to the end of the line.
			for i < len(line) && line[i] != '\n' {
				i++
			}
		case c == '<' && strings.HasPrefix(line[i:], "<<<"):
			// A herestring, not a heredoc: its payload is an ordinary argument
			// token, so the operator is kept as plain token text. It is the
			// command's standard input. zsh ends a word at it, so a pattern
			// group glued to the word open here does not balance.
			noteBroken()
			addCur([]byte("<<<"), wordStruct)
			curStdin = true
			lastList = false
			i += 3
		case c == '<' && strings.HasPrefix(line[i:], "<<"):
			// A heredoc redirection (`<<`, `<<-`) — but only when nothing
			// arithmetic encloses the operator and a delimiter word follows.
			// `(( x = 1<<20 ))` is an arithmetic shift, and taking it for a
			// heredoc would swallow every later line as body text and silently
			// unguard them.
			//
			// WHAT ENCLOSES the `<<` is what tells the two apart. Inside an
			// arithmetic context — the bare `(( … ))` command, or a `$(( … ))`
			// expansion, which is read whole before its bytes reach here —
			// bash has no redirection at all, so a `<<` there is a shift, full
			// stop; outside one, a delimiter-shaped word opens a document.
			// Deciding instead on the bytes AFTER the delimiter word ("does a
			// paren pair close right here?") reads only the flattest shift:
			// `(( (1 << n) + 1 ))` closes its sub-expression with a SINGLE `)`,
			// so `n` was taken for a delimiter — and a later line equal to `n`
			// then swallowed every command between the two with no signal at
			// all, while a bit mask with no such line blocked as an
			// unterminated document.
			//
			// The check comes BEFORE readHeredocDelim so an arithmetic
			// expression can never reach that reader's unterminated-quote error,
			// which the pre-tool-use hook maps to fail-OPEN. Where the enclosing
			// context stays ambiguous — an arithmetic frame left open on an
			// earlier construct, a `$(` in between — the reading falls to the
			// here-document side, and skipHeredocBodies' fail-closed block below
			// is the answer, never an error.
			if inArithmetic() {
				addCur([]byte("<<"), wordStruct)
				lastList = false
				i += 2
				continue
			}
			hd, next, err := readHeredocDelim(line, i+2)
			if err != nil {
				return fail(err)
			}
			// A word that cannot start an unquoted delimiter — `20` in a
			// `$((1<<20))` reached outside any paren — is not one.
			if !hd.quoted && !isDelimStart(hd.delim) {
				addCur([]byte("<<"), wordStruct)
				lastList = false
				i += 2
				continue
			}
			noteBroken()
			flushToken()
			curDocs = append(curDocs, len(pending))
			pending = append(pending, hd)
			docOwners = append(docOwners, -1)
			curStdin = true
			i = next
		case c == '>' || (c == '<' && !strings.HasPrefix(line[i:], "<<")):
			// A redirection operator (`>`, `>>`, `>|`, `>&`, `<`, `<>`, `<&`),
			// optionally prefixed by an fd digit that sits in cur. `<<`/`<<<`
			// are recognised above; process substitution `>(...)`/`<(...)` is
			// not a redirection and keeps its prior handling. A redirection
			// terminates the current word and its target is a filename or fd,
			// never a command in command position — so neither the operator
			// nor the target is a word of the command, and the command
			// substitutions the target holds are followed as commands of their
			// own (redirectTarget). Without this, gluing a redirection onto a
			// token (`git push --force>/dev/null`) mutated the flag token so
			// every blocker missed and the verdict was a silent allow, and a
			// leading redirection (`>/dev/null git push --force`) displaced the
			// command out of position and degraded a Tier-1 block to a warn.
			if i+1 < len(line) && line[i+1] == '(' {
				// Process substitution: the `(` that follows opens it, and the
				// operator byte is not part of any word.
				procSubNext = true
				lastList = false
				i++
				break
			}
			// zsh ends a word at a redirection, so a pattern group glued to
			// the word open here does not balance; a numeric range (`<1-9>`)
			// is a pattern of its own and ends nothing.
			if c == '>' || !zshNumericRange(line[i:]) {
				noteBroken()
			}
			opEnd := i + 1
			if c == '>' {
				if opEnd < len(line) && (line[opEnd] == '>' || line[opEnd] == '|' || line[opEnd] == '&') {
					opEnd++
				}
			} else if opEnd < len(line) && (line[opEnd] == '>' || line[opEnd] == '&') {
				opEnd++
			}
			// A pure-digit cur immediately before the operator is the fd prefix
			// (`2>`, `1>&2`), part of the redirection rather than a token; drop
			// it. Otherwise flush the real word the operator terminates.
			fd := -1
			if hasCur && isAllDigits(cur) {
				if n, err := strconv.Atoi(string(cur)); err == nil {
					fd = n
				}
				cur, curMask = nil, nil
				hasCur, curQuoted = false, false
				curGlob = false
			} else {
				flushToken()
			}
			i = redirectTarget(opEnd)
			noteTargetShape(opEnd, i)
			addRedirect(fd, line[pos:opEnd], line[opEnd:i])
			lastList = false
		case c == '&' && i+1 < len(line) && line[i+1] == '>':
			// bash's `&>` / `&>>`: redirect both stdout and stderr. It has to be
			// recognised BEFORE the list-operator case below, which would read
			// the leading `&` as a background/`&&` operator and call
			// flushSegment -- splitting one simple command into two segments and
			// dropping the command's own dangerous flags out of command
			// position, so every blocker missed and the verdict was a silent
			// allow (`git push &>/dev/null --force origin main`). Unlike `>`/`<`,
			// a digit before `&>` is NOT an fd prefix in bash (`f 2&>x` passes
			// `2` to `f` and still redirects both streams), so the preceding word
			// is a real token and is flushed, never dropped.
			opEnd := i + 2
			if opEnd < len(line) && line[opEnd] == '>' {
				opEnd++
			}
			noteBroken()
			flushToken()
			i = redirectTarget(opEnd)
			noteTargetShape(opEnd, i)
			addRedirect(-1, line[pos:opEnd], line[opEnd:i])
			lastList = false
		case pidQuoteAt(line, i):
			// A `'` straight after `$$`: the shells read the pid and then a
			// plain string or an ANSI-C one, by shell and place, so the line
			// is refused (pidQuoteEntryID). The rest is read as bash 5.3 reads
			// it, a `$` of the pid and then a single-quoted string.
			noteAnsiCShape(ansiCShape(ansiCPidQuote))
			addCur([]byte{c}, wordStruct)
			lastList = false
			i++
		case dollarThen(line, i, '\'') >= 0:
			// bash ANSI-C quoting: $'...' contributes its escape-decoded body to
			// the SAME word, exactly as '...' contributes its raw body. Without
			// this the leading `$` fell through to the default word branch and
			// prefixed the token (`$'--force'` tokenised to `$--force`), so a
			// blocker naming `--force` missed — a silent allow of the very argv
			// bash hands the child. Quoting must not change argument semantics
			// (doc.go): `git push $'--force'` fires, like `git push '--force'`.
			// `$\⏎'…'` is the same string as bash reads it.
			decoded, forged, next, kind, err := decodeAnsiCQuote(line, dollarThen(line, i, '\'')+1)
			if err != nil {
				return fail(err)
			}
			noteAnsiCShape(ansiCShape(kind))
			prev := 0
			for _, k := range forged {
				addCur(decoded[prev:k], 0)
				addText(decoded[k])
				prev = k + 1
			}
			addCur(decoded[prev:], 0)
			lastList = false
			i = next
		case dollarThen(line, i, '"') >= 0:
			// bash locale quoting: $"..." is a plain double-quoted word with the
			// `$` stripped (the translation is identity for a tokenizer). Skip the
			// `$`, and any backslash-newline after it, so the double-quote
			// branch reads the string; the same silent allow as $'...' otherwise.
			i = dollarThen(line, i, '"')
		case dollarArithAt(line, i) >= 0:
			// An arithmetic expansion (review2-guard finding 5): its expression
			// is not commands, and the number it prints is no flag, subcommand
			// or path an entry names. It suspends the enclosing command like a
			// substitution, and the loop skips its bytes (the parenArithExp
			// step above) except where a command substitution inside it opens
			// — that one runs, and is read as a command here, in this loop, so
			// a here-document it opens takes its body from the lines below as
			// any other does. `$((` that does not close as an expansion is
			// bash's other reading, a command substitution opening with a
			// subshell, and falls to the `(` branch below.
			open := dollarArithAt(line, i)
			end := arithmeticClose(line, open, budget)
			if end == closeUnread {
				unread()
			}
			if end < 0 {
				addCur([]byte{c}, wordStruct)
				lastList = false
				i++
				break
			}
			// The loop skips the expression's bytes, so a shape the host
			// cannot read is looked for in them here.
			noteHostShape(line[open+2 : end-1])
			openSubstitution(parenArithExp, i, false)
			parens[len(parens)-1].end = end
			lastList = false
			i = open + 2
		case dollarThen(line, i, '!') >= 0:
			addBang(wordStruct)
			lastList = false
			i = dollarThen(line, i, '!') + 1
		case c == '$' && zshFlaggedParamEnd(line, pastJoins(line, i+1)) >= 0:
			// zsh's `$=V`, `$^V` and `$~V`: the parameter, split or expanded
			// as a pattern, read as an unquoted one is.
			end := zshFlaggedParamEnd(line, pastJoins(line, i+1))
			noteHostShape(line[i:end])
			argsUnread = argsUnread || argumentName(paramText(line[i+1:end]))
			addParam("$" + strings.TrimLeft(paramText(line[i+1:end]), zshParamFlags))
			curVarAt[len(curVarAt)-1].transform = modifiedParam(line, end)
			curVarAt[len(curVarAt)-1].bare = true
			curVarAt[len(curVarAt)-1].split = true
			lastList = false
			i = end
		case c == '$' && simpleParamEnd(line, pastJoins(line, i+1)) >= 0:
			// A parameter expansion (iss-2609251824244354): the value it prints
			// is not in the command line, so the word holds unknownMark where
			// it goes (unknown.go), and `--$X` is a flag of unknown name as
			// `--$(x)` is. A `$` that is quoted or escaped never reaches here.
			// Its name starts past any backslash-newline (`$\⏎X` is `$X`).
			end := simpleParamEnd(line, pastJoins(line, i+1))
			addParam(paramText(line[i:end]))
			curVarAt[len(curVarAt)-1].transform = modifiedParam(line, end)
			// zsh reads `$1[1,3]` and `$@[2,-1]` as a subscript.
			argsUnread = argsUnread || argumentName(paramText(line[i+1:end])) && end < len(line) && line[end] == '['
			curVarAt[len(curVarAt)-1].bare = true
			curVarAt[len(curVarAt)-1].split = true
			curVarAt[len(curVarAt)-1].name = isName(paramText(line[i+1:end])) && plainModifiers(line, end) && (end >= len(line) || line[end] != '[')
			lastList = false
			i = end
		case dollarBraceAt(line, i) >= 0:
			// A `${…}` expansion, read as the double-quoted one is, its `{`
			// past any backslash-newline bash drops (`$\⏎{`). One whose `}`
			// is missing is a syntax error bash refuses, and stays text. The
			// shape is told at the `${` itself, before its close is looked
			// for and whatever that finds (dollarBraceText).
			k := dollarBraceAt(line, i)
			noteHostShape(dollarBraceText(line, i, k))
			end := closingDolBrace(line, k+1, budget)
			if end == closeUnread {
				unread()
			}
			if end < 0 {
				addCur([]byte{c}, wordStruct)
				lastList = false
				i++
				break
			}
			parameterExpansion(line[k+1:end], true)
			lastList = false
			i = end + 1
		case c == '&' || c == '|' || c == ';' || c == '(' || c == ')' || c == '`':
			// A backtick is command substitution, identical to `$( … )`: the inner
			// command EXECUTES before its output is used. `$( … )` already splits
			// into command position via the `(`/`)` operators above; a backtick is
			// the same hazard in its other spelling, so it splits the same way —
			// both the opening and the closing backtick end the current segment,
			// leaving the substituted command as its own command-position segment.
			// Without this the byte fell into the default word branch and a
			// top-level `` `gh repo delete owner/repo` `` was a silent allow while
			// its `$( … )` twin blocked (gh-312). Inside single quotes the byte is
			// literal and never reaches here, matching the shell.
			//
			// A substitution that OPENS here suspends the enclosing command
			// rather than ending it (openSubstitution), so its inner command is
			// its own segment and the enclosing one resumes when it closes.
			if c == ';' || c == '&' {
				noteBroken()
			}
			procSub := procSubNext
			procSubNext = false
			if c == '(' && (procSub || dollarBefore(line, i)) {
				if !procSub && hasCur && len(cur) > 0 && cur[len(cur)-1] == '$' {
					// The `$` introducer is not part of the word.
					cur, curMask = cur[:len(cur)-1], curMask[:len(curMask)-1]
					hasCur = len(cur) > 0
				}
				openSubstitution(parenCommandSub, i, procSub)
				lastList = false
				i++
				continue
			}
			if c == '`' && !(len(parens) > 0 && parens[len(parens)-1].kind == parenBacktick) {
				if next, ok := prePassedBacktick(i); ok {
					lastList = false
					i = next
					continue
				}
				openSubstitution(parenBacktick, i, false)
				lastList = false
				i++
				continue
			}
			// A `(` glued to a `NAME=` or `NAME+=` word opens an array
			// assignment, whose elements the group's words are.
			arrayName, arrayAppend := "", false
			if c == '(' && hasCur && i > 0 && line[i-1] == '=' {
				w := string(cur)
				if strings.HasSuffix(w, "+=") {
					w, arrayAppend = w[:len(w)-2]+"=", true
				}
				if strings.HasSuffix(w, "=") && isName(w[:len(w)-1]) {
					arrayName = w[:len(w)-1]
				}
			}
			// A `(` glued to a word (a redirection's target included), or
			// standing after the command's name, is part of a word to zsh,
			// which reads it as glob qualifiers or modifiers, not a subshell.
			// A function definition's `()` after its name is not, nor is a
			// `(` bash itself needs (bashParens).
			curBare := hasCur && !curQuoted && allStruct(curMask)
			defNext = defNext || c == '(' && emptyParens(line, i)
			wordGroup, groupTo := false, gluedToNone
			if c == '(' && arrayName == "" && !funcParens(line, i, toks, cur, hasCur) && !bashParens(line, i, toks, keywords, string(cur), hasCur, curBare) {
				glued := hasCur || len(curRedirs) > 0 && i > 0 && !strings.ContainsRune(" \t\n;&|()<>", rune(line[i-1]))
				parenNext = glued || len(toks) > 0 && !allReserved(toks)
				wordGroup = parenNext && !emptyParens(line, i)
				switch {
				case hasCur:
					groupTo = gluedToWord
				case glued:
					groupTo = gluedToRedirect
				}
				if parenNext {
					code, expands := zshQualifierCode(line, i)
					qualNext = append(qualNext, code...)
					if glued && !inTest && !testsWords(toks, keywords) {
						qualUnfixedNext = qualUnfixedNext || expands == qualifierUnfixed
						qualPositionalNext = qualPositionalNext || expands == qualifierPositional
					}
				}
			}
			// A group standing straight after a pattern group's `)` is more
			// text in the same word (`st(a)(t)e`, `x(a)(N)`): the whole
			// command keeps one word through both.
			nextHead, nextTo := -1, gluedToNone
			if c == '(' && gluedHead >= 0 && i > 0 && line[i-1] == ')' {
				nextHead, nextTo = gluedHead, gluedTo
			}
			before := len(segs)
			flushSegment()
			// A case inside a group or a substitution: what each command read
			// since the last operator opens or closes in the frame open now.
			for ; caseSeen < len(segs); caseSeen++ {
				if n := len(parens); n > 0 && caseFrame(parens[n-1]) {
					noteCase(&parens[n-1], segs[caseSeen].tokens, caseSeen)
				}
			}
			if n := len(parens); n > 0 && caseFrame(parens[n-1]) && parens[n-1].cases > 0 && c == ';' &&
				i+1 < len(line) && strings.IndexByte(";&|", line[i+1]) >= 0 {
				// An arm's `;;`, `;&` or `;|`: a pattern is read next.
				parens[n-1].pattern, parens[n-1].patFrom = true, len(segs)
			}
			if n := len(parens); n > 0 && c == ')' && parens[n-1].pattern && parens[n-1].cases > 0 && caseFrame(parens[n-1]) {
				// The `)` ends an arm's pattern, whose words are matched
				// against, not run; the group stays open.
				for k := parens[n-1].patFrom; k < len(segs); k++ {
					segs[k].casePattern = true
				}
				parens[n-1].pattern = false
				lastList = false
				i++
				continue
			}
			if c == '(' && len(segs) > before && strings.HasPrefix(strings.TrimLeft(line[i+1:], " \t"), ")") {
				// `NAME ()` opens a function's definition.
				if t := segs[len(segs)-1].tokens; len(t) == 1 && t[0] != "" && !strings.Contains(t[0], "=") ||
					len(t) == 2 && t[0] == "function" {
					segs[len(segs)-1].definedByParens = true
				}
			}
			if len(parens) == 0 {
				grew := len(segs) > before
				switch {
				case c == '|' && !(i+1 < len(line) && (line[i+1] == '|' || line[i+1] == '&')):
					if grew {
						patAlts = append(patAlts, len(segs)-1)
					}
				case c == ')':
					// A `)` no `(` opened ends a case pattern: its words are
					// matched against, not run.
					if grew {
						for _, k := range append(patAlts, len(segs)-1) {
							segs[k].casePattern = true
						}
					}
					patAlts = nil
				default:
					patAlts = nil
				}
			}
			if c == '&' && !(i+1 < len(line) && line[i+1] == '&') && len(segs) > 0 {
				segs[len(segs)-1].background = true
			}
			if c == '(' && i+1 < len(line) && line[i+1] == '(' {
				// The bare arithmetic command `(( … ))` is read as the
				// expansion is, when its parens close as one: an expression,
				// not a subshell holding commands and globs.
				end := arithmeticClose(line, i, budget)
				if end == closeUnread {
					unread()
				}
				if end >= 0 {
					noteHostShape(line[i+2 : end-1])
					openSubstitution(parenArithExp, i, false)
					parens[len(parens)-1].end = end
					parens[len(parens)-1].bare = true
					switch {
					case nextHead >= 0:
						parens[len(parens)-1].glued, parens[len(parens)-1].gluedTo = nextHead+1, nextTo
					case !wordGroup || groupTo == gluedToNone:
					case flushedInto >= 0:
						parens[len(parens)-1].glued, parens[len(parens)-1].gluedTo = flushedInto+1, groupTo
					case flushedAt >= 0:
						parens[len(parens)-1].glued, parens[len(parens)-1].gluedTo = flushedAt+1, groupTo
					}
					lastList = false
					i += 2
					continue
				}
			}
			switch c {
			case '(':
				// `((` — two parens with NOTHING between them — opens an
				// arithmetic context, which is how bash lexes it too; `( (cmd) )`
				// and `$( (cmd) )`, which have a separator, do not. The inner
				// paren converts the frame the outer one pushed, so both halves
				// close it and `(((a))` reads as arithmetic plus one ordinary
				// group. A `$((` reaches here only when it did not close as an
				// expansion (the `$((` branch above), and is read the same way.
				kind := parenGroup
				if n := len(parens); n > 0 && parens[n-1].pos == i-1 && parens[n-1].kind != parenArithmetic {
					if shellFrameKind(parens[n-1].kind) {
						// The frame stops being a shell of its own.
						shellStack = shellStack[:len(shellStack)-1]
						shellLow = min(shellLow, len(shellStack))
					}
					parens[n-1].kind = parenArithmetic
					kind = parenArithmetic
				}
				frame := parenFrame{kind: kind, pos: i, pipeFrom: pipeFrom, groupIn: groupIn}
				if n := len(parens); n > 0 && kind == parenGroup && parens[n-1].pattern && parens[n-1].cases > 0 && caseFrame(parens[n-1]) {
					frame.patParen = true
				}
				if kind == parenGroup {
					frame.groupIn = openGroup()
					frame.array, frame.arrayAppend = arrayName, arrayAppend
					// A pattern group's word is in the command just ended,
					// or in the one that command is the rest of.
					switch {
					case nextHead >= 0:
						frame.glued, frame.gluedTo = nextHead+1, nextTo
					case !wordGroup:
					case flushedInto >= 0:
						frame.glued, frame.gluedTo = flushedInto+1, groupTo
					case flushedAt >= 0:
						frame.glued, frame.gluedTo = flushedAt+1, groupTo
					}
				}
				pushParen(frame)
			case ')', '`':
				// A backtick is its own closer: reaching this branch means the
				// innermost open frame is a backtick (an opening one was taken
				// above), so both bytes pop. A frame that suspended an enclosing
				// command resumes it; a plain group or an arithmetic half does
				// not, which is what keeps a nested bare `(` inside `$( … )` from
				// closing the substitution early.
				if n := len(parens); n > 0 {
					top := popParen()
					if top.patParen && n > 1 {
						parens[n-2].pattern = false
					}
					if top.kind == parenGroup && top.saved == nil {
						pipeFrom = top.pipeFrom
						closedGroup = true
					}
					if top.saved == nil {
						groupIn = top.groupIn
					}
					if top.glued > 0 && c == ')' && top.broken {
						// zsh ended the word at the `;`, `&`, newline or
						// redirection inside the group, and bash refuses the line: the
						// commands read inside run in the shell around it,
						// and what follows runs where the line does not fix.
						for j := len(segs) - 1; j >= 0 && slices.Contains(segs[j].shells, top.pos); j-- {
							kept := make([]int, 0, len(segs[j].shells))
							for _, id := range segs[j].shells {
								if id != top.pos {
									kept = append(kept, id)
								}
							}
							segs[j].shells = kept
						}
						brokenNext = true
					}
					if top.glued > 0 && c == ')' {
						// The group is text in its word, which zsh reads
						// as a pattern the guard does not: the whole
						// command keeps the word, not fixed, and the
						// command ended next is the rest of it.
						h := top.glued - 1
						segs[h].wholeView().glue(top.gluedTo, string(unknownMark)+line[top.pos:i+1])
						gluedHead, gluedTo = h, top.gluedTo
						if gluedTo == gluedToNone {
							gluedTo = gluedToWord
						}
						gluedJoin = i+1 < len(line) && !isWordBreak(line[i+1])
					}
					if top.saved != nil {
						closeSubstitution(top.saved)
						// An unquoted `$(cat <<'EOF' … EOF)`, or its backtick
						// spelling, prints its document, which bash splits
						// into words; flushToken reads the word with those
						// words in the output's place.
						if (c == ')' && top.kind == parenCommandSub && !top.saved.procSub) || (c == '`' && top.kind == parenBacktick) {
							if text, ok := substitutionOutput(line[top.pos+1:i], c == '`'); ok {
								curPieces = append(curPieces, litPiece{at: len(cur) - 1, text: text, split: true})
							}
						}
					}
				}
			}
			if c == '&' || c == '|' || c == ';' {
				andNext = c == '&' && i+1 < len(line) && line[i+1] == '&'
			}
			if c == '|' && i+1 < len(line) && line[i+1] == '&' {
				// `|&` pipes stdout and stderr both: a pipe.
				pipeNext = true
				lastList = true
				i += 2
				continue
			}
			if (c == '&' || c == '|') && i+1 < len(line) && line[i+1] == c {
				pipeNext = false
				pipeFrom = len(segs)
				lastList = true
				i += 2
				continue
			}
			switch {
			case c == '|' && inTest:
				// A `|` inside a `[[ … ]]` test is a pattern's or a regular
				// expression's alternation, which pipes nothing.
				pipeNext = false
				pipeFrom = len(segs)
			case c == '|':
				pipeNext = true
			case c == ';' || c == '&':
				pipeNext = false
				pipeFrom = len(segs)
			}
			// A single pipe continues the list across a newline; `;`, `&`, the
			// grouping parens, and a backtick boundary do not.
			lastList = c == '|'
			i++
		case c == '{':
			// An unquoted brace group is EXPANSION, not text: bash rewrites
			// `git push {--force,} origin main` into byte-identical `--force`
			// argv, and reading the literal token `{--force,}` let a Tier-1
			// hazard through as a silent allow. The look-ahead decides whether
			// this brace can open a group; flushToken expands the finished word
			// the way bash does (braceexpand.go) and checks every word it
			// produces. A look-ahead that runs out of budget can no longer tell
			// a group from a literal, so the segment is refused — raised on the
			// segment, never as ErrUnparsableCommand, which the pre-tool-use hook
			// maps to fail-OPEN. The bytes stay in the word either way.
			group, exhausted := braceExpansionAt(line, i, &braceBudget)
			mask := wordStruct
			if !hasCur && (i == 0 || isWordBreak(line[i-1])) &&
				(i+1 >= len(line) || line[i+1] == '}' || isWordBreak(line[i+1])) {
				mask |= wordNotOpener
			}
			switch {
			case exhausted:
				braceGroup = true
			case group:
				curBrace = true
			}
			addCur([]byte{c}, mask)
			lastList = false
			i++
		case c == '=' && !hasCur && i+1 < len(line) && line[i+1] == '(':
			// zsh's `=(…)` is process substitution through a temporary file:
			// at the start of a word it runs its command and hands the
			// enclosing one the file's name, as `<(…)` hands a /dev/fd path,
			// so `source =(…)` runs the output as a script (iss-2610111559070779).
			// Only a word-initial `=` opens one; the `=(` of an array
			// assignment (`a=(1 2)`) follows its name and stays a word. Bash
			// refuses a word-initial `=(` as a syntax error, so reading it as
			// a substitution costs bash nothing.
			procSubNext = true
			lastList = false
			i++
		case c == unknownMark || c == varMark:
			// A payload re-read from a word that carried a substitution's
			// output or a variable's value: the mark stays where it goes, and
			// the word it lands in is unknown (unknown.go). addCur records
			// which: an unknownMark's origin is not known here, so it is read
			// as a substitution's; a varMark is a variable's (payloadView).
			addCur([]byte{c}, 0)
			lastList = false
			i++
		default:
			// An unquoted glob metacharacter makes the word a PATTERN: bash
			// expands it against the working directory before exec, so
			// `pus?` is `push` whenever a file called push exists. The bytes are
			// kept — the matcher compares them as a pattern where an entry
			// constrains the position (GHSA-3w99-pgv4-8g55) — and the record
			// is what lets it tell this `*` from a quoted one.
			if c == '*' || c == '?' || c == '[' {
				curGlob = true
			}
			addCur([]byte{c}, wordStruct)
			lastList = false
			i++
		}
	}
	pos = len(line)
	flushSegment()
	// A substitution still open when the input ends is a syntax error bash
	// refuses to run, but the guard reads it fail-safe all the same: every
	// suspended enclosing command is resumed and emitted, so no token written
	// before an unterminated `$(` or backtick escapes the check.
	for n := len(parens) - 1; n >= 0; n-- {
		if f := parens[n]; f.glued > 0 && f.kind == parenGroup {
			// A pattern group glued to a word that the input ends inside
			// (its `)` read as a comment's or never written) keeps the rest
			// of the line in that word, which the line does not fix.
			segs[f.glued-1].wholeView().glue(f.gluedTo, string(unknownMark)+line[f.pos:])
		}
		switch {
		case parens[n].kind == parenArithExp:
			closeArithmetic(parens[n])
		case parens[n].saved != nil:
			closeSubstitution(parens[n].saved)
		default:
			continue
		}
		flushSegment()
	}
	// A here-document still pending when the INPUT ends is in the same state as
	// one whose delimiter line never came, and takes the same fail-closed
	// verdict. Reaching the end of the input without ever crossing a newline
	// dropped the pending document silently, which split the two front doors:
	// `guard hook` sees the candidate as the host sent it (`cat <<EOF` and its
	// newline) and blocked, while `guard check` trims a trailing newline off
	// stdin and cleared the very same command. The verdict belongs to the
	// command, not to whether its last byte is a newline.
	if len(pending) > 0 {
		markHeredocUnterminated(&segs, chain)
	}
	if depth == 0 {
		// The text is read for the names it assigns as bash reads it,
		// without the backslash-newlines it drops (`(( n\⏎um=1 ))` assigns
		// num). The text of every substitution depth is in the line read at
		// depth 0, so it is read once, there.
		joined := lineJoined(line)
		if unwordedIFS(joined, segs) || targetsAnExpansion(joined) {
			segs = append(segs, segment{chain: chain, namesIFSInText: true, ifsAssignInText: unwordedIFSAssign(joined, segs)})
		}
		if names, numbers := expansionAssigns(joined), numberAssigns(joined); len(names) > 0 || len(numbers) > 0 {
			segs = append(segs, segment{chain: chain, assignsInText: names, numbersInText: numbers})
		}
	}
	// A shape read where no command was emitted after it (an assignment the
	// line ends on, a test's operand) rides on a segment of its own, so it is
	// refused all the same.
	if hostShape > 0 {
		segs = append(segs, segment{chain: chain, hostShape: hostShape})
	}
	return segs, nil
}

// expansionAssigns is every name a `${NAME:=w}`, `${NAME=w}` or zsh's
// `${NAME::=w}` in text assigns, wherever it stands, a quoted one included,
// and behind zsh's flags before the name (`${(q)NAME:=w}`, `${=NAME:=w}`,
// `${^~NAME:=w}`): reaching past what the shell assigns only keeps a word
// read as any file the line wrote.
func expansionAssigns(text string) []string {
	var out []string
	for i := 0; i+2 < len(text); i++ {
		if text[i] != '$' || text[i+1] != '{' {
			continue
		}
		from := i + 2
		if from < len(text) && text[from] == '(' {
			if end := strings.IndexByte(text[from:], ')'); end >= 0 {
				from += end + 1
			}
		}
		for from < len(text) && strings.IndexByte("^=~", text[from]) >= 0 {
			from++
		}
		j := nameEnd(text, from)
		if j == from || j >= len(text) {
			continue
		}
		rest := text[j:]
		if strings.HasPrefix(rest, "=") || strings.HasPrefix(rest, ":=") || strings.HasPrefix(rest, "::=") {
			if name := text[from:j]; !containsString(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// nameEnd is the index just past the shell name that starts at text[from]: a
// letter or underscore, then letters, digits and underscores. It is from
// where no name starts there.
func nameEnd(text string, from int) int {
	j := from
	for j < len(text) && (text[j] == '_' || text[j] >= 'a' && text[j] <= 'z' || text[j] >= 'A' && text[j] <= 'Z' ||
		j > from && text[j] >= '0' && text[j] <= '9') {
		j++
	}
	return j
}

// anyNameAssigned stands, among the names numberAssigns reports, for an
// arithmetic assignment whose target a variable's value names (`(($X=1))`),
// which can be any name.
const anyNameAssigned = "*"

// numberAssigns is every name text can assign a number to, wherever it
// stands, a quoted one included: an arithmetic expression's assignment,
// inside `(( … ))`, `$(( … ))` (a `for (( … ))` loop's among them) or
// `$[ … ]`, by `=`, a compound operator such as `+=` or `<<=`, or `++` or
// `--` on either side of the name; and a redirection that names its
// descriptor (`{NAME}<file`, `exec {NAME}>&-`), which assigns the descriptor's
// number. A comparison (`==`, `!=`, `<=`, `>=`) assigns nothing. An
// arithmetic target written as a variable (`$X=1`) is anyNameAssigned.
func numberAssigns(text string) []string {
	names, _ := numberAssignsWork(text)
	return names
}

// numberAssignsWork is numberAssigns, and the bytes it visited. An opener's
// expression runs to the bracket that closes it, or to the end of the text
// where none does. The closes are found in one pass (bracketCloses), and each
// byte is read as an expression's at most once: an opener inside a span
// already read adds only the part of its own span past it, so an expression
// nested in another, and the openers after one that never closes, are not
// read again. Quoted text is read too, since a `$(( … ))` inside double
// quotes assigns as an unquoted one does.
func numberAssignsWork(text string) ([]string, int) {
	var out []string
	add := func(name string) {
		if !containsString(out, name) {
			out = append(out, name)
		}
	}
	if !strings.Contains(text, "((") && !strings.Contains(text, "$[") && !strings.Contains(text, "{") {
		return nil, len(text)
	}
	parens, brackets := bracketCloses(text, '(', ')'), bracketCloses(text, '[', ']')
	work := 2 * len(text)
	covered := 0 // the text before covered has been read as an expression's
	read := func(lo, hi int) {
		lo = max(lo, covered)
		if hi <= lo {
			return
		}
		work += arithmeticTargets(text, lo, hi, brackets, add)
		covered = hi
	}
	for i := 0; i+1 < len(text); i++ {
		work++
		switch {
		case text[i] == '(' && text[i+1] == '(':
			read(i+2, closeWithin(parens, i, len(text)))
		case dollarThen(text, i, '[') >= 0:
			read(dollarThen(text, i, '[')+1, closeWithin(brackets, dollarThen(text, i, '['), len(text)))
		case text[i] == '{':
			if j := nameEnd(text, i+1); j > i+1 && j+1 < len(text) && text[j] == '}' && (text[j+1] == '<' || text[j+1] == '>') {
				add(text[i+1 : j])
			}
		}
	}
	return out, work
}

// bracketCloses is, for each byte of text that opens a bracket, the index of
// the byte that closes it, counting nested pairs, or -1 where none does; -1
// for every other byte. One pass, with a stack of the openers not yet
// closed.
func bracketCloses(text string, open, close byte) []int {
	closes := make([]int, len(text))
	var stack []int
	for k := range len(text) {
		closes[k] = -1
		switch text[k] {
		case open:
			stack = append(stack, k)
		case close:
			if n := len(stack); n > 0 {
				closes[stack[n-1]], stack = k, stack[:n-1]
			}
		}
	}
	return closes
}

// closeWithin is the close bracketCloses found for the opener at at, or hi
// where it has none before hi: the end of the text an expression of
// text[:hi] runs to.
func closeWithin(closes []int, at, hi int) int {
	if c := closes[at]; c >= 0 && c < hi {
		return c
	}
	return hi
}

// arithmeticTargets hands add every name the arithmetic expression
// text[lo:hi] assigns (numberAssigns), a subscript's close read from
// brackets (bracketCloses over text), and returns the bytes it visited.
func arithmeticTargets(text string, lo, hi int, brackets []int, add func(string)) int {
	work := 0
	for k := lo; k < hi; {
		work++
		end := min(nameEnd(text[:hi], k), hi)
		if end == k || k > lo && (text[k-1] >= '0' && text[k-1] <= '9' || text[k-1] == '#') {
			work += end - k
			k = max(end, k+1)
			continue
		}
		work += end - k
		name := text[k:end]
		if k > lo && text[k-1] == '$' {
			name = anyNameAssigned
		}
		before := strings.TrimRight(text[lo:k], " \t\n$")
		after := end
		if after < hi && text[after] == '[' {
			after = closeWithin(brackets, after, hi) + 1
		}
		for after < hi && (text[after] == ' ' || text[after] == '\t' || text[after] == '\n') {
			after++
		}
		if strings.HasSuffix(before, "++") || strings.HasSuffix(before, "--") || arithmeticAssignsAt(text[min(after, hi):hi]) {
			add(name)
		}
		k = end
	}
	return work
}

// arithmeticAssignsAt reports whether an arithmetic operator that assigns to
// the name before it starts op: `=` but not `==`, a compound assignment
// (`+=`, `<<=`, zsh's `**=` and `&&=`), or `++` or `--`.
func arithmeticAssignsAt(op string) bool {
	switch {
	case strings.HasPrefix(op, "++"), strings.HasPrefix(op, "--"):
		return true
	case strings.HasPrefix(op, "=="):
		return false
	case strings.HasPrefix(op, "="):
		return true
	}
	for _, two := range []string{"<<", ">>", "**", "&&", "||", "^^"} {
		if strings.HasPrefix(op, two+"=") {
			return true
		}
	}
	return len(op) >= 2 && strings.IndexByte("+-*/%&|^", op[0]) >= 0 && op[1] == '='
}

// unwordedIFS reports whether line holds the name IFS more times than the
// words segs read from it spell it as their text does: an arithmetic body
// (`: $((IFS=1))`), a subscript or an offset inside a parameter expansion
// leave no word to read it in. A name the words hold is read there
// (namesIFS), where a prefix assignment does not reach its own command's
// substitution (splitAfterIFS). An IFS a word spells only once its quotes,
// escapes or `$'…'` escapes are read (`I\FS`, `"I""FS"`) stands for no IFS
// of the text (plainIFSCounts). line is read without its backslash-newlines
// (lineJoined).
func unwordedIFS(line string, segs []segment) bool {
	n := strings.Count(line, "IFS")
	for _, s := range segs {
		n -= s.bareIFS
	}
	return n > 0
}

// unwordedIFSAssign reports whether line assigns IFS more times than the words
// segs read from it do as their text does: `IFS` followed by `=`, `+=`
// or `:=`, in an arithmetic body, a subscript or a default
// (`: $((IFS=1))`, `${IFS:=x}`).
func unwordedIFSAssign(line string, segs []segment) bool {
	n := len(ifsAssign.FindAllStringIndex(line, -1))
	for _, s := range segs {
		n -= s.bareIFSAssign
	}
	return n > 0
}

// plainIFSCounts is how many times a word, tok, spells IFS and assigns it
// (ifsAssign) where raw, the text it was read from, spells them too, both
// read without their backslash-newlines (lineJoined): `IFS=$'\n'` and
// `'IFS'` count, and `I\FS`, `"I""FS"` and `$'I\x46S'` spell IFS
// only once their quotes and escapes are read, so they count for no name,
// nor `"IFS""=1"` for an assignment. A text holding a substitution, an
// arithmetic, a `${…}` expansion, a subscript, a brace or a parenthesis
// counts nothing: what it runs is not the word, and neither does a word
// of a text its reader changed before reading it (follow).
func plainIFSCounts(tok, raw string) (names, assigns int) {
	if strings.ContainsAny(raw, "`()[]{}") {
		return 0, 0
	}
	tok, raw = lineJoined(tok), lineJoined(raw)
	names = min(strings.Count(tok, "IFS"), strings.Count(raw, "IFS"))
	assigns = min(len(ifsAssign.FindAllStringIndex(tok, -1)), len(ifsAssign.FindAllStringIndex(raw, -1)))
	return names, assigns
}

// ifsAssign is an assignment to IFS in text.
var ifsAssign = regexp.MustCompile(`IFS\s*[+:]?=`)

// arithmeticOperand is the word an arithmetic expansion leaves in its
// command: a number, which is all `$(( … ))` can print. Its value is not
// modelled, and needs not be: no flag, subcommand or path an entry names is a
// number.
const arithmeticOperand = "0"

// funcParens reports whether the `(` at line[i] opens a function
// definition's `()`: a `)` follows it with only blanks between, and the words
// before it are one name, or `function` and one name (f(), f (), function f()).
func funcParens(line string, i int, toks []string, cur []byte, hasCur bool) bool {
	j := i + 1
	for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
		j++
	}
	if j >= len(line) || line[j] != ')' {
		return false
	}
	words := append([]string(nil), toks...)
	if hasCur {
		words = append(words, string(cur))
	}
	return len(words) == 1 || len(words) == 2 && words[0] == "function"
}

// emptyParens reports whether the `(` at line[i] closes with only blanks
// before its `)`, as a function definition's does (`f()`, `f ( )`).
func emptyParens(line string, i int) bool {
	j := i + 1
	for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
		j++
	}
	return j < len(line) && line[j] == ')'
}

// parenKeywords are the words bashParens reads before a `(`.
var parenKeywords = map[string]bool{"for": true, "case": true, "in": true}

// bashParens reports whether the `(` at line[i] is one bash itself needs,
// which names no path: the `((` of an arithmetic for-loop (`for ((i=0;i<3;i++))`,
// `for((…))`), or the optional `(` before a case pattern (`case a in (a) …`).
// Past the reserved words that lead to a command, the words before it are a
// `for`, or a `case`, one word and an `in`, each of those keywords left wholly
// unquoted (keywords; curBare for a `for` the `((` is glued to).
func bashParens(line string, i int, toks []string, keywords map[int]bool, cur string, hasCur, curBare bool) bool {
	lead := 0
	for lead < len(toks) && reserved[toks[lead]] {
		lead++
	}
	words := toks[lead:]
	if i+1 < len(line) && line[i+1] == '(' {
		if hasCur {
			return len(words) == 0 && cur == "for" && curBare
		}
		return len(words) == 1 && words[0] == "for" && keywords[lead]
	}
	return !hasCur && len(words) == 3 && words[0] == "case" && keywords[lead] && words[2] == "in" && keywords[lead+2]
}

// testsWords reports whether the command being read is a `[[ … ]]` test,
// past the reserved words before it, where a `(` groups a pattern or a
// regular expression and names no path. The `[[` counts only when the line
// leaves it wholly unquoted (keywords): a quoted or escaped `[[` is a
// command's name to bash and zsh, which no `]]` closes.
func testsWords(toks []string, keywords map[int]bool) bool {
	lead := 0
	for lead < len(toks) && reserved[toks[lead]] {
		lead++
	}
	return lead < len(toks) && toks[lead] == "[[" && keywords[lead]
}

// allReserved reports whether every token so far is a reserved word, so the
// next word stands in command position.
func allReserved(toks []string) bool {
	for _, t := range toks {
		if !reserved[t] {
			return false
		}
	}
	return true
}

// allStruct reports whether every byte of a word reached the tokenizer
// unquoted and unescaped.
func allStruct(mask []byte) bool {
	for _, m := range mask {
		if m&wordStruct == 0 {
			return false
		}
	}
	return true
}

// arithmeticClose returns the index of the final `)` of the `((` whose first
// paren is at line[open] — the bare arithmetic command, or an expansion past
// its `$` (dollarArithAt) — closeNone when the bytes do not close as one, or
// closeUnread when the budget ran out. bash's own test is the one read here:
// the two `)` are adjacent and close the two `(` — `$((a) + (b))` closes its
// first group early and is a command substitution instead.
func arithmeticClose(line string, open int, budget *int) int {
	outer := closingParenMode(line, open+1, budget, true)
	if outer < 0 {
		return outer
	}
	inner := closingParenMode(line, open+2, budget, true)
	if inner == closeUnread {
		return closeUnread
	}
	if inner != outer-1 {
		return closeNone
	}
	return outer
}

// closingParen returns the index of the `)` that closes a `$(` whose body
// starts at i, closeNone when none does, or closeUnread when the span cannot
// be read. It reads the body's own grammar, not only its quoting — single
// quotes, double quotes with their own substitutions, backticks, backslashes,
// a `#` comment to the end of its line, an arithmetic expansion, and a
// here-document's body — so a `)` inside any of them is not the close
// (review2-guard finding 3). A body holding a case command is refused: its
// patterns end in an unbalanced `)`, and guessing which one closes the span is
// how a flag glued after it got through.
func closingParen(line string, i int, budget *int) int {
	return closingParenMode(line, i, budget, false)
}

// closingParenMode is closingParen reading either a command body or, with
// arith, an arithmetic expression, which has no comment, no here-document and
// no case command: `16#ff` is a number and `1 << 2` a shift.
func closingParenMode(line string, i int, budget *int, arith bool) int {
	start := i
	depth := 1
	var pending []heredoc
	for i < len(line) {
		if !charge(budget, 1) {
			return closeUnread
		}
		c := line[i]
		switch {
		case c == '\\':
			i += 2
			continue
		case pidQuoteAt(line, i):
			// A `'` straight after `$$` ends where the shell running it says
			// (pidQuoteAt), so the span is not read.
			return closeUnread
		case dollarThen(line, i, '\'') >= 0:
			// A `$'…'` string, `$\⏎'…'` too, ends at the first quote no
			// backslash escapes.
			k := dollarThen(line, i, '\'') + 1
			for k < len(line) && line[k] != '\'' {
				if line[k] == '\\' {
					k++
				}
				k++
			}
			if k >= len(line) {
				return closeNone
			}
			if !charge(budget, k-i) {
				return closeUnread
			}
			i = k + 1
			continue
		case c == '\'':
			k := strings.IndexByte(line[i+1:], '\'')
			if k < 0 {
				return closeNone
			}
			if !charge(budget, k+1) {
				return closeUnread
			}
			i += k + 2
			continue
		case c == '"':
			k := closingDoubleQuote(line, i+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case c == '`':
			k := closingBacktick(line, i+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case !arith && dollarArithAt(line, i) >= 0:
			if end := arithmeticClose(line, dollarArithAt(line, i), budget); end >= 0 {
				i = end + 1
				continue
			} else if end == closeUnread {
				return closeUnread
			}
		case arith:
			// An arithmetic expression: only the parens below are structure.
		case c == '#' && (i == start || isWordBreak(line[i-1])):
			k := strings.IndexByte(line[i:], '\n')
			if k < 0 {
				return closeNone
			}
			if !charge(budget, k) {
				return closeUnread
			}
			i += k
			continue
		case c == 'c' && keywordAt(line, start, i, "case"):
			return closeUnread
		case c == '<' && strings.HasPrefix(line[i:], "<<<"):
			i += 3
			continue
		case c == '<' && strings.HasPrefix(line[i:], "<<"):
			hd, next, err := readHeredocDelim(line, i+2)
			if err != nil {
				return closeNone
			}
			if hd.quoted || isDelimStart(hd.delim) {
				pending = append(pending, hd)
			}
			if !charge(budget, next-i) {
				return closeUnread
			}
			i = next
			continue
		case c == '\n' && len(pending) > 0:
			next, _, ok := skipHeredocBodies(line, i+1, pending, false)
			if !ok {
				return closeNone
			}
			if !charge(budget, next-i) {
				return closeUnread
			}
			pending = nil
			i = next
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		}
		i++
	}
	return closeNone
}

// keywordAt reports whether line[i:] is the reserved word kw standing in
// command position of a command body that starts at start: bounded by word
// breaks, and preceded by the body's start, a command separator, or another
// reserved word (`then case …`).
func keywordAt(line string, start, i int, kw string) bool {
	if !strings.HasPrefix(line[i:], kw) {
		return false
	}
	if end := i + len(kw); end < len(line) && !isWordBreak(line[end]) {
		return false
	}
	p := i - 1
	for p >= start && (line[p] == ' ' || line[p] == '\t') {
		p--
	}
	if p < start {
		return true
	}
	switch line[p] {
	case ';', '&', '|', '(', '\n', '{', '!':
		return true
	}
	if p+1 == i {
		return false // glued to the word before it
	}
	q := p
	for q >= start && !isWordBreak(line[q]) {
		q--
	}
	return reserved[line[q+1:p+1]] || line[q+1:p+1] == "time"
}

// closingDoubleQuote returns the index of the `"` that closes a double-quoted
// string whose body starts at i, stepping over escapes, the substitutions
// inside it and each `${…}` to its own `}` (closingDolBrace), whose nested
// quotes do not close the string, or one of closeNone and closeUnread.
func closingDoubleQuote(line string, i int, budget *int) int {
	braces := true
	for i < len(line) {
		if !charge(budget, 1) {
			return closeUnread
		}
		switch {
		case line[i] == '\\':
			i += 2
			continue
		case line[i] == '"':
			return i
		case dollarThen(line, i, '(') >= 0:
			// `$\⏎(` is `$(` as bash reads it, and `$\⏎{` is `${`.
			k := closingParen(line, dollarThen(line, i, '(')+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case braces && dollarBraceAt(line, i) >= 0:
			open := dollarBraceAt(line, i)
			k := closingDolBrace(line, open+1, budget)
			if k == closeUnread {
				return k
			}
			if k >= 0 {
				i = k + 1
				continue
			}
			// As in the tokenizer's own double-quote branch: text, and no
			// later `${` in this string is scanned for.
			braces = false
			i = open + 1
			continue
		case line[i] == '`':
			k := closingBacktick(line, i+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		}
		i++
	}
	return closeNone
}

// simpleParamEnd returns the index just past a parameter expansion written
// without braces whose name begins at i, the byte after its `$`: a name
// (`$HOME`, `$branch_2`), one positional digit (`$1`; `$10` is `$1` then a
// 0), or `$@`, `$*` or `$-`, whose values are any text. It returns -1 where
// the `$` opens no such expansion. `$$`, `$!`, `$?` and `$#` print a number,
// which no flag, name or path an entry names can be, as an arithmetic
// expansion's does, and stay the text they are; `$!` can also print nothing,
// which its written spelling alone reads (addBang). A name runs on across a
// backslash-newline, which bash drops before it reads the name, so `$HO\⏎ME`
// is `$HOME` (iss-2609290419119456); paramText is the name as bash reads it.
func simpleParamEnd(line string, i int) int {
	if i >= len(line) {
		return -1
	}
	switch c := line[i]; {
	case c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
		j := i + 1
		for {
			for j < len(line) && isNameByte(line[j]) {
				j++
			}
			k := j
			for k+1 < len(line) && line[k] == '\\' && line[k+1] == '\n' {
				k += 2
			}
			if k == j || k >= len(line) || !isNameByte(line[k]) {
				return j
			}
			j = k
		}
	case (c >= '0' && c <= '9') || c == '@' || c == '*' || c == '-':
		return i + 1
	}
	return -1
}

// plainParam reports whether the unbraced parameter line[j:k] (the `$` at
// j) is a plain `$NAME` or positional `$1`: a name or a digit, not a special
// parameter, with no subscript or modifier after it, both of which zsh reads
// (`$a[@]`, `$v:h`). A `:` that no modifier letter follows is text in bash
// and zsh alike (`"$USER: "`).
func plainParam(line string, j, k int) bool {
	if name := line[j+1 : k]; !isName(name) && !allDigits(name) {
		return false
	}
	switch {
	case k >= len(line):
		return true
	case line[k] == '[':
		return false
	case line[k] == ':':
		return k+1 >= len(line) || strings.IndexByte(zshModifiers, line[k+1]) < 0
	}
	return true
}

// modifiedParam reports whether the text at k, straight after an unbraced
// parameter, is one zsh reads as part of it: a subscript (`$v[1]`) or a modifier
// (`$v:t`, `$v:s/a/b/`), so the expansion prints another text than the value.
func modifiedParam(line string, k int) bool {
	return k < len(line) && (line[k] == '[' ||
		line[k] == ':' && k+1 < len(line) && strings.IndexByte(zshModifiers, line[k+1]) >= 0)
}

// zshModifiers are the characters that, after a `:` that follows an unbraced
// parameter, zsh reads as a modifier rather than text (zshexpn(1),
// Modifiers): `$v:h`, `$v:s/a/b/`, `$v:gs/a/b/`, `$v:&`.
const zshModifiers = "aAcefFghlpPqQrstuwWx&"

// pathModifiers are the zsh modifiers that turn one word into one word: the
// head, tail, root and extension of a path, its absolute or real form, and
// its case.
const pathModifiers = "aAhtrelu"

// plainModifiers reports whether the zsh modifiers after an unbraced
// parameter that ends at k (`$PWD:h`, `$f:t:r`) are all pathModifiers, or
// none stands there: what the parameter prints stays one word or none.
func plainModifiers(line string, k int) bool {
	for k+1 < len(line) && line[k] == ':' && strings.IndexByte(zshModifiers, line[k+1]) >= 0 {
		if strings.IndexByte(pathModifiers, line[k+1]) < 0 {
			return false
		}
		k += 2
	}
	return true
}

// oneWordParam reports whether a `${…}` whose text between the braces is
// body prints, unquoted in zsh, one word or none, as a plain name does: a
// name, alone or with pathModifiers (`${PWD:h}`), with a default,
// assignment, alternative or error word of plain path characters
// (`${REPO:-.}`), or with a pattern holding no expansion removed from
// either end or replaced by such a word (`${PWD%/*}`, `${d//-/_}`). A flag,
// a subscript, a nested expansion and a word that can glob or split are
// not.
func oneWordParam(body string) bool {
	n := 0
	for n < len(body) && (body[n] == '_' || body[n] >= 'a' && body[n] <= 'z' || body[n] >= 'A' && body[n] <= 'Z' || n > 0 && body[n] >= '0' && body[n] <= '9') {
		n++
	}
	if n == 0 {
		return false
	}
	rest := body[n:]
	if rest == "" {
		return true
	}
	if rest[0] == ':' && len(rest) > 1 && strings.IndexByte(pathModifiers, rest[1]) >= 0 {
		for len(rest) > 1 && rest[0] == ':' && strings.IndexByte(pathModifiers, rest[1]) >= 0 {
			rest = rest[2:]
		}
		return rest == ""
	}
	for _, op := range []string{":-", ":=", ":+", ":?", "-", "=", "+", "?"} {
		if w, ok := strings.CutPrefix(rest, op); ok {
			return plainPathWord(w)
		}
	}
	for _, op := range []string{"%%", "##", "%", "#"} {
		if pat, ok := strings.CutPrefix(rest, op); ok {
			return !strings.ContainsAny(pat, "$`\\\"'(){}")
		}
	}
	if p, ok := strings.CutPrefix(rest, "/"); ok {
		pat, rep, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
		return !strings.ContainsAny(pat, "$`\\\"'(){}") && plainPathWord(rep)
	}
	return false
}

// plainPathWord reports whether w holds only letters, digits and the
// characters a path is written with that neither expand, glob nor split.
func plainPathWord(w string) bool {
	for i := 0; i < len(w); i++ {
		c := w[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("._/~+,:-", c) >= 0) {
			return false
		}
	}
	return true
}

// isLength reports whether the body of a `${…}` is a length, `#` and a name
// or a positional (`${#NAME}`, `${#1}`), which prints one number.
func isLength(body string) bool {
	rest, ok := strings.CutPrefix(body, "#")
	return ok && (isName(rest) || allDigits(rest))
}

// zshParamFlags are the characters zsh reads between `$` and a parameter's
// name: `=` splits its value into words, `~` expands it as a pattern and `^`
// joins it to the text beside it element by element.
const zshParamFlags = "=^~"

// zshFlaggedParamEnd is the end of a parameter written with zsh's flags
// after the `$` at i-1 (`$=V`, `$^@`, `$~V`, `$=~V`), or -1 where no flag
// stands at i or no parameter follows the flags.
func zshFlaggedParamEnd(line string, i int) int {
	j := i
	for j < len(line) && strings.IndexByte(zshParamFlags, line[j]) >= 0 {
		j++
	}
	if j == i {
		return -1
	}
	return simpleParamEnd(line, j)
}

// closingDolBrace returns the index of the `}` that closes a `${` standing
// inside double quotes, whose body starts at i, or one of closeNone and
// closeUnread. It reads the body as bash's parser does (parse_matched_pair
// with P_FIRSTCLOSE|P_DOLBRACE|P_DQUOTE): a backslash passes the next byte, a
// `"` opens a nested double-quoted string with its own substitutions and
// expansions, a `'` pairs with the next `'` (a `$'` string with escapes), a
// backtick, a `$(` and a nested `${` each end at their own close, and the
// first other `}` ends the expansion — a bare `{` opens nothing. The single
// quotes pair for the parse only: the expansion still runs the substitutions
// between them, so the caller reads that text for them (review5-guard
// finding 2).
func closingDolBrace(line string, i int, budget *int) int {
	for i < len(line) {
		if !charge(budget, 1) {
			return closeUnread
		}
		c := line[i]
		switch {
		case c == '\\':
			i += 2
			continue
		case c == '}':
			return i
		case pidQuoteAt(line, i):
			// A `'` straight after `$$` ends where the shell running it says
			// (pidQuoteAt), so the span is not read.
			return closeUnread
		case c == '\'' || dollarThen(line, i, '\'') >= 0:
			// `$\⏎'…'` is `$'…'`, `$\⏎(` is `$(` and `$\⏎{` is `${` as
			// bash reads them.
			escapes := c == '$'
			if escapes {
				i = dollarThen(line, i, '\'')
			}
			k := i + 1
			for k < len(line) && line[k] != '\'' {
				if escapes && line[k] == '\\' {
					k++
				}
				k++
			}
			if k >= len(line) {
				return closeNone
			}
			if !charge(budget, k-i) {
				return closeUnread
			}
			i = k + 1
			continue
		case c == '"':
			k := closingDoubleQuote(line, i+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case c == '`':
			k := closingBacktick(line, i+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case dollarThen(line, i, '(') >= 0:
			k := closingParen(line, dollarThen(line, i, '(')+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		case dollarBraceAt(line, i) >= 0:
			k := closingDolBrace(line, dollarBraceAt(line, i)+1, budget)
			if k < 0 {
				return k
			}
			i = k + 1
			continue
		}
		i++
	}
	return closeNone
}

// backtickText is a backtick substitution's text as bash parses it. Between
// backticks bash removes a backslash before a `$`, a backtick or a backslash
// before it reads the command, and directly inside double quotes a backslash
// before a `"` too, in one pass (review7-guard finding 1): an escaped `$( … )`
// or an escaped backtick pair there is a live substitution, in an unquoted
// here-document body as much as in a word. changed reports that a backslash
// was removed, which is when the text differs from what was written.
func backtickText(text string, inDoubleQuotes bool) (out string, changed bool) {
	tally(len(text))
	var b []byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '\\' && i+1 < len(text) {
			if n := text[i+1]; n == '$' || n == '`' || n == '\\' || (inDoubleQuotes && n == '"') {
				if b == nil {
					b = append(make([]byte, 0, len(text)), text[:i]...)
				}
				i++
				c = n
			}
		}
		if b != nil {
			b = append(b, c)
		}
	}
	if b == nil {
		return text, false
	}
	return string(b), true
}

// closingBacktick returns the index of the unescaped backtick that closes one
// whose body starts at i, or one of closeNone and closeUnread.
func closingBacktick(line string, i int, budget *int) int {
	for i < len(line) {
		if !charge(budget, 1) {
			return closeUnread
		}
		switch line[i] {
		case '\\':
			i += 2
			continue
		case '`':
			return i
		}
		i++
	}
	return closeNone
}

// parenKind names what an unclosed `(` opened, to the one precision the
// tokenizer needs: whether a `<<` inside it is an arithmetic shift.
type parenKind uint8

const (
	// parenGroup is a plain `(`: a subshell at the top level, sub-expression
	// grouping inside arithmetic. It decides nothing on its own.
	parenGroup parenKind = iota
	// parenCommandSub is the `(` of a `$( … )` — a fresh command string.
	parenCommandSub
	// parenBacktick is an open backtick: command substitution in its other
	// spelling, and its own closer.
	parenBacktick
	// parenArithmetic is one half of a `((` pair, or of a `$((` that did not
	// close as an expansion.
	parenArithmetic
	// parenArithExp is an arithmetic expansion `$(( … ))` whose close the scan
	// found (arithmeticClose): the loop steps its expression and reads only the
	// substitutions inside it.
	parenArithExp
)

// parenFrame is one unclosed grouping construct: its kind, and the offset of the
// byte that opened it — which is what lets the next `(` see that it is adjacent
// and convert the pair into an arithmetic context.
type parenFrame struct {
	kind parenKind
	pos  int
	// saved is the enclosing command a substitution suspended, resumed when
	// this frame closes; nil for a frame that suspends nothing (a subshell or
	// grouping paren, an arithmetic half).
	saved *enclosing
	// end is the offset of an arithmetic expansion's final `)`, and bare
	// records that it is the `(( … ))` command, which leaves no word.
	end  int
	bare bool
	// pipeFrom is, for a `( … )` group, where the pipeline its `(` stood in
	// began, which its `)` resumes (tokenizeAt's braceFrom); groupIn is the
	// input of the groups around it, which its `)` restores (tokenizeAt's
	// groupIn).
	pipeFrom int
	groupIn  []feed
	// array names the variable a `NAME=(` group assigns, and arrayAppend
	// records `NAME+=(`: the commands emitted inside it are its elements.
	array       string
	arrayAppend bool
	// glued is, for a pattern group glued to a word or opening one after a
	// command's name, 1 + the index in segs of the command the word is in,
	// and gluedTo what the group stands glued to (segment.gluedWhole); 0 for
	// any other frame.
	glued, gluedTo int
	// cases counts the `case` commands open in a group or a substitution,
	// and pattern records that the words read since patFrom (an index in
	// segs) are an arm's pattern, after `in` or an arm's `;;`: the `)` that
	// ends it closes no shell. patParen records a frame that is an arm's
	// own opening `(`, whose close ends the pattern of the frame around it.
	cases    int
	pattern  bool
	patFrom  int
	patParen bool
	// caseWord records that the command read last was `case WORD` with its
	// `in` still to come, on the next line.
	caseWord bool
	// broken records, for a pattern group glued to a word, a `;`, an `&`, a
	// newline or a redirection (`<`, `>`, `<<`, `<<<`, `>>`, `&>`, `>|`) read
	// inside it, where zsh ends the word: the group does not balance, and
	// what it held are commands of the shell around it.
	broken bool
}

// caseFrame reports whether f is a frame a case inside it is followed in:
// a group or a substitution, not an arithmetic half, a backtick, an array's
// elements or a pattern group glued to a word. A case at the top level needs
// none: a `)` no frame is open for ends its pattern there.
func caseFrame(f parenFrame) bool {
	return (f.kind == parenGroup || f.kind == parenCommandSub) && f.glued == 0 && f.array == ""
}

// noteCase follows the case commands of a frame through the command at k,
// whose words are toks: `case WORD in` opens one, whose pattern is read
// next (the words after in included), and `esac` closes it. A case stands
// at a command's start past the reserved words that lead to a command
// (`then case`, `! case`, `{ case`, `do case`, `else case`) and `time` with
// its options (caseLead). Its `in` may follow on the next line (`case x` then
// `in x)`), and a case whose `in` is followed by `esac` (`case x in esac`)
// opens no pattern.
func noteCase(f *parenFrame, toks []string, k int) {
	toks = toks[caseLead(toks):]
	word := f.caseWord
	f.caseWord = false
	in := -1
	switch {
	case len(toks) == 2 && toks[0] == "case":
		f.caseWord = true
		return
	case len(toks) >= 3 && toks[0] == "case":
		for i := 2; i < len(toks) && in < 0; i++ {
			if toks[i] == "in" {
				in = i
			}
		}
	case word && len(toks) > 0 && toks[0] == "in":
		in = 0
	case len(toks) > 0 && toks[0] == "esac" && f.cases > 0:
		f.cases--
		f.pattern = false
		return
	}
	if in < 0 || in+1 < len(toks) && toks[in+1] == "esac" {
		return
	}
	f.cases++
	f.pattern, f.patFrom = true, k
}

// caseLead is how many of toks lead to the command they hold: the reserved
// words before a command (`if`, `then`, `elif`, `else`, `do`, `while`,
// `until`, `{`, `!`), `time`, with the options after it (`time -p`),
// `coproc`, with the name a compound command may take after it (`coproc
// NAME case …`), zsh's `repeat N` and the `} always` that opens zsh's
// always block.
func caseLead(toks []string) int {
	i := 0
	// zsh's `{ … } always { … }` holds the try block's words before its
	// `}` in the same command (`{ : } always { case`): the command starts
	// past the last `} always`.
	for j := len(toks) - 1; j >= 1; j-- {
		if toks[j] == "always" && toks[j-1] == "}" {
			i = j + 1
			break
		}
	}
	for i < len(toks) {
		switch {
		case reserved[toks[i]]:
			i++
		case toks[i] == "coproc":
			i++
			if i+1 < len(toks) && toks[i] != "case" && (toks[i+1] == "case" || reserved[toks[i+1]]) {
				i++
			}
		case toks[i] == "repeat" && i+1 < len(toks):
			i += 2
		case toks[i] == "always", toks[i] == "}" && i+1 < len(toks) && toks[i+1] == "always":
			i++
		case toks[i] == "time":
			i++
			for i < len(toks) && strings.HasPrefix(toks[i], "-") && toks[i] != "--" {
				i++
			}
			if i < len(toks) && toks[i] == "--" {
				i++
			}
		default:
			return i
		}
	}
	return i
}

// groupOpen is what a `{ … }` group's opening word records for its `}` to
// resume: the pipeline it stood in, and the input of the groups around it
// (tokenizeAt's braceFrom and groupIn).
type groupOpen struct {
	pipeFrom int
	in       []feed
}

// enclosing is the state of a command suspended by a substitution opening
// inside it: its tokens so far, the word in progress, and the chain it belongs
// to, which a newline inside the substitution must not change.
type enclosing struct {
	toks     []string
	globs    []bool
	lits     map[int]wordLiteral
	vars     map[int]string
	curVar   bool
	curSub   bool
	curSplit bool
	curMany  bool
	curOther bool
	spells   map[int][]string
	curVarAt []varSite
	splits   map[int]bool
	// fieldSplits is the enclosing command's segment.fieldSplit so far.
	fieldSplits map[int]bool
	manySplits  map[int]bool
	nameSplits  map[int]bool
	leads       map[int]bool
	leadFrom    map[int]leadSource
	transforms  map[int]bool
	keywords    map[int]bool
	cur         []byte
	curMask     []byte
	hasCur      bool
	curQuoted   bool
	curGlob     bool
	curBrace    bool
	braceGroup  bool
	chain       int
	// procSub records that the substitution is a process substitution, which
	// leaves one /dev/fd operand in the word it sat in.
	procSub bool
	// inTest is the enclosing command's record of an open `[[ … ]]` test
	// (tokenizeAt).
	inTest bool
	// curStdin and pipeNext are the enclosing command's own standard-input
	// record (tokenizeAt), suspended with the rest of it.
	curStdin bool
	pipeNext bool
	curDocs  []int
	// pieces is the enclosing word's fixed outputs so far (tokenizeAt).
	pieces []litPiece
	// feeds, curFeeds and pipeFrom are the enclosing command's own records of
	// where its words and its input come from (tokenizeAt); segStart is where,
	// in the output, the substitution's own commands begin.
	feeds    map[int][]feed
	curFeeds []feed
	pipeFrom int
	segStart int
	// braceFrom is the enclosing command string's open `{ … }` groups, and
	// groupIn what was piped into the groups open around it.
	braceFrom []groupOpen
	groupIn   []feed
	// docFloor is the enclosing command string's own docFloor: the
	// documents pending where the substitution opened stand before the one
	// the substitution sets, and wait for the line after it closes.
	docFloor int
	// redirs and andNext are the enclosing command's redirections so far and
	// the list operator before it (tokenizeAt).
	redirs  []redirect
	andNext bool
	// gluedHead, gluedTo and gluedJoin are the enclosing command's own
	// record of a pattern group's `)` before it (tokenizeAt).
	gluedHead, gluedTo int
	gluedJoin          bool
}

// procSubOperand is the word a process substitution leaves in the enclosing
// command: the /dev/fd path bash hands it (the descriptor number varies; the
// shape does not). It is an operand, never a flag, so an entry's flag scan
// passes over it and its operand positions stay where the shell puts them.
const procSubOperand = "/dev/fd/63"

// globsOrNil returns the per-token glob record, or nil when no token in it is
// globbed — the common case, kept allocation-free for the matcher's compares.
func globsOrNil(globs []bool) []bool {
	for _, g := range globs {
		if g {
			return globs
		}
	}
	return nil
}

const (
	// braceEntryID is the reserved id an unexpandable brace group is reported
	// under. Like syntheticEntryID it names a verdict the Pattern language
	// cannot express — "this word is not the word that will run" — so no
	// registry entry may claim it and it must never index Registry.Entries.
	braceEntryID = "brace-expansion-unexpanded"

	familyBrace = "brace expansion"

	// heredocEntryID is the reserved id an unterminated here-document is
	// reported under: another verdict the Pattern language cannot express ("the
	// rest of this input may be commands or may be a document"), so no registry
	// entry may claim it and it must never index Registry.Entries.
	heredocEntryID = "heredoc-unterminated"

	familyHeredoc = "here-document"

	// substitutionEntryID is the reserved id a command substitution the guard
	// stopped reading is reported under: one nested inside double quotes past
	// maxQuotedSubstitutionDepth, or one whose text does not tokenize. Its
	// command runs all the same, so the verdict is another the Pattern language
	// cannot express, and no registry entry may claim the id.
	substitutionEntryID = "substitution-unread"

	familySubstitution = "command substitution"

	// braceScanBudget bounds the TOTAL look-ahead braceExpansionAt may spend
	// across one tokenize call. The scan reads forward from every structural
	// `{`, so a word made of nothing but `{` re-reads the same tail once per
	// byte: a megabyte of them — well inside the guard's own stdin cap — took
	// minutes, which is a hang on the PreToolUse path reachable by any command
	// an agent can be asked to run. The budget is generous next to any real
	// command and small next to that, and exhausting it is fail-closed.
	braceScanBudget = 1 << 16
)

// braceExpansionBlockSignal is the fail-closed verdict for a command carrying an
// unquoted brace group the guard did not expand — one past the expansion cap.
// It is a BLOCK rather than a warn because the group can carry any flag at all
// — `{--force,}` expands to argv a Tier-1 blocker names — and an unexpanded
// group is one the guard has not read.
func braceExpansionBlockSignal() payloadSignal {
	return payloadSignal{
		id:      braceEntryID,
		verdict: VerdictBlock,
		family:  familyBrace,
		reason: "This command carries an unquoted brace group that expands into more words than the guard reads " +
			"(its cap is " + strconv.Itoa(braceMaxWords) + " words per command line), so the arguments that would be passed are ones it has not checked.",
		successor: "Split the command so each part expands to fewer words, spell the words out, or quote the braces if they are meant literally, " +
			"so the guard checks the command that actually runs.",
	}
}

// braceExpansionAt reports whether the `{` at line[i] — reached as a structural,
// unquoted byte, so quoted spellings never arrive here — opens a brace group
// bash would EXPAND into several words, rather than an ordinary literal brace.
// Three things separate the two, and each is a shape bash itself does not
// expand:
//
//   - `${…}` is parameter expansion. bash's own brace scanner skips it on
//     exactly this test — the RAW byte before the brace — so `echo ${HOME}` and
//     `${x:-a,b}` are untouched. The raw line is read rather than the decoded
//     word so a QUOTED dollar (`'$'{a,b}`, which bash does expand) cannot buy
//     the exemption.
//   - A group needs an alternative: a comma, or a `..` range. `{a}`, a lone
//     `{`, and `awk {print}` are literals in bash and stay literals here.
//   - A group lives inside ONE word. An unquoted space or operator ends the
//     word, so the reserved-word group command `{ git push --force; }` is not a
//     brace group — its inner command still reaches command position, where the
//     blocker for it already fires.
//
// Everything else is read fail-closed. Nested groups count (`{{a,b}}` expands,
// though the comma is not at the outer group's own level), and an alternative
// found inside quotes still counts — a comma the scan cannot rule out is one it
// must assume bash will act on.
func braceExpansionAt(line string, i int, budget *int) (group, exhausted bool) {
	// `${…}` is parameter expansion — unless the `$` is ITSELF escaped, which
	// makes it a literal dollar and leaves the brace group behind it live:
	// bash expands `\${a,b}` to `$a $b`. So the exemption needs the raw
	// preceding byte to be a `$` that is not escaped.
	if i > 0 && line[i-1] == '$' && !escapedAt(line, i-1) {
		return false, false
	}
	// The look-ahead is capped by the shared budget rather than by the line, so
	// the total scanning across one tokenize call is linear however many `{`
	// bytes the line holds.
	end, truncated := len(line), false
	if *budget < end-i {
		end, truncated = i+*budget, true
	}
	j := i
	defer func() { *budget -= j - i; tally(j - i) }()

	depth, expands := 0, false
	for j < end {
		switch c := line[j]; {
		case c == '\\':
			j += 2
		case c == '\'' || c == '"':
			// Scan the quoted run for structure only: its bytes cannot close the
			// group, but an alternative inside it is still counted.
			for j++; j < end && line[j] != c; j++ {
				if line[j] == ',' || (line[j] == '.' && j+1 < end && line[j+1] == '.') {
					expands = true
				}
				if c == '"' && line[j] == '\\' {
					j++
				}
			}
			j++
		case c == '`', (c == '<' || c == '>') && j+1 < end && line[j+1] == '(',
			c == '$' && dollarThen(line[:end], j, '(') >= 0:
			// A command or process substitution does NOT end the word — bash
			// brace-expands straight through one, so `{--force,$(true)}` and its
			// backtick twin both expand to `--force` argv. Treating the paren or
			// the backtick as a word terminator (the plain `(`/`)` case below)
			// read "no group" exactly where bash reads one, which left the
			// mutate-the-flag bypass open under a variant of itself.
			var alt bool
			j, alt = skipSubstitution(line, j, end)
			expands = expands || alt
		case c == '{':
			depth++
			j++
		case c == '}':
			// A `}` ends the group only once a separator has been seen at this
			// level. bash does not stop at the first one either: it keeps
			// looking, so `{msg},--no-verify}` is a real group whose
			// alternatives are `msg}` and `--no-verify` (checked against bash
			// 5.3). Stopping at that inner brace read the whole word as inert
			// text and reopened the very bypass this scan closes, four
			// characters wider — and in a form that runs cleanly, since `-m`
			// swallows the junk alternative as the commit message. An
			// unseparated `}` is therefore an ordinary byte inside a group that
			// is still open, which is exactly how bash reads it.
			switch {
			case depth > 1:
				depth--
			case expands:
				return true, false
			}
			j++
		case c == ',':
			expands = true
			j++
		case c == '.' && j+1 < end && line[j+1] == '.':
			expands = true
			j += 2
		case c == ' ' || c == '\t' || c == '\n' || c == ';' ||
			c == '&' || c == '|' || c == '(' || c == ')':
			return false, false
		default:
			j++
		}
	}
	// Running out of line means no closing brace, which bash leaves unexpanded.
	// Running out of BUDGET means the scan no longer knows, and a guard that
	// cannot tell a group from a literal refuses the segment.
	return truncated, truncated
}

// isWordBreak reports whether a byte ends the word before it, so the byte
// after it begins a new word.
func isWordBreak(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', ';', '&', '|', '(', ')', '<', '>':
		return true
	}
	return false
}

// allAssignments reports whether every token so far is a NAME=VALUE prefix, so
// the next assignment-shaped word is still in assignment position.
func allAssignments(toks []string) bool {
	for _, t := range toks {
		if !isAssignment(t) {
			return false
		}
	}
	return true
}

// escapedAt reports whether the byte at p is preceded by an odd number of
// backslashes, which is what makes it escaped rather than structural.
func escapedAt(line string, p int) bool {
	n := 0
	for p--; p >= 0 && line[p] == '\\'; p-- {
		n++
	}
	return n%2 == 1
}

// skipSubstitution scans the substitution beginning at line[j] — a backtick
// pair, or a `$(`/`<(`/`>(` group — and returns the index just past it together
// with whether it held a brace ALTERNATIVE. It is deliberately structural only:
// what the substitution would produce is unknowable here, so a comma or a `..`
// inside one is counted rather than reasoned about, the same fail-closed reading
// the quoted-run branch takes. An unterminated substitution consumes to end.
func skipSubstitution(line string, j, end int) (next int, alt bool) {
	mark := func(k int) {
		if line[k] == ',' || (line[k] == '.' && k+1 < end && line[k+1] == '.') {
			alt = true
		}
	}
	if line[j] == '`' {
		for j++; j < end && line[j] != '`'; j++ {
			mark(j)
		}
		return j + 1, alt
	}
	depth := 0
	for j++; j < end; j++ { // j++ steps over the `$`/`<`/`>` introducer
		switch line[j] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return j + 1, alt
			}
		default:
			mark(j)
		}
	}
	return end, alt
}

// docRun is the run of commands an unquoted here-document's body ran, and
// the index of the command that opened the document (its owner).
type docRun struct {
	owner int
	run   feed
}

// handOnDocs hands each here-document body in docs to the commands of segs
// after its owner that read the owner's output: one whose pipe, or whose
// inherited input (a pipe into its group, into the command a substitution
// sits in), is a run of list holding the owner. `cat <<EOF | xargs kill` over
// `$(pgrep make)` is then the here-string twin `cat <<< "$(pgrep make)" |
// xargs kill` (review-drainG3 finding 2). Every command the owner's output
// reaches is handed the bodies of the owners in that run as one feed,
// spanning the first body to the last: the bodies were read in document
// order, one after the other, so for owners in document order that span is
// exactly theirs. Owners out of document order (a document opened inside a
// substitution, whose command is emitted first) widen it to every body read
// here, the fail-closed side. Each command is read once, and each of its
// runs asks two binary searches, so the cost is the line's, not owners
// times commands.
func handOnDocs(segs []segment, list *segList, docs []docRun) {
	if len(docs) == 0 {
		return
	}
	ordered := true
	for k := 1; k < len(docs); k++ {
		if docs[k].owner < docs[k-1].owner {
			ordered = false
			break
		}
	}
	if !ordered {
		sort.SliceStable(docs, func(a, b int) bool { return docs[a].owner < docs[b].owner })
	}
	all := feed{list: list, lo: docs[0].run.lo, hi: docs[0].run.hi}
	for _, d := range docs {
		all.lo, all.hi = min(all.lo, d.run.lo), max(all.hi, d.run.hi)
	}
	// span returns the bodies of the owners in [lo, hi), and whether any is.
	span := func(lo, hi int) (feed, bool) {
		a := sort.Search(len(docs), func(k int) bool { return docs[k].owner >= lo })
		b := sort.Search(len(docs), func(k int) bool { return docs[k].owner >= hi })
		if a >= b {
			return feed{}, false
		}
		if !ordered {
			return all, true
		}
		return feed{list: list, lo: docs[a].run.lo, hi: docs[b-1].run.hi}, true
	}
	for p := docs[0].owner + 1; p < len(segs); p++ {
		tally(1)
		s := &segs[p]
		var got feed
		add := func(w feed) {
			if w.list != list {
				return
			}
			f, ok := span(w.lo, min(w.hi, p))
			if !ok {
				return
			}
			if got.list == nil {
				got = f
				return
			}
			got.lo, got.hi = min(got.lo, f.lo), max(got.hi, f.hi)
		}
		add(s.piped)
		for _, w := range s.stdinIn {
			add(w)
		}
		if got.list != nil {
			s.stdinIn = append(append([]feed(nil), s.stdinIn...), got)
		}
	}
}

// decodeAnsiCQuote decodes a bash ANSI-C `$'...'` body that begins at start (the
// byte just after the opening quote) and returns the decoded bytes together with
// the index just past the closing quote. bash reads the string in two steps,
// and so does this: it finds the closing quote first, stepping every backslash
// together with the byte after it — so `\'` does not end the string, and no
// escape can consume the quote that does — and only then decodes the body it
// found. The common escapes are resolved so an encoded spelling of a hazard
// (`$'\x2d\x2dforce'`) tokenises to the same bytes bash would hand the child
// (`--force`). Decoding inside the found body is what closes `$'\c'`: a `\c`
// with nothing after it is left as it is written, never handed the quote
// (review4-guard finding 2).
//
// bash ends the string at the first byte an escape decodes to NUL (`\x00`,
// `\0`, `\u0000`, `\c@`, …): what follows up to the closing quote is read and
// dropped, so `$'\x00'git` is `git`. The guard reads it the same way, and that
// is also what keeps unknownMark unforgeable (unknown.go): no decoded byte is
// ever a NUL. zsh keeps the NUL in the word instead, so the two shells hand on
// different words, and the tokenizer refuses the string under
// ansiCNulEntryID (hostunreadable.go).
//
// forged lists the offsets in the decoded bytes of each varMark an escape
// decoded (`$'\x01'`, `\001`, `\cA`, `\u0001`): the byte bash hands on, which
// the tokenizer keeps as text, so no escape puts a variable's mark into a
// word either. A varMark written raw in the body is the payload spelling's
// (payloadView) and is read as one.
//
// The kind it returns is what bash and zsh may read differently in the
// body: an escape off the list of ansiCEscapeAlike that bash read before it
// ended the string (ansiCControl), which the tokenizer refuses under
// ansiCControlEntryID, else an escape that decoded a NUL, where bash ended it
// (ansiCNul), else ansiCPlain. A `\c` escape is ansiCControl even where bash decodes it to a
// NUL (`\c@`), since zsh never does (dcn-2612100008022246). Any other escape
// off the list that decodes a NUL (`\u0`, `\U00000000`) is ansiCNul, whose
// rewrite, the word without the escape, fits it.
func decodeAnsiCQuote(line string, start int) ([]byte, []int, int, ansiCKind, error) {
	end := -1
	for i := start; i < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		if line[i] == '\'' {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, nil, 0, ansiCPlain, fmt.Errorf("%w: unterminated $'' quote", ErrUnparsableCommand)
	}
	body := line[start:end]
	var out []byte
	var forged []int
	kind := ansiCPlain
	for i := 0; i < len(body); {
		if body[i] != '\\' {
			out = append(out, body[i])
			i++
			continue
		}
		if i+1 >= len(body) {
			// A backslash that ends the body is on no shell's list. The scan
			// above steps a backslash with the quote after it, so no body
			// found there ends in one; this keeps the refusal if one did.
			if kind == ansiCPlain {
				kind = ansiCControl
			}
			out = append(out, body[i])
			i++
			continue
		}
		alike := ansiCEscapeAlike(body, i+1)
		if !alike && body[i+1] == 'c' && kind == ansiCPlain {
			kind = ansiCControl
		}
		decoded, next := decodeAnsiCEscape(body, i+1)
		if nul := bytes.IndexByte(decoded, 0); nul >= 0 {
			if kind == ansiCPlain {
				kind = ansiCNul
			}
			return append(out, decoded[:nul]...), forged, end + 1, kind, nil
		}
		if !alike && kind == ansiCPlain {
			kind = ansiCControl
		}
		if string(decoded) != body[i:next] {
			for k, b := range decoded {
				if b == varMark {
					forged = append(forged, len(out)+k)
				}
			}
		}
		out = append(out, decoded...)
		i = next
	}
	return out, forged, end + 1, kind, nil
}

// ansiCEscapeAlike reports whether the escape in body whose backslash is at
// p-1 is one bash 5.3, bash 3.2 and zsh 5.9 all decode to the same bytes in
// every locale (dcn-2612111827590586, corrected by dcn-2612111956572203):
// `\a \b \e \E \f \n \r \t \v`, `\\`, `\'`, `\"` and `\?`; and an octal
// escape, or `\x` and one or two hex digits, whose value is below 0x80.
// Whether the value is a NUL is the caller's to tell from the decoded bytes.
// Every other escape is off the list: an unknown letter or mark (`\-`,
// `\/`), which zsh decodes to the character and bash keeps with its
// backslash; `\x` without a hex digit (`\x{2d}`), which zsh decodes to a NUL
// and bash keeps or reads in braces; every `\u` and `\U`, which bash 3.2
// keeps as text; a value of 0x80 or more, a raw byte whose reading depends
// on the locale; and `\c`, `\C` and `\M`, which bash and zsh decode apart.
func ansiCEscapeAlike(body string, p int) bool {
	switch c := body[p]; c {
	case 'a', 'b', 'e', 'E', 'f', 'n', 'r', 't', 'v', '\\', '\'', '"', '?':
		return true
	case '0', '1', '2', '3', '4', '5', '6', '7':
		decoded, _ := decodeAnsiCEscape(body, p)
		return decoded[0] < 0x80
	case 'x':
		if p+1 >= len(body) || !isHexDigit(body[p+1]) {
			return false
		}
		decoded, _ := decodeAnsiCEscape(body, p)
		return decoded[0] < 0x80
	default:
		return false
	}
}

// decodeAnsiCEscape resolves one ANSI-C escape whose leading backslash has
// already been consumed; p indexes the character after the backslash. It returns
// the decoded bytes and the index just past the escape. An unrecognised escape
// keeps the backslash and the character, matching bash.
func decodeAnsiCEscape(line string, p int) ([]byte, int) {
	switch c := line[p]; c {
	case 'n':
		return []byte{'\n'}, p + 1
	case 't':
		return []byte{'\t'}, p + 1
	case 'r':
		return []byte{'\r'}, p + 1
	case 'a':
		return []byte{'\a'}, p + 1
	case 'b':
		return []byte{'\b'}, p + 1
	case 'f':
		return []byte{'\f'}, p + 1
	case 'v':
		return []byte{'\v'}, p + 1
	case 'e', 'E':
		return []byte{0x1b}, p + 1
	case '\\', '\'', '"', '?':
		return []byte{c}, p + 1
	case 'x':
		val, n := 0, 0
		for j := p + 1; j < len(line) && n < 2 && isHexDigit(line[j]); j++ {
			val = val*16 + hexValue(line[j])
			n++
		}
		if n == 0 {
			return []byte{c}, p + 1
		}
		return []byte{byte(val)}, p + 1 + n
	case '0', '1', '2', '3', '4', '5', '6', '7':
		val, n := 0, 0
		for j := p; j < len(line) && n < 3 && line[j] >= '0' && line[j] <= '7'; j++ {
			val = val*8 + int(line[j]-'0')
			n++
		}
		return []byte{byte(val)}, p + n
	case 'u', 'U':
		// bash \uHHHH (up to 4 hex) and \UHHHHHHHH (up to 8 hex): a Unicode code
		// point, UTF-8 encoded. Without these an ASCII hazard spelled as
		// `$'--force'` decoded to --force in the shell but not here, so a
		// Tier-1 blocker missed on the same bytes the \x and octal forms already
		// close.
		width := 4
		if c == 'U' {
			width = 8
		}
		val, n := 0, 0
		for j := p + 1; j < len(line) && n < width && isHexDigit(line[j]); j++ {
			val = val*16 + hexValue(line[j])
			n++
		}
		if n == 0 {
			return []byte{c}, p + 1
		}
		r := rune(val)
		if !utf8.ValidRune(r) {
			r = utf8.RuneError
		}
		return utf8.AppendRune(nil, r), p + 1 + n
	case 'c':
		// bash \cX: the control character for X (X uppercased with bit 6
		// cleared; `?` is DEL). line is the string's body, which the caller
		// found before decoding it, so a `\c` at its end is left literal and
		// can never take the closing quote: bash 5.3 keeps it as the two
		// bytes `\c`. A backslash after `\c` is X, and takes the backslash
		// after it too when there is one: `\c\\` is control-backslash, as
		// bash decodes it.
		if p+1 >= len(line) {
			return []byte{'\\', c}, p + 1
		}
		x, next := line[p+1], p+2
		if x == '\\' && next < len(line) && line[next] == '\\' {
			next++
		}
		if x == '?' {
			return []byte{0x7f}, next
		}
		if x >= 'a' && x <= 'z' {
			x -= 'a' - 'A'
		}
		return []byte{x & 0x1f}, next
	default:
		return []byte{'\\', c}, p + 1
	}
}

// isHexDigit reports whether b is an ASCII hexadecimal digit.
func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// hexValue returns the value of an ASCII hexadecimal digit; the caller guarantees
// isHexDigit(b).
func hexValue(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	default:
		return int(b-'A') + 10
	}
}

// isAllDigits reports whether b is a non-empty run of ASCII digits — the shape
// of a file-descriptor prefix on a redirection (`2>`, `1>&2`).
func isAllDigits(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// heredoc is one pending here-document: the delimiter word that ends its body,
// and whether the `<<-` form allows the delimiter line to be tab-indented.
type heredoc struct {
	delim     string
	stripTabs bool
	// quoted records that the delimiter word carried quotes or a backslash
	// (`<<'EOF'`, `<<"EOF"`, `<<\EOF`, `<<E\OF`), which makes it a delimiter
	// beyond doubt however exotic it looks (`<<'---'`), and keeps the body
	// literal: bash expands only a body whose delimiter is wholly unquoted.
	quoted bool
}

// isDelimStart reports whether a word can begin an unquoted here-document
// delimiter. bash accepts a WORD there, not an identifier: `cat <<20` reads a
// document ended by a line saying 20, `cat <<$D` reads one ended by whatever
// $D expands to, and `let mask=1<<20` is a here-document too — the shell
// tokenises the redirection before the `let` builtin ever sees an arithmetic
// expression. Restricting the set to letters and `_` therefore sent those to
// the shift branch, where the DOCUMENT was tokenised as commands: one
// apostrophe in the body became ErrUnparsableCommand, which the pre-tool-use
// hook maps to fail-OPEN, and any hazard below it ran unguarded.
//
// The set is the conservative superset of what a delimiter word ordinarily
// starts with — a letter, a digit, `_`, or a `$`-led word. bash accepts more
// (`<<!`, `<</tmp/x`); those stay out, because a `<<` reached in an arithmetic
// context this tokenizer does not model would otherwise swallow the rest of
// the input on the strength of an operator. What actually separates a shift
// from a document is the ENCLOSING context (inArithmetic), which is checked
// before this; the unmodelled contexts that remain — bash's deprecated
// `$[ … ]` — are a named residual, not a discriminator this word test can fix.
func isDelimStart(delim string) bool {
	if delim == "" {
		return false
	}
	c := delim[0]
	return c == '_' || c == '$' ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// readHeredocDelim reads the delimiter word after a `<<` at pos, honouring the
// `<<-` variant and any quoting of the word itself (`<<'EOF'`, `<<"EOF"`), and
// returns the position just past it.
func readHeredocDelim(line string, pos int) (heredoc, int, error) {
	hd := heredoc{}
	if pos < len(line) && line[pos] == '-' {
		hd.stripTabs = true
		pos++
	}
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	var w []byte
	for pos < len(line) {
		c := line[pos]
		switch c {
		case '\'', '"':
			j := pos + 1
			for j < len(line) && line[j] != c {
				j++
			}
			if j >= len(line) {
				return heredoc{}, 0, fmt.Errorf("%w: unterminated quote in heredoc delimiter", ErrUnparsableCommand)
			}
			w = append(w, line[pos+1:j]...)
			hd.quoted = true
			pos = j + 1
			continue
		case '\\':
			if pos+1 >= len(line) {
				// The twin of tokenize's own trailing-backslash site: dropped,
				// as bash 3.2 reads it, never an error the hook fails open on.
				hd.delim = string(w)
				return hd, pos + 1, nil
			}
			w = append(w, line[pos+1])
			hd.quoted = true
			pos += 2
			continue
		case ' ', '\t', '\n', ';', '&', '|', '(', ')', '<', '>':
			hd.delim = string(w)
			return hd, pos, nil
		}
		w = append(w, c)
		pos++
	}
	hd.delim = string(w)
	return hd, pos, nil
}

// markHeredocUnterminated flags the command that opened an unterminated
// here-document: the last segment emitted, or — for a line that holds the
// redirection and nothing else — an empty segment carrying only the flag, so
// the verdict is raised even when there is no command to hang it on.
func markHeredocUnterminated(segs *[]segment, chain int) {
	if n := len(*segs); n > 0 {
		(*segs)[n-1].heredocUnterminated = true
		return
	}
	*segs = append(*segs, segment{chain: chain, heredocUnterminated: true})
}

// substitutionBlockSignal is the fail-closed verdict for a command substitution
// the tokenizer did not read. It is a BLOCK rather than a warn because the
// substitution's command runs before the command around it, whatever it is,
// and the guard has not seen it.
func substitutionBlockSignal() payloadSignal {
	return payloadSignal{
		id:      substitutionEntryID,
		verdict: VerdictBlock,
		family:  familySubstitution,
		reason: "This command nests command substitutions inside double quotes deeper than the guard reads (" +
			strconv.Itoa(maxQuotedSubstitutionDepth) + " levels), or carries one whose text it cannot split — " +
			"a case command inside one, or more nesting than its scan budget covers — " +
			"so a command that runs first is one it has not checked.",
		successor: "Run the inner command on its own and keep its output in a variable, " +
			"so each command the shell runs is one the guard checks.",
	}
}

// heredocBlockSignal is the fail-closed verdict for a here-document whose
// delimiter line never came. It is a BLOCK rather than a warn because the
// tokenizer has just read everything after the redirection as data: if the
// `<<` was a misclassified shift or a typo, the "document" is commands the guard
// did not check, and it has no way to tell the two apart.
func heredocBlockSignal() payloadSignal {
	return payloadSignal{
		id:      heredocEntryID,
		verdict: VerdictBlock,
		family:  familyHeredoc,
		reason: "This command opens a here-document whose delimiter line never comes, so the shell would take the rest of the input as the document — " +
			"and the guard cannot tell whether that rest is a document or commands it did not check.",
		successor: "Terminate the here-document with its delimiter on a line of its own, or quote a `<<` that is not one, " +
			"so the guard checks the command that actually runs.",
	}
}

// skipHeredocBodies consumes the body of every pending here-document, starting
// at pos (the first byte after the newline that ended the command line), and
// returns the position just past the last body, together with — when collect
// is set — the text of each body the shell EXPANDS, one whose delimiter is
// unquoted, with a `<<-` body's leading tabs stripped as bash strips them, one
// entry per document read, in pending's order (empty for a quoted one). A
// closing scan, which only steps over a body, does not collect. The last
// return is false if
// any body never finds its terminating delimiter line before the input ends —
// which is either a genuinely truncated heredoc, or a `<<` that isDelimStart
// mistook for one (an identifier-operand arithmetic shift, `$((1<<shift))`,
// reads as a delimiter word). Either way, silently consuming the remainder of
// the line as unchecked "body" text would swallow real commands with no
// signal; the caller flags the opening command so Check fails CLOSED on it,
// never an error, which the hook would turn into a fail-open.
//
// A body line is the LOGICAL line bash compares with the delimiter. In a body
// whose delimiter is unquoted, bash reads each line with its backslash-newline
// splice on (read_secondary_line with remove_quoted_newline): a physical line
// ending in an ODD number of backslashes loses its last backslash and the
// newline, and joins the next physical line before the compare, so `x\` then
// `EOF` is the one body line `xEOF` and the body goes on (review5-guard
// finding 1). An even count ends in an escaped backslash and joins nothing,
// and a quoted delimiter's body is literal, so it never joins. The joined text
// is also what bash expands, which rebuilds a `$\`-newline-`(` into `$(`. A
// `<<-` body loses the leading tabs of the logical line only, as bash strips
// them after the join. Ending the body at the first physical line instead was
// not an over-read: what followed was read as COMMAND text, where a quote or a
// `#` hid a substitution the body runs, and that is an under-read.
func skipHeredocBodies(line string, pos int, pending []heredoc, collect bool) (int, []string, bool) {
	var expanded []string
	for _, hd := range pending {
		next, body, found := readHeredocBody(line, pos, hd, collect && !hd.quoted)
		pos = next
		if !found {
			return pos, expanded, false
		}
		expanded = append(expanded, body)
	}
	return pos, expanded, true
}

// readHeredocBody reads one here-document's body from pos by logical line (see
// skipHeredocBodies) and returns the position just past its delimiter line,
// the body's text when collect is set — each logical line with a `<<-` body's
// leading tabs stripped, and a newline after it — and whether the delimiter
// line came.
func readHeredocBody(line string, pos int, hd heredoc, collect bool) (int, string, bool) {
	var body strings.Builder
	var joined []byte
	for pos < len(line) {
		text, spliced := "", false
		joined = joined[:0]
		for {
			end := pos
			for end < len(line) && line[end] != '\n' {
				end++
			}
			physical := line[pos:end]
			more := end < len(line)
			if more {
				pos = end + 1
			} else {
				pos = end
			}
			if !hd.quoted && more && oddTrailingBackslashes(physical) {
				joined = append(joined, physical[:len(physical)-1]...)
				spliced = true
				continue
			}
			if spliced {
				joined = append(joined, physical...)
				text = string(joined)
			} else {
				text = physical
			}
			break
		}
		if hd.stripTabs {
			text = strings.TrimLeft(text, "\t")
		}
		if text == hd.delim {
			return pos, body.String(), true
		}
		if collect {
			body.WriteString(text)
			body.WriteByte('\n')
		}
	}
	return pos, body.String(), false
}

// substitutionOutput is literalHeredocOutput for a command substitution in
// either spelling. Between backticks bash reads a backslash before it reads
// the command, so a backtick text holding one is not read at all: without one
// the command is the text as written.
func substitutionOutput(text string, backtick bool) (string, bool) {
	if backtick && strings.IndexByte(text, '\\') >= 0 {
		return "", false
	}
	return literalHeredocOutput(text)
}

// literalHeredocOutput reports whether the text of a command substitution is
// `cat` reading one here-document and nothing else — `cat <<'EOF'`, a newline,
// the body, the delimiter line, and only blank space after it — whose body the
// shell does not change: a quoted delimiter's, or an unquoted one's holding no
// `$`, backtick or backslash. What such a substitution prints is then fixed:
// the body with its trailing newlines removed, as bash removes them
// (review5-guard finding 3). It is how `sh -c "$(cat <<'EOF' … EOF)"` hands the
// shell a string written out in full.
func literalHeredocOutput(text string) (string, bool) {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t' || text[i] == '\n') {
		i++
	}
	if !strings.HasPrefix(text[i:], "cat") {
		return "", false
	}
	i += len("cat")
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	if !strings.HasPrefix(text[i:], "<<") || strings.HasPrefix(text[i:], "<<<") {
		return "", false
	}
	hd, next, err := readHeredocDelim(text, i+2)
	if err != nil || (!hd.quoted && !isDelimStart(hd.delim)) {
		return "", false
	}
	for next < len(text) && (text[next] == ' ' || text[next] == '\t') {
		next++
	}
	if next >= len(text) || text[next] != '\n' {
		return "", false
	}
	// The count is what the body scan reads — up to its delimiter line, or to
	// the end when none comes — not the rest of the text: an unquoted
	// substitution is offered here with every byte after its document in it,
	// the next substitution's among them, and counting those would count a
	// nesting's bytes once per level (review6-guard finding 1).
	start := next + 1
	end, body, found := readHeredocBody(text, start, hd, true)
	tally(end - next)
	if !found {
		return "", false
	}
	if !hd.quoted && strings.ContainsAny(text[start:end], "$`\\") {
		return "", false
	}
	for k := end; k < len(text); k++ {
		if c := text[k]; c != ' ' && c != '\t' && c != '\n' {
			return "", false
		}
	}
	return strings.TrimRight(body, "\n"), true
}

// qualifierExpansion is what a glob qualifier list holds that zsh expands
// before it reads the qualifiers (zshQualifierCode).
type qualifierExpansion int

const (
	// qualifierFixed: no expansion; the list is the line's text.
	qualifierFixed qualifierExpansion = iota
	// qualifierPositional: only positional or special parameters (`$1`,
	// `${2}`, `$@`, `$*`, `$0`, `$#`, `$?`, `$$`, `$!`), whose values the
	// text sets only through `set`, a function's call or a shell's
	// arguments.
	qualifierPositional
	// qualifierUnfixed: any other expansion, a variable's value or a
	// substitution's output.
	qualifierUnfixed
)

// expansionAt is the kind of expansion the `$`, backquote or mark at
// line[i] opens: a positional or special parameter, a lone `$` that
// expands nothing, or any other.
func expansionAt(line string, i int) qualifierExpansion {
	if line[i] != '$' {
		return qualifierUnfixed
	}
	if i+1 >= len(line) {
		return qualifierFixed
	}
	special := func(name string) bool {
		if name == "" {
			return false
		}
		if strings.Trim(name, "0123456789") == "" {
			return true
		}
		return len(name) == 1 && strings.Contains("@*#?$!", name)
	}
	switch c := line[i+1]; {
	case c == ' ' || c == '\t' || c == ')' || c == '"':
		return qualifierFixed
	case c >= '0' && c <= '9' || strings.IndexByte("@*#?$!", c) >= 0:
		return qualifierPositional
	case c == '{':
		if end := strings.IndexByte(line[i+2:], '}'); end >= 0 && special(line[i+2:i+2+end]) {
			return qualifierPositional
		}
	}
	return qualifierUnfixed
}

// oddTrailingBackslashes reports whether text ends in an odd number of
// backslashes: its last backslash is unescaped, so before a newline it is a
// line continuation.
func oddTrailingBackslashes(text string) bool {
	n := 0
	for i := len(text) - 1; i >= 0 && text[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

// zshQualifierCode is the shell code the zsh glob qualifiers opening at
// line[open] run: each `e` qualifier's string, delimited by the character
// after the e (`e:…:`, `e|…|`, or a bracket pair, `e{…}`, `e[…]`, `e(…)`,
// `e<…>`), and each `+name` qualifier's name, which zsh runs as a command, as
// `o` and `O` read their `e` and `+` sort keys. The qualifiers are read after
// quote removal, as zsh reads them once the word is split. `(#q…)` is read
// the same way; a list of modifiers (from a `:`) or a list that does not
// close on its line runs no code here. The other qualifiers that take an
// argument (`u`, `g`, `f`, `P`, a size, a time or a count, `[…]`) are stepped
// over, so their argument is not read as a qualifier.
//
// expands is the expansions the list holds, which zsh performs before it
// reads the qualifiers: a `$` or a backquote, unquoted or inside double
// quotes and not escaped, or, in a string a shell is handed, the mark of a
// value the enclosing shell already put there (varMark, unknownMark).
func zshQualifierCode(line string, open int) (code []string, expands qualifierExpansion) {
	var q []byte
	depth := 1
	i := open + 1
scan:
	for ; i < len(line); i++ {
		c := line[i]
		switch c {
		case '\n':
			return nil, expands
		case '\\':
			if i+1 < len(line) {
				i++
				q = append(q, line[i])
			}
		case '$', '`', varMark, unknownMark:
			expands = max(expands, expansionAt(line, i))
			q = append(q, c)
		case '\'':
			end := strings.IndexByte(line[i+1:], '\'')
			if end < 0 {
				return nil, expands
			}
			q = append(q, line[i+1:i+1+end]...)
			i += end + 1
		case '"':
			j := i + 1
			for ; j < len(line) && line[j] != '"'; j++ {
				if line[j] == '\\' && j+1 < len(line) && strings.IndexByte("\"\\$`", line[j+1]) >= 0 {
					j++
				} else if strings.IndexByte("$`"+varText+unknownText, line[j]) >= 0 {
					expands = max(expands, expansionAt(line, j))
				}
				q = append(q, line[j])
			}
			if j >= len(line) {
				return nil, expands
			}
			i = j
		case '(':
			depth++
			q = append(q, c)
		case ')':
			depth--
			if depth == 0 {
				break scan
			}
			q = append(q, c)
		default:
			q = append(q, c)
		}
	}
	if depth != 0 {
		return nil, expands
	}
	list := string(q)
	if strings.HasPrefix(list, "#") {
		var ok bool
		if list, ok = strings.CutPrefix(list, "#q"); !ok {
			return nil, expands
		}
	}
	closer := map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>'}
	// delimited returns the argument delimited from list[at] and the index
	// after it, or ok false where it does not close.
	delimited := func(at int) (arg string, next int, ok bool) {
		if at >= len(list) {
			return "", at, false
		}
		end := list[at]
		if c, ok := closer[end]; ok {
			end = c
		}
		j := strings.IndexByte(list[at+1:], end)
		if j < 0 {
			return "", len(list), false
		}
		return list[at+1 : at+1+j], at + 2 + j, true
	}
	digits := func(at int) int {
		for at < len(list) && list[at] >= '0' && list[at] <= '9' {
			at++
		}
		return at
	}
	isName := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	var out []string
	for k := 0; k < len(list); {
		c := list[k]
		switch {
		case c == ':':
			// Modifiers from here on (`:e` is the extension, not code).
			return out, expands
		case c == 'e':
			code, next, ok := delimited(k + 1)
			if !ok {
				return out, expands
			}
			if strings.TrimSpace(code) != "" {
				out = append(out, code)
			}
			k = next
		case c == '+':
			j := k + 1
			for j < len(list) && isName(list[j]) {
				j++
			}
			if j > k+1 {
				out = append(out, list[k+1:j])
			}
			k = j
		case c == 'o' || c == 'O':
			// A sort key: one letter, or an `e` or `+` key read above.
			if k+1 < len(list) && list[k+1] != 'e' && list[k+1] != '+' {
				k++
			}
			k++
		case c == 'u' || c == 'g' || c == 'P':
			if k+1 < len(list) && list[k+1] >= '0' && list[k+1] <= '9' {
				k = digits(k + 1)
				continue
			}
			_, next, ok := delimited(k + 1)
			if !ok {
				return out, expands
			}
			k = next
		case c == 'f':
			j := k + 1
			if j < len(list) && strings.IndexByte("=+-", list[j]) >= 0 {
				j++
			}
			if j < len(list) && list[j] >= '0' && list[j] <= '9' {
				k = digits(j)
				continue
			}
			_, next, ok := delimited(k + 1)
			if !ok {
				return out, expands
			}
			k = next
		case c == 'a' || c == 'm' || c == 'c' || c == 'L' || c == 'l' || c == 'd' || c == 'Y':
			j := k + 1
			if j < len(list) && (c == 'L' && strings.IndexByte("kKmMpPgGtT", list[j]) >= 0 || c != 'L' && c != 'l' && strings.IndexByte("Mwhms", list[j]) >= 0) {
				j++
			}
			if j < len(list) && (list[j] == '+' || list[j] == '-') {
				j++
			}
			k = digits(j)
		case c == '[':
			j := strings.IndexByte(list[k:], ']')
			if j < 0 {
				return out, expands
			}
			k += j + 1
		default:
			k++
		}
	}
	return out, expands
}

// zshNumericRange reports whether text opens with zsh's numeric range
// pattern, `<N-M>` with either bound left out (`<->`, `<1->`, `<-9>`), which
// is a part of a word, not a redirection.
func zshNumericRange(text string) bool {
	if !strings.HasPrefix(text, "<") {
		return false
	}
	i := 1
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	if i >= len(text) || text[i] != '-' {
		return false
	}
	i++
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	return i < len(text) && text[i] == '>'
}

// quotedParamCanSplit reports whether a double-quoted `${…}` whose text
// between the braces is body can yield several words or none: an `@` anywhere
// in it (`"${a[@]}"`, `"${1+"$@"}"`, `"${@:2}"`), a leading zsh flag (`(…)`,
// `=`, `^`, `~`), or such a flag on an expansion nested in it. Any other
// quoted expansion (an operator, a pattern, a modifier, a default) prints
// one value.
func quotedParamCanSplit(body string) bool {
	if strings.ContainsRune(body, '@') || body != "" && strings.IndexByte("(=^~", body[0]) >= 0 {
		return true
	}
	for _, f := range []string{"${(", "${=", "${^", "${~", "$=", "$^", "$~"} {
		if strings.Contains(body, f) {
			return true
		}
	}
	return false
}
