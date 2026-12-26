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
remedy: "Settle which comments count as a reply before the step that reads replies is built, and word itd-149 C4, C6, C13 and spc-2612241812552429 to match."
---

Whether a comment written by a bot, or by a program that posts under a project member's login, counts as a reply to an outside report is not decided. itd-149 C4, C6 and C13 ask for a reply from someone in the project, and spc-2612241812552429 settles only that abcd's own messages do not count.
