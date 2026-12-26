package refusal

// codes_checklist.go — the checklist verbs' code for a list they cannot read
// (iss-2612210147010741).

const ChecklistUnreadable Code = "checklist/unreadable"

func init() {
	register(Entry{
		Code:    ChecklistUnreadable,
		Summary: "a checklist file exists that cannot be read, so a write would replace what it cannot see",
		Explanation: "The checklist is kept in the working copy's local tier: the list\n" +
			"(checklist.live.json, or checklist.json where an earlier abcd wrote it), its last\n" +
			"good copy, checklist.last-good.json, and the drop tips,\n" +
			"checklist.dropped-heads.json. A write was refused and nothing was changed, because\n" +
			"it would have replaced what it could not read: either no list and no last good copy\n" +
			"passes the reader's checks, or the drop tips file is there and fails them. The\n" +
			"refusal carries the reader's reason, and the cause varies: a field a newer abcd\n" +
			"wrote, a secret scanner that cannot run, a matched secret, a hard link, a git that\n" +
			"did not answer. First read that reason and fix what it names. `abcd checklist\n" +
			"--json` shows it too when a list reads; with no list, its answer says nothing about\n" +
			"the drop tips file. Update abcd if a newer one wrote the file.\n" +
			"\n" +
			"If the list cannot be read, nor its last good copy, a write would start a new list\n" +
			"over them and lose every item. Moving those files aside comes last, as the\n" +
			"deliberate way to start a new list; a folder at checklist.json keeps an earlier\n" +
			"abcd off the list and stays.\n" +
			"\n" +
			"If only the drop tips, checklist.dropped-heads.json, cannot be read, the list is\n" +
			"healthy: leave the list and checklist.last-good.json where they are. Moving the\n" +
			"tips file aside comes last; a tip an item of the list still carries then counts,\n" +
			"and every other dropped branch counts as owed until its item is set to dropped\n" +
			"again.",
		Next:     "abcd checklist --json",
		RaisedBy: []string{"abcd checklist add", "abcd checklist set"},
	})
}
