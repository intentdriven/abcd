// Package modelapi is the model-API seam (itd-2612081243126597,
// spc-2612081304326083): the neutral types every model API adapter speaks,
// so the oracle's single-call steps reach a model through one interface
// whatever protocol carries the call. It follows internal/adapter/hosting's
// shape: the core consumes the interface, and a protocol is one
// implementation of it.
//
// What is here is what does not depend on a protocol: the brief, the request
// as the caller asks it, the result and usage an answer is read into, the
// log-probability ask, the call limits a caller may set, and the sentinels a
// caller acts on when no answer arrived. Each adapter keeps its own wire,
// defaults and protocol-only capabilities (model listing, a provider's
// routing object, usage in the stream), reached by the caller through a type
// assertion on the adapter, never through Client.
//
// What every protocol's network path shares is here too, stated once so no
// adapter keeps a copy that can drift (spc-2612081304326083 step 3): the
// key scrub (scrub.go), and the redirect-refusing client, the call limits and
// the wording of a call that ended without an answer (wire.go).
//
// It uses the standard library and abcd's own termsafe and jsonstrict
// packages, and makes no call of its own.
package modelapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"time"
)

// Brief is what the host sub-agent is given, in the two roles every protocol
// has: Instructions is the agent's prompt (the system message, or a system
// instruction) and Input is the request the verb emitted for it (the user
// turn).
type Brief struct {
	Instructions string
	Input        string
}

// Request is one call as the caller asks it: the model, the brief and the
// settings as sent. Settings are JSON scalars keyed by a setting's name; an
// adapter refuses one its protocol does not take before any call.
type Request struct {
	Model    string
	Brief    Brief
	Settings map[string]json.RawMessage
}

// Result is one validated answer: the document the output contract admitted,
// the model asked for, and the model the provider reported (bounded, with any
// hidden or control rune percent-encoded), so a substitution is visible.
type Result struct {
	Content       []byte
	ModelAsked    string
	ModelReported string
	// FinishReason is why the provider stopped ("stop", "length"), bounded
	// and cleaned like the model; empty when it gave none.
	FinishReason string
	// GenerationID is the answer's own id (OpenRouter's gen-..., OpenAI's
	// chatcmpl-...), and Provider the upstream provider an aggregator names
	// as the one that served it. Each is the provider's own text, bounded and
	// cleaned like the model; empty when the answer names none.
	GenerationID string
	Provider     string
	// Usage is the token count the provider reported, nil when it sent none.
	Usage *Usage
}

// Usage is the token count a provider reports with its answer. Every count
// is a pointer: nil is a count the provider did not report, or reported in a
// shape the adapter could not read, never a zero it did.
type Usage struct {
	PromptTokens     *int `json:"prompt_tokens,omitempty"`
	CompletionTokens *int `json:"completion_tokens,omitempty"`
	TotalTokens      *int `json:"total_tokens,omitempty"`
	// CachedTokens is prompt_tokens_details.cached_tokens, the prompt tokens
	// read from the provider's cache, and CacheWriteTokens
	// prompt_tokens_details.cache_write_tokens, the ones written to it.
	CachedTokens     *int `json:"cached_tokens,omitempty"`
	CacheWriteTokens *int `json:"cache_write_tokens,omitempty"`
	// ReasoningTokens is completion_tokens_details.reasoning_tokens.
	ReasoningTokens *int `json:"reasoning_tokens,omitempty"`
	// Cost is the usage member's cost, in the provider's own unit
	// (OpenRouter's credits); nil when it reports none.
	Cost *float64 `json:"cost,omitempty"`
}

// ReadableCost reports whether a cost a route reported is one a record
// keeps: zero or more, and finite. It is the one policy every route's cost
// is held to (an adapter's usage member, and the runners' harness costs
// through oracle.ReadableCost); a cost that fails it is not reported.
func ReadableCost(c float64) bool { return c >= 0 && !math.IsInf(c, 0) && !math.IsNaN(c) }

// PromptSHA256 is the SHA-256, in hex, of the brief in its two roles as a
// list of messages ({"role":"system"} then {"role":"user"}, each with its
// content), the rendering the chat-completions call sends (itd-166 decision
// 5): what was sent is recorded by its hash, never its text. Every adapter
// records the brief by this one hash, whatever its own wire, so a receipt's
// hash names the brief and not the protocol.
func PromptSHA256(b Brief) string {
	raw, _ := json.Marshal([]map[string]string{
		{"role": "system", "content": b.Instructions},
		{"role": "user", "content": b.Input},
	})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ErrUnreachable is what a call's error wraps when the provider could not be
// reached at all: no connection to it (or to the proxy in front of it) was
// ever made, so nothing of the request, the key or the brief left this
// machine. Every ErrUnreachable is also ErrNoAnswer. A provider that
// answered, or that took the request and never answered, is not unreachable:
// the brief may already have been sent. Nor is one a check before the call
// connected to: the key, and the brief a count carries, may have left.
var ErrUnreachable = errors.New("modelapi: the provider could not be reached")

// ErrNoAnswer is what a call's error wraps when the call never connected to
// the provider, so no answer was received, whatever a check before it sent
// (iss-2610090701491123: no answer received, not nothing sent, is what lets a
// caller leave the step to another leg). It is ErrUnreachable as well only
// when nothing at all connected; ErrBriefCounted says a size count had
// already carried the brief to the provider.
var ErrNoAnswer = errors.New("modelapi: the call never connected, so no answer was received")

// ErrBriefCounted is wrapped beside ErrNoAnswer when a size count had
// connected to the provider before the call failed to: the brief had already
// reached it to be counted.
var ErrBriefCounted = errors.New("modelapi: the brief had already reached the provider for the size count")

// MaxTopLogprobs bounds how many alternatives a call asks for at a token: the
// chat-completions protocol's own ceiling.
const MaxTopLogprobs = 20

// TokenLogprob is one alternative at the answer's first token: the token as
// the provider spelled it, scrubbed and bounded, and its natural-log
// probability.
type TokenLogprob struct {
	// Token is the provider's own text, scrubbed of the key and bounded by
	// the adapter, and NOT safe for a terminal. It is kept byte for byte so a
	// caller can compare it with its labels: termsafe.Sanitize would turn a
	// newline inside it into '?' and an invalid UTF-8 byte into U+FFFD, and
	// the comparison would no longer read what the model said. A caller that
	// prints it sanitises it where it prints, as the decision adapter's error
	// does (strconv.Quote, then the router's termsafe pass).
	Token   string
	Logprob float64
}

// LogprobSink receives the first answer token's alternatives once an answer
// is admitted: the alternatives that read (the top list, or the token chosen
// alone when the provider sent no list), and whether the answer carried any
// log-probabilities at all.
//
// It runs when the client admits the answer, before Complete returns, so a
// layer above the client can still refuse the call after it ran: oracle's
// Call discards an answer whose reported model its denylist refuses. The
// alternatives count only when the whole call returns no error. A sink keeps
// them for its caller to read after the call, and never acts on them itself.
type LogprobSink func(top []TokenLogprob, carried bool)

// CallOptions is what a caller may set on a call: its limits and its ask for
// log-probabilities. A zero field is no ask, so the adapter keeps its own
// default for it.
type CallOptions struct {
	// Total caps one call end to end, however steadily its answer streams.
	Total time.Duration
	// FirstByte bounds the wait for the answer's first byte, and Idle the
	// silence between two reads once the answer has begun.
	FirstByte time.Duration
	Idle      time.Duration
	// TopLogprobs is how many alternatives to ask for at each answer token,
	// 1 through MaxTopLogprobs, and Sink what receives the first token's;
	// zero and nil ask nothing.
	TopLogprobs int
	Sink        LogprobSink
}

// Option sets one of a call's options.
type Option func(*CallOptions)

// Collect applies opts in order to the zero options.
func Collect(opts ...Option) CallOptions {
	var o CallOptions
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// WithTimeout caps one call end to end, however steadily its answer streams;
// d <= 0 asks nothing, keeping the adapter's default. A caller with a step it
// knows to be long raises it here; the first-byte and idle limits still apply
// within it.
func WithTimeout(d time.Duration) Option {
	return func(o *CallOptions) {
		if d > 0 {
			o.Total = d
		}
	}
}

// WithFirstByteTimeout bounds the wait for the answer's first byte; d <= 0
// asks nothing, keeping the adapter's default.
func WithFirstByteTimeout(d time.Duration) Option {
	return func(o *CallOptions) {
		if d > 0 {
			o.FirstByte = d
		}
	}
}

// WithIdleTimeout bounds the silence between two reads once the answer has
// begun; d <= 0 asks nothing, keeping the adapter's default.
func WithIdleTimeout(d time.Duration) Option {
	return func(o *CallOptions) {
		if d > 0 {
			o.Idle = d
		}
	}
}

// WithTopLogprobs asks the call for the log-probabilities of its answer's
// tokens, n alternatives at each (bounded to 1 through MaxTopLogprobs), and
// hands the first token's to sink. A nil sink, or n below 1, asks nothing.
func WithTopLogprobs(n int, sink LogprobSink) Option {
	return func(o *CallOptions) {
		if sink == nil || n < 1 {
			return
		}
		o.TopLogprobs, o.Sink = min(n, MaxTopLogprobs), sink
	}
}

// Client is one provider connection of some protocol: it sends one brief and
// returns the answer the contract admits. contract is the output contract the
// host sub-agent's payload is judged by; nil admits any answer (a
// verification call, which judges only that the provider answered). An
// error that says no answer arrived wraps ErrNoAnswer, and ErrUnreachable
// when nothing left this machine.
type Client interface {
	Complete(ctx context.Context, req Request, contract func([]byte) error) (Result, error)
}
