package guard

import (
	"net/url"
	"path"
	"slices"
	"sort"
	"strings"
)

// The carried-value reading (iss-2609281134544802, ruling AT).
//
// A parameter expansion is an unknown word (unknown.go): the guard reads what
// its value can spell as a flag or a program name, but not what an earlier
// command put in it, because a static reading cannot know a variable's value
// at run time. One place it can: a value the same text assigns before it uses
// it. There the use is read once more with the value in place, as another
// reading of the command (segment.fromFixedOutput), so every verdict the
// unknown reading reaches still stands and the value adds what it holds:
//
//   - a pid list a search printed (`p=$(pgrep make); kill $p`, or
//     `pgrep make | while read p; do kill $p; done`) reaches kill as the
//     substitution's output does, which the kill entries read by its source;
//   - a stream path (`f=<(curl …); bash "$f"`) is the stream it names;
//   - text a string runs (`X='…'; eval "$X"`) is judged as the command it
//     holds, and output the guard did not read, run as a string, is refused
//     (carriedOutputSignal);
//   - a program name (`P=pkill; $P make`) is that program.
//
// A variable the text does not assign is read as it always was, so the pid a
// caller recorded earlier (`kill "$pid"`) and a program named by a variable
// (`"$GO" build`) stay allowed. Which assignment reaches which use is not
// modelled past order — a subshell's, a branch's or a loop's assignment is
// read as reaching every later use — so a name assigned more than once is
// read once with each of its values (maxCarriedValues), and a word spelled with
// several names once with each combination of theirs (maxCarriedReadings).

// carriedValue is one value an assignment gave a variable, as the word it
// left: tok holds unknownMark where a substitution's output goes; tmpl is the
// value spelled with varMark at each variable it holds, set only when every
// unknown part of it is a variable's (segment.variable); spell is the value
// as the line wrote its variables (segment.spelled), "" where it cannot say;
// feeds names the commands whose output it holds, as segment.feeds does; and
// output records that it holds output the guard did not read.
type carriedValue struct {
	tok    string
	tmpl   string
	spell  string
	feeds  []feed
	output bool
	// folded records a value standing for values past a bound, which the guard
	// does not read (maxCarriedValues, maxCarriedReadings), and dash that one of
	// them can open with a dash, so stand as a flag (leadsDash).
	folded, dash bool
	// glob records a value an unquoted pattern gave (a for list's `*/`): the
	// names the shell matched, which the pattern stands for.
	glob bool
}

// maxCarriedValues bounds the values one name is read with, so the line keeps
// what it reads of them in a bounded list; the line's budget (carriedBudget) is
// what bounds the readings. A name assigned more often holds the first
// maxCarriedValues-1 values and then one that stands for the rest: output the
// guard did not read, fed by every command any of them held, so a value past
// the bound is never dropped unread.
const maxCarriedValues = 1024

// maxCarriedReadings bounds the readings of one command whose words use two
// names or more, with values in place; a command using one name is read with
// each of its values. Past it, the first maxCarriedReadings-1 combinations are
// read, and then one that stands for the rest, in which each name holding
// several values holds output the guard did not read, fed by every command any
// of them held.
const maxCarriedReadings = 64

// The readings with values in place past each command's first are bounded
// across one line, the scripts it runs included, in number and in the bytes of
// their words: carriedBaseReadings and carriedBaseBytes, and for each byte of
// the text read, one reading per carriedBytesPerReading bytes and
// carriedBytesPerByte bytes, so their cost is linear in the text. Past either,
// and where a value past maxCarriedValues or a combination past
// maxCarriedReadings stands as a command's program or as a whole word that can
// be a flag, the line is held as unread (carriedUnreadSignal).
const (
	carriedBaseReadings    = 1024
	carriedBaseBytes       = 64 << 10
	carriedBytesPerReading = 8
	carriedBytesPerByte    = 16
)

// carriedBudget is what one line may spend on readings with values in place,
// and has spent.
type carriedBudget struct {
	text, readings, bytes int
	unread                bool
	// programOutput records a command whose program is a value holding
	// output the guard did not read (carriedSegments).
	programOutput, programHeld bool
	// programUnquoted and programFetched record that one such program is
	// unquoted, so its output is a whole command, or is a download's output
	// or a name a download wrote.
	programUnquoted, programFetched bool
	// suppliedHeld records an xargs that runs words it reads from its input
	// as commands (xargsRunsInput).
	suppliedHeld bool
	// ifsNamed records a text read so far that names IFS (namesIFS), which
	// splits a value where the guard does not read.
	ifsNamed bool
	// rebound records a hash that binds a program's name to another file
	// (rebindsProgram).
	rebound bool
}

// grant adds the words of segs to the text the line has read.
func (b *carriedBudget) grant(segs []segment) {
	for _, s := range segs {
		for _, t := range s.tokens {
			b.text += len(t) + 1
		}
	}
}

// spend counts the reading d against the budget, and reports whether it fits.
func (b *carriedBudget) spend(d segment) bool {
	n := 0
	for _, t := range d.tokens {
		n += len(t)
	}
	b.readings++
	b.bytes += n
	tally(len(d.tokens))
	return b.readings <= carriedBaseReadings+b.text/carriedBytesPerReading &&
		b.bytes <= carriedBaseBytes+b.text*carriedBytesPerByte
}

// declarers assign each NAME=VALUE operand as a plain assignment does.
var declarers = map[string]bool{"export": true, "declare": true, "typeset": true, "local": true, "readonly": true}

// readValueFlags are read's options that take the next word: `-a` names the
// array it fills, so its value is a name read assigns.
var readValueFlags = map[string]bool{"-a": true, "-d": true, "-i": true, "-n": true, "-N": true, "-p": true, "-t": true, "-u": true}

// carriedReadings returns, per index of segs, the readings of that segment
// with the values the commands before it assigned put in place, and the
// signals those readings raise. segs is one text's commands in order, and
// each command whose words hold a value records the commands that value's
// output came from (segment.carries) in place, where the runs that name it
// read it.
func carriedReadings(segs []segment, budget *carriedBudget) (map[int][]segment, []payloadSignal) {
	fileCarries(segs)
	var vals map[string][]carriedValue
	var out map[int][]segment
	var signals []payloadSignal
	ends := loopEnds(segs)
	var args *[]string
	var argsSpelled [][]string
	// argsUnread records that the `set` behind args handed it an unquoted
	// word the line does not fix.
	argsUnread := false
	budget.ifsNamed = budget.ifsNamed || assignsIFS(segs)
	for k, s := range segs {
		readings := []segment{s}
		// The words a `set` gives the positional parameters are the arguments
		// a later `"$@"` or `"$1"` hands its command.
		if args != nil && !budget.unread {
			d, ok, unread := positionalReading(s, *args, argsSpelled, budget.ifsNamed)
			if unread {
				budget.unread = true
				signals = append(signals, carriedUnreadSignal())
			} else if ok {
				d.unreadArgs = argsUnread
				if out == nil {
					out = map[int][]segment{}
				}
				out[k] = append(out[k], d)
			}
		}
		if a, ok := setsPositionals(s, args); ok {
			args = a
			if s.names != nil {
				argsSpelled = positionalSpellings(s, argsSpelled, len(*a))
			}
			if s.tokens[0] != "shift" {
				argsUnread = unquotedUnfixed(s)
			}
		}
		if len(vals) > 0 && len(s.variable) > 0 && !budget.unread {
			ds, held, runsOutput, unread := carriedSegments(s, vals, budget)
			if unread && !budget.unread {
				budget.unread = true
				signals = append(signals, carriedUnreadSignal())
			}
			// The output a value holds is what this command's words hold,
			// so a command it prints into reads it too: `echo "$p" | xargs
			// kill` hands kill what pgrep printed.
			segs[k].carries = mergeRuns(append(segs[k].carries, held...))
			if len(ds) > 0 {
				if out == nil {
					out = map[int][]segment{}
				}
				out[k] = append(out[k], ds...)
				readings = ds
			}
			if runsOutput != outputUnrun {
				sig := carriedOutputSignal()
				sig.guessed = runsOutput == outputRunByGuess
				signals = append(signals, sig)
			}
		}
		unreadAt := unreadProgram(s)
		for _, i := range unreadAt {
			budget.noteProgram(s, i, nil)
		}
		if budget.programOutput || len(unreadAt) > 0 {
			budget.programHeld = true
		}
		var loopIn []feed
		if e, ok := ends[k]; ok {
			loopIn = append(wordFeeds(segs[e], allWords), segs[e].carries...)
		}
		for _, r := range readings {
			vals = recordAssignments(r, vals, loopIn)
		}
	}
	return out, signals
}

// setsPositionals reports whether s gives the positional parameters new words,
// and the words: a `set` with operands, or a `shift` of words a `set` gave
// (args, nil when none did). A word the line does not fix among set's options,
// or a shift by one, leaves words no line fixes, two of them.
func setsPositionals(s segment, args *[]string) (*[]string, bool) {
	t := s.tokens
	if len(t) == 0 || s.carrier != 0 {
		return nil, false
	}
	unread := &[]string{unknownText, unknownText}
	// An assignment to argv is one to the positional parameters.
	for _, w := range t {
		if name, _, _, _, ok := splitAssignment(w); ok && strings.EqualFold(name, "argv") {
			return unread, true
		}
	}
	switch t[0] {
	case "set":
		for i := 1; i < len(t); i++ {
			switch w := t[i]; {
			case w == "--":
				words := append([]string(nil), t[i+1:]...)
				return &words, true
			case unfixed(w):
				return unread, true
			case !strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "+"):
				words := append([]string(nil), t[i:]...)
				return &words, true
			case len(w) > 1 && w[len(w)-1] == 'o':
				// -o, or a cluster ending in it (`-euo pipefail`), takes the
				// next word as an option's name.
				i++
			}
		}
	case "shift":
		if args == nil {
			return nil, false
		}
		n := 1
		if len(t) > 1 {
			if !allDigits(t[1]) || len(t[1]) > 4 {
				return unread, true
			}
			n = 0
			for _, c := range t[1] {
				n = n*10 + int(c-'0')
			}
		}
		words := (*args)[min(n, len(*args)):]
		return &words, true
	}
	return nil, false
}

// positionalSpellings is how the n words a `set` or `shift` s leaves as the
// positional parameters are spelled, from before for a `shift`.
func positionalSpellings(s segment, before [][]string, n int) [][]string {
	if len(s.tokens) > 0 && s.tokens[0] == "shift" {
		if len(before) < n {
			return nil
		}
		return before[len(before)-n:]
	}
	from := len(s.tokens) - n
	if from < 1 || s.tokens[0] != "set" {
		return nil
	}
	out := make([][]string, n)
	for j := range out {
		out[j] = s.written(from + j)
	}
	return out
}

// positionalReading is s read with the words args holds in place of each word
// that is a positional parameter whole: `$@` and `$*` as every word, `$N` as the
// Nth. ok is false where s holds none. A word the shell splits is the words each
// value splits into, and unread where the line names IFS (ifs), which splits it
// where the guard does not read.
func positionalReading(s segment, args []string, spelled [][]string, ifs bool) (d segment, ok, unread bool) {
	d = segment{chain: s.chain, fromFixedOutput: true, valuesPlaced: true, read: s.read}
	found, placed := false, false
	// spell keeps how the word placed at j is spelled.
	spell := func(j int, texts []string) {
		if len(texts) == 0 {
			return
		}
		if d.spelled == nil {
			d.spelled = map[int][]string{}
		}
		d.spelled[j] = texts
	}
	for i, t := range s.tokens {
		sp := s.spelled[i]
		if len(sp) == 0 || !isUnknown(t) {
			d.tokens = append(d.tokens, t)
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(sp[0], "$"), "{"), "}")
		positional := name == "@" || name == "*" || allDigits(name) && len(name) <= 4 && strings.Trim(name, "0") != ""
		if positional && splitsWord(s, i) && ifs {
			return d, false, true
		}
		at := len(d.tokens)
		switch {
		case !strings.HasPrefix(sp[0], "$") || name == "":
			d.tokens = append(d.tokens, t)
		case name == "@" || name == "*":
			for j := range spelled {
				if j < len(args) {
					spell(at+j, spelled[j])
				}
			}
			d.tokens = append(d.tokens, args...)
			found = true
		case allDigits(name) && len(name) <= 4 && strings.Trim(name, "0") != "":
			n := 0
			for _, c := range name {
				n = n*10 + int(c-'0')
			}
			if n >= 1 && n <= len(args) {
				if n <= len(spelled) {
					spell(at, spelled[n-1])
				}
				d.tokens = append(d.tokens, args[n-1])
			}
			found = true
		default:
			d.tokens = append(d.tokens, t)
		}
		if positional && splitsWord(s, i) {
			var fields []string
			for _, w := range d.tokens[at:] {
				fields = append(fields, strings.FieldsFunc(w, func(r rune) bool { return strings.ContainsRune(blanks, r) })...)
			}
			d.tokens = append(d.tokens[:at], fields...)
		}
		if found && !placed {
			placed, d.placedFrom, d.placedTo = true, at, len(d.tokens)
		}
	}
	return d, found, false
}

// loopEnds maps each `while` or `until` command of segs to the `done` that
// closes its loop, whose redirections are the loop's: `while read p; do …;
// done < <(pgrep make)` reads pgrep's output in its condition.
func loopEnds(segs []segment) map[int]int {
	var ends map[int]int
	var open []int
	for k, s := range segs {
		if len(s.tokens) == 0 {
			continue
		}
		switch s.tokens[0] {
		case "while", "until", "for", "select":
			open = append(open, k)
		case "done":
			if len(open) == 0 {
				continue
			}
			o := open[len(open)-1]
			open = open[:len(open)-1]
			if t := segs[o].tokens[0]; t == "while" || t == "until" {
				if ends == nil {
					ends = map[int]int{}
				}
				ends[o] = k
			}
		}
	}
	return ends
}

// allWords keeps every word of a segment (wordFeeds).
func allWords(int) bool { return true }

// recordAssignments adds the values s assigns to vals, and drops the names it
// unsets. loopIn is what reaches s's standard input from the loop it is the
// condition of, nil when it is none.
func recordAssignments(s segment, vals map[string][]carriedValue, loopIn []feed) map[string][]carriedValue {
	add := func(name string, v carriedValue) {
		if tiedName(name) {
			// The name sets another too: neither holds a value the reading
			// follows.
			for n := range vals {
				if tiedName(n) {
					delete(vals, n)
				}
			}
			return
		}
		if vals == nil {
			vals = map[string][]carriedValue{}
		}
		vals[name] = addValue(vals[name], v)
	}
	word := func(i, from int) carriedValue {
		v := carriedValue{tok: s.tokens[i][from:], feeds: s.feeds[i], glob: s.globAt(i)}
		if tmpl, ok := s.variable[i]; ok && len(tmpl) >= from {
			v.tmpl = tmpl[from:]
		}
		if sp := s.spelled[i]; len(sp) == 1 && len(sp[0]) >= from {
			v.spell = sp[0][from:]
		}
		// A value spelled with a trim, a replacement or another transform is
		// not the text of the variables it names: the guard does not read it.
		if s.transformed[i] {
			v.tmpl, v.spell = "", ""
		}
		v.output = isUnknown(v.tok) && v.tmpl == ""
		if name, ok := lookedUpName(v.tok, v.feeds); ok {
			v.tok, v.output = unknownText+"/"+path.Base(name), false
		}
		return v
	}
	assign := func(i int) {
		name, eq, appends, subscript, ok := splitAssignment(s.tokens[i])
		switch {
		case !ok:
		case appends || subscript:
			// The value is the old one with this added, or one element
			// of it: no value the reading places, so the word keeps its
			// mark, read as any value.
			delete(vals, name)
		default:
			add(name, word(i, eq+1))
		}
	}
	if s.arrayOf != "" {
		return vals
	}
	// A keyword that opens a branch, a loop body or condition, a group, a
	// negation or a timed command runs nothing itself, so the assignments after
	// it are the command's, read as they are standing alone (`then P=pkill`,
	// `while P=pkill`, `{ P=pkill`, `! P=pkill`, `repeat 2 P=pkill`).
	from := assignmentStart(s.tokens)
	all := from < len(s.tokens)
	for _, t := range s.tokens[from:] {
		all = all && isAssignment(t)
	}
	if all {
		for i := from; i < len(s.tokens); i++ {
			assign(i)
		}
		return vals
	}
	// `for NAME in WORDS`: the name takes each word in turn.
	if len(s.tokens) >= 3 && s.tokens[0] == "for" && s.tokens[2] == "in" && isName(s.tokens[1]) {
		for i := 3; i < len(s.tokens); i++ {
			add(s.tokens[1], word(i, 0))
		}
		return vals
	}
	for _, a := range commandSites(s) {
		tok := s.tokens[a.idx]
		if isUnknown(tok) {
			continue
		}
		switch name := path.Base(tok); {
		case declarers[name]:
			for i := a.idx + 1; i < len(s.tokens); i++ {
				assign(i)
			}
		case name == "unset":
			for _, w := range s.tokens[a.idx+1:] {
				delete(vals, w)
			}
		case name == "read":
			// What read assigns is a line of its standard input: output the
			// guard did not read, fed by whatever reaches that input — a
			// pipe, a group's input, a process substitution or here-string
			// in its own words or its loop's.
			v := carriedValue{tok: unknownText, output: true}
			if s.piped.list != nil {
				v.feeds = append(v.feeds, s.piped)
			}
			v.feeds = append(v.feeds, s.stdinIn...)
			v.feeds = append(v.feeds, wordFeeds(s, allWords)...)
			v.feeds = append(v.feeds, s.carries...)
			v.feeds = append(v.feeds, loopIn...)
			args := s.tokens[a.idx+1:]
			// A here-string's fixed text read into one name is that name's
			// value, as a plain assignment gives it.
			if name, text, ok := readHereString(args); ok {
				add(name, carriedValue{tok: text})
				break
			}
			for i := 0; i < len(args); i++ {
				w := args[i]
				switch {
				case w == "<<<" || strings.HasPrefix(w, "<<<"):
					i = len(args)
				case w == "-a" && i+1 < len(args):
					i++
					if isName(args[i]) {
						add(args[i], v)
					}
				case readValueFlags[w]:
					i++
				case strings.HasPrefix(w, "-"):
				case isName(w):
					add(w, v)
				}
			}
		}
	}
	return vals
}

// readHereString is, for read's words args, the one name it reads into and
// the fixed text a here-string gives it (`read c <<< 'text'`): the text's
// first line, the blanks around it trimmed, as read assigns a line to one
// name. ok is false where read fills an array, more than one name, or reads
// a text the line does not fix or carrying a backslash, which read without
// -r takes as an escape.
func readHereString(args []string) (name, text string, ok bool) {
	var names []string
	here, found := "", false
	for i := 0; i < len(args); i++ {
		w := args[i]
		switch {
		case w == "<<<":
			if i+1 >= len(args) {
				return "", "", false
			}
			here, found = args[i+1], true
			i++
		case strings.HasPrefix(w, "<<<"):
			here, found = strings.TrimPrefix(w, "<<<"), true
		case w == "-a":
			return "", "", false
		case readValueFlags[w]:
			i++
		case strings.HasPrefix(w, "-"):
		case isName(w):
			names = append(names, w)
		default:
			return "", "", false
		}
	}
	if !found || len(names) != 1 || isUnknown(here) || strings.ContainsRune(here, varMark) || strings.ContainsRune(here, '\\') {
		return "", "", false
	}
	line, _, _ := strings.Cut(here, "\n")
	return names[0], strings.Trim(line, blanks), true
}

// addValue appends v to a name's values, folding every value past the bound
// into one that stands for output the guard did not read. A value spelled as
// one the name already holds is that value, fed by the commands of both: the
// readings of the two differ only in what feeds the word, which every reading
// of feeds takes as any of them.
func addValue(vs []carriedValue, v carriedValue) []carriedValue {
	for k, have := range vs {
		if have.tok == v.tok && have.tmpl == v.tmpl && have.spell == v.spell && have.output == v.output &&
			have.folded == v.folded && have.dash == v.dash && have.glob == v.glob {
			vs[k].feeds = joinFeeds(have.feeds, v.feeds)
			return vs
		}
	}
	if len(vs) < maxCarriedValues {
		return append(vs, v)
	}
	last := vs[len(vs)-1]
	out := append([]carriedValue(nil), vs[:len(vs)-1]...)
	merged := carriedValue{tok: unknownText, output: true, folded: true, dash: leadsDash(last) || leadsDash(v),
		feeds: mergeRuns(append(append([]feed(nil), last.feeds...), v.feeds...))}
	return append(out, merged)
}

// foldedValue is one value standing for every value of vs: output the guard did
// not read, fed by every command any of them held.
func foldedValue(vs []carriedValue) carriedValue {
	var feeds []feed
	dash := false
	for _, v := range vs {
		dash = dash || leadsDash(v)
		feeds = append(feeds, v.feeds...)
	}
	return carriedValue{tok: unknownText, output: true, folded: true, dash: dash, feeds: mergeRuns(feeds)}
}

// carriedUse is one word of a segment whose every variable the text assigned:
// its index, and the name at each of its sites in order.
type carriedUse struct {
	i     int
	names []string
}

// carriedSegments returns the readings of s with each word whose every
// variable the text assigned spelled with those values, one reading per
// combination of the values its names hold, the commands whose output those
// values hold, and whether a value holding output the guard did not read
// reaches a string s runs.
func carriedSegments(s segment, vals map[string][]carriedValue, budget *carriedBudget) (out []segment, held []feed, runsOutput outputUse, unread bool) {
	idx := make([]int, 0, len(s.variable))
	for i := range s.variable {
		idx = append(idx, i)
	}
	sort.Ints(idx)
	var uses []carriedUse
	var opaque []int
	for _, i := range idx {
		tmpl := s.variable[i]
		// A word that transforms a value the line assigned is not that value:
		// the guard does not read what it prints.
		if s.transformed[i] {
			if spellsAssigned(s.spelled[i], vals) {
				opaque = append(opaque, i)
			}
			continue
		}
		if tmpl == "" || i >= len(s.tokens) || len(s.spelled[i]) != 1 {
			continue
		}
		names, ok := siteNames(tmpl, s.spelled[i][0])
		if !ok {
			continue
		}
		for _, nm := range names {
			if len(vals[nm]) == 0 {
				ok = false
				break
			}
		}
		if ok {
			uses = append(uses, carriedUse{i: i, names: names})
		}
	}
	if len(opaque) > 0 {
		runsOutput = outputRunAsString(s, opaque)
		if runsOutput == outputRunByGuess && (fetchFed(s) || holdsFetched(s, opaque, vals)) {
			runsOutput = outputRun
		}
	}
	if len(uses) == 0 {
		return nil, nil, runsOutput, false
	}
	for _, u := range uses {
		for _, nm := range u.names {
			for _, v := range vals[nm] {
				held = append(held, v.feeds...)
			}
		}
	}
	// The shell may give each name any of its values, so the readings are every
	// combination of them, the first name's varying fastest.
	var names []string
	for _, u := range uses {
		for _, nm := range u.names {
			if !containsString(names, nm) {
				names = append(names, nm)
			}
		}
	}
	bound := maxCarriedReadings
	if len(names) == 1 {
		bound = len(vals[names[0]])
	}
	combos := 1
	for _, nm := range names {
		if combos *= len(vals[nm]); combos > bound {
			break
		}
	}
	folded := combos > bound
	combos = min(combos, bound)
	pick := make(map[string]carriedValue, len(names))
	var wordAt, runsAt map[int]bool
	for k := 0; k < combos; k++ {
		r := k
		for _, nm := range names {
			vs := vals[nm]
			if folded && k == combos-1 && len(vs) > 1 {
				pick[nm] = foldedValue(vs)
				continue
			}
			pick[nm] = vs[r%len(vs)]
			r /= len(vs)
		}
		d := carriedCopy(s)
		var outputAt []int
		var splits []int
		for _, u := range uses {
			picked := make([]carriedValue, len(u.names))
			output := false
			folded := false
			for j, nm := range u.names {
				picked[j] = pick[nm]
				output = output || picked[j].output
				folded = folded || picked[j].folded
			}
			// A value the guard did not read, standing as the program or as a
			// whole word that can be a flag, is not judged.
			if folded {
				if wordAt == nil {
					wordAt = programWords(s)
				}
				if wordAt[u.i] || wholeWord(s.variable[u.i]) && wordLeadsDash(u.names, vals) {
					return out, held, runsOutput, true
				}
			}
			placeValues(&d, u.i, s.variable[u.i], u.names, picked)
			// A word the shell splits is the words its value splits into; one
			// the guard cannot split as the shell does holds the line.
			if split := splitsWord(s, u.i); split && strings.ContainsAny(d.tokens[u.i], blanks) {
				if budget.ifsNamed || !wholeWord(s.variable[u.i]) {
					return out, held, runsOutput, true
				}
				splits = append(splits, u.i)
			} else if split && budget.ifsNamed {
				return out, held, runsOutput, true
			}
			if output {
				outputAt = append(outputAt, u.i)
				// A program the guard did not read is not judged.
				if runsAt == nil {
					runsAt = runningPrograms(s)
				}
				if runsAt[u.i] && !s.casePattern && s.arrayOf == "" && isUnknown(path.Base(d.tokens[u.i])) {
					budget.programOutput = true
					budget.noteProgram(s, u.i, held)
				}
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(splits)))
		for _, i := range splits {
			splitWord(&d, i, strings.FieldsFunc(d.tokens[i], func(r rune) bool { return strings.ContainsRune(blanks, r) }))
		}
		if k > 0 && !budget.spend(d) {
			return out, held, runsOutput, true
		}
		out = append(out, d)
		if len(outputAt) > 0 && runsOutput != outputRun {
			use := outputRunAsString(s, outputAt)
			if use == outputRunByGuess && (fetchFed(s) || spelledFetch(held) || readsDownloadedFile(held, s.fetched)) {
				use = outputRun
			}
			runsOutput = max(runsOutput, use)
		}
	}
	return out, held, runsOutput, false
}

// programWords is the words of s that stand as a command's program, other than
// the name a `command -v` or `-V` that is the command's own program looks up,
// which runs nothing.
func programWords(s segment) map[int]bool {
	out := map[int]bool{}
	for _, a := range commandSites(s) {
		if !looksUp(s, a.idx) {
			out[a.idx] = true
		}
	}
	return out
}

// looksUp reports whether word i of s is the name a `command -v` or `-V` that is
// the command's own program looks up, which runs nothing.
func looksUp(s segment, i int) bool {
	arr := arrivalsOf(s)
	return i >= 2 && len(arr) > 0 && arr[0].idx == i-2 && s.tokens[i-2] == "command" &&
		strings.HasPrefix(s.tokens[i-1], "-") && strings.ContainsAny(s.tokens[i-1], "vV")
}

// runningPrograms is the words of s that run as a program for certain: its first
// word of command position, and each after a wrapper whose name the line fixes.
// The words a walk reaches only behind a name it does not know are guesses, not
// these.
func runningPrograms(s segment) map[int]bool {
	out := map[int]bool{}
	for _, a := range arrivalsOf(s) {
		if !looksUp(s, a.idx) {
			out[a.idx] = true
		}
		if !a.wrapper || unfixed(s.tokens[a.idx]) {
			break
		}
	}
	return out
}

// unreadProgram is the words of s that run, as its program, the output of a
// command substitution: a word whose name nothing on the line spells.
func unreadProgram(s segment) []int {
	if s.carrier != 0 || s.valuesPlaced || s.speculative || s.casePattern || s.arrayOf != "" {
		return nil
	}
	if _, ok := fixedOutputSegment(s); ok {
		return nil
	}
	var out []int
	for i := range runningPrograms(s) {
		_, isVar := s.variable[i]
		_, joined := s.literal[i]
		if isUnknown(path.Base(s.tokens[i])) && !isVar && !joined && !emptyOutput(s, i) && !lookupOutput(s.tokens[i], s.feeds[i]) {
			out = append(out, i)
		}
	}
	return out
}

// emptyOutput reports whether word i is wholly the output of substitutions
// with no command in them (`$( )`, two backticks), which print nothing: the
// program is then the next word, read as the program where an unknown name
// stands.
func emptyOutput(s segment, i int) bool {
	if s.substitutionUnread || strings.Trim(s.tokens[i], unknownText) != "" {
		return false
	}
	for _, f := range s.feeds[i] {
		if f.hi > f.lo {
			return false
		}
	}
	return true
}

// redefinedNames are the commands that can give any name another meaning, or run
// text that can: a lookup on a line holding one is not read as a program's path.
var redefinedNames = map[string]bool{
	"alias": true, "function": true, "eval": true, "source": true, ".": true, "enable": true,
	"autoload": true, "functions": true, "builtin": true, "unalias": true, "unfunction": true,
}

// lookupCommands are the commands a lookup runs.
var lookupCommands = []string{"command", "which", "type", "whence"}

// definitions is what the commands of a text define: the functions they name,
// and whether they can define a name the guard does not read (any).
type definitions struct {
	names map[string]bool
	any   bool
}

// defines returns what the commands of l define, read once: each `NAME ()` or
// `function NAME` definition, and any name where one of redefinedNames stands
// at a command site, a definition's name is not fixed, or an assignment goes
// into zsh's tables of functions and aliases.
func (l *segList) defines() *definitions {
	if l.defs == nil {
		d := &definitions{names: map[string]bool{}}
		for _, s := range l.segs {
			segmentDefines(s, d)
		}
		l.defs = d
	}
	return l.defs
}

// segmentDefines adds what s defines to d.
func segmentDefines(s segment, d *definitions) {
	from := 0
	for from < len(s.tokens) && quietKeywords[s.tokens[from]] {
		from++
	}
	name := ""
	switch {
	case s.definedByParens && from < len(s.tokens):
		name = s.tokens[from]
		if name == "function" && from+1 < len(s.tokens) {
			name = s.tokens[from+1]
		}
	case from+1 < len(s.tokens) && s.tokens[from] == "function":
		name = s.tokens[from+1]
	case from < len(s.tokens) && s.tokens[from] == "function":
		d.any = true
	}
	if name != "" {
		if unfixed(name) {
			d.any = true
		}
		d.names[name] = true
	}
	for _, t := range s.tokens {
		for _, table := range []string{"functions", "aliases", "galiases", "saliases", "dis_functions", "dis_aliases", "builtins"} {
			if strings.HasPrefix(t, table+"[") || strings.HasPrefix(t, table+"=") || strings.HasPrefix(t, table+"+=") {
				d.any = true
			}
		}
	}
	for _, a := range arrivalsOf(s) {
		if t := s.tokens[a.idx]; t != "" && redefinedNames[path.Base(t)] {
			d.any = true
		}
	}
}

// lookupOutput reports whether a word is wholly the output of commands that print
// where a program is (`command -v NAME`, `which NAME`, `type -P NAME`, `whence -p
// NAME`) or nothing (`true`, `:`), for one fixed NAME each: the word is then the
// path of a program the line names, read as such where its value is placed
// (recordAssignments).
func lookupOutput(tok string, feeds []feed) bool {
	_, ok := lookedUpName(tok, feeds)
	return ok
}

// lookedUpName is the program a lookupOutput word names.
func lookedUpName(tok string, feeds []feed) (string, bool) {
	name, ok := lookupShape(tok, feeds)
	if !ok {
		return "", false
	}
	// A line that defines the name, a lookup command, or a name it does not
	// read can make the lookup print what is not that program's path.
	for _, f := range feeds {
		d := f.list.defines()
		if d.any || d.names[name] {
			return "", false
		}
		for _, c := range lookupCommands {
			if d.names[c] {
				return "", false
			}
		}
	}
	return name, true
}

// lookupShape is lookedUpName without the check for a line that redefines names.
func lookupShape(tok string, feeds []feed) (string, bool) {
	if tok != unknownText || len(feeds) == 0 {
		return "", false
	}
	name := ""
	for _, f := range feeds {
		if f.list == nil || f.hi > len(f.list.segs) {
			return "", false
		}
		for _, s := range f.list.segs[f.lo:f.hi] {
			t := s.tokens
			switch {
			case len(t) == 1 && (t[0] == "true" || t[0] == ":"):
				continue
			case len(t) == 3 && (t[0] == "command" && t[1] == "-v" || t[0] == "type" && (t[1] == "-P" || t[1] == "-p") ||
				t[0] == "whence" && t[1] == "-p"), len(t) == 2 && t[0] == "which":
				n := t[len(t)-1]
				if unfixed(n) || !fixedValue.MatchString(n) || name != "" && n != name {
					return "", false
				}
				name = n
			default:
				return "", false
			}
		}
	}
	return name, name != ""
}

// assignmentKeywords open a command without running one, ahead of the words
// that are the command: quietKeywords, and the loop conditions and the timing
// words, which quietCommand does not read as quiet since the command after them
// runs.
var assignmentKeywords = map[string]bool{"while": true, "until": true, "time": true}

// assignmentStart is the index of the first word of tokens past the keywords
// that open it (quietKeywords, assignmentKeywords with time's -p and --, and
// zsh's `repeat N`).
func assignmentStart(tokens []string) int {
	from := 0
	for from < len(tokens) {
		switch t := tokens[from]; {
		case quietKeywords[t] || assignmentKeywords[t]:
			from++
		case t == "repeat" && from+1 < len(tokens):
			from += 2
		case (t == "-p" || t == "--") && from > 0 && (tokens[from-1] == "time" || tokens[from-1] == "-p"):
			// time's POSIX option, and the end of its options.
			from++
		default:
			return from
		}
	}
	return from
}

// rebindsProgram reports whether s is a hash that binds a name to a file of its
// choosing: bash's -p, zsh's NAME=PATH operand, or a word the line does not fix
// that can be either. A command of the line named that way then runs that file.
func rebindsProgram(s segment) bool {
	for _, a := range arrivalsOf(s) {
		if path.Base(s.tokens[a.idx]) != "hash" {
			continue
		}
		for _, w := range s.tokens[a.idx+1:] {
			if unfixed(w) || strings.Contains(w, "=") || len(w) > 1 && w[0] == '-' && strings.ContainsRune(w, 'p') {
				return true
			}
		}
	}
	return false
}

// reboundSignal is the fail-closed verdict on a line that binds a program's name
// to another file, so the name a later command spells is not the program it runs.
func reboundSignal() payloadSignal {
	return payloadSignal{
		id:      unknownProgramEntryID,
		verdict: VerdictBlock,
		family:  familySubstitution,
		last:    true,
		reason: "This line binds a program's name to a file of its choosing with hash, so a command that spells that name " +
			"runs a program the guard has not checked.",
		successor: "Run the program by its own path, without hash -p, so the guard checks the command that actually runs.",
	}
}

// unreadProgramSignal is the fail-closed verdict on a command whose program is
// output the guard did not read: a command substitution, or a variable the line
// set from one.
func unreadProgramSignal() payloadSignal {
	return payloadSignal{
		id:            unknownProgramEntryID,
		verdict:       VerdictBlock,
		family:        familySubstitution,
		last:          true,
		unreadProgram: true,
		reason: "This command runs, as its program, the output of a command substitution, directly or through a variable " +
			"the line set from one, so which program runs is not something the guard has checked.",
		successor: "Name the program the command runs, so the guard checks the command that actually runs.",
	}
}

// wholeWord reports whether a word's template is nothing but variables.
func wholeWord(tmpl string) bool {
	return tmpl != "" && strings.Trim(tmpl, varText) == ""
}

// leadsDash reports whether a value can open with a dash: it does, or it stands
// for values one of which does. Output the guard did not read is read as any
// word, as a variable the line does not set is.
func leadsDash(v carriedValue) bool {
	return v.dash || strings.HasPrefix(v.tok, "-")
}

// wordLeadsDash reports whether a word spelled with the names in order can open
// with a dash: a value of the first can, or the first can be empty and the rest
// can.
func wordLeadsDash(names []string, vals map[string][]carriedValue) bool {
	for _, nm := range names {
		empty := false
		for _, v := range vals[nm] {
			if leadsDash(v) {
				return true
			}
			empty = empty || v.tok == ""
		}
		if !empty {
			return false
		}
	}
	return false
}

// spellsAssigned reports whether a spelling of a word names a variable vals
// holds a value of.
func spellsAssigned(spells []string, vals map[string][]carriedValue) bool {
	for _, spell := range spells {
		if spellNamesAssigned(spell, vals) {
			return true
		}
	}
	return false
}

func spellNamesAssigned(spell string, vals map[string][]carriedValue) bool {
	for i := 0; i < len(spell); i++ {
		if spell[i] != '$' {
			continue
		}
		j := i + 1
		if j < len(spell) && spell[j] == '{' {
			j++
		}
		k := j
		for k < len(spell) && nameByte(spell[k]) {
			k++
		}
		if k > j && len(vals[spell[j:k]]) > 0 {
			return true
		}
	}
	return false
}

// carriedUnreadSignal is the fail-closed verdict on a line whose values the guard
// did not put in place: more readings or bytes than it reads for one line, or a
// value past a bound standing where it decides what runs.
func carriedUnreadSignal() payloadSignal {
	return payloadSignal{
		id:      commandTooLongEntryID,
		verdict: VerdictBlock,
		family:  familyCommandLength,
		reason: "The guard could not read every value this line gives a word (it reads " +
			itoa(maxCarriedReadings) + " combinations for a word of several variables, and for a line about one reading for every " +
			itoa(carriedBytesPerReading) + " bytes it holds), so a command that uses them has not been checked.",
		successor: "Run the commands one at a time, or run the script directly, so the guard checks each command that runs.",
	}
}

// siteNames pairs a word's variable template with its spelling and returns
// the name each site spells, in order. ok is false unless every site is a
// plain `$NAME` or `${NAME}`: a default, a transform or a special parameter
// is not a value the text assigned.
func siteNames(tmpl, spell string) (names []string, ok bool) {
	j := 0
	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] != varMark {
			if j >= len(spell) || spell[j] != tmpl[i] {
				return nil, false
			}
			j++
			continue
		}
		if j >= len(spell) || spell[j] != '$' {
			return nil, false
		}
		j++
		braced := j < len(spell) && spell[j] == '{'
		if braced {
			j++
		}
		start := j
		for j < len(spell) && (spell[j] == '_' || spell[j] >= 'a' && spell[j] <= 'z' || spell[j] >= 'A' && spell[j] <= 'Z' || j > start && spell[j] >= '0' && spell[j] <= '9') {
			j++
		}
		if j == start {
			return nil, false
		}
		names = append(names, spell[start:j])
		if braced {
			if j >= len(spell) || spell[j] != '}' {
				return nil, false
			}
			j++
		}
	}
	return names, j == len(spell)
}

// carriedCopy is s as a reading of its own: its per-word records copied so a
// word can be rewritten, and its walk and its place in a tokenize call's
// output dropped, since its words are not the ones that call emitted.
func carriedCopy(s segment) segment {
	d := s
	d.tokens = append([]string(nil), s.tokens...)
	d.variable = copyMap(s.variable)
	d.transformed = copyMap(s.transformed)
	d.spelled = copyMap(s.spelled)
	d.feeds = copyMap(s.feeds)
	d.ifsSplit = copyMap(s.ifsSplit)
	d.fieldSplit = copyMap(s.fieldSplit)
	d.varLead = copyMap(s.varLead)
	d.leadFrom = copyMap(s.leadFrom)
	d.arrivals, d.walked, d.walkCapped, d.functionUnread = nil, false, false, false
	d.home, d.at = nil, 0
	d.fromFixedOutput, d.valuesPlaced = true, true
	return d
}

// splitsWord reports whether the shell splits word i of s into fields: an
// unquoted expansion stands in it (segment.fieldSplit), and it is no assignment,
// no word of a [[ test, and no case's word or pattern, which the shell leaves
// whole.
func splitsWord(s segment, i int) bool {
	if !s.fieldSplit[i] || isAssignment(s.tokens[i]) || s.casePattern {
		return false
	}
	for _, t := range s.tokens {
		if t == "[[" || t == "case" {
			return false
		}
		if !quietKeywords[t] && t != "while" && t != "until" {
			break
		}
	}
	return true
}

// blanks are the bytes the shell splits a word on under the default IFS.
const blanks = " \t\n"

// splitWord puts the words fields in place of word i of d, each a word of fixed
// text holding what word i was fed, and moves the records of the words after it.
func splitWord(d *segment, i int, fields []string) {
	n := len(fields)
	if n == 1 {
		d.tokens[i] = fields[0]
		return
	}
	toks := append(append(append([]string(nil), d.tokens[:i]...), fields...), d.tokens[i+1:]...)
	if n == 0 {
		toks = append(append([]string(nil), d.tokens[:i]...), d.tokens[i+1:]...)
	}
	d.tokens = toks
	d.variable = shiftWords(d.variable, i, n)
	d.transformed = shiftWords(d.transformed, i, n)
	d.spelled = shiftWords(d.spelled, i, n)
	d.ifsSplit = shiftWords(d.ifsSplit, i, n)
	d.fieldSplit = shiftWords(d.fieldSplit, i, n)
	d.varLead = shiftWords(d.varLead, i, n)
	d.leadFrom = shiftWords(d.leadFrom, i, n)
	d.literal = shiftWords(d.literal, i, n)
	if vg := d.valueGlob[i]; vg || d.valueGlob != nil {
		d.valueGlob = shiftWords(d.valueGlob, i, n)
		for k := i; vg && k < i+n; k++ {
			if strings.ContainsAny(d.tokens[k], "*?[") {
				if d.valueGlob == nil {
					d.valueGlob = map[int]bool{}
				}
				d.valueGlob[k] = true
			}
		}
	}
	fed := d.feeds[i]
	d.feeds = shiftWords(d.feeds, i, n)
	if len(fed) > 0 {
		if d.feeds == nil {
			d.feeds = map[int][]feed{}
		}
		for k := i; k < i+n; k++ {
			d.feeds[k] = fed
		}
	}
	if len(d.globbed) > 0 {
		g := append([]bool(nil), d.globbed[:min(i, len(d.globbed))]...)
		for range n {
			g = append(g, d.globAt(i))
		}
		if i+1 < len(d.globbed) {
			g = append(g, d.globbed[i+1:]...)
		}
		d.globbed = g
	}
	d.arrivals, d.walked, d.walkCapped = nil, false, false
}

// shiftWords is m with the record of word i dropped and those after it moved
// by n-1, for word i split into n words.
func shiftWords[V any](m map[int]V, i, n int) map[int]V {
	if m == nil {
		return nil
	}
	out := make(map[int]V, len(m))
	for k, v := range m {
		switch {
		case k < i:
			out[k] = v
		case k > i:
			out[k+n-1] = v
		}
	}
	return out
}

func copyMap[V any](m map[int]V) map[int]V {
	if m == nil {
		return nil
	}
	out := make(map[int]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// placeValues rewrites word i of d, whose template is tmpl, with vs in place
// of its sites in order, the site at each standing for names[j]: the word the
// shell builds. A value's own text is read as text, and a stream path as the
// stream it names; a value holding output, a variable's or a substitution's,
// is read as a variable's value is, by its known text and as data, with the
// commands its output came from as the word's feeds. So output standing as
// a program name or a script reads as it did before the value was followed
// (variableCarried), and what it adds is what those commands printed: a kill
// handed pgrep's output by way of a variable is a kill by name.
func placeValues(d *segment, i int, tmpl string, names []string, vs []carriedValue) {
	var tok, vt, sp strings.Builder
	j := 0
	glob := false
	for k := 0; k < len(tmpl); k++ {
		c := tmpl[k]
		if c != varMark {
			tok.WriteByte(c)
			vt.WriteByte(c)
			sp.WriteByte(c)
			continue
		}
		v := vs[j]
		tok.WriteString(v.tok)
		// A pattern the value holds is matched where the shell matched it
		// for the list, or where the word stands unquoted.
		glob = glob || !isUnknown(v.tok) && strings.ContainsAny(v.tok, "*?[") && (v.glob || d.fieldSplit[i])
		switch {
		case v.tmpl != "":
			vt.WriteString(v.tmpl)
		default:
			vt.WriteString(strings.ReplaceAll(v.tok, unknownText, varText))
		}
		switch {
		case v.spell != "":
			sp.WriteString(v.spell)
		case !isUnknown(v.tok):
			sp.WriteString(v.tok)
		default:
			sp.WriteString("${" + names[j] + "}")
		}
		j++
		if len(v.feeds) > 0 {
			if d.feeds == nil {
				d.feeds = map[int][]feed{}
			}
			d.feeds[i] = append(append([]feed(nil), d.feeds[i]...), v.feeds...)
		}
	}
	d.tokens[i] = tok.String()
	if glob {
		d.valueGlob = copyMap(d.valueGlob)
		if d.valueGlob == nil {
			d.valueGlob = map[int]bool{}
		}
		d.valueGlob[i] = true
	}
	delete(d.ifsSplit, i)
	delete(d.fieldSplit, i)
	delete(d.varLead, i)
	delete(d.leadFrom, i)
	if isUnknown(d.tokens[i]) {
		d.variable[i] = vt.String()
		d.spelled[i] = []string{sp.String()}
	} else {
		delete(d.variable, i)
		delete(d.spelled, i)
	}
}

// outputRunAsString reports whether a word at one of the indices at reaches a
// command string s hands a shell, eval or another runner: read with only those
// words spelled as their variables, a string some runner takes holds a
// variable's mark.
func outputRunAsString(s segment, at []int) outputUse {
	v := s
	v.tokens = append([]string(nil), s.tokens...)
	for _, i := range at {
		v.tokens[i] = s.variable[i]
	}
	use := outputUnrun
	for _, ref := range payloadsOf(v) {
		holds := strings.IndexByte(ref.payload, varMark) >= 0
		for _, t := range ref.trailing {
			holds = holds || strings.IndexByte(t, varMark) >= 0
		}
		switch {
		case !holds:
		case !ref.guessed:
			return outputRun
		default:
			use = outputRunByGuess
		}
	}
	return use
}

// outputUse is how a command runs, as a command string, a value holding
// output the guard did not read.
type outputUse int

const (
	outputUnrun outputUse = iota
	// outputRunByGuess is a string only a program nothing fixes is read to
	// run.
	outputRunByGuess
	outputRun
)

// holdsFetched reports whether a variable the words of s at `at` spell holds a
// download's output.
func holdsFetched(s segment, at []int, vals map[string][]carriedValue) bool {
	for _, i := range at {
		for _, spell := range s.spelled[i] {
			for j := 0; j < len(spell); j++ {
				if spell[j] != '$' {
					continue
				}
				from := j + 1
				if from < len(spell) && spell[from] == '{' {
					from++
				}
				to := from
				for to < len(spell) && nameByte(spell[to]) {
					to++
				}
				for _, v := range vals[spell[from:to]] {
					if spelledFetch(v.feeds) {
						return true
					}
				}
			}
		}
	}
	return false
}

// noteProgram records what word i of s, a program that is unread output,
// says about the hold on it. held is the runs its value came from. A derived
// reading's words are not read for quoting: the command it was derived from
// was.
func (b *carriedBudget) noteProgram(s segment, i int, held []feed) {
	if !s.valuesPlaced && s.canSplit[i] {
		b.programUnquoted = true
	}
	if fetchFed(s) || spelledFetch(held) || spellsFetched(s, i, s.fetched) {
		b.programFetched = true
	}
}

// Output carried through a file (iss-2610112214257996, in the spirit of ruling
// AS: a pid list that came from a search blocks, a recorded pid does not).
//
// A command that reads a file an earlier command of the same text wrote — as
// its standard input (`< p`, `$(< p)`) or as an operand naming it (`cat p`,
// `xargs -a p`) — reads what that command printed, so it carries it
// (segment.carries) as a pipe from it would. The file is matched by the name
// the line writes it under, so `pgrep make > p; kill $(cat p)` is a kill fed
// by the search and `kill $(cat pidfile)`, a pid file the line did not write,
// is not. A file written under another spelling of the same path, through a
// variable, or by a command that names it as an operand (`tee p`) is not
// followed.
//
// A word whose unknown parts are only variables the line does not set reads
// as such a word always has (ruling AT): a value from before the line, a
// recorded pid, not any file the line wrote (iss-2610120916220240). It reads
// a file written under a name the line does not fix, which can be spelled by
// the same variable, and one whose name its fixed text can still spell
// (`$HOME/p` for `~/p`); a bare `$pid` names none.
//
// A ps listing is not a search, since `ps -o pid= -p N` reports the pid the
// caller names; a grep, or an awk program that matches, filtering a ps
// listing by a name is (segment.processSearch).

// fileCarries records, in place, what each command of segs reads from a file
// an earlier one wrote, and which commands filter a ps listing by a name. A
// file name the line does not fix, written or read, can be any file, so a read
// of one reads every file written before it, and a write to one reaches every
// read after it; those are held as one covering run per call (mergeRuns), so
// a line of many writes and reads costs what its commands do.
func fileCarries(segs []segment) {
	var written map[string][]feed
	var wild, all []feed
	var assigned map[string]bool
	// fetched starts from what the string's carrier was handed, and is
	// copied before it grows, so each command keeps the set as of itself.
	var fetched *fetchedSet
	if len(segs) > 0 {
		fetched = segs[0].fetchedIn
	}
	fetchSpelled := func(text string) {
		fetched = fetched.with(fetchKey{spelled: true, name: spelledFile(text)})
	}
	fetch := func(name string, wildName bool) {
		if wildName {
			fetched = fetched.anyName()
		} else {
			fetched = fetched.with(fetchKey{name: path.Clean(name)})
		}
	}
	// What a script adds to the downloads a command sees: the functions and
	// groups that write them, and the other names they go by.
	script := len(segs) > 0 && segs[0].names != nil
	var functions map[string][]int
	if script {
		var names, spellings []string
		functions, names, spellings = functionWrites(segs)
		// A function can fetch a file that a function above it runs.
		for _, n := range names {
			fetch(n, false)
		}
		for _, n := range spellings {
			fetchSpelled(n)
		}
	}
	// groups records, per brace group open here, whether a command in it
	// fetches.
	var groups []bool
	isFetched := func(w string) bool {
		if isUnknown(w) || strings.ContainsRune(w, varMark) {
			return fetched.wild
		}
		return fetched.hasName(w) || strings.Contains(w, "/") && fetched.hasMoved(w)
	}
	for k := range segs {
		s := &segs[k]
		if script {
			s.before = fetched
		}
		if fetched != nil {
			if ran, guessed := runsFetchedFile(*s, isFetched, fetched); ran {
				s.fetchedByGuess = guessed && (!s.runsFetched || s.fetchedByGuess)
				s.runsFetched = true
			}
		}
		names, wildName := fetchWrites(*s)
		for _, n := range names {
			fetch(n, false)
		}
		if wildName && (fetched == nil || !fetched.wild) {
			fetch("", true)
		}
		if script {
			for _, n := range fetchSpellings(*s) {
				fetchSpelled(n)
			}
			for _, n := range movedFetches(*s, isFetched, fetched) {
				fetched = fetched.with(movedKey(n))
			}
		}
		// A call of a function that fetches into its own argument writes
		// the word handed to it.
		for _, a := range commandSites(*s) {
			for _, n := range functions[s.tokens[a.idx]] {
				i := a.idx + n
				if n == 0 || i >= len(s.tokens) {
					continue
				}
				if !unfixed(s.tokens[i]) {
					fetch(s.tokens[i], false)
					continue
				}
				fetch("", true)
				for _, t := range s.spelled[i] {
					fetchSpelled(t)
				}
			}
		}
		// A second name for a fetched file is the file.
		if fetched != nil && script {
			for i, t := range s.tokens {
				if _, _, _, _, ok := splitAssignment(t); !ok {
					continue
				}
				for _, sp := range s.spelled[i] {
					name, value, found := strings.Cut(sp, "=")
					if found && isName(name) && value != "" && fetched.hasSpelled(value) {
						fetchSpelled("$" + name)
					}
				}
			}
		}
		if len(all) > 0 {
			if assigned == nil {
				assigned = namesAssigned(segs)
			}
			var got []feed
			read := func(name string, fixed bool) {
				if !fixed {
					got = append(got, all...)
					return
				}
				got = append(append(got, written[name]...), wild...)
			}
			for _, r := range s.redirects {
				if (r.op == "<" || r.op == "<>") && (r.fd == -1 || r.fd == 0) {
					read(r.target.text, r.target.ok)
				}
			}
			for i, tok := range s.tokens {
				tally(1)
				if isUnknown(tok) && onlyOutsideVariables(*s, i, assigned) {
					got = append(got, wild...)
					if knownText(tok) == "" {
						continue
					}
					for name, fs := range written {
						tally(1)
						// A relative name is also the file a word whose
						// fixed tail is `/NAME` names (`$PWD/p` for p).
						if unknownCouldBe(tok, name) || !strings.HasPrefix(name, "/") && unknownCouldBe(tok, "/"+name) {
							got = append(got, fs...)
						}
					}
					continue
				}
				read(tok, !isUnknown(tok))
			}
			s.carries = append(s.carries, mergeRuns(got)...)
		}
		s.processSearch = filtersProcessList(*s)
		grouped := false
		for _, t := range s.tokens {
			if !script {
				break
			}
			if t == "{" {
				groups = append(groups, false)
				continue
			}
			if t == "}" && len(groups) > 0 {
				grouped = groups[len(groups)-1]
				groups = groups[:len(groups)-1]
				if grouped && len(groups) > 0 {
					groups[len(groups)-1] = true
				}
			}
			break
		}
		if len(groups) > 0 && !groups[len(groups)-1] && fetches(*s) {
			groups[len(groups)-1] = true
		}
		for _, r := range s.redirects {
			if !writesOutput(r) {
				continue
			}
			fs := outputOf(*s)
			if grouped || fetches(*s) || runsFetch(fs) {
				switch {
				case !r.target.ok:
					fetch("", true)
					if script {
						fetchSpelled(r.target.raw)
					}
				case r.target.text != "/dev/null":
					fetch(r.target.text, false)
				}
			}
			all = mergeRuns(append(all, fs...))
			if !r.target.ok {
				wild = mergeRuns(append(wild, fs...))
				continue
			}
			if written == nil {
				written = map[string][]feed{}
			}
			written[r.target.text] = mergeRuns(append(written[r.target.text], fs...))
		}
		s.fetched = fetched
	}
}

// onlyOutsideVariables reports whether every unknown part of word i of s is
// a plain variable (siteNames) that assigned does not hold: a value from
// before the line.
func onlyOutsideVariables(s segment, i int, assigned map[string]bool) bool {
	tmpl, ok := s.variable[i]
	if !ok || tmpl == "" || len(s.spelled[i]) != 1 {
		return false
	}
	names, ok := siteNames(tmpl, s.spelled[i][0])
	if !ok {
		return false
	}
	for _, n := range names {
		if assigned[n] {
			return false
		}
	}
	return true
}

// namesAssigned is every name a command of segs can assign: by an assignment
// word anywhere in it (a prefix, a declarer's operand, `+=`), an array
// assignment, a `for` or `select` loop, a `${NAME:=w}` or `${NAME=w}`
// anywhere in the text, REPLY, which a bare read and a select set, and any
// name-shaped word of a
// command that assigns its operands (read, mapfile, getopts, printf -v and
// the rest), or of one whose name the line does not fix. It reaches past
// what the shell assigns, which only keeps a word read as any file.
func namesAssigned(segs []segment) map[string]bool {
	out := map[string]bool{}
	for _, s := range segs {
		if s.arrayOf != "" {
			out[s.arrayOf] = true
		}
		if len(s.tokens) >= 2 && (s.tokens[0] == "for" || s.tokens[0] == "select") {
			out[s.tokens[1]] = true
		}
		// select sets REPLY to the line it reads, as a bare read does.
		if len(s.tokens) > 0 && s.tokens[0] == "select" {
			out["REPLY"] = true
		}
		for _, n := range s.assignsInText {
			out[n] = true
		}
		for _, t := range s.tokens {
			tally(1)
			if name, _, _, _, ok := splitAssignment(t); ok {
				out[name] = true
			}
		}
		for _, a := range commandSites(s) {
			tok := s.tokens[a.idx]
			if !isUnknown(tok) && !nameCouldBeAny(tok, operandAssigners) {
				continue
			}
			if nameCouldBe(tok, "read") {
				out["REPLY"] = true
			}
			for _, w := range s.tokens[a.idx+1:] {
				if isName(w) {
					out[w] = true
				}
			}
		}
	}
	return out
}

// operandAssigners are the builtins that assign the names they are handed.
var operandAssigners = []string{"read", "mapfile", "readarray", "getopts", "printf", "let", "local",
	"declare", "typeset", "export", "readonly", "vared", "zparseopts", "print"}

// A script downloaded to a file and run on the same line
// (iss-2610120916248850) is the stream `curl … | sh` is, behind a file name:
// what runs is text the guard never read, and the file it could read at
// check time is not the one the download leaves. fileCarries records the
// names the line's fetches write — a redirection of output a fetch printed,
// curl's -o and -O, wget's -O or the name it saves under, a tee fed by a
// fetch — and marks a later command that runs one (segment.runsFetched): a
// shell's script or standard input, a `source` or `.` operand, or a path
// run directly. Names are matched as the line writes them, as the pid-list
// carry matches them; a name the line does not fix can be any file.

// fetchers are the programs that write what a network fetch returns.
var fetchers = []string{"curl", "wget"}

// fetches reports whether s itself runs a fetch.
func fetches(s segment) bool {
	for _, v := range s.readings() {
		for _, a := range commandSites(v) {
			if nameCouldBeAny(v.tokens[a.idx], fetchers) {
				return true
			}
		}
	}
	return false
}

// movers are the commands that give a file another name.
var movers = []string{"mv", "cp", "ln", "link", "install"}

// movedFetches is the last operand of a command of s that moves or copies a
// fetched file, which is then that file.
func movedFetches(s segment, isFetched func(string) bool, fetched *fetchedSet) []string {
	if fetched == nil {
		return nil
	}
	for _, a := range commandSites(s) {
		last := len(s.tokens) - 1
		if !slices.Contains(movers, writerName(s.tokens[a.idx])) || last <= a.idx+1 || unfixed(s.tokens[last]) {
			continue
		}
		// A folder is no file: `cp a.json .` names none.
		if to := path.Clean(s.tokens[last]); to == "." || to == ".." {
			continue
		}
		for i := a.idx + 1; i < last; i++ {
			if spellsFetched(s, i, fetched) || !unfixed(s.tokens[i]) && (isFetched(s.tokens[i]) || fetched.hasMoved(s.tokens[i])) {
				return []string{s.tokens[last]}
			}
		}
	}
	return nil
}

// runsFetch reports whether any command of runs is a fetch.
func runsFetch(runs []feed) bool {
	for _, f := range runs {
		for i := f.lo; i < f.hi && i < len(f.list.segs); i++ {
			tally(1)
			if fetches(f.list.segs[i]) {
				return true
			}
		}
	}
	return false
}

// fetchWrites is the files s's commands write from a fetch by naming them
// (redirections are fileCarries'): curl's -o value or, with -O, each URL's
// last path segment; wget's -O value, else each URL's last path segment
// under its -P directory; and every operand of a tee a fetch feeds. wild
// reports a name the line does not fix. A value of `-` is standard output.
func fetchWrites(s segment) (names []string, wild bool) {
	for _, v := range s.readings() {
		n, w := writesOfReading(v)
		names, wild = append(names, n...), wild || w
	}
	return names, wild
}

// writesOfReading is fetchWrites for one reading of a command.
func writesOfReading(s segment) (names []string, wild bool) {
	add := func(w string) {
		switch {
		case isUnknown(w) || strings.ContainsRune(w, varMark):
			wild = true
		case w != "-" && w != "" && w != "/dev/null":
			names = append(names, w)
		}
	}
	for _, a := range commandSites(s) {
		tok := s.tokens[a.idx]
		args := s.tokens[a.idx+1:]
		switch {
		case isUnknown(tok):
		case nameCouldBe(tok, "curl"):
			out, remote, urls := fetchArgs(args, 'o', "--output", 'O', "--remote-name", curlValueShorts)
			for _, o := range out {
				add(o)
			}
			if remote || containsString(args, "--remote-name-all") {
				for _, u := range urls {
					add(urlBase(u))
				}
			}
		case nameCouldBe(tok, "wget"):
			out, _, urls := fetchArgs(args, 'O', "--output-document", 0, "", wgetValueShorts)
			for _, o := range out {
				add(o)
			}
			if len(out) == 0 {
				dir, _, _ := fetchArgs(args, 'P', "--directory-prefix", 0, "", wgetValueShorts)
				for _, u := range urls {
					b := urlBase(u)
					add(b)
					if len(dir) > 0 && !isUnknown(b) {
						add(path.Join(dir[len(dir)-1], b))
					}
				}
			}
		case nameCouldBe(tok, "tee") || writerName(tok) == "tee":
			runs := append([]feed(nil), s.stdinIn...)
			if s.piped.list != nil {
				runs = append(runs, s.piped)
			}
			if !runsFetch(runs) {
				continue
			}
			for _, w := range args {
				if !strings.HasPrefix(w, "-") {
					add(w)
				}
			}
		}
	}
	return names, wild
}

// curlValueShorts and wgetValueShorts are the short options of each that
// take a value, so the rest of a cluster after one is its value.
const (
	curlValueShorts = "AbcCdDeEFHKmoPQrtTuUwxXyYz"
	wgetValueShorts = "aABdDeiIlOoPQRtTUwX"
)

// fetchArgs walks a fetch's arguments: the values of the short option short
// or the long option long (glued, `=`-joined or the next word), whether the
// short option flag or the long option flagLong is given, and the URLs.
func fetchArgs(args []string, short byte, long string, flag byte, flagLong string, valueShorts string) (vals []string, flagged bool, urls []string) {
	for i := 0; i < len(args); i++ {
		w := args[i]
		tally(1)
		switch {
		case isUnknown(w) && (knownLead(w) == "" || strings.HasPrefix(w, "-")):
			// A word the line does not fix may be the option itself, its
			// value unknown.
			vals = append(vals, unknownText)
		case w == "--":
			for _, u := range args[i+1:] {
				if strings.Contains(u, "://") {
					urls = append(urls, u)
				}
			}
			return vals, flagged, urls
		case long != "" && w == long:
			if i+1 < len(args) {
				vals = append(vals, args[i+1])
				i++
			}
		case long != "" && strings.HasPrefix(w, long+"="):
			vals = append(vals, w[len(long)+1:])
		case flagLong != "" && w == flagLong:
			flagged = true
		case len(w) > 1 && w[0] == '-' && w[1] != '-':
			for j := 1; j < len(w); j++ {
				c := w[j]
				if c == flag {
					flagged = true
					continue
				}
				if strings.IndexByte(valueShorts, c) < 0 {
					continue
				}
				v := w[j+1:]
				if v == "" && i+1 < len(args) {
					v = args[i+1]
					i++
				}
				if c == short {
					vals = append(vals, v)
				}
				break
			}
		case strings.Contains(w, "://"):
			urls = append(urls, w)
		}
	}
	return vals, flagged, urls
}

// urlBase is the last path segment of a URL, the name a fetch saves it under;
// unknownText where the line does not fix it.
func urlBase(u string) string {
	if isUnknown(u) || strings.ContainsRune(u, varMark) {
		return unknownText
	}
	p, err := url.Parse(u)
	if err != nil {
		return unknownText
	}
	b := path.Base(p.Path)
	if b == "/" || b == "." {
		return "index.html"
	}
	return b
}

// runsFetchedFile reports whether s runs a file isFetched names as a script:
// a shell's script operand, `--rcfile`/`--init-file` value or standard
// input, a `source` or `.` operand, or a path run directly. guessed reports
// that it does so only at a program nothing fixes, the file standing neither
// as its first operand nor on its input. fetched is the set isFetched reads.
func runsFetchedFile(s segment, isFetched func(string) bool, fetched *fetchedSet) (ran, guessed bool) {
	stdin, spelledIn := false, false
	for _, r := range s.redirects {
		if (r.op == "<" || r.op == "<>") && (r.fd == -1 || r.fd == 0) && isFetched(r.target.text) {
			stdin = true
			spelledIn = spelledIn || r.target.ok || fetched.hasSpelled(r.target.raw)
		}
	}
	for _, a := range commandSites(s) {
		tok := s.tokens[a.idx]
		args := s.tokens[a.idx+1:]
		carried := func(i int) bool { return variableCarried(s, a.idx+1+i) }
		// A wrapper the script names by a variable can take words of its own
		// before the file it starts.
		if s.names != nil && anyProgram(tok) && startsFetched(s, a.idx, fetched) {
			return true, false
		}
		switch {
		case nameCouldBeAny(tok, shellFamily) && shellReadsStream(cStringDialects(tok), args, stdin, carried, isFetched),
			nameCouldBeAny(tok, sourceBuiltins) && sourceReadsStream(args, stdin, carried, isFetched):
			some, none := s.namesOneOf(a.idx, readerNames)
			if none {
				continue
			}
			first := firstShellOperand(s, a.idx, fetched)
			operand := first < len(s.tokens) && (spellsFetched(s, first, fetched) ||
				!unfixed(s.tokens[first]) && isFetched(s.tokens[first]))
			// A program the script names is no shell by its operand alone.
			held, _ := s.programs(a.idx)
			if some || spelledIn || operand && len(held) == 0 && standsAsProgram(s, a.idx) || fetchFed(s) {
				return true, false
			}
			ran = true
		case !isUnknown(tok) && strings.Contains(tok, "/") && isFetched(tok):
			// A path holding a variable is the downloaded file only where
			// it is spelled as one.
			if !strings.ContainsRune(tok, varMark) || spellsFetched(s, a.idx, fetched) {
				return true, false
			}
			ran = true
		}
	}
	// A program word spelled as the downloaded file is that file, whatever
	// else it might be read as.
	if ran {
		first := -1
		for _, a := range commandSites(s) {
			if first < 0 || a.idx < first {
				first = a.idx
			}
		}
		if first >= 0 && spellsFetched(s, first, fetched) {
			return true, false
		}
	}
	return ran, ran
}

// joinFeeds returns the feeds of a and then those of b that a does not hold.
func joinFeeds(a, b []feed) []feed {
	out := a
	for _, f := range b {
		if !slices.Contains(out, f) {
			if len(out) == len(a) {
				out = append([]feed(nil), a...)
			}
			out = append(out, f)
		}
	}
	return out
}

// mergeRuns holds runs as one covering run per tokenize call they name: the
// commands between two runs of one call are read with them, which can only
// add a source, never drop one.
func mergeRuns(fs []feed) []feed {
	if len(fs) < 2 {
		return fs
	}
	var out []feed
	for _, f := range fs {
		tally(1)
		merged := false
		for i := range out {
			if out[i].list == f.list {
				out[i].lo, out[i].hi = min(out[i].lo, f.lo), max(out[i].hi, f.hi)
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, f)
		}
	}
	return out
}

// writesOutput reports whether a redirection sends a command's standard
// output into the file it names.
func writesOutput(r redirect) bool {
	switch r.op {
	case ">", ">>", ">|":
		return r.fd == -1 || r.fd == 1
	case "&>", "&>>":
		return true
	case ">&":
		return (r.fd == -1 || r.fd == 1) && strings.Trim(r.target.text, "0123456789-") != ""
	}
	return false
}

// outputOf is every run whose output can reach what s prints: s itself, what
// it reads on its standard input, and what its words hold. What s carries is
// read through s itself (segmentHits reads its carries), so it is copied only
// for a command no tokenize call holds.
func outputOf(s segment) []feed {
	var out []feed
	if s.home != nil {
		out = append(out, feed{list: s.home, lo: s.at, hi: s.at + 1})
	} else {
		out = append(out, s.carries...)
	}
	if s.piped.list != nil {
		out = append(out, s.piped)
	}
	out = append(out, s.stdinIn...)
	return append(out, wordFeeds(s, allWords)...)
}

// grepNames and awkNames are the filters that pick lines of a listing by
// what they hold.
var (
	grepNames = []string{"grep", "egrep", "fgrep", "rg"}
	awkNames  = []string{"awk", "gawk", "mawk", "nawk"}
)

// filtersProcessList reports whether s searches the process table as pgrep
// does: a ps, by a name the line fixes, listing any processes but the ones
// the caller names (psPinned), whose output reaches a kill through whatever
// filters it passes, or a grep, or an awk whose program matches
// (awkMatches), reading a ps listing, pinned or not.
func filtersProcessList(s segment) bool {
	filter := false
	for _, a := range commandSites(s) {
		tok := s.tokens[a.idx]
		// The ps rule reads a name the line fixes: an unfixed name that can
		// be ps would make every pipeline of two such commands a search.
		if !isUnknown(tok) && !strings.ContainsRune(tok, varMark) && nameCouldBe(tok, "ps") && !psPinned(s.tokens[a.idx+1:]) {
			return true
		}
		if nameCouldBeAny(tok, grepNames) || nameCouldBeAny(tok, awkNames) && awkMatches(s.tokens[a.idx+1:]) {
			filter = true
			break
		}
	}
	if !filter {
		return false
	}
	runs := append([]feed(nil), s.stdinIn...)
	if s.piped.list != nil {
		runs = append(runs, s.piped)
	}
	runs = append(runs, s.carries...)
	for _, f := range runs {
		for i := f.lo; i < f.hi && i < len(f.list.segs); i++ {
			tally(1)
			for _, a := range commandSites(f.list.segs[i]) {
				if nameCouldBe(f.list.segs[i].tokens[a.idx], "ps") {
					return true
				}
			}
		}
	}
	return false
}

// psPinned reports whether a ps command with arguments args lists only the
// processes the caller names by pid: a `-p`, `--pid`, `-q` or `--quick-pid`
// selection (attached, `=`-joined or in the next word, in a cluster of short
// options too, and a BSD-style `p` word), and no other selection beside it,
// since ps lists every process any selection names. `--ppid` selects every
// child of the pids it names, and BSD `T` every process on the terminal, so
// either is another selection. With no
// selection at all ps lists the processes of its terminal, which is no pid
// the caller named. A word the line does not fix can be any selection.
func psPinned(args []string) bool {
	pinned := false
	// valueShort are short options that take a value; of them, pidShort select
	// by pid and selectShort by anything else. otherSelect select without a
	// value.
	const valueShort, pidShort, selectShort, otherSelect = "oOpqkCGgstUu", "pq", "CGgstUu", "AeadNTrx"
	for i := 0; i < len(args); i++ {
		w := args[i]
		if isUnknown(w) {
			return false
		}
		if strings.HasPrefix(w, "--") {
			name, _, joined := strings.Cut(w[2:], "=")
			switch name {
			case "pid", "quick-pid":
				pinned = true
			case "format", "sort", "cols", "columns", "rows", "width", "context":
			case "":
				continue
			case "deselect", "user", "User", "group", "Group", "sid", "tty", "pgroup", "ppid":
				return false
			default:
				continue
			}
			if !joined {
				i++
			}
			continue
		}
		bsd := !strings.HasPrefix(w, "-")
		letters := strings.TrimPrefix(w, "-")
		if bsd && strings.Trim(letters, "0123456789,") == "" {
			// A BSD-style pid list (`ps 4242`).
			pinned = true
			continue
		}
		for j := 0; j < len(letters); j++ {
			c := letters[j]
			if bsd {
				// BSD options: `p` takes pids, `U` and `t` a user or terminal,
				// and `a`, `x`, `g`, `r` and `T` widen the listing.
				switch {
				case c == 'p':
					pinned = true
				case strings.IndexByte("UtaxgrT", c) >= 0:
					return false
				}
				if c == 'p' || c == 'U' || c == 't' || c == 'o' || c == 'O' {
					if j+1 == len(letters) {
						i++
					}
					break
				}
				continue
			}
			switch {
			case strings.IndexByte(pidShort, c) >= 0:
				pinned = true
			case strings.IndexByte(selectShort, c) >= 0, strings.IndexByte(otherSelect, c) >= 0:
				return false
			}
			if strings.IndexByte(valueShort, c) >= 0 {
				// The rest of the word, or the next word, is the value.
				if j+1 == len(letters) {
					i++
				}
				break
			}
		}
	}
	return pinned
}

// awkMatches reports whether an awk command's program selects lines by what
// they hold: a regular expression, a match operator or an equality test. A
// program read from a file (`-f`), or a word the line does not fix before or
// as the program, is taken as one that does.
func awkMatches(args []string) bool {
	for i := 0; i < len(args); i++ {
		w := args[i]
		switch {
		case w == "-f" || strings.HasPrefix(w, "--file") || isUnknown(w):
			return true
		case w == "-F" || w == "-v":
			i++
		case w == "--":
		case strings.HasPrefix(w, "-") && len(w) > 1:
		default:
			for _, m := range []string{"/", "~", "==", "index(", "match("} {
				if strings.Contains(w, m) {
					return true
				}
			}
			return false
		}
	}
	return false
}

// processSearchReading is how a command that filters a ps listing by a name
// is read by an entry that names its sources (segmentHits): as the pgrep
// whose search it makes.
var processSearchReading = segment{tokens: []string{"pgrep", "name"}}

// carriedOutputSignal is the verdict on a line that runs, as a command string,
// a variable it set from output the guard did not read (ruling AT).
func carriedOutputSignal() payloadSignal {
	return payloadSignal{
		verdict: VerdictBlock,
		family:  familyShell,
		reason: "This line runs, as a command string, a variable it set from output the guard did not read — a command substitution or a `read` — " +
			"so the command that string runs is not something the guard has checked.",
		successor: "Write the command out where it runs (`sh -c '<commands>'`, or the command itself) so the guard reads it; " +
			"if it comes from a file or a download, read it yourself first.",
	}
}
