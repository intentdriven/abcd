package oracle

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
)

// The setup of a vertex block (spc-2612081304326083 step 5): `ahoy connect`
// with the vertex kind derives the block's address from a project and a
// location, verifies it with one call, and only then keeps the key in its
// home and writes the block naming api vertex. No test reaches Vertex: the
// derived addresses are served by a fake this process's transport is pointed
// at, so the call is made to the address the block holds and answered here.

// offMachineVertex is Vertex's wire served over TLS, with this process's
// default transport dialling it whatever host a call names: a call to
// aiplatform.googleapis.com or a regional host reaches the fake, whose Host
// header records the address the call was made to. The fake's certificate is
// issued for example.com, so the transport verifies against that name.
type offMachineVertex struct {
	calls atomic.Int32
	host  atomic.Value
	path  atomic.Value
	query atomic.Value
	key   atomic.Value
	auth  atomic.Value
	body  atomic.Value
}

func newOffMachineVertex(t *testing.T, serve http.HandlerFunc) *offMachineVertex {
	t.Helper()
	v := &offMachineVertex{}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v.calls.Add(1)
		v.host.Store(r.Host)
		v.path.Store(r.URL.EscapedPath())
		v.query.Store(r.URL.RawQuery)
		v.key.Store(r.Header.Get("x-goog-api-key"))
		v.auth.Store(r.Header.Get("Authorization"))
		b, _ := io.ReadAll(r.Body)
		v.body.Store(string(b))
		serve(w, r)
	}))
	t.Cleanup(srv.Close)
	addr := srv.Listener.Addr().String()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "example.com", MinVersion: tls.VersionTLS12},
	}
	saved := http.DefaultTransport
	http.DefaultTransport = tr
	t.Cleanup(func() {
		http.DefaultTransport = saved
		tr.CloseIdleConnections()
	})
	return v
}

// vertexConnectReq is a vertex setup of work-gemini for project my-proj-1 at
// location, its key in the abcd home.
func vertexConnectReq(f *fx, location string) ConnectRequest {
	return ConnectRequest{
		Roots:    f.roots,
		Provider: "work-gemini",
		API:      KindVertex,
		Project:  "my-proj-1",
		Location: location,
		Models:   []string{"gemini-2.5-flash"},
		Home:     KeyHomeABCD,
		Key:      vertexCallKey,
		Timeout:  5 * time.Second,
	}
}

// TestConnectWritesAVertexBlockAtTheDerivedAddress is criterion 1: the
// setup derives the global address for the global location (and for none)
// and the location's regional address otherwise, makes its one verification
// call there with the key in x-goog-api-key alone and sixteen tokens asked,
// and then keeps the key in its home and writes the block naming api vertex,
// with no stream_usage and never the key.
func TestConnectWritesAVertexBlockAtTheDerivedAddress(t *testing.T) {
	for _, tc := range []struct{ location, host, base string }{
		{"", "aiplatform.googleapis.com", "https://aiplatform.googleapis.com/v1/projects/my-proj-1/locations/global"},
		{"global", "aiplatform.googleapis.com", "https://aiplatform.googleapis.com/v1/projects/my-proj-1/locations/global"},
		{"europe-west4", "europe-west4-aiplatform.googleapis.com", "https://europe-west4-aiplatform.googleapis.com/v1/projects/my-proj-1/locations/europe-west4"},
	} {
		t.Run(tc.host+"/"+tc.location, func(t *testing.T) {
			v := newOffMachineVertex(t, vertexAnswer("ok"))
			f := newFx(t)
			res, err := Connect(context.Background(), vertexConnectReq(f, tc.location))
			if err != nil {
				t.Fatalf("Connect: %v", err)
			}
			if n := v.calls.Load(); n != 1 {
				t.Fatalf("the verification made %d calls, want one", n)
			}
			wantPath := strings.TrimPrefix(tc.base, "https://"+tc.host) + "/publishers/google/models/gemini-2.5-flash:streamGenerateContent"
			if v.host.Load() != tc.host || v.path.Load() != wantPath || v.query.Load() != "alt=sse" {
				t.Fatalf("the verification went to %v%v?%v, want %s%s?alt=sse", v.host.Load(), v.path.Load(), v.query.Load(), tc.host, wantPath)
			}
			if v.key.Load() != vertexCallKey || v.auth.Load() != "" {
				t.Fatal("the key did not travel in x-goog-api-key alone")
			}
			var sent struct {
				GenerationConfig struct {
					MaxOutputTokens int `json:"maxOutputTokens"`
				} `json:"generationConfig"`
			}
			if err := json.Unmarshal([]byte(v.body.Load().(string)), &sent); err != nil || sent.GenerationConfig.MaxOutputTokens != 16 {
				t.Fatalf("the verification asked %+v (%v), want sixteen tokens at most", sent, err)
			}
			if res.API != KindVertex || res.BaseURL != tc.base || res.Verified.API != KindVertex || res.Verified.ModelReported != "gemini-2.5-flash-001" {
				t.Fatalf("result = %+v", res)
			}
			got, ok := f.loadAPI().Provider("work-gemini")
			if !ok || got.API != KindVertex || got.BaseURL != tc.base || got.Key != "work-gemini" || !slices.Equal(got.Models, []string{"gemini-2.5-flash"}) {
				t.Fatalf("the block read back = %+v, %v", got, ok)
			}
			raw, _ := os.ReadFile(machineFile(f, "config.json"))
			if !strings.Contains(string(raw), `"api": "vertex"`) || strings.Contains(string(raw), streamUsageKey) || strings.Contains(string(raw), vertexCallKey) {
				t.Fatalf("the machine configuration is not the vertex block alone:\n%s", raw)
			}
			if k, err := credential.Store(f.roots.Home).Resolve("work-gemini"); err != nil || k != vertexCallKey {
				t.Fatalf("the key was not kept in its home: %v", err)
			}
		})
	}
}

// TestAVertexRecordOffThisMachineListsNoLocalField: a call through a vertex
// block at Vertex's own address, off this machine, is recorded as such: the
// context asked is not configured, and none of the fields only a server on
// this machine reports (its weights, quantisation, runtime, KV cache) is
// listed, where the same call to a loopback address lists them.
func TestAVertexRecordOffThisMachineListsNoLocalField(t *testing.T) {
	newOffMachineVertex(t, vertexAnswer(`{"verdict":"keep"}`))
	f, c := vertexConfigured(t, "https://aiplatform.googleapis.com/v1/projects/my-proj-1/locations/global")
	tgt, _ := c.Judgement("duplicate-match")
	_, rec, err := c.Call(context.Background(), credential.Machine(f.roots.Home),
		CallRequest{Target: tgt, Brief: modelapi.Brief{Instructions: "judge", Input: "the pair"}, Contract: verdictContract})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if rec.API != KindVertex || rec.ModelReported != "gemini-2.5-flash-001" {
		t.Fatalf("record = %+v", rec)
	}
	if !slices.Contains(rec.Unpinned, Unpinned{Field: AskedContext, Reason: NotConfigured}) {
		t.Errorf("unpinned %v does not list the context asked as not configured", rec.Unpinned)
	}
	local := append(append([]Field{}, LocalFields...), ServedWeightsSHA256, ServedQuantisation, ServedRuntimeVersion,
		ServedContextLength, ServedKVCacheType)
	for _, u := range rec.Unpinned {
		if slices.Contains(local, u.Field) {
			t.Errorf("a record off this machine lists the local field %s", u.Field)
		}
	}
	// The same block on a loopback address lists them, so the absence above
	// is the address's doing.
	on := callRecord(Provider{Name: "work-gemini", API: KindVertex, BaseURL: "http://127.0.0.1:9/v1"},
		modelapi.Brief{}, nil, modelapi.Result{ModelAsked: "gemini-2.5-flash", ModelReported: "gemini-2.5-flash-001"}, nil)
	if !slices.Contains(on.Unpinned, Unpinned{Field: ServedKVCacheType, Reason: NotReported}) {
		t.Errorf("a loopback vertex record lists no local field: %v", on.Unpinned)
	}
}

// TestConnectToAVertexGatewayIsHeldToTheVertexShapes: a vertex setup given
// a gateway's address in place of a project is held to the vertex kind's own
// address check, not the OpenAI-compatible one: an address of the
// chat-completions shape is refused, naming the two shapes, and one of the
// vertex shape is verified and written as given.
func TestConnectToAVertexGatewayIsHeldToTheVertexShapes(t *testing.T) {
	v := newVertexFake(t, vertexAnswer("ok"))
	f := newFx(t)
	req := vertexConnectReq(f, "")
	req.Project = ""
	req.BaseURL = v.srv.URL + "/api/v1"
	if err := CheckConnect(req); err == nil || !strings.Contains(err.Error(), "neither /v1 nor /v1/projects/<project>/locations/<location>") {
		t.Fatalf("CheckConnect of a chat-completions address on a vertex block = %v, want the vertex shapes named", err)
	}
	req.BaseURL = v.base()
	res, err := Connect(context.Background(), req)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if v.calls.Load() != 1 || res.BaseURL != v.base() || res.API != KindVertex {
		t.Fatalf("%d calls, result %+v", v.calls.Load(), res)
	}
}

// TestAVertexVerificationThatFailsWritesNothing is criterion 2: a 403 or a
// 404 whose message echoes the key writes neither the key nor the block, and
// the refusal quotes Vertex's message scrubbed, with that status's hint.
func TestAVertexVerificationThatFailsWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		code int
		hint string
	}{
		{http.StatusForbidden, "works only on Vertex's own address"},
		{http.StatusNotFound, "no such model at this project and location"},
	} {
		v := newVertexFake(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tc.code)
			msg, _ := json.Marshal(map[string]any{"error": map[string]any{"code": tc.code, "message": "key " + vertexCallKey + " refused", "status": "PERMISSION_DENIED"}})
			_, _ = w.Write(msg)
		})
		f := newFx(t)
		req := vertexConnectReq(f, "")
		req.Project, req.BaseURL = "", v.base()
		_, err := Connect(context.Background(), req)
		if err == nil {
			t.Fatalf("HTTP %d: Connect succeeded", tc.code)
		}
		msg := err.Error()
		if strings.Contains(msg, vertexCallKey) || !strings.Contains(msg, modelapi.Redacted) || !strings.Contains(msg, tc.hint) ||
			!strings.Contains(msg, "nothing was written") {
			t.Fatalf("HTTP %d: err = %v", tc.code, err)
		}
		for _, name := range []string{"config.json", credential.StoreFileName} {
			if _, err := os.Stat(machineFile(f, name)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("HTTP %d: %s was written (%v)", tc.code, name, err)
			}
		}
	}
}

// TestAVertexSetupIsRefusedBeforeTheKey is criterion 3 and the setup's
// refusals: each is CheckConnect's, which a front door runs before it asks
// for the key, so nothing is pasted for a setup that cannot finish.
func TestAVertexSetupIsRefusedBeforeTheKey(t *testing.T) {
	f := newFx(t)
	off := false
	for name, tc := range map[string]struct {
		edit func(*ConnectRequest)
		want string
	}{
		"no model":             {func(r *ConnectRequest) { r.Models = nil }, "name a model"},
		"base url and project": {func(r *ConnectRequest) { r.BaseURL = "https://aiplatform.googleapis.com/v1" }, "never both"},
		"base url and location": {func(r *ConnectRequest) {
			r.Project, r.Location, r.BaseURL = "", "global", "https://aiplatform.googleapis.com/v1"
		}, "never both"},
		"no project nor base url": {func(r *ConnectRequest) { r.Project = "" }, "needs its project"},
		"location alone":          {func(r *ConnectRequest) { r.Project, r.Location = "", "europe-west4" }, "needs its project"},
		"project too short":       {func(r *ConnectRequest) { r.Project = "abcde" }, "project id"},
		"project number":          {func(r *ConnectRequest) { r.Project = "123456789" }, "project id"},
		"location malformed":      {func(r *ConnectRequest) { r.Location = "Europe_West4" }, "location"},
		"multi-region":            {func(r *ConnectRequest) { r.Location = "us" }, "multi-region"},
		"home none":               {func(r *ConnectRequest) { r.Home, r.Key = KeyHomeNone, "" }, "never none"},
		"stream usage":            {func(r *ConnectRequest) { r.StreamUsage = &off }, "stream_usage is refused on a block of api vertex"},
		"model outside the shape": {func(r *ConnectRequest) { r.Models = []string{"google/gemini-2.5-flash"} }, "not a model identifier"},
		"project on openai":       {func(r *ConnectRequest) { r.API = "" }, "derive a vertex block's address"},
		"location on openai":      {func(r *ConnectRequest) { r.API, r.Project, r.Location = KindOpenAI, "", "global" }, "derive a vertex block's address"},
		"unknown kind":            {func(r *ConnectRequest) { r.API = "bedrock" }, "not a kind abcd speaks"},
	} {
		req := vertexConnectReq(f, "")
		req.Key = ""
		tc.edit(&req)
		err := CheckConnect(req)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: CheckConnect = %v, want %q", name, err, tc.want)
		}
	}
	// With a way to pick (a terminal), no model is not refused: the kind
	// lists none for a key, so the model is typed there.
	req := vertexConnectReq(f, "")
	req.Key, req.Models = "", nil
	req.Pick = func(context.Context, []string) (string, error) { return "", nil }
	if err := CheckConnect(req); err != nil {
		t.Errorf("no model, picking: CheckConnect = %v, want the setup admitted", err)
	}
}

// TestTheGuideRefusesAVertexSetup: the guided path sets up an
// OpenAI-compatible provider alone; a vertex setup is refused, naming the
// command that makes one, before anything is asked or looked up.
func TestTheGuideRefusesAVertexSetup(t *testing.T) {
	f := newFx(t)
	_, err := Guide(context.Background(), GuideRequest{Roots: f.roots, API: KindVertex})
	if err == nil || !strings.Contains(err.Error(), "--api vertex") {
		t.Fatalf("Guide of a vertex setup = %v, want it refused naming the command", err)
	}
	if _, err := Guide(context.Background(), GuideRequest{Roots: f.roots, API: KindOpenAI}); err != nil {
		t.Fatalf("Guide of an explicit openai setup = %v, want its first question", err)
	}
}
