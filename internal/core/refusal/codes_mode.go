package refusal

// codes_mode.go — the codes of the mode verb's own refusals. Its other
// refusals still carry no code (the uncoded list names its files); this one
// was coded where it was made (iss-2612222328489228).

const (
	// ModePersonOnly is `abcd mode back --ack` from an agent's session, or
	// with no terminal (counted as one): the
	// acknowledgement of a record an agent's session closed is the person's.
	ModePersonOnly Code = "mode/person-only"
)

func init() {
	register(
		Entry{
			Code:    ModePersonOnly,
			Summary: "acknowledging a record an agent's session closed is the person's act, at their own terminal",
			Explanation: "When an agent's session ends the away mode, the record it closes stays in front\n" +
				"of the person: bare `abcd mode` and `abcd mode queue` show what it held, and\n" +
				"setting the mode again carries it, until the person acknowledges it with\n" +
				"`abcd mode back --ack`. An agent host's session marker or a run stage's\n" +
				"variable is set, or standard input and standard output are not both a\n" +
				"terminal, so an agent's session runs this, and it acknowledges nothing.\n" +
				"Run it yourself in your own terminal, outside any session and with neither\n" +
				"piped; nothing was written.",
			Next:     NoNext,
			RaisedBy: []string{"abcd mode back"},
		},
	)
}
