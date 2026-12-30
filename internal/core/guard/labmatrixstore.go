package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// A lab matrix run is recorded by the person's approval (`abcd lab matrix
// <lab-id> <declaration.json> --approve <digest>`, refused to an agent as
// abcd-lab-matrix-approve), and what the run's cells may start rests on that
// record: a matrix cell keeps runner.Config.OverrideCell's rule, any runner
// the machine file enables, because the run it belongs to is one the person
// recorded. The record is plain files under the lab's state/matrix/ in abcd's
// home (~/.abcd.noindex/lab/<root-sha>/<lab-id>/state/matrix/<run-id>/), which
// launching and judging a cell read back, so a record an agent writes there by
// hand is a run no person approved. A shell line that writes there is refused
// here, and a file tool through LabMatrixStorePath, as the allow store, the
// stop and the settings file are guarded. The verbs that write the record are
// abcd's own process, which neither reads; a read, and a removal, which only
// takes a record away, are not refused.

// labMatrixStoreEntryID is the reserved id a write into a lab's state/matrix/
// is refused under.
const labMatrixStoreEntryID = "lab-matrix-store-write"

// The lab store's layout below abcd's home: lab/<root-sha>/<lab-id>/state/matrix.
// The lab package names them; a test there holds the two together, since this
// package cannot import it.
const (
	labStoreDir        = "lab"
	labMatrixStateDir  = "state"
	labMatrixRecordDir = "matrix"
)

// labMatrixStoreReason and labMatrixStoreSuccessor are what a refused write
// says, on a shell line and through a file tool alike. A shell line refused for
// a file or a tree placed where a folder on the way to the records stands, or
// for a target it does not fix, gives the reason that says so, and a target it
// does not fix the successor that says how to spell one it does.
const (
	labMatrixStoreReason      = "This writes into a lab's state/matrix/, where the runs the person approved are recorded: launching or judging a cell starts it on the runner its run's record names, so a record an agent writes there is a run no person approved."
	labMatrixAncestorReason   = "This places a file or a tree where a folder on the way to a lab's state/matrix/ stands or belongs (abcd's home folder, its lab store, a repository's folder in it, a lab's, or its state/), so what stands there can hold run records no person approved, which launching or judging a cell starts."
	labMatrixUnfixedReason    = "This writes to a path the line does not fix, where it may land in a lab's state/matrix/, where the runs the person approved are recorded: the line names abcd's home folder and its lab store or state/matrix, changes directory into the lab store, or spells state then matrix in the target itself. A record an agent writes there is a run no person approved."
	labMatrixSwapReason       = "This writes to a relative path after a cd that does not name one directory: one with two or more operands (zsh's cd old new swaps the first operand's text in the shell's directory for the second's), one whose operand carries an unquoted expansion other than a plain name, one a modifier or operator keeps one word, or a command substitution ($d:s/a/b/, ${d:-$x}, ${d[1]}, a glob), \"$@\" or an array's name and can split into more operands, or one an eval, a source or a function's body can run. So the line does not fix where the shell stands, and the write may land in a lab's state/matrix/, where the runs the person approved are recorded. A record an agent writes there is a run no person approved."
	labMatrixStoreSuccessor   = "Leave the record to abcd's verbs: show the person the plan `abcd lab matrix <lab-id> <declaration.json>` prints, and let them approve it with `abcd lab matrix <lab-id> <declaration.json> --approve <digest>` themselves."
	labMatrixUnfixedSuccessor = "Spell the target as a full path the line fixes, with no variable, substitution, pattern group or unfixed cd before it (an absolute path, or one under a cd to an absolute path), so the guard can see where it lands; a run record itself is left to abcd's verbs."
)

// LabMatrixStorePath reports whether p is in a lab's state/matrix/ in abcd's
// home, or is that folder, with case folded since the volume may fold it.
func LabMatrixStorePath(p string) bool {
	rest, ok := labStoreRest(p)
	return ok && len(rest) >= 4 && rest[2] == labMatrixStateDir && rest[3] == labMatrixRecordDir
}

// LabMatrixStoreRefusal is what a file tool refused LabMatrixStorePath is told.
func LabMatrixStoreRefusal() string {
	return labMatrixStoreReason + " " + labMatrixStoreSuccessor
}

// labStoreRest is p's folded components below the first abcd home folder's
// lab store it passes through, and whether it passes through one.
func labStoreRest(p string) ([]string, bool) {
	if p == "" {
		return nil, false
	}
	parts := strings.Split(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(p), true)), "/")
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == home && parts[i+1] == labStoreDir {
			return parts[i+2:], true
		}
	}
	return nil, false
}

// labMatrixStoreSignal refuses a line that writes into a lab's state/matrix/:
// a write whose target is there, a tree placed (a move, a copy, an archive
// unpacked) on a folder above it that can bring one in, or a file or link
// made where one of those folders should stand. A folder above the records
// that the line itself moves or removes is judged gone, whatever stands there
// before the line runs, so a tree the line then places at its name takes its
// place. A removal by a glob of one name in a folder the line fixes judges
// gone only what the glob can match there, and a find started at a path the
// line fixes what is at or below it; where a move or removal on the line has
// a source the line does not fix otherwise (a variable, a glob across
// folders, the words xargs adds, a find started where the line does not say),
// every folder above the records is judged gone. Only a line that can name
// abcd's home folder or state/matrix is read (labMatrixLineNames, which drops
// quotes and backslashes and reads pattern or expansion syntax in a name only
// where that folder can sit), so every other line costs nothing.
//
// A path is read by the store's own suffix below abcd's home folder
// (lab/<root-sha>/<lab-id>/state/matrix, labWordRests), wherever a word, a
// redirect target or a cd operand spells it and whatever comes before it: ~,
// $HOME, ${HOME}, ~user, a quoted or unknown variable. A word the line does
// not fix stays unfixed: one that spells a folder on the way names no folder
// that stands, and a name in it carrying pattern or expansion syntax can be
// any name. A write whose target the line does not fix and that spells no
// such suffix is refused on a line that names abcd's home folder and the lab
// store or state/matrix, as the allow store's rule refuses one on a line that
// names its store, and on one that changes directory into the lab store or
// below it; on any other line, a line that names the home through a worktree
// included, only where its own text spells state then matrix or state then a
// name the line does not fix (spellsStateMatrix). A word a pattern group stands glued to
// (`st(a)te`, `/tmp/p/(x|y)`) is read whole, as zsh reads it, and not fixed
// (segment.gluedWhole). Where each command runs is the one walk of the line
// (walkLine): a relative name is judged in every directory its command may
// run in, abcd's home folder among them after a cd whose operand is not
// fixed on a line that names it. Where the walk cannot fix that place (a
// relative cd a loop repeats, zsh's chdir, a cd list with no room left, text
// run later), a relative write is also judged as a target the line does not
// fix, a write into the directory itself as a tree. After a cd with two
// operands (zsh's `cd old new`) the shell may stand anywhere, whatever the
// line names, and a relative write there is refused on any line
// (labMatrixSwapReason).

func (r Registry) labMatrixStoreSignal(command string, rc *readCtx, v verdicts) (payloadSignal, bool) {
	if rc == nil {
		return payloadSignal{}, false
	}
	// The line's names are read from its text with the pattern and
	// expansion bytes no shell reads as such made plain: quoted text and a
	// here-document's body are data, so a sed script, a Python body or a
	// quoted message names no folder by a group or a glob it holds. A
	// string the line runs as commands is read as its own commands too
	// (valueParts).
	plain := literalPatternsPlain(command)
	folded := fsutil.FoldPath(plain, true)
	// Every word is read in the place its command runs in (walkLine): the
	// line's text cut where each of its commands starts, and each reading
	// and string run, where it runs.
	walk := walkLine(rc, v.segs, command, false)
	// A cd with two operands may take the shell anywhere, whatever the
	// line names: a relative write after it is refused (dirPlace.anywhere).
	gitEnv := strings.Contains(command, "GIT_")
	if walk.all.anywhere {
		for _, u := range walk.uses(v) {
			if u.anywhere && !u.remove && !(u.gitRead && !gitEnv) {
				return labMatrixRefusal(labMatrixSwapReason), true
			}
		}
	}
	names := labMatrixLineNames(folded, walk.parts(plain))
	// A value read where it is used names the store where it spells the lab
	// store, state/matrix or abcd's home folder there, as the same text
	// written there does; a value that could only be abcd's home folder by a
	// bare glob names nothing more than its own text does.
	if values := labMatrixLineNames(folded, walk.valueParts()); values.store || values.named || values.home {
		names = labLineNames{home: names.home || values.home, store: names.store || values.store,
			named: names.named || values.named, lab: names.lab || values.lab}
	}
	if !names.store {
		// A directory a cd takes the shell to in a lab store names abcd's
		// home folder and its lab store, as the same directory written in
		// the line does, however the cd spelled it (`$OLDPWD/…`, `~1/…`).
		home := fsutil.FoldPath(abcdhome.Rel(), true)
		probe := newStoreView(rc, nil)
	dirs:
		for _, d := range walk.all.dirs {
			if !concreteDir(d) || containsString(walk.start.dirs, d) {
				continue
			}
			// A directory is read as written and where it really is: a
			// link the cd passed through (`cd 1/…`, 1 leading to abcd's
			// home folder) names the store by where it leads.
			for _, e := range []string{d, fsutil.RealExistingPath(d)} {
				if spellsStoreName(e) && len(probe.labWordRests(e)) > 0 {
					names.home, names.store, names.lab = true, true, true
					break dirs
				}
				if path.Base(filepath.ToSlash(fsutil.FoldPath(e, true))) == home {
					names.home = true
				}
			}
		}
	}
	if !names.home && !names.named {
		return payloadSignal{}, false
	}
	if names.home {
		walk = walkLine(rc, v.segs, command, true)
	}
	view := walk.lineView()
	view.slashy = slashWritten(command)
	view.lineSet = linePlacedValues(command)
	// A place the line does not fix, or more directories than the walk
	// follows, leaves the line open, and one that could name the lab store
	// changed into it, as does a directory a cd names in the store.
	cds, open, full := walk.dirs()
	into := open && names.store || full && names.home && names.lab
	for _, d := range cds {
		if spellsStoreName(d) && len(view.labWordRests(d)) > 0 {
			into = true
		}
	}
	loose := names.home && (names.store || names.named) || into
	uses := walk.uses(v)
	var gone []goneSpot
	anyGone := false
	for _, u := range uses {
		switch {
		case !u.remove:
		case u.ok && u.glob == "":
			// A fixed path, or a find started there: what goes is at or
			// below it.
			gone = append(gone, goneSpot{dir: u.path}, goneSpot{dir: fsutil.RealExistingPath(u.path)})
		case u.ok && globOfOneName(u.glob):
			// A glob of one name in a folder the line fixes: what goes is
			// what the glob matches there, not the folder.
			gone = append(gone, goneSpot{dir: u.path, glob: u.glob}, goneSpot{dir: fsutil.RealExistingPath(u.path), glob: u.glob})
		default:
			anyGone = true
		}
	}
	// A `git -C` whose subcommand only reads writes nothing there, as the
	// same command run in that directory does not, unless the line sets
	// one of git's own variables (GIT_DIR, GIT_INDEX_FILE, …).
	for _, u := range uses {
		if u.gitRead && !gitEnv {
			continue
		}
		if reason := view.labMatrixStoreUse(u, loose, anyGone, gone); reason != "" {
			return labMatrixRefusal(reason), true
		}
	}
	return payloadSignal{}, false
}

// labMatrixRefusal is the lab store's refusal, for the reason given, with the
// successor that fits it.
func labMatrixRefusal(reason string) payloadSignal {
	successor := labMatrixStoreSuccessor
	if reason == labMatrixUnfixedReason || reason == labMatrixSwapReason {
		successor = labMatrixUnfixedSuccessor
	}
	return payloadSignal{
		id:        labMatrixStoreEntryID,
		verdict:   VerdictBlock,
		family:    "lab matrix",
		reason:    reason,
		successor: successor,
	}
}

// spellsStateMatrix reports whether a target's own text, as the shell reads
// it, spells state then matrix as adjacent components: state by its name, or
// by a spelling that can be it (nameCanBe) where state can sit (storeWord.
// stateAt), and matrix by its name or such a spelling after it. A component
// carrying a value can be either only where the bytes it spells around the
// value can (`$name.txt` and `test-$$.log` are neither), and a pair of which
// both are only values the line does not fix (`$A/$B`, `$out/${f##*/}`), or a
// value beside a bare `*` (`"$BIN"/*`, `"$d"/*/`), spells neither: one value
// is not both names at once, and a `*` beside it spells no byte of its own.
func (v storeView) spellsStateMatrix(word string) bool {
	for _, r := range v.readWord(word) {
		for i := r.own; i+1 < len(r.parts); i++ {
			a, b := r.parts[i], r.parts[i+1]
			if (onlyValues(a) || a == "*") && (onlyValues(b) || b == "*") && (onlyValues(a) || onlyValues(b)) {
				continue
			}
			if r.stateAt(i, false) && nameCanBe(r.parts[i+1], labMatrixRecordDir) {
				return true
			}
		}
	}
	return false
}

// labLineNames is what a folded line could name of the store: home, abcd's
// home folder; store, the lab store in it; named, state/matrix, or the lab
// store and a matrix; and lab, a component that could be the lab store's
// name.
type labLineNames struct {
	home, store, named, lab bool
}

// labMatrixLineNames reads a folded line for the store, as the shell reads
// its words: a backslash-newline joined, quotes and backslashes dropped, and
// a pattern group or a substitution glued inside a word kept in it. A
// component names abcd's home folder where it is that name, or where it
// carries pattern or expansion syntax (a glob, a brace, a group, a variable,
// a substitution) and sits where the home folder sits (storeWord.at); below
// one that can be the home, lab, state and matrix are read the same way at
// their own places. So `~/.abcd.noinde{x,x}` and `/Users/*/.abcd.noindex`
// name it, and `*/*` or `internal/*/*` in a directory the line fixes, or
// `/tmp/*/*`, name nothing. The lab store is named by its own path below the
// home folder, so a line that names another folder there (the worktree store)
// and a matrix names neither.
func labMatrixLineNames(folded string, parts []linePart) labLineNames {
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	text := lineText(folded)
	n := labLineNames{home: strings.Contains(text, home)}
	n.store = n.home && namesWord(text, home+"/"+labStoreDir)
	n.named = strings.Contains(text, labMatrixStateDir+"/"+labMatrixRecordDir)
	inHome := false
	for _, part := range parts {
		inHome = inHome || part.view.dirsInHome()
	}
	// A part's text is read too: a string the line runs or a reading with
	// its values in place can spell what the line's own text does not.
	plain := func(text string) bool {
		return !strings.ContainsAny(text, linePatternBytes) && !strings.Contains(text, labMatrixRecordDir) &&
			!(inHome && strings.Contains(text, labStoreDir))
	}
	if !n.home && !n.named && plain(text) {
		quiet := true
		for _, part := range parts {
			quiet = quiet && plain(lineText(part.text))
		}
		if quiet {
			return n
		}
	}
	matrix := false
	for _, part := range parts {
		for _, w := range lineWords(lineText(part.text)) {
			if namesNothing(w, home) {
				continue
			}
			n.read(part.view.readWord(w), &matrix)
		}
	}
	n.named = n.named || n.store && (matrix || strings.Contains(text, labMatrixRecordDir))
	return n
}

// namesNothing reports whether a folded word names nothing of the store
// wherever it is read: it carries no pattern or expansion syntax and no ~,
// climbs nowhere, and none of its components is abcd's home folder, lab,
// state or matrix, so each of its own components is a plain name that is
// none of them, which a place below any directory leaves the same. Such a
// word is not read in each directory its command may run in, so the cost of a
// line's plain words does not grow with how deep those directories are.
func namesNothing(w, home string) bool {
	if strings.ContainsAny(w, linePatternBytes+"~"+string([]byte{unknownMark, varMark})) {
		return false
	}
	for _, c := range strings.Split(w, "/") {
		switch c {
		case home, labStoreDir, labMatrixStateDir, labMatrixRecordDir, "..":
			return false
		}
	}
	return true
}

// linePart is a piece of a folded line whose relative words resolve in the
// directories view holds.
type linePart struct {
	text string
	view storeView
}

// read adds what the readings of one word can name of the store to n, and
// to matrix whether a component can be matrix where it can sit. A component
// that can be the lab store names abcd's home folder too, though the word's
// own components start below it, as a relative climb through the home from a
// directory inside it does (`../../../lab` from a worktree in the store).
func (n *labLineNames) read(reads []storeWord, matrix *bool) {
	for _, r := range reads {
		for i := r.own; i < len(r.parts); i++ {
			if r.homeAt(i, true) {
				n.home = true
			}
			if i > 0 && r.labAt(i, true) {
				n.store, n.home = true, true
			}
			// Two components that are only values spell neither name
			// (spellsStateMatrix): one value is not both.
			if i+1 < len(r.parts) && !(onlyValues(r.parts[i]) && onlyValues(r.parts[i+1])) &&
				r.stateAt(i, true) && r.canBe(i+1, labMatrixRecordDir, true) {
				n.named = true
			}
			n.lab = n.lab || r.parts[i] == labStoreDir || r.labAt(i, true) || r.free[i] && r.canBe(i, labStoreDir, true)
			*matrix = *matrix || r.parts[i] == labMatrixRecordDir || r.canBe(i, labMatrixRecordDir, true) && (r.free[i] || i > 0 && r.stateAt(i-1, true))
		}
	}
}

// literalPatternBytes are the bytes the shell reads as pattern or
// expansion syntax where it reads them at all (linePatternBytes, with the
// brackets that close them).
const literalPatternBytes = "*?[]{}()$`#^"

// literalPatternsPlain is text, byte for byte its length, with each pattern
// or expansion byte the shell reads as data made plain (an underscore):
// every one in single quotes, the pattern bytes in double quotes outside a
// $(…), ${…} or backtick substitution, and those in a here-document's body,
// all of them where its delimiter is quoted and the pattern bytes outside a
// substitution where it is not. A shell never reads a group or a glob in
// that text where it stands, so a sed script, an inline script or a
// here-document's body names no folder by one. A quoted text or a body that
// spells one of the store's names by a glob (globSpellsStore) is kept as
// written: a value the line expands unquoted later is matched as that
// pattern. A comment, a backslash's byte and the text outside quotes are
// kept as written, and so is a body whose delimiter line never comes. The
// body of a here-document a listed reader takes as data (heredocData) is
// blanked whole where its delimiter is quoted or it holds no `$`, backtick
// or backslash, and where the line, outside quotes and bodies, holds
// nothing that could carry the reader's output elsewhere (lineSendsOutput):
// it is input, and names nothing on the line.
func literalPatternsPlain(text string) string {
	return plainPatterns(text, false)
}

// plainPatterns is literalPatternsPlain over text that stands inside a
// substitution where nested is set, whose output the line reads, so no
// here-document body in it is blanked.
func plainPatterns(text string, nested bool) string {
	b := []byte(text)
	// plain makes plain the bytes at each of at, unless the text from
	// start to end spells one of the store's names by a glob.
	plain := func(at []int, start, end int, all bool) {
		if len(at) == 0 || globSpellsStore(text[start:end]) {
			return
		}
		for _, i := range at {
			if c := b[i]; all || c != '$' && c != '`' {
				b[i] = '_'
			}
		}
	}
	// live is the pattern bytes from i to the first stop byte outside a
	// substitution (end where stop is 0), each substitution kept as
	// written, and where it stopped.
	live := func(i, end int, stop byte) ([]int, int) {
		var at []int
		for i < end {
			c := text[i]
			switch {
			case stop != 0 && c == stop:
				return at, i
			case c == '\\':
				i += 2
				continue
			case c == '$' && i+1 < end && (text[i+1] == '(' || text[i+1] == '{'):
				open, shut, depth := text[i+1], byte(')'), 0
				if open == '{' {
					shut = '}'
				}
				j := i + 1
				for ; j < end; j++ {
					if text[j] == open {
						depth++
					} else if text[j] == shut {
						depth--
						if depth == 0 {
							break
						}
					}
				}
				if open == '(' && i+2 < j {
					// A substitution's commands, read as the line's are.
					copy(b[i+2:j], plainPatterns(text[i+2:j], true))
				}
				i = j + 1
				if open == '{' && i < end && text[i] == '[' {
					i = keepSubscript(text, i, end)
				}
				continue
			case c == '$' && i+1 < end:
				// A value: its name, or one special parameter's byte, and a
				// subscript zsh reads after it (`$m[1]`), kept as written.
				j := i + 1
				if isNameByte(text[j]) {
					for j < end && isNameByte(text[j]) {
						j++
					}
				} else if strings.IndexByte("#?*@!$-", text[j]) >= 0 {
					j++
				}
				if j < end && text[j] == '[' {
					j = keepSubscript(text, j, end)
				}
				i = j
				continue
			case c == '`':
				j := i + 1
				for j < end && text[j] != '`' {
					j++
				}
				if i+1 < j {
					copy(b[i+1:j], plainPatterns(text[i+1:j], true))
				}
				i = j + 1
				continue
			case c != '$' && strings.IndexByte(literalPatternBytes, c) >= 0:
				at = append(at, i)
			}
			i++
		}
		return at, min(i, end)
	}
	type document struct {
		heredoc
		// data says the command reads the body as data alone
		// (heredocData), and toFile that its own redirections send all it
		// prints to a file and nothing else (heredocToFile).
		data, toFile bool
	}
	var pending []document
	// bodies is each body met, judged once the whole line is read, and
	// sends says the line holds something outside quotes and bodies that
	// can carry a command's output elsewhere (lineSendsOutput).
	type body struct {
		document
		from, next int
	}
	var bodies []body
	sends := nested
	// start is where the command being read starts.
	start := 0
	// braces counts the `${` open where the scan stands: their braces start
	// no command. defines says the line itself redefines cat (textDefinesFunction).
	// after is where the last here-document body read ends: a command starts
	// there too.
	braces, defines, after := 0, false, 0
scan:
	for i := 0; i < len(text); i++ {
		c, cmd := text[i], max(start, after)
		switch {
		case c == '{' && i > 0 && text[i-1] == '$':
			braces++
		case c == '}' && braces > 0:
			braces--
		case strings.IndexByte(";&|(){}`", c) >= 0 || c == '\n' && len(pending) == 0:
			start = i + 1
		}
		switch {
		case c == '\\':
			i++
		case c == '#' && (i == 0 || strings.IndexByte(" \t\n;&|(", text[i-1]) >= 0):
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case c == '$' && i+2 < len(text) && text[i+1] == '(' && text[i+2] == '(':
			// Arithmetic, where << shifts: kept as written.
			depth := 0
			for j := i + 1; j < len(text); j++ {
				i = j
				if text[j] == '(' {
					depth++
				} else if text[j] == ')' {
					depth--
				}
				if depth == 0 {
					break
				}
			}
		case c == '\'':
			j := i + 1
			var at []int
			for j < len(text) && text[j] != '\'' {
				if strings.IndexByte(literalPatternBytes, text[j]) >= 0 {
					at = append(at, j)
				}
				j++
			}
			plain(at, i+1, j, true)
			i = j
		case c == '"':
			at, stop := live(i+1, len(text), '"')
			plain(at, i+1, stop, false)
			sends = sends || strings.Contains(text[i+1:stop], "$(") || strings.IndexByte(text[i+1:stop], '`') >= 0
			i = stop
		case c == '<' && i+1 < len(text) && text[i+1] == '<' && (i+2 >= len(text) || text[i+2] != '<') && (i == 0 || text[i-1] != '<'):
			hd, next, err := readHeredocDelim(text, i+2)
			if err == nil && (hd.quoted || isDelimStart(hd.delim)) {
				pending = append(pending, document{heredoc: hd,
					data: heredocData(text[start:i]), toFile: heredocToFile(text, start, i, next)})
				i = next - 1
			} else {
				i++
			}
		case c == '\n' && len(pending) > 0:
			from := i + 1
			for _, hd := range pending {
				next, _, found := readHeredocBody(text, from, hd.heredoc, false)
				if !found {
					break scan
				}
				bodies = append(bodies, body{hd, from, next})
				from = next
			}
			pending = pending[:0]
			i, after = from-1, from
		default:
			sends = sends || lineSendsOutput(text, i)
			defines = defines || textDefinesFunction(text, cmd, i)
		}
	}
	for _, d := range bodies {
		from, next := d.from, d.next
		if d.data && !nested && (!sends || d.toFile && !defines) && (d.quoted || !strings.ContainsAny(text[from:next], "$`\\")) {
			// A body read as data alone names nothing on the line.
			for k := from; k < next; k++ {
				if text[k] != '\n' {
					b[k] = ' '
				}
			}
		} else if d.quoted {
			var at []int
			for k := from; k < next; k++ {
				if strings.IndexByte(literalPatternBytes, text[k]) >= 0 {
					at = append(at, k)
				}
			}
			plain(at, from, next, true)
		} else {
			at, _ := live(from, next, 0)
			plain(at, from, next, false)
		}
	}
	return string(b)
}

// lineSendsOutput reports whether the unquoted byte at i of a shell line
// starts something that can carry a command's output to another command or
// to a later word: a pipe (`|`, `|&`; `||` is no pipe), a process
// substitution (`<(`, `>(`, zsh's `=(`, and with it an array's `=(`), a
// command substitution (`$(`, a backtick), a
// function's definition (`name()`, `function`), or exec or coproc, which
// can wire a descriptor to one. It reads no nesting: a line holding any of
// them keeps every here-document body on it as written.
func lineSendsOutput(text string, i int) bool {
	c := text[i]
	next := byte(0)
	if i+1 < len(text) {
		next = text[i+1]
	}
	switch {
	case c == '|':
		return next != '|' && (i == 0 || text[i-1] != '|')
	case c == '`':
		return true
	case (c == '$' || c == '<' || c == '>' || c == '=') && next == '(':
		return true
	case c == '(':
		j := i + 1
		for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
			j++
		}
		return j < len(text) && text[j] == ')'
	case c >= 'a' && c <= 'z' && (i == 0 || !isNameByte(text[i-1])):
		j := i
		for j < len(text) && isNameByte(text[j]) {
			j++
		}
		switch text[i:j] {
		case "function", "exec", "coproc":
			return true
		}
	}
	return false
}

// heredocReaders are the commands that read a here-document's body as data
// or as a script of their own, never as names of files to write or
// commands for this shell: the body names nothing the line writes.
var heredocReaders = map[string]bool{
	"cat": true, "tee": true, "python": true, "python3": true, "node": true, "ruby": true, "perl": true,
	"gh": true, "jq": true, "grep": true, "sort": true, "uniq": true, "wc": true, "head": true, "tail": true,
	"diff": true, "pbcopy": true, "base64": true,
}

// heredocToFile reports whether the command around a here-document's `<<`
// at i is the plain form a note or a script is written in: cat, after any
// assignments and the reserved words heredocData passes, its text from start
// and the rest of the delimiter's line from next holding one redirection of
// its standard output (`>` or `>>`) to a target whose last component is
// spelled out, standing last, and nothing else that could change where the
// output goes: no quote, backslash, comment, parenthesis, brace, `&`,
// backtick, pipe, `;`, `<` or descriptor number. The target alone may be one
// double-quoted word, and may hold `$NAME` and `${NAME}`, where it holds
// nothing but those, a leading `~/`, letters, digits and the plain file-name
// bytes `/._-+@:,=%`, as plainTarget reads them (`=` not first, `:` not
// straight after a `$NAME`). It fails closed: any other form reads as false.
// cat's own output then goes to that file and to no other command.
func heredocToFile(text string, start, i, next int) bool {
	eol := strings.IndexByte(text[next:], '\n')
	if eol < 0 {
		eol = len(text)
	} else {
		eol += next
	}
	before, after := text[start:i], text[next:eol]
	words := strings.Fields(before + " " + after)
	at := -1
	for k, w := range words {
		if strings.Contains(w, ">") {
			if at >= 0 || w[0] != '>' {
				return false
			}
			at = k
		}
	}
	if at < 0 {
		return false
	}
	op := words[at][:len(words[at])-len(strings.TrimLeft(words[at], ">"))]
	target, last := words[at][len(op):], at
	if len(op) > 2 {
		return false
	}
	if target == "" {
		if at+1 >= len(words) {
			return false
		}
		target, last = words[at+1], at+1
	}
	target, ok := plainTarget(target)
	if !ok {
		return false
	}
	// Every other word, and the bytes around them, holds nothing that could
	// change where the output goes.
	for k, w := range words {
		if k != at && k != last && (strings.ContainsAny(w, "'\"\\#()&`|;<>{}") || strings.Contains(w, "$")) {
			return false
		}
	}
	// The target stands last: on the delimiter's line where that line holds
	// a word, else last before the `<<`.
	if strings.TrimSpace(after) != "" {
		if last != len(words)-1 || len(strings.Fields(before)) > at {
			return false
		}
	} else if last != len(words)-1 {
		return false
	}
	reader := ""
	for k, w := range words {
		if k == at || k == last || w == "time" || w == "!" || w == "then" || w == "do" || w == "else" ||
			assignedName(w[:max(strings.IndexByte(w, '='), 0)]) && strings.IndexByte(w, '=') > 0 {
			continue
		}
		reader = w
		break
	}
	name := target[strings.LastIndexByte(target, '/')+1:]
	return path.Base(reader) == "cat" &&
		name != "" && !strings.ContainsAny(name, "$*?[") && strings.Trim(name, "0123456789") != "" &&
		!strings.HasPrefix(target, "/dev/") && !strings.HasPrefix(target, "/proc/") &&
		name != "stdout" && name != "stderr" && name != "stdin" && name != "tty"
}

// plainTarget is a redirection's target with one pair of double quotes
// round the whole word taken off and each `${NAME}` read as `$NAME`, where
// the word holds nothing but those, `$NAME`, a leading `~/`, letters,
// digits and the plain file-name bytes `/._-+@:,=%` (`=` not first, which
// zsh expands, and `:` not straight after a `$NAME`, where zsh reads a
// modifier); ok is false for any other word.
func plainTarget(word string) (string, bool) {
	if len(word) >= 2 && word[0] == '"' && word[len(word)-1] == '"' {
		word = word[1 : len(word)-1]
	}
	var b strings.Builder
	// name says the bytes read last are an unbraced `$NAME`'s name.
	name := false
	for k := 0; k < len(word); k++ {
		c := word[k]
		afterName := name
		name = name && isNameByte(c)
		switch {
		case c == ':' && afterName:
			return "", false
		case k == 0 && strings.HasPrefix(word, "~/"):
			b.WriteString("~/")
			k++
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("/._-+@:,%", c) >= 0 ||
			c == '=' && k > 0:
			b.WriteByte(c)
		case c == '$' && k+1 < len(word) && word[k+1] == '{':
			end := strings.IndexByte(word[k+2:], '}')
			if end <= 0 || !assignedName(word[k+2:k+2+end]) {
				return "", false
			}
			b.WriteString("$" + word[k+2:k+2+end])
			k += 2 + end
		case c == '$' && k+1 < len(word) && isNameStart(word[k+1]):
			b.WriteByte('$')
			name = true
		default:
			return "", false
		}
	}
	return b.String(), b.Len() > 0
}

// textDefinesFunction reports whether the unquoted byte at i of a shell line,
// in the command starting at cmd, starts a definition of a function named cat,
// so that the line itself redefines cat: an empty `( )` after the word cat
// (zsh takes several names before it, and quotes round a name), or the word
// function with cat among the names after it, where a backslash-newline
// reads as a blank. A function word with no cat after it, as in a grep for
// it, defines nothing read here.
func textDefinesFunction(text string, cmd, i int) bool {
	blank := func(c byte) bool { return c == ' ' || c == '\t' }
	joined := func(k int) bool { return k+1 < len(text) && text[k] == '\\' && text[k+1] == '\n' }
	names := func(part string) []string {
		var out []string
		for _, w := range strings.Fields(part) {
			out = append(out, strings.NewReplacer("'", "", `"`, "", `\`, "").Replace(w))
		}
		return out
	}
	switch c := text[i]; {
	case c == '(':
		j := i + 1
		for j < len(text) && blank(text[j]) {
			j++
		}
		return j < len(text) && text[j] == ')' && slices.Contains(names(text[cmd:i]), "cat")
	case c == 'f' && strings.HasPrefix(text[i:], "function") && (i == 0 || !isNameByte(text[i-1])) &&
		i+len("function") < len(text) && (blank(text[i+len("function")]) || joined(i+len("function"))):
		var rest strings.Builder
		for k := i + len("function"); k < len(text) && strings.IndexByte("(){};&|\n", text[k]) < 0; k++ {
			if joined(k) {
				rest.WriteByte(' ')
				k++
				continue
			}
			rest.WriteByte(text[k])
		}
		return slices.Contains(names(rest.String()), "cat")
	}
	return false
}

// heredocData reports whether the command whose text runs up to a
// here-document's `<<` reads the body as data alone: its first word after
// any assignments and reserved words is plain and one of heredocReaders, or
// git committing with the body as its message.
func heredocData(cmd string) bool {
	words := strings.Fields(cmd)
	for k, w := range words {
		switch {
		case w == "!" || w == "then" || w == "do" || w == "else" || w == "time":
			continue
		case assignedName(w[:max(strings.IndexByte(w, '='), 0)]) && strings.IndexByte(w, '=') > 0:
			continue
		}
		if strings.ContainsAny(w, "'\"$`\\*?[{(") {
			return false
		}
		head := path.Base(w)
		if head == "git" {
			return k+1 < len(words) && words[k+1] == "commit"
		}
		return heredocReaders[head] || strings.HasPrefix(head, "python3.")
	}
	return false
}

// globSpellsStore reports whether a word of text, read as a plain glob,
// spells abcd's home folder or one of the lab store's folders in one of its
// components: a glob that matches the name and holds bytes of its own,
// outside a bracket, for at least half of it (`.abcd.noinde[x]`, `st?te`),
// where a regular expression's `.*?` or `[0-9]*m`, or a slice's
// `s[:i]+s[j:]`, holds fewer.
func globSpellsStore(text string) bool {
	if !strings.ContainsAny(text, "*?[") {
		return false
	}
	names := []string{fsutil.FoldPath(abcdhome.Rel(), true), labStoreDir, labMatrixStateDir, labMatrixRecordDir}
	for _, w := range strings.FieldsFunc(fsutil.FoldPath(text, true), func(r rune) bool {
		return strings.ContainsRune(" \t\n'\"=;&|<>(){}", r)
	}) {
		for _, c := range strings.Split(w, "/") {
			if !strings.ContainsAny(c, "*?[") || !globHasLiteral(c) {
				continue
			}
			// Its literal bytes are counted as globMatches reads it: two
			// bracket sets or more as one *.
			read := c
			if !plainBrackets(read) {
				read = bracketsAsStar(read)
			}
			for _, n := range names {
				if 2*globLiterals(read) >= len(n) && globCanBe(c, n) {
					return true
				}
			}
		}
	}
	return false
}

// globLiterals is how many bytes of a plain glob match only themselves: those
// outside a bracket that are not * or ?.
func globLiterals(c string) int {
	n := 0
	for i := 0; i < len(c); i++ {
		switch c[i] {
		case '*', '?':
		case '[':
			if j := strings.IndexByte(c[i+1:], ']'); j >= 0 {
				i += j + 1
			}
		default:
			n++
		}
	}
	return n
}

// linePatternBytes are the bytes of the pattern and expansion syntax the
// rule reads a line's words for: those of a plain glob, a brace, a group, a
// variable or a substitution, and zsh's # and ^ operators, which leave a name
// unfixed as unfixedName reads it.
const linePatternBytes = "*?[{($`#^"

// lineText is a folded line as the rule reads its words: a backslash-newline
// joined, as the shell joins it, then quotes and backslashes dropped.
func lineText(folded string) string {
	return strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(strings.ReplaceAll(folded, "\\\n", ""))
}

// lineWords splits a line's text into words at blanks and shell operators.
// A pattern group opened inside a word stays in it (`.abcd.noinde(x)`), and a
// substitution, a ${…} expansion or a backtick pair stands in its word as one
// value the line does not fix (`.abcd.no$(true)index`, `${bin%/*}`), its own
// words read apart; a group or a backtick opening a word stands apart, and so do the
// words in it. A word with = before its first slash is read also as what
// follows that =, as an option's value.
//
// The line is read in one pass, however deep its values nest: each value
// open is a level of its own, reading its text as the line's is read, and
// one stack of the brackets open in every value says where each closes, so
// no text is read again for each value it stands in.
func lineWords(text string) []string {
	type level struct {
		cur []byte
		// open is the pattern groups glued inside the level's word.
		open []byte
		// braced records a level a `${` opened, start where its text
		// begins, and base the height of the shared stack its close pops
		// below.
		braced      bool
		start, base int
	}
	var out []string
	levels := []level{{}}
	// shut is the brackets open in the values open, innermost last.
	var shut []byte
	flush := func(cur []byte) {
		if len(cur) == 0 {
			return
		}
		w := string(cur)
		out = append(out, w)
		if i := strings.IndexByte(w, '='); i >= 0 && (strings.IndexByte(w, '/') < 0 || i < strings.IndexByte(w, '/')) && i+1 < len(w) {
			if assignedName(w[:i]) {
				// A variable's name is no folder: the value alone is read.
				out = out[:len(out)-1]
			}
			out = append(out, w[i+1:])
		}
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		// closer says c closed a bracket open in a value, so it opens none.
		closer := false
		if len(levels) > 1 {
			// Inside a value: the brackets say where it closes.
			switch {
			case len(shut) > 0 && c == shut[len(shut)-1]:
				shut = shut[:len(shut)-1]
				closer = true
			case c == '(':
				shut = append(shut, ')')
			case c == '`':
				shut = append(shut, '`')
			case c == '{':
				shut = append(shut, '}')
			}
			closed := false
			for len(levels) > 1 && len(shut) < levels[len(levels)-1].base {
				// The value closed: one value in the word around it, its
				// own words read apart. ${PWD} is the shell's current
				// directory, kept as it is spelled (pwdHeads).
				top := levels[len(levels)-1]
				flush(top.cur)
				levels = levels[:len(levels)-1]
				up := &levels[len(levels)-1]
				if top.braced && text[top.start:i] == "pwd" {
					up.cur = append(up.cur, "${pwd}"...)
				} else {
					up.cur = append(up.cur, unknownMark)
				}
				closed = true
			}
			if closed {
				continue
			}
		}
		l := &levels[len(levels)-1]
		if len(l.open) > 0 && c == '\n' {
			// No pattern group holds a line break the shell reads: the
			// group stands open only in text no shell reads as a word (a
			// quoted string, a here-document's body), so the word ends
			// with its line, as the group would.
			l.open = l.open[:0]
		}
		if len(l.open) > 0 {
			switch {
			case c == l.open[len(l.open)-1]:
				l.open = l.open[:len(l.open)-1]
			case c == '(':
				l.open = append(l.open, ')')
			case c == '`':
				l.open = append(l.open, '`')
			}
			l.cur = append(l.cur, c)
			continue
		}
		switch {
		case !closer && ((c == '(' || c == '{') && len(l.cur) > 0 && l.cur[len(l.cur)-1] == '$' || c == '`' && len(l.cur) > 0):
			if c != '`' {
				l.cur = l.cur[:len(l.cur)-1]
			}
			if len(levels) == 1 {
				closer := byte('`')
				switch c {
				case '(':
					closer = ')'
				case '{':
					closer = '}'
				}
				shut = append(shut, closer)
			}
			levels = append(levels, level{braced: c == '{', start: i + 1, base: len(shut)})
		case c == '(' && len(l.cur) > 0:
			l.cur = append(l.cur, c)
			l.open = append(l.open, ')')
		case strings.IndexByte(" \t\n\r;&|()<>`", c) >= 0:
			flush(l.cur)
			l.cur = l.cur[:0]
		default:
			l.cur = append(l.cur, c)
		}
	}
	// A value left open runs to the end: its words are read, and it stands
	// in its word as one value.
	for len(levels) > 1 {
		flush(levels[len(levels)-1].cur)
		levels = levels[:len(levels)-1]
		levels[len(levels)-1].cur = append(levels[len(levels)-1].cur, unknownMark)
	}
	flush(levels[0].cur)
	return out
}

// assignedName reports whether s, before a word's first =, is a variable's
// name as an assignment spells it (`x=`, `x+=`).
func assignedName(s string) bool {
	s = strings.TrimSuffix(s, "+")
	if s == "" || s[0] >= '0' && s[0] <= '9' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// lineCanBe reports whether a component of a line, quotes dropped, can be
// the folder name by its syntax: a plain glob that can match it, with no rule
// for a leading dot, since a shell option can lift it, or any other pattern
// or expansion syntax (unfixedName) whose fixed bytes can spell it
// (syntaxCanBe).
func lineCanBe(c, name string) bool {
	return c != "" && (unfixedName(c) && syntaxCanBe(c, name) || globCanBe(c, name))
}

// labMatrixRecorded reports whether a folded line's writes are read in the
// directories its reading places them in: a line that can name the lab store
// or a lab's state/matrix, with a relative word read as in a directory the
// line does not fix, since the line is not yet split.
func labMatrixRecorded(folded string, rc *readCtx) bool {
	n := labMatrixLineNames(folded, []linePart{{text: folded, view: newStoreView(rc, nil)}})
	return n.store || n.named
}

// storeView is what the lab store's rule knows of where a line's words sit:
// abcd's home folder's name, the account's home as components below the
// root, in each spelling, and the directories a relative word resolves
// against, nil where the line does not fix them. All are folded.
type storeView struct {
	name  string
	homes [][]string
	dirs  []string
	// slashy says the line holds a value whose own text can put a `/` where
	// it stands (slashWritten), so a mark the reading leaves glued to bytes
	// may be one (spans).
	slashy bool
	// placed is each variable the line sets to plain names alone before any
	// use of it, with those names (linePlacedValues): a word holding it is
	// read with each in place, as the same text written there.
	lineSet map[string][]string
}

// newStoreView is the view of a line read with rc, whose relative words
// resolve against dirs (nil: a directory the line does not fix).
func newStoreView(rc *readCtx, dirs []string) storeView {
	v := storeView{name: fsutil.FoldPath(abcdhome.Rel(), true)}
	for _, d := range dirs {
		v.dirs = append(v.dirs, path.Clean(filepath.ToSlash(fsutil.FoldPath(d, true))))
	}
	if rc == nil || rc.files == nil {
		return v
	}
	if !rc.homesRead {
		rc.homesRead = true
		if h := rc.files.shellHome(); filepath.IsAbs(h) {
			for _, p := range []string{h, fsutil.RealExistingPath(h)} {
				parts := rootParts(path.Clean(filepath.ToSlash(fsutil.FoldPath(p, true))))
				if !containsParts(rc.homes, parts) {
					rc.homes = append(rc.homes, parts)
				}
			}
		}
	}
	v.homes = rc.homes
	return v
}

// dirsInHome reports whether a directory a relative word resolves against is
// abcd's home folder or inside it, from where a relative climb reaches the lab
// store without spelling the home.
func (v storeView) dirsInHome() bool {
	for _, d := range v.dirs {
		if containsString(strings.Split(d, "/"), v.name) {
			return true
		}
	}
	return false
}

// rootParts is an absolute path's components below the root.
func rootParts(p string) []string {
	p = strings.TrimPrefix(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// containsParts reports whether list holds parts.
func containsParts(list [][]string, parts []string) bool {
	for _, l := range list {
		if strings.Join(l, "/") == strings.Join(parts, "/") {
			return true
		}
	}
	return false
}

// storeWord is one reading of a word's place: its components, folded, quotes
// and backslashes dropped; own, the first that is the word's own (a relative
// word is read below the directory it resolves against); at, whether each
// component sits where abcd's home folder sits; and free, whether what comes
// before a component leaves where it sits unfixed.
type storeWord struct {
	parts    []string
	own      int
	at, free []bool
	name     string
}

// readWord is each reading of a word's place. Where abcd's home folder sits
// is directly below ~, ~user, $HOME or ${HOME}, below an absolute prefix that
// is or can be the account's home, and anywhere in a relative word resolved
// against a directory the line does not fix. A word opening with another
// value the line does not fix (a variable, a substitution) leaves every
// place after it unfixed, and so does a component carrying expansion syntax
// or `**`; a bare `$X` opening a word stands for a path, not a name. `$PWD`
// and `${PWD}` are the shell's current directory, as `~+` is, so a word they
// open is read also as the relative one it is there.
//
// A `/` inside a value's expansion (`${d%/}`, `${f##*/}`, `$(basename a/b)`,
// backticks) is the operator's or the command's, not a path's: the word is
// cut into components only at a `/` outside them (valueSlashesHidden).
//
// Every component is read before the word is cleaned (cleanWord), so a `..`
// after a component the line does not fix never deletes it: every place from
// there on is unfixed. Where such a component stands directly before a `..`,
// the word is read also with it as `.` and as `..` (climbReadings), the
// places it leads to when it is either.
func (v storeView) readWord(word string) []storeWord {
	if word == "" {
		return nil
	}
	var out []storeWord
	for _, raw := range climbReadings(filepath.ToSlash(valueSlashesHidden(fsutil.FoldPath(lineText(word), true)))) {
		out = append(out, v.readRaw(raw)...)
	}
	return out
}

// readRaw is readWord for one spelling of the word, folded, quotes dropped.
func (v storeView) readRaw(raw string) []storeWord {
	// The lead is read before the word is cleaned, so a `..` after a lead
	// the line does not fix climbs from it rather than deleting it.
	lead, rest, _ := strings.Cut(raw, "/")
	switch {
	case lead == "":
		return []storeWord{v.placed(strings.Split(cleanWord(raw), "/"), 0, 1)}
	case stackTilde(lead):
		// `~+` and `~0` are the shell's current directory, so the word is
		// read also as the relative one it is there.
		out := []storeWord{v.unplaced(leadParts(lead, rest), 0)}
		if currentTilde(lead) {
			out = append(out, v.relative(cleanWord(rest))...)
		}
		return out
	case unfixedName(lead):
		out := []storeWord{v.unplaced(leadParts(lead, rest), 0)}
		if heads, ok := pwdHeads(lead); ok {
			out = append(out, v.relative(cleanWord(strings.Repeat("../", heads)+rest))...)
		}
		return out
	case lead == "~" || strings.HasPrefix(lead, "~") && tildeUser(lead[1:]):
		parts := leadParts(lead, rest)
		if len(parts) > 1 && parts[1] == ".." {
			// A climb above the home leaves every place after it unfixed.
			return []storeWord{v.unplaced(parts, 0)}
		}
		r := v.placed(parts, 0, len(parts))
		if len(parts) > 1 {
			r.at[1] = true
		}
		return []storeWord{r}
	}
	return v.relative(cleanWord(raw))
}

// pwdHeads reads a word's lead, folded, as the shell's current directory:
// `$PWD` or `${PWD}`, with zsh's `:h` modifiers after the name (`$PWD:h:h`,
// `${PWD:h}`) or a trim of `/*` (`${PWD%/*}`), each the folder above, as a
// `..` is (dirVarHeads). heads is how many.
func pwdHeads(lead string) (heads int, ok bool) {
	return dirVarHeads(strings.ToLower(lead), "pwd")
}

// cleanWord is path.Clean of a word, except that a `..` never cancels a
// component carrying syntax the guard does not read (anyDepth), and once
// such a component stands in the word every later `..` is kept as written:
// what it climbs from is not fixed.
func cleanWord(p string) string {
	if p == "" {
		return "."
	}
	abs := strings.HasPrefix(p, "/")
	var out []string
	loose := false
	for _, c := range strings.Split(p, "/") {
		switch {
		case c == "" || c == ".":
			continue
		case c == ".." && !loose && len(out) > 0 && out[len(out)-1] != "..":
			out = out[:len(out)-1]
		case c == ".." && !loose && len(out) == 0 && abs:
		default:
			out = append(out, c)
		}
		loose = loose || anyDepth(c)
	}
	joined := strings.Join(out, "/")
	switch {
	case abs:
		return "/" + joined
	case joined == "":
		return "."
	}
	return joined
}

// climbReadings is raw, and, where a component after the first that carries
// syntax the guard does not read stands directly before a `..`, raw with
// every such component read as `.` and again as `..`.
func climbReadings(raw string) []string {
	parts := strings.Split(raw, "/")
	dot := append([]string(nil), parts...)
	up := append([]string(nil), parts...)
	found := false
	for i := 1; i+1 < len(parts); i++ {
		if parts[i+1] == ".." && anyDepth(parts[i]) {
			dot[i], up[i], found = ".", "..", true
		}
	}
	if !found {
		return []string{raw}
	}
	return []string{raw, strings.Join(dot, "/"), strings.Join(up, "/")}
}

// relative is each reading of a cleaned relative word: below each directory
// it resolves against, or, where the line does not fix them, with every
// place unfixed.
func (v storeView) relative(w string) []storeWord {
	parts := strings.Split(w, "/")
	if v.dirs == nil {
		return []storeWord{v.unplaced(parts, 0)}
	}
	var out []storeWord
	for _, d := range v.dirs {
		joined := strings.Split(cleanWord(d+"/"+w), "/")
		own := strings.Count(d, "/") + 1
		for _, c := range parts {
			if c != ".." {
				break
			}
			own--
		}
		if own < 1 {
			own = 1
		}
		out = append(out, v.placed(joined, own, 1))
	}
	return out
}

// leadParts is a word's components from its lead, which is kept, and the
// rest of the word after it, cleaned on its own, so a `..` that climbs above
// the lead stays.
func leadParts(lead, rest string) []string {
	parts := []string{lead}
	if rest = cleanWord(rest); rest != "." {
		parts = append(parts, strings.Split(rest, "/")...)
	}
	return parts
}

// stackTilde reports whether a word's lead is `~+`, `~-`, `~N`, `~+N` or
// `~-N`: the shell's current, previous or a stacked directory, which the line
// does not fix, never a folder of that name.
func stackTilde(lead string) bool {
	return len(lead) > 1 && strings.HasPrefix(lead, "~") && strings.IndexByte("+-0123456789", lead[1]) >= 0
}

// currentTilde reports whether a word's lead is `~+`, `~0` or `~+0`, the
// shell's current directory.
func currentTilde(lead string) bool {
	return lead == "~+" || lead == "~0" || lead == "~+0"
}

// cleanKeepingLead is a word cleaned with its lead kept where the line does
// not fix it (a ~ form, a variable, a substitution), so a `..` after it climbs
// from it rather than deleting it.
func cleanKeepingLead(word string) string {
	lead, rest, _ := strings.Cut(filepath.ToSlash(word), "/")
	if lead == "" || !strings.HasPrefix(lead, "~") && !unfixedName(lead) {
		return cleanWord(word)
	}
	return strings.Join(leadParts(lead, rest), "/")
}

// tildeUser reports whether s, after a word's opening ~, is a user's name.
func tildeUser(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || i > 0 && (c >= '0' && c <= '9' || c == '.' || c == '-')) {
			return false
		}
	}
	return true
}

// unplaced is a reading of parts in which every place is unfixed.
func (v storeView) unplaced(parts []string, own int) storeWord {
	r := storeWord{parts: parts, own: own, at: make([]bool, len(parts)), free: make([]bool, len(parts)), name: v.name}
	for i := range parts {
		r.at[i], r.free[i] = true, true
	}
	return r
}

// placed is a reading of an absolute word's parts (parts[0] empty), or of
// one opening with ~ (from == len(parts): no prefix is matched against the
// account's home): each place from from on is the home folder's where the
// prefix before it can be the account's home, and unfixed after a component
// carrying expansion syntax or `**`.
func (v storeView) placed(parts []string, own, from int) storeWord {
	r := storeWord{parts: parts, own: own, at: make([]bool, len(parts)), free: make([]bool, len(parts)), name: v.name}
	// Each home's match of the prefix is carried from one component to the
	// next (prefixReach), so a word costs what its components do.
	reach, spare := make([][]bool, len(v.homes)), make([][]bool, len(v.homes))
	for k, h := range v.homes {
		reach[k], spare[k] = make([]bool, len(h)+1), make([]bool, len(h)+1)
		reach[k][0] = true
	}
	loose := false
	for i := 1; i < len(parts); i++ {
		r.free[i], r.at[i] = loose, loose
		wild := anyDepth(parts[i])
		for k, h := range v.homes {
			r.at[i] = r.at[i] || i >= from && reach[k][len(h)]
			prefixStep(reach[k], spare[k], parts[i], wild, h)
			reach[k], spare[k] = spare[k], reach[k]
		}
		loose = loose || wild
	}
	return r
}

// anyDepth reports whether a component can stand for any number of folders:
// `**`, or one carrying expansion syntax the guard does not read.
func anyDepth(c string) bool {
	return strings.Contains(c, "**") || unfixedName(c)
}

// prefixCanBe reports whether the components of a prefix can be the
// account's home's: each plain one the same name, a plain glob one that
// matches it, and one that can stand for any number of folders (anyDepth)
// any run of them.
func prefixCanBe(prefix, home []string) bool {
	reach, next := make([]bool, len(home)+1), make([]bool, len(home)+1)
	reach[0] = true
	for _, c := range prefix {
		prefixStep(reach, next, c, anyDepth(c), home)
		reach, next = next, reach
	}
	return reach[len(home)]
}

// prefixStep sets next to how many of the home's components a prefix can
// stand for after one more component c (next[k]: the first k), given reach
// before it; wild says c can stand for any number of folders (anyDepth).
func prefixStep(reach, next []bool, c string, wild bool, home []string) {
	live := false
	for k := range next {
		next[k] = false
		live = live || reach[k]
	}
	if !live {
		return
	}
	for k, ok := range reach {
		switch {
		case !ok:
		case wild:
			for m := k; m <= len(home); m++ {
				next[m] = true
			}
		case k < len(home) && (c == home[k] || globCanBe(c, home[k])):
			next[k+1] = true
		}
	}
}

// canBe reports whether component i can be the folder name by its syntax:
// on a line (line), lineCanBe, where a bare value names nothing; in a word,
// nameCanBe.
func (r storeWord) canBe(i int, name string, line bool) bool {
	c := r.parts[i]
	if c == name {
		return true
	}
	if line {
		return !bareValue(c) && lineCanBe(c, name)
	}
	return nameCanBe(c, name)
}

// homeAt reports whether component i can be abcd's home folder: its name,
// or a spelling that can be it where the home folder sits; a component that
// is only values (`$X`, `$A$B`, `${A}${B}`, onlyValues) and a ~ opening the
// word are no name. Where the home folder sits, any pattern
// or expansion syntax can be it, values included whatever bytes stand
// around them (`.abcd.no$x.index`): the bytes rule of syntaxCanBe reads
// only the store's own folders below it.
func (r storeWord) homeAt(i int, line bool) bool {
	c := r.parts[i]
	if c == r.name {
		return true
	}
	return r.at[i] && !onlyValues(c) && !strings.HasPrefix(c, "~") && (unfixedName(c) || r.canBe(i, r.name, line))
}

// labAt reports whether component i can be the lab store below a component
// that can be abcd's home folder; a component that is only values names it
// no more than it names the home.
func (r storeWord) labAt(i int, line bool) bool {
	if i < 1 || !r.homeAt(i-1, line) {
		return false
	}
	c := r.parts[i]
	return c == labStoreDir || !onlyValues(c) && !strings.HasPrefix(c, "~") && r.canBe(i, labStoreDir, line)
}

// stateAt reports whether component i can be a lab's state/: its name, or a
// spelling that can be it where state/ can sit, four below a home folder
// whose lab store can follow it, or where the word leaves its place unfixed.
func (r storeWord) stateAt(i int, line bool) bool {
	if r.parts[i] == labMatrixStateDir {
		return true
	}
	return (r.free[i] || i >= 4 && r.labAt(i-3, line)) && r.canBe(i, labMatrixStateDir, line)
}

// bareValue reports whether a component is only a value the line does not
// fix: `$X`, `${X}` or what the tokenizer marks as one.
func bareValue(c string) bool {
	c = strings.Trim(c, string([]byte{unknownMark, varMark}))
	if c == "" {
		return true
	}
	if !strings.HasPrefix(c, "$") {
		return false
	}
	c = c[1:]
	if strings.HasPrefix(c, "{") && strings.HasSuffix(c, "}") {
		c = c[1 : len(c)-1]
	}
	if c == "" {
		return true
	}
	for i := 0; i < len(c); i++ {
		b := c[i]
		if !(b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// namesWord reports whether text holds needle followed by no further name
// character: `lab` in `lab/`, `lab "` or at the end, not in `lab2`.
func namesWord(text, needle string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], needle)
		if j < 0 {
			return false
		}
		end := i + j + len(needle)
		if end == len(text) || !fileNameByte(text[end]) {
			return true
		}
		i = end
	}
}

// keepSubscript is where the subscript opening at text[i] (a `[`) closes,
// one past its `]`, nested brackets counted, or end where it never does.
func keepSubscript(text string, i, end int) int {
	depth := 0
	for ; i < end; i++ {
		switch text[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return end
}

// heredocsAsInput is command with each here-document that can set no
// variable of the shell read as an input redirection from /dev/null: its
// operator and delimiter word become `</dev/null` and its body and
// delimiter line go. A body is such where its delimiter is quoted, so the
// shell expands nothing in it, or where it holds no `$`, backtick or
// backslash (a backslash-newline would join lines and move where it ends).
// A line with any other here-document, a delimiter not spelled as one plain
// word, or one whose delimiter line never comes, is returned as it is, which
// the placed-value reader does not read.
func heredocsAsInput(command string) string {
	if !strings.Contains(command, "<<") {
		return command
	}
	var out strings.Builder
	var pending []heredoc
	last := 0
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case c == '\\':
			i++
		case c == '\'':
			if j := strings.IndexByte(command[i+1:], '\''); j >= 0 {
				i += j + 1
			} else {
				return command
			}
		case c == '"':
			j := i + 1
			for j < len(command) && command[j] != '"' {
				if command[j] == '\\' {
					j++
				}
				j++
			}
			i = j
		case c == '#' && (i == 0 || strings.IndexByte(" \t\n;&|(", command[i-1]) >= 0):
			for i+1 < len(command) && command[i+1] != '\n' {
				i++
			}
		case c == '<' && i+1 < len(command) && command[i+1] == '<' && (i+2 >= len(command) || command[i+2] != '<') && (i == 0 || command[i-1] != '<'):
			hd, next, err := readHeredocDelim(command, i+2)
			if err != nil || !hd.quoted && !isDelimStart(hd.delim) || !plainDelimiter(command[i+2:next]) {
				return command
			}
			out.WriteString(command[last:i])
			out.WriteString("</dev/null")
			pending = append(pending, hd)
			last = next
			i = next - 1
		case c == '\n' && len(pending) > 0:
			out.WriteString(command[last : i+1])
			from := i + 1
			for _, hd := range pending {
				next, _, found := readHeredocBody(command, from, hd, true)
				if !found || !hd.quoted && strings.ContainsAny(command[from:next], "$`\\") {
					return command
				}
				from = next
			}
			pending = pending[:0]
			last = from
			i = from - 1
		}
	}
	if len(pending) > 0 {
		return command
	}
	out.WriteString(command[last:])
	return out.String()
}

// plainDelimiter reports whether a here-document's delimiter is spelled as
// one plain word (`EOF`, `'EOF'`, `"EOF"`, `\EOF`, after an optional `-`),
// so where its body ends is beyond doubt. A delimiter spelled any other way
// (a quote or an escape inside it, a space, a quoted half) keeps the line
// read as one the placed values do not model.
func plainDelimiter(spelled string) bool {
	w := strings.TrimLeft(strings.TrimPrefix(spelled, "-"), " \t")
	if len(w) >= 2 && (w[0] == '\'' || w[0] == '"') && w[len(w)-1] == w[0] {
		w = w[1 : len(w)-1]
	} else {
		w = strings.TrimPrefix(w, "\\")
	}
	if w == "" {
		return false
	}
	for i := 0; i < len(w); i++ {
		c := w[i]
		if !(c == '_' || c == '-' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

// fileNameByte reports whether c continues a file name's word.
func fileNameByte(c byte) bool {
	return c == '-' || c == '_' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// labMatrixStoreUse is the reason one write reaches a lab's state/matrix/, ""
// where it does not: judged as written and with its existing directories
// resolved through symbolic links, and, for a target the line does not fix,
// by the store's suffix its word spells. loose says a target the line does
// not fix may reach it, and one whose own text spells state then matrix may
// on any line (spellsStateMatrix); anyGone says a move or removal on the line has a
// source the line does not fix, so any folder above the records may be gone;
// and gone holds what the line moves or removes.
func (v storeView) labMatrixStoreUse(u pathUse, loose, anyGone bool, gone []goneSpot) string {
	if u.remove {
		// Removing a record only takes one away.
		return ""
	}
	if !u.ok {
		// A word whose every value the line sets to plain names is read
		// with each in place, as the same text written there; any other is
		// read as written and as each text it can print.
		texts, placed := v.placedTexts(u)
		if !placed {
			texts = wordSpellings(u)
		}
		rests := v.labWordRests(texts[0])
		if placed {
			for _, t := range texts[1:] {
				rests = append(rests, v.labWordRests(t)...)
			}
		}
		all := rests
		if !placed {
			for _, w := range texts[1:] {
				all = append(all, v.labWordRests(w)...)
			}
		}
		for _, rest := range all {
			// The word's own text says where in the store it lands; what
			// comes before is unfixed, so no folder it names is known to
			// stand, and a value that can hold a `/` there can stand for
			// any number of folders (spans).
			if v.recordRestSpans(rest) {
				return labMatrixStoreReason
			}
			if v.ancestorRestSpans(rest) {
				return labMatrixAncestorReason
			}
		}
		if len(rests) == 0 && placed && allRooted(texts) {
			// Each value in place, the word is an absolute path the line
			// fixes, as the same text written there is, and none of them
			// is in a lab store.
			return ""
		}
		if len(rests) == 0 && (loose || v.spellsStateMatrixAny(texts[:max(1, len(texts)*boolInt(placed))])) {
			return labMatrixUnfixedReason
		}
		return ""
	}
	for _, c := range []string{u.path, fsutil.RealExistingPath(u.path)} {
		// A tree placed on abcd's home folder itself can bring a lab store
		// with it, as one placed on any folder below it on the way can,
		// unless its top names are matched by a glob that cannot be lab.
		if u.tree && path.Base(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(c), true))) == v.name &&
			(!u.in || u.top == "" || nameCanBe(fsutil.FoldPath(u.top, true), labStoreDir)) {
			return labMatrixAncestorReason
		}
		for _, rest := range v.labWordRests(c) {
			if labMatrixRecordRest(rest) {
				return labMatrixStoreReason
			}
			if !labMatrixAncestorRest(rest) {
				continue
			}
			tree := u.tree
			if u.in && u.top != "" {
				// A tree of the names a glob matches, placed in the folder.
				tree = landsOnTheWay(rest, u.top)
			}
			if tree || !isDir(c) || anyGone || goneOnLine(c, gone) {
				return labMatrixAncestorReason
			}
		}
	}
	return ""
}

// allRooted reports whether every text is an absolute path with no climb
// (`..`), so where it lands does not turn on the directory a command runs
// in.
func allRooted(texts []string) bool {
	for _, t := range texts {
		if !strings.HasPrefix(t, "/") {
			return false
		}
		for _, c := range strings.Split(t, "/") {
			if c == ".." {
				return false
			}
		}
	}
	return true
}

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// spellsStateMatrixAny reports whether any of words spells state then matrix
// (spellsStateMatrix).
func (v storeView) spellsStateMatrixAny(words []string) bool {
	for _, w := range words {
		if v.spellsStateMatrix(w) {
			return true
		}
	}
	return false
}

// maxPlacedTexts bounds the texts a word is read as with the values the line
// sets in place (placedTexts); a word past it is read as written.
const maxPlacedTexts = 16

// placedTexts is the texts a write's word the line does not fix is read as
// where every value in it is a variable the line sets to plain names alone
// (storeView.lineSet): the word with each combination of their names in
// place. ok is false for any other word: one holding a substitution, a
// transform or a variable the line does not set so.
func (v storeView) placedTexts(u pathUse) (texts []string, ok bool) {
	if len(v.lineSet) == 0 {
		return nil, false
	}
	var tmpl string
	var names []string
	switch {
	case u.tmpl != "" && len(u.spelled) == 1:
		n, found := siteNames(u.tmpl, u.spelled[0])
		if !found {
			return nil, false
		}
		tmpl, names = u.tmpl, n
	case u.word != "" && !strings.ContainsRune(u.word, unknownMark) && !strings.ContainsRune(u.word, varMark):
		// A redirection's target, as the line wrote it.
		t, n, found := valueSites(lineText(u.word))
		if !found {
			return nil, false
		}
		tmpl, names = t, n
	default:
		return nil, false
	}
	if len(names) == 0 {
		return nil, false
	}
	texts = []string{""}
	site := 0
	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] != varMark {
			for k := range texts {
				texts[k] += tmpl[i : i+1]
			}
			continue
		}
		vals, set := v.lineSet[names[site]]
		site++
		if !set || len(texts)*len(vals) > maxPlacedTexts {
			return nil, false
		}
		next := make([]string, 0, len(texts)*len(vals))
		for _, t := range texts {
			for _, val := range vals {
				next = append(next, t+val)
			}
		}
		texts = next
	}
	return texts, true
}

// valueSites is text with varMark in place of each plain variable in it
// (`$NAME` with no zsh subscript or modifier glued, or `${NAME}`), and the
// names in order; found is false where text holds any other expansion.
func valueSites(text string) (tmpl string, names []string, found bool) {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == unknownMark || c == varMark || strings.IndexByte("`\\'\"", c) >= 0 {
			return "", nil, false
		}
		if c != '$' {
			b.WriteByte(c)
			continue
		}
		j := i + 1
		braced := j < len(text) && text[j] == '{'
		if braced {
			j++
		}
		n := paramNameLen(text[j:])
		if n == 0 || !isName(text[j:j+n]) {
			return "", nil, false
		}
		name := text[j : j+n]
		j += n
		if braced {
			if j >= len(text) || text[j] != '}' {
				return "", nil, false
			}
			j++
		} else if j < len(text) && strings.IndexByte("[:(", text[j]) >= 0 {
			return "", nil, false
		}
		names = append(names, name)
		b.WriteByte(varMark)
		i = j - 1
	}
	return b.String(), names, true
}

// wordSpellings is the texts a write's word the line does not fix is read
// as: the word itself, each text it can print as the line wrote it
// (segment.spelled), and, for a word read from the line's own text (a
// redirection's target), the word with each default and alternative in it
// (`${x:-w}`, `${x:+w}`, `${x=w}`) as its word w.
func wordSpellings(u pathUse) []string {
	out := append([]string{u.word}, u.spelled...)
	if w, ok := defaultsWritten(u.word); ok {
		out = append(out, w)
	}
	return out
}

// defaultsWritten is text with each `${NAME:-w}`, `${NAME-w}`, `${NAME:=w}`,
// `${NAME=w}`, `${NAME:+w}` and `${NAME+w}` in it replaced by w, nested ones
// too, and whether any was; text whose brackets do not close is not read.
// It is read in one pass: each such expansion's opening is dropped as it is
// met, and its `}` where it closes.
func defaultsWritten(text string) (string, bool) {
	if !strings.Contains(text, "${") {
		return "", false
	}
	var b strings.Builder
	// open is, for each bracket open, whether its close is dropped.
	var open []bool
	changed := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '$' && i+1 < len(text) && text[i+1] == '{':
			body := text[i+2:]
			n := paramNameLen(body)
			op := strings.TrimPrefix(body[n:], ":")
			if n > 0 && op != "" && strings.IndexByte("-=+", op[0]) >= 0 {
				open = append(open, true)
				changed = true
				i += 2 + n + len(body[n:]) - len(op)
				continue
			}
			open = append(open, false)
			b.WriteString("${")
			i++
			continue
		case c == '{' || c == '(':
			open = append(open, false)
		case c == '}' || c == ')':
			if len(open) == 0 {
				return "", false
			}
			drop := open[len(open)-1]
			open = open[:len(open)-1]
			if drop {
				continue
			}
		}
		b.WriteByte(c)
	}
	if len(open) > 0 {
		return "", false
	}
	return b.String(), changed
}

// spans reports whether a component of a word below the lab store can stand
// for any number of folders, none included: one that is only values (`$e`,
// `${x:-state/matrix}`, `$(…)`, the mark the reading leaves for one), or one
// holding a value whose own text on the line can put a `/` in it, beyond
// any its value holds (slashWritten); a mark the reading leaves glued to
// bytes can where the line holds such a value anywhere (storeView.slashy).
// A plain variable or a trim glued to bytes (`harvest$a`, `x${a%/}`) cannot:
// a `/` it prints is its value's own.
func (v storeView) spans(c string) bool {
	switch {
	case c == "":
		return false
	case onlyValues(c):
		return true
	case strings.ContainsAny(c, "$`"):
		return slashWritten(c)
	}
	return v.slashy && strings.ContainsAny(c, string([]byte{unknownMark, varMark}))
}

// slashWritten reports whether text holds a value whose own text can put a
// `/` where it stands: a substitution or backticks, whose output can be any
// text, or a `${…}` other than a trim (`%`, `%%`, `#`, `##`) whose text holds
// a `/` (a default, an alternative or an assignment's word, a replacement),
// written as one or as the mark valueSlashesHidden leaves for one.
func slashWritten(text string) bool {
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '`':
			return true
		case text[i] == '$' && i+1 < len(text) && text[i+1] == '(':
			if i+2 < len(text) && text[i+2] == '(' {
				i = closeOf(text, i+1) - 1
				continue
			}
			return true
		case text[i] == '$' && i+1 < len(text) && text[i+1] == '{':
			end := closeOf(text, i+1)
			body := text[i+2 : max(i+2, end-1)]
			if n := paramNameLen(body); !strings.HasPrefix(body[n:], "%") && !strings.HasPrefix(body[n:], "#") &&
				strings.ContainsAny(body, "/"+string([]byte{unknownMark})) {
				return true
			}
			i = end - 1
		}
	}
	return false
}

// paramNameLen is the length of the parameter a `${…}` body opens with: a
// name, a positional's digits or one special parameter.
func paramNameLen(body string) int {
	if n := nameEnd(body, 0); n > 0 {
		return n
	}
	n := 0
	for n < len(body) && body[n] >= '0' && body[n] <= '9' {
		n++
	}
	if n == 0 && body != "" && strings.IndexByte("@*#?$!-", body[0]) >= 0 {
		n = 1
	}
	return n
}

// recordRestSpans is labMatrixRecordRest with each component that spans
// (spans) read as any number of folders of any name.
func (v storeView) recordRestSpans(rest []string) bool {
	// reach[k]: the components read so far can be the first k of
	// <root-sha>/<lab-id>/state/matrix, k == 4 all of them.
	var reach [5]bool
	reach[0] = true
	for _, c := range rest {
		var next [5]bool
		span := v.spans(c)
		for k, ok := range reach {
			switch {
			case !ok:
			case span:
				for m := k; m < len(next); m++ {
					next[m] = true
				}
			case k == 4, k < 2, k == 2 && nameCanBe(c, labMatrixStateDir), k == 3 && nameCanBe(c, labMatrixRecordDir):
				next[min(k+1, 4)] = true
			}
		}
		reach = next
	}
	return reach[4]
}

// ancestorRestSpans is labMatrixAncestorRest with each component that spans
// read as any number of folders of any name: the store, a repository's
// folder, a lab's, or its state/.
func (v storeView) ancestorRestSpans(rest []string) bool {
	// reach[k]: the components read so far can be k folders on the way, k
	// == 4 none on it (more than three, or a third that is not state/).
	var reach [5]bool
	reach[0] = true
	for _, c := range rest {
		var next [5]bool
		span := v.spans(c)
		for k, ok := range reach {
			switch {
			case !ok:
			case span:
				for m := k; m < len(next); m++ {
					next[m] = true
				}
			case k < 2, k == 2 && nameCanBe(c, labMatrixStateDir):
				next[k+1] = true
			default:
				next[4] = true
			}
		}
		reach = next
	}
	return reach[0] || reach[1] || reach[2] || reach[3]
}

// labWordRests is, for each place a path's text spells abcd's lab store (its
// home folder's name, then lab, or a pattern that can be them), the
// components below it, read as the shell's own text, quotes and backslashes
// dropped, so what comes before the store's own suffix (~, $HOME, ~user, a
// variable) does not matter. A pattern spelling anchors only where it can
// stand (storeWord.homeAt, labAt), and is read only where no plain anchor
// is; a relative word is read in each directory it resolves against.
func (v storeView) labWordRests(word string) [][]string {
	reads := v.readWord(word)
	var out [][]string
	for _, plain := range []bool{true, false} {
		for _, r := range reads {
			for i := 0; i+1 < len(r.parts); i++ {
				if plain && r.parts[i] == v.name && r.parts[i+1] == labStoreDir || !plain && r.labAt(i+1, false) {
					out = append(out, r.parts[i+2:])
				}
			}
		}
		if len(out) > 0 {
			break
		}
	}
	return out
}

// nameCanBe reports whether a path component as the line spells it can be
// the folder name: the name itself, a plain glob (*, ?, [...]) that matches
// it, a component carrying pattern syntax the guard does not read (a group,
// an alternation, a brace, zsh's ^, ~ and # operators, a numeric range),
// which can be any name, or one carrying values (a variable, a substitution)
// whose bytes around them can spell it (syntaxCanBe).
func nameCanBe(c, name string) bool {
	switch {
	case c == name:
		return true
	case unfixedName(c):
		return syntaxCanBe(c, name)
	}
	return globCanBe(c, name)
}

// syntaxCanBe reports whether a component carrying syntax the guard does not
// read (unfixedName) can be the folder name: one whose only such syntax is
// values (a variable, `${…}`, a substitution, backticks, a value the reading
// marks) can be it where its own bytes around the values can, each value read
// as any run of bytes within the component (`$x.noindex` can be
// `.abcd.noindex`, `$name.txt` and `db-$(date +%F).sql` can be neither
// `state` nor `matrix`); one carrying any other pattern syntax can be any
// name.
func syntaxCanBe(c, name string) bool {
	pattern, ok := valuePattern(c)
	return !ok || globMatches(pattern, name)
}

// onlyValues reports whether a component spells nothing of its own around
// the values it carries: `$X`, `${X}`, `${f##*/}`, `$(…)`, `$a$b`. A glob
// beside a value (`$a*`) and a `$` that opens no value (a quoted `$'…'` or
// `$"…"`, read with its quotes dropped) spell bytes of their own.
func onlyValues(c string) bool {
	if bareValue(c) {
		return true
	}
	for i := 0; i < len(c); i++ {
		if c[i] == '$' && (i+1 == len(c) || !opensValue(c[i+1])) {
			return false
		}
	}
	pattern, ok := valuePatternWith(c, valueByte)
	return ok && unfixedName(c) && strings.Trim(pattern, string([]byte{valueByte})) == ""
}

// opensValue reports whether a byte after a `$` opens a value: a name, a
// positional, a special parameter, `${` or `$(`.
func opensValue(ch byte) bool {
	return ch == '{' || ch == '(' || ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
		ch >= '0' && ch <= '9' || strings.IndexByte("$?!#*@-", ch) >= 0
}

// valueByte stands for a value in the pattern onlyValues reads, apart from a
// glob's own `*`.
const valueByte = 0x01

// valuePattern is a component read as a plain glob with each value in it as
// `*`: a variable (with zsh's reading of what is glued to it: every digit of
// a positional, `$10`, and a subscript or modifiers, `$a[1]`, `$x:l`), `${…}`,
// a substitution, an arithmetic expansion, backticks and the marks the
// reading leaves for values, read with what zsh glues to them as a `$` is; a
// bracket expression holding a value can be any bytes from there to its
// close, or to the component's end where it does not close. False where the
// component carries pattern syntax beyond a plain glob outside them (a group,
// a brace, an alternation, zsh's ^, # or ~ operators), which can be any name.
// A ~ opening the component is the literal it is there.
func valuePattern(c string) (string, bool) {
	return valuePatternWith(c, '*')
}

// valuePatternWith is valuePattern with each value read as star.
func valuePatternWith(c string, value byte) (string, bool) {
	var b strings.Builder
	star := func() {
		if s := b.String(); s == "" || s[len(s)-1] != value {
			b.WriteByte(value)
		}
	}
	for i := 0; i < len(c); i++ {
		ch := c[i]
		switch {
		case ch == '$':
			end := valueEnd(c, i)
			star()
			i = end - 1
		case ch == '`':
			end := strings.IndexByte(c[i+1:], '`')
			star()
			if end < 0 {
				return b.String(), true
			}
			i += end + 1
		case ch == unknownMark || ch == varMark:
			star()
			i = valueTail(c, i+1, true) - 1
		case ch == '[':
			end, holds := valueBracketEnd(c, i)
			if !holds {
				b.WriteByte(ch)
				continue
			}
			star()
			if end < 0 {
				return b.String(), true
			}
			i = end - 1
		case ch == '~' && i == 0:
			b.WriteByte(ch)
		case strings.IndexByte("(){}|^#<>~", ch) >= 0:
			return "", false
		default:
			b.WriteByte(ch)
		}
	}
	return b.String(), true
}

// valueEnd is the offset just past the value a `$` at c[i] opens: a `${…}`,
// `$(…)` or `$((…))` to its matching close, or a name, a positional's digits
// (`$10`, the tenth to zsh) or one special parameter, with what zsh glues to
// it (valueTail); a `$` before anything else, or a value left open, runs to
// the end, which reads it as wide as it can be.
func valueEnd(c string, i int) int {
	j := i + 1
	if j >= len(c) {
		return len(c)
	}
	switch ch := c[j]; {
	case ch == '{' || ch == '(':
		return closeOf(c, j)
	case ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z':
		for j < len(c) && (c[j] == '_' || c[j] >= 'a' && c[j] <= 'z' || c[j] >= 'A' && c[j] <= 'Z' || c[j] >= '0' && c[j] <= '9') {
			j++
		}
		if j < len(c) && c[j] == ':' {
			// A name's `:` is read as opening modifiers whatever follows.
			return len(c)
		}
		return valueTail(c, j, false)
	case ch >= '0' && ch <= '9':
		return valueTail(c, j, true)
	case strings.IndexByte("$?!#*@-", ch) >= 0:
		return valueTail(c, j+1, false)
	}
	return len(c)
}

// valueTail is the offset just past what zsh reads as part of a value that
// ends at c[j]: more digits where digits says the value is a positional
// (`$10`, or the mark the reading leaves for `$1`, whose `0` zsh reads as the
// tenth's), each subscript (`$a[1]`, `$@[2]`) and modifiers (`$x:l`, `$x:h:t`,
// which run to the component's end). A subscript left open runs to the end.
func valueTail(c string, j int, digits bool) int {
	if digits {
		for j < len(c) && c[j] >= '0' && c[j] <= '9' {
			j++
		}
	}
	for j < len(c) && c[j] == '[' {
		k := strings.IndexByte(c[j:], ']')
		if k < 0 {
			return len(c)
		}
		j += k + 1
	}
	if j+1 < len(c) && c[j] == ':' && strings.IndexByte(zshModifiers, c[j+1]) >= 0 {
		return len(c)
	}
	return j
}

// valueBracketEnd reads a bracket expression opening at c[i]: the offset just
// past its `]` (-1 where it does not close in the component) and whether a
// value stands in it, or after it where it does not close, so the shell can
// set the bytes it matches (`sta[$x]e`, `[${x}]tate`).
func valueBracketEnd(c string, i int) (int, bool) {
	j := i + 1
	if j < len(c) && (c[j] == '!' || c[j] == '^') {
		j++
	}
	if j < len(c) && c[j] == ']' {
		j++
	}
	k := strings.IndexByte(c[j:], ']')
	body := c[i+1:]
	end := -1
	if k >= 0 {
		body, end = c[i+1:j+k], j+k+1
	}
	return end, strings.ContainsAny(body, "$`"+string([]byte{unknownMark, varMark}))
}

// closeOf is the offset just past the bracket that closes the one at s[open]
// (`{` or `(`), counting the brackets of either kind nested in it, and the
// end of s where none does.
func closeOf(s string, open int) int {
	depth := 0
	for k := open; k < len(s); k++ {
		switch s[k] {
		case '{', '(':
			depth++
		case '}', ')':
			depth--
			if depth == 0 {
				tally(k + 1 - open)
				return k + 1
			}
		}
	}
	tally(len(s) - open)
	return len(s)
}

// valueSlashesHidden is folded word text with each `/` inside a value's
// expansion (`${…}`, `$(…)`, `$((…))`, backticks) replaced by the mark for a
// value the line does not fix, so a reading cuts the word into components
// only where the shell's path does.
func valueSlashesHidden(text string) string {
	if !strings.ContainsAny(text, "$`") || !strings.Contains(text, "/") {
		return text
	}
	b := []byte(text)
	for i := 0; i < len(b); i++ {
		end := i
		switch {
		case b[i] == '$' && i+1 < len(b) && (b[i+1] == '{' || b[i+1] == '('):
			end = closeOf(text, i+1)
		case b[i] == '`':
			end = len(b)
			if k := strings.IndexByte(text[i+1:], '`'); k >= 0 {
				end = i + k + 2
			}
			tally(end - i)
		default:
			continue
		}
		for k := i; k < end; k++ {
			if b[k] == '/' {
				b[k] = unknownMark
			}
		}
		i = end - 1
	}
	return string(b)
}

// globCanBe reports whether a component is a plain glob (*, ?, [...]) that
// can match the name. The line and the word read a glob by this one rule, and
// a leading dot is matched like any other byte: bash's dotglob and zsh's
// GLOB_DOTS lift the shell's own rule for it, and the guard cannot see either.
func globCanBe(c, name string) bool {
	return strings.ContainsAny(c, "*?[") && globMatches(c, name)
}

// unfixedName reports whether a component carries syntax the guard reads as
// leaving its name unfixed: anything but a plain glob's * ? [ ], with a ~
// that opens it read as the literal it is there.
func unfixedName(c string) bool {
	return strings.ContainsAny(c, "(){}|^#<>$`"+string([]byte{unknownMark, varMark})) ||
		strings.Contains(strings.TrimPrefix(c, "~"), "~")
}

// labMatrixRecordRest reports whether components below the lab store name a
// lab's state/matrix/ or a path in it: <root-sha>/<lab-id>/state/matrix/....
// A component the line does not fix can be either name (nameCanBe).
func labMatrixRecordRest(rest []string) bool {
	return len(rest) >= 4 && nameCanBe(rest[2], labMatrixStateDir) && nameCanBe(rest[3], labMatrixRecordDir)
}

// labMatrixAncestorRest reports whether components below the lab store name a
// folder on the way to a lab's state/matrix/: the store itself, a
// repository's folder, a lab's, or its state/.
func labMatrixAncestorRest(rest []string) bool {
	return len(rest) <= 2 || (len(rest) == 3 && nameCanBe(rest[2], labMatrixStateDir))
}

// landsOnTheWay reports whether a tree whose top names match the glob top,
// placed in the folder rest names on the way to a lab's state/matrix/, can
// place the next folder on that way: state/ in a lab's folder, matrix/ in its
// state/, and any name higher up, where every repository's or lab's name is
// on the way. A top carrying syntax beyond a plain glob can be any name.
func landsOnTheWay(rest []string, top string) bool {
	top = fsutil.FoldPath(top, true)
	switch len(rest) {
	case 2:
		return nameCanBe(top, labMatrixStateDir)
	case 3:
		return nameCanBe(top, labMatrixRecordDir)
	}
	return true
}

// globOfOneName reports whether a removal's glob matches only entries of the
// folder it lists: one name, plain (*, ?, [...]), which `..` cannot match, so
// nothing it takes away is outside that folder.
func globOfOneName(glob string) bool {
	return !strings.Contains(glob, "/") && !unfixedName(glob) && !shellGlobMatch(glob, "..")
}

// goneSpot is what a move or removal on the line takes away: dir and all
// below it, or, with glob, each entry of dir whose name glob matches.
type goneSpot struct {
	dir, glob string
}

// goneOnLine reports whether the line moves or removes p or a folder above it.
func goneOnLine(p string, gone []goneSpot) bool {
	p = filepath.Clean(p)
	for _, g := range gone {
		if g.dir == "" {
			continue
		}
		if g.glob == "" {
			if fsutil.PathWithin(p, filepath.Clean(g.dir), true) {
				return true
			}
			continue
		}
		rel, ok := fsutil.RelWithin(g.dir, p, true)
		if !ok || rel == "." {
			continue
		}
		first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		if shellGlobMatch(fsutil.FoldPath(g.glob, true), fsutil.FoldPath(first, true)) {
			return true
		}
	}
	return false
}

// valueTemplate is token i of s with varMark where each variable's value
// goes (segment.variable), "" where a value in it is not a variable's alone:
// a substitution, a transform, or a word read more ways than one.
func valueTemplate(s segment, i int) string {
	tmpl, ok := s.variable[i]
	if !ok || s.transformed[i] || len(s.spelled[i]) != 1 {
		return ""
	}
	return tmpl
}

// placedKillWords are the command words that leave a line's own text unable
// to say what a variable holds: a builtin that sets a variable, by a word it
// names or by none (the declaring builtins, read and its kin, getopts,
// unset, let, mapfile, nameref, zsh's vared, zparseopts, zformat, zstyle,
// strftime and the module builtins that set one), one that runs text or a
// file in this shell (eval, source, `.`, trap, fc, sched, emulate), one that
// defines a function or an alias or loads one (function, alias, autoload,
// functions, zmodload, enable, disable, zle, the completion builtins), a
// precommand that changes how the command after it is found (builtin,
// command, exec, noglob, nocorrect), one that changes the shell's options
// (set but for placedSetAllowed's, setopt, unsetopt, shopt) or the directory
// stack (pushd, popd, dirs), and the keywords of a construct the reading
// does not follow (case, select, coproc, zsh's repeat and foreach, and `!`).
// printf and print count only with -v, and wait only with -p
// (placedHeadKills); a word handed to a command (`grep -n read notes.md`,
// `docker exec c ls`) sets nothing and counts for nothing.
var placedKillWords = map[string]bool{
	"eval": true, "source": true, ".": true, "alias": true, "function": true,
	"autoload": true, "zmodload": true, "zstat": true, "zle": true, "compadd": true,
	"compset": true, "coproc": true, "select": true, "case": true, "esac": true, "repeat": true,
	"foreach": true, "end": true, "!": true, "exec": true, "builtin": true,
	"command": true, "noglob": true, "nocorrect": true, "enable": true, "disable": true,
	"functions": true, "fc": true, "pushd": true, "popd": true, "dirs": true,
	"declare": true, "typeset": true, "local": true, "export": true, "readonly": true,
	"integer": true, "float": true, "private": true, "mapfile": true, "readarray": true,
	"nameref": true, "let": true, "unset": true, "set": true, "setopt": true, "unsetopt": true,
	"shopt": true, "emulate": true, "trap": true, "getopts": true, "read": true, "vared": true,
	"getln": true, "sysread": true, "zparseopts": true, "zformat": true, "zstyle": true,
	"strftime": true, "zregexparse": true, "zsocket": true, "ztcp": true, "zpty": true,
	"zselect": true, "pcre_match": true, "zcurses": true, "zsystem": true, "sched": true,
}

// placedHeadKills reports whether a command whose word is head, handed
// args, can leave the line unable to say what a variable holds: set beyond
// placedSetAllowed's options, printf or print with -v, wait with -p, and
// every one of placedKillWords.
func placedHeadKills(head string, args []placedWord) bool {
	switch head {
	case "set":
		return !placedSetAllowed(args)
	case "printf":
		return placedOptionGiven(args, "v", "", false)
	case "print":
		return placedOptionGiven(args, "v", "fCuxX", false)
	case "wait":
		return placedOptionGiven(args, "p", "", false)
	case "stat":
		// zsh's stat, loaded from zsh/stat, sets an array with -A and a
		// hash with -H, and reads +element words among its options.
		return placedOptionGiven(args, "AH", "fF", true)
	}
	return placedKillWords[head]
}

// placedOptionGiven reports whether a command's words give one of the option
// letters before its first operand, or hold, where an option can stand, a
// word that can print one (opening with a value, a substitution, an escape,
// a brace or a pattern, or an option holding one). withValue is the options
// that take the next word as their value; plus reads a word opening with +
// as one more option word, as zsh's stat does.
func placedOptionGiven(args []placedWord, letters, withValue string, plus bool) bool {
	for k := 0; k < len(args); k++ {
		a := args[k]
		if a.redir {
			continue
		}
		t := placedBare(a.text)
		switch {
		case t == "":
			return false
		case strings.IndexByte("$`\\{*?[~=", t[0]) >= 0:
			// A value, an escape, an expansion or a pattern can print an
			// option.
			return true
		case plus && t[0] == '+':
			continue
		case t == "--" || t == "-" || t[0] != '-':
			return false
		case strings.ContainsAny(t, "$`\\{*?[") || strings.ContainsAny(t[1:], letters):
			return true
		}
		if strings.IndexByte(withValue, t[len(t)-1]) >= 0 {
			k++
		}
	}
	return false
}

// placedNameKill is the names whose value the shell, a builtin with no word
// naming it, or a tie to another name can change as the line runs.
var placedNameKill = map[string]bool{
	"IFS": true, "RANDOM": true, "SRANDOM": true, "SECONDS": true, "LINENO": true,
	"EPOCHSECONDS": true, "EPOCHREALTIME": true, "BASHPID": true, "HISTCMD": true,
	"PPID": true, "UID": true, "EUID": true, "GID": true, "EGID": true, "PIPESTATUS": true,
	"pipestatus": true, "status": true, "MBEGIN": true, "MEND": true, "mbegin": true,
	"mend": true, "TRY_BLOCK_ERROR": true, "ERRNO": true, "TTYIDLE": true, "HOME": true,
	"OLDPWD": true, "PWD": true, "CDPATH": true, "PATH": true, "ZDOTDIR": true,
	"REPLY": true, "reply": true, "OPTARG": true, "OPTIND": true, "MATCH": true, "match": true,
	"BASH_REMATCH": true,
}

// linePlacedValues is each variable the line sets to plain names alone,
// with every name it can hold, where every use of it is one the line is
// sure has set it: the placed-value rule for a write's target
// (placedTexts). It is an allow-list: it places values on a line only
// where every construct on the line is one it fully models, and a line
// holding any other places nothing (lexPlacedCommands). A value stands for
// the names the line gives it only where the reading can prove nothing else
// on the line could change it, so it places nothing on a line that holds a
// command word other
// than a plain unquoted literal (a quote inside it, a value, a
// substitution, an escape: `e'v'al`, `$c`), any of placedKillWords as a
// command word (placedHeadKills: printf and print only with -v, wait only
// with -p, set but for `set -e`, `-u`, `-x` and `-o pipefail`; after `time`,
// the word it times), or syntax that starts a subshell, a function or an
// assignment the reading does not follow (lexPlacedCommands): a `(` or `)`
// outside quotes and outside `$(…)` (a group, a function definition, a
// pattern group or glob qualifier, `((…))`), a `{` or `}` opening a word
// alone (a group) or naming a descriptor (`{fd}>`), arithmetic (`$((…))`,
// `$[…]`), a `${…}` that can assign or run commands (one holding `=`, `(`,
// a backtick, `++` or `--`, or zsh's `${ …}`), a `$(…)` or backtick body
// that assigns (an assignment, a for or any of those command words in it),
// a background job, or an assignment to IFS. A `(` inside quotes, a
// `$(…)` whose body assigns nothing, a brace expansion and an escaped byte
// change no variable of this shell and count for nothing.
//
// Within those bounds it reads the whole ordinary command list: commands
// joined by `;`, a newline, `&&`, `||` and `|`, if/then/elif/
// else/fi, and the bodies of for, while and until loops, nested. A
// variable qualifies where every value the line gives it anywhere (an
// assignment, a prefix to a command, a for's words) is a plain name or a
// fixed path, made of the bytes of a file name and slashes alone, so no
// `..`, pattern or expansion (an unquoted `~` opening it is the home
// directory, as the shell reads it there); where it
// is no name the shell or a tie sets (placedNameKill); and where each use is
// `$NAME` or `${NAME}` with nothing zsh reads as part of the value glued
// after it, outside single quotes, at a point the line has surely set it:
// in the body of a for over it, or after an assignment standing as a command
// of its own, outside a pipe, that runs whenever the use does (the first
// command of a list before it in the same or an enclosing block, or one
// joined to the use by `&&` alone, the assignment's own `&&` included). An
// assignment in a branch or a loop's body is sure inside it only; a for
// with words is sure after its done as the assignment it stands for is.
// Any other line places nothing, and a write's word with such a value is
// read as written, as any value it can hold.
func linePlacedValues(command string) map[string][]string {
	cmds, ok := lexPlacedCommands(heredocsAsInput(command))
	if !ok {
		return nil
	}

	vals := map[string][]string{}
	bad := map[string]bool{}
	used := map[string]bool{}
	// A frame is a block the line is in: its kind (top; ifcond and
	// loopcond, the list after if or elif and after while or until;
	// branch and elsebranch, after then and else; wait, a for before its
	// do; body, a loop's after do), the names sure where it opened, the
	// names sure so far in it, those an `&&` list in it has set so far
	// (chain), and, for a for, its name, how many words it has, and the
	// operator before it and whether it stands in a pipe.
	type frame struct {
		kind               string
		entry, sure, chain map[string]bool
		forName            string
		forWords           int
		before             string
		pipe               bool
	}
	copySet := func(sets ...map[string]bool) map[string]bool {
		out := map[string]bool{}
		for _, s := range sets {
			for k := range s {
				out[k] = true
			}
		}
		return out
	}
	stack := []*frame{{kind: "top", sure: map[string]bool{}, chain: map[string]bool{}}}
	top := func() *frame { return stack[len(stack)-1] }
	opened := 0
	push := func(kind, before string, pipe bool) *frame {
		opened++
		t := top()
		f := &frame{kind: kind, entry: copySet(t.sure, t.chain), before: before, pipe: pipe}
		f.sure, f.chain = copySet(f.entry), map[string]bool{}
		stack = append(stack, f)
		return f
	}
	restart := func(f *frame, kind string) {
		opened++
		f.kind, f.sure, f.chain = kind, copySet(f.entry), map[string]bool{}
	}
	plain := func(v string) bool {
		quoted := len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0]
		if quoted {
			v = v[1 : len(v)-1]
		} else if v == "~" || strings.HasPrefix(v, "~/") {
			// An unquoted ~ that opens the value is the home directory.
			v = v[1:]
		}
		for _, c := range strings.Split(v, "/") {
			if c == ".." {
				return false
			}
			for i := 0; i < len(c); i++ {
				if !fileNameByte(c[i]) {
					return false
				}
			}
		}
		return true
	}
	unquoted := func(v string) string {
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			return v[1 : len(v)-1]
		}
		return v
	}
	// value records a value the line gives name, wherever it stands.
	value := func(name, v string) {
		if !plain(v) {
			bad[name] = true
			return
		}
		v = unquoted(v)
		if !containsString(vals[name], v) {
			vals[name] = append(vals[name], v)
		}
	}
	// assigned makes name sure from here where the command that sets it
	// runs whenever what follows does: the first of a list, or joined by
	// `&&`, and in this shell.
	assigned := func(name, before string, pipe bool) {
		if pipe {
			return
		}
		switch before {
		case ";":
			top().sure[name] = true
		case "&&":
			top().chain[name] = true
		}
	}
	// readUses records each value a word uses, and marks a name used any
	// other way than plainly, or where the line is not sure it set it.
	readUses := func(t placedWord) {
		for i := 0; i < len(t.text); i++ {
			if t.text[i] != '$' {
				continue
			}
			j := i + 1
			braced := j < len(t.text) && t.text[j] == '{'
			if braced {
				j++
			}
			flagged := false
			for j < len(t.text) && strings.IndexByte("=~^+#", t.text[j]) >= 0 {
				j++
				flagged = true
			}
			n := nameEnd(t.text, j) - j
			if n <= 0 {
				continue
			}
			name := t.text[j : j+n]
			k := j + n
			used[name] = true
			switch {
			case t.single || flagged:
				bad[name] = true
			case braced && (k >= len(t.text) || t.text[k] != '}'):
				bad[name] = true
			case !braced && k < len(t.text) && strings.IndexByte("[:", t.text[k]) >= 0:
				bad[name] = true
			case !top().sure[name] && !top().chain[name]:
				bad[name] = true
			}
		}
	}
	for ci := 0; ci < len(cmds); ci++ {
		c := cmds[ci]
		ws := c.words
		before := c.before
		pipe := c.before == "|" || c.after == "|"
		switch before {
		case ";", "||":
			top().chain = map[string]bool{}
		}
		// Reserved words that open or turn a block, each starting a list
		// of its own.
	reserved:
		for len(ws) > 0 && !ws[0].redir {
			f := top()
			switch ws[0].text {
			case "if":
				push("ifcond", before, pipe)
			case "while", "until":
				push("loopcond", before, pipe)
			case "then":
				if f.kind != "ifcond" {
					return nil
				}
				restart(f, "branch")
			case "elif":
				if f.kind != "branch" {
					return nil
				}
				restart(f, "ifcond")
			case "else":
				if f.kind != "branch" {
					return nil
				}
				restart(f, "elsebranch")
			case "do":
				if f.kind != "loopcond" && f.kind != "wait" {
					return nil
				}
				restart(f, "body")
				if f.forName != "" {
					f.sure[f.forName] = true
				}
			default:
				break reserved
			}
			ws, before, pipe = ws[1:], ";", c.after == "|"
			if opened > maxPlacedBlocks {
				return nil
			}
		}
		if len(ws) == 0 {
			continue
		}
		if !ws[0].redir && (ws[0].text == "fi" || ws[0].text == "done") {
			f := top()
			if ws[0].text == "fi" && f.kind != "branch" && f.kind != "elsebranch" || ws[0].text == "done" && f.kind != "body" {
				return nil
			}
			for _, t := range ws[1:] {
				if !t.redir {
					return nil
				}
				readUses(t)
			}
			stack = stack[:len(stack)-1]
			if f.forName != "" && f.forWords > 0 {
				// A for with words leaves its name holding one of them.
				assigned(f.forName, f.before, f.pipe || c.after == "|")
			}
			continue
		}
		// Leading assignments and redirections, then the command word.
		type pending struct{ name, value string }
		var sets []pending
		k := 0
		for ; k < len(ws); k++ {
			if ws[k].redir {
				readUses(ws[k])
				continue
			}
			name, eq, appends, subscript, ok := splitAssignment(ws[k].text)
			if !ok {
				break
			}
			if name == "IFS" {
				return nil
			}
			readUses(placedWord{text: ws[k].text[eq+1:], single: ws[k].single})
			if appends || subscript {
				bad[name] = true
				continue
			}
			sets = append(sets, pending{name, ws[k].text[eq+1:]})
		}
		if k == len(ws) {
			// An assignment standing as a command of its own sets each
			// name in this shell.
			for _, p := range sets {
				value(p.name, p.value)
				assigned(p.name, before, pipe)
			}
			continue
		}
		// A prefix to a command sets nothing in this shell for sure; its
		// value still counts.
		for _, p := range sets {
			value(p.name, p.value)
		}
		head := ws[k].text
		if head == "for" {
			if k != 0 || len(ws) < 3 || ws[1].redir || ws[2].text != "in" || !isName(ws[1].text) {
				return nil
			}
			name := ws[1].text
			if name == "IFS" {
				return nil
			}
			n := 0
			for _, t := range ws[3:] {
				if t.redir || t.text == "do" {
					return nil
				}
				readUses(t)
				value(name, t.text)
				n++
			}
			// The body opens at the next command's `do`.
			if ci+1 >= len(cmds) || len(cmds[ci+1].words) == 0 || cmds[ci+1].words[0].text != "do" {
				return nil
			}
			f := push("wait", before, pipe)
			f.forName, f.forWords = name, n
			if opened > maxPlacedBlocks {
				return nil
			}
			continue
		}
		if head == "time" && !ws[k].redir {
			// time runs the command after its own options (`time -p`) in
			// this shell: that command is the one judged.
			k++
			for k < len(ws) && !ws[k].redir && strings.HasPrefix(ws[k].text, "-") {
				k++
			}
			if k == len(ws) {
				continue
			}
			if _, _, _, _, set := splitAssignment(ws[k].text); set || ws[k].redir || ws[k].text == "for" {
				return nil
			}
			head = ws[k].text
		}
		if !placedLiteral(head) || placedHeadKills(head, ws[k+1:]) {
			return nil
		}
		closed := false
		for _, t := range ws[k:] {
			if closed && !t.redir {
				// zsh runs a word after a test's `]]` as a command of
				// its own (`if [[ … ]] cmd`).
				return nil
			}
			closed = head == "[[" && t.text == "]]" && !t.redir
			readUses(t)
		}
	}
	if len(stack) != 1 {
		return nil
	}
	out := map[string][]string{}
	for name, vs := range vals {
		if bad[name] || !used[name] || placedNameKill[name] || tiedName(name) || containsString(shellNames, name) {
			continue
		}
		out[name] = vs
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// maxPlacedBlocks is how many blocks (if, while, until, for) and turns of
// one (then, elif, else, do) a line may hold for linePlacedValues to read
// it: each copies the names sure where it opens, so past it the line places
// nothing, and reading costs at most a fixed multiple of the line's length.
const maxPlacedBlocks = 256

// placedWord is a word of a line linePlacedValues reads: its text as
// written, whether a `$` in it stands inside single quotes, and whether it
// is a redirection's target.
type placedWord struct {
	text   string
	single bool
	redir  bool
}

// placedCommand is a command of a line linePlacedValues reads: its words,
// and the operators before and after it (`;` for a newline or either end).
type placedCommand struct {
	words         []placedWord
	before, after string
}

// lexPlacedCommands splits command into its commands at `;`, a newline,
// `&&`, `||` and `|`, each word with its quotes, its escapes and the text of
// each `$(…)`, backtick and `${…}` in it kept, a redirection's operator
// dropped and its target marked. It is an allow-list: ok is false on a line
// holding any construct it does not fully model, so the line places
// nothing. Those are a here-document of any kind (a here-string, `<<<`, is a
// redirection whose word is read as any other word is); a `#` that begins a
// word, outside quotes, inside a `$(…)` or a backtick, or inside a `${…}`
// (placedClose); a carriage return anywhere; a backslash-newline anywhere;
// eval, source or `.` as a command word (placedKillWords); a `$'…'` or
// `$"…"` string; a quote of either kind inside a `${…}`; a `$(…)` or
// backtick body that holds a quote, a `$(`, a backtick, a `#`, a `<<` or a
// newline (placedExpansion). Beside them, it refuses a background job, an
// operator with no command before it, a redirection with no target, an open
// quote, and the syntax that starts a subshell, a function or an assignment
// the reading does not follow (linePlacedValues): a `(` or `)` outside
// quotes and outside `$(…)`, a `{` or `}` opening a word alone or a `{NAME}`
// before a redirection, and an expansion placedExpansion refuses.
func lexPlacedCommands(command string) (cmds []placedCommand, ok bool) {
	if strings.IndexByte(command, '\r') >= 0 || strings.Contains(command, "\\\n") {
		return nil, false
	}
	return lexPlaced(command, 0)
}

// maxPlacedNest is how deep `$(…)`, backticks and `${…}` may nest for
// lexPlacedCommands to read inside them: deeper, the line places nothing,
// so reading costs at most a fixed multiple of its length.
const maxPlacedNest = 8

// lexPlaced is lexPlacedCommands for text nested depth expansions deep.
func lexPlaced(command string, depth int) (cmds []placedCommand, ok bool) {
	cur := placedCommand{before: ";"}
	var w strings.Builder
	inWord, single, redir := false, false, false
	flush := func() {
		if inWord {
			cur.words = append(cur.words, placedWord{text: w.String(), single: single, redir: redir})
			redir = false
		}
		w.Reset()
		inWord, single = false, false
	}
	end := func(op string) bool {
		flush()
		if redir {
			return false // a redirection with no target
		}
		if len(cur.words) == 0 {
			// A newline after an operator continues the command list; an
			// empty command anywhere else is the shell's syntax error.
			return op == ";"
		}
		cur.after = op
		cmds = append(cmds, cur)
		cur = placedCommand{before: op}
		return true
	}
	// expansion writes the `$…` or backtick expansion at i into the word,
	// returning where the reading goes on, or false where it refuses it.
	expansion := func(i int) (int, bool) {
		e, ok := placedExpansion(command, i, depth)
		if !ok {
			return 0, false
		}
		w.WriteString(command[i:e])
		return e - 1, true
	}
	quote := byte(0)
	for i := 0; i < len(command); i++ {
		c := command[i]
		next := byte(0)
		if i+1 < len(command) {
			next = command[i+1]
		}
		switch quote {
		case '\'':
			if c == quote {
				quote = 0
			} else if c == '$' {
				single = true
			}
			w.WriteByte(c)
			continue
		case '"':
			switch {
			case c == '"':
				quote = 0
				w.WriteByte(c)
			case c == '\\' && next != 0:
				w.WriteByte(c)
				w.WriteByte(next)
				i++
			case c == '$' && (next == '"' || next == '\''):
				// Inside double quotes a `$` before a quote is the
				// character itself: `"x$"` ends with one, and `$'`
				// opens no string there.
				w.WriteByte(c)
			case c == '$' || c == '`':
				e, ok := expansion(i)
				if !ok {
					return nil, false
				}
				i = e
			default:
				w.WriteByte(c)
			}
			continue
		}
		switch {
		case c == '\'' || c == '"':
			inWord = true
			quote = c
			w.WriteByte(c)
		case c == '\\':
			inWord = true
			w.WriteByte(c)
			if next != 0 {
				w.WriteByte(next)
				i++
			}
		case c == '$' || c == '`':
			inWord = true
			e, ok := expansion(i)
			if !ok {
				return nil, false
			}
			i = e
		case c == '(' || c == ')':
			// A group, a function's definition, a pattern group or a glob
			// qualifier (which can run code), arithmetic.
			return nil, false
		case c == '}' && !inWord:
			return nil, false // a group's close
		case c == '{' && !inWord:
			// A group's open, or a descriptor a name is given (`{fd}>`);
			// a brace expansion otherwise.
			if next == 0 || strings.IndexByte(" \t\r\n;&|", next) >= 0 {
				return nil, false
			}
			if n := nameEnd(command, i+1); n > i+1 && n < len(command) && command[n] == '}' &&
				n+1 < len(command) && (command[n+1] == '<' || command[n+1] == '>') {
				return nil, false
			}
			inWord = true
			w.WriteByte(c)
		case c == ' ' || c == '\t':
			flush()
		case c == '#' && !inWord:
			// A comment: where it ends, and whether the shell reads the
			// `#` as one at all, is not modelled.
			return nil, false
		case c == '\n' || c == ';':
			if !end(";") {
				return nil, false
			}
		case c == '&' && next == '&':
			if !end("&&") {
				return nil, false
			}
			i++
		case c == '|' && next == '|':
			if !end("||") {
				return nil, false
			}
			i++
		case c == '|':
			if !end("|") {
				return nil, false
			}
			if next == '&' {
				i++ // |& pipes both streams
			}
		case c == '<' && next == '<' && (i+2 >= len(command) || command[i+2] != '<'):
			// A here-document: where its body ends is not modelled. A
			// here-string (`<<<`) is a redirection whose word is read as
			// any other word is.
			return nil, false
		case c == '<' || c == '>' || c == '&' && next == '>':
			// A redirection: a descriptor's digits glued before it are
			// its own, the operator is dropped, and the word after it is
			// its target.
			if inWord {
				if t := w.String(); strings.Trim(t, "0123456789") == "" {
					w.Reset()
					inWord, single = false, false
				} else {
					flush()
				}
			}
			if redir {
				return nil, false
			}
			if c == '&' {
				i++
			}
			for i+1 < len(command) && strings.IndexByte("<>&|!", command[i+1]) >= 0 {
				i++
			}
			redir = true
		case c == '&':
			return nil, false // a background job runs in a shell of its own
		default:
			inWord = true
			w.WriteByte(c)
		}
	}
	if quote != 0 {
		return nil, false
	}
	if !end(";") {
		return nil, false
	}
	return cmds, true
}

// placedExpansion reads the expansion at text[i], a `$` or a backtick, for
// lexPlaced, depth expansions deep: end is where the text after it starts,
// and ok is false for one that can assign a variable of this shell or that
// the reading does not fully model. A `$(…)` or backtick runs its body in a
// shell of its own, so it counts only where the body assigns
// (placedBodyAssigns); one whose body holds a quote, a `$(`, a backtick, a
// `#`, a `<<` or a newline is not modelled (placedClose; a backtick's body
// holding a backslash neither). Arithmetic (`$((…))`, `$[…]`) assigns, and
// so does a `${…}` holding `=`, `(`, `)`, a backtick, `++`, `--` or a `$(`
// or `$[`, or opening with a blank, `|` or `;` (zsh's and bash's `${ …}`,
// run in this shell); one holding a quote, or a `#` that begins a word, is
// not modelled, and a `${…}` inside it is read the same way. A `$'…'` or
// `$"…"` string is not modelled. Any other `$` is itself alone.
func placedExpansion(text string, i, depth int) (end int, ok bool) {
	if depth > maxPlacedNest {
		return 0, false
	}
	if text[i] == '`' {
		j := strings.IndexByte(text[i+1:], '`')
		if j < 0 || depth >= maxPlacedNest {
			return 0, false
		}
		body := text[i+1 : i+1+j]
		if strings.ContainsAny(body, "\\'\"#\n") || strings.Contains(body, "$(") || strings.Contains(body, "<<") ||
			placedBodyAssigns(body, depth+1) {
			return 0, false
		}
		return i + 1 + j + 1, true
	}
	if i+1 >= len(text) {
		return i + 1, true
	}
	switch text[i+1] {
	case '[', '\'', '"':
		return 0, false
	case '(':
		if i+2 < len(text) && text[i+2] == '(' {
			return 0, false
		}
		j := placedClose(text, i+2, '(', ')')
		if j < 0 || depth >= maxPlacedNest || placedBodyAssigns(text[i+2:j], depth+1) {
			return 0, false
		}
		return j + 1, true
	case '{':
		j := placedClose(text, i+2, '{', '}')
		if j < 0 {
			return 0, false
		}
		body := text[i+2 : j]
		if body == "" || strings.IndexByte(" \t\r\n|;", body[0]) >= 0 ||
			strings.Contains(body, "++") || strings.Contains(body, "--") {
			return 0, false
		}
		for k := 0; k < len(body); k++ {
			switch body[k] {
			case '=', '(', ')', '`':
				return 0, false
			case '\\':
				k++
			case '$':
				if k+1 < len(body) && body[k+1] == '{' {
					e, ok := placedExpansion(body, k, depth+1)
					if !ok {
						return 0, false
					}
					k = e - 1
				}
			}
		}
		return j + 1, true
	}
	return i + 1, true
}

// placedClose is where the `)` (or `}`) closing a `$(` (or `${`) whose body
// starts at from stands in text, -1 where none does: nested opens counted,
// an escaped byte skipped. It is -1 too where the body holds what the
// reading does not model, which could end it elsewhere for a shell: a quote
// of either kind or a backtick in either; in a `$(…)`, a `#`, a newline, a
// `$(` or a `<<`; in a `${…}`, a `#` that begins a word (`${#x}`, the
// length, begins none).
func placedClose(text string, from int, open, close byte) int {
	n := 1
	for k := from; k < len(text); k++ {
		switch c := text[k]; c {
		case '\\':
			k++
		case '\'', '"', '`':
			return -1
		case '#':
			if open == '(' || k > from && strings.IndexByte(" \t\n;&|()", text[k-1]) >= 0 {
				return -1
			}
		case '\n':
			if open == '(' {
				return -1
			}
		case '$':
			if open == '(' && k+1 < len(text) && text[k+1] == '(' {
				return -1
			}
		case '<':
			if open == '(' && k+1 < len(text) && text[k+1] == '<' {
				return -1
			}
		case open:
			n++
		case close:
			if n--; n == 0 {
				return k
			}
		}
	}
	return -1
}

// placedBodyAssigns reports whether the body of a `$(…)` or backtick,
// depth expansions deep, can assign a variable: lexPlaced does not read it,
// or a command in it opens with an assignment, a for, a word that is not a
// plain unquoted literal, or one placedHeadKills counts.
func placedBodyAssigns(body string, depth int) bool {
	cmds, ok := lexPlaced(body, depth)
	if !ok {
		return true
	}
	for _, c := range cmds {
		ws := c.words
		for len(ws) > 0 && !ws[0].redir && placedReserved[ws[0].text] {
			ws = ws[1:]
		}
		for k, t := range ws {
			if t.redir {
				continue
			}
			if _, _, _, _, set := splitAssignment(t.text); set || t.text == "for" ||
				!placedLiteral(t.text) || placedHeadKills(t.text, ws[k+1:]) {
				return true
			}
			break
		}
	}
	return false
}

// placedReserved is the reserved words placedBodyAssigns reads past to a
// command's word.
var placedReserved = map[string]bool{
	"if": true, "then": true, "elif": true, "else": true, "fi": true,
	"while": true, "until": true, "do": true, "done": true, "time": true,
}

// placedBare is a word with every quote taken out, as the shell runs it.
func placedBare(text string) string {
	if !strings.ContainsAny(text, `'"`) {
		return text
	}
	return placedQuotes.Replace(text)
}

// placedQuotes drops the quotes placedBare takes out.
var placedQuotes = strings.NewReplacer(`'`, "", `"`, "")

// placedLiteral reports whether a command word is a plain unquoted literal:
// the bytes of a file name, a path or a few marks alone, not opening with
// `-` (zsh's precommand) or a pattern, as `[` and `[[` are the tests.
func placedLiteral(head string) bool {
	if head == "[" || head == "[[" {
		return true
	}
	if head == "" || head[0] == '-' {
		return false
	}
	for i := 0; i < len(head); i++ {
		if b := head[i]; !fileNameByte(b) && strings.IndexByte("/+:@%,", b) < 0 {
			return false
		}
	}
	return true
}

// placedSetAllowed reports whether set's words only turn on or off errexit,
// nounset, xtrace or pipefail (`set -e`, `set -eux`, `set -o pipefail`,
// `set -euo pipefail`), which change no variable.
func placedSetAllowed(args []placedWord) bool {
	if len(args) == 0 {
		return false
	}
	wantName := false
	for _, a := range args {
		t := a.text
		if a.redir {
			return false
		}
		if wantName {
			switch t {
			case "pipefail", "errexit", "nounset", "xtrace":
				wantName = false
				continue
			}
			return false
		}
		if len(t) < 2 || t[0] != '-' && t[0] != '+' {
			return false
		}
		flags := t[1:]
		if strings.HasSuffix(flags, "o") {
			flags, wantName = flags[:len(flags)-1], true
		}
		if strings.Trim(flags, "eux") != "" {
			return false
		}
	}
	return !wantName
}
