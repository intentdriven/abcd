package openaiapi

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// TestASettingTheProtocolDoesNotTakeIsAbcdsWords: the refusal is made before
// anything is asked of the server, and says it is abcd's words alone.
func TestASettingTheProtocolDoesNotTakeIsAbcdsWords(t *testing.T) {
	req := sizedRequest("local/model", 100)
	req.Settings = map[string]json.RawMessage{"n": json.RawMessage(`2`)}
	_, err := mustClient(t, "http://127.0.0.1:1/v1", "").Complete(context.Background(), req, nil)
	if err == nil || !errors.Is(err, modelapi.ErrOwnWords) {
		t.Errorf("the refusal does not say it is abcd's words alone: %v", err)
	}
}
