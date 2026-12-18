package runner

// sides.go is what a runner records of both sides of a run (itd-166): the
// model it passed the harness and the prompt it handed it, beside what the
// harness's events say answered, with the token counts and the cost they
// carry. The vocabulary (the fixed field lists, the reasons, the usage
// and the cost) is internal/core/oracle's, shared with the provider adapter's
// record, so two runs compare field by field whatever routes they took.
//
// A harness computes the cost it reports from its own price table, so a
// runner's cost is listed as computed by the harness, never as the
// provider's. Nothing here asks the model about itself: every value is the
// runner's own or read from the harness's event stream.

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxHarnessText bounds one string a harness supplied to a record: a served
// model, provider, finish reason or version.
const maxHarnessText = 128

// maxServedModels bounds the served models one run records.
const maxServedModels = 16

// Sides is both sides of a run as a runner records them. Every string the
// harness supplied is cleaned and bounded (cleanHarness) before it is set.
type Sides struct {
	// ModelAsked is the model the runner passed the harness, "" when it
	// passed none and the harness chose.
	ModelAsked string `json:"model_asked,omitempty"`
	// EffortAsked is the effort the runner passed the harness, the effort of
	// the class the role was launched at; "" when it passed none.
	EffortAsked string `json:"effort_asked,omitempty"`
	// ServedModels is every model the harness says served the run (claude's
	// per-model usage), sorted; empty when it names none.
	ServedModels []string `json:"served_models,omitempty"`
	// ServedProvider is the provider the harness names as serving the
	// canonical model, "" when it names none.
	ServedProvider string `json:"served_provider,omitempty"`
	// FinishReason is why the run's last turn stopped, as the harness says.
	FinishReason string `json:"finish_reason,omitempty"`
	// HarnessVersion is the harness's own version, as it reports it.
	HarnessVersion string `json:"harness_version,omitempty"`
	// PromptSHA256 is the SHA-256 of the prompt the runner handed the harness
	// (prompt), never its text; the brief it names is the run's own file.
	PromptSHA256 string `json:"prompt_sha256,omitempty"`
	// Usage and Cost are the run's token counts and cost, nil when the
	// harness reported none. Each count is the harness's own: claude's
	// input_tokens and opencode's input exclude the cached prompt tokens,
	// which are counted apart.
	Usage *oracle.Usage `json:"usage,omitempty"`
	Cost  *oracle.Cost  `json:"cost,omitempty"`
	// Unpinned lists every field of the fixed lists the run could not pin.
	Unpinned []oracle.Unpinned `json:"unpinned,omitempty"`
	// ProviderPin is the pin the run's opencode was pointed at, and
	// PinConfigSHA256 the SHA-256 of the sealed configuration that carried it
	// (pin.go); empty when the run was not pinned. It is what was configured,
	// not what reached OpenRouter, so Unpinned lists it as not verified. The
	// file also names the run's own folders (opencode_grant.go), so the SHA-256
	// of one pin differs from run to run.
	ProviderPin     *oracle.Pin `json:"provider_pin,omitempty"`
	PinConfigSHA256 string      `json:"pin_config_sha256,omitempty"`
	// LocalPin is the local pin of a run routed to a model on this machine
	// (oracle.LocalPin, iss-2610161734428291), and LocalServed what the
	// server reported when it was probed before the run; both absent on any
	// other route. LocalServed describes the probe, not the run: opencode
	// can still be pointed at another server (askedUnpinned), so the local
	// fields stay not verified. PinConfigSHA256 is then the sealed
	// configuration that pointed opencode at the probed server.
	LocalPin    *oracle.LocalPin    `json:"local_pin,omitempty"`
	LocalServed *oracle.LocalServed `json:"local_served,omitempty"`
	// Local says the route's provider is a block on this machine, so the
	// record lists the local fields (iss-2610171545099084). A harness's
	// output cannot say so; the configuration does.
	Local bool `json:"local,omitempty"`
}

// StoppedShort reports whether the harness says the run's last turn ended before its
// writer finished it: a limit on what it may write or read, a provider's filter or
// refusal, or an error. A reason it does not list, and no reason, say nothing of the
// kind; the harnesses and providers each spell these in their own way.
func (s Sides) StoppedShort() bool {
	switch strings.ToLower(strings.ReplaceAll(s.FinishReason, "-", "_")) {
	case "length", "max_tokens", "max_output_tokens", "model_context_window_exceeded",
		"content_filter", "refusal", "error":
		return true
	}
	return false
}

// HitOutputLimit reports whether the harness says the run's last turn ended at a limit
// on what the model may write in one turn (opencode asks for 32000 where the model's
// configuration names none), as against a turn the provider filtered or refused or the
// context filled.
func (s Sides) HitOutputLimit() bool {
	switch strings.ToLower(strings.ReplaceAll(s.FinishReason, "-", "_")) {
	case "length", "max_tokens", "max_output_tokens":
		return true
	}
	return false
}

// RecordOf is the route record of a role ran ran, routed to asked, whose
// harness answered ans: the served model as the canonical one, and both sides
// beside it.
func RecordOf(asked, ran string, ans Answer) RouteRecord {
	return RouteRecord{Asked: asked, Ran: ran, Model: ans.Model, Sides: ans.Sides}
}

// promptSHA256 is the hash of the prompt a route hands req's role.
func promptSHA256(req Request) string {
	sum := sha256.Sum256([]byte(prompt(req)))
	return hex.EncodeToString(sum[:])
}

// cleanHarness bounds a string a harness supplied and percent-encodes any
// hidden or control rune, so it is recorded but cannot reorder or escape the
// record it lands in.
func cleanHarness(s string) string {
	s = termsafe.EncodeHiddenRunes(s)
	if len(s) > maxHarnessText {
		cut := maxHarnessText
		for cut > 0 && s[cut]&0xC0 == 0x80 {
			cut--
		}
		s = s[:cut] + "..."
	}
	return s
}

// askedUnpinned lists the asked side's fields neither command-line runner
// can pin: no sampling setting, seed or context variant is passed to a
// harness (each is the harness's or the owner's configuration); an effort is
// passed only where the role runs at a class, and is then not verified, or
// not passed where the runner cannot pass one; nor, when the runner passed
// none, a model, nor a provider pin unless the run was
// pointed at one (an opencode run to a pinned model, pin.go). A pin a run was
// pointed at is listed as not verified beside the pin the record carries:
// the harness was handed it, and nothing it returns shows it reached the
// provider. A route to a model on this machine lists the local fields too:
// not configured without a local pin, and with one, each the server did not
// confirm not verified; the pin's context is then the context asked for.
// unpassed says the request asked for an effort this runner has no way to
// pass; it is a fact of the launch, not of the record, so the record keeps
// only the not passed it lists.
func askedUnpinned(un *oracle.Unpin, s Sides, unpassed bool) {
	un.Unless(s.ModelAsked != "", oracle.AskedModel, oracle.NotConfigured)
	if s.ProviderPin != nil {
		un.Add(oracle.AskedProviderPin, oracle.NotVerified)
	} else {
		un.Add(oracle.AskedProviderPin, oracle.NotConfigured)
	}
	for _, f := range []oracle.Field{oracle.AskedTemperature, oracle.AskedTopP, oracle.AskedSeed} {
		un.Add(f, oracle.NotConfigured)
	}
	switch {
	case s.EffortAsked != "":
		un.Add(oracle.AskedEffort, oracle.NotVerified)
	case unpassed:
		un.Add(oracle.AskedEffort, oracle.NotPassed)
	default:
		un.Add(oracle.AskedEffort, oracle.NotConfigured)
	}
	if s.Local && s.LocalPin != nil {
		// opencode merges ~/.opencode/opencode.json after the sealed
		// configuration (pin.go), and an entry there can point the provider
		// at another server than the one probed: what the probe confirmed is
		// not shown to be what served the run, as a provider pin on this
		// path is not.
		un.Add(oracle.AskedContext, oracle.NotVerified)
	} else if s.Local {
		oracle.LocalContext(un, s.LocalPin, s.LocalServed)
	} else {
		un.Add(oracle.AskedContext, oracle.NotConfigured)
	}
	un.Unless(s.PromptSHA256 != "", oracle.AskedPromptSHA256, oracle.NotReported)
	un.Unless(s.HarnessVersion != "", oracle.AskedHarnessVersion, oracle.NotReported)
	switch {
	case s.Local && s.LocalPin != nil:
		for _, f := range oracle.LocalFields {
			un.Add(f, oracle.NotVerified)
		}
	case s.Local:
		oracle.LocalAsked(un, s.LocalPin, s.LocalServed)
	}
}

// counted is which of a usage's counts the harness reported.
type counted struct {
	prompt, completion, reasoning, cacheRead, cacheWrite bool
}

// servedUnpinned lists the served side's fields the run could not pin, for a
// harness that reports the counts have names and computes the cost itself.
func servedUnpinned(un *oracle.Unpin, model string, s Sides, c counted) {
	un.Unless(model != "", oracle.ServedModel, oracle.NotReported)
	un.Unless(s.ServedProvider != "", oracle.ServedProvider, oracle.NotReported)
	// Neither harness names a generation id for the run: a run is many
	// generations, and their ids are not in the events read.
	un.Add(oracle.ServedGenerationID, oracle.NotReported)
	un.Unless(s.FinishReason != "", oracle.ServedFinishReason, oracle.NotReported)
	un.Unless(c.prompt, oracle.ServedPromptTokens, oracle.NotReported)
	un.Unless(c.completion, oracle.ServedCompletionTokens, oracle.NotReported)
	un.Unless(c.reasoning, oracle.ServedReasoningTokens, oracle.NotReported)
	un.Unless(c.cacheRead, oracle.ServedCacheReadTokens, oracle.NotReported)
	un.Unless(c.cacheWrite, oracle.ServedCacheWriteTokens, oracle.NotReported)
	if s.Cost != nil {
		un.Add(oracle.ServedCost, oracle.HarnessComputed)
	} else {
		un.Add(oracle.ServedCost, oracle.NotReported)
	}
	if s.Local {
		oracle.LocalServedList(un, s.LocalServed)
	}
}
