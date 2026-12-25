---
schema_version: 1
id: "iss-2612231247513443"
slug: "no-command-waits-for-a-branch-s-next"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Add one command that returns when a named branch's full run, pull request or CI run changes state, with a time limit, and says what changed."
---

No command waits for a named branch's next event: its full run ending, its pull request changing or a CI run finishing. On 23 December 2026 one session wrote six throwaway scripts that poll a pull request, full-run logs and a CI run, beside a 20-minute wake; another wrote a script that starts the next full run once one ends on an expected commit, and a 20-minute wake that checks a lane, its pull request and its log and renews three reservations, which nothing renews on a branch made by hand; the coordinating session used timed wakes of its own. Of the workarounds built by hand that the reports name, this loop of waiting and polling was the commonest. Any project whose sessions wait on checks has the same. Related: iss-2610241424428420 (waiting on a peer's reservation) and iss-2610280910599224 (a wait that times out names no cause).

## Figures 2026-12-23, evening

More than a dozen more loops were written by hand on the other account on 23 December, to see a pull request merge, a log fail or a review arrive (counted by that session), and another session looked by hand every hour, fetching and searching, for a planned record to reach the default branch. The loop has a second cost: a builder that waited with a row of long sleeps left a review's findings and a new instruction unread for 15 minutes, while the run it waited for would have tested the version before the review (measured).

## Figures 2026-12-23, fourth round

Loops that wait for an `exit=` line in a log were again written anew each time (reported the same evening).

## Note, 24 December 2026, thirteenth round

On 24 December a wait written by hand for a merge or a new commit ended at a GitHub failure of about two minutes, because no answer looked like a change of state. The command has to tell no answer from a change.
