---
schema_version: 1
id: "iss-2612022119136006"
slug: "a-pull-request-whose-ci-never-started"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.18.0 arming after the tag"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Have land and the owed-work reader read the head's check runs: when a pull request older than ten minutes has none, say that CI never started for this head and name the remedy (close and reopen the pull request, which starts CI on the same commit), instead of reporting it armed or behind."
---

A pull request whose CI never started stays armed and never queues, and nothing says so: #1965 was opened at 17:15Z on 2 Dec and no workflow ran for its head (no check run, no workflow run on its branch), while every other pull request opened that day got its checks. abcd land then armed it and reported auto-merge armed, the forge reporting BEHIND, which does not hold it; and the stop check went on naming it as behind its base. The merge queue only takes a pull request whose required checks have passed on its head, so it waited for checks that were never coming until a session read the head's check runs by hand at 21:20Z.
