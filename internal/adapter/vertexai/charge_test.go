package vertexai

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// What a call with no usable answer is charged by (itd-2612241131523235): a
// refusal says whether it came whole and reported counts, and a whole answer
// the adapter turns down hands over the model it named and its counts.

func TestARefusalSaysWhetherItCameWholeAndReportedCounts(t *testing.T) {
	for name, tc := range map[string]struct {
		body         string
		whole, usage bool
	}{
		"whole, no counts":   {`{"error":{"message":"boom"}}`, true, false},
		"whole, with counts": {`{"error":{"message":"boom"},"usageMetadata":{"promptTokenCount":3}}`, true, true},
		"too large to read":  {strings.Repeat("x", modelapi.MaxErrorBodyBytes+1), false, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, serveStatus(http.StatusInternalServerError, tc.body))
			_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
			st, ok := modelapi.Status(err)
			if !ok || st.Code != http.StatusInternalServerError || st.Whole != tc.whole || st.Usage != tc.usage {
				t.Fatalf("status = %+v (%v), want whole %v, counts %v", st, err, tc.whole, tc.usage)
			}
		})
	}
}

func TestAWholeAnswerTurnedDownHandsOverItsModelAndCounts(t *testing.T) {
	stop := sse(event(t, map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"role": "model"}, "finishReason": "STOP"}},
		"modelVersion": "gemini-2.5-flash-001", "usageMetadata": map[string]any{"promptTokenCount": 10, "totalTokenCount": 15}}))
	f := newFake(t, serveSSE(stop))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	var rejected *modelapi.RejectedAnswer
	if !errors.As(err, &rejected) || !strings.Contains(err.Error(), "no text") {
		t.Fatalf("err = %v, want a rejected answer", err)
	}
	if rejected.Model != "gemini-2.5-flash-001" || rejected.Usage == nil || rejected.Usage.PromptTokens == nil || *rejected.Usage.PromptTokens != 10 {
		t.Fatalf("handed over %q %+v", rejected.Model, rejected.Usage)
	}
	if rejected.Text {
		t.Fatal("an answer with no text is handed over as one with text")
	}
	// One its contract turns down had text.
	f = newFake(t, serveSSE(sse(answer("no", "STOP"))))
	_, err = call(t, f.base(), ask("gemini-2.5-flash"), func([]byte) error { return errors.New("not the shape asked") })
	if !errors.As(err, &rejected) || !rejected.Text {
		t.Fatalf("err = %v, want a rejected answer that had text", err)
	}
	// An answer cut off before its finish reason is not a whole one.
	f = newFake(t, serveSSE(sse(answer("half", ""))))
	if _, err := call(t, f.base(), ask("gemini-2.5-flash"), nil); err == nil || errors.As(err, &rejected) {
		t.Fatalf("a cut stream = %v, want a refusal that hands over nothing", err)
	}
}
