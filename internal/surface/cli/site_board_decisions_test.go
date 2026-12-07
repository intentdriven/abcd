package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestSiteBoardReportsTheDecisionsSwitch: the bare board names the decision
// log's publication switch beside the issue ledger's (iss-2610150733196835),
// in its JSON as `decisions` and in its text as a `Decision log` line, so a
// person can tell from the board whether the decision log page is published.
func TestSiteBoardReportsTheDecisionsSwitch(t *testing.T) {
	for name, tc := range map[string]struct {
		decisions bool
		row       string
	}{
		"on":  {true, "\n  Decision log\n  published\n"},
		"off": {false, "\n  Decision log\n  not published\n"},
	} {
		t.Run(name, func(t *testing.T) {
			hermeticEnv(t)
			repo := newRepo(t)
			record := `"record": {"issue_ledger": true, "decisions": false}, `
			if tc.decisions {
				record = `"record": {"issue_ledger": true, "decisions": true}, `
			}
			repo.Write(".abcd/site.json", `{"schema_version": 1, "mode": "project", "purpose": "x", `+record+
				`"hosting": {"provider": "github-pages", "name": "widgets", "publish": true}}`+"\n")
			repo.Commit("a project site's settings")
			t.Chdir(repo.Root())
			var st struct {
				IssueLedger *bool `json:"issue_ledger"`
				Decisions   *bool `json:"decisions"`
			}
			out := runCLI(t, "site", "--json")
			if err := json.Unmarshal(out, &st); err != nil {
				t.Fatalf("`abcd site --json` is not JSON: %v\n%s", err, out)
			}
			if st.Decisions == nil || *st.Decisions != tc.decisions {
				t.Fatalf("`abcd site --json` decisions = %v, want %v:\n%s", st.Decisions, tc.decisions, out)
			}
			if st.IssueLedger == nil || !*st.IssueLedger {
				t.Fatalf("`abcd site --json` lost issue_ledger:\n%s", out)
			}
			text := string(runCLI(t, "site"))
			if !strings.Contains(text, tc.row) {
				t.Fatalf("`abcd site` does not print %q:\n%s", tc.row, text)
			}
		})
	}
}
