package matrix

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
)

// withRepeats is goodDeclaration with its repeats replaced.
func withRepeats(repeats string) []byte {
	return []byte(strings.Replace(goodDeclaration, `"repeats": {"pilot": 3, "max": 20}`, `"repeats": `+repeats, 1))
}

// One or two copies a cell are a quick look and are declared as one; a pilot
// is three to five, as it was, and a quick look is never sized or ranked.
func TestOneOrTwoTriesAreRefusedUnlessDeclaredAQuickLook(t *testing.T) {
	for _, repeats := range []string{`{"pilot": 1, "max": 1, "quick_look": true}`, `{"pilot": 2, "max": 2, "quick_look": true}`, `{"pilot": 3, "max": 3}`, `{"pilot": 5, "max": 5}`} {
		if _, err := parseDeclaration(withRepeats(repeats)); err != nil {
			t.Errorf("repeats %s = %v; want it accepted", repeats, err)
		}
	}
	for repeats, want := range map[string]string{
		`{"pilot": 2, "max": 2}`:                                             "quick_look",
		`{"pilot": 1, "max": 20}`:                                            "repeats.pilot is 1",
		`{"pilot": 0, "max": 0, "quick_look": true}`:                         "repeats.pilot is 0",
		`{"pilot": 3, "max": 3, "quick_look": true}`:                         "quick look",
		`{"pilot": 2, "max": 5, "quick_look": true}`:                         "repeats.max is 5",
		`{"pilot": 2, "max": 2, "quick_look": true, "min_difference": 0.3}`:  "min_difference",
		`{"pilot": 6, "max": 6}`:                                             "repeats.pilot is 6",
		`{"pilot": 3, "max": 3, "quick_look": true, "min_difference": 0.25}`: "quick look",
	} {
		if _, err := parseDeclaration(withRepeats(repeats)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("repeats %s = %v; want a refusal naming %q", repeats, err, want)
		}
	}
}

// withExperiment is goodDeclaration carrying an experiment block.
func withExperiment(block string) []byte {
	return []byte(strings.Replace(goodDeclaration, `"concurrency": 2,`, `"concurrency": 2, "experiment": `+block+`,`, 1))
}

func TestADeclarationCarriesWhatAnExperimentAsked(t *testing.T) {
	d, err := parseDeclaration(withExperiment(`{"limit_minutes": 90, "metrics": ["gpu_use", "swap"], "levels": {"or-cheap": "on", "local-rev": "high"}}`))
	if err != nil {
		t.Fatal(err)
	}
	e := d.Experiment
	if e == nil || e.LimitMinutes != 90 || !slices.Equal(e.Metrics, []Metric{MetricGPUUse, MetricSwap}) ||
		!maps.Equal(e.Levels, map[string]string{"or-cheap": "on", "local-rev": "high"}) {
		t.Fatalf("the block reads as %+v", e)
	}
	if _, err := parseDeclaration(withExperiment(`{"limit_minutes": 30, "metrics": []}`)); err != nil {
		t.Errorf("a block with no metric and no level = %v; want it accepted", err)
	}
	for block, want := range map[string]string{
		`{"metrics": []}`:                                                    "limit_minutes is 0",
		`{"limit_minutes": 721, "metrics": []}`:                              "limit_minutes is 721",
		`{"limit_minutes": 60, "metrics": ["gpu"]}`:                          "metrics",
		`{"limit_minutes": 60, "metrics": ["swap", "swap"]}`:                 "twice",
		`{"limit_minutes": 60, "metrics": [], "levels": {"nobody": "high"}}`: "nobody",
		`{"limit_minutes": 60, "metrics": [], "levels": {"or-cheap": "hi"}}`: "or-cheap",
		`{"limit_minutes": 60, "metrics": [], "colour": "red"}`:              "colour",
	} {
		if _, err := parseDeclaration(withExperiment(block)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("the block %s = %v; want a refusal naming %q", block, err, want)
		}
	}
}

// writeMachineConfig lays body as the configuration of the account whose home
// is home.
func writeMachineConfig(t *testing.T, home, body string) {
	t.Helper()
	p := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// experimentMachine is a repository of one commit and a machine's
// configuration that runs an opencode builder on OpenRouter.
func experimentMachine(t *testing.T) *gittest.Repo {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	r := gittest.NewRepo(t)
	r.Write("README.md", "root\n")
	r.Commit("root")
	t.Cleanup(lab.SetAbcdRootCommitForTest(strings.Repeat("e", 40)))
	writeMachineConfig(t, home, `{"oracle":{"api":{"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"],`+
		`"pins":{"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"}}}}},`+
		`"runner":{"opencode":{"model":"openrouter/vendor/model"}},"matrix":{"spend_cap":{"amount":25,"unit":"usd"}}}`)
	return r
}

const experimentDecl = `{"schema_version":1,"name":"two tries","tasks":[{"id":"feature-a","kind":"code","intent":"itd-2610161733316518"}],` +
	`"builders":[{"id":"or-cheap","route":"builder=runner:opencode@openrouter/vendor/model"}],"repeats":{"pilot":3,"max":3},"concurrency":1,` +
	`"judging":{"guests_may_judge":false},"experiment":{"limit_minutes":60,"metrics":[]}}`

// Nothing but an experiment's own lab takes a declaration with an experiment
// block, so nobody who drives a lab by hand writes a limit nothing keeps. The
// plan before the lab is minted is the one the lab then gives, the lab's id
// aside, and the declaration's every byte is under its digest.
func TestAnExperimentBlockIsTakenByAnExperimentsLabAlone(t *testing.T) {
	r := experimentMachine(t)
	minted := func(f func(string, string, string) (lab.Minted, error)) lab.Minted {
		m, err := f(r.Root(), "how do two models compare?", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
			t.Fatal(err)
		}
		return m
	}
	decl := []byte(experimentDecl)
	hand := minted(lab.Mint)
	if _, _, err := PlanForLab(r.Root(), hand.ID, decl, 16); err == nil || !strings.Contains(err.Error(), "experiment") {
		t.Errorf("a hand-minted lab's plan of an experiment block = %v; want it refused", err)
	}
	if _, _, err := StartRun(r.Root(), hand.ID, decl, strings.Repeat("0", 64), 16, "/nonexistent", "1.0", nil); err == nil || !strings.Contains(err.Error(), "experiment") {
		t.Errorf("a hand-minted lab's start of an experiment block = %v; want it refused", err)
	}
	before, _, err := PlanExperiment(r.Root(), hand.Pin, decl, 16)
	if err != nil {
		t.Fatalf("PlanExperiment = %v", err)
	}
	own := minted(lab.MintExperiment)
	after, _, err := PlanForLab(r.Root(), own.ID, decl, 16)
	if err != nil {
		t.Fatalf("the experiment's own lab's plan = %v", err)
	}
	if before.Lab != "" || after.Lab != own.ID || before.Digest == after.Digest {
		t.Errorf("the plans name the labs %q and %q under the digests %s and %s", before.Lab, after.Lab, before.Digest, after.Digest)
	}
	before.Lab = after.Lab
	if d, err := before.digest(); err != nil || d != after.Digest {
		t.Errorf("the plan before the lab, its id filled in, has the digest %s (%v); want the lab's plan's %s", d, err, after.Digest)
	}
	longer, _, err := PlanForLab(r.Root(), own.ID, []byte(strings.Replace(experimentDecl, `"limit_minutes":60`, `"limit_minutes":90`, 1)), 16)
	if err != nil || longer.Digest == after.Digest {
		t.Errorf("another limit has the digest %s (%v); want one of its own", longer.Digest, err)
	}
	if _, _, err := PlanExperiment(r.Root(), hand.Pin, []byte(strings.Replace(experimentDecl, "vendor/model", "vendor/unknown", 1)), 16); err == nil {
		t.Error("a model this machine does not list is planned")
	}
}

// PlainWord and CheckDeclaration are what an experiment holds its answers to.
func TestAPlainWordCarriesNothingHidden(t *testing.T) {
	for _, w := range []string{"make", "local/Qwen3.8-Flash-Next", "two words"} {
		if !PlainWord(w) {
			t.Errorf("%q is refused", w)
		}
	}
	for name, w := range map[string]string{"empty": "", "long": strings.Repeat("a", maxCommandWord+1), "control": "a\x1b[2J",
		"newline": "a\nb", "bidi": "a‮b", "zero width": "a​b", "not utf-8": "a\xff"} {
		if PlainWord(w) {
			t.Errorf("a word that is %s is plain", name)
		}
	}
	if err := CheckDeclaration([]byte(goodDeclaration)); err != nil {
		t.Errorf("CheckDeclaration = %v", err)
	}
	if err := CheckDeclaration(withRepeats(`{"pilot": 2, "max": 2}`)); err == nil || errors.Is(err, ErrNotConsented) {
		t.Errorf("CheckDeclaration of a two-copy pilot = %v; want a refusal", err)
	}
}
