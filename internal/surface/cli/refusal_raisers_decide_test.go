package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/decide"
	"github.com/intentdriven/abcd/internal/core/decisions"
)

// refusal_raisers_decide_test.go — the probes for the codes of decide and
// ideate (TestRaisedByIsWhatTheVerbsRaise, spc-2610301431108175 step 3).

var _ = registerRaiserProbes("decide", decideRaiserProbes)

// decideRaiserProbes builds a checkout with no shared tier, one with it, one
// with no commit, a shallow clone and a directory outside any checkout, and
// returns the probes of decide and ideate.
func decideRaiserProbes(t *testing.T) []raiserProbe {
	t.Setenv("HOME", t.TempDir())
	tierless := t.TempDir()
	gitInitAt(t, tierless)
	tiered := ideateRepo(t)
	if err := os.MkdirAll(filepath.Join(tiered, filepath.FromSlash(decisions.SharedTierRel), "decisions"), 0o755); err != nil {
		t.Fatal(err)
	}
	unborn := t.TempDir()
	gitInitAt(t, unborn)
	// A shallow clone of a history of two commits holds the tip alone.
	full := t.TempDir()
	gitInitAt(t, full)
	gitCommitAt(t, full, "root")
	gitCommitAt(t, full, "second")
	shallow := filepath.Join(t.TempDir(), "shallow")
	gitCmd(t, filepath.Dir(shallow), "clone", "-q", "--depth", "1", "file://"+full, shallow)
	verdict := filepath.Join(t.TempDir(), "absent.json")
	outside := inDir(t.TempDir())
	// The ADR store accept reads: one record already accepted, one proposed,
	// and one proposed record already carrying a stamp it cannot have.
	adrs := filepath.Join(tiered, filepath.FromSlash(decide.ADRsRelDir))
	if err := os.MkdirAll(adrs, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"0058-a-reading-is-commissioned.md": "---\nid: adr-58\nslug: a-reading-is-commissioned\nstatus: accepted\n---\n\n# ADR-58: A reading is commissioned\n",
		"0057-the-parser-stays.md":          "---\nid: adr-57\nslug: the-parser-stays\nstatus: proposed\n---\n\n# ADR-57: The parser stays\n",
		"0056-a-stamp-ahead-of-time.md":     "---\nid: adr-56\nslug: a-stamp-ahead-of-time\nstatus: proposed\naccepted_by: \"Someone\"\n---\n\n# ADR-56: A stamp ahead of time\n",
	} {
		if err := os.WriteFile(filepath.Join(adrs, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// One decision already marked reviewed, for --reviewed's refusal of a
	// second mark.
	const reviewed = "dcn-2612040000000005"
	if err := os.WriteFile(filepath.Join(tiered, filepath.FromSlash(decisions.RelDir), reviewed+"-a-reviewed-decision.md"),
		[]byte("---\nid: "+reviewed+"\nslug: a-reviewed-decision\ndate: 2026-12-04\nreviewed_by: \"Someone\"\nreviewed_at: 2026-12-04T09:00:00Z\n---\n2026-12-04 — A reviewed decision\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// accept stamps the git author's name, so each of its probes but the
	// nameless one runs under a name of its own.
	named := func(t *testing.T) {
		t.Chdir(tiered)
		t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
	}
	nameless := func(t *testing.T) {
		t.Chdir(tiered)
		t.Setenv("GIT_AUTHOR_NAME", "")
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "absent-gitconfig"))
	}
	return []raiserProbe{
		probe("decide/outside-checkout", "decide", "we keep the parser as it stands").from(outside),
		probe("ideate/outside-checkout", "ideate", "record", "an-idea", "--verdict-json", verdict),
		probe("decide/missing-shared-tier", "decide", "we keep the parser as it stands").from(inDir(tierless)),
		probe("decide/invalid-text", "decide", "!!! ???").from(inDir(tiered)),
		probe("decide/invalid-text", "decide", "--adr", "!!! ???"),
		probe("usage/extra-argument", "decide", "one decision", "and another"),
		probe("usage/unknown-command", "decide", "list"),
		probe("usage/unknown-command", "decide", "acept").from(inDir(tiered)),
		probe("usage/unknown-command", "decide", "acept", "adr-58").from(inDir(tiered)),
		probe("decide/unknown-adr", "decide", "accept", "adr-2601010101010101").apart(named),
		probe("decide/unknown-adr", "decide", "accept", "dcn-2601010101010101").apart(named),
		probe("decide/not-proposed", "decide", "accept", "adr-58").apart(named),
		probe("decide/malformed-adr", "decide", "accept", "adr-56").apart(named),
		probe("decide/no-acceptor", "decide", "accept", "adr-57").apart(nameless),
		probe("usage/missing-argument", "decide", "accept").from(inDir(tiered)),
		probe("decide/unknown-decision", "decide", "--reviewed", "dcn-x").from(inDir(tiered)),
		probe("decide/person-only", "decide", "--reviewed", reviewed).from(inDir(tiered)),
		probe("decide/unknown-decision", "decide", "--reviewed", "dcn-2601010101010101").apart(func(t *testing.T) { named(t); atPersonsTerminal(t, true, true) }),
		probe("decide/already-reviewed", "decide", "--reviewed", reviewed).apart(func(t *testing.T) { named(t); atPersonsTerminal(t, true, true) }),
		probe("decide/no-acceptor", "decide", "--reviewed", reviewed).apart(func(t *testing.T) { nameless(t); atPersonsTerminal(t, true, true) }),
		probe("usage/missing-argument", "ideate", "record", "--verdict-json", verdict),
		probe("usage/flag-conflict", "ideate", "record", "an-idea", "--private", "--public", "--verdict-json", verdict),
		probe("ideate/invalid-verdict", "ideate", "record", "an-idea", "--verdict-json", verdict),
		probe("ideate/missing-root-commit", "ideate", "record", "an-idea", "--verdict-json", verdict).from(inDir(unborn)),
		probe("ideate/shallow-checkout", "ideate", "record", "an-idea", "--verdict-json", verdict).from(inDir(shallow)),
	}
}
