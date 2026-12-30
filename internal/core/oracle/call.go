package oracle

// call.go is one call through the OpenAI-compatible API adapter
// (itd-2609081951381895 criteria 1, 4 and 5): a role or a judgement type
// pointed at a listed model is sent the brief the host sub-agent would get,
// with its key resolved by name through internal/core/credential, the answer
// judged by the same output contract, and the call recorded as the provider,
// the model asked for and the model the provider reported.
//
// Dispatch (dispatch.go) sends a step whose route names a provider through
// it, instead of handing the step to the host (spc-2609251028149555, AC 3).
// The delegating verbs call Dispatch, and the setup's verification call
// reaches Call directly.

import (
	"context"
	"errors"
	"fmt"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// CallRecord is the per-call record the run record carries (criterion 5,
// adr-2609221009491186 Decision 5): the provider, the model asked for and the
// model the provider reported, side by side, so a substitution is visible, and
// the name of the credential the call used. It never carries a key or the
// brief.
//
// It carries both sides of the call (itd-166): the asked side beside the
// settings the receipt records as sent (the prompt's SHA-256 and the request
// fields the adapter added on its own), and the served side as the response
// named it (the upstream provider, the generation id, the finish reason, the
// token counts and the cost). Every string the provider supplied is scrubbed,
// cleaned and bounded by the adapter (openaiapi's admit). Unpinned lists each
// field of the fixed lists the call could not pin, with its reason.
type CallRecord struct {
	Provider string `json:"provider"`
	// API is the provider block's kind when it names one other than the
	// OpenAI-compatible kind (kinds.go), so a record of a block without an
	// api member is unchanged (dcn-2612100802429818).
	API           string `json:"api,omitempty"`
	ModelAsked    string `json:"model_asked"`
	ModelReported string `json:"model_reported"`
	// Credential is the name of the credential the call used, never its
	// value; empty for a provider that takes no key (itd-2609221017023290
	// criterion 5).
	Credential string `json:"credential,omitempty"`
	// PromptSHA256 is the SHA-256 of the rendered messages, never their text
	// (decision 5).
	PromptSHA256 string `json:"prompt_sha256"`
	// AdapterAdded names the request fields the adapter sent on its own
	// (the kind's AdapterAdded, kinds.go: openaiapi.StreamUsageField on an
	// OpenAI-compatible block that asks for usage in the stream), which are
	// not settings sent.
	AdapterAdded []string `json:"adapter_added"`
	// ServedProvider is the upstream provider an aggregator names as the one
	// that served the call; "" when the response names none.
	ServedProvider string `json:"served_provider"`
	// GenerationID is the response's own id; "" when it names none.
	GenerationID string `json:"generation_id"`
	// FinishReason is why the provider stopped; "" when it gave none.
	FinishReason string `json:"finish_reason"`
	// Usage is the token counts the response reported, nil when it reported
	// none; a count it did not report is listed in Unpinned.
	Usage *Usage `json:"usage"`
	// Counts is the counts as the adapter read them, a count not reported nil
	// and the total among them, for a caller that prices the call. It is not
	// part of the record as written.
	Counts *modelapi.Usage `json:"-"`
	// Cost is the usage member's cost, in credits; nil when not reported.
	Cost *Cost `json:"cost"`
	// Unpinned lists every field of the fixed lists the call could not pin.
	Unpinned []Unpinned `json:"unpinned"`
	// ProviderPin is the pin the call was sent with (pin.go): the routing
	// object as sent and the model's permanent slug; absent when the model is
	// not pinned, and the provider pin is then listed as not configured.
	ProviderPin *Pin `json:"provider_pin,omitempty"`
	// GenerationReadback is whether OpenRouter's generation record was read
	// into the served side: not_asked (the default, no request made), read,
	// or failed, with GenerationReadbackError saying why in abcd's words.
	// Absent only on a record written before the readback existed, which a
	// kept answer is re-emitted as, whole.
	GenerationReadback      string `json:"generation_readback,omitempty"`
	GenerationReadbackError string `json:"generation_readback_error,omitempty"`
	// UsageSource says whose token counts Usage holds once a generation
	// record was read: UsageNative when the record carried all four native
	// counts and they replaced the response's, UsageResponse when it did not
	// (a null count is not a count) and the response's were kept. Absent when
	// no record was read, and the counts are then the response's own.
	UsageSource string `json:"usage_source,omitempty"`
	// Attempts is every provider the generation record names as tried, in
	// its order, the one that served included, so a fallback shows as an
	// attempt before it; absent when no record was read.
	Attempts []openaiapi.Attempt `json:"attempts,omitempty"`
	// LocalPin is the local pin the call's model holds to on a server on this
	// machine (localpin.go), and LocalServed what the server reported when it
	// was probed before its first use; both absent on any other route.
	LocalPin    *LocalPin    `json:"local_pin,omitempty"`
	LocalServed *LocalServed `json:"local_served,omitempty"`
}

// CallRequest is one call: where it goes, the brief, the settings as sent and
// the output contract the answer is judged by.
type CallRequest struct {
	Target   Target
	Brief    modelapi.Brief
	Settings Settings
	// Contract is the output contract the host sub-agent's payload is judged
	// by; nil admits any answer.
	Contract func([]byte) error
}

// Call sends req through its target's provider and returns the answer the
// contract admitted and the call's record. It refuses before any call a
// target the configuration does not admit (Admit, again, so a target built
// anywhere but the read is held to the same rule) and a named key that
// resolves to nothing, because an unauthenticated call is never made. An
// answer whose reported model an oracle.denylist entry refuses is discarded:
// the provider substituted a model the configuration refuses, and the refusal
// names what it reported. A sink a modelapi.WithTopLogprobs option in opts
// carries has already run by then, inside the call, so what it was handed
// counts only when Call returns no error (judge.LogprobAdapter reads it
// after).
func (c *APIConfig) Call(ctx context.Context, creds credential.Source, req CallRequest, opts ...modelapi.Option) ([]byte, CallRecord, error) {
	t := req.Target
	if err := c.Admit(t.Provider, t.Model); err != nil {
		return nil, CallRecord{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(
			fmt.Errorf("oracle adapter: %s/%s is refused before any call: %w", t.Provider, t.Model, err)))
	}
	p := c.providers[t.Provider]
	key, err := resolveKey(creds, p)
	if err != nil {
		return nil, CallRecord{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(err))
	}
	payload, rec, err := complete(ctx, p, key, t.Model, req.Brief, req.Settings, req.Contract, c.denylist, opts...)
	if err != nil {
		// Decision 4: an ordinary call is never sent again without the
		// field; the refusal names the setting that stops asking.
		return nil, CallRecord{}, withStreamUsageSetting(err, p.Name)
	}
	rec.Credential = p.Key
	return payload, rec, nil
}

// withStreamUsageSetting adds to err, when the server refused a request's
// usage in the stream by name (openaiapi.ErrStreamUsage), the setting in the
// configured block of provider that stops asking for it. Any other error is
// returned as it is.
func withStreamUsageSetting(err error, provider string) error {
	if !errors.Is(err, openaiapi.ErrStreamUsage) {
		return err
	}
	return fmt.Errorf("%w; if this server does not take %s, set %s.%s.%s to false in %s, "+
		"and its calls are sent without it, their usage recorded as not reported when the answer carries none",
		err, openaiapi.StreamUsageField, apiKey, provider, streamUsageKey, layered.Config.MachineOrigin())
}

// resolveKey resolves a provider's key by name; a keyless block resolves to
// "" and sends none.
func resolveKey(creds credential.Source, p Provider) (string, error) {
	if p.Key == "" {
		return "", nil
	}
	if creds == nil {
		creds = credential.UserStore()
	}
	key, err := creds.Resolve(p.Key)
	switch {
	case errors.Is(err, credential.ErrNotSet):
		return "", fmt.Errorf("oracle adapter: provider %s names credential %q, which is not set on this machine, so no call is made; "+
			"`%s` explains where it can live and stores it", p.Name, p.Key, credential.Walkthrough(p.Key))
	case err != nil:
		return "", fmt.Errorf("oracle adapter: provider %s: %w", p.Name, err)
	}
	return key, nil
}

// LocalProviderKey is the key the block of provider names, resolved through
// creds (the person's store when nil), for a block whose base URL is on this
// machine alone; "" where the block names none, there is no such provider, or
// its base URL is not loopback, so a vendor's key never leaves through here.
// The error never carries the key.
func (c *APIConfig) LocalProviderKey(creds credential.Source, provider string) (string, error) {
	p, ok := c.providers[provider]
	if !ok || !modelapi.IsLocal(p.BaseURL) {
		return "", nil
	}
	return resolveKey(creds, p)
}

// complete is the one place a call is made: the client p's kind opens on the
// pinned base URL (kinds.go), the answer read, and the reported model held to
// oracle.denylist.
// The request asks for usage in the stream unless p's block turns that off,
// and a refusal of it is returned as the adapter gave it: Call names the
// setting that stops asking, and the setup's verification (Connect) asks
// once more without it. complete itself never sends the call a second time;
// the one request it may add is the generation readback, made only when p's
// block sets read_generation, the person's own choice on their machine, and
// only after the answer is admitted (pin.go).
//
// A model p's block pins is sent with its pin as OpenRouter's provider
// routing object (the OpenAI-compatible kind's client shapes the request so),
// and the record carries the pin on the asked side. A model a block on this
// machine pins is probed before its first use in the process and refused
// when the server reports otherwise (localpin.go); the call is
// self-contained, so no tool call is asked of the server.
func complete(ctx context.Context, p Provider, key, model string, brief modelapi.Brief, settings Settings,
	contract func([]byte) error, denylist []DenyEntry, opts ...modelapi.Option) ([]byte, CallRecord, error) {
	provider := p.Name
	k, err := kindOf(p)
	if err != nil {
		return nil, CallRecord{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(fmt.Errorf("oracle adapter: provider %s: %w", provider, err)))
	}
	client, err := k.Open(p, key, opts...)
	if err != nil {
		return nil, CallRecord{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(fmt.Errorf("oracle adapter: provider %s: %w", provider, err)))
	}
	var served *LocalServed
	if pin, ok := p.LocalPins[model]; ok {
		lp, ok := client.(localProber)
		if !ok {
			return nil, CallRecord{}, modelapi.OwnWords(fmt.Errorf("oracle adapter: provider %s pins %s on this machine, and its api kind %s has no local probe, "+
				"so nothing is sent", provider, model, k.Name))
		}
		if served, err = checkLocal(ctx, lp.prober(), p, pin, model, false, true); err != nil {
			return nil, CallRecord{}, err
		}
	}
	res, err := client.Complete(ctx, modelapi.Request{Model: model, Brief: brief, Settings: settings}, contract)
	if err != nil {
		return nil, CallRecord{}, fmt.Errorf("oracle adapter: provider %s, model %s: %w", provider, model, err)
	}
	if e, denied := Denied(denylist, res.ModelReported); denied {
		return nil, CallRecord{}, fmt.Errorf("oracle adapter: provider %s was asked for %s and reported answering with %s, "+
			"which %s refuses (%s, from %s); the answer is discarded", provider, model, res.ModelReported, denylistKey, e.Pattern, e.Origin)
	}
	rb := readback{state: ReadbackNotAsked}
	if p.ReadGeneration {
		rb = readGeneration(ctx, client, p, res)
	}
	source := ""
	if rb.gen != nil {
		res, source = withGeneration(res, *rb.gen)
	}
	rec := callRecord(p, brief, settings, res, served)
	rec.GenerationReadback, rec.GenerationReadbackError = rb.state, rb.reason
	rec.UsageSource = source
	if rb.gen != nil {
		rec.Attempts = append([]openaiapi.Attempt{}, rb.gen.Attempts...)
	}
	return res.Content, rec, nil
}

// callRecord is the call's both sides, built from the request this layer sent
// and the response the adapter read, with what a server on this machine
// reported when it was probed (served, nil on any other route): nothing in
// it was asked of the model, and building it sends nothing (criterion 8).
//
// The fields the adapter added, and whether the route is on this machine, are
// p's kind's to say (kinds.go): complete has resolved the kind before any
// call, so a kind the registry does not hold never reaches here, and would
// read as adding nothing on a route off this machine.
func callRecord(p Provider, brief modelapi.Brief, settings Settings, res modelapi.Result, served *LocalServed) CallRecord {
	rec := CallRecord{Provider: p.Name, API: p.API, ModelAsked: res.ModelAsked, ModelReported: res.ModelReported,
		PromptSHA256: modelapi.PromptSHA256(brief), AdapterAdded: []string{},
		ServedProvider: res.Provider, GenerationID: res.GenerationID, FinishReason: res.FinishReason,
		Counts: res.Usage, GenerationReadback: ReadbackNotAsked}
	local := false
	if k, err := kindOf(p); err == nil {
		rec.AdapterAdded = append(rec.AdapterAdded, k.AdapterAdded(p)...)
		local = k.Local(p)
	}
	var un Unpin
	// The asked side: the model and the prompt are always the call's own, and
	// the provider pin is the block's for the model, when it sets one
	// (pin.go). No setting names an effort or a context variant, and a
	// sampling setting not sent leaves the server's default, whatever it is.
	if pin, ok := p.pin(res.ModelAsked); ok {
		rec.ProviderPin = &pin
	}
	un.Unless(rec.ProviderPin != nil, AskedProviderPin, NotConfigured)
	for _, s := range []struct {
		f    Field
		name string
	}{{AskedTemperature, "temperature"}, {AskedTopP, "top_p"}, {AskedSeed, "seed"}} {
		_, sent := settings[s.name]
		un.Unless(sent, s.f, NotConfigured)
	}
	// A route to this machine lists its local fields, and a local pin's
	// context is the context asked for (localpin.go).
	if pin, ok := p.LocalPins[res.ModelAsked]; ok {
		rec.LocalPin, rec.LocalServed = &pin, served
	}
	un.Add(AskedEffort, NotConfigured)
	if local {
		LocalContext(&un, rec.LocalPin, served)
	} else {
		un.Add(AskedContext, NotConfigured)
	}
	un.Add(AskedHarnessVersion, NotReported)
	if local {
		LocalAsked(&un, rec.LocalPin, served)
	}
	// The served side: the adapter refuses an answer that names no model, so
	// the model is always the provider's own report.
	un.Unless(res.Provider != "", ServedProvider, NotReported)
	un.Unless(res.GenerationID != "", ServedGenerationID, NotReported)
	un.Unless(res.FinishReason != "", ServedFinishReason, NotReported)
	u := res.Usage
	un.Unless(u != nil && u.PromptTokens != nil, ServedPromptTokens, NotReported)
	un.Unless(u != nil && u.CompletionTokens != nil, ServedCompletionTokens, NotReported)
	un.Unless(u != nil && u.ReasoningTokens != nil, ServedReasoningTokens, NotReported)
	un.Unless(u != nil && u.CachedTokens != nil, ServedCacheReadTokens, NotReported)
	un.Unless(u != nil && u.CacheWriteTokens != nil, ServedCacheWriteTokens, NotReported)
	un.Unless(u != nil && u.Cost != nil, ServedCost, NotReported)
	if local {
		LocalServedList(&un, served)
	}
	if u == nil {
		rec.Unpinned = un.List()
		return rec
	}
	deref := func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	}
	// The counts are recorded when any of them read; a usage member that
	// carried only a cost leaves Usage nil, as one that carried nothing does.
	if u.PromptTokens != nil || u.CompletionTokens != nil || u.ReasoningTokens != nil || u.CachedTokens != nil || u.CacheWriteTokens != nil {
		rec.Usage = &Usage{PromptTokens: deref(u.PromptTokens), CompletionTokens: deref(u.CompletionTokens),
			ReasoningTokens: deref(u.ReasoningTokens), CacheReadTokens: deref(u.CachedTokens), CacheWriteTokens: deref(u.CacheWriteTokens)}
	}
	if u.Cost != nil {
		rec.Cost = &Cost{Amount: *u.Cost, Unit: CostCredits}
	}
	rec.Unpinned = un.List()
	return rec
}
