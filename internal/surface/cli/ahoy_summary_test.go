package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labAhoy is a detection holding the ahoy lab's real gaps (Design labs, CLI
// output, ahoy): seven an install closes, the plugin not found, and the
// optional model service; the guard not checked, the binary at the checkout
// tip.
func labAhoy() (ahoyOutput, ahoy.VintageStatus) {
	res := ahoy.DetectionResult{FolderKind: ahoy.ManagedRepo, RootSHA: "488a0aa9", Guard: &ahoy.GuardHealth{}}
	for _, t := range []string{"git author identity is not configured", "git does not run this repository's commit checks in this clone",
		"model-tier routing not accepted on this machine", "private banlist stub absent", ".abcd/.work.local/ missing",
		abcdhome.Display("history/") + " not bootstrapped", "history meta.json missing"} {
		res.Gaps = append(res.Gaps, ahoy.Gap{ID: "x." + t, Title: t, Required: true, Resolvable: true})
	}
	res.Gaps = append(res.Gaps,
		ahoy.Gap{ID: "plugin.root_missing", Title: "abcd's plugin files were not found on this machine", Required: true},
		ahoy.Gap{ID: ahoy.ProviderAdapterGapID, Title: "no OpenAI-compatible provider configured (optional)"},
	)
	vin := ahoy.VintageStatus{Report: vintage.Report{Outcome: vintage.Fresh, Current: "80eab323c28a"}, Source: ahoy.VintageSourceCheckoutTip}
	return ahoyOutput{DetectionResult: res}, vin
}

// ahoyLabLines is the lab's detection drawn: the approved mock.
var ahoyLabLines = []string{
	"",
	"  abcd ahoy",
	"",
	"  ! Guard not checked",
	"",
	"  ✓ 0  commits behind",
	"       the checkout tip",
	"",
	"  ✗ Gaps  9",
	"     ├─ Set up by ahoy install     7",
	"     │  abcd ahoy install",
	"     ├─ Plugin not found           1",
	"     │  reinstall the abcd plugin",
	"     └─ Model service, optional    1",
	"        abcd ahoy connect",
	"",
	"  Run abcd ahoy install",
}

// TestAhoySummaryIsTheMock: the lab's nine gaps are three rows by what clears
// them, each with its command, the install to run; at 40 columns nothing
// needs cutting; painted, the mark is green, the gaps headline yellow.
func TestAhoySummaryIsTheMock(t *testing.T) {
	m := ahoySummary(labAhoy())
	for _, width := range []int{52, 40} {
		got := summary.Render(m, summary.Frame{Width: width, Mode: term.Mono})
		if strings.Join(got, "\n") != strings.Join(ahoyLabLines, "\n") {
			t.Errorf("the ahoy summary at %d:\n--- got\n%s\n--- want\n%s", width, strings.Join(got, "\n"), strings.Join(ahoyLabLines, "\n"))
		}
	}
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[5] != "  \x1b[32m✓\x1b[0m \x1b[1m0\x1b[0m  commits behind" || colour[8] != "  \x1b[33m✗ Gaps\x1b[0m  \x1b[1m9\x1b[0m" {
		t.Errorf("the paint:\n%q\n%q", colour[5], colour[8])
	}
}

// TestAhoySummaryKeepsEveryGap: a gap the table does not name keeps its own
// title in a row of its own, cut to fit, pointing at the gap list; two of a
// kind share a row; nothing is dropped from the count.
func TestAhoySummaryKeepsEveryGap(t *testing.T) {
	out, vin := labAhoy()
	out.Gaps = append(out.Gaps,
		ahoy.Gap{ID: ahoy.HarnessStrayHookGapPrefix + ".a", Title: "a stray hook"},
		ahoy.Gap{ID: ahoy.HarnessStrayHookGapPrefix + ".b", Title: "another stray hook"},
		ahoy.Gap{ID: "some.new_gap", Title: "a gap nobody has named in the summary yet, long", Required: true},
	)
	m := ahoySummary(out, vin)
	total := 0
	var rows []string
	for _, g := range m.Headlines[0].Groups {
		total += g.Count
		rows = append(rows, g.Label+"|"+summary.Count(g.Count)+"|"+g.Sub)
	}
	want := []string{
		"Set up by ahoy install|7|abcd ahoy install",
		"Stray harness hooks|2|abcd ahoy --show gaps",
		"Plugin not found|1|reinstall the abcd plugin",
		"Model service, optional|1|abcd ahoy connect",
		"a gap nobody has named in the summary yet, long|1|abcd ahoy --show gaps",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") || total != len(out.Gaps) || m.Headlines[0].Count != len(out.Gaps) {
		t.Errorf("the rows (total %d of %d):\n%s", total, len(out.Gaps), strings.Join(rows, "\n"))
	}
	for _, l := range summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}) {
		if len([]rune(l)) > 52 {
			t.Errorf("a line wider than 52: %q", l)
		}
	}
}

// TestAhoySummaryStates: a clean install has no gap row and no Run line; a
// stale binary and an unknown one are warnings; an unadopted repository says
// so in the title and names the install.
func TestAhoySummaryStates(t *testing.T) {
	out, vin := labAhoy()
	out.Gaps = nil
	out.Guard = &ahoy.GuardHealth{PluginRootResolved: true, HookInstalled: true, BinaryReachable: true, RegistryLoadable: true}
	got := summary.Render(ahoySummary(out, vin), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{"", "  abcd ahoy", "", "  ✓ 0  commits behind", "       the checkout tip", "", "  ✓ Gaps  0"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("a clean install:\n%s", strings.Join(got, "\n"))
	}
	vin.Report.Outcome = vintage.Stale
	if m := ahoySummary(out, vin); len(m.Warnings) != 1 || m.Warnings[0].Text != "Binary behind the checkout tip" || len(m.Facts) != 0 {
		t.Errorf("a stale binary: %+v", m.Warnings)
	}
	vin.Report.Outcome = vintage.Unknown
	if m := ahoySummary(out, vin); len(m.Warnings) != 1 || m.Warnings[0].Text != "Binary version not compared" {
		t.Errorf("an unknown vintage: %+v", m.Warnings)
	}
	out.FolderKind = ahoy.UnmanagedRepo
	if m := ahoySummary(out, vin); m.Title.Mode != "not adopted" || m.Run.Command != "abcd ahoy install" {
		t.Errorf("an unadopted repository: %+v", m)
	}
}

// TestAhoyDrawsTheSummary is the front door: bare ahoy is the summary (no
// root sha, no banlist reach paragraph), --show banlist carries the reach,
// --list is the whole detection, and the detail flags refuse together, with
// a bad part, or beside --json.
func TestAhoyDrawsTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	repo := lintRepo(t, true)
	t.Chdir(repo)
	text := string(runCLI(t, "ahoy"))
	if !strings.HasPrefix(text, "\n  abcd ahoy") || !strings.Contains(text, "Gaps  ") {
		t.Errorf("bare ahoy is not the summary:\n%s", text)
	}
	for _, absent := range []string{"root sha:", "reach:", "\x1b"} {
		if strings.Contains(text, absent) {
			t.Errorf("the summary carries %q:\n%s", absent, text)
		}
	}
	if shown := string(runCLI(t, "ahoy", "--show", "banlist")); !strings.Contains(shown, "\n  abcd ahoy banlist\n\n") || !strings.Contains(shown, "  reach: ") {
		t.Errorf("--show banlist:\n%s", shown)
	}
	if listed := string(runCLI(t, "ahoy", "--list")); !strings.Contains(listed, "root sha:") || !strings.Contains(listed, "gaps:") {
		t.Errorf("--list is not the whole detection:\n%s", listed)
	}
	for _, args := range [][]string{
		{"ahoy", "--list", "--show", "gaps"},
		{"ahoy", "--show", "bogus-part"},
		{"ahoy", "--show", "gaps", "--json"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 || strings.Contains(msg, "bogus-part") {
			t.Errorf("%v exited %d (want 2, the value not repeated):\n%s", args, code, msg)
		}
	}
}
