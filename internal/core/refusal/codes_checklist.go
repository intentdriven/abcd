package refusal

// codes_checklist.go — the checklist verbs' code for a list they cannot read
// (iss-2612210147010741).

const ChecklistUnreadable Code = "checklist/unreadable"

func init() {
	register(Entry{
		Code:    ChecklistUnreadable,
		Summary: "a checklist file exists that cannot be read, so a write would replace what it cannot see",
		Explanation: "A checklist file in the working copy's local tier is there and fails the reader's\n" +
			"checks, so a write that would replace it was refused and nothing was changed. The\n" +
			"refusal carries the reader's reason, and the cause varies: a field a newer abcd\n" +
			"wrote, a secret scanner that cannot run, a matched secret, a hard link, a git that\n" +
			"did not answer. First read the reason, which the refusal carries, and fix what it\n" +
			"names. `abcd checklist --json` shows it too when a list reads; with no list, its\n" +
			"answer says nothing about the drop tips file. Update abcd if a newer one wrote the\n" +
			"file.\n" +
			"\n" +
			"If the list cannot be read, neither checklist.json nor its last good copy,\n" +
			"checklist.last-good.json: a write would start a new list over them and lose every\n" +
			"item. Moving those two aside comes last, as the deliberate way to start a new list.\n" +
			"\n" +
			"If only the drop tips, checklist.dropped-heads.json, cannot be read, the list is\n" +
			"healthy: leave checklist.json and checklist.last-good.json where they are. Moving\n" +
			"the tips file aside comes last; a tip an item of the list still carries then\n" +
			"counts, and every other dropped branch counts as owed until its item is set to\n" +
			"dropped again.",
		Next:     "abcd checklist --json",
		RaisedBy: []string{"abcd checklist add", "abcd checklist set"},
	})
}
