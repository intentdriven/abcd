---
schema_version: 1
id: "iss-2612241400216504"
slug: "raising-a-key-limit-ends-a-running-drive"
severity: "minor"
category: "future-work-seed"
source: "review-followup"
found_during: "review of dcn-2612241412591208"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Keep the hold on limits and keys: by answer 5 of dcn-2612241549285141 a running drive does not take up a raised limit or a new key. Say it where the person meets it: before the yes, the screen of itd-2612241549284040 names the drives that the save ends before their next stage, and after it the command that starts each again. Resolve this with that step."
related_intents: [itd-2612241549284040]
---

Raising a key's spending limit, or connecting a key, ends a running drive before its next stage, and the person has to start it again. This is a hold made on purpose: every oracle.* setting and every member added later is held for the whole drive (commands/drain.md, on editing the machine configuration while a drive runs), since anything running as the person can edit the file. The ruling of 24 December 2026 (dcn-2612241412591208) is that the person does not have to restart anything, only to add keys and raise their spend among other things; whether that loosens the hold is question 5 of iss-2612241434097922.
