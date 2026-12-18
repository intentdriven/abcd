package surface

import "sort"

// phrases.go — the help phrase field of the surface manifest
// (iss-2612071542595793). `abcd --help` lists each of the person's verbs with
// a short phrase rather than its sentence, so the listing keeps to the CLI
// output style's 52 columns: the verb's name, two spaces, and a phrase of at
// most PhraseCap columns. The phrase is the listing's alone. The sentence in
// sentences.go stays the one source of everything else a reader meets: the
// verb's own --help, `abcd --help --agent`, the plugin page's description and
// the snapshot.
//
// cobra's `help` and `completion` carry a phrase too, because the person's
// set-up group lists them, though the manifest carries no sentence for them.
var phrases = map[string]string{
	"abcd ahoy":       "Install state and its gaps",
	"abcd completion": "Shell completion script",
	"abcd dashboard":  "Where the dashboard runs",
	"abcd help":       "Help for any verb",
	"abcd needs":      "Tools this repository needs",
	"abcd session":    "Live brief sessions",
	"abcd start":      "Work on abcd in its own login",
	"abcd sweep":      "Clear what is left lying around",
	"abcd update":     "Swap in a verified release",

	"abcd agents":   "Agents started this session",
	"abcd build":    "Take a ready intent to delivered",
	"abcd capture":  "File an issue",
	"abcd decide":   "Record a decision",
	"abcd ideate":   "Judge an idea",
	"abcd intent":   "File a draft intent",
	"abcd land":     "Push a branch and queue its PR",
	"abcd landings": "How each change landed",
	"abcd library":  "The sources corpus and memory",
	"abcd status":   "What everyone else is doing",

	"abcd experiment": "Compare models on your own work",
	"abcd lab":        "This repository's labs",
	"abcd reading":    "The cold-reading state",

	"abcd disembark": "Pack a repository into a lifeboat",
	"abcd embark":    "Unpack a lifeboat into a repository",

	"abcd embargo": "Keep advisories off the ledger",
	"abcd launch":  "Preview the release cut",
}

// PhraseCap is the most characters a help phrase may run to: 52 columns less the
// four of the listing's indent, the ten of its longest name and the two
// between name and phrase.
const PhraseCap = 36

// PhraseFor returns the help phrase the manifest declares for the command at
// path ("abcd capture"), and whether it declares one.
func PhraseFor(path string) (string, bool) {
	p, ok := phrases[path]
	return p, ok
}

// PhrasePathsForTest returns every command path the manifest declares a
// phrase for, sorted: the cross-package seam the front door's phrase test
// reads.
func PhrasePathsForTest() []string {
	out := make([]string, 0, len(phrases))
	for p := range phrases {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
