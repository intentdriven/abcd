package launch

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The macos-suite row (iss-2612021227080192): the macOS suite's latest verdict
// on the default branch, read by the caller and handed in, refuses the cut on a
// failing test, passes on a green the caller placed on HEAD's line, and only
// warns on everything that is not a verdict on the code.

// macOSRow is the suite's macos-suite row.
func macOSRow(t *testing.T, gates []GateSummary) GateSummary {
	t.Helper()
	for _, g := range gates {
		if g.Name == "macos-suite" {
			return g
		}
	}
	t.Fatalf("no macos-suite row among %+v", gates)
	return GateSummary{}
}

// TestTheMacOSRowPassesRefusesOrWarns holds each kind of reading to what it does
// to the cut: a failure refuses, naming the row; a pass refuses nothing; every
// doubt warns and refuses nothing, even where the repository makes warnings
// strict; no reading on this path, or none to read, is a row that did not run.
func TestTheMacOSRowPassesRefusesOrWarns(t *testing.T) {
	for name, c := range map[string]struct {
		pre            *MacOSSuitePreflight
		status, tier   string
		refuses, warns bool
	}{
		"not measured":   {nil, "not_measured", "", false, false},
		"off":            {&MacOSSuitePreflight{Kind: MacOSOff, Text: "this repository names no scheduled workflow"}, "not_armed", "", false, false},
		"passed":         {&MacOSSuitePreflight{Kind: MacOSPassed, Text: "the macOS suite passed on 0123456789ab (HEAD)"}, "ran", TierHardFail, false, false},
		"failed":         {&MacOSSuitePreflight{Kind: MacOSFailed, Text: "1 of 4 macOS jobs failed on its runner"}, "ran", TierHardFail, true, false},
		"cancelled":      {&MacOSSuitePreflight{Kind: MacOSCancelled, Text: "1 of 4 macOS jobs was cancelled on its runner"}, "ran", TierHardFail, true, false},
		"runner lost":    {&MacOSSuitePreflight{Kind: "runner_lost", Text: "1 of 4 macOS jobs never got a runner"}, "ran", TierWarn, false, true},
		"no macOS job":   {&MacOSSuitePreflight{Kind: "no_macos_jobs", Text: "concluded cancelled with no job on a macOS runner"}, "ran", TierWarn, false, true},
		"asked long ago": {&MacOSSuitePreflight{Kind: "asked_long_ago", Text: "passed; but the forge was asked over six hours ago"}, "ran", TierWarn, false, true},
		"a newer run going": {&MacOSSuitePreflight{Kind: "running", Text: "a newer scheduled ci.yml run is still in progress, so the verdict waits for it"},
			"ran", TierWarn, false, true},
		"unknown": {&MacOSSuitePreflight{Kind: "unknown", Text: "the state of scheduled ci.yml is unknown"}, "ran", TierWarn, false, true},
	} {
		res := runGateSuite(suiteRequest{RepoRoot: t.TempDir(), Dirty: DirtySkip, MergeHold: MergeHoldSkip,
			MacOS: c.pre, Policy: GatePolicy{StrictWarnings: true}})
		row := macOSRow(t, res.Gates)
		if row.Status != c.status || row.Tier != c.tier {
			t.Errorf("%s: row = %+v; want status %q, tier %q", name, row, c.status, c.tier)
		}
		if c.pre != nil && !strings.Contains(row.Detail, c.pre.Text) {
			t.Errorf("%s: the row's detail %q does not carry the reading %q", name, row.Detail, c.pre.Text)
		}
		reason := ""
		if c.pre != nil {
			reason = "macos-suite: " + c.pre.Text
		}
		refused := slices.Contains(res.Refusals, reason)
		if refused != c.refuses {
			t.Errorf("%s: refusals = %q; want the row's refusal %v", name, res.Refusals, c.refuses)
		}
		if c.refuses && !slices.ContainsFunc(res.errs, func(err error) bool { return errors.Is(err, ErrMacOSSuiteFailed) }) {
			t.Errorf("%s: no refusal is ErrMacOSSuiteFailed: %v", name, res.errs)
		}
		if warned := slices.Contains(res.Warnings, reason); warned != c.warns {
			t.Errorf("%s: warnings = %q; want the row's warning %v", name, res.Warnings, c.warns)
		}
		for _, r := range res.Refusals {
			if strings.Contains(r, "macos-suite") && !c.refuses {
				t.Errorf("%s: the row refused under strict warnings: %q", name, r)
			}
		}
	}
}

// TestTheDryRunReportsTheMacOSRefusalAsItReportsTheOthers: the preview carries
// the row and lists its refusal among what a cut would refuse on, and a doubt
// among the warnings.
func TestTheDryRunReportsTheMacOSRefusalAsItReportsTheOthers(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ArtefactRelPath, `{"kind": "plugin"}`)
	writeFile(t, root, ".abcd/config/launch-payload.json", `{"includes": ["commands"]}`)
	writeFile(t, root, "commands/x.md", "# doc\n")

	failed := &MacOSSuitePreflight{Kind: MacOSFailed, Text: "1 of 4 macOS jobs failed on its runner"}
	rep, err := DryRun(DryRunRequest{RepoRoot: root, Version: "1.0.0", MacOSSuite: failed})
	if err != nil {
		t.Fatal(err)
	}
	if row := macOSRow(t, rep.Gates); row.Tier != TierHardFail || len(row.Findings) != 1 {
		t.Errorf("row = %+v", row)
	}
	if !slices.Contains(rep.WouldRefuseOn, "macos-suite: "+failed.Text) {
		t.Errorf("would_refuse_on = %q; want the macOS refusal", rep.WouldRefuseOn)
	}

	doubt := &MacOSSuitePreflight{Kind: "no_recent_run", Text: "no run in the last 48 hours"}
	rep, err = DryRun(DryRunRequest{RepoRoot: root, Version: "1.0.0", MacOSSuite: doubt})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(rep.Warnings, "macos-suite: "+doubt.Text) {
		t.Errorf("warnings = %q; want the macOS doubt", rep.Warnings)
	}
	for _, r := range rep.WouldRefuseOn {
		if strings.Contains(r, "macos-suite") {
			t.Errorf("a doubt is among the refusals: %q", r)
		}
	}
}
