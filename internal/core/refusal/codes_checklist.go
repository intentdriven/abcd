package refusal

// codes_checklist.go — the checklist verbs' code for a list they cannot read
// (iss-2612210147010741).

const ChecklistUnreadable Code = "checklist/unreadable"

func init() {
	register(Entry{
		Code:    ChecklistUnreadable,
		Summary: "the checklist files exist and none of them can be read, so a write would replace a list it cannot see",
		Explanation: "checklist.json and its last good copy, checklist.last-good.json, are in the\n" +
			"working copy's local tier, and neither passes the reader's checks: a newer abcd\n" +
			"may have written a field this one does not know. A write would start a new list\n" +
			"over both files and lose every item, so it was refused and nothing was changed.\n" +
			"Update abcd, or move the two files aside to start a new list on purpose.",
		Next:     NoNext,
		RaisedBy: []string{"abcd checklist add", "abcd checklist set"},
	})
}
