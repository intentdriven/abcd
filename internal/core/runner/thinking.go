package runner

// thinking.go is the thinking levels a model-matrix cell may be set to, by the
// route it runs on, and how each is passed (spc-2612160118357936 step 22).
//
// Every row was checked on 2026-12-16 against the page it names and, for what
// opencode does with it, against opencode 1.18.31's source and the packages it
// bundles. No row was watched on a live model. Where a page and an installed
// program differ:
//
//   - Claude Code's page lists a sixth level, ultracode, which 2.1.348's own
//     help does not; it is left out.
//   - opencode's site describes a later format for its variants (#name on the
//     model); 1.18.31 takes --variant, as its own tagged documentation says.
//   - Ollama's page says a model with only a switch reads any effort but none as
//     on. Servers before 0.17.7 refuse every one of them for such a model.
//   - mlx_lm.server's page does not list chat_template_kwargs as a member of a
//     request. The server's source at v0.31.3 reads it.
//
// Codex has levels too (model_reasoning_effort,
// developers.openai.com/codex/config-reference), but no runner here starts it.
//
// No harness says which level it ran at, so a record says the level was asked
// for and not verified. OpenRouter runs a model at the nearest level it has.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	thinkingOff = "off"
	thinkingOn  = "on"
	// variantPrefix begins the name of the variant a level is written as, so it
	// is never one opencode has of its own: 1.18.31 runs a name it does not know
	// at the model's default, and says nothing.
	variantPrefix = "abcd-"
	// ollamaOld is a server older than ollamaSwitch, the first whose source reads
	// an effort as on for a model with only a switch (0.17.6 refuses it).
	ollamaOld    = "ollama, old"
	ollamaSwitch = "0.17.7"

	claudeCodePage = "https://code.claude.com/docs/en/model-config"
	claudeAPIPage  = "https://platform.claude.com/docs/en/build-with-claude/effort"
	openAIPages    = "https://developers.openai.com/api/docs/models/"
	xaiPage        = "https://docs.x.ai/developers/model-capabilities/text/reasoning"
	openRouterPage = "https://openrouter.ai/docs/guides/best-practices/reasoning-tokens"
	ollamaPage     = "https://docs.ollama.com/api/openai-compatibility"
	llamaPage      = "https://github.com/ggml-org/llama.cpp/blob/b9860/tools/server/README.md"
	mlxPage        = "https://github.com/ml-explore/mlx-lm/blob/v0.31.3/mlx_lm/SERVER.md"
)

// thinkingRow is the levels one kind of route takes.
type thinkingRow struct {
	// runner is the harness, and source what its calls reach (thinkingSource).
	runner, source string
	// models are the models it holds for, by their provider's own ids; nil for
	// every one.
	models *regexp.Regexp
	// levels are the ones it takes, least first.
	levels []string
	// page is the documentation it rests on.
	page string
	// options is a level as opencode passes it on; nil for claude, which takes
	// the word itself.
	options func(level string) map[string]any
	// note is what a refusal adds.
	note string
}

// The claude models that take an effort, by the family and version their ids
// name; every other one, an alias among them, has no row.
var (
	claudeFive = regexp.MustCompile(`^claude-(fable-\d{1,2}(-\d{1,2})?|(opus|sonnet)-5(-5)?|haiku-5-5|opus-4-[78])(-20\d{6})?(\[1m\])?$`)
	claudeFour = regexp.MustCompile(`^claude-(opus|sonnet)-4-6(-20\d{6})?(\[1m\])?$`)
	// claudeAlways are the ones whose thinking no setting turns off.
	claudeAlways = regexp.MustCompile(`^claude-(fable-|(opus|sonnet|haiku)-5-5)`)
	// claudeSuffix is what an id carries after its family and version.
	claudeSuffix = regexp.MustCompile(`(-20\d{6})?(\[1m\])?$`)
)

// named matches the ids given and their dated versions.
func named(ids ...string) *regexp.Regexp {
	for i, id := range ids {
		ids[i] = regexp.QuoteMeta(id)
	}
	return regexp.MustCompile(`^(` + strings.Join(ids, "|") + `)(-20\d\d-\d\d-\d\d)?$`)
}

// levelsTo are the efforts up to and including most.
func levelsTo(most string) []string {
	return slices.Clone(EffortLevels[:slices.Index(EffortLevels, most)+1])
}

func orOff(levels []string) []string { return append([]string{thinkingOff}, levels...) }

// effortOption is the option opencode's packages read an effort from.
func effortOption(level string) map[string]any {
	switch level {
	case thinkingOff:
		level = "none"
	case thinkingOn:
		// Any effort is on for a model with only a switch.
		level = "medium"
	}
	return map[string]any{"reasoningEffort": level}
}

func openRouterOption(level string) map[string]any {
	return map[string]any{"reasoning": map[string]any{"effort": level}}
}

func claudeOption(level string) map[string]any {
	return map[string]any{"thinking": map[string]any{"type": "adaptive"}, "effort": level}
}

// templateOption is the switch a chat template reads.
func templateOption(level string) map[string]any {
	return map[string]any{"chat_template_kwargs": map[string]any{"enable_thinking": level == thinkingOn}}
}

var gptOSS = regexp.MustCompile(`(^|/)gpt-oss($|[:-])`)

// thinkingTable is every level abcd passes; the first row that holds is the
// route's. A route with none takes no level.
var thinkingTable = []thinkingRow{
	{runner: Claude, models: claudeFive, levels: levelsTo("max"), page: claudeCodePage},
	{runner: Claude, models: claudeFour, levels: []string{"low", "medium", "high", "max"}, page: claudeCodePage},

	{runner: OpenCode, source: "anthropic", models: claudeFive, levels: levelsTo("max"), page: claudeAPIPage, options: claudeOption},
	{runner: OpenCode, source: "anthropic", models: claudeFour, levels: []string{"low", "medium", "high", "max"}, page: claudeAPIPage, options: claudeOption},

	{runner: OpenCode, source: "openai", models: named("gpt-6.3-astra"), levels: levelsTo("max"), page: openAIPages + "gpt-6.3-astra", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-6.1-sol"), levels: levelsTo("max"), page: openAIPages + "gpt-6.1-sol", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-6.1-terra"), levels: orOff(levelsTo("max")), page: openAIPages + "gpt-6.1-terra", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-6-astra"), levels: levelsTo("max"), page: openAIPages + "gpt-6-astra", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-6-sol"), levels: orOff(levelsTo("max")), page: openAIPages + "gpt-6-sol", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-6-luna"), levels: orOff(levelsTo("max")), page: openAIPages + "gpt-6-luna", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-5.6"), levels: orOff(levelsTo("max")), page: openAIPages + "gpt-5.6", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-5.5"), levels: orOff(levelsTo("xhigh")), page: openAIPages + "gpt-5.5", options: effortOption},
	{runner: OpenCode, source: "openai", models: named("gpt-5.4"), levels: orOff(levelsTo("xhigh")), page: openAIPages + "gpt-5.4", options: effortOption},

	{runner: OpenCode, source: "xai", models: named("grok-4.7", "grok-4.6"), levels: levelsTo("xhigh"), page: xaiPage, options: effortOption},
	{runner: OpenCode, source: "xai", models: named("grok-4.5"), levels: levelsTo("high"), page: xaiPage, options: effortOption},
	{runner: OpenCode, source: "xai", models: named("grok-4.3"), levels: orOff(levelsTo("medium")), page: xaiPage, options: effortOption},

	// Whether a model thinks at all, and at which efforts, OpenRouter says only
	// over the network; a cell's pin has it refuse a provider that does not take
	// the setting. Some models refuse to be turned off, so off is not offered.
	{runner: OpenCode, source: "openrouter", levels: levelsTo("max"), page: openRouterPage, options: openRouterOption},

	{runner: OpenCode, source: openaiapi.RuntimeOllama, models: gptOSS, levels: levelsTo("high"), page: ollamaPage, options: effortOption},
	{runner: OpenCode, source: ollamaOld, models: gptOSS, levels: levelsTo("high"), page: ollamaPage, options: effortOption},
	{runner: OpenCode, source: openaiapi.RuntimeOllama, levels: []string{thinkingOff, thinkingOn}, page: ollamaPage, options: effortOption},
	{runner: OpenCode, source: ollamaOld, levels: []string{thinkingOff}, page: ollamaPage, options: effortOption,
		note: "; its pin names an Ollama older than " + ollamaSwitch + ", which takes no request to turn a model's thinking on"},
	{runner: OpenCode, source: openaiapi.RuntimeLlamaCpp, levels: []string{thinkingOff, thinkingOn}, page: llamaPage, options: templateOption},
	{runner: OpenCode, source: openaiapi.RuntimeMLX, levels: []string{thinkingOff, thinkingOn}, page: mlxPage, options: templateOption},
}

// thinkingSource is what opencode's calls for route reach, as the table names
// it: a vendor at its own address under its own name, which opencode calls
// through that vendor's package; OpenRouter; or the runtime a local model's pin
// names. "" for any other.
func thinkingSource(api *oracle.APIConfig, route string) string {
	provider, model, _ := strings.Cut(route, "/")
	if api == nil {
		return ""
	}
	if api.IsLocal(provider) {
		pin, _ := api.LocalPinFor(provider, model)
		if pin.Runtime == openaiapi.RuntimeOllama && olderOllama(pin.RuntimeVersion) {
			return ollamaOld
		}
		return pin.Runtime
	}
	if api.IsOpenRouter(provider) {
		return "openrouter"
	}
	host := map[string]string{"anthropic": claudeHost, "openai": "api.openai.com", "xai": "api.x.ai"}[provider]
	if p, ok := api.Provider(provider); ok && host != "" && atHost(p.BaseURL, host) {
		return provider
	}
	return ""
}

// olderOllama reports whether version is before ollamaSwitch; one that does not
// read as a version is.
func olderOllama(version string) bool {
	var v, least [3]int
	if n, _ := fmt.Sscanf(strings.TrimPrefix(version, "v"), "%d.%d.%d", &v[0], &v[1], &v[2]); n < 2 {
		return true
	}
	_, _ = fmt.Sscanf(ollamaSwitch, "%d.%d.%d", &least[0], &least[1], &least[2])
	return slices.Compare(v[:], least[:]) < 0
}

// CheckThinking refuses level for route, a <provider>/<model>, on runnerName
// where the table gives that route no such level; "" is no level, and passes.
func CheckThinking(api *oracle.APIConfig, runnerName, route, level string) error {
	source := ""
	if runnerName == OpenCode {
		source = thinkingSource(api, route)
	}
	_, err := thinkingOf(runnerName, source, route, level)
	return err
}

// thinkingOf is the row that passes level, the zero row for "".
func thinkingOf(runnerName, source, route, level string) (thinkingRow, error) {
	if level == "" {
		return thinkingRow{}, nil
	}
	_, model, _ := strings.Cut(route, "/")
	shown, asked := termsafe.SanitizeLine(route), termsafe.SanitizeLine(layered.BoundKey(level))
	for _, r := range thinkingTable {
		if r.runner != runnerName || r.source != source || r.models != nil && !r.models.MatchString(model) {
			continue
		}
		if !slices.Contains(r.levels, level) {
			return thinkingRow{}, fmt.Errorf("the thinking level %q cannot be set for %s on %s, which takes %s (%s)%s; choose one it takes, "+
				"or leave the level out and the model thinks as much as it does by itself", asked, shown, runnerName, strings.Join(r.levels, ", "), r.page, r.note)
		}
		return r, nil
	}
	return thinkingRow{}, fmt.Errorf("abcd knows no thinking level it can set for %s on %s, so it cannot run it at %q; "+
		"leave the level out and the model thinks as much as it does by itself", shown, runnerName, asked)
}

// withThinking is provider, the sealed configuration's provider member for a run
// on o's model, with level written beside the rest as a variant of that model,
// which args picks; provider as it stands for no level.
func (o *OpenCodeCLI) withThinking(provider map[string]any, level string) (map[string]any, error) {
	row, err := thinkingOf(OpenCode, o.source, o.model, level)
	if err != nil || level == "" {
		return provider, err
	}
	raw, err := json.Marshal(provider)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[string]any{}
	}
	name, model, _ := strings.Cut(o.model, "/")
	at := out
	for _, member := range []string{name, "models", model} {
		in, ok := at[member].(map[string]any)
		if !ok {
			in = map[string]any{}
			at[member] = in
		}
		at = in
	}
	at["variants"] = map[string]any{variantPrefix + level: row.options(level)}
	return out, nil
}

// thinks refuses level where opencode cannot pass it for o's model.
func (o *OpenCodeCLI) thinks(level string) error {
	_, err := thinkingOf(OpenCode, o.source, o.model, level)
	return err
}

// thinks refuses level where claude takes none, or not that one, for c's model,
// and where the settings it reads would have it run at another.
func (c *ClaudeCLI) thinks(level string) error {
	if _, err := thinkingOf(Claude, "", c.model, level); err != nil || level == "" {
		return err
	}
	_, model, _ := strings.Cut(c.model, "/")
	return claudeLevelHeld(model, level)
}

// claudeSwitches are the variables that turn a claude model's thinking off or
// hold it to a budget, where the model lets them.
var claudeSwitches = []string{"MAX_THINKING_TOKENS", "CLAUDE_CODE_DISABLE_THINKING", "CLAUDE_CODE_DISABLE_ADAPTIVE_THINKING"}

// claudeLevelHeld refuses while a setting claude reads outranks --effort for
// model, so a cell would run at another level than the one recorded: a level in
// its env, a cap below the level, and thinking turned off. An organisation's cap
// that its server alone holds is not seen here.
func claudeLevelHeld(model, level string) error {
	for _, place := range claudeSettingsRead() {
		raw, err := place.read()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		type capped struct {
			Most string `json:"maxEffortLevel"`
		}
		var s struct {
			capped
			Env    map[string]any    `json:"env"`
			Always *bool             `json:"alwaysThinkingEnabled"`
			Models map[string]capped `json:"modelSettings"`
		}
		path := fsutil.RedactHome(place.path)
		if err != nil || json.Unmarshal(raw, &s) != nil {
			return fmt.Errorf("%s cannot be read, so whether it changes claude's thinking level is not known", path)
		}
		most := s.Most
		// A cap on the model itself stands in place of the file's own, the lowest
		// where more than one name is the model's.
		own := ""
		for name, m := range s.Models {
			if m.Most != "" && sameClaudeModel(name, model) && (own == "" || slices.Index(EffortLevels, m.Most) < slices.Index(EffortLevels, own)) {
				own = m.Most
			}
		}
		if own != "" {
			most = own
		}
		set := ""
		switch at := s.Env["CLAUDE_CODE_EFFORT_LEVEL"]; {
		case at != nil && at != "" && at != level:
			set = "CLAUDE_CODE_EFFORT_LEVEL"
		case most != "" && slices.Index(EffortLevels, most) < slices.Index(EffortLevels, level):
			set = "maxEffortLevel"
		case !claudeAlways.MatchString(model):
			if s.Always != nil && !*s.Always {
				set = "alwaysThinkingEnabled"
			}
			for _, name := range claudeSwitches {
				if v := s.Env[name]; v != nil && v != "" {
					set = name
				}
			}
		}
		if set != "" {
			return fmt.Errorf("%s sets %s, which claude takes over the thinking level %s a cell is started at; take it out for the run, "+
				"or leave the level out", path, set, level)
		}
	}
	return nil
}

// sameClaudeModel reports whether name, as claude's settings spell a model,
// is model: its id, dated or not, or its family's alias.
func sameClaudeModel(name, model string) bool {
	bare := func(id string) string { return claudeSuffix.ReplaceAllString(id, "") }
	family, _, _ := strings.Cut(strings.TrimPrefix(model, "claude-"), "-")
	return bare(name) == bare(model) || bare(name) == family
}
