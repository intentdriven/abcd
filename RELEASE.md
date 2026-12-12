# Release 0.18.3 (2026-12-11)

Type `abcd drain --drive` in a plain terminal and it works through the ledger on its own. Before it touches anything, abcd tells the person what it will do and asks once; then the terminal shows one line per step, an issue judged, a lane opened, its checks run, its pull request queued, and moves to the next, with agents running on the person's own subscription, walled off from their own setup. It stops at the cap, when nothing eligible is left, or on Ctrl-C, and tells them what it left and how to pick it up again; whatever it cannot finish, it hands back with the reason. (itd-2610222215485265)

abcd's fidelity audit stops being a report card and becomes a loop a build drives toward acceptance. When a lane's audit finds a criterion not met or undecided, a fix round starts with a fresh implementer briefed on those criteria and the audit runs again, bounded by the pace rule's fix-round count so the loop can never grind forever. When the rounds run out, or the auditor judges a criterion unmeetable as written, the lane stops with the verdict unachievable and starts nothing further; an audit that returns no verdict the loop can read starts no fix round, costs nothing against the budget, and is named in the run's summary. (itd-50)

The line-by-line record of this release is its section in CHANGELOG.md.
