package refusal

// codes_records.go — the codes of a record git would not carry: a write, or a
// build or a drain, refused where git ignores what it would write
// (iss-2612232149566399).

const (
	// RecordsIgnored is a record write refused because git ignores where the
	// record would go, so no commit could carry it.
	RecordsIgnored Code = "records/ignored"
	// RecordsIgnoreUnreadable is a record write refused in a linked worktree
	// because git could not say whether it ignores where the record would go.
	RecordsIgnoreUnreadable Code = "records/ignore-unreadable"
	// RecordsIgnoredStart is a build or a drain that does not start: git
	// ignores the records its lanes would write, or could not say.
	RecordsIgnoredStart Code = "records/ignored-start"
)

// recordWriters are the commands whose record write is refused where git would
// not carry the record.
var recordWriters = []string{
	"abcd build", "abcd capture", "abcd capture admit", "abcd capture defer",
	"abcd capture disposition", "abcd capture link", "abcd capture migrate",
	"abcd capture promote", "abcd capture reframe", "abcd capture remedy",
	"abcd capture reported", "abcd capture resolve", "abcd capture surprise",
	"abcd capture wontfix",
	"abcd decide", "abcd decide accept", "abcd drain", "abcd ideate record",
	"abcd implement step", "abcd inbox promote", "abcd intent",
	"abcd intent audit", "abcd intent audit ingest", "abcd intent condition",
	"abcd intent consistency", "abcd intent consistency ingest",
	"abcd intent edge", "abcd intent hold", "abcd intent interview",
	"abcd intent link", "abcd intent plan", "abcd intent ready",
	"abcd intent reclassify", "abcd intent target", "abcd intent unhold",
	"abcd reading ingest", "abcd scribe ingest", "abcd spec close",
}

func init() {
	register(
		Entry{
			Code:    RecordsIgnored,
			Summary: "git ignores the record this would write, so no commit could carry it",
			Explanation: "Git ignores the place this record would go. The rule can be the\n" +
				"repository's, such as the one setup adds for public visibility, or can sit\n" +
				"in an ignore file belonging to the person. Whatever a linked worktree\n" +
				"writes under it is never committed and is lost when that worktree is\n" +
				"removed. The message points to the ignore file and line, and to whatever\n" +
				"the person can still do, where there is something. No file was written;\n" +
				"pass the message on without changing it.",
			Next:     NoNext,
			RaisedBy: recordWriters,
		},
		Entry{
			Code:    RecordsIgnoreUnreadable,
			Summary: "git could not say whether it ignores the record this would write",
			Explanation: "In a linked worktree abcd writes a record only where git says it would not\n" +
				"ignore it. git failed, or did not answer in time, and the message says what\n" +
				"is known of why. Fix what stops git, then make the same call again; nothing\n" +
				"was written.",
			Next:     NoNext,
			RaisedBy: recordWriters,
		},
		Entry{
			Code:    RecordsIgnoredStart,
			Summary: "records git cannot carry stop a build or a drain before it begins",
			Explanation: "The lanes of a build or a drain write records, and git ignores them, or could\n" +
				"not say whether it does. Nothing was started and nothing reserved. With an\n" +
				"ignore rule as the cause, the main checkout is no way round it, since a\n" +
				"build that opens lanes is turned away there as well; `abcd build <id>\n" +
				"--release` still frees a reservation. Where git could not say, fix what\n" +
				"stops it and start again.",
			Next:     NoNext,
			RaisedBy: []string{"abcd build", "abcd build next", "abcd drain"},
		},
	)
}
