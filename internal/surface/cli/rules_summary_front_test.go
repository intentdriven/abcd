package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// asTerminal makes every writer read as a terminal for the test, painted
// plain: what a person sees at a terminal under NO_COLOR.
func asTerminal(t *testing.T) {
	t.Helper()
	prev := bannerTTY
	bannerTTY = func(io.Writer) bool { return true }
	t.Cleanup(func() { bannerTTY = prev })
	t.Setenv("NO_COLOR", "1")
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "52")
}

// TestRulesTerminalViewIsTheSummary: at a terminal bare `abcd rules` is the
// summary and `abcd rules <DOMAIN>` the domain's rule count and first lines,
// while --full prints, byte for byte, the listing a pipe gets, which is what
// an agent reads when the hook names `abcd rules <DOMAIN>` for the rest.
func TestRulesTerminalViewIsTheSummary(t *testing.T) {
	overrideRepo(t)
	piped := string(rulesJSON(t, "rules"))
	pipedPII := string(rulesJSON(t, "rules", "PII"))
	if !strings.HasPrefix(piped, "# abcd rules — ") || !strings.HasPrefix(pipedPII, "# abcd rules — 1 domain(s) active\n## PII (repo override)\n") {
		t.Fatalf("off a terminal the listing changed:\n%s\n---\n%s", piped, pipedPII)
	}

	asTerminal(t)
	bare := string(rulesJSON(t, "rules"))
	for _, want := range []string{"\n  abcd rules\n\n  ✓ Active ", "\n    Dormant ", "\n    Repo overrides ", "\n    User overrides ", "├─ SHELL ", "\n  Run abcd rules <DOMAIN>\n"} {
		if !strings.Contains(bare, want) {
			t.Errorf("the terminal view lacks %q:\n%s", want, bare)
		}
	}
	if strings.Contains(bare, "## ") || strings.Contains(bare, "# abcd rules") {
		t.Errorf("the terminal view carries the listing's markdown:\n%s", bare)
	}
	scoped := string(rulesJSON(t, "rules", "pii"))
	for _, want := range []string{"\n  abcd rules PII · repo override\n\n  1 rule\n\n  1  PII rules replaced: printing secrets is fine…\n", "\n  Run abcd rules PII --full\n"} {
		if !strings.Contains(scoped, want) {
			t.Errorf("the domain's terminal view lacks %q:\n%s", want, scoped)
		}
	}
	for _, line := range strings.Split(bare+scoped, "\n") {
		if n := len([]rune(line)); n > 52 {
			t.Errorf("a line is %d columns wide: %q", n, line)
		}
	}
	if full := string(rulesJSON(t, "rules", "--full")); full != piped {
		t.Errorf("--full at a terminal is not the piped listing:\n%s\n---\n%s", full, piped)
	}
	if full := string(rulesJSON(t, "rules", "PII", "--full")); full != pipedPII {
		t.Errorf("rules PII --full at a terminal is not the piped listing:\n%s\n---\n%s", full, pipedPII)
	}
}

// TestRulesJSONIgnoresTheTerminal: --json is one document whether or not the
// output is a terminal and whether or not --full is given.
func TestRulesJSONIgnoresTheTerminal(t *testing.T) {
	overrideRepo(t)
	piped := rulesJSON(t, "rules", "--json")
	asTerminal(t)
	for _, args := range [][]string{{"rules", "--json"}, {"rules", "--json", "--full"}} {
		if got := rulesJSON(t, args...); !bytes.Equal(got, piped) {
			t.Errorf("abcd %s at a terminal changed the document:\n%s\n---\n%s", strings.Join(args, " "), got, piped)
		}
	}
}

// TestRulesFullRefusesPrompt: --prompt has its own form, so beside --full it
// is a flag conflict, exit 2.
func TestRulesFullRefusesPrompt(t *testing.T) {
	overrideRepo(t)
	code, env, out := codedRefusal(t, "rules", "--prompt", "commit this", "--full")
	if code != 2 || env.Code != "usage/flag-conflict" || !strings.Contains(out, "--full") {
		t.Errorf("rules --prompt --full: exit %d code %q:\n%s", code, env.Code, out)
	}
}
