package intent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/mdrecord"
)

// reported.go is the intent half of the `reported_in` field
// (itd-2612251109551385): an intent gets it only through `capture promote`,
// which carries the addresses its issue holds into a new draft, or adds them to
// the intent `--intent` names. The shape is judged by forgerepo, and no refusal
// holds the value. A record whose field fails it still loads and is marked.
// Only what acts on that record refuses: planning it, building it, closing it
// into shipped, or promoting an issue onto it (dcn-2612251330480581).

var (
	whyHeadingRe = regexp.MustCompile(`^#{1,6}\s+Why This Matters\s*$`)
)

// readReports reads content's reported_in into it, or marks the record with the
// rule the field fails. The rule's words hold no part of the value.
func readReports(it *Intent, content string) {
	reports, err := forgerepo.RecordReports(strings.Split(content, "\n"))
	it.ReportedIn, it.ReportedInMalformed = reports, ""
	if err != nil {
		it.ReportedInMalformed = err.Error()
	}
}

// refuseMalformedReports is the refusal of a verb that acts on one record whose
// reported_in the address rule refuses: nil where the field reads.
func refuseMalformedReports(it Intent, verb string) error {
	if it.ReportedInMalformed == "" {
		return nil
	}
	return fmt.Errorf("intent: %s carries a `%s:` the address rule refuses: %s; %s refuses it — repair the line by hand, which record-lint names (nothing written)",
		it.ID, issueschema.ReportedInKey, it.ReportedInMalformed, verb)
}

// checkReports judges a list of addresses to be written: how many, and each by
// its shape.
func checkReports(addrs []string) error {
	if len(addrs) > forgerepo.MaxReports {
		return fmt.Errorf("intent: %s: %w", issueschema.ReportedInKey, forgerepo.ErrReportTooMany)
	}
	for _, a := range addrs {
		if _, err := forgerepo.Report(a); err != nil {
			return fmt.Errorf("intent: %s: %w", issueschema.ReportedInKey, err)
		}
	}
	return nil
}

// reportList renders the field's inline value, spelled as the ledger writes it.
// The addresses are checked parts, so none holds a quote or a backslash.
func reportList(addrs []string) string {
	quoted := make([]string, len(addrs))
	for i, a := range addrs {
		quoted[i] = `"` + a + `"`
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// withReporterSentence adds the sentence to an intent file that lacks it, as the
// last paragraph of `## Why This Matters`, or else ahead of `## Audit Notes`,
// which the fidelity review writes, or else at the end.
func withReporterSentence(content string) string {
	if issueschema.HasReporterSentence(content) {
		return content
	}
	lines := strings.Split(content, "\n")
	mask := mdrecord.Mask(lines)
	at := len(lines)
	if _, end, ok := mdrecord.SectionLineRangeIn(lines, mask, whyHeadingRe); ok {
		at = end
	} else if start, _, ok := mdrecord.SectionLineRangeIn(lines, mask, auditHeadingRe); ok {
		at = start - 1
	}
	head := strings.TrimRight(strings.Join(lines[:at], "\n"), "\n")
	tail := strings.Join(lines[at:], "\n")
	if tail == "" {
		return head + "\n\n" + issueschema.ReporterSentence + "\n"
	}
	return head + "\n\n" + issueschema.ReporterSentence + "\n\n" + tail
}
