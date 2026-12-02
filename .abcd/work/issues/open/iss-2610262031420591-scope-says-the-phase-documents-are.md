---
schema_version: 1
id: "iss-2610262031420591"
slug: "scope-says-the-phase-documents-are"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 166 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/04-scope.md:3"
remedy: "Edit draft itd-78: delete the 'intent phase-scoped earlier than its blocker's phase' lint check and the sentence that the phase documents' Scope sections stay the sequencing authority (adr-9), since phases are retired, and replace them with shelf-based checks such as a planned intent whose blocker is still a draft."
related_intents: [itd-78]
finding_ref: cfk-94f9db24433c81cd
---

Scope says the phase documents are history, but itd-78's graph lint fails on a phase that scopes an intent before its blocker's phase.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/04-scope.md:3` — "The phase documents under `roadmap/phases/` are history."
- End B: `.abcd/development/intents/drafts/itd-78-intent-dependency-graph.md:17` — "a phase that scopes an intent before its blocker's phase"

04-scope says no stored unit sits above the intent for sequence: order comes from blocked_by/builds_on and the shelf, and the phase documents under roadmap/phases/ are history. itd-78 lists 'a phase that scopes an intent before its blocker's phase' among its deterministic lint failures, which is a check over a unit that no longer exists.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 166.

Carried over from iss-2610262044029050 when it was closed as a duplicate: itd-24 (shipped/itd-24-reflect-command.md:90) records that phases are retired in favour of releases, so beside the phase-scoping lint at itd-78:17 the sentence keeping the phase documents' Scope sections as the sequencing authority (adr-9) goes too, and the lint gives way to shelf-based checks, such as a planned intent whose blocker is still a draft. iss-2610262041158993, open, carries the same full remedy. The consistency pass of 2026-10-26 filed it as finding 1179 (cfk-55b233d7677a57da). iss-2610262044159830, closed earlier as a duplicate of iss-2610262044029050, rests on this record now.
