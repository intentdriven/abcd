package guard

import (
	"regexp"
	"slices"
	"strings"
)

// In a script, which program a word can name is asked of one table: for each
// variable the words it can hold, collected once in the order of the script.
// Every reader asks it through segment.programs. A segment of the typed line
// holds no table.

// wholeName is a word that is one variable, an array's words included, and
// plainName a word that spells a program.
var (
	wholeName    = regexp.MustCompile(`^\$(?:([A-Za-z_][A-Za-z0-9_]*)|\{([A-Za-z_][A-Za-z0-9_]*)(?:\[[@*0]\])?\})$`)
	plainName    = regexp.MustCompile(`^[A-Za-z0-9_./+-]+$`)
	argumentWord = regexp.MustCompile(`^\$(?:([0-9])|\{([0-9]+)\})$`)
)

// readerNames is the shells and `source`.
var readerNames = append(append([]string(nil), shellFamily...), sourceBuiltins...)

// maxHeld bounds the words kept for one variable; past it the variable can
// also hold something nothing fixes.
const maxHeld = 8

type nameTable struct {
	held map[string]heldWords
	// sourced records a `source`, `.` or `eval`, after which every variable
	// can also hold something nothing fixes.
	sourced bool
}

// heldWords is the words one variable can hold, and whether it can also hold
// something nothing fixes.
type heldWords struct {
	words [][]string
	open  bool
}

// hold adds to name the words it can hold, and open what nothing fixes.
func (t *nameTable) hold(name string, open bool, words ...[]string) {
	if t.held == nil {
		t.held = map[string]heldWords{}
	}
	h := t.held[name]
	h.open = h.open || open
	for _, w := range words {
		switch {
		case len(w) == 0 || slices.ContainsFunc(h.words, func(old []string) bool { return slices.Equal(old, w) }):
		case len(h.words) == maxHeld:
			h.open = true
		default:
			h.words = append(h.words, w)
		}
	}
	t.held[name] = h
}

// copyName adds to name what from holds.
func (t *nameTable) copyName(name, from string) {
	h, ok := t.held[from]
	t.hold(name, h.open || !ok, h.words...)
}

// oneVariable is the variable a word that is one variable spells, where texts
// are what it can print and prefix stands before it, an assignment's `NAME=`.
func oneVariable(texts []string, prefix string) (string, bool) {
	// An array's words, and an empty default, can also print nothing.
	if len(texts) == 2 && strings.TrimPrefix(strings.Trim(texts[1], `"`), prefix) == "" {
		texts = texts[:1]
	}
	if len(texts) != 1 {
		return "", false
	}
	text, ok := strings.CutPrefix(strings.Trim(texts[0], `"`), prefix)
	m := wholeName.FindStringSubmatch(strings.Trim(text, `"`))
	if !ok || m == nil {
		return "", false
	}
	return m[1] + m[2], true
}

// defaultForm is oneVariable for a word that defaults to a literal
// (`${X:-word}`), which prints the variable or that word.
func defaultForm(texts []string, prefix string) (name, word string, ok bool) {
	if len(texts) != 2 {
		return "", "", false
	}
	name, ok = oneVariable(texts[:1], prefix)
	word, cut := strings.CutPrefix(strings.Trim(texts[1], `"`), prefix)
	return name, word, ok && cut && plainName.MatchString(word)
}

// collect records what the commands of segs assign.
func (t *nameTable) collect(segs []segment) {
	// The names a `${NAME:=word}` in the text can assign.
	var assigned []string
	for _, s := range segs {
		assigned = append(assigned, s.assignsInText...)
	}
	for _, s := range segs {
		tally(1)
		if s.arrayOf != "" {
			t.hold(s.arrayOf, false, s.tokens)
			continue
		}
		for i, tok := range s.tokens {
			if name, eq, appends, subscript, ok := splitAssignment(tok); ok {
				if appends || subscript {
					t.hold(name, true)
				} else {
					t.assign(s, i, name, eq)
				}
			} else if name, word, ok := defaultForm(s.written(i), ""); ok && slices.Contains(assigned, name) {
				t.hold(name, false, []string{word})
			}
		}
		if len(s.tokens) > 1 && (s.tokens[0] == "for" || s.tokens[0] == "select") {
			t.hold(s.tokens[1], true)
		}
		for _, a := range commandSites(s) {
			switch tok := s.tokens[a.idx]; {
			case tok == "." || tok == "source" || tok == "eval":
				t.sourced = true
			case slices.Contains(operandAssigners, tok):
				for _, w := range s.tokens[a.idx+1:] {
					if isName(w) {
						t.hold(w, true)
					}
				}
			}
		}
	}
	for _, name := range assigned {
		if len(t.held[name].words) == 0 {
			t.hold(name, true)
		}
	}
}

// assign records the value word i of s gives name, its `=` at eq.
func (t *nameTable) assign(s segment, i int, name string, eq int) {
	prefix, value := s.tokens[i][:eq+1], s.tokens[i][eq+1:]
	if from, word, ok := defaultForm(s.written(i), prefix); ok {
		if from != name {
			if h, ok := t.held[from]; ok {
				t.hold(name, h.open, h.words...)
			}
		}
		t.hold(name, false, []string{word})
		return
	}
	if from, ok := oneVariable(s.written(i), prefix); ok {
		t.copyName(name, from)
		return
	}
	if words, open := lookupNames(value, s.feeds[i]); len(words) > 0 {
		t.hold(name, open, words...)
		return
	}
	switch {
	case value == "":
		t.hold(name, false)
	case anyProgram(value) || strings.ContainsRune(value, varMark):
		t.hold(name, true)
	default:
		t.hold(name, false, []string{value})
	}
}

// lookupNames is every program the output of a lookup word can name, and
// whether it can also be something nothing fixes: `command -v a || command -v
// b` can print either. The typed line reads one name only (lookupShape).
func lookupNames(tok string, feeds []feed) (words [][]string, open bool) {
	if tok != unknownText {
		return nil, true
	}
	for _, f := range feeds {
		if f.list == nil || f.hi > len(f.list.segs) {
			return nil, true
		}
		for _, s := range f.list.segs[f.lo:f.hi] {
			switch t := s.tokens; {
			case len(t) == 1 && (t[0] == "true" || t[0] == ":"):
			case len(t) == 2 && (t[0] == "which" || t[0] == "echo"),
				len(t) == 3 && (t[0] == "command" && t[1] == "-v" || t[0] == "type" && (t[1] == "-P" || t[1] == "-p") ||
					t[0] == "whence" && t[1] == "-p"):
				if n := t[len(t)-1]; unfixed(n) || !fixedValue.MatchString(n) {
					open = true
				} else {
					words = append(words, []string{n})
				}
			default:
				open = true
			}
		}
	}
	return words, open
}

// bindNames gives each command of segs, and its copy in the list it was read
// in, the table of the script it stands in.
func bindNames(segs []segment, t *nameTable) {
	for i := range segs {
		segs[i].names = t
		if h := segs[i].home; h != nil && segs[i].at < len(h.segs) {
			h.segs[segs[i].at].names = t
		}
	}
}

// written is what word i of s can print as the script wrote it, before any
// reading of the line set it aside (capIFSSplits).
func (s segment) written(i int) []string {
	if texts, ok := s.unsplit[i]; ok {
		return texts
	}
	return s.spelled[i]
}

// programs is the words word i of s can stand for as a program, and whether it
// can also be something nothing fixes. A word whose own text names a program
// stands for itself.
func (s segment) programs(i int) (words [][]string, open bool) {
	tok := s.tokens[i]
	if !anyProgram(tok) {
		return [][]string{{tok}}, false
	}
	t := s.names
	if t == nil {
		return nil, true
	}
	if words, open := lookupNames(tok, s.feeds[i]); len(words) > 0 {
		return words, open || t.sourced
	}
	texts := s.written(i)
	if name, word, ok := defaultForm(texts, ""); ok {
		h := t.held[name]
		return append(slices.Clip(h.words), []string{word}), h.open || t.sourced
	}
	name, ok := oneVariable(texts, "")
	if !ok {
		return nil, true
	}
	h, ok := t.held[name]
	// A download program's variable nothing in the script sets says which
	// program it is.
	if lower := strings.ToLower(name); !ok && (lower == "curl" || lower == "wget") {
		return [][]string{{lower}}, true
	}
	return h.words, !ok || h.open || t.sourced
}

// namesOneOf reports whether word i of s can name a program of family (some),
// and whether every program it can be is fixed and outside it (none).
func (s segment) namesOneOf(i int, family []string) (some, none bool) {
	words, open := s.programs(i)
	for _, w := range words {
		some = some || nameCouldBeAny(w[0], family)
	}
	return some, !some && !open && len(words) > 0
}

// readings is s, then, in a script, s with each command word that names no
// program by its own text written as each of what it can stand for.
func (s segment) readings() []segment {
	out := []segment{s}
	if s.names == nil {
		return out
	}
	for _, a := range commandSites(s) {
		if !anyProgram(s.tokens[a.idx]) {
			continue
		}
		words, _ := s.programs(a.idx)
		for _, w := range words {
			if len(w) == 1 && s.canSplit[a.idx] {
				w = strings.Fields(w[0])
			}
			// A dash word is no program.
			if len(w) > 0 && !strings.HasPrefix(w[0], "-") {
				out = append(out, spliced(s, a.idx, w))
			}
		}
	}
	return out
}

// places is, per command of segs, where a check that judges by what stands
// before a command finds it: a reading stands where its own command does.
func places(segs []segment) []int {
	at := make([]int, len(segs))
	first := map[int]int{}
	for i, s := range segs {
		at[i] = i
		if s.readOf == 0 {
			continue
		}
		if j, ok := first[s.readOf]; ok {
			at[i] = j
		} else {
			first[s.readOf] = i
		}
	}
	return at
}

// asReader is s with the shell, or `source`, that word i stands for written in
// its place.
func (s segment) asReader(i int) (segment, bool) {
	if !anyProgram(s.tokens[i]) {
		return s, false
	}
	words, _ := s.programs(i)
	for _, w := range words {
		if len(w) == 1 && s.canSplit[i] {
			w = strings.Fields(w[0])
		}
		if len(w) > 0 && !anyProgram(w[0]) && nameCouldBeAny(w[0], readerNames) {
			return spliced(s, i, w), true
		}
	}
	return s, false
}

// spliced is s with words written in place of word i.
func spliced(s segment, i int, words []string) segment {
	v := s
	v.tokens = append(append(append([]string(nil), s.tokens[:i]...), words...), s.tokens[i+1:]...)
	by := len(words) - 1
	v.spelled, v.feeds, v.variable, v.canSplit = shifted(s.spelled, i, by), shifted(s.feeds, i, by), shifted(s.variable, i, by), shifted(s.canSplit, i, by)
	v.literal, v.transformed, v.globbed, v.unsplit = nil, nil, nil, shifted(s.unsplit, i, by)
	v.arrivals, v.walked, v.walkCapped, v.functionUnread = nil, false, false, false
	v.home = nil
	return v
}

// shifted is m with the entry at i dropped and those after it moved by.
func shifted[T any](m map[int]T, i, by int) map[int]T {
	if m == nil {
		return nil
	}
	out := make(map[int]T, len(m))
	for k, v := range m {
		switch {
		case k < i:
			out[k] = v
		case k > i:
			out[k+by] = v
		}
	}
	return out
}

// functionWrites is, for each function of segs whose body fetches into one of
// its own arguments, those arguments' numbers, then the files the bodies
// fetch, by their fixed names and as spelled.
func functionWrites(segs []segment) (out map[string][]int, names, spellings []string) {
	budget := 4 * len(segs)
	charge := func(n int) bool {
		budget -= n
		return budget >= 0
	}
	for k, s := range segs {
		if !s.definedByParens || len(s.tokens) == 0 {
			continue
		}
		at := 0
		for at+1 < len(s.tokens) && (quietKeywords[s.tokens[at]] || s.tokens[at] == "function") {
			at++
		}
		name := s.tokens[at]
		lo, hi, certain := functionBody(segs, k, charge)
		if !certain {
			continue
		}
		for j := lo; j <= hi && j < len(segs); j++ {
			tally(1)
			c := segs[j]
			words := fetchSpellings(c)
			fixed, _ := fetchWrites(c)
			for _, r := range c.redirects {
				if writesOutput(r) && !r.target.ok && fetches(c) {
					words = append(words, r.target.raw)
				}
			}
			names, spellings = append(names, fixed...), append(spellings, words...)
			for _, w := range words {
				if m := argumentWord.FindStringSubmatch(spelledFile(w)); m != nil {
					n := 0
					for _, d := range m[1] + m[2] {
						n = n*10 + int(d-'0')
					}
					if out == nil {
						out = map[string][]int{}
					}
					if !slices.Contains(out[name], n) {
						out[name] = append(out[name], n)
					}
				}
			}
		}
	}
	return out, names, spellings
}
