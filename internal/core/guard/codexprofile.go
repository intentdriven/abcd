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
// here-document's body.
func (r Registry) codexProfileSignal(command string, v verdicts) (payloadSignal, bool) {
	folded := fsutil.FoldPath(command, true)
	if !strings.Contains(folded, codexHomeDir) && !strings.ContainsAny(folded, "*?[$") {
		return payloadSignal{}, false
	}
	cwd := ""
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
			if reachesCodexProfile(fsutil.FoldPath(w, true), cwd) {
				return payloadSignal{
					id:        codexProfileEntryID,
					verdict:   VerdictBlock,
					family:    "codex",
					reason:    codexProfileReason,
					successor: codexProfileSuccessor,
				}, true
			}
		}
		if to, ok := changesTo(s.tokens); ok {
			cwd = joinedFolder(cwd, fsutil.FoldPath(to, true))
		}
	}
	return payloadSignal{}, false
}

// reachesCodexProfile reports whether a folded word, as written or read from
// the folder cwd, is a codex profile or the folder of them.
func reachesCodexProfile(word, cwd string) bool {
	if strings.ContainsAny(word, " \t\n") {
		return false
	}
	for _, part := range strings.FieldsFunc(word, func(r rune) bool { return r == '=' || r == ':' || r == '@' }) {
		if namesCodexProfile(part) {
			return true
		}
		if cwd != "" && !strings.HasPrefix(part, "-") && namesCodexProfile(joinedFolder(cwd, part)) {
			return true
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
// by codex and profiles, each by name or by a glob that can spell it, or ends
// at a codex folder it spells.
func namesCodexProfile(p string) bool {
	c := strings.Split(path.Clean(p), "/")
	for i := 0; i+1 < len(c); i++ {
		if !spellsHomeComponent(c[i]) || c[i+1] != codexHomeDir && !globCanBe(c[i+1], codexHomeDir) {
			continue
		}
		if i+2 == len(c) {
			// A bare star here lists abcd's home, not a profile.
			if c[i+1] == codexHomeDir || globHasLiteral(c[i+1]) {
				return true
			}
			continue
		}
		if c[i+2] == codexProfilesDir || globCanBe(c[i+2], codexProfilesDir) {
			return true
		}
	}
	return false
}

// changesTo is the folder a cd or pushd of these words names.
func changesTo(tokens []string) (string, bool) {
	name, args := programOf(tokens)
	if name != "cd" && name != "pushd" {
		return "", false
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a, true
		}
	}
	return "~", true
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

// searchPrograms are the programs whose first operand is a pattern.
var searchPrograms = []string{"grep", "egrep", "fgrep", "rg", "ag"}

// openedWords are a command's words without the pattern a search matches:
// every other word stands, since it may be opened, listed or written.
func openedWords(tokens []string) []string {
	name, args := programOf(tokens)
	if name == "git" {
		for len(args) > 1 && (args[0] == "-C" || args[0] == "-c") {
			args = args[2:]
		}
		if len(args) == 0 || args[0] != "grep" {
			return slices.Clone(tokens)
		}
		args = args[1:]
	} else if !slices.Contains(searchPrograms, name) {
		return slices.Clone(tokens)
	}
	out := slices.Clone(tokens[:len(tokens)-len(args)])
	// A -e, or a -f naming a file of patterns, leaves no operand a pattern.
	given := slices.ContainsFunc(args, func(a string) bool {
		return a == "-f" || a == "--file" || strings.HasPrefix(a, "--regexp") || isPatternFlag(a)
	})
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case isPatternFlag(a) || a == "--regexp":
			i++
		case strings.HasPrefix(a, "--regexp="):
		case a == "-A" || a == "-B" || a == "-C" || a == "-m":
			i++
		case !strings.HasPrefix(a, "-") && !given:
			given = true
		default:
			out = append(out, a)
		}
	}
	return out
}

// isPatternFlag reports whether a short flag, alone or ending a cluster, takes
// the next word as a pattern.
func isPatternFlag(a string) bool {
	return len(a) > 1 && a[0] == '-' && a[1] != '-' && a[len(a)-1] == 'e'
}
