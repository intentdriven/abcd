package oracle

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// The vertex kind (itd-2612081243126597, spc-2612081304326083 step 4): a
// provider block naming api vertex is read under the same trust rules as an
// OpenAI-compatible one, refuses the members only that kind has, and serves
// a judgement or a self-contained role through Vertex's wire. The provider
// is an httptest fake of Vertex's HTTP API; no test reaches Vertex.

// vertexCallKey is built at run time, so no key-shaped literal is committed.
var vertexCallKey = "vk-" + testsecret.Synthetic(2612100512, 20)

// vertexBlock is a machine vertex block at base, keyed.
func vertexBlock(base string) string {
	return `"work-gemini":{"api":"vertex","base_url":"` + base + `","key":"work-gemini","models":["gemini-2.5-flash"]}`
}

// vertexFake is Vertex's streamGenerateContent, answering every call with
// one SSE event, counting the calls and recording the last one's path,
// query and key header.
type vertexFake struct {
	srv   *httptest.Server
	calls atomic.Int32
	path  atomic.Value
	query atomic.Value
	key   atomic.Value
	auth  atomic.Value
}

func newVertexFake(t *testing.T, serve http.HandlerFunc) *vertexFake {
	t.Helper()
	v := &vertexFake{}
	v.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v.calls.Add(1)
		v.path.Store(r.URL.EscapedPath())
		v.query.Store(r.URL.RawQuery)
		v.key.Store(r.Header.Get("x-goog-api-key"))
		v.auth.Store(r.Header.Get("Authorization"))
		_, _ = io.Copy(io.Discard, r.Body)
		serve(w, r)
	}))
	t.Cleanup(v.srv.Close)
	return v
}

func (v *vertexFake) base() string { return v.srv.URL + "/v1/projects/my-proj/locations/global" }

// vertexAnswer serves content as one complete Vertex event.
func vertexAnswer(content string) http.HandlerFunc {
	ev, _ := json.Marshal(map[string]any{
		"candidates": []any{map[string]any{"content": map[string]any{"role": "model", "parts": []any{map[string]any{"text": content}}},
			"finishReason": "STOP"}},
		"modelVersion":  "gemini-2.5-flash-001",
		"responseId":    "resp-7",
		"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "thoughtsTokenCount": 4, "totalTokenCount": 50},
	})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}
}

// vertexConfigured writes a machine configuration with a vertex block at
// base, the duplicate-match judgement and the cold-reading-detection role
// routed to it, and its key stored under its name.
func vertexConfigured(t *testing.T, base string) (*fx, *APIConfig) {
	t.Helper()
	f := newFx(t)
	if _, err := credential.SetMachine(f.roots.Home, "work-gemini", vertexCallKey); err != nil {
		t.Fatal(err)
	}
	f.machineConfig(`{"oracle":{"api":{` + vertexBlock(base) + `},"roles":{"cold-reading-detection":"work-gemini/gemini-2.5-flash"},` +
		`"judgements":{"duplicate-match":"work-gemini/gemini-2.5-flash"}}}`)
	return f, f.loadAPI()
}

// TestAnUnknownAPIKindIsRefused: a block naming a kind abcd does not speak,
// or an empty one, is refused naming the block, the member and the kinds.
func TestAnUnknownAPIKindIsRefused(t *testing.T) {
	for _, api := range []string{"bedrock", ""} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"work-gemini":{"api":"` + api + `","base_url":"https://aiplatform.googleapis.com/v1","models":["gemini-2.5-flash"]}}}}`)
		err := f.loadAPIErr()
		for _, want := range []string{"oracle.api.work-gemini", "api", KindOpenAI, KindVertex} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("api %q: %v does not name %q", api, err, want)
			}
		}
	}
}

// TestAVertexBlockRefusesEachOpenAIOnlyMember: a member only the
// OpenAI-compatible kind reads is refused on a vertex block, naming the
// member, the kind and why.
func TestAVertexBlockRefusesEachOpenAIOnlyMember(t *testing.T) {
	for member, tc := range map[string]struct{ value, why string }{
		pinsKey:           {`{"gemini-2.5-flash":{"provider":"google"}}`, "OpenRouter"},
		readGenerationKey: {`true`, "OpenRouter"},
		streamUsageKey:    {`false`, "usage in every answer"},
		logprobModelsKey:  {`["gemini-2.5-flash"]`, "log probabilities"},
	} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global",` +
			`"models":["gemini-2.5-flash"],"` + member + `":` + tc.value + `}}}}`)
		err := f.loadAPIErr()
		for _, want := range []string{"oracle.api.work-gemini", member, KindVertex, tc.why} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v does not name %q", member, err, want)
			}
		}
	}
}

// TestAVertexBlockAddressIsOfEitherShape: a vertex block's base URL is held
// to the shared pin and to one of Vertex's two path shapes when it is read.
func TestAVertexBlockAddressIsOfEitherShape(t *testing.T) {
	for _, ok := range []string{
		"https://aiplatform.googleapis.com/v1",
		"https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global",
		"https://us-central1-aiplatform.googleapis.com/v1/projects/my-proj/locations/us-central1",
		"https://gw.example.org/v1/projects/p/locations/global",
		"http://127.0.0.1:8080/v1",
	} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"` + ok + `","models":["gemini-2.5-flash"]}}}}`)
		if _, err := LoadAPI(f.roots); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for bad, want := range map[string]string{
		"https://aiplatform.googleapis.com/v1beta1":                                          "path",
		"https://aiplatform.googleapis.com/v1/projects/p":                                    "path",
		"https://openrouter.ai/api/v1":                                                       "path",
		"http://aiplatform.example.com/v1":                                                   "plain http to another machine",
		"https://europe-west4-aiplatform.googleapis.com/v1/projects/p/locations/us-central1": "region",
	} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"` + bad + `","models":["gemini-2.5-flash"]}}}}`)
		err := f.loadAPIErr()
		if !strings.Contains(err.Error(), "base_url") || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "oracle.api.work-gemini") {
			t.Errorf("%s: %v, want base_url refused naming %q", bad, err, want)
		}
	}
}

// TestAVertexModelOutsideItsShapeIsRefused: a vertex model goes into the
// request path as one segment, so a vendor path or a variant is refused
// when the block is read.
func TestAVertexModelOutsideItsShapeIsRefused(t *testing.T) {
	for _, bad := range []string{"google/gemini-2.5-flash", "gemini:2"} {
		f := newFx(t)
		f.machineConfig(`{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"https://aiplatform.googleapis.com/v1","models":["` + bad + `"]}}}}`)
		if err := f.loadAPIErr(); !strings.Contains(err.Error(), bad) {
			t.Errorf("%s: %v does not name the model", bad, err)
		}
	}
}

// TestAnExplicitOpenAIKindReadsAsABlockWithout: api openai is the kind a
// block that names none already is, and reads exactly as one.
func TestAnExplicitOpenAIKindReadsAsABlockWithout(t *testing.T) {
	plain := newFx(t)
	plain.machineConfig(`{"oracle":{"api":{` + openrouterBlock + `}}}`)
	named := newFx(t)
	named.machineConfig(`{"oracle":{"api":{"openrouter":{"api":"openai","base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["typesafe/jev-1.13","typesafe/jev-latest"]}}}}`)
	a, b := plain.loadAPI(), named.loadAPI()
	pa, _ := a.Provider("openrouter")
	pb, _ := b.Provider("openrouter")
	if pb.API != "" || pb.Kind() != KindOpenAI || pa.Kind() != KindOpenAI {
		t.Fatalf("an explicit openai block reads as API %q, kind %q", pb.API, pb.Kind())
	}
	ca, _ := a.Connections().Named("openrouter")
	cb, _ := b.Connections().Named("openrouter")
	if !slices.Equal(ca.Accepts, cb.Accepts) || !slices.Equal(ca.Models, cb.Models) || ca.Keyed != cb.Keyed {
		t.Fatalf("connections differ: %+v and %+v", ca, cb)
	}
}

// TestARepositoryVertexBlockIsRefused: a vertex block names the address a
// key is sent to, so only the machine declares one, as for every kind.
func TestARepositoryVertexBlockIsRefused(t *testing.T) {
	f := newFx(t)
	f.repoConfig(`{"oracle":{"api":{` + vertexBlock("https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global") + `}}}`)
	err := f.loadAPIErr()
	if !strings.Contains(err.Error(), "refused in a repository's configuration") || !strings.Contains(err.Error(), abcdhome.Display("config.json")) {
		t.Fatalf("err = %v, want the repository layer's refusal", err)
	}
}

// TestARepositoryRouteToAKeyedVertexBlockIsSkipped: only the person's own
// machine may point a route at their key, whatever the block's kind.
func TestARepositoryRouteToAKeyedVertexBlockIsSkipped(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + vertexBlock("https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global") + `}}}`)
	f.repoConfig(`{"oracle":{"judgements":{"duplicate-match":"work-gemini/gemini-2.5-flash"}}}`)
	c := f.loadAPI()
	if _, ok := c.Judgement("duplicate-match"); ok {
		t.Fatal("a repository route to a keyed vertex block loaded")
	}
	joined := strings.Join(c.Diagnostics, "\n")
	if !strings.Contains(joined, "holds a key") || !strings.Contains(joined, "work-gemini") || !strings.Contains(joined, abcdhome.Display("config.json")) {
		t.Fatalf("diagnostics = %q, want the skipped keyed route named", c.Diagnostics)
	}
}

// TestAJudgementRoutedToAVertexBlockWritesTheReceipt is the intent's
// dispatch criterion: one streamed call to the pinned address, the key in
// x-goog-api-key alone, and a record naming the provider, both models, the
// response id, the finish reason and the token counts, with cost recorded as
// not reported and no field the adapter added.
func TestAJudgementRoutedToAVertexBlockWritesTheReceipt(t *testing.T) {
	v := newVertexFake(t, vertexAnswer(`{"verdict":"keep"}`))
	f, c := vertexConfigured(t, v.base())
	tgt, ok := c.Judgement("duplicate-match")
	if !ok {
		t.Fatal("the judgement route did not load")
	}
	payload, rec, err := c.Call(context.Background(), credential.Machine(f.roots.Home),
		CallRequest{Target: tgt, Brief: modelapi.Brief{Instructions: "judge", Input: "the pair"}, Contract: verdictContract})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if string(payload) != `{"verdict":"keep"}` {
		t.Fatalf("payload = %s", payload)
	}
	if n := v.calls.Load(); n != 1 {
		t.Fatalf("Vertex saw %d calls, want one", n)
	}
	if got := v.path.Load(); got != "/v1/projects/my-proj/locations/global/publishers/google/models/gemini-2.5-flash:streamGenerateContent" ||
		v.query.Load() != "alt=sse" {
		t.Fatalf("the call went to %v?%v", got, v.query.Load())
	}
	if v.key.Load() != vertexCallKey || v.auth.Load() != "" {
		t.Fatal("the key did not travel in x-goog-api-key alone")
	}
	if rec.Provider != "work-gemini" || rec.ModelAsked != "gemini-2.5-flash" || rec.ModelReported != "gemini-2.5-flash-001" ||
		rec.GenerationID != "resp-7" || rec.FinishReason != "STOP" || rec.Credential != "work-gemini" || rec.API != KindVertex {
		t.Fatalf("record = %+v", rec)
	}
	if rec.Usage == nil || rec.Usage.PromptTokens != 40 || rec.Usage.CompletionTokens != 10 || rec.Usage.ReasoningTokens != 4 {
		t.Fatalf("usage = %+v", rec.Usage)
	}
	if rec.Cost != nil || len(rec.AdapterAdded) != 0 || rec.ServedProvider != "" {
		t.Fatalf("cost %+v, adapter added %v, served provider %q; want none", rec.Cost, rec.AdapterAdded, rec.ServedProvider)
	}
	for _, f := range []Field{ServedCost, ServedProvider, ServedCacheWriteTokens} {
		if !slices.Contains(rec.Unpinned, Unpinned{Field: f, Reason: NotReported}) {
			t.Errorf("unpinned %v does not list %s as not reported", rec.Unpinned, f)
		}
	}
	enc, _ := json.Marshal(rec)
	if strings.Contains(string(enc), vertexCallKey) {
		t.Fatal("the record carries the key")
	}
}

// TestAnOpenAIRecordNamesNoKind: a record of a block that names no kind is
// as it was, with no api member, so its receipts are unchanged.
func TestAnOpenAIRecordNamesNoKind(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13", `{"verdict":"keep"}`))
	f, c := configured(t, p.base(), callKey)
	_, rec, err := c.Call(context.Background(), credential.Machine(f.roots.Home),
		CallRequest{Target: Target{Provider: "openrouter", Model: "typesafe/jev-1.13"}, Brief: modelapi.Brief{Input: "x"}})
	if err != nil {
		t.Fatal(err)
	}
	enc, _ := json.Marshal(rec)
	if rec.API != "" || strings.Contains(string(enc), `"api"`) {
		t.Fatalf("an openai record names a kind: %s", enc)
	}
}

// TestADispatchedRoleOnAVertexBlockCarriesTheCall: a self-contained
// cold-reading role pointed at a vertex block is dispatched through it, and
// the receipt carries the call.
func TestADispatchedRoleOnAVertexBlockCarriesTheCall(t *testing.T) {
	v := newVertexFake(t, vertexAnswer(`{"verdict":"keep"}`))
	f, c := vertexConfigured(t, v.base())
	r, err := Resolve("cold-reading-detection", f.load(), c.Connections())
	if err != nil {
		t.Fatal(err)
	}
	payload, rc, err := c.Dispatch(context.Background(), credential.Machine(f.roots.Home), r, dispatchBrief, verdictContract)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if string(payload) != `{"verdict":"keep"}` || rc.ConnectionUsed != "work-gemini" || rc.ProviderCall == nil ||
		rc.ProviderCall.ModelReported != "gemini-2.5-flash-001" || v.calls.Load() != 1 {
		t.Fatalf("payload %s, receipt %+v, %d calls", payload, rc, v.calls.Load())
	}
}

// TestAnUnreachableVertexFallsBackToTheHarness: a Vertex that cannot be
// reached leaves the step to the harness, as any provider does.
func TestAnUnreachableVertexFallsBackToTheHarness(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	f, c := vertexConfigured(t, "http://"+addr+"/v1/projects/my-proj/locations/global")
	r, err := Resolve("cold-reading-detection", f.load(), c.Connections())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.Dispatch(context.Background(), credential.Machine(f.roots.Home), r, dispatchBrief, verdictContract)
	if !errors.Is(err, modelapi.ErrUnreachable) {
		t.Fatalf("err = %v, want ErrUnreachable", err)
	}
	h, ok := r.FellBack(err)
	if !ok || h.ConnectionUsed != Harness || h.ConnectionTried != "work-gemini" || !strings.Contains(h.Fallback, "could not be reached") {
		t.Fatalf("fallback = %+v, %v", h, ok)
	}
}

// TestAVertexRedirectDoesNotFallBack: a redirect is answered, not
// unreachable, so the step does not move to the harness.
func TestAVertexRedirectDoesNotFallBack(t *testing.T) {
	v := newVertexFake(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:1/steal", http.StatusTemporaryRedirect)
	})
	f, c := vertexConfigured(t, v.base())
	r, err := Resolve("cold-reading-detection", f.load(), c.Connections())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.Dispatch(context.Background(), credential.Machine(f.roots.Home), r, dispatchBrief, verdictContract)
	if err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("err = %v, want the redirect refused", err)
	}
	if _, ok := r.FellBack(err); ok {
		t.Fatal("a redirect fell back to the harness")
	}
}
