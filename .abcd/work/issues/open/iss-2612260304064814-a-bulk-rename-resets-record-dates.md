---
schema_version: 1
id: "iss-2612260304064814"
slug: "a-bulk-rename-resets-record-dates"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "measuring rename detection while the history read was made line by line"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/dates.go"
remedy: "State the rename limit on the history log (-l0), so that no repository setting and no large commit skips a move, and in the same change count a move whose source is already gone and whose destination is alive as a change to that file (the trunk-only dating of iss-2610281402204506 would also end the repeat). Test, failing first: a fixture whose own config sets diff.renameLimit to 1 moves and edits two files to new names in one commit, then a branch merges main so the moves show again; both files keep their first day."
---

A site that builds record pages gives a record renamed in a very large commit the day of that rename as its created and entered date. LoadHistory asks git log for moves with -M and states no limit, so git applies its own. A commit with more moved and edited files than that gets no exhaustive search (git warns that diff.renameLimit would need to be at least 2355), and each move it misses reads as a delete and an add. The commit of 10 October that cut record file names to 40 characters is one: itd-100 was written on 27 July, and its page gives 10 October. Measured at 3b6b57c852, on 10440 records. Lifting the limit alone moves the created date of 2240 of them from 10 to 11 October (entered date 2236, headline date 2190), which is wrong too: later merges of main show the same move again in their first-parent diff, and a move whose source is already gone starts the history of the file anew (the merge re-dating that iss-2610281402204506 records from the folder side). Handling that repeat alone, limit kept, gives 1808 records an earlier created date. Doing both, 4028 records get an earlier created date and 3754 an earlier entered date, among them 122 of the 174 shipped intents, whose shipped day orders the queue of abcd intent audit --owed. git log --follow agrees with the corrected reading for itd-100 and itd-101. Nothing this repository publishes shows the fault: .abcd/site.json narrows the composed site to its documentation, the project site reads no history, and the intent the home page features is the same either way. Reading the log line by line changed none of this: the arguments and the dates are those of the single-answer read before it. One read of the log takes 4 to 6 seconds now and about 18 with no limit.
