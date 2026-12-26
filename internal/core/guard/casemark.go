package guard

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// segment.casePattern says a command's words are a case pattern. A line is
// judged with the marks the tokenizer sets. Where a second, strict reading does
// not confirm one of them, the line is judged again, and that judgement drops
// the unconfirmed marks from what it reads. The stricter of the two verdicts
// stands. Each judgement reads the line from the start and makes its own
// commands; they share only what was read from files.
//
// The strict reading goes on through nothing but assignments and commands whose
// first word is written plainly, in ASCII letters, digits, `-`, `_` and `/`;
// after it, plain, quoted and escaped words with the simplest expansions;
// operators, a leading `!`, groups, if, while, until, for and case, and function
// definitions; comments holding only letters, digits, blanks and `.,:-_/`;
// plain redirections, here-documents with a quoted delimiter and `$(…)` holding
// simple commands. Where it stops, it confirms nothing from there on. It stops
// at some of those too: command, argument and recalls say which.
//
// A judgement reads the line, the scripts the guard reads for it, the text it
// hands a shell with `-c` and a git setting's shell command, and goes with the
// commands built from their words.

// markReading is one judgement of a line.
type markReading struct {
	strict bool // takes away the marks that are not confirmed
	lost   bool // a mark was not confirmed
	off    bool // no mark is confirmed in any text read from here on
}

// confirmedEnds is the strict reading (patternEnds). A test puts one that
// confirms nothing in its place, to test what the second judgement does.
var confirmedEnds = patternEnds

// read records, on the segments the tokenizer read from text, the judgement
// they belong to, and in a strict one takes away the marks not confirmed.
func (m *markReading) read(text string, segs []segment) {
	if m == nil {
		return
	}
	var ends map[int]int
	m.off = m.off || reshapes(text)
	if !m.off {
		ends, m.off = confirmedEnds(text)
	}
	for i := range segs {
		s := &segs[i]
		s.read = m
		from, ok := ends[s.end]
		// A command read apart from a quoted substitution stands at its
		// quote's place, not its own.
		confirmed := s.casePattern && ok && !s.apart && s.begin >= from
		// A command with a pattern group glued to a word is read a second
		// time, whole, and that reading stands with the first.
		for _, c := range []*segment{s, s.gluedWhole} {
			if c != nil && c.casePattern && !confirmed {
				m.lost = true
				if m.strict {
					c.dropCasePattern()
				}
			}
		}
	}
}

// dropCasePattern takes the mark from s and from the copy of s in the list its
// tokenize call keeps (segment.home).
func (s *segment) dropCasePattern() {
	s.casePattern = false
	if s.home != nil && s.at < len(s.home.segs) {
		s.home.segs[s.at].casePattern = false
	}
}

// judgementOf is the judgement segs belong to, nil where they belong to none.
func judgementOf(segs []segment) *markReading {
	for _, s := range segs {
		if s.read != nil {
			return s.read
		}
	}
	return nil
}

// bothReadings judges with the tokenizer's marks and, where one of them is not
// confirmed, again with the confirmed ones, each from the start.
func bothReadings[T any](r Registry, judge func(Registry) T, stricter func(first, second T) T) T {
	m := &markReading{}
	r.marks = m
	first := judge(r)
	if !m.lost {
		return first
	}
	r.marks = &markReading{strict: true}
	return stricter(first, judge(r))
}

// checkBoth is check under both readings of the marks. An error is the
// strictest answer, then block, then warn; of two alike the first stands.
func (r Registry) checkBoth(command string) (Decision, error) {
	type answer struct {
		d   Decision
		err error
	}
	rank := map[Verdict]int{VerdictAllow: 0, VerdictWarn: 1, VerdictBlock: 2}
	got := bothReadings(r, func(r Registry) answer {
		d, err := r.check(command)
		return answer{d, err}
	}, func(a, b answer) answer {
		if a.err != nil {
			return a
		}
		if b.err != nil || rank[b.d.Verdict] > rank[a.d.Verdict] {
			return b
		}
		// A block is allowable once only where each block in it is.
		if b.d.Verdict == VerdictBlock {
			a.d.AllowableOnce = a.d.AllowableOnce && b.d.AllowableOnce
		}
		return a
	})
	return got.d, got.err
}

// patternEnds reads text and returns, for each case header and pattern list it
// is certain of, the offset of every byte that ends a command there (a newline,
// the arm's `(`, each `|` and the closing `)`), mapped to the offset where the
// command holding the header, or the list, began. tokenizeAt emits a segment at
// each such byte. stopped reports whether the reading stopped short.
func patternEnds(text string) (ends map[int]int, stopped bool) {
	// A carriage return is part of a word to a shell, and the two marks stand
	// for text the line does not fix.
	if strings.ContainsAny(text, "\r"+string([]byte{unknownMark, varMark})) {
		return nil, true
	}
	tally(len(text))
	r := &armReader{text: text, ends: map[int]int{}}
	ok := r.list(false)
	return r.ends, !ok
}

// armPosition is where the reading stands in the command it is in.
type armPosition int

const (
	atStart    armPosition = iota // the next word can be a reserved word
	afterSetup                    // past an assignment or a redirection
	inWords                       // past the first word
	afterGroup                    // past the end of a compound command
)

// maxArmNesting bounds how deeply substitutions inside one another are read.
const maxArmNesting = 16

// armReader is the strict reading of one text.
type armReader struct {
	text string
	i    int
	ends map[int]int
	// open holds the compound commands the reading stands inside: `(`, `{`,
	// `i`, `t` and `e` for the parts of an if, `l` and `d` for those of a
	// loop, and `c` for a case.
	open     []byte
	pos      armPosition
	from     int // where the command began
	heredocs []heredoc
	nesting  int
	// owes records that a command has to come before anything closes.
	owes bool
	// sets is the command's entry in setters while its words are looked at,
	// nil otherwise; value records that the next word is an option's value.
	sets  *setter
	value bool
}

// armWord is one word as the strict reading found it.
type armWord struct {
	text string
	// bare records a word written with no quote, escape or expansion, the
	// only spelling in which it can be a reserved word.
	bare bool
}

func (r *armReader) peek(k int) byte {
	if r.i+k < len(r.text) {
		return r.text[r.i+k]
	}
	return 0
}

// at reports whether one of the bytes of set, or the text's end, stands next.
func (r *armReader) at(set string) bool {
	return r.i >= len(r.text) || strings.IndexByte(set, r.text[r.i]) >= 0
}

func (r *armReader) blanks() {
	for r.peek(0) == ' ' || r.peek(0) == '\t' {
		r.i++
	}
}

// separate steps over an operator of n bytes and starts a new command.
func (r *armReader) separate(n int) {
	r.i += n
	r.pos, r.from = atStart, r.i
	r.sets, r.value = nil, false
}

// comment steps over a `#` comment, taken only after a blank or at a line's
// start, and holding only letters, digits, blanks and `.,:-_/`.
func (r *armReader) comment() bool {
	if r.i > 0 && strings.IndexByte(" \t\n", r.text[r.i-1]) < 0 {
		return false
	}
	for r.i++; !r.at("\n"); r.i++ {
		if !isNameByte(r.text[r.i]) && strings.IndexByte(" \t.,:-/", r.text[r.i]) < 0 {
			return false
		}
	}
	return true
}

// newline steps over the newline at r.i and the here-document bodies that
// begin after it.
func (r *armReader) newline() bool {
	r.i++
	for _, hd := range r.heredocs {
		next, _, found := readHeredocBody(r.text, r.i, hd, false)
		if !found {
			return false
		}
		r.i = next
	}
	r.heredocs = nil
	return true
}

// top reports whether the innermost compound command open is one of kinds.
func (r *armReader) top(kinds string) bool {
	return len(r.open) > 0 && strings.IndexByte(kinds, r.open[len(r.open)-1]) >= 0
}

// shut ends the innermost compound command, which must be one of kinds.
func (r *armReader) shut(kinds string) bool {
	if !r.top(kinds) {
		return false
	}
	r.open = r.open[:len(r.open)-1]
	r.pos = afterGroup
	return true
}

// turn moves the innermost compound command on to its next part.
func (r *armReader) turn(from string, to byte) bool {
	if !r.top(from) {
		return false
	}
	r.open[len(r.open)-1], r.pos = to, atStart
	return true
}

// list reads commands to the end of the text or, in a substitution, through
// the `)` that closes it. It reports whether it read all of that.
func (r *armReader) list(sub bool) bool {
	for {
		r.blanks()
		if r.i >= len(r.text) {
			return !sub && !r.owes
		}
		ok := true
		switch c, next := r.peek(0), r.peek(1); c {
		case '\n':
			ok = r.newline()
			r.separate(0)
		case '#':
			ok = !sub && r.comment()
		case ';':
			switch {
			case next == ';':
				ok = !sub && !r.owes && r.top("c") && r.peek(2) != '&' && r.peek(2) != ';'
				r.separate(2)
				ok = ok && r.patterns(r.i, nil)
			case next == '&' || next == '|':
				ok = false
			default:
				ok = r.pos != atStart
				r.separate(1)
			}
		case '&', '|':
			switch {
			case next == c:
				ok = r.pos != atStart
				r.owes = true
				r.separate(2)
			case next == '>' || next == '!' || next == '&' || next == '|':
				ok = false
			default:
				ok = r.pos != atStart
				r.owes = r.owes || c == '|'
				r.separate(1)
			}
		case '(':
			ok = !sub && r.pos == atStart && next != '('
			r.open = append(r.open, '(')
			r.owes = true
			r.separate(1)
		case ')':
			if sub && len(r.open) == 0 {
				r.i++
				return !r.owes
			}
			ok = !r.owes && r.shut("(")
			r.i++
		case '<', '>':
			ok = r.redirect(sub)
		default:
			ok = r.command(sub)
		}
		if !ok {
			return false
		}
	}
}

// redirect reads a plain redirection and its target, or the quoted delimiter of
// a here-document.
func (r *armReader) redirect(sub bool) bool {
	c, next := r.peek(0), r.peek(1)
	r.owes = false
	if r.pos == atStart {
		r.pos = afterSetup
	}
	if c == '<' && next == '<' {
		if sub || r.peek(2) == '<' {
			return false
		}
		hd := heredoc{quoted: true, stripTabs: r.peek(2) == '-'}
		r.i += 2
		if hd.stripTabs {
			r.i++
		}
		r.blanks()
		quote := r.peek(0)
		if quote != '\'' && quote != '"' {
			return false
		}
		r.i++
		start := r.i
		for isNameByte(r.peek(0)) || r.peek(0) == '-' || r.peek(0) == '.' {
			r.i++
		}
		hd.delim = r.text[start:r.i]
		if hd.delim == "" || r.peek(0) != quote {
			return false
		}
		r.i++
		r.heredocs = append(r.heredocs, hd)
		return r.at(" \t\n;&|<>")
	}
	r.i++
	if next == '&' || c == '>' && next == '>' {
		r.i++
	}
	// To one shell `>!` is a single operator, whose target is the word after it.
	if c == '>' && r.peek(0) == '!' {
		return false
	}
	r.blanks()
	if r.at("#<>&|;()\n") {
		return false
	}
	_, ok := r.word()
	return ok && r.peek(0) != '('
}

// armKeywords are words some shell reserves. Where one starts a command,
// keyword acts on those the strict reading accepts and stops at the rest.
var armKeywords = map[string]bool{
	"!": true, "{": true, "}": true, "if": true, "then": true, "elif": true, "else": true, "fi": true,
	"while": true, "until": true, "for": true, "do": true, "done": true, "case": true, "esac": true,
	"in": true, "[[": true, "]]": true, "function": true, "select": true, "time": true, "coproc": true,
	"repeat": true, "always": true, "foreach": true, "end": true, "nocorrect": true,
}

// command reads a word of a command, with what a reserved word opens.
func (r *armReader) command(sub bool) bool {
	start := r.i
	w, ok := r.word()
	if !ok || r.i == start {
		return false
	}
	// The digits of a redirection's descriptor are no word.
	if w.bare && allDigits(w.text) && (r.peek(0) == '<' || r.peek(0) == '>') {
		return true
	}
	if w.bare && (w.text == "{" || w.text == "}") && (sub || r.pos != atStart) {
		return false
	}
	switch {
	case r.pos == afterGroup:
		return false
	case r.pos == inWords:
		return r.peek(0) != '(' && r.argument(r.text[start:r.i])
	case r.pos == atStart && w.bare && armKeywords[w.text]:
		return !sub && r.peek(0) != '(' && r.keyword(w.text)
	case r.pos == afterSetup && w.bare && armKeywords[w.text]:
		return false
	}
	r.owes = false
	if raw := r.text[start:r.i]; isAssignmentText(raw) {
		r.pos = afterSetup
		return r.peek(0) != '('
	}
	if !w.bare || !plainlyWritten(w.text) || runsItsArgument(w.text) {
		return false
	}
	// After a word that runs the command named next, or an option of one, the
	// next word is a first word too.
	if runsNext[w.text] || w.text[0] == '-' {
		r.pos = afterSetup
		return r.peek(0) != '('
	}
	first := r.pos == atStart
	r.pos = inWords
	if s, ok := setters[w.text]; ok {
		r.sets = &s
	}
	r.blanks()
	if r.peek(0) != '(' {
		return true
	}
	// `name()` opens a function's definition, and a group is its body.
	if !first || sub || !w.bare || !isName(w.text) {
		return false
	}
	r.i++
	r.blanks()
	if r.peek(0) != ')' {
		return false
	}
	r.i++
	for r.blanks(); r.peek(0) == '\n'; r.blanks() {
		if !r.newline() {
			return false
		}
	}
	r.separate(0)
	return r.peek(0) == '(' && r.peek(1) != '(' || r.peek(0) == '{' && strings.IndexByte(" \t\n", r.peek(1)) >= 0
}

// runsItsArgument reports whether name is in stringRunners or in
// sourceBuiltins. The strict reading ends at such a command.
func runsItsArgument(name string) bool {
	_, ok := stringRunners[name]
	return ok || slices.Contains(sourceBuiltins, name)
}

// argument reports whether the reading goes on past raw, a word as written that
// is given to the command. It goes on for a command with no entry in setters;
// for one with an entry, the entry and the word decide.
func (r *armReader) argument(raw string) bool {
	if r.sets == nil {
		return true
	}
	if r.value {
		r.value = false
		return true
	}
	fixed := strings.IndexByte(raw, '$') < 0
	w := unquoted.Replace(raw)
	option := len(w) > 1 && (w[0] == '-' || w[0] == '+')
	switch r.sets.how {
	case setsAny:
		return fixed
	case setsOptioned:
		// For printf and print, the `-v` that stands before the first word
		// that is no option is looked for.
		if !slices.Contains(r.sets.names, "-v") {
			return true
		}
		if option && w != "--" {
			return fixed && !strings.ContainsRune(w[1:], 'v')
		}
		if strings.HasPrefix(w, "$") {
			return false
		}
		r.sets = nil
		return true
	case setsDeclared:
		if option {
			// `-n` can declare a nameref, which assigns through its value.
			return fixed && !strings.ContainsRune(w[1:], 'n')
		}
	default:
		if option {
			r.value = slices.Contains(r.sets.values, "-"+w[len(w)-1:])
			return fixed
		}
	}
	name, _, _ := strings.Cut(w, "=")
	return !strings.Contains(name, "$")
}

// runsNext are words after which the command named next is run.
var runsNext = map[string]bool{"builtin": true, "command": true, "exec": true, "noglob": true, "-": true}

// plainlyWritten reports whether w is written in ASCII letters, digits, `-`,
// `_` and `/` alone.
func plainlyWritten(w string) bool {
	for i := range len(w) {
		if !isNameByte(w[i]) && w[i] != '-' && w[i] != '/' {
			return false
		}
	}
	return w != ""
}

// keyword acts on a reserved word that stands where a command starts.
func (r *armReader) keyword(word string) bool {
	// A word that closes a part, or moves it on, is accepted only while no
	// command is owed; `!`, `{`, if, while, until, then, elif, else and do
	// leave one owed.
	owed := r.owes
	r.owes = false
	switch word {
	case "!":
		r.owes = true
		return true
	case "{", "if", "while", "until":
		kind := map[string]byte{"{": '{', "if": 'i', "while": 'l', "until": 'l'}[word]
		r.open = append(r.open, kind)
		r.owes = true
		return true
	case "then", "elif", "else", "do":
		turn := map[string]struct {
			from string
			to   byte
		}{"then": {"i", 't'}, "elif": {"t", 'i'}, "else": {"t", 'e'}, "do": {"l", 'd'}}[word]
		r.owes = true
		return !owed && r.turn(turn.from, turn.to)
	case "}":
		return !owed && r.shut("{")
	case "fi":
		return !owed && r.shut("te")
	case "done":
		return !owed && r.shut("d")
	case "esac":
		return !owed && r.shut("c")
	case "for":
		return r.loop()
	case "case":
		return r.header()
	}
	return false
}

// loop reads a `for` from after its word: a name, `in` and the words. The `do`
// is read as the next command's first word.
func (r *armReader) loop() bool {
	r.open = append(r.open, 'l')
	r.blanks()
	name, ok := r.word()
	if !ok || !name.bare || !isName(name.text) {
		return false
	}
	r.blanks()
	if in, ok := r.word(); !ok || !in.bare || in.text != "in" {
		return false
	}
	for r.blanks(); !r.at(";\n#"); r.blanks() {
		start := r.i
		if w, ok := r.word(); !ok || r.i == start || w.bare && (w.text == "{" || w.text == "}") {
			return false
		}
	}
	r.pos = inWords
	return true
}

// gaps steps over what may stand between the parts of a case, adding to ends
// the offset of each newline.
func (r *armReader) gaps(ends []int) ([]int, bool) {
	for {
		r.blanks()
		switch r.peek(0) {
		case '#':
			if !r.comment() {
				return ends, false
			}
		case '\n':
			ends = append(ends, r.i)
			if !r.newline() {
				return ends, false
			}
		default:
			return ends, true
		}
	}
}

// header reads a case from after its `case` word through its first pattern
// list.
func (r *armReader) header() bool {
	from := r.from
	r.blanks()
	if r.at("#") {
		return false
	}
	start := r.i
	if _, ok := r.word(); !ok || r.i == start {
		return false
	}
	ends, ok := r.gaps(nil)
	if !ok {
		return false
	}
	// A `(` glued to `in` can be read as part of it, so `in` stands apart.
	if in, ok := r.word(); !ok || !in.bare || in.text != "in" || !r.at(" \t\n") {
		return false
	}
	r.open = append(r.open, 'c')
	return r.patterns(from, ends)
}

// patterns reads an arm's pattern list, or the `esac` that stands in its
// place, and records the list's ends once it has read the whole of it.
func (r *armReader) patterns(from int, ends []int) bool {
	ends, ok := r.gaps(ends)
	if !ok {
		return false
	}
	paren := r.peek(0) == '('
	if paren {
		ends = append(ends, r.i)
		r.i++
		r.blanks()
	}
	for first := true; ; first = false {
		if r.at("#(") {
			return false
		}
		start := r.i
		w, ok := r.word()
		if !ok || r.i == start || w.bare && (w.text == "{" || w.text == "}" || w.text == "[" || w.text == "]") {
			return false
		}
		if w.bare && w.text == "esac" {
			return !paren && first && r.shut("c")
		}
		r.blanks()
		switch {
		case r.peek(0) == '|' && r.peek(1) != '|' && r.peek(1) != '&':
			ends = append(ends, r.i)
			r.i++
			r.blanks()
		case r.peek(0) == ')':
			ends = append(ends, r.i)
			r.i++
			// Text glued to the `)` can make the parentheses a group inside a
			// longer pattern.
			if !r.at(" \t\n;") {
				return false
			}
			for _, end := range ends {
				r.ends[end] = from
			}
			r.separate(0)
			return true
		default:
			return false
		}
	}
}

// word reads the word at r.i, up to a blank, a newline or an operator. It
// reports false where the word holds something the reading does not accept.
func (r *armReader) word() (armWord, bool) {
	var b strings.Builder
	w := armWord{bare: true}
	brackets := 0
	for !r.at(" \t\n;&|()<>") {
		switch c := r.text[r.i]; c {
		case '\\':
			if r.i+1 >= len(r.text) || r.text[r.i+1] == '\n' || r.text[r.i+1] >= utf8.RuneSelf {
				return w, false
			}
			w.bare = false
			r.i += 2
		case '\'':
			k := strings.IndexByte(r.text[r.i+1:], '\'')
			if k < 0 || len(r.heredocs) > 0 && strings.IndexByte(r.text[r.i+1:r.i+1+k], '\n') >= 0 {
				return w, false
			}
			w.bare = false
			r.i += k + 2
		case '"':
			w.bare = false
			if !r.doubleQuoted() {
				return w, false
			}
		case '$':
			w.bare = false
			if !r.dollar() {
				return w, false
			}
		case '`':
			return w, false
		default:
			if c >= utf8.RuneSelf || c == '!' && r.recalls() {
				return w, false
			}
			switch c {
			case '[':
				brackets++
			case ']':
				brackets--
			}
			b.WriteByte(c)
			r.i++
		}
	}
	w.text = b.String()
	// A shell can read `name[` as far as its `]`, and take an unmatched brace
	// as a group's.
	if brackets != 0 && w.text != "[" && w.text != "]" {
		return w, false
	}
	if strings.ContainsAny(w.text, "{}") && w.text != "{" && w.text != "}" && w.text != "{}" {
		return w, false
	}
	return w, true
}

func (r *armReader) doubleQuoted() bool {
	for r.i++; r.i < len(r.text); {
		switch r.text[r.i] {
		case '"':
			r.i++
			return true
		case '\\':
			if r.peek(1) == '\n' {
				return false
			}
			r.i += 2
		case '`':
			return false
		case '!':
			if r.recalls() {
				return false
			}
			r.i++
		case '$':
			if !r.dollar() {
				return false
			}
		case '\n':
			if len(r.heredocs) > 0 {
				return false
			}
			r.i++
		default:
			r.i++
		}
	}
	return false
}

// recalls reports whether a byte other than a blank, a newline, `=` or `(`
// follows the `!` at r.i; an interactive shell can take such a `!` for a
// history expansion.
func (r *armReader) recalls() bool {
	return r.i+1 < len(r.text) && strings.IndexByte(" \t\n=(", r.text[r.i+1]) < 0
}

// dollar reads `$name`, `${name}`, `$1`, `$@`, `$?` or `$(…)`.
func (r *armReader) dollar() bool {
	r.i++
	braced := r.peek(0) == '{'
	if braced {
		r.i++
	}
	switch c := r.peek(0); {
	case c == '(':
		if braced || r.peek(1) == '(' || r.nesting >= maxArmNesting {
			return false
		}
		r.i++
		inner := &armReader{text: r.text, i: r.i, from: r.i, nesting: r.nesting + 1}
		if len(r.heredocs) > 0 || !inner.list(true) {
			return false
		}
		r.i = inner.i
		return true
	case c == '@' || c == '?':
		r.i++
	case c >= '0' && c <= '9':
		// Shells differ on where a second digit belongs.
		if r.i++; r.peek(0) >= '0' && r.peek(0) <= '9' {
			return false
		}
	case isNameByte(c):
		for isNameByte(r.peek(0)) {
			r.i++
		}
	default:
		return false
	}
	if braced {
		if r.peek(0) != '}' {
			return false
		}
		r.i++
		return true
	}
	// A `[` after a name can open a subscript.
	return r.peek(0) != '['
}

// isAssignmentText reports whether a word, as written, opens with a name and
// `=` or `+=`.
func isAssignmentText(raw string) bool {
	eq := strings.IndexByte(raw, '=')
	return eq > 0 && isName(strings.TrimSuffix(raw[:eq], "+"))
}
