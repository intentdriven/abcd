package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

// embargo_rule.go — every output of the embargo's commands says whose the steps
// on an outsider's report are (adr-2612241302351648, rule 5). It hangs on the
// two ways out of a run, not on any text of a verb: a --json document takes it
// as it is written (writeDocument), and run adds it to what a refusal or a
// failure says, in --json and on the terminal. A sub-verb added later has it
// for being under `abcd embargo`.

// embargoOutsiderRule is what those outputs carry, and outsiderRuleKey its
// name in a --json document.
const (
	embargoOutsiderRule = "A report from outside the project, or of a writer you cannot name, is the person's " +
		"to read, judge, fix, close and publish: commands/embargo.md."
	outsiderRuleKey = "outsider_rule"
)

// outsiderRuleFor is embargoOutsiderRule where cmd is `abcd embargo` or one of
// its sub-verbs and was asked to run, and "" otherwise: help is no output of a
// run.
func outsiderRuleFor(cmd *cobra.Command) string {
	if cmd == nil {
		return ""
	}
	if f := cmd.Flags().Lookup("help"); f != nil && f.Changed {
		return ""
	}
	if path := cmd.CommandPath(); path != "abcd embargo" && !strings.HasPrefix(path, "abcd embargo ") {
		return ""
	}
	return embargoOutsiderRule
}

// ruleNotYetWritten is rule, or "" where the run's own document carried it, so
// one run says it once.
func ruleNotYetWritten(called *cobra.Command, rule string) string {
	if called == nil {
		return rule
	}
	if w, ok := called.OutOrStdout().(*nextStepsWriter); ok && w.ruled {
		return ""
	}
	return rule
}
