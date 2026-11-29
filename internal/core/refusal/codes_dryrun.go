package refusal

// codes_dryrun.go — the preview gate's code (iss-2611281623098395): the
// refusal of a destructive verb's real run that no matching dry run preceded.
// It is one code across the verbs the gate holds, because it is one rule and
// one way past it whichever verb meets it.

const DryRunRequired Code = "dry-run/required"

func init() {
	register(Entry{
		Code:    DryRunRequired,
		Summary: "a destructive run follows a dry run of the same call over the same state, from within the last 30 minutes",
		Explanation: "The verb moves, rewrites or deletes records or transcripts, so its real run needs a\n" +
			"dry run first: the same command with the same arguments and --dry-run, which says\n" +
			"what the run would do and changes nothing. The refusal says whether there was no\n" +
			"dry run, it is older than 30 minutes, it is dated ahead of this machine's clock (so\n" +
			"how long ago it ran cannot be told), or what it read has changed since. Run the\n" +
			"dry run, read it, then run the command again. Nothing was changed.",
		Next: "abcd {command} <same-arguments> --dry-run",
		RaisedBy: []string{"abcd capture resolve", "abcd capture wontfix", "abcd embargo triage", "abcd history discard",
			"abcd spec close"},
	})
}
