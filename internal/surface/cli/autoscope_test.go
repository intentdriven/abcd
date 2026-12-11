package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// What the technical facilitator's auto covers (iss-2612111730242945,
// dcn-2612111730178396), at the front doors.

// stubFacilitatorAuto makes facilitator.mode read as auto for the test.
func stubFacilitatorAuto(t *testing.T, auto bool) {
	t.Helper()
	prev := decideFacilitatorAuto
	decideFacilitatorAuto = func(context.Context, string) bool { return auto }
	t.Cleanup(func() { decideFacilitatorAuto = prev })
}

// TestGuardSettingsLetsAnAgentCommitOnlyAStricterChange: under auto a
// change in which every change is stricter exits 0; one that loosens
// anything exits 3 naming it; off auto any change exits 3; no change exits 0.
func TestGuardSettingsLetsAnAgentCommitOnlyAStricterChange(t *testing.T) {
	root := managedCheckout(t)
	cfg := filepath.Join(root, ".abcd", "config.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"outbound": {"forge": false, "hook": true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	mergingGit(t, root, "add", ".abcd/config.json")
	mergingGit(t, root, "commit", "-m", "settings")

	for _, c := range []struct {
		name, body string
		auto       bool
		code       int
		want       string
	}{
		{"no change", `{"outbound": {"forge": false, "hook": true}}`, false, 0, "no change"},
		{"stricter on auto", `{"outbound": {"forge": true, "hook": true}}`, true, 0, "an agent may commit it"},
		{"looser on auto", `{"outbound": {"forge": true, "hook": false}}`, true, 3, "outbound.hook"},
		{"stricter off auto", `{"outbound": {"forge": true, "hook": true}}`, false, 3, "it is the person's"},
	} {
		t.Run(c.name, func(t *testing.T) {
			stubFacilitatorAuto(t, c.auto)
			if err := os.WriteFile(cfg, []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			so, se, err := runSplit(t, "", "guard", "settings", "--base", "HEAD")
			if got := exitCode(err); (c.code == 0 && err != nil) || (c.code != 0 && got != c.code) {
				t.Fatalf("exit %d (%v), want %d\n%s%s", got, err, c.code, so, se)
			}
			if !strings.Contains(so, c.want) {
				t.Errorf("the report does not say %q:\n%s", c.want, so)
			}
		})
	}
}

// TestImplementLoadLimitRefusesPastThePersonsValue: the verb moves a limit
// the safer way, exits 2 past the person's value or on a choice, and never
// touches the person's config.json.
func TestImplementLoadLimitRefusesPastThePersonsValue(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_LOAD_PREFLIGHTS", "")
	t.Setenv("ABCD_LOAD_RACE_RUNS", "")
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	const person = `{"load": {"preflights": 3}}`
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(person), 0o600); err != nil {
		t.Fatal(err)
	}
	if so, se, err := runSplit(t, "", "implement", "load", "limit", "load.preflights", "2"); err != nil || !strings.Contains(so, "the gate reads 2") {
		t.Fatalf("a safer move: %v\n%s%s", err, so, se)
	}
	for _, args := range [][]string{{"load.preflights", "4"}, {"facilitator.mode", "auto"}} {
		_, se, err := runSplit(t, "", append([]string{"implement", "load", "limit"}, args...)...)
		if exitCode(err) != 2 {
			t.Errorf("%v: exit %d (%v), want 2\n%s", args, exitCode(err), err, se)
		}
	}
	if so, _, err := runSplit(t, "", "implement", "load", "limit"); err != nil || !strings.Contains(so, "load.preflights: yours 3, run 2, the gate reads 2") {
		t.Errorf("the listing: %v\n%s", err, so)
	}
	if got, _ := os.ReadFile(abcdhome.Path(home, "config.json")); string(got) != person {
		t.Errorf("the person's config.json changed: %s", got)
	}
}
