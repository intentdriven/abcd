package vertexai

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// event marshals one GenerateContentResponse the test spells as a map.
func event(t *testing.T, r map[string]any) string {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// candidate0 is the first candidate holding parts, with finish when set.
func candidate0(finish string, parts ...map[string]any) []any {
	ps := make([]any, len(parts))
	for i, p := range parts {
		ps[i] = p
	}
	c := map[string]any{"content": map[string]any{"role": "model", "parts": ps}}
	if finish != "" {
		c["finishReason"] = finish
	}
	return []any{c}
}

func text(s string) map[string]any { return map[string]any{"text": s} }

// serveJSON answers every request with body as application/json.
func serveJSON(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}
}

// split is one answer's text over three events, the last carrying the
// finish reason, the usage, the model version and the response id.
func split(t *testing.T) []string {
	return []string{
		event(t, map[string]any{"candidates": candidate0("", text(`{"verd`)), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1"}),
		event(t, map[string]any{"candidates": candidate0("", text(`ict":`)), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1"}),
		event(t, map[string]any{"candidates": candidate0("STOP", text(`"keep"}`)), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1",
			"usageMetadata": map[string]any{"promptTokenCount": 10, "candidatesTokenCount": 5, "totalTokenCount": 15}}),
	}
}

func checkAssembled(t *testing.T, res modelapi.Result, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if string(res.Content) != `{"verdict":"keep"}` || res.ModelAsked != "gemini-2.5-flash" || res.ModelReported != "gemini-2.5-flash-001" ||
		res.GenerationID != "r-1" || res.FinishReason != "STOP" || res.Provider != "" {
		t.Fatalf("result = %+v (content %s)", res, res.Content)
	}
}

// TestAnSSEAnswerIsAssembled: the data events of an event stream are joined
// into one answer, whatever event its text was split over, and its facts
// are read under Vertex's names.
func TestAnSSEAnswerIsAssembled(t *testing.T) {
	f := newFake(t, serveSSE(sse(split(t)...)))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	checkAssembled(t, res, err)
}

// TestAJSONArrayAnswerIsRead: a stream answered as one JSON array of
// responses, or as one response object (a gateway answering as
// generateContent), is read as the stream would be.
func TestAJSONArrayAnswerIsRead(t *testing.T) {
	f := newFake(t, serveJSON("["+strings.Join(split(t), ",\r\n")+"]"))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	checkAssembled(t, res, err)

	one := event(t, map[string]any{"candidates": candidate0("STOP", text(`{"verdict":"keep"}`)), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1"})
	f = newFake(t, serveJSON(one))
	res, err = call(t, f.base(), ask("gemini-2.5-flash"), nil)
	checkAssembled(t, res, err)
}

// TestThoughtPartsAreSkipped: a part marked as the model's thought is not
// the answer.
func TestThoughtPartsAreSkipped(t *testing.T) {
	f := newFake(t, serveSSE(sse(event(t, map[string]any{
		"candidates":   candidate0("STOP", map[string]any{"thought": true, "text": "plan the verdict"}, text(`{}`)),
		"modelVersion": "gemini-2.5-flash-001"}))))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil || string(res.Content) != `{}` {
		t.Fatalf("Complete = %s, %v; want the thought skipped", res.Content, err)
	}
}

// TestABlockedPromptIsRefused: a prompt Vertex blocked has no answer; the
// refusal names the block reason and quotes its message scrubbed.
func TestABlockedPromptIsRefused(t *testing.T) {
	f := newFake(t, serveSSE(sse(event(t, map[string]any{
		"promptFeedback": map[string]any{"blockReason": "SAFETY", "blockReasonMessage": "blocked " + vertexKey},
		"modelVersion":   "gemini-2.5-flash-001"}))))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "SAFETY") || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("err = %v, want the block reason named", err)
	}
	if leak := keyLeak(err.Error()); leak != "" {
		t.Fatalf("%q carries the key", err)
	}
}

// TestAnAnswerWithNoFinishReasonIsRefused: a stream that closes before any
// event gave a finish reason was cut off.
func TestAnAnswerWithNoFinishReasonIsRefused(t *testing.T) {
	f := newFake(t, serveSSE(sse(split(t)[:2]...)))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "before the answer was complete") {
		t.Fatalf("err = %v, want the cut-off stream refused", err)
	}
}

// TestAnAnswerWithNoModelVersionIsRefused: what answered must be shown.
func TestAnAnswerWithNoModelVersionIsRefused(t *testing.T) {
	f := newFake(t, serveSSE(sse(event(t, map[string]any{"candidates": candidate0("STOP", text(`{}`)), "responseId": "r-1"}))))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "no model") {
		t.Fatalf("err = %v, want an answer without a model version refused", err)
	}
}

// TestTwoModelVersionsInOneAnswerAreRefused: an answer from two models
// cannot show which one answered.
func TestTwoModelVersionsInOneAnswerAreRefused(t *testing.T) {
	f := newFake(t, serveSSE(sse(
		event(t, map[string]any{"candidates": candidate0("", text(`{`)), "modelVersion": "gemini-2.5-flash-001"}),
		event(t, map[string]any{"candidates": candidate0("STOP", text(`}`)), "modelVersion": "gemini-2.5-pro-001"}))))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "more than one model") {
		t.Fatalf("err = %v, want two model versions refused", err)
	}
}

// TestAnErrorEventMidStreamIsRefused: Google's error envelope as an event
// ends the answer, its message quoted scrubbed.
func TestAnErrorEventMidStreamIsRefused(t *testing.T) {
	f := newFake(t, serveSSE(sse(split(t)[0],
		`{"error":{"code":500,"message":"backend fell over holding `+vertexKey+`","status":"INTERNAL"}}`)))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "backend fell over") || !strings.Contains(err.Error(), modelapi.Redacted) {
		t.Fatalf("err = %v, want the error event quoted scrubbed", err)
	}
	if leak := keyLeak(err.Error()); leak != "" {
		t.Fatalf("%q carries the key", err)
	}
}

// TestEmptyTextUnderMaxTokensIsAllowedOnlyForTheVerifyCall: a verify call
// (no contract) with a small token cap may be answered with no text, which
// still proves the key and the model; any other call with no text is
// refused.
func TestEmptyTextUnderMaxTokensIsAllowedOnlyForTheVerifyCall(t *testing.T) {
	body := sse(event(t, map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"role": "model"}, "finishReason": "MAX_TOKENS"}},
		"modelVersion": "gemini-2.5-flash-001"}))
	f := newFake(t, serveSSE(body))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil || res.FinishReason != "MAX_TOKENS" {
		t.Fatalf("the verify call = %+v, %v; want it admitted", res, err)
	}
	_, err = call(t, f.base(), ask("gemini-2.5-flash"), func([]byte) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "no text") {
		t.Fatalf("a contracted call with no text = %v, want it refused", err)
	}
	stop := sse(event(t, map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"role": "model"}, "finishReason": "STOP"}},
		"modelVersion": "gemini-2.5-flash-001"}))
	f = newFake(t, serveSSE(stop))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err == nil {
		t.Fatal("a verify call with no text under STOP was admitted")
	}
}

// TestTheUsageIsMapped: Vertex's usage metadata is read into the seam's
// counts: completion is candidates plus thoughts, reasoning the thoughts,
// and cache write and cost are not reported. No usage metadata is no usage.
func TestTheUsageIsMapped(t *testing.T) {
	f := newFake(t, serveSSE(sse(event(t, map[string]any{"candidates": candidate0("STOP", text(`{}`)), "modelVersion": "gemini-2.5-flash-001",
		"usageMetadata": map[string]any{"promptTokenCount": 10, "candidatesTokenCount": 5, "thoughtsTokenCount": 7, "totalTokenCount": 22,
			"cachedContentTokenCount": 3}}))))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil {
		t.Fatal(err)
	}
	u := res.Usage
	eq := func(p *int, want int) bool { return p != nil && *p == want }
	if u == nil || !eq(u.PromptTokens, 10) || !eq(u.CompletionTokens, 12) || !eq(u.ReasoningTokens, 7) || !eq(u.TotalTokens, 22) ||
		!eq(u.CachedTokens, 3) || u.CacheWriteTokens != nil || u.Cost != nil {
		t.Fatalf("usage = %+v", u)
	}
	f = newFake(t, serveSSE(sse(event(t, map[string]any{"candidates": candidate0("STOP", text(`{}`)), "modelVersion": "gemini-2.5-flash-001"}))))
	if res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err != nil || res.Usage != nil {
		t.Fatalf("no usage metadata = %+v, %v; want nil usage", res.Usage, err)
	}
}

// TestAnAnswerEchoingTheKeyIsScrubbed: an answer that carries the key, even
// JSON-escaped, reaches the caller with it replaced.
func TestAnAnswerEchoingTheKeyIsScrubbed(t *testing.T) {
	escaped, _ := json.Marshal(map[string]string{"verdict": "keep", "note": vertexKey})
	f := newFake(t, serveSSE(sse(event(t, map[string]any{"candidates": candidate0("STOP", text(strings.ReplaceAll(string(escaped), "/", `\/`))),
		"modelVersion": "gemini-2.5-flash-001"}))))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if leak := keyLeak(string(res.Content)); leak != "" || !strings.Contains(string(res.Content), modelapi.Redacted) {
		t.Fatalf("content = %s, want the key scrubbed", res.Content)
	}
}

// TestAnOversizedStreamIsRefused: an answer larger than MaxResponseBytes is
// refused, not kept.
func TestAnOversizedStreamIsRefused(t *testing.T) {
	chunk := event(t, map[string]any{"candidates": candidate0("", text(strings.Repeat("a", 1<<20))), "modelVersion": "gemini-2.5-flash-001"})
	events := make([]string, 5)
	for i := range events {
		events[i] = chunk
	}
	f := newFake(t, serveSSE(sse(events...)))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("err = %v, want the oversized answer refused", err)
	}
	if errors.Is(err, modelapi.ErrNoAnswer) {
		t.Fatalf("an oversized answer reads as never connected: %v", err)
	}
}

// TestAnOversizedEventIsRefusedUnread: one data line longer than
// MaxResponseBytes is refused by the per-event bound before it is decoded,
// so the refusal names one event, not the assembled answer.
func TestAnOversizedEventIsRefusedUnread(t *testing.T) {
	big := event(t, map[string]any{"candidates": candidate0("STOP", text(strings.Repeat("a", MaxResponseBytes+1))), "modelVersion": "gemini-2.5-flash-001"})
	f := newFake(t, serveSSE(sse(big)))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "streamed one event larger than") {
		t.Fatalf("err = %v, want the oversized event refused by the one-event bound", err)
	}
	if errors.Is(err, modelapi.ErrNoAnswer) {
		t.Fatalf("an oversized event reads as never connected: %v", err)
	}
}

// TestAnOversizedWholeStreamIsRefused: a stream past maxStreamBytes is
// refused even when no event and no answer passes its own bound: here the
// bytes are comment lines, which carry no answer text, ahead of a complete
// answer that would otherwise be admitted.
func TestAnOversizedWholeStreamIsRefused(t *testing.T) {
	comment := ": " + strings.Repeat("x", 1<<20) + "\r\n"
	tail := sse(event(t, map[string]any{"candidates": candidate0("STOP", text(`{}`)), "modelVersion": "gemini-2.5-flash-001"}))
	f := newFake(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for written := 0; written <= maxStreamBytes; written += len(comment) {
			if _, err := io.WriteString(w, comment); err != nil {
				return
			}
		}
		_, _ = io.WriteString(w, tail)
	})
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil || !strings.Contains(err.Error(), "answered with a stream larger than") {
		t.Fatalf("err = %v, want the stream refused by the whole-stream bound", err)
	}
}

// TestAMalformedEventIsRefused: a data line that is not JSON, or is JSON of
// another shape than a GenerateContentResponse, ends the answer; it is never
// read past, and the decoder's text (which can quote the event) is dropped.
func TestAMalformedEventIsRefused(t *testing.T) {
	for _, bad := range []string{
		`{"candidates": [ {"content": ` + vertexKey,
		`{"candidates": "not a list", "modelVersion": "gemini-2.5-flash-001"}`,
		// encoding/json quotes this input in its own message ("cannot
		// unmarshal number 98765432109876543210 into ... index of type
		// int"), so this row is the one that proves the decoder's text is
		// dropped.
		`{"candidates": [{"index": 98765432109876543210}], "modelVersion": "gemini-2.5-flash-001"}`,
	} {
		f := newFake(t, serveSSE(sse(split(t)[0], bad, split(t)[2])))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil || !strings.Contains(err.Error(), "stream event that is not a GenerateContentResponse") {
			t.Fatalf("event %q: err = %v, want the malformed event refused", bad, err)
		}
		if leak := keyLeak(err.Error()); leak != "" || strings.Contains(err.Error(), "not a list") || strings.Contains(err.Error(), "98765432109876543210") {
			t.Fatalf("event %q: the refusal quotes the event: %v", bad, err)
		}
	}
}

// TestAKeySplitAcrossTwoEventsIsScrubbed: the answer is scrubbed after its
// events are joined, so a key whose halves arrive in two events, neither
// half a match on its own, still reaches the caller replaced.
func TestAKeySplitAcrossTwoEventsIsScrubbed(t *testing.T) {
	cut := len("vk-") + len(keyCore)/2
	f := newFake(t, serveSSE(sse(
		event(t, map[string]any{"candidates": candidate0("", text(`{"verdict":"keep","note":"`+vertexKey[:cut])), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1"}),
		event(t, map[string]any{"candidates": candidate0("STOP", text(vertexKey[cut:]+`"}`)), "modelVersion": "gemini-2.5-flash-001", "responseId": "r-1"}))))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if leak := keyLeak(string(res.Content)); leak != "" || !strings.Contains(string(res.Content), modelapi.Redacted) {
		t.Fatalf("content = %s, want the split key scrubbed", res.Content)
	}
}
