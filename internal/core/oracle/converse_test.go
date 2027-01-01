package oracle

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
)

// A conversation that offers tools goes through the same seam a single call
// does (converse.go, itd-2612241131523235).

type oneTalk struct{ answered, done int }

func (k *oneTalk) Tools() []modelapi.Tool {
	return []modelapi.Tool{{Name: "read_file", Description: "read one", Parameters: json.RawMessage(`{"type":"OBJECT"}`)}}
}

func (k *oneTalk) Answer(context.Context, string, json.RawMessage, func(json.RawMessage) int) json.RawMessage {
	k.answered++
	return json.RawMessage(`{}`)
}

func (k *oneTalk) Next(int, int) (modelapi.Step, string) { return modelapi.StepTools, "" }

func (k *oneTalk) Done(modelapi.Round) error {
	k.done++
	return nil
}

func TestAConversationDeniedAModelHandsOverNothingFurther(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"read_file","args":{}}}]},"finishReason":"STOP"}],"modelVersion":"gemini-9-substituted"}`)
	}))
	t.Cleanup(srv.Close)
	f := newFx(t)
	if _, err := credential.SetMachine(f.roots.Home, "work-gemini", callKey); err != nil {
		t.Fatal(err)
	}
	f.machineConfig(`{"oracle":{"denylist":["gemini-9-substituted"],"api":{"work-gemini":{"api":"vertex","base_url":"` + srv.URL +
		`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]},` +
		`"local":{"base_url":"` + srv.URL + `/v1","models":["m-1"]}}}}`)
	c := f.loadAPI()
	k := &oneTalk{}
	_, _, err := c.Converse(context.Background(), credential.Machine(f.roots.Home), CallRequest{
		Target: Target{Provider: "work-gemini", Model: "gemini-2.5-flash"}}, k)
	if err == nil || !strings.Contains(err.Error(), "gemini-9-substituted") || k.answered != 0 || k.done != 1 || requests.Load() != 1 {
		t.Fatalf("err %v, %d calls answered, %d rounds, %d requests", err, k.answered, k.done, requests.Load())
	}
	// A protocol with no tools of its own is sent nothing.
	_, _, err = c.Converse(context.Background(), credential.Machine(f.roots.Home), CallRequest{
		Target: Target{Provider: "local", Model: "m-1"}}, k)
	if !errors.Is(err, modelapi.ErrRefusedBeforeCall) || requests.Load() != 1 {
		t.Fatalf("err %v, %d requests", err, requests.Load())
	}
}
