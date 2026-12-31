package guard

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The lab store's rule reads where each command of a line runs by one walk
// (walkLine), which yields, for every command the reading holds, the
// directories it may run in and whether the line fixes them (dirPlace). The
// rule reads the line's text, each word it writes and each directory a cd
// names by those places alone.
//
// The walk follows the shell. A change of directory in a `( … )` group or a
// substitution holds in that shell only, and one in a `{ …; }` group for the
// rest of the line. A change that fails leaves the shell where it was, so a
// command after one may run in the directory before it too; one in a
// pipeline's command is read that way as well, since zsh runs a pipeline's
// last command in the shell itself and bash in a shell of its own. A loop's body is walked again
// from where it starts while a pass reaches a directory the passes before
// did not, so a relative cd a body repeats leaves the body, and what follows
// the loop, where the line does not fix, while one a group holds, or a pushd
// a popd undoes, leaves both where they were. A function's body runs where
// it is called, so from its definition on every command runs in each
// directory the line names from there. Text run later than where it stands
// (a trap's string, eval's, a shell's -c, the commands of a value run as the
// command word) runs in every directory the line names. Every reading of a
// command, the values the line gave in place among them, runs where the
// command does, so a value is judged where it is used, whatever command
// carries it there.

// dirPlace is where a command may run: each directory, an absolute path the
// line spells out or, where the line does not fix it, the text that spells
// it (`~someone`, `$ROOT/*`), which a relative name after it joins so the
// store's own suffix is read through it (labWordRests); fixed, whether the
// line fixes every one of them; full, whether more directories were reached
// than the walk follows, which leaves the place not fixed; anywhere, whether
// a cd with two operands (zsh's `cd old new`, which swaps old's text in the
// shell's directory for new's) may have taken the shell there, so it may
// stand in any directory and a relative write lands anywhere
// (labMatrixSwapReason).
type dirPlace struct {
	dirs     []string
	fixed    bool
	full     bool
	anywhere bool
}

// with is p with d among its directories.
func (p dirPlace) with(d string) dirPlace {
	if containsString(p.dirs, d) {
		return p
	}
	if len(p.dirs) >= maxStoreLineCDs {
		p.full, p.fixed = true, false
		return p
	}
	p.dirs = append(append([]string(nil), p.dirs...), d)
	return p
}

// merge is every directory p or q holds, fixed where both are.
func (p dirPlace) merge(q dirPlace) dirPlace {
	out := dirPlace{dirs: append([]string(nil), p.dirs...), fixed: p.fixed && q.fixed, full: p.full || q.full, anywhere: p.anywhere || q.anywhere}
	for _, d := range q.dirs {
		out = out.with(d)
	}
	if out.full {
		out.fixed = false
	}
	return out
}

// covers reports whether p already holds all q does: every directory, and
// no more fixed or followed than q is.
func (p dirPlace) covers(q dirPlace) bool {
	for _, d := range q.dirs {
		if !containsString(p.dirs, d) {
			return false
		}
	}
	return (q.fixed || !p.fixed) && (p.full || !q.full) && (p.anywhere || !q.anywhere)
}

// concrete is the directories of p the line spells out in full.
func (p dirPlace) concrete() []string {
	var out []string
	for _, d := range p.dirs {
		if concreteDir(d) {
			out = append(out, d)
		}
	}
	return out
}

// concreteDir reports whether d is an absolute path carrying no value the
// line does not fix.
func concreteDir(d string) bool {
	return filepath.IsAbs(d) && !strings.ContainsAny(d, "$`"+string([]byte{unknownMark, varMark}))
}

// joinDir is a relative name below a directory of a place: joined and
// cleaned where the line spells the directory out, and joined to its text,
// its lead kept, where it does not.
func joinDir(d, name string) string {
	if concreteDir(d) {
		return filepath.Join(d, filepath.FromSlash(name))
	}
	return filepath.FromSlash(cleanKeepingLead(filepath.ToSlash(d) + "/" + name))
}

// walkState is where the walk stands: place, where the line goes when each
// change of directory succeeds; extra, every directory the shell stood in
// before a change of directory, where it stays when that change fails, which
// each command after it may run in too and no later cd starts from; and the
// directory stack the line's own pushd commands built, nearest first (nil
// where the line did not build one, which a popd leaves unfixed).
type walkState struct {
	place dirPlace
	extra dirPlace
	stack []dirPlace
	// held is the extra a pass of a loop walked again started with: where
	// the shell stayed on an earlier pass, which that pass's relative cds
	// already started from, so a cd in this pass does not start from it
	// again (a climb a loop repeats from where it stayed would reach a
	// directory on every pass).
	held []string
	// been is every directory the shell has stood in on the line so far, the
	// one it started in included: where `$OLDPWD`, `~-` and a directory the
	// stack holds (`~1`) may lead (previousDirLead).
	been dirPlace
	// shadowed records that a cd, pushd or popd from here may not be the
	// builtin: the line or a file it sourced defined a function under that
	// name or disabled the builtin (shadowsBuiltin), or ran text the guard
	// could not read whole (an eval or a source that can cd), which can. A
	// cd then moves the shell nowhere the walk can fix. It is the walk's
	// state, so a shell of its own (`( … )`) that closes restores it, and a
	// definition in the line's own shell holds from the line's start
	// (lineShadowsFromStart), for a body or a pass written before it.
	shadowed bool
}

// at is every directory a command may run in from s.
func (s walkState) at() dirPlace {
	if len(s.extra.dirs) == 0 {
		return s.place
	}
	return s.place.merge(s.extra)
}

// shellFrame is a shell of its own the walk is in (segment.shells), with the
// state its commands started from, which its close restores.
type shellFrame struct {
	id    int
	saved walkState
}

// maxWalkPasses is the walk's one budget: the passes it walks a loop's body
// again in, or runs a loop's lone command again in (repeatEffect), counted
// across the whole line, every loop and every string a command runs
// included. A loop nested in another starts no budget of its own, so the
// cost of a line grows with its length, never with how deep its loops nest.
// Once it is spent, no body is walked again: a loop then ends where the line
// does not fix, with more directories reached than the walk follows.
const maxWalkPasses = 4 * maxStoreLineCDs

// maxWalkDepth is how many folders deep a directory the walk follows may be.
// A change of directory that leads deeper is one more directory than the walk
// follows (dirPlace.full), so however many relative cds a line repeats outside
// any loop (`case $x in a) cd d;; esac` over and over), every directory a word
// is read in holds at most this many components, and reading the line costs
// at most a fixed multiple of its length: each word in at most
// maxStoreLineCDs directories of at most maxWalkDepth folders.
const maxWalkDepth = 4 * maxStoreLineCDs

// walkDepth is how many folders deep d is: its components after the root, or
// after the text that spells it where the line does not fix it.
func walkDepth(d string) int {
	return strings.Count(filepath.ToSlash(d), "/")
}

// loopFrame is a loop the walk is in: the position its body starts at, and
// the state the body was entered with and the shells open there.
type loopFrame struct {
	body   int
	entry  *walkState
	frames []shellFrame
	// held is the walk's held extra where the loop was entered, which it
	// takes back when the loop ends (walkState.held).
	held []string
}

// lineWalk is the walk of one line's commands (segs, the commands Check
// reads): the place of each, and everywhere, the union of every place, where
// text run later runs.
type lineWalk struct {
	rc        *readCtx
	segs      []segment
	command   string
	homeNamed bool
	// shellDirNamed says the line names the shell's own directory
	// (namesShellDir), so a cd operand the walk does not fully resolve may
	// lead anywhere (operandOpen).
	shellDirNamed bool
	// plainLex is the line's commands as lexPlacedCommands reads them, read
	// once for every cd that asks (stoodInValue), with plainRead whether it
	// has been and plainOK whether the line reads plainly; plainText is the
	// line it reads, with each `$(pwd)` written as `${PWD}`.
	plainLex  []placedCommand
	plainRead bool
	plainOK   bool
	plainText string
	// runs is lineRuns' answer, with runsRead whether it has been read.
	runs, runsRead bool
	// derived is shellDirDerived's answer for each operand text asked
	// about, derivedVars what the line gives each name it has read
	// (lineAssignedTexts), and derivedLeft what is left of the budget of
	// names those readings may visit (maxDerivedVisits).
	derived     map[string]bool
	derivedVars map[string]derivedVar
	derivedLeft int
	// mktempOnly is lineMktempOnly's answer, with mktempRead whether it has
	// been read.
	mktempOnly, mktempRead bool
	// relSubst is lineSubstRelative's answer, with relRead whether it has
	// been read.
	relSubst, relRead bool
	known             bool
	home              string
	searched          bool
	places            []dirPlace
	seen              []bool
	readings          map[int][]int
	own               []int
	everywhere        dirPlace
	all               dirPlace
	start             dirPlace
	// sourcedPath records that a file the line sourced set PATH, which a
	// later source's search reads (sourcedPathNames).
	sourcedPath bool
	// shadowedFromStart is lineShadowsFromStart's answer for the line.
	shadowedFromStart bool
	// cdable records that the line can set zsh's CDABLE_VARS
	// (lineSetsCdableVars), under which a relative cd operand can be a
	// parameter's value.
	cdable bool
	// splitsNames is lineSplitsNames of the line and definesAlias
	// lineDefinesAlias of it, each read once for the walk.
	splitsNames, definesAlias bool
	// aliases is each alias the line has defined so far, by name.
	aliases map[string]string
	// arrays is arrayNamed's answer for each name it has been asked about.
	arrays map[string]bool
	// passes is what is left of the walk's budget (maxWalkPasses).
	passes int
	// skip is the directories of the extra the command walked now does not
	// start a relative cd from (walkState.held, an && list's failed cds).
	skip []string
}

// walkLine walks segs, the commands of command as Check reads them, from the
// session's own directory. homeNamed says the line names abcd's home folder:
// a cd whose operand the line does not fix and spells no lab store suffix
// may then enter that folder too, so a relative cd after it joins it. Where
// the session's directory is not known, no place is fixed and none holds a
// directory.
func walkLine(rc *readCtx, segs []segment, command string, homeNamed bool) *lineWalk {
	w := &lineWalk{rc: rc, segs: segs, command: command, homeNamed: homeNamed, shellDirNamed: namesShellDir(command),
		places: make([]dirPlace, len(segs)), seen: make([]bool, len(segs)), readings: map[int][]int{}, passes: maxWalkPasses}
	if rc == nil || rc.files == nil || rc.files.dir == "" || !filepath.IsAbs(rc.files.dir) {
		return w
	}
	w.known = true
	w.home = rc.files.shellHome()
	// A cd searches CDPATH where the session's environment holds one, or
	// where the line can set one, however it spells the name (`CD\PATH=`,
	// `'CD''PATH'=`) or through a name it does not fix (lineSetsCdpath). A
	// word that only prints the name sets nothing.
	w.searched = rc.files.cdpath != "" || lineSetsCdpath(segs)
	w.cdable = lineSetsCdableVars(segs)
	w.splitsNames = lineSplitsNames(segs)
	w.definesAlias = lineDefinesAlias(segs)
	w.start = dirPlace{dirs: []string{rc.files.dir}, fixed: true}
	w.shadowedFromStart = lineShadowsFromStart(segs)
	// Each reading of a command (its values in place, the command a fixed
	// output makes) runs where that command does; every other command with
	// a carrier is a string that command runs.
	root := make([]int, len(segs))
	payloads := map[int][]int{}
	var carriers []int
	for j, s := range segs {
		root[j] = j
		c := s.carrier - 1
		switch {
		case s.carrier == 0:
			w.own = append(w.own, j)
		case c < 0 || c >= j:
			if _, ok := payloads[-1]; !ok {
				carriers = append(carriers, -1)
			}
			payloads[-1] = append(payloads[-1], j)
		case s.valuesPlaced || s.fromFixedOutput:
			root[j] = root[c]
			w.readings[root[c]] = append(w.readings[root[c]], j)
		default:
			if _, ok := payloads[c]; !ok {
				carriers = append(carriers, c)
			}
			payloads[c] = append(payloads[c], j)
		}
	}
	end := w.walkSeq(w.own, walkState{place: w.start, extra: dirPlace{fixed: true}, been: w.start, shadowed: w.shadowedFromStart})
	w.functionsRunLater()
	// Text run later runs in every directory the line names, where it ends
	// included.
	w.everywhere = w.start.merge(end.at())
	for _, k := range w.own {
		w.everywhere = w.everywhere.merge(w.places[k])
	}
	// A string a command runs is walked from there, and one a string runs
	// from there and where the string that runs it stands; what the walk of
	// a string reaches inside it holds for that string alone.
	line := w.everywhere
	for _, c := range carriers {
		entry := line
		if c >= 0 && segs[c].carrier != 0 && w.seen[c] {
			entry = entry.merge(w.places[c])
		}
		w.walkSeq(payloads[c], walkState{place: entry, extra: dirPlace{fixed: true}, been: entry, shadowed: w.shadowedFromStart})
	}
	for j := range segs {
		switch {
		case root[j] != j && w.runsValue(root[j]):
			// The commands of a value run as the command word run later
			// than where the value stands.
			w.places[j], w.seen[j] = w.everywhere, true
		case root[j] != j && w.seen[root[j]]:
			w.places[j], w.seen[j] = w.places[root[j]], true
		case !w.seen[j]:
			w.places[j], w.seen[j] = w.everywhere, true
		}
	}
	w.all = w.everywhere
	for _, p := range w.places {
		w.all = w.all.merge(p)
	}
	return w
}

// runsValue reports whether the command at k runs a word the line does not
// fix as its program, whose readings run the value's commands.
func (w *lineWalk) runsValue(k int) bool {
	for _, a := range arrivalsOf(w.segs[k]) {
		if !a.wrapper {
			return isUnknown(w.segs[k].tokens[a.idx])
		}
	}
	return false
}

// record adds p to the place of the command at k.
func (w *lineWalk) record(k int, p dirPlace) {
	if w.seen[k] {
		w.places[k] = w.places[k].merge(p)
		return
	}
	w.places[k], w.seen[k] = p, true
}

// functionsRunLater places every command from the first function definition
// on in each directory the line names from there, not fixed, where those
// commands do not all run in one directory the line fixes: the body runs
// wherever it is called. Where a body holds a cd, a pushd, a popd or a
// chdir, which it can run with the operands its call gives, the shell may
// stand anywhere there (dirPlace.anywhere).
func (w *lineWalk) functionsRunLater() {
	at := -1
	for p, k := range w.own {
		if s := w.segs[k]; len(s.definesFunction) > 0 || s.anonymousFunction || s.functionUnread {
			at = p
			break
		}
	}
	if at < 0 {
		return
	}
	u := w.places[w.own[at]]
	end := -1
	for _, k := range w.own[at:] {
		u = u.merge(w.places[k])
		// A body runs from its definition to its closing brace (to the
		// end of the line where that is not certain); the next body is
		// looked for only past it, so the line is read once.
		if s := w.segs[k]; k > end && (len(s.definesFunction) > 0 || s.anonymousFunction || s.functionUnread) {
			end = len(w.segs) - 1
			if _, hi, certain := functionBody(w.segs, k, func(int) bool { return true }); certain && !s.functionUnread {
				end = hi
			}
		}
		if k > end {
			continue
		}
		// A cd a function's body runs moves the shell wherever the
		// function is called from, with operands that call gives.
		for _, a := range arrivalsOf(w.segs[k]) {
			if n := strings.ToLower(path.Base(w.segs[k].tokens[a.idx])); !a.wrapper && (n == "chdir" || containsString(directoryChanges, n)) {
				u.anywhere = true
			}
		}
	}
	if u.fixed && len(u.dirs) == 1 && !u.anywhere {
		return
	}
	u.fixed = false
	for _, k := range w.own[at:] {
		w.places[k] = u
	}
}

// walkSeq walks the commands at order, one shell's text in order, from
// entry, recording where each runs, and returns where the text ends.
func (w *lineWalk) walkSeq(order []int, entry walkState) walkState {
	at := map[int]int{}
	for p, k := range order {
		at[k] = p
	}
	before := w.repeatBefore(order)
	cur := entry
	var frames []shellFrame
	// last is the shells frames were entered for (enterShells).
	var last []int
	var loops []loopFrame
	// chain is the extra where the && list the command is in began, and
	// where each command in it whose success does not say where it left the
	// shell may have left it: a command `&&` joins to the one before runs
	// only where that one succeeded, so a cd in it does not start from where
	// an earlier cd in the list left the shell by failing, where that cd's
	// failure ends the list (stopsListOnFailure).
	var chain []string
	for p := 0; p < len(order); p++ {
		k := order[p]
		s := w.segs[k]
		cur, frames = enterShells(cur, frames, s.shells, last)
		last = s.shells
		if n := len(loops); n > 0 && loops[n-1].body == p && loops[n-1].entry == nil {
			st := cur
			loops[n-1].entry, loops[n-1].frames, loops[n-1].held = &st, append([]shellFrame(nil), frames...), st.held
		}
		w.record(k, w.runsIn(k, cur.at()))
		if len(s.tokens) > 0 {
			switch loopWord(s.tokens) {
			case "for", "foreach", "select":
				body := p
				if m, _ := loopBody(w.command, w.segs, k); m != k {
					if b, ok := at[m]; ok {
						body = b
					}
				}
				loops = append(loops, loopFrame{body: body})
			case "while", "until", "repeat":
				loops = append(loops, loopFrame{body: p})
			case "done":
				n := len(loops)
				// A done straight after do is a command of that name
				// (`do \done`): a loop's body is never empty.
				if n == 0 || s.tokens[0] != "done" {
					break
				}
				f := &loops[n-1]
				if f.entry == nil {
					loops = loops[:n-1]
					break
				}
				place, extra := f.entry.place.merge(cur.place), f.entry.extra.merge(cur.extra)
				if f.entry.place.covers(cur.place) && f.entry.extra.covers(cur.extra) {
					cur.place, cur.extra, cur.held = place, extra, f.held
					loops = loops[:n-1]
					break
				}
				// A pass that ends where the pass before did not start runs
				// the next from there too: the body is walked again from
				// every directory reached, until a pass reaches none more or
				// more than the walk follows. A pass whose cds do not lead
				// back to where it started leaves the body, and what follows
				// it, where the line does not fix.
				if !f.entry.place.covers(cur.place) {
					place.fixed = false
				}
				if !w.spend() || place.full || extra.full {
					place.fixed, place.full = false, true
					cur.place, cur.extra, cur.held = place, extra, f.held
					// The passes not walked run the body from where the
					// last one left the shell too: each of its commands
					// may run in every directory reached, unfixed.
					for q := f.body; q < p; q++ {
						w.record(order[q], cur.at())
					}
					loops = loops[:n-1]
					break
				}
				next := walkState{place: place, extra: extra, stack: f.entry.stack, held: extra.dirs, been: cur.been.merge(place),
					shadowed: f.entry.shadowed || cur.shadowed}
				f.entry = &next
				cur, frames = next, append([]shellFrame(nil), f.frames...)
				last = nil
				p = f.body - 1
				continue
			}
			if n := len(loops); n > 0 && loops[n-1].body == p && loops[n-1].entry == nil {
				st := cur
				loops[n-1].entry, loops[n-1].frames, loops[n-1].held = &st, append([]shellFrame(nil), frames...), st.held
			}
		}
		if !s.afterAnd {
			chain = cur.extra.dirs
		}
		w.skip = w.skip[:0]
		for _, d := range cur.extra.dirs {
			if containsString(cur.held, d) || s.afterAnd && !containsString(chain, d) {
				w.skip = append(w.skip, d)
			}
		}
		stayed := cur.extra.dirs
		if w.repeated(order, p, before) {
			cur = w.repeatEffect(k, cur)
		} else {
			cur = w.effect(k, cur)
		}
		// Where the command's success does not say its cd took the shell (a
		// cd under `!`, reading a pipe, behind a wrapper, or any other
		// command), the && list goes on from where the shell stayed too.
		if !stopsListOnFailure(s) {
			for _, d := range cur.extra.dirs {
				if !containsString(stayed, d) && !containsString(chain, d) {
					chain = append(append([]string(nil), chain...), d)
				}
			}
		}
	}
	return cur
}

// stopsListOnFailure reports whether s is a change of directory whose
// success says it took the shell where it names: a plain cd, pushd or chdir,
// not under `!`, not reading a pipe and not behind a wrapper (`env cd`,
// `command -v cd`, `builtin cd`), so a command an `&&` joins to it runs only
// where it went. Any other command's success says nothing of where a cd in
// it left the shell.
func stopsListOnFailure(s segment) bool {
	if s.background || s.stdinStream {
		return false
	}
	arrivals := arrivalsOf(s)
	if len(arrivals) != 1 || arrivals[0].wrapper {
		return false
	}
	a := arrivals[0]
	switch strings.ToLower(path.Base(s.tokens[a.idx])) {
	case "cd", "pushd", "chdir":
	default:
		return false
	}
	return !containsString(s.tokens[:a.idx], "!")
}

// repeated reports whether the command at order[p] is the whole body of a
// loop written with no do (zsh's `repeat 3 cd ..`, `for i (1 2) cd ..`),
// which runs it again on every pass.
func (w *lineWalk) repeated(order []int, p int, before []int) bool {
	s := w.segs[order[p]]
	if len(s.tokens) > 2 && loopWord(s.tokens) == "repeat" {
		return true
	}
	// Only the loop's own list, in a group of its own, stands between: the
	// command looked at is the nearest before it that is a for loop's or
	// stands in no deeper shell (repeatBefore).
	q := before[p]
	if q < 0 {
		return false
	}
	k := order[q]
	t := w.segs[k]
	switch loopWord(t.tokens) {
	case "for", "foreach", "select":
		m, _ := loopBody(w.command, w.segs, k)
		return m == k && len(s.shells) == len(t.shells)
	}
	return false
}

// repeatBefore is, for each command in order, the position of the nearest
// command before it that is a for, foreach or select loop's, or that stands
// in no more shells than it does, -1 where none is: the one repeated reads.
// It is found for every command in one pass, the shallower ones through a
// stack of the positions whose shells no later command so far was as
// shallow as.
func (w *lineWalk) repeatBefore(order []int) []int {
	out := make([]int, len(order))
	var stack []int
	lastLoop := -1
	for p, k := range order {
		depth := len(w.segs[k].shells)
		for len(stack) > 0 && len(w.segs[order[stack[len(stack)-1]]].shells) > depth {
			stack = stack[:len(stack)-1]
		}
		near := -1
		if len(stack) > 0 {
			near = stack[len(stack)-1]
		}
		out[p] = max(near, lastLoop)
		stack = append(stack, p)
		switch loopWord(w.segs[k].tokens) {
		case "for", "foreach", "select":
			lastLoop = p
		}
	}
	return out
}

// repeatEffect is where the shell stands after the command at k runs on
// every pass of a loop: each pass from where the one before left it, while
// a pass reaches a directory the passes before did not, a place the line
// does not fix once one does.
func (w *lineWalk) repeatEffect(k int, cur walkState) walkState {
	held := cur.held
	for pass := 0; w.spend(); pass++ {
		if pass > 0 {
			w.skip = append(w.skip[:0], cur.held...)
			// Each pass runs the command from where the one before left
			// the shell.
			w.record(k, w.runsIn(k, cur.at()))
		}
		next := w.effect(k, cur)
		place, extra := cur.place.merge(next.place), cur.extra.merge(next.extra)
		cur.shadowed = cur.shadowed || next.shadowed
		if cur.place.covers(place) && cur.extra.covers(extra) {
			cur.held = held
			return cur
		}
		if !cur.place.covers(next.place) {
			place.fixed = false
		}
		cur = walkState{place: place, extra: extra, stack: next.stack, held: extra.dirs, been: next.been.merge(place), shadowed: cur.shadowed}
	}
	cur.place.fixed, cur.place.full, cur.held = false, true, held
	w.record(k, w.runsIn(k, cur.at()))
	return cur
}

// spend takes one pass from the walk's budget, and reports whether one was
// left to take.
func (w *lineWalk) spend() bool {
	if w.passes <= 0 {
		return false
	}
	w.passes--
	return true
}

// enterShells moves the walk into the shells a command runs in: each shell
// the walk is in that the command is not closes, restoring the state its
// commands started from, and each it opens starts from the state now.
//
// last is the shells the frames were entered for, nil where not known: where
// shells is a view of the same list (the tokenizer hands nested commands
// views of one list), the two agree as far as both reach without a compare,
// so a line of deeply nested commands is walked in a time that grows with
// its length.
func enterShells(cur walkState, frames []shellFrame, shells, last []int) (walkState, []shellFrame) {
	n := 0
	if len(last) == len(frames) && len(last) > 0 && len(shells) > 0 && &last[0] == &shells[0] {
		n = min(len(frames), len(shells))
	}
	for n < len(frames) && n < len(shells) && frames[n].id == shells[n] {
		n++
	}
	if n < len(frames) {
		cur = frames[n].saved
		frames = frames[:n]
	}
	for _, id := range shells[n:] {
		frames = append(frames, shellFrame{id: id, saved: cur})
	}
	return cur, frames
}

// readingsOf is the command at k and each reading of it.
func (w *lineWalk) readingsOf(k int) []segment {
	out := []segment{w.segs[k]}
	if w.segs[k].gluedWhole != nil {
		out = append(out, *w.segs[k].gluedWhole)
	}
	for _, j := range w.readings[k] {
		out = append(out, w.segs[j])
		if w.segs[j].gluedWhole != nil {
			out = append(out, *w.segs[j].gluedWhole)
		}
	}
	return out
}

// runsIn is where the command at k runs from p: the directory a wrapper's
// folder option in any reading of it names (readFolders), where one names one,
// and p otherwise. p stays read beside the folder named behind sudo and
// unshare, which may be refused the change, and behind options that name no
// folder the line spells.
func (w *lineWalk) runsIn(k int, p dirPlace) dirPlace {
	var out *dirPlace
	for _, s := range w.readingsOf(k) {
		for _, f := range readFolders(s).given {
			dirs, fixed := w.target(s, f.val, false, p)
			q := dirPlace{dirs: dirs, fixed: fixed && p.fixed, anywhere: p.anywhere}
			if !f.env || !f.spelled {
				q = p.merge(q)
			}
			if out != nil {
				q = out.merge(q)
			}
			out = &q
		}
	}
	if out == nil {
		return p
	}
	return *out
}

// effect is where the walk stands after the command at k: each directory a
// cd, pushd or chdir in any reading of it enters, joined to those it stood
// in, since a cd that fails leaves the shell where it was; the directory a
// popd returns to; and, after a change of directory the line does not fix
// (an operand it does not fix, `cd -`, a cd searched through a CDPATH, an
// eval or a source, a word that may be one of them, a popd the line's own
// pushd did not prepare), a place not fixed. The directory after a cd is
// known only where the cd, as the line wrote it, has after its options
// exactly one operand that cannot split or vanish (oneKnownOperand); after
// any other cd (zsh's `cd old new` among them), after an eval that can run
// a cd (evalCanCd), a source or a word that may be one of them, the shell
// may stand anywhere (dirPlace.anywhere),
// whatever the operands spell, and so it may after any cd from there. The
// command an env -C runs is placed in the directory env names, and nothing
// after it is.
func (w *lineWalk) effect(k int, cur walkState) walkState {
	next := cur
	unfixed, pushed, popped, swapped := false, false, false, false
	var entered []string
	// An operand the line gives a value is judged by the value, as the same
	// operand written in the cd is: where a reading with the line's values
	// in place changes directory, the split reading's operands are not
	// read.
	byValue := false
	// A command word the line gives a value is judged by the value, as an
	// operand is: where a reading with the line's values in place names the
	// command, the split reading's unknown word is not read as a cd, and
	// each reading that names one is read as the command it names.
	cmdByValue := false
	for _, j := range w.readings[k] {
		if w.segs[j].valuesPlaced && changesDirectory(w.segs[j]) {
			byValue = true
		}
		if !w.segs[j].valuesPlaced {
			continue
		}
		for _, a := range arrivalsOf(w.segs[j]) {
			if a.wrapper {
				continue
			}
			cmdByValue = cmdByValue || !isUnknown(w.segs[j].tokens[a.idx])
			break
		}
	}
	// A relative operand is joined to every directory the shell may stand
	// in here (from): where each change of directory before it took the
	// shell, and where it stays when one of them did not happen (a cd behind
	// `||`, in a branch not taken, to a directory that is not there), but for
	// a climb above text the line does not fix from where it stays
	// (aboveLeadDropped).
	from := cur.at()
	if w.segs[k].brokenGroup {
		// A pattern group glued to a word that did not balance ran its
		// commands in this shell (segment.brokenGroup): from here the line
		// does not fix where it stands.
		unfixed = true
		if w.homeNamed && w.home != "" {
			entered = append(append(entered, from.dirs...), abcdhome.Path(w.home))
		}
	}
	for r, s := range w.readingsOf(k) {
		split := r == 0 || r == 1 && w.segs[k].gluedWhole != nil
		if shadowsBuiltin(s) && s.nest == 0 {
			// A function the line defines under cd, pushd, popd, builtin,
			// command or a command the sourced-file lists allow, or a
			// builtin it disables, stands for that command from here on: a
			// cd may move nothing, so a later write lands where the shell
			// already stood.
			next.shadowed = true
		}
		if next.shadowed {
			// From here a cd, pushd or popd may be a function that moves
			// nothing: whatever it enters, the shell may still stand
			// anywhere it stood.
			unfixed, swapped = true, true
		}
		if len(s.tokens) == 0 && len(s.redirects) > 0 && setsNames(w.segs, w.before(k), nullCmdNames) {
			// A command of redirections alone runs NULLCMD or
			// READNULLCMD, which the line can set to cd.
			unfixed, swapped = true, true
		}
		for _, a := range arrivalsOf(s) {
			tok := s.tokens[a.idx]
			name := strings.ToLower(path.Base(tok))
			if a.wrapper {
				continue
			}
			switch {
			case isUnknown(tok) && !(split && cmdByValue) && nameCouldBeAny(tok, append([]string{"chdir", "eval", "source", ".", "emulate", "builtin", "command", "exec"}, directoryChanges...)):
				// A word that may be a cd, an eval or a source runs a cd
				// whose operands the line does not give.
				unfixed, swapped = true, true
				next.shadowed = next.shadowed || s.nest == 0
			case name == "eval" || name == "emulate" && emulateRunsText(s, a.idx):
				// The text an eval runs, or zsh's `emulate … -c`, can hold a
				// cd whose operands the walk of this shell does not see. An
				// eval of one command's output alone leaves the place
				// unfixed (evalsOneOutput).
				unfixed = true
				if !(name == "eval" && !w.definesAlias && evalsOneOutput(s, a.idx)) && w.evalCanCd(s, a.idx) {
					swapped = true
					next.shadowed = next.shadowed || s.nest == 0
				}
			case name == "source" || name == ".":
				// So can the file a source runs, which the guard reads
				// where it can (sourceCanCd).
				unfixed = true
				if w.sourceCanCd(s, a.idx, k, from) {
					swapped = true
					next.shadowed = next.shadowed || s.nest == 0
				}
			case name == "alias":
				// An alias the line defines can stand for a word after it
				// (zsh's -g anywhere): a cd operand that names one goes
				// where its value does too.
				for _, t := range s.tokens[a.idx+1:] {
					if n, v, ok := strings.Cut(t, "="); ok && n != "" {
						if w.aliases == nil {
							w.aliases = map[string]string{}
						}
						w.aliases[n] = v
					}
				}
			case name == "popd":
				popped = true
			case name == "cd" || name == "pushd" || name == "chdir":
				c := cdOperand(s, a.idx)
				if name == "pushd" && !c.stays {
					pushed = true
				}
				if c.subst != nil || r == 0 && !w.oneKnownOperand(s, a.idx) {
					unfixed, swapped = true, true
				}
				if next.shadowed {
					// A cd a function may stand for can leave the shell
					// where it stood, whatever it names.
					entered = append(entered, from.dirs...)
				}
				for _, e := range c.enters {
					if unquotedNameOperand(s, e.i) && w.home != "" && !(split && byValue) && (isUnknown(s.tokens[e.i]) || strings.ContainsRune(s.tokens[e.i], varMark)) {
						// An unquoted name that is empty leaves a bare
						// cd, which enters the home directory. Where the
						// line gives the name a value, the reading with
						// that value in place says where the cd goes,
						// the home directory where it is empty, as it
						// does for a quoted name.
						entered = append(entered, filepath.Clean(w.home))
						unfixed = true
					}
					if e.i < len(s.tokens) && namedDirTilde(s.tokens[e.i]) {
						// zsh reads `~name` as a named directory or the
						// value of a parameter that opens with `/`,
						// which the line or a file it sourced can set.
						unfixed, swapped = true, true
					}
				}
				if (w.searched || w.cdable) && !(split && byValue) && cdpathSearched(s, c) {
					// On a line that sets CDPATH, or in a session that has
					// one, a relative operand is searched through it: the
					// cd can enter a directory of any folder it names.
					// Where the line gives the operand a value, the
					// reading with the value in place says whether it is
					// relative.
					unfixed, swapped = true, true
				}
				if split && byValue {
					continue
				}
				for _, e := range c.enters {
					// A pushd with no operand swaps in a directory the line
					// may not name.
					dirs, fixed := w.target(s, e.i, name != "pushd", cur.place)
					if len(cur.extra.dirs) > 0 {
						more, mfixed := w.target(s, e.i, name != "pushd", w.joinable(cur.extra))
						dirs = append(dirs, aboveLeadDropped(more)...)
						fixed = fixed && mfixed
					}
					entered = append(entered, dirs...)
					unfixed = unfixed || !fixed
					// With a second operand (zsh's `cd old new`) even a
					// first operand the walk reads exactly, `$PWD` or a
					// copy of it, is no return to where the shell stood.
					open := w.operandOpen(s, e.i, cur.place) || c.subst != nil && w.shellDirNamed
					if w.home != "" && open && (operandSubstituted(s, e.i) && (w.shellDirNamed || climbsAfter(s.tokens[e.i]) || w.lineSubstRelative()) && !w.lineMktempOnly() ||
						w.shellDirNamed && (c.subst != nil || w.shellDirDerived(operandTexts(s, e.i)...))) {
						// The cd reader fails closed. An operand holding a
						// command's output (other than mktemp's) where the
						// line names the shell's own directory, the operand
						// climbs after it, or a command the line
						// substitutes works from where the shell stands, or,
						// on a line that names that directory, now or
						// before, one whose value the walk does not fully
						// resolve and that can come from it (a modifier
						// other than a run of `:h`, a nested `${${…}}`, a
						// value set from a climb) can
						// lead to any directory: every folder from each
						// directory the line has stood in up to abcd's
						// home folder, and that folder, each with what the
						// operand spells after its last open component
						// joined, and the place is not fixed.
						stood := append(append(append([]string(nil), cur.at().dirs...), cur.been.dirs...), w.start.dirs...)
						// A copy, made by `$PWD` or `$(pwd)`, is read only
						// where the operand uses it as it is, untransformed
						// (a trim, `${old%/*}`, can climb to any folder
						// above), and only as the one operand of a cd: with a
						// second (zsh's `cd old new`) the shell goes where
						// that one says.
						rest, ok := "", false
						lone := c.subst == nil && e.i == len(s.tokens)-1
						if lone && !s.transformed[e.i] {
							rest, ok = w.stoodInValue(operandTexts(s, e.i)...)
						}
						if lone && !ok && w.pwdOperand(s, a.idx, e.i, name) {
							rest, ok = "", w.stoodInPlain()
						}
						if ok {
							// A plain copy of the shell's directory,
							// used as it is, is a directory the line
							// has stood in.
							for _, d := range stood {
								entered = append(entered, joinDir(d, rest))
							}
						} else {
							// Once more directories are reached than a place
							// holds (dirPlace.with), the place is full and
							// no further one is kept, so the walk stops there.
							// A bare cd (its options alone, `cd -e -P`)
							// has no operand to join.
							tail := ""
							if e.i < len(s.tokens) {
								tail = literalTail(s.tokens[e.i])
							}
							joined, kept := map[string]bool{}, 0
							enter := func(d string) bool {
								d = joinDir(d, tail)
								if !joined[d] {
									joined[d] = true
									entered = append(entered, d)
									if walkDepth(d) <= maxWalkDepth {
										kept++
									}
								}
								return kept <= maxStoreLineCDs
							}
							if enter(abcdhome.Path(w.home)) {
							bases:
								for _, d := range stood {
									for _, a := range homeAncestors(d) {
										if !enter(a) {
											break bases
										}
									}
								}
							}
						}
						unfixed = true
					}
					if rest, transformed, ok := previousDirLead(s, e.i); ok {
						// `$OLDPWD` and `~-` are where the shell stood
						// before its last cd, and `~1` a directory the
						// stack holds: any directory the line has stood in,
						// the one it started in among them, or, on a line
						// that names it or past the directories the walk
						// follows, abcd's home folder, so what follows is
						// joined to each.
						prev := append(append([]string(nil), cur.at().dirs...), cur.been.dirs...)
						if (w.homeNamed || cur.been.full) && w.home != "" {
							prev = append(prev, abcdhome.Path(w.home))
						}
						for _, d := range prev {
							entered = append(entered, joinDir(d, rest))
							if transformed {
								// A trim or another transform the reading
								// does not spell can lead to any folder
								// above it, up to abcd's home folder.
								for _, a := range homeAncestors(d) {
									entered = append(entered, joinDir(a, rest))
								}
							}
						}
						unfixed = true
					}
				}
			}
		}
	}
	if pushed {
		next.stack = append([]dirPlace{cur.place}, cur.stack...)
	}
	moved := false
	if popped && !pushed {
		if len(cur.stack) > 0 {
			next.place, next.stack, moved = cur.stack[0], cur.stack[1:], true
		} else {
			unfixed = true
		}
	}
	if len(entered) > 0 {
		to := dirPlace{fixed: from.fixed, anywhere: from.anywhere}
		if from.full {
			to.fixed = false
		}
		for _, d := range entered {
			// A directory deeper than the walk follows (maxWalkDepth) is one
			// more than it follows.
			if walkDepth(d) > maxWalkDepth {
				to.full, to.fixed = true, false
				continue
			}
			to = to.with(d)
		}
		next.place, moved = to, true
	}
	if moved {
		// A change that fails leaves the shell where it was.
		next.extra = cur.extra.merge(cur.place)
		next.been = cur.been.merge(next.place)
	}
	if unfixed {
		next.place.fixed = false
	}
	if swapped {
		next.place.anywhere = true
	}
	return next
}

// evalRunners is the names that, in the text an eval runs, can change the
// shell's directory, run more text that can, or change what a later word
// means: a cd, pushd, popd or chdir, an eval, a source, the builtins that
// run a command or text (builtin, command, exec, zsh's emulate), and those
// that define or remove an alias, a trap, a builtin, a function or a named
// directory, or set an option (alias, unalias, disable, enable, trap,
// autoload, zmodload, functions, hash, setopt). A plain eval that defines
// an alias (`eval alias x=cd`) holds a word of these, so a later eval that
// runs it is never read as plain text. Dropping `=` from the plain bytes
// would not do it: `trap cd DEBUG` and `disable cd` carry none.
var evalRunners = map[string]bool{
	"cd": true, "pushd": true, "popd": true, "chdir": true, "eval": true, "source": true, ".": true,
	"builtin": true, "command": true, "exec": true, "emulate": true,
	"alias": true, "unalias": true, "disable": true, "enable": true, "trap": true, "autoload": true,
	"zmodload": true, "functions": true, "hash": true, "setopt": true,
}

// evalCanCd reports whether the eval (or `emulate … -c`) at site of s can
// run a cd. It is an allow-list: the text leads nowhere only where every
// word of it is plain, made of letters, digits and `_ - . / = : , + %` between
// blanks and `; & | ( )`, and none is one of evalRunners, and the line has
// defined no alias. A quote, a backslash, a `$`, a backtick, a brace, a glob
// byte or a `~` anywhere in the text, or a word the line does not fix, can
// spell a cd (`c\d`, `c""d`, `x=cd; $x`), so it can.
func (w *lineWalk) evalCanCd(s segment, site int) bool {
	// An alias the line defines anywhere, in a body that runs after it
	// included, is expanded in the text.
	return w.definesAlias || evalTextCanCd(s, site)
}

// evalsOneOutput reports whether the eval at site of s runs the output of one
// command substitution and nothing else (`eval "$(brew shellenv)"`, `eval
// $(ssh-agent -s)`): its one operand is that substitution alone, with no
// variable or text beside it. The output can hold a cd, but a swap through
// it needs the command to print one that maps the shell into a lab's
// records, which no line written by mistake does (dcn-2612111628423022), so
// the walk reads it as a cd to a place the line does not fix, as it reads
// `cd $(…)`, not as one that may leave the shell anywhere.
func evalsOneOutput(s segment, site int) bool {
	i := site + 1
	if i != len(s.tokens)-1 || s.tokens[i] != unknownText || len(s.feeds[i]) == 0 {
		return false
	}
	_, isVar := s.variable[i]
	return !isVar && !s.globAt(i)
}

// evalTextCanCd is evalCanCd's reading of the text alone.
func evalTextCanCd(s segment, site int) bool {
	for _, t := range s.tokens[site+1:] {
		if isUnknown(t) || strings.ContainsRune(t, varMark) {
			return true
		}
		for _, f := range strings.FieldsFunc(t, func(r rune) bool { return strings.ContainsRune(" \t\n;&|()", r) }) {
			for i := 0; i < len(f); i++ {
				if !plainEvalByte(f[i]) {
					return true
				}
			}
			if evalRunners[strings.ToLower(path.Base(f))] {
				return true
			}
		}
	}
	return false
}

// plainEvalByte reports whether c is a byte evalCanCd reads as plain text.
func plainEvalByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("_-./=:,+%", c) >= 0
}

// emulateRunsText reports whether zsh's `emulate` at site of s runs text, as
// an eval does: an option word holding `c` (`-c`, `-Lc`), or a word the line
// does not fix, which may be one.
func emulateRunsText(s segment, site int) bool {
	for _, t := range s.tokens[site+1:] {
		if isUnknown(t) || len(t) > 1 && t[0] == '-' && t != "--" && strings.ContainsRune(t, 'c') {
			return true
		}
	}
	return false
}

// oneKnownOperand reports whether the cd, pushd or chdir at site of s, as the
// line wrote it, has after its options exactly one operand that cannot split
// into two: a literal word, a quoted word, a quoted expansion of one value,
// or a word whose only unquoted expansions are plain names (`$REPO`,
// `${HOME}/src`) or command substitutions (`$(git rev-parse
// --show-toplevel)`, `$(mktemp -d)`; segment.nameSplit). zsh prints such a
// name as one word or, empty, as none, which leaves a bare cd that enters
// the home directory (unquotedNameOperand); where bash splits it, bash 3.2's
// cd enters the first field and bash 5's refuses the second, and neither
// swaps as zsh's `cd old new` does. A substitution's output leaves the
// place unfixed, not anywhere (dcn-2612111628423022): the rule catches a
// mistake.
// Two or more words (a brace expansion makes them), any other unquoted
// expansion (`$@`, `$!`, arithmetic, `$=e`, `${e:-x}`, `$e:h`), a glob, `"$@"` or any other `@` or `${(…)}`
// expansion, a name the line makes an array (bash expands a quoted one to
// the first element) or that zsh keeps as one (unquotedArrayNames), and a
// plain name on a line that can turn on zsh's word splitting
// (lineSplitsNames) are not. A cd with no operand enters the home
// directory, which the walk reads as before.
func (w *lineWalk) oneKnownOperand(s segment, site int) bool {
	i := site + 1
	for ; i < len(s.tokens); i++ {
		t := s.tokens[i]
		if t == "--" {
			i++
			break
		}
		if len(t) < 2 || t[0] != '-' || strings.Trim(t[1:], "LPe@qsn") != "" {
			break
		}
	}
	switch len(s.tokens) - i {
	case 0:
		return true
	case 1:
	default:
		return false
	}
	if s.canSplit[i] && (!s.nameSplit[i] || w.splitsNames) || s.globAt(i) {
		return false
	}
	tok := s.tokens[i]
	if !isUnknown(tok) && !strings.ContainsRune(tok, varMark) {
		return true
	}
	for _, t := range s.spelled[i] {
		if strings.ContainsAny(t, "@") || strings.Contains(t, "${(") {
			return false
		}
		for _, n := range textVarNames(t) {
			if w.arrayNamed(n) || s.canSplit[i] && unquotedArrayNames[n] {
				return false
			}
		}
	}
	return true
}

// unquotedArrayNames is the names zsh keeps as an array or an associative
// array of its own, which unquoted print one word per element: every
// lower-case name of dotenvForbidden (zsh's `path`, `argv`, `pipestatus`,
// `commands`; its few lower-case scalars are among them too, which costs a
// cd on `$prompt` or `$status` nothing it needs) but `_`, the last word of
// the command before, a scalar in both shells (`mkdir -p build && cd $_`).
var unquotedArrayNames = func() map[string]bool {
	out := map[string]bool{}
	for n := range dotenvForbidden {
		if strings.ToLower(n) == n && n != "_" {
			out[n] = true
		}
	}
	return out
}()

// lineSplitsNames reports whether the line can turn on zsh's word
// splitting, under which an unquoted name splits as bash splits it and a cd
// can take a second operand, or its GLOB_SUBST, under which a value holding a
// pattern matches several names: any word naming SH_WORD_SPLIT or GLOB_SUBST
// in any case or spelling (`setopt shwordsplit`, `set -o sh_word_split`,
// `setopt globsubst`), an emulate, the
// options array assigned, or a set, setopt or unsetopt with an option
// cluster holding its letter (`set -y`) or a word the line does not fix.
func lineSplitsNames(segs []segment) bool {
	for _, s := range segs {
		if s.arrayOf == "options" {
			return true
		}
		tally(len(s.tokens))
		for _, t := range s.tokens {
			if f := strings.ToLower(strings.ReplaceAll(t, "_", "")); strings.Contains(f, "wordsplit") || strings.Contains(f, "globsubst") {
				return true
			}
			if n, _, _, _, ok := splitAssignment(t); ok && n == "options" {
				return true
			}
		}
		for _, a := range commandSites(s) {
			name := strings.ToLower(path.Base(s.tokens[a.idx]))
			if name == "emulate" {
				return true
			}
			if name != "setopt" && name != "unsetopt" && name != "set" {
				continue
			}
			for _, t := range s.tokens[a.idx+1:] {
				switch {
				case isUnknown(t) || strings.ContainsRune(t, varMark):
					return true
				case len(t) > 1 && (t[0] == '-' || t[0] == '+') && t != "--" && strings.ContainsRune(t[1:], 'y'):
					return true
				}
			}
		}
	}
	return false
}

// unquotedNameOperand reports whether the operand at token i of s splits or
// vanishes only through unquoted plain names or command substitutions
// (segment.nameSplit), which, empty, leave a bare cd: one that enters the
// home directory.
func unquotedNameOperand(s segment, i int) bool {
	return i >= 0 && i < len(s.tokens) && s.canSplit[i] && s.nameSplit[i]
}

// arrayNamed reports whether the line can make name an array: it assigns
// `name=(…)`, `name+=(…)` or an element (`name[…]=`), or a command that
// makes arrays (set, mapfile, …), a declaration or a read with an option
// word that makes one (`declare -a`, `typeset -A`, `read -a`), or a word the
// line does not fix, names it. A declaration with no such option (`export
// REPO=…`, `readonly ROOT=…`, `typeset -x REPO=…`) makes a scalar. It reads the line's text loosely and leans to yes,
// and reads it once for each name, kept for the line (arrays).
func (w *lineWalk) arrayNamed(name string) bool {
	if a, ok := w.arrays[name]; ok {
		return a
	}
	if w.arrays == nil {
		w.arrays = map[string]bool{}
	}
	a := w.arrayNamedOnce(name)
	w.arrays[name] = a
	return a
}

// arrayNamedOnce is arrayNamed's reading of the line for one name.
func (w *lineWalk) arrayNamedOnce(name string) bool {
	if strings.Contains(w.command, name+"=(") || strings.Contains(w.command, name+"+=(") || strings.Contains(w.command, name+"[") {
		return true
	}
	for _, s := range w.segs {
		maker, optioned := false, false
		for _, t := range s.tokens {
			// A word the line does not fix may be one of them.
			if arrayMakers[path.Base(t)] || isUnknown(t) {
				maker = true
				continue
			}
			// A read or a declaration makes its names arrays only with an
			// option that says so: bash's -a or -A, zsh's -a, -A or a
			// typeset -T's tied array.
			if arrayDeclarers[path.Base(t)] {
				optioned = true
				continue
			}
			if optioned && len(t) > 1 && t[0] == '-' && strings.ContainsAny(t, "aAT") {
				maker = true
			}
			if n, _, _ := strings.Cut(t, "="); maker && n == name {
				return true
			}
		}
	}
	return false
}

// arrayMakers is the commands that can make a name they are handed an array
// with no option saying so.
var arrayMakers = map[string]bool{
	"set": true, "mapfile": true, "readarray": true,
	"vared": true, "zparseopts": true, "getln": true,
}

// arrayDeclarers is the commands that make a name they are handed an array
// only under an option word holding a, A or T (arrayNamedOnce); without one
// they make a scalar, and integer and float make numbers.
var arrayDeclarers = map[string]bool{
	"read": true, "declare": true, "typeset": true, "local": true, "readonly": true, "export": true, "private": true,
}

// previousDirLead reports whether token i of s opens with a directory the
// shell stood in before, as the line wrote it: its previous directory,
// `$OLDPWD`, `${OLDPWD}` or `~-`, zsh's `:h` modifiers or a trim of `/*`
// after the name each the folder above (`$OLDPWD:h:h`, `${OLDPWD%/*}`), or
// a directory the stack holds (`~1`, `~-1`, `~+1`); the rest of the word
// after it, with a `..` for each folder above; and whether a transform the
// reading does not spell changes the value (segment.transformed).
func previousDirLead(s segment, i int) (rest string, transformed, ok bool) {
	if i < 0 || i >= len(s.tokens) {
		return "", false, false
	}
	texts := append([]string{s.tokens[i]}, s.spelled[i]...)
	for _, t := range texts {
		lead, rest, _ := strings.Cut(t, "/")
		heads, ok := dirVarHeads(lead, "OLDPWD")
		if !ok && !stackTilde(lead) || currentTilde(lead) {
			continue
		}
		return strings.Repeat("../", heads) + rest, s.transformed[i], true
	}
	return "", false, false
}

// dirVarHeads reads a word's lead as the variable name holding a directory:
// `$NAME` or `${NAME}`, with zsh's `:h` modifiers after the name
// (`$NAME:h:h`, `${NAME:h}`) or a trim of `/*` (`${NAME%/*}`,
// `${NAME%/*/*}`), each the folder above, as a `..` is. heads is how many.
func dirVarHeads(lead, name string) (heads int, ok bool) {
	var mods string
	switch {
	case strings.HasPrefix(lead, "${"+name) && strings.HasSuffix(lead, "}"):
		mods = lead[len("${"+name) : len(lead)-1]
		if trim, found := strings.CutPrefix(mods, "%"); found {
			for trim != "" {
				if !strings.HasPrefix(trim, "/*") {
					return 0, false
				}
				trim = trim[2:]
				heads++
			}
			return heads, heads > 0
		}
	case strings.HasPrefix(lead, "$"+name):
		mods = lead[len("$"+name):]
	default:
		return 0, false
	}
	for mods != "" {
		if !strings.HasPrefix(mods, ":h") {
			return 0, false
		}
		mods = mods[2:]
		heads++
	}
	return heads, true
}

// operandOpen reports whether the cd operand at s.tokens[i] is one the walk
// does not fully resolve: not a word the line fixes, nor a climb from the
// shell's directory read exactly (`$PWD:h:h`, `${PWD}/..`), nor one from
// its previous directory read so (`$OLDPWD:h`, `~-`). Only those exact,
// known forms keep the place; every other spelling of a value is open.
func (w *lineWalk) operandOpen(s segment, i int, from dirPlace) bool {
	if i < 0 || i >= len(s.tokens) {
		return false
	}
	if _, ok := fixedToken(s, i); ok {
		return false
	}
	if _, exact := w.pwdTarget(s, i, from); exact {
		return false
	}
	if _, transformed, ok := previousDirLead(s, i); ok && !transformed {
		return false
	}
	return true
}

// shellDirDerived reports whether a cd operand's value can come from the
// shell's own directory: the operand names it (namesShellDir), or uses a
// variable whose value the line gives from such text, through any number
// of other variables, or that a word of the line names otherwise (read w,
// for w in …, printf -v w), or the line holds a word that can set any
// variable (runs: lineRuns). It reads the line's text loosely and leans
// to yes. The answer for each text is kept for the line, and so is what
// the line gives each name, so a line of many cds over one wide value reads
// it once; the names one line's readings visit share one budget
// (maxDerivedVisits), and once it is spent every answer is yes.
func (w *lineWalk) shellDirDerived(words ...string) bool {
	if w.derived == nil {
		w.derived, w.derivedVars, w.derivedLeft = map[string]bool{}, map[string]derivedVar{}, maxDerivedVisits
	}
	for _, word := range words {
		d, ok := w.derived[word]
		if !ok {
			d = w.derivedFrom(word)
			w.derived[word] = d
		}
		if d {
			return true
		}
	}
	return false
}

// maxDerivedVisits is how many names shellDirDerived's readings of one line
// may visit, across every operand it is asked about, before it answers yes
// for every one: the reading's cost then grows with the line's length.
const maxDerivedVisits = 4096

// derivedVar is what a line gives one name, as shellDirDerived reads it:
// whether a word names it otherwise than by an assignment (named), whether
// a value it is given names the shell's own directory, and the variable
// names its values use, each once, in the order they first stand.
type derivedVar struct {
	named, shellDir bool
	names           []string
}

// derivedFrom is shellDirDerived for one text.
func (w *lineWalk) derivedFrom(word string) bool {
	runs := w.lineRuns()
	if namesShellDir(word) {
		return true
	}
	first := textVarNames(word)
	if len(first) > 0 && runs {
		return true
	}
	seen := map[string]bool{}
	var visit func(names []string, depth int) bool
	visit = func(names []string, depth int) bool {
		for _, name := range names {
			if seen[name] {
				continue
			}
			seen[name] = true
			tally(1)
			if w.derivedLeft--; w.derivedLeft < 0 {
				return true
			}
			v, ok := w.derivedVars[name]
			if !ok {
				values, named := lineAssignedTexts(w.command, name)
				v.named = named
				in := map[string]bool{}
				for _, t := range values {
					if namesShellDir(t) {
						v.shellDir = true
					}
					for _, n := range textVarNames(t) {
						if !in[n] {
							in[n] = true
							v.names = append(v.names, n)
						}
					}
				}
				w.derivedVars[name] = v
			}
			if v.named || v.shellDir {
				return true
			}
			// A value that uses a name, read deeper than the walk follows
			// or on a line that can set any variable, can be anything.
			if len(v.names) > 0 && (runs || depth+1 > 8) {
				return true
			}
			if visit(v.names, depth+1) {
				return true
			}
		}
		return false
	}
	return visit(first, 0)
}

// operandTexts is token i of s as the reading holds it and each text it can
// print as the line wrote it (segment.spelled).
func operandTexts(s segment, i int) []string {
	if i < 0 || i >= len(s.tokens) {
		// A bare cd's entry stands past its last word.
		return nil
	}
	return append([]string{s.tokens[i]}, s.spelled[i]...)
}

// operandSubstituted reports whether token i of s holds a command's output:
// more unknown marks than the variables its spelling uses (segment.spelled
// drops a substitution's mark and keeps a variable's text).
func operandSubstituted(s segment, i int) bool {
	if i < 0 || i >= len(s.tokens) || !isUnknown(s.tokens[i]) {
		return false
	}
	marks := strings.Count(s.tokens[i], string(rune(unknownMark)))
	spelled := s.spelled[i]
	if len(spelled) == 0 {
		return true
	}
	for _, t := range spelled {
		if strings.Count(t, "$") < marks {
			return true
		}
	}
	return false
}

// climbsAfter reports whether a word climbs after an unknown part: a `..`
// component after its first unknown mark.
func climbsAfter(word string) bool {
	i := strings.IndexByte(word, unknownMark)
	if i < 0 {
		return false
	}
	for _, c := range strings.Split(filepath.ToSlash(word[i+1:]), "/") {
		if c == ".." {
			return true
		}
	}
	return false
}

// lineSubstRelative reports whether a command the line substitutes (`$(…)`
// or backticks) names a path from where the shell stands: a word that is
// `.` or `..`, or opens `./` or `../`, or holds `/..`. A body the scan does
// not close counts. Read once for every cd that asks.
func (w *lineWalk) lineSubstRelative() bool {
	if w.relRead {
		return w.relSubst
	}
	w.relRead = true
	var bodies []string
	text := w.command
	for {
		i := strings.IndexAny(text, "$`")
		if i < 0 {
			break
		}
		if text[i] == '`' {
			j := strings.IndexByte(text[i+1:], '`')
			if j < 0 {
				w.relSubst = true
				return true
			}
			bodies = append(bodies, text[i+1:i+1+j])
			text = text[i+j+2:]
			continue
		}
		if i+1 >= len(text) || text[i+1] != '(' {
			text = text[i+1:]
			continue
		}
		depth, end := 0, -1
		for j := i + 1; j < len(text) && end < 0; j++ {
			switch text[j] {
			case '(':
				depth++
			case ')':
				if depth--; depth == 0 {
					end = j
				}
			}
		}
		if end < 0 {
			w.relSubst = true
			return true
		}
		bodies = append(bodies, text[i+2:end])
		text = text[i+2:]
	}
	for _, b := range bodies {
		for _, f := range strings.FieldsFunc(b, func(r rune) bool { return strings.ContainsRune(" \t\n;&|()'\"=<>", r) }) {
			if f == "." || f == ".." || strings.HasPrefix(f, "./") || strings.HasPrefix(f, "../") || strings.Contains(f, "/..") {
				w.relSubst = true
				return true
			}
		}
	}
	return false
}

// mktempSubst is a substitution whose output is a new temporary file or
// folder mktemp makes: its options and a plain template, no folder named.
var mktempSubst = regexp.MustCompile(`^\$\(\s*mktemp(\s+-[dqu]+)*(\s+(-t\s+)?[A-Za-z0-9_.X-]+)?\s*\)$`)

// mktempFolder reports whether the cd operand at s.tokens[i] is a new folder
// mktemp makes, never abcd's home folder or one on the way to a lab's
// records: the operand is wholly one value, either a substitution or a plain
// use of a variable the line sets, by assignments alone, only to one
// (mktempSetsOnly); every substitution the line holds is mktemp's with no
// folder named (lineMktempOnly); and the line names no TMPDIR, which says
// where mktemp makes it, and holds no word that can set a variable another
// way (lineRuns).
func (w *lineWalk) mktempFolder(s segment, i int) bool {
	if i < 0 || i >= len(s.tokens) || s.tokens[i] != string(rune(unknownMark)) || !w.lineMktempOnly() ||
		strings.Contains(w.command, "TMPDIR") || w.lineRuns() {
		return false
	}
	for _, t := range s.spelled[i] {
		name := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(t, "$"), "{"), "}")
		if name == "" || name == t || t != "$"+name && t != "${"+name+"}" || !w.mktempSetsOnly(name) {
			return false
		}
	}
	return true
}

// mktempSetsOnly reports whether the line names the variable name only
// where it assigns it a mktemp substitution (`name=$(mktemp -d)`, the
// substitution quoted or not), at least once, and every other use of it
// reads it (`$name`, `${name}`) and sets nothing (`${name:=…}`).
func (w *lineWalk) mktempSetsOnly(name string) bool {
	identByte := func(c byte) bool {
		return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
	}
	text, set := w.command, false
	for at := 0; at < len(text); {
		k := strings.Index(text[at:], name)
		if k < 0 {
			break
		}
		k += at
		end := k + len(name)
		at = end
		if k > 0 && identByte(text[k-1]) || end < len(text) && identByte(text[end]) {
			continue
		}
		rest := text[end:]
		switch {
		case k > 0 && text[k-1] == '$':
			continue
		case k > 0 && text[k-1] == '{' && k > 1 && text[k-2] == '$':
			if strings.HasPrefix(rest, "}") {
				continue
			}
			return false
		case strings.HasPrefix(rest, "=$(mktemp") || strings.HasPrefix(rest, "=\"$(mktemp"):
			if k > 0 && strings.IndexByte(" \t\n;&|(", text[k-1]) < 0 {
				return false
			}
			set = true
		default:
			return false
		}
	}
	return set
}

// lineMktempOnly reports whether every command substitution the line holds
// is mktemp's (mktempSubst) and it holds no backtick, so a cd operand's
// command output is a folder mktemp made, never one above where the line
// stands. Read once for every cd that asks.
func (w *lineWalk) lineMktempOnly() bool {
	if w.mktempRead {
		return w.mktempOnly
	}
	w.mktempRead = true
	if strings.ContainsRune(w.command, '`') {
		return false
	}
	text := w.command
	for {
		i := strings.Index(text, "$(")
		if i < 0 {
			break
		}
		j := strings.IndexByte(text[i:], ')')
		if j < 0 || !mktempSubst.MatchString(text[i:i+j+1]) || strings.Contains(text[i+2:i+j], "(") {
			return false
		}
		text = text[i+j+1:]
	}
	w.mktempOnly = true
	return true
}

// lineRuns reports whether a word of the line, quotes dropped, is one of
// stoodInRunners (runs, in shellDirDerived), read once for every cd that
// asks.
func (w *lineWalk) lineRuns() bool {
	if !w.runsRead {
		w.runsRead = true
		for _, f := range strings.FieldsFunc(w.command, func(r rune) bool { return strings.ContainsRune(" \t\n;&|(){}", r) }) {
			if stoodInRunners[placedBare(f)] {
				w.runs = true
				break
			}
		}
	}
	return w.runs
}

// textVarNames is each variable name text uses after a `$` (`$x`, `${x}`,
// `${x:h}`, zsh's `${=x}`, `${(P)x}`).
func textVarNames(text string) []string {
	var out []string
	in := map[string]bool{}
	for i := 0; i < len(text); i++ {
		if text[i] != '$' {
			continue
		}
		j := i + 1
		if j < len(text) && text[j] == '{' {
			j++
			if j < len(text) && text[j] == '(' {
				if k := strings.IndexByte(text[j:], ')'); k >= 0 {
					j += k + 1
				}
			}
		}
		for j < len(text) && strings.IndexByte("=~^+#!", text[j]) >= 0 {
			j++
		}
		if n := nameEnd(text, j) - j; n > 0 && !in[text[j:j+n]] {
			in[text[j:j+n]] = true
			out = append(out, text[j:j+n])
		}
	}
	return out
}

// lineAssignedTexts is the text of each value the line assigns to name
// (`name=…`, `name+=…`, at a word's start), and named, whether the line
// names it as a word of its own, as read, for or printf -v do.
func lineAssignedTexts(command, name string) (values []string, named bool) {
	boundary := func(i int) bool {
		return i < 0 || strings.IndexByte(" \t\n;&|(){}'\"", command[i]) >= 0
	}
	for i := strings.Index(command, name); i >= 0; {
		tally(1)
		end := i + len(name)
		if boundary(i-1) && (i == 0 || command[i-1] != '$') && (i < 2 || command[i-2:i] != "${") {
			rest := command[end:]
			switch {
			case strings.HasPrefix(rest, "=") || strings.HasPrefix(rest, "+=") || strings.HasPrefix(rest, "["):
				v := rest[strings.IndexByte(rest, '=')+1:]
				if k := strings.IndexAny(v, " \t\n;&|"); k >= 0 {
					v = v[:k]
				}
				values = append(values, v)
			case rest == "" || boundary(end):
				named = true
			}
		}
		next := strings.Index(command[end:], name)
		if next < 0 {
			break
		}
		i = end + next
	}
	return values, named
}

// stoodInRunners are the words that can set a variable no word of the
// line names, or run text that can: on a line holding one, no value is a
// plain copy of the shell's directory (stoodInValue). `.` counts only as a
// command's first word.
var stoodInRunners = map[string]bool{
	"eval": true, "source": true, "trap": true, "alias": true, "function": true, "autoload": true,
	"zmodload": true, "declare": true, "typeset": true, "local": true, "integer": true, "float": true,
	"private": true, "emulate": true, "builtin": true, "command": true, "exec": true, "noglob": true,
	"nocorrect": true, "zle": true, "coproc": true, "sched": true, "enable": true,
}

// stoodInValue reports whether a cd operand is a plain use of a variable
// (`$NAME` or `${NAME}`, quoted or not, before a rest of plain names) that
// the line sets, by assignments alone, only to the shell's directory as it
// is (`$PWD`, `${PWD}` or `$(pwd)`, quoted or not) and names no other way:
// the value is then a directory the line has stood in, and rest is what
// follows it. The line must read plainly (stoodInPlain), set it before its
// first use, and hold no `${…}` that assigns.
func (w *lineWalk) stoodInValue(words ...string) (rest string, ok bool) {
	if !w.stoodInPlain() {
		return "", false
	}
	for _, word := range words {
		if rest, ok := stoodInWord(w.plainText, w.plainLex, word); ok {
			return rest, true
		}
	}
	return "", false
}

// stoodInPlain reports whether the line reads plainly for stoodInValue, read
// once for every cd that asks: with each `$(pwd)` written as `${PWD}`, it
// holds no group, other substitution or backslash, lexPlacedCommands reads
// it, and no word of it can set a variable or run text no word names
// (stoodInRunners, `.` as a command's first word).
func (w *lineWalk) stoodInPlain() bool {
	if !w.plainRead {
		w.plainRead = true
		w.plainText = strings.ReplaceAll(w.command, "$(pwd)", "${PWD}")
		if !strings.ContainsAny(w.plainText, "`()\\") {
			w.plainLex, w.plainOK = lexPlacedCommands(w.plainText)
		}
		for _, c := range w.plainLex {
			for k, wd := range c.words {
				if b := placedBare(wd.text); stoodInRunners[b] || k == 0 && b == "." {
					w.plainOK = false
				}
			}
		}
	}
	return w.plainOK
}

// pwdOperand reports whether the operand at index i of s, the cd command
// name stands at index at, is written on the line as `$(pwd)` or
// `"$(pwd)"` alone: the line's own command, its first word the cd, the
// operand straight after it and nothing but the command's end after that.
func (w *lineWalk) pwdOperand(s segment, at, i int, name string) bool {
	if s.carrier != 0 || s.nest != 0 || s.apart || at != 0 || i != 1 || s.begin < 0 || s.begin >= len(w.command) {
		return false
	}
	text, ok := strings.CutPrefix(w.command[s.begin:], s.tokens[0])
	if !ok || strings.ToLower(s.tokens[0]) != name {
		return false
	}
	trimmed := strings.TrimLeft(text, " \t")
	if len(trimmed) == len(text) {
		return false
	}
	for _, op := range []string{`"$(pwd)"`, `$(pwd)`} {
		if after, ok := strings.CutPrefix(trimmed, op); ok {
			// The operand is the cd's last word: no second operand
			// (zsh's `cd old new`) follows it.
			after = strings.TrimLeft(after, " \t")
			return after == "" || strings.IndexByte("\n;&|)", after[0]) >= 0
		}
	}
	return false
}

// stoodInWord is stoodInValue for one spelling of the operand.
func stoodInWord(command string, cmds []placedCommand, word string) (rest string, ok bool) {
	t := placedBare(word)
	lead, rest, _ := strings.Cut(t, "/")
	name := ""
	switch {
	case strings.HasPrefix(lead, "${") && strings.HasSuffix(lead, "}"):
		name = lead[2 : len(lead)-1]
	case strings.HasPrefix(lead, "$"):
		name = lead[1:]
	}
	if !isName(name) || placedNameKill[name] || tiedName(name) || rest != literalTail(rest) {
		return "", false
	}
	set := false
	for _, c := range cmds {
		for k, wd := range c.words {
			b := placedBare(wd.text)
			if b == name || stoodInRunners[b] || k == 0 && b == "." {
				return "", false
			}
			if i := strings.Index(b, "${"); i >= 0 && strings.ContainsRune(b[i:], '=') {
				return "", false
			}
			n, eq, appends, subscript, isSet := splitAssignment(b)
			if !isSet || n != name {
				continue
			}
			if appends || subscript || b[eq+1:] != "$PWD" && b[eq+1:] != "${PWD}" {
				return "", false
			}
			set = true
		}
	}
	// The line's first use of it stands after its first assignment.
	at := strings.Index(command, name+"=")
	use := strings.Index(command, "$"+name)
	if u := strings.Index(command, "${"+name); u >= 0 && (use < 0 || u < use) {
		use = u
	}
	return rest, set && at >= 0 && use > at
}

// literalTail is the components of a word after the last one that carries
// a value, a quote or a pattern, joined by `/`: what a value standing before
// them is followed by ("" where the last component carries one).
func literalTail(word string) string {
	parts := strings.Split(word, "/")
	k := len(parts)
	for k > 0 {
		c := parts[k-1]
		open := false
		for i := 0; i < len(c); i++ {
			if !fileNameByte(c[i]) && c[i] != '+' && c[i] != ',' && c[i] != '@' && c[i] != '%' {
				open = true
				break
			}
		}
		if open {
			break
		}
		k--
	}
	return strings.Join(parts[k:], "/")
}

// namesShellDir reports whether a line names the shell's own directory, now
// or before, in any spelling a value can carry it by: PWD or OLDPWD in any
// case, the pwd command, the directory stack (dirs, dirstack), `~+`, `~-`
// or `~N`.
func namesShellDir(command string) bool {
	low := strings.ToLower(command)
	if strings.Contains(low, "pwd") || strings.Contains(low, "dirs") {
		return true
	}
	for i := 0; i+1 < len(command); i++ {
		if c := command[i+1]; command[i] == '~' && (c == '+' || c == '-' || c >= '0' && c <= '9') {
			return true
		}
	}
	return false
}

// joinable is the directories of extra a relative cd starts from: all but
// those the command walked now skips (lineWalk.skip).
func (w *lineWalk) joinable(extra dirPlace) dirPlace {
	if len(w.skip) == 0 {
		return extra
	}
	out := dirPlace{fixed: extra.fixed, full: extra.full, anywhere: extra.anywhere}
	for _, d := range extra.dirs {
		if !containsString(w.skip, d) {
			out.dirs = append(out.dirs, d)
		}
	}
	return out
}

// aboveLeadDropped is dirs without each one spelled by text the line does
// not fix that climbs above that text's lead (`$ROOT/..`): the place is not
// fixed there already, and a climb a loop repeats from it would reach a
// directory on every pass. A climb within the text (`~u/a/b` and `..`, which
// is `~u/a`) is kept.
func aboveLeadDropped(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		s := filepath.ToSlash(d)
		if !concreteDir(d) && (s == ".." || strings.HasPrefix(s, "../") || strings.HasSuffix(s, "/..") || strings.Contains(s, "/../")) {
			continue
		}
		out = append(out, d)
	}
	return out
}

// spellsStoreName reports whether text names one of the store's folders by
// its own name (lab, state or matrix), so a pattern alone (`*/*`), which can
// be any folder, never reads as the store's suffix.
func spellsStoreName(text string) bool {
	folded := strings.ToLower(text)
	return strings.Contains(folded, labStoreDir) || strings.Contains(folded, labMatrixStateDir) || strings.Contains(folded, labMatrixRecordDir)
}

// spellsHomeName reports whether folded text spells abcd's home folder's
// name in one of its path components: the name itself, or a plain glob
// that matches it and holds a byte of its own outside a bracket
// (`.abcd.noinde[x]`, `.abcd*`), never a pattern alone (`*`), which can be
// any folder.
func spellsHomeName(folded string) bool {
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for _, w := range lineWords(lineText(folded)) {
		for _, c := range strings.Split(w, "/") {
			if c == home || globCanBe(c, home) && globHasLiteral(c) {
				return true
			}
		}
	}
	return false
}

// globHasLiteral reports whether a plain glob holds a byte that matches only
// itself outside any bracket.
func globHasLiteral(c string) bool {
	for i := 0; i < len(c); i++ {
		switch c[i] {
		case '*', '?':
		case '[':
			if j := strings.IndexByte(c[i+1:], ']'); j >= 0 {
				i += j + 1
			}
		default:
			return true
		}
	}
	return false
}

// changesDirectory reports whether s runs a cd, pushd or chdir.
func changesDirectory(s segment) bool {
	for _, a := range arrivalsOf(s) {
		if a.wrapper {
			continue
		}
		switch strings.ToLower(path.Base(s.tokens[a.idx])) {
		case "cd", "pushd", "chdir":
			return true
		}
	}
	return false
}

// target is the directories the operand at s.tokens[i] leads to from each
// directory of from, and whether the line fixes them: an absolute or ~
// operand as it is, a relative one joined to each directory before it, and
// one the line does not fix (an expansion, a substitution, a ~user, a
// pattern group glued to it) as its own text, joined to them where it opens
// with a name the line fixes. On a line that names abcd's home folder, an
// operand the line does not fix and that spells no lab store suffix may lead
// into that folder too. bare says a cd with no operand goes to the home.
func (w *lineWalk) target(s segment, i int, bare bool, from dirPlace) ([]string, bool) {
	if i < 0 || i >= len(s.tokens) {
		if i == len(s.tokens) && bare && w.home != "" {
			return []string{filepath.Clean(w.home)}, true
		}
		return []string{string(unknownMark)}, false
	}
	word, ok := fixedToken(s, i)
	lead, rest, _ := strings.Cut(word, "/")
	if v, aliased := w.aliases[lead]; ok && aliased && !strings.HasPrefix(lead, "~") {
		// The alias's value in place of its name, and the name itself: the
		// shell expands it only where the alias applies.
		named := s
		named.tokens = append(append([]string(nil), s.tokens[:i]...), v+strings.TrimPrefix(word, lead))
		delete(w.aliases, lead)
		out, _ := w.target(named, i, bare, from)
		plain, _ := w.target(s, i, bare, from)
		w.aliases[lead] = v
		return append(out, plain...), false
	}
	if ok && strings.HasPrefix(lead, "~") && lead != "~" && !stackTilde(lead) {
		ok = false // ~user
	}
	if ok && strings.ContainsAny(word, "*?[") {
		// A pattern a value places (`for d in */`, `d=*`) is read as the
		// same pattern written in the cd, which fixedToken leaves unfixed.
		ok = false
	}
	if !ok {
		pwd, exact := w.pwdTarget(s, i, from)
		if exact {
			return pwd, from.fixed && !namesVarBare(w.command, "PWD")
		}
		text := cleanKeepingLead(s.tokens[i])
		out := pwd
		// A lead the line fixes, a name with no pattern syntax, is joined to
		// where the cd starts (`../$x`); any other is kept as its own text,
		// as a glob written in the cd is, since it can be any name there.
		if l, _, _ := strings.Cut(text, "/"); l != "" && !strings.HasPrefix(l, "~") && !unfixedName(l) && !strings.ContainsAny(l, "*?[{(") {
			for _, d := range from.dirs {
				out = append(out, joinDir(d, text))
			}
		} else {
			out = append(out, text)
		}
		// A text that spells the lab store's own suffix names the folder
		// by it; any other leaves the place unfixed.
		if len(pwd) == 0 && spellsStoreName(text) && len(newStoreView(w.rc, nil).labWordRests(text)) > 0 {
			return out, from.fixed
		}
		if w.homeNamed && w.home != "" && !w.mktempFolder(s, i) {
			out = append(out, abcdhome.Path(w.home))
		}
		return out, false
	}
	here := false
	switch {
	case word == "-" || strings.HasPrefix(word, "+"):
		return nil, false
	case stackTilde(lead) && !currentTilde(lead):
		// `~-` and `~N` are directories the line does not fix: the text is
		// kept, as an operand the line does not fix is, so what a relative
		// name after it climbs to is read through it.
		out := []string{cleanKeepingLead(word)}
		if w.homeNamed && w.home != "" {
			out = append(out, abcdhome.Path(w.home))
		}
		return out, false
	case word == "~" || strings.HasPrefix(word, "~/"):
		if w.home == "" {
			return nil, false
		}
		word = fsutil.ExpandTilde(word, w.home)
	case currentTilde(lead):
		// `~+` and `~0` are the current directory, searched through no
		// CDPATH: the rest is relative to it.
		word, here = "./"+rest, true
	}
	if filepath.IsAbs(word) {
		return []string{filepath.Clean(word)}, true
	}
	if (w.searched || w.cdable) && !here {
		return []string{word}, false
	}
	var out []string
	for _, d := range from.dirs {
		out = append(out, joinDir(d, word))
	}
	return out, from.fixed
}

// pwdTarget is, for an operand at s.tokens[i] that opens with the shell's
// current directory as the line wrote it (`$PWD`, `${PWD}`, with zsh's `:h`
// modifiers or a trim of `/*`, each the folder above), the directories it
// leads to from each directory of from, as a write's word that opens so is
// read (pwdHeads): the shell keeps `$PWD` where it stands. exact says the
// operand is read so; where a trim, a replacement or another transform the
// reading does not spell changes the value, the directories are each folder
// from where the shell stands up to abcd's home folder, where it stands in
// that folder (homeAncestors), with the rest of the operand joined, and the
// operand is not fixed.
func (w *lineWalk) pwdTarget(s segment, i int, from dirPlace) (out []string, exact bool) {
	for _, t := range append([]string{s.tokens[i]}, s.spelled[i]...) {
		lead, rest, _ := strings.Cut(t, "/")
		heads, ok := dirVarHeads(lead, "PWD")
		if !ok {
			continue
		}
		if s.transformed[i] {
			for _, d := range from.dirs {
				for _, a := range homeAncestors(d) {
					out = append(out, joinDir(a, rest))
				}
			}
			return out, false
		}
		for _, d := range from.dirs {
			out = append(out, joinDir(d, strings.Repeat("../", heads)+rest))
		}
		return out, true
	}
	return nil, false
}

// homeAncestors is d and each folder above it up to abcd's home folder, where
// d is in that folder, and nothing otherwise: where a value trimmed from a
// directory inside the home can lead without the line spelling the home.
func homeAncestors(d string) []string {
	if !concreteDir(d) {
		return nil
	}
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	parts := strings.Split(filepath.ToSlash(filepath.Clean(d)), "/")
	top := -1
	for k, c := range parts {
		if fsutil.FoldPath(c, true) == home {
			top = k
			break
		}
	}
	if top < 0 {
		return nil
	}
	var out []string
	for k := len(parts); k > top; k-- {
		out = append(out, filepath.FromSlash(strings.Join(parts[:k], "/")))
	}
	return out
}

// namesVarBare reports whether text spells the variable name other than in
// a plain expansion of it (`$NAME`, `${NAME`): an assignment, a read into
// it, an export of it, so its value may be one the line sets.
func namesVarBare(text, name string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], name)
		if j < 0 {
			return false
		}
		at := i + j
		end := at + len(name)
		i = end
		if end < len(text) && (text[end] == '_' || text[end] >= 'a' && text[end] <= 'z' || text[end] >= 'A' && text[end] <= 'Z' || text[end] >= '0' && text[end] <= '9') {
			continue
		}
		if at > 0 {
			b := text[at-1]
			if b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' {
				continue
			}
			if b == '$' || b == '{' && at > 1 && text[at-2] == '$' {
				continue
			}
		}
		return true
	}
}

// storeView is the view a word placed at p is read with: the directories p
// holds where the line fixes them, and none (every place unfixed) where it
// does not.
func (w *lineWalk) storeView(p dirPlace) storeView {
	if c := p.concrete(); w.known && p.fixed && len(c) > 0 {
		return newStoreView(w.rc, c)
	}
	return newStoreView(w.rc, nil)
}

// lineView is the view a word is read with wherever it stands: the
// directories the line names where every place is fixed, none otherwise.
func (w *lineWalk) lineView() storeView {
	return w.storeView(w.all)
}

// parts is the line's text cut where each command of its own text starts
// (linePlace), each piece read in the place its command runs in. A piece
// whose place is not fixed is read also in the directories it names in full.
// The pieces are cut from text, the line as the rule reads it, byte for byte
// the line's length (literalPatternsPlain).
func (w *lineWalk) parts(text string) []linePart {
	if len(text) != len(w.command) {
		text = w.command
	}
	var parts []linePart
	add := func(text string, p dirPlace) {
		if strings.TrimSpace(text) == "" {
			return
		}
		folded := fsutil.FoldPath(text, true)
		parts = append(parts, linePart{text: folded, view: w.storeView(p)})
		if w.known && !p.fixed {
			if c := p.concrete(); len(c) > 0 {
				parts = append(parts, linePart{text: folded, view: newStoreView(w.rc, c)})
			}
		}
	}
	var starts []int
	for _, k := range w.own {
		if w.startsCommand(k) {
			starts = append(starts, k)
		}
	}
	at := make(map[int]int, len(starts))
	for _, k := range starts {
		at[k] = linePlace(w.command, w.segs, k)
	}
	for i := 1; i < len(starts); i++ {
		for j := i; j > 0 && at[starts[j]] < at[starts[j-1]]; j-- {
			starts[j], starts[j-1] = starts[j-1], starts[j]
		}
	}
	// A command that starts no piece (one inside a word's substitution,
	// or a pattern group's) runs in its piece too: the piece is read in
	// every directory either may run in.
	inside := map[int]dirPlace{}
	for _, k := range w.own {
		if w.startsCommand(k) {
			continue
		}
		b, piece := min(max(w.segs[k].begin, 0), len(w.command)), -1
		for i, st := range starts {
			if at[st] <= b {
				piece = i
			}
		}
		if p, ok := inside[piece]; ok {
			inside[piece] = p.merge(w.places[k])
		} else {
			inside[piece] = w.places[k]
		}
	}
	// A string a command runs takes the words after it as its values
	// (`sh -c '…$0' <word>`), so the command's piece is read also where
	// the string's commands run.
	pieceOf := func(k int) int {
		b, piece := linePlace(w.command, w.segs, k), -1
		for i, st := range starts {
			if at[st] <= b {
				piece = i
			}
		}
		return piece
	}
	for j, sg := range w.segs {
		c := sg.carrier - 1
		if c < 0 || c >= j || sg.valuesPlaced || sg.fromFixedOutput || w.segs[c].carrier != 0 || w.segs[c].apart {
			continue
		}
		piece := pieceOf(c)
		if p, ok := inside[piece]; ok {
			inside[piece] = p.merge(w.places[j])
		} else {
			inside[piece] = w.places[j]
		}
	}
	// A piece is read in those places too only where its text names one
	// of the store's folders: what it adds is a word in it read where
	// another command runs, which names the store only through the
	// store's own names, as a value does (valueParts).
	pieceEnd := func(i int) int {
		if i+1 < len(starts) {
			return max(at[starts[i+1]], 0)
		}
		return len(w.command)
	}
	widen := func(place dirPlace, i, from int) dirPlace {
		p, ok := inside[i]
		if !ok || !w.known || from >= pieceEnd(i) || !spellsStoreName(fsutil.FoldPath(w.command[from:pieceEnd(i)], true)) {
			return place
		}
		return place.merge(p)
	}
	prev, place := 0, w.start
	if !w.known {
		place = dirPlace{}
	}
	if len(starts) > 0 {
		if p, ok := inside[-1]; ok && w.known && spellsStoreName(fsutil.FoldPath(w.command[:max(at[starts[0]], 0)], true)) {
			place = place.merge(p)
		}
	} else if p, ok := inside[-1]; ok && w.known && spellsStoreName(fsutil.FoldPath(w.command, true)) {
		place = place.merge(p)
	}
	for i, k := range starts {
		if a := at[k]; a > prev {
			add(text[prev:a], place)
			prev = a
		}
		place = widen(w.places[k], i, at[k])
	}
	add(text[prev:], place)
	return parts
}

// valueParts is the text of every reading of a command with the line's
// values in place, of every string a command runs, and of every
// redirection's target with a value the line assigns in place, each read
// where its command runs, as parts does.
func (w *lineWalk) valueParts() []linePart {
	var parts []linePart
	// A value a command only reads, or changes directory by, adds what it
	// names where it spells one of the store's folders by name or abcd's
	// home folder by its name or a pattern of it (`.abcd.noinde[x]`), as the
	// same text written there does; a pattern alone (`for d in */*/`, `d=*`)
	// can be any folder, and is read as the same pattern written in the line
	// is, where it stands. One a command writes by is read in full.
	add := func(text string, p dirPlace, value bool) {
		folded := fsutil.FoldPath(text, true)
		if strings.TrimSpace(text) == "" || value && !spellsStoreName(folded) && !spellsHomeName(folded) {
			return
		}
		parts = append(parts, linePart{text: folded, view: w.storeView(p)})
		if w.known && !p.fixed {
			if c := p.concrete(); len(c) > 0 {
				parts = append(parts, linePart{text: folded, view: newStoreView(w.rc, c)})
			}
		}
	}
	for j, s := range w.segs {
		if s.carrier == 0 {
			continue
		}
		text := strings.Join(s.tokens, " ")
		if c := s.carrier - 1; (s.valuesPlaced || s.fromFixedOutput) && c >= 0 && c < j && len(s.tokens) > 0 &&
			len(w.segs[c].tokens) > 0 && w.segs[c].tokens[0] == s.tokens[0] {
			// A reading of the command itself with the line's values in
			// place, not a command of a string it runs.
			text = strings.Join(literalTokens(s), " ")
		}
		for _, r := range s.redirects {
			text += " " + r.target.raw
		}
		add(text, w.places[j], w.fromValue(j) && (changesDirectory(s) || len(readPathUses(w.rc, s, &shellState{}, true)) == 0))
	}
	for _, rv := range w.redirectValues() {
		add(rv.text, w.places[rv.at], true)
	}
	return parts
}

// literalTokens is the words of a reading with the line's values in place,
// each pattern or expansion byte a word holds made plain where the shell
// reads none in it: the word carried no unquoted glob and no value placed as
// one (valueGlob). A word's quoted text is data, as literalPatternsPlain
// reads the line's own text; the commands of a string the reading runs are
// readings of their own, read as they are.
func literalTokens(s segment) []string {
	out := make([]string, len(s.tokens))
	for i, t := range s.tokens {
		if s.globAt(i) || s.valueGlob[i] || !strings.ContainsAny(t, literalPatternBytes) {
			out[i] = t
			continue
		}
		b := []byte(t)
		for k, c := range b {
			if strings.IndexByte(literalPatternBytes, c) >= 0 {
				b[k] = '_'
			}
		}
		out[i] = string(b)
	}
	return out
}

// fromValue reports whether the command at j is a reading with the line's
// values in place, or a string such a reading runs.
func (w *lineWalk) fromValue(j int) bool {
	for n := 0; j >= 0 && j < len(w.segs) && n <= len(w.segs); n++ {
		s := w.segs[j]
		if s.valuesPlaced || s.fromFixedOutput {
			return true
		}
		if s.carrier-1 >= j {
			return false
		}
		j = s.carrier - 1
	}
	return false
}

// startsCommand reports whether the command at k starts where the line's
// own text starts a command, so its text can be cut there without cutting a
// word: a command of the text itself, outside any substitution, after the
// line's start, an operator, a group's opening or a reserved word, and in no
// pattern group glued to a word (`st(a)te`), whose commands the split reads
// out of a word.
func (w *lineWalk) startsCommand(k int) bool {
	s := w.segs[k]
	if s.carrier != 0 || s.apart || s.nest != 0 {
		return false
	}
	for _, id := range s.shells {
		if id > 0 && id <= len(w.command) && strings.IndexByte(" \t\n;&|(){}!", w.command[id-1]) < 0 {
			return false
		}
	}
	at := min(max(s.begin, 0), len(w.command))
	before := strings.TrimRight(w.command[:at], " \t")
	if before == "" {
		return true
	}
	switch c := before[len(before)-1]; {
	case strings.IndexByte(";&|\n", c) >= 0:
		return true
	case c == '(' || c == '{':
		// A group's opening, not a substitution's or an expansion's.
		rest := before[:len(before)-1]
		return rest == "" || strings.IndexByte(" \t\n;&|({", rest[len(rest)-1]) >= 0
	}
	for _, word := range []string{"do", "then", "else", "elif", "!", "time"} {
		if before == word || strings.HasSuffix(before, word) && strings.IndexByte(" \t\n;&|({", before[len(before)-len(word)-1]) >= 0 {
			return true
		}
	}
	return false
}

// redirectValue is a redirection's target with a value the line assigns in
// place, and the command it is on.
type redirectValue struct {
	at   int
	text string
}

// redirectValues is each redirection target on the line that names a
// variable the line sets, with each value in place: the reading of a
// command's words puts no value in its redirections, which write where the
// value points as a cp destination does. A value is set as the reading of
// words sets one (carriedReadings): a plain assignment, a for loop's list, an
// assignment a declaration makes (export, declare, typeset, local, readonly),
// and the text a here-string gives read.
func (w *lineWalk) redirectValues() []redirectValue {
	vals := map[string][]string{}
	set := func(name, v string) {
		if !isUnknown(v) && !strings.ContainsRune(v, varMark) {
			vals[name] = append(vals[name], v)
		}
	}
	assigned := func(t string) bool {
		// An appended value (`c+=…`) is read as the value it adds, which is
		// the whole value where the name held none.
		name, eq, _, _, ok := splitAssignment(t)
		if ok {
			set(name, t[eq+1:])
		}
		return ok
	}
	for _, s := range w.segs {
		if loopWord(s.tokens) == "for" {
			for i, t := range s.tokens {
				if t == "for" && i+2 < len(s.tokens) && s.tokens[i+2] == "in" {
					for _, v := range s.tokens[i+3:] {
						set(s.tokens[i+1], v)
					}
					break
				}
			}
		}
		for _, t := range s.tokens {
			if !assigned(t) {
				break
			}
		}
		for _, a := range commandSites(s) {
			tok := s.tokens[a.idx]
			if isUnknown(tok) {
				continue
			}
			switch name := path.Base(tok); {
			case declarers[name]:
				for _, t := range s.tokens[a.idx+1:] {
					assigned(t)
				}
			case name == "read":
				if n, text, ok := readHereString(s.tokens[a.idx+1:]); ok {
					set(n, text)
				}
			}
		}
	}
	if len(vals) == 0 {
		return nil
	}
	var out []redirectValue
	for k, s := range w.segs {
		for _, r := range s.redirects {
			raw := lineText(r.target.raw)
			for name, vs := range vals {
				if !mentionsVar(raw, name) {
					continue
				}
				for _, v := range vs {
					out = append(out, redirectValue{at: k, text: replaceVar(raw, name, v)})
					if len(out) >= maxStoreLineCDs*4 {
						return out
					}
				}
			}
		}
	}
	return out
}

// mentionsVar reports whether text spells $name or ${name}.
func mentionsVar(text, name string) bool {
	return replaceVar(text, name, "\x01") != text
}

// replaceVar is text with each $name and ${name} in it replaced by value.
func replaceVar(text, name, value string) string {
	text = strings.ReplaceAll(text, "${"+name+"}", value)
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '$' && strings.HasPrefix(text[i+1:], name) {
			end := i + 1 + len(name)
			if end == len(text) || !(text[end] == '_' || text[end] >= 'a' && text[end] <= 'z' || text[end] >= 'A' && text[end] <= 'Z' || text[end] >= '0' && text[end] <= '9') {
				b.WriteString(value)
				i = end - 1
				continue
			}
		}
		b.WriteByte(text[i])
	}
	return b.String()
}

// dirs is every directory any place holds, whether some place is not fixed,
// and whether more were reached than the walk follows.
func (w *lineWalk) dirs() ([]string, bool, bool) {
	return w.all.dirs, !w.all.fixed, w.all.full
}

// uses is every path the line's commands write, remove or link to, each in
// the place its command runs in: a relative name in each directory the walk
// places it in, as the reading resolved it where that directory is the one
// the reading placed it in, and as the relative name after a change of
// directory the line does not fix where the place is not fixed. A directory
// spelled by text the line does not fix places what the write puts there as
// a tree. Each redirection's target with a value the line assigns in place
// is one more.
func (w *lineWalk) uses(v verdicts) []pathUse {
	var out []pathUse
	index := newSegmentIndex(w.segs)
	for _, p := range placedLine(w.rc.line, v.segs) {
		place := w.everywhere
		if i := index.find(p.seg); i >= 0 {
			place = w.places[i]
		}
		for _, st := range p.states {
			for _, s := range wholeReadings(asWritten(p.seg)) {
				for _, u := range append(readPathUses(w.rc, s, st, true), findMoves(w.rc, s, st)...) {
					out = append(out, w.placeUse(u, st, place, landingTops(s, u, st), metadataOnly(s))...)
				}
			}
		}
	}
	for _, rv := range w.redirectValues() {
		t := rv.text
		switch {
		case strings.ContainsAny(t, "*?["):
			// A pattern, the value's or the target's own, is read as the
			// same pattern written there: a word the line does not fix.
			out = append(out, pathUse{written: t, word: t})
		case t == "~" || strings.HasPrefix(t, "~/"):
			if w.home == "" {
				out = append(out, pathUse{written: t, word: t})
				continue
			}
			t = fsutil.ExpandTilde(t, w.home)
			fallthrough
		case filepath.IsAbs(t):
			out = append(out, pathUse{path: filepath.Clean(t), ok: true, written: t, word: t})
		case unfixedName(strings.SplitN(t, "/", 2)[0]) || strings.HasPrefix(t, "~"):
			out = append(out, pathUse{written: t, word: t})
		default:
			out = append(out, w.placeUse(pathUse{written: t, rel: true, name: cwdName(t), word: t}, unplaced(), w.places[rv.at], nil, false)...)
		}
	}
	return out
}

// asWritten is s with each pattern a value placed in a word (a for list's
// `*/`, `d=*` used unquoted) read as the same pattern written in that word:
// a word the shell matches (segment.globbed), not a name spelled with the
// pattern's bytes.
func asWritten(s segment) segment {
	if len(s.valueGlob) == 0 {
		return s
	}
	g := make([]bool, len(s.tokens))
	copy(g, s.globbed)
	for i := range s.valueGlob {
		if i >= 0 && i < len(g) {
			g[i] = true
		}
	}
	s.globbed = g
	return s
}

// placeUse is u, a path the reading found in state st, read in the place its
// command runs in. tops, where it is not nil, are the names a copy lands
// under in the directory itself (landingTops), which a tree the walk places
// on abcd's home folder is judged by.
func (w *lineWalk) placeUse(u pathUse, st *shellState, p dirPlace, tops []string, meta bool) []pathUse {
	if !w.known {
		return []pathUse{u}
	}
	// A path the reading placed in a directory the walk does not place
	// the command in is the name below that directory, which may be the
	// relative name it was written as.
	name := ""
	placed := u.ok && st.dirOK && st.dir != ""
	misplaced := placed && !containsString(p.dirs, filepath.Clean(st.dir))
	switch {
	case u.rel && u.name == "" && u.written == "" && u.tree && u.in && u.top == "":
		// A tree written into the directory itself (an archive unpacked
		// where the command runs): placed on each directory it may run in.
		name = "."
	case u.rel:
		name = u.name
	case placed:
		if rel, ok := fsutil.RelWithin(st.dir, u.path, true); ok {
			name = filepath.ToSlash(rel)
		}
	}
	var out []pathUse
	if p.anywhere && (u.rel || name != "") {
		// After a cd with two operands the shell may stand anywhere, so a
		// relative name is one the line does not place at all.
		out = append(out, pathUse{remove: u.remove, written: u.written, rel: true, name: name, word: u.word, tree: u.tree, bound: u.bound, gitRead: u.gitRead, anywhere: true})
	}
	if name == "" {
		return append(out, u)
	}
	// What the reading placed stays; a relative name it left unplaced is
	// the relative name it is only where the walk does not fix the place.
	if u.ok {
		out = append(out, u)
	}
	if !p.fixed {
		if u.rel {
			out = append(out, u)
		} else {
			out = append(out, pathUse{remove: u.remove, written: name, rel: true, name: name, word: name, tree: u.tree, bound: u.bound})
		}
	}
	for _, d := range p.dirs {
		// A reading that placed the command followed each cd joined to it
		// by &&, so the command does not run where the line started.
		if placed && (d == filepath.Clean(st.dir) || !misplaced && containsString(w.start.dirs, d)) {
			continue
		}
		// The directory is the walk's, not the reading's, so what the write
		// places there is judged as a tree.
		tree := true
		at := joinDir(d, name)
		if name == "." && tops != nil && filepath.Clean(d) == filepath.Clean(abcdhome.Path(w.home)) {
			// What a copy places in abcd's home folder itself is judged
			// by the names it lands under there.
			for _, top := range tops {
				out = append(out, pathUse{path: d, ok: true, remove: u.remove, written: u.written, tree: tree, in: true, top: top, bound: u.bound})
			}
			continue
		}
		if meta && fsutil.FoldPath(path.Base(filepath.ToSlash(filepath.Clean(at))), true) == fsutil.FoldPath(abcdhome.Rel(), true) {
			// abcd's home folder itself is a tree's landing for every
			// command but one that only reads or changes a file's metadata
			// (metadataOnly): a chmod, chown, touch or ls of it places
			// nothing.
			tree = u.tree
		}
		out = append(out, pathUse{path: at, ok: true, remove: u.remove, written: u.written, tree: tree, bound: u.bound})
	}
	return out
}

// metadataCommands are the commands that create, copy, move, link or
// extract nothing: they read a file or change its metadata alone.
var metadataCommands = map[string]bool{
	"chmod": true, "chown": true, "chgrp": true, "chflags": true, "touch": true, "ls": true,
	"stat": true, "xattr": true, "setfacl": true, "getfacl": true, "du": true, "file": true,
	"readlink": true, "realpath": true, "test": true, "[": true, "[[": true,
}

// metadataOnly reports whether s runs one command and it is one of
// metadataCommands, so what it names in a directory places no tree there.
// Any other command, or one the reading cannot name, may.
func metadataOnly(s segment) bool {
	sites := commandSites(s)
	if len(sites) != 1 {
		return false
	}
	at := sites[0].idx
	return at >= 0 && at < len(s.tokens) && !isUnknown(s.tokens[at]) && metadataCommands[strings.ToLower(commandBase(s.tokens[at]))]
}

// copyCommands are the commands whose last operand is a directory their
// other operands land in by their own last names.
var copyCommands = map[string]bool{"cp": true, "gcp": true, "mv": true, "gmv": true, "ln": true, "gln": true, "install": true, "ginstall": true, "rsync": true}

// copyValueLongs are the long options of copyCommands that take the next
// word as their value.
var copyValueLongs = map[string]bool{"--target-directory": true, "--suffix": true, "--rsh": true, "--files-from": true,
	"--backup-dir": true, "--link-dest": true, "--copy-dest": true, "--compare-dest": true, "--partial-dir": true,
	"--temp-dir": true, "--mode": true, "--owner": true, "--group": true, "--exclude": true, "--include": true,
	"--filter": true, "--exclude-from": true, "--include-from": true, "--chown": true, "--chmod": true,
	"--rsync-path": true, "--log-file": true, "--password-file": true, "--no-target-directory": true}

// landingTops is, where u is the directory a copy, move or link lands its
// sources in by being the directory the command runs in (cp x .), each
// name a source lands under there, so a tree the walk places in abcd's
// home folder that way is judged by what can land in it; a source the line
// does not fix by its last name, or an option that can name another
// destination, lands under any name (""). It is nil for any other use.
func landingTops(s segment, u pathUse, st *shellState) []string {
	here := u.rel && u.name == "." || u.ok && st.dirOK && st.dir != "" && filepath.Clean(u.path) == filepath.Clean(st.dir)
	// rsync writes into its destination a tree of any names (rsyncTarget);
	// its sources say which.
	anyNames := u.tree && u.in && u.top == ""
	if u.remove || !here || (u.tree || u.in) && !anyNames {
		return nil
	}
	tops, ok := copySourceTops(s)
	if !ok {
		return nil
	}
	return tops
}

// copySourceTops is the last name each source of a copy, move or link in s
// lands under ("" for any name), or under rsync -R or cp --parents the
// first name of the path it lands by: every operand but the last, read only
// where the command is one copyCommands names and takes no option that
// carries a value. ok is false for any other command.
func copySourceTops(s segment) (tops []string, ok bool) {
	sites := commandSites(s)
	if len(sites) != 1 {
		return nil, false
	}
	at := sites[0].idx
	if at < 0 || at >= len(s.tokens) || isUnknown(s.tokens[at]) || !copyCommands[strings.ToLower(commandBase(s.tokens[at]))] {
		return nil, false
	}
	var operands []int
	any, relative := false, false
	opts := true
	for i := at + 1; i < len(s.tokens); i++ {
		tok := s.tokens[i]
		switch {
		case opts && tok == "--":
			opts = false
		case opts && (tok == "--relative" || tok == "--parents") && !strings.HasPrefix(strings.ToLower(commandBase(s.tokens[at])), "ln"):
			relative = true
		case opts && strings.HasPrefix(tok, "--"):
			// A long option with a value, or one whose value may be the
			// next word (a target directory, a suffix, a remote shell),
			// can name where the sources land or take a word as its own.
			if strings.ContainsRune(tok, '=') || copyValueLongs[tok] {
				any = true
			}
		case opts && len(tok) > 1 && tok[0] == '-':
			// So can a short option that takes a value (-t, -S, -T, rsync's
			// -e, install's -m, -o and -g).
			if strings.ContainsAny(tok[1:], "tSTemog") {
				any = true
			}
			if strings.ContainsRune(tok[1:], 'R') && strings.ToLower(commandBase(s.tokens[at])) == "rsync" {
				relative = true
			}
		default:
			operands = append(operands, i)
		}
	}
	if len(operands) < 2 {
		return nil, false
	}
	if any {
		return []string{""}, true
	}
	for _, i := range operands[:len(operands)-1] {
		tok := s.tokens[i]
		base := path.Base(tok)
		if relative {
			// rsync -R (and cp --parents) lands a source under its own
			// path, from the part after a `/./` where it holds one: its
			// top is that path's first name.
			rel := tok
			if j := strings.Index(rel, "/./"); j >= 0 {
				rel = rel[j+3:]
			}
			rel = strings.TrimLeft(strings.TrimPrefix(rel, "./"), "/")
			base, _, _ = strings.Cut(rel, "/")
			if base == "" {
				base = "."
			}
		}
		switch {
		case isUnknown(tok) || strings.ContainsRune(tok, varMark) || strings.HasSuffix(tok, "/") || base == "." || base == ".." || base == "/":
			tops = append(tops, "")
		default:
			tops = append(tops, base)
		}
	}
	return tops, true
}

// nullCmdNames is the names whose value a command of redirections alone
// runs.
var nullCmdNames = map[string]bool{"NULLCMD": true, "READNULLCMD": true}

// namedDirTilde reports whether word opens with a `~` form other than the
// home folder (`~`, `~/`) and the stack and current-directory forms
// (stackTilde, currentTilde): a named directory, `~name`.
func namedDirTilde(word string) bool {
	lead, _, _ := strings.Cut(word, "/")
	return len(lead) > 1 && strings.HasPrefix(lead, "~") && !stackTilde(lead) && !currentTilde(lead)
}
