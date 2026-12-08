package loop

// evidence_words_test.go holds the line a drive says where it keeps a run of
// evidence (iss-2612071554240041): the kind is named in plain words, and the
// loop's own name for it stays in the file's name.

import (
	"strings"
	"testing"
	"time"
)

// TestTheEvidenceLineNamesTheKindInPlainWords: each kind's line says what the
// file holds in words a person reads, never the kind's code name, which still
// names the file.
func TestTheEvidenceLineNamesTheKindInPlainWords(t *testing.T) {
	for kind, want := range map[string]string{
		"suspect-live-proof": "the live check's output is kept at ",
		"limit":              "what the launch that met the limit showed is kept at ",
		"suspect-outage":     "what the launch that may have met an outage showed is kept at ",
		"suspect-api-529":    "what the launch the service answered with status 529 showed is kept at ",
		"suspect-login":      "what the launch whose login was refused showed is kept at ",
		"suspect-failed":     "what the failed launch showed is kept at ",
	} {
		t.Run(kind, func(t *testing.T) {
			var lines []string
			e := newDriveEvidence(t.TempDir(), func(s string) { lines = append(lines, s) })
			e.begin(kind, evidenceEntry{Event: "failure"}, time.Unix(1791000000, 0).UTC())
			if len(lines) != 1 {
				t.Fatalf("one line: %q", lines)
			}
			line := lines[0]
			if !strings.HasPrefix(line, want) {
				t.Errorf("the line reads %q, want it to open %q", line, want)
			}
			if !strings.HasSuffix(line, "/drive-"+kind+"-20261003T040000Z.jsonl") {
				t.Errorf("the file keeps the kind's name: %q", line)
			}
			// A kind's code name holds a hyphen; "limit" is a word as well as a kind.
			coded := strings.Contains(kind, "-") && strings.Contains(strings.TrimSuffix(line, "drive-"+kind+"-20261003T040000Z.jsonl"), kind)
			if coded || strings.Contains(line, "evidence of this") {
				t.Errorf("the line names the kind as code: %q", line)
			}
		})
	}
}
