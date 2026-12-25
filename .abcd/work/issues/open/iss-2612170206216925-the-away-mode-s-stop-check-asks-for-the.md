---
schema_version: 1
id: "iss-2612170206216925"
slug: "the-away-mode-s-stop-check-asks-for-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "v0.19.1 cut, keepanswer-1217 queued behind records-1216b's preflight"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy"
remedy: "Have the stop check treat a branch stacked on a base with a live make preflight as waiting on that run, release the stop on a scheduled wake, and name the base's run rather than asking for the stacked branch's check"
refines: [iss-2611260001393033]
---

The away mode's stop check asks for the full check (preflight) of a branch stacked on another branch whose own preflight is running, and after two wakes refuses to release the turn. On a machine where preflights run one at a time, the stacked branch's check cannot start until the base's ends, so the agent is told to move an item it must not move. The check should read the live preflight on the base as holding the stacked branch too, and name the run it waits for.

A second shape met on 17 December: the base's preflight had passed and a release cut was queued ahead of the stacked branch, so its check was held on purpose to give the cut the machine. The stop check had no way to read that hold: marking the checklist item waiting changed nothing, and the stop repeated on every turn. A deliberate sequencing hold (a checklist item in the waiting state, or a release reservation held by the same session) should release the stop on a scheduled wake as a running preflight does.

## Figures 2026-12-23, afternoon

Counted in one session from 12:30 to 13:58 GMT on 23 December: fifteen turns that moved nothing. A branch whose full run was another session's bundle was named eight times in six minutes, and a branch that goes out inside another of the same session three more times; a checklist item in the waiting state and a set wake released neither. Two other sessions reported the same several times an hour, one of them for a head that two reviewers were reading while three runs of it were queued and a peer had asked for the full run to wait. Asked for: a branch whose head another waiting branch contains, or that the checklist says lands inside another, owes nothing of its own.

## Figures 2026-12-23, evening

Three more shapes on 23 December in which a branch owes nothing that its session can do:

- a branch that waits for its agreed turn at a full run (about 8 extra turns between 13:35 and 14:05, counted);
- a records-only branch that rides with a code branch and has no full run of its own, named again and again although nothing can move it, and while the session is never idle its own scheduled checks cannot fire;
- a backup branch whose removal waits for the person, named for about four hours.

Asked for: the check accepts waiting for a turn, riding with another branch and waiting for the person as reasons to owe nothing.

## Figures 2026-12-23, fourth round

One more case of the stacked shape: the reminder named a full run as the next thing two branches needed, though both would still change before landing, since they waited for a base that had not merged. A run started on its word would have cost an hour or more and counted for nothing (estimate). After two scheduled checks a third was not accepted. Asked for: say that the landing waits for the base and leave the full run out, and accept a wake while a named pull request is in the queue.

## Figures 2026-12-23, fifth round

Between 22:01 and 22:18 the reminder came nine times and named the same full run, while the two branches waited for a release bundle, one of them was being reviewed or changed by a sub-agent and a check was scheduled; five of the nine turns did nothing but answer it (counted), the other four led to work brought forward. Asked for: a sub-agent that works on the branch counts as movement, and a checklist item can name what it waits for, such as a commit on the default branch, so that the check looks it up. Another report the same evening: one branch whose change lands inside a later one was named on every turn for about five hours, in well over a hundred turns with no change.

## Figures 2026-12-24, morning

From about 11:07 to 11:20 GMT the check held one session about twenty times in a row for the push of a branch whose reviews had both passed and whose full run waited its agreed turn behind four other sessions. The checklist item said waiting on slot:preflight and a wake was set. After the build preparation that could be done was done, most of those turns only repeated that nothing had changed, and each read the whole context again, so the repeated stop costs more than the text it sends.
