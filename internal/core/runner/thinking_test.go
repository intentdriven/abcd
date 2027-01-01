package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// The level a person chose for a cell is in what its runner starts with, or
// the cell is not started (spc-2612160118357936 step 22).

func thinkingPin(runtime, version string) string {
	file := ""
	if runtime == "llama.cpp" {
		file = `"weights_file":"model.gguf",`
	}
	return `{"runtime":"` + runtime + `","runtime_version":"` + version + `",` + file + `"weights_sha256":"sha256:` + strings.Repeat("ab", 32) +
		`","quantisation":"Q4_K_M","context_length":32768,"kv_cache_type":"f16"}`
}

// thinkingMachine is a machine with a provider of every kind the table knows,
// and one it does not.
func thinkingMachine(t *testing.T) *Config {
	t.Helper()
	machine := `{"oracle":{"api":{` +
		`"anthropic":{"base_url":"https://api.anthropic.com/v1","key":"k","models":["claude-opus-5-5","claude-opus-4-6","claude-haiku-4-5","claude-opus"]},` +
		`"openai":{"base_url":"https://api.openai.com/v1","key":"k","models":["gpt-5.5","gpt-6-astra","gpt-4.1"]},` +
		`"xai":{"base_url":"https://api.x.ai/v1","key":"k","models":["grok-4.7","grok-4.5","grok-4.3","grok-3"]},` +
		`"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"k","models":["vendor/model"],"pins":{"vendor/model":` +
		`{"order":["provider-a"],"quantizations":["fp8"],"canonical_slug":"vendor/model-1"}}},` +
		`"gateway":{"base_url":"https://gateway.example.invalid/v1","key":"k","models":["claude-opus-5-5"]},` +
		`"ollama-old":{"base_url":"http://127.0.0.1:11501/v1","models":["qwen","gpt-oss:20b"],"pins":{"qwen":` + thinkingPin("ollama", "0.14.2") + `,"gpt-oss:20b":` + thinkingPin("ollama", "0.14.2") + `}},` +
		`"ollama-new":{"base_url":"http://127.0.0.1:11502/v1","models":["qwen","gpt-oss:20b"],"pins":{"qwen":` + thinkingPin("ollama", "0.17.7") + `,"gpt-oss:20b":` + thinkingPin("ollama", "0.17.7") + `}},` +
		`"llama":{"base_url":"http://127.0.0.1:11503/v1","models":["qwen"],"pins":{"qwen":` + thinkingPin("llama.cpp", "b9860") + `}},` +
		`"apple":{"base_url":"http://127.0.0.1:11504/v1","models":["qwen"],"pins":{"qwen":` + thinkingPin("mlx", "0.31.3") + `}}}},` +
		`"runner":{"claude":{},"opencode":{}}}`
	r := roots(t, machine, "")
	if _, err := credential.Set(r.Home, "k", credential.Choice{Home: credential.HomeABCD, Value: testsecret.Synthetic(970, 40)}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(r)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// thinkCell dispatches role's cell on runner at model with level.
func thinkCell(t *testing.T, f fakeEnv, c *Config, role, runner, model, level string) (Outcome, error) {
	t.Helper()
	if err := routeCell(c, role, runner, model); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, c, false)
	h.d.Cell = true
	req := f.request(role)
	req.Thinking = level
	return h.d.Dispatch(context.Background(), req)
}

func sealedFile(t *testing.T, f fakeEnv) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.log, "opencode.config.json"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(raw))
}

// With no level chosen each runner starts on the whole command, and opencode on
// the whole file, it starts on today; with one, that and the level alone.
func TestALevelIsAllThatChangesInWhatARunnerStartsWith(t *testing.T) {
	const openrouterFile = `{"$schema":"https://opencode.ai/config.json","provider":{"openrouter":{"npm":"@openrouter/ai-sdk-provider",` +
		`"options":{"baseURL":"https://openrouter.ai/api/v1","apiKey":"{env:OPENROUTER_API_KEY}"},"models":{"vendor/model":{"options":{"provider":` +
		`{"order":["provider-a"],"allow_fallbacks":false,"require_parameters":true,"data_collection":"deny","quantizations":["fp8"]}}VARIANTS}}}},` +
		`"permission":PERMISSION,"experimental":{"continue_loop_on_deny":true}}`
	for _, tc := range []struct{ name, runner, model, level, variants string }{
		{"claude with none", Claude, "anthropic/claude-opus-5-5", "", ""},
		{"claude", Claude, "anthropic/claude-opus-5-5", "xhigh", ""},
		{"opencode with none", OpenCode, "openrouter/vendor/model", "", ""},
		{"opencode", OpenCode, "openrouter/vendor/model", "high", `,"variants":{"abcd-high":{"reasoning":{"effort":"high"}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "ok", Claude, OpenCode)
			c := thinkingMachine(t)
			out, err := thinkCell(t, f, c, "implementer", tc.runner, tc.model, tc.level)
			if err != nil || out.Failure != nil {
				t.Fatalf("the cell did not run: %v %+v", err, out.Failure)
			}
			req := f.request("implementer")
			want := []string{"--print", "--bare", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
				"--setting-sources=user", "--permission-mode", "dontAsk", "--allowedTools=Read,Grep", "--add-dir=" + f.lane, "--model=claude-opus-5-5"}
			if tc.runner == OpenCode {
				// A cell's run names the agent it works as.
				want = []string{"run", "--format=json", "--pure", "--dir=" + f.repo, "--file=" + req.Brief, "--agent=build",
					"--model=openrouter/vendor/model"}
			}
			switch {
			case tc.level != "" && tc.runner == Claude:
				want = append(want, "--effort="+tc.level)
			case tc.level != "":
				want = append(want, "--variant=abcd-"+tc.level)
			}
			want = append(want, "--", prompt(req))
			if got := f.argv(t, tc.runner); !slices.Equal(got, want) {
				t.Errorf("the command is\n%q\nwant\n%q", got, want)
			}
			if a := out.Answer; a.EffortAsked != tc.level {
				t.Errorf("the record says the level asked for is %q; want %q", a.EffortAsked, tc.level)
			}
			asked := oracle.NotConfigured
			if tc.level != "" {
				asked = oracle.NotVerified
			}
			if got := reasons(out.Answer.Unpinned)[oracle.AskedEffort]; got != asked {
				t.Errorf("the record says of the level %q; want %q", got, asked)
			}
			if tc.runner == Claude {
				return
			}
			var file struct {
				Permission json.RawMessage `json:"permission"`
			}
			raw := sealedFile(t, f)
			if err := json.Unmarshal([]byte(raw), &file); err != nil || len(file.Permission) == 0 {
				t.Fatalf("the file holds no permission (%v):\n%s", err, raw)
			}
			whole := strings.NewReplacer("VARIANTS", tc.variants, "PERMISSION", string(file.Permission)).Replace(openrouterFile)
			if tc.level == "" {
				if raw != whole {
					t.Errorf("the file is\n%s\nwant, byte for byte,\n%s", raw, whole)
				}
				return
			}
			if m := changedMember(json.RawMessage(whole), json.RawMessage(raw)); m != "" {
				t.Errorf("the file differs at %s:\n%s\nwant\n%s", m, raw, whole)
			}
		})
	}
}

// Every route's level reaches opencode's file as that route's documentation
// spells it, beside whatever block the run already had.
func TestEachRoutesLevelIsSpelledAsItsDocumentationSays(t *testing.T) {
	c := thinkingMachine(t)
	for _, tc := range []struct{ model, level, want string }{
		{"openrouter/vendor/model", "max", `{"reasoning":{"effort":"max"}}`},
		{"anthropic/claude-opus-5-5", "low", `{"thinking":{"type":"adaptive"},"effort":"low"}`},
		{"openai/gpt-5.5", "off", `{"reasoningEffort":"none"}`},
		{"openai/gpt-6-astra", "max", `{"reasoningEffort":"max"}`},
		{"xai/grok-4.7", "xhigh", `{"reasoningEffort":"xhigh"}`},
		{"xai/grok-4.3", "off", `{"reasoningEffort":"none"}`},
		{"ollama-old/qwen", "off", `{"reasoningEffort":"none"}`},
		{"ollama-old/gpt-oss:20b", "medium", `{"reasoningEffort":"medium"}`},
		{"ollama-new/qwen", "on", `{"reasoningEffort":"medium"}`},
		{"llama/qwen", "off", `{"chat_template_kwargs":{"enable_thinking":false}}`},
		{"llama/qwen", "on", `{"chat_template_kwargs":{"enable_thinking":true}}`},
		{"apple/qwen", "off", `{"chat_template_kwargs":{"enable_thinking":false}}`},
	} {
		o := c.adapter(c.modelled(RunnerConfig{Name: OpenCode}, tc.model)).(*OpenCodeCLI)
		cfg, err := o.sealedConfig(tc.level)
		if err != nil {
			t.Errorf("%s at %s: %v", tc.model, tc.level, err)
			continue
		}
		raw, err := cfg.text()
		if err != nil {
			t.Fatal(err)
		}
		provider, name, _ := strings.Cut(tc.model, "/")
		got := jsonAt(raw, "provider", provider, "models", name, "variants", "abcd-"+tc.level)
		if m := changedMember(json.RawMessage(tc.want), got); m != "" {
			t.Errorf("%s at %s passes %s; want %s", tc.model, tc.level, got, tc.want)
		}
		if argv := o.args(Request{Dir: "/d", Brief: "/b", Thinking: tc.level}, ""); !slices.Contains(argv, "--variant=abcd-"+tc.level) {
			t.Errorf("%s at %s is started as %q, which picks no variant", tc.model, tc.level, argv)
		}
		// What the run had without a level is there still.
		plain, err := o.sealedConfig("")
		if err != nil {
			t.Fatal(err)
		}
		without, err := plain.text()
		if err != nil {
			t.Fatal(err)
		}
		for _, at := range [][]string{{"provider", provider, "options"}, {"provider", provider, "models", name, "options"}} {
			if string(jsonAt(without, at...)) == "" {
				continue
			}
			if m := changedMember(jsonAt(without, at...), jsonAt(raw, at...)); m != "" {
				t.Errorf("%s at %s: %v changed at %s", tc.model, tc.level, at, m)
			}
		}
	}
}

// A level the route cannot pass is refused in plain words: by the plan's check,
// by what is asked before a copy is claimed, and by the dispatch, which starts
// nothing.
func TestALevelARouteCannotPassIsRefused(t *testing.T) {
	for _, tc := range []struct{ runner, model, level, want string }{
		{Claude, "anthropic/claude-opus-5-5", "off", "low, medium, high, xhigh, max"},
		{Claude, "anthropic/claude-opus-4-6", "xhigh", "low, medium, high, max"},
		{Claude, "anthropic/claude-haiku-4-5", "high", "no thinking level"},
		{Claude, "anthropic/claude-opus", "high", "no thinking level"},
		{OpenCode, "anthropic/claude-haiku-4-5", "high", "no thinking level"},
		{OpenCode, "openrouter/vendor/model", "off", "low, medium, high, xhigh, max"},
		{OpenCode, "openai/gpt-5.5", "max", "off, low, medium, high, xhigh"},
		{OpenCode, "openai/gpt-4.1", "low", "no thinking level"},
		{OpenCode, "xai/grok-4.5", "xhigh", "low, medium, high"},
		{OpenCode, "xai/grok-3", "low", "no thinking level"},
		{OpenCode, "gateway/claude-opus-5-5", "high", "no thinking level"},
		{OpenCode, "ollama-old/qwen", "on", "0.17.7"},
		{OpenCode, "ollama-new/qwen", "high", "off, on"},
		{OpenCode, "ollama-new/gpt-oss:20b", "off", "low, medium, high"},
		{OpenCode, "llama/qwen", "low", "off, on"},
		{OpenCode, "apple/qwen", "max", "off, on"},
		{OpenCode, "openrouter/vendor/model", "lots", "low, medium, high, xhigh, max"},
	} {
		t.Run(tc.runner+" "+tc.model+" "+tc.level, func(t *testing.T) {
			f := newFake(t, "ok", Claude, OpenCode)
			c := thinkingMachine(t)
			says := func(by string, err error) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "leave the level out") {
					t.Errorf("%s: %v; want a refusal saying %q and what to do", by, err, tc.want)
				}
			}
			says("the plan's check", CheckThinking(c.api, tc.runner, tc.model, tc.level))
			if err := CheckThinking(c.api, tc.runner, tc.model, ""); err != nil {
				t.Errorf("no level chosen is refused: %v", err)
			}
			if tc.level == "lots" {
				return
			}
			_, err := thinkCell(t, f, c, "implementer", tc.runner, tc.model, tc.level)
			says("the dispatch", err)
			if f.launched(tc.runner) {
				t.Error("the harness was started")
			}
			says("what is asked before a copy is claimed", c.CellReady(context.Background(), "implementer", f.repo, tc.level))
		})
	}
}

// A model that builds and reviews is started at each role's own level.
func TestOneModelBuildsAndReviewsAtTwoLevels(t *testing.T) {
	for _, tc := range []struct{ runner, model, flag string }{
		{Claude, "anthropic/claude-opus-5-5", "--effort="}, {OpenCode, "openrouter/vendor/model", "--variant=abcd-"},
	} {
		c := thinkingMachine(t)
		for role, level := range map[string]string{"implementer": "low", "ruthless-reviewer": "high"} {
			f := newFake(t, "ok", Claude, OpenCode)
			if out, err := thinkCell(t, f, c, role, tc.runner, tc.model, level); err != nil || out.Failure != nil {
				t.Fatalf("%s as %s did not run: %v %+v", tc.model, role, err, out.Failure)
			}
			if argv := f.argv(t, tc.runner); !slices.Contains(argv, tc.flag+level) {
				t.Errorf("%s as %s started as %q; want it at %s", tc.model, role, argv, level)
			}
		}
	}
}

// What opencode says its settings come to is held to the level too, so a key is
// not handed to a run whose level something else changed.
func TestALevelAnotherConfigurationChangedIsNotRun(t *testing.T) {
	f := newFake(t, "settings-variant", OpenCode)
	c := thinkingMachine(t)
	_, err := thinkCell(t, f, c, "implementer", OpenCode, "openrouter/vendor/model", "high")
	if err == nil || !strings.Contains(err.Error(), "variants.abcd-high") || f.launched(OpenCode) {
		t.Errorf("a run whose level was changed = %v, started %v; want it refused, naming the member", err, f.launched(OpenCode))
	}
}

// A setting claude takes over the level it is started with refuses the cell,
// by name; one that leaves the level as chosen does not.
func TestAClaudeSettingThatChangesTheLevelIsRefused(t *testing.T) {
	for _, tc := range []struct{ name, model, level, settings, want string }{
		{"a level in the environment", "claude-opus-5-5", "high", `{"env":{"CLAUDE_CODE_EFFORT_LEVEL":"low"}}`, "CLAUDE_CODE_EFFORT_LEVEL"},
		{"the same level there", "claude-opus-5-5", "high", `{"env":{"CLAUDE_CODE_EFFORT_LEVEL":"high"}}`, ""},
		{"a cap below it", "claude-opus-5-5", "high", `{"maxEffortLevel":"medium"}`, "maxEffortLevel"},
		{"a cap at it", "claude-opus-5-5", "high", `{"maxEffortLevel":"high"}`, ""},
		{"a cap on the model", "claude-opus-5-5", "high", `{"modelSettings":{"claude-opus-5-5":{"maxEffortLevel":"low"}}}`, "maxEffortLevel"},
		{"a cap on the model's alias", "claude-opus-5-5", "high", `{"modelSettings":{"opus":{"maxEffortLevel":"low"}}}`, "maxEffortLevel"},
		{"a cap on another model", "claude-opus-5-5", "high", `{"modelSettings":{"claude-opus-4-6":{"maxEffortLevel":"low"}}}`, ""},
		{"a cap the model is exempt from", "claude-opus-5-5", "high", `{"maxEffortLevel":"low","modelSettings":{"claude-opus-5-5":{"maxEffortLevel":"max"}}}`, ""},
		{"a saved level, which the flag outranks", "claude-opus-5-5", "high", `{"effortLevel":"low","modelSettings":{"claude-opus-5-5":{"effortLevel":"low"}}}`, ""},
		{"thinking off where it can be", "claude-opus-4-6", "max", `{"alwaysThinkingEnabled":false}`, "alwaysThinkingEnabled"},
		{"thinking off where it cannot be", "claude-opus-5-5", "max", `{"alwaysThinkingEnabled":false,"env":{"MAX_THINKING_TOKENS":"0"}}`, ""},
		{"a thinking budget", "claude-opus-4-6", "max", `{"env":{"MAX_THINKING_TOKENS":"0"}}`, "MAX_THINKING_TOKENS"},
		{"settings that are no settings", "claude-opus-5-5", "max", `{"modelSettings":7}`, "cannot be read"},
		{"no level chosen", "claude-opus-4-6", "", `{"maxEffortLevel":"low","env":{"CLAUDE_CODE_EFFORT_LEVEL":"low","MAX_THINKING_TOKENS":"0"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, "ok", Claude)
			c := thinkingMachine(t)
			home := os.Getenv("HOME")
			if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(tc.settings), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := thinkCell(t, f, c, "implementer", Claude, "anthropic/"+tc.model, tc.level)
			ready := c.CellReady(context.Background(), "implementer", f.repo, tc.level)
			if tc.want == "" {
				if err != nil || ready != nil || !f.launched(Claude) {
					t.Errorf("the cell = %v, and before it %v; want it run", err, ready)
				}
				return
			}
			for by, err := range map[string]error{"the dispatch": err, "what is asked before a copy is claimed": ready} {
				if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), home) {
					t.Errorf("%s = %v; want a refusal naming %s and no home", by, err, tc.want)
				}
			}
			if f.launched(Claude) {
				t.Error("the harness was started")
			}
		})
	}
}

// A request carries one level, the class's or the person's, and a launch that
// failed at the person's names it as theirs.
func TestAChosenLevelIsNotAClasss(t *testing.T) {
	f := newFake(t, "exit1", Claude)
	req := f.request("implementer")
	req.Class, req.Effort, req.Thinking = "default", "high", "low"
	cl := unfencedClaude("anthropic/claude-opus-5-5")
	if _, _, err := cl.Run(context.Background(), req); err == nil || f.launched(Claude) {
		t.Errorf("a request at two levels = %v, started %v; want it refused", err, f.launched(Claude))
	}
	req.Class, req.Effort = "", ""
	if _, _, err := cl.Run(context.Background(), req); err == nil || !strings.Contains(err.Error(), "thinking level low") || strings.Contains(err.Error(), "class") {
		t.Errorf("a failed launch at a chosen level = %v; want it to name the level and no class", err)
	}
}

// Every row of the table names the page it rests on and levels abcd knows.
func TestTheThinkingTableNamesItsPages(t *testing.T) {
	if len(thinkingTable) == 0 {
		t.Fatal("the table is empty")
	}
	known := append([]string{"off", "on"}, EffortLevels...)
	for _, r := range thinkingTable {
		if !strings.HasPrefix(r.page, "https://") || len(r.levels) == 0 {
			t.Errorf("the row for %s %s names the page %q and the levels %v", r.runner, r.source, r.page, r.levels)
		}
		at := -1
		for _, l := range r.levels {
			i := slices.Index(known, l)
			if i <= at {
				t.Errorf("the row for %s %s has the levels %v; want known ones, least first", r.runner, r.source, r.levels)
			}
			at = i
		}
	}
}
