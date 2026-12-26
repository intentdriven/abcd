package lint

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// checkReportedIn judges `reported_in` on an issue and on an intent record
// (itd-2612251109551385): an inline list, each entry the address of a numbered
// issue, change request or discussion. It judges the shape alone, never origin,
// and the finding names the rule and never the value, which may be a name or a
// mail address. It is the rule the two readers apply: the ledger skips such an
// issue, and an intent loads marked, with no address.
func checkReportedIn(r schemaRecord, severity string, judged map[string]bool) []Finding {
	if r.store.prefix != "iss" && r.store.prefix != "itd" {
		return nil
	}
	_, err := forgerepo.RecordReports(strings.Split(r.content, "\n"))
	if err == nil {
		return nil
	}
	mark(judged, issueschema.ReportedInKey)
	line := r.fields[issueschema.ReportedInKey].line
	if line == 0 {
		line = 1
	}
	effect := "; abcd writes the field through `abcd capture reported`, and the ledger skips the record until it holds"
	if r.store.prefix == "itd" {
		effect = "; the intent still loads without an address, but stays barred from planning, building, shipping and promotion onto it until someone mends that line by hand"
	}
	return []Finding{{
		File: r.rel, Line: line, RuleID: ruleRecordSchema, Severity: severity,
		Message: issueschema.ReportedInKey + ": " + err.Error() + effect,
	}}
}
