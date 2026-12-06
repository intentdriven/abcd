---
schema_version: 1
id: "iss-2612060929398072"
slug: "the-time-limits-a-managed-repository-s"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/rulesets/main-protection.json"
remedy: "Have abcd read each test job's duration from recent CI runs and warn when a job's trend will reach its cap within a set horizon, naming the slowest package and proposing speed work (a shard or a job of its own) first. Let the person set, once, an envelope for each limit (a ceiling and a margin rule) in the ruleset mirror: inside it abcd proposes the raise as one prepared change that ahoy remote apply applies on the person's confirmation, and nothing outside it is ever proposed."
---

The time limits a managed repository's CI and merge queue run under are fixed numbers set by hand, while its test suite grows, so a limit is found only when a run hits it. On 6 December the loop package's race run had grown from 2244s to 3592s over five weeks, and the merge queue's 90-minute check timeout, the job's 85-minute cap and the watchdog at 80 stopped three pull requests in two days during a release cut before anyone raised them. The growth was visible in every CI log, nothing in abcd read it, and raising a forge limit is rightly the person's act, so an agent working on auto could neither see it coming nor fix it.

The person ruled on 6 December how this divides by facilitator mode. Where the technical facilitator is a person (not on auto), raising such a limit stays their act, and abcd prepares it. Where the facilitator is on auto, no person is there to make that act in time, so abcd itself must manage the limits, inside bounds the person set beforehand, without an agent raising a limit to let its own run pass. On that day the person raised the merge queue's check timeout from 90 to 120 minutes by hand, and the cut's loop job branch carries the matching job caps.
