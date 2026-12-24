---
schema_version: 1
id: "iss-2612230107103949"
slug: "invariant-10-of-the-brief-names-the"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "In .abcd/development/brief/02-constraints/03-invariants.md, cite abcd-status-branches.json, as the chapter on announcements already does. Say as well that abcd ahoy remote apply writes that file and the rule, which a person runs and confirms."
---

Invariant 10 of the brief names the wrong file for the rule that protects the history of the status branches. It speaks of the branches under abcd/status and cites status-protection.json, which covers only the retired abcd-status branches. The file for the present ones is abcd-status-branches.json.
