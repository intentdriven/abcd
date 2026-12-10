package oracle

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
)

// TestABlockThatNamesNoKindIsOpenAICompatible: a provider block read with no
// api member resolves to the OpenAI-compatible kind, which is the only kind
// the registry holds, and a name it does not hold is refused naming the kinds
// there are (spc-2612081304326083 step 2).
func TestABlockThatNamesNoKindIsOpenAICompatible(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + openrouterBlock + `}}}`)
	p, ok := f.loadAPI().Provider("openrouter")
	if !ok {
		t.Fatal("the block did not load")
	}
	if p.API != "" {
		t.Fatalf("API = %q, want none read from a block that names none", p.API)
	}
	k, err := kindOf(p)
	if err != nil || k.Name != KindOpenAI {
		t.Fatalf("kindOf = %q, %v; want %s", k.Name, err, KindOpenAI)
	}
	if got := slices.Sorted(maps.Keys(kinds)); !reflect.DeepEqual(got, []string{KindOpenAI}) {
		t.Fatalf("the registry holds %v, want the OpenAI-compatible kind alone", got)
	}
	if _, err := kindNamed("smoke-signals"); err == nil || !strings.Contains(err.Error(), `"smoke-signals"`) ||
		!strings.Contains(err.Error(), KindOpenAI) {
		t.Fatalf("an unknown kind: %v", err)
	}
}

// TestTheOpenAIKindIsWhatTheAdapterWas: the OpenAI-compatible kind takes the
// adapter's own settings, names the members a block reads, adds usage in the
// stream unless the block turns it off, and reads a loopback address as on
// this machine.
func TestTheOpenAIKindIsWhatTheAdapterWas(t *testing.T) {
	k := kinds[KindOpenAI]
	if !reflect.DeepEqual(k.Accepts, openaiapi.AcceptedSettings()) {
		t.Errorf("Accepts = %v, want %v", k.Accepts, openaiapi.AcceptedSettings())
	}
	var members []string
	pf := reflect.TypeFor[providerFile]()
	for i := range pf.NumField() {
		members = append(members, strings.Split(pf.Field(i).Tag.Get("json"), ",")[0])
	}
	slices.Sort(members)
	if !reflect.DeepEqual(k.Members, members) {
		t.Errorf("Members = %v, want the members the provider read decodes, %v", k.Members, members)
	}
	off := false
	if got := k.AdapterAdded(Provider{}); !reflect.DeepEqual(got, []string{openaiapi.StreamUsageField}) {
		t.Errorf("AdapterAdded of a block that asks = %v", got)
	}
	if got := k.AdapterAdded(Provider{StreamUsage: &off}); len(got) != 0 {
		t.Errorf("AdapterAdded of a block with stream_usage false = %v", got)
	}
	if !k.Local(Provider{BaseURL: "http://127.0.0.1:11434/v1"}) || k.Local(Provider{BaseURL: "https://openrouter.ai/api/v1"}) {
		t.Error("Local does not read the address as openaiapi.IsLocal does")
	}
}

// bareClient is a model-API client with nothing but Complete: a kind that
// offers none of the optional capabilities.
type bareClient struct{ calls *int }

func (b bareClient) Complete(_ context.Context, req modelapi.Request, contract func([]byte) error) (modelapi.Result, error) {
	*b.calls++
	if contract != nil {
		if err := contract([]byte(`{}`)); err != nil {
			return modelapi.Result{}, err
		}
	}
	return modelapi.Result{Content: []byte(`{}`), ModelAsked: req.Model, ModelReported: req.Model, GenerationID: "gen-1"}, nil
}

// withBareKind registers, for the test alone, a kind whose client is a
// bareClient, and returns its call count.
func withBareKind(t *testing.T) *int {
	t.Helper()
	calls := 0
	kinds["bare"] = kind{
		Name:    "bare",
		Accepts: []string{"temperature"},
		Open: func(Provider, string, ...modelapi.Option) (modelapi.Client, error) {
			return bareClient{calls: &calls}, nil
		},
		AdapterAdded: func(Provider) []string { return nil },
		Local:        func(Provider) bool { return false },
	}
	t.Cleanup(func() { delete(kinds, "bare") })
	return &calls
}

// TestOptionalCapabilitiesAreReachedOnlyByTypeAssertion: the seam's client
// interface is Complete alone; the OpenAI-compatible kind's client offers
// model listing, the generation readback and the local probe beside it, and
// a kind whose client offers none of them is still called, its block's
// readback recorded as failed and its local pin refused before any call,
// never a stub of the capability.
func TestOptionalCapabilitiesAreReachedOnlyByTypeAssertion(t *testing.T) {
	if n := reflect.TypeFor[modelapi.Client]().NumMethod(); n != 1 {
		t.Fatalf("modelapi.Client has %d methods, want Complete alone", n)
	}
	c, err := kinds[KindOpenAI].Open(Provider{BaseURL: "https://openrouter.ai/api/v1"}, "k")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.(modelLister); !ok {
		t.Error("the OpenAI-compatible client does not list models")
	}
	if _, ok := c.(generationReader); !ok {
		t.Error("the OpenAI-compatible client does not read a generation back")
	}
	if _, ok := c.(localProber); !ok {
		t.Error("the OpenAI-compatible client has no local probe")
	}

	calls := withBareKind(t)
	bare := Provider{Name: "b", API: "bare", BaseURL: "https://openrouter.ai/api/v1", Models: []string{"m"}, ReadGeneration: true}
	payload, rec, err := complete(context.Background(), bare, "", "m", sidesBrief, nil, nil, nil)
	if err != nil || string(payload) != `{}` || *calls != 1 {
		t.Fatalf("a call through a bare kind: %q, %v, %d calls", payload, err, *calls)
	}
	if rec.GenerationReadback != ReadbackFailed || !strings.Contains(rec.GenerationReadbackError, "reads no generation record") {
		t.Errorf("readback = %s (%s), want failed for a kind that reads none", rec.GenerationReadback, rec.GenerationReadbackError)
	}
	if len(rec.AdapterAdded) != 0 {
		t.Errorf("AdapterAdded = %v, want the bare kind's none, not usage in the stream", rec.AdapterAdded)
	}

	bare.LocalPins = map[string]LocalPin{"m": {}}
	if _, _, err := complete(context.Background(), bare, "", "m", sidesBrief, nil, nil, nil); err == nil ||
		!strings.Contains(err.Error(), "no local probe") || *calls != 1 {
		t.Fatalf("a local pin on a kind with no probe: %v, %d calls", err, *calls)
	}
}

// TestAConnectionAcceptsItsKindsSettings: the settings a connection declares
// are its block's kind's, and a kind the registry does not hold accepts none.
func TestAConnectionAcceptsItsKindsSettings(t *testing.T) {
	withBareKind(t)
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + openrouterBlock + `}}}`)
	c := f.loadAPI()
	p := c.providers["openrouter"]
	p.API = "bare"
	c.providers["openrouter"] = p
	conn, ok := c.Connections().Named("openrouter")
	if !ok || !reflect.DeepEqual(conn.Accepts, []string{"temperature"}) {
		t.Fatalf("a bare-kind connection accepts %v (%v)", conn.Accepts, ok)
	}
	p.API = "smoke-signals"
	c.providers["openrouter"] = p
	if conn, ok := c.Connections().Named("openrouter"); !ok || len(conn.Accepts) != 0 || conn.Accepted("temperature") {
		t.Fatalf("an unknown kind's connection accepts %v (%v)", conn.Accepts, ok)
	}
	if _, _, err := complete(context.Background(), p, "", "typesafe/jev-1.13", sidesBrief, Settings{"temperature": json.RawMessage(`0`)}, nil, nil); err == nil ||
		!strings.Contains(err.Error(), "not a kind abcd speaks") {
		t.Fatalf("a call through an unknown kind: %v", err)
	}
}
