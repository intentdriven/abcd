package guard

import "strings"

// The guard's rules about `gh` read a verb, then the flags after it. A line
// with a flag in front of the verb is refused, in every mode, rather than read
// as gh would read it: writing the command first costs nothing.

// ghFlagsFirstEntryID is the reserved id that refusal speaks under.
const (
	ghFlagsFirstEntryID = "gh-flag-before-verb"
	familyGhFlags       = "gh flags"
)

// ghGroupVerbs are, per command group of gh, the verbs a rule of the guard
// reads. `api` is a command of its own, with its flags after it.
var ghGroupVerbs = map[string][]string{
	"pr":    {"review", "merge", "create", "new", "edit", "comment"},
	"issue": {"create", "new", "edit", "comment"},
	"repo":  {"edit", "sync", "delete"},
	"run":   {"cancel"},
}

// ghAnyGroup stands for a group the line does not fix, which may be any of
// ghGroupVerbs.
const ghAnyGroup = "?"

// ghVerbsOf are the verbs a rule reads under group: none where the guard
// reads no verb of it.
func ghVerbsOf(group string) []string {
	if group != ghAnyGroup {
		return ghGroupVerbs[group]
	}
	var out []string
	for _, verbs := range ghGroupVerbs {
		out = append(out, verbs...)
	}
	return out
}

// ghFlagOrderSignals is the refusal for the segments of one reading. It is
// marked last, so a rule that did read the line says its own words.
func ghFlagOrderSignals(segs []segment) []payloadSignal {
	for _, s := range segs {
		if flagBeforeGhVerb(s) {
			return []payloadSignal{{
				id: ghFlagsFirstEntryID, verdict: VerdictBlock, family: familyGhFlags, last: true,
				reason:    "A flag stands before the verb of this gh command, where the guard's rules do not read it: gh's flags are read after the command.",
				successor: "Write the command first and its flags after it.",
			}}
		}
	}
	return nil
}

// flagBeforeGhVerb reports whether a `gh` command of s holds, before its verb,
// a flag other than the repository, help and version flags, with a verb a rule
// reads after it. A program the line does not fix is not read as gh, whose
// group and verb words are ordinary words of other tools. The walk ends at the
// verb, and at a first word that is no group of ghGroupVerbs.
func flagBeforeGhVerb(s segment) bool {
	for _, a := range sitesNamed(s, "gh") {
		if anyProgram(s.tokens[a.idx]) {
			continue
		}
		group := ""
	words:
		for i := a.idx + 1; i < len(s.tokens); i++ {
			w := fixedLead(s.tokens[i])
			switch {
			case w == "-R" || w == "--repo":
				if w == s.tokens[i] {
					i++
				}
			case w == "-h" || w == "--help" || w == "--version" || strings.HasPrefix(w, "--repo=") || strings.HasPrefix(w, "-R"):
			case strings.HasPrefix(w, "-"):
				if ghVerbFollows(s, i+1, group) {
					return true
				}
				break words
			case canVanish(s, i):
			case group != "":
				break words
			default:
				text, _, ok := forgeWord(s, i)
				switch {
				case !ok:
					group = ghAnyGroup
				case ghVerbsOf(text) != nil:
					group = text
				default:
					break words
				}
			}
		}
	}
	return false
}

// ghVerbFollows reports whether a verb a rule reads stands at from or after: a
// verb of group, or, where no group stood before the flag, `api` or a verb of
// a group named there.
func ghVerbFollows(s segment, from int, group string) bool {
	verbs := ghVerbsOf(group)
	for i := from; i < len(s.tokens); i++ {
		text, _, ok := forgeWord(s, i)
		switch {
		case ok && containsString(verbs, text):
			return true
		case group != "":
		case !ok:
			verbs = append(verbs, ghVerbsOf(ghAnyGroup)...)
		case text == "api":
			return true
		default:
			verbs = append(verbs, ghVerbsOf(text)...)
		}
	}
	return false
}

// whollyUnfixed reports whether a word is nothing but what the line does not
// fix: a variable, or a substitution's output.
func whollyUnfixed(tok string) bool {
	return tok != "" && strings.Trim(tok, unknownText+varText) == ""
}

// canVanish reports whether word i is wholly unfixed and written so that the
// shell may leave no word at all (an unquoted variable or substitution that
// expands to nothing).
func canVanish(s segment, i int) bool {
	return s.canSplit[i] && whollyUnfixed(s.tokens[i])
}
