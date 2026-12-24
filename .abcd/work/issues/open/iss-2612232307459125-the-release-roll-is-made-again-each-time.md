---
schema_version: 1
id: "iss-2612232307459125"
slug: "the-release-roll-is-made-again-each-time"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/launch.md"
remedy: "When a release is rolled again, have `launch ship` name the lines of the changelog and the release page that differ from the last roll, so that a gate reader reads only those; a test rolls twice with one line changed and finds that line named and no other."
---

The release roll is made again each time a gate reader or a late record changes a sentence of the rolled text or of the brief. On 23 December 2026 it was made four times, at 21:40, 21:54, 22:03 and 22:51 (reported): for a wrong half sentence in the changelog, two sentences of the brief that a new record made untrue, one that the correction left incomplete, and then the advice of a refusal that a walk through a small project found to spend a version. Both gate reviewers read three times for the first three (counted). The fourth cost a builder 7 minutes (reported), and the roll, both gate readings, two reviews and a peer's approval about 20 minutes (estimate). `commands/launch.md` already has the gates read the composed text before the roll, with a practice run; whether that was done for each of these is not reported. One session wrote a script of its own to see that a rolled changelog holds exactly the reviewed lines (reported). Any project whose release has readers of the rolled text can meet the same.
