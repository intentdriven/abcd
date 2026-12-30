package landreview

import (
	"context"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// TestAWaitPastTheLimitIsRefusedInAbcdsWords: the check is made before
// anything is sent, and its refusal says no word of it is a provider's.
func TestAWaitPastTheLimitIsRefusedInAbcdsWords(t *testing.T) {
	_, err := (&Screened{}).Send(context.Background(), Dispatch{FirstByteWait: 2 * MaxFirstByteWait})
	if err == nil || !errors.Is(err, modelapi.ErrOwnWords) {
		t.Errorf("the refusal does not say it is abcd's words alone: %v", err)
	}
}
