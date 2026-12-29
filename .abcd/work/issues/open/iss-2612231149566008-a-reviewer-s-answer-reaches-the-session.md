---
schema_version: 1
id: "iss-2612231149566008"
slug: "a-reviewer-s-answer-reaches-the-session"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "Let land --record-review read a reviewer's agent transcript or task output and take the final answer itself, or have a hook at the end of a reviewer file the answer by branch, head and role."
---

A reviewer's answer reaches the session as a message from the host, while land --record-review takes files. So each session cuts the final text out of a transcript or task output with a script, names the file, and checks its first and last lines before recording it. Seen by four sessions on 23 December 2026: 31 returns over four branches in one, ten in one day in another, about a minute each (counts reported by the sessions, time an estimate). A wrong cut would become a wrong receipt, and one return was saved late. iss-2611101319040361 is about the shape a return must have, not about getting it into a file. Any project whose reviewers are a host's agents has the same.

## Figures 2026-12-23, second round

The same need outside reviews: to keep three sub-agent reports as lab evidence, one session pulled each out of its transcript with a script written by hand (three scripts in one lab, measured). A command that saves any finished sub-agent's final message to a named file would serve both.

## Figures 2026-12-25

On 25 December five sessions of one account each named saving a reviewer's return, by script or by hand, among the things done by hand (reported).

## Note, 25 December 2026, twenty-third round

Where the coordinating session types a short file for each verdict instead of saving the reviewer's answer, the receipt holds the coordinator's summary and nothing shows the difference (four such files in three hours, reported). The review of a plan has the same hand step: a script of one session writes an agent's last message to a file. Asked for as well: the file is written by the reviewer itself or taken from its own transcript, and the receipt says which.

## Note, 25 December 2026, twenty-fourth round

One coordinating session wrote 20 such scripts in a day, 398 lines together (measured), about 2 minutes each (estimate).
