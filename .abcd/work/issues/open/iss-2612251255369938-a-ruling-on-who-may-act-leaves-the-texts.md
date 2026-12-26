---
schema_version: 1
id: "iss-2612251255369938"
slug: "a-ruling-on-who-may-act-leaves-the-texts"
severity: "major"
category: "process"
source: "user-observation"
found_during: "GitHub steps handed to the person that a session could do, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/question.go"
remedy: "From the day this ships, `abcd decide` should not record a decision until it states which texts about who may approve or perform an act it makes out of date, giving their paths or saying none. Where the change that records it leaves those texts as they are, the decision must also point to an issue that lists them, whether filed for it or standing already. `record-lint` then flags two things among later decisions: a missing statement, and a listed issue still open once a week has passed since the decision's date. Test both, plus two passes: texts edited alongside, and an old issue on the day of the decision, which turns into a finding after the seven days. The two failures to copy are dcn-2612161202217130, which stated no text, and dcn-2612111025096591, whose issue stayed open."
---

The person can move an act from their own hands to a session's, or back, while the pages and code that agents obey go on saying what they said before, and no check shows that this has happened.

The case at hand: a ruling of 11 December 2026 let an agent, with the technical facilitator on auto, publish a security advisory on its own after a release had shipped the repair (dcn-2612111025096591). The record of it listed `commands/embargo.md` and `internal/core/autonomy/question.go` as out of date, and a minor issue to fix them, iss-2612111025302103, was opened that day. When the person ruled the same again, more fully, on 16 December (dcn-2612161202217130), no file was listed. On 25 December the two files continued to reserve all publishing for the person, and agents obeying them went on queuing steps the person had told them not to queue.

That issue owns the rewording. This one is about the pattern: nothing links a ruling of this kind to the wording it makes stale, and a rewording that never arrives goes unnoticed.

## Note, 25 December 2026, twenty-third round

The same gap is not confined to rulings on who may act. On two branches that day a change of a rule left other pages stating the rule as it was before, and on each branch this was the one major fault the reviewers found (reported). So any change of a rule, in code or by ruling, should bring up the pages that still state it before a review is asked for. The search that iss-2612241043268743 asks for, over the pages that name the same command, is one way to find them.

## Note, 25 December 2026, twenty-fourth round

A further count, on wording and not on who may act: a single line of one rule was carried by 4 pages, and reviewers caught one of them still holding the old text. One branch went through three rounds of review over this. Such a miss is put at about 10 minutes of a branch's time (an estimate). A search made by hand for the replaced words also turned up a code comment that nobody had spotted by reading.
