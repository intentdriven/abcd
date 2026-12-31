package oracle

import (
	"reflect"
	"strings"
	"testing"
)

// Codex is a company the list names with no provider block of its own.
func TestCodexIsListedWithNoProviderBlock(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + openrouterBlock + `},"bundled_context_providers":["codex","elsewhere"]}}`)
	c := f.loadAPI()
	if got := c.BundledContextProviders(); !reflect.DeepEqual(got, []string{CodexReviewer}) {
		t.Fatalf("BundledContextProviders() = %v, want [codex]", got)
	}
	if said := strings.Join(c.Diagnostics, "\n"); strings.Contains(said, `"codex"`) || !strings.Contains(said, "elsewhere") {
		t.Fatalf("diagnostics = %q", said)
	}
}
