package vertexai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// A conversation that offers tools (converse.go), against an httptest server
// that plays the model's turns in order.

// script is a Vertex endpoint that answers the n-th request with turns[n] and
// repeats the last one, keeping every request body.
type script struct {
	srv    *httptest.Server
	mu     sync.Mutex
	turns  []http.HandlerFunc
	bodies []string
}

func newScript(t *testing.T, turns ...http.HandlerFunc) *script {
	t.Helper()
	s := &script{turns: turns}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		n := len(s.bodies)
		s.bodies = append(s.bodies, string(raw))
		turn := s.turns[min(n, len(s.turns)-1)]
		s.mu.Unlock()
		turn(w, r)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *script) sent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.bodies...)
}

func (s *script) client(t *testing.T) *Client {
	t.Helper()
	c, err := New(s.srv.URL+"/v1/projects/my-proj/locations/global", vertexKey)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// modelEvent is one streamed response holding parts, which are raw part objects.
func modelEvent(finish string, parts ...string) string {
	cand := `{"content":{"role":"model","parts":[` + strings.Join(parts, ",") + `]}`
	if finish != "" {
		cand += `,"finishReason":"` + finish + `"`
	}
	usage := ""
	if finish != "" {
		usage = `,"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":5,"thoughtsTokenCount":2,"totalTokenCount":17}`
	}
	return `{"candidates":[` + cand + `}],"modelVersion":"gemini-2.5-flash-001","responseId":"r-1"` + usage + `}`
}

func turnOf(events ...string) http.HandlerFunc { return serveSSE(sse(events...)) }

const readCall = `{"functionCall":{"id":"c1","name":"read_file","args":{"path":"a.go"}},"thoughtSignature":"c2lnLUE="}`

// talk records what a conversation asks of its caller.
type talk struct {
	calls  []string
	rounds []modelapi.Round
	next   func(round, bytes int) (modelapi.Step, string)
	done   func(modelapi.Round) error
	answer func(size func(json.RawMessage) int) json.RawMessage
}

func (k *talk) Tools() []modelapi.Tool {
	return []modelapi.Tool{{Name: "read_file", Description: "read one", Parameters: json.RawMessage(`{"type":"OBJECT"}`)}}
}

func (k *talk) Answer(_ context.Context, name string, args json.RawMessage, size func(json.RawMessage) int) json.RawMessage {
	k.calls = append(k.calls, name+" "+string(args))
	out := json.RawMessage(`{"content":"package a"}`)
	if k.answer != nil {
		out = k.answer(size)
	}
	return out
}

func (k *talk) Next(round, bytes int) (modelapi.Step, string) {
	if k.next != nil {
		return k.next(round, bytes)
	}
	return modelapi.StepTools, ""
}

func (k *talk) Done(r modelapi.Round) error {
	k.rounds = append(k.rounds, r)
	if k.done != nil {
		return k.done(r)
	}
	return nil
}

func converse(t *testing.T, s *script, k *talk) (modelapi.Result, error) {
	t.Helper()
	return s.client(t).Converse(context.Background(), ask("gemini-2.5-flash"), k, nil)
}

// wire is a request body as the protocol shapes it.
type wireBody struct {
	Contents []struct {
		Role  string           `json:"role"`
		Parts []map[string]any `json:"parts"`
	} `json:"contents"`
	Tools []struct {
		FunctionDeclarations []struct {
			Name string `json:"name"`
		} `json:"functionDeclarations"`
	} `json:"tools"`
	ToolConfig *struct {
		FunctionCallingConfig struct {
			Mode string `json:"mode"`
		} `json:"functionCallingConfig"`
	} `json:"toolConfig"`
}

func decodeBody(t *testing.T, raw string) wireBody {
	t.Helper()
	var b wireBody
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return b
}

func decoded(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return m
}

// The model's turn goes back part for part as it came, a thought signature in
// it included, each call is answered in order, and the counts of every request
// are summed.
func TestAToolCallIsAnsweredAndTheModelsTurnGoesBackUnchanged(t *testing.T) {
	second := `{"functionCall":{"name":"read_file","args":{"path":"b.go"}}}`
	signed := `{"text":"","thoughtSignature":"c2lnLUI="}`
	s := newScript(t,
		turnOf(modelEvent("", readCall), modelEvent("STOP", second, signed)),
		turnOf(modelEvent("STOP", `{"text":"the answer"}`)))
	k := &talk{}
	res, err := converse(t, s, k)
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Content) != "the answer" || res.FinishReason != "STOP" {
		t.Fatalf("result %q, finish %q", res.Content, res.FinishReason)
	}
	if want := []string{`read_file {"path":"a.go"}`, `read_file {"path":"b.go"}`}; !reflect.DeepEqual(k.calls, want) {
		t.Fatalf("calls %q, want %q", k.calls, want)
	}
	u := res.Usage
	if u == nil || *u.PromptTokens != 20 || *u.CompletionTokens != 14 || *u.ReasoningTokens != 4 || *u.TotalTokens != 34 {
		t.Fatalf("usage over both requests = %+v", u)
	}
	if len(k.rounds) != 2 || k.rounds[0].N != 1 || k.rounds[1].N != 2 || *k.rounds[1].Usage.PromptTokens != 10 {
		t.Fatalf("rounds %+v", k.rounds)
	}
	sent := s.sent()
	if len(sent) != 2 {
		t.Fatalf("%d requests", len(sent))
	}
	first := decodeBody(t, sent[0])
	if len(first.Tools) != 1 || len(first.Tools[0].FunctionDeclarations) != 1 || first.Tools[0].FunctionDeclarations[0].Name != "read_file" || first.ToolConfig != nil {
		t.Fatalf("the first request offers %+v", first.Tools)
	}
	if k.rounds[0].Bytes < len(sent[0]) {
		t.Fatalf("round 1 states %d bytes, and %d were sent", k.rounds[0].Bytes, len(sent[0]))
	}
	next := decodeBody(t, sent[1])
	if len(next.Contents) != 3 || next.Contents[1].Role != "model" || next.Contents[2].Role != "user" {
		t.Fatalf("contents %+v", next.Contents)
	}
	var want []map[string]any
	for _, p := range []string{readCall, second, signed} {
		want = append(want, decoded(t, p))
	}
	if !reflect.DeepEqual(next.Contents[1].Parts, want) {
		t.Fatalf("the model's turn went back as %v, want %v", next.Contents[1].Parts, want)
	}
	answers := next.Contents[2].Parts
	if len(answers) != 2 {
		t.Fatalf("answers %v", answers)
	}
	one, two := answers[0]["functionResponse"].(map[string]any), answers[1]["functionResponse"].(map[string]any)
	if one["name"] != "read_file" || one["id"] != "c1" || two["id"] != nil {
		t.Fatalf("answers name %v %v, ids %v %v", one["name"], two["name"], one["id"], two["id"])
	}
	if !strings.Contains(sent[1], `"response":{"content":"package a"}`) {
		t.Fatalf("the answer did not travel: %s", sent[1])
	}
}

// At the caller's last step the model is asked once more with no call allowed.
func TestTheLastRequestAsksForNoToolCall(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)), turnOf(modelEvent("STOP", `{"text":"cut short answer"}`)))
	k := &talk{next: func(round, _ int) (modelapi.Step, string) {
		if round == 2 {
			return modelapi.StepLast, "the bytes are spent"
		}
		return modelapi.StepTools, ""
	}}
	res, err := converse(t, s, k)
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Content) != "cut short answer" {
		t.Fatalf("content %q", res.Content)
	}
	sent := s.sent()
	last := decodeBody(t, sent[1])
	if last.ToolConfig == nil || last.ToolConfig.FunctionCallingConfig.Mode != "NONE" || len(last.Tools) != 1 {
		t.Fatalf("the last request: %s", sent[1])
	}
	if !strings.Contains(sent[1], lastNote) {
		t.Fatalf("the last request does not ask for the answer: %s", sent[1])
	}
}

// A conversation whose first request is its last offers nothing.
func TestALastFirstRequestOffersNoTool(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", `{"text":"answer"}`)))
	k := &talk{next: func(int, int) (modelapi.Step, string) { return modelapi.StepLast, "no room" }}
	if _, err := converse(t, s, k); err != nil {
		t.Fatal(err)
	}
	b := decodeBody(t, s.sent()[0])
	if len(b.Tools) != 0 || b.ToolConfig != nil || !strings.Contains(s.sent()[0], lastNote) {
		t.Fatalf("request %s", s.sent()[0])
	}
}

// A model that asks for a tool after it was told to answer has given no
// answer, and nothing more is sent.
func TestACallAfterTheLastStepIsNoAnswer(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)))
	k := &talk{next: func(round, _ int) (modelapi.Step, string) {
		if round == 2 {
			return modelapi.StepLast, "enough"
		}
		return modelapi.StepTools, ""
	}}
	_, err := converse(t, s, k)
	var rejected *modelapi.RejectedAnswer
	if !errors.As(err, &rejected) {
		t.Fatalf("err %v", err)
	}
	if len(s.sent()) != 2 || len(k.calls) != 1 {
		t.Fatalf("%d requests, %d calls answered", len(s.sent()), len(k.calls))
	}
	if u := rejected.Usage; u == nil || *u.PromptTokens != 20 {
		t.Fatalf("the refused answer carries %+v", rejected.Usage)
	}
}

// A stop before the first request sends nothing; a later one is a broken
// conversation, never a call that did not leave.
func TestAStoppedConversationSendsNothingMore(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)))
	k := &talk{next: func(int, int) (modelapi.Step, string) { return modelapi.StepStop, "too dear" }}
	_, err := converse(t, s, k)
	if !errors.Is(err, modelapi.ErrRefusedBeforeCall) || !strings.Contains(err.Error(), "too dear") || len(s.sent()) != 0 {
		t.Fatalf("err %v, %d requests", err, len(s.sent()))
	}
	k = &talk{next: func(round, _ int) (modelapi.Step, string) {
		if round > 1 {
			return modelapi.StepStop, "too dear now"
		}
		return modelapi.StepTools, ""
	}}
	_, err = converse(t, s, k)
	if err == nil || errors.Is(err, modelapi.ErrRefusedBeforeCall) || !strings.Contains(err.Error(), "too dear now") || len(s.sent()) != 1 {
		t.Fatalf("err %v, %d requests", err, len(s.sent()))
	}
}

// A failure after the first request reads as neither a call that never left
// nor a request turned down as it stood: earlier requests may be billed.
func TestALaterRequestsFailureIsNotACallThatNeverLeft(t *testing.T) {
	echo := serveStatus(400, `{"error":{"message":"bad key `+vertexKey+` for projects/my-proj"}}`)
	s := newScript(t, turnOf(modelEvent("STOP", readCall)), echo)
	k := &talk{}
	_, err := converse(t, s, k)
	if err == nil {
		t.Fatal("no error")
	}
	if _, status := modelapi.Status(err); status || errors.Is(err, modelapi.ErrRefusedBeforeCall) || errors.Is(err, modelapi.ErrNoAnswer) {
		t.Fatalf("a later request's failure reads as %#v", err)
	}
	if leak := keyLeak(err.Error()); leak != "" || strings.Contains(err.Error(), "my-proj") {
		t.Fatalf("the error carries %q or the project: %s", leak, err)
	}
	if !strings.Contains(err.Error(), "400") {
		t.Fatalf("the error does not say what failed: %s", err)
	}
	if len(k.rounds) != 2 || k.rounds[1].Err == nil {
		t.Fatalf("rounds %+v", k.rounds)
	}
	// The first request's own failure stays what it was.
	s = newScript(t, echo)
	_, err = converse(t, s, &talk{})
	if st, ok := modelapi.Status(err); !ok || st.Code != 400 {
		t.Fatalf("the first request's failure: %v", err)
	}
}

// What the model sends in a call is scrubbed of the key before the caller sees
// it, and a call's name of this connection's project too. The arguments keep
// the project's name: a tool looks files up by them.
func TestAToolCallCarriesNoKeyAndItsArgumentsKeepTheProject(t *testing.T) {
	escaped, _ := json.Marshal(vertexKey)
	call := `{"functionCall":{"name":"read_file","args":{"path":` + string(escaped) + `,"also":"services/MY-PROJ/run"}}}`
	named := `{"functionCall":{"name":"x-` + keyCore + `-my-proj","args":{"path":"vk-` + keyCore + `/+é"}}}`
	s := newScript(t, turnOf(modelEvent("STOP", call, named)), turnOf(modelEvent("STOP", `{"text":"key `+keyCore+`"}`)))
	k := &talk{}
	res, err := converse(t, s, k)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(k.calls, "\n") + "\n" + string(res.Content)
	if strings.Contains(all, vertexKey) {
		t.Fatalf("the caller was handed %q", all)
	}
	if !strings.Contains(k.calls[0], "services/MY-PROJ/run") {
		t.Fatalf("the arguments were changed: %q", k.calls[0])
	}
	for _, call := range k.calls {
		name, _, _ := strings.Cut(call, " ")
		if strings.Contains(strings.ToLower(name), "my-proj") {
			t.Fatalf("the caller was handed the name %q", name)
		}
	}
	// What goes back to the provider is what it sent.
	if !strings.Contains(s.sent()[1], "x-"+keyCore+"-my-proj") {
		t.Fatalf("the model's turn was changed on the way back: %s", s.sent()[1])
	}
}

// Each answer is measured as the next request will carry it, whatever its text
// grows to when encoded and however many calls the turn made.
func TestEveryAnswerIsMeasuredAsItIsSent(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall, readCall, readCall)), turnOf(modelEvent("STOP", `{"text":"answer"}`)))
	var bare, measured []int
	text, _ := json.Marshal(map[string]string{"content": strings.Repeat("<a>&", 5000)})
	k := &talk{answer: func(size func(json.RawMessage) int) json.RawMessage {
		bare = append(bare, size(nil))
		measured = append(measured, size(text))
		return text
	}}
	if _, err := converse(t, s, k); err != nil {
		t.Fatal(err)
	}
	sent := len(s.sent()[1])
	if len(measured) != 3 || measured[2] < sent || measured[2] > sent+4096 {
		t.Fatalf("measured %v, sent %d", measured, sent)
	}
	if bare[0] >= measured[0] || measured[0] >= measured[1] || measured[1] >= measured[2] {
		t.Fatalf("bare %v, measured %v", bare, measured)
	}
}

// The caller can end a conversation on what a request came to, before any
// call in it is answered.
func TestDoneRefusingEndsTheConversation(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)))
	k := &talk{done: func(modelapi.Round) error { return errors.New("that model is refused") }}
	_, err := converse(t, s, k)
	if err == nil || !strings.Contains(err.Error(), "that model is refused") || len(k.calls) != 0 || len(s.sent()) != 1 {
		t.Fatalf("err %v, %d calls, %d requests", err, len(k.calls), len(s.sent()))
	}
}

// Two models in one conversation cannot show which one answered.
func TestAModelThatChangesBetweenRequestsIsRefused(t *testing.T) {
	other := strings.Replace(modelEvent("STOP", `{"text":"answer"}`), "gemini-2.5-flash-001", "gemini-9-other", 1)
	s := newScript(t, turnOf(modelEvent("STOP", readCall)), turnOf(other))
	_, err := converse(t, s, &talk{})
	if err == nil || !strings.Contains(err.Error(), "more than one model") {
		t.Fatalf("err %v", err)
	}
}

// A turn that asks for more calls than a turn may has the rest answered with
// an error, unserved, and each call still has its answer.
func TestTooManyCallsInOneTurnAreAnsweredWithAnError(t *testing.T) {
	calls := make([]string, maxCallsPerTurn+3)
	for i := range calls {
		calls[i] = readCall
	}
	s := newScript(t, turnOf(modelEvent("STOP", calls...)), turnOf(modelEvent("STOP", `{"text":"answer"}`)))
	k := &talk{}
	if _, err := converse(t, s, k); err != nil {
		t.Fatal(err)
	}
	parts := decodeBody(t, s.sent()[1]).Contents[2].Parts
	if len(k.calls) != maxCallsPerTurn || len(parts) != len(calls) {
		t.Fatalf("%d calls served, %d answers to %d calls", len(k.calls), len(parts), len(calls))
	}
	if _, refused := parts[len(parts)-1]["functionResponse"].(map[string]any)["response"].(map[string]any)["error"]; !refused {
		t.Fatalf("the call over the limit was answered %v", parts[len(parts)-1])
	}
}

// A conversation ends even where its caller allows another request for ever.
func TestAConversationEndsWhereItsCallerNeverSaysSo(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)))
	if _, err := converse(t, s, &talk{}); err == nil {
		t.Fatal("no error")
	}
	if n := len(s.sent()); n != maxRounds {
		t.Fatalf("%d requests, want %d", n, maxRounds)
	}
}

// A call in a turn the provider did not finish is not served.
func TestACallInAnUnfinishedTurnIsNotServed(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("MAX_TOKENS", readCall)))
	k := &talk{}
	if _, err := converse(t, s, k); err == nil || len(k.calls) != 0 || len(s.sent()) != 1 {
		t.Fatalf("err %v, %d calls", err, len(k.calls))
	}
}

// The one-call path offers no tool, as before.
func TestOneCallOffersNoTool(t *testing.T) {
	f := newFake(t, serveSSE(sse(answer("ok", "STOP"))))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err != nil {
		t.Fatal(err)
	}
	want := `{"systemInstruction":{"parts":[{"text":"judge the issue"}]},"contents":[{"role":"user","parts":[{"text":"the issue's text"}]}]}`
	if got := string(f.last.Load().body); got != want {
		t.Fatalf("body %s, want %s", got, want)
	}
}
