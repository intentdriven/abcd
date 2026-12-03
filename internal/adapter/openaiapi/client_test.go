package openaiapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testKey is shaped like a provider key so a leak is unmistakable in any
// message a test inspects.
const testKey = "sk-or-v1-0123456789abcdef-not-a-real-key"

// fake is an OpenAI-compatible server that can fail every call. handler
// answers each request; calls counts them, so a test can prove a refusal
// reached no socket.
type fake struct {
	srv   *httptest.Server
	calls atomic.Int32
	last  atomic.Pointer[seen]
}

// seen is what the fake received on its last call.
type seen struct {
	method, path, auth, contentType string
	body                            map[string]json.RawMessage
}

func newFake(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body map[string]json.RawMessage)) *fake {
	t.Helper()
	f := &fake{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		raw, _ := io.ReadAll(r.Body)
		var body map[string]json.RawMessage
		_ = json.Unmarshal(raw, &body)
		f.last.Store(&seen{method: r.Method, path: r.URL.Path, auth: r.Header.Get("Authorization"),
			contentType: r.Header.Get("Content-Type"), body: body})
		handler(w, r, body)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// base is the fake's base URL in the /v1 shape a provider publishes.
func (f *fake) base() string { return f.srv.URL + "/api/v1" }

func completionBody(model, content string) string {
	b, _ := json.Marshal(map[string]any{
		"id": "gen-1", "object": "chat.completion", "model": model,
		"choices": []any{map[string]any{"index": 0, "finish_reason": "stop",
			"message": map[string]any{"role": "assistant", "content": content}}},
	})
	return string(b)
}

func ok(model, content string) func(http.ResponseWriter, *http.Request, map[string]json.RawMessage) {
	return func(w http.ResponseWriter, _ *http.Request, _ map[string]json.RawMessage) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, completionBody(model, content))
	}
}

func status(code int, body string) func(http.ResponseWriter, *http.Request, map[string]json.RawMessage) {
	return func(w http.ResponseWriter, _ *http.Request, _ map[string]json.RawMessage) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

// chatOnly answers the model listing Complete reads before sending
// (size.go) with not found and hands every other request to h, so a test of
// how the chat call stalls is not first held up by the listing stalling the
// same way.
func chatOnly(h func(http.ResponseWriter, *http.Request, map[string]json.RawMessage)) func(http.ResponseWriter, *http.Request, map[string]json.RawMessage) {
	return func(w http.ResponseWriter, r *http.Request, body map[string]json.RawMessage) {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
			http.NotFound(w, r)
			return
		}
		h(w, r, body)
	}
}

// jsonObject is an output contract that admits one JSON object with a
// "verdict" string, the shape a host sub-agent's payload has.
func jsonObject(b []byte) error {
	var v struct {
		Verdict string `json:"verdict"`
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return err
	}
	if v.Verdict == "" {
		return errors.New("verdict is empty")
	}
	return nil
}

func request() Request {
	return Request{
		Model: "typesafe/jev-1.13",
		Brief: Brief{Instructions: "You are the scribe. Emit one JSON object.", Input: "the request document"},
	}
}

func mustClient(t *testing.T, base, key string, opts ...Option) *Client {
	t.Helper()
	c, err := New(base, key, opts...)
	if err != nil {
		t.Fatalf("New(%q): %v", base, err)
	}
	return c
}

// assertNoKey fails when the key reaches an error a caller could print.
func assertNoKey(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), testKey) {
		t.Fatalf("the key reached an error: %v", err)
	}
}

// TestCompleteSendsTheBriefAndValidatesTheAnswer is criterion 1's call: the
// host's brief goes over the chat-completions protocol as the system and user
// messages, the key as a bearer token, the accepted settings as top-level
// fields, and the answer comes back validated, with the model asked for and
// the model the provider reported.
func TestCompleteSendsTheBriefAndValidatesTheAnswer(t *testing.T) {
	f := newFake(t, ok("typesafe/jev-1.13-20260915", `{"verdict":"yes"}`))
	c := mustClient(t, f.base(), testKey)
	req := request()
	req.Settings = map[string]json.RawMessage{"temperature": json.RawMessage(`0`), "seed": json.RawMessage(`42`)}
	res, err := c.Complete(context.Background(), req, jsonObject)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if string(res.Content) != `{"verdict":"yes"}` {
		t.Fatalf("content = %q", res.Content)
	}
	if res.ModelAsked != "typesafe/jev-1.13" || res.ModelReported != "typesafe/jev-1.13-20260915" {
		t.Fatalf("models: asked %q, reported %q", res.ModelAsked, res.ModelReported)
	}
	got := f.last.Load()
	if got.method != http.MethodPost || got.path != "/api/v1/chat/completions" {
		t.Fatalf("request line = %s %s", got.method, got.path)
	}
	if got.auth != "Bearer "+testKey {
		t.Fatal("the key was not sent as a bearer token")
	}
	if !strings.HasPrefix(got.contentType, "application/json") {
		t.Fatalf("content type = %q", got.contentType)
	}
	var msgs []struct{ Role, Content string }
	if err := json.Unmarshal(got.body["messages"], &msgs); err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].Role != "system" || msgs[0].Content != req.Brief.Instructions ||
		msgs[1].Role != "user" || msgs[1].Content != req.Brief.Input {
		t.Fatalf("messages = %+v", msgs)
	}
	if string(got.body["model"]) != `"typesafe/jev-1.13"` || string(got.body["temperature"]) != "0" ||
		string(got.body["seed"]) != "42" || string(got.body["stream"]) != "true" {
		t.Fatalf("body = %v", got.body)
	}
}

// TestNoKeyMeansNoAuthorizationHeader: a local server needs no key, and none
// is invented.
func TestNoKeyMeansNoAuthorizationHeader(t *testing.T) {
	f := newFake(t, ok("local-model", `{"verdict":"no"}`))
	c := mustClient(t, f.base(), "")
	if _, err := c.Complete(context.Background(), request(), jsonObject); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if a := f.last.Load().auth; a != "" {
		t.Fatalf("Authorization = %q, want none", a)
	}
}

// TestAFencedAnswerIsUnwrapped: a model that wraps its JSON in one code fence
// is read for the document inside it, which the contract then judges.
func TestAFencedAnswerIsUnwrapped(t *testing.T) {
	f := newFake(t, ok("m", "```json\n{\"verdict\":\"yes\"}\n```"))
	res, err := mustClient(t, f.base(), testKey).Complete(context.Background(), request(), jsonObject)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if string(res.Content) != `{"verdict":"yes"}` {
		t.Fatalf("content = %q", res.Content)
	}
}

// TestEveryFailureIsRefusedWithoutTheKey drives the fake through every way a
// provider can fail. Each is an error, none carries the key (even when the
// provider's own body echoes it back), and none is mistaken for an answer.
func TestEveryFailureIsRefusedWithoutTheKey(t *testing.T) {
	huge := strings.Repeat("x", MaxResponseBytes+10)
	cases := []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request, map[string]json.RawMessage)
		want    string
	}{
		{"401 echoing the key", status(401, `{"error":{"message":"invalid key `+testKey+`","code":401}}`), "HTTP 401"},
		{"403", status(403, `{"error":{"message":"forbidden"}}`), "HTTP 403"},
		{"429", status(429, `{"error":{"message":"rate limited"}}`), "HTTP 429"},
		{"500", status(500, `upstream exploded`), "HTTP 500"},
		{"502 no body", status(502, ``), "HTTP 502"},
		{"model the provider does not list", status(404, `{"error":{"message":"No endpoints found for typesafe/jev-1.13.","code":404}}`), "HTTP 404"},
		{"bad JSON", status(200, `{"choices": [`), "not a chat completion"},
		{"not an object", status(200, `[1,2,3]`), "not a chat completion"},
		{"huge body", status(200, huge), "larger than"},
		{"huge error body", status(500, huge), "HTTP 500"},
		{"no choices", status(200, `{"model":"m","choices":[]}`), "no choice"},
		{"error object on a 200", status(200, `{"error":{"message":"provider overloaded `+testKey+`","code":502}}`), "reported an error"},
		{"answer fails the output contract", ok("m", `{"verdict":""}`), "output contract"},
		{"answer is prose", ok("m", `I think the answer is yes.`), "output contract"},
		{"answer has an unknown field", ok("m", `{"verdict":"yes","extra":1}`), "output contract"},
		// iss-2609300805371434: an answer that names no model cannot show what
		// answered, so it is refused, never recorded with an empty model.
		{"no model reported", ok("", `{"verdict":"yes"}`), "reported no model"},
		{"blank model reported", ok(" \t", `{"verdict":"yes"}`), "reported no model"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, tc.handler)
			_, err := mustClient(t, f.base(), testKey).Complete(context.Background(), request(), jsonObject)
			if err == nil {
				t.Fatal("Complete succeeded; want a refusal")
			}
			assertNoKey(t, err)
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to name %q", err, tc.want)
			}
			if len(err.Error()) > 1024 {
				t.Fatalf("error is %d bytes; a provider's body must not flood it", len(err.Error()))
			}
		})
	}
}

// TestATimeoutIsRefused: a provider that never answers is refused within the
// client's bound, not waited on.
func TestATimeoutIsRefused(t *testing.T) {
	release := make(chan struct{})
	f := newFake(t, chatOnly(func(w http.ResponseWriter, r *http.Request, _ map[string]json.RawMessage) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer close(release)
	c := mustClient(t, f.base(), testKey, WithTimeout(200*time.Millisecond))
	start := time.Now()
	_, err := c.Complete(context.Background(), request(), jsonObject)
	if err == nil {
		t.Fatal("Complete succeeded against a server that never answered")
	}
	assertNoKey(t, err)
	if !strings.Contains(err.Error(), "no answer within") {
		t.Fatalf("error = %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("the timeout took %s", d)
	}
}

// TestOnlyAConnectionNeverMadeIsUnreachable: a provider that could not be
// reached before anything was sent is ErrUnreachable and ErrNoAnswer, so a
// caller may leave the step to another leg; one that answered, or took the
// brief and never answered, is neither, because the brief may already have
// been sent and an answer may still be on its way.
func TestOnlyAConnectionNeverMadeIsUnreachable(t *testing.T) {
	closed := newFake(t, ok("m", `{"verdict":"yes"}`))
	base := closed.base()
	closed.srv.Close()
	_, err := mustClient(t, base, testKey).Complete(context.Background(), request(), jsonObject)
	if !errors.Is(err, ErrUnreachable) || !errors.Is(err, ErrNoAnswer) || errors.Is(err, ErrBriefCounted) {
		t.Fatalf("a closed server: err = %v, want ErrUnreachable and ErrNoAnswer, not ErrBriefCounted", err)
	}
	assertNoKey(t, err)
	if !strings.Contains(err.Error(), "could not reach") {
		t.Fatalf("error = %v, want the reason kept", err)
	}

	answered := newFake(t, status(500, `{"error":{"message":"down"}}`))
	if _, err := mustClient(t, answered.base(), testKey).Complete(context.Background(), request(), jsonObject); err == nil || errors.Is(err, ErrUnreachable) || errors.Is(err, ErrNoAnswer) {
		t.Fatalf("a server that answered 500: err = %v, want a failure that is neither ErrUnreachable nor ErrNoAnswer", err)
	}

	release := make(chan struct{})
	stalled := newFake(t, func(w http.ResponseWriter, r *http.Request, _ map[string]json.RawMessage) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	defer close(release)
	if _, err := mustClient(t, stalled.base(), testKey, WithTimeout(200*time.Millisecond)).Complete(context.Background(), request(), jsonObject); err == nil || errors.Is(err, ErrUnreachable) || errors.Is(err, ErrNoAnswer) {
		t.Fatalf("a server that took the brief and stalled: err = %v, want a failure that is neither ErrUnreachable nor ErrNoAnswer", err)
	}
}

// TestARedirectIsNeverFollowed: the base URL is pinned; a provider answering
// with a redirect elsewhere is refused and the other host never sees the key
// or the brief.
func TestARedirectIsNeverFollowed(t *testing.T) {
	elsewhere := newFake(t, ok("m", `{"verdict":"yes"}`))
	f := newFake(t, func(w http.ResponseWriter, r *http.Request, _ map[string]json.RawMessage) {
		http.Redirect(w, r, elsewhere.srv.URL+"/steal", http.StatusTemporaryRedirect)
	})
	_, err := mustClient(t, f.base(), testKey).Complete(context.Background(), request(), jsonObject)
	if err == nil {
		t.Fatal("Complete succeeded through a redirect")
	}
	assertNoKey(t, err)
	if !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("error = %v", err)
	}
	if n := elsewhere.calls.Load(); n != 0 {
		t.Fatalf("the redirect target received %d request(s)", n)
	}
}

// TestASettingTheProtocolDoesNotTakeIsRefusedBeforeAnyCall: a setting outside
// the accepted set is refused, naming it, and no request is made.
func TestASettingTheProtocolDoesNotTakeIsRefusedBeforeAnyCall(t *testing.T) {
	f := newFake(t, ok("m", `{"verdict":"yes"}`))
	req := request()
	req.Settings = map[string]json.RawMessage{"model": json.RawMessage(`"anthropic/claude-opus"`)}
	_, err := mustClient(t, f.base(), testKey).Complete(context.Background(), req, jsonObject)
	if err == nil || !strings.Contains(err.Error(), `"model"`) {
		t.Fatalf("error = %v, want a refusal naming the setting", err)
	}
	if n := f.calls.Load(); n != 0 {
		t.Fatalf("a refused request reached the provider %d time(s)", n)
	}
}

// TestAnEmptyModelIsRefusedBeforeAnyCall: the adapter asks for the model it
// is given, and it is never given none.
func TestAnEmptyModelIsRefusedBeforeAnyCall(t *testing.T) {
	f := newFake(t, ok("m", `{"verdict":"yes"}`))
	req := request()
	req.Model = ""
	if _, err := mustClient(t, f.base(), testKey).Complete(context.Background(), req, jsonObject); err == nil {
		t.Fatal("an empty model was sent")
	}
	if n := f.calls.Load(); n != 0 {
		t.Fatalf("reached the provider %d time(s)", n)
	}
}

// TestTheReportedModelIsBoundedAndClean: the provider's model field is
// untrusted, so it is bounded and a hidden or control rune cannot ride it.
func TestTheReportedModelIsBoundedAndClean(t *testing.T) {
	f := newFake(t, ok("evil‮model\x1b[31m"+strings.Repeat("m", 500), `{"verdict":"yes"}`))
	res, err := mustClient(t, f.base(), testKey).Complete(context.Background(), request(), jsonObject)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(res.ModelReported) > MaxModelBytes+3 || strings.ContainsAny(res.ModelReported, "‮\x1b") {
		t.Fatalf("model reported = %q", res.ModelReported)
	}
}

// TestValidateBaseURL: the base URL is pinned per provider block. Plain HTTP
// is admitted only to this machine (a local server), and a URL carrying
// credentials, a query or a fragment is refused.
func TestValidateBaseURL(t *testing.T) {
	good := []string{
		"https://openrouter.ai/api/v1",
		"https://api.example.com/v1/",
		"http://127.0.0.1:8080/v1",
		"http://localhost:11434/v1",
		"http://[::1]:8000/v1",
	}
	for _, u := range good {
		if err := ValidateBaseURL(u); err != nil {
			t.Errorf("ValidateBaseURL(%q) = %v, want nil", u, err)
		}
	}
	bad := []string{
		"", "openrouter.ai/api/v1", "ftp://example.com/v1",
		"http://example.com/v1", "http://192.0.2.10/v1",
		"https://user:" + testKey + "@example.com/v1",
		"https://example.com/v1?key=" + testKey,
		"https://example.com/v1#frag",
		"https:///v1",
	}
	for _, u := range bad {
		err := ValidateBaseURL(u)
		if err == nil {
			t.Errorf("ValidateBaseURL(%q) = nil, want a refusal", u)
		}
		assertNoKey(t, err)
	}
}

// TestAcceptedSettingsIsACopy: the declaration cannot be widened by a caller.
func TestAcceptedSettingsIsACopy(t *testing.T) {
	a := AcceptedSettings()
	a[0] = "model"
	if AcceptedSettings()[0] == "model" {
		t.Fatal("AcceptedSettings returned the package's own slice")
	}
	for _, k := range AcceptedSettings() {
		if k == "model" || k == "messages" || k == "stream" {
			t.Fatalf("AcceptedSettings admits %q, which the adapter itself sets", k)
		}
	}
}

// awkwardKey carries every character an encoder escapes: '/' (PHP's
// json_encode), '<', '>', '&' and the apostrophe (Go's HTML-safe JSON and
// HTML), '"' and '\\' (every JSON encoder and Go's %q), '+' and ' ' (a URL's
// query) and a non-ASCII letter (\u escapes and QuoteToASCII). A throwaway
// value, not a real credential.
const awkwardKey = `sk-aw/k+w<a>r&d'k"e\y é`

// escapedForms are representations of awkwardKey a provider may echo, each
// hand-written rather than derived from the code under test.
// Every backslash below is written \x5c, so the escapes are the text a
// provider sends rather than a Go escape.
var escapedForms = []string{
	awkwardKey,
	"sk-aw\x5c/k+w<a>r&d'k\x5c\x22e\x5c\x5cy \u00e9",                     // PHP json_encode, unicode kept
	"sk-aw\x5c/k+w<a>r&d'k\x5c\x22e\x5c\x5cy \x5cu00e9",                  // PHP json_encode default
	"sk-aw/k+w\x5cu003ca\x5cu003er\x5cu0026d'k\x5c\x22e\x5c\x5cy \u00e9", // Go encoding/json
	"sk-aw/k+w<a>r&d'k\x5c\x22e\x5c\x5cy \x5cu00e9",                      // Go %+q / QuoteToASCII
	"sk-aw/k+w&lt;a&gt;r&amp;d&#39;k&#34;e\x5cy \u00e9",                  // html.EscapeString
	"sk-aw%2Fk%2Bw%3Ca%3Er%26d%27k%22e%5Cy+%C3%A9",                       // url.QueryEscape
	"sk-aw%2Fk+w%3Ca%3Er&d%27k%22e%5Cy%20%C3%A9",                         // url.PathEscape
	"\x5cu0073\x5cu006b\x5cu002d\x5cu0061\x5cu0077",                      // every rune \u-escaped (prefix)
	"&#115;&#107;&#45;&#97;&#119;",                                       // every rune a numeric entity (prefix)
}

// assertNoKeyForm fails when any representation of awkwardKey, or its
// distinctive prefix, reaches text a caller could print or record.
func assertNoKeyForm(t *testing.T, where, s string) {
	t.Helper()
	for _, f := range escapedForms {
		if strings.Contains(s, f) {
			t.Fatalf("%s carries the key as %q: %s", where, f, s)
		}
	}
	for _, prefix := range []string{"sk-aw", "sk\x5cu002daw"} {
		if strings.Contains(s, prefix) {
			t.Fatalf("%s carries the key's prefix %q: %s", where, prefix, s)
		}
	}
}

// TestNoRepresentationOfTheKeySurvivesInAnError: a provider may echo the key
// in any field, in any encoding its stack applies, and in a body that is not
// JSON at all. Whatever the shape, the key reaches no error and no result.
func TestNoRepresentationOfTheKeySurvivesInAnError(t *testing.T) {
	var cases []struct {
		name    string
		handler func(http.ResponseWriter, *http.Request, map[string]json.RawMessage)
		want    string
	}
	add := func(name string, h func(http.ResponseWriter, *http.Request, map[string]json.RawMessage), want string) {
		cases = append(cases, struct {
			name    string
			handler func(http.ResponseWriter, *http.Request, map[string]json.RawMessage)
			want    string
		}{name, h, want})
	}
	for i, f := range escapedForms[1:5] {
		add(fmt.Sprintf("401 detail field, JSON form %d", i+1), status(401, `{"detail":"bad key `+f+`"}`), "HTTP 401")
		add(fmt.Sprintf("401 error.message, JSON form %d", i+1), status(401, `{"error":{"message":"bad key `+f+`"}}`), "HTTP 401")
		add(fmt.Sprintf("200 error beside the message, JSON form %d", i+1), status(200, `{"error":{"code":401,"key":"`+f+`"}}`), "reported an error")
	}
	add("401 every rune \\u-escaped", status(401, `{"detail":"`+jsonEscapeAll(awkwardKey)+`"}`), "HTTP 401")
	add("401 HTML body", status(401, `<p>bad key `+escapedForms[5]+`</p>`), "HTTP 401")
	add("401 HTML body, numeric entities", status(401, `<p>bad key `+htmlNumericAll(awkwardKey)+`</p>`), "HTTP 401")
	add("401 query-escaped", status(401, `rejected GET /v1/models?key=`+escapedForms[6]), "HTTP 401")
	add("401 path-escaped", status(401, `rejected /keys/`+escapedForms[7]), "HTTP 401")
	add("contract quotes the answer", ok("m", awkwardKey), "output contract")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, tc.handler)
			quoting := func(b []byte) error { return fmt.Errorf("want a verdict, got %q and %+q", b, b) }
			_, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), quoting)
			if err == nil {
				t.Fatal("Complete succeeded; want a refusal")
			}
			assertNoKeyForm(t, "the error", err.Error())
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to name %q", err, tc.want)
			}
		})
	}
}

// TestTheReportedModelNeverCarriesTheKey: the model a provider reports is
// recorded and quoted in a denylist refusal, so a provider that reports the
// key as its model has it scrubbed like any other text it sends.
func TestTheReportedModelNeverCarriesTheKey(t *testing.T) {
	f := newFake(t, ok("vendor/"+awkwardKey, `{"verdict":"yes"}`))
	res, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), jsonObject)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	assertNoKeyForm(t, "the reported model", res.ModelReported)
	if !strings.HasPrefix(res.ModelReported, "vendor/") {
		t.Fatalf("model reported = %q, want the provider's text around the key kept", res.ModelReported)
	}
}

// TestAnAdmittedAnswerNeverCarriesTheKey: an answer the output contract
// admits is the payload a verb records, so a provider that echoes the key in
// it, in any encoding a reader of the payload would undo, has it scrubbed
// like any other text it sends; the rest of the answer is kept.
func TestAnAdmittedAnswerNeverCarriesTheKey(t *testing.T) {
	verdict := func(b []byte) error {
		var v struct {
			Verdict string `json:"verdict"`
		}
		if err := json.Unmarshal(b, &v); err != nil || v.Verdict == "" {
			return errors.New("not a verdict")
		}
		return nil
	}
	type answer struct {
		name, content string
		contract      func([]byte) error
	}
	var answers []answer
	for i, f := range escapedForms[1:5] {
		answers = append(answers, answer{fmt.Sprintf("JSON form %d in a field", i+1), `{"verdict":"keep","note":"said ` + f + `"}`, verdict})
	}
	answers = append(answers,
		answer{"every rune \\u-escaped", `{"verdict":"keep","note":"` + jsonEscapeEveryRune(awkwardKey) + `"}`, verdict},
		answer{"a mixed encoder's escapes", `{"verdict":"keep","note":"` + jsonEscapeMixed(awkwardKey) + `"}`, verdict},
		answer{"a numeric-entity form in a field", `{"verdict":"keep","note":"` + htmlNumericAll(awkwardKey) + `","other":"a &amp; b"}`, verdict},
		answer{"the key as a field name", `{"verdict":"keep",` + mustJSON(t, awkwardKey) + `:1}`, verdict},
		answer{"fenced", "```json\n{\"verdict\":\"keep\",\"note\":" + mustJSON(t, awkwardKey) + "}\n```", verdict},
		answer{"plain text, no contract", "the key is " + awkwardKey, nil},
		answer{"plain text, HTML-escaped", "the key is " + escapedForms[5], nil},
		answer{"plain text, every rune an entity", "the key is " + htmlNumericAll(awkwardKey), nil},
	)
	for _, a := range answers {
		t.Run(a.name, func(t *testing.T) {
			f := newFake(t, ok("vendor/m", a.content))
			res, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), a.contract)
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			assertNoKeyForm(t, "the answer", string(res.Content))
			// A reader of the payload decodes it: what it reads carries no
			// key either.
			var v any
			if json.Unmarshal(res.Content, &v) == nil {
				dec, _ := json.Marshal(v)
				assertNoKeyForm(t, "the decoded answer", html.UnescapeString(string(dec)))
				var got struct{ Verdict, Other string }
				if json.Unmarshal(res.Content, &got) != nil || got.Verdict != "keep" {
					t.Fatalf("answer = %s, want the verdict kept", res.Content)
				}
				if strings.Contains(a.content, `"other"`) && got.Other != "a &amp; b" {
					t.Fatalf("answer = %s, want a field without the key kept as written", res.Content)
				}
			} else if !strings.HasPrefix(string(res.Content), "the key is ") {
				t.Fatalf("answer = %q, want the text around the key kept", res.Content)
			}
		})
	}
	// An answer carrying no key is returned exactly as the provider wrote it.
	const clean = `{"verdict":"keep",  "note":"café &amp; \/"}`
	f := newFake(t, ok("vendor/m", clean))
	res, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), verdict)
	if err != nil || string(res.Content) != clean {
		t.Fatalf("Complete = %q, %v; want the answer untouched", res.Content, err)
	}
}

// TestAnAnswerWithContentAfterItsDocumentIsScrubbedWhole: an answer that is a
// JSON document followed by a stray '}' or ']' and more is not one document,
// so it is judged as text, every byte of it: a key escaped rune by rune after
// the stray closer reaches no result.
func TestAnAnswerWithContentAfterItsDocumentIsScrubbedWhole(t *testing.T) {
	every := jsonEscapeEveryRune(awkwardKey)
	for _, tc := range []struct{ name, lead string }{
		{"an object and a stray brace", `{"verdict":"keep"}}`},
		{"an array and a stray bracket", `["keep"]]`},
		{"an array and a stray brace", `["keep"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, ok("vendor/m", tc.lead+" "+every))
			res, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), nil)
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			assertNoKeyForm(t, "the answer", string(res.Content))
			if !strings.HasPrefix(string(res.Content), tc.lead) {
				t.Fatalf("answer = %q, want the text before the key kept", res.Content)
			}
		})
	}
}

// TestAnAnswerWhoseMemberNamesRepeatIsJudgedInItsTextForm: an answer in which
// an object names one member twice is judged in its text form, every byte of
// it, so no form of the key reaches the result, whatever numbers the answer
// holds besides.
func TestAnAnswerWhoseMemberNamesRepeatIsJudgedInItsTextForm(t *testing.T) {
	every := jsonEscapeEveryRune(awkwardKey)
	for _, tc := range []struct{ name, content string }{
		{"a repeated top-level member", `{"verdict":"` + every + `","verdict":"keep"}`},
		{"a repeated nested member", `{"verdict":"keep","note":{"text":"` + every + `","text":"x"}}`},
		{"a repeated member after a number beyond a float64", `{"n":1e400,"verdict":"` + every + `","verdict":"keep"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t, ok("vendor/m", tc.content))
			res, err := mustClient(t, f.base(), awkwardKey).Complete(context.Background(), request(), nil)
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			assertNoKeyForm(t, "the answer", string(res.Content))
			if strings.Contains(unescapeJSONText(string(res.Content)), awkwardKey) {
				t.Fatalf("the answer read with its escapes undone carries the key: %s", res.Content)
			}
		})
	}
}

// TestABodyWithContentAfterItsDocumentIsNotDecoded: a body that is a JSON
// document followed by a stray '}' or ']' is not a JSON document, so it is
// returned as it is, every byte kept, rather than rendered again from the
// document alone.
func TestABodyWithContentAfterItsDocumentIsNotDecoded(t *testing.T) {
	for _, body := range []string{`{"detail":"x"}}`, `{"detail":"x"}} said more`, `["x"]]`, `["x"]] said more`} {
		if text, decoded := decodedBody([]byte(body)); decoded || text != body {
			t.Errorf("decodedBody(%q) = %q, %v; want the body as it is, not decoded", body, text, decoded)
		}
	}
	if text, decoded := decodedBody([]byte("{\"detail\":\"\\u0078\"}\n ")); !decoded || text != `{"detail":"x"}` {
		t.Errorf("decodedBody of one document and whitespace = %q, %v; want it decoded", text, decoded)
	}
}

func mustJSON(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestScrubKeepsTextWithoutTheKey: the scrub removes the key and nothing
// else, and an empty key scrubs nothing.
func TestScrubKeepsTextWithoutTheKey(t *testing.T) {
	if got := Scrub("rate limited: slow down", awkwardKey); got != "rate limited: slow down" {
		t.Fatalf("Scrub changed text without the key: %q", got)
	}
	if got := Scrub("anything", ""); got != "anything" {
		t.Fatalf("Scrub with no key = %q", got)
	}
	for _, f := range escapedForms[:8] {
		if got := Scrub("x "+f+" y", awkwardKey); got != "x [credential] y" {
			t.Fatalf("Scrub(%q) = %q", f, got)
		}
	}
}

func jsonEscapeAll(s string) string {
	var b strings.Builder
	for _, r := range s {
		fmt.Fprintf(&b, `\u%04x`, r)
	}
	return b.String()
}

func htmlNumericAll(s string) string {
	var b strings.Builder
	for _, r := range s {
		fmt.Fprintf(&b, "&#%d;", r)
	}
	return b.String()
}

// jsonEscapeEveryRune writes every rune of s as a JSON \u escape, a rune
// above the Basic Multilingual Plane as a surrogate pair. Every backslash is
// written \x5c, so the escape is the text a provider sends.
func jsonEscapeEveryRune(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r > 0xFFFF {
			r -= 0x10000
			fmt.Fprintf(&b, "\x5cu%04x\x5cu%04X", 0xD800+(r>>10), 0xDC00+(r&0x3FF))
			continue
		}
		fmt.Fprintf(&b, "\x5cu%04x", r)
	}
	return b.String()
}

// jsonEscapeMixed writes s the way a mixed encoder may: ASCII letters as \u
// escapes in upper-case hex, '/', '"' and the backslash as short escapes, and
// every other rune as it is.
func jsonEscapeMixed(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '/' || r == '"' || r == 0x5c:
			b.WriteByte(0x5c)
			b.WriteRune(r)
		case r < 0x80 && ('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z'):
			fmt.Fprintf(&b, "\x5cu%04X", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// TestAnEscapedKeyInAnUndecodableBodyIsScrubbed: a body that is not
// decodable JSON (plain text, or a JSON body the provider cut short) is
// scrubbed as thoroughly as one that is: the key written as JSON escapes,
// ordinary ASCII runes included, reaches no error, and neither does a key
// that itself carries a backslash sequence or a character reference written
// literally, which a decoding step would otherwise rewrite before the scrub.
func TestAnEscapedKeyInAnUndecodableBodyIsScrubbed(t *testing.T) {
	const astralKey = "sk-astral-\U0001F600-key"
	const backslashKey = "sk-back\x5cnslash\x5cu0041-key"
	const ampKey = "sk-amp&amp;&#65;-key"
	type tc struct{ name, key, prefix, body string }
	var cases []tc
	for _, k := range []struct{ key, prefix string }{{awkwardKey, "sk-aw"}, {astralKey, "sk-astral"}} {
		every, mixed := jsonEscapeEveryRune(k.key), jsonEscapeMixed(k.key)
		cases = append(cases,
			tc{"plain text, every rune escaped", k.key, k.prefix, "bad key " + every + " was refused"},
			tc{"plain text, mixed escapes", k.key, k.prefix, "bad key " + mixed + " was refused"},
			tc{"JSON cut at the bound, every rune escaped", k.key, k.prefix,
				`{"detail":"bad key ` + every + strings.Repeat("x", maxErrorBodyBytes) + `"}`},
			tc{"JSON cut short, mixed escapes", k.key, k.prefix, `{"detail":"bad key ` + mixed},
		)
	}
	cases = append(cases,
		tc{"plain text, a key with a literal backslash sequence", backslashKey, "sk-back", "bad key " + backslashKey + " was refused"},
		tc{"plain text, a key with a literal character reference", ampKey, "sk-amp", "bad key " + ampKey + " was refused"},
		tc{"JSON, a key with a literal character reference", ampKey, "sk-amp", `{"detail":"bad key ` + ampKey + `"}`},
	)
	for _, c := range cases {
		t.Run(c.name+" "+c.prefix, func(t *testing.T) {
			f := newFake(t, status(401, c.body))
			_, err := mustClient(t, f.base(), c.key).Complete(context.Background(), request(), nil)
			if err == nil {
				t.Fatal("Complete succeeded; want a refusal")
			}
			msg := err.Error()
			if !strings.Contains(msg, "HTTP 401") {
				t.Fatalf("error = %v, want it to name HTTP 401", err)
			}
			for _, leak := range []string{c.prefix, jsonEscapeEveryRune(c.prefix), jsonEscapeMixed(c.prefix)} {
				if strings.Contains(msg, leak) {
					t.Fatalf("the error carries the key as %q: %s", leak, msg)
				}
			}
			// A body cut at the error-body bound is not quoted at all
			// (iss-2610031210435016); every other body is quoted, scrubbed.
			if strings.HasPrefix(c.name, "JSON cut at the bound") {
				if !strings.Contains(msg, "cut off") {
					t.Fatalf("error = %s, want the body named as cut off and not quoted", msg)
				}
			} else if !strings.Contains(msg, "[credential]") {
				t.Fatalf("error = %s, want the key replaced by [credential] and the provider's text around it kept", msg)
			}
		})
	}
}

// TestUnescapeJSONText: every JSON string escape is undone once, wherever it
// stands in the text, and anything that is not a well-formed escape is left
// exactly as it is. Every backslash below is written \x5c.
func TestUnescapeJSONText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"plain text", "plain text"},
		{"\x5cu006B\x5cu0065y", "key"},
		{"\x5cu00e9 \x5cu00E9", "é é"},
		{"\x5cud83d\x5cude00", "\U0001F600"},
		{"\x5cuD83D\x5cuDE00!", "\U0001F600!"},
		{"\x5c/ \x5c\x22 \x5c\x5c \x5cb\x5cf\x5cn\x5cr\x5ct", "/ \x22 \x5c \b\f\n\r\t"},
		{"\x5c\x5cu006b", "\x5cu006b"},
		{"\x5cq \x5cx41", "\x5cq \x5cx41"},
		{"\x5cu12", "\x5cu12"},
		{"\x5cuZZZZ", "\x5cuZZZZ"},
		{"\x5cu12G4", "\x5cu12G4"},
		{"end\x5c", "end\x5c"},
		{"\x5cud83d alone", "\x5cud83d alone"},
		{"\x5cude00 alone", "\x5cude00 alone"},
		{"\x5cud83d\x5cu0041", "\x5cud83dA"},
		{"\x5cu0000", "\x00"},
		{"\xff\x5cu0041", "\xffA"},
	} {
		if got := unescapeJSONText(c.in); got != c.want {
			t.Errorf("unescapeJSONText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// proxyChildEnv carries the base URL a TestProxyHelperProcess child calls;
// the child runs only when it is set.
const proxyChildEnv = "OPENAIAPI_TEST_PROXY_CHILD_BASE"

// TestALocalhostBaseURLIsNeverProxiedWhateverItsCase: plain http is admitted
// only to this machine, and a call to this machine is never proxied, however
// the base URL spells localhost. net/http's proxy exclusion compares the host
// with "localhost" case-sensitively, so a base URL spelled LOCALHOST would
// otherwise send the bearer key through HTTP_PROXY in cleartext. net/http
// reads the proxy variables once per process, so each call runs in a child
// process with HTTP_PROXY and HTTPS_PROXY aimed at a fake proxy that records
// whatever reaches it.
func TestALocalhostBaseURLIsNeverProxiedWhateverItsCase(t *testing.T) {
	if testing.Short() {
		t.Skip("runs child processes")
	}
	var proxied atomic.Int32
	var proxiedAuth atomic.Pointer[string]
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxied.Add(1)
		a := r.Method + " " + r.Host + " " + r.Header.Get("Authorization")
		proxiedAuth.Store(&a)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(proxy.Close)
	provider := newFake(t, ok("m", `{"verdict":"yes"}`))
	port := provider.srv.Listener.Addr().(*net.TCPAddr).Port

	var env []string
	for _, kv := range os.Environ() {
		switch strings.ToUpper(strings.SplitN(kv, "=", 2)[0]) {
		case "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY", "REQUEST_METHOD", proxyChildEnv:
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HTTP_PROXY="+proxy.URL, "HTTPS_PROXY="+proxy.URL)

	for _, c := range []struct {
		host      string
		scheme    string
		wantReply bool
	}{
		{"localhost", "http", true},
		{"LOCALHOST", "http", true},
		{"LocalHost", "http", true},
		{"LOCALHOST", "https", false}, // the fake speaks no TLS; only the route is judged
	} {
		base := fmt.Sprintf("%s://%s:%d/api/v1", c.scheme, c.host, port)
		t.Run(c.scheme+" "+c.host, func(t *testing.T) {
			before, calls := proxied.Load(), provider.calls.Load()
			cmd := exec.Command(os.Args[0], "-test.run=^TestProxyHelperProcess$", "-test.count=1")
			cmd.Env = append(append([]string(nil), env...), proxyChildEnv+"="+base)
			out, err := cmd.CombinedOutput()
			if n := proxied.Load() - before; n != 0 {
				t.Fatalf("%s was sent through the proxy (%d request(s), last %q); a call to this machine is never proxied\n%s",
					base, n, *proxiedAuth.Load(), out)
			}
			if !c.wantReply {
				return
			}
			if err != nil {
				t.Fatalf("child: %v\n%s", err, out)
			}
			if provider.calls.Load() == calls {
				t.Fatalf("%s reached no provider\n%s", base, out)
			}
			if got := provider.last.Load().auth; got != "Bearer "+testKey {
				t.Fatalf("the provider saw Authorization %q, want the bearer key sent to it directly", got)
			}
		})
	}
}

// TestProxyHelperProcess is TestALocalhostBaseURLIsNeverProxiedWhateverItsCase's
// child: it makes one call to the base URL it is given and fails on a
// refusal. It is skipped in every other run.
func TestProxyHelperProcess(t *testing.T) {
	base := os.Getenv(proxyChildEnv)
	if base == "" {
		t.Skip("the child of TestALocalhostBaseURLIsNeverProxiedWhateverItsCase")
	}
	c, err := New(base, testKey, WithTimeout(10*time.Second))
	if err != nil {
		t.Fatalf("New(%q): %v", base, err)
	}
	if _, err := c.Complete(context.Background(), request(), jsonObject); err != nil {
		t.Fatalf("Complete: %v", err)
	}
}
