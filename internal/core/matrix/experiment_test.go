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
	"github.com/intentdriven/abcd/internal/core/runner"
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
	`"builders":[{"id":"or-cheap","route":"builder=runner:opencode@openrouter/vendor/model","cost_per_copy":{"amount":0.05,"unit":"usd"}}],"repeats":{"pilot":3,"max":3},"concurrency":1,` +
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
	after, _, err := PlanExperimentIn(r.Root(), own.ID, decl, 16)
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
	longer, _, err := PlanExperimentIn(r.Root(), own.ID, []byte(strings.Replace(experimentDecl, `"limit_minutes":60`, `"limit_minutes":90`, 1)), 16)
	if err != nil || longer.Digest == after.Digest {
		t.Errorf("another limit has the digest %s (%v); want one of its own", longer.Digest, err)
	}
	if _, _, err := PlanExperiment(r.Root(), hand.Pin, []byte(strings.Replace(experimentDecl, "vendor/model", "vendor/unknown", 1)), 16); err == nil {
		t.Error("a model this machine does not list is planned")
	}
}

// A model that spends and has no price is refused an experiment, before its lab
// is minted and in it, and a plan of the person's own lab still takes it.
func TestOnlyAnExperimentIsRefusedAModelWithNoPrice(t *testing.T) {
	unpriced := strings.Replace(experimentDecl, `,"cost_per_copy":{"amount":0.05,"unit":"usd"}`, "", 1)
	// A repository for each lab, since a second lab of one second is refused.
	minted := func(f func(string, string, string) (lab.Minted, error)) (*gittest.Repo, lab.Minted) {
		r := experimentMachine(t)
		m, err := f(r.Root(), "how do two models compare?", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
			t.Fatal(err)
		}
		return r, m
	}
	r, own := minted(lab.MintExperiment)
	_, _, before := PlanExperiment(r.Root(), own.Pin, []byte(unpriced), 16)
	_, _, in := PlanExperimentIn(r.Root(), own.ID, []byte(unpriced), 16)
	for name, err := range map[string]error{"before its lab": before, "in its lab": in} {
		if err == nil || !strings.Contains(err.Error(), CostPerCopyKey) || !strings.Contains(err.Error(), "openrouter/vendor/model") {
			t.Errorf("an experiment with no price, %s = %v; want it refused naming %s and the model", name, err, CostPerCopyKey)
		}
	}
	r, hand := minted(lab.Mint)
	plain := strings.Replace(unpriced, `,"experiment":{"limit_minutes":60,"metrics":[]}`, "", 1)
	p, _, err := PlanForLab(r.Root(), hand.ID, []byte(plain), 16)
	if err != nil || len(p.Cost) != 1 || p.Cost[0].Expected != nil {
		t.Errorf("the lab's own plan with no price = %+v, %v; want it planned with its cost not estimated", p.Cost, err)
	}
}

// The lab an experiment minted is the experiment's alone. Every verb a person
// records or runs a matrix with refuses it, whatever the declaration holds, so
// no run of it starts under a verb that does not keep its limits; its report
// and its copies are still read.
func TestAnExperimentsLabTakesNoMatrixWorkByHand(t *testing.T) {
	r := experimentMachine(t)
	m, err := lab.MintExperiment(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	home, decl := os.Getenv("HOME"), []byte(experimentDecl)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	plan, _, err := PlanExperimentIn(r.Root(), m.ID, decl, 16)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := StartExperiment(r.Root(), m.ID, decl, plan.Digest, 16, exe, "1.0", &Launcher{RepoRoot: r.Root(), Home: home})
	if err != nil {
		t.Fatalf("the experiment's own start = %v", err)
	}
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	bare := []byte(strings.Replace(experimentDecl, `,"experiment":{"limit_minutes":60,"metrics":[]}`, "", 1))
	// Nothing but the system's own programs: no runner is here to start.
	t.Setenv("PATH", "/usr/bin:/bin")
	never := &countingStarter{}
	for name, by := range map[string]func() error{
		"a plan":               func() error { _, _, err := PlanForLab(r.Root(), m.ID, decl, 16); return err },
		"a plan with no block": func() error { _, _, err := PlanForLab(r.Root(), m.ID, bare, 16); return err },
		"an approval": func() error {
			_, _, err := StartRun(r.Root(), m.ID, decl, plan.Digest, 16, exe, "1.0", never)
			return err
		},
		"a re-run's plan": func() error { _, _, err := PlanRerun(r.Root(), m.ID, rec.RunID, 16); return err },
		"a re-run's approval": func() error {
			_, _, err := StartRerun(r.Root(), m.ID, rec.RunID, plan.Digest, 16, exe, "1.0", never)
			return err
		},
		"a launch": func() error { _, err := LaunchCopies(t.Context(), r.Root(), home, m.ID, rec.RunID, nil); return err },
		"a copy handed back": func() error {
			_, err := CollectCopy(r.Root(), home, m.ID, rec.RunID, key, CopyBack{Receipt: []byte(`{"schema_version":1,"outcome":"made"}`)})
			return err
		},
		"a review drawn":          func() error { _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); return err },
		"a review's answers kept": func() error { _, err := RecordReviewAnswers(r.Root(), m.ID, rec.RunID, "feature-a", nil); return err },
	} {
		if err := by(); !errors.Is(err, lab.ErrRefused) || !strings.Contains(err.Error(), "an experiment minted") || !strings.Contains(err.Error(), "abcd lab mint --pin "+m.Pin) {
			t.Errorf("%s by hand in an experiment's lab = %v; want it refused, saying whose lab it is and what to do", name, err)
		}
	}
	if never.starts != 0 {
		t.Errorf("a refused verb started %d runs", never.starts)
	}
	if _, err := BuildReport(r.Root(), m.ID, rec.RunID); err != nil {
		t.Errorf("the run's report = %v; want it read", err)
	}
	if h, err := ReadHandOff(r.Root(), m.ID, rec.RunID, key); err != nil || h.State != HandOffAwaitingRunner {
		t.Errorf("the copy = %+v, %v; want it read, and still waiting for its runner", h, err)
	}
}

// PlainWord is what an experiment holds its answers to.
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
}

// An experiment that spends where abcd could not count it is refused before any
// lab is made: a builder or a reviewer with no price, and one with no cap. The
// lab's own plan keeps its rule: it names a cap, and a price is the person's to
// leave out.
func TestAnExperimentWithAnUnpricedOrUncappedCellIsRefused(t *testing.T) {
	r := experimentMachine(t)
	m, err := lab.Mint(r.Root(), "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.Preflight(r.Root(), m.ID); err != nil {
		t.Fatal(err)
	}
	config := func(cap string) {
		writeMachineConfig(t, os.Getenv("HOME"), `{"oracle":{"api":{"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic","models":["claude-opus-5-5"]},`+
			`"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"],`+
			`"pins":{"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"}}}}},`+
			`"runner":{"opencode":{"model":"openrouter/vendor/model"},"claude":{}}`+cap+`}`)
	}
	config(`,"matrix":{"spend_cap":{"amount":25,"unit":"usd"}}`)
	const price = `,"cost_per_copy":{"amount":0.05,"unit":"usd"}`
	unpriced := strings.Replace(experimentDecl, price, "", 1)
	reviewed := strings.Replace(experimentDecl, `"repeats"`, `"reviewers":[{"id":"rev","route":"reviewer=runner:claude@anthropic/claude-opus-5-5"}],"repeats"`, 1)
	for cell, decl := range map[string]string{"or-cheap": unpriced, "rev": reviewed} {
		if _, _, err := PlanExperiment(r.Root(), m.Pin, []byte(decl), 16); err == nil || !strings.Contains(err.Error(), cell) || !strings.Contains(err.Error(), "cost_per_copy") {
			t.Errorf("an experiment whose %s names no price = %v; want it refused, naming both", cell, err)
		}
	}
	priced := strings.Replace(reviewed, `opus-5-5"}]`, `opus-5-5"`+price+`}]`, 1)
	if _, _, err := PlanExperiment(r.Root(), m.Pin, []byte(priced), 16); err != nil {
		t.Errorf("an experiment whose every cell names a price = %v", err)
	}
	const block = `,"experiment":{"limit_minutes":60,"metrics":[]}`
	if _, _, err := PlanForLab(r.Root(), m.ID, []byte(strings.Replace(unpriced, block, "", 1)), 16); err != nil {
		t.Errorf("the lab's own plan of an unpriced cell = %v; want it planned as before", err)
	}
	config("")
	if _, _, err := PlanExperiment(r.Root(), m.Pin, []byte(experimentDecl), 16); err == nil || !strings.Contains(err.Error(), "cap") {
		t.Errorf("an experiment with no spending cap = %v; want it refused", err)
	}
}

// A model whose harness neither reports a cost nor takes a limit could not be
// held to the spending cap: a screen greys it with that reason, in the words the
// start refuses it in, and a local one, which spends nothing, stays.
func TestAModelNoCapCanHoldIsNotOffered(t *testing.T) {
	const pinned = `{"runtime":"ollama","runtime_version":"0.14.2","weights_sha256":"sha256:06c1097efce0431c2045fe7b2e5108366e43bee1b4603a7aded8f21689e90bca",` +
		`"quantisation":"Q4_K_M","context_length":32768,"kv_cache_type":"f16"}`
	old := costReportOf
	costReportOf = func(string) runner.CostReport { return "" }
	t.Cleanup(func() { costReportOf = old })
	r := experimentMachine(t)
	home := os.Getenv("HOME")
	writeMachineConfig(t, home, `{"oracle":{"api":{"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"],`+
		`"pins":{"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"}}},`+
		`"local":{"base_url":"http://127.0.0.1:11535/v1","models":["a"],"pins":{"a":`+pinned+`}}}},"runner":{"opencode":{}},`+
		`"matrix":{"spend_cap":{"amount":25,"unit":"usd"},"cost_per_copy":{"openrouter/vendor/model":{"amount":0.05,"unit":"usd"}}}}`)
	offers, _, err := ModelOffers(t.Context(), r.Root(), 16)
	if err != nil {
		t.Fatal(err)
	}
	const why = `it spends money on the runner "opencode", which reports no cost and takes no limit, so an experiment could not hold it to the spending cap`
	for _, m := range offers {
		switch {
		case m.Model == "local/a" && m.Builder.Runner == "":
			t.Errorf("the local model is refused: %s", m.Builder.Reason)
		case m.Model == "openrouter/vendor/model" && (m.Builder.Runner != "" || m.Builder.Reason != why):
			t.Errorf("the model no cap can hold = %+v; want it refused, %q", m.Builder, why)
		}
	}
	if len(offers) != 2 {
		t.Errorf("%d models are listed; want both", len(offers))
	}
	if _, _, err := PlanExperiment(r.Root(), "", []byte(experimentDecl), 16); err == nil || !strings.HasSuffix(err.Error(), why) {
		t.Errorf("an experiment with it = %v; want it refused for %q", err, why)
	}
}
