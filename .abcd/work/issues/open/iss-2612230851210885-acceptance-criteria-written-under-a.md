---
schema_version: 1
id: "iss-2612230851210885"
slug: "acceptance-criteria-written-under-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/audit.go"
remedy: "Refuse at abcd intent plan, and report in abcd intent ready, a deeper heading with bullets under it inside Acceptance Criteria. Do not switch the reader to SectionLineRangeNestedIn: that would renumber criteria and change the receipt digest of any record already in this shape. Test: two bullets, a sub-heading and three more bullets are refused by plan and named by ready."
---

Acceptance criteria written under a sub-heading of Acceptance Criteria are not counted, so an intent can pass its audit with criteria nobody judged. sectionBody in audit.go ends the section at the next heading of any depth. The count, the audit request and the check that every criterion has a verdict all use that shortened text, and nothing reports the bullets left out. Open Questions uses a reader that keeps sub-headings; criteria do not. If every bullet sits under a sub-heading the count is zero and the gate refuses, so only the mixed case passes silently. This was found by reading; no test was run. No intent record has such a sub-heading today.
