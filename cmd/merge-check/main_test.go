package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landing"
)

// A conflicting path, or a fetch's error text, is drawn as text: a path
// holding an escape or a newline cannot forge a line of the preflight's
// output, as abcd land draws the same text.
func TestReportDrawsPathsAndWarningsAsText(t *testing.T) {
	for _, v := range []landing.PreflightMerge{
		{Default: "main", Conflicts: []string{"a\x1b[2Jb\nmerge-check: clean"}},
		{Warning: "fetch failed\x1b]0;x\x07\nmerge-check: clean"},
	} {
		var b bytes.Buffer
		report(v, &b)
		out := b.String()
		if strings.ContainsRune(out, 0x1b) || strings.ContainsRune(out, 0x07) {
			t.Errorf("report wrote a control byte: %q", out)
		}
		for _, l := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
			if l == "merge-check: clean" {
				t.Errorf("report let a value forge a line: %q", out)
			}
		}
	}
}
