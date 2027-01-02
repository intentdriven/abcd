package ahoy

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/statusline"
)

// A status line a person said yes to, and that setup then could not wire, is a
// step left for them, as a failed download is (iss-2612301119044112).

// statusLineSteps is the steps of res's report, read back from its JSON, that
// are about the status line.
func statusLineSteps(t *testing.T, res InstallResult) []ReportStep {
	t.Helper()
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Report struct {
			NeedsYou []ReportStep `json:"needs_you"`
		} `json:"report"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(doc.Report.NeedsYou, func(s ReportStep) bool {
		return !strings.Contains(s.Step, "status line")
	})
}

func TestAStatusLineSaidYesToAndNotWiredIsAStepLeft(t *testing.T) {
	type start struct {
		home, settings string
		p              *scriptedPrompter
	}
	for name, spoil := range map[string]func(t *testing.T, s start){
		"the line changed while the questions were open": func(t *testing.T, s start) {
			s.p.onPrompt = func(key string) {
				if key != elementPromptPrefix+string(statusline.KeyModel) {
					return
				}
				other := harnessSettingsWith(`{"type": "command", "command": "sh /tmp/theirs.sh"}`)
				if err := os.WriteFile(s.settings, []byte(other), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		},
		"no copy of the settings can be kept": func(t *testing.T, s start) {
			if err := os.WriteFile(abcdhome.Path(s.home, "backups"), []byte("a file"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"abcd's own setting cannot be written": func(t *testing.T, s start) {
			if err := os.MkdirAll(abcdhome.Path(s.home, "backups"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(abcdhome.Path(s.home), 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(abcdhome.Path(s.home), 0o700) })
		},
		"the settings do not read back": func(t *testing.T, _ start) {
			swapHarnessWrite(t, "{")
		},
	} {
		t.Run(name, func(t *testing.T) {
			home, _ := setupHermetic(t)
			settings := harnessFixture(t, harnessSettingsWith(""))
			repo := installedRepo(t)
			p := offerPrompter(true, nil)
			spoil(t, start{home: home, settings: settings, p: p})
			res, err := Install(repo, planOpts(), p)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(p.asked, isStatusLineOfferQuestion) {
				t.Fatalf("the status line was not offered: %q (notes %q)", p.asked, res.Notes)
			}
			if slices.Contains(res.writeKinds, writeStatusLine) {
				t.Fatalf("the fixture did not stop the wiring: writes %v", res.Writes)
			}
			steps := statusLineSteps(t, res)
			if len(steps) != 1 || !strings.Contains(steps[0].Why, "you said yes") || strings.Contains(steps[0].Why, home) {
				t.Errorf("steps about the status line = %+v, want one saying what stopped it (notes %q)", steps, res.Notes)
			}
			if res.Status != "partial" {
				t.Errorf("status %q, want partial", res.Status)
			}
		})
	}
}

// TestADeclinedStatusLineLeavesNoStep: a line left alone because nobody said
// yes is not a step.
func TestADeclinedStatusLineLeavesNoStep(t *testing.T) {
	setupHermetic(t)
	harnessFixture(t, harnessSettingsWith(""))
	repo := installedRepo(t)
	p := offerPrompter(false, nil)
	res, err := Install(repo, planOpts(), p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(p.asked, isStatusLineOfferQuestion) {
		t.Fatalf("the status line was not offered: %q", p.asked)
	}
	if steps := statusLineSteps(t, res); len(steps) != 0 || res.Status != "clean" {
		t.Errorf("a declined status line left %+v with status %q", steps, res.Status)
	}
}
