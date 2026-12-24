---
schema_version: 1
id: "iss-2612241400093252"
slug: "a-lapsed-login-ends-a-drive"
severity: "minor"
category: "future-work-seed"
source: "review-followup"
found_during: "review of dcn-2612241412591208"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Build nothing until the person has answered question 4 of iss-2612241434097922, in a record they have marked accepted. Then plan the change from that answer, under every rule in force. The plan says how abcd knows that the act it relies on was the person's, without reading or storing a login or an account identifier; if it cannot know, nothing changes and this issue stays open."
---

A login that lapses while a drive runs ends the drive at once, so the person has to log in and then start the drive again. This is a stop made on purpose: nothing waits out a lapsed login, because only a person can log in again (commands/drain.md, dcn-2612071609495930). The ruling of 24 December 2026 (dcn-2612241412591208) is that the person does not have to restart anything; whether that reaches a lapsed login is question 4 of iss-2612241434097922.
