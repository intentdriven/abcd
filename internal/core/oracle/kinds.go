package oracle

// kinds.go is the kind registry (itd-2612081243126597, spc-2612081304326083
// step 2): a provider block's API kind names the protocol its calls speak,
// and every place this package opens a model-API client, asks what settings
// a connection takes, names the request fields an adapter adds or asks
// whether a block's address is on this machine does so through the block's
// kind. The trust rules (the allowlist, the denylist, the machine layer, the
// pinned base URL) stay in the configuration read, which every kind passes
// through; a kind holds only what depends on its protocol.
//
// A block that names no kind is an OpenAI-compatible one, the only kind
// there is so far. A client a kind opens is a modelapi.Client, which sends
// one brief and returns one answer. What only one protocol offers (model
// listing, the local probe, OpenRouter's generation readback and provider
// pins, usage in the stream, log probabilities) is never on that interface:
// it is reached by a type assertion on the client (modelLister,
// generationReader, localProber), or carried into the client by the kind
// when it opens one, so a kind that has none of them needs no stub of them.

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// KindOpenAI is the OpenAI-compatible chat-completions kind, the kind of a
// block that names none.
const KindOpenAI = "openai"

// kind is one model-API protocol a provider block may speak.
type kind struct {
	// Name is the kind's name as a block spells it.
	Name string
	// Accepts is the settings the kind's adapter takes, sorted; a setting
	// outside it is refused before a step runs (spc-2609251028149555, AC 8).
	// A caller hands out a copy.
	Accepts []string
	// Members is the block members a block of this kind may set, sorted.
	Members []string
	// Open builds the client for one call through p, its key resolved to
	// key ("" for a keyless block) and opts the caller's limits and asks.
	// It makes no call.
	Open func(p Provider, key string, opts ...modelapi.Option) (modelapi.Client, error)
	// AdapterAdded names the request fields a call through p carries that
	// the adapter adds on its own, which are not settings sent.
	AdapterAdded func(p Provider) []string
	// Local reports whether p's address is on this machine.
	Local func(p Provider) bool
}

// kinds is the registry, by name.
var kinds = map[string]kind{
	KindOpenAI: {
		Name:    KindOpenAI,
		Accepts: openaiapi.AcceptedSettings(),
		Members: []string{"base_url", "key", logprobModelsKey, "models", pinsKey, readGenerationKey, streamUsageKey},
		Open: func(p Provider, key string, opts ...modelapi.Option) (modelapi.Client, error) {
			c, err := openaiapi.New(p.BaseURL, key, opts...)
			if err != nil {
				return nil, err
			}
			return &openaiChat{c: c, p: p}, nil
		},
		AdapterAdded: func(p Provider) []string {
			if p.AsksStreamUsage() {
				return []string{openaiapi.StreamUsageField}
			}
			return nil
		},
		Local: func(p Provider) bool { return openaiapi.IsLocal(p.BaseURL) },
	},
}

// kindNamed returns the kind a block's api member names: "" is the
// OpenAI-compatible kind, and a name the registry does not hold is refused.
func kindNamed(name string) (kind, error) {
	if name == "" {
		name = KindOpenAI
	}
	k, ok := kinds[name]
	if !ok {
		return kind{}, fmt.Errorf("api %q is not a kind abcd speaks; the kinds are %s",
			layered.BoundKey(name), kindNames())
	}
	return k, nil
}

// kindOf returns p's kind.
func kindOf(p Provider) (kind, error) { return kindNamed(p.API) }

// kindNames is the registry's names, sorted and comma-separated.
func kindNames() string {
	return strings.Join(slices.Sorted(maps.Keys(kinds)), ", ")
}

// openaiChat is the OpenAI-compatible kind's client: an openaiapi.Client
// with the block it was opened for, whose stream_usage and provider pins
// shape each request it sends. Its optional capabilities are the
// openaiapi.Client's own.
type openaiChat struct {
	c *openaiapi.Client
	p Provider
}

// Complete sends req as one chat-completions call: usage in the stream asked
// for unless the block turns it off, and a model the block pins sent with
// its pin as OpenRouter's provider routing object.
func (o *openaiChat) Complete(ctx context.Context, req modelapi.Request, contract func([]byte) error) (modelapi.Result, error) {
	r := openaiapi.Request{Model: req.Model, Brief: req.Brief, Settings: req.Settings, NoStreamUsage: !o.p.AsksStreamUsage()}
	if pin, ok := o.p.pin(req.Model); ok {
		routing := pin.Routing()
		r.Provider = &routing
	}
	return o.c.Complete(ctx, r, contract)
}

// Models lists the models the service offers (modelLister).
func (o *openaiChat) Models(ctx context.Context, keep func(id string) bool) (openaiapi.Listing, error) {
	return o.c.Models(ctx, keep)
}

// Generation reads OpenRouter's generation record (generationReader).
func (o *openaiChat) Generation(ctx context.Context, id string) (openaiapi.Generation, error) {
	return o.c.Generation(ctx, id)
}

// prober is the client a local probe is made through (localProber).
func (o *openaiChat) prober() *openaiapi.Client { return o.c }

// modelLister is a client that can list the models its service offers.
type modelLister interface {
	Models(ctx context.Context, keep func(id string) bool) (openaiapi.Listing, error)
}

// generationReader is a client that can read an answer's generation record
// back from OpenRouter.
type generationReader interface {
	Generation(ctx context.Context, id string) (openaiapi.Generation, error)
}

// localProber is a client whose server on this machine can be probed for
// what it serves; prober is the client the probe goes through (probe).
type localProber interface {
	prober() *openaiapi.Client
}
