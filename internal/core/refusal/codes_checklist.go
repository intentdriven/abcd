package refusal

// codes_checklist.go — the checklist verbs' code for a list they cannot read
// (iss-2612210147010741).

const ChecklistUnreadable Code = "checklist/unreadable"

func init() {
	register(Entry{
		Code:    ChecklistUnreadable,
		Summary: "a checklist file exists and neither it nor the last good copy can be read, so a write would replace a list it cannot see",
		Explanation: "checklist.json or its last good copy, checklist.last-good.json, is in the working\n" +
			"copy's local tier, and neither passes the reader's checks. A write would start a\n" +
			"new list over them and lose every item, so it was refused and nothing was changed.\n" +
			"The refusal carries the reader's reason, and the cause varies: a field a newer abcd\n" +
			"wrote, a secret scanner that cannot run, a matched secret, a hard link, a git that\n" +
			"did not answer. First read the reason (`abcd checklist --json` shows it) and fix\n" +
			"what it names. Update abcd if a newer one wrote the files. Moving the files aside\n" +
			"comes last, as the deliberate way to start a new list.",
		Next:     "abcd checklist --json",
		RaisedBy: []string{"abcd checklist add", "abcd checklist set"},
	})
}
