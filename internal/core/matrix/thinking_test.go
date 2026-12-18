package matrix

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// thinkingMachine is experimentMachine with a claude model that takes levels
// beside the OpenRouter one, and a shell holding a made-up key for it alone.
func thinkingMachine(t *testing.T) *gittest.Repo {
	t.Helper()
	r := experimentMachine(t)
	writeMachineConfig(t, os.Getenv("HOME"), `{"oracle":{"api":{"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"anthropic","models":["claude-opus-5-5","claude-haiku-4-5"]},`+
		`"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model"],`+
		`"pins":{"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"}}}}},`+
		`"runner":{"opencode":{"model":"openrouter/vendor/model"},"claude":{}},"matrix":{"spend_cap":{"amount":25,"unit":"usd"}}}`)
	for _, v := range append(runner.PersonsConfigVarsForTest(), "OPENROUTER_API_KEY") {
		t.Setenv(v, "")
	}
	t.Setenv("ANTHROPIC_API_KEY", testsecret.Synthetic(971, 40))
	t.Setenv("OPENROUTER_API_KEY", testsecret.Synthetic(972, 40)) // a cell starts only with a key abcd hands it (iss-2612170927133953)
	t.Cleanup(runner.ClaudeManagedSettingsForTest(t.TempDir()))
	return r
}

// thinkingDecl is an experiment in which one claude model builds and reviews
// beside an OpenRouter builder, at the levels given.
func thinkingDecl(levels string) []byte {
	const price = `"cost_per_copy":{"amount":0.5,"unit":"usd"}`
	if levels != "" {
		levels = `,"levels":` + levels
	}
	return []byte(`{"schema_version":1,"name":"two levels","tasks":[{"id":"feature-a","kind":"code","intent":"itd-2610161733316518"}],` +
		`"builders":[{"id":"builds","route":"builder=runner:claude@anthropic/claude-opus-5-5",` + price + `},{"id":"or-cheap","route":"builder=runner:opencode@openrouter/vendor/model",` + price + `}],` +
		`"reviewers":[{"id":"reads","route":"reviewer=runner:claude@anthropic/claude-opus-5-5",` + price + `}],"repeats":{"pilot":3,"max":3},"concurrency":1,` +
		`"judging":{"guests_may_judge":false},"experiment":{"limit_minutes":60,"metrics":[]` + levels + `}}`)
}

// The level is in what the person says yes to: on its cell in the plan, and
// under the digest. A plan with none reads as it did before there were levels.
func TestThePlanHoldsEachCellsLevel(t *testing.T) {
	r := thinkingMachine(t)
	commit := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	digests := map[string]string{}
	for levels, want := range map[string]map[string]string{
		"":                                {},
		`{"builds":"low","reads":"high"}`: {"builds": "low", "reads": "high"},
		`{"builds":"low","reads":"max"}`:  {"builds": "low", "reads": "max"},
		`{"or-cheap":"medium"}`:           {"or-cheap": "medium"},
	} {
		p, _, err := PlanExperiment(r.Root(), commit, thinkingDecl(levels), 16)
		if err != nil {
			t.Fatalf("levels %s: %v", levels, err)
		}
		for _, c := range p.Cells {
			if c.Thinking != want[c.Cell] {
				t.Errorf("levels %s: the plan has %s at %q; want %q", levels, c.Cell, c.Thinking, want[c.Cell])
			}
		}
		if was, ok := digests[p.Digest]; ok {
			t.Errorf("levels %s and %s have one digest", levels, was)
		}
		digests[p.Digest] = levels
		moved := p
		moved.Cells = append([]PlannedCell{}, p.Cells...)
		moved.Cells[0].Thinking = "xhigh"
		if d, err := moved.digest(); err != nil || d == p.Digest {
			t.Errorf("levels %s: the plan at another level keeps its digest (%v)", levels, err)
		}
	}
	raw, err := json.Marshal(PlannedCell{Cell: "a", Role: RoleBuilder, Route: "r", Source: SourceOpenRouter, Runner: "opencode", Model: "m", Provider: "p"})
	if want := `{"cell":"a","role":"builder","route":"r","source":"openrouter","runner":"opencode","model":"m","provider":"p"}`; err != nil || string(raw) != want {
		t.Errorf("a cell with no level is written %s (%v); want it as it was, %s", raw, err, want)
	}
}

// A level a cell's route cannot pass is refused by the plan an experiment makes
// before its lab, naming the cell, the level and the way out.
func TestAnExperimentAtALevelARouteCannotPassIsRefused(t *testing.T) {
	r := thinkingMachine(t)
	commit := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	for name, c := range map[string]struct{ decl, cell, want string }{
		"a switch on a model with levels": {string(thinkingDecl(`{"builds":"off"}`)), "cell builds", "low, medium, high, xhigh, max"},
		"the reviewer's":                  {string(thinkingDecl(`{"reads":"on"}`)), "cell reads", "low, medium, high, xhigh, max"},
		"a model with none":               {strings.Replace(string(thinkingDecl(`{"reads":"high"}`)), "reviewer=runner:claude@anthropic/claude-opus-5-5", "reviewer=runner:claude@anthropic/claude-haiku-4-5", 1), "cell reads", "no thinking level"},
		"the host's own model":            {strings.Replace(string(thinkingDecl(`{"builds":"high"}`)), "builder=runner:claude@anthropic/claude-opus-5-5", "host", 1), "cell builds", "host"},
	} {
		if _, _, err := PlanExperiment(r.Root(), commit, []byte(c.decl), 16); err == nil || !strings.Contains(err.Error(), c.cell) ||
			!strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "leave the level out") {
			t.Errorf("%s = %v; want it refused, naming %s, %q and what to do", name, err, c.cell, c.want)
		}
	}
}

// What outranks the level on this machine refuses the experiment before its run
// is recorded, and only where a level was chosen.
func TestAnExperimentWhoseLevelASettingOutranksIsNotReady(t *testing.T) {
	r := thinkingMachine(t)
	commit := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	t.Setenv("PATH", "/usr/bin:/bin")
	dir := filepath.Join(os.Getenv("HOME"), ".claude")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"maxEffortLevel":"medium"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for levels, refused := range map[string]bool{"": false, `{"builds":"low"}`: false, `{"reads":"high"}`: true} {
		decl := thinkingDecl(levels)
		p, _, err := PlanExperiment(r.Root(), commit, decl, 16)
		if err != nil {
			t.Fatal(err)
		}
		err = ExperimentReady(t.Context(), r.Root(), decl, p)
		if refused != (err != nil) || refused && (!strings.Contains(err.Error(), "maxEffortLevel") || !strings.Contains(err.Error(), "cell reads")) {
			t.Errorf("levels %s under a cap of medium = %v; want refused %v, naming the cell and the setting", levels, err, refused)
		}
	}
}

// Each cell is launched at the level its declaration sets it to: a builder and
// a reviewer of one model at their own, and one with none as before.
func TestEachCellIsLaunchedAtItsOwnLevel(t *testing.T) {
	r := thinkingMachine(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$TMPDIR/argv\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("TMPDIR", t.TempDir())
	for levels, want := range map[string]map[Role]string{
		`{"builds":"low","reads":"high"}`: {RoleBuilder: "--effort=low", RoleReviewer: "--effort=high"},
		`{"or-cheap":"low"}`:              {RoleBuilder: "", RoleReviewer: ""},
	} {
		d, err := parseDeclaration(thinkingDecl(levels))
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := PlanExperiment(r.Root(), strings.TrimSpace(r.Git("rev-parse", "HEAD")), thinkingDecl(levels), 16)
		if err != nil {
			t.Fatal(err)
		}
		configure := declaredCells(personsCells(r.Root(), d), d)
		for _, c := range p.Cells {
			if c.Runner != runner.Claude {
				continue
			}
			dispatch, err := configure(c.pin())
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte("# brief\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			argv := filepath.Join(os.Getenv("TMPDIR"), "argv")
			_ = os.Remove(argv)
			// The stand-in answers nothing, so the launch fails once it has shown
			// what it was started with.
			if _, err := dispatch(context.Background(), runner.Request{Role: loopRole[c.Role], Brief: filepath.Join(dir, "brief.md"),
				Receipt: filepath.Join(dir, "answer.json"), Dir: t.TempDir(), SessionID: "copy-" + c.Cell, Timeout: 20 * time.Second}, &copyCheck{root: root, name: "answer.json"}); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(argv)
			if err != nil {
				t.Fatalf("%s was not started: %v", c.Cell, err)
			}
			got := ""
			for _, a := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(a, "--effort") {
					got = a
				}
			}
			if got != want[c.Role] {
				t.Errorf("levels %s: %s was started with %q; want %q", levels, c.Cell, got, want[c.Role])
			}
		}
	}
}
