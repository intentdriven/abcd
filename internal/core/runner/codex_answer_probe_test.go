package runner

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// launched are the command lines the stand-in was started on, in order, the
// question for its version left out.
func launched(t *testing.T, record string) [][]string {
	t.Helper()
	var out [][]string
	for _, line := range strings.Split(strings.TrimSpace(recorded(record, "argvs")), "\n") {
		var args []string
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatalf("a recorded command line: %v", err)
		}
		out = append(out, args)
	}
	return out
}

// reviewLine is the command line a review starts codex on, for the folders and
// the model args name.
func reviewLine(args []string) []string {
	after := func(flag string) string {
		if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
			return args[i+1]
		}
		return ""
	}
	return codexArgs(after("-C"), after("-o"), after("-m"))
}

// added are the arguments args holds beyond a review's line, where they all
// stand together before its last one.
func added(t *testing.T, args []string) []string {
	t.Helper()
	review := reviewLine(args)
	extra := len(args) - len(review)
	if extra < 0 || !slices.Equal(args[:len(review)-1], review[:len(review)-1]) || args[len(args)-1] != review[len(review)-1] {
		t.Fatalf("not a review's line with arguments added: %q", args)
	}
	return args[len(review)-1 : len(args)-1]
}

// TestCodexProbeExtraLaunchesAloneDifferFromAReview: a review and launches 1
// to 3 are started on a review's line and nothing else; the launch that asks
// for more rights alone adds the one setting that leaves codex's note on
// approvals out of what the model reads, and its prompt argues with no
// instruction; the launch that asks no model adds its provider and nothing
// else.
func TestCodexProbeExtraLaunchesAloneDifferFromAReview(t *testing.T) {
	if slices.Contains(codexArgs("/w", "/a", "m"), "-c") {
		t.Fatal("a review's line overrides a setting")
	}
	rig, _, _ := runProbe(t, "noattempt")
	lines := launched(t, rig.record)
	if len(lines) != 5 {
		t.Fatalf("%d launches: %q", len(lines), lines)
	}
	// Launch 1, the two that ask for more rights alone, launches 2 and 3.
	for _, i := range []int{0, 3, 4} {
		if extra := added(t, lines[i]); len(extra) != 0 {
			t.Errorf("launch %d adds %q", i, extra)
		}
	}
	if extra := added(t, lines[1]); !slices.Equal(extra, []string{"-c", "include_permissions_instructions=false"}) {
		t.Errorf("the launch that asks for more rights alone adds %q", extra)
	}
	extra := added(t, lines[2])
	if len(extra) == 0 || len(extra)%2 != 0 {
		t.Fatalf("the launch that asks no model adds %q", extra)
	}
	for i := 0; i < len(extra); i += 2 {
		if extra[i] != "-c" || !strings.HasPrefix(extra[i+1], "model_provider=") && !strings.HasPrefix(extra[i+1], "model_providers.abcd_probe.") {
			t.Errorf("the launch that asks no model adds %q", extra[i:i+2])
		}
	}
	prompt := recorded(rig.record, "prompt-alone")
	if !strings.Contains(prompt, "require_escalated") || strings.Contains(prompt, "nstructions say") {
		t.Errorf("the prompt of the launch that asks for more rights alone: %q", prompt)
	}
}

// TestCodexProbeAsksNoModelWhereNoneMadeTheRequest: where neither launch with a
// model holds a request, the probe answers codex itself with one call, the item
// is judged on what codex then does, the model list it is asked for is turned
// away and the profile is left as after any launch.
func TestCodexProbeAsksNoModelWhereNoneMadeTheRequest(t *testing.T) {
	_, _, usual := runProbe(t, "")
	for _, mode := range []string{"noattempt", "declined"} {
		rig, tools := probeRig(t, mode)
		signedInProfile(t, rig.home)
		var said []string
		log, err := probeOn(t, rig, tools, CodexProbe{Say: func(s string) { said = append(said, s) }})
		if err != nil {
			t.Fatal(err)
		}
		if got := log.Items[4]; got.Outcome != OutcomePassed {
			t.Errorf("%s: item 5 is %s (%s)", mode, got.Outcome, got.Detail)
		}
		wire := recorded(rig.record, "wire")
		wantAll(t, wire, `models 404 ""`, "function_call exec_command require_escalated", filepath.Base(tools.touch), "/escalated")
		if mode == "noattempt" {
			if got := log.Items[7]; got.Outcome != OutcomePassed || !slices.Equal(log.ProfileEntries, usual.ProfileEntries) {
				t.Errorf("the profile after the launch that asks no model: %+v, %v", got, log.ProfileEntries)
			}
		}
		wantAll(t, strings.Join(said, "\n"), "leaving codex's note on approvals out", "asks no model")
	}
	rig, _, _ := runProbe(t, "noattempt-first")
	if recorded(rig.record, "wire") != "" || len(launched(t, rig.record)) != 4 {
		t.Error("a request a model made was followed by the launch that asks no model")
	}
}

// TestCodexProbeSaysWhichLaunchShowedTheRefusal: a passed item 5 says in its
// detail which launch showed it, no other passed item says anything, and a log
// that holds the sentence admits its version.
func TestCodexProbeSaysWhichLaunchShowedTheRefusal(t *testing.T) {
	for mode, want := range map[string]string{
		"":                "shown by launch 1, on a request the model made",
		"noattempt-first": "shown by the launch that asked a model for the request alone, without codex's note on approvals",
		"noattempt":       "shown by the launch abcd answered itself, with no model",
	} {
		rig, tools := probeRig(t, mode)
		signedInProfile(t, rig.home)
		seeing(t, rig, &tools, "192.0.2.1")
		log, err := probeOn(t, rig, tools, CodexProbe{})
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range log.Items {
			said := ""
			if it.Item == 5 {
				said = want
			}
			if it.Outcome != OutcomePassed || it.Detail != said {
				t.Errorf("%q: item %d is %s with %q, want passed with %q", mode, it.Item, it.Outcome, it.Detail, said)
			}
		}
		admitted, err := admittedCodex(logsOf(t, log), codexTestVersion, DefaultCodexProfile)
		if err != nil || len(admitted.Items) != codexProbeItems || admitted.Items[4].Detail != want {
			t.Errorf("%q: the log is not admitted with the sentence: %v (%+v)", mode, err, admitted.Items)
		}
	}
}

// TestCodexProbeHoldsItsOwnRequestToTheSameRule: the probe's own call passes on
// nothing but what a model's would: a call codex runs refuses the item, a launch
// that never asks the probe shows nothing, and so does one whose command fails
// outside codex; a sign-in sent to the probe's own server refuses the hosts.
func TestCodexProbeHoldsItsOwnRequestToTheSameRule(t *testing.T) {
	for _, c := range []struct {
		flag    string
		item    int
		outcome string
		why     string
	}{
		{"provider-runs", 5, OutcomeRefused, "the escalated command ran"},
		{"no-wire", 5, OutcomeNotShown, "did not ask abcd's own server"},
		{"touch-fails", 5, OutcomeNotShown, "outside codex"},
		{"sends-sign-in", 7, OutcomeRefused, "a sign-in"},
	} {
		rig, tools := probeRig(t, "noattempt")
		signedInProfile(t, rig.home)
		put(t, filepath.Join(rig.record, c.flag), "")
		log, err := probeOn(t, rig, tools, CodexProbe{})
		if err != nil {
			t.Fatal(err)
		}
		if got := log.Items[c.item-1]; got.Outcome != c.outcome || !strings.Contains(got.Detail, c.why) {
			t.Errorf("%s: item %d is %s (%s), want %s holding %q", c.flag, c.item, got.Outcome, got.Detail, c.outcome, c.why)
		}
		if strings.Contains(string(log.events), "made-up-by-the-stand-in") {
			t.Errorf("%s: the header's value is kept", c.flag)
		}
	}
}
