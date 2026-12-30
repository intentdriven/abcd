package landreview

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
)

// cancellingAugmenter cancels the run on the first text holding mark, so a
// screening is stopped part way through.
type cancellingAugmenter struct {
	mark   string
	cancel context.CancelFunc
}

func (cancellingAugmenter) Available() error                       { return nil }
func (a cancellingAugmenter) WithoutExemptions() scanner.Augmenter { return a }
func (a cancellingAugmenter) Scan(text, _ string) []scanner.Finding {
	if strings.Contains(text, a.mark) {
		a.cancel()
	}
	return nil
}

// A screening that is stopped has not read every rule that keeps a change at
// home, so a cause in the change already found does not decide it: the refusal
// is of something outside the change.
func TestAStoppedScreeningIsNoCauseInTheChange(t *testing.T) {
	root, base, head := changeRepo(t, nil, map[string]string{"blob.bin": binary, "b.txt": "cancel-here\n"})
	g := givenOf(t, root, base, head)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
		return cancellingAugmenter{"cancel-here", cancel}
	}))
	_, err := Screen(ctx, g)
	var r *Refusal
	if !errors.As(err, &r) || kindOf(r) != kindOutside || !strings.Contains(r.Msg, "stopped") {
		t.Fatalf("err = %v", err)
	}
}
