package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// keepPlan writes a planned intent whose second criterion and decisions log
// cite dcn, and its open spec, into root.
func keepPlan(t *testing.T, root, dcn string) {
	t.Helper()
	for rel, body := range map[string]string{
		".abcd/development/intents/planned/itd-10-alpha.md": "---\nid: itd-10\nslug: alpha\nspec_id: spc-1\nkind: standalone\nimpact: fix\n---\n# alpha\n\n" +
			"## Acceptance Criteria\n\n- ok\n- **Given** a runner, **when** it reaches any provider, **then** it runs (" + dcn + ").\n\n" +
			"## Decisions\n\n- " + dcn + ": the refusal is lifted.\n",
		".abcd/development/specs/open/spc-1-alpha.md": "---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n",
	} {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestDecideReviewedKeep is iss-2612162232239900: at the person's terminal,
// --keep with the id typed back stamps the decision reviewed with the verdict
// kept, and the answer ends naming the earlier rule kept, the plan that relied
// on it and where, and the readiness command; the record's view, the rows and
// the bare summary show the verdict; and the plan's readiness is withheld.
func TestDecideReviewedKeep(t *testing.T) {
	root := gapRepo(t)
	d := decideJSON(t, "Lift the refusal of a runner route", "--door", "one-way")
	keepPlan(t, root, d.ID)
	t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
	atPersonsTerminal(t, true, true)

	code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--keep")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"Keep the earlier rule", "Earlier rule kept", "itd-10 plan needs rework", "criterion 2, ## Decisions relied on it", "no build starts", "abcd intent ready itd-10"} {
		if !strings.Contains(out, want) {
			t.Errorf("the keep answer does not say %q:\n%s", want, out)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Path)))
	if err != nil || !strings.Contains(string(raw), "\nverdict: kept\n") || !strings.Contains(string(raw), "\nreviewed_by: \"Ada Example\"\n") {
		t.Fatalf("the mark is not the reviewer and the verdict kept (%v):\n%s", err, raw)
	}

	var listed []map[string]any
	if err := json.Unmarshal(runCLI(t, "decide", "--json"), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0]["verdict"] != "kept" {
		t.Errorf("the listing does not carry the verdict: %+v", listed)
	}
	if rows := string(runCLI(t, "decide", "--list")); !strings.Contains(rows, "[kept]") {
		t.Errorf("the rows do not show the verdict:\n%s", rows)
	}
	if bare := string(runCLI(t, "decide")); !strings.Contains(bare, "1 decision kept") || !strings.Contains(bare, "newest · kept") {
		t.Errorf("the bare summary does not show the verdict:\n%s", bare)
	}
	var desc map[string]any
	if err := json.Unmarshal(runCLI(t, d.ID, "--json"), &desc); err != nil {
		t.Fatal(err)
	}
	if desc["status"] != "kept" {
		t.Errorf("abcd %s does not show it kept: %v", d.ID, desc)
	}

	var ready struct {
		Ready  bool `json:"ready"`
		Checks []struct {
			Name   string `json:"name"`
			OK     bool   `json:"ok"`
			Detail string `json:"detail"`
		} `json:"checks"`
	}
	readyOut, _, _ := runCLIPipedStdinSplit(t, "", "intent", "ready", "itd-10", "--json")
	if err := json.Unmarshal(readyOut, &ready); err != nil {
		t.Fatalf("intent ready --json: %v\n%s", err, readyOut)
	}
	found := false
	for _, c := range ready.Checks {
		if c.Name == "kept_decisions" {
			found = true
			if c.OK || !strings.Contains(c.Detail, d.ID) || !strings.Contains(c.Detail, "criterion 2") {
				t.Errorf("kept_decisions = %+v, want a failure naming %s and criterion 2", c, d.ID)
			}
		}
	}
	if !found || ready.Ready {
		t.Errorf("intent ready did not withhold the plan on kept_decisions: %+v", ready)
	}
}

// TestDecideKeepIsAPersonsAct: the keep answer is refused, with nothing
// written, on each check that refuses the accept, and --keep without
// --reviewed is a usage refusal.
func TestDecideKeepIsAPersonsAct(t *testing.T) {
	cases := []struct {
		name          string
		inTTY, outTTY bool
		marker        bool
		stageVar      string
		typed         string
	}{
		{name: "a host session marker set", inTTY: true, outTTY: true, marker: true},
		{name: "a run's stage set", inTTY: true, outTTY: true, stageVar: runner.StageWritesEnv},
		{name: "standard input not a terminal", outTTY: true},
		{name: "standard output not a terminal", inTTY: true},
		{name: "the id typed wrong", inTTY: true, outTTY: true, typed: "dcn-2601010101010101\n"},
		{name: "input ended", inTTY: true, outTTY: true, typed: "-"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := gapRepo(t)
			d := decideJSON(t, "Lift the refusal of a runner route")
			t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
			atPersonsTerminal(t, c.inTTY, c.outTTY)
			if c.marker {
				t.Setenv("CLAUDECODE", "1")
			}
			if c.stageVar != "" {
				t.Setenv(c.stageVar, t.TempDir())
			}
			typed := d.ID + "\n"
			switch c.typed {
			case "":
			case "-":
				typed = ""
			default:
				typed = c.typed
			}
			before := folderState(t, root)
			code, out, errOut := reviewRun(t, typed, "decide", "--reviewed", d.ID, "--keep", "--json")
			if code != 2 || !strings.Contains(out, "decide/person-only") {
				t.Fatalf("exit %d, want 2 and decide/person-only:\n%s%s", code, out, errOut)
			}
			if !sameFolder(before, folderState(t, root)) {
				t.Error("a refused keep wrote to the folder")
			}
		})
	}
	t.Run("--keep without --reviewed", func(t *testing.T) {
		root := gapRepo(t)
		decideJSON(t, "Lift the refusal of a runner route")
		atPersonsTerminal(t, true, true)
		before := folderState(t, root)
		code, out, errOut := reviewRun(t, "", "decide", "--keep", "--json")
		if code != 2 || !strings.Contains(out, "usage/flag-conflict") {
			t.Fatalf("exit %d, want 2 and usage/flag-conflict:\n%s%s", code, out, errOut)
		}
		if !sameFolder(before, folderState(t, root)) {
			t.Error("a refused --keep wrote to the folder")
		}
	})
}
