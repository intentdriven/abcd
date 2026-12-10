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
found_at: "internal/core/implement/loop/driveevent.go"
remedy: "At hand-back the drive writes what is needed onto the issue record itself, in the drive's own words: for a judgement hand-back the note's question as decision_needed (as the person's next drain would), for a stuck or closed lane the stage that stopped, the refusal and the run's log command, as a handed_back block. The end summary names each hand-back's kind (a decision, or stuck at a stage) from that block, never 'a decision' for a stuck lane. A test hands back one of each and reads the record."
---

A drive's hand-back writes nothing onto the record of what is needed. A judgement hand-back defers the question to the next abcd drain a person runs outside a drive, which writes it as the issue's decision_needed marker; a stuck or closed hand-back keeps its reason only in the drive's log and screen. So when the drive ends, the ledger holds no trace of what each handed-back issue needs: the drive of 9 to 10 December handed back six issues, and three of them read only 'handed back: a decision, where it belongs' in the end summary, though two were stuck preflights, not decisions. The person ruled on 10 December that every hand-back must record what is needed.
