---
schema_version: 1
id: "iss-2611260001393033"
slug: "while-the-person-is-away-the-stop-hook"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "live check of the sub-agent start hook, 2026-11-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Hold only a session the away run owns (the one the person left running, or one abcd's drive started); let a print-mode session that abcd did not start end after its task, and stop holding any session once the set of owed items has not moved over two blocks in a row, before the host's cap does it"
---

While the person is away, the stop hook held a one-off print-mode session nine times running, until the host overrode it: an agent-started check (claude -p in a scratch clone of this repository, one fixed task, done in its first turn) was told work was owed and kept from ending, spending eight turns that answered nothing, and the host ended it with its own cap warning (check stop_hook_active). The away hold reaches every session that shares the repository's root commit, including ones the person did not start and abcd did not drive.

Seen again in the coordinating session itself, 2026-11-26 between 01:10Z and 02:30Z, on the installed release: with every owed item already with a running builder, reviewer or preflight, the hook returned the same "set has not moved over two wakes" text after every reply, well past the host's nine, because it returns additional context rather than a block and the host does not count that toward its cap. It also kept naming a preflight as owed while that preflight was running. This tree's build (run from the night branch) named two items and not the running preflight, so the count and the running-run reading are fixed here; the repeat itself is not.

Seen again 2026-11-28 between about 11:30Z and 11:50Z, in the coordinating session on the installed release: the hook named as owed a branch whose own `make preflight` was then waiting at the load gate's capacity queue behind other preflights, with a wake scheduled within the look interval, and returned the "has not moved over two wakes" text after each reply for about a dozen turns until the preflight began its stages. Which item lacked a counted whole-run marker, and why, was not diagnosed.

Seen a third time 2026-11-28 from about 16:50Z to 17:20Z, and this time read against the code: the owed set held seven capped items, and only some of them had a preflight whose whole-run marker counted. The others were branches whose next step was a build or a narrow test run by a background agent the host started, which the live-work reader (`internal/core/autonomy/livework.go`, its header) does not count, so `CappedAllLive` was false and the two-wake rule applied as written. The pull requests whose merge state the forge had not computed are notes, not items, and played no part. So the reader behaved as written; the gap is the one iss-2611110707295084 records, that a narrow test run or a host's background agent stands for no item even while it is working the branch. Either that record's remedy (prove such runs and count them) or the remedy above (let the hold go after two unmoved blocks) would have released this stop.

Added 23 December 2026: from stored transcripts of 16 to 23 December, calls that followed a held stop and used no tool cost 2.2 per cent of all model use here, 7.6 on the worst day (cached reading at a tenth). About a third of held stops did lead to work (264 of 784 on 23 December).
