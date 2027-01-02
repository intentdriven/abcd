package vertexai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// A stop while the last call of a turn is served ends the conversation there:
// the next request is not sent, so nothing counts it.
func TestAStopDuringAToolCallSendsAndCountsNoFurtherRequest(t *testing.T) {
	s := newScript(t, turnOf(modelEvent("STOP", readCall)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	k := &talk{answer: func(func(json.RawMessage) int) json.RawMessage {
		cancel()
		return json.RawMessage(`{"content":"package a"}`)
	}}
	_, err := s.client(t).Converse(ctx, ask("gemini-2.5-flash"), k, nil)
	if !errors.Is(err, context.Canceled) || errors.Is(err, modelapi.ErrRefusedBeforeCall) {
		t.Fatalf("err %v", err)
	}
	if len(k.rounds) != 1 || len(s.sent()) != 1 {
		t.Fatalf("%d requests counted, %d sent", len(k.rounds), len(s.sent()))
	}
}
