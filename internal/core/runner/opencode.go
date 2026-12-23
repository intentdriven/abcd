package runner

// opencode.go is the opencode runner (spc-2609221533057881 scope 2): run mode
// with raw JSON events, the repository as its directory and the brief
// attached, sealed against the repository it runs in (ruling OC1 of
// 2026-10-02), the nearest the harness offers to the claude CLI's bare mode:
//
//   - --pure: no external plugins, so a plugin the repository configures does
//     not run;
//   - OPENCODE_DISABLE_PROJECT_CONFIG=1: no project configuration, so the
//     repository's opencode.json and .opencode/ (settings, agents, commands,
//     skills) and its instruction files (AGENTS.md) are not read;
//   - OPENCODE_DISABLE_CLAUDE_CODE=1: no CLAUDE.md and no .claude/ skills;
//   - OPENCODE_DISABLE_EXTERNAL_SKILLS=1: no skills from the other agents'
//     directories (.agents/).
//
// OPENCODE_DISABLE_PROJECT_CONFIG is read from opencode's source, not its
// documentation, which does not list it (github.com/anomalyco/opencode,
// flag.ts, config.ts and instruction.ts, read 2026-10-02); the other two are
// in both. The owner's global configuration still applies: it names the model
// and the server, and is the person's own. Permissions are left at that
// configuration too, but for one thing (dcn-2612160133564383): every run reads
// a configuration sealed for it that lets it reach the folders its own brief
// and receipt sit in, and no other folder outside its directory, never over a
// denial of the person's, and that hands any other refusal to the model as the
// tool call's error instead of ending the session (opencode_grant.go). abcd
// does not pass the flag that approves every request unasked. A model-matrix
// cell's run is also denied the task tool, and names the agent it works as, the
// person's default_agent or build (opencode_grant.go).
//
// The runner reaches opencode through run mode only; its server's session
// endpoints, where a server is already up, are a later adapter.
//
// Run mode's JSON events name no model (opencode 1.18.31: tool_use,
// step_start, step_finish, text, reasoning and error), so a run's served model
// is not reported and is recorded so, never as the model the runner asked for
// (itd-166 decision 6, iss-2610161709506207). Its step-finish events carry
// each step's tokens and the cost opencode computed, which a run sums. Run
// mode emits the run's own session's events only, so a sub-agent's steps are
// not among them and the sums are a floor wherever a run gave work to one; a
// model-matrix cell's run cannot (opencode_grant.go).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// openCodeSeal is the environment every opencode launch is sealed with, set
// over whatever the parent's environment holds for the same names. Its bare
// names take the configuration and permission variables (personsConfigVars)
// out of the launch: one set and not empty has already refused the run
// (personsOpenCodeConfig), and one set empty is removed, so none reaches
// opencode; every run then sets OPENCODE_CONFIG to its own sealed file.
var openCodeSeal = append([]string{
	"OPENCODE_DISABLE_PROJECT_CONFIG=1",
	"OPENCODE_DISABLE_CLAUDE_CODE=1",
	"OPENCODE_DISABLE_EXTERNAL_SKILLS=1",
}, personsConfigVars...)

// OpenCodeCLI is the opencode runner.
type OpenCodeCLI struct {
	// model is the model route, <provider>/<model> as opencode spells it too,
	// or "" for the harness's own default.
	model string
	// pin is the machine's pin for the model, nil when it sets none: a
	// pinned run reads it from a sealed configuration of its own (pin.go).
	pin *oracle.Pin
	// local says the model's provider is a block on this machine, and
	// localPin is the machine's local pin for it, nil when it sets none: a
	// pinned local run is probed first (probe) and pointed at the probed
	// server, localBase, through a sealed configuration (pin.go).
	local     bool
	localPin  *oracle.LocalPin
	localBase string
	// source is what the model's calls reach, as the thinking table names it
	// (thinkingSource).
	source string
	probe  func(context.Context) (*oracle.LocalServed, error)
	// cell says the run is a model-matrix cell's, which is given no sub-agent
	// (opencode_grant.go).
	cell bool
	// key is the one key a model-matrix cell's run is handed (cellkey.go), nil
	// for none and for every launch outside a cell.
	key    *handedKey
	launch launcher
}

// newOpenCode returns the opencode runner asking for model, a
// <provider>/<model> route the configuration admitted, or "".
func newOpenCode(model string) *OpenCodeCLI {
	return &OpenCodeCLI{model: model, launch: defaultLauncher()}
}

// Name is the route's name.
func (*OpenCodeCLI) Name() string { return OpenCode }

// args is the run's arguments; agent names the agent it works as, "" for the
// one opencode chooses.
func (o *OpenCodeCLI) args(req Request, agent string) []string {
	a := []string{"run", "--format=json", "--pure", "--dir=" + req.Dir, "--file=" + req.Brief}
	if agent != "" {
		a = append(a, "--agent="+agent)
	}
	if m := req.modelOr(o.model); m != "" {
		a = append(a, "--model="+m)
	}
	if req.Thinking != "" {
		a = append(a, "--variant="+variantPrefix+req.Thinking)
	}
	return append(a, "--", prompt(req))
}

// Run runs the role through opencode.
func (o *OpenCodeCLI) Run(ctx context.Context, req Request) (_ Answer, _ []byte, err error) {
	started := false
	defer func() {
		if !started {
			unstarted(err)
		}
	}()
	if err := req.check(); err != nil {
		return Answer{}, nil, err
	}
	if err := o.thinks(req.Thinking); err != nil {
		return Answer{}, nil, fmt.Errorf("runner: %w", err)
	}
	// A parent that names a configuration for opencode is refused before
	// anything is written or launched, pinned or not (pin.go).
	pinned := o.pin != nil || o.localPin != nil
	if err := personsOpenCodeConfig(pinned); err != nil {
		return Answer{}, nil, err
	}
	bin, err := o.launch.admit(OpenCode, "opencode", req.Dir, req.Checkout)
	if err != nil {
		return Answer{}, nil, err
	}
	var served *oracle.LocalServed
	if o.localPin != nil {
		// A local pin's server is probed before anything is written or
		// launched.
		if served, err = o.probeLocal(ctx); err != nil {
			return Answer{}, nil, err
		}
	}
	// Every run reads a configuration made for it alone: its grant, a pinned
	// run's pin (pin.go) and the thinking level chosen for it (thinking.go).
	cfg, err := o.sealedConfig(req.Thinking)
	if err != nil {
		return Answer{}, nil, err
	}
	sealed, err := o.seal(req, cfg)
	if err != nil {
		return Answer{}, nil, err
	}
	defer os.RemoveAll(sealed.dir)
	seal := sealed.env()
	// A cell's run names the agent it works as, and the rules asked for are
	// that agent's (opencode_grant.go).
	asked, named := buildAgent, ""
	if o.cell {
		if named, err = o.defaultAgent(ctx, bin, seal, req.Dir); err != nil {
			return Answer{}, nil, err
		}
		asked = named
	}
	// The folders the run must reach outside its directory, and the tool a
	// cell's run must be without (opencode_grant.go).
	if folders := handoffFolders(req); len(folders) > 0 || o.cell {
		agent, err := o.rules(ctx, bin, seal, req.Dir, asked)
		if err != nil {
			return Answer{}, nil, err
		}
		give, err := grants(folders, agent.Permission)
		if err != nil {
			return Answer{}, nil, err
		}
		if len(give) > 0 {
			if cfg.Permission == nil {
				cfg.Permission = map[string]map[string]string{}
			}
			maps.Copy(cfg.Permission, give)
			if err := sealed.write(cfg); err != nil {
				return Answer{}, nil, err
			}
			if agent, err = o.rules(ctx, bin, seal, req.Dir, asked); err != nil {
				return Answer{}, nil, err
			}
			if err := granted(folders, agent.Permission); err != nil {
				return Answer{}, nil, err
			}
		}
		if o.cell {
			if err := undelegated(agent); err != nil {
				return Answer{}, nil, err
			}
		}
	}
	version := ""
	if pinned {
		// Only a pinned run records its configuration and opencode's version.
		version = o.version(ctx, bin, seal, req.Dir)
	}
	run := o.launch
	if o.key != nil {
		// The file is as the run will read it, so opencode is asked now where
		// the key would go, and the run alone is started with it.
		if err := o.keyAddress(ctx, bin, seal, req.Dir, req.Thinking); err != nil {
			return Answer{}, nil, err
		}
		run.carry = o.key.carry
	}
	spend := newSpendTap(req.Spend, openCodeSpend)
	run.stdoutTap = tapped(run.stdoutTap, spend)
	// What the launch names is looked at before it starts and after it ends
	// (notrun.go).
	names := namedPathsOf(req)
	started = true
	req.Spend.started()
	res, err := run.run(ctx, OpenCode, bin, o.args(req, named), searchPathSealed(seal, req), req.Dir, req.timeout())
	spend.Close()
	transcript := res.transcript()
	if err != nil {
		var fl *Failure
		if errors.As(err, &fl) {
			if errors.Is(err, ErrKilled) {
				// Each finished step carries its own cost: what the killed
				// run spent is their sum (iss-2611021751406429).
				fl.Spent = spendOf(openCodeSpent(res.stdout))
			}
			keepOpenCodeSeen(fl, res)
		}
		return Answer{}, transcript, err
	}
	ans, err := parseOpenCode(res.stdout)
	if err != nil {
		var fl *Failure
		if errors.As(err, &fl) {
			keepOpenCodeSeen(fl, res)
		}
		return Answer{}, transcript, err
	}
	if on := openCodeEndedOn(req, res.stdout); on != "" && names.stand() {
		ans.endedOn = on
	}
	ans.refusedOn = openCodeRefusedOn(res.stdout)
	ans.ModelAsked, ans.PromptSHA256 = req.modelOr(o.model), promptSHA256(req)
	// opencode's --variant selects a provider's own reasoning variant, whose
	// names differ by provider, so no class's effort is passed through it
	// (itd-2611101419006280 criterion 12): the record says it was not passed.
	// The level a person chose is a variant abcd wrote for the run.
	unpassed := req.Effort != ""
	ans.EffortAsked = req.Thinking
	ans.Local = o.local
	if o.pin != nil {
		pin := *o.pin
		ans.ProviderPin, ans.PinConfigSHA256, ans.HarnessVersion = &pin, sealed.sha256, version
	}
	if o.localPin != nil {
		pin := *o.localPin
		ans.LocalPin, ans.LocalServed, ans.PinConfigSHA256, ans.HarnessVersion = &pin, served, sealed.sha256, version
	}
	var un oracle.Unpin
	askedUnpinned(&un, ans.Sides, unpassed)
	servedUnpinned(&un, ans.Model, ans.Sides, ans.counted)
	ans.Unpinned = un.List()
	return ans, transcript, nil
}

// openCodeEvent is the part of a run-mode JSON event the runner reads.
type openCodeEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
	Part      struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"part"`
}

// openCodeStep is the metering of a step_finish event's part: why the step
// stopped, the cost opencode computed and the step's tokens. It is read
// leniently and apart from openCodeEvent, so a field of an unexpected shape
// is a detail not reported, never an unparsable run.
type openCodeStep struct {
	Part struct {
		Reason string   `json:"reason"`
		Cost   *float64 `json:"cost"`
		Tokens *struct {
			Input     *int `json:"input"`
			Output    *int `json:"output"`
			Reasoning *int `json:"reasoning"`
			Cache     struct {
				Read  *int `json:"read"`
				Write *int `json:"write"`
			} `json:"cache"`
		} `json:"tokens"`
	} `json:"part"`
}

// meterOpenCode adds one step_finish event's metering to ans: its tokens and
// cost summed onto the run's, its reason the run's finish reason until a
// later step's replaces it.
func meterOpenCode(ans *Answer, line []byte) {
	var st openCodeStep
	if json.Unmarshal(line, &st) != nil {
		return
	}
	p := st.Part
	if p.Reason != "" {
		ans.FinishReason = cleanHarness(p.Reason)
	}
	// A step's cost is summed when it is readable (oracle.ReadableCost); a
	// sum that stops being finite is dropped, not reported for the rest of
	// the run, since +Inf is no cost and no record can write it.
	if p.Cost != nil && !ans.costLost && oracle.ReadableCost(*p.Cost) {
		sum := *p.Cost
		if ans.Cost != nil {
			sum += ans.Cost.Amount
		}
		if oracle.ReadableCost(sum) {
			ans.Cost = &oracle.Cost{Amount: sum, Unit: oracle.CostUSD}
		} else {
			ans.Cost, ans.costLost = nil, true
		}
	}
	t := p.Tokens
	if t == nil {
		return
	}
	if ans.Usage == nil {
		ans.Usage = &oracle.Usage{}
	}
	// A count is summed when present and not negative; a sum that would
	// overflow is unreadable, zeroed and not reported for the rest of the run.
	add := func(sum *int, n *int, seen, lost *bool) {
		switch {
		case *lost || n == nil || *n < 0:
		case *sum > math.MaxInt-*n:
			*sum, *seen, *lost = 0, false, true
		default:
			*sum += *n
			*seen = true
		}
	}
	c, l := &ans.counted, &ans.lost
	add(&ans.Usage.PromptTokens, t.Input, &c.prompt, &l.prompt)
	add(&ans.Usage.CompletionTokens, t.Output, &c.completion, &l.completion)
	add(&ans.Usage.ReasoningTokens, t.Reasoning, &c.reasoning, &l.reasoning)
	add(&ans.Usage.CacheReadTokens, t.Cache.Read, &c.cacheRead, &l.cacheRead)
	add(&ans.Usage.CacheWriteTokens, t.Cache.Write, &c.cacheWrite, &l.cacheWrite)
}

// openCodeSpent reads what a killed opencode run spent: the tokens and cost
// of every step it finished, each line read leniently, so a line cut short by
// the kill drops nothing the others show (iss-2611021751406429).
func openCodeSpent(out []byte) Answer {
	var ans Answer
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		var ev openCodeEvent
		if len(line) == 0 || json.Unmarshal(line, &ev) != nil || ev.Type != "step_finish" {
			continue
		}
		meterOpenCode(&ans, line)
	}
	return ans
}

// openCodeError is the part of a run-mode error event that says what the
// model service answered. opencode 1.18.31 emits a session's error as
// {"type":"error",...,"error":<the error's toObject()>}, {name, data}, and an
// APIError's data names the HTTP status as statusCode, a number, after
// opencode's own retries of a 5xx (cli/cmd/run.ts, session/retry.ts and
// core/v1/session.ts, read at tag v1.18.31). It is read leniently and apart
// from openCodeEvent, so an error of another shape names no status, never an
// unparsable run.
type openCodeError struct {
	Error struct {
		Data struct {
			StatusCode *int `json:"statusCode"`
		} `json:"data"`
	} `json:"error"`
}

// openCodeSeen is what a failed opencode launch showed, nil when its stream
// carries no error event: only that event speaks of the model service. Its
// status is the last error event's that names one, and its spend is whether
// any finished step shows tokens or a cost above zero. Run mode reports none
// of its own retries, so Retries stays zero.
func openCodeSeen(res procResult) *HarnessSeen {
	var s *HarnessSeen
	for _, line := range bytes.Split(res.stdout, []byte("\n")) {
		line = bytes.TrimSpace(line)
		var ev openCodeEvent
		if len(line) == 0 || json.Unmarshal(line, &ev) != nil || ev.Type != "error" {
			continue
		}
		if s == nil {
			first, _, _ := strings.Cut(string(bytes.TrimSpace(res.stderr)), "\n")
			s = &HarnessSeen{ExitCode: res.exit, Shape: claudeShape(res.stdout), Stderr: first, SilentFor: res.silent}
		}
		var e openCodeError
		if json.Unmarshal(line, &e) == nil {
			if c := e.Error.Data.StatusCode; c != nil && *c >= 100 && *c <= 599 {
				s.APIStatus = strconv.Itoa(*c)
			}
		}
	}
	if s != nil {
		s.Spent = openCodeMeasuredSpend(openCodeSpent(res.stdout))
	}
	return s
}

// openCodeMeasuredSpend reports whether a run's summed steps show tokens or a
// cost above zero.
func openCodeMeasuredSpend(ans Answer) bool {
	if ans.Cost != nil && ans.Cost.Amount > 0 {
		return true
	}
	u := ans.Usage
	return u != nil && (u.PromptTokens > 0 || u.CompletionTokens > 0 || u.ReasoningTokens > 0 ||
		u.CacheReadTokens > 0 || u.CacheWriteTokens > 0)
}

// keepOpenCodeSeen puts what a failed opencode launch's error event showed on
// its failure, naming the status in abcd's words, so a provider down or
// throttling (5xx, 429) before the run began reads as one
// (Failure.ProviderDown), and whether its model had worked. A failure whose
// stream carries no error event is told nothing else.
func keepOpenCodeSeen(fl *Failure, res procResult) {
	fl.Worked = openCodeWorked(res.stdout) || errors.Is(fl, ErrSpendCap) && atWork(OpenCode, res.stdout)
	s := openCodeSeen(res)
	if s == nil {
		return
	}
	fl.Seen = s
	if s.APIStatus != "" {
		fl.Detail += "; its error event names API status " + s.APIStatus
	}
}

// parseOpenCode reads the event stream: one JSON object per line. An error
// event is a refusal; a line that is not an event, or a stream with no text
// and no finished step, is unparsable. The last text part is the final
// message.
func parseOpenCode(out []byte) (Answer, error) {
	var ans Answer
	seen := false
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var ev openCodeEvent
		if json.Unmarshal(line, &ev) != nil || ev.Type == "" {
			return Answer{}, fail(OpenCode, ReasonUnparsable, "a line of its output is not a JSON event")
		}
		if ans.SessionID == "" && ev.SessionID != "" {
			ans.SessionID = ev.SessionID
		}
		switch ev.Type {
		case "error":
			return Answer{}, fail(OpenCode, ReasonRefused, "it reported an error event")
		case "text":
			ans.Text = ev.Part.Text
			seen = true
		case "step_finish":
			seen = true
			meterOpenCode(&ans, line)
		}
	}
	if !seen {
		return Answer{}, fail(OpenCode, ReasonUnparsable, "its output carries no text and no finished step")
	}
	return ans, nil
}
