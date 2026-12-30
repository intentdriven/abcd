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
		Explanation: "The verb moves, rewrites or deletes records, transcripts, worktrees or branches,\n" +
			"so its real run needs a dry run first, which says what the run would do and changes\n" +
			"nothing: the same command with the same arguments and --dry-run (capture resolve,\n" +
			"capture wontfix, spec close, history discard, embargo triage, ahoy worktree\n" +
			"prune), or, for a verb whose report-only run is its dry run (capture migrate,\n" +
			"sweep, reserve --sweep), the same command without --apply. The refusal says\n" +
			"whether there was no dry run, it is older than 30 minutes, it is dated ahead of\n" +
			"this machine's clock (so how long ago it ran cannot be told), or what it read has\n" +
			"changed since. Run the dry run, read it, then run the command again. Nothing was\n" +
			"changed.\n" +
			"An audit ingest draws its own dry run of each issue it is about to resolve or\n" +
			"decline, and raises this code where one differs when drawn again or cannot be\n" +
			"read whole (a linking file or a path it cannot read): the refusal names the\n" +
			"paths that differ or what could not be read, the ledger is put back, and\n" +
			"ingesting the verdict again draws afresh.",
		Next: "abcd {command} <same-arguments-with-dry-run-or-without-apply>",
		RaisedBy: []string{"abcd ahoy worktree prune", "abcd capture migrate", "abcd capture resolve", "abcd capture wontfix", "abcd embargo triage",
			"abcd history discard", "abcd intent audit ingest", "abcd reserve", "abcd spec close", "abcd sweep"},
	})
}
