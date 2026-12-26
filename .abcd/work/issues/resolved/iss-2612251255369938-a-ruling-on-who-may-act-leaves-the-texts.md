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
resolution: "abcd decide takes --rule-text (repeatable), --no-rule-text and --rule-issue. Where record-lint's ruling_texts rule is armed, from its since date (31 December 2026 in this repository), a recording that states neither the texts it changes nor that it changes none is refused, and a named text the branch leaves as it was needs an open issue that lists its path. The verb abcd ideate record --public declares none for the decision it writes. For decision records dated from the same day, record-lint reports a missing or incomplete declaration, and reports a named issue still open from the eighth day after the decision as a warning. Tests cover both reports, the pass for texts edited alongside and the pass on the day of the decision, with fixtures under the ids of the two records the remedy names. The texts on publishing and closing an advisory, which those rulings left stale, have been reworded on the default branch; iss-2612111025302103 stays open for the acts no ruling covers yet and for the one ADR that says what auto covers. Still open here: the record's two notes of 25 December concern pages that go on stating a changed rule. This change brings none of them up before a review; iss-2612261009337486 asks for that, and iss-2612241043268743 for a search over command pages. Earlier decision records are not judged, an ADR minted with --adr is asked for no declaration, and the rule reads what a record states without checking that it is true."
impact: additive
---

The person can move an act from their own hands to a session's, or back, while the pages and code that agents obey go on saying what they said before, and no check shows that this has happened.

The case at hand: a ruling of 11 December 2026 let an agent, with the technical facilitator on auto, publish a security advisory on its own after a release had shipped the repair (dcn-2612111025096591). The record of it listed `commands/embargo.md` and `internal/core/autonomy/question.go` as out of date, and a minor issue to fix them, iss-2612111025302103, was opened that day. When the person ruled the same again, more fully, on 16 December (dcn-2612161202217130), no file was listed. On 25 December the two files continued to reserve all publishing for the person, and agents obeying them went on queuing steps the person had told them not to queue.

That issue owns the rewording. This one is about the pattern: nothing links a ruling of this kind to the wording it makes stale, and a rewording that never arrives goes unnoticed.

## Note, 25 December 2026, twenty-third round

The same gap is not confined to rulings on who may act. On two branches that day a change of a rule left other pages stating the rule as it was before, and on each branch this was the one major fault the reviewers found (reported). So any change of a rule, in code or by ruling, should bring up the pages that still state it before a review is asked for. The search that iss-2612241043268743 asks for, over the pages that name the same command, is one way to find them.

## Note, 25 December 2026, twenty-fourth round

A further count, on wording and not on who may act: a single line of one rule was carried by 4 pages, and reviewers caught one of them still holding the old text. One branch went through three rounds of review over this. Such a miss is put at about 10 minutes of a branch's time (an estimate). A search made by hand for the replaced words also turned up a code comment that nobody had spotted by reading.
