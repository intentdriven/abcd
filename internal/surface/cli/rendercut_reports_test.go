package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/release"
)

// The text of a cut names each record whose report address could not be read,
// with the reason.
func TestRenderCutNamesAReportItCouldNotRead(t *testing.T) {
	var buf bytes.Buffer
	renderCut(&buf, "abcd launch ship", release.Cut{BaseTag: "v0.7.0", ReportsNotRead: []release.UnreadReport{
		{ID: "iss-51", Reason: "not https"},
	}})
	want := "  reports:    not read — iss-51: not https; its line acknowledges nobody\n"
	if !strings.Contains(buf.String(), want) {
		t.Errorf("the render lacks %q:\n%s", want, buf.String())
	}
}
