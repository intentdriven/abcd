package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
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
)

// CodexProfileStorePath reports whether p is the folder of codex profiles or inside
// it, with case folded since the volume may fold it.
func CodexProfileStorePath(p string) bool {
	if p == "" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(p), true)), "/")
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for i := 0; i+2 < len(parts); i++ {
		if parts[i] == home && parts[i+1] == codexHomeDir && parts[i+2] == codexProfilesDir {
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
// one also from the folder an earlier cd of the line leads to. What only
// mentions the path is not refused: a word holding a blank is prose, never a
// path on its own; a search's pattern is no operand it opens; and a
// redirection is the tokenizer's, so none is read out of quoted text or a
// here-document's body. A word the line does not fix is read as unknown.go
// reads one: it may print nothing, or the name it stands for.
func (r Registry) codexProfileSignal(command string, v verdicts) (payloadSignal, bool) {
	folded := fsutil.FoldPath(command, true)
	if !strings.Contains(folded, codexHomeDir) && !strings.ContainsAny(folded, "*?[$`") {
		return payloadSignal{}, false
	}
	// The folders a command may run in; "" is the one the line starts in.
	folders := []string{""}
	for _, s := range v.segs {
		words := openedWords(s.tokens)
		for _, rd := range s.redirects {
			// A here-document's delimiter and a here-string are no files.
			if strings.Contains(rd.op, "<<") {
				continue
			}
			target := rd.target.text
			if !rd.target.ok {
				target = strings.NewReplacer(`"`, "", `'`, "").Replace(rd.target.raw)
			}
			words = append(words, target)
		}
		for _, w := range words {
			w = fsutil.FoldPath(w, true)
			if slices.ContainsFunc(folders, func(cwd string) bool { return reachesCodexProfile(w, cwd) }) {
				return payloadSignal{
					id:        codexProfileEntryID,
					verdict:   VerdictBlock,
					family:    "codex",
					reason:    codexProfileReason,
					successor: codexProfileSuccessor,
				}, true
			}
		}
		folders = foldersAfter(folders, s)
	}
	return payloadSignal{}, false
}

// maxCodexFolders bounds the folders followed, which each directory change the
// line does not fix could otherwise double.
const maxCodexFolders = 16

// foldersAfter is the folders a command after s may run in. Where the line does
// not fix whether or where s changes directory, the folders before it are kept,
// and a new one is added only where it names abcd's home folder, since from no
// other can a later word reach a profile it does not spell itself.
func foldersAfter(folders []string, s segment) []string {
	to, sure := changesTo(s)
	if len(to) == 0 {
		return folders
	}
	var next []string
	if !sure {
		next = slices.Clone(folders)
	}
	for _, from := range folders {
		for _, t := range to {
			n := joinedFolder(from, fsutil.FoldPath(t, true))
			if !sure && !slices.ContainsFunc(strings.Split(n, "/"), canBeHomeComponent) {
				continue
			}
			if len(next) < maxCodexFolders && !slices.Contains(next, n) {
				next = append(next, n)
			}
		}
	}
	return next
}

// reachesCodexProfile reports whether a folded word, as written or read from
// the folder cwd, is a codex profile or the folder of them.
func reachesCodexProfile(word, cwd string) bool {
	if strings.ContainsAny(word, " \t\n") {
		return false
	}
	for _, part := range strings.FieldsFunc(word, func(r rune) bool { return r == '=' || r == ':' || r == '@' }) {
		paths := []string{part}
		if cwd != "" && !strings.HasPrefix(part, "-") {
			paths = append(paths, joinedFolder(cwd, part))
		}
		for _, p := range paths {
			// knownText is the reading where each substitution prints nothing.
			if namesCodexProfile(p) || namesCodexProfile(knownText(p)) {
				return true
			}
		}
	}
	return false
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
// word the line does not fix, or ends at a codex folder it spells.
func namesCodexProfile(p string) bool {
	c := strings.Split(path.Clean(p), "/")
	for i := 0; i+1 < len(c); i++ {
		if !canBeHomeComponent(c[i]) || !componentCanBe(c[i+1], codexHomeDir) {
			continue
		}
		if i+2 == len(c) {
			// A bare star here, or a word wholly unknown, lists abcd's home,
			// not a profile.
			if c[i+1] == codexHomeDir || globHasLiteral(knownText(c[i+1])) {
				return true
			}
			continue
		}
		if componentCanBe(c[i+2], codexProfilesDir) {
			return true
		}
	}
	return false
}

// canBeHomeComponent reports whether a component spells abcd's home folder, or
// holds a word the line does not fix beside text of its own that can spell it.
func canBeHomeComponent(c string) bool {
	return spellsHomeComponent(c) ||
		isUnknown(c) && knownText(c) != "" && unknownCouldBe(c, fsutil.FoldPath(abcdhome.Rel(), true))
}

// componentCanBe reports whether a component is name, or a glob or a word the
// line does not fix that can spell it.
func componentCanBe(c, name string) bool {
	return c == name || globCanBe(c, name) || isUnknown(c) && unknownCouldBe(c, name)
}

// changesTo is the folders a cd or pushd of s may name, and whether the line
// fixes that it changes to the one returned. A program whose name the line does
// not fix may be either, and an operand that may print nothing is read with the
// one after it.
func changesTo(s segment) (to []string, sure bool) {
	sure = true
	for _, a := range commandSites(s) {
		if !commandNamed(s, a, "cd") && !commandNamed(s, a, "pushd") {
			continue
		}
		var operands []string
		for _, w := range s.tokens[a.idx+1:] {
			if strings.HasPrefix(w, "-") {
				continue
			}
			operands = append(operands, w)
			if !vanishable(w) {
				break
			}
		}
		if len(operands) == 0 {
			operands = []string{"~"}
		}
		sure = sure && !isUnknown(s.tokens[a.idx])
		to = append(to, operands...)
	}
	return to, sure && len(to) == 1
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
