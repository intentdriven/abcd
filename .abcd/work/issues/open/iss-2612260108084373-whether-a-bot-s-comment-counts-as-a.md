---
schema_version: 1
id: "iss-2612260108084373"
slug: "whether-a-bot-s-comment-counts-as-a"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "review of record corrections, 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/planned/itd-149-abcd-handles-inbound-security-advisories.md"
remedy: "Settle which comments count as a reply while no code yet reads them; then bring itd-149 C4, C6, C13 and spc-2612241812552429 into line with the ruling."
---

Whether a comment written by a bot, or one that an automated tool sends while signed in as a project member, counts as a reply to an outside report is not decided. itd-149 C4, C6 and C13 ask for a reply by somebody belonging to the project, and spc-2612241812552429 rules on a single case: a message abcd sends itself is no reply.
