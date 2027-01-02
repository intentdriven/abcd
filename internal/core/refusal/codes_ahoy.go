package refusal

// codes_ahoy.go — the codes of ahoy connect, the setup of a model provider
// (iss-2612111654587344): --use off a terminal, and a setup that stopped
// before it finished what it was asked.

const (
	AhoyUseOutsideATerminal Code = "ahoy/use-outside-a-terminal"
	AhoyConnectRefused      Code = "ahoy/connect-refused"
)

func init() {
	register(
		Entry{
			Code:    AhoyUseOutsideATerminal,
			Summary: "--use and the limit flags choose what a provider does and spends, and only a person at a terminal makes that choice",
			Explanation: "Which work a provider takes, and what it may spend, are the person's own choice, so ahoy connect refuses\n" +
				"--use, --daily-limit, --weekly-limit, --monthly-limit, --run-limit, --limits-to and --clear-limits\n" +
				"when standard input, output or error is not a terminal. That is all it reads:\n" +
				"it catches a choice made by mistake and proves nothing about who typed it. A person\n" +
				"runs the command in their own terminal. Nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd ahoy connect"},
		},
		Entry{
			Code:    AhoyConnectRefused,
			Summary: "ahoy connect did not finish the setup it was asked for; the refusal says why and what was written",
			Explanation: "The setup stopped: the request is one it cannot finish (a provider name, kind,\n" +
				"address, model or key home that does not fit, a provider already configured, a\n" +
				"home that could keep nothing, or a provider configuration no command could read,\n" +
				"as it stands or as the setup would write it), the key was not pasted or could not\n" +
				"be read, the service refused the verification,\n" +
				"the saved key was kept, or the configuration could not be written or taken back.\n" +
				"The refusal names which, and says whether the provider was set up and whether its\n" +
				"uses were written. An --env that is not a variable's name, or a --file that is not a\n" +
				"plain path written from ~/, an empty one among them, ends the call before anything\n" +
				"is asked, sent or written, with exit code 2. Fix what it names and run the setup again.",
			Next:     explainCommand,
			RaisedBy: []string{"abcd ahoy connect"},
		},
	)
}
