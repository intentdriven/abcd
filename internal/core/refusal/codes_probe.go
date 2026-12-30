package refusal

// codes_probe.go — the codes of the guard's probe, which runs shell lines in a
// sandbox to see what they do (iss-2612170710530084). A line it refuses is its
// answer and carries no code; these two are the runs it could not make.

const (
	GuardProbeUnproven Code = "guard/probe-unproven"
	GuardProbeNotRead  Code = "guard/probe-not-read"
)

func init() {
	register(Entry{
		Code:    GuardProbeUnproven,
		Summary: "no sandbox could be proven here, so no line was run",
		Explanation: "A probe runs a line only inside a sandbox it has just tried: a write inside\n" +
			"its new folder lands, and no write, read or connection outside it gets through.\n" +
			"Where that cannot be shown nothing runs: on a system abcd has no sandbox for,\n" +
			"Linux among them, from inside a sandbox, since macOS starts none inside\n" +
			"another, or where a try failed. There is no way to run the lines without it.\n" +
			"Report the question as unconfirmed, or run the probe on a Mac outside any\n" +
			"sandbox.",
		Next:     NoNext,
		RaisedBy: []string{"abcd guard probe"},
	}, Entry{
		Code:    GuardProbeNotRead,
		Summary: "the lines, or the guard that judges them, could not be read, so no line was run",
		Explanation: "A probe takes a file of lines, or stdin, of printable text and tabs, within\n" +
			"its limits on the number and length of lines, and judges every line with the\n" +
			"shell guard before any starts. The input was not of that shape, the shell named\n" +
			"is not one it runs, or the repository's guard file could not be loaded. The\n" +
			"message says which. Nothing ran.",
		Next:     "abcd explain " + CommandSlot,
		RaisedBy: []string{"abcd guard probe"},
	})
}
