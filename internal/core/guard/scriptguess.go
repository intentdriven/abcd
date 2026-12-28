package guard

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/shellquote"
)

// A project's own wrapper runs, except that one handing a here-string to
// `read` to set its variables may yet be turned away (iss-2612231632059983),
// and a script that spells out a dangerous command is still refused. The line
// an agent types is not read by any of this.

// fetchFed reports whether a download the script spells reaches s: piped into
// it, substituted into a word of it, held in a variable one of its words
// names, or read back from the file it was written to.
func fetchFed(s segment) bool {
	runs := append([]feed(nil), s.stdinIn...)
	runs = append(runs, s.argsIn...)
	if s.piped.list != nil {
		runs = append(runs, s.piped)
	}
	for _, fs := range s.feeds {
		runs = append(runs, fs...)
	}
	// What a command may be handed (carries) is a wide span, where only a
	// fetch the script names counts.
	return spelledFetch(runs) || namedFetch(s.carries) || readsDownloadedFile(runs, s.fetched)
}

// spelledFetch is runsFetch for a download the script spells whose output is
// printed rather than written to a file.
func spelledFetch(runs []feed) bool { return anyPrintedFetch(runs, true) }

// namedFetch is spelledFetch for a fetch program the script names.
func namedFetch(runs []feed) bool { return anyPrintedFetch(runs, false) }

func anyPrintedFetch(runs []feed, byURL bool) bool {
	k := 0
	if byURL {
		k = 1
	}
	for _, f := range runs {
		if f.list == nil {
			continue
		}
		if f.list.printed[k] == nil {
			f.list.printed[k] = countCommands(f.list.segs, func(c segment) bool { return printsFetch(c, byURL) })
		}
		if countedIn(f.list.printed[k], f) {
			return true
		}
	}
	return false
}

// countCommands counts, before each index of segs, the commands keep holds.
func countCommands(segs []segment, keep func(segment) bool) []int {
	counts := make([]int, len(segs)+1)
	for i, s := range segs {
		tally(1)
		counts[i+1] = counts[i]
		if keep(s) {
			counts[i+1]++
		}
	}
	return counts
}

// countedIn reports whether a command counted in counts lies in the run f.
func countedIn(counts []int, f feed) bool {
	hi := min(f.hi, len(counts)-1)
	return f.lo < hi && counts[hi] > counts[f.lo]
}

// printsFetch reports whether c runs a download the script spells that it
// prints. byURL counts a program nothing names handed a URL.
func printsFetch(c segment, byURL bool) bool {
	for _, v := range c.readings() {
		if readingPrintsFetch(v, byURL) {
			return true
		}
	}
	return false
}

// readingPrintsFetch is printsFetch for one reading of a command.
func readingPrintsFetch(c segment, byURL bool) bool {
	for _, a := range commandSites(c) {
		name := c.tokens[a.idx]
		if !namesDownload(c, a.idx, name) || !byURL && anyProgram(name) {
			continue
		}
		names, wild := writesOfReading(c)
		// A word the line does not fix is read as the address a download
		// prints, unless the command also spells where it writes.
		toFile := wild && (!nameCouldBe(name, "curl") || spellsOutput(c.tokens[a.idx+1:]))
		for _, n := range names {
			toFile = toFile || n != "/dev/stdout"
		}
		for _, r := range c.redirects {
			if strings.HasPrefix(r.op, ">") && (r.fd == -1 || r.fd == 1) && r.target.text != "/dev/stdout" {
				toFile = true
			}
		}
		if !toFile {
			return true
		}
	}
	return false
}

// spellsOutput reports whether args spell an option naming curl's output.
func spellsOutput(args []string) bool {
	for _, w := range args {
		tally(1)
		short := strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "--")
		if strings.HasPrefix(w, "--output") || strings.HasPrefix(w, "--remote-name") || short && strings.ContainsAny(w, "oO") {
			return true
		}
	}
	return false
}

// namesDownload reports whether the command at word i of c, its program read
// as name, is a download the script spells: a fetch it names, or a program
// nothing names handed a URL it spells.
func namesDownload(c segment, i int, name string) bool {
	if !anyProgram(name) {
		return nameCouldBeAny(name, fetchers) && !onlyLookedUp(c.tokens, i)
	}
	for _, w := range c.tokens[i+1:] {
		if strings.Contains(w, "://") {
			return true
		}
	}
	return false
}

// passedIn reports whether the script passes something into s: a pipe, a
// redirection, a substitution, or a word whose substitution prints a download
// or reads a downloaded file.
func passedIn(s segment) bool {
	if s.piped.list != nil || len(s.stdinIn) > 0 || len(s.argsIn) > 0 {
		return true
	}
	for _, runs := range s.feeds {
		if spelledFetch(runs) || readsDownloadedFile(runs, s.fetched) {
			return true
		}
	}
	for _, r := range s.redirects {
		if r.op == "<" || r.op == "<>" {
			return true
		}
	}
	return false
}

// holdsDownload reports whether any command of segs is a download the script
// spells, wherever its output goes.
func holdsDownload(segs []segment) bool {
	for _, s := range segs {
		for _, c := range s.readings() {
			for _, a := range commandSites(c) {
				if namesDownload(c, a.idx, c.tokens[a.idx]) {
					return true
				}
			}
		}
	}
	return false
}

// readsDownloadedFile reports whether a command of runs prints a file an
// earlier download of the script wrote (readKeys).
func readsDownloadedFile(runs []feed, fetched *fetchedSet) bool {
	for _, f := range runs {
		if f.list != nil && f.list.readsOne(f, fetched) {
			return true
		}
	}
	return false
}

// onlyLookedUp reports whether word i is a name `command -v` or `-V` looks up.
func onlyLookedUp(tokens []string, i int) bool {
	looks := false
	for j := i - 1; j >= 0; j-- {
		switch w := tokens[j]; {
		case strings.HasPrefix(w, "-"):
			looks = looks || strings.ContainsAny(w, "vV")
		default:
			return looks && w == "command"
		}
	}
	return false
}

// firstShellOperand is the index of the word after site that a shell runs as
// its script (parseShellCall), or takes as its startup file and that fetched
// holds, or len(tokens). A word the line does not fix that is no dash word is
// read as an operand.
func firstShellOperand(s segment, site int, fetched *fetchedSet) int {
	args := append([]string(nil), s.tokens[site+1:]...)
	for i, w := range args {
		tally(1)
		if unfixed(w) && !strings.HasPrefix(w, "-") {
			args[i] = "_"
		}
	}
	c := parseShellCall(dialectBash, args)
	if i := site + 1 + c.rcfile; c.rcfile >= 0 && (spellsFetched(s, i, fetched) || !unfixed(s.tokens[i]) && fetched != nil && fetched.hasName(s.tokens[i])) {
		return i
	}
	// A letter bash does not take, `-jar`, says the word starts no script.
	if c.foreign > 0 {
		return site + c.foreign
	}
	if c.script >= 0 {
		return site + 1 + c.script
	}
	return len(s.tokens)
}

// bracedName is a `${NAME}` with nothing but the name between its braces.
var bracedName = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// spelledFile is a file name as a script spells it, quotes and plain braces
// taken off, so two spellings of one variable's path compare equal.
func spelledFile(text string) string {
	text = strings.NewReplacer(`"`, "", `'`, "").Replace(text)
	return path.Clean(bracedName.ReplaceAllString(text, "$$$1"))
}

// fetchSpellings is the files s's commands write from a fetch, as the script
// spells each name that holds a variable.
func fetchSpellings(s segment) []string {
	if len(s.spelled) == 0 {
		return nil
	}
	var out []string
	for _, v := range s.readings() {
		tokens := append([]string(nil), v.tokens...)
		// Only the words after the download program are written as spelled:
		// one before it, an unset `$SUDO`, would hide it from the search.
		from := 0
		for _, a := range commandSites(v) {
			if !anyProgram(tokens[a.idx]) && nameCouldBeAny(tokens[a.idx], fetchers) {
				from = a.idx + 1
				break
			}
		}
		for i, texts := range v.spelled {
			if i >= from && i < len(tokens) && len(texts) > 0 && !capped(texts) {
				tokens[i] = texts[0]
			}
		}
		v.tokens = tokens
		v.arrivals, v.walked = nil, false
		names, _ := writesOfReading(v)
		out = append(out, names...)
	}
	return out
}

// startsFetched reports whether a program the script names by the variable at
// word i of s starts a later word spelled as a fetched file, as `$SUDO "$T"`
// does.
func startsFetched(s segment, i int, fetched *fetchedSet) bool {
	words, _ := s.programs(i)
	if name, ok := oneVariable(s.written(i), ""); ok && len(words) == 0 && strings.Contains(strings.ToLower(name), "sudo") {
		// A sudo variable nothing in the script sets says which program it is.
		words = [][]string{{"sudo"}}
	}
	for _, w := range words {
		if len(w) == 1 && s.canSplit[i] {
			w = strings.Fields(w[0])
		}
		// A dash word is no program, and a path only part fixed is no wrapper.
		if len(w) == 0 || strings.HasPrefix(w[0], "-") || isUnknown(w[0]) {
			continue
		}
		v := spliced(s, i, w)
		for _, a := range commandSites(v) {
			switch {
			case a.idx >= i+len(w):
				if spellsFetched(v, a.idx, fetched) && !unnamedBefore(v, i+len(w), a.idx) {
					return true
				}
			case nameCouldBeAny(v.tokens[a.idx], shellFamily):
				// A shell among the held words takes the file.
				f := firstShellOperand(v, a.idx, fetched)
				if f >= len(v.tokens) {
					continue
				}
				if t := v.tokens[f]; spellsFetched(v, f, fetched) ||
					!unfixed(t) && (fetched.hasName(t) || strings.Contains(t, "/") && fetched.hasMoved(t)) {
					return true
				}
			}
		}
	}
	return false
}

// spellsFetched reports whether word i of s is spelled as a file an earlier
// fetch in the text wrote.
func spellsFetched(s segment, i int, fetched *fetchedSet) bool {
	if fetched == nil {
		return false
	}
	for _, t := range s.spelled[i] {
		if t != "" && fetched.hasSpelled(t) {
			return true
		}
	}
	return false
}

// spelledDefault is the literal word a wholly unknown word spells beside its
// variable (`${X:-push}`), or the empty word where it spells none.
func spelledDefault(texts []string) string {
	for _, t := range texts {
		if t != "" && !strings.ContainsAny(t, "$`") && !isUnknown(t) {
			return t
		}
	}
	return ""
}

// spelledWords is tokens as the script spells them past from: a word nothing
// fixes is the literal its default spells, or else the empty word, which is
// no flag, value or subcommand and may be no word at all; a dash word is the
// text it spells; any other word with text of its own is read as it is.
func spelledWords(s segment, from int) []string {
	out := append([]string(nil), s.tokens...)
	for i := from; i < len(out); i++ {
		w := out[i]
		switch {
		case !isUnknown(w):
		case vanishable(w):
			out[i] = spelledDefault(s.spelled[i])
		case strings.HasPrefix(w, "-"):
			if k := knownText(w); strings.Trim(k, "-") != "" {
				out[i] = k
			} else {
				// Dashes alone are no terminator: an option of no name.
				out[i] = k + "\x02"
			}
		}
	}
	return out
}

// spellsConstraint reports whether p asks for more than a count of operands
// or a one-letter option, and, where that is all it asks beside a flag,
// whether the script wrote a long option of it after site.
func spellsConstraint(p Pattern, words []string, site int, glob func(int) bool) bool {
	if p.Subcommand != "" || p.Subcommand2 != "" || len(p.FlagValues) > 0 || len(p.ArgPaths) > 0 ||
		len(p.ArgPrefixes) > 0 || len(p.ArgValues) > 0 || len(p.ArgsFrom) > 0 || len(p.Env) > 0 ||
		p.AfterCD != nil && *p.AfterCD {
		return true
	}
	for _, shape := range p.ArgShapes {
		// A delete under a variable path is rm's alone: the program has to be
		// named for it.
		if shape != ShapeUnguardedVariablePath {
			return true
		}
	}
	opts := gitOptionTable(p)
	for _, group := range p.Flags {
		var long []string
		for _, alt := range strings.Split(group, "|") {
			if strings.HasPrefix(alt, "--") {
				long = append(long, alt)
			}
		}
		for i := site + 1; len(long) > 0 && i < len(words) && words[i] != "--"; i++ {
			if flagGroupHit(long, words, i, glob, opts) {
				return true
			}
		}
	}
	return false
}

// unquotedUnfixed reports whether a word of s after the first is one the line
// does not fix, unquoted, so what it prints is split into words of its own.
func unquotedUnfixed(s segment) bool {
	for i := 1; i < len(s.tokens); i++ {
		if unfixed(s.tokens[i]) && s.canSplit[i] {
			return true
		}
	}
	return false
}

// runsUnreadArgs reports whether the program of s is a word `set` was handed
// from an unquoted output.
func runsUnreadArgs(s segment) bool {
	if !s.unreadArgs {
		return false
	}
	first := -1
	for _, a := range commandSites(s) {
		if first < 0 || a.idx < first {
			first = a.idx
		}
	}
	return first >= s.placedFrom && first < s.placedTo && unfixed(s.tokens[first])
}

// spellsName reports whether a word of tokens spells one of names, as the
// name itself or as an assignment to it.
func spellsName(tokens []string, names []string) bool {
	for _, t := range tokens {
		if containsString(names, t) || setsName(t, names) {
			return true
		}
	}
	return false
}

// spelledSetBefore is envSetBefore for a name the command spells.
func spelledSetBefore(s segment, site int, names []string) bool {
	return spellsName(s.tokens[:site], names) && envSetBefore(s, site, names)
}

// spellsNameAnywhere is spellsName over every command of segs.
func spellsNameAnywhere(segs []segment, names []string) bool {
	for _, s := range segs {
		if spellsName(s.tokens, names) {
			return true
		}
	}
	return false
}

// heldByScript reports whether an entry that fired where nothing names the
// program also fires on what the script spells: a word that names no program
// stands as it, every other such word as the text the script spells. Every
// such word is asked, an entry fed by another command at the first alone.
func heldByScript(p Pattern, s segment, exported bool) bool {
	first := -1
	sites := commandSites(s)
	for _, a := range sites {
		if anyProgram(s.tokens[a.idx]) && (first < 0 || a.idx < first) {
			first = a.idx
		}
	}
	if first < 0 {
		return false
	}
	words := spelledWords(s, first+1)
	for _, a := range sites {
		if !anyProgram(s.tokens[a.idx]) || a.idx != first && (len(p.ArgsFrom) > 0 || strings.HasPrefix(s.tokens[a.idx], "-")) {
			continue
		}
		if heldAt(p, s, words, a.idx, a.noglob, exported) {
			return true
		}
	}
	return false
}

// heldAt is heldByScript for the word at site.
func heldAt(p Pattern, s segment, words []string, site int, noglob, exported bool) bool {
	if !commandNamed(s, arrival{idx: site}, p.Command) {
		return false
	}
	if len(p.Env) > 0 && !exported && !spelledSetBefore(s, site, p.Env) {
		return false
	}
	glob := func(i int) bool { return !noglob && s.globAt(i) }
	m := newEntryMatcher(p, words, s.spelled, s.varLead, glob)
	return m.matchesAfter(site) && argsFedBy(p, s, site, feed.namedHits) && spellsConstraint(p, words, site, glob)
}

// namedHits is hits for a search the script spells: a command whose program
// the line names, with no glob in its name.
func (f feed) namedHits(srcs []Pattern) bool {
	if f.list == nil || f.lo >= f.hi || len(srcs) == 0 {
		return false
	}
	key := &srcs[0]
	counts, ok := f.list.named[key]
	if !ok {
		counts = make([]int, len(f.list.segs)+1)
		// Filed before it is counted, as hits files its counts.
		if f.list.named == nil {
			f.list.named = map[*Pattern][]int{}
		}
		f.list.named[key] = counts
		for i, s := range f.list.segs {
			counts[i+1] = counts[i]
			if segmentNamedHits(s, srcs) {
				counts[i+1]++
			}
		}
	}
	hi := min(f.hi, len(f.list.segs))
	return f.lo < hi && counts[hi] > counts[f.lo]
}

// segmentNamedHits is segmentHits for a search the script spells.
func segmentNamedHits(s segment, srcs []Pattern) bool {
	// A program word the script gives a name is read as that name too.
	for _, v := range s.readings() {
		for _, src := range srcs {
			for _, a := range sitesNamed(v, src.Command) {
				if some, _ := v.namesOneOf(a.idx, []string{src.Command}); !some || v.globAt(a.idx) {
					continue
				}
				glob := func(i int) bool { return !a.noglob && v.globAt(i) }
				m := newEntryMatcher(src, v.tokens, v.spelled, v.varLead, glob)
				if m.matchesAfter(a.idx) && argsFedBy(src, v, a.idx, feed.namedHits) {
					return true
				}
			}
		}
	}
	for _, f := range s.carries {
		if f.namedHits(srcs) {
			return true
		}
	}
	if s.processSearch && spellsListing(s) {
		for _, src := range srcs {
			if matchSegment(src, processSearchReading) {
				return true
			}
		}
	}
	if s.home == nil {
		return false
	}
	for _, ps := range s.home.payloads[s.at] {
		if segmentNamedHits(ps, srcs) {
			return true
		}
	}
	return false
}

// spellsListing reports whether the `ps` a listing filter reads is spelled:
// in the filter itself, or in a command whose output reaches it.
func spellsListing(s segment) bool {
	runs := append([]feed(nil), s.stdinIn...)
	if s.piped.list != nil {
		runs = append(runs, s.piped)
	}
	runs = append(runs, s.carries...)
	spelled := func(c segment) bool {
		for _, a := range commandSites(c) {
			held, _ := c.programs(a.idx)
			for _, w := range held {
				if !unfixed(w[0]) && nameCouldBe(w[0], "ps") {
					return true
				}
			}
		}
		return false
	}
	if spelled(s) {
		return true
	}
	for _, f := range runs {
		if f.list == nil {
			continue
		}
		if f.list.listing == nil {
			f.list.listing = countCommands(f.list.segs, spelled)
		}
		if countedIn(f.list.listing, f) {
			return true
		}
	}
	return false
}

// cappedSpellsHazard reports whether a command the walk stopped following
// spells a hazard behind some word that can be its program, so the words past
// the walk's bound are not taken on trust.
func (r Registry) cappedSpellsHazard(s segment) bool {
	words := spelledWords(s, 0)
	glob := func(i int) bool { return s.globAt(i) }
	for _, e := range r.Entries {
		if e.Tier != TierBlocker {
			continue
		}
		p := e.Pattern
		var sites []int
		for i, tok := range s.tokens {
			if anyProgram(tok) || nameCouldBe(tok, p.Command) {
				sites = append(sites, i)
			}
		}
		if len(sites) == 0 {
			continue
		}
		// What follows, feeds or sets up a later word does so for an earlier
		// one too, so the constraints are asked once.
		first, last := sites[0], sites[len(sites)-1]
		if len(p.Env) > 0 && !spelledSetBefore(s, last, p.Env) || !argsFedBy(p, s, first, feed.namedHits) {
			continue
		}
		spelled := spellsConstraint(p, words, first, glob)
		m := newEntryMatcher(p, words, s.spelled, s.varLead, glob)
		for _, i := range sites {
			if m.matchesAfter(i) && (spelled || !anyProgram(s.tokens[i])) {
				return true
			}
		}
	}
	return false
}

// spellsHazard reports whether a string the walk did not follow spells a
// hazard. It is read as a script past the depth is, both bare and as the
// string a shell is handed, with the files it runs: a command it names or
// spells refuses it. A string that does not split is one.
func (r Registry) spellsHazard(text string, rc *readCtx, run *scriptRun) bool {
	if run.asked >= maxPayloadDepth {
		return false
	}
	handed := "sh -c " + shellquote.Single(text)
	for _, line := range []string{text, handed} {
		inner := &scriptRun{depth: maxPayloadDepth - 1, asked: run.asked + 1}
		files := rc
		if run.state != nil {
			inner.state = run.state.clone()
		} else {
			files = nil
		}
		v, err := r.judgeCalls(line, files, inner, false)
		if err != nil || len(v.blockers) > 0 || len(v.unnamedBlockers) > 0 {
			return true
		}
		for _, sig := range v.signals {
			if (sig.verdict == VerdictBlock || sig.fromRead) && !sig.guessed {
				return true
			}
		}
	}
	return false
}

// behindUnnamed reports whether a command of s before word i is one nothing
// names, and word i is no `-c` string.
func behindUnnamed(s segment, i int) bool {
	if i > 0 && s.tokens[i-1] == "-c" {
		return false
	}
	for _, a := range commandSites(s) {
		if a.idx >= i {
			continue
		}
		if held, _ := s.programs(a.idx); len(held) == 0 {
			return true
		}
	}
	return false
}

// printers are the commands that print the words they are handed.
var printers = []string{"echo", "printf"}

// handedText is the text the script writes into what c prints or reads: its
// here-documents, a here-string, and the words of a printer.
func handedText(c segment) []string {
	var out []string
	if c.heredocs != "" {
		out = append(out, c.heredocs)
	}
	for i, t := range c.tokens {
		rest, ok := strings.CutPrefix(t, "<<<")
		if !ok {
			continue
		}
		if rest == "" && i+1 < len(c.tokens) {
			rest = c.tokens[i+1]
		}
		out = append(out, rest)
	}
	for _, a := range commandSites(c) {
		if slices.Contains(printers, path.Base(c.tokens[a.idx])) {
			// A printer turns the two bytes `\n` it is handed into a new line.
			words := c.tokens[a.idx+1:]
			out = append(out, strings.ReplaceAll(strings.Join(words, " "), `\n`, "\n"))
			// `printf` can write each word on a line of its own.
			if path.Base(c.tokens[a.idx]) == "printf" {
				out = append(out, strings.ReplaceAll(strings.Join(words, "\n"), `\n`, "\n"))
			}
		}
	}
	return out
}

// writesBesides adds to written what s writes other than by a redirection:
// `tee` writes its input to its operands, and a move or copy takes a written
// text with it. held is the texts each name was given that way, so that a copy
// finds what its target holds without reading the whole list again.
func writesBesides(s segment, written map[string][]string, held map[string]map[string]bool) map[string][]string {
	names := func(i int) []string {
		var out []string
		for _, t := range append([]string{s.tokens[i]}, s.written(i)...) {
			if name := spelledFile(t); t != "" && !unfixed(t) && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
		return out
	}
	add := func(i int, texts []string) {
		for _, name := range names(i) {
			if held[name] == nil {
				held[name] = map[string]bool{}
			}
			for _, text := range texts {
				tally(1)
				if written == nil {
					written = map[string][]string{}
				}
				if !held[name][text] {
					held[name][text] = true
					written[name] = append(written[name], text)
				}
			}
		}
	}
	for _, a := range commandSites(s) {
		last := len(s.tokens) - 1
		switch name := writerName(s.tokens[a.idx]); {
		case name == "tee":
			texts := handedText(s)
			feeds := append([]feed(nil), s.stdinIn...)
			if s.piped.list != nil {
				feeds = append(feeds, s.piped)
			}
			for _, f := range feeds {
				for i := f.lo; i < f.hi && i < len(f.list.segs); i++ {
					texts = append(texts, handedText(f.list.segs[i])...)
				}
			}
			for i := a.idx + 1; i <= last; i++ {
				if !strings.HasPrefix(s.tokens[i], "-") {
					add(i, texts)
				}
			}
		case slices.Contains(movers, name):
			var texts []string
			for i := a.idx + 1; i < last; i++ {
				for _, name := range names(i) {
					texts = append(texts, written[name]...)
				}
			}
			if last > a.idx+1 {
				add(last, texts)
			}
		}
	}
	return written
}

// streamSpellsHazard reports whether the text the script writes into the
// stream of a shell nothing names spells a hazard.
func (r Registry) streamSpellsHazard(segs []segment, asked int) bool {
	var texts []string
	seen := map[string]bool{}
	add := func(c segment) {
		tally(1)
		for _, text := range handedText(c) {
			if !seen[text] {
				seen[text] = true
				texts = append(texts, text)
			}
		}
	}
	// read is, per list, the place up to which its commands' texts are taken.
	read := map[*segList]int{}
	for _, s := range segs {
		if reads, guessed := readsScriptStream(s); !reads || !guessed {
			continue
		}
		add(s)
		feeds := append([]feed(nil), s.stdinIn...)
		if s.piped.list != nil {
			feeds = append(feeds, s.piped)
		}
		for _, f := range feeds {
			for i := max(f.lo, read[f.list]); i < f.hi && i < len(f.list.segs); i++ {
				add(f.list.segs[i])
			}
			read[f.list] = max(read[f.list], f.hi)
		}
	}
	return r.textSpellsHazard(texts, asked)
}

// textSpellsHazard reports whether texts the script writes, which may be in
// any language, hold a command the reading refuses. A text that does not split
// as shell holds none.
func (r Registry) textSpellsHazard(texts []string, asked int) bool {
	var shell []string
	for _, text := range texts {
		if _, err := tokenize(text); err == nil {
			shell = append(shell, text)
		}
	}
	if asked >= maxPayloadDepth || len(shell) == 0 {
		return false
	}
	v, err := r.judgeCalls(strings.Join(shell, "\n"), nil, &scriptRun{depth: maxPayloadDepth - 1, asked: asked + 1}, false)
	if err != nil {
		return false
	}
	if len(v.blockers) > 0 || len(v.unnamedBlockers) > 0 {
		return true
	}
	for _, sig := range v.signals {
		if sig.id == interpreterStreamEntryID && !sig.guessed {
			return true
		}
	}
	return false
}

// writtenSpellsHazard reports a file the script writes a hazard's text into
// and then runs as a program it names no other way, by the name it spells. It
// reports over once the texts it has asked about pass what one command's
// scripts may hold.
func (r Registry) writtenSpellsHazard(segs []segment, asked int) (found string, ok, over bool) {
	var written map[string][]string
	held, judged := map[string]map[string]bool{}, 0
	// handed is the texts written inside brace groups, and groups says where
	// each group open here starts in it.
	var handed []string
	var groups []int
	for _, s := range segs {
		var grouped []string
		for _, t := range s.tokens {
			if t == "{" {
				groups = append(groups, len(handed))
				continue
			}
			if t == "}" && len(groups) > 0 {
				grouped = handed[groups[len(groups)-1]:]
				groups = groups[:len(groups)-1]
			}
			break
		}
		if len(groups) > 0 {
			handed = append(handed, handedText(s)...)
		}
		for _, red := range s.redirects {
			if !writesOutput(red) {
				continue
			}
			texts := append(handedText(s), grouped...)
			if len(texts) == 0 {
				continue
			}
			name := red.target.text
			if !red.target.ok {
				name = red.target.raw
			}
			if written == nil {
				written = map[string][]string{}
			}
			written[spelledFile(name)] = append(written[spelledFile(name)], texts...)
		}
		if written == nil {
			written = writesBesides(s, written, held)
			continue
		}
		first := -1
		for _, a := range commandSites(s) {
			if anyProgram(s.tokens[a.idx]) && (first < 0 || a.idx < first) {
				first = a.idx
			}
		}
		for i := first; first >= 0 && i < len(s.tokens); i++ {
			tally(1)
			if i > first && (!strings.Contains(s.tokens[i], "/") || !standsAsProgram(s, i) && !wrapperStarts(s, first, i)) {
				continue
			}
			for _, t := range append([]string{s.tokens[i]}, s.written(i)...) {
				name := spelledFile(t)
				if t == "" || len(written[name]) == 0 {
					continue
				}
				for _, text := range written[name] {
					judged += len(text) + 1
				}
				if judged > maxScriptReadBytes {
					return "", false, true
				}
				if r.textSpellsHazard(written[name], asked) {
					return name, true, false
				}
				delete(written, name)
				delete(held, name)
			}
		}
		// After the check: a command that writes a file does not start it.
		written = writesBesides(s, written, held)
	}
	return "", false, false
}

// standsAsProgram reports whether word i can be the program of s: no word
// before it is a command of a name the script fixes. A word nothing fixes may
// be a wrapper that starts what follows it.
func standsAsProgram(s segment, i int) bool {
	for _, a := range commandSites(s) {
		// A number or a dash word is a wrapper's operand, no program.
		t := s.tokens[a.idx]
		if a.idx < i && !anyProgram(t) && !(t != "" && (t[0] == '-' || t[0] >= '0' && t[0] <= '9')) {
			return false
		}
	}
	return true
}

// unnamedBefore reports whether a command of s from word from up to word to is
// one nothing names.
func unnamedBefore(s segment, from, to int) bool {
	for _, a := range commandSites(s) {
		if a.idx >= from && a.idx < to && anyProgram(s.tokens[a.idx]) {
			return true
		}
	}
	return false
}

// wrapperStarts reports whether word i of s is a command once word first is
// written as the script names it, or as `sudo` where it gives no name.
func wrapperStarts(s segment, first, i int) bool {
	words, _ := s.programs(first)
	if len(words) == 0 {
		words = [][]string{{"sudo"}}
	}
	for _, w := range words {
		if len(w) == 1 && s.canSplit[first] {
			w = strings.Fields(w[0])
		}
		if len(w) == 0 {
			continue
		}
		for _, a := range commandSites(spliced(s, first, w)) {
			if a.idx == i+len(w)-1 {
				return true
			}
		}
	}
	return false
}
