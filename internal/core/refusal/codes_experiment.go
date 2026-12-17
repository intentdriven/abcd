package refusal

// codes_experiment.go — the codes of `abcd experiment` and its report
// (itd-2612141509467149).

const (
	ExperimentAgentSession     Code = "experiment/agent-session"
	ExperimentOutsideATerminal Code = "experiment/outside-a-terminal"
	ExperimentOutsideCheckout  Code = "experiment/outside-checkout"
	ExperimentNoCheck          Code = "experiment/no-check"
	ExperimentNotStarted       Code = "experiment/not-started"
	ExperimentUnknownRun       Code = "experiment/unknown-run"
)

func init() {
	register(
		Entry{
			Code:    ExperimentAgentSession,
			Summary: "starting an experiment is the person's own act, and the environment says an agent runs this call",
			Explanation: "An agent host's session marker, or a variable a run's stage sets, is in the\n" +
				"environment, and the message names it. A run spends the person's money and their\n" +
				"machine's time and runs code the models wrote, so the person starts it, in their\n" +
				"own terminal and outside any session. The check catches a cooperating agent's\n" +
				"mistake and is no more than that. Nothing was read or started.",
			Next:     NoNext,
			RaisedBy: []string{"abcd experiment", "abcd experiment resume"},
		},
		Entry{
			Code:    ExperimentOutsideATerminal,
			Summary: "an experiment is started at a terminal, and this call has none",
			Explanation: "Standard input and standard output are not both a terminal, as a pipe's, a\n" +
				"routine's, CI's and an agent's shell's are not. The person runs the command in\n" +
				"their own terminal, with neither piped. Nothing was read or started.",
			Next:     NoNext,
			RaisedBy: []string{"abcd experiment", "abcd experiment resume"},
		},
		Entry{
			Code:        ExperimentOutsideCheckout,
			Summary:     "experiments belong to one repository, and this call was made outside a checkout",
			Explanation: outsideCheckout,
			Next:        NoNext,
			RaisedBy:    []string{"abcd experiment", "abcd experiment report", "abcd experiment resume"},
		},
		Entry{
			Code:    ExperimentNoCheck,
			Summary: "there is no check that could say whether a try passed",
			Explanation: "A try is scored by a task's hidden tests or by the command the repository sets as\n" +
				"experiment.check in .abcd/config.json. The file committed at HEAD sets none, and\n" +
				"no earlier run had hidden tests. Commit the setting and run the command again:\n" +
				"one that is not committed is not read. Nothing was started.",
			Next:     NoNext,
			RaisedBy: []string{"abcd experiment"},
		},
		Entry{
			Code:    ExperimentNotStarted,
			Summary: "the experiment was not started, and the message says why",
			Explanation: "The call came from a person's terminal, in a checkout that says how to score a try,\n" +
				"and the experiment still could not be started from it. The message names the\n" +
				"reason, such as an experiment.check that is set and cannot run, a machine with\n" +
				"no model set up, or a plan that changed between the last screen and the yes.\n" +
				"Nothing was started, and the lab made for it is cleared away. A return to a run\n" +
				"raises it too: when the run is finished, when several are unfinished, when the\n" +
				"plan rebuilt from the run is no longer the one first approved (the message\n" +
				"names what changed), and when a process group the run recorded may still live.",
			Next:     NoNext,
			RaisedBy: []string{"abcd experiment", "abcd experiment resume"},
		},
		Entry{
			Code:    ExperimentUnknownRun,
			Summary: "no run of that id, or no run at all, is recorded in this repository's labs",
			Explanation: "A run is named by its id, mx-<yymmddHHMMSS>-<4 hex>, and found in whichever of the\n" +
				"repository's labs recorded it. With no id the latest run is read, and there is\n" +
				"none. A lab that could not be read is counted in the message.",
			Next:     "abcd lab --list",
			RaisedBy: []string{"abcd experiment report", "abcd experiment resume"},
		},
	)
}
