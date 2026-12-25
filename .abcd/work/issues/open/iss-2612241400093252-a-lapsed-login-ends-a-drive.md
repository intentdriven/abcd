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
remedy: "Plan it from answer 4 of dcn-2612241549285141, once the person has marked that decision accepted: a drive whose sign-in has lapsed waits, and goes on after the person has signed in again. The plan says how abcd knows that the sign-in works again without reading or storing a login or an account identifier; if it cannot know, nothing changes and this issue stays open."
related_intents: [itd-2612241549284040]
---

A login that lapses while a drive runs ends the drive at once, so the person has to log in and then start the drive again. This is a stop made on purpose: nothing waits out a lapsed login, because only a person can log in again (commands/drain.md, dcn-2612071609495930). The ruling of 24 December 2026 (dcn-2612241412591208) is that the person does not have to restart anything; whether that reaches a lapsed login is question 4 of iss-2612241434097922.
