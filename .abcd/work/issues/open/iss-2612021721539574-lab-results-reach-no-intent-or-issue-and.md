---
schema_version: 1
id: "iss-2612021721539574"
slug: "lab-results-reach-no-intent-or-issue-and"
severity: "major"
category: "process"
source: "user-observation"
found_during: "handing the drive TUI and the brief edit to another session"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2611251805244246-a-drive-s-terminal-output-reads-at-a.md"
remedy: "lab mint takes the intents and issues its question bears on (--for itd-N or iss-N, repeatable) and writes them into INTENTION.md; lab harvest appends a pointer to each named record (lab id, date, verdict, the mock or render the verdict chose); record-lint warns on a harvested lab no record cites, and on a record citing a lab that a later lab naming the same record superseded; grounds: bidirectional traceability between requirements and their evidence, as ISO/IEC/IEEE 29148 asks of a requirements set"
---

Lab results reach no intent or issue, and a record can go on citing a lab that a later one superseded or that the building machine does not hold. The drive display lab lab-261121165511-eb3da77 (21 Nov, five candidate displays measured) and the Python mock built from it (version 2, 22 Nov, kept only in a local scratch folder) are cited by no record, while spc-2611251805244246 (written 25 Nov) still takes its design from the earlier lab-261114145658-67e1f9b, which is absent from the lab store of the machine that built it. A build of that spec followed the earlier design and departed from the later mock before anyone noticed. The brief-editing intent itd-2610091016262335 likewise cites nothing of the lab that holds its eight mock rounds (lab-261016142621-a46cdaa). Nothing joins a lab to the records it informs, in either direction, so a lab's verdict can be lost and a record can build from a superseded design.
