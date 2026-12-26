---
schema_version: 1
id: "iss-2612261346204567"
slug: "a-review-by-a-configured-provider-runs"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "review of land review, 26 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Give the machine configuration a ceiling on answer length for each model that reviews, and one on reasoning for providers that have such a setting, after reading in their documentation which values they take."
---

A review by a configured provider runs on whatever answer allowance and reasoning depth the provider applies by default: abcd land review passes neither. A model that reasons at length can then use up the allowance before it writes any answer, and the person has no way to give that model more room for reviews or to hold its reasoning back.

Two limits of the same call, seen on 26 December 2026. A chat-protocol stream that opens with a chunk naming the speaker and no text is taken to have begun answering: the longer first wait is over at that point, and two silent minutes of reasoning then end the call. And a cancel is noticed between the texts being scanned, not inside one scan or one read of a file from git, so it can take as long as that step does to end the run.
