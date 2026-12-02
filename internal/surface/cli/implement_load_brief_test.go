package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement"
)

// TestTheLoadCheckProseSaysWhatItRefusesAndWhenItWaits: the page's and the
// brief's load sections say the check never waits only without the wait flag
// or the race gate's, and no longer that it never refuses: each names every
// refusal at exit 2 there (a missing or unknown site, a timeout, the narrow
// mark and a command after `--`) and neither says "only" of a shorter list
// (iss-2610252211480171).
func TestTheLoadCheckProseSaysWhatItRefusesAndWhenItWaits(t *testing.T) {
	for _, tc := range []struct{ rel, heading, want string }{
		{"commands/implement.md", "\n## Check the machine's load\n",
			"Without `--wait` or `--race-gate` it never waits and never stops anything, and it refuses at exit 2, checking nothing, a missing or unknown `--site`, a `--timeout`, `--narrow` or a command after `--`"},
		{".abcd/development/brief/04-surfaces/27-implement.md", "\n## The load check\n",
			"Without its wait flag or the race gate's own flag the check needs its site flag"},
		{".abcd/development/brief/04-surfaces/27-implement.md", "\n## The load check\n",
			"it exits 2 having checked nothing, as it does given a timeout, the narrow flag or a command to run"},
	} {
		raw, err := os.ReadFile(filepath.Join(testRepoRoot(), filepath.FromSlash(tc.rel)))
		if err != nil {
			t.Fatal(err)
		}
		_, section, found := strings.Cut(string(raw), tc.heading)
		if !found {
			t.Fatalf("%s has no load section", tc.rel)
		}
		if i := strings.Index(section, "\n## "); i >= 0 {
			section = section[:i]
		}
		prose := strings.Join(strings.Fields(section), " ")
		if !strings.Contains(prose, tc.want) {
			t.Errorf("%s: the load section lacks %q", tc.rel, tc.want)
		}
		for _, stale := range []string{"never refuses, never waits", "never refuses, waits", "only a missing or unknown"} {
			if strings.Contains(prose, stale) {
				t.Errorf("%s: the load section still says %q", tc.rel, stale)
			}
		}
	}
}

// The brief's load section says what the bare check cannot run without: the
// --site flag, and each value it takes (iss-2611040555309558). Without one of
// them the check exits 2, so "exits 0 on every status" alone reads as if a bare
// `abcd implement load` answered. The prose names the flag in words, as it does
// the wait flag, and the generated appendix spells it:
// TestSurfaceChapterProseStatesNoShape keeps a flag's spelling out of the prose.
func TestTheBriefsLoadSectionNamesSiteAndItsValues(t *testing.T) {
	rel := ".abcd/development/brief/04-surfaces/27-implement.md"
	raw, err := os.ReadFile(filepath.Join(testRepoRoot(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "\n## The load check\n")
	if !found {
		t.Fatalf("%s has no load section", rel)
	}
	if i := strings.Index(section, "\n## "); i >= 0 {
		section = section[:i]
	}
	if !strings.Contains(strings.Join(strings.Fields(section), " "), "the check needs its site flag") {
		t.Errorf("%s: the load section never says the check without a wait flag needs its site flag", rel)
	}
	_, entry, found := strings.Cut(string(raw), "\n### `abcd implement load`\n")
	if i := strings.Index(entry, "\n### "); i >= 0 {
		entry = entry[:i]
	}
	if !found || !strings.Contains(entry, "| `--site` |") {
		t.Errorf("%s: the appendix entry for the load check does not spell the site flag `--site`", rel)
	}
	for _, site := range implement.LoadSites() {
		if !strings.Contains(section, "`"+site+"`") {
			t.Errorf("%s: the load section does not name the --site value `%s`", rel, site)
		}
	}
}
