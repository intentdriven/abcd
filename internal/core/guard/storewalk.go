package guard

import (
	"strings"
)

// The lab store's rule reads a line one way: every path its segments write,
// remove or link to, in each state the reading placed them in (pathUses), each
// joined, where it is relative, to every directory the one walk of the line
// (walkLine) says its command may run in. A word the line does not fix, $HOME
// and ~user among them, stays one the line does not fix: the rule reads it by
// the store's own path suffix wherever the word spells it (labWordRests),
// never by a value the guard supplies for it.

// wholeReadings is s as zsh reads it: whole where a pattern group stands
// glued to one of its words (segment.gluedWhole), in place of the part before
// the group the line's split leaves, and s itself otherwise.
func wholeReadings(s segment) []segment {
	if s.gluedWhole == nil {
		return []segment{s}
	}
	return []segment{*s.gluedWhole}
}

// findMoves is, for each find in s with a clause that runs mv (-exec,
// -execdir, -ok, -okdir), a removal of each of its starting points ("." with
// none named), placed in state st as a deleting find's are (pathUses): what it
// moves away is what it finds below them, so a find started at a path the line
// fixes outside a store takes nothing from it. A find whose reading stopped
// short, refused a word, or follows symbolic links out of its trees is a
// removal the line does not fix.
func findMoves(rc *readCtx, s segment, st *shellState) []pathUse {
	var out []pathUse
	for _, site := range commandSites(s) {
		if name := strings.ToLower(commandBase(s.tokens[site.idx])); name != "find" && name != "bfs" {
			continue
		}
		f := readFind(s, site.idx+1)
		moves := false
		for _, c := range f.clauses {
			if c.at+1 < c.end && strings.ToLower(commandBase(s.tokens[c.at+1])) == "mv" {
				moves = true
			}
		}
		switch {
		case !moves:
			continue
		case f.why != "" || f.stopped || f.follows != "":
			out = append(out, pathUse{remove: true, written: "{}"})
			continue
		case len(f.starts) == 0:
			out = append(out, pathUse{path: st.dir, ok: st.dirOK && st.dir != "", remove: true, written: ".", bound: true})
		}
		for _, i := range f.starts {
			u := operandUse(rc, s, st, i, true)
			u.bound = true
			out = append(out, u)
		}
	}
	return out
}

// maxStoreLineCDs bounds the directories a place holds (dirPlace).
const maxStoreLineCDs = 16

// envChdir is the token an env at s.tokens[at] takes as the directory it runs
// its command in (`-C dir`, `--chdir dir`), -1 where the option glues it to
// its own word (`-Cdir`, `--chdir=dir`) or a word the walk cannot read stands
// where an option may, and found false where it names none: a change of
// directory the line's reading does not follow.
func envChdir(s segment, at int) (int, bool) {
	if !nameCouldBe(s.tokens[at], "env") {
		return 0, false
	}
	for i := at + 1; i < len(s.tokens); i++ {
		t := s.tokens[i]
		switch {
		case t == "--":
			return 0, false
		case t == "--chdir" && i+1 < len(s.tokens):
			return i + 1, true
		case t == "--chdir":
			return -1, true
		case strings.HasPrefix(t, "--chdir="):
			return -1, true
		case t == "--unset" || t == "--split-string" || t == "--argv0":
			i++
		case strings.HasPrefix(t, "--"):
		case strings.HasPrefix(t, "-") && len(t) > 1:
			for j := 1; j < len(t); j++ {
				switch t[j] {
				case 'C':
					if j+1 < len(t) || i+1 == len(s.tokens) {
						return -1, true
					}
					return i + 1, true
				case 'u', 'P', 'S', 'a':
					if j+1 == len(t) {
						i++
					}
					j = len(t)
				}
			}
		case strings.Contains(t, "="):
		case isUnknown(t) || strings.ContainsRune(t, varMark):
			return -1, true
		default:
			return 0, false
		}
	}
	return 0, false
}

// linePlace is the offset in the line's own text (command) at or before which
// segs[i] starts, so the text before it runs before that command: begin for
// a command of the line's own text, at any nest. A command of a substitution
// read apart (segment.apart) counts begin from where that substitution's text
// starts, which is no earlier than where the scan that found it started, and
// what the reading drops from the text (a backslash) only moves the place
// earlier. A reading of a command with values in place, or of an output read
// as commands, stands where that command does. A command of a string another
// command runs counts begin in the string, which is placed in the line where
// the line's own text, quotes and backslashes dropped as the rule reads its
// words (lineText), spells the string within the command that runs it; a
// string the line does not spell there (one built from a value, an ANSI-C
// string) may hold text from anywhere before it, so the place is the line's
// start.
func linePlace(command string, segs []segment, i int) int {
	if i < 0 || i >= len(segs) {
		return len(command)
	}
	s := segs[i]
	clamp := func(at int) int { return min(max(at, 0), len(command)) }
	switch {
	case s.carrier == 0 && !s.apart:
		return clamp(s.begin)
	case s.carrier == 0:
		at := clamp(s.end)
		for _, open := range []string{`"$(`, "$(", "\"`", "`"} {
			if strings.HasPrefix(command[at:], open) {
				at += len(open)
				break
			}
		}
		return clamp(at + s.begin)
	case s.carrier-1 >= i:
		return 0
	case s.carriedText == "":
		return linePlace(command, segs, s.carrier-1)
	}
	// The string is looked for only up to where the command that runs it
	// ends, so a later spelling of the same text is never taken for it.
	from, to := linePlace(command, segs, s.carrier-1), segs[s.carrier-1].end
	if to <= from || to > len(command) {
		return 0
	}
	text, at := strippedText(command[from:to])
	j := strings.Index(text, lineText(s.carriedText))
	if j < 0 {
		return 0
	}
	k := j + len(lineText(s.carriedText[:clamp(min(s.begin, len(s.carriedText)))]))
	if k >= len(at) {
		return to
	}
	return from + at[k]
}

// strippedText is text as lineText reads it, a backslash-newline joined and
// then quotes and backslashes dropped, with, for each byte it keeps, its
// offset in text.
func strippedText(text string) (string, []int) {
	var out []byte
	var at []int
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\' && i+1 < len(text) && text[i+1] == '\n':
			i++
		case c == '\'' || c == '"' || c == '\\':
		default:
			out = append(out, c)
			at = append(at, i)
		}
	}
	return string(out), at
}

// loopBody is where the body of the for, foreach or select loop opened by
// segs[k] is read from: the segment of the do that follows its list, and the
// place where that list ends (-1 where the do's own place is it), or the
// loop's own keyword where no do follows. A command of a substitution in the
// do's own command is read before it, so between the list and the do stand
// only commands whose text lies within the do's; any other leaves the body
// read from the keyword. Only a command of the line's own text is placed by
// where its list ends.
func loopBody(command string, segs []segment, k int) (int, int) {
	for m := k + 1; m < len(segs); m++ {
		if len(segs[m].tokens) == 0 || segs[m].tokens[0] != "do" {
			continue
		}
		if m == k+1 {
			return m, -1
		}
		top := segs[k].carrier == 0 && !segs[k].apart
		do := linePlace(command, segs, m)
		for i := k + 1; i < m; i++ {
			if !top || segs[i].carrier != 0 || segs[i].apart || segs[m].carrier != 0 || segs[m].apart ||
				linePlace(command, segs, i) < do || segs[i].end > segs[m].end {
				return k, -1
			}
		}
		return m, min(do, max(segs[k].end, linePlace(command, segs, k)))
	}
	return k, -1
}

// loopWord is the word a command opens with once the reserved words and the
// brace that may stand before a loop's keyword are stepped over (`{ for`,
// `! while`, `time for`, `then for`, `do for`).
func loopWord(tokens []string) string {
	for _, t := range tokens {
		switch t {
		case "{", "!", "time", "-p", "then", "else", "do":
			continue
		}
		return t
	}
	return ""
}
