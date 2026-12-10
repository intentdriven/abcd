---
schema_version: 1
id: "iss-2612100701545475"
slug: "a-drive-s-hand-back-writes-nothing-onto"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "review of the drive that ended 2026-12-10T01:44Z"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_notes.go"
remedy: "Widen the drive's hand-back store under ~/.abcd.noindex/handbacks/<root-sha>/ (drain_notes.go) to every kind a drive hands back, as dcn-2612100722567241 rules, and write nothing in the drive's checkout (itd-2611141610201875 decision 2). A judgement (trust-rule) note keeps its question. A user-visible note keeps what the person must look at, with no question. A stuck or closed note keeps the stage that stopped, the refusal and the run's log command. The person's next abcd drain or records commit folds each note into the issue record: the question as decision_needed for a judgement; for a user-visible note only what to look at, never decision_needed; for a stuck or closed lane the stage, the refusal and the log command. The end summary is not this issue's: the fix the body names, on main, words a stuck or closed lane from the lane's record. A test hands back one of each kind (judgement, user-visible, stuck, closed), reads each note, folds them in and reads the record each one leaves."
resolution: "A drive now keeps a note for every kind it hands back, a stopped lane's with its stage, refusal and run, and a person's next drain folds each note into the issue record, a stopped lane's and a user moment's need as handed_back."
impact: fix
resolved_by:
  commit: "31d964591"
---

A drive's hand-back leaves no record of what is needed. A drive keeps its records outside the checkout so it can fast-forward (itd-2611141610201875 decision 2), so its hand-back store under ~/.abcd.noindex/handbacks/<root-sha>/ keeps a note only for the two kinds whose route writes in the checkout: a judgement (trust-rule) hand-back, whose question the person's next abcd drain writes as the issue's decision_needed marker, and a user-visible one, which that drain promotes to an intent draft (internal/core/implement/loop/drain_notes.go:112-114). A stuck or closed hand-back keeps no note. Its reason stays in the run's state (Lane.HandBack.Reason, internal/core/implement/loop/stuck.go:318): on main its home names a host session's command, so the drive's log line reads only "a reason written for a host session" and the screen shows an unnamed decision. So when the drive ends, nothing outside the run's state holds what a stuck or closed issue needs. The drive of 9 to 10 December handed back six issues, and three of them read only 'handed back: a decision, where it belongs' in the end summary, though two were stuck preflights, not decisions.

The end-summary half is iss-2612092210544262, resolved and on main: it words a stuck or closed lane from the lane's record, and this issue takes its summary words from there rather than adding a second source. What is left here is the record of the need. <!-- record-lint: forward-looking -->

The person ruled on 10 December that every hand-back records what is needed. dcn-2612100722567241 squares that with decision 2: the drive writes the need into its hand-back store for every kind, and the issue record gains it when the person's next abcd drain or records commit folds the note in.

## Grounds

- pursued: a stuck or closed lane handed back by a drive leaves a note that a person's next drain writes onto the issue as its stage, refusal and log command; shown wrong if such a hand-back again leaves nothing on the record after that drain, or if a user moment's fold writes decision_needed
