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
remedy: "Build nothing until the person has answered question 5 of iss-2612241434097922, in a record they have marked accepted. Then plan the change from that answer, under every rule in force. The plan says how abcd knows that the act it relies on was the person's, without reading or storing a login or an account identifier; if it cannot know, nothing changes and this issue stays open."
---

Raising a key's spending limit, or connecting a key, ends a running drive before its next stage, and the person has to start it again. This is a hold made on purpose: every oracle.* setting and every member added later is held for the whole drive (commands/drain.md, on editing the machine configuration while a drive runs), since anything running as the person can edit the file. The ruling of 24 December 2026 (dcn-2612241412591208) is that the person does not have to restart anything, only to add keys and raise their spend among other things; whether that loosens the hold is question 5 of iss-2612241434097922.
