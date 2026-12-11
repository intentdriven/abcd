---
schema_version: 1
id: "iss-2612110846527852"
slug: "no-drain-rule-reads-the-handed-back-line"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "build of handback-1210 (iss-2612100701545475), 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/eligible.go"
remedy: "A drain eligibility rule that holds an issue carrying handed_back until the person clears or answers it, with a board row naming it."
---

No drain rule reads the handed_back line. Once a person commits a stuck or closed record folded from a drive note, the record has changed, so a later drain considers the issue again and can open a new lane for it, whereas decision_needed holds an issue back.
