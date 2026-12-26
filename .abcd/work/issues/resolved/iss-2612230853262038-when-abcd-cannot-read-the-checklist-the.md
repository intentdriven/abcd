---
schema_version: 1
id: "iss-2612230853262038"
slug: "when-abcd-cannot-read-the-checklist-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/checklist_behind.go"
remedy: "Have checklist.Result say outright that a list exists but was not read. Keep the set and single block, but have the note give the reader's reason and say to write nothing until it is fixed; dropChecklisted notes that dropped branches count again. Keep notePrefix, which TakeChecklistNote requires. A new decision amends the clause of dcn-2611100040359138 on an unreadable checklist. Test: an unknown key and an owned branch give that note, never the words does not list."
resolution: "A list the checklist reader could not read is now flagged as unread. For such a list the behind note reports the failure with its reason, lists the work the session owns and tells the agent to leave the file unwritten; the owed reading adds that branches once dropped are counted once more"
impact: fix
---

When abcd cannot read the checklist, the stop check's note says the list does not name branches it may well name, and tells the agent to run checklist add or checklist set. CheckBehind in internal/core/autonomy/checklist_behind.go treats every FromNothing answer from checklist.Read as an empty list and ignores the reason, which tells a list never written from one that exists and cannot be read. dropChecklisted in owedread.go reads the same empty result, so branches the list has dropped are reported as owed again. With the person present nothing is blocked and the note goes to the next prompt. This needs both checklist files to be unreadable, for example written by a newer abcd, so it is uncommon. It was seen twice on 23 December 2026, in two sessions, with release v0.19.1 answering the hook. In that release the advised write also replaces the list (iss-2612210147010741). Counting all owned work as unlisted is decided (dcn-2611100040359138); what abcd then says is the fault. <!-- record-lint: forward-looking -->
