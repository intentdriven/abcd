package guard

import "testing"

// TestApprovingALabMatrixPlanIsLeftToThePerson: `abcd lab matrix ...
// --approve <digest>` records the run of a plan, and its re-run's form does
// the same, so each is the person's own act, refused through the binary the
// registry names and under any other program that carries the verbs and the
// flag. Printing the plan, launching a cell of a recorded run, reading its
// report, and a line that only mentions the act stay allowed.
func TestApprovingALabMatrixPlanIsLeftToThePerson(t *testing.T) {
	const entry, anyProgram = "abcd-lab-matrix-approve", "abcd-lab-matrix-approve-any-program"
	runVerdictCases(t, []verdictCase{
		{`abcd lab matrix lab-1 decl.json --approve 0123abcd`, VerdictBlock, entry},
		{`abcd lab --json matrix lab-1 decl.json --approve=0123abcd`, VerdictBlock, entry},
		{`abcd lab matrix --approve 0123abcd lab-1 decl.json`, VerdictBlock, entry},
		{`abcd lab matrix rerun lab-1 run-1 --approve 0123abcd`, VerdictBlock, entry},
		{`"$CLAUDE_PLUGIN_ROOT"/abcd lab matrix --json lab-1 decl.json --approve 0123abcd`, VerdictBlock, entry},
		{`sh -c 'abcd lab matrix lab-1 decl.json --approve 0123abcd'`, VerdictBlock, entry},
		{`scripts/abcd.sh lab matrix lab-1 decl.json --approve 0123abcd`, VerdictBlock, anyProgram},
		{`bin/abcd-darwin-arm64 lab matrix rerun lab-1 run-1 --approve=0123abcd`, VerdictBlock, anyProgram},
		{`cd cmd/abcd && go run . lab matrix lab-1 decl.json --approve 0123abcd`, VerdictBlock, anyProgram},
		{`abcd lab matrix lab-1 decl.json`, VerdictAllow, ""},
		{`abcd lab matrix --json lab-1 decl.json`, VerdictAllow, ""},
		{`abcd lab matrix launch lab-1 run-1 feature-a/or-cheap/1`, VerdictAllow, ""},
		{`scripts/abcd.sh lab matrix report lab-1 run-1`, VerdictAllow, ""},
		{`abcd capture "an agent ran abcd lab matrix --approve"`, VerdictAllow, ""},
	})
}
