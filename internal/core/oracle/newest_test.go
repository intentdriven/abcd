package oracle

import (
	"strings"
	"testing"
)

// TestNewestFirstOrdersByDateThenVersion is the model list's order: by the
// list's creation date where it gives one, else by the version numbers in
// the names (higher first, a name with none last), else the service's order.
func TestNewestFirstOrdersByDateThenVersion(t *testing.T) {
	if got := newestFirst([]string{"a", "b", "c"}, []int64{10, 30, 20}); strings.Join(got, ",") != "b,c,a" {
		t.Errorf("by created: %v", got)
	}
	got := newestFirst([]string{"gemini-2.5-flash", "gemini-3-pro-preview", "gemini-2.5-pro", "gemma", "gemini-2-flash"}, nil)
	if strings.Join(got, ",") != "gemini-3-pro-preview,gemini-2.5-flash,gemini-2.5-pro,gemini-2-flash,gemma" {
		t.Errorf("by version: %v", got)
	}
	if got := newestFirst([]string{"beta", "alpha"}, nil); strings.Join(got, ",") != "beta,alpha" {
		t.Errorf("no dates, no versions: %v, want the service's order", got)
	}
}
