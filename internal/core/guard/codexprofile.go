package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// A codex profile is the folder abcd gives Codex as CODEX_HOME
// (codex/profiles/<name> in abcd's home folder, itd-2612090324132384). The
// person signs Codex in to it once, so it holds their sign-in, and what abcd
// starts Codex with. An agent's line has no business there, to read or to
// write, and is refused by the path it names. abcd's own launches are not
// shell lines this guard reads.

// codexProfileEntryID is the reserved id a line reaching a profile is refused
// under.
const codexProfileEntryID = "codex-profile-reach"

// codexHomeDir and codexProfilesDir are the two folders below abcd's home. The
// runner package makes them; a test there holds the names together, since this
// package cannot import it.
const (
	codexHomeDir     = "codex"
	codexProfilesDir = "profiles"
)

const (
	codexProfileReason    = "This reaches a Codex profile in abcd's home folder, which holds the person's ChatGPT sign-in and the settings abcd starts Codex with."
	codexProfileSuccessor = "Leave the profile alone: signing in, and anything else in it, is the person's to do in their own terminal. Say what you need from it and why."

	codexFoldersReason    = "This line may run its commands in more folders than the guard follows, or in deeper ones, and a word of it could name a Codex profile in abcd's home folder from one of those. Each change of folder adds to them, and so may a command whose program the line does not name."
	codexFoldersSuccessor = "Change folder fewer times: `git -C <folder>` and full paths need no `cd`. Or split the line into shorter ones, and name each program where you can."
)

// CodexProfileStorePath reports whether p is the folder of codex profiles or inside
// it, with case folded since the volume may fold it.
func CodexProfileStorePath(p string) bool {
	if p == "" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(p), true)), "/")
	for i := 0; i+2 < len(parts); i++ {
		if parts[i] == foldedHomeName && parts[i+1] == codexHomeDir && parts[i+2] == codexProfilesDir {
			return true
		}
	}
	return false
}

// CodexProfileStoreRefusal is what a file tool refused CodexProfileStorePath is told.
func CodexProfileStoreRefusal() string { return codexProfileReason + " " + codexProfileSuccessor }

// codexProfileSignal refuses a line with a word that names a codex profile, or
// the folder of them: an operand, a redirection or an assignment, in the line
// or in a string it has a shell run. Each word is read cleaned, and a relative
// one also from each folder the line may stand in: the one it starts in and
// each a cd may lead to, none of them dropped by a later cd. A line with a
// loop, a function or a trap is read again until no folder is added, since a
// command of it may run after one written below. Past the folders followed, the
// line is judged from those it has, and refused too where a word could name a
// profile from one left out (pointsAtProfiles). Where the session stands under
// abcd's home folder, the line is read a second time from there
// (codexSessionFolder). What only mentions the path is not refused: a word
// holding a blank is prose, never a path on its own; a search's pattern is no
// operand it opens; and a redirection is the tokenizer's, so none is read out of
// quoted text or a here-document's body. A word the line does not fix may print
// nothing, or a folder's name where the line spells enough of the path around it
// (namesCodexProfile). The rule catches a mistake: a value the line does not
// show can hide a path.
func (r Registry) codexProfileSignal(command string, v verdicts) (payloadSignal, bool) {
	folded := fsutil.FoldPath(command, true)
	session, under := r.codexSessionFolder()
	if !strings.Contains(folded, codexHomeDir) && !strings.ContainsAny(folded, "*?[$`") &&
		!strings.Contains(session, codexHomeDir) {
		return payloadSignal{}, false
	}
	cmds, rerun := codexCommands(v.segs), runsOutOfOrder(v.segs)
	// The directory or worktree the line works in: the folder its first change
	// of folder names, and in the second walk the session's own too.
	var bases []string
	if opening, ok := openingFolder(cmds); ok {
		bases = append(bases, opening)
	}
	// "" is the folder the line starts in, wherever that is.
	reaches, all := walkCodexFolders(cmds, "", bases, rerun)
	if !reaches && under {
		if !strings.Contains(session, codexHomeDir) {
			bases = append(bases, session)
		}
		// Ordinary work under abcd's home is deep already, so what is past the
		// bounds refuses nothing here.
		reaches, _ = walkCodexFolders(cmds, session, bases, rerun)
	}
	signal := payloadSignal{
		id:        codexProfileEntryID,
		verdict:   VerdictBlock,
		family:    "codex",
		reason:    codexProfileReason,
		successor: codexProfileSuccessor,
	}
	switch {
	case reaches:
		return signal, true
	// The number of folders alone refuses nothing: a word must also be able to
	// name a profile from one that was left out.
	case !all && slices.ContainsFunc(cmds, func(c codexCommand) bool { return slices.ContainsFunc(c.words, pointsAtProfiles) }):
		signal.reason, signal.successor = codexFoldersReason, codexFoldersSuccessor
		return signal, true
	}
	return payloadSignal{}, false
}

// pointsAtProfiles reports whether a folded word could name a profile from some
// folder: it spells codex followed by profiles, or profiles and what is below
// it, with a glob or a word the line does not fix counted in one of those two
// places. A path from the root or from a home is read without any folder.
func pointsAtProfiles(word string) bool {
	if strings.ContainsAny(word, " \t\n") {
		return false
	}
	for _, part := range openedParts(word) {
		if strings.HasPrefix(part, "/") || strings.HasPrefix(part, "~") {
			continue
		}
		c := strings.Split(path.Clean(part), "/")
		for len(c) > 1 && (c[0] == "." || c[0] == "..") {
			c = c[1:]
		}
		if c[0] == codexProfilesDir || len(c) > 1 && spelledAs(c[0], codexProfilesDir) {
			return true
		}
		for i := 0; i+1 < len(c); i++ {
			if spelledAs(c[i], codexHomeDir) && componentCanBe(c[i+1], codexProfilesDir) ||
				componentCanBe(c[i], codexHomeDir) && spelledAs(c[i+1], codexProfilesDir) {
				return true
			}
		}
	}
	return false
}

// openedParts is the paths a word may hold: the word split where an option, a
// list or a file argument joins one to other text, each read from an earlier
// folder where it opens with one.
func openedParts(word string) []string {
	parts := strings.FieldsFunc(word, func(r rune) bool { return r == '=' || r == ':' || r == '@' })
	for i, p := range parts {
		parts[i] = fromEarlierFolder(p)
	}
	return parts
}

// codexSessionFolder is the folder the session stands in, as a walk starts from
// it, and false where that is not under abcd's home folder: from anywhere else a
// path reaches a profile only by spelling that folder, which is read without it.
func (r Registry) codexSessionFolder() (string, bool) {
	if r.files == nil || !filepath.IsAbs(r.files.dir) {
		return "", false
	}
	dir := fsutil.FoldPath(filepath.ToSlash(r.files.dir), true)
	if len(dir) > maxCodexFolderBytes || walkDepth(dir) > maxWalkDepth ||
		!slices.Contains(strings.Split(dir, "/"), foldedHomeName) {
		return "", false
	}
	return followedFolder(dir), true
}

// openingFolder is the folder the line's first change of folder names, where
// that is one folder under abcd's home, outside codex: the directory or worktree
// the line goes to work in.
func openingFolder(cmds []codexCommand) (string, bool) {
	for _, c := range cmds {
		if len(c.to) == 0 {
			continue
		}
		if len(c.to) != 1 || c.spelled != 1 {
			return "", false
		}
		folder := followedFolder(path.Clean(c.to[0]))
		if strings.Contains(folder, codexHomeDir) || !slices.Contains(strings.Split(folder, "/"), foldedHomeName) {
			return "", false
		}
		return folder, true
	}
	return "", false
}

// A codexFolder is a folder a walk follows. climbed says the line reaches it
// only by climbing out of the directory or worktree it works in (climbsOut).
// From such a folder a word counts only where it spells the path to a profile
// (pointsAtProfiles): a lone `codex`, or a bare `*/*`, meant for the folder the
// line works in, names nothing there.
type codexFolder struct {
	path    string
	climbed bool
}

// climbsOut reports whether the change of folder to, made from, only climbs out
// of one of bases to arrive at n: n lies above that base, and the change is a
// relative one that climbs, or starts where the line had climbed already.
func climbsOut(from codexFolder, to, n string, bases []string) bool {
	if strings.HasPrefix(to, "/") || strings.HasPrefix(to, "~") || strings.HasPrefix(to, "$") || opensUnknown(to) {
		return false
	}
	if !from.climbed && !slices.Contains(strings.Split(to, "/"), "..") {
		return false
	}
	return slices.ContainsFunc(bases, func(base string) bool { return strings.HasPrefix(base, n+"/") })
}

// A codexCommand is one command of a line as the walk reads it: the words it
// opens, and the folders its change of folder names, the first spelled of them
// after a program whose name the line spells (changesTo), all folded. change
// is one text for all that the change of folder says.
type codexCommand struct {
	words, to []string
	spelled   int
	change    string
}

// codexCommands reads each command of a line once, for every reading of it.
func codexCommands(segs []segment) []codexCommand {
	cmds := make([]codexCommand, len(segs))
	for i, s := range segs {
		words := openedWords(s.tokens)
		for _, rd := range s.redirects {
			// A here-document's delimiter and a here-string are no files.
			if strings.Contains(rd.op, "<<") {
				continue
			}
			words = append(words, redirectWords(rd.target)...)
		}
		for j, w := range words {
			words[j] = fsutil.FoldPath(w, true)
		}
		to, unnamed := changesTo(s)
		to, unnamed = slices.Compact(to), slices.Compact(unnamed)
		spelled := len(to)
		to = append(to, unnamed...)
		for j, t := range to {
			to[j] = fromEarlierFolder(fsutil.FoldPath(t, true))
		}
		change := ""
		if len(to) > 0 {
			change = strconv.Itoa(spelled) + "\n" + strings.Join(to, "\n")
		}
		cmds[i] = codexCommand{words: words, to: to, spelled: spelled, change: change}
	}
	return cmds
}

// walkCodexFolders judges each command's words from every folder it may run in,
// the first of them start, working in bases, and reports all false where a folder past the bounds
// was left out. A line run out of order (rerun) is read again until a reading
// adds no folder. A word is read once from each folder, and a change of folder
// followed once from each, however often the line writes them and however many
// readings there are.
func walkCodexFolders(cmds []codexCommand, start string, bases []string, rerun bool) (reaches, all bool) {
	folders := []codexFolder{{path: start}}
	// read and followed are how many of the folders each word has been read
	// from, and each change of folder followed from.
	read, followed := map[string]int{}, map[string]int{}
	all = true
	for {
		found := len(folders)
		for _, c := range cmds {
			for _, w := range c.words {
				tally(1)
				if n := read[w]; n < len(folders) {
					read[w] = len(folders)
					if reachesCodexProfile(w, folders[n:]) {
						return true, all
					}
				}
			}
			if n := followed[c.change]; c.change != "" && n < len(folders) {
				followed[c.change] = len(folders)
				var fit bool
				folders, fit = foldersAfter(folders, folders[n:], c, bases)
				all = all && fit
			}
		}
		if !rerun || len(folders) == found {
			return false, all
		}
	}
}

// redirectWords is the words a redirection's target may be: its text where the
// line fixes it. Where it does not, both the word with its quotes dropped and
// the word as the tokenizer reads an operand, with the unknown mark where an
// expansion or a substitution stands, save that no brace group is expanded. A
// variable's value in a string a shell runs is unknown here as in an operand.
//
// The tokenizer ends a target at the parenthesis of an unquoted `$(`, leaving
// its `$` last. The rest is not in the word, so it is read as an unknown word
// there and, after text of its own, as going on into the profiles.
func redirectWords(target pathWord) []string {
	// A string a shell runs holds varMark where a variable's value goes.
	if target.ok {
		return []string{strings.ReplaceAll(target.text, varText, unknownText)}
	}
	raw := strings.ReplaceAll(target.raw, varText, unknownText)
	words := []string{strings.NewReplacer(`"`, "", `'`, "").Replace(raw)}
	if before, cut := strings.CutSuffix(words[0], "$"); cut {
		words = append(words, before+unknownText)
		if before != "" {
			words = append(words, before+codexHomeDir+"/"+codexProfilesDir)
		}
	}
	// The line was tokenized already, so its own word tokenizes too.
	segs, err := tokenize("w " + withoutBraceGroups(raw))
	if err != nil {
		return words
	}
	for _, s := range segs {
		if len(s.tokens) > 1 && s.tokens[0] == "w" {
			for _, w := range s.tokens[1:] {
				tally(len(w))
			}
			words = append(words, s.tokens[1:]...)
		}
	}
	return words
}

// withoutBraceGroups is a raw word with every brace that could open a group
// written as a plain byte, so that reading it expands none: a long line's
// targets would otherwise each be expanded to the bound of a whole line. The
// brace of a `${` stays, which opens a parameter and never a group.
func withoutBraceGroups(raw string) string {
	b := []byte(raw)
	for i := range b {
		if b[i] == '{' && !(i > 0 && raw[i-1] == '$' && !escapedAt(raw, i-1)) {
			b[i] = '_'
		}
	}
	return string(b)
}

// maxCodexFolders bounds the folders followed, which each directory change can
// otherwise double. A folder is followed to the lab walk's depth
// (maxWalkDepth) and to maxCodexFolderBytes, so reading a line costs at most a
// fixed multiple of its length.
const (
	maxCodexFolders     = 16
	maxCodexFolderBytes = 1024
)

// runsOutOfOrder reports whether a command of the line may run after one
// written below it: in a loop, a function or a trap.
func runsOutOfOrder(segs []segment) bool {
	return slices.ContainsFunc(segs, func(s segment) bool {
		switch loopWord(s.tokens) {
		case "for", "foreach", "select", "while", "until", "repeat", "trap":
			return true
		}
		return len(s.definesFunction) > 0 || s.anonymousFunction
	})
}

// foldersAfter adds to folders those the shell may stand in after c, run from
// each of from, and reports false where one is more, deeper or longer than are
// followed, and left out. None is dropped: a change of folder can fail, stand in
// a shell or an arm of its own, or be undone, so where the shell stood before it
// stays possible. A new folder a spelled cd or pushd leads to is followed whole
// where any part of it can be abcd's home, since a later `../` can climb from
// it, or where a part is unknown. Any other is followed only where a later word
// could reach a profile from it (leadsToProfile). A folder with no part that can
// be the home adds nothing: a path read from it reaches a profile only where the
// words spell the home themselves, and they are read without it. Each is
// followed with its other names written alike (followedFolder). An operand that
// opens with an unknown word is read from a folder that holds one already only
// where the folder spells abcd's home, or is itself wholly unknown, so that
// `cd "$B" && cd "$D"` is followed two levels: folders held in variables would
// otherwise add up, one below the other.
func foldersAfter(folders, from []codexFolder, c codexCommand, bases []string) ([]codexFolder, bool) {
	all := true
	for _, cwd := range from {
		held := isUnknown(cwd.path) && !vanishable(cwd.path) &&
			!slices.ContainsFunc(strings.Split(cwd.path, "/"), canBeHomeComponent)
		for i, t := range c.to {
			if held && opensUnknown(t) {
				continue
			}
			n := joinedFolder(cwd.path, t)
			tally(len(n))
			parts := strings.Split(n, "/")
			spelled := i < c.spelled
			unfixed := spelled && slices.ContainsFunc(parts, isUnknown)
			if !unfixed && !(spelled && slices.ContainsFunc(parts, canBeHomeComponent)) {
				var leads bool
				if n, leads = leadsToProfile(n); !leads {
					continue
				}
			}
			n = followedFolder(n)
			next := codexFolder{path: n, climbed: climbsOut(cwd, t, n, bases)}
			if slices.Contains(folders, next) {
				continue
			}
			if len(folders) == maxCodexFolders || len(n) > maxCodexFolderBytes || walkDepth(n) > maxWalkDepth {
				all = false
				continue
			}
			folders = append(folders, next)
		}
	}
	return folders, all
}

// opensUnknown reports whether a path's first component is a word wholly
// unknown.
func opensUnknown(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return vanishable(first)
}

// fromEarlierFolder is p with a lead naming a folder the shell stands or stood
// in (`~-`, `~+`, `~1`) read as `.`: each is one of the folders followed, so
// what comes after it is read from them.
func fromEarlierFolder(p string) string {
	if lead, rest, _ := strings.Cut(p, "/"); stackTilde(lead) {
		return path.Join(".", rest)
	}
	return p
}

// followedFolder is folder with each name that can be neither abcd's home
// folder, codex nor profiles, and that the line fixes, written as one plain
// byte. Every later path is judged alike from the two, so changes into folders
// that differ only in such names are followed once.
func followedFolder(folder string) string {
	parts := strings.Split(folder, "/")
	for i, p := range parts {
		switch {
		case p == "" || p == ".." || p == "~" || isUnknown(p) || canBeHomeComponent(p):
		case componentCanBe(p, codexHomeDir) || componentCanBe(p, codexProfilesDir):
		default:
			parts[i] = "_"
		}
	}
	return strings.Join(parts, "/")
}

// leadsToProfile reports whether a later word could reach a profile from the
// folder: it names abcd's home folder, alone or with codex next, or it ends in
// a word wholly unknown, which may hold that home, alone or with codex spelled
// next. Of the second kind it returns only those last names, so that folders a
// later word reads alike are followed once.
func leadsToProfile(folder string) (string, bool) {
	c := strings.Split(folder, "/")
	for i := range c {
		if canBeHomeComponent(c[i]) && (i+1 == len(c) ||
			componentCanBe(c[i+1], codexHomeDir) && (i+2 == len(c) || !vanishable(c[i+1]))) {
			return folder, true
		}
	}
	last := len(c) - 1
	if vanishable(c[last]) {
		return c[last], true
	}
	if last > 0 && vanishable(c[last-1]) && spelledAs(c[last], codexHomeDir) {
		return c[last-1] + "/" + c[last], true
	}
	return "", false
}

// reachesCodexProfile reports whether a folded word, as written or read from
// one of the folders, is a codex profile or the folder of them.
func reachesCodexProfile(word string, folders []codexFolder) bool {
	if strings.ContainsAny(word, " \t\n") {
		return false
	}
	for _, part := range openedParts(word) {
		tally(len(part))
		if isCodexProfilePath(part) {
			return true
		}
		if strings.HasPrefix(part, "-") {
			continue
		}
		named := mayNameCodex(part)
		for _, cwd := range folders {
			tally(1)
			if cwd.path == "" || !named && !mayNameCodex(cwd.path) {
				continue
			}
			tally(len(cwd.path))
			if isCodexProfilePath(joinedFolder(cwd.path, part)) && (!cwd.climbed || pointsAtProfiles(part)) {
				return true
			}
		}
	}
	return false
}

// isCodexProfilePath is namesCodexProfile of the path, and of its reading where
// each substitution prints nothing.
func isCodexProfilePath(p string) bool {
	return namesCodexProfile(p) || namesCodexProfile(knownText(p))
}

// mayNameCodex reports whether a path holds what a component needs to be the
// codex folder: its name, a glob or a word the line does not fix. Joining two
// paths that hold none of the three makes no component that does.
func mayNameCodex(p string) bool {
	return strings.Contains(p, codexHomeDir) || strings.ContainsAny(p, "*?["+unknownText)
}

// joinedFolder is the path to, read from cwd where it is relative, cleaned.
func joinedFolder(cwd, to string) string {
	if cwd != "" && !strings.HasPrefix(to, "/") && !strings.HasPrefix(to, "~") && !strings.HasPrefix(to, "$") {
		to = cwd + "/" + to
	}
	return path.Clean(to)
}

// namesCodexProfile reports whether a path spells abcd's home folder followed
// by codex and profiles, each by name, by a glob that can spell it or by a
// word the line does not fix, or ends at a codex folder it spells. Of codex and
// profiles, the line spells one at least, in whole or in part: a bare star and
// a word wholly unknown spell neither. After abcd's home spelled by name or
// glob, a name or a glob where codex stands is enough too. Where the home
// folder is a word wholly unknown, the line spells both.
func namesCodexProfile(p string) bool {
	c := strings.Split(path.Clean(p), "/")
	for i := 0; i+1 < len(c); i++ {
		unsaidHome := vanishable(c[i])
		if !unsaidHome && !canBeHomeComponent(c[i]) || !componentCanBe(c[i+1], codexHomeDir) {
			continue
		}
		if i+2 == len(c) {
			// A bare star here, or a word wholly unknown, lists abcd's home,
			// not a profile.
			if !unsaidHome && spelledAs(c[i+1], codexHomeDir) {
				return true
			}
			continue
		}
		if !componentCanBe(c[i+2], codexProfilesDir) {
			continue
		}
		codex, profiles := spelledAs(c[i+1], codexHomeDir), spelledAs(c[i+2], codexProfilesDir)
		if unsaidHome {
			if codex && profiles {
				return true
			}
		} else if codex || profiles || spellsHomeComponent(c[i]) && !isUnknown(c[i+1]) {
			return true
		}
	}
	return false
}

// spelledAs reports whether a component can be name and holds text of its own.
func spelledAs(c, name string) bool {
	return componentCanBe(c, name) && globHasLiteral(knownText(c))
}

// canBeHomeComponent reports whether a component spells abcd's home folder, or
// holds a word the line does not fix beside text of its own that can spell it.
func canBeHomeComponent(c string) bool {
	return spellsHomeComponent(c) ||
		isUnknown(c) && knownText(c) != "" && unknownCouldBe(c, foldedHomeName)
}

// componentCanBe reports whether a component is name, or a glob or a word the
// line does not fix that can spell it.
func componentCanBe(c, name string) bool {
	return c == name || globCanBe(c, name) || isUnknown(c) && unknownCouldBe(c, name)
}

// changesTo is the folders a cd, pushd or zsh's chdir of s may name: to after a
// program whose name the line spells, wholly or in part, and unnamed after one
// whose name is wholly unknown, which may be a cd. An operand that may print
// nothing is read with the one after it.
func changesTo(s segment) (to, unnamed []string) {
	operands := func(args []string) (read []string) {
		for _, w := range args {
			if strings.HasPrefix(w, "-") {
				continue
			}
			read = append(read, w)
			if !vanishable(w) {
				break
			}
		}
		if len(read) == 0 {
			read = []string{"~"}
		}
		return read
	}
	if name, args := programOf(s.tokens); name == "cd" || name == "pushd" || name == "chdir" {
		return operands(args), nil
	}
	for _, a := range commandSites(s) {
		if !commandNamed(s, a, "cd") && !commandNamed(s, a, "pushd") && !commandNamed(s, a, "chdir") {
			continue
		}
		if vanishable(path.Base(s.tokens[a.idx])) {
			unnamed = append(unnamed, operands(s.tokens[a.idx+1:])...)
		} else {
			to = append(to, operands(s.tokens[a.idx+1:])...)
		}
	}
	return to, unnamed
}

// programOf splits a command's words into its program's name, past leading
// assignments, and what follows it.
func programOf(tokens []string) (string, []string) {
	for i, t := range tokens {
		if name, _, ok := strings.Cut(t, "="); !ok || strings.ContainsRune(name, '/') {
			return path.Base(t), tokens[i+1:]
		}
	}
	return "", nil
}

// searchOptions is the closed list of one search program's options: which
// stand alone and which take a value.
type searchOptions struct {
	// bare and valued are short options by letter. A valued one takes the rest
	// of its word, or the next word where it ends the word.
	bare, valued string
	// patterns says -e and --regexp name the pattern, and -f and --file a file
	// of them, which is opened.
	patterns bool
	// longBare and longValued are long options; a valued one takes the word
	// after it where no = joins them.
	longBare, longValued []string
	// lists are the long options under which the program matches no pattern.
	lists []string
}

// The options abcd knows of each search program. What is not here is judged by
// judging every word of the search.
var (
	grepOptions = searchOptions{bare: "rRnilLwxvcohHqsEFGPIaTzZbU", valued: "ABCm", patterns: true,
		longBare: []string{"--recursive", "--line-number", "--ignore-case", "--files-with-matches", "--files-without-match",
			"--word-regexp", "--line-regexp", "--invert-match", "--count", "--only-matching", "--no-filename", "--with-filename",
			"--quiet", "--silent", "--no-messages", "--extended-regexp", "--fixed-strings", "--basic-regexp", "--perl-regexp",
			"--text", "--color", "--colour", "--null"},
		longValued: []string{"--include", "--exclude"}}
	gitGrepOptions = searchOptions{bare: "rnilLwvcohHqEFGPIazpW", valued: "ABCm", patterns: true,
		longBare: []string{"--recursive", "--cached", "--untracked", "--no-index", "--line-number", "--ignore-case",
			"--files-with-matches", "--files-without-match", "--name-only", "--word-regexp", "--invert-match", "--count",
			"--only-matching", "--quiet", "--extended-regexp", "--fixed-strings", "--basic-regexp", "--perl-regexp",
			"--heading", "--break", "--show-function", "--function-context"}}
	rgOptions = searchOptions{bare: "nNilLwxvcohHIsSFPazqUup0b.", valued: "ABCmgtT", patterns: true,
		longBare: []string{"--line-number", "--no-line-number", "--ignore-case", "--smart-case", "--case-sensitive",
			"--files-with-matches", "--files-without-match", "--word-regexp", "--line-regexp", "--invert-match", "--count",
			"--count-matches", "--only-matching", "--fixed-strings", "--hidden", "--no-ignore", "--no-filename",
			"--with-filename", "--pcre2", "--text", "--quiet", "--multiline", "--follow", "--heading", "--no-heading",
			"--json", "--stats", "--no-messages", "--null"},
		longValued: []string{"--glob", "--type"},
		lists:      []string{"--files", "--type-list"}}
	// ag gives several of these letters another meaning, so its list is short.
	agOptions = searchOptions{bare: "nilLwvcohHQsSuUz0", valued: "m"}
)

// searchPrograms are the programs whose first operand is a pattern.
var searchPrograms = map[string]searchOptions{
	"grep": grepOptions, "egrep": grepOptions, "fgrep": grepOptions, "rg": rgOptions, "ag": agOptions,
}

// openedWords are a command's words without the pattern a search matches:
// every other word stands, since it may be opened, listed or written. The
// pattern is left out only where every option of the search is on the
// program's list, so that no word is taken for the pattern that is not one,
// and only where the line fixes it.
func openedWords(tokens []string) []string {
	name, args := programOf(tokens)
	options, search := searchPrograms[name]
	if name == "git" {
		for len(args) > 1 && (args[0] == "-C" || args[0] == "-c") {
			args = args[2:]
		}
		if len(args) > 0 && args[0] == "grep" {
			args, options, search = args[1:], gitGrepOptions, true
		}
	}
	if !search {
		return slices.Clone(tokens)
	}
	patterns, ok := options.patternWords(args)
	if !ok {
		return slices.Clone(tokens)
	}
	out := slices.Clone(tokens[:len(tokens)-len(args)])
	for i, a := range args {
		if !patterns[i] || isUnknown(a) {
			out = append(out, a)
			// A file of patterns written in its option's own word is opened
			// too, and read from the folder an earlier cd leads to.
			if options.patterns && len(a) > 2 && a[0] == '-' && a[1] != '-' {
				if _, file, ok := strings.Cut(a[1:], "f"); ok && file != "" {
					out = append(out, file)
				}
			}
		}
	}
	return out
}

// patternWords are the positions in args of the words that are patterns, and
// false where an option is not on the list, so which they are is not known.
func (o searchOptions) patternWords(args []string) (map[int]bool, bool) {
	patterns := map[int]bool{}
	// given says no operand is a pattern: an option named it, a file of them,
	// or asked for a listing.
	given, ended, operand := false, false, -1
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case ended || len(a) < 2 || a[0] != '-':
			if operand < 0 {
				operand = i
			}
		case a == "--":
			ended = true
		case a[1] == '-':
			long, _, joined := strings.Cut(a, "=")
			switch {
			case o.patterns && long == "--regexp":
				given = true
				if !joined {
					i++
				}
				patterns[i] = true
			case o.patterns && long == "--file":
				given = true
				if !joined {
					i++
				}
			case slices.Contains(o.lists, a):
				given = true
			case slices.Contains(o.longBare, long):
			case slices.Contains(o.longValued, long):
				if !joined {
					i++
				}
			default:
				return nil, false
			}
		default:
			for j := 1; j < len(a); j++ {
				c := a[j]
				if strings.IndexByte(o.bare, c) >= 0 {
					continue
				}
				named := o.patterns && (c == 'e' || c == 'f')
				if !named && strings.IndexByte(o.valued, c) < 0 {
					return nil, false
				}
				given = given || named
				if j == len(a)-1 {
					i++
				}
				if named && c == 'e' {
					patterns[i] = true
				}
				break
			}
		}
	}
	if !given && operand >= 0 {
		patterns[operand] = true
	}
	return patterns, true
}
