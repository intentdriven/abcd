package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
)

// A flag a command page names only in its argument-hint front matter is
// documented for the sub-verb whose alternative there carries it
// (iss-2610121431244546): capture.md gives `resolve`'s --commit in the hint
// and in prose, never in a fenced synopsis, so a release copy that predates
// the flag printed the plain unknown-flag error and withheld the stale-copy
// note. The hint is split on its top-level ` | ` alone: a `|` inside `<...>`
// or `[...]` is a choice of value, not another alternative. Another sub-verb's
// alternative is no evidence, and inline-backtick prose stays none
// (iss-2610120921497084).
func TestFlagInTheArgumentHintIsDocumentedForItsSubverb(t *testing.T) {
	root := stalePluginRoot(t)
	setExecutable(t, filepath.Join(t.TempDir(), "abcd"))
	prev := core.Version
	core.Version = "v1.2.3"
	t.Cleanup(func() { core.Version = prev })
	writeCommandPage(t, root, "capture", "---\nname: capture\n"+
		`argument-hint: "[<text> --remedy <fix>] | list --open|--resolved | `+
		`resolve <iss-N> <note> --impact <additive|breaking|fix> [--grounds \"<token>: <text>\"] [--frob-commit <sha>] | `+
		`wontfix <iss-N> <reason> [--frob-dupes <iss-N|itd-N,...>]"`+"\n---\n\n"+
		"# `/abcd:capture`\n\n"+
		"```bash\n\"${CLAUDE_PLUGIN_ROOT}/abcd\" capture resolve <iss-N> <note> --impact <impact> --json\n```\n\n"+
		"Pass `--frob-prose` to resolve, as prose says and no synopsis or hint does.\n")

	t.Run("the typed sub-verb's alternative names it", func(t *testing.T) {
		_, _, stderr := runMain(t, "capture", "resolve", "iss-1", "note", "--frob-commit", "abc")
		want := "abcd: this binary predates the `--frob-commit` flag of `abcd capture resolve` the plugin surface it was provisioned from documents — this PATH copy is stale; run `abcd update`\n"
		if !strings.HasSuffix(stderr, want) {
			t.Fatalf("stderr =\n%q\nwant suffix\n%q", stderr, want)
		}
	})

	t.Run("another sub-verb's alternative, or prose, does not", func(t *testing.T) {
		for _, args := range [][]string{
			{"capture", "resolve", "iss-1", "note", "--frob-dupes", "iss-2"},
			{"capture", "resolve", "iss-1", "note", "--frob-prose"},
		} {
			_, _, stderr := runMain(t, args...)
			if want := "abcd: unknown flag: " + flagIn(args) + "\n"; stderr != want {
				t.Errorf("%v: stderr =\n%q\nwant\n%q", args, stderr, want)
			}
		}
	})
}

// hintCarriesFlag reads the alternative the typed sub-verb opens, and a
// hint wrapped whole in one bracket pair is read inside it.
func TestHintCarriesFlagReadsTheTypedAlternative(t *testing.T) {
	for _, tc := range []struct {
		hint string
		skew usageSkew
		want bool
	}{
		{"resolve <iss-N> [--commit <sha>] | wontfix <iss-N>", usageSkew{known: []string{"capture", "resolve"}, flag: "--commit"}, true},
		{"resolve <iss-N> | wontfix <iss-N> [--commit <sha>]", usageSkew{known: []string{"capture", "resolve"}, flag: "--commit"}, false},
		// A `|` inside brackets keeps the alternative whole.
		{"resolve <a|b> [--commit <sha>] | wontfix", usageSkew{known: []string{"capture", "resolve"}, flag: "--commit"}, true},
		// A command with no sub-verb reads the whole hint.
		{"[--run <id> | --session <id> | --all]", usageSkew{known: []string{"agents"}, flag: "--all"}, true},
		// A command with sub-verbs reads only the alternatives that open none.
		{"[<text> --remedy <fix>] | list --all", usageSkew{known: []string{"capture"}, flag: "--all", subVerbs: true}, false},
		{"[<text> --remedy <fix>] | list --all", usageSkew{known: []string{"capture"}, flag: "--remedy", subVerbs: true}, true},
		// A deeper sub-verb's alternative is not its parent's.
		{"outage record --what <t> | outage [--json]", usageSkew{known: []string{"implement", "outage"}, flag: "--what", subVerbs: true}, false},
		{"outage record --what <t> | outage [--json]", usageSkew{known: []string{"implement", "outage", "record"}, flag: "--what"}, true},
		// The flag is matched word by word.
		{"resolve [--commits <sha>]", usageSkew{known: []string{"capture", "resolve"}, flag: "--commit"}, false},
	} {
		page := "---\nargument-hint: \"" + tc.hint + "\"\n---\n\n# page\n"
		if got := hintCarriesFlag(page, tc.skew); got != tc.want {
			t.Errorf("hintCarriesFlag(%q, %+v) = %v; want %v", tc.hint, tc.skew, got, tc.want)
		}
	}
}
