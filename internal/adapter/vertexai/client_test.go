package vertexai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// The fakes here are httptest servers speaking Vertex AI's HTTP API
// (streamGenerateContent with alt=sse, Google's error envelope); no test
// reaches Vertex, since a live call costs money and is the person's to make.

// keyCore is built at run time, so no key-shaped literal is committed
// (principle secret-shaped-fixtures-at-runtime). vertexKey carries a '/', a
// '+' and a non-ASCII rune besides, so its escaped forms differ from it.
var (
	keyCore   = testsecret.Synthetic(2612100430, 20)
	vertexKey = "vk-" + keyCore + "/+é"
)

// keyLeak returns the first representation of vertexKey s carries, or "".
func keyLeak(s string) string {
	ascii := strconv.QuoteToASCII(vertexKey)
	ascii = ascii[1 : len(ascii)-1]
	for _, f := range []string{vertexKey, url.QueryEscape(vertexKey), url.PathEscape(vertexKey), ascii,
		strings.ReplaceAll(ascii, "/", `\/`), strings.ReplaceAll(vertexKey, "/", `\/`), keyCore} {
		if strings.Contains(s, f) {
			return f
		}
	}
	return ""
}

// seen is one request as the fake received it.
type seen struct {
	header http.Header
	path   string
	query  string
	body   []byte
}

// fake is a Vertex endpoint: it records every request and answers it with
// serve.
type fake struct {
	srv  *httptest.Server
	hits atomic.Int32
	last atomic.Pointer[seen]
}

func newFake(t *testing.T, serve http.HandlerFunc) *fake {
	t.Helper()
	f := &fake{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		raw, _ := io.ReadAll(r.Body)
		f.last.Store(&seen{header: r.Header.Clone(), path: r.URL.EscapedPath(), query: r.URL.RawQuery, body: raw})
		serve(w, r)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// base is the fake's address in the projectful shape.
func (f *fake) base() string { return f.srv.URL + "/v1/projects/my-proj/locations/global" }

// answer is one GenerateContentResponse as Vertex streams it: text in the
// first candidate, with a finish reason, the model version and response id,
// and usage when the event is the last.
func answer(text, finish string) string {
	r := map[string]any{
		"candidates":   []any{map[string]any{"content": map[string]any{"role": "model", "parts": []any{map[string]any{"text": text}}}}},
		"modelVersion": "gemini-2.5-flash-001",
		"responseId":   "r-1",
	}
	if finish != "" {
		r["candidates"].([]any)[0].(map[string]any)["finishReason"] = finish
		r["usageMetadata"] = map[string]any{"promptTokenCount": 10, "candidatesTokenCount": 5, "totalTokenCount": 15}
	}
	b, _ := json.Marshal(r)
	return string(b)
}

// sse frames events as Google's server-sent events, each ended by a blank
// line in CRLF.
func sse(events ...string) string {
	var b strings.Builder
	for _, e := range events {
		b.WriteString("data: " + e + "\r\n\r\n")
	}
	return b.String()
}

// serveSSE answers every request with body as an event stream.
func serveSSE(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, body)
	}
}

// serveStatus answers every request with code and a JSON body.
func serveStatus(code int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

func ask(model string) modelapi.Request {
	return modelapi.Request{Model: model, Brief: modelapi.Brief{Instructions: "judge the issue", Input: "the issue's text"}}
}

func call(t *testing.T, base string, req modelapi.Request, contract func([]byte) error, opts ...modelapi.Option) (modelapi.Result, error) {
	t.Helper()
	c, err := New(base, vertexKey, opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c.Complete(context.Background(), req, contract)
}

// TestTheKeyTravelsOnlyInTheGoogHeader: the key reaches Vertex in
// x-goog-api-key and nowhere else: no Authorization header, no key query
// parameter, nothing in the body; the call goes to the publisher model's
// streamGenerateContent under the pinned base, asking for SSE.
func TestTheKeyTravelsOnlyInTheGoogHeader(t *testing.T) {
	f := newFake(t, serveSSE(sse(answer(`{"verdict":"keep"}`, "STOP"))))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if n := f.hits.Load(); n != 1 {
		t.Fatalf("the fake saw %d requests, want one", n)
	}
	s := f.last.Load()
	if got := s.header.Get("x-goog-api-key"); got != vertexKey {
		t.Errorf("x-goog-api-key = %q, want the key", got)
	}
	if got := s.header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, want none", got)
	}
	if s.query != "alt=sse" {
		t.Errorf("query = %q, want alt=sse alone", s.query)
	}
	if want := "/v1/projects/my-proj/locations/global/publishers/google/models/gemini-2.5-flash:streamGenerateContent"; s.path != want {
		t.Errorf("path = %q, want %q", s.path, want)
	}
	if leak := keyLeak(string(s.body)); leak != "" {
		t.Errorf("the body carries the key (%q)", leak)
	}
	for name, vals := range s.header {
		if strings.EqualFold(name, "x-goog-api-key") {
			continue
		}
		if leak := keyLeak(strings.Join(vals, " ")); leak != "" {
			t.Errorf("header %s carries the key", name)
		}
	}
}

// TestTheExpressBaseAddsNoProjectPath: a base of /v1 alone (express mode's
// global address) puts the publisher model straight under it.
func TestTheExpressBaseAddsNoProjectPath(t *testing.T) {
	f := newFake(t, serveSSE(sse(answer(`{}`, "STOP"))))
	if _, err := call(t, f.srv.URL+"/v1/", ask("m"), nil); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if got, want := f.last.Load().path, "/v1/publishers/google/models/m:streamGenerateContent"; got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

// TestTheBriefAndSettingsAreMapped: the instructions are the system
// instruction, the input one user turn, and each accepted setting its
// generationConfig field; a string stop is a one-element list, and no
// settings send no generationConfig.
func TestTheBriefAndSettingsAreMapped(t *testing.T) {
	f := newFake(t, serveSSE(sse(answer(`{}`, "STOP"))))
	req := ask("gemini-2.5-flash")
	req.Settings = map[string]json.RawMessage{
		"max_tokens": json.RawMessage(`256`), "temperature": json.RawMessage(`0.2`), "top_p": json.RawMessage(`0.9`),
		"seed": json.RawMessage(`7`), "stop": json.RawMessage(`"END"`), "presence_penalty": json.RawMessage(`0.5`),
		"frequency_penalty": json.RawMessage(`-0.5`),
	}
	if _, err := call(t, f.base(), req, nil); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	var body struct {
		SystemInstruction struct {
			Parts []struct{ Text string } `json:"parts"`
		} `json:"systemInstruction"`
		Contents []struct {
			Role  string                  `json:"role"`
			Parts []struct{ Text string } `json:"parts"`
		} `json:"contents"`
		GenerationConfig map[string]json.RawMessage `json:"generationConfig"`
	}
	if err := json.Unmarshal(f.last.Load().body, &body); err != nil {
		t.Fatalf("the body is not JSON: %v", err)
	}
	if len(body.SystemInstruction.Parts) != 1 || body.SystemInstruction.Parts[0].Text != req.Brief.Instructions {
		t.Errorf("systemInstruction = %+v", body.SystemInstruction)
	}
	if len(body.Contents) != 1 || body.Contents[0].Role != "user" || len(body.Contents[0].Parts) != 1 ||
		body.Contents[0].Parts[0].Text != req.Brief.Input {
		t.Errorf("contents = %+v, want one user turn holding the input", body.Contents)
	}
	want := map[string]string{"maxOutputTokens": `256`, "temperature": `0.2`, "topP": `0.9`, "seed": `7`,
		"stopSequences": `["END"]`, "presencePenalty": `0.5`, "frequencyPenalty": `-0.5`}
	if len(body.GenerationConfig) != len(want) {
		t.Errorf("generationConfig = %v, want exactly %v", body.GenerationConfig, want)
	}
	for k, v := range want {
		if got := strings.ReplaceAll(string(body.GenerationConfig[k]), " ", ""); got != v {
			t.Errorf("generationConfig.%s = %s, want %s", k, got, v)
		}
	}

	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if strings.Contains(string(f.last.Load().body), "generationConfig") {
		t.Errorf("a request with no settings sent %s", f.last.Load().body)
	}
}

// TestASettingVertexDoesNotTakeIsRefusedBeforeTheCall: a setting outside the
// accepted set, a value that is not JSON, more stop sequences than Vertex
// takes, and a model that is empty or not a plain model id are each refused
// before anything is sent, naming what was refused.
func TestASettingVertexDoesNotTakeIsRefusedBeforeTheCall(t *testing.T) {
	f := newFake(t, serveSSE(sse(answer(`{}`, "STOP"))))
	for name, tc := range map[string]struct {
		model    string
		settings map[string]json.RawMessage
		names    string
	}{
		"top_k":       {"m", map[string]json.RawMessage{"top_k": json.RawMessage(`4`)}, "top_k"},
		"logprobs":    {"m", map[string]json.RawMessage{"logprobs": json.RawMessage(`true`)}, "logprobs"},
		"six stops":   {"m", map[string]json.RawMessage{"stop": json.RawMessage(`["a","b","c","d","e","f"]`)}, "stop"},
		"stop number": {"m", map[string]json.RawMessage{"stop": json.RawMessage(`4`)}, "stop"},
		"not JSON":    {"m", map[string]json.RawMessage{"temperature": json.RawMessage(`warm`)}, "temperature"},
		"no model":    {" ", nil, "model"},
		"dot path":    {"../x", nil, "../x"},
		"slash":       {"a/b", nil, "a/b"},
	} {
		req := ask(tc.model)
		req.Settings = tc.settings
		_, err := call(t, f.base(), req, nil)
		if err == nil || !strings.Contains(err.Error(), tc.names) {
			t.Errorf("%s: err = %v, want a refusal naming %q", name, err, tc.names)
		}
		// A spending ledger charges such a refusal nothing, so it is marked.
		if !errors.Is(err, modelapi.ErrRefusedBeforeCall) {
			t.Errorf("%s: the refusal is not marked as made before the call: %v", name, err)
		}
		// No word of it is the server's, which saw nothing.
		if !errors.Is(err, modelapi.ErrOwnWords) {
			t.Errorf("%s: the refusal does not say it is abcd's words alone: %v", name, err)
		}
	}
	if n := f.hits.Load(); n != 0 {
		t.Fatalf("the fake saw %d requests; every refusal must come before the call", n)
	}
}

// TestALogprobAskIsRefusedNotEmulated: Vertex serves no token log
// probabilities on the models abcd routes to, so a client asked for them is
// refused when it is built, never faked.
func TestALogprobAskIsRefusedNotEmulated(t *testing.T) {
	sink := func([]modelapi.TokenLogprob, bool) {}
	c, err := New("https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global", vertexKey, modelapi.WithTopLogprobs(5, sink))
	if err == nil || c != nil || !strings.Contains(err.Error(), "log probabilities") {
		t.Fatalf("New = %v, %v; want the ask refused", c, err)
	}
}

// TestEachErrorStatusNamesItsHintWithTheKeyScrubbed: a refusal quotes
// Google's error.message with every form of the key replaced, once
// prefixed, and adds the hint for its status. A 400 whose details name
// API_KEY_INVALID takes the key hint.
func TestEachErrorStatusNamesItsHintWithTheKeyScrubbed(t *testing.T) {
	escaped, _ := json.Marshal("and " + vertexKey + " again")
	ascii := strconv.QuoteToASCII(vertexKey)
	for code, hint := range map[int]string{
		401: "key was refused", 403: "key was refused", 404: "no such model at this project and location",
		429: "quota", 500: "retry later", 503: "retry later",
	} {
		body := `{"error":{"code":` + strconv.Itoa(code) + `,"message":"key ` + ascii[1:len(ascii)-1] + ` ` +
			strings.Trim(string(escaped), `"`) + `","status":"PERMISSION_DENIED"}}`
		f := newFake(t, serveStatus(code, body))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Fatalf("HTTP %d: no error", code)
		}
		msg := err.Error()
		if !strings.Contains(msg, "answered HTTP "+strconv.Itoa(code)) || !strings.Contains(msg, hint) {
			t.Errorf("HTTP %d: %q does not carry the status and the hint %q", code, msg, hint)
		}
		if leak := keyLeak(msg); leak != "" {
			t.Errorf("HTTP %d: %q carries the key (%q)", code, msg, leak)
		}
		if !strings.Contains(msg, modelapi.Redacted) {
			t.Errorf("HTTP %d: %q quotes no scrubbed message", code, msg)
		}
		if n := strings.Count(msg, "vertexai: "); n != 1 {
			t.Errorf("HTTP %d: %q is prefixed %d times", code, msg, n)
		}
	}
	f := newFake(t, serveStatus(400, `{"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT",
		"details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_INVALID","domain":"googleapis.com"}]}}`))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err == nil || !strings.Contains(err.Error(), "key was refused") {
		t.Errorf("a 400 naming API_KEY_INVALID: %v, want the key hint", err)
	}
	f = newFake(t, serveStatus(400, `{"error":{"code":400,"message":"temperature out of range","status":"INVALID_ARGUMENT"}}`))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err == nil || strings.Contains(err.Error(), "key was refused") ||
		!strings.Contains(err.Error(), "temperature out of range") {
		t.Errorf("a plain 400: %v, want its message and no key hint", err)
	}
}

// TestACutOffErrorBodyIsNotQuoted: an error body past the bound is reported
// on its status alone, since a cut can fall inside an echoed key.
func TestACutOffErrorBodyIsNotQuoted(t *testing.T) {
	body := `{"error":{"code":403,"message":"` + strings.Repeat("x", modelapi.MaxErrorBodyBytes) + vertexKey + `"}}`
	f := newFake(t, serveStatus(403, body))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "not quoted") || !strings.Contains(err.Error(), "key was refused") {
		t.Fatalf("err = %v, want the status reported unquoted with its hint", err)
	}
	if leak := keyLeak(err.Error()); leak != "" {
		t.Fatalf("%q carries the key", err)
	}
}

// TestARedirectIsRefusedUnfollowed: a redirect is never followed, so the
// key and the brief reach only the pinned address; it is not a call that
// never connected.
func TestARedirectIsRefusedUnfollowed(t *testing.T) {
	elsewhere := newFake(t, serveSSE(sse(answer(`{}`, "STOP"))))
	f := newFake(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.srv.URL+"/steal", http.StatusTemporaryRedirect)
	})
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("err = %v, want the redirect refused", err)
	}
	if errors.Is(err, modelapi.ErrNoAnswer) {
		t.Errorf("a redirect reads as never connected: %v", err)
	}
	if n := elsewhere.hits.Load(); n != 0 {
		t.Fatalf("the redirect's target saw %d requests", n)
	}
}

// TestAnUnreachableVertexIsErrUnreachable: nothing listening means nothing
// left this machine, which a caller may leave to another leg.
func TestAnUnreachableVertexIsErrUnreachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	_, err = call(t, "http://"+addr+"/v1/projects/my-proj/locations/global", ask("gemini-2.5-flash"), nil)
	if !errors.Is(err, modelapi.ErrUnreachable) || !errors.Is(err, modelapi.ErrNoAnswer) {
		t.Fatalf("err = %v, want ErrUnreachable and ErrNoAnswer", err)
	}
	if leak := keyLeak(err.Error()); leak != "" {
		t.Fatalf("%q carries the key", err)
	}
}

// TestTheFirstByteLimitAbandonsTheCall: a Vertex that takes the brief and
// says nothing is abandoned at the first-byte limit, the limit named as set,
// and the request is cancelled so the server sees the client go.
func TestTheFirstByteLimitAbandonsTheCall(t *testing.T) {
	gone := make(chan struct{})
	f := newFake(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			close(gone)
		case <-time.After(10 * time.Second):
		}
	})
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil, modelapi.WithFirstByteTimeout(50*time.Millisecond))
	if err == nil || !strings.Contains(err.Error(), "no answer within 50ms") {
		t.Fatalf("err = %v, want the first-byte limit named", err)
	}
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Fatal("the request was not cancelled")
	}
}

// TestValidateBaseURLAdmitsTheTwoShapes: a vertex base is the shared pin
// (https, or http to this machine) with a path of /v1 or
// /v1/projects/<id>/locations/<loc>; a Google regional or multi-region host
// whose location differs from the path's location is refused, since Vertex
// would process the call in the host's location (dcn-2612100802417790,
// dcn-2612101103418448). No refusal quotes the URL.
func TestValidateBaseURLAdmitsTheTwoShapes(t *testing.T) {
	for _, ok := range []string{
		"http://127.0.0.1:8080/v1",
		"http://localhost:8080/v1/",
		"http://127.0.0.1:8080/v1/projects/my-proj/locations/global",
		"https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global",
		"https://us-central1-aiplatform.googleapis.com/v1/projects/123456/locations/us-central1",
		"https://us-central1-aiplatform.googleapis.com./v1/projects/123456/locations/us-central1",
		"https://aiplatform.us.rep.googleapis.com/v1/projects/p/locations/us",
		"https://aiplatform.eu.rep.googleapis.com./v1/projects/p/locations/eu",
		"https://aiplatform.us.rep.googleapis.com/v1",
		"https://gw.example.org/v1/projects/p/locations/global",
	} {
		if err := ValidateBaseURL(ok); err != nil {
			t.Errorf("ValidateBaseURL(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{
		"https://aiplatform.googleapis.com/v1beta1",
		"https://aiplatform.googleapis.com/v1/projects/p",
		"https://aiplatform.googleapis.com/v1/projects/p/locations/l/publishers/google",
		"https://aiplatform.googleapis.com/v1/projects/P/locations/global",
		"https://aiplatform.googleapis.com/v1/projects/p%2Fq/locations/global",
		"https://aiplatform.googleapis.com/api/v1",
		"http://example.com/v1",
		"https://aiplatform.googleapis.com/v1?key=leak-me",
		"https://europe-west4-aiplatform.googleapis.com/v1/projects/p/locations/us-central1",
		"https://us-central1-aiplatform.googleapis.com/v1/projects/p/locations/global",
		// A fully qualified host (a trailing dot) is the same regional host.
		"https://us-central1-aiplatform.googleapis.com./v1/projects/p/locations/europe-west4",
		// A multi-region host (aiplatform.<loc>.rep.googleapis.com) is held
		// to its path's location as a regional host is.
		"https://aiplatform.us.rep.googleapis.com/v1/projects/p/locations/eu",
		"https://aiplatform.eu.rep.googleapis.com/v1/projects/p/locations/global",
		"https://AIPLATFORM.US.REP.googleapis.com./v1/projects/p/locations/eu",
		// A host still ending in a dot after one is trimmed (an empty label)
		// is refused at the read, not left to fail at the call.
		"https://us-central1-aiplatform.googleapis.com../v1/projects/p/locations/us-central1",
		"https://./v1",
		// A host outside ASCII is refused: net/http maps an ideographic full
		// stop (U+3002) to a dot before it dials, so this would reach the
		// us-central1 host while the regional check read no regional host.
		"https://us-central1-aiplatform\u3002googleapis.com/v1/projects/p/locations/europe-west4",
		"https://us-central1-aiplatform.googleapis.com\u3002/v1/projects/p/locations/us-central1",
		"https://gw.ex\u00e4mple.org/v1",
	} {
		err := ValidateBaseURL(bad)
		if err == nil {
			t.Errorf("ValidateBaseURL(%q) = nil, want a refusal", bad)
			continue
		}
		// A label outside ASCII is named in its xn-- form (modelapi's
		// lookalike rule); nothing else of the URL is.
		msg := err.Error()
		for _, f := range strings.Fields(msg) {
			if strings.HasPrefix(f, "xn--") {
				msg = strings.Replace(msg, f, "", 1)
			}
		}
		if strings.Contains(msg, "leak-me") || strings.Contains(msg, "googleapis") {
			t.Errorf("ValidateBaseURL(%q) quotes the URL: %v", bad, err)
		}
	}
}

// TestTheDerivedAddressIsTheSpecs: the one function that shapes a vertex
// base from a project and a location gives the global host for global and
// the location's regional host otherwise (spc-2612081304326083), and what it
// gives passes ValidateBaseURL.
func TestTheDerivedAddressIsTheSpecs(t *testing.T) {
	for _, tc := range []struct{ project, location, want string }{
		{"my-proj", "global", "https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global"},
		{"my-proj", "us-central1", "https://us-central1-aiplatform.googleapis.com/v1/projects/my-proj/locations/us-central1"},
	} {
		got, err := BaseURL(tc.project, tc.location)
		if err != nil || got != tc.want {
			t.Errorf("BaseURL(%s, %s) = %q, %v; want %q", tc.project, tc.location, got, err, tc.want)
		}
		if err := ValidateBaseURL(got); err != nil {
			t.Errorf("BaseURL(%s, %s) is refused by ValidateBaseURL: %v", tc.project, tc.location, err)
		}
	}
}

// TestBaseURLHoldsTheProjectAndLocationToTheirRules: the setup derives the
// address from what the person typed, so the strict rules are the
// derivation's (dcn-2612100802400449 deferred them here): a project id is 6
// to 30 lower case letters, digits and '-', a letter first and no '-' last;
// a location is a lower case region name whose regional host label stays a
// DNS label; a multi-region location, served on a host of its own, is
// refused rather than given a regional host that is not a documented
// endpoint. Nothing a refusal says quotes the value.
func TestBaseURLHoldsTheProjectAndLocationToTheirRules(t *testing.T) {
	for _, tc := range []struct{ project, location string }{
		{"abcdef", "global"},
		{"my-project-123456789012345678", "europe-west4"},
		{"my-proj", strings.Repeat("a", 52)},
	} {
		if _, err := BaseURL(tc.project, tc.location); err != nil {
			t.Errorf("BaseURL(%q, %q) = %v, want it admitted", tc.project, tc.location, err)
		}
	}
	for _, tc := range []struct{ project, location, names string }{
		{"abcde", "global", "project"},                           // five characters
		{"my-project-12345678901234567890", "global", "project"}, // thirty-one
		{"1234567", "global", "project"},                         // a project number: the read admits it, the setup does not
		{"My-proj", "global", "project"},
		{"my-proj-", "global", "project"},
		{"my_proj", "global", "project"},
		{"my-proj/x", "global", "project"},
		{"", "global", "project"},
		{"my-proj", "", "location"},
		{"my-proj", "US-central1", "location"},
		{"my-proj", "-us", "location"},
		{"my-proj", "us-", "location"},
		{"my-proj", "1us", "location"},
		{"my-proj", "us/central1", "location"},
		{"my-proj", "europe-west4.evil", "location"},
		{"my-proj", strings.Repeat("a", 53), "location"},
		{"my-proj", "us", "multi-region"},
		{"my-proj", "eu", "multi-region"},
	} {
		got, err := BaseURL(tc.project, tc.location)
		if err == nil {
			t.Errorf("BaseURL(%q, %q) = %q, want a refusal naming the %s", tc.project, tc.location, got, tc.names)
			continue
		}
		if !strings.Contains(err.Error(), tc.names) {
			t.Errorf("BaseURL(%q, %q) = %v, want it to name the %s", tc.project, tc.location, err, tc.names)
		}
		if (tc.project != "" && len(tc.project) > 2 && strings.Contains(err.Error(), tc.project)) ||
			(len(tc.location) > 2 && strings.Contains(err.Error(), tc.location)) {
			t.Errorf("BaseURL(%q, %q) quotes what it was given: %v", tc.project, tc.location, err)
		}
	}
}

// TestAMultiRegionRefusalNamesTheGatewayRoute: the multi-region refusal
// sends the person to the setup's own --base-url route, which the read
// admits for the multi-region host and which keeps the verification call,
// rather than to a block written by hand.
func TestAMultiRegionRefusalNamesTheGatewayRoute(t *testing.T) {
	const route = "--api vertex --base-url https://aiplatform.<us|eu>.rep.googleapis.com/v1/projects/<p>/locations/<loc>"
	for _, loc := range []string{"us", "eu"} {
		_, err := BaseURL("my-proj", loc)
		if err == nil || !strings.Contains(err.Error(), route) {
			t.Errorf("BaseURL(my-proj, %s) = %v, want it to name %q", loc, err, route)
		}
		if err != nil && strings.Contains(err.Error(), "by hand") {
			t.Errorf("BaseURL(my-proj, %s) still sends the person to write the block by hand: %v", loc, err)
		}
		// The route it names is one the read admits.
		base := "https://aiplatform." + loc + ".rep.googleapis.com/v1/projects/my-proj/locations/" + loc
		if err := ValidateBaseURL(base); err != nil {
			t.Errorf("ValidateBaseURL(%s) = %v, want the named route admitted", base, err)
		}
	}
}

// Google's own hosts for Vertex are the global, the regional and the
// multi-region ones, however they are spelt. Any other host is a gateway's.
func TestGoogleHostKnowsGooglesOwnAddresses(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://aiplatform.googleapis.com/v1/projects/p/locations/global":                  true,
		"https://us-central1-aiplatform.googleapis.com/v1/projects/p/locations/us-central1": true,
		"https://aiplatform.eu.rep.googleapis.com/v1/projects/p/locations/eu":               true,
		"https://AIPlatform.GoogleAPIs.com./v1":                                             true,
		"https://aiplatform.googleapis.com:443/v1":                                          true,
		"https://gw.example.org/v1":                                                         false,
		"http://127.0.0.1:8080/v1":                                                          false,
		"https://aiplatform.googleapis.com.example.org/v1":                                  false,
		"https://example.org/v1/projects/aiplatform.googleapis.com/locations/global":        false,
		"https://generativelanguage.googleapis.com/v1":                                      false,
		"https://aiplatform-googleapis.com/v1":                                              false,
		"https://aiplatform.googleap\u0130s.com/v1":                                         false,
		"https://aiplatform.googleapis.com../v1":                                            false,
	} {
		if got := GoogleHost(raw); got != want {
			t.Errorf("GoogleHost(%q) = %v, want %v", raw, got, want)
		}
	}
}
