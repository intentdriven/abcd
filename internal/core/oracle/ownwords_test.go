package oracle

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
)

// Which of a call's refusals say they are abcd's words alone
// (spc-2612281014127771 steps 4 and 5).

// TestARefusalThatQuotesNoServerSaysItIsAbcds: a refusal made from this
// machine's settings, and a probe's own sentences, carry ErrOwnWords; one that
// quotes what a server reports does not.
func TestARefusalThatQuotesNoServerSaysItIsAbcds(t *testing.T) {
	pinned := func(pins string) func(string) string {
		return func(base string) string { return pinnedLocalBlock(base, pins) }
	}
	for name, tc := range map[string]struct {
		block func(base string) string
		model string
		alone bool
		// served changes what the server reports, nil for as pinned.
		served func(l *localFake)
	}{
		"a key not stored": {func(base string) string {
			return `{"oracle":{"api":{"local":{"base_url":"` + base + `","key":"absent-key","models":["` + localModel + `"]}}}}`
		}, localModel, true, nil},
		"a model not listed":           {pinned(ollamaPin), "absent", true, nil},
		"a probe that fails":           {pinned(llamaPinFile(`"weights_file":"` + llamaFile + `",`)), localModel, true, nil},
		"a version the server reports": {pinned(localPinText("ollama", "0.1.0", "32768", "f16")), localModel, false, nil},
		// A digest is read only as hex digits, so it carries no words.
		"a digest that differs": {pinned(ollamaPin), localModel, true,
			func(l *localFake) { l.digest = strings.Repeat("a", 64) }},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLocalFake(t)
			if tc.served != nil {
				tc.served(l)
			}
			f := newFx(t)
			f.machineConfig(tc.block(l.srv.URL + "/v1"))
			_, _, err := f.loadAPI().Call(context.Background(), credential.Machine(f.roots.Home), CallRequest{
				Target: Target{Provider: "local", Model: tc.model}, Brief: sidesBrief})
			if err == nil {
				t.Fatal("premise: the call is refused")
			}
			if got := errors.Is(err, modelapi.ErrOwnWords); got != tc.alone {
				t.Errorf("says it is abcd's words alone = %v, want %v: %v", got, tc.alone, err)
			}
		})
	}
}
